package p68

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p58"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, c int32
	var z, A, B, C, D, E, F, G, H int64
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(b) {
		c = 0
		goto a
	}
	e = 1
	f = b + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	z = base.I64_extend_i32_u(g & 127)
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	if 0 <= g {
		c = e
		goto a
	}
	if uint32(d) <= uint32(f) {
		goto b
	}
	h = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	A = base.I64_extend_i32_u(i&127)<<7 | z
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	if 0 <= i {
		c = e
		goto a
	}
	if uint32(d) <= uint32(h) {
		goto c
	}
	j = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	B = base.I64_extend_i32_u(k&127)<<14 | A
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	if 0 <= k {
		c = e
		goto a
	}
	if uint32(d) <= uint32(j) {
		goto d
	}
	l = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	C = base.I64_extend_i32_u(n&127)<<21 | B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	if 0 <= n {
		c = e
		goto a
	}
	if uint32(d) <= uint32(l) {
		goto e
	}
	o = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	D = base.I64_extend_i32_u(p&127)<<28 | C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if 0 <= p {
		c = e
		goto a
	}
	if uint32(d) <= uint32(o) {
		goto f
	}
	q = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	E = base.I64_extend_i32_u(r&127)<<35 | D
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	if 0 <= r {
		c = e
		goto a
	}
	if uint32(d) <= uint32(q) {
		goto g
	}
	s = b + 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	F = base.I64_extend_i32_u(t&127)<<42 | E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	if 0 <= t {
		c = e
		goto a
	}
	if uint32(d) <= uint32(s) {
		goto h
	}
	u = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	G = base.I64_extend_i32_u(v&127)<<49 | F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	if 0 <= v {
		c = e
		goto a
	}
	if uint32(d) <= uint32(u) {
		goto i
	}
	w = b + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	H = base.I64_extend_i32_u(x&127)<<56 | G
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	if 0 <= x {
		c = e
		goto a
	}
	if uint32(d) <= uint32(w) {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 10
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(y)<<63 | H
	c = base.B2i32(0 <= y)
a:
	return c
b:
	return 0
c:
	return 0
d:
	return 0
e:
	return 0
f:
	return 0
g:
	return 0
h:
	return 0
i:
	return 0
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bu, bv, bw, bx, by, o, bz, bA, bB, bC, bD, c, p, q, aH int32
	var I, bE, bF, bG, bH, bI, bJ, bK, r, bL, bM, s, bN, aI, bO, aJ int32
	var J, bP, bQ, bR, bS, bT, K, bU, bV, bW, bX, h, d, g, aK, bY int32
	var bZ, b0, b1, b2, b3, b4, t, b5, aL, aM, u, b6, ak, v, b7, aN int32
	var aO, b8, b9, w, ca, cb, x, y, cc, aP, cd, aQ, ce, L, cf, N int32
	var cg, aR, ch, ci, al, cj, aS, aT, am, aU, ck, aV, aW, aX, aY, cl int32
	var cm, an, cn, co, cp, O, P, Q, R, S, cq, cr, cs, ct, cu, cv int32
	var T, cw, cx, cy, ao, cz, e, cA, aZ, cB, cC, k, a0, a1, ap, U int32
	var f, cD, cE, a2, cF, i, cG, z, aq, cH, a3, a4, a5, ar, cI, a6 int32
	var cJ, V, as, A, cK, at, cL, cM, cN, cO, cP, B, cQ, cR, cS, cT int32
	var au, l, n, a7, cU, cV, cW, cX, cY, cZ, c0, C, c1, c2, a8, j int32
	var a9, c3, ba, bb, c4, c5, W, c6, bc, c7, c8, D, c9, da, db, E int32
	var X, dc, dd, bd, de, F, df, av, aw, ax, dg, dh, di, be, bf, bg int32
	var dj, dk, dl, Y, Z, aa, ab, dm, dn, do, dp, dq, dr, G, ds, dt int32
	var du, bh, dv, ay, dw, bi, az, aA, ac, aB, dx, bj, aC, bk, bl, dy int32
	var bm, dz, dA, dB, dC, dD, bn, dE, dF, aD, bo, dG, dH, dI, dJ, dK int32
	var dL, dM, bp, dN, dO, ad, dP, aE, aF, dQ, bq, dR, dS, dT, dU, dV int32
	var dW, dX, dY, br, dZ, d0, d1, d2, d3, ae, af, ag, ah, ai, d4, d5 int32
	var d6, d7, d8, d9, H, ea, eb, ec int32
	var ed, ee, ef, bs, bt, aG int64
	aj = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	c = l0
	p = l1
	q = l2
	aH = aj
	I = aj
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	r = aj
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	s = aH
m:
	bN = m.G1
	if s != 0 {
		goto n
	}
	aI = 1
o:
	if aI != 0 {
		goto p
	}
	a3 = p
	a4 = q
	a5 = s
	ar = I
q:
	cI = m.G1
	if cI == 0 {
		goto r
	}
	V = a3
	as = a4
	A = a5
s:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
	ay = as
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	bi = A
w:
	az = V
	aA = ay
	ac = bi
	aB = ar
e:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	bj = az
	aC = aA
	bk = ac
	bl = aB
y:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(r == 3) != 0 {
		goto z
	}
A:
	d3 = m.G1
	if d3 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bz
	p = bD
	q = bA
	aH = bB
	I = bC
	goto i
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ai
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ah
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	m.StepsLeft = b
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	r = bK
	goto k
l:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.B2i32(bM != 1)
	goto m
n:
	aI = bN
	goto o
p:
	bO = m.G1
	aJ = 0
	if base.B2i32(bO == aJ)|base.B2i32(r == aJ) != 0 {
		goto C
	}
	e = I
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	ap = p
	U = q
	f = s
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
	i = ap
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	a3 = i
	a4 = U
	a5 = f
	ar = e
	goto q
C:
	J = 0
	bP = m.G1
	if bP == 2 {
		goto J
	}
	h = J
	d = 16
	g = 17107668
	aK = J
K:
	bY = m.G1
	if bY == 2 {
		goto L
	}
	t = J
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	aM = J
	u = aK
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	v = u
Q:
	b7 = m.G1
	aN = 0
	if base.B2i32(b7 == aN)|base.B2i32(t == aN) != 0 {
		goto R
	}
	w = g
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	x = w
	y = v
f:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(t == 1) != 0 {
		goto U
	}
	L = x
V:
	cf = m.G1
	if cf != 0 {
		goto W
	}
	N = L + 16
X:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(t == 2) != 0 {
		goto Y
	}
	al = d
Z:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
ab:
	aS = N
	aT = al
	am = L
	aU = y
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
	aV = aS
	aW = aT
	aX = am
	aY = aU
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	an = aV
ag:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(t == 3) != 0 {
		goto ah
	}
ai:
	cp = m.G1
	if cp == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		ae = p
		af = q
		ag = s
		ah = I
		ai = 0
		goto a
	}
	e = ao
	goto D
J:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	h = bU
	d = bV
	g = bW
	aK = bX
	goto K
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = S
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(T))) = O
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	ao = 0
	goto d
L:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	t = b4
	goto M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aM = base.B2i32(aL&2 == 0)
	u = aL
	goto O
P:
	if aM != 0 {
		x = g
		y = u
		goto f
	}
	if u&1 == 0 {
		aV = h
		aW = d
		aX = g
		aY = u
		goto ae
	}
	ak = d + 16
	if 320 < uint32(ak) {
		x = g
		y = ak
		goto f
	}
	v = ak
	goto Q
R:
	aO = 0
	m.StepsLeft = b - 1
	b8 = Fn1446(m, h, 2, aO, g, v)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		O = h
		P = d
		Q = g
		R = v
		S = aO
		goto b
	}
	w = b8
	goto S
T:
	cb = base.B2i32(d == 0)
	if d == 0 {
		aS = cb
		aT = d
		am = w
		aU = v
		goto ac
	}
	base.MemoryFill(m, w+16, int32(0), d)
	ao = w
	goto d
U:
	aP = 0
	m.StepsLeft = b - 1
	cd = Fn1446(m, h, aP, aP, x, 20)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ce = m.G1
	if ce == aQ {
		O = h
		P = d
		Q = x
		R = y
		S = aQ
		goto b
	}
	L = cd
	goto V
W:
	N = h
	goto X
Y:
	aR = 1
	m.StepsLeft = b - 1
	ch = Fn1441(m, aR, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aR {
		O = N
		P = d
		Q = L
		R = y
		S = 2
		goto b
	}
	al = ch
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	goto ab
ad:
	ao = am
	goto d
af:
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	an = cm
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, an, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		O = an
		P = aW
		Q = aX
		R = aY
		S = 3
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aZ = e + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cB&2 == 0 {
		goto ak
	}
	k = aZ
al:
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	ed = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ee
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = a0 << 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1
	ap = a0
	U = a1
	f = k
	goto F
ak:
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	k = cC
	goto al
G:
	m.StepsLeft = b - 1
	cE = Fn1544(m, U, 4)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cF = m.G1
	if cF == a2 {
		ae = ap
		af = U
		ag = f
		ah = e
		ai = a2
		goto a
	}
	i = cE
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741824 <= uint32(z) {
		bj = i
		aC = z
		bk = f
		bl = e
		goto y
	}
	if z == 0 {
		az = i
		aA = z
		ac = f
		aB = e
		goto e
	}
	aq = z << 2
	if aq == 0 {
		az = i
		aA = aq
		ac = f
		aB = e
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, i, cH, aq)
	m.StepsLeft = b
	return f
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = cJ
	as = a6
	A = a6 << 1
	goto s
t:
	at = 0
	cL = m.G1
	if cL == 2 {
		goto am
	}
	au = V
	l = A
	n = 4
	a7 = at
	bs = 0
an:
	cU = m.G1
	if cU == 2 {
		goto ao
	}
	C = at
ap:
	c1 = m.G1
	if c1 == 0 {
		goto aq
	}
	j = a7
	a9 = at
	aG = bs
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	W = au
at:
	c6 = m.G1
	bc = 0
	if base.B2i32(c6 == bc)|base.B2i32(C == bc) != 0 {
		goto au
	}
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	D = W
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	E = l
	X = n
az:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(C == 1) != 0 {
		goto aA
	}
	F = X
aB:
	df = m.G1
	if df == 0 {
		goto aC
	}
	av = D
	aw = E
	ax = F
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(C == 2) != 0 {
		goto aE
	}
aF:
	di = m.G1
	if di == 0 {
		goto aG
	}
	be = av
	bf = aw
	bg = ax
aH:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(C == 3) != 0 {
		goto aI
	}
aJ:
	dl = m.G1
	if dl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dv = m.G1
	if dv == 1 {
		ae = V
		af = as
		ag = A
		ah = ar
		ai = 2
		goto a
	}
	ay = bh
	goto u
am:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ef = *(*int64)(unsafe.Add(a, uint32(B)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	au = cQ
	l = cT
	n = cR
	a7 = cS
	bs = ef
	goto an
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ab
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aG
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	bh = 0
	goto g
ao:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	C = c0
	goto ap
aq:
	c2 = m.G0
	a8 = c2 - 16
	m.G0 = a8
	bt = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(n)
	j = a8
	a9 = base.B2i32(int64(uint64(bt)>>32) == 0)
	aG = bt
	goto ar
as:
	if a9 != 0 {
		D = au
		goto ax
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	if bb != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	W = ba
	goto at
aL:
	c4 = *(*int32)(unsafe.Add(a, uint32(bb+552)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+12))))
	if c5&32 != 0 {
		av = ba
		aw = l
		ax = n
		goto aD
	}
	goto aM
au:
	m.StepsLeft = b - 1
	Fn1433(m, W, 16781206, j)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		Y = W
		Z = l
		aa = n
		ab = 0
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	db = *(*int32)(unsafe.Add(a, uint32(da+552)))
	E = db
	X = base.I32_wrap_i64(aG)
	goto az
aA:
	m.StepsLeft = b - 1
	dd = Fn1473(m, E, D, X)
	a = m.M
	b = m.StepsLeft
	bd = 1
	de = m.G1
	if de == bd {
		Y = D
		Z = E
		aa = X
		ab = bd
		goto c
	}
	F = dd
	goto aB
aC:
	if F == 0 {
		be = D
		bf = E
		bg = F
		goto aH
	}
	m.G0 = j + 16
	bh = F
	goto g
aE:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		Y = av
		Z = aw
		aa = ax
		ab = 2
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		Y = be
		Z = bf
		aa = bg
		ab = 3
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	bi = c
	goto w
x:
	m.StepsLeft = b
	return ac
z:
	bm = 0
	dz = m.G1
	if dz == 2 {
		goto aN
	}
	aD = 4
	bo = bm
aO:
	dG = m.G1
	if dG == 2 {
		goto aP
	}
	bp = bm
aQ:
	dN = m.G1
	if dN == 0 {
		goto aR
	}
	aE = aD
	aF = bo
aS:
	dQ = m.G1
	bq = 0
	if base.B2i32(dQ == bq)|base.B2i32(bp == bq) != 0 {
		goto aT
	}
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
aW:
	d2 = m.G1
	if d2 == 1 {
		ae = bj
		af = aC
		ag = bk
		ah = bl
		ai = 3
		goto a
	}
	goto A
aN:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bn)))
	dF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aD = dE
	bo = dF
	goto aO
aX:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aE
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aF
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	goto aW
aP:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bp = dM
	goto aQ
aR:
	dO = m.G0
	ad = dO - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aC
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dP
	aF = ad
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16898163, aF)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, f, y, F, G int32
	var H, af, ag, ah, ai, aj, ak, al, e, am, an, I, J, r, l, s int32
	var ao, ap, aq, ar, K, z, c, d, as, L, at, au, t, av, aw, u int32
	var ax, ay, N, az, A, aA, v, aB, aC, n, aD, O, aE, aF, B, aG int32
	var P, C, aH, aI, w, aJ, Q, aK, aL, R, x, o, aM, aN, aO, D int32
	var aP, E, S, T, aQ, U, aR, aS, g, h, i, j, aT, aU, aV, aW int32
	var aX, aY, p, aZ, a0, a1 int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	y = l2
	F = q
	G = q
	H = q
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	e = q
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	r = F
	l = G
	s = H
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	z = f
	c = r
	d = s
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(e == L) != 0 {
		goto k
	}
	t = z
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	A = u
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	v = base.B2i32(A == 0)
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	n = v
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	B = c
v:
	aG = m.G1
	if aG == 0 {
		x = n
		o = B
		goto b
	}
	P = n
	C = B
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	w = P
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	R = C
A:
	x = w
	o = R
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	D = o
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	E = x
	S = D
	T = d
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = aa
	y = ab
	F = ac
	G = ae
	H = ad
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto f
g:
	an = m.G0
	I = an - 16
	m.G0 = I
	J = 2
	r = J
	l = I
	s = base.B2i32(uint32(J) <= uint32(f))
	goto h
i:
	if s != 0 {
		E = f
		S = r
		T = s
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(f != 1)
	if f != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ar
J:
	z = aq
	c = K
	d = ap
	goto j
I:
	K = r
	goto J
k:
	m.StepsLeft = b - 1
	at = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = z
		h = c
		i = d
		j = 0
		goto a
	}
	t = at
	goto l
m:
	if t != 0 {
		x = t
		o = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aw
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn2825(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	az = m.G1
	if az == N {
		g = u
		h = c
		i = d
		j = N
		goto a
	}
	A = ay
	goto p
q:
	v = A
	goto r
s:
	if v != 0 {
		P = v
		C = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aC
	goto t
u:
	O = 1
	m.StepsLeft = b - 1
	aE = Fn5050(m, d, n, O, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == O {
		g = n
		h = c
		i = d
		j = 2
		goto a
	}
	B = aE
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	w = aI
	goto y
z:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn2836(m, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = w
		h = C
		i = d
		j = 3
		goto a
	}
	R = aK
	goto A
B:
	m.StepsLeft = b - 1
	aN = Fn141(m, o, y, 87, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = x
		h = o
		i = d
		j = 4
		goto a
	}
	D = aN
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return D
F:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		g = E
		h = S
		i = T
		j = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, f, y, F, G int32
	var H, af, ag, ah, ai, aj, ak, al, e, am, an, I, J, r, l, s int32
	var ao, ap, aq, ar, K, z, c, d, as, L, at, au, t, av, aw, u int32
	var ax, ay, N, az, A, aA, v, aB, aC, n, aD, O, aE, aF, B, aG int32
	var P, C, aH, aI, w, aJ, Q, aK, aL, R, x, o, aM, aN, aO, D int32
	var aP, E, S, T, aQ, U, aR, aS, g, h, i, j, aT, aU, aV, aW int32
	var aX, aY, p, aZ, a0, a1 int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	y = l2
	F = q
	G = q
	H = q
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	e = q
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	r = F
	l = G
	s = H
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	z = f
	c = r
	d = s
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(e == L) != 0 {
		goto k
	}
	t = z
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	A = u
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	v = base.B2i32(A == 0)
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	n = v
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	B = c
v:
	aG = m.G1
	if aG == 0 {
		x = n
		o = B
		goto b
	}
	P = n
	C = B
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	w = P
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	R = C
A:
	x = w
	o = R
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	D = o
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	E = x
	S = D
	T = d
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = aa
	y = ab
	F = ac
	G = ae
	H = ad
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto f
g:
	an = m.G0
	I = an - 16
	m.G0 = I
	J = 2
	r = J
	l = I
	s = base.B2i32(uint32(J) <= uint32(f))
	goto h
i:
	if s != 0 {
		E = f
		S = r
		T = s
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(f != 1)
	if f != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ar
J:
	z = aq
	c = K
	d = ap
	goto j
I:
	K = r
	goto J
k:
	m.StepsLeft = b - 1
	at = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = z
		h = c
		i = d
		j = 0
		goto a
	}
	t = at
	goto l
m:
	if t != 0 {
		x = t
		o = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aw
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn2825(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	az = m.G1
	if az == N {
		g = u
		h = c
		i = d
		j = N
		goto a
	}
	A = ay
	goto p
q:
	v = A
	goto r
s:
	if v != 0 {
		P = v
		C = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aC
	goto t
u:
	O = 1
	m.StepsLeft = b - 1
	aE = Fn5050(m, d, n, O, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == O {
		g = n
		h = c
		i = d
		j = 2
		goto a
	}
	B = aE
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	w = aI
	goto y
z:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn2836(m, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = w
		h = C
		i = d
		j = 3
		goto a
	}
	R = aK
	goto A
B:
	m.StepsLeft = b - 1
	aN = Fn141(m, o, y, 88, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = x
		h = o
		i = d
		j = 4
		goto a
	}
	D = aN
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return D
F:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		g = E
		h = S
		i = T
		j = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, f, y, F, G int32
	var H, af, ag, ah, ai, aj, ak, al, e, am, an, I, J, r, l, s int32
	var ao, ap, aq, ar, K, z, c, d, as, L, at, au, t, av, aw, u int32
	var ax, ay, N, az, A, aA, v, aB, aC, n, aD, O, aE, aF, B, aG int32
	var P, C, aH, aI, w, aJ, Q, aK, aL, R, x, o, aM, aN, aO, D int32
	var aP, E, S, T, aQ, U, aR, aS, g, h, i, j, aT, aU, aV, aW int32
	var aX, aY, p, aZ, a0, a1 int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	y = l2
	F = q
	G = q
	H = q
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	e = q
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	r = F
	l = G
	s = H
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	z = f
	c = r
	d = s
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(e == L) != 0 {
		goto k
	}
	t = z
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	A = u
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	v = base.B2i32(A == 0)
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	n = v
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	B = c
v:
	aG = m.G1
	if aG == 0 {
		x = n
		o = B
		goto b
	}
	P = n
	C = B
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	w = P
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	R = C
A:
	x = w
	o = R
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	D = o
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	E = x
	S = D
	T = d
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = aa
	y = ab
	F = ac
	G = ae
	H = ad
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto f
g:
	an = m.G0
	I = an - 16
	m.G0 = I
	J = 2
	r = J
	l = I
	s = base.B2i32(uint32(J) <= uint32(f))
	goto h
i:
	if s != 0 {
		E = f
		S = r
		T = s
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(f != 1)
	if f != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ar
J:
	z = aq
	c = K
	d = ap
	goto j
I:
	K = r
	goto J
k:
	m.StepsLeft = b - 1
	at = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = z
		h = c
		i = d
		j = 0
		goto a
	}
	t = at
	goto l
m:
	if t != 0 {
		x = t
		o = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aw
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn2825(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	az = m.G1
	if az == N {
		g = u
		h = c
		i = d
		j = N
		goto a
	}
	A = ay
	goto p
q:
	v = A
	goto r
s:
	if v != 0 {
		P = v
		C = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aC
	goto t
u:
	O = 1
	m.StepsLeft = b - 1
	aE = Fn5050(m, d, n, O, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == O {
		g = n
		h = c
		i = d
		j = 2
		goto a
	}
	B = aE
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	w = aI
	goto y
z:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn2836(m, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = w
		h = C
		i = d
		j = 3
		goto a
	}
	R = aK
	goto A
B:
	m.StepsLeft = b - 1
	aN = Fn141(m, o, y, 89, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = x
		h = o
		i = d
		j = 4
		goto a
	}
	D = aN
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return D
F:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		g = E
		h = S
		i = T
		j = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, f, y, F, G int32
	var H, af, ag, ah, ai, aj, ak, al, e, am, an, I, J, r, l, s int32
	var ao, ap, aq, ar, K, z, c, d, as, L, at, au, t, av, aw, u int32
	var ax, ay, N, az, A, aA, v, aB, aC, n, aD, O, aE, aF, B, aG int32
	var P, C, aH, aI, w, aJ, Q, aK, aL, R, x, o, aM, aN, aO, D int32
	var aP, E, S, T, aQ, U, aR, aS, g, h, i, j, aT, aU, aV, aW int32
	var aX, aY, p, aZ, a0, a1 int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	y = l2
	F = q
	G = q
	H = q
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	e = q
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	r = F
	l = G
	s = H
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	z = f
	c = r
	d = s
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(e == L) != 0 {
		goto k
	}
	t = z
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	A = u
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	v = base.B2i32(A == 0)
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	n = v
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	B = c
v:
	aG = m.G1
	if aG == 0 {
		x = n
		o = B
		goto b
	}
	P = n
	C = B
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	w = P
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	R = C
A:
	x = w
	o = R
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	D = o
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	E = x
	S = D
	T = d
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = aa
	y = ab
	F = ac
	G = ae
	H = ad
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto f
g:
	an = m.G0
	I = an - 16
	m.G0 = I
	J = 2
	r = J
	l = I
	s = base.B2i32(uint32(J) <= uint32(f))
	goto h
i:
	if s != 0 {
		E = f
		S = r
		T = s
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(f != 1)
	if f != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ar
J:
	z = aq
	c = K
	d = ap
	goto j
I:
	K = r
	goto J
k:
	m.StepsLeft = b - 1
	at = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = z
		h = c
		i = d
		j = 0
		goto a
	}
	t = at
	goto l
m:
	if t != 0 {
		x = t
		o = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aw
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn2825(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	az = m.G1
	if az == N {
		g = u
		h = c
		i = d
		j = N
		goto a
	}
	A = ay
	goto p
q:
	v = A
	goto r
s:
	if v != 0 {
		P = v
		C = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aC
	goto t
u:
	O = 1
	m.StepsLeft = b - 1
	aE = Fn5050(m, d, n, O, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == O {
		g = n
		h = c
		i = d
		j = 2
		goto a
	}
	B = aE
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	w = aI
	goto y
z:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn2836(m, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = w
		h = C
		i = d
		j = 3
		goto a
	}
	R = aK
	goto A
B:
	m.StepsLeft = b - 1
	aN = Fn141(m, o, y, 90, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = x
		h = o
		i = d
		j = 4
		goto a
	}
	D = aN
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return D
F:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		g = E
		h = S
		i = T
		j = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, k, aa, ab, ac, ad, ae, f, y, F, G int32
	var H, af, ag, ah, ai, aj, ak, al, e, am, an, I, J, r, l, s int32
	var ao, ap, aq, ar, K, z, c, d, as, L, at, au, t, av, aw, u int32
	var ax, ay, N, az, A, aA, v, aB, aC, n, aD, O, aE, aF, B, aG int32
	var P, C, aH, aI, w, aJ, Q, aK, aL, R, x, o, aM, aN, aO, D int32
	var aP, E, S, T, aQ, U, aR, aS, g, h, i, j, aT, aU, aV, aW int32
	var aX, aY, p, aZ, a0, a1 int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	f = l0
	y = l2
	F = q
	G = q
	H = q
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	e = q
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	r = F
	l = G
	s = H
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	z = f
	c = r
	d = s
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(e == L) != 0 {
		goto k
	}
	t = z
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	A = u
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	v = base.B2i32(A == 0)
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	n = v
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	B = c
v:
	aG = m.G1
	if aG == 0 {
		x = n
		o = B
		goto b
	}
	P = n
	C = B
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	w = P
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	R = C
A:
	x = w
	o = R
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	D = o
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	E = x
	S = D
	T = d
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 5) != 0 {
		goto F
	}
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = aa
	y = ab
	F = ac
	G = ae
	H = ad
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto f
g:
	an = m.G0
	I = an - 16
	m.G0 = I
	J = 2
	r = J
	l = I
	s = base.B2i32(uint32(J) <= uint32(f))
	goto h
i:
	if s != 0 {
		E = f
		S = r
		T = s
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = base.B2i32(f != 1)
	if f != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ar
J:
	z = aq
	c = K
	d = ap
	goto j
I:
	K = r
	goto J
k:
	m.StepsLeft = b - 1
	at = Fn2825(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = z
		h = c
		i = d
		j = 0
		goto a
	}
	t = at
	goto l
m:
	if t != 0 {
		x = t
		o = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aw
	goto n
o:
	m.StepsLeft = b - 1
	ay = Fn2825(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	az = m.G1
	if az == N {
		g = u
		h = c
		i = d
		j = N
		goto a
	}
	A = ay
	goto p
q:
	v = A
	goto r
s:
	if v != 0 {
		P = v
		C = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aC
	goto t
u:
	O = 1
	m.StepsLeft = b - 1
	aE = Fn5050(m, d, n, O, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == O {
		g = n
		h = c
		i = d
		j = 2
		goto a
	}
	B = aE
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	w = aI
	goto y
z:
	Q = 0
	m.StepsLeft = b - 1
	aK = Fn2836(m, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = w
		h = C
		i = d
		j = 3
		goto a
	}
	R = aK
	goto A
B:
	m.StepsLeft = b - 1
	aN = Fn141(m, o, y, 86, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = x
		h = o
		i = d
		j = 4
		goto a
	}
	D = aN
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return D
F:
	U = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		g = E
		h = S
		i = T
		j = 5
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn134(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aX, aY, aZ, a0, a1, n, a2, a3, a4, a5, a6, c, J, K, L int32
	var ad, a7, a8, a9, ba, bb, bc, bd, e, be, bf, ae, o, bg, af, N int32
	var bh, bi, bj, bk, bl, ag, bm, bn, ah, ai, bo, bp, bq, br, bs, bt int32
	var bu, aj, bv, bw, bx, v, O, by, ak, bz, bA, P, bB, bC, bD, bE int32
	var bF, bG, bH, al, bI, bJ, bK, am, bL, d, bM, bN, bO, w, x, bP int32
	var an, bQ, ao, bR, p, bS, ap, q, aq, r, ar, as, at, y, bT, z int32
	var bU, bV, bW, bX, bY, A, bZ, b0, b1, b2, Q, au, av, aw, b3, b4 int32
	var b5, b6, b7, b8, b9, R, ca, cb, S, cc, B, C, T, D, cd, ax int32
	var ce, cf, E, cg, ch, ay, az, ci, cj, aA, ck, aB, aC, cl, aD, aE int32
	var cm, cn, co, cp, cq, cr, F, cs, ct, cu, aF, cv, s, cw, cx, cy int32
	var aG, cz, cA, k, cB, aH, aI, cC, cD, cE, cF, cG, U, cH, cI, cJ int32
	var G, V, aJ, cK, cL, cM, cN, cO, cP, cQ, aK, cR, cS, W, cT, aL int32
	var aM, cU, cV, aN, cW, cX, cY, cZ, c0, c1, c2, X, c3, c4, c5, aO int32
	var c6, t, c7, c8, aP, c9, da, H, db, aQ, dc, dd, de, df, dg, Y int32
	var dh, di, dj, I, Z, aR, dk, dl, dm, dn, do, dp, dq, aS, dr, ds int32
	var aa, dt, aT, aU, du, dv, aV, dw, dx, dy, dz, dA, dB, dC, ab, dD int32
	var dE, dF, aW, dG, ac, dH, dI, dJ, dK, f, g, h, i, j, dL, dM int32
	var dN, dO, dP, dQ, u, dR, dS, dT int32
	_ = dI
	l = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	c = l0
	J = l
	K = l
	L = l
	ad = l
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	e = l
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	o = ad
n:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(e == af) != 0 {
		goto o
	}
	d = L
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	w = J
	x = K
r:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	p = w
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	y = x
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	s = y
x:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	aG = p
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
	k = aG
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	t = s
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
	H = c
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 6) != 0 {
		goto I
	}
	ac = k
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 7) != 0 {
		goto K
	}
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = a2
	J = a6
	K = a3
	L = a5
	ad = a4
	goto j
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = j
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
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
	e = bd
	goto l
m:
	bf = m.G0
	ae = bf - 16
	m.G0 = ae
	o = ae
	goto n
o:
	N = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	ah = N
	ai = N
O:
	bo = m.G1
	if bo == 2 {
		goto P
	}
	aj = N
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	v = ah
	O = ai
S:
	by = m.G1
	ak = 0
	if base.B2i32(by == ak)|base.B2i32(aj == ak) != 0 {
		goto T
	}
	P = v
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		f = c
		g = J
		h = K
		i = L
		j = 0
		goto a
	}
	d = am
	goto p
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bm
	ai = bn
	goto O
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = O
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	am = 0
	goto c
P:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aj = bu
	goto Q
R:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	v = bx
	O = bw
	goto S
T:
	m.StepsLeft = b - 1
	bz = Fn1440(m, v, O, 8, 48)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto W
	}
	P = bz
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 2
	am = P
	goto c
q:
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	w = bO
	x = bN
	goto r
s:
	an = 0
	m.StepsLeft = b - 1
	bQ = Fn5050(m, w, x, an, an)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bR = m.G1
	if bR == ao {
		f = c
		g = w
		h = x
		i = d
		j = ao
		goto a
	}
	p = bQ
	goto t
u:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	q = c + 4
b:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if aq != 0 {
		goto X
	}
Y:
	at = 0
Z:
	y = at
	goto v
d:
	switch c {
	case 0:
		q = 17863916
		goto b
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	ap = 17865128
ad:
	q = ap
	goto b
ab:
	q = 17863912
	goto b
aa:
	q = 17863908
	goto b
ac:
	ap = 17863836
	goto ad
X:
	r = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(r&3 == 0)&base.B2i32(ar&8223 == 8194) != 0 {
		goto af
	}
	if ar&31 != 28 {
		at = r
		goto Z
	}
af:
	as = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if as != 0 {
		r = as
		goto ae
	}
	goto Y
w:
	z = 0
	bU = m.G1
	if bU == 2 {
		goto ag
	}
	Q = y
	au = z
	av = z
	aw = z
ah:
	b3 = m.G1
	if b3 == 2 {
		goto ai
	}
	R = z
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	B = Q
	C = au
	T = av
	D = aw
al:
	cd = m.G1
	ax = 0
	if base.B2i32(cd == ax)|base.B2i32(R == ax) != 0 {
		goto am
	}
	E = B
an:
	cg = m.G1
	ch = m.G1
	if ch != 0 {
		goto ao
	}
	ay = base.B2i32(E == 2)
ap:
	if ay != 0 {
		goto aq
	}
	az = 1
ar:
	if az != 0 {
		goto as
	}
	aC = C
at:
	cl = m.G1
	if cl == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		f = c
		g = p
		h = y
		i = d
		j = 2
		goto a
	}
	s = aF
	goto x
ag:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Q = bZ
	au = b2
	av = b0
	aw = b1
	goto ah
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aE
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aF = 0
	goto e
ai:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	R = b9
	goto aj
ak:
	cb = m.G0
	S = cb - 16
	m.G0 = S
	m.StepsLeft = b - 1
	cc = Fn2805(m, Q)
	a = m.M
	b = m.StepsLeft
	B = cc
	C = 2
	T = S
	D = S + 15
	goto al
am:
	m.StepsLeft = b - 1
	ce = Fn4764(m, B, D, 2766)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aD = B
		aE = 0
		goto f
	}
	E = ce
	goto an
ao:
	ay = D
	goto ap
aq:
	az = cg
	goto ar
as:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
	aB = C
aw:
	aC = aB
	goto at
av:
	m.StepsLeft = b - 1
	cj = Fn4014(m, E)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ck = m.G1
	if ck == aA {
		aD = E
		aE = aA
		goto f
	}
	aB = cj
	goto aw
au:
	m.G0 = T + 16
	aF = aC
	goto e
y:
	m.StepsLeft = b - 1
	cx = Fn1661(m, d, p, s)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = c
		g = p
		h = s
		i = d
		j = 3
		goto a
	}
	aG = cx
	goto z
A:
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
	k = cA
	goto B
C:
	aH = 2
	aI = 0
	cC = m.G1
	if cC == aH {
		goto ax
	}
	G = 16897332
	V = aH
	aJ = aI
ay:
	cK = m.G1
	if cK == 2 {
		goto az
	}
	aK = aI
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	W = aJ
aC:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(aK == aL) != 0 {
		goto aD
	}
	aN = G
aE:
	cW = m.G1
	if cW == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		f = c
		g = k
		h = s
		i = d
		j = 4
		goto a
	}
	t = aO
	goto D
ax:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	cI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	G = cH
	V = cI
	aJ = cJ
	goto ay
aG:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(X))) = G
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	aO = 0
	goto g
az:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aK = cQ
	goto aA
aB:
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	W = cS
	goto aC
aD:
	aM = 0
	m.StepsLeft = b - 1
	cU = Fn4007(m, W, G, V, aM)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aG
	}
	aN = cU
	goto aE
aF:
	aO = aN
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	goto F
G:
	aP = 1
	m.StepsLeft = b - 1
	c9 = Fn5050(m, c, k, aP, o)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aP {
		f = c
		g = k
		h = t
		i = d
		j = 5
		goto a
	}
	H = c9
	goto H
I:
	aQ = 0
	dc = m.G1
	if dc == 2 {
		goto aH
	}
	I = 16780976
	Z = 3
	aR = aQ
aI:
	dk = m.G1
	if dk == 2 {
		goto aJ
	}
	aS = aQ
aK:
	dr = m.G1
	if dr == 0 {
		goto aL
	}
	aa = aR
aM:
	dt = m.G1
	aT = 0
	if base.B2i32(dt == aT)|base.B2i32(aS == aT) != 0 {
		goto aN
	}
	aV = I
aO:
	dw = m.G1
	if dw == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		f = H
		g = k
		h = t
		i = d
		j = 6
		goto a
	}
	ac = aW
	goto J
aH:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	di = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	I = dh
	Z = di
	aR = dj
	goto aI
aQ:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = I
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	aW = 0
	goto h
aJ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aS = dq
	goto aK
aL:
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = ds
	goto aM
aN:
	aU = 1
	m.StepsLeft = b - 1
	du = Fn4007(m, aa, I, Z, aU)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aU {
		goto aQ
	}
	aV = du
	goto aO
aP:
	aW = aV
	goto h
K:
	m.StepsLeft = b - 1
	dI = Fn1661(m, d, ac, H)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = H
		g = ac
		h = t
		i = d
		j = 7
		goto a
	}
	goto L
M:
	m.G0 = o + 16
	m.StepsLeft = b
	return d
}
func Fn229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, i int32
	var z, L, N, O, P, Q, R, aL, aM, aN, aO, aP, aQ, aR, A, aS int32
	var S, T, U, j, B, V, C, g, s, aT, D, W, aU, aV, aW, X int32
	var Y, aX, t, E, aY, Z, aZ, a0, c, a1, u, a2, aa, k, a3, ab int32
	var a4, a5, a6, ac, a7, v, a8, w, a9, ba, bb, bc, bd, l, be, bf int32
	var bg, bh, bi, n, o, ad, ae, af, bj, bk, bl, bm, bn, bo, bp, F int32
	var bq, br, ag, x, y, p, bs, ah, bt, ai, bu, bv, q, bw, G, bx int32
	var by, H, bz, bA, aj, I, bB, ak, al, am, bC, an, ao, ap, bD, bE int32
	var bF, bG, bH, bI, r, bJ, bK, bL, aq, ar, bM, J, bN, as, h, bO int32
	var K, bP, at, au, bQ, av, aw, ax, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	f = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	i = l0
	z = l1
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	A = f
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	T = O
	U = P
	j = Q
	B = R
k:
	V = L
	C = N
	g = T
	s = U
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto m
	}
	t = V
	E = C
n:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(A == Z) != 0 {
		goto o
	}
	c = t
p:
	a1 = m.G1
	if a1 != 0 {
		goto q
	}
	u = base.B2i32(c == 0)
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	v = u
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
	J = v
v:
	bN = m.G1
	if J != 0 {
		goto w
	}
	as = 1
x:
	if as == 0 {
		au = c
		goto y
	}
	h = J
a:
	bO = m.G1
	if bO == 0 {
		goto z
	}
	K = c
b:
	bP = m.G1
	if bP != 0 {
		goto A
	}
	at = 2
B:
	au = at
y:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 32
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aD
	z = aK
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	goto g
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 32
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	A = aR
	goto i
j:
	S = 0
	T = S
	U = S
	j = i + 8
	B = i + 16
	goto k
m:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D&8192 == 0 {
		goto D
	}
	aV = base.B2i32(uint32(int32(uint32(D)>>15)&127) <= uint32(g))
	if uint32(int32(uint32(D)>>15)&127) <= uint32(g) {
		K = j
		goto b
	}
	X = j
	Y = aV
E:
	aX = *(*int32)(unsafe.Add(a, uint32(X+s)))
	t = aX
	E = Y
	goto n
F:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	X = aW
	Y = C
	goto E
D:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = base.B2i32(g < W)
	if g < W {
		goto F
	}
	K = aU
	goto b
o:
	m.StepsLeft = b - 1
	aZ = Fn2847(m, t, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		av = t
		aw = E
		ax = 0
		goto c
	}
	c = aZ
	goto p
q:
	u = E
	goto r
s:
	if u != 0 {
		h = u
		goto a
	}
	aa = c & 3
	if aa != 0 {
		h = aa
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(k&31 != 7)
	if k&31 != 7 {
		h = a3
		goto a
	}
	if k&8192 == 0 {
		goto G
	}
	a6 = base.B2i32(k&4128768 == 0)
	if k&4128768 == 0 {
		h = a6
		goto a
	}
	ac = c + 8
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	v = a7
	goto t
G:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a4 = base.B2i32(ab <= 1)
	if ab <= 1 {
		h = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = a5
	goto H
u:
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	n = v
	o = z
	ad = w
	ae = w
	af = w
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	F = w
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	x = ad
	y = ae
	p = af
N:
	bs = m.G1
	if y != 0 {
		goto O
	}
	ah = 1
P:
	if ah != 0 {
		goto Q
	}
	am = x
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bM = m.G1
	if bM == ar {
		av = c
		aw = v
		ax = ar
		goto c
	}
	J = aq
	goto v
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = be
	o = bi
	ad = bf
	ae = bg
	af = bh
	goto J
e:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ap
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	aq = 0
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	F = bp
	goto L
M:
	br = m.G0
	ag = br - 16
	m.G0 = ag
	x = 6
	y = base.B2i32(n == o)
	p = ag
	goto N
O:
	ah = bs
	goto P
Q:
	bt = m.G1
	ai = 0
	if base.B2i32(bt == ai)|base.B2i32(F == ai) != 0 {
		goto T
	}
	q = x
U:
	bw = m.G1
	if bw != 0 {
		goto V
	}
	G = base.B2i32(q != 10)
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(F == 1) != 0 {
		goto Z
	}
	aj = q
aa:
	I = aj
ab:
	bB = m.G1
	if bB != 0 {
		goto ac
	}
	if I&-3 != 0 {
		goto ad
	}
	ak = 0
ae:
	al = ak
af:
	am = al
	goto R
T:
	m.StepsLeft = b - 1
	bu = Fn4917(m, n, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		an = x
		ao = y
		ap = 0
		goto e
	}
	q = bu
	goto U
V:
	G = y
	goto W
X:
	if G != 0 {
		I = q
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	goto Y
Z:
	H = 1
	m.StepsLeft = b - 1
	bz = Fn5050(m, n, 140, H, p)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == H {
		an = q
		ao = G
		ap = H
		goto e
	}
	aj = bz
	goto aa
ac:
	al = I
	goto af
ad:
	ak = 6
	goto ae
S:
	m.G0 = p + 16
	aq = am
	goto d
w:
	as = bN
	goto x
z:
	V = c
	C = h
	g = g + 1
	s = s + 4
	goto l
A:
	at = K
	goto B
C:
	m.StepsLeft = b
	return au
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, af, ag, ah, ai, aj, b, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, h, i, r, z, A, B, C, D, E, F, G, av, aw, ax int32
	var ay, az, aA, aB, H, aC, g, aD, I, J, K, L, l, n, s, f int32
	var N, j, O, P, aE, Q, R, S, T, U, aF, V, aG, W, X, Y int32
	var Z, aH, k, aI, aJ, aa, ab, aK, t, u, v, w, x, o, p, aL int32
	var ac, aM, aN, y, aO, ad, aP, ae, q, aQ, aR, aS, aT, aU, aV, aW int32
	var c, aX, aY, aZ int32
	e = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	h = l0
	i = l1
	r = l2
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	H = e
f:
	aC = m.G1
	if aC != 0 {
		goto g
	}
	g = 6
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	K = r
	L = B
	l = D
	n = E
	s = F
j:
	f = K
	N = z
	j = L
	O = C
	P = G
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aE = m.G1
	if aE == 0 {
		goto l
	}
	v = f
	w = N
	x = j
	o = O
	p = P
m:
	aL = m.G1
	ac = 0
	if base.B2i32(aL == ac)|base.B2i32(H == ac) != 0 {
		goto n
	}
	y = w
o:
	aO = m.G1
	if y != 0 {
		goto p
	}
	ad = 1
q:
	if ad == 0 {
		f = v
		N = y
		j = x
		O = o
		P = p
		goto k
	}
	aP = m.G1
	if aP != 0 {
		goto r
	}
	ae = 0
s:
	q = ae
a:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 44
	aj = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = ak
	i = au
	r = al
	z = am
	A = an
	B = ao
	C = ap
	D = aq
	E = ar
	F = as
	G = at
	goto d
u:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 44
	m.StepsLeft = d
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto f
g:
	g = A
	goto h
i:
	if r != 0 {
		q = g
		goto a
	}
	I = 8
	J = 0
	K = J
	L = J
	l = i + I
	n = h + I
	s = i + 16
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = Q & 8192
	if R == 0 {
		goto v
	}
	T = int32(uint32(Q)>>15) & 127
	if uint32(T) <= uint32(f) {
		q = g
		goto a
	}
	U = T
w:
	if U != 0 {
		goto x
	}
	W = 2
y:
	X = 2
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y & 8192
	if Z != 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	k = aH
A:
	if k == 0 {
		t = k
		u = X
		goto b
	}
	aI = base.B2i32(k <= f)
	if k <= f {
		t = aI
		u = X
		goto b
	}
	if Z != 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = aJ
C:
	ab = aa + j
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = ab
	u = aK
b:
	v = f + 1
	w = t
	x = j + 4
	o = u
	p = W
	goto m
v:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if f < S {
		U = S
		goto w
	}
	q = g
	goto a
x:
	if R != 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	V = aF
E:
	aG = *(*int32)(unsafe.Add(a, uint32(V+j)))
	W = aG
	goto y
D:
	V = n
	goto E
z:
	k = int32(uint32(Y)>>15) & 127
	goto A
B:
	aa = l
	goto C
n:
	m.StepsLeft = d - 1
	aM = Fn2801(m, p, o)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto u
	}
	y = aM
	goto o
p:
	ad = aO
	goto q
r:
	ae = g
	goto s
t:
	m.StepsLeft = d
	return q
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, x, j, h int32
	var k, F, l, ai, aj, ak, al, am, an, ao, i, ap, n, aq, ar, o int32
	var as, G, at, au, H, d, av, y, I, J, K, aw, L, c, e, z int32
	var ax, A, ay, az, p, aA, aB, aC, N, q, aD, aE, aF, aG, B, O int32
	var aH, P, Q, C, aI, R, aJ, S, aK, aL, aM, aN, aO, aP, aQ, T int32
	var aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, D, a0, V, a1, a2, a3 int32
	var a4, a5, a6, a7, W, a8, a9, ba, bb, bc, bd, be, bf, r, s, t int32
	var u, v, w, bg, bh, bi, bj, bk, bl, g, bm, bn, bo int32
	E = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	x = l0
	j = l1
	h = l2
	k = l3
	F = l4
	l = E
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	i = E
f:
	ap = m.G1
	if ap != 0 {
		goto g
	}
	n = base.B2i32(h < 2)
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	o = x
j:
	as = m.G1
	G = 0
	if base.B2i32(as == G)|base.B2i32(i == G) != 0 {
		goto k
	}
	H = o
l:
	d = H
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	c = h
	e = k
	z = n
o:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	p = l
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	q = z
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
b:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	Q = d
	C = c
x:
	aI = m.G1
	if C != 0 {
		goto y
	}
	R = 1
z:
	if R != 0 {
		goto A
	}
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = ac
	j = ah
	h = ad
	k = ae
	F = af
	l = ag
	goto d
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = w
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = ao
	goto f
g:
	n = F
	goto h
i:
	if n != 0 {
		d = x
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	o = ar
	goto j
k:
	m.StepsLeft = b - 1
	at = Fn172(m, o, h, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = o
		s = h
		t = k
		u = n
		v = l
		w = 0
		goto a
	}
	H = at
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = 0
	K = base.B2i32(I&8192 == J)
	if K == J {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y+8)))
	L = aw
E:
	c = y
	e = L
	z = K
	goto o
D:
	L = int32(uint32(I)>>15) & 127
	goto E
p:
	A = 1
	m.StepsLeft = b - 1
	ay = Fn184(m, c, A)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == A {
		r = d
		s = c
		t = e
		u = z
		v = l
		w = A
		goto a
	}
	p = ay
	goto q
r:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aB&32 != 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = aC
G:
	*(*int32)(unsafe.Add(a, uint32(N+e<<2))) = d
	q = base.B2i32(d == 0)
	goto s
F:
	N = c + 8
	goto G
t:
	if q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1499(m, p, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		r = d
		s = c
		t = e
		u = q
		v = p
		w = 2
		goto a
	}
	goto b
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&8192 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e + 1
I:
	O = j + 4
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aH - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = B
	C = P
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = e<<15 + 32768 | B&-4161537
	goto I
y:
	R = aI
	goto z
A:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	be = m.G1
	if be == 0 {
		goto L
	}
	goto B
J:
	S = 0
	aK = m.G1
	if aK == 2 {
		goto M
	}
	T = S
N:
	aR = m.G1
	if aR == 2 {
		goto O
	}
	U = S
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	D = T
R:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(U == V) != 0 {
		goto S
	}
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
V:
	bd = m.G1
	if bd == 1 {
		r = Q
		s = C
		t = e
		u = q
		v = p
		w = 3
		goto a
	}
	goto K
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	T = aQ
	goto N
W:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + W
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + W
	goto V
O:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto P
Q:
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	D = aZ
	goto R
S:
	m.StepsLeft = b - 1
	Fn5134(m, D, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b
	return 2
}
func Fn608(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, W, X, Y, Z, aa, n, ab, ac, ad, ae, b, F, g, G, af int32
	var ag, ah, ai, aj, ak, al, o, am, an, H, p, i, ao, I, J, ap int32
	var K, aq, L, ar, N, f, as, v, at, au, w, av, x, q, j, aw int32
	var O, ax, ay, r, az, aA, P, aB, d, e, aC, aD, Q, aE, h, aF int32
	var y, aG, R, aH, S, T, s, k, t, aI, z, U, V, aJ, aK, A int32
	var aL, aM, aN, B, C, D, E, aO, aP, aQ, aR, aS, aT, u, aU, aV int32
	var aW int32
	l = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	b = l0
	F = l
	g = l
	G = l
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	o = l
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	p = F
	i = G
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	q = p
	j = g
k:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(o == O) != 0 {
		goto l
	}
	r = q
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	d = r
	e = j
a:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	h = e
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	S = b
	T = d
r:
	s = S
	k = T
	t = h
b:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	z = s
	U = k
	V = t
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	A = z
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = ab
	F = ae
	g = ac
	G = ad
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = c
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto g
h:
	an = m.G0
	H = an - 16
	m.G0 = H
	p = base.B2i32(b == 0)
	i = H
	goto i
j:
	if p != 0 {
		d = p
		e = g
		goto a
	}
	I = b & 3
	if I != 0 {
		d = I
		e = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = base.B2i32(J&31 != 12)
	if J&31 != 12 {
		d = ap
		e = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aq = base.B2i32(2 < uint32(K-1))
	if 2 < uint32(K-1) {
		d = aq
		e = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ar = base.B2i32(L != 17109184)
	if L != 17109184 {
		d = ar
		e = g
		goto a
	}
	N = 0
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if f != 0 {
		goto z
	}
	v = N
A:
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	if v < at {
		goto B
	}
	w = N
C:
	av = base.B2i32(w != f)
	if w != f {
		d = f
		e = av
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if x != 0 {
		s = b
		k = f
		t = x
		goto b
	}
	q = f
	j = x
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(f+68)))
	v = as & 16777215
	goto A
B:
	au = *(*int32)(unsafe.Add(a, uint32(v*12)+uint32(_consts[13])))
	w = au
	goto C
l:
	m.StepsLeft = c - 1
	ax = Fn603(m, q)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		B = b
		C = q
		D = j
		E = 0
		goto c
	}
	r = ax
	goto m
n:
	aA = base.B2i32(r < 0)
	if r < 0 {
		d = aA
		e = j
		goto a
	}
	P = b + 16
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	s = P
	k = aB
	t = j
	goto b
o:
	m.StepsLeft = c - 1
	aD = Fn609(m, b)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aE = m.G1
	if aE == Q {
		B = b
		C = d
		D = e
		E = Q
		goto c
	}
	h = aD
	goto p
q:
	if h < 0 {
		z = b
		U = d
		V = h
		goto t
	}
	y = h & 16777215
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	if aG <= y {
		s = y
		k = 0
		t = h
		goto b
	}
	R = y * 12
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	S = R + 17854060
	T = aH
	goto r
s:
	m.G0 = i + 16
	m.StepsLeft = c
	return k
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aK
	goto v
w:
	m.StepsLeft = c - 1
	Fn1016(m, A, 16923364, i)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = A
		C = U
		D = V
		E = 2
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, al, am, an, ao, q, ap, aq, ar, as, z, P, Q, A, at int32
	var au, av, aw, ax, ay, az, d, aA, aB, r, f, n, o, aC, R, B int32
	var aD, aE, aF, aG, aH, S, aI, aJ, s, T, aK, aL, aM, aN, aO, aP int32
	var aQ, U, aR, V, e, W, aS, aT, aU, X, aV, aW, C, aX, Y, aY int32
	var aZ, a0, a1, a2, a3, a4, Z, a5, a6, a7, aa, a8, c, a9, ba, ab int32
	var bb, t, bc, ac, bd, be, u, bf, v, g, bg, bh, D, E, bi, F int32
	var bj, bk, bl, bm, bn, G, bo, bp, bq, w, ad, ae, br, bs, bt, bu int32
	var bv, bw, bx, af, by, bz, H, I, J, bA, ag, bB, bC, ah, bD, bE int32
	var bF, bG, bH, bI, bJ, K, bK, bL, bM, ai, bN, h, bO, bP, bQ, bR int32
	var L, bS, N, bT, bU, x, bV, bW, bX, aj, bY, bZ, O, b0, b1, b2 int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, y, b9, ca, cb int32
	p = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	z = l0
	P = p
	Q = p
	A = p
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	d = p
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	f = z
	n = P
	o = Q
l:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(d == R) != 0 {
		goto m
	}
	c = A
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	t = n
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	v = f
	g = t
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	E = v
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	h = E
v:
	bO = m.G1
	if bO|h == 0 {
		aj = h
		goto w
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	L = h
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	N = L
b:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	x = N
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	aj = x
w:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	O = aj
G:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = ap
	P = as
	Q = aq
	A = ar
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	m.StepsLeft = b
	return 0
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto j
k:
	aB = m.G0
	r = aB - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	f = 0
	n = r + 12
	o = r
	goto l
m:
	B = 0
	aD = m.G1
	if aD == 2 {
		goto K
	}
	s = n
	T = B
L:
	aK = m.G1
	if aK == 2 {
		goto M
	}
	U = B
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	e = T
	W = B
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
R:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(U == X) != 0 {
		goto S
	}
	C = e
T:
	aX = m.G1
	if aX == 0 {
		goto U
	}
V:
	Y = C
W:
	aY = m.G1
	if aY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		i = f
		j = n
		k = A
		l = 0
		goto a
	}
	c = aa
	goto n
K:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	s = aI
	T = aJ
	goto L
Y:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = s
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	aa = 0
	goto c
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aQ
	goto N
O:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	e = V
	W = base.B2i32(V == 0)
	goto P
Q:
	if W != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 == 5 {
		Y = e
		goto W
	}
d:
	goto R
S:
	m.StepsLeft = b - 1
	aV = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto Y
	}
	C = aV
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	goto V
X:
	aa = Y
	goto c
o:
	m.StepsLeft = b - 1
	ba = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bb = m.G1
	if bb == ab {
		i = f
		j = n
		k = c
		l = ab
		goto a
	}
	t = ba
	goto p
q:
	if t < 0 {
		u = f
		goto e
	}
	ac = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	if bd <= ac {
		u = f
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac*12)+uint32(_consts[13])))
	u = be
e:
	bf = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = u
	g = base.B2i32(bf != 1)
	goto r
s:
	if g != 0 {
		N = v
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v+71))))
	D = bh & 1
	if D != 0 {
		N = D
		goto b
	}
	E = D
	goto t
u:
	F = 0
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	w = c
	ad = F
	ae = F
aa:
	br = m.G1
	if br == 2 {
		goto ab
	}
	af = F
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	I = ad
	J = ae
ae:
	bA = m.G1
	ag = 0
	if base.B2i32(bA == ag)|base.B2i32(af == ag) != 0 {
		goto af
	}
	ah = w
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		i = E
		j = g
		k = c
		l = 2
		goto a
	}
	h = ai
	goto v
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	w = bo
	ad = bq
	ae = bp
	goto aa
ai:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ai = 0
	goto f
ab:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	af = bx
	goto ac
ad:
	bz = m.G0
	H = bz - 16
	m.G0 = H
	I = H + 12
	J = H
	goto ae
af:
	m.StepsLeft = b - 1
	bB = Fn4059(m, w, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ai
	}
	ah = bB
	goto ag
ah:
	m.G0 = J + 16
	ai = ah
	goto f
x:
	m.StepsLeft = b - 1
	bQ = Fn605(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = h
		j = g
		k = c
		l = 3
		goto a
	}
	L = bQ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return L
A:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	x = bU
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16907135, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = x
		j = g
		k = c
		l = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bZ
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16903640, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = O
		j = g
		k = c
		l = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, br, d, n, Q, au int32
	var R, bs, bt, bu, bv, bw, bx, by, i, bz, B, bA, S, bB, bC, av int32
	var C, T, bD, aw, U, bE, bF, bG, bH, bI, V, bJ, bK, bL, W, X int32
	var ax, bM, bN, bO, bP, bQ, bR, bS, ay, bT, bU, D, Y, bV, az, bW int32
	var bX, aA, bY, bZ, b0, b1, b2, b3, b4, Z, b5, b6, b7, aB, b8, c int32
	var b9, aC, aD, aE, ca, cb, cc, E, j, aa, cd, aF, aG, F, G, ce int32
	var o, cf, cg, ch, ci, cj, p, ck, cl, cm, cn, co, H, q, aH, aI int32
	var aJ, cp, cq, cr, cs, ct, cu, cv, ab, cw, cx, aK, cy, cz, e, ac int32
	var cA, cB, cC, I, ad, cD, aL, aM, cE, cF, ae, cG, cH, cI, af, ag int32
	var ah, cJ, ai, cK, cL, cM, aN, aO, aP, aQ, cN, cO, cP, cQ, cR, cS int32
	var r, cT, cU, cV, aR, cW, cX, aS, aT, aU, cY, aV, aj, k, cZ, c0 int32
	var c1, c2, aW, J, s, c3, aX, c4, c5, c6, ak, aY, c7, aZ, K, c8 int32
	var al, c9, da, db, dc, dd, f, de, df, dg, dh, di, dj, dk, am, an int32
	var ao, t, a0, L, N, dl, dm, dn, do, dp, dq, dr, ap, ds, dt, g int32
	var a1, aq, O, du, a2, a3, dv, dw, u, dx, dy, dz, ar, as, dA, dB int32
	var a4, dC, a5, dD, a6, a7, a8, a9, dE, dF, dG, dH, dI, dJ, h, dK int32
	var dL, dM, ba, dN, bb, dO, bc, bd, at, be, bf, bg, dP, bh, dQ, dR int32
	var v, w, x, y, z, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	_ = cK
	P = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	d = l0
	n = l1
	Q = l2
	au = P
	R = P
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	i = P
l:
	bz = m.G1
	if bz != 0 {
		goto m
	}
	B = base.B2i32(2 <= uint32(d))
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	C = B
	T = R
p:
	bD = m.G1
	aw = 0
	if base.B2i32(bD == aw)|base.B2i32(i == aw) != 0 {
		goto q
	}
	c = n
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	E = d
	j = C
	aa = T
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	F = E
	G = aa
v:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	cX = m.G1
	if cX == 0 {
		aj = F
		k = G
		goto b
	}
	aS = F
	aT = G
y:
	if j != 0 {
		goto z
	}
	aU = 427
A:
	cY = m.G1
	if cY != 0 {
		goto B
	}
	aV = aU
C:
	aj = aS
	k = aV
b:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	J = aj
	s = j
E:
	c3 = m.G1
	if s != 0 {
		goto F
	}
	aX = 1
G:
	if aX != 0 {
		goto H
	}
	K = J
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	bb = K
K:
	dO = m.G1
	if dO == 0 {
		goto L
	}
	at = bb
	be = c
	bf = s
	bg = k
M:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bn
	n = br
	Q = bo
	au = bp
	R = bq
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = z
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	i = by
	goto l
m:
	B = au
	goto n
o:
	if B != 0 {
		at = d
		be = n
		bf = B
		bg = R
		goto M
	}
	S = 0
	bB = base.B2i32(d == S)
	if d == S {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	av = bC
R:
	C = av
	T = bB
	goto p
Q:
	av = S
	goto R
q:
	U = 0
	bE = m.G1
	if bE == 2 {
		goto S
	}
	W = 5
	X = U
	ax = U
T:
	bM = m.G1
	if bM == 2 {
		goto U
	}
	ay = U
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	D = W
	Y = ax
X:
	bV = m.G1
	az = 0
	if base.B2i32(bV == az)|base.B2i32(ay == az) != 0 {
		goto Y
	}
	aA = D
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		v = d
		w = n
		x = C
		y = T
		z = 0
		goto a
	}
	c = aB
	goto r
S:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	bK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = bJ
	X = bK
	ax = bL
	goto T
ab:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aB = 0
	goto c
U:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ay = bS
	goto V
W:
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	D = W<<12 | 26
	Y = bU
	goto X
Y:
	m.StepsLeft = b - 1
	bW = Fn1440(m, Y, X, D, 20)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ab
	}
	aA = bW
	goto Z
aa:
	aB = aA
	goto c
s:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	aD = c + 12
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = 10
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+aE)))
	m.StepsLeft = b - 1
	cc = Fn4896(m, cb)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(d != 1)
	j = base.B2i32(cc != aC)
	aa = aD
	goto t
u:
	if E != 0 {
		aS = E
		aT = aa
		goto y
	}
	aF = 425
	aG = base.B2i32(j == 0)
	if j == 0 {
		aj = aG
		k = aF
		goto b
	}
	F = aG
	G = aF
	goto v
w:
	o = 0
	cf = m.G1
	if cf == 2 {
		goto ac
	}
	H = 16857708
	q = o
	aH = o
	aI = o
	aJ = o
ad:
	cp = m.G1
	if cp == 2 {
		goto ae
	}
	ab = o
af:
	cw = m.G1
	if cw == 0 {
		goto ag
	}
	e = aH
	ac = aI
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
	I = ac
	ad = aJ
aj:
	cD = m.G1
	aL = 0
	if base.B2i32(cD == aL)|base.B2i32(ab == aL) != 0 {
		goto ak
	}
	ae = q
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
	af = H
	ag = ae
	ah = I
an:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ab == 1) != 0 {
		goto ao
	}
d:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
e:
	aR = 1
	cW = m.G1
	if cW == aR {
		v = F
		w = c
		x = j
		y = G
		z = aR
		goto a
	}
	goto x
ac:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = ck
	q = co
	aH = cl
	aI = cm
	aJ = cn
	goto ad
f:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aQ
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	goto e
ae:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ab = cv
	goto af
ag:
	cx = m.G0
	aK = cx - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	cy = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = aK
	ac = base.B2i32(cz == 2)
	goto ah
ai:
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	m.StepsLeft = b - 1
	cB = Fn5106(m, e+8)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = cB
	ad = cC
	goto aj
ak:
	aM = 0
	m.StepsLeft = b - 1
	cE = Fn1023(m, aM, I, ad, H, q)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aN = H
		aO = q
		aP = I
		aQ = aM
		goto f
	}
	ae = cE
	goto al
am:
	cH = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	cI = *(*int32)(unsafe.Add(a, _consts[15]))
	af = cH
	ag = cI
	ah = e + 12
	goto an
ao:
	ai = 1
	m.StepsLeft = b - 1
	cK = Fn5004(m, af, ag, ai, ah)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == ai {
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		goto f
	}
	goto d
ap:
	m.G0 = e + 16
	goto e
z:
	aU = 426
	goto A
B:
	aV = aT
	goto C
D:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+8)))
	m.StepsLeft = b - 1
	c2 = Fn4896(m, c1)
	a = m.M
	b = m.StepsLeft
	aW = 0
	J = aW
	s = base.B2i32(base.B2i32(c2 != 0) == aW)
	goto E
F:
	aX = c3
	goto G
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 2) != 0 {
		goto aq
	}
	ak = J
ar:
	if ak != 0 {
		goto as
	}
	aY = 0
at:
	c7 = m.G1
	if c7 != 0 {
		goto au
	}
	aZ = aY
av:
	K = aZ
	goto I
aq:
	m.StepsLeft = b - 1
	c5 = Fn2952(m)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		v = J
		w = c
		x = s
		y = k
		z = 2
		goto a
	}
	ak = c5
	goto ar
as:
	aY = 2
	goto at
au:
	aZ = ak
	goto av
J:
	al = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	am = Q
	an = k
	ao = c
	t = K
	a0 = al
	L = al
	N = 3073
ax:
	dl = m.G1
	if dl == 2 {
		goto ay
	}
	ap = al
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	aq = am
	O = a0
aB:
	du = m.G1
	a2 = 0
	if base.B2i32(du == a2)|base.B2i32(ap == a2) != 0 {
		goto aC
	}
	u = L
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	ar = aq
	as = N
aF:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ap == 1) != 0 {
		goto aG
	}
	a5 = t
aH:
	dD = m.G1
	if dD == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dN = m.G1
	if dN == 1 {
		v = K
		w = c
		x = s
		y = k
		z = 3
		goto a
	}
	bb = ba
	goto K
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	di = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = de
	an = dh
	ao = di
	t = dj
	a0 = dk
	L = dg
	N = df
	goto ax
h:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 28
	ba = 0
	goto g
ay:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ap = dr
	goto az
aA:
	dt = m.G0
	g = dt - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	a1 = t & 1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a1
	aq = a1
	O = g
	goto aB
aC:
	a3 = 0
	m.StepsLeft = b - 1
	dv = Fn2940(m, an, ao, a3, -1)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a6 = aq
		a7 = L
		a8 = N
		a9 = a3
		goto h
	}
	u = dv
	goto aD
aE:
	if t&2 != 0 {
		goto aJ
	}
aK:
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = O + 12
	as = dz
	goto aF
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dy | 65536
	goto aK
aG:
	m.StepsLeft = b - 1
	dB = Fn5061(m, 2859, ar, u, as)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dC = m.G1
	if dC == a4 {
		a6 = ar
		a7 = u
		a8 = as
		a9 = a4
		goto h
	}
	a5 = dB
	goto aH
aI:
	m.G0 = O + 32
	ba = a5
	goto g
L:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bc == 10 {
		goto aL
	}
	bd = bc
aM:
	m.StepsLeft = b
	return bd
aL:
	bd = 0
	goto aM
N:
	bh = 1
	m.StepsLeft = b - 1
	Fn4903(m, at, 0, bh)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bh {
		v = at
		w = be
		x = bf
		y = bg
		z = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, ab, h, n int32
	var w, ac, ad, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, a4, d, x int32
	var y, a5, a6, a7, ae, af, a8, a9, ba, bb, bc, F, bd, be, bf, z int32
	var G, ag, bg, bh, bi, bj, bk, bl, bm, ah, bn, bo, H, bp, ai, bq int32
	var br, aj, bs, bt, bu, bv, bw, bx, by, I, bz, bA, bB, ak, bC, al int32
	var j, bD, am, bE, an, o, bF, ao, bG, A, bH, bI, bJ, bK, bL, J int32
	var bM, bN, bO, c, ap, f, bP, bQ, bR, bS, bT, bU, bV, B, bW, aq int32
	var ar, e, bX, bY, bZ, as, K, at, L, N, b0, au, b1, b2, av, aw int32
	var b3, ax, ay, C, b4, b5, O, b6, P, b7, b8, az, Q, R, D, b9 int32
	var k, p, q, ca, cb, cc, S, T, U, V, cd, ce, cf, cg, ch, ci int32
	var W, cj, ck, cl, X, aA, cm, aB, Y, cn, co, cp, aC, cq, aD, cr int32
	var aE, E, r, cs, ct, cu, aF, aG, cv, cw, cx, aH, Z, cy, cz, cA int32
	var aI, aJ, cB, s, t, u, v, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK int32
	aa = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	ab = l0
	h = l1
	n = l2
	w = l3
	ac = l4
	ad = aa
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = aa
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	d = ab
	x = ac
	y = ad
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
o:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(i == ae) != 0 {
		goto p
	}
	al = x
q:
	j = al
e:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	o = n
s:
	bF = m.G1
	if o != 0 {
		goto t
	}
	ao = 1
u:
	if ao != 0 {
		goto v
	}
	Y = o
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	aC = Y
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	E = aC
	r = j
A:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto B
	}
	if E != 0 {
		aJ = r
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aF = base.B2i32(cu == 0)
D:
	if aF != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
	Z = d
H:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
	aI = r
J:
	aJ = aI
C:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = aP
	h = aU
	n = aQ
	w = aR
	ac = aS
	ad = aT
	goto i
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = v
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto k
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = a4
	x = 2
	y = a3
	goto m
n:
	switch n {
	case 0:
		j = x
		goto e
	case 1:
		goto L
	default:
	}
	goto o
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	j = a6
	goto e
p:
	af = 0
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	z = n
	G = w
	ag = af
N:
	bg = m.G1
	if bg == 2 {
		goto O
	}
	ah = af
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	H = ag
R:
	bp = m.G1
	ai = 0
	if base.B2i32(bp == ai)|base.B2i32(ah == ai) != 0 {
		goto S
	}
	aj = z
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		s = d
		t = n
		u = x
		v = 0
		goto a
	}
	al = ak
	goto q
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	be = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	z = bd
	G = be
	ag = bf
	goto N
V:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(I))) = z
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ak = 0
	goto f
O:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ah = bm
	goto P
Q:
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	H = bo
	goto R
S:
	m.StepsLeft = b - 1
	bq = Fn172(m, H, z, G)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto V
	}
	aj = bq
	goto T
U:
	ak = aj
	goto f
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&8192 != 0 {
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	an = bE
X:
	o = base.B2i32(an != y)
	goto s
W:
	an = int32(uint32(am)>>15) & 127
	goto X
t:
	ao = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto Y
	}
	aB = o
Z:
	Y = aB
	goto w
Y:
	A = 0
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	c = d
	ap = A
	f = A
ab:
	bP = m.G1
	if bP == 2 {
		goto ac
	}
	B = A
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	ar = A
	e = ap
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	L = e
	N = f
ah:
	b0 = m.G1
	au = 0
	if base.B2i32(b0 == au)|base.B2i32(B == au) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	av = L
	aw = N
al:
	b3 = m.G1
	if b3 != 0 {
		goto am
	}
	ax = c + 8
an:
	ay = aw
	C = ax
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	O = ay
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(B == 1) != 0 {
		goto ar
	}
	az = c
as:
	Q = az
	R = C
	D = O
g:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	k = Q
	p = R
	q = D
b:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(B == 2) != 0 {
		goto au
	}
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cm = m.G1
	if cm == aA {
		s = d
		t = o
		u = j
		v = aA
		goto a
	}
	aB = X
	goto Z
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = bM
	ap = bN
	f = bO
	goto ab
d:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = U
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	X = 0
	goto c
ac:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	B = bV
	goto ad
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq & 8192
	e = aq
	goto af
ag:
	if ar == 0 {
		goto ax
	}
	if e&4161536 != 0 {
		av = e
		aw = f
		goto al
	}
ay:
	if c == 0 {
		k = c
		p = e
		q = f
		goto b
	}
	if c&3 != 0 {
		k = c
		p = e
		q = f
		goto b
	}
	as = e & 31
	if as == 27 {
		k = c
		p = e
		q = f
		goto b
	}
	if e&2048 != 0 {
		k = c
		p = e
		q = f
		goto b
	}
	K = 2
	if as != 5 {
		Q = c
		R = e
		D = K
		goto g
	}
	at = base.B2i32(e&49152 == 0)
	if e&49152 == 0 {
		Q = c
		R = at
		D = K
		goto g
	}
	L = at
	N = K
	goto ah
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bY == 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ay = f
	C = bZ
	goto ao
ai:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		S = c
		T = L
		U = N
		V = 0
		goto d
	}
	goto aj
ak:
	X = 2
	goto c
am:
	ax = av
	goto an
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	O = b5
	goto aq
ar:
	P = 1
	m.StepsLeft = b - 1
	b7 = Fn188(m, c, P)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == P {
		S = c
		T = C
		U = O
		V = P
		goto d
	}
	az = b7
	goto as
at:
	X = D
	goto c
au:
	m.StepsLeft = b - 1
	Fn1119(m, k)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		S = k
		T = p
		U = q
		V = 2
		goto d
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	co = Fn183(m, d, j)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		s = d
		t = Y
		u = j
		v = 2
		goto a
	}
	aC = co
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&8192 != 0 {
		goto az
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aE = cr
aA:
	E = base.B2i32(aE != y)
	r = 2
	goto A
az:
	aE = int32(uint32(aD)>>15) & 127
	goto aA
B:
	aF = h
	goto D
E:
	aG = cs
	goto F
G:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 3) != 0 {
		goto aB
	}
	aH = d
aC:
	Z = aH
	goto H
aB:
	m.StepsLeft = b - 1
	cw = Fn205(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		s = d
		t = E
		u = r
		v = 3
		goto a
	}
	aH = cw
	goto aC
I:
	m.StepsLeft = b - 1
	cz = Fn5057(m, Z)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = Z
		t = E
		u = r
		v = 4
		goto a
	}
	aI = cz
	goto J
K:
	m.StepsLeft = b
	return aJ
}
func Fn838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ag, ah, ai, aj, ak, y, al, am, an, K, L, N, ao, ap, aq int32
	var ar, as, at, au, f, av, O, P, aw, ax, p, q, g, ay, az, aA int32
	var h, r, aB, Q, z, aC, aD, aE, aF, aG, A, aH, aI, aJ, B, C int32
	var s, aK, aL, aM, aN, aO, aP, aQ, D, aR, aS, R, aT, aU, t, aV int32
	var S, T, aW, aX, u, aY, aZ, U, a0, V, a1, W, X, a2, a3, a4 int32
	var a5, a6, a7, E, a8, a9, ba, Y, bb, v, bc, Z, bd, c, w, be int32
	var bf, bg, aa, ab, d, F, bh, bi, ac, bj, e, bk, i, bl, bm, bn int32
	var ad, ae, bo, bp, bq, G, br, j, bs, bt, bu, H, bv, af, bw, bx int32
	var I, by, bz, bA, k, l, n, o, bB, bC, bD, bE, bF, bG, J, bH int32
	var bI, bJ int32
	x = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	K = l0
	L = x
	N = x
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = x
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	p = K
	q = L
	g = N
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	h = p
	r = q
k:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(f == Q) != 0 {
		goto l
	}
	v = r
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	aa = h
	ab = v
o:
	d = aa
	F = ab
p:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	e = F
r:
	bk = m.G1
	if bk != 0 {
		goto s
	}
	i = base.B2i32(e == 0)
t:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto u
	}
	if i != 0 {
		af = d
		goto v
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	ad = base.B2i32(bn&8 == 0)
w:
	if ad != 0 {
		goto x
	}
	ae = 1
y:
	if ae != 0 {
		goto z
	}
	j = d
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	H = j
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	af = H
v:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	I = af
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = al
	L = an
	N = am
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto g
h:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = O + 24
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	p = ax
	q = O
	g = P
	goto i
j:
	if p != 0 {
		d = p
		F = q
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	h = az
	r = aA
	goto k
l:
	z = 0
	aC = m.G1
	if aC == 2 {
		goto J
	}
	B = r
	C = z
	s = 17109224
K:
	aK = m.G1
	if aK == 2 {
		goto L
	}
	D = z
M:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	R = z
O:
	aT = m.G1
	if aT == 0 {
		goto P
	}
	t = B
Q:
	aV = m.G1
	S = 0
	if base.B2i32(aV == S)|base.B2i32(D == S) != 0 {
		goto R
	}
S:
	aX = m.G1
	if aX == 0 {
		goto T
	}
	u = t
U:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(D == 1) != 0 {
		goto V
	}
	V = u
W:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		k = h
		l = r
		n = g
		o = 0
		goto a
	}
	v = Y
	goto m
J:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = aH
	C = aI
	s = aJ
	goto K
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	Y = 0
	goto b
L:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = aQ
	goto M
N:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
	R = base.B2i32(aS&2 == 0)
	goto O
P:
	if R != 0 {
		u = B
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aU
	goto Q
R:
	T = 0
	m.StepsLeft = b - 1
	Fn1016(m, t, 16865465, T)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		W = t
		X = T
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	aZ = Fn1446(m, u, 0, C, s, 20)
	a = m.M
	b = m.StepsLeft
	U = 1
	a0 = m.G1
	if a0 == U {
		W = u
		X = U
		goto c
	}
	V = aZ
	goto W
X:
	Y = V
	goto b
n:
	Z = 24
	bd = *(*int32)(unsafe.Add(a, uint32(h+Z)))
	c = *(*int32)(unsafe.Add(a, uint32(bd+Z)))
	*(*int32)(unsafe.Add(a, uint32(h+132))) = c
	*(*int32)(unsafe.Add(a, uint32(v+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 18652
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 12508
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = w
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	aa = bg
	ab = c + 12488
	goto o
q:
	m.StepsLeft = b - 1
	bi = Fn1043(m, d, 17109224)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bj = m.G1
	if bj == ac {
		k = d
		l = F
		n = g
		o = ac
		goto a
	}
	e = bi
	goto r
s:
	i = g
	goto t
u:
	ad = e
	goto w
x:
	ae = bl
	goto y
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 2) != 0 {
		goto Y
	}
	G = d
Z:
	br = m.G1
	if br == 0 {
		goto aa
	}
	j = G
	goto A
Y:
	m.StepsLeft = b - 1
	bp = Fn5057(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		k = d
		l = e
		n = i
		o = 2
		goto a
	}
	G = bp
	goto Z
aa:
	m.StepsLeft = b
	return G
B:
	m.StepsLeft = b - 1
	bt = Fn1161(m, 478, j, 479, j)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = j
		l = e
		n = i
		o = 3
		goto a
	}
	H = bt
	goto C
D:
	m.StepsLeft = b
	return H
E:
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	I = bx
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = I
		l = e
		n = i
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn932(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var j, K, L, k, u, l, n, r, o, aQ, aR, aS, aT, aU, aV, aW int32
	var v, aX, an, aY, aZ, h, a0, s, a1, N, ao, ap, w, x, p, y int32
	var a2, aq, g, q, O, c, ar, i, a3, z, a4, a5, as, a6, a7, A int32
	var B, a8, P, a9, ba, bb, bc, bd, C, be, bf, bg, bh, Q, R, S int32
	var T, bi, bj, bk, bl, bm, bn, bo, bp, at, au, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, D, bz, bA, bB, av, bC, bD, t, aw, ax, ay, az int32
	var aA, aB, E, F, G, H, I, J, bE, U, V, W, X, Y, Z, aa int32
	var ab, bF, bG, ac, bH, bI, bJ, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, bK, bL, bM, bN, bO, bP, f, bQ, bR, bS int32
	_ = bq
	d = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	j = l0
	K = d
	L = d
	k = d
	u = d
	l = d
	n = d
	r = d
	o = d
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	v = d
h:
	aX = m.G1
	an = 0
	if base.B2i32(aX == an)|base.B2i32(v == an) != 0 {
		goto i
	}
	h = L
j:
	a0 = m.G1
	if a0 != 0 {
		goto k
	}
	s = base.B2i32(h == 0)
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	w = s
	x = h
	p = u
	y = r
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	aq = l
	g = n
	q = o
p:
	O = w
	c = x
	ar = k
	i = aq
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	A = O
	B = ar
s:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	ay = A
	az = c
	aA = B
	aB = i
w:
	E = ay
	F = az
	G = aA
	H = aB
	I = g
	J = q
a:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	U = E
	V = F
	W = G
	X = p
	Y = H
	Z = I
	aa = y
	ab = J
c:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	ac = j
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 2) != 0 {
		goto A
	}
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = al
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 36
	m.StepsLeft = b
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aH
	K = aP
	L = aO
	k = aI
	u = aJ
	l = aK
	n = aL
	r = aM
	o = aN
	goto f
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	v = aW
	goto h
i:
	m.StepsLeft = b - 1
	aY = Fn1043(m, j, 17109744)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		ad = j
		ae = K
		af = L
		ag = k
		ah = u
		ai = l
		aj = n
		ak = r
		al = o
		am = 0
		goto b
	}
	h = aY
	goto j
k:
	s = K
	goto l
m:
	if s != 0 {
		U = s
		V = h
		W = k
		X = u
		Y = l
		Z = n
		aa = r
		ab = o
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == 10 {
		U = s
		V = h
		W = k
		X = N
		Y = l
		Z = n
		aa = r
		ab = o
		goto c
	}
	ao = h + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = base.B2i32(ap < 0)
	x = ap
	p = N
	y = ao
	goto n
o:
	if w != 0 {
		E = w
		F = x
		G = k
		H = l
		I = n
		J = o
		goto a
	}
	aq = x << 2
	g = p + 8
	q = p + 16
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z&8192 == 0 {
		goto D
	}
	if uint32(int32(uint32(z)>>15)&127) <= uint32(c) {
		E = g
		F = c
		G = z
		H = i
		I = g
		J = q
		goto a
	}
	as = g
E:
	a6 = *(*int32)(unsafe.Add(a, _consts[26]))
	a7 = *(*int32)(unsafe.Add(a, uint32(as+i)))
	A = a7
	B = a6
	goto s
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 <= c {
		E = O
		F = c
		G = z
		H = i
		I = g
		J = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	as = a5
	goto E
t:
	P = 0
	a9 = m.G1
	if a9 == 2 {
		goto F
	}
	Q = A
	R = B
	S = P
	T = P
G:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto H
	}
	at = P
I:
	if base.B2i32(bi == 0)|base.B2i32(at == 0) != 0 {
		goto J
	}
K:
	bs = m.G1
	if bs == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bC = m.G1
	if bC == av {
		ad = j
		ae = A
		af = c
		ag = B
		ah = p
		ai = i
		aj = g
		ak = y
		al = q
		am = av
		goto b
	}
	goto u
F:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Q = be
	R = bf
	S = bg
	T = bh
	goto G
L:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = T
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	goto d
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto I
J:
	au = 0
	m.StepsLeft = b - 1
	bq = Fn4928(m, Q, R, S, T, 10, au)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto L
	}
	goto K
v:
	t = c - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	aw = i - 4
	ax = base.B2i32(0 < c)
	if 0 < c {
		O = t
		c = t
		ar = ax
		i = aw
		goto q
	}
	ay = t
	az = t
	aA = ax
	aB = aw
	goto w
x:
	m.StepsLeft = b
	return j
y:
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bG
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, ac, 16820419, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ad = ac
		ae = U
		af = V
		ag = W
		ah = X
		ai = Y
		aj = Z
		ak = aa
		al = ab
		am = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, j, ac, ad, ae, B, k, l, af, ag, ah int32
	var ai, aj, ak, al, C, am, an, ao, ap, e, aq, D, ar, as, at, au int32
	var av, c, aw, ax, ay, az, aA, f, E, F, n, o, aB, aC, aD, aE int32
	var aF, aG, aH, p, aI, G, aJ, q, aK, H, aL, r, aM, I, aN, s int32
	var g, aO, J, aP, K, L, N, aQ, aR, aS, aT, aU, t, aV, aW, aX int32
	var h, u, v, aY, aZ, a0, a1, a2, a3, a4, w, a5, O, a6, a7, x int32
	var a8, P, a9, ba, Q, R, bb, bc, bd, be, bf, bg, y, bh, bi, bj int32
	var bk, bl, bm, z, bn, S, bo, T, bp, U, bq, br, bs, bt, bu, bv int32
	var d, bw, bx, by, V, bz, W, bA, bB, bC, bD, bE, bF, bG, A, bH int32
	var bI, bJ int32
	i = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	B = l0
	k = l2
	l = l3
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	C = i
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	e = B
i:
	aq = m.G1
	D = 0
	if base.B2i32(aq == D)|base.B2i32(C == D) != 0 {
		goto j
	}
	W = e
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = ac
	k = ae
	l = ad
	goto e
m:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = al
	goto g
h:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	ap = Fn4895(m, ao)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(ap != 0)
	goto i
j:
	ar = m.G1
	if ar == 2 {
		goto n
	}
	f = k
	E = i
	F = i
	n = l
	o = e
o:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	p = 0
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	s = E
	g = F
s:
	aO = m.G1
	if g != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	T = f
y:
	bp = m.G1
	if bp == 0 {
		V = T
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bz = m.G1
	if bz == 1 {
		goto m
	}
	W = V
	goto k
n:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aw
	E = aA
	F = az
	n = ax
	o = ay
	goto o
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = U
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	V = 0
	goto a
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aH
	goto q
r:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	q = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aK&2 == 0 {
		goto z
	}
	I = q
A:
	aN = *(*int32)(unsafe.Add(a, uint32(I-4)))
	s = G
	g = aN
	goto s
z:
	H = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H-4)))
	r = aL & -4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM&2 == 0 {
		H = r
		goto B
	}
	I = r
	goto A
t:
	J = aO
	goto u
v:
	aP = m.G1
	K = 0
	if base.B2i32(aP == K)|base.B2i32(p == K) != 0 {
		goto C
	}
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	goto w
C:
	L = 2
	N = 0
	aQ = m.G1
	if aQ == L {
		goto F
	}
	h = 16820854
	u = L
	v = N
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	w = N
I:
	a5 = m.G1
	O = 0
	if base.B2i32(a5 == O)|base.B2i32(w == O) != 0 {
		goto J
	}
	x = h
K:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
O:
	bk = m.G1
	if bk == 1 {
		U = 0
		goto b
	}
	goto D
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = aV
	u = aW
	v = aX
	goto G
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = R
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	goto O
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = a4
	goto I
J:
	m.StepsLeft = b - 1
	a6 = Fn5131(m, h, u, v)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		Q = h
		R = 0
		goto c
	}
	x = a6
	goto K
L:
	m.StepsLeft = b - 1
	Fn1138(m, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	a9 = m.G1
	if a9 == P {
		Q = x
		R = P
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	z = 0
	m.StepsLeft = b - 1
	bn = Fn5056(m, s, g, f, n, o, z, z, z)
	a = m.M
	b = m.StepsLeft
	S = 1
	bo = m.G1
	if bo == S {
		U = S
		goto b
	}
	T = bn
	goto y
l:
	m.StepsLeft = b
	return W
}
func Fn1094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, a9, ba, bb, bc, bd, v, be, bf, bg, bh, c, d, ai, aj, bi int32
	var bj, bk, bl, bm, bn, bo, e, bp, bq, g, w, br, ak, bs, bt, x int32
	var bu, bv, y, bw, al, bx, by, bz, bA, bB, R, bC, bD, bE, z, S int32
	var am, bF, bG, bH, bI, bJ, bK, bL, an, bM, bN, T, bO, ao, ap, bP int32
	var bQ, aq, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ, b0, ar, as, b1 int32
	var A, b2, at, b3, au, av, b4, aw, ax, ay, V, b5, b6, B, b7, b8 int32
	var b9, ca, cb, cc, az, cd, ce, C, W, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aA, cn, co, aB, cp, cq, cr, cs, ct, cu, cv, aC, cw, cx, cy int32
	var aD, cz, D, cA, n, cB, cC, E, cD, X, cE, cF, cG, cH, cI, F int32
	var cJ, cK, cL, cM, G, Y, Z, aa, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var aE, aF, cV, cW, aG, cX, cY, cZ, c0, c1, c2, c3, H, c4, c5, c6 int32
	var aH, c7, aI, f, c8, c9, I, da, db, dc, dd, de, df, aJ, dg, dh int32
	var J, ab, di, dj, dk, dl, dm, dn, do, dp, aK, ac, aL, dq, dr, aM int32
	var ds, dt, du, dv, dw, dx, dy, aN, dz, dA, dB, aO, dC, o, aP, dD int32
	var K, dE, dF, L, dG, dH, dI, dJ, dK, p, dL, dM, dN, dO, dP, q int32
	var r, aQ, aR, aS, dQ, dR, dS, dT, dU, dV, dW, ad, dX, dY, aT, N int32
	var O, s, dZ, aU, d0, aV, d1, d2, t, d3, ae, d4, d5, af, d6, d7 int32
	var aW, ag, d8, aX, aY, aZ, d9, a0, a1, a2, ea, eb, ec, ed, ee, ef int32
	var u, eg, eh, ei, a3, ej, a4, ek, a5, a6, a7, el, a8, ah, em, h int32
	var i, j, k, l, en, eo, ep, eq, er, es, P, et, eu, ev int32
	Q = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	c = l0
	d = l1
	ai = Q
	aj = Q
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	e = Q
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	g = ai
	w = aj
n:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(e == ak) != 0 {
		goto o
	}
	x = w
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	y = x
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	A = y
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	at = A
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	aw = g
	ax = at
x:
	ay = aw
	V = ax
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	B = ay
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	D = B
C:
	cA = m.G1
	if cA != 0 {
		goto D
	}
	n = base.B2i32(D != 2)
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	E = D
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	aI = E
I:
	f = aI
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	I = d
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	o = I
N:
	aP = 0
	dD = m.G1
	if dD != 0 {
		goto O
	}
	K = base.B2i32(f&1 == aP)
P:
	dE = m.G1
	if K|dE != 0 {
		goto Q
	}
	a6 = base.B2i32(o != f)
R:
	if a6 != 0 {
		goto S
	}
	a7 = 6
T:
	el = m.G1
	if el != 0 {
		goto U
	}
	a8 = a7
V:
	ah = a8
b:
	em = m.G1
	if em == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = be
	d = bh
	ai = bf
	aj = bg
	goto j
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = l
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = b
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto l
m:
	bq = *(*int32)(unsafe.Add(a, _consts[27]))
	g = 0
	w = bq
	goto n
o:
	m.StepsLeft = b - 1
	bs = Fn2825(m, d, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = c
		i = d
		j = g
		k = w
		l = 0
		goto a
	}
	x = bs
	goto p
q:
	if x != 0 {
		at = x
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, _consts[28]))
	y = bv
	goto r
s:
	al = 0
	bx = m.G1
	if bx == 2 {
		goto X
	}
	z = d
	S = y
	am = al
Y:
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	an = al
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
	T = am
ac:
	bO = m.G1
	ao = 0
	if base.B2i32(bO == ao)|base.B2i32(an == ao) != 0 {
		goto ad
	}
	aq = z
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	b1 = m.G1
	if b1 == as {
		h = c
		i = d
		j = g
		k = y
		l = as
		goto a
	}
	A = ar
	goto t
X:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	bD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	z = bC
	S = bD
	am = bE
	goto Y
ag:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	ar = 0
	goto c
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	an = bL
	goto aa
ab:
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	T = bN
	goto ac
ad:
	ap = 0
	m.StepsLeft = b - 1
	bP = Fn4926(m, T, z, S, ap)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ag
	}
	aq = bP
	goto ae
af:
	ar = aq
	goto c
u:
	if A != 0 {
		ay = g
		V = A
		goto y
	}
	ah = g
	goto b
w:
	au = 6
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	b4 = base.B2i32(av == c)
	if av == c {
		ah = au
		goto b
	}
	aw = au
	ax = b4
	goto x
z:
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = b6
	goto A
B:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	C = d
	W = B
ai:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto aj
	}
	aA = 0
ak:
	if base.B2i32(cf == 0)|base.B2i32(aA == 0) != 0 {
		goto al
	}
	aB = C
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		h = c
		i = d
		j = B
		k = V
		l = 2
		goto a
	}
	D = aD
	goto C
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(az)))
	ce = *(*int32)(unsafe.Add(a, uint32(az)+4))
	C = cd
	W = ce
	goto ai
ao:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = C
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = W
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aD = 0
	goto d
aj:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = cm
	goto ak
al:
	m.StepsLeft = b - 1
	cn = Fn4807(m, C, W, 2)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ao
	}
	aB = cn
	goto am
an:
	aD = aB
	goto d
D:
	n = V
	goto E
F:
	if n != 0 {
		f = D
		goto J
	}
	cC = *(*int32)(unsafe.Add(a, _consts[28]))
	E = cC
	goto G
H:
	X = 0
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	G = d
	Y = E
	Z = X
	aa = X
aq:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto ar
	}
	aE = X
as:
	if base.B2i32(cN == 0)|base.B2i32(aE == 0) != 0 {
		goto at
	}
	aG = G
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		h = c
		i = d
		j = E
		k = n
		l = 3
		goto a
	}
	aI = aH
	goto I
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cJ
	Y = cK
	Z = cL
	aa = cM
	goto aq
aw:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aa
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	aH = 0
	goto e
ar:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aE = cU
	goto as
at:
	aF = 1
	m.StepsLeft = b - 1
	cV = Fn4948(m, G, Y, Z, aa, aF)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == aF {
		goto aw
	}
	aG = cV
	goto au
av:
	aH = aG
	goto e
K:
	c9 = *(*int32)(unsafe.Add(a, _consts[29]))
	I = c9
	goto L
M:
	db = m.G1
	if db == 2 {
		goto ax
	}
	J = c
	ab = I
ay:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto az
	}
	aK = 0
aA:
	if base.B2i32(di == 0)|base.B2i32(aK == 0) != 0 {
		goto aB
	}
	aM = J
aC:
	ds = m.G1
	if ds == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dC = m.G1
	if dC == 1 {
		h = c
		i = I
		j = f
		k = n
		l = 4
		goto a
	}
	o = aO
	goto N
ax:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	J = dg
	ab = dh
	goto ay
aE:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ac
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ab
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	aO = 0
	goto f
az:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aK = dp
	goto aA
aB:
	ac = 0
	aL = 1
	m.StepsLeft = b - 1
	dq = Fn4841(m, J, ab, ac, aL, ac)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == aL {
		goto aE
	}
	aM = dq
	goto aC
aD:
	aO = aM
	goto f
O:
	K = c
	goto P
Q:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto aF
	}
	a4 = K
aG:
	ek = m.G1
	if ek != 0 {
		goto aH
	}
	a5 = base.B2i32(a4 == 0)
aI:
	a6 = a5
	goto R
aF:
	L = 0
	dG = m.G1
	if dG == 2 {
		goto aJ
	}
	q = f
	r = o
	aQ = L
	aR = L
	aS = L
aK:
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	ad = L
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	N = aQ
	O = aR
	s = aS
aO:
	dZ = m.G1
	if O != 0 {
		goto aP
	}
	aU = 1
aQ:
	if aU != 0 {
		goto aR
	}
	aZ = N
aS:
	d9 = m.G1
	if d9 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		h = K
		i = o
		j = f
		k = n
		l = 5
		goto a
	}
	a4 = a3
	goto aG
aJ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	dM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = dL
	r = dP
	aQ = dM
	aR = dN
	aS = dO
	goto aK
h:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = a2
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	a3 = 0
	goto g
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ad = dW
	goto aM
aN:
	dY = m.G0
	aT = dY - 16
	m.G0 = aT
	N = 6
	O = base.B2i32(q == r)
	s = aT
	goto aO
aP:
	aU = dZ
	goto aQ
aR:
	d0 = m.G1
	aV = 0
	if base.B2i32(d0 == aV)|base.B2i32(ad == aV) != 0 {
		goto aU
	}
	t = N
aV:
	d3 = m.G1
	if d3 != 0 {
		goto aW
	}
	ae = base.B2i32(t != 10)
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
aZ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ad == 1) != 0 {
		goto a0
	}
	aW = t
a1:
	ag = aW
a2:
	d8 = m.G1
	if d8 != 0 {
		goto a3
	}
	if ag&-3 != 0 {
		goto a4
	}
	aX = 0
a5:
	aY = aX
a6:
	aZ = aY
	goto aS
aU:
	m.StepsLeft = b - 1
	d1 = Fn4917(m, q, r)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		a0 = N
		a1 = O
		a2 = 0
		goto h
	}
	t = d1
	goto aV
aW:
	ae = O
	goto aX
aY:
	if ae != 0 {
		ag = t
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto aZ
a0:
	af = 1
	m.StepsLeft = b - 1
	d6 = Fn5050(m, q, 140, af, s)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == af {
		a0 = t
		a1 = ae
		a2 = af
		goto h
	}
	aW = d6
	goto a1
a3:
	aY = ag
	goto a6
a4:
	aX = 6
	goto a5
aT:
	m.G0 = s + 16
	a3 = aZ
	goto g
aH:
	a5 = o
	goto aI
S:
	a7 = aP
	goto T
U:
	a8 = f
	goto V
W:
	m.StepsLeft = b
	return ah
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, d, T, U int32
	var V, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, W, X, v, w, o int32
	var aK, x, aL, aM, aN, aO, Y, y, f, aP, aQ, aR, Z, aS, p, z int32
	var aT, aa, K, aU, aV, ab, aW, q, aX, A, aY, aZ, a0, a1, a2, a3 int32
	var ac, a4, a5, B, L, a6, a7, a8, a9, ba, bb, bc, bd, ad, be, bf int32
	var ae, bg, bh, bi, bj, bk, bl, bm, af, bn, bo, bp, ag, bq, r, br int32
	var bs, C, ah, bt, bu, bv, D, ai, bw, bx, E, by, F, bz, bA, bB int32
	var bC, bD, G, bE, bF, bG, bH, g, aj, ak, al, bI, bJ, bK, bL, bM int32
	var bN, bO, am, bP, bQ, N, an, s, bR, bS, O, H, P, Q, bT, ao int32
	var bU, bV, I, bW, ap, bX, bY, R, bZ, b0, b1, b2, b3, b4, J, b5 int32
	var b6, b7, aq, b8, S, b9, ca, cb, cc, h, i, j, k, l, cd, ce int32
	var cf, cg, ch, ci, t, cj, ck, cl int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	c = l0
	d = l1
	T = u
	U = u
	V = u
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	e = u
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	v = T
	w = U
	o = V
l:
	aK = m.G1
	x = 0
	aL = m.G1
	if base.B2i32(w&base.B2i32(aK == x) == x)&(base.B2i32(aL == x)|base.B2i32(e == x)) != 0 {
		goto m
	}
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	y = v
	f = w
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	p = d
	z = y
r:
	aT = m.G1
	if z != 0 {
		goto s
	}
	aa = 1
t:
	if aa != 0 {
		goto u
	}
	A = z
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	r = A
x:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto y
	}
	C = base.B2i32(r == 2)
z:
	if C != 0 {
		goto A
	}
	ah = 1
B:
	if ah != 0 {
		goto C
	}
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	D = C
	ai = r
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	E = ai
H:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	S = c
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
L:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	d = aA
	T = ax
	U = ay
	V = az
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = l
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto j
k:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = X
	w = base.B2i32(X == 0)
	o = W
	goto l
m:
	m.StepsLeft = b - 1
	Fn1197(m, c, v)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = c
		i = d
		j = v
		k = w
		l = 0
		goto a
	}
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = aO & 31
	y = Y
	f = base.B2i32(Y == 3)
	goto p
q:
	if f == 0 {
		goto P
	}
	Z = d
Q:
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	p = Z
	z = aS
	goto r
P:
	aQ = base.B2i32(y != 28)
	if y != 28 {
		D = d
		ai = aQ
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = aR
	goto Q
s:
	aa = aT
	goto t
u:
	K = z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto S
	}
	q = K
T:
	aX = m.G1
	if aX == 0 {
		goto U
	}
V:
	A = q
	goto v
S:
	m.StepsLeft = b - 1
	aV = Fn4342(m, 16867480, 15)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		h = c
		i = p
		j = K
		k = f
		l = ab
		goto a
	}
	q = aV
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[30])) = q
	if q == 0 {
		K = q
		goto R
	}
	goto V
w:
	aZ = m.G1
	if aZ == 2 {
		goto W
	}
	B = p
	L = A
X:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto Y
	}
	ad = 0
Z:
	if base.B2i32(a6 == 0)|base.B2i32(ad == 0) != 0 {
		goto aa
	}
	ae = B
ab:
	bg = m.G1
	if bg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		h = c
		i = p
		j = A
		k = f
		l = 2
		goto a
	}
	r = ag
	goto x
W:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	B = a4
	L = a5
	goto X
ad:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ag = 0
	goto c
Y:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto Z
aa:
	m.StepsLeft = b - 1
	be = Fn4807(m, B, L, 2)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ad
	}
	ae = be
	goto ab
ac:
	ag = ae
	goto c
y:
	C = p
	goto z
A:
	ah = br
	goto B
C:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
af:
	goto D
ae:
	m.StepsLeft = b - 1
	Fn1626(m, r, 741, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = c
		i = C
		j = r
		k = f
		l = 3
		goto a
	}
	goto af
E:
	m.G0 = o + 16
	m.StepsLeft = b
	return
G:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bx
	goto H
I:
	F = 0
	bz = m.G1
	if bz == 2 {
		goto ag
	}
	g = D
	aj = F
	ak = F
	al = F
ah:
	bI = m.G1
	if bI == 2 {
		goto ai
	}
	am = F
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
	O = g
	H = aj
	P = ak
	Q = al
al:
	bT = m.G1
	ao = 0
	if base.B2i32(bT == ao)|base.B2i32(am == ao) != 0 {
		goto am
	}
	I = H
an:
	bW = m.G1
	if bW == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		h = c
		i = D
		j = E
		k = f
		l = 4
		goto a
	}
	S = aq
	goto J
ag:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g = bE
	aj = bF
	ak = bH
	al = bG
	goto ah
ap:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = O
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = P
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aq = 0
	goto d
ai:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	am = bO
	goto aj
ak:
	bQ = m.G0
	N = bQ - 16
	m.G0 = N
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	s = g + 4
b:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	bS = Fn2805(m, bR)
	a = m.M
	b = m.StepsLeft
	O = 0
	H = bS
	P = N + 15
	Q = N
	goto al
e:
	switch g {
	case 0:
		s = 17863916
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if g&1 != 0 {
		goto as
	}
	an = 17865128
at:
	s = an
	goto b
ar:
	s = 17863912
	goto b
aq:
	s = 17863908
	goto b
as:
	an = 17863836
	goto at
am:
	m.StepsLeft = b - 1
	bU = Fn4764(m, H, P, 2766)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ap
	}
	I = bU
	goto an
ao:
	if I == 2 {
		R = O
		goto f
	}
	ap = I + 12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if bX&32 == 0 {
		R = ap
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	R = bY
f:
	m.G0 = Q + 16
	aq = R
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16904416, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		h = S
		i = D
		j = E
		k = f
		l = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, j, aq, ar, as, at, au, c, e, S, T int32
	var E, av, aw, ax, ay, az, aA, aB, g, aC, aD, U, h, t, aE, aF int32
	var V, F, d, aG, W, u, X, G, v, H, I, aH, Y, aI, aJ, Z int32
	var w, x, f, aK, aL, aM, aa, aN, i, aO, ab, aP, aQ, ac, y, aR int32
	var aS, aT, z, aU, aV, k, A, B, C, aW, ad, aX, aY, ae, J, af int32
	var ag, aZ, a0, K, a1, a2, a3, a4, a5, a6, L, a7, a8, a9, D, N int32
	var O, ba, bb, bc, bd, be, bf, bg, P, bh, ah, bi, bj, Q, bk, ai int32
	var bl, bm, aj, ak, bn, bo, bp, bq, br, bs, R, bt, bu, bv, bw, bx int32
	var l, n, o, p, q, by, bz, bA, bB, bC, bD, r, bE, bF, bG int32
	s = 0
	al = m.G1
	if al == 2 {
		goto e
	}
	c = l0
	e = l1
	S = l2
	T = s
	E = s
f:
	av = m.G1
	if av == 2 {
		goto g
	}
	g = s
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	h = S
	t = T
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	V = s
	F = t
	d = E
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	v = c
	H = e
	I = F
n:
	aH = m.G1
	Y = 0
	if base.B2i32(aH == Y)|base.B2i32(g == Y) != 0 {
		goto o
	}
	Z = I
p:
	w = v
	x = H
	f = Z
b:
	aK = m.G1
	if aK == 0 {
		goto q
	}
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	i = x
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	y = w
v:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	z = y
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	k = z
	A = i
	B = f
	C = d
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	ae = k
	J = A
	af = B
	ag = C
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	K = ae
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = aq
	e = ar
	S = as
	T = at
	E = au
	goto f
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	m.StepsLeft = b
	return 0
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto h
i:
	aD = m.G0
	U = aD - 16
	m.G0 = U
	h = U
	t = base.B2i32(c <= 0)
	goto j
k:
	if t != 0 {
		k = c
		A = e
		B = t
		C = E
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	V = base.B2i32(c == 1)
	F = 511
	d = aF
	goto l
m:
	if V != 0 {
		w = c
		x = e
		f = F
		goto b
	}
	W = base.B2i32(c != 2)
	if c != 2 {
		k = c
		A = e
		B = W
		C = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = 0
	G = base.B2i32(u&1 == X)
	if G != X {
		v = u
		H = G
		I = W
		goto n
	}
	w = u
	x = G
	f = u >> 1
	goto b
o:
	m.StepsLeft = b - 1
	aI = Fn2680(m, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = v
		n = H
		o = I
		p = d
		q = 0
		goto a
	}
	Z = aI
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	goto r
s:
	m.StepsLeft = b - 1
	aM = Fn1243(m, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		l = w
		n = x
		o = f
		p = d
		q = aa
		goto a
	}
	i = aM
	goto t
u:
	ab = i + 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aP&32 != 0 {
		goto I
	}
	ac = ab
J:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	y = h + 8
	goto v
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aQ
	goto J
w:
	m.StepsLeft = b - 1
	aS = Fn4419(m, 782, y, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = y
		n = i
		o = f
		p = d
		q = 2
		goto a
	}
	z = aS
	goto x
y:
	aV = base.B2i32(z < 0)
	if z < 0 {
		ae = aV
		J = i
		af = f
		ag = d
		goto C
	}
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
z:
	ad = 1
	m.StepsLeft = b - 1
	Fn4903(m, k, ad, 2)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ad {
		l = k
		n = A
		o = B
		p = C
		q = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[31]))
	K = a0
	goto E
F:
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	D = 16808486
	N = K
	O = J
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	P = 0
N:
	bh = m.G1
	ah = 0
	if base.B2i32(bh == ah)|base.B2i32(P == ah) != 0 {
		goto O
	}
	Q = D
P:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(P == 1) != 0 {
		goto Q
	}
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
T:
	bw = m.G1
	if bw == 1 {
		l = K
		n = J
		o = af
		p = ag
		q = 4
		goto a
	}
	goto G
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	D = a7
	N = a8
	O = a9
	goto L
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	goto T
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	P = bg
	goto N
O:
	m.StepsLeft = b - 1
	bi = Fn1115(m, D, N, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aj = D
		ak = 0
		goto d
	}
	Q = bi
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1138(m, Q)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bl = m.G1
	if bl == ai {
		aj = Q
		ak = ai
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bD, bE, bF, bG, bH, ae, bI, bJ, bK, p, c, aO, bL, bM, bN int32
	var bO, bP, bQ, bR, e, bS, bT, aP, f, aQ, bU, aR, af, bV, D, bW int32
	var aS, ag, bX, bY, bZ, b0, b1, aT, b2, b3, E, aU, b4, b5, b6, b7 int32
	var b8, b9, ca, aV, cb, aW, l, aX, cc, cd, ce, aY, cf, cg, ah, ch int32
	var aZ, ci, cj, ck, cl, cm, cn, co, a0, cp, cq, cr, a1, cs, a2, ct int32
	var cu, F, cv, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD, G, a3, ak int32
	var cE, cF, cG, cH, cI, cJ, cK, H, cL, cM, a4, q, cN, a5, cO, cP int32
	var r, cQ, I, cR, J, cS, cT, cU, K, cV, a6, cW, cX, L, cY, cZ int32
	var c0, al, c1, c2, c3, am, an, ao, c4, c5, c6, c7, c8, c9, ap, da int32
	var db, dc, a7, dd, de, N, df, O, dg, dh, di, dj, dk, aq, dl, dm int32
	var dn, s, a8, a9, do, dp, dq, dr, ds, dt, du, t, dv, dw, ba, bb int32
	var n, bc, u, dx, dy, dz, bd, dA, dB, ar, dC, P, dD, v, dE, dF int32
	var be, dG, Q, dH, bf, dI, R, dJ, dK, dL, as, dM, at, dN, dO, dP int32
	var S, T, U, dQ, dR, dS, dT, dU, dV, au, dW, dX, dY, bg, dZ, av int32
	var d0, bh, d1, d2, w, d3, V, d4, d5, d6, d7, d8, aw, d9, ea, eb int32
	var W, ax, bi, ec, ed, ee, ef, eg, eh, ei, bj, ej, ek, ay, el, bk int32
	var bl, em, en, bm, eo, ep, eq, er, es, et, eu, az, ev, ew, ex, bn int32
	var ey, X, ez, eA, eB, aA, eC, Y, aB, eD, bo, eE, eF, x, y, eG int32
	var Z, eH, eI, eJ, eK, eL, aC, eM, eN, eO, aa, aD, bp, eP, eQ, eR int32
	var eS, eT, eU, eV, bq, eW, eX, aE, eY, br, bs, eZ, e0, bt, e1, e2 int32
	var e3, e4, e5, e6, e7, aF, e8, e9, fa, bu, fb, ab, fc, aG, fd, fe int32
	var ff, fg, fh, aH, fi, fj, fk, d, aI, aJ, fl, fm, fn, fo, fp, fq int32
	var fr, o, fs, bv, ft, fu, g, fv, ac, fw, fx, h, fy, fz, bw, fA int32
	var fB, bx, fC, fD, by, fE, fF, fG, ad, fH, fI, fJ, fK, bz, fL, fM int32
	var aK, fN, fO, fP, z, A, B, C, fQ, fR, fS, fT, fU, fV, aL, fW int32
	var fX, fY, bA, fZ, bB, bC, f0, i, j, k, f1, f2, f3, f4, f5, f6 int32
	var aM, f7, f8, f9 int32
	_, _ = fz, fI
	aN = 0
	bD = m.G1
	if bD == 2 {
		goto p
	}
	p = l0
	c = l1
	aO = l2
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	e = aN
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	f = aO
	aQ = aN
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	D = p
w:
	bW = m.G1
	aS = 0
	if base.B2i32(bW == aS)|base.B2i32(e == aS) != 0 {
		goto x
	}
	a2 = D
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	F = a2
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	de = m.G1
	if de != 0 {
		goto D
	}
	N = f + 12
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	av = N
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	w = av
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	X = c
K:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	aA = w
M:
	eC = m.G1
	if eC == 0 {
		bC = aA
		goto N
	}
	Y = aA
	aB = X
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	x = Y
	y = aB
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	ab = x
T:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	bB = ab
V:
	bC = bB
N:
	f0 = m.G1
	if f0 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	p = bI
	c = bJ
	aO = bK
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = k
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = i
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = f
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	m.StepsLeft = b
	return 0
r:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e = bR
	goto s
t:
	bT = m.G0
	aP = bT - 16
	m.G0 = aP
	f = aP
	aQ = base.B2i32(2 <= uint32(p))
	goto u
v:
	if aQ != 0 {
		Y = p
		aB = c
		goto O
	}
	aR = base.B2i32(p == 1)
	if aR == 0 {
		goto X
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	bV = base.B2i32(af == 2)
	if af == 2 {
		x = bV
		y = c
		goto d
	}
	D = f + 12
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2
	x = aR
	y = c
	goto d
x:
	ag = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	E = D
	aU = ag
Z:
	b4 = m.G1
	if b4 == 2 {
		goto aa
	}
	aV = ag
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	l = aU
	aX = ag
ad:
	cc = m.G1
	if cc == 0 {
		goto ae
	}
af:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(aV == aY) != 0 {
		goto ag
	}
	ah = l
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
aj:
	aZ = ah
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		i = D
		j = c
		k = 0
		goto a
	}
	a2 = a1
	goto y
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	E = b2
	aU = b3
	goto Z
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = E
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = l
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	a1 = 0
	goto f
aa:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aV = ca
	goto ab
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	l = aW
	aX = base.B2i32(aW == 0)
	goto ad
ae:
	if aX != 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if cd&31 == 5 {
		aZ = l
		goto ak
	}
g:
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn2845(m, l, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto am
	}
	ah = cf
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	goto aj
al:
	a1 = aZ
	goto f
z:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = cu
	goto A
B:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto an
	}
	G = F
	a3 = ai
	ak = ai
ao:
	cE = m.G1
	if cE == 2 {
		goto ap
	}
	H = ai
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
	q = a3
as:
	cN = m.G1
	a5 = 0
	if base.B2i32(cN == a5)|base.B2i32(H == a5) != 0 {
		goto at
	}
	r = G
au:
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	I = base.B2i32(r == -1)
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	K = r
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(H == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	L = K
h:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	al = L
aD:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(H == 2) != 0 {
		goto aE
	}
aF:
	c3 = m.G1
	if c3 == 0 {
		goto aG
	}
i:
	a7 = 1
	dd = m.G1
	if dd == a7 {
		i = F
		j = c
		k = a7
		goto a
	}
	goto C
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	G = cB
	a3 = cD
	ak = cC
	goto ao
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto i
ap:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	H = cK
	goto aq
ar:
	cM = m.G0
	a4 = cM - 16
	m.G0 = a4
	q = a4
	goto as
at:
	m.StepsLeft = b - 1
	cO = Fn604(m, G)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = G
		an = ak
		ao = 0
		goto e
	}
	r = cO
	goto au
av:
	I = ak
	goto aw
ax:
	if I != 0 {
		cU = *(*int32)(unsafe.Add(a, _consts[0]))
		K = cU
		goto ay
	}
	if 3 <= uint32(r) {
		goto aH
	}
aI:
	m.G0 = q + 16
	goto i
aH:
	m.StepsLeft = b - 1
	J = Fn611(m, r)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if cS != 1 {
		L = J
		goto h
	}
	m.StepsLeft = b - 1
	cT = Fn601(m, J)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		L = J
		goto h
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		am = K
		an = I
		ao = a6
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	c0 = *(*int32)(unsafe.Add(a, _consts[32]))
	al = c0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1016(m, al, 16802747, q)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		am = al
		an = I
		ao = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = F
	goto E
F:
	O = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	s = N
	a8 = O
	a9 = O
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	t = O
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	n = a8
	bc = O
	u = a9
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
aQ:
	dz = m.G1
	bd = 0
	if base.B2i32(dz == bd)|base.B2i32(t == bd) != 0 {
		goto aR
	}
	ar = n
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
aU:
	P = ar
aV:
	dD = m.G1
	if dD != 0 {
		goto aW
	}
	v = u + 12
aX:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(t == 1) != 0 {
		goto aY
	}
	Q = P
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	R = Q
a1:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(t == 2) != 0 {
		goto a2
	}
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	as = R
a5:
	dM = m.G1
	if dM == 0 {
		goto a6
	}
	at = as
a7:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(t == 3) != 0 {
		goto a8
	}
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		i = N
		j = c
		k = 2
		goto a
	}
	av = bg
	goto G
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	s = dl
	a8 = dm
	a9 = dn
	goto aK
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = U
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = u
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bg = 0
	goto j
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	t = du
	goto aM
aN:
	dw = m.G0
	ba = dw - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	n = bb
	bc = base.B2i32(bb == 0)
	u = ba
	goto aO
aP:
	if bc != 0 {
		goto k
	}
	if n&3 != 0 {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if dy&31 == 5 {
		P = n
		goto aV
	}
k:
	goto aQ
aR:
	m.StepsLeft = b - 1
	dA = Fn2845(m, n, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		S = s
		T = n
		U = 0
		goto c
	}
	ar = dA
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	goto aU
aW:
	v = s
	goto aX
aY:
	m.StepsLeft = b - 1
	dF = Fn4059(m, P, v)
	a = m.M
	b = m.StepsLeft
	be = 1
	dG = m.G1
	if dG == be {
		S = v
		T = P
		U = be
		goto c
	}
	Q = dF
	goto aZ
a0:
	if Q != 0 {
		as = Q
		goto a5
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dI != 0 {
		at = bf
		goto a7
	}
	R = bf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1016(m, R, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		S = v
		T = R
		U = 2
		goto c
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.G0 = u + 16
	bg = as
	goto j
a8:
	m.StepsLeft = b - 1
	Fn1016(m, at, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		S = v
		T = at
		U = 3
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	d1 = base.B2i32(bh == 0)
	if bh == 0 {
		x = d1
		y = c
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = d2
	goto I
J:
	V = 0
	d4 = m.G1
	if d4 == 2 {
		goto bb
	}
	W = V
	ax = V
	bi = V
bc:
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bj = V
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	ay = bi
bg:
	el = m.G1
	bk = 0
	if base.B2i32(el == bk)|base.B2i32(bj == bk) != 0 {
		goto bh
	}
	bm = W
bi:
	eo = m.G1
	if eo == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ey = m.G1
	if ey == 1 {
		i = w
		j = c
		k = 3
		goto a
	}
	X = bn
	goto K
bb:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	W = d9
	ax = ea
	bi = eb
	goto bc
bk:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bl
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(az))) = W
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bn = 0
	goto l
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bj = ei
	goto be
bf:
	ek = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = ek
	goto bg
bh:
	bl = 0
	m.StepsLeft = b - 1
	em = Fn4007(m, ay, W, ax, bl)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bk
	}
	bm = em
	goto bi
bj:
	bn = bm
	goto l
L:
	m.StepsLeft = b - 1
	eA = Fn1288(m, w, X)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		i = w
		j = X
		k = 4
		goto a
	}
	aA = eA
	goto M
P:
	bo = 1
	m.StepsLeft = b - 1
	Fn4903(m, Y, 0, bo)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bo {
		i = Y
		j = aB
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Z = 0
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	aa = Z
	aD = Z
	bp = Z
bm:
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	bq = Z
bo:
	eW = m.G1
	if eW == 0 {
		goto bp
	}
	aE = bp
bq:
	eY = m.G1
	br = 0
	if base.B2i32(eY == br)|base.B2i32(bq == br) != 0 {
		goto br
	}
	bt = aa
bs:
	e1 = m.G1
	if e1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fb = m.G1
	if fb == 1 {
		i = x
		j = y
		k = 6
		goto a
	}
	ab = bu
	goto T
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aa = eM
	aD = eN
	bp = eO
	goto bm
bu:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bs
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	bu = 0
	goto m
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bq = eV
	goto bo
bp:
	eX = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = eX
	goto bq
br:
	bs = 0
	m.StepsLeft = b - 1
	eZ = Fn4007(m, aE, aa, aD, bs)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bu
	}
	bt = eZ
	goto bs
bt:
	bu = bt
	goto m
U:
	aG = 0
	fd = m.G1
	if fd == 2 {
		goto bv
	}
	d = ab
	aI = aG
	aJ = aG
bw:
	fl = m.G1
	if fl == 2 {
		goto bx
	}
	o = aG
by:
	fs = m.G1
	bv = 0
	if base.B2i32(fs == bv)|base.B2i32(o == bv) != 0 {
		goto bz
	}
	g = aJ
bA:
	fv = m.G1
	if fv != 0 {
		goto bB
	}
	ac = base.B2i32(g == 0)
bC:
	fw = m.G1
	if fw == 0 {
		goto bD
	}
	h = ac
bE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(o == 1) != 0 {
		goto bF
	}
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
bI:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(o == 2) != 0 {
		goto bJ
	}
	ad = h
bK:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(o == 3) != 0 {
		goto bL
	}
bM:
	fK = m.G1
	if fK == 0 {
		goto bN
	}
	bz = ad
bO:
	fL = m.G1
	if fL == 0 {
		goto bP
	}
	aK = d
bQ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 4) != 0 {
		goto bR
	}
bS:
	fP = m.G1
	if fP == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fZ = m.G1
	if fZ == 1 {
		i = ab
		j = y
		k = 7
		goto a
	}
	bB = bA
	goto V
b:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = C
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = z
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = B
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	bA = 0
	goto n
bv:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aH)))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = fi
	aI = fk
	aJ = fj
	goto bw
bx:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	o = fr
	goto by
bz:
	m.StepsLeft = b - 1
	ft = Fn5938(m, 16877611)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		z = d
		A = aI
		B = aJ
		C = 0
		goto b
	}
	g = ft
	goto bA
bB:
	ac = aI
	goto bC
bD:
	if ac != 0 {
		bz = ac
		goto bO
	}
	m.StepsLeft = b - 1
	fx = Fn6046(m, g)
	a = m.M
	b = m.StepsLeft
	h = fx
	goto bE
bF:
	m.StepsLeft = b - 1
	fz = Fn3980(m, d, h)
	a = m.M
	b = m.StepsLeft
	bw = 1
	fA = m.G1
	if fA == bw {
		z = d
		A = h
		B = g
		C = bw
		goto b
	}
	goto bG
bH:
	bx = d + 12
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fC&32 != 0 {
		goto bU
	}
	by = bx
bV:
	if h == 0 {
		goto o
	}
	if h == 0 {
		goto o
	}
	base.MemoryCopy(m, by, g, h)
o:
	goto bI
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = fD
	goto bV
bJ:
	m.StepsLeft = b - 1
	fF = Fn644(m)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		z = d
		A = h
		B = g
		C = 2
		goto b
	}
	ad = fF
	goto bK
bL:
	m.StepsLeft = b - 1
	fI = Fn626(m, d, ad)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		z = d
		A = ad
		B = g
		C = 3
		goto b
	}
	goto bM
bN:
	bA = d
	goto n
bP:
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = fM
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1016(m, aK, 16909128, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		z = aK
		A = bz
		B = g
		C = 4
		goto b
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bC
}
func Fn1302(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aH, aI, aJ, aK, aL, u, aM, aN, aO, aP, d, Y, J, Z, aQ int32
	var aR, aS, aT, aU, aV, aW, e, aX, aa, ab, K, n, aY, ac, ad, aZ int32
	var a0, v, a1, o, a2, a3, p, a4, L, a5, a6, a7, a8, a9, ba, bb int32
	var ae, bc, bd, be, bf, bg, bh, bi, af, bj, ag, ah, q, ai, bk, bl int32
	var aj, bm, bn, ak, N, bo, bp, bq, br, bs, bt, al, bu, bv, bw, bx int32
	var by, am, an, bz, w, bA, x, bB, bC, bD, y, bE, bF, ao, z, f int32
	var A, bG, B, bH, bI, bJ, bK, bL, C, bM, bN, bO, bP, c, ap, O int32
	var aq, bQ, bR, bS, bT, bU, bV, bW, P, bX, bY, ar, D, r, bZ, E int32
	var as, Q, s, b0, at, au, b1, b2, F, b3, b4, av, b5, g, aw, ax int32
	var ay, R, S, b6, az, aA, b7, b8, aB, b9, ca, aC, aD, aE, cb, cc int32
	var cd, ce, cf, cg, G, ch, ci, cj, ck, cl, cm, cn, H, co, aF, cp int32
	var h, T, U, V, aG, W, cq, cr, cs, X, ct, i, j, k, l, cu int32
	var cv, cw, cx, cy, cz, I, cA, cB, cC int32
	_, _ = b5, cr
	t = 0
	aH = m.G1
	if aH == 2 {
		goto j
	}
	d = l0
	Y = t
	J = t
	Z = t
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	e = t
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	K = Y
	n = Z
o:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(e == ac) != 0 {
		goto p
	}
	v = K
q:
	a1 = m.G1
	if a1 != 0 {
		goto r
	}
	o = base.B2i32(0 <= v)
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	p = v
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	w = p
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	x = o
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	y = w
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	ao = d
C:
	z = ao
	f = y
	A = x
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	H = z
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	aG = H
	W = A
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	X = W
b:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = aM
	Y = aP
	J = aN
	Z = aO
	goto k
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = l
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	m.StepsLeft = b
	return 0
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = aW
	goto m
n:
	aa = m.G0
	ab = aa - 144
	m.G0 = ab
	K = aa
	n = ab
	goto o
p:
	ad = 0
	m.StepsLeft = b - 1
	aZ = Fn1876(m, d, 67108868, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		i = d
		j = K
		k = J
		l = ad
		goto a
	}
	v = aZ
	goto q
r:
	o = J
	goto s
t:
	if o != 0 {
		z = d
		f = v
		A = o
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[31]))
	p = a3
	goto u
v:
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto N
	}
	ae = L
O:
	bc = m.G1
	if bc == 2 {
		goto P
	}
	af = L
Q:
	bj = m.G1
	if bj == 0 {
		goto R
	}
	ah = p
	q = ae
	ai = L
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
U:
	bl = m.G1
	aj = 0
	if base.B2i32(bl == aj)|base.B2i32(af == aj) != 0 {
		goto V
	}
W:
	bn = m.G1
	if bn != 0 {
		goto X
	}
	ak = 1
Y:
	N = ak
c:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bz = m.G1
	if bz == an {
		i = d
		j = p
		k = o
		l = an
		goto a
	}
	w = am
	goto w
N:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ae = bb
	goto O
aa:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + al
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = q
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + al
	am = 0
	goto d
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	af = bi
	goto Q
R:
	ag = p - 33
	ah = ag
	q = 0
	ai = base.B2i32(15 < uint32(ag))
	goto S
T:
	if ai != 0 {
		N = q
		goto c
	}
	if int32(1)<<(uint(ah)%32)&33025 == 0 {
		N = q
		goto c
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1529(m)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto W
X:
	ak = q
	goto Y
Z:
	am = N
	goto d
x:
	if w != 0 {
		x = 0
		goto y
	}
	X = 0
	goto b
z:
	m.StepsLeft = b - 1
	bC = Fn1876(m, d, 67108868, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = d
		j = w
		k = x
		l = 2
		goto a
	}
	y = bC
	goto A
B:
	bF = base.B2i32(y < 0)
	if y < 0 {
		X = x
		goto b
	}
	ao = bF
	goto C
E:
	B = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	c = f
	ap = B
	O = B
	aq = B
ac:
	bQ = m.G1
	if bQ == 2 {
		goto ad
	}
	P = B
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	D = ap
	r = aq
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	Q = D
	s = O
ai:
	b0 = m.G1
	at = 0
	if base.B2i32(b0 == at)|base.B2i32(P == at) != 0 {
		goto aj
	}
	F = Q
ak:
	b3 = m.G1
	if b3 == 0 {
		goto al
	}
	ax = F
	ay = s
am:
	R = ax
	S = ay
e:
	b6 = m.G1
	if b6 == 0 {
		goto an
	}
	az = R
	aA = S
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(P == 1) != 0 {
		goto ar
	}
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
f:
	ck = m.G1
	if ck == 1 {
		i = z
		j = f
		k = A
		l = 3
		goto a
	}
	goto F
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = bM
	ap = bP
	O = bN
	aq = bO
	goto ac
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aE
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = r
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	goto f
ad:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	P = bW
	goto ae
af:
	bY = m.G0
	ar = bY - 16
	m.G0 = ar
	D = base.B2i32(c < 0)
	r = ar
	goto ag
ah:
	if D != 0 {
		R = D
		S = O
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	as = base.B2i32(uint32(c) <= uint32(E))
	if uint32(c) <= uint32(E) {
		R = as
		S = E
		goto e
	}
	Q = as
	s = E
	goto ai
aj:
	au = 0
	m.StepsLeft = b - 1
	b1 = Fn5888(m, c, 3, au)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aC = Q
		aD = s
		aE = au
		goto g
	}
	F = b1
	goto ak
al:
	if F == -1 {
		goto au
	}
av:
	av = s
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = 17841772
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if av == g {
		goto ax
	}
	aw = g
ay:
	*(*int32)(unsafe.Add(a, _consts[33])) = aw
	if uint32(g) < uint32(c) {
		av = g
		goto aw
	}
	ax = g
	ay = g
	goto am
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b4 == 8 {
		az = F
		aA = s
		goto ao
	}
	goto av
ax:
	aw = c
	goto ay
an:
	m.G0 = r + 16
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, r)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b9 = m.G1
	if b9 == aB {
		aC = az
		aD = aA
		aE = aB
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	cm = Fn5893(m, f, n)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = z
		j = f
		k = A
		l = 4
		goto a
	}
	H = cm
	goto H
I:
	if H < 0 {
		T = H
		goto h
	}
	aF = 1
	cp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h = cp & 61440
	if base.I32_popcnt(h) == aF {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 60
	T = h
h:
	U = T
	V = 0
i:
	aG = U
	W = V
	goto J
az:
	switch base.I32_ctz(h) - 14 {
	case 0:
		goto aA
	case 1:
		U = h
		V = aF
		goto i
	default:
	}
	U = h
	V = -1
	goto i
aA:
	*(*int32)(unsafe.Add(a, _consts[31])) = 31
	T = h
	goto h
K:
	m.StepsLeft = b - 1
	cr = Fn5905(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = aG
		j = f
		k = W
		l = 5
		goto a
	}
	goto L
M:
	m.G0 = n + 144
	m.StepsLeft = b
	return X
}
func Fn1389(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, J, K, L, N, q, O, P, Q, c, r, s, R, S, T int32
	var U, V, W, X, e, Y, z, Z, aa, d, ab, ac, j, ad, ae, af int32
	var A, ag, k, ah, ai, aj, l, ak, al, am, an, t, ao, B, ap, C int32
	var u, aq, ar, D, E, v, as, at, n, au, av, aw, F, w, ax, ay int32
	var o, az, aA, aB, G, H, aC, aD, x, aE, aF, aG, f, g, h, i int32
	var aH, aI, aJ, aK, aL, aM, y, aN, aO, aP int32
	p = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	r = p
	s = p
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	e = p
e:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(e == z) != 0 {
		goto f
	}
	d = s
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	j = r
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
	k = j
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	l = k
n:
	ak = m.G1
	if ak|l != 0 {
		goto o
	}
	u = 256
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	E = u
	v = l
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	n = E
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	F = n
	w = v
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	o = F
z:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	aB = m.G1
	if aB == 0 {
		goto C
	}
	G = o
	H = w
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	x = G
F:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	aG = m.G1
	if aG == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = O
	r = Q
	s = P
	goto c
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	e = X
	goto e
f:
	m.StepsLeft = b - 1
	Z = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = c
		g = r
		h = s
		i = 0
		goto a
	}
	d = Z
	goto g
h:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	j = base.B2i32(ac == 0)
	goto i
j:
	if j != 0 {
		E = c
		v = j
		goto r
	}
	m.StepsLeft = b
	return 6
k:
	m.StepsLeft = b - 1
	af = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		f = c
		g = j
		h = d
		i = A
		goto a
	}
	k = af
	goto l
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if ai == 0 {
		F = c
		w = k
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+28)))
	l = base.B2i32(aj != 0)
	goto n
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	t = c
K:
	ao = m.G1
	if ao != 0 {
		goto L
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	ap = base.B2i32(B == 0)
	if B == 0 {
		G = ap
		H = l
		goto D
	}
	C = 4
M:
	u = C
	goto p
J:
	m.StepsLeft = b - 1
	am = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = c
		g = l
		h = d
		i = 2
		goto a
	}
	t = am
	goto K
L:
	C = t
	goto M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ar&u != 0 {
		goto N
	}
	D = 0
O:
	m.StepsLeft = b
	return D
N:
	D = 6
	goto O
s:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	n = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = n
		g = v
		h = d
		i = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ay
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = o
		g = w
		h = d
		i = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aD
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = x
		g = H
		h = d
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, J, K, L, N, q, O, P, Q, c, r, s, R, S, T int32
	var U, V, W, X, e, Y, z, Z, aa, d, ab, ac, j, ad, ae, af int32
	var A, ag, k, ah, ai, aj, l, ak, al, am, an, t, ao, B, ap, C int32
	var u, aq, ar, D, E, v, as, at, n, au, av, aw, F, w, ax, ay int32
	var o, az, aA, aB, G, H, aC, aD, x, aE, aF, aG, f, g, h, i int32
	var aH, aI, aJ, aK, aL, aM, y, aN, aO, aP int32
	p = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	r = p
	s = p
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	e = p
e:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(e == z) != 0 {
		goto f
	}
	d = s
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	j = r
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
	k = j
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	l = k
n:
	ak = m.G1
	if ak|l != 0 {
		goto o
	}
	u = 128
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	E = u
	v = l
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	n = E
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	F = n
	w = v
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	o = F
z:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	aB = m.G1
	if aB == 0 {
		goto C
	}
	G = o
	H = w
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	x = G
F:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	aG = m.G1
	if aG == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = O
	r = Q
	s = P
	goto c
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	e = X
	goto e
f:
	m.StepsLeft = b - 1
	Z = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = c
		g = r
		h = s
		i = 0
		goto a
	}
	d = Z
	goto g
h:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	j = base.B2i32(ac == 0)
	goto i
j:
	if j != 0 {
		E = c
		v = j
		goto r
	}
	m.StepsLeft = b
	return 6
k:
	m.StepsLeft = b - 1
	af = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		f = c
		g = j
		h = d
		i = A
		goto a
	}
	k = af
	goto l
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if ai == 0 {
		F = c
		w = k
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k+28)))
	l = base.B2i32(aj != 0)
	goto n
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	t = c
K:
	ao = m.G1
	if ao != 0 {
		goto L
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	ap = base.B2i32(B == 0)
	if B == 0 {
		G = ap
		H = l
		goto D
	}
	C = 2
M:
	u = C
	goto p
J:
	m.StepsLeft = b - 1
	am = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = c
		g = l
		h = d
		i = 2
		goto a
	}
	t = am
	goto K
L:
	C = t
	goto M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ar&u != 0 {
		goto N
	}
	D = 0
O:
	m.StepsLeft = b
	return D
N:
	D = 6
	goto O
s:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	n = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn1016(m, n, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = n
		g = v
		h = d
		i = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ay
	goto z
A:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = o
		g = w
		h = d
		i = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aD
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = x
		g = H
		h = d
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1393(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, K, L, N, O, r, P, Q, R, c, s, t, S, T, U int32
	var V, W, X, Y, f, Z, A, aa, ab, d, ac, ad, l, ae, k, af int32
	var ag, ah, B, ai, e, aj, ak, al, am, an, ao, u, ap, C, aq, D int32
	var v, n, ar, as, E, F, w, at, au, o, av, aw, ax, G, x, ay int32
	var az, p, aA, aB, aC, H, I, aD, aE, y, aF, aG, aH, g, h, i int32
	var j, aI, aJ, aK, aL, aM, aN, z, aO, aP, aQ int32
	q = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	s = q
	t = q
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	f = q
f:
	Z = m.G1
	A = 0
	if base.B2i32(Z == A)|base.B2i32(f == A) != 0 {
		goto g
	}
	d = t
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	l = s
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	k = l
l:
	af = m.G1
	if af|k == 0 {
		v = k
		n = 73
		goto b
	}
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
	e = k
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
	u = c
r:
	ap = m.G1
	if ap != 0 {
		goto s
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u+144))))
	aq = base.B2i32(C == 0)
	if C == 0 {
		H = aq
		I = e
		goto t
	}
	D = 1
u:
	v = e
	n = D
b:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	F = n
	w = v
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	o = F
y:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	G = o
	x = w
C:
	ay = m.G1
	if ay == 0 {
		goto D
	}
	p = G
E:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aC = m.G1
	if aC == 0 {
		goto H
	}
	H = p
	I = x
t:
	aD = m.G1
	if aD == 0 {
		goto I
	}
	y = H
J:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	aH = m.G1
	if aH == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = P
	s = R
	t = Q
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Y
	goto f
g:
	m.StepsLeft = b - 1
	aa = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		g = c
		h = s
		i = t
		j = 0
		goto a
	}
	d = aa
	goto h
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+144))))
	l = base.B2i32(ad == 0)
	goto j
k:
	if l != 0 {
		F = c
		w = l
		goto w
	}
	k = 0
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	B = 1
	ai = m.G1
	if ai == B {
		g = c
		h = k
		i = d
		j = B
		goto a
	}
	e = ah
	goto n
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+144))))
	if ak == 0 {
		G = c
		x = e
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if al == 0 {
		v = e
		n = 64
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	an = Fn1043(m, c, 17110680)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		g = c
		h = e
		i = d
		j = 2
		goto a
	}
	u = an
	goto r
s:
	D = u
	goto u
v:
	as = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if as&n != 0 {
		goto N
	}
	E = 0
O:
	m.StepsLeft = b
	return E
N:
	E = 6
	goto O
x:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	o = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, o, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		g = o
		h = w
		i = d
		j = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	p = az
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = p
		h = x
		i = d
		j = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aE
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		g = y
		h = I
		i = d
		j = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aZ, a0, a1, a2, a3, k, a4, a5, a6, a7, a8, a9, f, d, I int32
	var au, av, ad, ba, bb, bc, bd, be, bf, bg, q, bh, bi, aw, J, c int32
	var bj, ae, ax, l, af, e, bk, K, bl, ay, ag, bm, bn, bo, bp, bq int32
	var r, br, bs, bt, bu, g, n, az, aA, bv, bw, bx, by, bz, bA, bB int32
	var s, bC, bD, aB, bE, t, u, bF, aC, bG, aD, bH, bI, h, bJ, bK int32
	var bL, aE, bM, bN, ah, bO, bP, aF, bQ, aG, bR, bS, bT, ai, bU, bV int32
	var bW, L, N, O, bX, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7 int32
	var aj, ak, al, w, b8, am, b9, ca, cb, cc, cd, x, ce, cf, cg, ch int32
	var i, o, aH, aI, ci, cj, ck, cl, cm, cn, co, y, cp, cq, aJ, cr int32
	var z, A, cs, aK, ct, aL, cu, cv, j, cw, cx, cy, aM, cz, cA, an int32
	var cB, cC, aN, cD, aO, cE, cF, cG, ao, cH, cI, cJ, P, Q, R, cK int32
	var cL, cM, cN, cO, cP, B, cQ, cR, cS, aP, cT, cU, aQ, ap, C, cV int32
	var S, T, U, cW, cX, cY, aq, cZ, ar, aR, aS, aT, aU, c0, c1, c2 int32
	var V, W, X, Y, Z, aa, c3, c4, c5, c6, c7, c8, p, c9, da, db int32
	var dc, D, dd, E, as, aV, aW, ab, de, df, dg, F, dh, G, at, aX int64
	var aY, ac, di, dj int64
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	f = l0
	d = l1
	I = l2
	au = H
	av = H
	ad = H
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	q = H
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	J = au
	c = av
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	l = I
	af = J
	e = ad
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	K = af
p:
	bl = m.G1
	ay = 0
	if base.B2i32(bl == ay)|base.B2i32(q == ay) != 0 {
		goto q
	}
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	al = l
	w = K
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	cU = m.G1
	if cU != 0 {
		goto w
	}
	di = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(w))) = dj
	aQ = c + 16
x:
	ap = al
	C = aQ
d:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	S = f
	T = d
	U = ap
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
	aq = T
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	ar = S
	aR = aq
	aS = U
	aT = C
	aU = e
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = a4
	d = a9
	I = a5
	au = a6
	av = a7
	ad = a8
	goto h
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aa
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Z
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	q = bg
	goto j
k:
	bi = m.G0
	aw = bi + -64
	m.G0 = aw
	J = base.B2i32(f <= 1)
	c = aw
	goto l
m:
	if J != 0 {
		ar = f
		aR = d
		aS = I
		aT = J
		aU = ad
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	l = ae
	af = base.B2i32(ae != 2)
	e = ax
	goto n
o:
	if af == 0 {
		goto H
	}
I:
	K = c + 16
	goto p
H:
	if e == 2 {
		ap = l
		C = 0
		goto d
	}
	goto I
q:
	ag = 0
	bm = m.G1
	if bm == 2 {
		goto J
	}
	g = K
	n = l
	az = ag
	aA = ag
	D = 0
K:
	bv = m.G1
	if bv == 2 {
		goto L
	}
	s = ag
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	t = az
	u = aA
O:
	bF = m.G1
	if t != 0 {
		goto P
	}
	aC = 1
Q:
	if aC != 0 {
		goto R
	}
	ah = t
	as = D
S:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(s == 2) != 0 {
		goto T
	}
U:
	aF = ah
	aV = as
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	aG = aF
	aW = aV
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	ai = g
Z:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 3) != 0 {
		goto aa
	}
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
e:
	b6 = m.G1
	if b6 == 1 {
		V = f
		W = d
		X = l
		Y = K
		Z = e
		aa = 0
		goto a
	}
	goto r
J:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = br
	n = bu
	az = bs
	aA = bt
	D = dc
	goto K
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = O
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	goto e
L:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	s = bB
	goto M
N:
	bD = m.G0
	aB = bD - 16
	m.G0 = aB
	m.StepsLeft = b - 1
	bE = Fn1042(m, n, 17209152)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(bE == 0)
	u = aB
	goto O
P:
	aC = bF
	goto Q
R:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(s == aD) != 0 {
		goto ad
	}
	h = t
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
	E = D
ag:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 1) != 0 {
		goto ah
	}
ai:
	bN = m.G1
	if bN == 0 {
		aF = h
		aV = E
		goto V
	}
	ah = h
	as = E
	goto S
ad:
	m.StepsLeft = b - 1
	bH = Fn1043(m, n, 17209152)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		L = g
		N = t
		ab = D
		O = 0
		goto b
	}
	h = bH
	goto ae
af:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h+28))))
	if bK&14336 == 6144 {
		aG = h
		aW = D
		goto X
	}
	dd = *(*int64)(unsafe.Add(a, uint32(h)))
	E = dd
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4574(m, g, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bM = m.G1
	if bM == aE {
		L = g
		N = h
		ab = E
		O = aE
		goto b
	}
	goto ai
T:
	m.StepsLeft = b - 1
	Fn4573(m, g, n, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		L = g
		N = ah
		ab = as
		O = 2
		goto b
	}
	goto U
W:
	m.G0 = u + 16
	goto e
Y:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bT = Fn2806(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	ai = bS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16922462, u)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		L = ai
		N = aG
		ab = aW
		O = 3
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = c + 32
	ak = base.B2i32(l != e)
	if ak != 0 {
		al = ak
		w = aj
		goto t
	}
	de = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(aj))) = df
	ap = ak
	C = c + 16
	goto d
u:
	am = 0
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	i = c
	o = e
	aH = am
	aI = am
	F = 0
ak:
	ci = m.G1
	if ci == 2 {
		goto al
	}
	y = am
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	z = aH
	A = aI
ao:
	cs = m.G1
	if z != 0 {
		goto ap
	}
	aK = 1
aq:
	if aK != 0 {
		goto ar
	}
	an = z
	at = F
as:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(y == 2) != 0 {
		goto at
	}
au:
	aN = an
	aX = at
av:
	cD = m.G1
	if cD == 0 {
		goto aw
	}
	aO = aN
	aY = aX
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	ao = i
az:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(y == 3) != 0 {
		goto aA
	}
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
f:
	aP = 1
	cT = m.G1
	if cT == aP {
		V = f
		W = d
		X = al
		Y = w
		Z = e
		aa = aP
		goto a
	}
	goto v
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dg = *(*int64)(unsafe.Add(a, uint32(x)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = ce
	o = ch
	aH = cf
	aI = cg
	F = dg
	goto ak
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = R
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ac
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	goto f
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	y = co
	goto am
an:
	cq = m.G0
	aJ = cq - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	cr = Fn1042(m, o, 17209152)
	a = m.M
	b = m.StepsLeft
	z = base.B2i32(cr == 0)
	A = aJ
	goto ao
ap:
	aK = cs
	goto aq
ar:
	ct = m.G1
	aL = 0
	if base.B2i32(ct == aL)|base.B2i32(y == aL) != 0 {
		goto aD
	}
	j = z
aE:
	cw = m.G1
	if cw == 0 {
		goto aF
	}
	G = F
aG:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(y == 1) != 0 {
		goto aH
	}
aI:
	cA = m.G1
	if cA == 0 {
		aN = j
		aX = G
		goto av
	}
	an = j
	at = G
	goto as
aD:
	m.StepsLeft = b - 1
	cu = Fn1043(m, o, 17209152)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		P = i
		Q = z
		ac = F
		R = 0
		goto c
	}
	j = cu
	goto aE
aF:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	if cx&14336 == 6144 {
		aO = j
		aY = F
		goto ax
	}
	dh = *(*int64)(unsafe.Add(a, uint32(j)))
	G = dh
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4574(m, i, G)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cz = m.G1
	if cz == aM {
		P = i
		Q = j
		ac = G
		R = aM
		goto c
	}
	goto aI
at:
	m.StepsLeft = b - 1
	Fn4573(m, i, o, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		P = i
		Q = an
		ac = at
		R = 2
		goto c
	}
	goto au
aw:
	m.G0 = A + 16
	goto f
ay:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cG = Fn2806(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	ao = cF
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1016(m, ao, 16922462, A)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		P = ao
		Q = aO
		ac = aY
		R = 3
		goto c
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aQ = w
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	S = f - 2
	T = d + 8
	U = c + 48
	goto z
A:
	m.StepsLeft = b - 1
	cX = Fn1412(m, 928, S, T, U)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		V = S
		W = T
		X = U
		Y = C
		Z = e
		aa = 2
		goto a
	}
	aq = cX
	goto B
C:
	m.G0 = c - -64
	m.StepsLeft = b
	return aq
E:
	m.StepsLeft = b - 1
	Fn4903(m, ar, 2, -1)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		V = ar
		W = aR
		X = aS
		Y = aT
		Z = aU
		aa = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, af, c, g, L int32
	var s, h, t, ag, ah, ai, aj, ak, al, am, k, an, u, ao, N, O int32
	var P, ap, v, l, d, aq, ar, n, as, Q, at, au, i, av, aw, ax int32
	var w, x, ay, R, az, aA, y, z, o, p, aB, I, aC, S, T, aD int32
	var A, q, e, aE, aF, B, aG, aH, aI, U, aJ, aK, aL, J, K, aM int32
	var aN, aO, aP, C, D, E, F, G, H, aQ, aR, aS, aT, aU, aV, j int32
	var aW, aX, aY int32
	r = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	g = l1
	L = l2
	s = r
	h = r
	t = r
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = r
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	u = base.B2i32(c == 0)
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	v = u
	l = s
	d = t
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	n = v
m:
	as = m.G1
	Q = 0
	if base.B2i32(as == Q)|base.B2i32(k == Q) != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		y = n
		z = l
		o = h
		p = d
		goto b
	}
	i = n
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	w = l
	x = h
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
v:
	y = i
	z = w
	o = x
	p = d
b:
	aB = m.G1
	if aB != 0 {
		goto w
	}
	I = base.B2i32(g == 0)
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	A = I
	q = y
	e = z
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	B = A
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	U = B
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	J = U
	K = p
H:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
c:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = aa
	g = ab
	L = ac
	s = ad
	h = af
	t = ae
	goto e
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto g
h:
	u = L
	goto i
j:
	if u != 0 {
		y = u
		z = s
		o = h
		p = t
		goto b
	}
	N = c & 3
	if N != 0 {
		y = N
		z = s
		o = h
		p = t
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = O + 556
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	v = ap
	l = O
	d = P
	goto k
l:
	if v != 0 {
		i = v
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l+552)))
	n = ar
	goto m
n:
	m.StepsLeft = b - 1
	Fn1467(m, n, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		C = c
		D = n
		E = l
		F = h
		G = d
		H = 0
		goto a
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ax
	x = aw
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	R = 1
	az = m.G1
	if az == R {
		C = c
		D = i
		E = w
		F = x
		G = d
		H = R
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto v
w:
	I = c
	goto x
y:
	if I != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = S + 556
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	A = S
	q = T
	e = aD
	goto z
A:
	if e != 0 {
		U = A
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A+552)))
	B = aF
	goto B
C:
	m.StepsLeft = b - 1
	Fn1467(m, B, g)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		C = B
		D = q
		E = e
		F = o
		G = p
		H = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aL
	K = aK
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, g, J)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		C = J
		D = q
		E = e
		F = o
		G = K
		H = 3
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto c
L:
	m.StepsLeft = b
	return 0
}
func Fn1594(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var c, u, v, w, x, y, z, A, B, ag, ah, ai, aj, ak, al, am int32
	var C, an, i, j, k, l, o, p, D, E, ao, ap, q, aq, g, F int32
	var G, H, ar, as, at, au, I, av, J, h, K, aw, L, r, n, ax int32
	var N, ay, az, aA, O, aB, s, t, P, Q, aC, aD, R, aE, aF, aG int32
	var aH, aI, aJ, f, aK, aL, aM int32
	d = 0
	S = m.G1
	if S == 2 {
		goto a
	}
	c = l0
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
b:
	ag = m.G1
	if ag == 2 {
		goto c
	}
	C = d
d:
	an = m.G1
	if an == 0 {
		goto e
	}
	i = w
	j = x
	k = y
	l = z
	o = A
	p = B
f:
	D = u
	E = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if ao == 0 {
		goto h
	}
	q = D
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	r = q
	n = E
k:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(C == N) != 0 {
		goto l
	}
m:
	az = m.G1
	if az == 0 {
		D = r
		E = n
		goto g
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
a:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 36
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = X
	u = af
	v = Y
	w = Z
	x = aa
	y = ab
	z = ac
	A = ae
	B = ad
	goto b
q:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 36
	m.StepsLeft = b
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	C = am
	goto d
e:
	i = c + 412
	j = c + 404
	k = c + 408
	l = c + 420
	o = c + 416
	p = c + 604
	goto f
h:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	q = ap
	goto i
j:
	g = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == 1 {
		goto s
	}
	I = F - 1
	av = *(*int32)(unsafe.Add(a, uint32(I<<2+g)))
	J = g
	h = av
	K = I
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if h == 10 {
		g = J
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	L = h & (aw << 26 >> 31)
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	r = L
	n = h
	goto k
s:
	G = g + 2000
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	J = H
	h = as
	K = au
	goto t
l:
	m.StepsLeft = b - 1
	Fn1492(m, c, n)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto q
	}
	goto m
o:
	O = c + 424
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	s = c + 420
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(int32(uint32(t)>>1)) < uint32(aB) {
		goto u
	}
	R = t
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(s))) = t - 1
	P = c + 408
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q+2000)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aC
	m.StepsLeft = b - 1
	Fn6053(m, Q)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	R = aD
	goto v
}
func Fn1656(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bg, bh, bi, bj, bk, Z, bl, bm, bn, j, ay, k, bo, bp, bq int32
	var br, bs, bt, bu, g, bv, bw, bx, by, G, bz, bA, bB, az, bC, bD int32
	var aA, H, bE, aB, bF, bG, I, bH, J, bI, bJ, bK, bL, bM, l, bN int32
	var bO, bP, bQ, bR, bS, K, aa, ab, ac, ad, aC, bT, bU, bV, bW, bX int32
	var bY, bZ, aD, b0, b1, ae, b2, aE, b3, b4, aF, b5, b6, b7, b8, b9 int32
	var ca, cb, n, cc, cd, ce, aG, aH, cf, af, cg, c, aI, ch, v, ci int32
	var w, L, o, p, cj, ck, x, cl, cm, cn, co, cp, y, cq, cr, cs int32
	var ct, cu, e, aJ, aK, ag, ah, cv, cw, cx, cy, cz, cA, cB, N, cC int32
	var aL, O, P, cD, aM, cE, aN, cF, cG, f, cH, Q, ai, R, S, cI int32
	var aO, aP, T, U, cJ, aQ, cK, cL, aR, cM, aS, aj, cN, cO, aT, cP int32
	var aU, aV, ak, al, cQ, cR, cS, cT, aW, h, cU, am, an, ao, ap, aq int32
	var cV, cW, cX, cY, cZ, c0, z, c1, c2, c3, c4, c5, c6, aX, A, c7 int32
	var c8, aY, q, c9, aZ, da, db, dc, dd, V, de, B, df, dg, dh, di int32
	var dj, C, dk, dl, dm, dn, do, d, a0, a1, a2, a3, dp, dq, dr, ds int32
	var dt, du, dv, ar, dw, dx, a4, a5, a6, dy, W, as, at, au, dz, a7 int32
	var dA, dB, av, dC, X, dD, dE, a8, dF, i, dG, dH, a9, dI, ba, dJ int32
	var dK, bb, dL, dM, dN, bc, dO, bd, be, bf, dP, dQ, dR, dS, dT, dU int32
	var D, dV, dW, dX, dY, aw, dZ, E, F, d0, d1, d2, r, s, t, u int32
	var d3, d4, d5, d6, d7, d8, ax, d9, ea, eb int32
	Y = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	j = l0
	ay = Y
	k = Y
l:
	bo = m.G1
	if bo == 2 {
		goto m
	}
	g = Y
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	G = ay
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	H = G
r:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(g == aB) != 0 {
		goto s
	}
	I = H
t:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	af = j
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	c = af
	aI = I
x:
	ch = m.G1
	if ch != 0 {
		goto y
	}
	v = base.B2i32(c == 0)
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	o = v
	p = k
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
D:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	aX = o
H:
	A = aX
f:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	q = A
J:
	c9 = m.G1
	if q != 0 {
		goto K
	}
	aZ = 1
L:
	if aZ == 0 {
		aw = q
		goto g
	}
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	V = q
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	aw = V
g:
	dZ = m.G1
	if dZ == 0 {
		goto S
	}
	E = aw
	F = p
c:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	d2 = m.G1
	if d2 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	bm = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j = bl
	ay = bn
	k = bm
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = u
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = r
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = t
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	m.StepsLeft = b
	return 0
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	g = bu
	goto n
o:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	m.StepsLeft = b - 1
	by = Fn4896(m, bx)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(by != 0)
	goto p
q:
	if G != 0 {
		c = j
		aI = G
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	m.StepsLeft = b - 1
	az = Fn4907(m, bB)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto W
	}
	aA = 0
X:
	H = aA
	goto r
W:
	bC = *(*int32)(unsafe.Add(a, uint32(az+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	aA = bD
	goto X
s:
	m.StepsLeft = b - 1
	bF = Fn4347(m, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		r = j
		s = H
		t = k
		u = 0
		goto a
	}
	I = bF
	goto t
u:
	J = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	K = j
	aa = I
	ab = J
	ac = J
	ad = 1014
	aC = J
Z:
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	aD = J
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
	ae = aC
ad:
	b2 = m.G1
	aE = 0
	if base.B2i32(b2 == aE)|base.B2i32(aD == aE) != 0 {
		goto ae
	}
	aF = K
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = 1
	cf = m.G1
	if cf == aH {
		r = j
		s = I
		t = k
		u = aH
		goto a
	}
	af = aG
	goto v
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = bN
	aa = bO
	ab = bP
	ac = bQ
	ad = bR
	aC = bS
	goto Z
ah:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	aG = 0
	goto h
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aD = bZ
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	ae = b1
	goto ad
ae:
	m.StepsLeft = b - 1
	b3 = Fn869(m, K, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ah
	}
	aF = b3
	goto af
ag:
	aG = aF
	goto h
w:
	m.StepsLeft = b
	return af
y:
	v = aI
	goto z
A:
	if v != 0 {
		E = v
		F = k
		goto c
	}
	if c&3 != 0 {
		E = v
		F = k
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	L = w & 31
	if L == 27 {
		E = w
		F = L
		goto c
	}
	if w&2048 != 0 {
		E = w
		F = L
		goto c
	}
	o = w
	p = base.B2i32(L != 5)
	goto B
C:
	if p != 0 {
		A = o
		goto f
	}
	if o&49152 == 0 {
		A = o
		goto f
	}
	goto D
E:
	x = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	e = c
	aJ = x
	aK = x
	ag = x
	ah = x
aj:
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	N = x
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
	O = aJ
	P = aK
an:
	cD = m.G1
	if P != 0 {
		goto ao
	}
	aM = 1
ap:
	if aM == 0 {
		h = O
		goto b
	}
	cE = m.G1
	aN = 0
	if base.B2i32(cE == aN)|base.B2i32(N == aN) != 0 {
		goto aq
	}
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	Q = O
	ai = P
	R = ag
	S = ah
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	T = Q
	U = ai
av:
	cJ = m.G1
	if U != 0 {
		goto aw
	}
	aQ = 1
ax:
	if aQ != 0 {
		goto ay
	}
	aj = T
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	aU = aj
	aV = U
aB:
	ak = aU
	al = aV
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(N == 2) != 0 {
		goto aD
	}
aE:
	cS = m.G1
	if cS == 0 {
		goto aF
	}
	aW = ak
aG:
	h = aW
b:
	cU = m.G1
	if cU == 0 {
		goto aH
	}
i:
	c4 = m.G1
	if c4 == 1 {
		r = c
		s = o
		t = p
		u = 2
		goto a
	}
	goto F
ai:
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
	e = cq
	aJ = cu
	aK = cr
	ag = ct
	ah = cs
	goto aj
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aq
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ao
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	goto i
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	N = cB
	goto al
am:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aL
	P = base.B2i32(aL&1074321408 == 0)
	goto an
ao:
	aM = cD
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		am = O
		an = P
		ao = ag
		ap = ah
		aq = 0
		goto d
	}
	goto ar
as:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&8192 == 0 {
		h = f
		goto b
	}
	if f&1073745920 == 0 {
		h = f
		goto b
	}
	if e == 0 {
		h = f
		goto b
	}
	if e&3 != 0 {
		h = f
		goto b
	}
	if f&31 == 27 {
		h = f
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Q = f
	ai = 1
	R = base.B2i32(uint32(f&532676608) < 12582912)
	S = cH
	goto at
au:
	if R != 0 {
		ak = Q
		al = ai
		goto aC
	}
	aO = 127
	aP = int32(uint32(Q)>>22) & aO
	T = aP
	U = base.B2i32(aP != aO)
	goto av
aw:
	aQ = cJ
	goto ax
ay:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(N == 1) != 0 {
		goto aI
	}
	aS = T
aJ:
	aj = aS
	goto az
aI:
	m.StepsLeft = b - 1
	cL = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cM = m.G1
	if cM == aR {
		am = T
		an = U
		ao = R
		ap = S
		aq = aR
		goto d
	}
	aS = cL
	goto aJ
aA:
	m.StepsLeft = b - 1
	cO = Fn611(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = cO + 12
	cP = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = aT
	aV = cP
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn3975(m, e, S, 0, al)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		am = ak
		an = al
		ao = R
		ap = S
		aq = 2
		goto d
	}
	goto aE
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = cT
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = h & -3145729
	goto i
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = c6
	goto H
I:
	if A&32768 != 0 {
		goto aK
	}
	aY = int32(uint32(A)>>16) & 15
aL:
	q = base.B2i32(aY == 0)
	goto J
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aY = c8
	goto aL
K:
	aZ = c9
	goto L
M:
	m.StepsLeft = b - 1
	Fn1626(m, c, 1015, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		r = c
		s = q
		t = p
		u = 3
		goto a
	}
	goto N
O:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if dd&-33521664 != 32768 {
		aw = q
		goto g
	}
	V = c + 12
	goto P
Q:
	B = 0
	df = m.G1
	if df == 2 {
		goto aM
	}
	d = V
	a0 = B
	a1 = B
	a2 = B
	a3 = B
aN:
	dp = m.G1
	if dp == 2 {
		goto aO
	}
	ar = B
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	W = a0
	as = a1
	at = a2
	au = a3
aR:
	dz = m.G1
	a7 = 0
	if base.B2i32(dz == a7)|base.B2i32(ar == a7) != 0 {
		goto aS
	}
	av = at
aT:
	dC = m.G1
	if dC != 0 {
		goto aU
	}
	X = W << 1
aV:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ar == 1) != 0 {
		goto aW
	}
	i = X
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
e:
	dY = m.G1
	if dY == 1 {
		r = c
		s = V
		t = p
		u = 4
		goto a
	}
	goto R
aM:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(C)+16))
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = dk
	a0 = do
	a1 = dl
	a2 = dm
	a3 = dn
	goto aN
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bf
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = au
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	goto e
aO:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ar = dv
	goto aP
aQ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a4 = int32(1) << (uint(dx) % 32)
	a5 = d + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(a4) < uint32(a6<<2) {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = a6
	as = dy
	at = a4
	au = a5
	goto aR
aS:
	m.StepsLeft = b - 1
	dA = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bd = W
		be = at
		bf = 0
		goto j
	}
	av = dA
	goto aT
aU:
	X = W
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn3934(m, av, as, X)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dF = m.G1
	if dF == a8 {
		bd = X
		be = av
		bf = a8
		goto j
	}
	i = dE
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3950(m, i, d)
	a = m.M
	b = m.StepsLeft
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dH)
	a9 = 1
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d+a9))) = uint16(dI)
	ba = d + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Fn1451(m, dJ)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(ba))) = dK
	bb = d + 28
	dL = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	Fn1451(m, dL)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dM
	m.StepsLeft = b - 1
	Fn1451(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = dN
	bc = d + 4
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + a9
	goto e
S:
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		r = c
		s = E
		t = F
		u = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, ak, al, am, an, i, ao, ap, aq, ar, as, e, j, N, O int32
	var C, at, au, av, aw, ax, ay, az, g, aA, P, Q, D, f, aB, R int32
	var aC, aD, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var S, aR, aS, T, aT, aU, aV, aW, aX, aY, U, aZ, a0, a1, a2, a3 int32
	var V, a4, d, a5, h, a6, W, X, a7, Y, E, a8, a9, v, w, ba int32
	var bb, Z, bc, aa, bd, k, ab, be, bf, l, bg, F, bh, bi, bj, bk int32
	var bl, ac, bm, bn, c, ad, bo, bp, bq, br, bs, bt, bu, ae, bv, x int32
	var af, bw, bx, G, H, by, ag, bz, bA, ah, y, bB, bC, bD, bE, bF int32
	var bG, bH, ai, bI, bJ, bK, z, bL, A, bM, bN, bO, bP, I, B, J int32
	var bQ, bR, K, L, bS, bT, bU, n, o, p, q, r, bV, bW, bX, bY int32
	var bZ, b0, s, b1, b2, b3 int32
	t = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	e = l0
	j = l1
	N = t
	O = t
	C = t
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	g = t
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	D = N
	f = O
l:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(g == R) != 0 {
		goto m
	}
	d = D
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	h = base.B2i32(d == 2)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	v = j
	w = d
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	aa = v
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	k = aa
	ab = w
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	l = ab
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	A = e
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	I = A
	B = k
	J = l
d:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	K = I
	L = B
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ao
	j = as
	N = ap
	O = aq
	C = ar
	goto h
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = r
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	m.StepsLeft = b
	return 0
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto j
k:
	P = m.G0
	Q = P - 32
	m.G0 = Q
	D = P
	f = Q
	goto l
m:
	aC = m.G1
	if aC == 2 {
		goto K
	}
	u = j
L:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto M
	}
	S = 0
N:
	if base.B2i32(aJ == 0)|base.B2i32(S == 0) != 0 {
		goto O
	}
	T = u
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = m.G1
	if a4 == 1 {
		n = e
		o = j
		p = D
		q = C
		r = 0
		goto a
	}
	d = V
	goto n
K:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto L
R:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + U
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + U
	V = 0
	goto e
M:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = aQ
	goto N
O:
	m.StepsLeft = b - 1
	aR = Fn2847(m, u, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto R
	}
	T = aR
	goto P
Q:
	V = T
	goto e
o:
	h = C
	goto p
q:
	if h != 0 {
		k = j
		ab = d
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if W&8192 == 0 {
		goto S
	}
	Y = int32(uint32(W)>>15) & 127
	if Y != 2 {
		I = e
		B = Y
		J = d
		goto d
	}
	E = d + 8
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	a9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	v = a8
	w = a9
	goto r
S:
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if X != 2 {
		I = e
		B = X
		J = d
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = a7
	goto T
s:
	m.StepsLeft = b - 1
	bb = Fn1661(m, e, v, w)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bc = m.G1
	if bc == Z {
		n = e
		o = v
		p = w
		q = h
		r = Z
		goto a
	}
	aa = bb
	goto t
u:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
w:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bf
	goto x
y:
	F = 0
	bh = m.G1
	if bh == 2 {
		goto U
	}
	c = k
	ad = F
V:
	bo = m.G1
	if bo == 2 {
		goto W
	}
	ae = F
X:
	bv = m.G1
	if bv == 0 {
		goto Y
	}
	x = ad
	af = F
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
	H = x
ab:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(ae == ag) != 0 {
		goto ac
	}
	ah = H
ad:
	y = ah
c:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		n = e
		o = k
		p = l
		q = h
		r = 2
		goto a
	}
	A = z
	goto z
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c = bm
	ad = bn
	goto V
af:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	z = 0
	goto b
W:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = bu
	goto X
Y:
	if c == 2 {
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	x = 16823582
	af = base.B2i32(c&254 == 14)
	goto Z
ag:
	z = 16824280
	goto b
ah:
	z = 16811085
	goto b
aa:
	if af != 0 {
		y = x
		goto c
	}
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 == 20 {
		y = x
		goto c
	}
f:
	if c == 6 {
		goto ai
	}
	G = 16839630
aj:
	switch c {
	case 0, 6:
		y = G
		goto c
	default:
	}
	H = G
	goto ab
ai:
	G = 16834881
	goto aj
ac:
	m.StepsLeft = b - 1
	bz = Fn4778(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto af
	}
	ah = bz
	goto ad
ae:
	z = y
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, l, 16897698, f)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = A
		o = k
		p = l
		q = h
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bR
	L = f + 16
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16905243, L)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		n = K
		o = L
		p = J
		q = h
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, c, i int32
	var j, S, T, k, l, aC, aD, aE, aF, aG, aH, aI, q, aJ, U, n int32
	var o, aK, aL, B, aM, V, aN, aO, r, aP, C, W, X, Y, s, p int32
	var t, g, Z, h, aQ, aR, u, aS, aT, v, aU, aV, aW, aX, aY, aZ int32
	var aa, a0, a1, w, D, a2, a3, a4, a5, a6, a7, a8, a9, ab, ba, bb int32
	var ac, bc, bd, be, bf, bg, bh, bi, ad, bj, bk, bl, ae, af, bm, x int32
	var bn, ag, ah, bo, ai, y, aj, ak, al, am, bp, E, an, ao, bq, z int32
	var F, G, H, I, J, br, A, bs, bt, bu, ap, bv, bw, bx, K, L int32
	var N, O, P, Q, R, by, bz, bA, bB, bC, bD, e, bE, bF, bG int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	i = l1
	j = f
	S = f
	T = f
	k = f
	l = f
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	q = f
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	n = S
	o = T
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	B = n
l:
	aM = m.G1
	V = 0
	if base.B2i32(aM == V)|base.B2i32(q == V) != 0 {
		goto m
	}
	r = o
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	X = c
	Y = B
	s = r
	p = k
	t = l
p:
	g = X
	Z = j
	h = Y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	u = Z
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	v = u
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	x = v
w:
	bn = m.G1
	if x != 0 {
		goto x
	}
	ag = 1
y:
	if ag == 0 {
		E = g
		an = x
		ao = h
		goto z
	}
	ah = x
A:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	ak = g
	al = ah
	am = h
C:
	bp = m.G1
	if bp == 0 {
		goto a
	}
	E = ak
	an = al
	ao = am
z:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	z = E
	F = an
	G = ao
	H = s
	I = p
	J = t
c:
	br = m.G1
	if br != 0 {
		goto E
	}
	A = z + 12
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(q == 2) != 0 {
		goto G
	}
	ap = A
H:
	bv = m.G1
	if ap|bv == 0 {
		goto a
	}
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
a:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 28
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = av
	i = aB
	j = ax
	S = aw
	T = ay
	k = az
	l = aA
	goto f
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = R
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	m.StepsLeft = b
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	q = aI
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	n = U
	o = U & 32768
	goto j
k:
	if o != 0 {
		z = c
		F = j
		G = n
		H = o
		I = k
		J = l
		goto c
	}
	aL = base.B2i32(n&983040 == 0)
	if n&983040 == 0 {
		goto a
	}
	B = aL
	goto l
m:
	m.StepsLeft = b - 1
	aN = Fn1616(m, i, 1005)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		K = c
		L = j
		N = B
		O = o
		P = k
		Q = l
		R = 0
		goto b
	}
	r = aN
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&32768 != 0 {
		z = c
		F = j
		G = C
		H = r
		I = k
		J = l
		goto c
	}
	W = int32(uint32(C)>>20) & 15
	if W == 0 {
		goto a
	}
	X = 0
	Y = c + 16
	s = r & 255
	p = W
	t = c + 12
	goto p
r:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	u = base.B2i32(s != aR)
	goto s
t:
	if u != 0 {
		ah = u
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	v = aT
	goto u
v:
	aV = m.G1
	if aV == 2 {
		goto L
	}
	w = i
	D = v
M:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	ab = 0
O:
	if base.B2i32(a2 == 0)|base.B2i32(ab == 0) != 0 {
		goto P
	}
	ac = w
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	bm = m.G1
	if bm == af {
		K = g
		L = v
		N = h
		O = s
		P = p
		Q = t
		R = af
		goto b
	}
	x = ae
	goto w
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = a0
	D = a1
	goto M
S:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = D
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	ae = 0
	goto d
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = a9
	goto O
P:
	m.StepsLeft = b - 1
	ba = Fn1612(m, w, D)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto S
	}
	ac = ba
	goto Q
R:
	ae = base.B2i32(ac == 0)
	goto d
x:
	ag = bn
	goto y
B:
	ai = h + 8
	y = g + 1
	aj = base.B2i32(p != y)
	if p != y {
		g = y
		Z = aj
		h = ai
		goto q
	}
	ak = y
	al = aj
	am = ai
	goto C
D:
	if E == 4 {
		goto a
	}
	goto I
E:
	A = z
	goto F
G:
	m.StepsLeft = b - 1
	bt = Fn3944(m, A, i, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		K = A
		L = F
		N = G
		O = H
		P = I
		Q = J
		R = 2
		goto b
	}
	ap = bt
	goto H
J:
	m.StepsLeft = b
	return 6
K:
	m.StepsLeft = b
	return 0
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp, c, f, aD, L int32
	var aE, bq, br, bs, bt, bu, bv, bw, k, bx, by, aF, q, h, bz, r int32
	var N, s, O, bA, aG, ah, bB, aH, t, bC, bD, bE, bF, bG, u, bH int32
	var bI, bJ, bK, bL, e, aI, aJ, ai, aj, bM, bN, bO, bP, bQ, bR, bS int32
	var P, bT, aK, Q, R, bU, aL, bV, aM, bW, bX, g, bY, S, ak, T int32
	var U, bZ, aN, aO, V, W, b0, aP, b1, b2, aQ, b3, aR, al, b4, b5 int32
	var aS, b6, aT, aU, am, an, b7, b8, b9, ca, aV, i, cb, ao, ap, aq int32
	var ar, as, cc, cd, ce, cf, cg, ch, v, ci, cj, ck, cl, at, cm, X int32
	var l, cn, co, aW, cp, au, cq, Y, cr, Z, aX, aY, w, aa, ab, cs int32
	var x, ct, cu, cv, cw, cx, y, cy, cz, cA, cB, cC, d, aZ, a0, a1 int32
	var a2, cD, cE, cF, cG, cH, cI, cJ, av, cK, cL, a3, a4, a5, cM, ac int32
	var aw, ax, ay, cN, a6, cO, cP, az, cQ, ad, cR, cS, a7, cT, j, cU int32
	var cV, a8, cW, a9, cX, cY, ba, cZ, c0, c1, bb, c2, bc, bd, be, c3 int32
	var c4, c5, c6, c7, c8, z, c9, da, db, dc, dd, aA, n, ae, de, df int32
	var dg, dh, aB, aC, di, dj, dk, bf, af, ag, A, dl, o, B, C, D int32
	var dm, dn, do, E, F, G, H, I, dp, dq, dr, ds, dt, du, J, dv int32
	var dw, dx int32
	K = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	c = l0
	f = l1
	aD = K
	L = K
	aE = K
l:
	bq = m.G1
	if bq == 2 {
		goto m
	}
	k = K
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	q = aD
	h = aE
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	s = q
	O = L
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	ah = s
t:
	bB = m.G1
	aH = 0
	if base.B2i32(bB == aH)|base.B2i32(k == aH) != 0 {
		goto u
	}
v:
	at = ah
g:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	X = at
	l = O
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	au = X
z:
	cq = m.G1
	if cq != 0 {
		goto A
	}
	Y = base.B2i32(au == 0)
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	w = c
	aa = f
	ab = Y
D:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	dd = m.G1
	if dd == 0 {
		af = w
		ag = aa
		A = ab
		goto d
	}
	aA = w
	n = aa
	ae = ab
h:
	de = m.G1
	if de == 0 {
		goto G
	}
	aC = aA
H:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	bf = ae
J:
	af = aC
	ag = n
	A = bf
d:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	o = af
	B = ag
	C = A
	D = l
c:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bl
	f = bp
	aD = bm
	L = bn
	aE = bo
	goto l
b:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = I
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(J))) = E
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	m.StepsLeft = b
	return 0
m:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	k = bw
	goto n
o:
	by = m.G0
	aF = by - 16
	m.G0 = aF
	q = base.B2i32(c == 0)
	h = aF
	goto p
q:
	if q != 0 {
		o = c
		B = f
		C = q
		D = L
		goto c
	}
	if c&3 != 0 {
		o = c
		B = f
		C = q
		D = L
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	N = r & 31
	if N == 27 {
		o = c
		B = f
		C = r
		D = N
		goto c
	}
	if r&2048 != 0 {
		o = c
		B = f
		C = r
		D = N
		goto c
	}
	s = r
	O = base.B2i32(N != 5)
	goto r
s:
	if O != 0 {
		at = s
		goto g
	}
	aG = base.B2i32(s&49152 == 0)
	if s&49152 == 0 {
		at = aG
		goto g
	}
	ah = aG
	goto t
u:
	t = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	e = c
	aI = t
	aJ = t
	ai = t
	aj = t
P:
	bM = m.G1
	if bM == 2 {
		goto Q
	}
	P = t
R:
	bT = m.G1
	if bT == 0 {
		goto S
	}
	Q = aI
	R = aJ
T:
	bU = m.G1
	if R != 0 {
		goto U
	}
	aL = 1
V:
	if aL == 0 {
		i = Q
		goto a
	}
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(P == aM) != 0 {
		goto W
	}
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	S = Q
	ak = R
	T = ai
	U = aj
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	V = S
	W = ak
ab:
	b0 = m.G1
	if W != 0 {
		goto ac
	}
	aP = 1
ad:
	if aP != 0 {
		goto ae
	}
	al = V
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	aT = al
	aU = W
ah:
	am = aT
	an = aU
ai:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(P == 2) != 0 {
		goto aj
	}
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
	aV = am
am:
	i = aV
a:
	cb = m.G1
	if cb == 0 {
		goto an
	}
i:
	cl = m.G1
	if cl == 1 {
		E = c
		F = f
		G = ah
		H = O
		I = 0
		goto b
	}
	goto v
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bH
	aI = bL
	aJ = bI
	ai = bK
	aj = bJ
	goto P
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = as
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	goto i
Q:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = bS
	goto R
S:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aK
	R = base.B2i32(aK&1074321408 == 0)
	goto T
U:
	aL = bU
	goto V
W:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		ao = Q
		ap = R
		aq = ai
		ar = aj
		as = 0
		goto e
	}
	goto X
Y:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&8192 == 0 {
		i = g
		goto a
	}
	if g&1073745920 == 0 {
		i = g
		goto a
	}
	if e == 0 {
		i = g
		goto a
	}
	if e&3 != 0 {
		i = g
		goto a
	}
	if g&31 == 27 {
		i = g
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+8)))
	S = g
	ak = 1
	T = base.B2i32(uint32(g&532676608) < 12582912)
	U = bY
	goto Z
aa:
	if T != 0 {
		am = S
		an = ak
		goto ai
	}
	aN = 127
	aO = int32(uint32(S)>>22) & aN
	V = aO
	W = base.B2i32(aO != aN)
	goto ab
ac:
	aP = b0
	goto ad
ae:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(P == 1) != 0 {
		goto ao
	}
	aR = V
ap:
	al = aR
	goto af
ao:
	m.StepsLeft = b - 1
	b2 = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b3 = m.G1
	if b3 == aQ {
		ao = V
		ap = W
		aq = T
		ar = U
		as = aQ
		goto e
	}
	aR = b2
	goto ap
ag:
	m.StepsLeft = b - 1
	b5 = Fn611(m, al)
	a = m.M
	b = m.StepsLeft
	aS = b5 + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = aS
	aU = b6
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn3975(m, e, U, 0, an)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		ao = am
		ap = an
		aq = T
		ar = U
		as = 2
		goto e
	}
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = ca
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -3145729
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	X = h + 12
	l = h + 8
	goto x
y:
	m.StepsLeft = b - 1
	co = Fn1653(m, c, X, l)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cp = m.G1
	if cp == aW {
		E = c
		F = f
		G = X
		H = l
		I = aW
		goto b
	}
	au = co
	goto z
A:
	Y = au
	goto B
C:
	if Y != 0 {
		aA = c
		n = f
		ae = Y
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z == 10 {
		aA = c
		n = f
		ae = Z
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(aX&-33521664 != 32768)
	if aX&-33521664 != 32768 {
		af = c
		ag = aY
		A = Z
		goto d
	}
	w = c + 12
	aa = aY
	ab = Z
	goto D
E:
	x = 0
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	d = w
	aZ = x
	a0 = x
	a1 = x
	a2 = x
ar:
	cD = m.G1
	if cD == 2 {
		goto as
	}
	av = x
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	ac = aZ
	aw = a0
	ax = a1
	ay = a2
av:
	cN = m.G1
	a6 = 0
	if base.B2i32(cN == a6)|base.B2i32(av == a6) != 0 {
		goto aw
	}
	az = ax
ax:
	cQ = m.G1
	if cQ != 0 {
		goto ay
	}
	ad = ac << 1
az:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(av == 1) != 0 {
		goto aA
	}
	j = ad
aB:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
f:
	dc = m.G1
	if dc == 1 {
		E = w
		F = aa
		G = ab
		H = l
		I = 2
		goto b
	}
	goto F
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = cy
	aZ = cC
	a0 = cz
	a1 = cA
	a2 = cB
	goto ar
j:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = be
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ay
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	goto f
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	av = cJ
	goto at
au:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a3 = int32(1) << (uint(cL) % 32)
	a4 = d + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a3) < uint32(a5<<2) {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ac = a5
	aw = cM
	ax = a3
	ay = a4
	goto av
aw:
	m.StepsLeft = b - 1
	cO = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		bc = ac
		bd = ax
		be = 0
		goto j
	}
	az = cO
	goto ax
ay:
	ad = ac
	goto az
aA:
	m.StepsLeft = b - 1
	cS = Fn3934(m, az, aw, ad)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cT = m.G1
	if cT == a7 {
		bc = ad
		bd = az
		be = a7
		goto j
	}
	j = cS
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3950(m, j, d)
	a = m.M
	b = m.StepsLeft
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cV)
	a8 = 1
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	*(*uint16)(unsafe.Add(a, uint32(d+a8))) = uint16(cW)
	a9 = d + 16
	cX = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Fn1451(m, cX)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY
	ba = d + 28
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Fn1451(m, cZ)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(ba))) = c0
	m.StepsLeft = b - 1
	Fn1451(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c1
	bb = d + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = c2 + a8
	goto f
G:
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	dg = *(*int32)(unsafe.Add(a, uint32(df+8)))
	m.StepsLeft = b - 1
	dh = Fn4896(m, dg)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(dh != 0)
	if aB != 0 {
		aC = aB
		goto H
	}
	af = aB
	ag = n
	A = 2
	goto d
I:
	m.StepsLeft = b - 1
	dj = Fn5057(m, n)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		E = aC
		F = n
		G = ae
		H = l
		I = 3
		goto b
	}
	bf = dj
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return A
L:
	m.StepsLeft = b - 1
	Fn1119(m, o)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		E = o
		F = B
		G = C
		H = D
		I = 4
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, a8, a9, ba, i, n int32
	var f, af, ag, ah, ai, bb, bc, bd, be, bf, bg, bh, o, bi, bj, aj int32
	var bk, bl, ak, bm, w, x, j, y, bn, al, am, bo, bp, bq, br, bs int32
	var p, bt, bu, bv, bw, bx, O, P, Q, R, an, by, bz, bA, bB, bC int32
	var bD, bE, ao, bF, S, ap, bG, aq, ar, T, U, bH, as, z, at, bI int32
	var bJ, au, bK, bL, bM, bN, bO, bP, bQ, q, bR, bS, bT, av, bU, d int32
	var bV, bW, aw, bX, ax, V, A, bY, bZ, ay, b0, k, b1, b2, B, az int32
	var C, r, aA, aB, b3, b4, D, s, b5, b6, b7, W, b8, aC, X, aD int32
	var aE, aF, aG, aH, aI, b9, ca, Y, cb, Z, cc, t, cd, ce, cf, cg int32
	var ch, u, ci, cj, ck, cl, cm, c, aJ, aK, aL, aM, cn, co, cp, cq int32
	var cr, cs, ct, aa, cu, cv, aN, aO, aP, cw, E, ab, ac, ad, cx, aQ int32
	var cy, cz, ae, cA, F, cB, cC, aR, cD, g, cE, cF, aS, cG, aT, cH int32
	var cI, aU, cJ, cK, cL, aV, cM, aW, aX, aY, cN, cO, cP, cQ, cR, cS int32
	var v, cT, cU, cV, cW, cX, G, H, I, J, K, L, N, cY, cZ, c0 int32
	var c1, c2, c3, h, c4, c5, c6 int32
	l = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	i = l0
	n = l1
	f = l2
	af = l
	ag = l
	ah = l
	ai = l
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	o = l
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	w = af
	x = ag
	j = ah
	y = ai
k:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(o == al) != 0 {
		goto l
	}
	d = x
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	V = w
	A = y
o:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	k = f
q:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto r
	}
	B = base.B2i32(i <= 0)
s:
	if B != 0 {
		goto t
	}
	az = 1
u:
	if az != 0 {
		goto v
	}
	aF = i
	aG = n
	aH = B
	aI = A
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	Y = aF
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	Z = Y
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
c:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = a4
	n = ba
	f = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	goto g
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = N
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 28
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = bh
	goto i
j:
	bj = m.G0
	aj = bj - 16
	m.G0 = aj
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl&32768 != 0 {
		goto D
	}
	ak = 48
E:
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	w = bm
	x = bk
	j = aj
	y = ak
	goto k
D:
	ak = 44
	goto E
l:
	am = 0
	bo = m.G1
	if bo == 2 {
		goto F
	}
	O = x
	P = w
	Q = 8
	R = y
	an = am
G:
	by = m.G1
	if by == 2 {
		goto H
	}
	ao = am
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	T = O
	U = an
K:
	bH = m.G1
	as = 0
	if base.B2i32(bH == as)|base.B2i32(ao == as) != 0 {
		goto L
	}
	au = T
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		G = i
		H = n
		I = f
		J = w
		K = x
		L = y
		N = 0
		goto a
	}
	d = av
	goto m
F:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	O = bt
	P = bu
	Q = bv
	R = bw
	an = bx
	goto G
O:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	av = 0
	goto d
H:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ao = bE
	goto I
J:
	S = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if S != 0 {
		goto P
	}
	aq = S
	ar = 0
Q:
	T = aq
	U = ar
	goto K
P:
	ap = S + 12
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bG
	goto Q
L:
	z = 0
	at = 1
	m.StepsLeft = b - 1
	bI = Fn1438(m, U, P, Q, z, z, z, at, R)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == at {
		goto O
	}
	au = bI
	goto M
N:
	av = au
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = bW & 32768
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = aw | bX&-32769
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	V = ax
	A = aw
	goto o
p:
	m.StepsLeft = b - 1
	bZ = Fn1635(m, d, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	b0 = m.G1
	if b0 == ay {
		G = i
		H = n
		I = f
		J = V
		K = d
		L = A
		N = ay
		goto a
	}
	k = bZ
	goto q
r:
	B = V
	goto s
t:
	az = b1
	goto u
v:
	C = i
	r = n
	aA = B
	aB = A
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	D = aA
	s = aB
T:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto U
	}
	W = D
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	aD = C
	aE = r
X:
	aF = aD
	aG = aE
	aH = W
	aI = s
	goto w
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b4
	D = j + 12
	s = j + 8
	goto T
U:
	m.StepsLeft = b - 1
	b6 = Fn1653(m, k, D, s)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		G = C
		H = r
		I = k
		J = D
		K = d
		L = s
		N = 2
		goto a
	}
	W = b6
	goto V
W:
	aC = r + 4
	X = C - 1
	if X != 0 {
		C = X
		r = aC
		aA = W
		aB = s
		goto R
	}
	aD = X
	aE = aC
	goto X
x:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = base.B2i32(ca&-33521664 != 32768)
	goto y
z:
	if Y != 0 {
		goto c
	}
	Z = k + 12
	goto A
B:
	t = 0
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	c = Z
	aJ = t
	aK = t
	aL = t
	aM = t
Z:
	cn = m.G1
	if cn == 2 {
		goto aa
	}
	aa = t
ab:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
	E = aJ
	ab = aK
	ac = aL
	ad = aM
ad:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(aa == aQ) != 0 {
		goto ae
	}
	ae = ac
af:
	cA = m.G1
	if cA != 0 {
		goto ag
	}
	F = E << 1
ah:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aa == 1) != 0 {
		goto ai
	}
	g = F
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
b:
	cW = m.G1
	if cW == 1 {
		G = Z
		H = aG
		I = k
		J = aH
		K = d
		L = aI
		N = 3
		goto a
	}
	goto c
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ci
	aJ = cm
	aK = cj
	aL = ck
	aM = cl
	goto Z
e:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aY
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	goto b
aa:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aa = ct
	goto ab
ac:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aN = int32(1) << (uint(cv) % 32)
	aO = c + 12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(aN) < uint32(aP<<2) {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	E = aP
	ab = cw
	ac = aN
	ad = aO
	goto ad
ae:
	m.StepsLeft = b - 1
	cy = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aW = E
		aX = ac
		aY = 0
		goto e
	}
	ae = cy
	goto af
ag:
	F = E
	goto ah
ai:
	m.StepsLeft = b - 1
	cC = Fn3934(m, ae, ab, F)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cD = m.G1
	if cD == aR {
		aW = F
		aX = ae
		aY = aR
		goto e
	}
	g = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3950(m, g, c)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cF)
	aS = 1
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c+aS))) = uint16(cG)
	aT = c + 16
	cH = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b - 1
	Fn1451(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cI
	aU = c + 28
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn1451(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cK
	m.StepsLeft = b - 1
	Fn1451(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = cL
	aV = c + 4
	cM = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cM + aS
	goto b
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return k
}
func Fn1866(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ap, aq, ar, as, at, f, au, av, aw, ax, ay, c, F, q, r int32
	var G, az, aA, aB, aC, aD, aE, aF, s, aG, H, aH, I, J, d, l int32
	var K, L, e, N, aI, g, n, aJ, aK, aL, t, O, u, P, aM, Q int32
	var R, S, h, T, v, U, V, w, W, X, Y, i, Z, x, aa, ab int32
	var y, ac, o, z, aN, ad, aO, aP, ae, aQ, A, B, aR, af, ag, p int32
	var ah, C, aS, aT, aU, D, aV, ai, aW, aX, E, aj, aY, aZ, ak, al int32
	var am, an, ao, a0, a1, a2, a3, a4, a5, j, a6, a7, a8 int32
	k = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	F = l1
	q = k
	r = k
	G = k
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	s = k
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	o = F
	z = G
k:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(s == ad) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	A = o
	B = q
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	af = A
	ag = z
q:
	p = af
	ah = r
	C = ag
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto s
	}
	D = ah
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = au
	F = av
	q = ay
	r = aw
	G = ax
	goto g
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ao
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = aF
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	I = 0
	J = base.B2i32(aH&32 == I)
	if J != I {
		o = H
		z = J
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if d != 0 {
		goto y
	}
z:
	if c == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if X != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b
	return 2
y:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l <= 0 {
		goto e
	}
	K = l & 3
	L = 0
	if 4 <= uint32(l) {
		goto B
	}
	O = L
C:
	u = d + O*12 + 8
	P = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = 0
	Q = P - 1
	if Q != 0 {
		u = u + 12
		P = Q
		goto D
	}
e:
	if d == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
b:
	goto z
B:
	e = d + 44
	N = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e-36)))
	g = 4
	n = 0
	*(*int32)(unsafe.Add(a, uint32(aI+g))) = n
	aJ = *(*int32)(unsafe.Add(a, uint32(e-24)))
	*(*int32)(unsafe.Add(a, uint32(aJ+g))) = n
	aK = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(aK+g))) = n
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aL+g))) = n
	t = N + g
	if t != l&2147483644 {
		e = e + 48
		N = t
		goto F
	}
	if K == 0 {
		goto e
	}
	O = t
	goto C
E:
	S = *(*int32)(unsafe.Add(a, uint32(R+552)))
	m.StepsLeft = b - 1
	h = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	T = S + 4
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(v) < uint32(h) {
		goto G
	}
	U = h
H:
	*(*int32)(unsafe.Add(a, uint32(T))) = v - U
	V = S + 632
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(w) < uint32(h) {
		goto I
	}
	W = h
J:
	*(*int32)(unsafe.Add(a, uint32(V))) = w - W
	goto b
G:
	U = v
	goto H
I:
	W = w
	goto J
A:
	Y = *(*int32)(unsafe.Add(a, uint32(X+552)))
	m.StepsLeft = b - 1
	i = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto a
	}
	Z = Y + 4
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(x) < uint32(i) {
		goto K
	}
	aa = i
L:
	*(*int32)(unsafe.Add(a, uint32(Z))) = x - aa
	ab = Y + 632
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(y) < uint32(i) {
		goto M
	}
	ac = i
N:
	*(*int32)(unsafe.Add(a, uint32(ab))) = y - ac
	goto a
K:
	aa = x
	goto L
M:
	ac = y
	goto N
l:
	m.StepsLeft = b - 1
	Fn1466(m, o)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		ak = o
		al = q
		am = r
		an = z
		ao = 0
		goto d
	}
	goto m
n:
	ae = c + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = base.B2i32(aQ <= 0)
	B = ae
	goto o
p:
	if A != 0 {
		goto c
	}
	af = 8
	ag = 0
	goto q
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+p)))
	D = aU
	goto t
u:
	m.StepsLeft = b - 1
	Fn1466(m, D)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aW = m.G1
	if aW == ai {
		ak = p
		al = B
		am = D
		an = C
		ao = ai
		goto d
	}
	goto v
w:
	E = C + 1
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	aY = base.B2i32(E < aj)
	if E < aj {
		p = p + 12
		ah = aY
		C = E
		goto r
	}
	goto c
x:
	m.StepsLeft = b
	return 0
}
func Fn1918(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, R, S, T, U, V, f, W, X, Y, Z, aa, e, b, v, w int32
	var o, ab, ac, ad, ae, af, ag, ah, p, ai, aj, ak, j, c, al, am int32
	var an, x, q, r, k, l, ao, y, z, ap, aq, s, ar, g, A, as int32
	var n, B, C, D, t, at, E, au, F, G, H, I, J, av, aw, K int32
	var ax, u, ay, L, az, aA, N, O, P, Q, aB, aC, aD, aE, aF, aG int32
	var h, aH, aI, aJ int32
	i = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	e = l0
	b = l1
	v = i
	w = i
	o = i
c:
	ab = m.G1
	if ab == 2 {
		goto d
	}
	p = i
e:
	ai = m.G1
	if ai == 0 {
		goto f
	}
	j = v
	c = w
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = j
	l = o
i:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(p == y) != 0 {
		goto j
	}
	s = k
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	g = s
	A = l
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	u = e
p:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	m.StepsLeft = d
	return
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = W
	b = aa
	v = X
	w = Y
	o = Z
	goto c
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = Q
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	m.StepsLeft = d
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto e
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+48)))
	j = ak
	c = aj
	goto g
h:
	if j != 0 {
		g = j
		A = o
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if am == 0 {
		goto t
	}
	q = 131072
u:
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	if q < c {
		goto v
	}
	r = q
w:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = r
	k = r
	l = b + 48
	goto i
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if an&16 != 0 {
		goto x
	}
	x = 8192
y:
	q = x
	goto u
x:
	x = 131072
	goto y
v:
	r = c
	goto w
j:
	z = 1
	m.StepsLeft = d - 1
	ap = Fn1544(m, k, z)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == z {
		N = e
		O = k
		P = l
		Q = 0
		goto a
	}
	s = ap
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	goto m
o:
	n = *(*int32)(unsafe.Add(a, uint32(b+56)))
	B = n + c
	C = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if !(B <= C) {
		ax = *(*int32)(unsafe.Add(a, _consts[34]))
		u = ax
		goto p
	}
	D = b + 52
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	if t < c {
		goto z
	}
	F = g
	G = t
	H = B
A:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = H
	I = G - c
	*(*int32)(unsafe.Add(a, uint32(D))) = I
	J = e + 12
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if av&32 != 0 {
		goto B
	}
	K = J
C:
	if c != 0 {
		goto D
	}
E:
	m.StepsLeft = d
	return
z:
	if n != 0 {
		goto F
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(b+60)))
	E = *(*int32)(unsafe.Add(a, uint32(b+56)))
	au = *(*int32)(unsafe.Add(a, uint32(b+48)))
	F = au
	G = at - E
	H = E + c
	goto A
F:
	base.MemoryCopy(m, g+C-n, g+t, n)
	goto G
B:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aw
	goto C
D:
	base.MemoryCopy(m, F+I, K, c)
	goto E
q:
	m.StepsLeft = d - 1
	Fn1016(m, u, 16859609, 0)
	a = m.M
	d = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		N = u
		O = g
		P = A
		Q = L
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, l, am, an, ao, ap, aq, d, O, n, P int32
	var Q, ar, as, at, au, av, aw, ax, h, ay, az, R, S, y, e, o int32
	var aA, T, i, U, aB, j, aC, F, aD, z, p, aE, V, W, aF, aG int32
	var A, X, Y, Z, q, r, f, c, aH, aa, G, B, k, aI, aJ, ab int32
	var aK, H, aL, C, aM, D, aN, aO, I, aP, aQ, aR, ac, J, E, K int32
	var L, aS, ad, ae, af, ag, aT, aU, N, aV, aW, aX, s, t, u, v int32
	var w, aY, aZ, a0, a1, a2, a3, x, a4, a5, a6 int32
	g = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	d = l0
	O = g
	n = g
	P = g
	Q = g
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	h = g
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	y = O
	e = P
	o = Q
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	i = y
	U = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = i
	p = n
m:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(h == V) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	Y = d
	Z = e
q:
	q = Y
	r = z
	f = p
	c = Z
b:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	B = q
	k = r
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	H = B
u:
	aL = m.G1
	if aL != 0 {
		goto v
	}
	C = base.B2i32(H == 0)
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	D = C
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	I = D
B:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	aR = m.G1
	if aR != 0 {
		goto E
	}
	ac = c
F:
	J = I
	E = ac
	K = f
	L = c
c:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	ad = J
	ae = E
	af = K
	ag = L
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	N = ad
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = am
	O = an
	n = aq
	P = ao
	Q = ap
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto g
h:
	az = m.G0
	R = az - 32
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = base.B2i32(S == 0)
	e = S
	o = R
	goto i
j:
	if y != 0 {
		ad = d
		ae = y
		af = n
		ag = e
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	i = T
	U = base.B2i32(T == 0)
	goto k
l:
	if U != 0 {
		q = d
		r = i
		f = n
		c = e
		goto b
	}
	if d == i {
		q = d
		r = i
		f = n
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aC = base.B2i32(j == 0)
	if j == 0 {
		q = d
		r = aC
		f = j
		c = e
		goto b
	}
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aD < F {
		q = d
		r = F
		f = j
		c = e
		goto b
	}
	z = F
	p = j
	goto m
n:
	W = 1
	m.StepsLeft = b - 1
	Fn1922(m, p, W)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == W {
		s = d
		t = z
		u = p
		v = e
		w = 0
		goto a
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = base.B2i32(A == 0)
	if A == 0 {
		J = X
		E = z
		K = p
		L = A
		goto c
	}
	Y = X
	Z = A
	goto q
r:
	aa = 0
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if G < aa {
		J = G
		E = aa
		K = f
		L = c
		goto c
	}
	B = G
	k = o + 12
	goto s
t:
	m.StepsLeft = b - 1
	aJ = Fn4431(m, B, k)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aK = m.G1
	if aK == ab {
		s = B
		t = k
		u = f
		v = c
		w = ab
		goto a
	}
	H = aJ
	goto u
v:
	C = H
	goto w
x:
	if C != 0 {
		I = C
		goto B
	}
	D = o + 12
	goto y
z:
	m.StepsLeft = b - 1
	Fn1925(m, c, 0, D)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = D
		t = k
		u = f
		v = c
		w = 2
		goto a
	}
	goto A
C:
	m.StepsLeft = b - 1
	Fn1922(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		s = I
		t = k
		u = f
		v = c
		w = 3
		goto a
	}
	goto D
E:
	ac = k
	goto F
G:
	m.G0 = o + 32
	m.StepsLeft = b
	return E
I:
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	N = aU
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		s = N
		t = ae
		u = af
		v = ag
		w = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1929(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, h, ah, ai, aj, ak, c, C, D, E, al int32
	var am, an, ao, ap, aq, ar, d, as, F, G, i, j, k, at, H, au int32
	var I, av, aw, ax, J, K, l, n, o, ay, L, az, N, aA, aB, aC int32
	var O, aD, aE, P, Q, p, q, r, aF, R, aG, aH, aI, aJ, S, e int32
	var T, U, f, V, x, W, X, y, Y, Z, aa, z, A, B, aK, ab int32
	var aL, aM, aN, aO, s, t, u, v, aP, aQ, aR, aS, aT, aU, w, aV int32
	var aW, aX int32
	g = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	c = l0
	C = g
	D = g
	E = g
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	d = g
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	i = C
	j = D
	k = E
h:
	at = m.G1
	H = 0
	if i&base.B2i32(at == H) == H {
		goto i
	}
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	l = i
	n = j
	o = k
l:
	ay = m.G1
	L = 0
	if l&base.B2i32(ay == L) == L {
		goto m
	}
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	p = l
	q = n
	r = o
p:
	aF = m.G1
	R = 0
	if p&base.B2i32(aF == R) == R {
		goto q
	}
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	z = p
	A = q
	B = r
t:
	aK = m.G1
	ab = 0
	if z&base.B2i32(aK == ab) == ab {
		goto u
	}
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = ah
	C = ak
	D = ai
	E = aj
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	d = ar
	goto f
g:
	F = c + 84
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = base.B2i32(G == 0)
	j = F
	k = G
	goto h
i:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(d == I) != 0 {
		goto y
	}
z:
	aw = m.G1
	if aw == 0 {
		goto A
	}
B:
	goto j
y:
	m.StepsLeft = b - 1
	Fn4682(m, k)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = i
		t = j
		u = k
		v = 0
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto B
k:
	J = c + 104
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = base.B2i32(K == 0)
	n = J
	o = K
	goto l
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	aB = m.G1
	if aB == 0 {
		goto E
	}
F:
	goto n
C:
	m.StepsLeft = b - 1
	Fn4682(m, o)
	a = m.M
	b = m.StepsLeft
	N = 1
	aA = m.G1
	if aA == N {
		s = l
		t = n
		u = o
		v = N
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto F
o:
	O = c + 12
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aD&-4101 | 4
	aE = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+72))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+68))) = aE
	P = c + 84
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	p = base.B2i32(Q == 0)
	q = P
	r = Q
	goto p
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
J:
	goto r
G:
	m.StepsLeft = b - 1
	Fn4682(m, r)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		s = p
		t = q
		u = r
		v = 2
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto J
s:
	S = c + 88
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	if e != 0 {
		goto K
	}
L:
	Z = c + 104
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = base.B2i32(aa == 0)
	A = Z
	B = aa
	goto t
K:
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if T != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto L
M:
	U = *(*int32)(unsafe.Add(a, uint32(T+552)))
	m.StepsLeft = b - 1
	f = Fn6057(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto b
	}
	V = U + 4
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(x) < uint32(f) {
		goto N
	}
	W = f
O:
	*(*int32)(unsafe.Add(a, uint32(V))) = x - W
	X = U + 632
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(y) < uint32(f) {
		goto P
	}
	Y = f
Q:
	*(*int32)(unsafe.Add(a, uint32(X))) = y - Y
	goto b
N:
	W = x
	goto O
P:
	Y = y
	goto Q
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
S:
	aN = m.G1
	if aN == 0 {
		goto T
	}
U:
	goto v
R:
	m.StepsLeft = b - 1
	Fn4682(m, B)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = z
		t = A
		u = B
		v = 3
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto U
w:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto x
}
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, a0, f, R, A, i int32
	var al, a1, a2, a3, a4, a5, a6, a7, g, a8, am, an, B, S, a9, ao int32
	var ba, bb, c, bc, t, bd, u, C, j, D, be, bf, v, bg, bh, bi int32
	var bj, bk, w, bl, bm, bn, bo, bp, d, ap, aq, T, U, bq, br, bs int32
	var bt, bu, bv, bw, E, bx, ar, F, G, by, as, bz, at, bA, bB, e int32
	var bC, H, V, I, J, bD, au, av, K, L, bE, aw, bF, bG, ax, bH int32
	var ay, W, bI, bJ, az, bK, aA, aB, X, Y, bL, bM, bN, bO, aC, h int32
	var bP, Z, aa, ab, ac, ad, bQ, bR, bS, bT, bU, bV, x, bW, bX, bY int32
	var aD, bZ, b0, y, b1, k, l, b2, b3, b4, ae, af, b5, b6, N, b7 int32
	var b8, b9, ag, ah, ai, ca, O, cb, cc, cd, ce, cf, cg, ch, aE, ci int32
	var cj, ck, cl, cm, cn, co, aF, cp, aG, aH, aI, aJ, cq, aK, aL, P int32
	var Q, cr, cs, ct, aM, cu, cv, aN, cw, cx, aO, aP, cy, cz, cA, cB int32
	var cC, cD, cE, aQ, cF, cG, cH, cI, cJ, cK, cL, cM, aj, cN, cO, cP int32
	var n, o, p, q, r, cQ, cR, cS, cT, cU, cV, z, cW, cX, cY int32
	_ = cy
	ak = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	f = l0
	R = l1
	A = l2
	i = l3
	al = ak
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	g = ak
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	B = R
	S = al
m:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(g == ao) != 0 {
		goto n
	}
	c = B
o:
	bc = m.G1
	if bc != 0 {
		goto p
	}
	t = base.B2i32(c == 0)
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	j = t
	D = i
s:
	be = m.G1
	if be == 0 {
		goto t
	}
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
d:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	k = j
	l = D
c:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	ae = k
	af = l
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	N = f
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ag = N
	ah = ae
	ai = af
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	aj = ag
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	cP = m.G1
	if cP == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = aW
	R = a0
	A = aX
	i = aY
	al = aZ
	goto i
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = r
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = S
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if am < 0 {
		goto O
	}
	an = am
P:
	B = R | 65536
	S = an
	goto m
O:
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
	an = -1
	goto P
n:
	m.StepsLeft = b - 1
	ba = Fn1896(m, S, B, A, i)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		n = f
		o = B
		p = A
		q = i
		r = 0
		goto a
	}
	c = ba
	goto o
p:
	t = A
	goto q
r:
	if t != 0 {
		k = t
		l = i
		goto c
	}
	if c&3 != 0 {
		k = t
		l = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	C = u & 31
	if C == 27 {
		k = C
		l = u
		goto c
	}
	if u&2048 != 0 {
		k = C
		l = u
		goto c
	}
	j = base.B2i32(C != 5)
	D = u
	goto s
t:
	if j != 0 {
		goto d
	}
	if D&49152 == 0 {
		goto d
	}
	goto u
v:
	v = 0
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	d = c
	ap = v
	aq = v
	T = v
	U = v
R:
	bq = m.G1
	if bq == 2 {
		goto S
	}
	E = v
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	F = ap
	G = aq
V:
	by = m.G1
	if G != 0 {
		goto W
	}
	as = 1
X:
	if as == 0 {
		h = F
		goto b
	}
	bz = m.G1
	at = 0
	if base.B2i32(bz == at)|base.B2i32(E == at) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	H = F
	V = G
	I = T
	J = U
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	K = H
	L = V
ad:
	bE = m.G1
	if L != 0 {
		goto ae
	}
	aw = 1
af:
	if aw != 0 {
		goto ag
	}
	W = K
ah:
	bI = m.G1
	if bI == 0 {
		goto ai
	}
	aA = W
	aB = L
aj:
	X = aA
	Y = aB
ak:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(E == 2) != 0 {
		goto al
	}
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	aC = X
ao:
	h = aC
b:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
g:
	aD = 1
	bZ = m.G1
	if bZ == aD {
		n = f
		o = c
		p = j
		q = D
		r = aD
		goto a
	}
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bl
	ap = bp
	aq = bm
	T = bo
	U = bn
	goto R
e:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ad
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	goto g
S:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	E = bw
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ar
	G = base.B2i32(ar&1074321408 == 0)
	goto V
W:
	as = by
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Z = F
		aa = G
		ab = T
		ac = U
		ad = 0
		goto e
	}
	goto Z
aa:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		h = e
		goto b
	}
	if e&1073745920 == 0 {
		h = e
		goto b
	}
	if d == 0 {
		h = e
		goto b
	}
	if d&3 != 0 {
		h = e
		goto b
	}
	if e&31 == 27 {
		h = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = e
	V = 1
	I = base.B2i32(uint32(e&532676608) < 12582912)
	J = bC
	goto ab
ac:
	if I != 0 {
		X = H
		Y = V
		goto ak
	}
	au = 127
	av = int32(uint32(H)>>22) & au
	K = av
	L = base.B2i32(av != au)
	goto ad
ae:
	aw = bE
	goto af
ag:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(E == 1) != 0 {
		goto aq
	}
	ay = K
ar:
	W = ay
	goto ah
aq:
	m.StepsLeft = b - 1
	bG = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bH = m.G1
	if bH == ax {
		Z = K
		aa = L
		ab = I
		ac = J
		ad = ax
		goto e
	}
	ay = bG
	goto ar
ai:
	m.StepsLeft = b - 1
	bJ = Fn611(m, W)
	a = m.M
	b = m.StepsLeft
	az = bJ + 12
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	aB = bK
	goto aj
al:
	m.StepsLeft = b - 1
	Fn3975(m, d, J, 0, Y)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Z = X
		aa = Y
		ab = I
		ac = J
		ad = 2
		goto e
	}
	goto am
an:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = bO
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -3145729
	goto g
w:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		ae = j
		af = y
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if b1 < 0 {
		ag = f
		ah = j
		ai = y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = f
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = f
		o = c
		p = k
		q = l
		r = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	N = b6
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		n = N
		o = c
		p = ae
		q = af
		r = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	O = 0
	cb = m.G1
	if cb == 2 {
		goto as
	}
	aE = O
at:
	ci = m.G1
	if ci == 2 {
		goto au
	}
	aF = O
av:
	cp = m.G1
	if cp == 0 {
		goto aw
	}
	aL = O
	P = aE
	Q = O
ax:
	cr = m.G1
	if cr == 0 {
		goto ay
	}
az:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aF == aO) != 0 {
		goto aA
	}
f:
	cK = m.G1
	if cK == 1 {
		n = ag
		o = c
		p = ah
		q = ai
		r = 4
		goto a
	}
	goto I
as:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aE = ch
	goto at
aB:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + aQ
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = P
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aQ
	goto f
au:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aF = co
	goto av
aw:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+72)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ&8192 != 0 {
		goto aC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	aK = cq
aD:
	aL = aK
	P = aH
	Q = aG
	goto ax
aC:
	aK = int32(uint32(aJ)>>15) & 127
	goto aD
ay:
	if aL == 0 {
		goto aE
	}
	aM = P + 52
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cv = cu & 191
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cv)
	aN = Q + 16
	cw = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cw | 2
aF:
	goto az
aE:
	cs = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	ct = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	if cs&(ct^-1) != 0 {
		goto aF
	}
	goto f
aA:
	aP = 1
	m.StepsLeft = b - 1
	cy = Fn4380(m, P, aP)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aP {
		goto aB
	}
	goto f
J:
	cM = *(*int32)(unsafe.Add(a, _consts[34]))
	aj = cM
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, aj, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		n = aj
		o = c
		p = ah
		q = ai
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aL, aM, aN, aO, aP, X, aQ, aR, k, r, aS, aT, aU, aV, aW int32
	var aX, aY, f, aZ, Y, G, H, a0, Z, e, I, aa, l, ab, ac, a1 int32
	var a2, ad, n, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, bc, c, ae int32
	var af, J, K, bd, be, bf, bg, bh, bi, bj, s, bk, ag, t, u, bl int32
	var ah, bm, ai, bn, bo, d, bp, v, L, w, x, bq, aj, ak, y, z int32
	var br, al, bs, bt, am, bu, an, N, bv, bw, ao, bx, ap, aq, O, P int32
	var by, bz, bA, bB, ar, g, bC, Q, R, S, T, U, bD, bE, bF, bG int32
	var bH, bI, p, bJ, bK, bL, bM, bN, q, bO, as, bP, at, au, bQ, bR int32
	var A, bS, av, bT, bU, h, bV, bW, bX, aw, bY, bZ, B, b0, b1, b2 int32
	var V, b3, C, b4, b5, b6, b7, b8, b9, ca, ax, cb, cc, cd, ce, cf int32
	var cg, ch, ay, ci, az, aA, aB, aC, cj, aD, aE, D, E, ck, cl, cm int32
	var aF, cn, co, aG, cp, cq, aH, aI, cr, cs, ct, cu, cv, cw, cx, aJ int32
	var cy, cz, cA, cB, cC, cD, cE, cF, W, cG, cH, cI, i, j, cJ, cK int32
	var cL, cM, cN, cO, aK, cP, cQ, cR int32
	_ = cr
	F = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	k = l0
	r = l1
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	f = F
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	G = F
	H = F
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	l = k
	ab = G
	ac = H
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(f == ad) != 0 {
		goto r
	}
d:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	au = l
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	A = au
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	h = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	aw = h
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	B = aw
E:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	V = B
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	W = V
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	k = aQ
	r = aR
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = j
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = i
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = r
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	G = Y
	H = base.B2i32(Y == 0)
	goto m
n:
	if H != 0 {
		au = k
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G - -64)))
	if Z != 0 {
		goto Q
	}
	e = k
R:
	if e == 0 {
		h = e
		goto c
	}
	if e&3 != 0 {
		h = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = I & 31
	if aa == 27 {
		h = e
		goto c
	}
	if I&2048 != 0 {
		h = e
		goto c
	}
	l = e
	ab = I
	ac = base.B2i32(aa != 5)
	goto o
Q:
	e = Z
	goto R
p:
	if ac != 0 {
		goto d
	}
	if ab&49152 == 0 {
		goto d
	}
	goto q
r:
	n = 0
	a3 = m.G1
	if a3 == 2 {
		goto S
	}
	c = l
	ae = n
	af = n
	J = n
	K = n
T:
	bd = m.G1
	if bd == 2 {
		goto U
	}
	s = n
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	t = ae
	u = af
X:
	bl = m.G1
	if u != 0 {
		goto Y
	}
	ah = 1
Z:
	if ah == 0 {
		g = t
		goto b
	}
	bm = m.G1
	ai = 0
	if base.B2i32(bm == ai)|base.B2i32(s == ai) != 0 {
		goto aa
	}
ab:
	bo = m.G1
	if bo == 0 {
		goto ac
	}
	v = t
	L = u
	w = J
	x = K
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	y = v
	z = L
af:
	br = m.G1
	if z != 0 {
		goto ag
	}
	al = 1
ah:
	if al != 0 {
		goto ai
	}
	N = y
aj:
	bv = m.G1
	if bv == 0 {
		goto ak
	}
	ap = N
	aq = z
al:
	O = ap
	P = aq
am:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(s == 2) != 0 {
		goto an
	}
ao:
	bA = m.G1
	if bA == 0 {
		goto ap
	}
	ar = O
aq:
	g = ar
b:
	bC = m.G1
	if bC == 0 {
		goto ar
	}
g:
	bM = m.G1
	if bM == 1 {
		i = l
		j = 0
		goto a
	}
	goto d
S:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a8
	ae = bc
	af = a9
	J = bb
	K = ba
	goto T
e:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = U
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto g
U:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto V
W:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	t = ag
	u = base.B2i32(ag&1074321408 == 0)
	goto X
Y:
	ah = bl
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		Q = t
		R = u
		S = J
		T = K
		U = 0
		goto e
	}
	goto ab
ac:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		g = d
		goto b
	}
	if d&1073745920 == 0 {
		g = d
		goto b
	}
	if c == 0 {
		g = d
		goto b
	}
	if c&3 != 0 {
		g = d
		goto b
	}
	if d&31 == 27 {
		g = d
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = d
	L = 1
	w = base.B2i32(uint32(d&532676608) < 12582912)
	x = bp
	goto ad
ae:
	if w != 0 {
		O = v
		P = L
		goto am
	}
	aj = 127
	ak = int32(uint32(v)>>22) & aj
	y = ak
	z = base.B2i32(ak != aj)
	goto af
ag:
	al = br
	goto ah
ai:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto as
	}
	an = y
at:
	N = an
	goto aj
as:
	m.StepsLeft = b - 1
	bt = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	am = 1
	bu = m.G1
	if bu == am {
		Q = y
		R = z
		S = w
		T = x
		U = am
		goto e
	}
	an = bt
	goto at
ak:
	m.StepsLeft = b - 1
	bw = Fn611(m, N)
	a = m.M
	b = m.StepsLeft
	ao = bw + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = ao
	aq = bx
	goto al
an:
	m.StepsLeft = b - 1
	Fn3975(m, c, x, 0, P)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		Q = O
		R = P
		S = w
		T = x
		U = 2
		goto e
	}
	goto ao
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bB
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = g & -3145729
	goto g
s:
	q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if q == 0 {
		aw = q
		goto C
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bO < 0 {
		V = q
		goto I
	}
	as = q + 12
	bP = *(*int32)(unsafe.Add(a, uint32(as)))
	if r&-3 != 0 {
		goto au
	}
	at = 0
av:
	*(*int32)(unsafe.Add(a, uint32(as))) = bP&-9 | at
	m.StepsLeft = b
	return r
au:
	at = 8
	goto av
u:
	bR = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bR
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	av = 1
	bT = m.G1
	if bT == av {
		i = A
		j = av
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn1119(m, h)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = h
		j = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	B = bZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = B
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto aw
	}
	ax = C
ax:
	cb = m.G1
	if cb == 2 {
		goto ay
	}
	ay = C
az:
	ci = m.G1
	if ci == 0 {
		goto aA
	}
	aE = C
	D = ax
	E = C
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
aD:
	cq = m.G1
	aH = 0
	if base.B2i32(cq == aH)|base.B2i32(ay == aH) != 0 {
		goto aE
	}
f:
	cD = m.G1
	if cD == 1 {
		i = V
		j = 4
		goto a
	}
	goto K
aw:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ax = ca
	goto ax
aF:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aJ
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = D
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aJ
	goto f
ay:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ay = ch
	goto az
aA:
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+72)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC&8192 != 0 {
		goto aG
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	aD = cj
aH:
	aE = aD
	D = aA
	E = az
	goto aB
aG:
	aD = int32(uint32(aC)>>15) & 127
	goto aH
aC:
	if aE == 0 {
		goto aI
	}
	aF = D + 52
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	co = cn & 191
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(co)
	aG = E + 16
	cp = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cp | 2
aJ:
	goto aD
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(E+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(E+20)))
	if cl&(cm^-1) != 0 {
		goto aJ
	}
	goto f
aE:
	aI = 1
	m.StepsLeft = b - 1
	cr = Fn4380(m, D, aI)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aI {
		goto aF
	}
	goto f
L:
	cF = *(*int32)(unsafe.Add(a, _consts[34]))
	W = cF
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, W, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = W
		j = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aR, aS, aT, aU, aV, L, aW, aX, aY, c, l, ag, aZ, a0, a1 int32
	var a2, a3, a4, a5, f, a6, p, a7, q, ah, r, ai, a8, aj, N, a9 int32
	var ak, s, ba, bb, bc, bd, be, t, bf, bg, bh, bi, bj, d, al, am int32
	var O, P, bk, bl, bm, bn, bo, bp, bq, w, br, an, x, y, bs, ao int32
	var bt, ap, bu, bv, e, bw, z, Q, A, B, bx, aq, ar, C, D, by int32
	var as, bz, bA, at, bB, au, R, bC, bD, av, bE, aw, ax, S, T, bF int32
	var bG, bH, bI, ay, g, bJ, U, V, W, X, Y, bK, bL, bM, bN, bO int32
	var bP, u, bQ, bR, bS, bT, E, bU, v, az, aA, n, Z, bV, aB, bW int32
	var bX, F, bY, bZ, b0, b1, aC, aa, b2, h, o, b3, b4, b5, aD, ab int32
	var b6, b7, G, b8, b9, ca, ac, ad, cb, H, cc, cd, ce, cf, cg, ch int32
	var ci, aE, cj, ck, cl, cm, cn, co, cp, aF, cq, aG, aH, aI, aJ, cr int32
	var aK, aL, I, J, cs, ct, cu, aM, cv, cw, aN, cx, cy, aO, aP, cz int32
	var cA, cB, cC, cD, cE, cF, aQ, cG, cH, cI, cJ, cK, cL, cM, cN, ae int32
	var cO, cP, cQ, i, j, k, cR, cS, cT, cU, cV, cW, af, cX, cY, cZ int32
	_ = cz
	K = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	c = l0
	l = l1
	ag = K
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	f = K
k:
	a6 = m.G1
	if a6 != 0 {
		goto l
	}
	p = base.B2i32(c == 0)
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	r = p
	ai = K
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	N = r
q:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(f == ak) != 0 {
		goto r
	}
s:
	E = N
f:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	n = c
	Z = E
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX != 0 {
		goto x
	}
	F = base.B2i32(l&1 == 0)
y:
	bY = m.G1
	if F|bY != 0 {
		goto z
	}
	aa = l >> 1
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	h = n
	o = aa
c:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	aD = h
	ab = o
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	G = aD
H:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	ac = G
	ad = ab
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	ae = ac
P:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = aW
	l = aY
	ag = aX
	goto i
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = j
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto k
l:
	p = ag
	goto m
n:
	if p != 0 {
		h = c
		o = p
		goto c
	}
	if c&3 != 0 {
		h = c
		o = p
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = q & 31
	if ah == 27 {
		h = c
		o = q
		goto c
	}
	if q&2048 != 0 {
		h = c
		o = q
		goto c
	}
	r = q
	ai = base.B2i32(ah != 5)
	goto o
p:
	if ai != 0 {
		E = r
		goto f
	}
	aj = base.B2i32(r&49152 == 0)
	if r&49152 == 0 {
		E = aj
		goto f
	}
	N = aj
	goto q
r:
	s = 0
	ba = m.G1
	if ba == 2 {
		goto T
	}
	d = c
	al = s
	am = s
	O = s
	P = s
U:
	bk = m.G1
	if bk == 2 {
		goto V
	}
	w = s
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	x = al
	y = am
Y:
	bs = m.G1
	if y != 0 {
		goto Z
	}
	ao = 1
aa:
	if ao == 0 {
		g = x
		goto b
	}
	bt = m.G1
	ap = 0
	if base.B2i32(bt == ap)|base.B2i32(w == ap) != 0 {
		goto ab
	}
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	z = x
	Q = y
	A = O
	B = P
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	C = z
	D = Q
ag:
	by = m.G1
	if D != 0 {
		goto ah
	}
	as = 1
ai:
	if as != 0 {
		goto aj
	}
	R = C
ak:
	bC = m.G1
	if bC == 0 {
		goto al
	}
	aw = R
	ax = D
am:
	S = aw
	T = ax
an:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(w == 2) != 0 {
		goto ao
	}
ap:
	bH = m.G1
	if bH == 0 {
		goto aq
	}
	ay = S
ar:
	g = ay
b:
	bJ = m.G1
	if bJ == 0 {
		goto as
	}
g:
	bT = m.G1
	if bT == 1 {
		i = c
		j = N
		k = 0
		goto a
	}
	goto s
T:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bf
	al = bj
	am = bg
	O = bi
	P = bh
	goto U
d:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	goto g
V:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	w = bq
	goto W
X:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	x = an
	y = base.B2i32(an&1074321408 == 0)
	goto Y
Z:
	ao = bs
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		U = x
		V = y
		W = O
		X = P
		Y = 0
		goto d
	}
	goto ac
ad:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		g = e
		goto b
	}
	if e&1073745920 == 0 {
		g = e
		goto b
	}
	if d == 0 {
		g = e
		goto b
	}
	if d&3 != 0 {
		g = e
		goto b
	}
	if e&31 == 27 {
		g = e
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = e
	Q = 1
	A = base.B2i32(uint32(e&532676608) < 12582912)
	B = bw
	goto ae
af:
	if A != 0 {
		S = z
		T = Q
		goto an
	}
	aq = 127
	ar = int32(uint32(z)>>22) & aq
	C = ar
	D = base.B2i32(ar != aq)
	goto ag
ah:
	as = by
	goto ai
aj:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(w == 1) != 0 {
		goto at
	}
	au = C
au:
	R = au
	goto ak
at:
	m.StepsLeft = b - 1
	bA = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	bB = m.G1
	if bB == at {
		U = C
		V = D
		W = A
		X = B
		Y = at
		goto d
	}
	au = bA
	goto au
al:
	m.StepsLeft = b - 1
	bD = Fn611(m, R)
	a = m.M
	b = m.StepsLeft
	av = bD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bE
	goto am
ao:
	m.StepsLeft = b - 1
	Fn3975(m, d, B, 0, T)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		U = S
		V = T
		W = A
		X = B
		Y = 2
		goto d
	}
	goto ap
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bI
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -3145729
	goto g
t:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v == 0 {
		aD = v
		ab = E
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aA = base.B2i32(az < 0)
	if az < 0 {
		ac = v
		ad = aA
		goto L
	}
	n = v
	Z = aA
	goto u
v:
	m.StepsLeft = b - 1
	Fn1886(m, n)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		i = n
		j = Z
		k = aB
		goto a
	}
	goto w
x:
	F = Z
	goto y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto av
	}
	aC = F
aw:
	aa = aC
	goto A
av:
	m.StepsLeft = b - 1
	b0 = Fn2657(m, l)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = n
		j = F
		k = 2
		goto a
	}
	aC = b0
	goto aw
B:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = aa
	m.StepsLeft = b
	return l
C:
	m.StepsLeft = b - 1
	Fn1119(m, h)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = h
		j = o
		k = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[34]))
	G = b7
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = G
		j = ab
		k = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	H = 0
	cc = m.G1
	if cc == 2 {
		goto ax
	}
	aE = H
ay:
	cj = m.G1
	if cj == 2 {
		goto az
	}
	aF = H
aA:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	aL = H
	I = aE
	J = H
aC:
	cs = m.G1
	if cs == 0 {
		goto aD
	}
aE:
	cy = m.G1
	aO = 0
	if base.B2i32(cy == aO)|base.B2i32(aF == aO) != 0 {
		goto aF
	}
e:
	cL = m.G1
	if cL == 1 {
		i = ac
		j = ad
		k = 5
		goto a
	}
	goto N
ax:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aE = ci
	goto ay
aG:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aQ
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = I
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aQ
	goto e
az:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aF = cp
	goto aA
aB:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+72)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ&8192 != 0 {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	aK = cr
aI:
	aL = aK
	I = aH
	J = aG
	goto aC
aH:
	aK = int32(uint32(aJ)>>15) & 127
	goto aI
aD:
	if aL == 0 {
		goto aJ
	}
	aM = I + 52
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cw = cv & 191
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cw)
	aN = J + 16
	cx = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cx | 2
aK:
	goto aE
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(J+20)))
	if ct&(cu^-1) != 0 {
		goto aK
	}
	goto e
aF:
	aP = 1
	m.StepsLeft = b - 1
	cz = Fn4380(m, I, aP)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aP {
		goto aG
	}
	goto e
O:
	cN = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = cN
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = ae
		j = ad
		k = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aC, aD, aE, aF, aG, C, aH, aI, aJ, g, D, h, aK, aL, aM int32
	var aN, aO, aP, aQ, d, aR, Z, aS, aT, E, aU, r, aV, aW, aa, aX int32
	var c, n, aY, aZ, a0, a1, ab, a2, a3, ac, a4, a5, a6, s, t, a7 int32
	var o, a8, a9, ba, bb, bc, e, bd, be, bf, bg, bh, bi, bj, u, F int32
	var G, H, I, ad, ae, bk, bl, bm, bn, bo, bp, bq, af, br, ag, bs int32
	var bt, ah, J, K, L, bu, ai, bv, bw, aj, bx, by, bz, bA, bB, bC int32
	var bD, f, bE, bF, bG, ak, al, bH, N, bI, v, p, q, bJ, O, P int32
	var am, an, Q, R, bK, bL, w, bM, bN, bO, ao, S, T, bP, bQ, x int32
	var bR, bS, bT, U, V, W, bU, y, bV, bW, bX, bY, bZ, b0, b1, ap int32
	var b2, b3, b4, b5, b6, b7, b8, aq, b9, ar, as, at, au, ca, av, aw int32
	var z, A, cb, cc, cd, ax, ce, cf, ay, cg, ch, az, aA, ci, cj, ck int32
	var cl, cm, cn, co, aB, cp, cq, cr, cs, ct, cu, cv, cw, X, cx, cy int32
	var cz, i, j, k, l, cA, cB, cC, cD, cE, cF, Y, cG, cH, cI int32
	_ = ci
	B = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	g = l0
	D = B
	h = B
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	d = B
i:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(d == Z) != 0 {
		goto j
	}
	E = D
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	r = base.B2i32(E == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	c = g
	n = r
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	s = n
	t = h
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	N = c
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	v = N
	p = s
	q = t
c:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	an = v
	Q = p
	R = q
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	w = an
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	ao = w
	S = Q
	T = R
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	x = ao
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	U = x
	V = S
	W = T
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
	X = U
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	cz = m.G1
	if cz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = aH
	D = aJ
	h = aI
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = l
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = k
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	m.StepsLeft = b
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	d = aQ
	goto i
j:
	m.StepsLeft = b - 1
	aS = Fn1958(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = g
		j = D
		k = h
		l = 0
		goto a
	}
	E = aS
	goto k
l:
	r = E
	goto m
n:
	if r != 0 {
		an = g
		Q = r
		R = h
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	c = aa
	n = base.B2i32(aa != aX)
	goto o
p:
	if n != 0 {
		v = c
		p = n
		q = h
		goto c
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 == 11 {
		v = c
		p = n
		q = h
		goto c
	}
d:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	m.StepsLeft = b - 1
	ab = Fn4907(m, a1)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto P
	}
	ac = 0
Q:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a6 = Fn4895(m, a5)
	a = m.M
	b = m.StepsLeft
	s = ac
	t = base.B2i32(a6 != 0)
	goto q
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	ac = a3
	goto Q
r:
	o = 0
	a8 = m.G1
	if a8 == 2 {
		goto R
	}
	u = c
	F = s
	G = o
	H = o
	I = t
	ad = o
	ae = o
S:
	bk = m.G1
	if bk == 2 {
		goto T
	}
	af = o
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	J = I
	K = ad
	L = ae
W:
	bu = m.G1
	ai = 0
	if base.B2i32(bu == ai)|base.B2i32(af == ai) != 0 {
		goto X
	}
	aj = u
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bH = m.G1
	if bH == al {
		i = c
		j = s
		k = t
		l = al
		goto a
	}
	N = ak
	goto s
R:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	u = bd
	F = be
	G = bf
	H = bg
	I = bh
	ad = bj
	ae = bi
	goto S
aa:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	ak = 0
	goto e
T:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	af = bq
	goto U
V:
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	if I != 0 {
		goto ab
	}
	ah = 0
ac:
	J = ah
	K = bt
	L = ag
	goto W
ab:
	ah = 3
	goto ac
X:
	m.StepsLeft = b - 1
	bv = Fn5048(m, L, u, F, G, H, J, K)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	aj = bv
	goto Y
Z:
	ak = aj
	goto e
t:
	m.StepsLeft = b
	return N
u:
	O = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if O == 0 {
		ao = O
		S = p
		T = q
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if P < 0 {
		U = P
		V = p
		W = q
		goto H
	}
	am = 1
	m.StepsLeft = b
	return P<<(uint(am)%32) | am
w:
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	w = bL
	goto x
y:
	m.StepsLeft = b - 1
	Fn1016(m, w, 16822966, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = w
		j = Q
		k = R
		l = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	x = bQ
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = x
		j = S
		k = T
		l = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	y = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	ap = y
ae:
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	aq = y
ag:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	aw = y
	z = ap
	A = y
ai:
	cb = m.G1
	if cb == 0 {
		goto aj
	}
ak:
	ch = m.G1
	az = 0
	if base.B2i32(ch == az)|base.B2i32(aq == az) != 0 {
		goto al
	}
b:
	cu = m.G1
	if cu == 1 {
		i = U
		j = V
		k = W
		l = 4
		goto a
	}
	goto J
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ap = b1
	goto ae
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aB
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aB
	goto b
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto ag
ah:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	at = *(*int32)(unsafe.Add(a, uint32(as+72)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au&8192 != 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(at+8)))
	av = ca
ao:
	aw = av
	z = as
	A = ar
	goto ai
an:
	av = int32(uint32(au)>>15) & 127
	goto ao
aj:
	if aw == 0 {
		goto ap
	}
	ax = z + 52
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cf = ce & 191
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cf)
	ay = A + 16
	cg = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg | 2
aq:
	goto ak
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(A+16)))
	cd = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if cc&(cd^-1) != 0 {
		goto aq
	}
	goto b
al:
	aA = 1
	m.StepsLeft = b - 1
	ci = Fn4380(m, z, aA)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aA {
		goto am
	}
	goto b
K:
	cw = *(*int32)(unsafe.Add(a, _consts[34]))
	X = cw
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, X, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = X
		j = V
		k = W
		l = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2121(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, K, L, N, O, P, l, Q, R, c, n, S, T, U, V, W int32
	var X, Y, o, Z, aa, p, k, g, q, ab, r, s, t, u, v, w int32
	var ac, ad, i, ae, x, af, ag, j, y, z, ah, f, ai, A, B, C int32
	var d, aj, D, E, F, G, H, I, b, ak, al, am, an, ao, ap, aq int32
	var J, ar, as, at int32
	h = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	c = l0
	n = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	o = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	k = h
	g = n
	q = h
g:
	ab = m.G1
	if ab|q == 0 {
		goto h
	}
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = c
j:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(o == x) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	j = i
n:
	if j&4096 != 0 {
		goto o
	}
	y = 16812535
p:
	if j&4 != 0 {
		goto q
	}
	z = y
r:
	ah = m.G1
	if ah == 0 {
		b = z
		goto a
	}
	f = j
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	d = f
u:
	aj = m.G1
	if aj != 0 {
		goto v
	}
	if d&128 != 0 {
		goto w
	}
	if d&4096 != 0 {
		goto x
	}
	G = 16897311
y:
	if d&4 != 0 {
		goto z
	}
	H = G
A:
	I = H
B:
	b = I
a:
	ak = m.G1
	if ak == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = Q
	n = R
	goto c
D:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	m.StepsLeft = e
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto e
f:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	k = c & 3
	g = p
	q = base.B2i32(c&64 == 0)
	goto g
h:
	r = c & 4096
	if r != 0 {
		goto E
	}
	s = 16897326
F:
	t = c & 4
	if t != 0 {
		goto G
	}
	u = s
H:
	if k == 3 {
		b = u
		goto a
	}
	if r != 0 {
		goto I
	}
	v = 16865809
J:
	if t != 0 {
		goto K
	}
	w = v
L:
	b = w
	goto a
E:
	s = 16897307
	goto F
G:
	u = 16897322
	goto H
I:
	v = 16791725
	goto J
K:
	w = 16865288
	goto L
i:
	switch k - 1 {
	case 0:
		j = c
		goto n
	case 1:
		f = c
		goto s
	case 2:
		d = c
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ad
	goto j
k:
	m.StepsLeft = e - 1
	Fn1016(m, i, 16780633, g)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto D
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = 16783882
	goto p
q:
	z = 16865223
	goto r
t:
	A = f & 4
	if f&1024 != 0 {
		goto M
	}
	if A != 0 {
		b = 16864857
		goto a
	}
	if f&4096 != 0 {
		goto N
	}
	C = 16780982
O:
	b = C
	goto a
M:
	if A != 0 {
		b = 16780403
		goto a
	}
	if f&4096 != 0 {
		goto P
	}
	B = 16779432
Q:
	b = B
	goto a
P:
	B = 16779435
	goto Q
N:
	C = 16782155
	goto O
v:
	I = d
	goto B
w:
	D = d & 4
	if d&1024 != 0 {
		goto R
	}
	if D != 0 {
		b = 16897314
		goto a
	}
	if d&4096 != 0 {
		goto S
	}
	F = 16897296
T:
	b = F
	goto a
R:
	if D != 0 {
		b = 16780601
		goto a
	}
	if d&4096 != 0 {
		goto U
	}
	E = 16780592
V:
	b = E
	goto a
U:
	E = 16780596
	goto V
S:
	F = 16897299
	goto T
x:
	G = 16897303
	goto y
z:
	H = 16897318
	goto A
C:
	m.G0 = g + 16
	m.StepsLeft = e
	return b
}
func Fn2130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, c int32
	var C, ae, D, af, E, F, G, aV, aW, aX, aY, aZ, a0, a1, h, a2 int32
	var ag, a3, l, n, a4, ah, a5, ai, H, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd, aj, ak, al, be, bf, bg, bh, bi, bj, bk, I, bl, bm, bn int32
	var bo, o, p, J, bp, am, bq, an, br, bs, U, bt, K, bu, bv, ao int32
	var bw, i, bx, ap, V, by, bz, bA, aq, bB, W, X, Y, bC, bD, bE int32
	var bF, bG, bH, Z, bI, bJ, bK, aa, bL, g, bM, ar, bN, as, bO, bP int32
	var L, N, q, j, k, bQ, bR, at, bS, O, bT, P, bU, r, Q, ab int32
	var ac, bV, bW, bX, au, bY, bZ, b0, b1, R, S, s, b2, b3, b4, t int32
	var b5, av, aw, ax, ay, az, aA, b6, aB, aC, aD, aE, aF, aG, aH, b7 int32
	var b8, ad, b9, ca, cb, u, v, w, x, y, z, A, B, cc, cd, ce int32
	var cf, cg, ch, e, ci, cj, ck int32
	f = 0
	aI = m.G1
	if aI == 2 {
		goto d
	}
	c = l0
	C = l1
	ae = f
	D = f
	af = f
	E = f
	F = f
	G = f
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	h = f
g:
	a2 = m.G1
	if a2 == 0 {
		goto h
	}
	l = ae
	n = af
i:
	a4 = m.G1
	if n != 0 {
		goto j
	}
	ah = 1
k:
	if ah != 0 {
		goto l
	}
	aB = c
	aC = l
	aD = D
	aE = n
	aF = E
	aG = F
	aH = G
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	ad = aB
o:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 4) != 0 {
		goto p
	}
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aN
	C = aU
	ae = aO
	D = aP
	af = aQ
	E = aR
	F = aS
	G = aT
	goto e
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 32
	m.StepsLeft = b
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	goto g
h:
	ag = c + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = ag
	n = base.B2i32(a3 == 0)
	goto i
j:
	ah = a4
	goto k
l:
	a5 = m.G1
	ai = 0
	if base.B2i32(a5 == ai)|base.B2i32(h == ai) != 0 {
		goto s
	}
	g = n
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	L = l
	N = D
	q = E
	j = F
	k = G
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	O = L
x:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	P = base.B2i32(O == 2)
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	r = c
B:
	Q = O
	ab = P
	ac = q
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	au = Q
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	R = au
	S = ab
	s = ac
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	t = R
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	aw = S
K:
	ax = r
	ay = t
	az = aw
	aA = s
L:
	b6 = m.G1
	if b6 == 0 {
		goto M
	}
	aB = ax
	aC = ay
	aD = az
	aE = g
	aF = aA
	aG = j
	aH = k
	goto m
s:
	H = 0
	a6 = m.G1
	if a6 == 2 {
		goto N
	}
	aj = H
	ak = H
	al = H
O:
	be = m.G1
	if be == 2 {
		goto P
	}
	I = H
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	o = aj
	p = ak
	J = al
S:
	bp = m.G1
	if p != 0 {
		goto T
	}
	am = 1
U:
	if am != 0 {
		goto V
	}
	K = o
W:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(I == 1) != 0 {
		goto X
	}
	i = K
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	V = p
aa:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(I == 2) != 0 {
		goto ab
	}
	aq = V
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		u = c
		v = l
		w = D
		x = n
		y = E
		z = F
		A = G
		B = 0
		goto a
	}
	g = aa
	goto t
N:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aj = bb
	ak = bd
	al = bc
	goto O
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = J
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	aa = 0
	goto b
P:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	I = bk
	goto Q
R:
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	bn = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	o = bm
	p = base.B2i32(bn == 0)
	J = bo
	goto S
T:
	am = bp
	goto U
V:
	bq = m.G1
	an = 0
	if base.B2i32(bq == an)|base.B2i32(I == an) != 0 {
		goto ae
	}
	U = o
af:
	bt = m.G1
	if bt == 0 {
		goto ag
	}
	K = U
	goto W
ae:
	m.StepsLeft = b - 1
	br = Fn1440(m, J, o, 8199, 8)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		W = o
		X = p
		Y = 0
		goto c
	}
	U = br
	goto af
ag:
	aa = U
	goto b
X:
	m.StepsLeft = b - 1
	bv = Fn1440(m, J, K, 7, 20)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		W = K
		X = p
		Y = ao
		goto c
	}
	i = bv
	goto Y
Z:
	ap = i + 12
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	V = ap
	goto aa
ab:
	m.StepsLeft = b - 1
	bz = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		W = i
		X = V
		Y = 2
		goto c
	}
	aq = bz
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aq
	aa = i
	goto b
u:
	ar = c + 4
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = c + 12
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	L = bP
	N = bN
	q = bO & 1
	j = ar
	k = as
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn1910(m, N, L, q, C)
	a = m.M
	b = m.StepsLeft
	at = 1
	bS = m.G1
	if bS == at {
		u = c
		v = L
		w = N
		x = g
		y = q
		z = j
		A = k
		B = at
		goto a
	}
	O = bR
	goto x
y:
	P = N
	goto z
A:
	if P != 0 {
		ax = c
		ay = O
		az = P
		aA = q
		goto L
	}
	r = c + 8
	goto B
D:
	m.StepsLeft = b - 1
	bW = Fn183(m, g, Q)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		u = r
		v = Q
		w = ab
		x = g
		y = ac
		z = j
		A = k
		B = 2
		goto a
	}
	au = bW
	goto E
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	R = b1
	S = bZ
	s = b0 & 1
	goto G
H:
	m.StepsLeft = b - 1
	b3 = Fn1910(m, R, S, s, C)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		u = r
		v = R
		w = S
		x = g
		y = s
		z = j
		A = k
		B = 3
		goto a
	}
	t = b3
	goto I
J:
	av = base.B2i32(t != 2)
	if t != 2 {
		Q = t
		ab = av
		ac = s
		goto C
	}
	aw = av
	goto K
M:
	m.StepsLeft = b
	return g
n:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = b8
	goto o
p:
	m.StepsLeft = b - 1
	Fn1016(m, ad, 16798075, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = ad
		v = aC
		w = aD
		x = aE
		y = aF
		z = aG
		A = aH
		B = 4
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aP, aQ, aR, aS, aT, i, aU, aV, aW, aX, aY, aZ, c, w, F int32
	var G, U, x, a0, a1, a2, a3, a4, a5, a6, g, a7, ak, a8, a9, f int32
	var ba, bb, al, bc, d, bd, am, y, H, be, bf, bg, z, A, bh, I int32
	var bi, bj, bk, bl, bm, j, bn, bo, bp, bq, br, bs, e, J, V, an int32
	var K, W, bt, bu, bv, bw, bx, by, bz, X, bA, L, bB, ao, N, bC int32
	var ap, bD, aq, Y, Z, aa, ab, bE, ar, bF, bG, h, bH, as, B, O int32
	var bI, bJ, bK, C, ac, bL, bM, at, bN, P, bO, ad, ae, bP, au, av int32
	var aw, Q, ax, bQ, af, bR, ag, ay, az, aA, aB, aC, bS, bT, bU, bV int32
	var bW, bX, k, bY, bZ, b0, R, b1, S, b2, aD, aE, aF, aG, T, b3 int32
	var aH, b4, ah, b5, aI, l, D, E, b6, b7, b8, aJ, b9, ca, ai, cb int32
	var aK, aL, aM, aN, aO, cc, cd, aj, ce, cf, cg, n, o, p, q, r int32
	var s, t, ch, ci, cj, ck, cl, cm, u, cn, co, cp int32
	v = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	c = l0
	w = l1
	F = v
	G = v
	U = v
	x = v
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	g = v
j:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(g == ak) != 0 {
		goto k
	}
	f = U
l:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	d = F
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	y = w
	H = G
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	z = H
	A = x
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	S = y
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	aE = S
v:
	aF = aE
	aG = z
	T = A
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	l = aF
	D = d
	E = aG
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
	ai = c
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	aK = ai
	aL = l
	aM = D
	aN = E
	aO = T
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	aj = aK
G:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aU
	w = aZ
	F = aV
	G = aW
	U = aX
	x = aY
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto j
k:
	m.StepsLeft = b - 1
	a8 = Fn1043(m, c, 17112008)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		n = c
		o = w
		p = F
		q = G
		r = U
		s = x
		t = 0
		goto a
	}
	f = a8
	goto l
m:
	m.StepsLeft = b - 1
	bb = Fn1043(m, w, 17112008)
	a = m.M
	b = m.StepsLeft
	al = 1
	bc = m.G1
	if bc == al {
		n = c
		o = w
		p = F
		q = G
		r = f
		s = x
		t = al
		goto a
	}
	d = bb
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = am
	H = base.B2i32(am == 2)
	goto p
q:
	if H != 0 {
		aF = y
		aG = H
		T = x
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	z = bg
	A = bf
	goto r
s:
	I = 0
	bi = m.G1
	if bi == 2 {
		goto K
	}
	e = y
	J = z
	V = A
	an = I
	K = I
	W = I
L:
	bt = m.G1
	if bt == 2 {
		goto M
	}
	X = I
N:
	bA = m.G1
	if bA != 0 {
		goto O
	}
	L = base.B2i32(e == 0)
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	aa = L
	ab = K
R:
	bE = m.G1
	ar = 0
	if base.B2i32(bE == ar)|base.B2i32(X == ar) != 0 {
		goto S
	}
	h = e
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	B = aa
	O = ab
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	C = O
	ac = W
X:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(X == 1) != 0 {
		goto Y
	}
	P = B
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	ad = P
	ae = C
d:
	bP = m.G1
	if bP != 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au == 0 {
		goto ac
	}
	av = au
	aw = h + 4
ad:
	Q = av
	ax = aw
ae:
	bQ = m.G1
	if bQ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b1 = m.G1
	if b1 == 1 {
		n = c
		o = y
		p = d
		q = z
		r = f
		s = A
		t = 2
		goto a
	}
	S = R
	goto t
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bn
	J = bs
	V = bo
	an = bp
	K = bq
	W = br
	goto L
e:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aC
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	R = 0
	goto b
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	X = bz
	goto N
O:
	L = an
	goto P
Q:
	if L != 0 {
		Y = L
		Z = K
		goto c
	}
	ao = e & 3
	if ao != 0 {
		Y = ao
		Z = K
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = base.B2i32(N&31 != 5)
	if N&31 != 5 {
		Y = bC
		Z = N
		goto c
	}
	ap = e + 12
	if N&8192 != 0 {
		goto ag
	}
	aq = ap
ah:
	Q = aq
	ax = e + 8
	goto ae
c:
	aa = Y
	ab = Z
	goto R
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bD
	goto ah
S:
	m.StepsLeft = b - 1
	bF = Fn1043(m, e, 17112008)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ay = e
		az = aa
		aA = ab
		aB = W
		aC = 0
		goto e
	}
	h = bF
	goto T
U:
	as = *(*int32)(unsafe.Add(a, uint32(h+12)))
	B = as
	O = base.B2i32(as == 2)
	goto V
W:
	if O != 0 {
		ad = B
		ae = O
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	C = bK
	ac = bJ
	goto X
Y:
	m.StepsLeft = b - 1
	bM = Fn2181(m, B, C, ac)
	a = m.M
	b = m.StepsLeft
	at = 1
	bN = m.G1
	if bN == at {
		ay = h
		az = B
		aA = C
		aB = ac
		aC = at
		goto e
	}
	P = bM
	goto Z
aa:
	if P != 0 {
		ad = P
		ae = C
		goto d
	}
	R = 0
	goto b
ab:
	av = ad
	aw = ae
	goto ad
ac:
	R = 0
	goto b
af:
	af = 0
	if Q == af {
		ag = af
		goto f
	}
	if uint32(J) < uint32(Q) {
		ag = af
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	ag = base.B2i32(uint32(J+V) <= uint32(Q+bR))
f:
	R = ag
	goto b
u:
	aD = base.B2i32(S == 0)
	if S == 0 {
		aK = c
		aL = aD
		aM = d
		aN = z
		aO = A
		goto E
	}
	aE = aD
	goto v
x:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != 0 {
		goto ai
	}
	ah = 0
aj:
	b5 = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(ah) < uint32(b5) {
		goto ak
	}
	aI = 4
al:
	l = ah
	D = aI
	E = aH
	goto y
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ah = b4
	goto aj
ak:
	aI = 2
	goto al
z:
	m.StepsLeft = b - 1
	Fn2177(m, c, f, 0, l, D, 2)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = c
		o = l
		p = D
		q = E
		r = f
		s = T
		t = 3
		goto a
	}
	goto A
B:
	aJ = 0
	m.StepsLeft = b - 1
	b9 = Fn2237(m, f, E, l, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = c
		o = l
		p = D
		q = E
		r = f
		s = T
		t = 4
		goto a
	}
	ai = b9
	goto C
D:
	m.StepsLeft = b
	return ai
F:
	cd = *(*int32)(unsafe.Add(a, _consts[38]))
	aj = cd
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, aj, 16915089, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = aj
		o = aL
		p = aM
		q = aN
		r = f
		s = aO
		t = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, j, k, l int32
	var Z, aa, r, aF, aG, aH, aI, aJ, aK, aL, s, aM, aN, n, t, aO int32
	var ab, B, aP, aQ, aR, aS, aT, C, aU, aV, D, ac, aW, aX, aY, aZ int32
	var a0, a1, a2, E, a3, a4, ad, d, ae, a5, af, a6, a7, a8, ag, a9 int32
	var ba, bb, bc, ah, bd, be, ai, bf, bg, bh, bi, bj, bk, F, bl, bm int32
	var bn, aj, bo, c, bp, bq, ak, al, br, am, u, G, o, bs, H, an int32
	var ao, g, v, h, p, bt, w, I, J, x, y, bu, K, bv, bw, e int32
	var bx, L, ap, aq, z, A, by, ar, N, O, P, Q, bz, bA, bB, R int32
	var S, T, U, V, W, X, bC, bD, bE, bF, bG, bH, i, bI, bJ, bK int32
	var bL, as, at, Y int64
	q = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	j = l0
	k = l1
	l = 4
	Z = q
	aa = q
	r = q
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	s = q
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	n = Z
	t = aa
j:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(s == ab) != 0 {
		goto k
	}
	c = l
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	u = j
	G = k
	o = t
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	g = u
	v = G
	h = n
	p = r
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	x = g
	y = v
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	e = y
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	ap = p
v:
	aq = x
	z = e
	A = ap
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	N = aq
	O = z
	P = h
	Q = A
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = az
	k = aE
	l = aA
	Z = aB
	aa = aC
	r = aD
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = X
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	s = aL
	goto h
i:
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	n = aN
	t = 0
	goto j
k:
	B = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	D = n
	ac = B
	as = 0
C:
	aW = m.G1
	if aW == 2 {
		goto D
	}
	E = B
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	d = ac
	ae = B
	Y = as
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
I:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(E == ag) != 0 {
		goto J
	}
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
O:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(E == 1) != 0 {
		goto P
	}
Q:
	be = m.G1
	if be == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		R = j
		S = k
		T = l
		U = n
		V = t
		W = r
		X = 0
		goto a
	}
	c = aj
	goto l
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int64)(unsafe.Add(a, uint32(C)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aU
	ac = aV
	as = bL
	goto C
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	aj = 0
	goto c
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	E = a2
	goto E
F:
	a4 = m.G0
	ad = a4 - 16
	m.G0 = ad
	at = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(l)
	d = ad
	ae = base.B2i32(int64(uint64(at)>>32) == 0)
	Y = at
	goto G
H:
	if ae != 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if af != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	goto I
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(af+552)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+12))))
	if a7&32 != 0 {
		goto O
	}
	goto T
J:
	m.StepsLeft = b - 1
	Fn1433(m, D, 16781206, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ai = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = d + 16
	aj = base.I32_wrap_i64(Y)
	goto c
P:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bd = m.G1
	if bd == ah {
		ai = ah
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ak = 0
	al = base.B2i32(bq&4 == ak)
	if al == ak {
		goto U
	}
	am = t
V:
	u = base.B2i32(2147483647 <= uint32(c))
	G = al
	o = am
	goto n
U:
	br = *(*int32)(unsafe.Add(a, uint32(j+12)))
	am = br
	goto V
o:
	if u != 0 {
		N = u
		O = G
		P = n
		Q = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+32)))
	an = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(H+8)))
	g = ao
	v = base.B2i32(uint32(ao) < uint32(an+c))
	h = H
	p = an
	goto p
q:
	if v == 0 {
		goto W
	}
	if uint32(g) < uint32(c) {
		goto X
	}
	J = g
Y:
	x = J
	y = J + 12
	goto r
W:
	aq = g
	z = h
	A = p
	goto w
X:
	w = g
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1073741823 <= uint32(w) {
		N = w
		O = v
		P = h
		Q = p
		goto b
	}
	I = w << 1
	if uint32(I) < uint32(c) {
		w = I
		goto Z
	}
	J = I
	goto Y
s:
	K = 1
	m.StepsLeft = b - 1
	bv = Fn1544(m, y, K)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == K {
		R = x
		S = y
		T = c
		U = h
		V = o
		W = p
		X = K
		goto a
	}
	e = bv
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(o+32))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	ap = L
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = c + A
	ar = z + A + 12
	if c != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return ar
aa:
	base.MemoryFill(m, ar, int32(0), c)
	goto ab
y:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		R = N
		S = O
		T = c
		U = P
		V = o
		W = Q
		X = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, g, h, e int32
	var i, j, E, af, ag, ah, ai, aj, ak, al, n, am, an, F, ao, v int32
	var c, ap, aq, G, o, H, I, ar, J, K, as, at, au, av, aw, ax int32
	var p, q, r, ay, w, az, aA, k, aB, L, N, O, s, P, aC, aD int32
	var aE, t, x, y, aF, Q, aG, aH, l, aI, R, S, T, z, aJ, A int32
	var B, C, D, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS int32
	u = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	i = l3
	j = l4
	E = u
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	n = u
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	v = u
	c = E
h:
	ap = m.G1
	aq = m.G1
	if aq != 0 {
		goto i
	}
	if v != 0 {
		O = h
		s = e
		P = j
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+16)))
	o = G
	H = base.B2i32(G == 0)
k:
	if H != 0 {
		goto l
	}
	I = 1
m:
	if I != 0 {
		goto n
	}
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	p = o
	q = e
	r = j
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	k = q
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	O = p
	s = k
	P = r
j:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	t = O
	x = s
	y = P
v:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	l = t
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	T = l
z:
	z = T
b:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 24
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = Z
	h = aa
	e = ab
	i = ac
	j = ad
	E = ae
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	m.StepsLeft = b
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto f
g:
	an = m.G0
	F = an - 32
	m.G0 = F
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	v = base.B2i32(ao != 37)
	c = F
	goto h
i:
	o = h
	H = v
	goto k
l:
	I = ap
	goto m
n:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(n == J) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
	goto o
B:
	K = 0
	m.StepsLeft = b - 1
	Fn2271(m, g, o, i, K, j)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = o
		B = e
		C = j
		D = K
		goto a
	}
	goto C
D:
	z = 8
	goto b
p:
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	p = 8
	q = aw
	r = av
	goto q
r:
	w = 1
	m.StepsLeft = b - 1
	az = Fn2247(m, g, q, r, 19, w, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == w {
		A = p
		B = q
		C = r
		D = w
		goto a
	}
	k = az
	goto s
t:
	L = i + 12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(N+4))) = k
	z = p
	goto b
u:
	aD = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	t = aD
	x = aE
	y = c + 16
	goto v
w:
	Q = 1
	m.StepsLeft = b - 1
	aG = Fn2247(m, g, x, t, 20, Q, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == Q {
		A = t
		B = x
		C = y
		D = 2
		goto a
	}
	l = aG
	goto x
y:
	R = i + 12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = S
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	*(*int32)(unsafe.Add(a, uint32(S+4))) = l
	T = 0
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return z
}
func Fn2298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, y, aZ, a0, a1, R, ao, ap, a2, a3, a4 int32
	var a5, a6, a7, a8, d, a9, ba, aq, ar, as, at, k, e, p, au, bb int32
	var av, S, bc, aw, T, bd, be, bf, bg, bh, U, bi, bj, ax, ay, bk int32
	var bl, bm, bn, bo, bp, bq, V, br, bs, bt, z, W, bu, az, bv, bw int32
	var q, bx, by, aA, bz, bA, aB, aC, bB, bC, bD, bE, bF, bG, X, bH int32
	var bI, bJ, aD, bK, Y, bL, r, bM, A, bN, bO, aE, bP, l, bQ, B int32
	var bR, bS, bT, C, bU, aF, bV, bW, bX, bY, bZ, Z, b0, b1, b2, D int32
	var aa, aG, b3, b4, b5, b6, b7, b8, b9, aH, ca, cb, ab, cc, aI, cd int32
	var ce, aJ, cf, cg, ch, ci, cj, ck, cl, ac, cm, cn, co, aK, cp, ad int32
	var cq, aL, E, cr, aM, cs, ae, af, ct, cu, cv, ag, ah, cw, F, cx int32
	var cy, cz, aN, s, ai, cA, aj, cB, cC, cD, cE, cF, G, cG, cH, cI int32
	var cJ, n, aO, f, aP, cK, cL, cM, cN, cO, cP, cQ, t, cR, cS, cT int32
	var H, I, cU, aQ, cV, cW, c, cX, u, cY, cZ, aR, c0, c1, J, c2 int32
	var c3, c4, c5, c6, c7, K, L, N, O, c8, c9, da, db, dc, dd, P int32
	var de, df, dg, aS, dh, aT, di, g, h, i, dj, dk, dl, dm, dn, do int32
	var Q, dp, dq, dr int32
	var ds, v, dt, w, du, ak, o, al, am, an, j float64
	x = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	R = l0
	ao = x
	ap = x
	v = float64(0)
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	d = x
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = R
	e = ao
	p = ap
	au = x
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	S = k
	w = v
q:
	bc = m.G1
	aw = 0
	if base.B2i32(bc == aw)|base.B2i32(d == aw) != 0 {
		goto r
	}
	Y = S
s:
	bL = m.G1
	if bL == 0 {
		s = Y
		ai = e
		an = w
		goto e
	}
	r = Y
	o = w
t:
	bM = m.G1
	if bM != 0 {
		goto u
	}
	A = r + 16
v:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	l = A
x:
	bQ = m.G1
	if bQ != 0 {
		goto y
	}
	B = r + 32
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	C = B
B:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	ad = C
D:
	cq = m.G1
	if cq == 0 {
		s = ad
		ai = l
		an = o
		goto e
	}
	aL = ad
	E = l
	al = o
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	af = aL
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	ag = af
	ah = E
	am = al
K:
	cw = m.G1
	if cw != 0 {
		goto L
	}
	F = ag + 16
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	aN = F
O:
	s = aN
	ai = ah
	an = am
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	aT = s
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(y)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	R = aZ
	ao = a1
	ap = a0
	v = ds
	goto k
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = i
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(Q)+12)) = j
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto m
n:
	ba = m.G0
	aq = 16
	ar = ba - aq
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(R+aq)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	k = as
	e = at
	p = ar
	au = base.B2i32(at == 123)
	goto o
p:
	if au != 0 {
		r = k
		o = v
		goto t
	}
	if e == 82 {
		ag = k
		ah = e
		am = v
		goto K
	}
	if e != 54 {
		aL = k
		E = e
		al = v
		goto E
	}
	av = k + 16
	dt = *(*float64)(unsafe.Add(a, uint32(av)))
	S = av
	w = dt
	goto q
r:
	T = 0
	bd = m.G1
	if bd == 2 {
		goto S
	}
	ak = w
	ax = T
	ay = T
T:
	bk = m.G1
	if bk == 2 {
		goto U
	}
	V = T
V:
	br = m.G1
	if br == 0 {
		goto W
	}
	z = ax
	W = ay
X:
	bu = m.G1
	az = 0
	if base.B2i32(bu == az)|base.B2i32(V == az) != 0 {
		goto Y
	}
	q = z
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
ab:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(V == 1) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = m.G1
	if bK == 1 {
		g = S
		h = e
		j = w
		i = 0
		goto a
	}
	Y = aD
	goto s
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bh)))
	du = *(*float64)(unsafe.Add(a, uint32(U)))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ak = du
	ax = bj
	ay = bi
	goto T
g:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*float64)(unsafe.Add(a, uint32(X))) = ak
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = W
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aD = 0
	goto f
U:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto V
W:
	bs = *(*int32)(unsafe.Add(a, _consts[41]))
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	z = bt
	W = bs
	goto X
Y:
	m.StepsLeft = b - 1
	bv = Fn1440(m, z, W, 4, 16)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aB = z
		aC = 0
		goto g
	}
	q = bv
	goto Z
aa:
	*(*float64)(unsafe.Add(a, uint32(q+8))) = ak
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4765(m, q)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bz = m.G1
	if bz == aA {
		aB = q
		aC = aA
		goto g
	}
	goto ad
ae:
	aD = q
	goto f
u:
	A = e
	goto v
w:
	m.StepsLeft = b - 1
	bO = Fn2300(m, A)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bP = m.G1
	if bP == aE {
		g = r
		h = A
		j = o
		i = aE
		goto a
	}
	l = bO
	goto x
y:
	B = r
	goto z
A:
	m.StepsLeft = b - 1
	bS = Fn2300(m, B)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = B
		h = l
		j = o
		i = 2
		goto a
	}
	C = bS
	goto B
C:
	aF = 0
	bV = m.G1
	if bV == 2 {
		goto af
	}
	D = l
	aa = C
	aG = aF
ag:
	b3 = m.G1
	if b3 == 2 {
		goto ah
	}
	aH = aF
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	ab = aG
ak:
	cc = m.G1
	aI = 0
	if base.B2i32(cc == aI)|base.B2i32(aH == aI) != 0 {
		goto al
	}
	aJ = D
am:
	cf = m.G1
	if cf == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cp = m.G1
	if cp == 1 {
		g = C
		h = l
		j = o
		i = 3
		goto a
	}
	ad = aK
	goto D
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	D = b0
	aa = b1
	aG = b2
	goto ag
ao:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aK = 0
	goto h
ah:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aH = b9
	goto ai
aj:
	cb = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = cb
	goto ak
al:
	m.StepsLeft = b - 1
	cd = Fn3315(m, ab, D, aa)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ao
	}
	aJ = cd
	goto am
an:
	aK = aJ
	goto h
F:
	aM = (E - 1) & 65535
	if uint32(aM) <= 150 {
		goto ap
	}
	ae = 16938476
aq:
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	af = ae
	goto G
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[43])))
	ae = cs
	goto aq
H:
	m.StepsLeft = b - 1
	Fn1035(m, 16925907, p)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = af
		h = E
		j = al
		i = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	F = ag
	goto M
N:
	m.StepsLeft = b - 1
	cy = Fn2300(m, F)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = F
		h = ah
		j = am
		i = 5
		goto a
	}
	aN = cy
	goto O
P:
	aj = 0
	cB = m.G1
	if cB == 2 {
		goto ar
	}
	n = s
	aO = aj
	f = 1
	aP = aj
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	t = aj
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	H = aO
	I = aP
aw:
	cU = m.G1
	aQ = 0
	if base.B2i32(cU == aQ)|base.B2i32(t == aQ) != 0 {
		goto ax
	}
	c = H
ay:
	cX = m.G1
	if cX == 0 {
		goto az
	}
	u = I
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
aC:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(t == 1) != 0 {
		goto aD
	}
c:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
	J = f
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
aH:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(t == 2) != 0 {
		goto aI
	}
d:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(t == 3) != 0 {
		goto aJ
	}
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dh = m.G1
	if dh == 1 {
		g = s
		h = ai
		j = an
		i = 6
		goto a
	}
	aT = aS
	goto Q
ar:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = cJ
	aO = cH
	f = cG
	aP = cI
	goto as
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = O
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aS = 0
	goto i
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	t = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, _consts[44]))
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	H = cT
	I = cS
	goto aw
ax:
	m.StepsLeft = b - 1
	cV = Fn1440(m, H, I, 14, 16)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		K = H
		L = f
		N = I
		O = 0
		goto b
	}
	c = cV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	u = base.B2i32(f == 0)
	goto aA
aB:
	if u != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1499(m, c, f)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c0 = m.G1
	if c0 == aR {
		K = c
		L = f
		N = u
		O = aR
		goto b
	}
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = n
	J = base.B2i32(n == 0)
	goto aF
aG:
	if J != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1499(m, c, n)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		K = c
		L = J
		N = u
		O = 2
		goto b
	}
	goto d
aJ:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		K = c
		L = J
		N = u
		O = 3
		goto b
	}
	goto aK
aL:
	aS = c
	goto i
R:
	m.G0 = p + 16
	m.StepsLeft = b
	return aT
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, w, n, o int32
	var x, G, H, al, am, an, ao, ap, aq, ar, k, as, at, I, d, e int32
	var y, au, p, av, aw, ax, ay, az, aA, aB, J, K, z, aC, aD, A int32
	var aE, B, f, C, aF, L, aG, aH, h, aI, aJ, N, O, aK, aL, P int32
	var aM, l, aN, D, aO, aP, aQ, aR, aS, Q, aT, aU, R, S, aV, aW int32
	var aX, aY, aZ, a0, a1, T, a2, a3, a4, q, E, a5, U, a6, a7, F int32
	var a8, a9, ba, bb, bc, bd, be, V, bf, bg, bh, W, bi, c, bj, bk int32
	var bl, bm, bn, r, X, bo, bp, bq, Y, br, Z, i, bs, s, t, u int32
	var bt, bu, bv, bw, bx, by, j, bz, bA, bB int32
	_ = bl
	v = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	w = l0
	n = l1
	o = l2
	x = l3
	G = v
	H = v
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	k = v
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	d = w
	e = G
	y = H
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	B = d
	f = e
	C = y
l:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(k == L) != 0 {
		goto m
	}
	h = B
n:
	aI = m.G1
	aJ = m.G1
	if aJ != 0 {
		goto o
	}
	N = base.B2i32(h != 2)
p:
	if N != 0 {
		goto q
	}
	O = 1
r:
	if O != 0 {
		goto s
	}
	r = h
	X = f
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	Z = X
v:
	i = Z
a:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = af
	n = ak
	o = ag
	x = ah
	G = ai
	H = aj
	goto f
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = C
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = ar
	goto h
i:
	at = *(*int32)(unsafe.Add(a, uint32(w+8)))
	I = *(*int32)(unsafe.Add(a, uint32(at+136)))
	d = I
	e = 10
	y = base.B2i32(I == 0)
	goto j
k:
	if y != 0 {
		i = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if av&32 == 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		i = e
		goto a
	}
	aB = base.B2i32(p <= 0)
	if p <= 0 {
		i = e
		goto a
	}
	J = aB
	K = d + 8
y:
	z = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if aC&32 != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z+16)))
	A = aD
A:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	f = aE
	C = J
	goto l
x:
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if ax == 0 {
		i = e
		goto a
	}
	ay = base.B2i32(p <= 0)
	if p <= 0 {
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = ay
	K = az
	goto y
z:
	A = z + 8
	goto A
m:
	m.StepsLeft = b - 1
	aG = Fn1647(m, f, n)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		s = B
		t = f
		u = 0
		goto b
	}
	h = aG
	goto n
o:
	N = C
	goto p
q:
	O = aI
	goto r
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	l = f
C:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	c = h
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
G:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	r = c
	X = l
	goto t
B:
	m.StepsLeft = b - 1
	aL = Fn2360(m, o, x, f, n)
	a = m.M
	b = m.StepsLeft
	P = 1
	aM = m.G1
	if aM == P {
		s = h
		t = f
		u = P
		goto b
	}
	l = aL
	goto C
D:
	D = 0
	aO = m.G1
	if aO == 2 {
		goto K
	}
	R = D
	S = D
L:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	T = D
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	q = R
	E = S
P:
	a5 = m.G1
	U = 0
	if base.B2i32(a5 == U)|base.B2i32(T == U) != 0 {
		goto Q
	}
	F = q
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		s = h
		t = l
		u = 2
		goto b
	}
	c = W
	goto E
K:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aT
	S = aU
	goto L
T:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	W = 0
	goto c
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	T = a1
	goto N
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	q = a4
	E = a3
	goto P
Q:
	m.StepsLeft = b - 1
	a6 = Fn1440(m, q, E, 8, 48)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto T
	}
	F = a6
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 2
	W = F
	goto c
F:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
d:
	goto G
H:
	m.StepsLeft = b - 1
	bl = Fn183(m, l, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = c
		t = l
		u = 3
		goto b
	}
	goto I
J:
	m.StepsLeft = b
	return c
u:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bp&32 != 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+16)))
	Y = bq
V:
	br = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	Z = br
	goto v
U:
	Y = r + 8
	goto V
w:
	m.StepsLeft = b
	return i
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, c, d, G int32
	var Q, R, S, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, T, U, V int32
	var W, aJ, v, w, l, n, aK, aL, X, aM, h, x, aN, Y, aO, aP int32
	var i, aQ, aR, j, aS, aT, Z, aU, y, aV, aW, z, aX, aa, aY, aZ int32
	var a0, a1, a2, A, a3, a4, a5, a6, H, I, B, ab, a7, a8, a9, ba int32
	var bb, bc, bd, J, be, bf, C, bg, ac, bh, bi, D, ad, bj, K, bk int32
	var ae, bl, bm, af, ag, ah, bn, bo, bp, bq, br, bs, E, bt, bu, bv int32
	var ai, bw, e, bx, aj, by, L, F, N, bz, ak, bA, bB, bC, bD, al int32
	var am, O, an, ao, bE, bF, P, bG, bH, bI, o, p, q, r, s, t int32
	var bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR int32
	_ = bB
	u = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	c = l0
	d = l1
	G = l2
	Q = u
	R = u
	S = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	v = G
	w = Q
	l = R
	n = S
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	h = v
	x = w
l:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(g == Y) != 0 {
		goto m
	}
	i = x
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	j = l
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	y = c
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	z = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	e = y
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	F = d
	N = z
x:
	bz = m.G1
	if F != 0 {
		goto y
	}
	ak = 1
z:
	if ak != 0 {
		goto A
	}
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	al = e
	am = F
	O = N
	an = i
	ao = j
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	P = al
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = au
	d = az
	G = av
	Q = aw
	R = ax
	S = ay
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = t
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	aI = m.G0
	T = aI - 16
	m.G0 = T
	U = 4
	V = (G-1)&-4 + U
	W = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W+U)))
	v = V
	w = W
	l = base.B2i32(uint32(aJ) <= uint32(V))
	n = T
	goto j
k:
	if l != 0 {
		al = c
		am = d
		O = v
		an = w
		ao = l
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	X = aL + v
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	h = X
	x = aM
	goto l
m:
	m.StepsLeft = b - 1
	aO = Fn2266(m, c, x)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = c
		p = d
		q = h
		r = x
		s = l
		t = 0
		goto a
	}
	i = aO
	goto n
o:
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	j = aR
	goto p
q:
	m.StepsLeft = b - 1
	aT = Fn2266(m, c, j)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aU = m.G1
	if aU == Z {
		o = c
		p = d
		q = h
		r = i
		s = j
		t = Z
		goto a
	}
	y = aT
	goto r
s:
	aW = *(*int32)(unsafe.Add(a, uint32(h+16)))
	z = aW
	goto t
u:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto J
	}
	H = i
	I = y
	B = z
	ab = aa
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	J = aa
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	C = ab
O:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(J == ac) != 0 {
		goto P
	}
	D = C
Q:
	if B != 0 {
		goto R
	}
	ad = 0
S:
	bj = m.G1
	if bj != 0 {
		goto T
	}
	K = ad
U:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(J == 1) != 0 {
		goto V
	}
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		o = y
		p = d
		q = z
		r = i
		s = j
		t = 2
		goto a
	}
	e = ai
	goto v
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = a3
	I = a6
	B = a4
	ab = a5
	goto K
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ah
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ag
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ai = 0
	goto b
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	J = bd
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, _consts[46]))
	C = bf
	goto O
P:
	m.StepsLeft = b - 1
	bh = Fn2818(m, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		af = B
		ag = C
		ah = 0
		goto c
	}
	D = bh
	goto Q
R:
	ad = 6
	goto S
T:
	K = B
	goto U
V:
	m.StepsLeft = b - 1
	Fn3264(m, D, H, I, K)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bl = m.G1
	if bl == ae {
		af = K
		ag = D
		ah = ae
		goto c
	}
	goto W
X:
	ai = D
	goto b
w:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aj < 0 {
		goto Y
	}
	L = aj
Z:
	F = base.B2i32(L&64 == 0)
	N = L
	goto x
Y:
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
d:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = by
	goto Z
y:
	ak = bz
	goto z
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
ab:
	goto B
aa:
	m.StepsLeft = b - 1
	bB = Fn2812(m, e)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = e
		p = F
		q = N
		r = i
		s = j
		t = 3
		goto a
	}
	goto ab
C:
	m.G0 = n + 16
	m.StepsLeft = b
	return e
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	P = bF
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16852565, n)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = P
		p = am
		q = O
		r = an
		s = ao
		t = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, w, e, d int32
	var ac, ad, ae, aL, aM, aN, aO, aP, aQ, aR, f, aS, aT, af, aU, x int32
	var l, J, aV, K, L, aW, ag, aX, aY, y, aZ, ah, z, a0, a1, ai int32
	var a2, N, a3, O, P, a4, a5, a6, aj, A, n, a7, a8, a9, B, ba int32
	var bb, bc, bd, C, be, q, bf, bg, bh, bi, bj, r, bk, bl, bm, bn int32
	var bo, c, ak, D, al, E, bp, bq, br, bs, bt, bu, bv, Q, bw, R int32
	var bx, S, am, F, T, by, U, V, bz, an, bA, s, G, H, I, bB int32
	var ao, bC, bD, W, bE, X, Y, Z, aa, bF, bG, ap, bH, aq, t, bI int32
	var ar, as, at, au, av, bJ, bK, bL, bM, bN, bO, u, bP, bQ, bR, aw int32
	var bS, ax, o, ay, az, bT, ab, bU, bV, bW, bX, g, h, i, j, bY int32
	var bZ, b0, b1, b2, b3, p, b4, b5, b6 int32
	v = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	w = l0
	e = l1
	d = l2
	ac = v
	ad = v
	ae = v
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	f = v
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	x = ac
	l = ad
	J = ae
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	L = x
n:
	aW = m.G1
	ag = 0
	if base.B2i32(aW == ag)|base.B2i32(f == ag) != 0 {
		goto o
	}
	y = L
p:
	aZ = m.G1
	if y != 0 {
		goto q
	}
	ah = 1
r:
	if ah == 0 {
		O = e
		P = y
		goto s
	}
	z = y
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	N = e
v:
	a3 = m.G1
	if a3 == 0 {
		o = N
		ay = d
		az = z
		goto w
	}
	O = N
	P = z
s:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aj = P
y:
	A = O
	n = aj
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	B = A
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	C = B
F:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
	ax = d
H:
	o = C
	ay = ax
	az = n
w:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	ab = ay
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
L:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
c:
	bX = m.G1
	if bX == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = aF
	e = aK
	d = aG
	ac = aH
	ad = aI
	ae = aJ
	goto h
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = J
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto j
k:
	aT = m.G0
	af = aT - 16
	m.G0 = af
	aU = *(*int32)(unsafe.Add(a, uint32(w+8)))
	x = base.B2i32(e == d)
	l = af
	J = aU
	goto l
m:
	if x != 0 {
		z = x
		goto t
	}
	K = 2
	if d == K {
		A = e
		n = K
		goto z
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	aX = Fn4086(m, e, d)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = e
		h = d
		i = L
		j = 0
		goto a
	}
	y = aX
	goto p
q:
	ah = aZ
	goto r
u:
	m.StepsLeft = b - 1
	a1 = Fn3979(m, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a2 = m.G1
	if a2 == ai {
		g = e
		h = d
		i = z
		j = ai
		goto a
	}
	N = a1
	goto v
x:
	m.StepsLeft = b - 1
	a5 = Fn3979(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = O
		h = d
		i = P
		j = 2
		goto a
	}
	aj = a5
	goto y
A:
	m.StepsLeft = b - 1
	a8 = Fn3979(m, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = A
		h = d
		i = n
		j = 3
		goto a
	}
	B = a8
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	goto D
E:
	m.StepsLeft = b - 1
	bc = Fn171(m, 2, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = B
		h = d
		i = n
		j = 4
		goto a
	}
	C = bc
	goto F
G:
	q = 0
	bf = m.G1
	if bf == 2 {
		goto P
	}
	c = C
	ak = q
	D = q
	al = q
	E = q
Q:
	bp = m.G1
	if bp == 2 {
		goto R
	}
	Q = q
S:
	bw = m.G1
	if bw != 0 {
		goto T
	}
	R = base.B2i32(c == 0)
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	F = R
	T = al
W:
	by = m.G1
	if by == 0 {
		goto X
	}
	s = F
	G = D
	H = T
	I = E
Y:
	bB = m.G1
	ao = 0
	if base.B2i32(bB == ao)|base.B2i32(Q == ao) != 0 {
		goto Z
	}
	W = G
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
ac:
	X = s
	Y = W
	Z = H
	aa = I
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(Q == 1) != 0 {
		goto ad
	}
	aq = c
ae:
	t = aq
b:
	bI = m.G1
	if bI == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		g = C
		h = d
		i = n
		j = 5
		goto a
	}
	ax = aw
	goto H
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = bk
	ak = bl
	D = bo
	al = bm
	E = bn
	goto Q
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = av
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	aw = 0
	goto e
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Q = bv
	goto S
T:
	R = ak
	goto U
V:
	if R != 0 {
		t = c
		goto b
	}
	if c&3 != 0 {
		t = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&31 == 27 {
		t = c
		goto b
	}
	am = S & 2048
	if am != 0 {
		t = c
		goto b
	}
	F = S & 16789504
	T = am
	goto W
X:
	if F != 0 {
		X = F
		Y = D
		Z = T
		aa = E
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = c + 12
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if bz <= U {
		X = U
		Y = D
		Z = V
		aa = E
		goto d
	}
	an = c + 16
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	s = U
	G = bA
	H = V
	I = an
	goto Y
Z:
	m.StepsLeft = b - 1
	bC = Fn1546(m, G, s, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ar = s
		as = G
		at = H
		au = I
		av = 0
		goto f
	}
	W = bC
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(I))) = W
	goto ac
ad:
	m.StepsLeft = b - 1
	bG = Fn2812(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bH = m.G1
	if bH == ap {
		ar = X
		as = Y
		at = Z
		au = aa
		av = ap
		goto f
	}
	aq = bG
	goto ae
af:
	aw = t
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(J+52))) = o
	ab = base.B2i32(o == 0)
	goto J
K:
	if ab != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1499(m, w, o)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = o
		h = ab
		i = az
		j = 6
		goto a
	}
	goto c
N:
	m.G0 = l + 16
	goto O
}
func Fn2502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, P, Q, R, S, T, u, U, V, W, X, c, e, F, G, Y int32
	var Z, aa, ab, ac, ad, ae, f, af, H, n, d, ag, B, C, v, ah int32
	var I, ai, aj, g, ak, al, J, am, K, an, ao, o, ap, aq, ar, as int32
	var at, au, av, D, aw, L, N, w, p, ax, ay, az, aA, aB, x, y int32
	var aC, aD, aE, O, aF, q, r, s, t, aG, aH, E, aI, aJ, aK, h int32
	var i, j, k, l, aL, aM, aN, aO, aP, aQ, z, aR, aS, aT int32
	_, _ = aq, at
	A = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	e = l1
	F = A
	G = A
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	f = A
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	n = F
	d = G
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	v = n
j:
	ah = m.G1
	I = 0
	if base.B2i32(ah == I)|base.B2i32(f == I) != 0 {
		goto k
	}
	g = e
l:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
	K = v
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	o = K
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 3) != 0 {
		goto s
	}
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	w = o
	p = d
v:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 4) != 0 {
		goto w
	}
x:
	az = m.G1
	if az == 0 {
		goto y
	}
	x = c
	y = g
z:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 5) != 0 {
		goto A
	}
	O = x
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	q = O
	r = y
	s = w
	t = p
b:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	E = q
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	m.StepsLeft = b
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = U
	e = X
	F = V
	G = W
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = l
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c+224)))
	n = base.B2i32(H == 0)
	d = H
	goto h
i:
	if n != 0 {
		q = c
		r = e
		s = n
		t = d
		goto b
	}
	if d&3 != 0 {
		q = c
		r = e
		s = n
		t = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&31 == 27 {
		q = c
		r = e
		s = B
		t = d
		goto b
	}
	C = B & 2048
	if C != 0 {
		q = c
		r = e
		s = C
		t = d
		goto b
	}
	v = C
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn3979(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		h = c
		i = e
		j = v
		k = d
		l = 0
		goto a
	}
	g = ai
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn2503(m, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		h = c
		i = g
		j = v
		k = d
		l = J
		goto a
	}
	K = al
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c+228)))
	o = ao
	goto p
q:
	m.StepsLeft = b - 1
	aq = Fn224(m, o)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = c
		i = g
		j = o
		k = d
		l = 2
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	at = Fn183(m, d, g)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		h = c
		i = g
		j = o
		k = d
		l = 3
		goto a
	}
	goto t
u:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&8192 != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = aw
J:
	N = 1
	w = D
	p = L<<(uint(N)%32) - N
	goto v
I:
	L = int32(uint32(D)>>15) & 127
	goto J
w:
	m.StepsLeft = b - 1
	Fn2504(m, c, g, p)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		h = c
		i = g
		j = w
		k = p
		l = 4
		goto a
	}
	goto x
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+228)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+224)))
	x = aB
	y = aA
	goto z
A:
	m.StepsLeft = b - 1
	aD = Fn222(m, y, x)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = x
		i = y
		j = w
		k = p
		l = 5
		goto a
	}
	O = aD
	goto B
C:
	m.StepsLeft = b
	return
D:
	aH = *(*int32)(unsafe.Add(a, _consts[39]))
	E = aH
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16839974, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		h = E
		i = r
		j = s
		k = t
		l = 6
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2552(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, b, g, G, H int32
	var I, al, am, an, ao, ap, aq, ar, l, as, at, c, au, av, u, J int32
	var aw, K, L, N, O, P, h, i, Q, R, n, ax, e, o, v, w int32
	var ay, S, az, aA, T, aB, U, p, q, aC, aD, aE, x, aF, aG, aH int32
	var aI, aJ, r, aK, aL, aM, aN, y, z, V, W, aO, aP, aQ, aR, aS int32
	var aT, aU, X, aV, aW, s, aX, A, B, C, aY, Y, Z, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, t, a8, a9, ba, aa, bb, bc, bd, be, bf int32
	var D, E, F, bg, bh, bi, bj, bk, bl, j, bm, bn, bo int32
	_, _ = aZ, bd
	k = 0
	ab = m.G1
	if ab == 2 {
		goto h
	}
	b = l0
	g = l1
	G = k
	H = k
	I = k
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	l = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	e = b
	o = G
	v = H
	w = I
m:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(l == S) != 0 {
		goto n
	}
	T = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = g
	q = T
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
s:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
c:
	bf = m.G1
	if bf == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ag
	g = ak
	G = ah
	H = ai
	I = aj
	goto i
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = F
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = d
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto k
l:
	at = m.G0
	c = at - 16
	m.G0 = c
	if b == 0 {
		goto y
	}
	if uint32(b) <= 122 {
		goto z
	}
	if uint32(b) <= 4294967172 {
		goto A
	}
	aw = b - 5
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aw)
	n = 1
e:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	e = ax
	o = n
	v = c
	w = c + 11
	goto m
y:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(au)
	n = 1
	goto e
z:
	av = b + 5
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(av)
	n = 1
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(R)
	n = Q + 1
	goto e
a:
	Q = i
	R = 0 - i
	goto f
b:
	Q = h
	R = h
	goto f
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(J)
	K = 2
	L = b >> 16
	switch L + 1 {
	case 0:
		i = K
		goto a
	case 1:
		h = K
		goto b
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(L)
	N = 3
	O = b >> 24
	switch O + 1 {
	case 0:
		i = N
		goto a
	case 1:
		h = N
		goto b
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(O)
	P = 4
	if b < 0 {
		i = P
		goto a
	}
	h = P
	goto b
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b)
	u = 1
	J = b >> 8
	switch J + u {
	case 0:
		i = u
		goto a
	case 1:
		h = u
		goto b
	default:
		goto B
	}
n:
	m.StepsLeft = d - 1
	az = Fn4020(m, e, w, o)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = g
		E = o
		F = 0
		goto d
	}
	T = az
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(g+4)))
	p = U
	q = base.B2i32(U == 0)
	goto q
r:
	if q != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aD < 1024 {
		goto c
	}
	goto s
t:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto C
	}
	y = p
	z = e
	V = x
	W = x
D:
	aO = m.G1
	if aO == 2 {
		goto E
	}
	X = x
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	A = z
	B = V
	C = W
H:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(X == Y) != 0 {
		goto I
	}
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = 1
	bb = m.G1
	if bb == aa {
		D = p
		E = q
		F = aa
		goto d
	}
	goto u
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	y = aK
	z = aL
	V = aN
	W = aM
	goto D
L:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = B
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto g
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	X = aU
	goto F
G:
	aW = m.G0
	s = aW - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	A = aX
	B = s + 12
	C = s
	goto H
I:
	Z = 1
	m.StepsLeft = d - 1
	aZ = Fn5004(m, y, A, Z, B)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == Z {
		goto L
	}
	goto J
K:
	m.G0 = C + 16
	goto g
v:
	m.StepsLeft = d - 1
	bd = Fn3980(m, e, 0)
	a = m.M
	d = m.StepsLeft
	be = m.G1
	if be == 1 {
		D = p
		E = q
		F = 2
		goto d
	}
	goto c
w:
	m.G0 = v + 16
	goto x
}
func Fn2581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ae, af, ag, ah, ai, f, aj, ak, al, am, an, ao, g, F, O int32
	var P, Q, q, ap, aq, ar, as, at, au, av, k, aw, ax, G, ay, l int32
	var c, az, r, n, aA, R, aB, aC, H, aD, h, S, o, aE, d, s int32
	var aF, T, aG, aH, aI, aJ, aK, U, aL, aM, e, V, aN, aO, aP, aQ int32
	var aR, aS, aT, W, aU, t, aV, X, Y, aW, p, I, aX, aY, u, Z int32
	var J, K, aZ, aa, a0, a1, v, a2, a3, a4, a5, a6, a7, a8, ab, a9 int32
	var ba, bb, ac, ad, bc, w, bd, be, x, y, bf, bg, bh, L, bi, bj int32
	var bk, N, bl, bm, bn, z, bo, A, B, C, D, E, bp, bq, br, bs int32
	var bt, bu, i, bv, bw, bx int32
	_ = bm
	j = 0
	ae = m.G1
	if ae == 2 {
		goto h
	}
	g = l0
	F = l1
	O = j
	P = j
	Q = j
	q = j
i:
	ap = m.G1
	if ap == 2 {
		goto j
	}
	k = j
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	l = F
	c = P
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	r = O
	n = Q
o:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(k == R) != 0 {
		goto p
	}
	H = l
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	d = H
	s = r
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	w = s
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	x = n
	y = q
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	L = w
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	N = L
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	z = d
c:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aj
	F = ao
	O = ak
	P = al
	Q = am
	q = an
	goto i
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = E
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	m.StepsLeft = b
	return 0
j:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	k = av
	goto k
l:
	ax = m.G0
	G = ax - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(F+36)))
	l = ay
	c = G
	goto m
n:
	if l != 0 {
		r = c + 8
		n = c + 12
		goto o
	}
	z = g
	goto c
p:
	m.StepsLeft = b - 1
	aB = Fn3954(m, l, r, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = l
		B = r
		C = n
		D = q
		E = 0
		goto a
	}
	H = aB
	goto q
r:
	if H == 0 {
		goto E
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	o = h + 4
b:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	d = h
	s = aE
	goto s
E:
	z = g
	goto c
f:
	switch h {
	case 0:
		o = 17863916
		goto b
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if h&1 != 0 {
		goto H
	}
	S = 17865128
I:
	o = S
	goto b
G:
	o = 17863912
	goto b
F:
	o = 17863908
	goto b
H:
	S = 17863836
	goto I
t:
	T = 0
	aG = m.G1
	if aG == 2 {
		goto J
	}
	e = s
	V = T
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	W = T
M:
	aU = m.G1
	if aU != 0 {
		goto N
	}
	t = base.B2i32(e == 0)
O:
	aV = m.G1
	if aV == 0 {
		goto P
	}
	K = t
Q:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(W == aa) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	v = K
d:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = 1
	bc = m.G1
	if bc == ad {
		A = d
		B = s
		C = n
		D = q
		E = ad
		goto a
	}
	w = ac
	goto u
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e = aL
	V = aM
	goto K
V:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = K
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	ac = 0
	goto g
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto M
N:
	t = V
	goto O
P:
	if t != 0 {
		J = t
		goto e
	}
	X = e & 3
	if X != 0 {
		J = X
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.B2i32(Y&31 != 2)
	if Y&31 != 2 {
		J = aW
		goto e
	}
	p = e
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	if p&3 == I {
		goto X
	}
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	u = aY
Z:
	if u != 0 {
		goto aa
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if Z != 0 {
		p = Z
		goto W
	}
	v = I
	goto d
e:
	K = J
	goto Q
X:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX&8223 == 8194 {
		u = 0
		goto Z
	}
	goto Y
aa:
	if u == -1 {
		v = I
		goto d
	}
	v = u
	goto d
R:
	m.StepsLeft = b - 1
	Fn1019(m, e, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ac = v
	goto g
v:
	be = *(*int32)(unsafe.Add(a, _consts[48]))
	x = be
	y = c + 12
	goto w
x:
	m.StepsLeft = b - 1
	bg = Fn3944(m, x, w, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		A = d
		B = w
		C = x
		D = y
		E = 2
		goto a
	}
	L = bg
	goto y
z:
	if L == 0 {
		z = d
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	N = bk
	goto A
B:
	m.StepsLeft = b - 1
	bm = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		A = d
		B = N
		C = x
		D = y
		E = 3
		goto a
	}
	goto C
D:
	m.G0 = c + 16
	m.StepsLeft = b
	return z
}
func Fn2641(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, v, l, J int32
	var K, w, L, aj, ak, al, am, an, ao, ap, n, aq, ar, o, as, p int32
	var e, f, x, at, N, au, av, aw, ax, ay, q, az, aA, aB, aC, r int32
	var y, z, A, aD, aE, aF, aG, aH, aI, aJ, aK, O, P, aL, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW, R, aX, b, aY, t int32
	var aZ, g, a0, a1, S, T, a2, a3, U, V, B, u, a4, C, a5, a6 int32
	var W, X, D, a7, h, i, a8, a9, E, ba, bb, bc, F, G, H, I int32
	var bd, be, bf, bg, bh, bi, j, bj, bk, bl int32
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	v = l0
	l = l1
	J = k
	K = k
	w = 135
	L = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	p = v
	e = J
	f = K
	x = L
i:
	at = m.G1
	N = 0
	if base.B2i32(at == N)|base.B2i32(n == N) != 0 {
		goto j
	}
	b = p
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	t = b - 2
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	B = b
	u = e
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	W = u
q:
	X = B
	D = W
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	h = X
	i = D
a:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	E = h
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	bc = m.G1
	if bc == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = ad
	l = ai
	J = af
	K = ag
	w = ae
	L = ah
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = c
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto g
h:
	ar = m.G0
	o = ar - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	p = as
	e = 2
	f = o
	x = o + 12
	goto i
j:
	au = m.G1
	if au == 2 {
		goto y
	}
	r = l
	y = p
	z = 1
	A = x
z:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto A
	}
	O = 0
B:
	if base.B2i32(aD == 0)|base.B2i32(O == 0) != 0 {
		goto C
	}
	Q = r
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		F = p
		G = l
		H = e
		I = 0
		goto b
	}
	b = R
	goto k
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = az
	y = aA
	z = aB
	A = aC
	goto z
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = P
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	R = 0
	goto c
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto B
C:
	P = 0
	m.StepsLeft = c - 1
	aL = Fn4928(m, r, y, z, A, 10, P)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	Q = aL
	goto D
E:
	R = Q
	goto c
l:
	t = l
	goto m
n:
	switch t {
	case 0, 8:
		X = b
		D = e
		goto r
	default:
	}
	if b == 0 {
		h = b
		i = e
		goto a
	}
	if b&3 != 0 {
		h = b
		i = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&31 != 7 {
		h = b
		i = g
		goto a
	}
	if g&8192 == 0 {
		goto G
	}
	if g&4161536 != 65536 {
		h = b
		i = g
		goto a
	}
	S = b + 8
H:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a2&32 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = a3
J:
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	B = V
	u = T
	goto o
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a0 != 2 {
		h = b
		i = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	S = a1
	goto H
I:
	U = b + 8
	goto J
p:
	C = 1
	m.StepsLeft = c - 1
	a5 = Fn5050(m, u, w, C, f)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == C {
		F = B
		G = t
		H = u
		I = C
		goto b
	}
	W = a5
	goto q
s:
	m.G0 = f + 16
	m.StepsLeft = c
	return D
t:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = a9
	goto u
v:
	m.StepsLeft = c - 1
	Fn1016(m, E, 16867928, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = E
		G = t
		H = i
		I = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, A, ae, af, n, o, ag, ah, ai, aj, ak int32
	var al, am, an, B, ao, ap, aq, ar, as, g, at, au, av, aw, C, c int32
	var D, E, ax, ay, az, aA, aB, aC, aD, p, aE, aF, aG, F, aH, q int32
	var r, s, aI, G, t, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, i int32
	var u, v, w, aS, aT, aU, aV, aW, aX, aY, aZ, H, I, a0, a1, J int32
	var a2, a3, a4, a5, a6, a7, a8, j, a9, ba, bb, K, bc, d, bd, be int32
	var L, bf, bg, x, bh, bi, bj, bk, bl, N, bm, bn, O, P, bo, bp int32
	var bq, br, bs, bt, bu, Q, bv, bw, e, R, bx, by, y, z, bz, S int32
	var bA, bB, bC, bD, bE, bF, bG, bH, T, bI, bJ, bK, U, bL, bM, V int32
	var W, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV, l, bW, X, bX, bY int32
	var bZ, b0, b1, b2, b3, Y, b4, b5, b6 int32
	f = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	n = l0
	o = l1
g:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto h
	}
	B = 0
i:
	if base.B2i32(ag == 0)|base.B2i32(B == 0) != 0 {
		goto j
	}
	X = n
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = ae
	o = af
	goto g
m:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	B = an
	goto i
j:
	ao = m.G1
	if ao == 2 {
		goto n
	}
	C = f
	c = o
	D = f
	E = f
o:
	ax = m.G1
	if ax == 2 {
		goto p
	}
	p = f
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	q = C
	r = D
	s = E
s:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(p == G) != 0 {
		goto t
	}
	d = q
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
w:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bW = m.G1
	if bW == 1 {
		goto m
	}
	X = l
	goto k
n:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = aw
	c = at
	D = au
	E = av
	goto o
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	l = 0
	goto a
p:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	p = aD
	goto q
r:
	if c&1 != 0 {
		l = c
		goto a
	}
	if c == 0 {
		goto d
	}
	if c&2 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 == 10 {
		l = c
		goto a
	}
d:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	F = aG + 8
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	q = F
	r = 2
	s = aH
	goto s
t:
	t = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	i = c
	u = 3233
	v = t
	w = t
B:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto C
	}
	H = t
D:
	if base.B2i32(aS == 0)|base.B2i32(H == 0) != 0 {
		goto E
	}
	J = i
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G1
	if bc == 1 {
		V = q
		W = 0
		goto c
	}
	d = K
	goto u
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = aO
	u = aP
	v = aQ
	w = aR
	goto B
H:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = I
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	K = 0
	goto e
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	H = aZ
	goto D
E:
	I = 0
	m.StepsLeft = b - 1
	a0 = Fn4928(m, i, u, v, w, 10, I)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto H
	}
	J = a0
	goto F
G:
	K = J
	goto e
v:
	switch d - 2 {
	case 0, 8:
		L = r
		goto I
	default:
	}
	if d&1 == 0 {
		goto J
	}
K:
	L = d
I:
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = s
	l = L
	goto a
b:
	goto w
J:
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if be&31 != 10 {
		goto b
	}
	goto K
x:
	x = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	O = x
	P = x
M:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	Q = x
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	y = O
	z = P
Q:
	bz = m.G1
	S = 0
	if base.B2i32(bz == S)|base.B2i32(Q == S) != 0 {
		goto R
	}
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
U:
	U = 1
	bL = m.G1
	if bL == U {
		V = d
		W = U
		goto c
	}
	goto y
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = bm
	P = bn
	goto M
V:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = z
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	goto U
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Q = bu
	goto O
P:
	bw = m.G0
	e = bw - 32
	m.G0 = e
	m.StepsLeft = b - 1
	R = Fn2806(m, c)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	by = Fn2806(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+16))) = by
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16784433
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16811085
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	y = e
	z = bx
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16908764, y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return X
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aj, ak, al, am, an, j, ao, ap, aq, ar, as, at, e, k, c int32
	var V, W, G, au, av, aw, ax, ay, az, aA, l, aB, A, n, aC, H int32
	var X, aD, aE, aF, p, I, aG, Y, aH, aI, B, aJ, Z, J, K, aK int32
	var aa, C, L, N, aL, aM, ab, ac, ad, q, f, g, h, d, aN, aO int32
	var D, aP, aQ, aR, ae, aS, af, i, aT, aU, aV, r, aW, ag, aX, aY int32
	var aZ, ah, O, E, P, a0, F, Q, R, S, T, U, a1, ai, a2, a3 int32
	var s, t, u, v, w, x, y, a4, a5, a6, a7, a8, a9, o, ba, bb int32
	var bc int32
	z = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	e = l0
	k = l1
	c = l2
	V = z
	W = z
	G = z
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	l = z
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	A = V
	n = W
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	p = A
	I = G
m:
	aG = m.G1
	Y = 0
	if base.B2i32(aG == Y)|base.B2i32(l == Y) != 0 {
		goto n
	}
	B = I
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	J = p
	K = B
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	C = e
	L = J
	N = K
b:
	aL = m.G1
	if aL != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = base.B2i32(C == 1)
	ac = 0
	ad = aM
t:
	q = C
	f = ab
	g = ac
	h = N
	d = ad
c:
	aN = m.G1
	if aN|f == 0 {
		F = q
		Q = d
		R = c
		S = f
		T = g
		U = h
		goto d
	}
	aO = m.G1
	if aO == 0 {
		goto u
	}
	D = q
v:
	aP = m.G1
	if aP|D != 0 {
		goto w
	}
	i = d >> 1
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	r = g
z:
	aW = m.G1
	ag = 0
	if base.B2i32(aW == ag)&base.B2i32(ag <= i) != 0 {
		O = i
		E = c
		P = r
		goto e
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
	ah = c
B:
	O = i
	E = ah
	P = r
e:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	F = O
	Q = d
	R = E
	S = f
	T = P
	U = h
d:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 4) != 0 {
		goto D
	}
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ao
	k = at
	c = ap
	V = aq
	W = ar
	G = as
	goto g
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto i
j:
	A = base.B2i32(e <= 0)
	n = 1
	goto k
l:
	if A != 0 {
		J = A
		K = G
		goto q
	}
	H = 2
	X = *(*int32)(unsafe.Add(a, uint32(e<<(uint(H)%32)+k-4)))
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	aF = Fn4895(m, aE)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = e
		L = X
		N = H
		goto b
	}
	p = X
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	aH = Fn1634(m, p)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = e
		t = k
		u = c
		v = p
		w = n
		x = I
		y = 0
		goto a
	}
	B = aH
	goto o
p:
	Z = e - 1
	if Z != 0 {
		C = Z
		L = p
		N = B
		goto b
	}
	q = 0
	f = 1
	g = n
	h = B
	d = 2
	goto c
r:
	if e < 0 {
		F = e
		Q = k
		R = c
		S = J
		T = n
		U = K
		goto d
	}
	aa = 2
	q = 0
	f = 1
	g = n
	h = aa
	d = aa
	goto c
s:
	ab = L
	ac = n
	ad = k
	goto t
u:
	if g != 0 {
		O = q
		E = c
		P = g
		goto e
	}
	D = base.B2i32(d&1 == 0)
	goto v
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	af = D
H:
	i = af
	goto x
G:
	m.StepsLeft = b - 1
	aR = Fn2657(m, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aS = m.G1
	if aS == ae {
		s = D
		t = d
		u = c
		v = f
		w = g
		x = h
		y = ae
		goto a
	}
	af = aR
	goto H
y:
	m.StepsLeft = b - 1
	aU = Fn2633(m, h)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		s = i
		t = d
		u = c
		v = f
		w = g
		x = h
		y = 2
		goto a
	}
	r = aU
	goto z
A:
	m.StepsLeft = b - 1
	aY = Fn2776(m, c, i, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		s = i
		t = d
		u = c
		v = f
		w = r
		x = h
		y = 3
		goto a
	}
	ah = aY
	goto B
C:
	m.StepsLeft = b
	return E
D:
	ai = 1
	m.StepsLeft = b - 1
	Fn4903(m, F, 0, ai)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == ai {
		s = F
		t = Q
		u = R
		v = S
		w = T
		x = U
		y = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, d, g, v int32
	var k, Q, R, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, S, w, aL int32
	var x, y, n, aM, o, aN, T, z, aO, aP, aQ, aR, aS, p, aT, aU int32
	var aV, aW, q, A, B, C, aX, aY, aZ, a0, a1, a2, a3, a4, U, V int32
	var a5, a6, W, a7, a8, a9, ba, bb, bc, bd, r, be, bf, bg, X, bh int32
	var c, bi, bj, Y, D, bk, s, Z, E, F, bl, bm, bn, bo, bp, bq int32
	var br, bs, i, bt, bu, bv, bw, bx, by, bz, aa, bA, ab, t, bB, ac int32
	var ad, bC, bD, ae, bE, bF, bG, bH, bI, bJ, af, bK, bL, bM, bN, bO int32
	var ag, ah, bP, j, bQ, ai, bR, bS, aj, G, bT, H, bU, bV, bW, bX int32
	var bY, ak, bZ, b0, al, am, b1, b2, b3, b4, b5, b6, b7, an, b8, b9 int32
	var e, ao, ca, cb, I, J, cc, ap, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aq, cl, cm, cn, co, cp, K, cq, L, N, O, P, cr, cs, ct, cu int32
	var cv, cw, h, cx, cy, cz int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	d = l0
	g = l1
	v = l2
	k = l3
	Q = u
	R = u
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	l = u
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	y = Q
	n = R
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	o = y
p:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(l == T) != 0 {
		goto q
	}
	c = n
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	E = g
	F = o
t:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	j = F
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	G = E
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	K = j
b:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aw
	g = aB
	v = ax
	k = ay
	Q = az
	R = aA
	goto j
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = P
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return 0
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto l
m:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aK & 31
d:
	y = x
	n = base.B2i32(g == 12)
	goto n
c:
	S = 1
	w = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(w) <= 5)&(int32(base.Ui32(int32(43))>>(uint(w)%32))&S) == 0 {
		x = d&S | 20
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[50])))
	x = aL
	goto d
o:
	if n != 0 {
		goto C
	}
	if g == y {
		K = d
		goto b
	}
C:
	o = 2
	goto p
q:
	z = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	q = d
	A = k
	B = z
	C = z
E:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto F
	}
	U = z
G:
	if base.B2i32(aX == 0)|base.B2i32(U == 0) != 0 {
		goto H
	}
	W = q
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = m.G1
	if bh == 1 {
		L = g
		N = o
		O = n
		P = 0
		goto a
	}
	c = X
	goto r
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aT
	A = aU
	B = aV
	C = aW
	goto E
K:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	X = 0
	goto e
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	U = a4
	goto G
H:
	V = 0
	m.StepsLeft = b - 1
	a5 = Fn4928(m, q, A, B, C, 10, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto K
	}
	W = a5
	goto I
J:
	X = W
	goto e
s:
	switch c - 2 {
	case 0, 8:
		K = o
		goto b
	default:
	}
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	s = bj & 31
g:
	Z = base.B2i32(s != g)
	if Z == 0 {
		goto L
	}
	E = Z
	F = s
	goto t
f:
	Y = 1
	D = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(D) <= 5)&(int32(base.Ui32(int32(43))>>(uint(D)%32))&Y) == 0 {
		s = c&Y | 20
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[50])))
	s = bk
	goto g
L:
	m.StepsLeft = b
	return c
u:
	bm = m.G1
	if bm == 2 {
		goto M
	}
	i = k
N:
	bt = m.G1
	if bt == 2 {
		goto O
	}
	aa = 0
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	t = i
R:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(aa == ac) != 0 {
		goto S
	}
	ae = t
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = 1
	bP = m.G1
	if bP == ah {
		L = E
		N = F
		O = c
		P = ah
		goto a
	}
	j = ag
	goto v
M:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto N
V:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + af
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = t
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + af
	ag = 0
	goto h
O:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aa = bz
	goto P
Q:
	if 170 < uint32(i) {
		goto W
	}
	ab = i
X:
	t = ab
	goto R
W:
	ab = int32(uint32(i) >> 4)
	goto X
S:
	ad = 0
	m.StepsLeft = b - 1
	bC = Fn4333(m, t, ad)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto V
	}
	ae = bC
	goto T
U:
	ag = ae
	goto h
w:
	ai = j + 12
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bR&32 != 0 {
		goto Y
	}
	aj = ai
Z:
	G = aj
	goto x
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bS
	goto Z
y:
	H = 0
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	al = H
	am = H
ab:
	b1 = m.G1
	if b1 == 2 {
		goto ac
	}
	an = H
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	I = al
	J = am
af:
	cc = m.G1
	ap = 0
	if base.B2i32(cc == ap)|base.B2i32(an == ap) != 0 {
		goto ag
	}
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
aj:
	co = m.G1
	if co == 1 {
		L = G
		N = j
		O = c
		P = 2
		goto a
	}
	goto z
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = bZ
	am = b0
	goto ab
ak:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = J
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	goto aj
ac:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	an = b7
	goto ad
ae:
	b9 = m.G0
	e = b9 - 32
	m.G0 = e
	m.StepsLeft = b - 1
	ao = Fn2806(m, d)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cb = Fn2806(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	I = e
	J = ca
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1016(m, J, 16908764, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return K
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, aj, c int32
	var e, w, O, P, E, F, G, ak, al, am, an, ao, ap, aq, k, ar int32
	var as, Q, x, g, at, R, au, S, H, av, aw, ax, ay, az, aA, aB int32
	var y, z, l, n, aC, aD, aE, T, aF, A, aG, U, h, i, aH, aI int32
	var B, o, aJ, C, aK, V, aL, aM, I, aN, aO, W, aP, aQ, aR, J int32
	var K, D, L, aS, N, aT, aU, p, q, r, s, t, u, v, aV, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3 int32
	_, _ = aL, aP
	j = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	e = l1
	w = l2
	O = j
	P = j
	E = j
	F = j
	G = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	x = O
	g = P
i:
	at = m.G1
	if x != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	y = x
	z = E
	l = F
	n = G
o:
	aC = m.G1
	if n&base.B2i32(aC == 0) != 0 {
		h = y
		i = z
		goto b
	}
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	A = z
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	h = y
	i = A
b:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	B = c
	o = e
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	C = B
v:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	I = C
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
A:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	J = I
	K = o
	D = h
	L = i
c:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 32
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ac
	e = aj
	w = ad
	O = ae
	P = af
	E = ag
	F = ah
	G = ai
	goto e
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 32
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto g
h:
	as = m.G0
	Q = as - 16
	m.G0 = Q
	x = base.B2i32(0 < c)
	g = Q
	goto i
j:
	R = at
	goto k
l:
	au = m.G1
	S = 0
	if base.B2i32(au == S)|base.B2i32(k == S) != 0 {
		goto H
	}
I:
	aw = m.G1
	if aw == 0 {
		goto J
	}
	goto m
H:
	H = 1
	m.StepsLeft = b - 1
	Fn4903(m, c, H, H)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == H {
		p = c
		q = e
		r = x
		s = E
		t = F
		u = G
		v = 0
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	aB = Fn4895(m, aA)
	a = m.M
	b = m.StepsLeft
	y = c
	z = 2
	l = ay
	n = base.B2i32(aB == 0)
	goto o
p:
	m.StepsLeft = b - 1
	aE = Fn1634(m, l)
	a = m.M
	b = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		p = c
		q = e
		r = y
		s = z
		t = l
		u = n
		v = T
		goto a
	}
	A = aE
	goto q
r:
	U = c - 1
	if U != 0 {
		h = U
		i = A
		goto b
	}
	J = c
	K = e
	D = 0
	L = A
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if h != 1 {
		J = c
		K = e
		D = h
		L = i
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	B = base.B2i32(c == 1)
	o = aI
	goto t
u:
	if B != 0 {
		I = B
		goto y
	}
	C = g + 12
	goto v
w:
	V = 1
	m.StepsLeft = b - 1
	aL = Fn2809(m, V, C)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == V {
		p = C
		q = o
		r = h
		s = i
		t = l
		u = n
		v = 2
		goto a
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto A
B:
	W = 1
	m.StepsLeft = b - 1
	aP = Fn5050(m, w, 3185, W, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == W {
		p = I
		q = o
		r = h
		s = i
		t = l
		u = n
		v = 3
		goto a
	}
	goto C
D:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
E:
	N = 1
	m.StepsLeft = b - 1
	Fn4903(m, D, N, N)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == N {
		p = J
		q = K
		r = D
		s = L
		t = l
		u = n
		v = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aD, aE, aF, aG, aH, aI, aJ, K, aK, aL, aM, aN, aO, aP, aQ int32
	var Z, aR, L, aS, aa, aT, N, aU, ab, ac, aV, aW, s, aX, ad, aY int32
	var aZ, a0, a1, a2, t, a3, a4, a5, a6, h, O, ae, P, a7, a8, a9 int32
	var ba, bb, bc, bd, j, be, bf, af, k, bg, ag, Q, bh, bi, bj, bk int32
	var bl, ah, bm, bn, ai, aj, bo, bp, bq, br, bs, bt, bu, R, bv, bw int32
	var bx, u, v, by, ak, bz, bA, e, bB, S, bC, bD, al, bE, bF, bG int32
	var am, an, ao, bH, bI, bJ, bK, bL, bM, ap, bN, bO, bP, aq, bQ, d int32
	var bR, l, bS, ar, bT, bU, bV, bW, T, bX, U, bY, bZ, b0, b1, b2 int32
	var V, b3, b4, b5, c, w, as, b6, b7, b8, b9, ca, cb, cc, n, cd int32
	var o, ce, p, x, y, f, cf, at, W, cg, au, ch, ci, cj, av, X int32
	var g, ck, cl, z, aw, cm, ax, cn, co, cp, ay, cq, A, B, cr, az int32
	var cs, ct, cu, q, r, cv, cw, cx, C, D, E, cy, cz, cA, cB, cC int32
	var cD, Y, cE, cF, cG, cH, cI, F, G, H, I, cJ, cK, cL, cM, cN int32
	var cO, J, cP, cQ, cR, aA, cS, aB, cT, cU, cV, cW, cX, cY, aC, cZ int32
	var c0, c1, c2, c3 int32
	_ = bD
	i = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	K = l0
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	Z = i
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	s = K
n:
	aX = m.G1
	ad = 0
	if base.B2i32(aX == ad)|base.B2i32(Z == ad) != 0 {
		goto o
	}
	aB = s
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto j
r:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aC
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + aC
	m.StepsLeft = b
	return 0
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Z = aQ
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if aS == 3 {
		goto s
	}
	ab = L
t:
	ac = 4
	aV = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ac)))
	s = aW
	goto n
s:
	aa = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	N = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if aU == 3 {
		aa = N
		goto u
	}
	ab = N
	goto t
o:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	h = s
	O = i
	ae = i
	P = i
w:
	a7 = m.G1
	if a7 == 2 {
		goto x
	}
	j = i
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	k = ae
A:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(j == ag) != 0 {
		goto B
	}
	d = O
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	l = P
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	T = h
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cI = m.G1
	if cI == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		goto r
	}
	aB = aA
	goto p
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = a3
	O = a6
	ae = a4
	P = a5
	goto w
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = I
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aA = 0
	goto e
x:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	j = bd
	goto y
z:
	bf = m.G0
	af = bf - 16
	m.G0 = af
	k = af
	goto A
B:
	Q = 0
	bh = m.G1
	if bh == 2 {
		goto M
	}
	ai = Q
	aj = Q
N:
	bo = m.G1
	if bo == 2 {
		goto O
	}
	R = Q
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	u = ai
	v = aj
R:
	by = m.G1
	ak = 0
	if base.B2i32(by == ak)|base.B2i32(R == ak) != 0 {
		goto S
	}
	e = u
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
	S = v
V:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(R == 1) != 0 {
		goto W
	}
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		F = h
		G = O
		H = P
		I = 0
		goto a
	}
	d = aq
	goto C
M:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bm
	aj = bn
	goto N
g:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ao
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	aq = 0
	goto f
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	R = bu
	goto P
Q:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	u = bx
	v = bw
	goto R
S:
	m.StepsLeft = b - 1
	bz = Fn1440(m, u, v, 8, 48)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		am = u
		an = v
		ao = 0
		goto g
	}
	e = bz
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	S = e + 12
	goto V
W:
	m.StepsLeft = b - 1
	bD = Fn3934(m, S, 17111232, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	bE = m.G1
	if bE == al {
		am = e
		an = S
		ao = al
		goto g
	}
	goto X
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG | 32768
	aq = e
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	l = k + 12
	goto E
F:
	m.StepsLeft = b - 1
	Fn5101(m, h, l)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bT = m.G1
	if bT == ar {
		F = h
		G = d
		H = l
		I = ar
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	bV = Fn1672(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		F = h
		G = d
		H = l
		I = 2
		goto a
	}
	T = bV
	goto I
J:
	U = 0
	bY = m.G1
	if bY == 2 {
		goto Z
	}
	c = d
	w = U
	as = U
aa:
	b6 = m.G1
	if b6 == 2 {
		goto ab
	}
	n = U
ac:
	cd = m.G1
	if cd != 0 {
		goto ad
	}
	o = base.B2i32(c == 0)
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	y = w
	f = o
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	W = y
ai:
	cg = m.G1
	au = 0
	if base.B2i32(cg == au)|base.B2i32(n == au) != 0 {
		goto aj
	}
ak:
	ci = m.G1
	if ci == 0 {
		goto al
	}
	av = f
am:
	X = W
	g = av
h:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto an
	}
	z = base.B2i32(uint32(g) < 33554432)
ao:
	if z != 0 {
		goto ap
	}
	aw = 1
aq:
	if aw != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	A = z
	B = g
au:
	cr = m.G1
	if A != 0 {
		goto av
	}
	az = 1
aw:
	if az != 0 {
		goto ax
	}
ay:
	cu = m.G1
	if cu == 0 {
		goto b
	}
	q = A
	r = B
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 3) != 0 {
		goto az
	}
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		F = T
		G = d
		H = l
		I = 3
		goto a
	}
	goto K
Z:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = b3
	w = b5
	as = b4
	goto aa
d:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = E
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = C
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	goto b
ab:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	n = cc
	goto ac
ad:
	o = as
	goto ae
af:
	if o != 0 {
		q = w
		r = o
		goto c
	}
	if c&3 != 0 {
		q = w
		r = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	x = p & 31
	if x == 27 {
		q = x
		r = p
		goto c
	}
	if p&2048 != 0 {
		q = x
		r = p
		goto c
	}
	y = base.B2i32(x != 5)
	f = p
	goto ag
ah:
	if y != 0 {
		X = y
		g = f
		goto h
	}
	at = base.B2i32(f&49152 == 0)
	if f&49152 == 0 {
		X = at
		g = f
		goto h
	}
	W = at
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		C = W
		D = f
		E = 0
		goto d
	}
	goto ak
al:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	av = cj
	goto am
an:
	z = X
	goto ao
ap:
	aw = ck
	goto aq
ar:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(n == 1) != 0 {
		goto aC
	}
aD:
	co = m.G1
	if co == 0 {
		goto b
	}
	goto as
aC:
	m.StepsLeft = b - 1
	Fn1626(m, c, 1016, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cn = m.G1
	if cn == ax {
		C = z
		D = g
		E = ax
		goto d
	}
	goto aD
at:
	if g&32768 != 0 {
		ay = c + 12
		m.StepsLeft = b - 1
		Fn3941(m, ay)
		a = m.M
		b = m.StepsLeft
		cq = *(*int32)(unsafe.Add(a, uint32(c)))
		A = base.B2i32(cq&-33521664 != 32768)
		B = ay
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g & 16809983
	goto b
av:
	az = cr
	goto aw
ax:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 2) != 0 {
		goto aE
	}
aF:
	goto ay
aE:
	m.StepsLeft = b - 1
	Fn3969(m, B)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		C = A
		D = B
		E = 2
		goto d
	}
	goto aF
az:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		C = q
		D = r
		E = 3
		goto d
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = k + 16
	aA = T
	goto e
q:
	m.StepsLeft = b
	return aB
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bc, bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, ad, h, B int32
	var ax, ae, ay, bn, bo, bp, bq, br, bs, bt, i, bu, bv, k, bw, C int32
	var c, af, bx, az, D, by, bz, bA, bB, bC, ag, bD, bE, bF, l, aA int32
	var aB, bG, bH, bI, bJ, bK, bL, bM, n, bN, bO, aC, aD, e, aE, o int32
	var bP, bQ, bR, aF, bS, bT, ah, bU, E, bV, p, bW, bX, aG, bY, F int32
	var bZ, aH, b0, G, b1, b2, b3, ai, b4, aj, b5, b6, b7, H, I, J int32
	var b8, b9, ca, cb, cc, cd, ak, ce, cf, cg, aI, ch, d, ci, aJ, aK int32
	var cj, aL, K, ck, aM, al, L, cl, N, cm, O, cn, co, cp, cq, cr int32
	var am, cs, ct, cu, q, aN, aO, cv, cw, cx, cy, cz, cA, cB, r, cC int32
	var cD, aP, aQ, f, aR, s, cE, cF, cG, aS, cH, cI, an, cJ, P, cK int32
	var t, cL, cM, aT, cN, Q, cO, aU, cP, R, cQ, cR, cS, ao, cT, ap int32
	var cU, cV, cW, S, T, U, cX, cY, cZ, c0, c1, c2, aq, c3, c4, c5 int32
	var aV, aW, c6, aX, c7, c8, aY, u, c9, ar, V, as, at, au, W, aZ int32
	var X, Y, da, Z, db, a0, dc, dd, de, df, dg, a1, dh, di, aa, a2 int32
	var dj, dk, dl, dm, dn, do, dp, a3, dq, dr, ab, ac, ds, a4, dt, du int32
	var a5, dv, dw, dx, dy, dz, dA, dB, a6, dC, dD, dE, a7, dF, v, dG int32
	var a8, av, dH, dI, dJ, a9, dK, ba, bb, dL, dM, dN, aw, dO, dP, dQ int32
	var w, x, y, z, dR, dS, dT, dU, dV, dW, j, dX, dY, dZ int32
	A = 0
	bc = m.G1
	if bc == 2 {
		goto j
	}
	ad = l0
	h = l1
	B = l2
	ax = A
	ae = A
	ay = A
k:
	bn = m.G1
	if bn == 2 {
		goto l
	}
	i = A
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	C = ad
	c = ax
	af = ay
o:
	bx = m.G1
	az = 0
	if base.B2i32(bx == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	d = ae
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	K = C
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	al = K
	L = h
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	N = al
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	aX = N
y:
	c7 = m.G1
	if c7 == 0 {
		goto z
	}
	aY = aX
A:
	u = aY
B:
	c9 = m.G1
	if c9 == 0 {
		goto C
	}
	Z = L
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	v = Z
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	av = u
H:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	a9 = av
J:
	dK = m.G1
	if dK == 0 {
		goto K
	}
	ba = a9
	bb = v
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	aw = ba
N:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = bh
	h = bm
	B = bi
	ax = bj
	ae = bk
	ay = bl
	goto k
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = z
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto m
n:
	bv = m.G0
	k = bv - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	C = k + 12
	c = k
	af = bw
	goto o
p:
	D = 0
	by = m.G1
	if by == 2 {
		goto R
	}
	l = C
	aA = D
	aB = D
S:
	bG = m.G1
	if bG == 2 {
		goto T
	}
	n = D
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	e = aA
	aE = D
	o = aB
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
Y:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(n == aF) != 0 {
		goto Z
	}
	ah = e
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
ac:
	E = ah
ad:
	bV = m.G1
	if bV != 0 {
		goto ae
	}
	p = o + 12
af:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 1) != 0 {
		goto ag
	}
	F = E
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	G = F
aj:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
al:
	b3 = m.G1
	if b3 == 0 {
		goto am
	}
	ai = G
an:
	b4 = m.G1
	if b4 == 0 {
		goto ao
	}
	aj = ai
ap:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 3) != 0 {
		goto aq
	}
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ch = m.G1
	if ch == 1 {
		w = C
		x = h
		y = ae
		z = 0
		goto a
	}
	d = aI
	goto q
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	l = bD
	aA = bE
	aB = bF
	goto S
b:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = J
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = o
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	aI = 0
	goto e
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto U
V:
	bO = m.G0
	aC = bO - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	e = aD
	aE = base.B2i32(aD == 0)
	o = aC
	goto W
X:
	if aE != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ&31 == 5 {
		E = e
		goto ad
	}
f:
	goto Y
Z:
	m.StepsLeft = b - 1
	bS = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		H = l
		I = e
		J = 0
		goto b
	}
	ah = bS
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	goto ac
ae:
	p = l
	goto af
ag:
	m.StepsLeft = b - 1
	bX = Fn4059(m, E, p)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bY = m.G1
	if bY == aG {
		H = p
		I = E
		J = aG
		goto b
	}
	F = bX
	goto ah
ai:
	if F != 0 {
		ai = F
		goto an
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if b0 != 0 {
		aj = aH
		goto ap
	}
	G = aH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		H = p
		I = G
		J = 2
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.G0 = o + 16
	aI = ai
	goto e
aq:
	m.StepsLeft = b - 1
	Fn1016(m, aj, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		H = p
		I = aj
		J = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = 61
	m.StepsLeft = b - 1
	aK = Fn6040(m, d, aJ)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cj == aJ {
		goto at
	}
	aL = 0
au:
	K = aL
	goto s
at:
	aL = aK
	goto au
t:
	if K != 0 {
		ba = K
		bb = h
		goto L
	}
	aM = 2
	al = aM
	L = base.B2i32(h == aM)
	goto u
v:
	if L != 0 {
		u = al
		goto B
	}
	N = c + 8
	goto w
x:
	O = 0
	cn = m.G1
	if cn == 2 {
		goto av
	}
	q = N
	aN = O
	aO = O
aw:
	cv = m.G1
	if cv == 2 {
		goto ax
	}
	r = O
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	f = aN
	aR = O
	s = aO
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
aC:
	cG = m.G1
	aS = 0
	if base.B2i32(cG == aS)|base.B2i32(r == aS) != 0 {
		goto aD
	}
	an = f
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
aG:
	P = an
aH:
	cK = m.G1
	if cK != 0 {
		goto aI
	}
	t = s + 12
aJ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(r == 1) != 0 {
		goto aK
	}
	Q = P
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
	R = Q
aN:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(r == 2) != 0 {
		goto aO
	}
aP:
	cS = m.G1
	if cS == 0 {
		goto aQ
	}
	ao = R
aR:
	cT = m.G1
	if cT == 0 {
		goto aS
	}
	ap = ao
aT:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(r == 3) != 0 {
		goto aU
	}
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	c6 = m.G1
	if c6 == aW {
		w = N
		x = L
		y = d
		z = aW
		goto a
	}
	aX = aV
	goto y
av:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+8))
	q = cs
	aN = ct
	aO = cu
	goto aw
c:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = U
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = S
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = s
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	aV = 0
	goto g
ax:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	r = cB
	goto ay
az:
	cD = m.G0
	aP = cD - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	f = aQ
	aR = base.B2i32(aQ == 0)
	s = aP
	goto aA
aB:
	if aR != 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if cF&31 == 5 {
		P = f
		goto aH
	}
h:
	goto aC
aD:
	m.StepsLeft = b - 1
	cH = Fn2845(m, f, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		S = q
		T = f
		U = 0
		goto c
	}
	an = cH
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	goto aG
aI:
	t = q
	goto aJ
aK:
	m.StepsLeft = b - 1
	cM = Fn4059(m, P, t)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cN = m.G1
	if cN == aT {
		S = t
		T = P
		U = aT
		goto c
	}
	Q = cM
	goto aL
aM:
	if Q != 0 {
		ao = Q
		goto aR
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cP != 0 {
		ap = aU
		goto aT
	}
	R = aU
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, R, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		S = t
		T = R
		U = 2
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.G0 = s + 16
	aV = ao
	goto g
aU:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		S = t
		T = ap
		U = 3
		goto c
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = c8
	goto A
C:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V == 0 {
		X = ar
		Y = V
		goto d
	}
	if ar != V {
		X = ar
		Y = V
		goto d
	}
	as = d + 1
	at = 16875513
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if W == 0 {
		X = au
		Y = W
		goto d
	}
	aZ = 1
	if au == W {
		as = as + aZ
		at = at + aZ
		goto aX
	}
	X = au
	Y = W
d:
	if Y-X == 0 {
		goto aY
	}
aZ:
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = da
	goto D
aY:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = u
	goto aZ
E:
	a0 = 0
	dc = m.G1
	if dc == 2 {
		goto a0
	}
	aa = u
	a2 = a0
a1:
	dj = m.G1
	if dj == 2 {
		goto a2
	}
	a3 = a0
a3:
	dq = m.G1
	if dq == 0 {
		goto a4
	}
	ac = a2
a5:
	ds = m.G1
	a4 = 0
	if base.B2i32(ds == a4)|base.B2i32(a3 == a4) != 0 {
		goto a6
	}
	a5 = aa
a7:
	dv = m.G1
	if dv == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dF = m.G1
	if dF == 1 {
		w = u
		x = Z
		y = d
		z = 2
		goto a
	}
	v = a7
	goto F
a0:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a1)))
	di = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aa = dh
	a2 = di
	goto a1
a9:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ac
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	a7 = 0
	goto i
a2:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a3 = dp
	goto a3
a4:
	dr = m.G0
	ab = dr - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	ac = ab
	goto a5
a6:
	m.StepsLeft = b - 1
	dt = Fn171(m, 2, ac)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a9
	}
	a5 = dt
	goto a7
a8:
	m.G0 = ac + 16
	a7 = a5
	goto i
G:
	a8 = v + 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	av = a8
	goto H
I:
	m.StepsLeft = b - 1
	dI = Fn183(m, af, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		w = av
		x = v
		y = d
		z = 3
		goto a
	}
	a9 = dI
	goto J
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
M:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = dN
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, aw, 16923286, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		w = aw
		x = bb
		y = d
		z = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3166(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, V, W, X, Y, Z, j, aa, ab, ac, ad, d, E, F, G, ae int32
	var af, ag, ah, ai, aj, ak, g, al, am, H, I, h, b, k, an, e int32
	var ao, J, ap, aq, l, ar, n, K, L, N, as, at, o, f, au, av int32
	var O, aw, p, ax, q, P, Q, R, S, T, U, ay, z, r, s, az int32
	var aA, t, aB, aC, aD, A, B, C, aE, aF, D, aG, aH, aI, u, v int32
	var w, x, aJ, aK, aL, aM, aN, aO, y, aP, aQ, aR int32
	i = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	d = l0
	E = i
	F = i
	G = i
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	g = i
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	h = E
	b = F
	k = G
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	e = k
k:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(g == J) != 0 {
		goto l
	}
	l = h
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	L = l
	N = e
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	o = L
	f = N
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	p = o
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	Q = d
	R = p
u:
	S = Q
	T = R
	U = f
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	z = S
	r = T
	s = U
b:
	az = m.G1
	if az == 0 {
		goto x
	}
	t = z
y:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	A = t
	B = r
	C = s
c:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	D = A
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = aa
	E = ad
	F = ab
	G = ac
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	m.StepsLeft = c
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = ak
	goto g
h:
	am = m.G0
	H = am - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = I
	b = H
	k = base.B2i32(I == 10)
	goto i
j:
	if k != 0 {
		L = h
		N = k
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2010
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2011
	e = b + 8
	goto k
l:
	m.StepsLeft = c - 1
	ap = Fn3155(m, h, e)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		u = d
		v = h
		w = e
		x = 0
		goto a
	}
	l = ap
	goto m
n:
	if l != 0 {
		z = d
		r = l
		s = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == 10 {
		z = d
		r = n
		s = e
		goto b
	}
	K = d + 8
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	S = K
	T = n
	U = e
	goto v
p:
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2010
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2011
	o = at
	f = b + 8
	goto q
r:
	m.StepsLeft = c - 1
	av = Fn3155(m, o, f)
	a = m.M
	c = m.StepsLeft
	O = 1
	aw = m.G1
	if aw == O {
		u = d
		v = o
		w = f
		x = O
		goto a
	}
	p = av
	goto s
t:
	if p != 0 {
		A = d
		B = p
		C = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 10 {
		A = d
		B = q
		C = f
		goto c
	}
	P = d + 4
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	Q = P
	R = q
	goto u
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return 2
x:
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	t = aA
	goto y
z:
	m.StepsLeft = c - 1
	Fn1016(m, t, 16790686, 0)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = t
		v = r
		w = s
		x = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aF = *(*int32)(unsafe.Add(a, _consts[52]))
	D = aF
	goto D
E:
	m.StepsLeft = c - 1
	Fn1016(m, D, 16790686, 0)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		u = D
		v = B
		w = C
		x = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, g, d, i, j, s, L, t, u, v, w, x, am, h, an int32
	var ao, ap, aq, ar, as, at, k, au, N, av, aw, y, ax, z, l, n int32
	var o, p, O, P, ay, Q, az, aA, aB, A, B, aC, R, aD, aE, aF int32
	var S, T, C, q, aG, U, V, aH, aI, r, aJ, aK, aL, D, aM, aN int32
	var E, F, G, H, I, J, K, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	f = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	g = l0
	d = l1
	i = l2
	j = l3
	s = f
	L = f
	t = f
	u = f
	v = f
	w = f
	x = f
e:
	am = m.G1
	if am != 0 {
		goto f
	}
	h = d + 56
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	k = f
i:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(k == N) != 0 {
		goto j
	}
	y = s
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	z = t
	l = u
	n = v
	o = w
	p = x
m:
	O = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto p
	}
	q = P
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aI = m.G1
	if aI == 0 {
		P = q
		goto o
	}
	r = q
c:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	D = r
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 44
	aa = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ab
	d = al
	i = ac
	j = ad
	s = ae
	L = af
	t = ag
	u = ah
	v = ai
	w = aj
	x = ak
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 44
	m.StepsLeft = b
	return
f:
	h = L
	goto g
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto i
j:
	m.StepsLeft = b - 1
	av = Fn3125(m, g, d, h, i, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		E = s
		F = t
		G = u
		H = v
		I = w
		J = x
		K = 0
		goto b
	}
	y = av
	goto k
l:
	if y != 0 {
		goto a
	}
	z = d + 24
	l = d - -64
	n = d + 68
	o = d + 60
	p = d + 29
	goto m
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < Q {
		goto w
	}
x:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 0 {
		r = C
		goto c
	}
	q = C
	goto q
w:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	A = aA
	B = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.I32_rem_s(A, az)
	R = aB + aC<<4
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD == 7 {
		goto z
	}
A:
	S = 1
	T = B - S
	if T != 0 {
		A = A + S
		B = T
		goto y
	}
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		r = B
		goto c
	}
	goto A
r:
	U = 0
	m.StepsLeft = b - 1
	Fn3141(m, g, d, 4, U, U)
	a = m.M
	b = m.StepsLeft
	V = 1
	aH = m.G1
	if aH == V {
		E = q
		F = z
		G = l
		H = n
		I = o
		J = p
		K = V
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	aK = Fn3125(m, g, d, h, i, j)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		E = r
		F = z
		G = l
		H = n
		I = o
		J = p
		K = 2
		goto b
	}
	D = aK
	goto u
v:
	aN = base.B2i32(D == 0)
	if D == 0 {
		O = aN
		goto n
	}
	goto a
	goto a
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ, v, aE, e int32
	var O, aF, aG, bR, bS, bT, bU, bV, bW, bX, k, bY, bZ, w, b0, aH int32
	var aI, aJ, g, d, P, Q, b1, aK, R, b2, b3, b4, b5, b6, S, b7 int32
	var b8, b9, c, aL, aM, ca, cb, cc, cd, ce, cf, cg, x, ch, ci, aN int32
	var y, n, cj, z, ck, T, cl, aO, cm, U, V, cn, aP, co, cp, A int32
	var cq, B, cr, cs, aQ, ct, aR, C, W, cu, X, aS, cv, cw, Y, cx int32
	var cy, cz, Z, aa, ab, cA, cB, cC, cD, cE, cF, ac, cG, cH, cI, aT int32
	var cJ, D, cK, cL, aU, cM, f, cN, cO, aV, cP, aW, ad, cQ, cR, cS int32
	var cT, cU, ae, cV, cW, cX, h, af, ag, cY, cZ, c0, c1, c2, c3, c4 int32
	var ah, c5, aX, c6, c7, i, c8, ai, c9, aj, aY, aZ, a0, a1, a2, a3 int32
	var a4, E, a5, da, db, a6, dc, a7, dd, de, a8, a9, ba, bb, df, dg int32
	var dh, di, dj, dk, ak, dl, dm, dn, bc, do, o, dp, F, dq, bd, al int32
	var be, G, am, bf, bg, an, bh, bi, ao, bj, bk, ap, bl, bm, dr, H int32
	var ds, dt, aq, ar, du, bn, dv, p, I, dw, bo, dx, as, dy, dz, dA int32
	var dB, dC, bp, dD, dE, bq, at, dF, dG, dH, dI, dJ, dK, dL, br, dM int32
	var dN, au, dO, bs, dP, dQ, J, dR, bt, dS, dT, av, aw, dU, dV, dW int32
	var dX, dY, dZ, bu, d0, d1, d2, bv, d3, ax, d4, K, d5, ay, d6, d7 int32
	var d8, d9, ea, eb, az, ec, ed, ee, L, aA, aB, ef, eg, eh, ei, ej int32
	var ek, el, aC, em, bw, bx, en, eo, N, ep, eq, by, er, bz, es, bA int32
	var bB, et, eu, ev, ew, ex, ey, aD, ez, eA, eB, bC, eC, bD, bE, eD int32
	var q, r, s, t, eE, eF, eG, eH, eI, eJ, l, eK, eL, eM int32
	var bF int64
	u = 0
	bG = m.G1
	if bG == 2 {
		goto n
	}
	v = l0
	aE = l1
	e = l2
	O = u
	aF = u
	aG = u
o:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	k = u
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	g = v
	d = aE
	P = aF
	Q = aG
s:
	b1 = m.G1
	aK = 0
	if base.B2i32(b1 == aK)|base.B2i32(k == aK) != 0 {
		goto t
	}
	D = O
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	f = D
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
y:
	cO = m.G1
	if g != 0 {
		goto z
	}
	aV = 1
A:
	if aV != 0 {
		goto B
	}
	F = g
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	aq = F
	ar = e
d:
	du = m.G1
	if du == 0 {
		goto E
	}
	p = aq
	I = ar
F:
	dw = m.G1
	if p != 0 {
		goto G
	}
	bo = 1
H:
	if bo != 0 {
		goto I
	}
	K = p
J:
	d5 = m.G1
	if d5 != 0 {
		goto K
	}
	ay = d + 16
L:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	bD = K
N:
	bE = bD
O:
	eD = m.G1
	if eD == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = bL
	aE = bQ
	e = bM
	O = bN
	aF = bO
	aG = bP
	goto o
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = t
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 24
	m.StepsLeft = b
	return 0
p:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	k = bX
	goto q
r:
	bZ = m.G0
	w = bZ - 32
	m.G0 = w
	b0 = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = v
	aI = aH + 176
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aJ
	g = aJ
	d = w
	P = aH
	Q = aI
	goto s
t:
	R = 0
	b2 = m.G1
	if b2 == 2 {
		goto Q
	}
	c = e
	aL = R
	aM = R
R:
	ca = m.G1
	if ca == 2 {
		goto S
	}
	x = R
T:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	y = aL
	n = aM
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	z = y
X:
	ck = m.G1
	if ck == 0 {
		goto Y
	}
	V = z
Z:
	cn = m.G1
	aP = 0
	if base.B2i32(cn == aP)|base.B2i32(x == aP) != 0 {
		goto aa
	}
	A = V
ab:
	cq = m.G1
	if base.B2i32(cq == 0)&base.B2i32(A == 2) != 0 {
		X = c
		aS = A
		goto ac
	}
	B = A
ad:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(x == 1) != 0 {
		goto ae
	}
	aR = c
af:
	C = aR
	W = B
e:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	X = C
	aS = W
ac:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	Y = X
ai:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(x == 2) != 0 {
		goto aj
	}
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		q = g
		r = e
		s = O
		t = 0
		goto a
	}
	D = aT
	goto u
Q:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = b7
	aL = b9
	aM = b8
	goto R
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aT = 0
	goto f
S:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	x = cg
	goto T
U:
	ci = m.G0
	aN = ci - 16
	m.G0 = aN
	y = base.B2i32(c&255 == 14)
	n = aN
	goto V
W:
	if y != 0 {
		C = c
		W = y
		goto e
	}
	z = base.B2i32(c == 0)
	goto X
Y:
	if z != 0 {
		U = z
		goto c
	}
	T = c & 3
	if T != 0 {
		U = T
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 == 20 {
		C = c
		W = T
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = base.B2i32(aO&31 != 5)
	if aO&31 != 5 {
		U = cm
		goto c
	}
	B = c
	goto ad
c:
	V = U
	goto Z
aa:
	m.StepsLeft = b - 1
	co = Fn2847(m, c, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		Z = c
		aa = V
		ab = 0
		goto b
	}
	A = co
	goto ab
ae:
	m.StepsLeft = b - 1
	cs = Fn4345(m, B)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ct = m.G1
	if ct == aQ {
		Z = c
		aa = B
		ab = aQ
		goto b
	}
	aR = cs
	goto af
ag:
	m.G0 = n + 16
	aT = C
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16831385, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Z = Y
		aa = aS
		ab = 2
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	cL = Fn4335(m, D)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cM = m.G1
	if cM == aU {
		q = g
		r = e
		s = D
		t = aU
		goto a
	}
	f = cL
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	goto y
z:
	aV = cO
	goto A
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 2) != 0 {
		goto am
	}
	o = g
an:
	dp = m.G1
	if dp == 0 {
		goto ao
	}
	F = o
	goto C
am:
	aW = 2
	ad = 0
	cQ = m.G1
	if cQ == aW {
		goto ap
	}
	h = aW
	af = ad
	ag = ad
aq:
	cY = m.G1
	if cY == 2 {
		goto ar
	}
	ah = ad
as:
	c5 = m.G1
	aX = 0
	if base.B2i32(c5 == aX)|base.B2i32(ah == aX) != 0 {
		goto at
	}
	i = ag
au:
	c8 = m.G1
	if c8 == 0 {
		goto av
	}
	ai = af
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	E = h
	a5 = ai
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ah == 1) != 0 {
		goto az
	}
	a7 = E
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
g:
	de = m.G1
	if de == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	do = m.G1
	if do == 1 {
		q = g
		r = e
		s = f
		t = 2
		goto a
	}
	o = bc
	goto an
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	h = cV
	af = cW
	ag = cX
	goto aq
i:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bb
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ba
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	bc = 0
	goto h
ar:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ah = c4
	goto as
at:
	m.StepsLeft = b - 1
	c6 = Fn1509(m, 16)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		a8 = h
		a9 = af
		ba = ag
		bb = 0
		goto i
	}
	i = c6
	goto au
av:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(i))) = bF
	ai = base.B2i32(h <= 0)
	goto aw
ax:
	if ai != 0 {
		goto g
	}
	aj = 2
	aY = int32(uint32(h) >> 3)
	aZ = aY | int32(uint32(int32(uint32(h)>>(uint(aj)%32))|h|aY)>>(uint(aj)%32))
	a0 = 4
	a1 = aZ | int32(uint32(aZ)>>(uint(a0)%32))
	a2 = a1 | int32(uint32(a1)>>8)
	a3 = int32(uint32(a2) >> 16)
	a4 = (a2|a3)<<(uint(aj)%32) + a0
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	E = a4
	a5 = a3
	goto ay
az:
	m.StepsLeft = b - 1
	db = Fn1441(m, E, 8)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dc = m.G1
	if dc == a6 {
		a8 = E
		a9 = a5
		ba = i
		bb = a6
		goto i
	}
	a7 = db
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a7
	goto g
aC:
	bc = i
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aq = o
	ar = e
	goto d
D:
	bd = d + 12
	al = 0
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if be <= al {
		H = al
		goto j
	}
	if 170 < uint32(f) {
		goto aD
	}
	G = f
aE:
	am = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bf = 1
	bg = be - bf
	an = G & bg
	bh = *(*int32)(unsafe.Add(a, uint32(am+an<<3)))
	if G != int32(uint32(bh)>>(uint(bf)%32)) {
		goto aF
	}
	bm = an
aG:
	dr = *(*int32)(unsafe.Add(a, uint32(am+bm<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dr
	H = 1
j:
	ds = base.B2i32(H == 0)
	if H == 0 {
		aq = ds
		ar = bd
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = dt
	goto O
aD:
	G = int32(uint32(f) >> 4)
	goto aE
aF:
	bi = an
	ao = 1
	bj = bh
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj&1 == 0 {
		H = al
		goto j
	}
	bk = 1
	ap = (bi + ao) & bg
	bl = *(*int32)(unsafe.Add(a, uint32(am+ap<<3)))
	if G != int32(uint32(bl)>>(uint(bk)%32)) {
		bi = ap
		ao = ao + bk
		bj = bl
		goto aH
	}
	bm = ap
	goto aG
E:
	bn = P + 180
	dv = *(*int32)(unsafe.Add(a, uint32(bn)))
	p = dv
	I = bn
	goto F
G:
	bo = dw
	goto H
I:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
	ax = p
aJ:
	d4 = m.G1
	if d4 == 0 {
		goto aK
	}
aL:
	K = ax
	goto J
aI:
	as = 0
	dy = m.G1
	if dy == 2 {
		goto aM
	}
	bq = as
	at = as
aN:
	dF = m.G1
	if dF == 2 {
		goto aO
	}
	br = as
aP:
	dM = m.G1
	if dM == 0 {
		goto aQ
	}
	au = bq
aR:
	dO = m.G1
	bs = 0
	if base.B2i32(dO == bs)|base.B2i32(br == bs) != 0 {
		goto aS
	}
	J = at
aT:
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d3 = m.G1
	if d3 == 1 {
		q = p
		r = I
		s = f
		t = 3
		goto a
	}
	ax = bv
	goto aJ
aM:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bp)))
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = dD
	at = dE
	goto aN
aV:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = at
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	bv = 0
	goto k
aO:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	br = dL
	goto aP
aQ:
	dN = *(*int32)(unsafe.Add(a, _consts[53]))
	au = dN
	goto aR
aS:
	m.StepsLeft = b - 1
	dP = Fn1447(m, au, 20, 17208608)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aV
	}
	J = dP
	goto aT
aU:
	bt = J + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(J+12))))
	if dS&2 == 0 {
		goto aW
	}
	av = bt
aX:
	aw = av + 12
	*(*int32)(unsafe.Add(a, uint32(av+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = aw
	bv = J
	goto k
aW:
	dT = *(*int32)(unsafe.Add(a, uint32(bt)))
	av = dT
	goto aX
aK:
	*(*int32)(unsafe.Add(a, uint32(I))) = ax
	goto aL
K:
	ay = I
	goto L
M:
	d7 = m.G1
	if d7 == 2 {
		goto aY
	}
	L = K
	aA = 2039
	aB = ay
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	aC = 0
a1:
	em = m.G1
	bw = 0
	if base.B2i32(em == bw)|base.B2i32(aC == bw) != 0 {
		goto a2
	}
	N = L
a3:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aC == 1) != 0 {
		goto a4
	}
	bz = N
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eC = m.G1
	if eC == 1 {
		q = K
		r = ay
		s = f
		t = 4
		goto a
	}
	bD = bC
	goto N
aY:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(az)))
	ed = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(az)+8))
	L = ec
	aA = ed
	aB = ee
	goto aZ
m:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bC = 0
	goto l
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aC = el
	goto a1
a2:
	bx = 1
	m.StepsLeft = b - 1
	en = Fn4387(m, L, bx)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bx {
		bA = L
		bB = 0
		goto m
	}
	N = en
	goto a3
a4:
	m.StepsLeft = b - 1
	eq = Fn1161(m, aA, aB, 2542, N)
	a = m.M
	b = m.StepsLeft
	by = 1
	er = m.G1
	if er == by {
		bA = N
		bB = by
		goto m
	}
	bz = eq
	goto a5
a6:
	bC = bz
	goto l
P:
	m.G0 = d + 32
	m.StepsLeft = b
	return bE
}
func Fn3276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ao, ap, aq, ar, as, e, at, au, av, aw, ax, ay, c, A, B int32
	var y, j, C, az, aA, aB, aC, aD, aE, aF, i, aG, aH, aI, D, aJ int32
	var aK, E, aL, k, l, n, aM, F, aN, aO, aP, aQ, aR, aS, aT, o int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, G, a2, a3, H, a4, I, a5, a6 int32
	var a7, a8, a9, J, ba, bb, bc, bd, be, K, bf, f, L, bg, p, bh int32
	var bi, bj, N, bk, O, q, bl, bm, P, bn, Q, bo, r, s, bp, bq int32
	var br, bs, bt, bu, bv, bw, t, bx, by, bz, bA, bB, bC, bD, bE, R int32
	var bF, bG, S, bH, T, bI, bJ, bK, bL, bM, U, bN, bO, bP, bQ, bR int32
	var V, bS, g, bT, bU, W, bV, bW, bX, X, Y, bY, bZ, b0, Z, aa int32
	var ab, ac, ad, ae, af, b1, ag, ah, ai, aj, ak, al, am, an, z, u int32
	var v, w, x, b2, b3, b4, b5, b6, b7, h, b8, b9, ca int32
	d = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	c = l0
	A = d
	B = d
	y = d
	j = d
	C = d
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	i = d
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	k = A
	l = B
	n = C
i:
	aM = m.G1
	F = 0
	if base.B2i32(aM == F)|base.B2i32(i == F) != 0 {
		goto j
	}
	f = k
k:
	L = 1
	bg = m.G1
	if bg != 0 {
		goto l
	}
	p = base.B2i32(f&L == 0)
m:
	bh = m.G1
	if p|bh == 0 {
		q = f >> (uint(L) % 32)
		goto n
	}
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	O = j
p:
	q = O
n:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	r = f
	s = p
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	g = r
t:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto u
	}
	W = base.B2i32(g&1 == 0)
v:
	if bT|W != 0 {
		goto w
	}
	Y = g >> 1
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = at
	A = ay
	B = au
	y = av
	j = aw
	C = ax
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = b
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	i = aF
	goto g
h:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aH&4064 != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = aI
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aK = *(*int32)(unsafe.Add(a, _consts[54]))
	E = c + 8
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aL
	l = E
	n = aK + base.B2i32(aJ&-3 != 0)
	goto i
z:
	D = c + 8
	goto A
j:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	o = k
C:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto D
	}
	G = 0
E:
	if base.B2i32(aU == 0)|base.B2i32(G == 0) != 0 {
		goto F
	}
	H = o
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bf = m.G1
	if bf == 1 {
		u = k
		v = y
		w = j
		x = 0
		goto a
	}
	f = K
	goto k
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto C
I:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + J
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = o
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + J
	K = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn1616(m, o, 1005)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto I
	}
	H = a2
	goto G
H:
	I = 1
	K = H<<(uint(I)%32) | I
	goto b
l:
	p = y
	goto m
o:
	m.StepsLeft = b - 1
	bj = Fn2657(m, f)
	a = m.M
	b = m.StepsLeft
	N = 1
	bk = m.G1
	if bk == N {
		u = f
		v = p
		w = j
		x = N
		goto a
	}
	O = bj
	goto p
q:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	P = bm & 4064
	if P != 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = bn
K:
	bo = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	r = bo
	s = P
	goto r
J:
	Q = l
	goto K
s:
	bq = m.G1
	if bq == 2 {
		goto L
	}
	t = r
M:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto N
	}
	R = 0
O:
	if base.B2i32(bx == 0)|base.B2i32(R == 0) != 0 {
		goto P
	}
	S = t
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bS = m.G1
	if bS == 1 {
		u = r
		v = s
		w = q
		x = 2
		goto a
	}
	g = V
	goto t
L:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	t = bw
	goto M
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + U
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = t
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + U
	V = 0
	goto c
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	R = bE
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn1616(m, t, 1005)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	S = bF
	goto Q
R:
	T = 1
	V = S<<(uint(T)%32) | T
	goto c
u:
	W = s
	goto v
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	X = g
U:
	Y = X
	goto x
T:
	m.StepsLeft = b - 1
	bW = Fn2657(m, g)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		u = g
		v = s
		w = q
		x = 3
		goto a
	}
	X = bW
	goto U
y:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bZ&4064 == 0 {
		goto V
	}
	Z = l
W:
	aa = n + q
	ab = int32(uint32(aa*-862048943)>>15) | aa*1520566272 ^ n
	ac = int32(uint32(ab*461845907)>>21) | ab*967612416
	ad = ac + Y
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ ac
	af = int32(uint32(ae*461845907)>>21) | ae*967612416
	b1 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if b1&-3 != 0 {
		goto X
	}
	ag = 0
Y:
	ah = af + ag
	ai = int32(uint32(ah*-862048943)>>15) | ah*1520566272 ^ af
	aj = int32(uint32(ai*461845907)>>21) | ai*967612416
	ak = 16
	al = (int32(uint32(aj)>>(uint(ak)%32)) ^ aj) * -2048144789
	am = (int32(uint32(al)>>13) ^ al) * -1028477387
	an = int32(uint32(am)>>(uint(ak)%32)) ^ am
	z = 1
	m.StepsLeft = b
	return (int32(uint32(an)>>(uint(z)%32))&1073741824|an&1073741823)<<(uint(z)%32) | z
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = b0
	goto W
X:
	ag = 16777216
	goto Y
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, e, c int32
	var j, h, G, B, H, ai, aj, ak, al, am, an, ao, k, ap, aq, I int32
	var q, f, ar, i, r, as, J, K, at, au, l, av, aw, ax, L, ay int32
	var s, az, aA, N, O, t, C, aB, aC, aD, P, D, E, aE, Q, aF int32
	var F, u, aG, R, aH, aI, n, aJ, v, aK, aL, aM, S, aN, T, U int32
	var aO, V, o, aP, w, x, y, z, A, aQ, aR, aS, aT, aU, aV, g int32
	var aW, aX, aY int32
	p = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	e = l0
	c = l1
	j = l2
	h = l3
	G = p
	B = p
	H = p
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	k = p
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	q = G
	f = H
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	i = q
	r = B
j:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(k == J) != 0 {
		goto k
	}
	l = r
l:
	av = m.G1
	if base.B2i32(av == 0)&base.B2i32(l == 2) != 0 {
		o = i
		goto a
	}
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	s = c
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	N = s
p:
	O = N
	t = i
	C = l
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	D = e
	E = O
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	F = D
	u = E
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	n = F
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	v = t
y:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
	S = n
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
C:
	U = v
D:
	aO = m.G1
	if aO != 0 {
		goto E
	}
	V = 6
F:
	o = V
a:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ab
	c = ah
	j = ac
	h = ad
	G = ae
	B = ag
	H = af
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = A
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 28
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	k = ao
	goto f
g:
	aq = m.G0
	I = aq - 32
	m.G0 = I
	q = base.B2i32(c == 2)
	f = I
	goto h
i:
	if q != 0 {
		O = c
		t = q
		C = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	i = 0
	r = f + 16
	goto j
k:
	K = 1
	m.StepsLeft = b - 1
	at = Fn5050(m, c, 135, K, r)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == K {
		w = e
		x = c
		y = i
		z = r
		A = 0
		goto b
	}
	l = at
	goto l
m:
	m.StepsLeft = b - 1
	ax = Fn355(m, l, c, h)
	a = m.M
	b = m.StepsLeft
	L = 1
	ay = m.G1
	if ay == L {
		w = e
		x = c
		y = i
		z = l
		A = L
		goto b
	}
	s = ax
	goto n
o:
	aA = base.B2i32(0 < s)
	if 0 < s {
		o = i
		goto a
	}
	N = aA
	goto p
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if aC&4064 != 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	P = aD
I:
	D = base.B2i32(j == 2)
	E = P
	goto s
H:
	P = e + 8
	goto I
t:
	if D != 0 {
		U = t
		goto D
	}
	Q = E + 8
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	F = Q
	u = aF
	goto u
v:
	R = 1
	m.StepsLeft = b - 1
	aH = Fn5050(m, h, 135, R, f)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == R {
		w = F
		x = u
		y = t
		z = C
		A = 2
		goto b
	}
	n = aH
	goto w
x:
	if n != 2 {
		v = 0
		goto y
	}
	o = 0
	goto a
z:
	m.StepsLeft = b - 1
	aL = Fn355(m, n, h, j)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		w = n
		x = u
		y = v
		z = C
		A = 3
		goto b
	}
	S = aL
	goto A
B:
	if u&-3 != 0 {
		goto J
	}
	T = 0
K:
	if T < S {
		o = v
		goto a
	}
	goto C
J:
	T = -1
	goto K
E:
	V = U
	goto F
G:
	m.G0 = f + 32
	m.StepsLeft = b
	return o
}
func Fn3317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, br, bs, bt, bu, bv, z, bw, bx, by, bz, g, i, c, aq, bA int32
	var bB, bC, bD, bE, bF, bG, h, bH, N, bI, bJ, ar, bK, O, as, s int32
	var bL, at, au, bM, bN, bO, bP, bQ, av, bR, bS, t, aw, bT, bU, bV int32
	var bW, bX, bY, bZ, P, b0, A, b1, ax, ay, az, aA, aB, Q, B, b2 int32
	var aC, b3, b4, R, b5, C, aD, b6, b7, aE, b8, aF, b9, aG, aH, aI int32
	var ca, cb, cc, cd, ce, cf, aJ, cg, ch, ci, D, cj, E, ck, aK, cl int32
	var cm, cn, co, cp, aL, cq, cr, u, aM, cs, ct, cu, cv, cw, cx, cy int32
	var S, cz, F, cA, aN, aO, aP, aQ, aR, T, G, cB, aS, cC, cD, U int32
	var cE, H, aT, cF, cG, aU, cH, aV, cI, aW, aX, aY, cJ, cK, cL, cM int32
	var cN, cO, aZ, cP, cQ, cR, I, a0, cS, V, cT, W, j, a1, cU, X int32
	var Y, a2, cV, Z, a3, a4, cW, a5, a6, a7, aa, ab, a8, cX, a9, v int32
	var q, ba, f, d, ac, cY, cZ, J, c0, bb, c1, c2, c3, c4, c5, w int32
	var c6, c7, c8, c9, da, ad, ae, af, ag, bc, db, dc, dd, de, df, dg int32
	var dh, bd, di, ah, be, dj, bf, bg, ai, aj, dk, bh, K, bi, dl, dm int32
	var bj, dn, do, dp, dq, dr, ds, dt, x, du, dv, dw, bk, dx, e, dy int32
	var r, dz, dA, dB, dC, y, dD, dE, dF, dG, dH, dI, ak, al, am, an int32
	var dJ, bl, dK, dL, dM, dN, dO, dP, dQ, bm, dR, dS, dT, dU, dV, dW int32
	var dX, bn, dY, dZ, ao, d0, bo, bp, d1, d2, d3, d4, d5, d6, d7, bq int32
	var d8, d9, ea, eb, ec, ed, ee, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, L, el, em, en int32
	ap = 0
	br = m.G1
	if br == 2 {
		goto o
	}
	g = l0
	i = l1
	c = l2
	aq = ap
p:
	bA = m.G1
	if bA == 2 {
		goto q
	}
	h = ap
r:
	bH = m.G1
	if bH != 0 {
		goto s
	}
	N = base.B2i32(c&1 == 0)
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	s = N
v:
	bL = m.G1
	at = 0
	if base.B2i32(bL == at)|base.B2i32(h == at) != 0 {
		goto w
	}
	E = i
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	V = c
z:
	cT = m.G1
	if cT == 0 {
		f = E
		d = V
		ac = s
		goto h
	}
	W = E
	j = V
	a1 = s
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	ba = a1
C:
	f = W
	d = j
	ac = ba
h:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	J = ac
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	e = g
G:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	r = J
I:
	dz = m.G1
	if dz == 0 {
		goto J
	}
K:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
e:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	y = f
N:
	dD = m.G1
	if dD == 0 {
		goto O
	}
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
f:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	dI = m.G1
	if dI == 0 {
		goto T
	}
	ak = e
	al = y
	am = d
	an = r
i:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
V:
	ee = m.G1
	if ee == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	by = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = bw
	i = bz
	c = bx
	aq = by
	goto p
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	m.StepsLeft = b
	return 0
q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	h = bG
	goto r
s:
	N = aq
	goto t
u:
	if N == 0 {
		goto X
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	O = bK & 32
	if O != 0 {
		W = i
		j = c
		a1 = O
		goto A
	}
	as = O
Y:
	s = as
	goto v
X:
	bJ = base.B2i32(c < 0)
	if c < 0 {
		as = bJ
		goto Y
	}
	ar = base.B2i32(c != 1)
	if c != 1 {
		f = i
		d = c
		ac = ar
		goto h
	}
	ak = g
	al = i
	am = c
	an = ar
	goto i
w:
	au = 0
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	t = i
	aw = au
aa:
	bT = m.G1
	if bT == 2 {
		goto ab
	}
	P = au
ac:
	b0 = m.G1
	if b0 != 0 {
		goto ad
	}
	A = base.B2i32(t&1 == 0)
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	Q = t
	B = A
ag:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(P == aC) != 0 {
		goto ah
	}
	R = Q
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	C = R
	aD = B
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(P == 1) != 0 {
		goto al
	}
	aF = C
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		k = g
		l = i
		n = c
		o = s
		p = 0
		goto a
	}
	E = D
	goto x
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	bS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	t = bR
	aw = bS
	goto aa
j:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aI
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	D = 0
	goto c
ab:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	P = bZ
	goto ac
ad:
	A = aw
	goto ae
af:
	if A != 0 {
		C = t
		aD = A
		goto ak
	}
	ax = 0
	ay = t >> 1
	az = ax - ay
	aA = base.B2i32(ay == -1073741824)
	if aA != ax {
		Q = aA
		B = az
		goto ag
	}
	aB = 1
	D = az<<(uint(aB)%32) | aB
	goto c
ah:
	m.StepsLeft = b - 1
	b3 = Fn360(m, B)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aG = Q
		aH = B
		aI = 0
		goto j
	}
	R = b3
	goto ai
aj:
	D = R
	goto c
al:
	m.StepsLeft = b - 1
	b7 = Fn396(m, C)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b8 = m.G1
	if b8 == aE {
		aG = C
		aH = aD
		aI = aE
		goto j
	}
	aF = b7
	goto am
an:
	D = aF
	goto c
y:
	aK = 0
	cl = m.G1
	if cl == 2 {
		goto ao
	}
	u = c
	aM = aK
ap:
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	S = aK
ar:
	cz = m.G1
	if cz != 0 {
		goto as
	}
	F = base.B2i32(u&1 == 0)
at:
	cA = m.G1
	if cA == 0 {
		goto au
	}
	T = u
	G = F
av:
	cB = m.G1
	aS = 0
	if base.B2i32(cB == aS)|base.B2i32(S == aS) != 0 {
		goto aw
	}
	U = T
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	H = U
	aT = G
az:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(S == 1) != 0 {
		goto aA
	}
	aV = H
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = 1
	cS = m.G1
	if cS == a0 {
		k = g
		l = E
		n = c
		o = s
		p = a0
		goto a
	}
	V = I
	goto z
ao:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	u = cq
	aM = cr
	goto ap
k:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aY
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	I = 0
	goto d
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	S = cy
	goto ar
as:
	F = aM
	goto at
au:
	if F != 0 {
		H = u
		aT = F
		goto az
	}
	aN = 0
	aO = u >> 1
	aP = aN - aO
	aQ = base.B2i32(aO == -1073741824)
	if aQ != aN {
		T = aQ
		G = aP
		goto av
	}
	aR = 1
	I = aP<<(uint(aR)%32) | aR
	goto d
aw:
	m.StepsLeft = b - 1
	cC = Fn360(m, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aW = T
		aX = G
		aY = 0
		goto k
	}
	U = cC
	goto ax
ay:
	I = U
	goto d
aA:
	m.StepsLeft = b - 1
	cG = Fn396(m, H)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cH = m.G1
	if cH == aU {
		aW = H
		aX = aT
		aY = aU
		goto k
	}
	aV = cG
	goto aB
aC:
	I = aV
	goto d
B:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X&16384 == 0 {
		goto aD
	}
	Z = 1
	a3 = X & 229376
	if a3 == 0 {
		v = Z
		goto b
	}
	a4 = j + 8
	cW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cW == 0 {
		goto aE
	}
	q = 0
g:
	if q != 0 {
		ak = g
		al = W
		am = j
		an = q
		goto i
	}
	ba = q
	goto C
b:
	q = v
	goto g
l:
	v = 1
	goto b
m:
	ab = aa<<2 + a7 - 4
	a8 = aa
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cX != 0 {
		goto aG
	}
	a9 = a8 - 1
	if a9 != 0 {
		ab = ab - 4
		a8 = a9
		goto aF
	}
	goto l
aE:
	if a3 == 32768 {
		v = Z
		goto b
	}
	a6 = int32(uint32(X)>>15) & 7
	if a6 == 0 {
		v = Z
		goto b
	}
	a7 = a4
	aa = a6
	goto m
aH:
	a5 = 1
	if Y != a5 {
		a7 = a2
		aa = Y
		goto m
	}
	v = a5
	goto b
aD:
	Y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if Y == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cV == 0 {
		goto aH
	}
	q = 0
	goto g
aG:
	q = 0
	goto g
D:
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	J = cZ
	goto E
F:
	bb = 0
	c1 = m.G1
	if c1 == 2 {
		goto aI
	}
	ad = J
	ae = g
	af = 15
	ag = 16
	bc = bb
aJ:
	db = m.G1
	if db == 2 {
		goto aK
	}
	bd = bb
aL:
	di = m.G1
	if di == 0 {
		goto aM
	}
	ai = ad
	aj = bc
aN:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(bd == bh) != 0 {
		goto aO
	}
	bj = ai
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dx = m.G1
	if dx == 1 {
		k = g
		l = f
		n = d
		o = J
		p = 2
		goto a
	}
	e = bk
	goto G
aI:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 20
	c5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	da = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ad = c6
	ae = c7
	af = c8
	ag = c9
	bc = da
	goto aJ
aR:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = K
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aj
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
	bk = 0
	goto n
aK:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bd = dh
	goto aL
aM:
	ah = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if ah != 0 {
		goto aS
	}
	bf = ah
	bg = 0
aT:
	ai = bf
	aj = bg
	goto aN
aS:
	be = ah + 12
	dj = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = dj
	goto aT
aO:
	K = 0
	bi = 1
	m.StepsLeft = b - 1
	dl = Fn1438(m, aj, ae, af, K, K, K, bi, ag)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bi {
		goto aR
	}
	bj = dl
	goto aP
aQ:
	bk = bj
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	r = base.B2i32(f == 0)
	goto I
J:
	if r != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1499(m, e, f)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		k = e
		l = f
		n = d
		o = r
		p = 3
		goto a
	}
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	y = base.B2i32(d == 0)
	goto N
O:
	if y != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1499(m, e, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = e
		l = y
		n = d
		o = r
		p = 4
		goto a
	}
	goto f
R:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		k = e
		l = y
		n = d
		o = r
		p = 5
		goto a
	}
	goto S
T:
	m.StepsLeft = b
	return e
U:
	bl = 0
	dK = m.G1
	if dK == 2 {
		goto aU
	}
	bm = bl
aV:
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	bn = bl
aX:
	dY = m.G1
	if dY == 0 {
		goto aY
	}
	ao = bm
aZ:
	d0 = m.G1
	bo = 0
	if base.B2i32(d0 == bo)|base.B2i32(bn == bo) != 0 {
		goto a0
	}
a1:
	d2 = m.G1
	if d2 == 0 {
		goto a2
	}
a3:
	ed = m.G1
	if ed == 1 {
		k = ak
		l = al
		n = am
		o = an
		p = 6
		goto a
	}
	goto V
aU:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bm = dQ
	goto aV
a4:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bp
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bq
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ao
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bq
	goto a3
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bn = dX
	goto aX
aY:
	dZ = *(*int32)(unsafe.Add(a, _consts[55]))
	ao = dZ
	goto aZ
a0:
	bp = 0
	m.StepsLeft = b - 1
	Fn1016(m, ao, 16891770, bp)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, c, e, G int32
	var Z, H, aa, ax, ay, az, aA, aB, aC, aD, j, aE, ab, ac, I, k int32
	var aF, ad, J, aG, aH, aI, aJ, aK, K, aL, aM, aN, o, ae, L, aO int32
	var aP, aQ, aR, aS, aT, aU, p, aV, aW, af, l, aX, ag, aY, aZ, n int32
	var a0, q, a1, r, a2, a3, a4, s, a5, ah, a6, a7, t, a8, a9, ba int32
	var N, bb, bc, bd, O, P, Q, be, bf, bg, bh, bi, bj, R, bk, bl int32
	var bm, bn, bo, ai, bp, bq, S, br, u, f, v, bs, T, bt, bu, d int32
	var bv, w, bw, bx, by, x, U, bz, bA, bB, aj, V, bC, W, bD, bE int32
	var ak, bF, X, Y, bG, bH, bI, y, bJ, al, z, bK, A, B, C, D int32
	var E, F, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU float64
	i = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	c = l0
	e = l1
	G = i
	Z = i
	H = i
	aa = i
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	j = i
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	I = Z
	k = aa
l:
	aF = m.G1
	ad = 0
	if base.B2i32(aF == ad)|base.B2i32(j == ad) != 0 {
		goto m
	}
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	u = G
	f = I
	v = H
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = u
r:
	bv = m.G1
	if bv != 0 {
		goto s
	}
	w = base.B2i32(d != 2)
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	x = c
	U = e
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	aj = x
	V = U
z:
	bC = m.G1
	if bC != 0 {
		goto A
	}
	W = base.B2i32(d == 0)
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	X = W
	Y = f
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	y = Y
b:
	bJ = m.G1
	if bJ != 0 {
		goto H
	}
	al = d
I:
	z = al
c:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ar
	e = aw
	G = as
	Z = at
	H = au
	aa = av
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = F
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto j
k:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	I = ab
	k = ac
	goto l
m:
	J = 0
	aG = m.G1
	if aG == 2 {
		goto K
	}
	o = c
	ae = J
	L = J
L:
	aO = m.G1
	if aO == 2 {
		goto M
	}
	p = J
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
	l = ae
P:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(p == ag) != 0 {
		goto Q
	}
	n = o
R:
	a0 = m.G1
	if a0 != 0 {
		goto S
	}
	q = base.B2i32(n == -1)
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	s = n
V:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
X:
	a7 = m.G1
	if a7 == 0 {
		goto Y
	}
	t = s
e:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
	N = t
aa:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
f:
	bn = m.G1
	if bn == 1 {
		A = c
		B = e
		C = G
		D = I
		E = H
		F = 0
		goto a
	}
	goto n
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = aL
	ae = aN
	L = aM
	goto L
d:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	goto f
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	p = aU
	goto N
O:
	aW = m.G0
	af = aW - 16
	m.G0 = af
	l = af
	goto P
Q:
	m.StepsLeft = b - 1
	aY = Fn604(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		O = o
		P = L
		Q = 0
		goto d
	}
	n = aY
	goto R
S:
	q = L
	goto T
U:
	if q != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[0]))
		s = a4
		goto V
	}
	if 3 <= uint32(n) {
		goto ae
	}
af:
	m.G0 = l + 16
	goto f
ae:
	m.StepsLeft = b - 1
	r = Fn611(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if a2 != 1 {
		t = r
		goto e
	}
	m.StepsLeft = b - 1
	a3 = Fn601(m, r)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		t = r
		goto e
	}
	goto af
W:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a6 = m.G1
	if a6 == ah {
		O = s
		P = q
		Q = ah
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[32]))
	N = ba
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16802747, l)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		O = N
		P = q
		Q = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ai = c + 12
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bp&32 != 0 {
		goto ag
	}
	S = ai
ah:
	br = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = S
	f = 2
	v = br + S
	goto p
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	S = bq
	goto ah
q:
	T = 1
	m.StepsLeft = b - 1
	bt = Fn3354(m, u, v, T, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == T {
		A = c
		B = e
		C = u
		D = f
		E = v
		F = T
		goto a
	}
	d = bt
	goto r
s:
	w = v
	goto t
u:
	if w != 0 {
		aj = c
		V = e
		goto z
	}
	bx = base.B2i32(e == 0)
	if e == 0 {
		z = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	x = by
	U = bx
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16921322, k)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		A = x
		B = U
		C = d
		D = f
		E = w
		F = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	W = aj
	goto B
C:
	if W != 0 {
		y = f
		goto b
	}
	if d&3 != 0 {
		y = f
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 4 {
		y = f
		goto b
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d+8)))
	if base.F64_eq(bU, float64(0)) != 0 {
		z = d
		goto c
	}
	ak = 2
	if V == 0 {
		z = ak
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, _consts[56]))
	X = bF
	Y = ak
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, X, 16777625, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = X
		B = V
		C = d
		D = Y
		E = w
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	al = y
	goto I
J:
	m.G0 = k + 16
	m.StepsLeft = b
	return z
}
func Fn3457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, i, aw, ax, ay, az, aA, c, v, B, V int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, W, j, aK, X, aL int32
	var aM, d, aN, aO, h, aP, aQ, aR, Y, aS, k, l, aT, aU, Z, aV int32
	var aW, aX, C, aa, D, ab, ac, w, E, aY, F, aZ, a0, a1, a2, a3 int32
	var G, a4, a5, a6, n, ad, ae, a7, a8, a9, ba, bb, bc, bd, H, be int32
	var bf, bg, x, I, bh, af, bi, bj, e, bk, bl, bm, ag, bn, bo, ah int32
	var ai, J, aj, bp, ak, al, am, an, bq, br, bs, bt, bu, bv, K, bw int32
	var bx, by, ao, bz, ap, L, N, y, bA, aq, O, P, Q, bB, bC, z int32
	var bD, bE, bF, R, A, S, T, bG, bH, U, bI, bJ, bK, o, p, q int32
	var r, s, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	v = l1
	B = u
	V = u
	f = u
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = u
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	j = V
k:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(g == X) != 0 {
		goto l
	}
	d = v
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	h = B
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	k = h
	l = f
q:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		L = c
		N = d
		y = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	w = c
	E = d
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	ap = k
w:
	L = w
	N = E
	y = ap
b:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	aq = L
	O = N
	P = y
	Q = l
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	z = aq
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	R = z
	A = O
	S = P
	T = Q
c:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	U = R
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aw
	v = aA
	B = ax
	V = ay
	f = az
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = s
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	j = W
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn3384(m, c, v)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = c
		p = v
		q = B
		r = f
		s = 0
		goto a
	}
	d = aL
	goto m
n:
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = base.B2i32(aO == 0)
	goto o
p:
	if h != 0 {
		aq = c
		O = d
		P = h
		Q = f
		goto y
	}
	if d < 0 {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aQ <= d {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Y = 2
	aS = *(*int32)(unsafe.Add(a, uint32(aR+d<<(uint(Y)%32))))
	k = Y
	l = base.B2i32(aS < 0)
	goto q
r:
	m.StepsLeft = b - 1
	Fn3478(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aV = m.G1
	if aV == Z {
		o = c
		p = d
		q = k
		r = l
		s = Z
		goto a
	}
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(c+32)))
	C = *(*int32)(unsafe.Add(a, uint32(aX+d<<3)))
	aa = 0
	D = base.B2i32(C+1073741824 < aa)
	if D != aa {
		w = C
		E = D
		goto u
	}
	ab = 1
	ac = C << (uint(ab) % 32)
	L = ac
	N = D
	y = ac | ab
	goto b
v:
	F = 0
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	n = w
	ad = F
	ae = F
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	H = F
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	x = ad
	I = ae
O:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(H == af) != 0 {
		goto P
	}
	e = x
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		o = w
		p = E
		q = k
		r = l
		s = 2
		goto a
	}
	ap = ao
	goto w
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = a4
	ad = a6
	ae = a5
	goto K
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = an
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ao = 0
	goto d
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = bd
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	x = bg
	I = bf
	goto O
P:
	m.StepsLeft = b - 1
	bi = Fn1440(m, x, I, 10, 20)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		am = x
		an = 0
		goto e
	}
	e = bi
	goto Q
R:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl&-253953 | 57344
	goto S
T:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bn = m.G1
	if bn == ag {
		am = e
		an = ag
		goto e
	}
	goto U
V:
	ah = n >> 31
	ai = ah ^ n - ah
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&16384 != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai
	ak = J
	al = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = al
	if n < 0 {
		goto Y
	}
Z:
	ao = e
	goto d
W:
	aj = J&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = aj
	al = ai
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ak & -8193
	goto Z
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return y
z:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = z
		p = O
		q = P
		r = Q
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	U = bH
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16798610, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = U
		p = A
		q = S
		r = T
		s = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, i, aw, ax, ay, az, aA, c, v, B, V int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, W, j, aK, X, aL int32
	var aM, d, aN, aO, h, aP, aQ, aR, Y, aS, k, l, aT, aU, Z, aV int32
	var aW, aX, C, aa, D, ab, ac, w, E, aY, F, aZ, a0, a1, a2, a3 int32
	var G, a4, a5, a6, n, ad, ae, a7, a8, a9, ba, bb, bc, bd, H, be int32
	var bf, bg, x, I, bh, af, bi, bj, e, bk, bl, bm, ag, bn, bo, ah int32
	var ai, J, aj, bp, ak, al, am, an, bq, br, bs, bt, bu, bv, K, bw int32
	var bx, by, ao, bz, ap, L, N, y, bA, aq, O, P, Q, bB, bC, z int32
	var bD, bE, bF, R, A, S, T, bG, bH, U, bI, bJ, bK, o, p, q int32
	var r, s, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	c = l0
	v = l1
	B = u
	V = u
	f = u
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = u
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	j = V
k:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(g == X) != 0 {
		goto l
	}
	d = v
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	h = B
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	k = h
	l = f
q:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		L = c
		N = d
		y = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	w = c
	E = d
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	ap = k
w:
	L = w
	N = E
	y = ap
b:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	aq = L
	O = N
	P = y
	Q = l
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	z = aq
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	R = z
	A = O
	S = P
	T = Q
c:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	U = R
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aw
	v = aA
	B = ax
	V = ay
	f = az
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = s
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto i
j:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	j = W
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn3384(m, c, v)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = c
		p = v
		q = B
		r = f
		s = 0
		goto a
	}
	d = aL
	goto m
n:
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = base.B2i32(aO == 0)
	goto o
p:
	if h != 0 {
		aq = c
		O = d
		P = h
		Q = f
		goto y
	}
	if d < 0 {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aQ <= d {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Y = 2
	aS = *(*int32)(unsafe.Add(a, uint32(aR+d<<(uint(Y)%32))))
	k = Y
	l = base.B2i32(aS < 0)
	goto q
r:
	m.StepsLeft = b - 1
	Fn3478(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aV = m.G1
	if aV == Z {
		o = c
		p = d
		q = k
		r = l
		s = Z
		goto a
	}
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(c+32)))
	C = *(*int32)(unsafe.Add(a, uint32(aX+d<<3+4)))
	aa = 0
	D = base.B2i32(C+1073741824 < aa)
	if D != aa {
		w = C
		E = D
		goto u
	}
	ab = 1
	ac = C << (uint(ab) % 32)
	L = ac
	N = D
	y = ac | ab
	goto b
v:
	F = 0
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	n = w
	ad = F
	ae = F
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	H = F
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	x = ad
	I = ae
O:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(H == af) != 0 {
		goto P
	}
	e = x
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		o = w
		p = E
		q = k
		r = l
		s = 2
		goto a
	}
	ap = ao
	goto w
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = a4
	ad = a6
	ae = a5
	goto K
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = an
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ao = 0
	goto d
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = bd
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, _consts[57]))
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	x = bg
	I = bf
	goto O
P:
	m.StepsLeft = b - 1
	bi = Fn1440(m, x, I, 10, 20)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		am = x
		an = 0
		goto e
	}
	e = bi
	goto Q
R:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl&-253953 | 57344
	goto S
T:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bn = m.G1
	if bn == ag {
		am = e
		an = ag
		goto e
	}
	goto U
V:
	ah = n >> 31
	ai = ah ^ n - ah
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&16384 != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ai
	ak = J
	al = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = al
	if n < 0 {
		goto Y
	}
Z:
	ao = e
	goto d
W:
	aj = J&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = aj
	al = ai
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ak & -8193
	goto Z
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return y
z:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = z
		p = O
		q = P
		r = Q
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	U = bH
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16798610, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = U
		p = A
		q = S
		r = T
		s = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, as, at, au, av, aw, i, ax, ay, az, aA, aB, c, v, B, V int32
	var f, aC, aD, aE, aF, aG, aH, aI, g, aJ, aK, W, j, aL, X, aM int32
	var aN, d, aO, aP, h, aQ, aR, aS, Y, aT, k, l, aU, aV, Z, aW int32
	var aX, aY, aa, aZ, a0, C, ab, D, ac, ad, w, E, a1, F, a2, a3 int32
	var a4, a5, a6, G, a7, a8, a9, n, ae, af, ba, bb, bc, bd, be, bf int32
	var bg, H, bh, bi, bj, x, I, bk, ag, bl, bm, e, bn, bo, bp, ah int32
	var bq, br, ai, aj, J, ak, bs, al, am, an, ao, bt, bu, bv, bw, bx int32
	var by, K, bz, bA, bB, ap, bC, aq, L, N, y, bD, ar, O, P, Q int32
	var bE, bF, z, bG, bH, bI, R, A, S, T, bJ, bK, U, bL, bM, bN int32
	var o, p, q, r, s, bO, bP, bQ, bR, bS, bT, t, bU, bV, bW int32
	u = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	c = l0
	v = l1
	B = u
	V = u
	f = u
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	g = u
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	j = V
k:
	aL = m.G1
	X = 0
	if base.B2i32(aL == X)|base.B2i32(g == X) != 0 {
		goto l
	}
	d = v
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	h = B
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	k = h
	l = f
q:
	aU = m.G1
	if l&base.B2i32(aU == 0) != 0 {
		L = c
		N = d
		y = k
		goto b
	}
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	w = c
	E = d
u:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	aq = k
w:
	L = w
	N = E
	y = aq
b:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	ar = L
	O = N
	P = y
	Q = l
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	z = ar
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	R = z
	A = O
	S = P
	T = Q
c:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	U = R
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ax
	v = aB
	B = ay
	V = az
	f = aA
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = s
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = b
	return 0
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = aI
	goto i
j:
	aK = m.G0
	W = aK - 16
	m.G0 = W
	j = W
	goto k
l:
	m.StepsLeft = b - 1
	aM = Fn3384(m, c, v)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = c
		p = v
		q = B
		r = f
		s = 0
		goto a
	}
	d = aM
	goto m
n:
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = base.B2i32(aP == 0)
	goto o
p:
	if h != 0 {
		ar = c
		O = d
		P = h
		Q = f
		goto y
	}
	if d < 0 {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aR <= d {
		R = c
		A = d
		S = h
		T = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Y = 2
	aT = *(*int32)(unsafe.Add(a, uint32(aS+d<<(uint(Y)%32))))
	k = Y
	l = base.B2i32(aT < 0)
	goto q
r:
	m.StepsLeft = b - 1
	Fn3478(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aW = m.G1
	if aW == Z {
		o = c
		p = d
		q = k
		r = l
		s = Z
		goto a
	}
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aa = aY + d<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	C = aZ - a0
	ab = 0
	D = base.B2i32(C+1073741824 < ab)
	if D != ab {
		w = C
		E = D
		goto u
	}
	ac = 1
	ad = C << (uint(ac) % 32)
	L = ad
	N = D
	y = ad | ac
	goto b
v:
	F = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	n = w
	ae = F
	af = F
K:
	ba = m.G1
	if ba == 2 {
		goto L
	}
	H = F
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	x = ae
	I = af
O:
	bk = m.G1
	ag = 0
	if base.B2i32(bk == ag)|base.B2i32(H == ag) != 0 {
		goto P
	}
	e = x
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		o = w
		p = E
		q = k
		r = l
		s = 2
		goto a
	}
	aq = ap
	goto w
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = a7
	ae = a9
	af = a8
	goto K
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ao
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ap = 0
	goto d
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto M
N:
	bi = *(*int32)(unsafe.Add(a, _consts[57]))
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	x = bj
	I = bi
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn1440(m, x, I, 10, 20)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		an = x
		ao = 0
		goto e
	}
	e = bl
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo&-253953 | 57344
	goto S
T:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		an = e
		ao = ah
		goto e
	}
	goto U
V:
	ai = n >> 31
	aj = ai ^ n - ai
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J&16384 != 0 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	al = J
	am = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am
	if n < 0 {
		goto Y
	}
Z:
	ap = e
	goto d
W:
	ak = J&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = aj
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto Z
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return y
z:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bF
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = z
		p = O
		q = P
		r = Q
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	bK = *(*int32)(unsafe.Add(a, _consts[45]))
	U = bK
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16798610, j)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = U
		p = A
		q = S
		r = T
		s = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, ex, ey, ez, eA, eB, aa, eC, eD, eE, c, aF, x, eF, eG, eH int32
	var eI, eJ, eK, eL, r, eM, eN, y, eO, eP, z, eQ, aG, s, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY, eZ, d, aH, aI, ab, e0, e1, e2, e3 int32
	var e4, e5, e6, ac, e7, aJ, B, l, e8, aK, e9, aL, fa, ad, aM, C int32
	var fb, aN, aO, D, ae, fc, aP, af, fd, aQ, fe, ff, ag, fg, fh, aR int32
	var fi, aS, aT, aU, ah, aV, fj, fk, E, aW, aX, aY, fl, fm, aZ, fn int32
	var a0, fo, a1, a2, a3, a4, a5, fp, fq, fr, fs, ft, fu, F, fv, fw int32
	var fx, ai, fy, G, fz, fA, e, fB, fC, a6, fD, t, fE, a7, n, aj int32
	var fF, a8, ak, a9, al, ba, f, am, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, an, br, g, ao, bs, bt, bu, bv int32
	var bw, fG, ap, bx, h, aq, by, bz, bA, bB, bC, bD, bE, bF, ar, as int32
	var at, fH, fI, H, fJ, fK, fL, u, v, w, fM, fN, au, fO, fP, fQ int32
	var I, J, K, L, fR, fS, fT, fU, fV, fW, av, fX, fY, fZ int32
	var bG, bH, bI, bJ, bK, bL, aw, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, ax, b2, b3, b4, i, f0, b5, f1, b6 int64
	var f2, b7, f3, b8, f4, b9, f5, ca, f6, ay, cb, N, cc, cd, O, ce int64
	var o, cf, cg, P, ch, ci, cj, ck, Q, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, az, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, aA, cZ, c0, c1, j, f7, c2, f8, c3, f9, c4, ga, c5, gb int64
	var c6, gc, c7, gd, aB, c8, R, c9, da, S, db, p, dc, dd, T, de int64
	var df, dg, dh, U, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aC, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aD, dW, dX int64
	var dY, k, ge, dZ, gf, d0, gg, d1, gh, d2, gi, d3, gj, d4, gk, aE int64
	var d5, V, d6, d7, W, d8, q, d9, ea, X, eb, ec, ed, ee, Y, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew int64
	Z = 0
	ex = m.G1
	if ex == 2 {
		goto w
	}
	c = l0
	aF = Z
	x = Z
x:
	eF = m.G1
	if eF == 2 {
		goto y
	}
	r = Z
z:
	eM = m.G1
	if eM == 0 {
		goto A
	}
	y = aF
B:
	eO = m.G1
	if eO == 0 {
		goto C
	}
	z = y
D:
	eQ = m.G1
	aG = 0
	if base.B2i32(eQ == aG)|base.B2i32(r == aG) != 0 {
		goto E
	}
	G = z
F:
	fz = m.G1
	if fz == 0 {
		goto G
	}
	e = x
H:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
	t = G
J:
	fE = m.G1
	if fE == 0 {
		goto K
	}
	as = t
	at = e
L:
	fH = m.G1
	if fH == 0 {
		goto M
	}
	H = c
N:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
P:
	fL = m.G1
	if fL == 0 {
		goto Q
	}
	u = H
	v = as
	w = at
a:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	au = u
S:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
U:
	fQ = m.G1
	if fQ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)))
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = eC
	aF = eE
	x = eD
	goto x
b:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = L
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = K
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 12
	m.StepsLeft = b
	return 0
y:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	r = eL
	goto z
A:
	eN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(eN == 0)
	goto B
C:
	if y != 0 {
		as = y
		at = x
		goto L
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = eP
	goto D
E:
	s = 0
	eR = m.G1
	if eR == 2 {
		goto W
	}
	d = z
	aH = s
	aI = s
	ab = s
X:
	e0 = m.G1
	if e0 == 2 {
		goto Y
	}
	ac = s
Z:
	e7 = m.G1
	if e7 == 0 {
		goto aa
	}
	B = aH
	l = aI
ab:
	e8 = m.G1
	if e8 == 0 {
		goto ac
	}
	ad = B
	aM = s
	C = ab
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
	D = ad
	ae = l
af:
	fc = m.G1
	if D != 0 {
		goto ag
	}
	aP = 1
ah:
	af = 0
	fd = m.G1
	if base.B2i32(fd == af)|base.B2i32(ac == af) != 0 {
		goto ai
	}
	aQ = af
aj:
	if aQ != 0 {
		goto ak
	}
	ag = ae
al:
	fg = m.G1
	if fg == 0 {
		goto am
	}
	aS = d
	aT = D
an:
	aU = aS
	ah = aT
	aV = ag
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
	E = aU
	aW = ah
	aX = aV
	aY = C
aq:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ac == 1) != 0 {
		goto ar
	}
	a0 = E
as:
	fo = m.G1
	if fo == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fy = m.G1
	if fy == 1 {
		I = c
		J = z
		K = x
		L = 0
		goto b
	}
	G = ai
	goto F
W:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(A)))
	eX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d = eW
	aH = eX
	aI = eY
	ab = eZ
	goto X
d:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = a5
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a4
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	ai = 0
	goto c
Y:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ac = e6
	goto Z
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	B = base.B2i32(aJ&65536 == 0)
	l = aJ
	goto ab
ac:
	if B != 0 {
		E = d
		aW = B
		aX = l
		aY = ab
		goto aq
	}
	aK = d + 12
	if l&8192 != 0 {
		goto au
	}
	aL = aK
av:
	fa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ad = 1
	aM = base.B2i32(uint32(l&532676608) < 12582912)
	C = aL + fa
	goto ad
au:
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = e9
	goto av
ae:
	if aM != 0 {
		aU = d
		ah = ad
		aV = l
		goto ao
	}
	aN = 127
	aO = int32(uint32(l)>>22) & aN
	D = base.B2i32(aO != aN)
	ae = aO
	goto af
ag:
	aP = fc
	goto ah
ai:
	aQ = aP
	goto aj
ak:
	m.StepsLeft = b - 1
	fe = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		a1 = d
		a2 = D
		a3 = ae
		a4 = C
		a5 = 0
		goto d
	}
	ag = fe
	goto al
am:
	m.StepsLeft = b - 1
	fh = Fn611(m, ag)
	a = m.M
	b = m.StepsLeft
	aR = fh + 12
	fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = aR
	aT = fi
	goto an
ap:
	fk = *(*int32)(unsafe.Add(a, uint32(ah+C)))
	ai = fk
	goto c
ar:
	m.StepsLeft = b - 1
	fm = Fn3978(m, E)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	fn = m.G1
	if fn == aZ {
		a1 = E
		a2 = aW
		a3 = aX
		a4 = aY
		a5 = aZ
		goto d
	}
	a0 = fm
	goto as
at:
	ai = a0
	goto c
G:
	fA = *(*int32)(unsafe.Add(a, _consts[54]))
	e = fA + G
	goto H
I:
	m.StepsLeft = b - 1
	fC = Fn3450(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	fD = m.G1
	if fD == a6 {
		I = c
		J = G
		K = e
		L = a6
		goto b
	}
	t = fC
	goto J
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if a7 == 0 {
		u = c
		v = t
		w = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if n == 0 {
		u = c
		v = n
		w = e
		goto a
	}
	aj = n + 12
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if fF&32 == 0 {
		goto aw
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a8 == 0 {
		u = c
		v = n
		w = e
		goto a
	}
	ak = a8
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	al = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bG = *(*int64)(unsafe.Add(a, _consts[58]))
	bH = bG ^ 7816392313619706465
	bI = bG ^ 8317987319222330741
	ba = al & -8
	f = ak + ba
	bJ = *(*int64)(unsafe.Add(a, _consts[59]))
	bK = bJ ^ 8387220255154660723
	bL = bJ ^ 7237128888997146477
	if ba != 0 {
		goto ay
	}
	ax = bL
	b2 = bH
	b3 = bI
	b4 = bK
az:
	i = base.I64_extend_i32_u(al) << 56
	switch al&7 - 1 {
	case 0:
		ca = i
		goto e
	case 1:
		b9 = i
		goto f
	case 2:
		b8 = i
		goto g
	case 3:
		b7 = i
		goto h
	case 4:
		b6 = i
		goto i
	case 5:
		b5 = i
		goto j
	case 6:
		goto aA
	default:
		ay = i
	}
aB:
	cb = ay ^ b4
	N = 16
	cc = b2 + cb
	cd = base.I64_rotl(cb, N) ^ cc
	O = 21
	ce = ax + b3
	o = 32
	cf = cd + base.I64_rotl(ce, o)
	cg = base.I64_rotl(cd, O) ^ cf
	P = 13
	ch = ce ^ base.I64_rotl(ax, P)
	ci = cc + ch
	cj = base.I64_rotl(ci, o) ^ 255 + cg
	ck = base.I64_rotl(cg, N) ^ cj
	Q = 17
	cl = ci ^ base.I64_rotl(ch, Q)
	cm = cl + (ay ^ cf)
	cn = base.I64_rotl(cm, o) + ck
	co = base.I64_rotl(ck, O) ^ cn
	cp = cm ^ base.I64_rotl(cl, P)
	cq = cp + cj
	cr = base.I64_rotl(cq, o) + co
	cs = base.I64_rotl(co, N) ^ cr
	ct = base.I64_rotl(cp, Q) ^ cq
	cu = ct + cn
	cv = base.I64_rotl(cu, o) + cs
	cw = base.I64_rotl(cs, O) ^ cv
	cx = base.I64_rotl(ct, P) ^ cu
	cy = cx + cr
	cz = base.I64_rotl(cy, o) + cw
	cA = base.I64_rotl(cx, Q) ^ cy
	cB = base.I64_rotl(cA, P) ^ (cA + cv)
	cC = cB + cz
	bc = a9 + base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cw, N)^cz, O)^base.I64_rotl(cB, Q)^base.I64_rotl(cC, o)^cC)
	bd = int32(uint32(bc*-862048943)>>15) | bc*1520566272 ^ a9
	be = int32(uint32(bd*461845907)>>21) | bd*967612416
	bf = 16
	bg = (int32(uint32(be)>>(uint(bf)%32)) ^ be) * -2048144789
	bh = (int32(uint32(bg)>>13) ^ bg) * -1028477387
	bi = e + (int32(uint32(bh)>>(uint(bf)%32)) ^ bh)
	bj = int32(uint32(bi*-862048943)>>15) | bi*1520566272 ^ e
	bk = int32(uint32(bj*461845907)>>21) | bj*967612416
	bl = c + 20
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bk + bm
	bo = int32(uint32(bn*-862048943)>>15) | bn*1520566272 ^ bk
	bp = int32(uint32(bo*461845907)>>21) | bo*967612416
	bq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	an = bm << 2
	cD = *(*int64)(unsafe.Add(a, _consts[58]))
	cE = cD ^ 7816392313619706465
	cF = cD ^ 8317987319222330741
	br = an & -8
	g = bq + br
	cG = *(*int64)(unsafe.Add(a, _consts[59]))
	cH = cG ^ 8387220255154660723
	cI = cG ^ 7237128888997146477
	if br != 0 {
		goto aC
	}
	aA = cI
	cZ = cE
	c0 = cF
	c1 = cH
aD:
	j = base.I64_extend_i32_u(an) << 56
	switch an&7 - 1 {
	case 0:
		c7 = j
		goto k
	case 1:
		c6 = j
		goto l
	case 2:
		c5 = j
		goto m
	case 3:
		c4 = j
		goto n
	case 4:
		c3 = j
		goto o
	case 5:
		c2 = j
		goto p
	case 6:
		goto aE
	default:
		aB = j
	}
aF:
	c8 = aB ^ c1
	R = 16
	c9 = cZ + c8
	da = base.I64_rotl(c8, R) ^ c9
	S = 21
	db = aA + c0
	p = 32
	dc = da + base.I64_rotl(db, p)
	dd = base.I64_rotl(da, S) ^ dc
	T = 13
	de = db ^ base.I64_rotl(aA, T)
	df = c9 + de
	dg = base.I64_rotl(df, p) ^ 255 + dd
	dh = base.I64_rotl(dd, R) ^ dg
	U = 17
	di = df ^ base.I64_rotl(de, U)
	dj = di + (aB ^ dc)
	dk = base.I64_rotl(dj, p) + dh
	dl = base.I64_rotl(dh, S) ^ dk
	dm = dj ^ base.I64_rotl(di, T)
	dn = dm + dg
	do = base.I64_rotl(dn, p) + dl
	dp = base.I64_rotl(dl, R) ^ do
	dq = base.I64_rotl(dm, U) ^ dn
	dr = dq + dk
	ds = base.I64_rotl(dr, p) + dp
	dt = base.I64_rotl(dp, S) ^ ds
	du = base.I64_rotl(dq, T) ^ dr
	dv = du + do
	dw = base.I64_rotl(dv, p) + dt
	dx = base.I64_rotl(du, U) ^ dv
	dy = base.I64_rotl(dx, T) ^ (dx + ds)
	dz = dy + dw
	bt = bp + base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(dt, R)^dw, S)^base.I64_rotl(dy, U)^base.I64_rotl(dz, p)^dz)
	bu = int32(uint32(bt*-862048943)>>15) | bt*1520566272 ^ bp
	bv = int32(uint32(bu*461845907)>>21) | bu*967612416
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	fG = *(*int32)(unsafe.Add(a, uint32(bl)))
	ap = fG << 2
	dA = *(*int64)(unsafe.Add(a, _consts[58]))
	dB = dA ^ 7816392313619706465
	dC = dA ^ 8317987319222330741
	bx = ap & -8
	h = bw + bx
	dD = *(*int64)(unsafe.Add(a, _consts[59]))
	dE = dD ^ 8387220255154660723
	dF = dD ^ 7237128888997146477
	if bx != 0 {
		goto aG
	}
	aD = dF
	dW = dB
	dX = dC
	dY = dE
aH:
	k = base.I64_extend_i32_u(ap) << 56
	switch ap&7 - 1 {
	case 0:
		d4 = k
		goto q
	case 1:
		d3 = k
		goto r
	case 2:
		d2 = k
		goto s
	case 3:
		d1 = k
		goto t
	case 4:
		d0 = k
		goto u
	case 5:
		dZ = k
		goto v
	case 6:
		goto aI
	default:
		aE = k
	}
aJ:
	d5 = aE ^ dY
	V = 16
	d6 = dW + d5
	d7 = base.I64_rotl(d5, V) ^ d6
	W = 21
	d8 = aD + dX
	q = 32
	d9 = d7 + base.I64_rotl(d8, q)
	ea = base.I64_rotl(d7, W) ^ d9
	X = 13
	eb = d8 ^ base.I64_rotl(aD, X)
	ec = d6 + eb
	ed = base.I64_rotl(ec, q) ^ 255 + ea
	ee = base.I64_rotl(ea, V) ^ ed
	Y = 17
	ef = ec ^ base.I64_rotl(eb, Y)
	eg = ef + (aE ^ d9)
	eh = base.I64_rotl(eg, q) + ee
	ei = base.I64_rotl(ee, W) ^ eh
	ej = eg ^ base.I64_rotl(ef, X)
	ek = ej + ed
	el = base.I64_rotl(ek, q) + ei
	em = base.I64_rotl(ei, V) ^ el
	en = base.I64_rotl(ej, Y) ^ ek
	eo = en + eh
	ep = base.I64_rotl(eo, q) + em
	eq = base.I64_rotl(em, W) ^ ep
	er = base.I64_rotl(en, X) ^ eo
	es = er + el
	et = base.I64_rotl(es, q) + eq
	eu = base.I64_rotl(er, Y) ^ es
	ev = base.I64_rotl(eu, X) ^ (eu + ep)
	ew = ev + et
	bz = bv + base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(eq, V)^et, W)^base.I64_rotl(ev, Y)^base.I64_rotl(ew, q)^ew)
	bA = int32(uint32(bz*-862048943)>>15) | bz*1520566272 ^ bv
	bB = int32(uint32(bA*461845907)>>21) | bA*967612416
	bC = 16
	bD = (int32(uint32(bB)>>(uint(bC)%32)) ^ bB) * -2048144789
	bE = (int32(uint32(bD)>>13) ^ bD) * -1028477387
	bF = int32(uint32(bE)>>(uint(bC)%32)) ^ bE
	ar = 1
	m.StepsLeft = b
	return (int32(uint32(bF)>>(uint(ar)%32))&1073741824|bF&1073741823)<<(uint(ar)%32) | ar
aw:
	if aj != 0 {
		ak = aj
		goto ax
	}
	u = c
	v = n
	w = e
	goto a
ay:
	am = ak
	aw = bL
	bM = bH
	bN = bI
	bO = bK
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(am)))
	bQ = bP ^ bO
	bR = bQ + bM
	bS = aw + bN
	bT = bS ^ base.I64_rotl(aw, int64(13))
	bU = bR + bT
	bV = bU ^ base.I64_rotl(bT, int64(17))
	bW = base.I64_rotl(bQ, int64(16)) ^ bR
	bX = 32
	bY = bW + base.I64_rotl(bS, bX)
	bZ = base.I64_rotl(bW, int64(21)) ^ bY
	b0 = base.I64_rotl(bU, bX)
	b1 = bP ^ bY
	bb = am + 8
	if bb != f {
		am = bb
		aw = bV
		bM = b0
		bN = b1
		bO = bZ
		goto aK
	}
	ax = bV
	b2 = b0
	b3 = b1
	b4 = bZ
	goto az
e:
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = ca | f6
	goto aB
f:
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	ca = f5<<8 | b9
	goto e
g:
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	b9 = f4<<16 | b8
	goto f
h:
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b8 = f3<<24 | b7
	goto g
i:
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	b7 = f2<<32 | b6
	goto h
j:
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	b6 = f1<<40 | b5
	goto i
aA:
	f0 = int64(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	b5 = f0<<48 | i
	goto j
aC:
	ao = bq
	az = cI
	cJ = cE
	cK = cF
	cL = cH
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int64)(unsafe.Add(a, uint32(ao)))
	cN = cM ^ cL
	cO = cN + cJ
	cP = az + cK
	cQ = cP ^ base.I64_rotl(az, int64(13))
	cR = cO + cQ
	cS = cR ^ base.I64_rotl(cQ, int64(17))
	cT = base.I64_rotl(cN, int64(16)) ^ cO
	cU = 32
	cV = cT + base.I64_rotl(cP, cU)
	cW = base.I64_rotl(cT, int64(21)) ^ cV
	cX = base.I64_rotl(cR, cU)
	cY = cM ^ cV
	bs = ao + 8
	if bs != g {
		ao = bs
		az = cS
		cJ = cX
		cK = cY
		cL = cW
		goto aL
	}
	aA = cS
	cZ = cX
	c0 = cY
	c1 = cW
	goto aD
k:
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	aB = c7 | gd
	goto aF
l:
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	c7 = gc<<8 | c6
	goto k
m:
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	c6 = gb<<16 | c5
	goto l
n:
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	c5 = ga<<24 | c4
	goto m
o:
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	c4 = f9<<32 | c3
	goto n
p:
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	c3 = f8<<40 | c2
	goto o
aE:
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	c2 = f7<<48 | j
	goto p
aG:
	aq = bw
	aC = dF
	dG = dB
	dH = dC
	dI = dE
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(aq)))
	dK = dJ ^ dI
	dL = dK + dG
	dM = aC + dH
	dN = dM ^ base.I64_rotl(aC, int64(13))
	dO = dL + dN
	dP = dO ^ base.I64_rotl(dN, int64(17))
	dQ = base.I64_rotl(dK, int64(16)) ^ dL
	dR = 32
	dS = dQ + base.I64_rotl(dM, dR)
	dT = base.I64_rotl(dQ, int64(21)) ^ dS
	dU = base.I64_rotl(dO, dR)
	dV = dJ ^ dS
	by = aq + 8
	if by != h {
		aq = by
		aC = dP
		dG = dU
		dH = dV
		dI = dT
		goto aM
	}
	aD = dP
	dW = dU
	dX = dV
	dY = dT
	goto aH
q:
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	aE = d4 | gk
	goto aJ
r:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	d4 = gj<<8 | d3
	goto q
s:
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	d3 = gi<<16 | d2
	goto r
t:
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	d2 = gh<<24 | d1
	goto s
u:
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	d1 = gg<<32 | d0
	goto t
v:
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	d0 = gf<<40 | dZ
	goto u
aI:
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	dZ = ge<<48 | k
	goto v
M:
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	H = fI
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		I = H
		J = as
		K = at
		L = 2
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	au = fN
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, au, 16812938, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		I = au
		J = v
		K = w
		L = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, f, C, g, D, j, E, F, G, H, I, ar, as, at, au, av int32
	var aw, ax, s, ay, t, az, J, u, v, w, e, k, K, x, y, aA int32
	var aB, aC, o, aD, L, aE, aF, z, aG, aH, N, O, aI, A, l, aJ int32
	var aK, p, aL, aM, P, aN, h, aO, Q, R, S, T, n, q, aP, r int32
	var B, U, V, W, aQ, X, Y, aR, Z, aa, ab, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	f = l0
	C = l1
	g = l2
	D = l3
	j = l4
	E = i
	F = i
	G = i
	H = i
	I = i
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	s = i
f:
	ay = m.G1
	if ay != 0 {
		goto g
	}
	t = base.B2i32(j <= 0)
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	J = F
	u = G
	v = H
	w = I
j:
	e = C
	k = D
	K = j
	x = t
	y = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto l
	}
	o = K
m:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(s == L) != 0 {
		goto n
	}
	z = o
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	A = z
	l = x
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	p = A
s:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	h = l
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	S = p
	T = h
w:
	n = S
	q = T
a:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	V = n
y:
	W = V
z:
	aQ = m.G1
	if aQ != 0 {
		goto A
	}
	X = 0
B:
	Y = X
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ah
	C = aq
	g = ai
	D = aj
	j = ak
	E = al
	F = am
	G = an
	H = ao
	I = ap
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ab
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 40
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	s = ax
	goto f
g:
	t = E
	goto h
i:
	if t != 0 {
		W = j
		goto z
	}
	J = j + 1
	u = f + 20
	v = f + 12
	w = f + 8
	goto j
l:
	if !(uint32(g) <= uint32(e)) {
		aC = *(*int32)(unsafe.Add(a, uint32(u)))
		o = aC
		goto m
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b
	return aB
n:
	m.StepsLeft = b - 1
	aE = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Z = o
		aa = x
		ab = 0
		goto b
	}
	z = aE
	goto o
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = aH - z
	if N != 0 {
		Y = N
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	A = O
	l = base.B2i32(O == aI)
	goto q
r:
	if l != 0 {
		n = A
		q = l
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aK
	goto s
t:
	m.StepsLeft = b - 1
	aM = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	aN = m.G1
	if aN == P {
		Z = p
		aa = l
		ab = P
		goto b
	}
	h = aM
	goto u
v:
	if 0 < h {
		goto E
	}
	R = base.B2i32(-2 < h)
	if -2 < h {
		n = 1
		q = R
		goto a
	}
	S = g - e
	T = R
	goto w
E:
	if uint32(g) < uint32(e+h) {
		goto F
	}
	Q = h
G:
	n = Q
	q = h
	goto a
F:
	Q = g - e
	goto G
x:
	r = 1
	B = y - r
	U = base.B2i32(uint32(r) < uint32(B))
	if uint32(r) < uint32(B) {
		e = e + n
		k = k + r
		K = U
		x = q
		y = B
		goto k
	}
	V = U
	goto y
A:
	X = W
	goto B
D:
	m.StepsLeft = b
	return Y
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aR, aS, aT, aU, aV, aa, aW, aX, l, ab, aY, aZ, a0, a1, a2 int32
	var a3, a4, z, a5, a6, ac, ad, c, a7, A, ae, n, B, o, af, ag int32
	var ah, C, D, ai, E, p, F, a8, aj, G, ak, al, am, q, r, H int32
	var an, ao, ap, aq, a9, ar, as, ba, I, bb, at, s, bc, bd, be, bf int32
	var bg, f, bh, bi, bj, bk, bl, t, g, au, av, aw, bm, bn, bo, bp int32
	var bq, br, bs, J, bt, bu, ax, bv, bw, d, K, bx, by, bz, u, L int32
	var bA, ay, az, bB, bC, N, bD, bE, bF, O, P, Q, bG, R, bH, bI int32
	var bJ, aA, aB, aC, aD, bK, bL, bM, bN, bO, bP, h, bQ, bR, bS, bT int32
	var bU, bV, v, bW, bX, bY, bZ, b0, i, b1, b2, b3, b4, b5, w, j int32
	var aE, aF, aG, b6, b7, b8, b9, ca, cb, cc, S, cd, ce, aH, cf, cg int32
	var e, T, ch, ci, cj, x, U, ck, aI, aJ, cl, cm, V, cn, co, cp int32
	var W, X, Y, cq, Z, cr, cs, ct, aK, aL, aM, aN, cu, cv, cw, cx int32
	var cy, cz, k, cA, cB, cC, aO, cD, cE, aP, cF, cG, cH, cI, cJ, cK int32
	var aQ, cL, cM, cN int32
	_, _ = bH, cr
	y = 0
	aR = m.G1
	if aR == 2 {
		goto l
	}
	l = l0
	ab = y
m:
	aY = m.G1
	if aY == 2 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	ad = y
	c = ab
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	I = l
s:
	bb = m.G1
	at = 0
	if base.B2i32(bb == at)|base.B2i32(z == at) != 0 {
		goto t
	}
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
b:
	cE = m.G1
	if cE == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l = aW
	ab = aX
	goto m
c:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aP
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = I
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = c
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	m.StepsLeft = b
	return
n:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	z = a4
	goto o
p:
	a6 = m.G0
	ac = a6 - 32
	m.G0 = ac
	ad = base.B2i32(21 < l1)
	c = ac
	goto q
r:
	if ad != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	A = 17124752
	ae = 102
	n = l
	B = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(o-91) < 4294967270 {
		goto B
	}
	af = o | 32
C:
	if base.I32_extend8_s(ae) == af {
		goto D
	}
	G = o
	ak = A
	al = n
	am = B
E:
	if base.B2i32(G != 95)&base.B2i32(G&255 != 45) != 0 {
		goto a
	}
	q = ak
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 4294967269 < uint32(H&-33-91) {
		q = r
		goto d
	}
	if 4294967285 < uint32(H-58) {
		q = r
		goto d
	}
	an = H & 255
	if base.B2i32(an != 95)&base.B2i32(an != 45) != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao == 0 {
		goto e
	}
	ap = 1
	aq = am - ap
	if aq != 0 {
		A = r
		ae = ao
		n = al + ap
		B = aq
		goto A
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = 512
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 | ar
	as = l2 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ba | ar
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	I = c + 16
	goto s
B:
	af = o
	goto C
D:
	ag = A
	ah = n
	C = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 1 {
		goto e
	}
	D = 1
	ai = C - D
	E = ah + D
	p = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	F = ag + D
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if uint32(p-91) < 4294967270 {
		goto G
	}
	aj = p | 32
H:
	if a8 == aj {
		ag = F
		ah = E
		C = ai
		goto F
	}
	G = p
	ak = F
	al = E
	am = ai
	goto E
G:
	aj = p
	goto H
t:
	s = 0
	bc = m.G1
	if bc == 2 {
		goto I
	}
	t = 16909437
	g = I
	au = s
	av = s
	aw = s
J:
	bm = m.G1
	if bm == 2 {
		goto K
	}
	J = s
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	d = au
	K = av
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	u = K
	L = aw
P:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(J == ay) != 0 {
		goto Q
	}
	N = g
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	O = t
	P = N
	Q = u
T:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(J == 1) != 0 {
		goto U
	}
f:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
g:
	bT = m.G1
	if bT == 1 {
		aP = 0
		goto c
	}
	goto u
I:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = bh
	g = bl
	au = bi
	av = bj
	aw = bk
	goto J
h:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	goto g
K:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	J = bs
	goto L
M:
	bu = m.G0
	ax = bu - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bv = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	d = ax
	K = base.B2i32(bw == 2)
	goto N
O:
	if K != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	m.StepsLeft = b - 1
	by = Fn5106(m, d+8)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = by
	L = bz
	goto P
Q:
	az = 0
	m.StepsLeft = b - 1
	bB = Fn1023(m, az, u, L, t, g)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aA = t
		aB = g
		aC = u
		aD = az
		goto h
	}
	N = bB
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	bF = *(*int32)(unsafe.Add(a, _consts[15]))
	O = bE
	P = bF
	Q = d + 12
	goto T
U:
	R = 1
	m.StepsLeft = b - 1
	bH = Fn5004(m, O, P, R, Q)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == R {
		aA = O
		aB = P
		aC = Q
		aD = R
		goto h
	}
	goto f
V:
	m.G0 = d + 16
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17124752
	*(*int32)(unsafe.Add(a, uint32(c))) = 21
	goto w
x:
	v = 0
	bW = m.G1
	if bW == 2 {
		goto W
	}
	w = 16896015
	j = c
	aE = v
	aF = v
	aG = v
X:
	b6 = m.G1
	if b6 == 2 {
		goto Y
	}
	S = v
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	e = aE
	T = aF
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	x = T
	U = aG
ad:
	ck = m.G1
	aI = 0
	if base.B2i32(ck == aI)|base.B2i32(S == aI) != 0 {
		goto ae
	}
	V = j
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	W = w
	X = V
	Y = x
ah:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(S == 1) != 0 {
		goto ai
	}
i:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
j:
	aO = 1
	cD = m.G1
	if cD == aO {
		aP = aO
		goto c
	}
	goto b
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = b1
	j = b5
	aE = b2
	aF = b3
	aG = b4
	goto X
k:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto j
Y:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	S = cc
	goto Z
aa:
	ce = m.G0
	aH = ce - 16
	m.G0 = aH
	m.StepsLeft = b - 1
	cf = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = aH
	T = base.B2i32(cg == 2)
	goto ab
ac:
	if T != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	m.StepsLeft = b - 1
	ci = Fn5106(m, e+8)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = ci
	U = cj
	goto ad
ae:
	aJ = 0
	m.StepsLeft = b - 1
	cl = Fn1023(m, aJ, x, U, w, j)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aK = w
		aL = j
		aM = x
		aN = aJ
		goto k
	}
	V = cl
	goto af
ag:
	co = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	W = co
	X = cp
	Y = e + 12
	goto ah
ai:
	Z = 1
	m.StepsLeft = b - 1
	cr = Fn5004(m, W, X, Z, Y)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == Z {
		aK = W
		aL = X
		aM = Y
		aN = Z
		goto k
	}
	goto i
aj:
	m.G0 = e + 16
	goto j
y:
	m.G0 = c + 32
	goto z
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, z, A, B, C, D, c, E, F, G, H, I, J, K, L, N int32
	var O, P, h, f, n, o, p, q, g, i, j, k, s, Q, R, S int32
	var T, U, V, W, t, X, Y, l, Z, u, aa, ab, b, ac, v, w int32
	var ad, ae, x, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var y, ap, aq, ar, as, at, au, av, aw int64
	r = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	h = l0
	f = l1
	n = l2
	o = l3
	p = l4
	q = l5
	g = l6
	i = l7
	j = l8
	k = l9
	s = r
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	t = r
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	l = s
f:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	b = l
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 44
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = E
	f = F
	n = G
	o = H
	p = I
	q = J
	g = K
	i = L
	j = N
	k = O
	s = P
	goto b
j:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 44
	m.StepsLeft = e
	return 0
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	t = W
	goto d
e:
	Y = *(*int32)(unsafe.Add(a, uint32(h+172)))
	l = Y
	goto f
g:
	m.StepsLeft = e - 1
	aa = Fn2626(m, l, 32, 92)
	a = m.M
	e = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	b = aa
	goto h
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aq
	*(*uint8)(unsafe.Add(a, uint32(b+40))) = uint8(base.B2i32(n == 150))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = p
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	v = h + 176
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	x = ae & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = ad<<15 | x
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = at
	au = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+84))) = aw
	if f != 0 {
		goto k
	}
l:
	m.StepsLeft = e
	return b
k:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x | af&-32768
	goto l
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, f, g, h int32
	var p, u, v, ah, ai, aj, ak, al, am, an, q, ao, ap, w, x, aq int32
	var y, z, d, j, ar, A, B, as, C, D, at, au, k, l, n, av int32
	var E, aw, ax, b, ay, r, F, G, H, I, J, K, L, az, N, aA int32
	var aB, s, t, O, aC, aD, P, aE, Q, aF, R, S, T, U, aG, aH int32
	var aI, aJ, aK, aL, i, aM, aN, aO int32
	var V, aP, aQ, aR int64
	o = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	f = l0
	g = l1
	h = l2
	p = l3
	u = o
	v = o
c:
	ah = m.G1
	if ah == 2 {
		goto d
	}
	q = o
e:
	ao = m.G1
	if ao == 0 {
		goto f
	}
	d = u
	j = v
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	k = g
	l = p
	n = j
i:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(q == E) != 0 {
		goto j
	}
	b = k
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	s = b
	t = l
	O = n
m:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	Q = f
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ab
	g = ac
	h = ad
	p = ae
	u = ag
	v = af
	goto c
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = U
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 24
	m.StepsLeft = c
	return 0
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	w = ap & 32512
	if w == 19968 {
		goto q
	}
	y = g
	z = w
r:
	d = y
	j = base.B2i32(z != 11008)
	goto g
q:
	x = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	y = x
	z = aq & 32512
	goto r
h:
	if j != 0 {
		s = g
		t = p
		O = j
		goto m
	}
	A = d + 32
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto s
	}
	C = d
t:
	D = d + 28
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(f+172)))
	k = au
	l = A
	n = C
	goto i
s:
	as = *(*int32)(unsafe.Add(a, uint32(B+28)))
	C = as
	goto t
j:
	m.StepsLeft = c - 1
	aw = Fn2626(m, k, 43, 36)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		R = k
		S = l
		T = n
		U = 0
		goto a
	}
	b = aw
	goto k
l:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = V
	*(*int64)(unsafe.Add(a, uint32(b+12))) = V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	r = 12
	F = h + r
	aP = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b+r))) = aP
	G = 4
	H = h + G
	aQ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = aQ
	I = f + 176
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J + K
	L = 32
	*(*int32)(unsafe.Add(a, uint32(b+L))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	N = 28
	*(*int32)(unsafe.Add(a, uint32(b+N))) = K
	*(*int32)(unsafe.Add(a, uint32(n+L))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	*(*int32)(unsafe.Add(a, uint32(b+20))) = J
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&32767 | az<<15
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aB+N))) = b
	aR = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(d+r))) = aR
	m.StepsLeft = c
	return d
n:
	m.StepsLeft = c - 1
	aD = Fn3725(m, f, s, h, t)
	a = m.M
	c = m.StepsLeft
	P = 1
	aE = m.G1
	if aE == P {
		R = s
		S = t
		T = O
		U = P
		goto a
	}
	Q = aD
	goto o
p:
	m.StepsLeft = c
	return Q
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, G, H, I, J, K, c, L, N, O, P, Q, R, S, T, d int32
	var h, k, l, s, t, u, v, U, V, W, X, Y, Z, aa, w, ab int32
	var ac, x, ad, ae, af, ag, ah, ai, n, p, i, o, q, aj, y, ak int32
	var al, b, am, z, A, B, C, an, r, ao, D, E, ap, aq, ar, as int32
	var at, au, av, e, aw, ax, ay int32
	var F, az, aA, j int64
	g = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	d = l0
	h = l1
	k = l2
	l = l3
	s = g
	t = g
	u = g
	v = g
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	w = g
d:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto e
	}
	x = base.B2i32(0 < k)
f:
	if ab|x|l != 0 {
		goto g
	}
	E = h
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = L
	h = N
	k = O
	l = P
	s = T
	t = Q
	u = R
	v = S
	goto b
j:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
	m.StepsLeft = f
	return 0
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aa
	goto d
e:
	x = g
	goto f
g:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	n = h
	p = s
	i = t
	o = u
	q = v
l:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(w == y) != 0 {
		goto m
	}
	b = n
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	r = b
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
s:
	E = r
	goto h
k:
	if h != 0 {
		r = h
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+48)))
	af = *(*int32)(unsafe.Add(a, uint32(d+40)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+116)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+172)))
	n = ai
	p = af
	i = ah
	o = ag
	q = ae
	goto l
m:
	m.StepsLeft = f - 1
	ak = Fn2626(m, n, 71, 68)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	b = ak
	goto n
o:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int64)(unsafe.Add(a, uint32(b+12))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18176
	z = b + 12
	az = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(z))) = az
	A = b + 4
	aA = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(A))) = aA
	B = d + 176
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an&32767 | i<<15
	*(*int32)(unsafe.Add(a, uint32(b+20))) = C
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = j
	*(*int64)(unsafe.Add(a, uint32(b+32))) = j
	*(*int64)(unsafe.Add(a, uint32(b+40))) = j
	*(*int64)(unsafe.Add(a, uint32(b+48))) = j
	*(*int64)(unsafe.Add(a, uint32(b+56))) = j
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p - o
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q - o
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	goto p
r:
	if l != 0 {
		goto t
	}
	D = k
u:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = D
	goto s
t:
	D = 1
	goto u
i:
	m.StepsLeft = f
	return E
}
func Fn3852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aS, aT, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var g, ab, h, ac, ad, t, i, j, k, a6, a7, a8, a9, ba, bb, bc int32
	var q, bd, ae, af, L, r, be, N, ag, ah, bf, u, O, f, bg, ai int32
	var aj, bh, bi, bj, bk, bl, ak, bm, bn, v, al, bo, bp, bq, br, bs int32
	var bt, bu, am, bv, bw, P, bx, an, by, bz, ao, bA, bB, bC, bD, bE int32
	var bF, bG, ap, bH, bI, bJ, aq, bK, l, bL, ar, bM, as, at, au, n int32
	var av, s, aw, ax, bN, ay, bO, Q, bP, bQ, bR, w, o, p, bS, az int32
	var bT, bU, bV, bW, bX, x, bY, bZ, b0, b1, y, R, S, aA, b2, b3 int32
	var b4, b5, b6, b7, b8, aB, b9, ca, T, cb, aC, cc, cd, aD, ce, cf int32
	var cg, ch, ci, cj, ck, z, cl, cm, cn, aE, aF, co, A, cp, cq, cr int32
	var cs, aG, B, aH, aI, aJ, aK, aL, U, V, C, W, X, Y, Z, ct int32
	var aa, aM, aN, aO, aP, aQ, aR, cu, cv, cw, cx, D, E, F, G, H int32
	var I, J, K, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	_ = cq
	c = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	g = l0
	ab = c
	h = c
	ac = c
	ad = c
	t = c
	i = c
	j = c
	k = c
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = c
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	L = ab
	r = ad
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	u = L
	O = ac
	f = t
l:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto m
	}
	l = O
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	at = u
	au = i
p:
	n = at
	av = h
	s = au
	aw = j
	ax = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto r
	}
	w = av
	o = aw
	p = ax
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = w
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aJ = n
	aK = A
	aL = s
y:
	U = aJ
	V = aK
	C = l
	W = f
	X = aL
	Y = o
	Z = p
b:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	aa = U
	aM = V
	aN = C
	aO = W
	aP = X
	aQ = Y
	aR = Z
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 36
	aW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = aX
	ab = aY
	h = a5
	ac = aZ
	ad = a0
	t = a1
	i = a2
	j = a3
	k = a4
	goto f
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 36
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	ae = m.G0
	af = ae - 16
	m.G0 = af
	L = ae
	r = af
	goto j
k:
	if g == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = base.B2i32(N != 2)
	if N != 2 {
		aa = N
		aM = h
		aN = ag
		aO = t
		aP = i
		aQ = j
		aR = k
		goto A
	}
	ah = g + 8
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = bf
	O = ag
	f = ah
	goto l
G:
	U = L
	V = h
	C = 2
	W = t
	X = i
	Y = j
	Z = k
	goto b
m:
	aj = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	v = u
	al = aj
I:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	am = aj
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	P = al
M:
	bx = m.G1
	an = 0
	if base.B2i32(bx == an)|base.B2i32(am == an) != 0 {
		goto N
	}
	ao = v
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		D = u
		E = h
		F = O
		G = f
		H = i
		I = j
		J = k
		K = 0
		goto a
	}
	l = aq
	goto n
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bm
	al = bn
	goto I
Q:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	aq = 0
	goto c
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	am = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	P = bw
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn169(m, P, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	ao = by
	goto O
P:
	aq = ao
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = base.B2i32(ar <= 0)
	if ar <= 0 {
		U = bM
		V = h
		C = l
		W = f
		X = i
		Y = j
		Z = k
		goto b
	}
	as = 0
	at = as
	au = as
	goto p
r:
	ay = 4
	bO = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(Q+ay)))
	w = bR
	o = bP
	p = bQ
	goto s
t:
	az = 0
	bT = m.G1
	if bT == 2 {
		goto R
	}
	y = o
	R = p
	S = w
	aA = az
S:
	b2 = m.G1
	if b2 == 2 {
		goto T
	}
	aB = az
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	T = aA
W:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(aB == aC) != 0 {
		goto X
	}
	aD = y
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	co = m.G1
	if co == aF {
		D = n
		E = w
		F = l
		G = f
		H = s
		I = o
		J = p
		K = aF
		goto a
	}
	A = aE
	goto u
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bY
	R = bZ
	S = b0
	aA = b1
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aE = 0
	goto d
T:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aB = b8
	goto U
V:
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	T = ca
	goto W
X:
	m.StepsLeft = b - 1
	cc = Fn3998(m, T, y, R, S)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aa
	}
	aD = cc
	goto Y
Z:
	aE = aD
	goto d
v:
	m.StepsLeft = b - 1
	cq = Fn183(m, l, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		D = n
		E = A
		F = l
		G = f
		H = s
		I = o
		J = p
		K = 2
		goto a
	}
	goto w
x:
	aG = n + 4
	B = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = base.B2i32(B < aH)
	if B < aH {
		n = aG
		av = aI
		s = B
		aw = o
		ax = p
		goto q
	}
	aJ = aG
	aK = aI
	aL = B
	goto y
z:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	goto C
D:
	m.StepsLeft = b - 1
	Fn1035(m, 16798146, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		D = aa
		E = aM
		F = aN
		G = aO
		H = aP
		I = aQ
		J = aR
		K = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, e, g, o int32
	var C, D, E, am, an, ao, ap, aq, ar, as, F, at, G, p, q, au int32
	var av, aw, l, h, H, r, ax, I, J, ay, K, az, L, N, s, O int32
	var aA, P, Q, t, c, R, u, aB, aC, n, aD, v, aE, w, aF, S int32
	var T, aG, aH, x, aI, aJ, y, z, A, U, V, W, i, j, aK, X int32
	var Y, Z, aL, B, aM, aN, aa, aO, aP, aQ, aR, aS, aT, aU, f, aV int32
	var aW, aX int32
	k = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = l0
	g = l1
	o = l2
	C = k
	D = k
	E = k
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	F = k
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	p = C
	q = D
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	P = p
	Q = q
	t = E
m:
	c = e
	R = P
	u = Q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto o
	}
	n = R
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	w = n
r:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(F == S) != 0 {
		goto s
	}
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	x = w
b:
	aI = m.G1
	if aI == 0 {
		goto v
	}
	V = c
	W = x
w:
	i = V
	j = W
a:
	aK = m.G1
	if aK != 0 {
		goto x
	}
	X = 0
y:
	Y = i
	Z = X
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	B = Y
c:
	aM = m.G1
	if aM == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = ag
	g = ah
	o = ai
	C = aj
	D = ak
	E = al
	goto g
C:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = T
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return 0
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	F = as
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(e+20)))
	p = base.B2i32(G == 0)
	q = G
	goto k
l:
	if p != 0 {
		goto d
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e+8))))
	if uint32(av) < 10 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, _consts[62]))
	l = aw + 12
	h = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != g {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	B = ay & -2
	goto c
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e+18))))
	O = base.B2i32(s == 65535)
	if s == 65535 {
		i = e
		j = O
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[62]))
	P = O
	Q = s
	t = aA
	goto m
F:
	i = L
	j = l
	goto a
e:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	L = az + K<<4
	N = L - 16
	if N != 0 {
		h = N
		goto D
	}
	goto F
E:
	if uint32(g) < uint32(H) {
		goto G
	}
	I = h + 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		K = J
		goto e
	}
	i = I
	j = l
	goto a
G:
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = base.B2i32(r == 0)
	if r == 0 {
		i = ax
		j = l
		goto a
	}
	K = r
	goto e
o:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = base.B2i32(aC != g)
	goto p
q:
	if n != 0 {
		x = n
		goto b
	}
	v = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	switch aE {
	case 0, 3:
		Y = c
		Z = v
		goto z
	case 1:
		B = c
		goto c
	case 2, 4:
	default:
		x = v
		goto b
	}
	w = v
	goto r
s:
	T = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16817110, T)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto C
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	y = 65535
	z = aJ + u&y*24
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+18))))
	U = base.B2i32(A != y)
	if A != y {
		c = z
		R = U
		u = A
		goto n
	}
	V = z
	W = U
	goto w
x:
	X = j
	goto y
A:
	m.StepsLeft = b
	return Z
B:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(B+8))))
	aa = 1
	aO = aN - aa
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aO)
	m.StepsLeft = b
	return aa
}
func Fn3948(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, c, ag, ah, ai int32
	var aj, bF, bG, bH, bI, bJ, bK, bL, K, bM, ak, al, am, an, w, x int32
	var y, L, ao, bN, ap, aq, ar, as, bO, at, au, av, aw, ax, bP, ay int32
	var j, k, N, l, bQ, O, bR, az, bS, bT, z, aA, aB, aC, e, bU int32
	var bV, bW, bX, A, aD, B, aE, bY, aF, aG, aH, bZ, C, P, Q, b0 int32
	var aI, aJ, b1, b2, b3, b4, b5, aK, b6, b7, h, aL, b8, b9, ca, cb int32
	var cc, cd, ce, D, cf, E, cg, ch, ci, n, cj, aM, ck, cl, o, cm int32
	var R, S, cn, aN, co, cp, aO, aP, cq, cr, cs, T, U, V, ct, cu int32
	var cv, cw, cx, cy, aQ, cz, cA, cB, aR, cC, W, cD, X, cE, cF, aS int32
	var cG, d, cH, aT, aU, aV, cI, aW, cJ, aX, p, cK, q, Y, r, cL int32
	var Z, cM, aY, cN, cO, F, aZ, a0, a1, f, cP, cQ, cR, cS, G, a2 int32
	var H, a3, cT, a4, a5, a6, cU, cV, a7, I, a8, a9, s, ba, aa, bb int32
	var bc, ab, bd, cW, be, J, bf, bg, t, bh, ac, bi, bj, ad, bk, cX int32
	var bl, bm, u, bn, ae, bo, bp, af, bq, cY, cZ, br, c0, bs, bt, bu int32
	var c1, c2, c3, c4, c5, c6, v, c7, c8, c9 int32
	var da, db int64
	g = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	c = l0
	ag = g
	ah = g
	ai = g
	aj = g
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	K = g
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	w = ag
	x = ah
	y = ai
	L = aj
	ao = g
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	C = w
	P = x
	Q = L
u:
	b0 = m.G1
	aI = 0
	if base.B2i32(b0 == aI)|base.B2i32(K == aI) != 0 {
		goto v
	}
	W = P
w:
	cD = m.G1
	if cD != 0 {
		goto x
	}
	X = Q - 1
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(K == 1) != 0 {
		goto z
	}
	d = C
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
i:
	cY = m.G1
	if cY == 0 {
		goto C
	}
j:
	m.StepsLeft = b
	return
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bA
	ag = bE
	ah = bB
	ai = bC
	aj = bD
	goto o
k:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bu
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	m.StepsLeft = b
	return
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	K = bL
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c+24)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != int32(1)<<(uint(al)%32) {
		goto j
	}
	am = c + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	w = ak
	x = an
	y = al
	L = base.B2i32(uint32(an) < 4)
	ao = am
	goto s
t:
	if L == 0 {
		goto D
	}
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if as == ar {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y<<3)+uint32(_consts[63])))
	at = bO << 2
	if at == 0 {
		goto l
	}
	base.MemoryFill(m, as, int32(0), at)
l:
	au = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if uint32(au) < uint32(av) {
		goto F
	}
G:
	goto i
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = bZ
	P = aq
	Q = ap
	goto u
D:
	ap = x << 1
	aq = x << 2
	if base.B2i32(uint32(ap) <= uint32(w))&base.B2i32(uint32(w) < uint32(aq)) == 0 {
		goto H
	}
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ax = c + 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = c + 16
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	k = 0
	N = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = aw + N*12
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bQ != -1 {
		goto J
	}
	aG = k
K:
	aH = N + 1
	if aH != av {
		k = aG
		N = aH
		goto I
	}
	goto G
J:
	O = aw + k*12
	if l != O {
		goto L
	}
M:
	if j == 0 {
		goto a
	}
	az = -1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	z = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = aA
	aC = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aB & int32(int64(az<<(uint(bS)%32))^int64(az))
	switch bT {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z+e<<2)))
	A = bX
c:
	if 2 <= uint32(A) {
		goto R
	}
	B = k + 2
	switch bP {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = B
a:
	aE = c + 12
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + aF
	aG = k + aF
	goto K
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bR
	da = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(O))) = da
	goto M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(z+e<<2)))
	A = bW
	goto c
P:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(z+e<<1))))
	A = bV
	goto c
O:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	A = bU
	goto c
R:
	aD = int32(uint32(aC) >> 11)
	aB = aD + e*5 + 1
	aC = aD
	goto N
U:
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = B
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(j+e<<1))) = uint16(B)
	goto a
S:
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(B)
	goto a
v:
	aJ = 0
	b1 = m.G1
	if b1 == 2 {
		goto V
	}
	h = 32
	aL = aJ
W:
	b8 = m.G1
	if b8 == 2 {
		goto X
	}
	D = aJ
Y:
	cf = m.G1
	if cf != 0 {
		goto Z
	}
	E = base.B2i32(h < 0)
aa:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	n = E
ac:
	cj = m.G1
	aM = 0
	if base.B2i32(cj == aM)|base.B2i32(D == aM) != 0 {
		goto ad
	}
	o = h
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	R = o
	S = n
ag:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(D == 1) != 0 {
		goto ah
	}
ai:
	cp = m.G1
	if cp == 0 {
		goto aj
	}
	aO = R
	aP = S
ak:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(D == 2) != 0 {
		goto al
	}
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cC = m.G1
	if cC == 1 {
		bs = P
		bt = y
		bu = 0
		goto k
	}
	W = aR
	goto w
V:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	h = b6
	aL = b7
	goto W
d:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = V
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = T
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = U
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aR = 0
	goto m
X:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	D = ce
	goto Y
Z:
	E = aL
	goto aa
ab:
	if E != 0 {
		R = h
		S = E
		goto ag
	}
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+552)))
	n = ci
	goto ac
ad:
	m.StepsLeft = b - 1
	ck = Fn1430(m, n, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		T = h
		U = n
		V = 0
		goto d
	}
	o = ck
	goto ae
af:
	if o == 0 {
		aO = o
		aP = n
		goto ak
	}
	aR = o
	goto m
ah:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aN = 1
	co = m.G1
	if co == aN {
		T = R
		U = S
		V = aN
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		T = aO
		U = aP
		V = 2
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	X = y
	goto y
z:
	m.StepsLeft = b - 1
	cF = Fn3934(m, W, C, X)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		bs = W
		bt = X
		bu = aS
		goto k
	}
	d = cF
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if uint32(aT) < uint32(aU) {
		goto ao
	}
ap:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cU)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(cV)
	a7 = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	if I == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a8 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn6053(m, I)
	a = m.M
	b = m.StepsLeft
e:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cW
	be = c + 28
	J = *(*int32)(unsafe.Add(a, uint32(be)))
	if J == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	if bf != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn6053(m, J)
	a = m.M
	b = m.StepsLeft
f:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(be))) = cX
	if d == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	if bl != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
g:
	goto i
ao:
	aV = 28
	cI = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	aW = d + 2
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = d + 16
	p = *(*int32)(unsafe.Add(a, uint32(aX)))
	cK = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	q = 0
	Y = aT
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = cI + Y*12
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if cL != -1 {
		goto au
	}
	a5 = q
av:
	a6 = Y + 1
	if a6 != aU {
		q = a5
		Y = a6
		goto at
	}
	goto ap
au:
	Z = cK + q*12
	if r != Z {
		goto aw
	}
ax:
	if p == 0 {
		goto b
	}
	aY = -1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	F = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = aZ
	a1 = aZ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = a0 & int32(int64(aY<<(uint(cN)%32))^int64(aY))
	switch cO {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = cS
h:
	if 2 <= uint32(G) {
		goto aC
	}
	H = q + 2
	switch cJ {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = H
b:
	a3 = d + 12
	cT = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cT + a4
	a5 = q + a4
	goto av
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cM
	db = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = db
	goto ax
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = cR
	goto h
aA:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(F+f<<1))))
	G = cQ
	goto h
az:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	G = cP
	goto h
aC:
	a2 = int32(uint32(a1) >> 11)
	a0 = a2 + f*5 + 1
	a1 = a2
	goto ay
aF:
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = H
	goto b
aE:
	*(*uint16)(unsafe.Add(a, uint32(p+f<<1))) = uint16(H)
	goto b
aD:
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	goto b
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+552)))
	m.StepsLeft = b - 1
	s = Fn6057(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, I)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto e
	}
	ba = a9 + 4
	aa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(aa) < uint32(s) {
		goto aG
	}
	bb = s
aH:
	*(*int32)(unsafe.Add(a, uint32(ba))) = aa - bb
	bc = a9 + 632
	ab = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(ab) < uint32(s) {
		goto aI
	}
	bd = s
aJ:
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab - bd
	goto e
aG:
	bb = aa
	goto aH
aI:
	bd = ab
	goto aJ
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(bf+552)))
	m.StepsLeft = b - 1
	t = Fn6057(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, J)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto f
	}
	bh = bg + 4
	ac = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(ac) < uint32(t) {
		goto aK
	}
	bi = t
aL:
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac - bi
	bj = bg + 632
	ad = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(ad) < uint32(t) {
		goto aM
	}
	bk = t
aN:
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad - bk
	goto f
aK:
	bi = ac
	goto aL
aM:
	bk = ad
	goto aN
as:
	bm = *(*int32)(unsafe.Add(a, uint32(bl+552)))
	m.StepsLeft = b - 1
	u = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto g
	}
	bn = bm + 4
	ae = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(ae) < uint32(u) {
		goto aO
	}
	bo = u
aP:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae - bo
	bp = bm + 632
	af = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(af) < uint32(u) {
		goto aQ
	}
	bq = u
aR:
	*(*int32)(unsafe.Add(a, uint32(bp))) = af - bq
	goto g
aO:
	bo = ae
	goto aP
aQ:
	bq = af
	goto aR
C:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = cZ
	br = c + 4
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 + 1
	goto j
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, J, K, L, f, N, O, P, Q, c, g, o, t, R int32
	var S, T, U, V, W, X, p, Y, Z, aa, h, ab, u, ac, ad, i int32
	var ae, v, af, ag, w, q, x, y, z, ah, ai, r, j, d, A, aj int32
	var B, C, D, e, ak, al, am, an, k, E, l, F, G, ao, ap, aq int32
	var ar, as, at, n, au, av, aw int32
	s = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	g = l1
	o = l2
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	p = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = t
h:
	ab = m.G1
	u = 0
	if base.B2i32(ab == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	i = h
j:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = N
	g = O
	o = P
	t = Q
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 16
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	p = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	h = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		F = h
		G = 0
		goto b
	}
	i = ac
	goto j
k:
	m.StepsLeft = b - 1
	Fn3948(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	af = m.G1
	if af == v {
		F = i
		G = v
		goto b
	}
	goto l
m:
	w = c + 24
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = q + x
	y = 12
	z = c + y
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ah + x
	ai = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = ai + q*y
	if i != -1 {
		goto o
	}
	j = 0
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r+8))) = o
	*(*int32)(unsafe.Add(a, uint32(r+4))) = g
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d != 0 {
		goto q
	}
r:
	goto n
o:
	j = i
	goto p
q:
	A = -1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = j
	D = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = C & int32(int64(A<<(uint(aj)%32))^int64(A))
	switch B {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+e<<2)))
	k = an
a:
	if 2 <= uint32(k) {
		goto w
	}
	l = q + 2
	switch B {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+e<<2))) = l
	goto r
v:
	am = *(*int32)(unsafe.Add(a, uint32(d+e<<2)))
	k = am
	goto a
u:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+e<<1))))
	k = al
	goto a
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	k = ak
	goto a
w:
	E = int32(uint32(D) >> 11)
	C = E + e*5 + 1
	D = E
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(d+e<<2))) = l
	m.StepsLeft = b
	return
y:
	*(*uint16)(unsafe.Add(a, uint32(d+e<<1))) = uint16(l)
	m.StepsLeft = b
	return
x:
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(l)
	m.StepsLeft = b
	return
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, an, ao, ap, aq, ar, h, as, at, au, av, aw, ax, e, t, c int32
	var i, Q, n, ay, az, aA, aB, aC, aD, aE, o, aF, R, p, S, q int32
	var T, U, V, aG, u, aH, aI, W, j, aJ, D, E, F, aK, X, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, G int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, H, a7, r, a8, a9, ab int32
	var ba, ac, bb, ad, ae, bc, bd, be, bf, bg, af, bh, bi, bj, bk, bl int32
	var I, bm, ag, d, k, g, bn, bo, bp, v, bq, br, ah, bs, s, bt int32
	var ai, aj, bu, J, ak, al, bv, am, w, K, bw, L, N, bx, by, O int32
	var bz, P, bA, bB, bC, x, y, z, A, B, bD, bE, bF, bG, bH, bI int32
	var l, bJ, bK, bL int32
	C = 0
	an = m.G1
	if an == 2 {
		goto j
	}
	e = l0
	t = l1
	c = l2
	i = l3
	Q = C
	n = C
k:
	ay = m.G1
	if ay == 2 {
		goto l
	}
	o = C
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	u = Q
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	E = u
	F = n
q:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(o == X) != 0 {
		goto r
	}
	ag = c
s:
	d = ag
	k = E
	g = F
a:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	v = k
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	s = g
w:
	bt = m.G1
	if bt == 0 {
		goto x
	}
	w = e
	K = v
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	N = w
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	O = N
f:
	bz = m.G1
	if bz != 0 {
		goto D
	}
	P = base.B2i32(i == 0)
E:
	bA = m.G1
	if bA == 0 {
		goto F
	}
G:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 3) != 0 {
		goto H
	}
b:
	m.StepsLeft = b
	return
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = as
	t = ax
	c = at
	i = au
	Q = av
	n = aw
	goto k
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = B
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = b
	return
l:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	o = aE
	goto m
n:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
d:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S != 0 {
		goto I
	}
J:
	V = 0
K:
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	u = base.B2i32(V != aG)
	goto o
g:
	switch c {
	case 0:
		p = 17863916
		goto d
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if c&1 != 0 {
		goto N
	}
	R = 17865128
O:
	p = R
	goto d
M:
	p = 17863912
	goto d
L:
	p = 17863908
	goto d
N:
	R = 17863836
	goto O
I:
	q = S
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(q&3 == 0)&base.B2i32(T&8223 == 8194) != 0 {
		goto Q
	}
	if T&31 != 28 {
		V = q
		goto K
	}
Q:
	U = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if U != 0 {
		q = U
		goto P
	}
	goto J
p:
	if u != 0 {
		d = c
		k = u
		g = n
		goto a
	}
	aI = base.B2i32(c == 0)
	if c == 0 {
		d = c
		k = aI
		g = n
		goto a
	}
	W = c & 3
	if W != 0 {
		d = c
		k = W
		g = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = base.B2i32(j&31 == 27)
	if j&31 == 27 {
		d = c
		k = aJ
		g = j
		goto a
	}
	D = j & 2048
	if D != 0 {
		d = c
		k = D
		g = j
		goto a
	}
	E = D
	F = j
	goto q
r:
	Y = 0
	aL = m.G1
	if aL == 2 {
		goto R
	}
	f = c
S:
	aS = m.G1
	if aS == 2 {
		goto T
	}
	G = Y
U:
	aZ = m.G1
	if aZ == 0 {
		goto V
	}
	Z = Y
W:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
Y:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(G == aa) != 0 {
		goto Z
	}
	H = f
aa:
	a7 = m.G1
	if a7 == 0 {
		goto ab
	}
	r = H
h:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
	ac = r
ad:
	bb = m.G1
	if bb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G1
	if bm == 1 {
		x = e
		y = c
		z = E
		A = F
		B = 0
		goto c
	}
	ag = I
	goto s
R:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto S
i:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + af
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + af
	I = 0
	goto e
T:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = aY
	goto U
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	Z = a0 & 4
	goto W
X:
	if Z != 0 {
		r = f
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a2 != a3 {
		r = f
		goto h
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	a5 = Fn3979(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ad = f
		ae = 0
		goto i
	}
	H = a5
	goto aa
ab:
	I = H
	goto e
ac:
	m.StepsLeft = b - 1
	a9 = Fn4026(m, r)
	a = m.M
	b = m.StepsLeft
	ab = 1
	ba = m.G1
	if ba == ab {
		ad = r
		ae = ab
		goto i
	}
	ac = a9
	goto ad
ae:
	I = ac
	goto e
t:
	bo = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	v = bp
	goto u
v:
	m.StepsLeft = b - 1
	br = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bs = m.G1
	if bs == ah {
		x = e
		y = d
		z = v
		A = g
		B = ah
		goto c
	}
	s = br
	goto w
x:
	ai = e + 24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	bu = *(*int32)(unsafe.Add(a, uint32(e+28)))
	J = bu + aj*12
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d
	if s != -1 {
		goto af
	}
	ak = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	al = e + 12
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bv + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	w = base.B2i32(d == 0)
	K = am
	goto y
af:
	ak = s
	goto ag
z:
	if w != 0 {
		O = w
		goto f
	}
	L = d & 3
	if L != 0 {
		O = L
		goto f
	}
	N = L
	goto A
B:
	m.StepsLeft = b - 1
	Fn1499(m, t, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		x = N
		y = d
		z = K
		A = s
		B = 2
		goto c
	}
	goto C
D:
	P = O
	goto E
F:
	if P != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn1499(m, t, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		x = P
		y = d
		z = K
		A = s
		B = 3
		goto c
	}
	goto b
	goto b
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, a2, a3, a4, a5, a6, o, a7, a8, a9, ba, bb, e, T, z, at int32
	var h, bc, bd, be, bf, bg, bh, bi, g, bj, bk, A, au, av, U, B int32
	var bl, aw, bm, bn, p, bo, bp, C, bq, ax, q, ay, r, az, aA, aB int32
	var D, br, bs, aC, bt, aD, c, E, bu, s, bv, bw, bx, by, bz, t int32
	var bA, bB, bC, bD, bE, d, aE, F, aF, G, bF, bG, bH, bI, bJ, bK int32
	var bL, V, bM, W, bN, X, aG, H, Y, bO, Z, aa, bP, aH, bQ, u int32
	var I, J, K, bR, aI, bS, bT, ab, bU, ac, ad, ae, af, bV, bW, aJ int32
	var bX, aK, v, bY, aL, aM, aN, aO, aP, bZ, b0, b1, b2, b3, b4, w int32
	var b5, b6, b7, aQ, b8, L, b9, ag, ca, cb, cc, cd, ce, ah, cf, cg int32
	var ch, f, ai, N, ci, cj, ck, cl, cm, cn, co, O, cp, aj, cq, ak int32
	var aR, aS, aT, cr, cs, aU, ct, cu, aV, cv, cw, cx, cy, cz, al, cA int32
	var cB, cC, cD, cE, cF, am, cG, cH, cI, aW, cJ, aX, cK, aY, aZ, P int32
	var an, ao, cL, ap, a0, aq, cM, Q, ar, as, cN, cO, cP, R, cQ, cR int32
	var cS, a1, x, cT, i, j, k, l, n, cU, cV, cW, cX, cY, cZ, y int32
	var c0, c1, c2 int32
	S = 0
	a2 = m.G1
	if a2 == 2 {
		goto m
	}
	e = l0
	T = l1
	z = l2
	at = S
	h = S
n:
	bc = m.G1
	if bc == 2 {
		goto o
	}
	g = S
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	U = T
	B = at
r:
	bl = m.G1
	aw = 0
	if base.B2i32(bl == aw)|base.B2i32(g == aw) != 0 {
		goto s
	}
	p = U
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	C = z
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	D = C
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	aD = e
z:
	c = aD
	E = D
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	L = p
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	aX = L
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	P = aX
	an = E
	ao = h
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	Q = P
	ar = an
	as = ao
I:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	R = c
K:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	a1 = R
M:
	x = a1
b:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = a7
	T = bb
	z = a8
	at = a9
	h = ba
	goto n
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	m.StepsLeft = b
	return 0
o:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto p
q:
	bk = m.G0
	A = bk - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	au = 1
	av = z<<(uint(au)%32) | au
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = av
	U = av
	B = A
	goto r
s:
	m.StepsLeft = b - 1
	bm = Fn171(m, 2, B)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		i = e
		j = U
		k = z
		l = h
		n = 0
		goto a
	}
	p = bm
	goto t
u:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	C = base.B2i32(bp&8 == 0)
	goto v
w:
	if C != 0 {
		c = e
		E = C
		goto A
	}
	if e == 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	q = e + 4
c:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != 0 {
		goto O
	}
P:
	aB = 0
Q:
	D = aB
	goto x
h:
	switch e {
	case 0:
		q = 17863916
		goto c
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if e&1 != 0 {
		goto T
	}
	ax = 17865128
U:
	q = ax
	goto c
S:
	q = 17863912
	goto c
R:
	q = 17863908
	goto c
T:
	ax = 17863836
	goto U
O:
	r = ay
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(r&3 == 0)&base.B2i32(az&8223 == 8194) != 0 {
		goto W
	}
	if az&31 != 28 {
		aB = r
		goto Q
	}
W:
	aA = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aA != 0 {
		r = aA
		goto V
	}
	goto P
y:
	m.StepsLeft = b - 1
	bs = Fn4012(m, D, e)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bt = m.G1
	if bt == aC {
		i = e
		j = p
		k = D
		l = h
		n = aC
		goto a
	}
	aD = bs
	goto z
B:
	s = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	d = p
	aE = s
	F = s
	aF = s
	G = s
Y:
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	V = s
aa:
	bM = m.G1
	if bM != 0 {
		goto ab
	}
	W = base.B2i32(d == 0)
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	H = W
	Y = aF
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	u = H
	I = F
	J = Y
	K = G
ag:
	bR = m.G1
	aI = 0
	if base.B2i32(bR == aI)|base.B2i32(V == aI) != 0 {
		goto ah
	}
	ab = I
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
ak:
	ac = u
	ad = ab
	ae = J
	af = K
i:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(V == 1) != 0 {
		goto al
	}
	aK = d
am:
	v = aK
d:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b8 = m.G1
	if b8 == 1 {
		i = c
		j = p
		k = E
		l = h
		n = 2
		goto a
	}
	L = aQ
	goto C
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bA
	aE = bB
	F = bE
	aF = bC
	G = bD
	goto Y
k:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aO
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aQ = 0
	goto j
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	V = bL
	goto aa
ab:
	W = aE
	goto ac
ad:
	if W != 0 {
		v = d
		goto d
	}
	if d&3 != 0 {
		v = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&31 == 27 {
		v = d
		goto d
	}
	aG = X & 2048
	if aG != 0 {
		v = d
		goto d
	}
	H = X & 16789504
	Y = aG
	goto ae
af:
	if H != 0 {
		ac = H
		ad = F
		ae = Y
		af = G
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aa = d + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bP <= Z {
		ac = Z
		ad = F
		ae = aa
		af = G
		goto i
	}
	aH = d + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = Z
	I = bQ
	J = aa
	K = aH
	goto ag
ah:
	m.StepsLeft = b - 1
	bS = Fn1546(m, I, u, 4)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aL = u
		aM = I
		aN = J
		aO = K
		aP = 0
		goto k
	}
	ab = bS
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	goto ak
al:
	m.StepsLeft = b - 1
	bW = Fn2812(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		aL = ac
		aM = ad
		aN = ae
		aO = af
		aP = aJ
		goto k
	}
	aK = bW
	goto am
an:
	aQ = v
	goto j
D:
	ag = 0
	ca = m.G1
	if ca == 2 {
		goto ao
	}
	f = c
	ai = 170
	N = L
ap:
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	O = ag
ar:
	cp = m.G1
	if cp != 0 {
		goto as
	}
	aj = base.B2i32(f == 0)
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	aS = aj
	aT = ag
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
ax:
	cs = m.G1
	aU = 0
	if base.B2i32(cs == aU)|base.B2i32(O == aU) != 0 {
		goto ay
	}
f:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(O == 1) != 0 {
		goto az
	}
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
e:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(O == 2) != 0 {
		goto aC
	}
aD:
	cz = m.G1
	if cz == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cJ = m.G1
	if cJ == 1 {
		i = c
		j = L
		k = E
		l = h
		n = 3
		goto a
	}
	aX = aW
	goto E
ao:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f = cf
	ai = cg
	N = ch
	goto ap
g:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aW = 0
	goto l
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	O = co
	goto ar
as:
	aj = ag
	goto at
au:
	if aj != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = ak & 31
	if aR == 27 {
		goto e
	}
	if ak&2048 != 0 {
		goto e
	}
	aS = ak
	aT = base.B2i32(aR != 5)
	goto av
aw:
	if aT != 0 {
		goto f
	}
	if aS&49152 == 0 {
		goto f
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4019(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		al = 0
		goto g
	}
	goto f
az:
	m.StepsLeft = b - 1
	Fn4817(m, f, ai, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cv = m.G1
	if cv == aV {
		al = aV
		goto g
	}
	goto aA
aB:
	aW = N
	goto l
aC:
	m.StepsLeft = b - 1
	Fn1119(m, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		al = 2
		goto g
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = aY | 16384
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	P = aY
	an = aZ
	ao = base.B2i32(c == 0)
	goto G
H:
	if ao != 0 {
		x = c
		goto b
	}
	if c&3 != 0 {
		x = c
		goto b
	}
	ap = P & 31
	if ap == 5 {
		goto aF
	}
	aq = an
aG:
	if ap == 27 {
		x = c
		goto b
	}
	if aq&2048 != 0 {
		x = c
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = cM
	ar = aq
	as = ap
	goto I
aF:
	a0 = P & -49179
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	aq = a0
	goto aG
J:
	m.StepsLeft = b - 1
	cO = Fn3980(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = c
		j = Q
		k = ar
		l = as
		n = 4
		goto a
	}
	R = cO
	goto K
L:
	m.StepsLeft = b - 1
	cR = Fn2812(m, R)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = R
		j = Q
		k = ar
		l = as
		n = 5
		goto a
	}
	a1 = cR
	goto M
N:
	m.G0 = B + 16
	m.StepsLeft = b
	return x
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ae, af, ag, ah, ai, g, aj, ak, al, am, an, ao, u, d, e int32
	var F, G, H, ap, aq, ar, as, at, au, av, h, aw, N, O, ax, ay int32
	var az, aA, aB, P, aC, aD, v, Q, aE, w, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, R, aN, aO, I, aP, S, aQ, aR, J, aS, aT, aU, aV, aW int32
	var aX, T, aY, aZ, a0, U, a1, c, a2, V, W, k, K, x, a3, y int32
	var a4, a5, X, a6, i, a7, a8, z, a9, ba, bb, A, bc, B, bd, Y int32
	var f, C, be, bf, bg, D, bh, bi, bj, Z, bk, aa, l, bl, E, bm int32
	var ab, bn, ac, ad, L, bo, n, o, p, q, r, s, bp, bq, br, bs int32
	var bt, bu, j, bv, bw, bx int32
	t = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	u = l0
	d = l1
	e = l2
	F = t
	G = t
	H = t
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	h = t
h:
	aw = m.G1
	N = 0
	if base.B2i32(aw == N)|base.B2i32(h == N) != 0 {
		goto i
	}
	c = u
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	k = F
	K = G
	x = H
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	y = K
n:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	i = y
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	z = x
r:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	A = z
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	f = d
	C = k
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	D = C
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	Z = c
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	l = f
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
	ad = l
D:
	L = ad
b:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = aj
	d = ao
	e = ak
	F = al
	G = am
	H = an
	goto f
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	m.StepsLeft = b
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto h
i:
	O = 0
	ax = m.G1
	if ax == 2 {
		goto F
	}
	v = u
	Q = O
G:
	aE = m.G1
	if aE != 0 {
		goto H
	}
	w = 0
I:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto J
	}
	R = O
K:
	if base.B2i32(aF == 0)|base.B2i32(R == 0) != 0 {
		goto L
	}
	I = v
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		n = u
		o = d
		p = F
		q = G
		r = H
		s = 0
		goto a
	}
	c = U
	goto j
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = w
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	U = 0
	goto c
F:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = aC
	Q = aD
	goto G
H:
	w = Q
	goto I
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = aM
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn604(m, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto O
	}
	I = aN
	goto M
N:
	if I < 0 {
		J = w
		goto d
	}
	S = I & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if aQ <= S {
		J = w
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S*12)+uint32(_consts[13])))
	J = aR
d:
	U = J
	goto c
k:
	V = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = V
	K = W
	x = base.B2i32(W < 2)
	goto l
m:
	if x != 0 {
		l = d
		goto B
	}
	y = d - K
	goto n
o:
	m.StepsLeft = b - 1
	a5 = Fn3536(m, c, e, y, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		n = c
		o = d
		p = k
		q = y
		r = x
		s = X
		goto a
	}
	i = a5
	goto p
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = a8
	goto r
s:
	m.StepsLeft = b - 1
	ba = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, i, d, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		n = c
		o = d
		p = k
		q = i
		r = z
		s = 2
		goto a
	}
	A = ba
	goto t
u:
	if A != 0 {
		goto P
	}
	B = d
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = B - bd
	if uint32(Y) < uint32(e) {
		L = B
		goto b
	}
	f = B
	C = Y
	goto v
P:
	B = i
	goto Q
w:
	m.StepsLeft = b - 1
	bf = Fn3536(m, c, e, C, f)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = c
		o = f
		p = C
		q = i
		r = A
		s = 3
		goto a
	}
	D = bf
	goto x
y:
	m.StepsLeft = b - 1
	bi = Fn638(m, D, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		n = c
		o = f
		p = D
		q = i
		r = A
		s = 4
		goto a
	}
	Z = bi
	goto z
A:
	if Z == 13 {
		goto R
	}
	aa = f
S:
	m.StepsLeft = b
	return aa - e
R:
	aa = D
	goto S
C:
	E = l - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch bm - 10 {
	case 0:
		goto T
	default:
		L = l
		goto b
	case 3:
	}
U:
	ad = E
	goto D
T:
	if uint32(E) <= uint32(e) {
		goto U
	}
	ab = l - 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bn == 13 {
		goto V
	}
	ac = E
W:
	m.StepsLeft = b
	return ac - e
V:
	ac = ab
	goto W
E:
	m.StepsLeft = b
	return L - e
}
func Fn4195(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aL, aM, aN, aO, aP, k, aQ, aR, aS, aT, aU, aV, c, ai, aj int32
	var T, U, V, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, ak, al, F int32
	var W, a5, am, X, a6, an, a7, a8, G, a9, ao, Y, ap, ba, bb, Z int32
	var bc, bd, aa, aq, ar, A, l, ab, e, h, be, H, bf, bg, bh, bi int32
	var bj, n, bk, bl, bm, bn, bo, bp, I, i, f, ac, as, at, bq, br int32
	var bs, bt, bu, bv, bw, ad, bx, by, au, av, o, aw, B, bz, bA, ax int32
	var bB, bC, ae, bD, ay, az, p, bE, J, bF, bG, aA, bH, K, bI, bJ int32
	var L, bK, af, bL, aB, bM, N, aC, bN, aD, aE, C, bO, aF, ag, bP int32
	var aG, aH, aI, bQ, bR, bS, bT, bU, bV, q, bW, bX, bY, aJ, aK, bZ int32
	var d, b0, O, b1, b2, b3, D, b4, E, b5, b6, P, b7, b8, b9, ah int32
	var ca, r, Q, cb, R, cc, cd, ce, S, cf, cg, ch, s, t, u, v int32
	var w, x, y, ci, cj, ck, cl, cm, cn, z, co, cp, cq int32
	j = 0
	aL = m.G1
	if aL == 2 {
		goto i
	}
	c = l0
	ai = j
	aj = j
	T = j
	U = j
	V = j
j:
	aW = m.G1
	if aW == 2 {
		goto k
	}
	g = j
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	F = ai
	W = aj
n:
	a5 = m.G1
	if F != 0 {
		goto o
	}
	am = 1
p:
	X = 0
	a6 = m.G1
	if base.B2i32(a6 == X)|base.B2i32(g == X) != 0 {
		goto q
	}
	an = X
r:
	if an != 0 {
		goto s
	}
	G = W
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	A = F
	l = G
	ab = T
	e = U
	h = V
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	d = ab
x:
	b0 = m.G1
	if b0 != 0 {
		goto y
	}
	O = A + d
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	D = O
B:
	b4 = m.G1
	if b4 != 0 {
		goto C
	}
	E = base.B2i32(0 < d)
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	P = D
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ah = c
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	r = ah
	Q = P
c:
	cb = m.G1
	if cb != 0 {
		goto J
	}
	R = h - (Q + d)
K:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	S = R
M:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	ch = m.G1
	if ch == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aQ
	ai = aV
	aj = aR
	T = aS
	U = aT
	V = aU
	goto j
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = a2
	goto l
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = 127
	al = int32(uint32(a4)>>22) & ak
	F = base.B2i32(al != ak)
	W = al
	goto n
o:
	am = a5
	goto p
q:
	an = am
	goto r
s:
	m.StepsLeft = b - 1
	a7 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		s = c
		t = F
		u = W
		v = T
		w = U
		x = V
		y = 0
		goto a
	}
	G = a7
	goto t
u:
	ao = c + 12
	Y = 0
	if G < Y {
		Z = Y
		goto d
	}
	ap = G & 16777215
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	if ba <= ap {
		Z = Y
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap*12)+uint32(_consts[13])))
	Z = bb
d:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bc&32 != 0 {
		goto Q
	}
	aa = ao
R:
	aq = c + 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = aa
	l = Z
	ab = aq
	e = ar + aa
	h = ar
	goto v
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	aa = bd
	goto R
w:
	H = 0
	bf = m.G1
	if bf == 2 {
		goto S
	}
	I = c
	i = A
	f = e
	ac = l
	as = H
	at = H
T:
	bq = m.G1
	if bq == 2 {
		goto U
	}
	ad = H
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	o = as
	aw = H
	B = at
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
Z:
	bA = m.G1
	ax = 0
	if base.B2i32(bA == ax)|base.B2i32(ad == ax) != 0 {
		goto aa
	}
	ae = I
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	ay = o
ad:
	az = ae
	p = ay
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE != 0 {
		goto af
	}
	J = B + 12
ag:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(ad == 1) != 0 {
		goto ah
	}
	K = J
ai:
	bI = m.G1
	if bI == 0 {
		goto aj
	}
	af = p
ak:
	bL = m.G1
	if bL == 0 {
		C = af
		goto b
	}
	aB = af
al:
	bM = m.G1
	if bM == 0 {
		goto am
	}
	aE = aB
an:
	C = aE
b:
	bO = m.G1
	if bO != 0 {
		goto ao
	}
	aF = C - i
ap:
	ag = aF
e:
	bP = m.G1
	if bP == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = 1
	bZ = m.G1
	if bZ == aK {
		s = c
		t = A
		u = l
		v = ab
		w = e
		x = h
		y = aK
		goto a
	}
	d = aJ
	goto x
S:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = bk
	i = bl
	f = bm
	ac = bn
	as = bo
	at = bp
	goto T
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aI
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	aJ = 0
	goto f
U:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ad = bw
	goto V
W:
	by = m.G0
	au = by - 16
	m.G0 = au
	av = 0
	o = av
	aw = base.B2i32(i == av)
	B = au
	goto X
Y:
	if aw != 0 {
		ag = o
		goto e
	}
	if uint32(f) <= uint32(i) {
		ag = o
		goto e
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bB = Fn4046(m, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aG = I
		aH = o
		aI = 0
		goto g
	}
	ae = bB
	goto ab
ac:
	if ae != 0 {
		aB = o
		goto al
	}
	ay = i
	goto ad
af:
	J = az
	goto ag
ah:
	m.StepsLeft = b - 1
	bG = Fn639(m, p, f, J, ac)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bH = m.G1
	if bH == aA {
		aG = J
		aH = p
		aI = aA
		goto g
	}
	K = bG
	goto ai
aj:
	if uint32(K-9) < 5 {
		goto h
	}
	if K == 0 {
		goto h
	}
	if K != 32 {
		C = p
		goto b
	}
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	L = p + bJ
	bK = base.B2i32(uint32(L) < uint32(f))
	if uint32(L) < uint32(f) {
		az = bK
		p = L
		goto ae
	}
	af = L
	goto ak
am:
	N = i
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aC != 0 {
		goto as
	}
at:
	aD = N + 1
	if aD != f {
		N = aD
		goto ar
	}
	aE = f
	goto an
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[64]))))
	if bN == 0 {
		C = N
		goto b
	}
	goto at
ao:
	aF = C
	goto ap
aq:
	m.G0 = B + 16
	aJ = ag
	goto f
y:
	O = A
	goto z
A:
	m.StepsLeft = b - 1
	b2 = Fn4274(m, c, O, e, l)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		s = c
		t = O
		u = l
		v = d
		w = e
		x = h
		y = 2
		goto a
	}
	D = b2
	goto B
C:
	E = l
	goto D
E:
	if E != 0 {
		r = c
		Q = D
		goto c
	}
	if 0 < D {
		r = c
		Q = D
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[10]))
	P = b6
	goto F
G:
	m.StepsLeft = b - 1
	b8 = Fn4012(m, P, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		s = c
		t = P
		u = E
		v = d
		w = e
		x = h
		y = 3
		goto a
	}
	ah = b8
	goto H
I:
	m.StepsLeft = b
	return ah
J:
	R = Q
	goto K
L:
	m.StepsLeft = b - 1
	cd = Fn4066(m, r, d, R)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		s = r
		t = R
		u = E
		v = d
		w = e
		x = h
		y = 4
		goto a
	}
	S = cd
	goto M
N:
	m.StepsLeft = b - 1
	Fn4052(m, S, r)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		s = r
		t = S
		u = E
		v = d
		w = e
		x = h
		y = 5
		goto a
	}
	goto O
P:
	m.StepsLeft = b
	return S
}
func Fn4204(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bn, bo, bp, bq, br, i, bs, bt, bu, bv, bw, bx, by, c, u int32
	var ah, D, v, w, E, bz, bA, bB, bC, bD, bE, bF, x, bG, aD, y int32
	var bH, bI, bJ, bK, bL, z, bM, bN, bO, bP, bQ, d, aE, aF, ai, aj int32
	var bR, bS, bT, bU, bV, bW, bX, F, bY, aG, G, H, bZ, aH, b0, aI int32
	var b1, b2, e, b3, I, ak, J, K, b4, aJ, aK, L, N, b5, aL, b6 int32
	var b7, aM, b8, aN, al, b9, ca, aO, cb, aP, aQ, am, an, cc, cd, ce int32
	var cf, aR, f, cg, aS, ao, ap, aq, ar, as, ch, ci, cj, ck, cl, cm int32
	var A, cn, co, cp, cq, cr, cs, ct, aT, aU, O, aV, aW, cu, cv, aX int32
	var cw, aY, P, cx, aZ, at, a0, cy, cz, au, cA, cB, av, a1, n, o int32
	var j, Q, cC, R, cD, cE, cF, cG, cH, p, cI, cJ, cK, cL, cM, cN int32
	var S, k, g, aw, a2, a3, cO, cP, cQ, cR, cS, cT, cU, ax, cV, cW int32
	var a4, a5, q, a6, B, cX, cY, a7, cZ, c0, ay, c1, a8, a9, r, c2 int32
	var T, c3, c4, ba, c5, U, c6, c7, V, c8, az, c9, bb, da, W, bc int32
	var db, bd, be, C, dc, bf, aA, dd, bg, bh, bi, de, df, dg, dh, di int32
	var dj, s, dk, dl, dm, bj, dn, t, do, X, dp, dq, dr, aB, ds, bk int32
	var Y, Z, aC, bl, dt, bm, aa, ab, ac, ad, ae, af, ag, du, dv, dw int32
	var dx, dy, dz, l, dA, dB, dC int32
	h = 0
	bn = m.G1
	if bn == 2 {
		goto n
	}
	c = l0
	u = h
	ah = h
	D = h
	v = h
	w = h
	E = h
o:
	bz = m.G1
	if bz == 2 {
		goto p
	}
	x = h
q:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(x == aD) != 0 {
		goto r
	}
s:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = 127
	aU = int32(uint32(ct)>>22) & aT
	O = aU
	aV = base.B2i32(aU != aT)
u:
	if aV != 0 {
		goto v
	}
	aW = 1
w:
	if aW != 0 {
		goto x
	}
	P = O
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	n = u
	o = P
	j = D
	Q = E
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(x == 2) != 0 {
		goto B
	}
	t = v
C:
	do = m.G1
	if do != 0 {
		goto D
	}
	X = j + t
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(x == 3) != 0 {
		goto F
	}
	aB = n
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 28
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bs
	u = by
	ah = bt
	D = bu
	v = bv
	w = bw
	E = bx
	goto o
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ag
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = af
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 28
	m.StepsLeft = b
	return 0
p:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	x = bF
	goto q
r:
	y = 0
	bH = m.G1
	if bH == 2 {
		goto I
	}
	d = c
	aE = y
	aF = y
	ai = y
	aj = y
J:
	bR = m.G1
	if bR == 2 {
		goto K
	}
	F = y
L:
	bY = m.G1
	if bY == 0 {
		goto M
	}
	G = aE
	H = aF
N:
	bZ = m.G1
	if H != 0 {
		goto O
	}
	aH = 1
P:
	if aH == 0 {
		f = G
		goto a
	}
	b0 = m.G1
	aI = 0
	if base.B2i32(b0 == aI)|base.B2i32(F == aI) != 0 {
		goto Q
	}
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	I = G
	ak = H
	J = ai
	K = aj
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
	L = I
	N = ak
V:
	b5 = m.G1
	if N != 0 {
		goto W
	}
	aL = 1
X:
	if aL != 0 {
		goto Y
	}
	al = L
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aP = al
	aQ = N
ab:
	am = aP
	an = aQ
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(F == 2) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	aR = am
ag:
	f = aR
a:
	cg = m.G1
	aS = 3145728
	if base.B2i32(cg == 0)&base.B2i32(f&aS == aS) != 0 {
		goto ah
	}
e:
	cq = m.G1
	if cq == 1 {
		aa = u
		ab = ah
		ac = D
		ad = v
		ae = w
		af = E
		ag = 0
		goto b
	}
	goto s
I:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = bM
	aE = bQ
	aF = bN
	ai = bP
	aj = bO
	goto J
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = as
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aq
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	goto e
K:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	F = bX
	goto L
M:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aG
	H = base.B2i32(aG&1074321408 == 0)
	goto N
O:
	aH = bZ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ao = G
		ap = H
		aq = ai
		ar = aj
		as = 0
		goto c
	}
	goto R
S:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	if d == 0 {
		f = e
		goto a
	}
	if d&3 != 0 {
		f = e
		goto a
	}
	if e&31 == 27 {
		f = e
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	I = e
	ak = 1
	J = base.B2i32(uint32(e&532676608) < 12582912)
	K = b3
	goto T
U:
	if J != 0 {
		am = I
		an = ak
		goto ac
	}
	aJ = 127
	aK = int32(uint32(I)>>22) & aJ
	L = aK
	N = base.B2i32(aK != aJ)
	goto V
W:
	aL = b5
	goto X
Y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(F == 1) != 0 {
		goto ai
	}
	aN = L
aj:
	al = aN
	goto Z
ai:
	m.StepsLeft = b - 1
	b7 = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b8 = m.G1
	if b8 == aM {
		ao = L
		ap = N
		aq = J
		ar = K
		as = aM
		goto c
	}
	aN = b7
	goto aj
aa:
	m.StepsLeft = b - 1
	ca = Fn611(m, al)
	a = m.M
	b = m.StepsLeft
	aO = ca + 12
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aO
	aQ = cb
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn3975(m, d, K, 0, an)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ao = am
		ap = an
		aq = J
		ar = K
		as = 2
		goto c
	}
	goto ae
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cf
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = f & -3145729
	goto e
t:
	O = ah
	aV = u
	goto u
v:
	aW = cr
	goto w
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(x == 1) != 0 {
		goto ak
	}
	aY = O
al:
	P = aY
	goto y
ak:
	m.StepsLeft = b - 1
	cv = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cw = m.G1
	if cw == aX {
		aa = u
		ab = O
		ac = D
		ad = v
		ae = w
		af = E
		ag = aX
		goto b
	}
	aY = cv
	goto al
z:
	aZ = c + 12
	at = 0
	if P < at {
		au = at
		goto f
	}
	a0 = P & 16777215
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	if cy <= a0 {
		au = at
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a0*12)+uint32(_consts[13])))
	au = cz
f:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cA&32 != 0 {
		goto am
	}
	av = aZ
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = a1 + av
	o = au
	j = av
	Q = a1
	goto A
am:
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	av = cB
	goto an
B:
	R = 0
	cD = m.G1
	if cD == 2 {
		goto ao
	}
	S = c
	k = j
	g = n
	aw = o
	a2 = R
	a3 = R
ap:
	cO = m.G1
	if cO == 2 {
		goto aq
	}
	ax = R
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	q = a2
	a6 = R
	B = a3
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
av:
	cY = m.G1
	a7 = 0
	if base.B2i32(cY == a7)|base.B2i32(ax == a7) != 0 {
		goto aw
	}
	ay = S
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	a8 = q
az:
	a9 = ay
	r = a8
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 != 0 {
		goto aB
	}
	T = B + 12
aC:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ax == 1) != 0 {
		goto aD
	}
	U = T
aE:
	c6 = m.G1
	if c6 == 0 {
		goto aF
	}
	az = r
aG:
	c9 = m.G1
	if c9 == 0 {
		C = az
		goto d
	}
	bb = az
aH:
	da = m.G1
	if da == 0 {
		goto aI
	}
	be = bb
aJ:
	C = be
d:
	dc = m.G1
	if dc != 0 {
		goto aK
	}
	bf = C - k
aL:
	aA = bf
g:
	dd = m.G1
	if dd == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		aa = n
		ab = o
		ac = j
		ad = v
		ae = w
		af = Q
		ag = 2
		goto b
	}
	t = bj
	goto C
ao:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = cI
	k = cJ
	g = cK
	aw = cL
	a2 = cM
	a3 = cN
	goto ap
i:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bi
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = B
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bj = 0
	goto h
aq:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ax = cU
	goto ar
as:
	cW = m.G0
	a4 = cW - 16
	m.G0 = a4
	a5 = 0
	q = a5
	a6 = base.B2i32(k == a5)
	B = a4
	goto at
au:
	if a6 != 0 {
		aA = q
		goto g
	}
	if uint32(g) <= uint32(k) {
		aA = q
		goto g
	}
	goto av
aw:
	m.StepsLeft = b - 1
	cZ = Fn4046(m, S)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		bg = S
		bh = q
		bi = 0
		goto i
	}
	ay = cZ
	goto ax
ay:
	if ay != 0 {
		bb = q
		goto aH
	}
	a8 = k
	goto az
aB:
	T = a9
	goto aC
aD:
	m.StepsLeft = b - 1
	c4 = Fn639(m, r, g, T, aw)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c5 = m.G1
	if c5 == ba {
		bg = T
		bh = r
		bi = ba
		goto i
	}
	U = c4
	goto aE
aF:
	if uint32(U-9) < 5 {
		goto j
	}
	if U == 0 {
		goto j
	}
	if U != 32 {
		C = r
		goto d
	}
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	V = r + c7
	c8 = base.B2i32(uint32(V) < uint32(g))
	if uint32(V) < uint32(g) {
		a9 = c8
		r = V
		goto aA
	}
	az = V
	goto aG
aI:
	W = k
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bc != 0 {
		goto aO
	}
aP:
	bd = W + 1
	if bd != g {
		W = bd
		goto aN
	}
	be = g
	goto aJ
aO:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[64]))))
	if db == 0 {
		C = W
		goto d
	}
	goto aP
aK:
	bf = C
	goto aL
aM:
	m.G0 = B + 16
	bj = aA
	goto h
D:
	X = w
	goto E
F:
	m.StepsLeft = b - 1
	dq = Fn4274(m, c, X, n, o)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aa = n
		ab = o
		ac = j
		ad = t
		ae = X
		af = Q
		ag = 3
		goto b
	}
	aB = dq
	goto G
H:
	if t <= 0 {
		goto aQ
	}
k:
	bk = Q - aB
	if t <= 0 {
		Z = bk
		goto l
	}
	Y = bk - t
	if Y == 0 {
		Z = Y
		goto l
	}
	base.MemoryCopy(m, j, X, Y)
	Z = Y
l:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Z
	aC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bl = Z + j
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(dt)
	if aC < 2 {
		goto m
	}
	if aC == 0 {
		goto m
	}
	base.MemoryFill(m, bl, int32(0), aC)
m:
	bm = c
aR:
	m.StepsLeft = b
	return bm
aQ:
	if aB <= 0 {
		bm = 2
		goto aR
	}
	goto k
	goto k
}
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, s, aE, aF, aG, aH, aI, c, f, R, S int32
	var k, aJ, aK, aL, aM, aN, aO, aP, g, aQ, T, x, d, aR, y, aS int32
	var aT, z, U, E, F, aU, V, G, aV, aW, aX, aY, aZ, a0, a1, l int32
	var a2, a3, a4, a5, a6, a7, a8, A, a9, W, X, H, Y, ba, bb, Z int32
	var aa, bc, ab, bd, be, bf, ac, bg, bh, bi, bj, I, bk, bl, bm, bn int32
	var bo, ad, bp, bq, br, bs, bt, bu, h, i, bv, bw, bx, by, bz, bA int32
	var bB, bC, t, bD, bE, bF, bG, bH, bI, bJ, ae, bK, af, bL, J, bM int32
	var ag, ah, bN, bO, bP, bQ, bR, bS, bT, ai, bU, bV, bW, bX, bY, aj int32
	var bZ, b0, K, b1, b2, b3, b4, b5, b6, b7, j, b8, b9, ca, cb, cc int32
	var cd, ce, L, cf, N, cg, O, ak, al, am, ch, ci, an, cj, ck, cl int32
	var ao, cm, cn, ap, co, cp, cq, cr, cs, aq, ct, cu, cv, cw, cx, cy int32
	var P, Q, cz, cA, cB, e, cC, cD, ar, cE, as, at, u, B, C, cF int32
	var au, cG, cH, cI, av, D, cJ, cK, aw, ax, cL, cM, cN, cO, ay, cP int32
	var cQ, cR, n, o, p, q, r, cS, cT, cU, cV, cW, cX, v, cY, cZ int32
	var c0 int32
	_ = cM
	w = 0
	az = m.G1
	if az == 2 {
		goto l
	}
	c = l0
	f = l1
	R = w
	S = w
	k = w
m:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	g = w
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	x = R
	d = S
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	y = x
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	E = y
	F = d
u:
	aU = m.G1
	V = 0
	if base.B2i32(aU == V)|base.B2i32(g == V) != 0 {
		goto v
	}
w:
	h = E
	i = F
c:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	P = h
	Q = i
B:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	e = P
D:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	u = f
	B = Q
	C = k
F:
	cF = m.G1
	au = 0
	if C&base.B2i32(cF == au) == au {
		goto G
	}
	D = B
H:
	cJ = m.G1
	cK = m.G1
	if cK != 0 {
		goto I
	}
	aw = base.B2i32(u == D)
J:
	if aw != 0 {
		goto K
	}
	ax = 1
L:
	if ax == 0 {
		goto e
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
e:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aE
	f = aI
	R = aF
	S = aG
	k = aH
	goto m
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = r
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	m.StepsLeft = b
	return 0
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	x = base.B2i32(T&575488 == 0)
	d = T
	goto q
r:
	if x != 0 {
		P = x
		Q = d
		goto B
	}
	y = base.B2i32(d&49152 == 0)
	goto s
t:
	if y != 0 {
		h = y
		i = d
		goto c
	}
	aT = base.B2i32(c == 0)
	if c == 0 {
		h = aT
		i = d
		goto c
	}
	z = c & 3
	if z != 0 {
		h = z
		i = d
		goto c
	}
	U = base.B2i32(d&31 != 5)
	if d&31 != 5 {
		h = z
		i = U
		goto c
	}
	E = z
	F = U
	goto u
v:
	G = 0
	aV = m.G1
	if aV == 2 {
		goto Q
	}
	l = c
R:
	a2 = m.G1
	if a2 == 2 {
		goto S
	}
	A = G
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	H = G
	Y = G
V:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto W
	}
	if Y != 0 {
		goto X
	}
	Z = base.B2i32(H != 32768)
Y:
	if Z != 0 {
		goto Z
	}
	aa = 1
aa:
	if aa != 0 {
		goto ab
	}
ac:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(A == 1) != 0 {
		goto ad
	}
ae:
	bh = m.G1
	if bh == 0 {
		goto af
	}
X:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(A == 2) != 0 {
		goto ag
	}
f:
	bu = m.G1
	if bu == 1 {
		n = f
		o = E
		p = F
		q = k
		r = 0
		goto a
	}
	goto w
Q:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto R
g:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = I
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + ad
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = l
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ad
	goto f
S:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	A = a8
	goto T
U:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W & -49153
	X = W & 49152
	H = X
	Y = base.B2i32(X == 16384)
	goto V
W:
	Z = H
	goto Y
Z:
	aa = ba
	goto aa
ab:
	bc = m.G1
	ab = 0
	if base.B2i32(bc == ab)|base.B2i32(A == ab) != 0 {
		goto ah
	}
ai:
	be = m.G1
	if be == 0 {
		goto f
	}
	goto ac
ah:
	m.StepsLeft = b - 1
	Fn1122(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		I = 0
		goto g
	}
	goto ai
ad:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bg = m.G1
	if bg == ac {
		I = ac
		goto g
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn1121(m, l)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		I = 2
		goto g
	}
	goto f
x:
	bw = m.G1
	if bw == 2 {
		goto aj
	}
	t = c
ak:
	bD = m.G1
	if bD == 2 {
		goto al
	}
	ae = 0
am:
	bK = m.G1
	if bK == 0 {
		goto an
	}
	J = t
ao:
	bM = m.G1
	ag = 0
	if base.B2i32(bM == ag)|base.B2i32(ae == ag) != 0 {
		goto ap
	}
aq:
	bO = m.G1
	if bO == 0 {
		goto ar
	}
b:
	aj = 1
	bZ = m.G1
	if bZ == aj {
		n = f
		o = h
		p = i
		q = k
		r = aj
		goto a
	}
	goto y
aj:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	t = bC
	goto ak
as:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ah
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ai
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ai
	goto b
al:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ae = bJ
	goto am
an:
	if t == 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if af&31 == 27 {
		goto b
	}
	if af&524288 == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[39]))
	J = bL
	goto ao
ap:
	ah = 0
	m.StepsLeft = b - 1
	Fn1016(m, J, 16859702, ah)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto as
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	K = 0
	b1 = m.G1
	if b1 == 2 {
		goto at
	}
	j = c
au:
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	L = K
aw:
	cf = m.G1
	if cf != 0 {
		goto ax
	}
	N = base.B2i32(j == 0)
ay:
	cg = m.G1
	if cg == 0 {
		goto az
	}
	al = N
	am = K
aA:
	ch = m.G1
	if ch == 0 {
		goto aB
	}
aC:
	ci = m.G1
	an = 0
	if base.B2i32(ci == an)|base.B2i32(L == an) != 0 {
		goto aD
	}
h:
	ck = m.G1
	if ck == 0 {
		goto j
	}
d:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(L == 1) != 0 {
		goto aE
	}
aF:
	cn = m.G1
	if cn == 0 {
		goto aG
	}
j:
	cy = m.G1
	if cy == 1 {
		n = f
		o = h
		p = i
		q = k
		r = 2
		goto a
	}
	goto A
at:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	j = b7
	goto au
k:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ap
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aq
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = j
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aq
	goto j
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	L = ce
	goto aw
ax:
	N = K
	goto ay
az:
	if N != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = O & 31
	if ak == 27 {
		goto d
	}
	if O&2048 != 0 {
		goto d
	}
	al = O
	am = base.B2i32(ak != 5)
	goto aA
aB:
	if am != 0 {
		goto h
	}
	if al&49152 == 0 {
		goto h
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		ap = 0
		goto k
	}
	goto h
aE:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cm = m.G1
	if cm == ao {
		ap = ao
		goto k
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	cA = Fn608(m, f)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		n = f
		o = P
		p = Q
		q = k
		r = 3
		goto a
	}
	e = cA
	goto D
E:
	if e == 0 {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ar = cD & 16777215
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 127
	at = int32(uint32(cE)>>22) & as
	u = ar
	B = at
	C = base.B2i32(at != as)
	goto F
aH:
	ar = 0
	goto aI
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto aJ
	}
	av = B
aK:
	D = av
	goto H
aJ:
	m.StepsLeft = b - 1
	cH = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = u
		o = e
		p = B
		q = C
		r = 4
		goto a
	}
	av = cH
	goto aK
I:
	aw = D
	goto J
K:
	ax = cJ
	goto L
M:
	m.StepsLeft = b - 1
	cM = Fn626(m, c, u)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		n = u
		o = e
		p = D
		q = C
		r = 5
		goto a
	}
	goto N
O:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto i
	}
	if ay&3145728 != 1048576 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cP != 1 {
		goto i
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cQ&1 == 0 {
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay & -3145729
	goto e
P:
	m.StepsLeft = b
	return c
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, h, f, H int32
	var aa, ab, l, aF, aG, aH, aI, aJ, aK, aL, n, aM, aN, I, ac, J int32
	var o, aO, ad, K, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, p, s int32
	var L, t, aY, aZ, a0, a1, a2, a3, a4, u, a5, ae, a6, a7, v, a8 int32
	var a9, af, ba, N, bb, bc, bd, ag, be, O, P, Q, bf, bg, bh, bi int32
	var bj, bk, w, bl, bm, bn, ah, bo, R, bp, x, q, bq, S, br, bs int32
	var e, bt, y, bu, ai, bv, bw, c, bx, i, by, aj, T, ak, bz, U int32
	var z, A, bA, bB, bC, al, bD, am, bE, bF, V, an, bG, bH, W, X int32
	var Y, ao, bI, bJ, ap, Z, aq, ar, as, at, d, bK, B, C, D, E int32
	var F, G, bL, bM, bN, bO, bP, bQ, j, bR, bS, bT int32
	k = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	h = l0
	f = l1
	H = k
	aa = k
	ab = k
	l = k
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	n = k
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	J = aa
	o = ab
j:
	aO = m.G1
	ad = 0
	if base.B2i32(aO == ad)|base.B2i32(n == ad) != 0 {
		goto k
	}
	R = J
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	x = H
	q = R
n:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	e = h
p:
	bt = m.G1
	if bt != 0 {
		goto q
	}
	y = o + 12
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	c = f
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	U = y
	z = q
	A = l
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	al = U
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	at = z
z:
	d = at
a:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = az
	f = aE
	H = aA
	aa = aB
	ab = aC
	l = aD
	goto f
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = G
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto h
i:
	aN = m.G0
	I = aN - 16
	m.G0 = I
	ac = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	J = ac
	o = I
	goto j
k:
	K = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	p = h
	s = f
	L = K
	t = K
C:
	aY = m.G1
	if aY == 2 {
		goto D
	}
	u = K
E:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(u == ae) != 0 {
		goto F
	}
	v = L
G:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	N = t
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(u == 2) != 0 {
		goto J
	}
	ag = p
K:
	be = m.G1
	if be == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bo = m.G1
	if bo == 1 {
		B = h
		C = f
		D = H
		E = J
		F = l
		G = 0
		goto b
	}
	R = ah
	goto l
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = aU
	s = aX
	L = aV
	t = aW
	goto C
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = P
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	ah = 0
	goto d
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn604(m, p)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		O = L
		P = t
		Q = 0
		goto c
	}
	v = a6
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn604(m, s)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		O = v
		P = t
		Q = af
		goto c
	}
	N = a9
	goto I
J:
	m.StepsLeft = b - 1
	bc = Fn630(m, p, s, v, N)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		O = v
		P = N
		Q = 2
		goto c
	}
	ag = bc
	goto K
L:
	ah = ag
	goto d
m:
	if R != 0 {
		x = o + 12
		q = 6
		goto n
	}
	d = 2
	goto a
o:
	S = 1
	m.StepsLeft = b - 1
	br = Fn4165(m, S, x, h)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == S {
		B = h
		C = f
		D = x
		E = q
		F = l
		G = S
		goto b
	}
	e = br
	goto p
q:
	y = x
	goto r
s:
	ai = 1
	m.StepsLeft = b - 1
	bv = Fn4165(m, ai, y, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == ai {
		B = e
		C = f
		D = y
		E = q
		F = l
		G = 2
		goto b
	}
	c = bv
	goto t
u:
	if e == c {
		d = q
		goto a
	}
	i = 0
	if c == i {
		d = i
		goto a
	}
	if c&3 != 0 {
		d = i
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&31 != 5 {
		d = i
		goto a
	}
	aj = 8
	T = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	bz = base.B2i32(T != ak)
	if T != ak {
		d = i
		goto a
	}
	U = bz
	z = i
	A = T
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn4085(m, e, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = e
		C = c
		D = U
		E = z
		F = A
		G = 3
		goto b
	}
	al = bB
	goto x
y:
	if al == 0 {
		d = z
		goto a
	}
	am = e + 12
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bE&32 != 0 {
		goto M
	}
	V = am
N:
	an = c + 12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bG&32 != 0 {
		goto O
	}
	W = an
P:
	if W == V {
		d = 6
		goto a
	}
	if A != 0 {
		goto Q
	}
R:
	ar = 0
S:
	if ar != 0 {
		goto T
	}
	as = 6
U:
	at = as
	goto z
M:
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	V = bF
	goto N
O:
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	W = bH
	goto P
Q:
	X = V
	Y = W
	ao = A
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ap = bI - bJ
	if ap != 0 {
		ar = ap
		goto S
	}
	Z = 1
	aq = ao - Z
	if aq != 0 {
		X = X + Z
		Y = Y + Z
		ao = aq
		goto V
	}
	goto R
T:
	as = 0
	goto U
A:
	m.G0 = o + 16
	m.StepsLeft = b
	return d
}
func Fn4271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, g, K, C, L int32
	var D, am, an, ao, ap, aq, ar, as, i, at, au, N, O, E, v, av int32
	var P, F, aw, Q, ax, ay, w, az, R, G, S, aA, aB, H, aC, aD int32
	var x, aE, T, d, l, y, e, f, aF, U, aG, aH, V, aI, c, aJ int32
	var n, aK, W, aL, aM, aN, z, aO, X, I, aP, aQ, aR, h, aS, aT int32
	var aU, aV, Y, Z, aW, aa, A, B, aX, ab, J, aY, o, p, q, r int32
	var s, t, aZ, a0, a1, a2, a3, a4, u, a5, a6, a7 int32
	j = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = l0
	K = j
	C = j
	L = j
	D = j
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	i = j
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	E = K
	v = L
j:
	av = m.G1
	if v != 0 {
		goto k
	}
	P = 1
l:
	F = 0
	aw = m.G1
	if base.B2i32(aw == F)|base.B2i32(i == F) != 0 {
		goto m
	}
	Q = F
n:
	if Q != 0 {
		goto o
	}
	w = E
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	d = g
	l = w
	y = C
	e = v
	f = D
r:
	aF = m.G1
	if y != 0 {
		goto s
	}
	U = 1
t:
	if U == 0 {
		J = l
		goto c
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	c = y
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	n = l
x:
	aK = m.G1
	if n != 0 {
		goto y
	}
	W = 1
z:
	if W == 0 {
		A = n
		B = c
		goto b
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	z = n
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	I = z
D:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	h = I
F:
	aS = m.G1
	if aS|h == 0 {
		A = h
		B = c
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	Y = d
H:
	if Y == 13 {
		goto I
	}
	Z = c
J:
	aW = m.G1
	if aW != 0 {
		goto K
	}
	aa = Z
L:
	A = h
	B = aa
b:
	aX = m.G1
	if aX != 0 {
		goto M
	}
	ab = B - e
N:
	J = ab
c:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+16))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = ah
	K = al
	C = aj
	L = ai
	D = ak
	goto f
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	i = as
	goto h
i:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	N = 127
	O = int32(uint32(au)>>22) & N
	E = O
	v = base.B2i32(O != N)
	goto j
k:
	P = av
	goto l
m:
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	ax = Fn604(m, g)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = g
		p = E
		q = C
		r = v
		s = D
		t = 0
		goto a
	}
	w = ax
	goto p
q:
	R = g + 12
	G = 0
	if w < G {
		H = G
		goto d
	}
	S = w & 16777215
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	if aA <= S {
		H = G
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S*12)+uint32(_consts[13])))
	H = aB
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aC&32 != 0 {
		goto P
	}
	x = R
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	T = x + aE
	d = T
	l = 0
	y = base.B2i32(uint32(T) <= uint32(x))
	e = x
	f = H
	goto r
P:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	x = aD
	goto Q
s:
	U = aF
	goto t
u:
	m.StepsLeft = b - 1
	aH = Fn3532(m, f, e, d, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		o = d
		p = l
		q = y
		r = e
		s = f
		t = V
		goto a
	}
	c = aH
	goto v
w:
	if c == 0 {
		J = l
		goto c
	}
	n = base.B2i32(uint32(c) <= uint32(e))
	goto x
y:
	W = aK
	goto z
A:
	m.StepsLeft = b - 1
	aM = Fn638(m, c, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = d
		p = n
		q = c
		r = e
		s = f
		t = 2
		goto a
	}
	z = aM
	goto B
C:
	X = base.B2i32(z != 10)
	if z != 10 {
		A = X
		B = c
		goto b
	}
	I = X
	goto D
E:
	m.StepsLeft = b - 1
	aQ = Fn3532(m, f, e, c, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = d
		p = I
		q = c
		r = e
		s = f
		t = 3
		goto a
	}
	h = aQ
	goto F
G:
	m.StepsLeft = b - 1
	aU = Fn638(m, h, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = d
		p = h
		q = c
		r = e
		s = f
		t = 4
		goto a
	}
	Y = aU
	goto H
I:
	Z = h
	goto J
K:
	aa = c
	goto L
M:
	ab = A
	goto N
O:
	m.StepsLeft = b
	return J
}
func Fn4290(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aE, aF, aG, aH, aI, y, aJ, aK, aL, aM, c, J, K, Z, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, aV, o, aW, aa, aX, aY, aZ, a0 int32
	var a1, ab, a2, a3, z, L, a4, a5, a6, a7, a8, a9, ba, bb, ac, bc int32
	var bd, ad, be, bf, bg, bh, bi, bj, bk, ae, bl, bm, bn, af, bo, A int32
	var bp, B, bq, ag, C, p, br, ah, bs, bt, bu, bv, bw, bx, by, q int32
	var bz, bA, bB, bC, bD, bE, bF, ai, bG, bH, aj, bI, bJ, bK, D, bL int32
	var ak, al, bM, bN, N, bO, am, bP, bQ, bR, bS, bT, bU, bV, an, bW int32
	var bX, bY, bZ, b0, E, ao, b1, d, b2, b3, ap, aq, O, b4, b5, b6 int32
	var b7, b8, b9, ar, ca, cb, F, P, cc, cd, ce, cf, cg, ch, ci, cj int32
	var as, ck, cl, at, cm, cn, co, cp, cq, cr, cs, au, ct, cu, cv, av int32
	var cw, f, cx, cy, r, Q, cz, R, cA, cB, cC, cD, cE, S, cF, cG int32
	var cH, g, T, G, cI, cJ, cK, cL, cM, cN, cO, H, cP, U, cQ, V int32
	var aw, ax, ay, cR, cS, az, cT, cU, aA, cV, cW, cX, cY, cZ, W, c0 int32
	var c1, c2, c3, c4, c5, X, c6, c7, c8, aB, c9, aC, n, h, e, da int32
	var db, aD, s, dc, dd, i, j, k, de, df, Y, dg, dh, di, t, u int32
	var v, w, dj, dk, dl, dm, dn, do, I, dp, dq, dr int32
	x = 0
	aE = m.G1
	if aE == 2 {
		goto k
	}
	c = l0
	J = x
	K = x
	Z = x
l:
	aN = m.G1
	if aN == 2 {
		goto m
	}
	l = x
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	o = Z
p:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(l == aa) != 0 {
		goto q
	}
	A = K
r:
	bp = m.G1
	if bp != 0 {
		goto s
	}
	B = base.B2i32(A != 2)
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	ag = B
v:
	C = ag
	p = A
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	d = C
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	O = p
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	f = O
C:
	cx = m.G1
	if base.B2i32(cx == 0)&base.B2i32(f == 2) != 0 {
		C = d
		p = f
		goto w
	}
	cy = m.G1
	if cy == 0 {
		goto D
	}
	Q = d
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	aC = c
G:
	n = aC
	h = Q
	e = f
b:
	da = m.G1
	if da == 0 {
		goto H
	}
	i = n
	j = h
	k = e
a:
	de = m.G1
	if de == 0 {
		goto I
	}
	Y = i
J:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	di = m.G1
	if di == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aJ
	J = aM
	K = aK
	Z = aL
	goto l
c:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = w
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
m:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto n
o:
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	o = aV
	goto p
q:
	aX = m.G1
	if aX == 2 {
		goto N
	}
	z = c
	L = o
O:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	ac = 0
Q:
	if base.B2i32(a4 == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	ad = z
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bo = m.G1
	if bo == 1 {
		t = c
		u = J
		v = K
		w = 0
		goto c
	}
	A = af
	goto r
N:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	z = a2
	L = a3
	goto O
U:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = L
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	af = 0
	goto h
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto Q
R:
	m.StepsLeft = b - 1
	bc = Fn4807(m, z, L, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto U
	}
	ad = bc
	goto S
T:
	af = ad
	goto h
s:
	B = J
	goto t
u:
	if B != 0 {
		n = c
		h = B
		e = A
		goto b
	}
	ag = c
	goto v
x:
	ah = 0
	bs = m.G1
	if bs == 2 {
		goto V
	}
	q = C
W:
	bz = m.G1
	if bz == 2 {
		goto X
	}
	ai = ah
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
	aj = ah
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	D = q
ac:
	bL = m.G1
	ak = 0
	if base.B2i32(bL == ak)|base.B2i32(ai == ak) != 0 {
		goto ad
	}
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
	N = D
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	b1 = m.G1
	if b1 == ao {
		t = c
		u = C
		v = p
		w = ao
		goto c
	}
	d = E
	goto y
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	q = by
	goto W
ai:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = al
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + an
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = D
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + an
	E = 0
	goto d
X:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ai = bF
	goto Y
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aj = bH
	goto aa
ab:
	if aj != 0 {
		N = q
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[67]))
	if q != bJ {
		bK = *(*int32)(unsafe.Add(a, _consts[0]))
		D = bK
		goto ac
	}
	E = 2
	goto d
ad:
	al = 0
	m.StepsLeft = b - 1
	Fn1016(m, D, 16794382, al)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ai
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	am = *(*int32)(unsafe.Add(a, uint32(N+36)))
	if am != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(N+40)))
		bQ = *(*int32)(unsafe.Add(a, uint32(bP+am<<2-4)))
		E = bQ
		goto d
	}
	E = 2
	goto d
z:
	if d&-3 == 0 {
		i = c
		j = d
		k = p
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[68]))
	if b3 == d {
		i = c
		j = d
		k = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	aq = base.B2i32(ap == d)
	if ap == d {
		i = c
		j = d
		k = aq
		goto a
	}
	O = aq
	goto A
B:
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	F = d
	P = o
ak:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto al
	}
	as = 0
am:
	if base.B2i32(cc == 0)|base.B2i32(as == 0) != 0 {
		goto an
	}
	at = F
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cw = m.G1
	if cw == 1 {
		t = c
		u = d
		v = O
		w = 2
		goto c
	}
	f = av
	goto C
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	cb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	F = ca
	P = cb
	goto ak
aq:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = P
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	av = 0
	goto i
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	as = cj
	goto am
an:
	m.StepsLeft = b - 1
	ck = Fn4807(m, F, P, 2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aq
	}
	at = ck
	goto ao
ap:
	av = at
	goto i
D:
	if c == 0 {
		n = c
		h = d
		e = f
		goto b
	}
	if c&3 != 0 {
		n = c
		h = d
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 == 27 {
		n = c
		h = r
		e = f
		goto b
	}
	if r&2048 != 0 {
		n = c
		h = r
		e = f
		goto b
	}
	Q = r
	goto E
F:
	R = 0
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	g = c
	T = o
	G = f
as:
	cI = m.G1
	if cI == 2 {
		goto at
	}
	H = R
au:
	cP = m.G1
	if cP != 0 {
		goto av
	}
	U = base.B2i32(g == 0)
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
	ax = U
	ay = R
ay:
	cR = m.G1
	if cR == 0 {
		goto az
	}
aA:
	cS = m.G1
	az = 0
	if base.B2i32(cS == az)|base.B2i32(H == az) != 0 {
		goto aB
	}
f:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(H == 1) != 0 {
		goto aC
	}
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(H == 2) != 0 {
		goto aF
	}
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c9 = m.G1
	if c9 == 1 {
		t = c
		u = Q
		v = f
		w = 3
		goto c
	}
	aC = aB
	goto G
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	cG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	g = cF
	T = cG
	G = cH
	goto as
g:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = W
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = G
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	aB = 0
	goto j
at:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	H = cO
	goto au
av:
	U = R
	goto aw
ax:
	if U != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = V & 31
	if aw == 27 {
		goto e
	}
	if V&2048 != 0 {
		goto e
	}
	ax = V
	ay = base.B2i32(aw != 5)
	goto ay
az:
	if ay != 0 {
		goto f
	}
	if ax&49152 == 0 {
		goto f
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		W = 0
		goto g
	}
	goto f
aC:
	m.StepsLeft = b - 1
	Fn4817(m, g, T, G)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cV = m.G1
	if cV == aA {
		W = aA
		goto g
	}
	goto aD
aE:
	aB = G
	goto j
aF:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		W = 2
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	db = base.B2i32(e == 0)
	if e == 0 {
		i = db
		j = h
		k = e
		goto a
	}
	aD = e & 3
	if aD != 0 {
		i = aD
		j = h
		k = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = base.B2i32(s&31 != 7)
	if s&31 != 7 {
		i = dc
		j = s
		k = e
		goto a
	}
	if s&8192 == 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(e+8)))
		m.StepsLeft = b
		return dd
	}
	m.StepsLeft = b
	return int32(uint32(s)>>15) & 127
I:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = df
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16795751, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		t = Y
		u = j
		v = k
		w = 4
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4309(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, c int32
	var T, v, w, x, y, z, A, aQ, aR, aS, aT, aU, aV, aW, l, aX int32
	var U, i, V, j, W, X, Y, n, aY, Z, aZ, a0, a1, a2, a3, a4 int32
	var a5, o, a6, a7, a8, a9, ba, bb, bc, bd, aa, be, bf, ab, bg, ac int32
	var bh, bi, bj, bk, bl, ad, bm, bn, bo, bp, bq, ae, br, B, bs, bt int32
	var C, bu, D, E, af, F, ag, bv, ah, p, q, ai, k, g, r, aj int32
	var bw, bx, ak, by, al, bz, s, G, bA, bB, bC, bD, bE, bF, bG, bH int32
	var t, bI, bJ, bK, bL, bM, bN, bO, bP, am, bQ, bR, an, bS, ao, bT int32
	var bU, bV, bW, bX, ap, bY, bZ, b0, b1, b2, aq, ar, b3, h, as, b4 int32
	var u, b5, b6, b7, b8, at, H, b9, au, av, aw, ax, ay, I, ca, az int32
	var aA, aB, aC, J, K, L, N, O, P, Q, R, S, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	d = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	c = l0
	T = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	l = d
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	n = T
k:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(l == Z) != 0 {
		goto l
	}
	B = n
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	E = B
	af = v
	F = w
	ag = x
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	ah = af
	p = y
	q = A
q:
	ai = E
	k = ah
	g = F
	r = ag
	aj = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto s
	}
	s = ai
	G = aj
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	h = s
v:
	as = 1
	b4 = m.G1
	if b4 != 0 {
		goto w
	}
	u = base.B2i32(h&as == 0)
x:
	b5 = m.G1
	if u|b5 == 0 {
		H = h >> (uint(as) % 32)
		goto y
	}
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	at = h
A:
	H = at
y:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ay = g
C:
	I = ay
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aI
	T = aP
	v = aJ
	w = aK
	x = aL
	y = aM
	z = aN
	A = aO
	goto g
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = S
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto i
j:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	i = c + 4
a:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V != 0 {
		goto F
	}
G:
	Y = 0
H:
	n = Y
	goto k
c:
	switch c {
	case 0:
		i = 17863916
		goto a
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if c&1 != 0 {
		goto K
	}
	U = 17865128
L:
	i = U
	goto a
J:
	i = 17863912
	goto a
I:
	i = 17863908
	goto a
K:
	U = 17863836
	goto L
F:
	j = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(j&3 == 0)&base.B2i32(W&8223 == 8194) != 0 {
		goto N
	}
	if W&31 != 28 {
		Y = j
		goto H
	}
N:
	X = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if X != 0 {
		j = X
		goto M
	}
	goto G
l:
	aZ = m.G1
	if aZ == 2 {
		goto O
	}
	o = n
P:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto Q
	}
	aa = 0
R:
	if base.B2i32(a6 == 0)|base.B2i32(aa == 0) != 0 {
		goto S
	}
	ab = o
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		K = n
		L = v
		N = w
		O = x
		P = y
		Q = z
		R = A
		S = 0
		goto b
	}
	B = ae
	goto m
O:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	o = a5
	goto P
V:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ad
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ad
	ae = 0
	goto d
Q:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aa = bd
	goto R
S:
	m.StepsLeft = b - 1
	be = Fn1616(m, o, 1005)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto V
	}
	ab = be
	goto T
U:
	ac = 1
	ae = ab<<(uint(ac)%32) | ac
	goto d
n:
	bt = *(*int32)(unsafe.Add(a, _consts[54]))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&1040384 != 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = bu
X:
	E = base.B2i32(D <= 0)
	af = C
	F = bt + B
	ag = D
	goto o
W:
	D = int32(uint32(C)>>13) & 127
	goto X
p:
	if E != 0 {
		I = F
		goto D
	}
	ah = 0
	p = c + 8
	q = c + 12
	goto q
s:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	ak = bx & 4064
	if ak != 0 {
		goto Y
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	al = by
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(al+k)))
	s = bz
	G = ak
	goto t
Y:
	al = p
	goto Z
u:
	bB = m.G1
	if bB == 2 {
		goto aa
	}
	t = s
ab:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto ac
	}
	am = 0
ad:
	if base.B2i32(bI == 0)|base.B2i32(am == 0) != 0 {
		goto ae
	}
	an = t
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	b3 = m.G1
	if b3 == ar {
		K = s
		L = k
		N = g
		O = r
		P = p
		Q = G
		R = q
		S = ar
		goto b
	}
	h = aq
	goto v
aa:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	t = bH
	goto ab
ah:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ap
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = t
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ap
	aq = 0
	goto e
ac:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	bQ = Fn1616(m, t, 1005)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ah
	}
	an = bQ
	goto af
ag:
	ao = 1
	aq = an<<(uint(ao)%32) | ao
	goto e
w:
	u = G
	goto x
z:
	m.StepsLeft = b - 1
	b7 = Fn2657(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = h
		L = k
		N = g
		O = r
		P = p
		Q = u
		R = q
		S = 2
		goto b
	}
	at = b7
	goto A
B:
	au = g + H
	av = int32(uint32(au*-862048943)>>15) | au*1520566272 ^ g
	aw = int32(uint32(av*461845907)>>21) | av*967612416
	ax = r - 1
	if ax != 0 {
		ai = H
		k = k + 4
		g = aw
		r = ax
		aj = u
		goto r
	}
	ay = aw
	goto C
E:
	az = 16
	aA = (int32(uint32(I)>>(uint(az)%32)) ^ I) * -2048144789
	aB = (int32(uint32(aA)>>13) ^ aA) * -1028477387
	aC = int32(uint32(aB)>>(uint(az)%32)) ^ aB
	J = 1
	m.StepsLeft = b
	return (int32(uint32(aC)>>(uint(J)%32))&1073741824|aC&1073741823)<<(uint(J)%32) | J
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bp, bq, br, bs, bt, n, bu, bv, bw, bx, by, bz, d, J, K int32
	var aE, L, aF, bA, bB, bC, bD, bE, bF, bG, f, bH, bI, o, N, w int32
	var bJ, aG, bK, bL, bM, bN, bO, O, bP, bQ, bR, bS, e, P, x, ah int32
	var bT, bU, bV, bW, bX, bY, bZ, aH, b0, b1, ai, b2, aI, aj, b3, aJ int32
	var b4, b5, ak, b6, b7, b8, b9, ca, cb, cc, cd, Q, ce, cf, cg, aK int32
	var ch, g, ci, aL, cj, ck, cl, R, cm, S, cn, p, co, cp, cq, cr int32
	var cs, q, ct, cu, cv, cw, cx, cy, al, aM, aN, aO, aP, aQ, cz, cA int32
	var cB, cC, cD, cE, cF, aR, cG, aS, aT, cH, cI, y, aU, z, A, cJ int32
	var cK, aV, aW, cL, cM, am, aX, cN, an, ao, ap, cO, cP, aY, cQ, aZ int32
	var aq, ar, cR, a0, cS, cT, cU, cV, cW, cX, cY, cZ, a1, c0, a2, c1 int32
	var c2, c3, c4, c5, c6, r, c7, c8, c9, da, as, db, B, dc, dd, de int32
	var df, dg, C, dh, di, dj, dk, dl, T, a3, a4, a5, a6, dm, dn, do int32
	var dp, dq, dr, ds, D, dt, du, at, dv, U, V, s, W, dw, a7, dx int32
	var dy, au, dz, av, dA, c, dB, dC, a8, dD, dE, h, X, E, dF, a9 int32
	var dG, dH, dI, F, dJ, dK, dL, aw, dM, ax, dN, dO, dP, ba, t, dQ int32
	var Y, Z, aa, ab, ac, dR, dS, dT, dU, dV, dW, G, dX, dY, dZ, bb int32
	var d0, u, d1, d2, bc, ay, d3, bd, d4, H, d5, be, d6, d7, d8, az int32
	var d9, ad, ea, bf, eb, ec, ed, ee, ef, ae, eg, eh, ei, ej, af, aA int32
	var aB, bg, ek, el, em, en, eo, ep, eq, bh, er, es, aC, et, bi, eu int32
	var ev, bj, ew, ex, ey, ez, eA, eB, eC, ag, eD, eE, eF, bk, eG, aD int32
	var eH, bl, eI, eJ, bm, bn, eK, i, j, k, l, eL, eM, eN, eO, eP int32
	var eQ, v, eR, eS, eT int32
	var bo int64
	_ = cS
	I = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	d = l0
	J = l1
	K = l2
	aE = I
	L = I
	aF = I
m:
	bA = m.G1
	if bA == 2 {
		goto n
	}
	f = I
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	N = aE
	w = aF
q:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(f == aG) != 0 {
		goto r
	}
	g = N
s:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	R = L
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	S = R
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	as = S
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	u = g
D:
	d1 = m.G1
	if d1 == 0 {
		goto E
	}
	H = as
F:
	d5 = m.G1
	if H != 0 {
		goto G
	}
	be = 1
H:
	if be != 0 {
		goto I
	}
	ad = u
J:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	aD = d
L:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	bm = ad
N:
	bn = bm
O:
	eK = m.G1
	if eK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	by = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = bu
	J = bz
	K = bv
	aE = bw
	L = bx
	aF = by
	goto m
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = l
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	m.StepsLeft = b
	return 0
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	f = bG
	goto o
p:
	bI = m.G0
	o = bI - 32
	m.G0 = o
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bo
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	N = o + 8
	w = o
	goto q
r:
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	e = N
	P = d
	x = J
	ah = K
R:
	bT = m.G1
	if bT == 2 {
		goto S
	}
	aH = 0
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	ai = ah
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	aj = P
X:
	b3 = m.G1
	aJ = 0
	if base.B2i32(b3 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto Y
	}
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	ak = aj
f:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		i = d
		j = N
		k = L
		l = 0
		goto a
	}
	g = aK
	goto s
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e = bP
	P = bQ
	x = bR
	ah = bS
	goto R
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aK = 0
	goto g
S:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aH = bZ
	goto T
U:
	m.StepsLeft = b - 1
	b1 = Fn600(m, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = -1073733627
	ai = b1
	goto V
W:
	if P != 0 {
		ak = P
		goto f
	}
	aI = 16938476
	if x == 0 {
		ak = aI
		goto f
	}
	aj = aI
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai<<22 | -1073733627
	b7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = x
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	*(*int32)(unsafe.Add(a, uint32(e+4))) = b7
	aK = e
	goto g
t:
	m.StepsLeft = b - 1
	Fn4765(m, g)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cj = m.G1
	if cj == aL {
		i = d
		j = g
		k = L
		l = aL
		goto a
	}
	goto u
v:
	cl = *(*int32)(unsafe.Add(a, _consts[70]))
	R = cl
	goto w
x:
	if R != 0 {
		as = R
		goto B
	}
	S = w + 28
	goto y
z:
	p = 0
	co = m.G1
	if co == 2 {
		goto ad
	}
	al = S
	aM = p
	aN = p
	aO = p
	aP = p
	aQ = p
ae:
	cz = m.G1
	if cz == 2 {
		goto af
	}
	aR = p
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	y = aM
	aU = aN
	z = aP
	A = aQ
ai:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	an = y
	ao = aU
	ap = A
ak:
	cO = m.G1
	if cO == 0 {
		goto al
	}
	aq = ao
	ar = aO
am:
	cR = m.G1
	a0 = 0
	if base.B2i32(cR == a0)|base.B2i32(aR == a0) != 0 {
		goto an
	}
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
h:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
c:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
i:
	da = m.G1
	if da == 1 {
		i = d
		j = g
		k = S
		l = 2
		goto a
	}
	goto A
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+20))
	al = ct
	aM = cu
	aN = cv
	aO = cy
	aP = cw
	aQ = cx
	goto ae
as:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ar
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	goto i
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aR = cF
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = aS + 32
	cH = *(*int32)(unsafe.Add(a, uint32(aT)))
	cI = *(*int32)(unsafe.Add(a, _consts[70]))
	y = cI
	aU = aT
	z = aS
	A = cH
	goto ai
aj:
	if y == 0 {
		goto at
	}
	if y != A {
		am = y
		goto e
	}
	goto c
e:
	aX = z + 45
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	an = am
	ao = base.B2i32(cN != 1)
	ap = aX
	goto ak
au:
	aW = aV + 12
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if A == cL {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aW)))
	am = cM
	goto e
at:
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	if aV != 0 {
		goto au
	}
	if A != 0 {
		am = 0
		goto e
	}
	goto c
al:
	if ao != 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = cP + 28
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ+24)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71]))) = 0
	aq = aZ + 88
	ar = aY
	goto am
an:
	m.StepsLeft = b - 1
	cS = Fn5860(m, aq)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto as
	}
	goto ao
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+24)))
	m.StepsLeft = b - 1
	Fn4418(m, cW+80)
	a = m.M
	b = m.StepsLeft
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cX != 0 {
		goto av
	}
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(z+32))) = an
	goto c
ar:
	a1 = z + 36
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	goto i
C:
	B = 0
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	T = g
	a3 = B
	a4 = B
	a5 = B
	a6 = B
ax:
	dm = m.G1
	if dm == 2 {
		goto ay
	}
	D = B
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	U = a3
	V = a4
	s = a5
	W = a6
aB:
	dw = m.G1
	a7 = 0
	if base.B2i32(dw == a7)|base.B2i32(D == a7) != 0 {
		goto aC
	}
	au = T
aD:
	dz = m.G1
	if dz != 0 {
		goto aE
	}
	av = base.B2i32(au == 0)
aF:
	dA = m.G1
	if dA == 0 {
		goto aG
	}
	h = av
	X = U
	E = V
aH:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	dH = m.G1
	if dH == 0 {
		goto aK
	}
	F = X
aL:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(D == 2) != 0 {
		goto aM
	}
	aw = s
aN:
	dM = m.G1
	if dM != 0 {
		goto aO
	}
	ax = E & 14
aP:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(D == 3) != 0 {
		goto aQ
	}
	ba = F
aR:
	t = ba
b:
	dQ = m.G1
	if dQ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		i = d
		j = g
		k = as
		l = 3
		goto a
	}
	u = bb
	goto D
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	di = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = dh
	a3 = dl
	a4 = di
	a5 = dk
	a6 = dj
	goto ax
d:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ac
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ab
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bb = 0
	goto j
ay:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	D = ds
	goto az
aA:
	du = m.G0
	at = du - 16
	m.G0 = at
	dv = *(*int32)(unsafe.Add(a, _consts[72]))
	U = 0
	V = dv
	s = at + 12
	W = at
	goto aB
aC:
	m.StepsLeft = b - 1
	dx = Fn3944(m, V, T, s)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		Y = T
		Z = U
		aa = V
		ab = s
		ac = 0
		goto d
	}
	au = dx
	goto aD
aE:
	av = au
	goto aF
aG:
	if av != 0 {
		t = U
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if c == 0 {
		t = c
		goto b
	}
	if c&3 != 0 {
		t = c
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 20 {
		t = c
		goto b
	}
	m.StepsLeft = b - 1
	dC = Fn1456(m, c)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		t = c
		goto b
	}
	a8 = c + 12
	dD = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = dD
	X = c
	E = dE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4337(m, h, X)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dG = m.G1
	if dG == a9 {
		Y = h
		Z = X
		aa = E
		ab = s
		ac = a9
		goto d
	}
	goto aJ
aK:
	dI = *(*int32)(unsafe.Add(a, _consts[73]))
	F = dI
	goto aL
aM:
	m.StepsLeft = b - 1
	dK = Fn606(m, h)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Y = h
		Z = F
		aa = E
		ab = s
		ac = 2
		goto d
	}
	aw = dK
	goto aN
aO:
	ax = E
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn4338(m, F, h, aw, ax)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		Y = h
		Z = F
		aa = ax
		ab = aw
		ac = 3
		goto d
	}
	ba = dO
	goto aR
aS:
	m.G0 = W + 16
	bb = t
	goto j
E:
	d2 = *(*int32)(unsafe.Add(a, _consts[70]))
	if d2 == 0 {
		goto aT
	}
aU:
	H = base.B2i32(u == 0)
	goto F
aT:
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = bc + 36
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bd = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd
	*(*int32)(unsafe.Add(a, uint32(w+28))) = bd
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if d4 == 0 {
		goto aV
	}
aW:
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(bc+32))) = 0
	goto aW
G:
	be = d5
	goto H
I:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto aX
	}
	az = u
aY:
	d9 = m.G1
	if d9 == 0 {
		bn = az
		goto O
	}
	ad = az
	goto J
aX:
	m.StepsLeft = b - 1
	d7 = Fn4335(m, u)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		i = d
		j = u
		k = H
		l = 4
		goto a
	}
	az = d7
	goto aY
K:
	bf = 0
	eb = m.G1
	if eb == 2 {
		goto aZ
	}
	af = d
	aA = J
	aB = K
	bg = bf
a0:
	ek = m.G1
	if ek == 2 {
		goto a1
	}
	bh = bf
a2:
	er = m.G1
	if er == 0 {
		goto a3
	}
	aC = bg
a4:
	et = m.G1
	bi = 0
	if base.B2i32(et == bi)|base.B2i32(bh == bi) != 0 {
		goto a5
	}
	bj = af
a6:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eG = m.G1
	if eG == 1 {
		i = d
		j = ad
		k = H
		l = 5
		goto a
	}
	aD = bk
	goto L
aZ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	eh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = eg
	aA = eh
	aB = ei
	bg = ej
	goto a0
a8:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aC
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bk = 0
	goto k
a1:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bh = eq
	goto a2
a3:
	es = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = es
	goto a4
a5:
	m.StepsLeft = b - 1
	eu = Fn3998(m, aC, af, aA, aB)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a8
	}
	bj = eu
	goto a6
a7:
	bk = bj
	goto k
M:
	bl = 1
	m.StepsLeft = b - 1
	eI = Fn4336(m, aD, bl)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == bl {
		i = aD
		j = ad
		k = H
		l = 6
		goto a
	}
	bm = eI
	goto N
P:
	m.G0 = w + 32
	m.StepsLeft = b
	return bn
}
func Fn4346(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bh, bi, bj, bk, bl, n, bm, bn, bo, bp, bq, c, an, o, ao int32
	var P, br, bs, bt, bu, bv, bw, bx, e, by, ap, aq, Q, g, bz, ar int32
	var as, bA, bB, bC, bD, bE, at, bF, bG, u, au, bH, v, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, av, bQ, bR, R, bS, aw, bT, bU, S, bV, bW int32
	var bX, bY, bZ, b0, ax, b1, b2, b3, ay, b4, w, b5, b6, f, b7, b8 int32
	var az, T, b9, x, ca, cb, cc, cd, ce, y, cf, cg, ch, ci, d, aA int32
	var aB, U, cj, ck, cl, cm, cn, co, cp, V, cq, aC, z, W, cr, aD int32
	var aE, A, X, cs, aF, Y, ct, aG, cu, cv, Z, cw, aH, cx, cy, cz int32
	var cA, aI, B, aa, ab, cB, cC, aJ, cD, ac, cE, cF, aK, cG, aL, aM int32
	var aN, aO, cH, cI, cJ, cK, cL, cM, C, cN, cO, cP, aP, aQ, cQ, D int32
	var cR, cS, ad, E, cT, aR, cU, cV, cW, aS, p, q, cX, aT, cY, cZ int32
	var c0, c1, c2, aU, c3, c4, F, aV, c5, G, c6, c7, c8, c9, da, db int32
	var dc, dd, aW, de, df, ae, dg, aX, dh, di, af, dj, dk, dl, dm, dn int32
	var do, aY, dp, dq, dr, aZ, ds, H, dt, a0, du, dv, dw, dx, dy, I int32
	var dz, dA, dB, dC, J, ag, ah, a1, dD, dE, dF, dG, dH, dI, dJ, a2 int32
	var dK, dL, ai, dM, a3, dN, dO, a4, dP, dQ, dR, dS, dT, dU, dV, K int32
	var dW, dX, dY, a5, dZ, a6, r, a7, aj, d0, d1, L, d2, a8, d3, d4 int32
	var d5, d6, d7, a9, d8, d9, N, ba, ea, O, eb, ec, ed, ee, ef, eg int32
	var eh, ei, bb, ej, ek, ak, el, bc, em, en, al, eo, ep, eq, er, es int32
	var et, bd, eu, ev, ew, be, ex, am, ey, bf, bg, ez, eA, eB, eC, h int32
	var i, j, k, l, eD, eE, eF, eG, eH, eI, s, eJ, eK, eL int32
	t = 0
	bh = m.G1
	if bh == 2 {
		goto l
	}
	c = l0
	an = t
	o = 1
	ao = t
	P = t
m:
	br = m.G1
	if br == 2 {
		goto n
	}
	e = t
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	Q = an
	g = ao
q:
	bz = m.G1
	ar = 0
	if base.B2i32(bz == ar)|base.B2i32(e == ar) != 0 {
		goto r
	}
	w = Q
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	f = P
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	T = w
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	D = T
y:
	cR = m.G1
	if cR == 0 {
		goto z
	}
	ad = D
	E = o
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	p = ad
	q = E
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	H = c
E:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	a6 = H
G:
	r = a6
	a7 = p
	aj = q
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	L = a7
J:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	am = aj
L:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	bg = am
N:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
b:
	eC = m.G1
	if eC == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = bm
	an = bq
	o = bp
	ao = bn
	P = bo
	goto m
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = l
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	m.StepsLeft = b
	return
n:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto o
p:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	Q = ap
	g = aq
	goto q
r:
	as = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	u = c
	au = as
U:
	bH = m.G1
	if bH != 0 {
		goto V
	}
	v = 0
W:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto X
	}
	av = as
Y:
	if base.B2i32(bI == 0)|base.B2i32(av == 0) != 0 {
		goto Z
	}
	R = u
aa:
	bS = m.G1
	if bS == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = Q
		j = o
		k = P
		l = 0
		goto a
	}
	w = ay
	goto s
ac:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = u
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = v
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	ay = 0
	goto c
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = bF
	au = bG
	goto U
V:
	v = au
	goto W
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = bP
	goto Y
Z:
	m.StepsLeft = b - 1
	bQ = Fn604(m, u)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ac
	}
	R = bQ
	goto aa
ab:
	if R < 0 {
		S = v
		goto d
	}
	aw = R & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	if bT <= aw {
		S = v
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw*12)+uint32(_consts[13])))
	S = bU
d:
	ay = S
	goto c
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	f = base.B2i32(b6 != 1)
	goto u
v:
	if f != 0 {
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w+71))))
	az = b8 & 1
	if az != 0 {
		goto b
	}
	T = az
	goto w
x:
	x = 0
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	d = c
	aA = x
	aB = x
	U = x
ae:
	cj = m.G1
	if cj == 2 {
		goto af
	}
	V = x
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	z = aA
	W = aB
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	A = z
	X = W
ak:
	cs = m.G1
	if A != 0 {
		goto al
	}
	aF = 1
am:
	Y = 0
	ct = m.G1
	if base.B2i32(ct == Y)|base.B2i32(V == Y) != 0 {
		goto an
	}
	aG = Y
ao:
	if aG != 0 {
		goto ap
	}
	Z = X
aq:
	cw = m.G1
	if cw == 0 {
		goto ar
	}
	B = A
	aa = Z
	ab = U
as:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 1) != 0 {
		goto at
	}
	ac = B
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
aw:
	aK = ac
ax:
	cG = m.G1
	if cG == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = 1
	cQ = m.G1
	if cQ == aQ {
		h = c
		i = T
		j = o
		k = f
		l = aQ
		goto a
	}
	D = aP
	goto y
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = cf
	aA = ci
	aB = cg
	U = ch
	goto ae
f:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	aP = 0
	goto e
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	V = cp
	goto ag
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aC & 3145728
	W = aC
	goto ai
aj:
	if z != 0 {
		aK = z
		goto ax
	}
	aD = 127
	aE = int32(uint32(W)>>22) & aD
	A = base.B2i32(aE != aD)
	X = aE
	goto ak
al:
	aF = cs
	goto am
an:
	aG = aF
	goto ao
ap:
	m.StepsLeft = b - 1
	cu = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aL = A
		aM = X
		aN = U
		aO = 0
		goto f
	}
	Z = cu
	goto aq
ar:
	aH = d + 12
	m.StepsLeft = b - 1
	cx = Fn611(m, Z)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cz&32 != 0 {
		goto az
	}
	aI = aH
aA:
	B = aI
	aa = cx
	ab = cy
	goto as
az:
	cA = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cA
	goto aA
at:
	m.StepsLeft = b - 1
	cC = Fn3992(m, B, ab, aa)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cD = m.G1
	if cD == aJ {
		aL = B
		aM = aa
		aN = ab
		aO = aJ
		goto f
	}
	ac = cC
	goto au
av:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac | cF&-3145729
	goto aw
ay:
	aP = aK
	goto e
z:
	cS = base.B2i32(D != 3145728)
	if D != 3145728 {
		goto b
	}
	ad = cS
	E = base.B2i32(o == 0)
	goto A
B:
	if E != 0 {
		r = c
		a7 = ad
		aj = E
		goto H
	}
	aR = c + 12
	cU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cV&32 != 0 {
		goto aB
	}
	aS = aR
aC:
	p = aS
	q = cU
	goto C
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cW
	goto aC
D:
	aT = 0
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	F = c
	aV = aT
aE:
	c5 = m.G1
	if c5 != 0 {
		goto aF
	}
	G = 0
aG:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	aW = aT
aI:
	if base.B2i32(c6 == 0)|base.B2i32(aW == 0) != 0 {
		goto aJ
	}
	ae = F
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		h = c
		i = p
		j = q
		k = f
		l = 2
		goto a
	}
	H = aZ
	goto E
aM:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = F
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = G
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	aZ = 0
	goto g
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	F = c3
	aV = c4
	goto aE
aF:
	G = aV
	goto aG
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn604(m, F)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aM
	}
	ae = de
	goto aK
aL:
	if ae < 0 {
		af = G
		goto h
	}
	aX = ae & 16777215
	dh = *(*int32)(unsafe.Add(a, _consts[12]))
	if dh <= aX {
		af = G
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(aX*12)+uint32(_consts[13])))
	af = di
h:
	aZ = af
	goto g
F:
	a0 = 0
	du = m.G1
	if du == 2 {
		goto aN
	}
	J = p
	ag = q
	ah = H
	a1 = a0
aO:
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	a2 = a0
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	ai = a1
aS:
	dM = m.G1
	a3 = 0
	if base.B2i32(dM == a3)|base.B2i32(a2 == a3) != 0 {
		goto aT
	}
	a4 = J
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		h = H
		i = p
		j = q
		k = f
		l = 3
		goto a
	}
	a6 = a5
	goto G
aN:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = dz
	ag = dA
	ah = dB
	a1 = dC
	goto aO
aW:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	a5 = 0
	goto i
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a2 = dJ
	goto aQ
aR:
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = dL
	goto aS
aT:
	m.StepsLeft = b - 1
	dN = Fn3998(m, ai, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aW
	}
	a4 = dN
	goto aU
aV:
	a5 = a4
	goto i
I:
	d1 = *(*int32)(unsafe.Add(a, _consts[74]))
	L = d1
	goto J
K:
	a8 = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	N = r
	ba = a8
aY:
	ea = m.G1
	if ea != 0 {
		goto aZ
	}
	O = 0
a0:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto a1
	}
	bb = a8
a2:
	if base.B2i32(eb == 0)|base.B2i32(bb == 0) != 0 {
		goto a3
	}
	ak = N
a4:
	el = m.G1
	if el == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = m.G1
	if ex == 1 {
		h = r
		i = L
		j = aj
		k = f
		l = 4
		goto a
	}
	am = be
	goto L
a6:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = N
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = O
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	be = 0
	goto j
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	N = d8
	ba = d9
	goto aY
aZ:
	O = ba
	goto a0
a1:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bb = ei
	goto a2
a3:
	m.StepsLeft = b - 1
	ej = Fn604(m, N)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a6
	}
	ak = ej
	goto a4
a5:
	if ak < 0 {
		al = O
		goto k
	}
	bc = ak & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[12]))
	if em <= bc {
		al = O
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(bc*12)+uint32(_consts[13])))
	al = en
k:
	be = al
	goto j
M:
	bf = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	bg = bf
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16921017, g)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = r
		i = L
		j = bg
		k = f
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = g + 16
	goto S
}
func Fn4441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, Q, R, S, g, T, U, V, W, X, Y, c, A, B int32
	var C, D, E, Z, aa, ab, ac, ad, ae, af, F, ag, ah, ai, aj, ak int32
	var al, n, o, j, p, q, am, G, an, ao, k, ap, aq, l, r, s int32
	var ar, H, as, t, at, I, d, u, v, au, J, av, w, aw, K, e int32
	var x, y, ax, L, ay, z, az, N, i, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	f = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	A = f
	B = f
	C = f
	D = f
	E = f
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	F = f
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	n = A
	o = B
	j = C
	p = D
	q = E
i:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(F == G) != 0 {
		goto j
	}
	k = j
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = T
	A = U
	B = V
	C = W
	D = Y
	E = X
	goto e
m:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = af
	goto g
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = ak + 1
	o = ah
	j = al
	p = aj
	q = ai
	goto i
j:
	m.StepsLeft = b - 1
	an = Fn4439(m, n, o, j, q, p)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto m
	}
	k = an
	goto k
l:
	if k == -1 {
		goto n
	}
	if k <= 0 {
		i = k
		goto a
	}
	l = 0
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == l {
		d = l
		goto b
	}
	s = r + 4
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	H = s + ar<<2
	if uint32(H) <= uint32(s) {
		d = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if as != at {
		goto p
	}
	d = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if u == 0 {
		e = d
		goto c
	}
	v = u + 4
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	J = v + au<<2
	if uint32(J) <= uint32(v) {
		e = d
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if av != aw {
		goto r
	}
	e = d | 2
c:
	x = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if x == 0 {
		i = e
		goto a
	}
	y = x + 4
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	L = y + ax<<2
	if uint32(L) <= uint32(y) {
		i = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if ay != az {
		goto t
	}
	i = e | 512
a:
	m.StepsLeft = b
	return i
n:
	aq = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	m.StepsLeft = b
	return -1
p:
	I = t + 4
	if uint32(I) < uint32(H) {
		t = I
		goto o
	}
	d = l
	goto b
r:
	K = w + 4
	if uint32(K) < uint32(J) {
		w = K
		goto q
	}
	e = d
	goto c
t:
	N = z + 4
	if uint32(N) < uint32(L) {
		z = N
		goto s
	}
	i = e
	goto a
}
func Fn4570(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aj, ak, al, am, an, d, ao, ap, aq, ar, as, h, k, u, D int32
	var v, at, au, av, aw, ax, ay, az, i, aA, Q, aB, aC, w, aD, R int32
	var S, E, aE, F, aF, aG, aH, aI, aJ, G, aK, aL, T, U, aM, aN int32
	var aO, aP, aQ, aR, aS, H, aT, V, aU, aV, x, I, aW, W, aX, aY int32
	var c, aZ, a0, a1, X, a2, a3, Y, Z, aa, a4, ab, a5, ac, ad, a6 int32
	var a7, a8, a9, ba, bb, J, bc, bd, be, K, ae, bf, L, bg, af, bh int32
	var ag, l, bi, y, bj, bk, bl, e, bm, z, bn, bo, bp, bq, N, br int32
	var bs, bt, bu, ah, bv, bw, n, o, p, bx, by, bz, bA, bB, bC, f int32
	var bD, bE, bF int32
	var bG, bH, O, A, bI, q, B, r, bJ, g, ai, j, P, s, t int64
	C = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	h = l0
	k = l1
	O = l2
	A = l3
	u = l4
	D = C
	v = C
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	i = C
j:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(i == Q) != 0 {
		goto k
	}
	q = A
l:
	aC = m.G1
	if aC != 0 {
		goto m
	}
	w = base.B2i32(q&1 == 0)
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	r = q
	E = w
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	L = E
r:
	bg = m.G1
	if bg == 0 {
		s = r
		l = L
		goto e
	}
	P = r
	af = L
s:
	bh = m.G1
	if bh != 0 {
		goto t
	}
	ag = base.I32_wrap_i64(P)
u:
	s = P
	l = ag
e:
	bi = m.G1
	if bi != 0 {
		goto v
	}
	y = k + 16
w:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	e = l
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	z = y
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
C:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
b:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	N = e
F:
	br = m.G1
	if br == 0 {
		goto G
	}
H:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
c:
	bu = m.G1
	if bu == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 36
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+32))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = ao
	k = as
	O = bG
	A = bH
	u = ap
	D = aq
	v = ar
	goto h
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 36
	m.StepsLeft = b
	return
i:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = az
	goto j
k:
	m.StepsLeft = b - 1
	bI = Fn4580(m, O, A)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		t = A
		n = D
		o = v
		p = 0
		goto a
	}
	q = bI
	goto l
m:
	w = D
	goto n
o:
	if w != 0 {
		P = q
		af = w
		goto s
	}
	B = q >> 1
	R = base.B2i32(2147483647 < uint64(B+1073741824))
	if R != 0 {
		r = B
		E = R
		goto p
	}
	S = 1
	s = B
	l = base.I32_wrap_i64(B)<<(uint(S)%32) | S
	goto e
q:
	F = 0
	aF = m.G1
	if aF == 2 {
		goto L
	}
	g = r
	T = F
	U = F
M:
	aM = m.G1
	if aM == 2 {
		goto N
	}
	H = F
O:
	aT = m.G1
	if aT == 0 {
		goto P
	}
	x = T
	I = U
Q:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(H == W) != 0 {
		goto R
	}
	c = x
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(H == 1) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bf = m.G1
	if bf == ae {
		t = r
		n = E
		o = v
		p = ae
		goto a
	}
	L = K
	goto r
L:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bJ = *(*int64)(unsafe.Add(a, uint32(G)))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g = bJ
	T = aL
	U = aK
	goto M
f:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ad
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	K = 0
	goto d
N:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	H = aS
	goto O
P:
	if !(uint64(g+1073741824) <= 2147483647) {
		aU = *(*int32)(unsafe.Add(a, _consts[57]))
		aV = *(*int32)(unsafe.Add(a, _consts[6]))
		x = aV
		I = aU
		goto Q
	}
	V = 1
	K = base.I32_wrap_i64(g)<<(uint(V)%32) | V
	goto d
R:
	m.StepsLeft = b - 1
	aX = Fn1440(m, x, I, 10, 20)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ac = x
		ad = 0
		goto f
	}
	c = aX
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0&-253953 | 90112
	goto U
V:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	a2 = m.G1
	if a2 == X {
		ac = c
		ad = X
		goto f
	}
	goto W
X:
	ai = g >> 63
	j = ai ^ g - ai
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&16384 != 0 {
		goto Y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = j
	if 4294967296 <= uint64(j) {
		goto Z
	}
	ab = base.B2i32(base.I32_wrap_i64(j) != 0)
aa:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ab
ab:
	if g < 0 {
		goto ac
	}
ad:
	K = c
	goto d
Y:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto ae
	}
	Z = 0
af:
	if 4294967296 <= uint64(j) {
		goto ag
	}
	aa = Z
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y&-229377 | aa
	goto ab
ae:
	Z = 32768
	goto af
ag:
	aa = 65536
	goto ah
Z:
	ab = 2
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 & -8193
	goto ad
t:
	ag = af
	goto u
v:
	y = v
	goto w
x:
	m.StepsLeft = b - 1
	bk = Fn4564(m, l)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = s
		n = l
		o = y
		p = 2
		goto a
	}
	e = bk
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	z = base.B2i32(e == 0)
	goto A
B:
	if z != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1499(m, u, e)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = s
		n = e
		o = z
		p = 3
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = h
	N = base.B2i32(h == 0)
	goto F
G:
	if N != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn1499(m, u, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		t = s
		n = N
		o = z
		p = 4
		goto a
	}
	goto c
J:
	ah = k + 28
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bw = bv & 51199
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bw)
	goto K
}
func Fn4577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, c, N int32
	var E, O, F, G, H, ar, as, at, au, av, aw, ax, l, ay, az, P int32
	var y, o, aA, Q, aB, aC, g, aD, R, S, h, n, i, aE, aF, z int32
	var aG, d, aH, aI, aJ, T, aK, I, aL, A, aM, aN, aO, J, aP, B int32
	var aQ, aR, aS, U, C, D, aT, V, aU, W, X, Y, K, aV, j, Z int32
	var aW, aX, aa, p, ab, q, ac, ad, ae, L, aY, aZ, a0, r, s, t int32
	var u, v, w, x, a1, a2, a3, a4, a5, a6, k, a7, a8, a9 int32
	e = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	N = e
	E = e
	O = e
	F = e
	G = e
	H = e
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	l = e
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	y = N
	o = O
j:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(l == Q) != 0 {
		goto k
	}
	g = E
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	h = F
	n = G
	i = H
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	z = y
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	d = z
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	I = c
v:
	aL = m.G1
	if aL == 0 {
		C = I
		D = d
		goto c
	}
	A = I
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	J = A
y:
	aP = m.G1
	if aP == 0 {
		C = J
		D = d
		goto c
	}
	B = J
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
	U = B
B:
	C = U
	D = d
c:
	aT = m.G1
	if aT == 0 {
		goto C
	}
	W = C
	X = D
D:
	Y = W
	K = X
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	j = Y
	Z = K
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	L = Z
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
K:
	a0 = m.G1
	if a0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = ak
	N = al
	E = aq
	O = am
	F = an
	G = ao
	H = ap
	goto f
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = ax
	goto h
i:
	az = m.G0
	P = az - 16
	m.G0 = P
	y = 1
	o = P
	goto j
k:
	m.StepsLeft = b - 1
	aB = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		r = c
		s = y
		t = E
		u = F
		v = G
		w = H
		x = 0
		goto a
	}
	g = aB
	goto l
m:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g+28))))
	S = R & 14336
	h = R
	n = base.B2i32(S == 2048)
	i = S
	goto n
o:
	if n != 0 {
		Y = c
		K = y
		goto E
	}
	aF = base.B2i32(i == 6144)
	if i == 6144 {
		j = c
		Z = aF
		goto G
	}
	z = h & 16384
	goto p
q:
	if z != 0 {
		C = c
		D = z
		goto c
	}
	d = int32(uint32(h)>>11)&7 - 1
	goto r
s:
	switch d {
	case 0:
	case 1:
		A = c
		goto w
	default:
		B = c
		goto z
	}
	goto t
u:
	m.StepsLeft = b - 1
	aJ = Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aK = m.G1
	if aK == T {
		r = c
		s = d
		t = g
		u = h
		v = n
		w = i
		x = T
		goto a
	}
	I = aJ
	goto v
x:
	m.StepsLeft = b - 1
	aN = Fn4578(m, A)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		r = A
		s = d
		t = g
		u = h
		v = n
		w = i
		x = 2
		goto a
	}
	J = aN
	goto y
A:
	m.StepsLeft = b - 1
	aR = Fn4579(m, B)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = B
		s = d
		t = g
		u = h
		v = n
		w = i
		x = 3
		goto a
	}
	U = aR
	goto B
C:
	V = g + 16
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	W = V
	X = aU
	goto D
F:
	m.G0 = o + 16
	m.StepsLeft = b
	return K
H:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	p = j + 4
b:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab != 0 {
		goto M
	}
N:
	ae = 0
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	L = aX
	goto I
d:
	switch j {
	case 0:
		p = 17863916
		goto b
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if j&1 != 0 {
		goto R
	}
	aa = 17865128
S:
	p = aa
	goto b
Q:
	p = 17863912
	goto b
P:
	p = 17863908
	goto b
R:
	aa = 17863836
	goto S
M:
	q = ab
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(q&3 == 0)&base.B2i32(ac&8223 == 8194) != 0 {
		goto U
	}
	if ac&31 != 28 {
		ae = q
		goto O
	}
U:
	ad = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ad != 0 {
		q = ad
		goto T
	}
	goto N
J:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16922462, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		r = j
		s = L
		t = g
		u = h
		v = n
		w = i
		x = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, C, i, j, ad int32
	var ae, aL, aM, aN, aO, aP, aQ, aR, k, aS, aT, T, l, D, aU, af int32
	var aV, aW, p, aX, ag, aY, aZ, U, a0, a1, a2, a3, a4, E, a5, a6 int32
	var a7, a8, e, c, d, ah, a9, ba, bb, bc, bd, be, bf, q, bg, ai int32
	var aj, r, bh, V, s, bi, ak, al, bj, bk, t, bl, bm, u, v, bn int32
	var am, bo, an, bp, F, bq, G, br, ao, bs, bt, W, bu, ap, aq, X int32
	var ar, bv, as, at, au, av, bw, bx, Y, by, bz, bA, H, I, J, K int32
	var L, bB, bC, bD, bE, bF, bG, N, bH, bI, bJ, Z, bK, f, bL, O int32
	var aa, bM, bN, P, aw, ax, bO, bP, bQ, bR, ab, ay, bS, bT, az, Q int32
	var g, ac, bU, bV, bW, bX, bY, bZ, aA, b0, w, x, y, z, A, b1 int32
	var b2, b3, b4, b5, b6, n, b7, b8, b9 int32
	var ca, R, cb, o, B int64
	S = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	C = l0
	i = l1
	j = l2
	ad = S
	ae = S
	R = 0
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	k = S
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	l = ad
	D = ae
k:
	aU = m.G1
	af = 0
	if base.B2i32(aU == af)|base.B2i32(k == af) != 0 {
		goto l
	}
m:
	aW = m.G1
	if aW != 0 {
		goto n
	}
	p = D + 8
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	o = R
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	f = j
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	Q = p
	g = i
	ac = l
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 4) != 0 {
		goto y
	}
	aA = g
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = aG
	i = aK
	j = aH
	ad = aI
	ae = aJ
	R = ca
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = A
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = B
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto i
j:
	aT = m.G0
	T = aT - 32
	m.G0 = T
	l = T + 8
	D = T
	goto k
l:
	m.StepsLeft = b - 1
	Fn4633(m, C, i, l)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = C
		x = i
		y = j
		z = l
		B = R
		A = 0
		goto a
	}
	goto m
n:
	p = C
	goto o
p:
	m.StepsLeft = b - 1
	cb = Fn4634(m, p)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aY = m.G1
	if aY == ag {
		w = p
		x = i
		y = j
		z = l
		B = R
		A = ag
		goto a
	}
	o = cb
	goto q
r:
	U = 0
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	e = j
	c = 32
	d = 17209152
	ah = U
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	q = U
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	aj = U
	r = ah
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	s = r
I:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(q == ak) != 0 {
		goto J
	}
	t = d
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	u = t
	v = s
e:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(q == 1) != 0 {
		goto M
	}
	F = u
N:
	bq = m.G1
	if bq != 0 {
		goto O
	}
	G = F + 16
P:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
	W = c
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
T:
	ap = G
	aq = W
	X = F
	ar = v
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	as = ap
	at = aq
	au = X
	av = ar
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	Y = as
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		w = p
		x = i
		y = j
		z = l
		B = o
		A = 2
		goto a
	}
	f = Z
	goto s
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = a5
	c = a6
	d = a7
	ah = a8
	goto C
c:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	Z = 0
	goto d
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	q = bf
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aj = base.B2i32(ai&2 == 0)
	r = ai
	goto G
H:
	if aj != 0 {
		u = d
		v = r
		goto e
	}
	if r&1 == 0 {
		as = e
		at = c
		au = d
		av = r
		goto W
	}
	V = c + 16
	if 320 < uint32(V) {
		u = d
		v = V
		goto e
	}
	s = V
	goto I
J:
	al = 0
	m.StepsLeft = b - 1
	bj = Fn1446(m, e, 2, al, d, s)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		H = e
		I = c
		J = d
		K = s
		L = al
		goto c
	}
	t = bj
	goto K
L:
	bm = base.B2i32(c == 0)
	if c == 0 {
		ap = bm
		aq = c
		X = t
		ar = s
		goto U
	}
	base.MemoryFill(m, t+16, int32(0), c)
	Z = t
	goto d
M:
	am = 0
	m.StepsLeft = b - 1
	bo = Fn1446(m, e, am, am, u, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	bp = m.G1
	if bp == an {
		H = e
		I = c
		J = u
		K = v
		L = an
		goto c
	}
	F = bo
	goto N
O:
	G = e
	goto P
Q:
	ao = 1
	m.StepsLeft = b - 1
	bs = Fn1441(m, ao, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ao {
		H = G
		I = c
		J = F
		K = v
		L = 2
		goto c
	}
	W = bs
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	goto T
V:
	Z = X
	goto d
X:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bx
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		H = Y
		I = at
		J = au
		K = av
		L = 3
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = f + 16
	aa = f + 12
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bM&2 == 0 {
		goto ac
	}
	P = O
ad:
	*(*int64)(unsafe.Add(a, uint32(P))) = 1
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(P+20))) = aw
	ax = P + 28
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	bP = bO&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bQ&aw == 0 {
		goto ae
	}
	ab = O
af:
	*(*int64)(unsafe.Add(a, uint32(ab))) = o
	ay = ab + 28
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	bT = bS & 51199
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bT)
	az = base.I32_wrap_i64(o)
	Q = az & 1
	g = az
	ac = aa
	goto u
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bN
	goto ad
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	ab = bR
	goto af
v:
	if Q != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if g&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1499(m, f, g)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = Q
		x = g
		y = f
		z = ac
		B = o
		A = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bY = Fn4560(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		w = Q
		x = g
		y = f
		z = ac
		B = o
		A = 4
		goto a
	}
	aA = bY
	goto z
A:
	m.G0 = D + 32
	m.StepsLeft = b
	return aA
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, C, i, j, ad int32
	var ae, aL, aM, aN, aO, aP, aQ, aR, k, aS, aT, T, l, D, aU, af int32
	var aV, aW, p, aX, ag, aY, aZ, U, a0, a1, a2, a3, a4, E, a5, a6 int32
	var a7, a8, e, c, d, ah, a9, ba, bb, bc, bd, be, bf, q, bg, ai int32
	var aj, r, bh, V, s, bi, ak, al, bj, bk, t, bl, bm, u, v, bn int32
	var am, bo, an, bp, F, bq, G, br, ao, bs, bt, W, bu, ap, aq, X int32
	var ar, bv, as, at, au, av, bw, bx, Y, by, bz, bA, H, I, J, K int32
	var L, bB, bC, bD, bE, bF, bG, N, bH, bI, bJ, Z, bK, f, bL, O int32
	var aa, bM, bN, P, aw, ax, bO, bP, bQ, bR, ab, ay, bS, bT, az, Q int32
	var g, ac, bU, bV, bW, bX, bY, bZ, aA, b0, w, x, y, z, A, b1 int32
	var b2, b3, b4, b5, b6, n, b7, b8, b9 int32
	var ca, R, cb, o, B int64
	S = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	C = l0
	i = l1
	j = l2
	ad = S
	ae = S
	R = 0
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	k = S
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	l = ad
	D = ae
k:
	aU = m.G1
	af = 0
	if base.B2i32(aU == af)|base.B2i32(k == af) != 0 {
		goto l
	}
m:
	aW = m.G1
	if aW != 0 {
		goto n
	}
	p = D + 8
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	o = R
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	f = j
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	Q = p
	g = i
	ac = l
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 4) != 0 {
		goto y
	}
	aA = g
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = aG
	i = aK
	j = aH
	ad = aI
	ae = aJ
	R = ca
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = A
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = B
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto i
j:
	aT = m.G0
	T = aT - 32
	m.G0 = T
	l = T + 8
	D = T
	goto k
l:
	m.StepsLeft = b - 1
	Fn4633(m, C, i, l)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = C
		x = i
		y = j
		z = l
		B = R
		A = 0
		goto a
	}
	goto m
n:
	p = C
	goto o
p:
	m.StepsLeft = b - 1
	cb = Fn4635(m, p)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aY = m.G1
	if aY == ag {
		w = p
		x = i
		y = j
		z = l
		B = R
		A = ag
		goto a
	}
	o = cb
	goto q
r:
	U = 0
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	e = j
	c = 32
	d = 17209152
	ah = U
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	q = U
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	aj = U
	r = ah
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	s = r
I:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(q == ak) != 0 {
		goto J
	}
	t = d
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	u = t
	v = s
e:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(q == 1) != 0 {
		goto M
	}
	F = u
N:
	bq = m.G1
	if bq != 0 {
		goto O
	}
	G = F + 16
P:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
	W = c
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
T:
	ap = G
	aq = W
	X = F
	ar = v
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	as = ap
	at = aq
	au = X
	av = ar
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	Y = as
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		w = p
		x = i
		y = j
		z = l
		B = o
		A = 2
		goto a
	}
	f = Z
	goto s
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = a5
	c = a6
	d = a7
	ah = a8
	goto C
c:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	Z = 0
	goto d
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	q = bf
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aj = base.B2i32(ai&2 == 0)
	r = ai
	goto G
H:
	if aj != 0 {
		u = d
		v = r
		goto e
	}
	if r&1 == 0 {
		as = e
		at = c
		au = d
		av = r
		goto W
	}
	V = c + 16
	if 320 < uint32(V) {
		u = d
		v = V
		goto e
	}
	s = V
	goto I
J:
	al = 0
	m.StepsLeft = b - 1
	bj = Fn1446(m, e, 2, al, d, s)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		H = e
		I = c
		J = d
		K = s
		L = al
		goto c
	}
	t = bj
	goto K
L:
	bm = base.B2i32(c == 0)
	if c == 0 {
		ap = bm
		aq = c
		X = t
		ar = s
		goto U
	}
	base.MemoryFill(m, t+16, int32(0), c)
	Z = t
	goto d
M:
	am = 0
	m.StepsLeft = b - 1
	bo = Fn1446(m, e, am, am, u, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	bp = m.G1
	if bp == an {
		H = e
		I = c
		J = u
		K = v
		L = an
		goto c
	}
	F = bo
	goto N
O:
	G = e
	goto P
Q:
	ao = 1
	m.StepsLeft = b - 1
	bs = Fn1441(m, ao, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ao {
		H = G
		I = c
		J = F
		K = v
		L = 2
		goto c
	}
	W = bs
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = W
	goto T
V:
	Z = X
	goto d
X:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = bx
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		H = Y
		I = at
		J = au
		K = av
		L = 3
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = f + 16
	aa = f + 12
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bM&2 == 0 {
		goto ac
	}
	P = O
ad:
	*(*int64)(unsafe.Add(a, uint32(P))) = 1
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(P+20))) = aw
	ax = P + 28
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	bP = bO&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bP)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bQ&aw == 0 {
		goto ae
	}
	ab = O
af:
	*(*int64)(unsafe.Add(a, uint32(ab))) = o
	ay = ab + 28
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	bT = bS & 51199
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bT)
	az = base.I32_wrap_i64(o)
	Q = az & 1
	g = az
	ac = aa
	goto u
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bN
	goto ad
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	ab = bR
	goto af
v:
	if Q != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if g&2 != 0 {
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn1499(m, f, g)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = Q
		x = g
		y = f
		z = ac
		B = o
		A = 3
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	bY = Fn4579(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		w = Q
		x = g
		y = f
		z = ac
		B = o
		A = 4
		goto a
	}
	aA = bY
	goto z
A:
	m.G0 = D + 32
	m.StepsLeft = b
	return aA
}
func Fn4717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, W, X, Y, Z, aa, r, ab, ac, ad, ae, f, F, x, y, af int32
	var ag, ah, ai, aj, ak, al, g, am, an, G, h, ao, H, ap, aq, d int32
	var ar, as, o, I, at, s, au, av, aw, ax, ay, z, az, aA, aB, t int32
	var A, J, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK, B, aL, L, N int32
	var aM, aN, O, aO, aP, aQ, aR, aS, aT, aU, C, aV, aW, aX, P, Q int32
	var aY, e, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, R, D, a8, a9 int32
	var u, ba, bb, bc, p, n, bd, be, bf, v, bg, bh, bi, bj, bk, bl int32
	var bm, bn, E, bo, bp, bq, br, bs, bt, bu, bv, S, bw, bx, by, bz int32
	var bA, bB, bC, T, bD, bE, bF, bG, bH, bI, bJ, U, V, bK, bL, bM int32
	var i, j, k, l, bN, bO, bP, bQ, bR, bS, w, bT, bU, bV int32
	q = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	f = l0
	F = q
	x = q
	y = q
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	g = q
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	h = F
i:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(g == H) != 0 {
		goto j
	}
	d = y
k:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto l
	}
	o = base.B2i32(d == 0)
m:
	if o != 0 {
		goto n
	}
	I = 1
o:
	if I != 0 {
		goto p
	}
	R = f
	D = o
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	u = R
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 3) != 0 {
		goto t
	}
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	p = u
	n = D
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 4) != 0 {
		goto w
	}
	v = p
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 5) != 0 {
		goto y
	}
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	U = v
	V = n
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 6) != 0 {
		goto C
	}
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f = ab
	F = ac
	x = ae
	y = ad
	goto e
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = l
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto g
h:
	an = m.G0
	G = an - 32
	m.G0 = G
	h = G
	goto i
j:
	m.StepsLeft = b - 1
	ap = Fn1043(m, f, 17211280)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		i = f
		j = x
		k = y
		l = 0
		goto a
	}
	d = ap
	goto k
l:
	o = x
	goto m
n:
	I = ar
	goto o
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	e = o
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	c = f
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	R = c
	D = e
	goto q
F:
	s = 0
	au = m.G1
	if au == 2 {
		goto M
	}
	t = s
	A = s
	J = s
N:
	aC = m.G1
	if aC == 2 {
		goto O
	}
	K = s
P:
	aJ = m.G1
	if aJ == 0 {
		goto Q
	}
	B = J
R:
	aL = m.G1
	L = 0
	if base.B2i32(aL == L)|base.B2i32(K == L) != 0 {
		goto S
	}
	O = t
T:
	aO = m.G1
	if aO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	aY = m.G1
	if aY == Q {
		i = f
		j = o
		k = d
		l = Q
		goto a
	}
	e = P
	goto G
M:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	t = az
	A = aA
	J = aB
	goto N
V:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	P = 0
	goto c
O:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aI
	goto P
Q:
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	B = aK
	goto R
S:
	N = 0
	m.StepsLeft = b - 1
	aM = Fn4007(m, B, t, A, N)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto V
	}
	O = aM
	goto T
U:
	P = O
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	goto I
J:
	m.StepsLeft = b - 1
	a1 = Fn4715(m, 5, h, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		i = f
		j = e
		k = d
		l = 2
		goto a
	}
	c = a1
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	if a4 == c {
		p = c
		n = e
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a5 == c {
		p = c
		n = e
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[77]))
	if a6 == c {
		p = c
		n = e
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a7 != c {
		U = c
		V = e
		goto B
	}
	m.G0 = h + 32
	m.StepsLeft = b
	return e
r:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = a9
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16808850, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		i = u
		j = D
		k = d
		l = 3
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	be = Fn4689(m, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = p
		j = n
		k = d
		l = 4
		goto a
	}
	v = be
	goto x
y:
	bh = m.G1
	if bh == 2 {
		goto W
	}
	E = v
X:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto Y
	}
	S = 0
Z:
	if base.B2i32(bo == 0)|base.B2i32(S == 0) != 0 {
		goto aa
	}
ab:
	bx = m.G1
	if bx == 0 {
		goto ac
	}
ad:
	bI = m.G1
	if bI == 1 {
		i = v
		j = n
		k = d
		l = 5
		goto a
	}
	goto z
W:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	E = bn
	goto X
ae:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + T
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = E
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + T
	goto ad
Y:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	S = bv
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1149(m, E, 6, 10)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn1035(m, 16783607, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = U
		j = V
		k = d
		l = 6
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, p, q, c, R int32
	var S, aL, aM, aN, aO, aP, aQ, aR, e, aS, aT, T, aU, u, r, aV int32
	var v, aW, U, V, aX, aY, aZ, a0, a1, W, a2, a3, g, X, a4, a5 int32
	var a6, a7, a8, a9, ba, Y, bb, bc, C, bd, be, D, bf, Z, aa, bg int32
	var bh, ab, ac, bi, bj, bk, bl, bm, bn, bo, ad, bp, bq, br, ae, bs int32
	var E, bt, w, af, bu, l, bv, bw, ag, bx, x, by, ah, bz, bA, bB int32
	var bC, bD, ai, bE, bF, s, aj, bG, bH, bI, bJ, bK, bL, bM, ak, bN int32
	var bO, F, bP, al, bQ, bR, am, bS, bT, bU, bV, bW, bX, bY, an, bZ int32
	var b0, b1, ao, b2, f, b3, b4, b5, y, b6, G, b7, b8, b9, ca, cb int32
	var H, cc, cd, ce, I, d, ap, cf, cg, ch, ci, cj, ck, cl, J, cm int32
	var cn, K, aq, z, co, cp, cq, ar, cr, cs, L, ct, A, cu, cv, as int32
	var cw, at, cx, au, av, cy, cz, cA, cB, cC, cD, N, cE, cF, cG, aw int32
	var cH, O, cI, cJ, cK, ax, cL, cM, ay, n, az, P, cN, Q, cO, cP int32
	var cQ, cR, aA, cS, cT, h, i, j, k, cU, cV, cW, cX, cY, cZ, t int32
	var c0, c1, c2 int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	p = l0
	q = l1
	c = l2
	R = B
	S = B
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = B
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	u = R
	r = S
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	U = 0
	if base.B2i32(aW == U)|base.B2i32(e == U) != 0 {
		goto p
	}
	E = q
q:
	bt = m.G1
	if bt == 0 {
		n = E
		az = c
		P = v
		goto r
	}
	w = E
	af = v
s:
	bu = m.G1
	if bu != 0 {
		goto t
	}
	l = r + 15
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	x = w
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	f = x
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	y = l
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 4) != 0 {
		goto B
	}
	O = c
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 5) != 0 {
		goto D
	}
	ax = f
E:
	cL = m.G1
	if cL == 0 {
		goto F
	}
	ay = y
G:
	n = ax
	az = O
	P = ay
r:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	Q = az
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
b:
	cR = m.G1
	if cR == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aG
	q = aK
	c = aH
	R = aI
	S = aJ
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = k
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	m.StepsLeft = b
	return
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto k
l:
	aT = m.G0
	T = aT - 16
	m.G0 = T
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	u = base.B2i32(aU != q)
	r = T
	goto m
n:
	if u != 0 {
		w = q
		af = u
		goto s
	}
	v = 1
	goto o
p:
	V = 0
	aX = m.G1
	if aX == 2 {
		goto O
	}
	g = c
	X = V
P:
	a4 = m.G1
	if a4 == 2 {
		goto Q
	}
	Y = V
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	C = X
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	D = C
V:
	bf = m.G1
	Z = 0
	if base.B2i32(bf == Z)|base.B2i32(Y == Z) != 0 {
		goto W
	}
	ab = g
X:
	ac = ab
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		h = q
		i = c
		j = v
		k = 0
		goto a
	}
	E = ae
	goto q
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = a2
	X = a3
	goto P
aa:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = D
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ae = 0
	goto c
Q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Y = ba
	goto R
S:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	C = base.B2i32(bc&51200 == 2048)
	goto T
U:
	if C != 0 {
		ac = g
		goto Y
	}
	m.StepsLeft = b - 1
	be = Fn2806(m, g)
	a = m.M
	b = m.StepsLeft
	D = be
	goto V
W:
	aa = 1
	m.StepsLeft = b - 1
	bg = Fn3985(m, D, g, aa)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == aa {
		goto aa
	}
	ab = bg
	goto X
Z:
	ae = ac
	goto c
t:
	l = af
	goto u
v:
	m.StepsLeft = b - 1
	bw = Fn4764(m, w, l, 2766)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bx = m.G1
	if bx == ag {
		h = w
		i = c
		j = l
		k = ag
		goto a
	}
	x = bw
	goto w
x:
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	s = x
	aj = ah
ac:
	bG = m.G1
	if bG == 2 {
		goto ad
	}
	ak = ah
ae:
	bN = m.G1
	if bN == 0 {
		goto af
	}
	F = aj
ag:
	bP = m.G1
	al = 0
	if base.B2i32(bP == al)|base.B2i32(ak == al) != 0 {
		goto ah
	}
	am = s
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b2 = m.G1
	if b2 == 1 {
		h = x
		i = c
		j = l
		k = 2
		goto a
	}
	f = ao
	goto y
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = bE
	aj = bF
	goto ac
ak:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = s
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = F
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	ao = 0
	goto d
ad:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	goto ae
af:
	m.StepsLeft = b - 1
	bO = Fn2806(m, s)
	a = m.M
	b = m.StepsLeft
	F = bO
	goto ag
ah:
	m.StepsLeft = b - 1
	bQ = Fn4012(m, F, s)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ak
	}
	am = bQ
	goto ai
aj:
	ao = am
	goto d
z:
	m.StepsLeft = b - 1
	b4 = Fn4020(m, f, 16889216, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = f
		i = c
		j = l
		k = 3
		goto a
	}
	y = b4
	goto A
B:
	G = 0
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	I = f
	d = c
	ap = G
am:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	J = G
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	aq = G
	z = ap
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
as:
	cq = m.G1
	ar = 0
	if base.B2i32(cq == ar)|base.B2i32(J == ar) != 0 {
		goto at
	}
	L = d
au:
	ct = m.G1
	if ct == 0 {
		goto av
	}
aw:
	A = L
ax:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(J == 1) != 0 {
		goto ay
	}
	at = A
az:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cH = m.G1
	if cH == 1 {
		h = f
		i = c
		j = y
		k = 4
		goto a
	}
	O = aw
	goto C
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = cc
	d = cd
	ap = ce
	goto am
f:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = av
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aw = 0
	goto e
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	J = cl
	goto ao
ap:
	cn = m.G0
	K = cn - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	aq = base.B2i32(d == 0)
	z = K
	goto aq
ar:
	if aq != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if cp&31 == 5 {
		A = d
		goto ax
	}
g:
	goto as
at:
	m.StepsLeft = b - 1
	cr = Fn2845(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		au = d
		av = 0
		goto f
	}
	L = cr
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = L
	goto aw
ay:
	m.StepsLeft = b - 1
	cv = Fn4079(m, I, A)
	a = m.M
	b = m.StepsLeft
	as = 1
	cw = m.G1
	if cw == as {
		au = A
		av = as
		goto f
	}
	at = cv
	goto az
aA:
	m.G0 = z + 16
	aw = at
	goto e
D:
	m.StepsLeft = b - 1
	cJ = Fn3979(m, f)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		h = f
		i = O
		j = y
		k = 5
		goto a
	}
	ax = cJ
	goto E
F:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	ay = cM
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(p+76))) = n
	Q = base.B2i32(n == 0)
	goto I
J:
	if Q != 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1499(m, p, n)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = n
		i = Q
		j = P
		k = 6
		goto a
	}
	goto b
M:
	aA = p + 75
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cT = P | cS&254
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cT)
	m.G0 = r + 16
	goto N
}
func Fn4784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a8, a9, ba, bb, bc, A, bd, be, bf, bg, d, ai, aj, ak, bh int32
	var bi, bj, bk, bl, bm, bn, g, bo, bp, B, al, N, am, C, O, an int32
	var ao, P, ap, aq, Q, ar, as, R, at, au, bq, S, av, aw, br, n int32
	var ax, h, o, bs, bt, ay, bu, bv, bw, az, aA, aB, bx, aC, by, D int32
	var p, bz, aD, aE, bA, bB, bC, bD, bE, aF, bF, bG, q, aG, bH, bI int32
	var bJ, bK, bL, bM, bN, aH, bO, aI, E, T, bP, aJ, aK, bQ, bR, F int32
	var bS, aL, bT, bU, U, bV, bW, bX, bY, bZ, b0, aM, b1, b2, b3, aN int32
	var b4, G, b5, b6, aO, b7, b8, f, i, r, b9, aP, ca, aQ, cb, cc int32
	var cd, ce, cf, aR, cg, ch, j, aS, ci, cj, ck, cl, cm, cn, co, H int32
	var cp, I, cq, cr, cs, s, ct, aT, cu, cv, t, cw, V, W, cx, aU int32
	var cy, cz, aV, aW, cA, cB, cC, X, Y, Z, cD, cE, cF, cG, cH, cI int32
	var aX, cJ, cK, cL, aY, cM, e, cN, aZ, cO, cP, cQ, cR, cS, a0, cT int32
	var cU, k, a1, cV, cW, cX, cY, cZ, c0, c1, J, c2, K, c3, c4, c5 int32
	var u, c6, a2, c7, c8, v, c9, aa, ab, da, a3, db, dc, a4, a5, dd int32
	var de, df, ac, ad, ae, dg, dh, di, dj, dk, dl, a6, dm, dn, do, a7 int32
	var dp, c, dq, af, dr, ag, ds, dt, du, ah, dv, w, x, y, z, dw int32
	var dx, dy, dz, dA, dB, L, dC, dD, dE int32
	_ = dt
	l = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	d = l0
	ai = l
	aj = l
	ak = l
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	g = l
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	n = ai
	ax = l
	h = aj
	o = ak
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	D = n
	p = h
r:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(g == aD) != 0 {
		goto s
	}
	G = d
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
v:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	f = G
	i = D
	r = p
d:
	b9 = m.G1
	if i != 0 {
		goto z
	}
	aP = 1
A:
	if aP == 0 {
		ah = r
		goto e
	}
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	e = r
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	c = i
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	ag = c
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	ah = e
e:
	dv = m.G1
	if dv == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d = bd
	ai = be
	aj = bf
	ak = bg
	goto l
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = z
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	m.StepsLeft = b
	return 0
m:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	g = bn
	goto n
o:
	bp = m.G0
	B = bp - 16
	m.G0 = B
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	N = 0
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am <= N {
		S = N
		goto f
	}
	if 170 < uint32(d) {
		goto K
	}
	C = d
L:
	O = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = 1
	ao = am - an
	P = C & ao
	ap = *(*int32)(unsafe.Add(a, uint32(O+P<<3)))
	if C != int32(uint32(ap)>>(uint(an)%32)) {
		goto M
	}
	au = P
N:
	bq = *(*int32)(unsafe.Add(a, uint32(O+au<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bq
	S = 1
f:
	av = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if S != 0 {
		goto O
	}
	aw = 0
P:
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	n = aw
	ax = br
	h = av
	o = B
	goto p
K:
	C = int32(uint32(d) >> 4)
	goto L
M:
	aq = P
	Q = 1
	ar = ap
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar&1 == 0 {
		S = N
		goto f
	}
	as = 1
	R = (aq + Q) & ao
	at = *(*int32)(unsafe.Add(a, uint32(O+R<<3)))
	if C != int32(uint32(at)>>(uint(as)%32)) {
		aq = R
		Q = Q + as
		ar = at
		goto Q
	}
	au = R
	goto N
O:
	aw = av
	goto P
q:
	if ax != 0 {
		f = d
		i = n
		r = h
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	if bu == bw {
		f = d
		i = n
		r = h
		goto d
	}
	az = 0
	aA = base.B2i32(n == az)
	if aA == az {
		goto R
	}
	aC = aA
S:
	by = *(*int32)(unsafe.Add(a, _consts[80]))
	D = aC
	p = by
	goto r
R:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	bx = base.B2i32(aB == 1)
	if aB == 1 {
		ah = h
		goto e
	}
	aC = bx
	goto S
s:
	aE = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	q = d
	aG = aE
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	aH = aE
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	E = q
	T = aG
Y:
	bP = m.G1
	aJ = 0
	if base.B2i32(bP == aJ)|base.B2i32(aH == aJ) != 0 {
		goto Z
	}
	F = E
aa:
	bS = m.G1
	if bS == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G1
	if b4 == 1 {
		w = d
		x = D
		y = p
		z = 0
		goto a
	}
	G = aN
	goto t
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	q = bF
	aG = bG
	goto U
ac:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = T
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	aN = 0
	goto g
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aH = bN
	goto W
X:
	if 170 < uint32(q) {
		goto ad
	}
	aI = q
ae:
	E = aI
	T = 0
	goto Y
ad:
	aI = int32(uint32(q) >> 4)
	goto ae
Z:
	aK = 0
	m.StepsLeft = b - 1
	bQ = Fn4333(m, E, aK)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ac
	}
	F = bQ
	goto aa
ab:
	if F == 0 {
		U = T
		goto h
	}
	aL = F + 12
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bT&32 == 0 {
		U = aL
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	U = bU
h:
	aN = U
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16795004, o)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b7 = m.G1
	if b7 == aO {
		w = G
		x = D
		y = p
		z = aO
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = b9
	goto A
B:
	aQ = 0
	cb = m.G1
	if cb == 2 {
		goto af
	}
	j = 12
	aS = aQ
ag:
	ci = m.G1
	if ci == 2 {
		goto ah
	}
	H = aQ
ai:
	cp = m.G1
	if cp != 0 {
		goto aj
	}
	I = base.B2i32(j < 0)
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	s = I
am:
	ct = m.G1
	aT = 0
	if base.B2i32(ct == aT)|base.B2i32(H == aT) != 0 {
		goto an
	}
	t = j
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	V = t
	W = s
aq:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(H == 1) != 0 {
		goto ar
	}
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	aV = V
	aW = W
au:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(H == 2) != 0 {
		goto av
	}
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cM = m.G1
	if cM == 1 {
		w = f
		x = i
		y = r
		z = 2
		goto a
	}
	e = aY
	goto C
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j = cg
	aS = ch
	goto ag
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Z
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Y
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aY = 0
	goto i
ah:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	H = co
	goto ai
aj:
	I = aS
	goto ak
al:
	if I != 0 {
		V = j
		W = I
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+552)))
	s = cs
	goto am
an:
	m.StepsLeft = b - 1
	cu = Fn1430(m, s, j)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		X = j
		Y = s
		Z = 0
		goto b
	}
	t = cu
	goto ao
ap:
	if t == 0 {
		aV = t
		aW = s
		goto au
	}
	aY = t
	goto i
ar:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cy = m.G1
	if cy == aU {
		X = V
		Y = W
		Z = aU
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = aV
		Y = aW
		Z = 2
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aZ = 0
	cO = m.G1
	if cO == 2 {
		goto ay
	}
	k = 32
	a1 = aZ
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	J = aZ
aB:
	c2 = m.G1
	if c2 != 0 {
		goto aC
	}
	K = base.B2i32(k < 0)
aD:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
	u = K
aF:
	c6 = m.G1
	a2 = 0
	if base.B2i32(c6 == a2)|base.B2i32(J == a2) != 0 {
		goto aG
	}
	v = k
aH:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
	aa = v
	ab = u
aJ:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(J == 1) != 0 {
		goto aK
	}
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	a4 = aa
	a5 = ab
aN:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(J == 2) != 0 {
		goto aO
	}
aP:
	df = m.G1
	if df == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dp = m.G1
	if dp == 1 {
		w = f
		x = i
		y = e
		z = 3
		goto a
	}
	c = a7
	goto E
ay:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	cU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	k = cT
	a1 = cU
	goto az
c:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ac
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ad
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	a7 = 0
	goto j
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	J = c1
	goto aB
aC:
	K = a1
	goto aD
aE:
	if K != 0 {
		aa = k
		ab = K
		goto aJ
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+552)))
	u = c5
	goto aF
aG:
	m.StepsLeft = b - 1
	c7 = Fn1430(m, u, k)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		ac = k
		ad = u
		ae = 0
		goto c
	}
	v = c7
	goto aH
aI:
	if v == 0 {
		a4 = v
		a5 = u
		goto aN
	}
	a7 = v
	goto j
aK:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	db = m.G1
	if db == a3 {
		ac = aa
		ad = ab
		ae = a3
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ac = a4
		ad = a5
		ae = 2
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2775
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2778
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	dr = *(*int32)(unsafe.Add(a, _consts[79]))
	ag = dr
	goto G
H:
	m.StepsLeft = b - 1
	dt = Fn4373(m, ag, f, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = f
		x = ag
		y = e
		z = 4
		goto a
	}
	goto I
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return ah
}
func Fn4983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aq, ar, as, at, au, h, av, aw, ax, ay, az, c, d, K, o int32
	var L, aA, aB, aC, aD, aE, aF, aG, u, aH, aI, N, aJ, e, f, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, O, v, P, p, w int32
	var Q, R, x, S, T, y, U, V, z, W, X, aW, A, g, B, Y int32
	var Z, C, aa, q, D, ab, ac, E, ad, ae, F, af, ag, G, ah, ai int32
	var aX, H, I, J, i, aY, r, aj, ak, aZ, s, t, a0, al, a1, j int32
	var k, a2, am, a3, a4, an, ao, ap, a5, a6, a7, a8, a9, ba, l, bb int32
	var bc, bd int32
	n = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	d = l1
	K = n
	o = n
	L = n
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	u = n
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	e = K
	f = L
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	s = e
	t = o
n:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(u == al) != 0 {
		goto o
	}
p:
	j = s
	k = t
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = av
	d = aw
	K = ax
	o = az
	L = ay
	goto h
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ap
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ao
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	m.StepsLeft = b
	return
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto j
k:
	aI = m.G0
	N = aI - 16
	m.G0 = N
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	e = base.B2i32(aJ == c)
	f = N
	goto l
m:
	if e != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[41]))
	if aL == c {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM == c {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN == c {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if aO == c {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[73]))
	if aP == c {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[81]))
	if aQ == c {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[82]))
	if aR == c {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[83]))
	if aS == c {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[84]))
	if aT == c {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[85]))
	if aU != c {
		j = e
		k = o
		goto b
	}
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c+56)))
	O = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	v = 0
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P <= v {
		A = v
		goto e
	}
	if 170 < uint32(d) {
		goto u
	}
	p = d
v:
	w = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Q = 1
	R = P - Q
	x = p & R
	S = *(*int32)(unsafe.Add(a, uint32(w+x<<3)))
	if p != int32(uint32(S)>>(uint(Q)%32)) {
		goto w
	}
	X = x
x:
	aW = *(*int32)(unsafe.Add(a, uint32(w+X<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aW
	A = 1
e:
	if A == 0 {
		j = e
		k = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		j = e
		k = g
		goto b
	}
	if c == 0 {
		r = e
		goto c
	}
	B = c
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 12
	Z = *(*int32)(unsafe.Add(a, uint32(B+Y)))
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= C {
		H = C
		goto f
	}
	if 170 < uint32(d) {
		goto z
	}
	q = d
A:
	D = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ab = 1
	ac = aa - ab
	E = q & ac
	ad = *(*int32)(unsafe.Add(a, uint32(D+E<<3)))
	if q != int32(uint32(ad)>>(uint(ab)%32)) {
		goto B
	}
	ai = E
C:
	aX = *(*int32)(unsafe.Add(a, uint32(D+ai<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(f+Y))) = aX
	H = 1
f:
	if H != 0 {
		goto D
	}
E:
	J = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if J != 0 {
		B = J
		goto y
	}
	r = J
c:
	aj = r
	ak = 0
F:
	if g == ak {
		j = aj
		k = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	s = aZ
	t = g
	goto n
u:
	p = int32(uint32(d) >> 4)
	goto v
w:
	T = x
	y = 1
	U = S
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U&1 == 0 {
		A = v
		goto e
	}
	V = 1
	z = (T + y) & R
	W = *(*int32)(unsafe.Add(a, uint32(w+z<<3)))
	if p != int32(uint32(W)>>(uint(V)%32)) {
		T = z
		y = y + V
		U = W
		goto G
	}
	X = z
	goto x
H:
	i = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if i == 0 {
		r = i
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aY&15 != 7 {
		aj = i
		ak = I
		goto F
	}
	r = i
	goto c
z:
	q = int32(uint32(d) >> 4)
	goto A
B:
	ae = E
	F = 1
	af = ad
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af&1 == 0 {
		H = C
		goto f
	}
	ag = 1
	G = (ae + F) & ac
	ah = *(*int32)(unsafe.Add(a, uint32(D+G<<3)))
	if q != int32(uint32(ah)>>(uint(ag)%32)) {
		ae = G
		F = F + ag
		af = ah
		goto I
	}
	ai = G
	goto C
D:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I != 0 {
		goto H
	}
	goto E
o:
	m.StepsLeft = b - 1
	Fn4981(m, t, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		an = s
		ao = t
		ap = 0
		goto d
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn442(m, c, 2837, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	a3 = m.G1
	if a3 == am {
		an = j
		ao = k
		ap = am
		goto d
	}
	goto r
s:
	m.G0 = f + 16
	goto t
}
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, P, Q, R, S, T, d, U, V, W, X, Y, Z, aa, ab, j int32
	var k, l, n, o, A, B, C, ac, ad, ae, af, ag, ah, ai, r, aj int32
	var ak, s, b, p, f, al, D, am, an, g, ao, t, ap, u, aq, ar int32
	var v, as, q, E, w, x, y, z, F, at, au, G, av, H, aw, h int32
	var ax, I, J, K, L, N, O, ay, az, aA, aB, aC, aD, e, aE, aF int32
	var aG int32
	i = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	j = l0
	k = l1
	l = l2
	n = l3
	o = l4
	A = i
	B = i
	C = i
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	r = i
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = A
	p = B
	f = C
h:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(r == D) != 0 {
		goto i
	}
	g = k
j:
	ao = m.G1
	if ao != 0 {
		goto k
	}
	t = base.B2i32(g == 0)
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	w = g
	x = l
	y = n
	z = o
	F = t
n:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	H = f
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	h = H
a:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 32
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = U
	k = ab
	l = V
	n = W
	o = X
	A = Y
	B = Z
	C = aa
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 32
	m.StepsLeft = c
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = ai
	goto f
g:
	ak = m.G0
	s = ak - 96
	m.G0 = s
	b = s
	p = s + 16
	f = 10
	goto h
i:
	m.StepsLeft = c - 1
	am = Fn4915(m, k, 157, p)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		I = k
		J = l
		K = n
		L = o
		N = p
		O = 0
		goto b
	}
	g = am
	goto j
k:
	t = p
	goto l
m:
	if t != 0 {
		h = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if u == 0 {
		h = f
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aq&15 == 7 {
		h = f
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ar&4 != 0 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	v = j - -64
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2816
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 52250
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	E = 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 157
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 110618
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 60
	w = b + 68
	x = b + 8
	y = as
	z = v
	F = u
	goto n
o:
	m.StepsLeft = c - 1
	au = Fn5035(m, j, w, x)
	a = m.M
	c = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		I = w
		J = x
		K = y
		L = z
		N = F
		O = G
		goto b
	}
	H = au
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	goto r
s:
	m.G0 = b + 96
	m.StepsLeft = c
	return h
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, P, Q, R, S, T, b, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, g, h, d, i, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, al, am, an, ao, ap, aq, ar int32
	var L, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, aH, N int32
	var aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, c, aR, aS, aT int32
	e = 0
	P = m.G1
	if P == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
b:
	al = m.G1
	if al == 2 {
		goto c
	}
	L = e
d:
	as = m.G1
	if as == 0 {
		goto e
	}
	j = d
	k = y
	l = z
	n = A
	o = B
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
	x = K
f:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(L == N) != 0 {
		goto g
	}
	O = g
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 68
	T = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = U
	h = V
	d = W
	i = X
	y = ak
	z = Y
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	goto b
j:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 68
	m.StepsLeft = f
	return 0
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	L = ar
	goto d
e:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+52)))
	j = aG
	k = aF
	l = at
	n = au
	o = av
	p = aw
	q = ax
	r = ay
	s = az
	t = aA
	u = aB
	v = aC
	w = aD
	x = aE
	goto f
g:
	m.StepsLeft = f - 1
	aI = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto j
	}
	O = aI
	goto h
i:
	m.StepsLeft = f
	return O
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, h, L, b, k, l, n, o, p, q, r, s int32
	var t, u, v, aC, aD, aE, aF, aG, aH, aI, w, aJ, aK, i, aL, aM int32
	var N, O, aN, P, Q, aO, j, x, aP, R, S, aQ, aR, g, y, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, z, A, B, C int32
	var D, E, F, G, H, I, J, K, a5, a6, T, a7, U, a8, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, a9, ba, bb, bc int32
	var bd, be, d, bf, bg, bh int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	h = l0
	L = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	w = e
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	i = L
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	j = h
	x = i
j:
	aP = m.G1
	R = 0
	if base.B2i32(aP == R)|base.B2i32(w == R) != 0 {
		goto k
	}
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	g = j
	y = x
a:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	z = y
	A = b
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	H = s
	I = t
	J = u
	K = v
o:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
	U = g
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 56
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ao
	L = ap
	b = aq
	k = ar
	l = aB
	n = as
	o = at
	p = au
	q = av
	r = aw
	s = ax
	t = ay
	u = az
	v = aA
	goto d
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ai
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 56
	m.StepsLeft = f
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	w = aI
	goto f
g:
	aK = *(*int32)(unsafe.Add(a, _consts[70]))
	i = aK
	goto h
i:
	if i != 0 {
		g = h
		y = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(N+16)))
	P = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	Q = base.B2i32(O == P)
	if O == P {
		g = h
		y = Q
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[86]))
	j = aO
	x = Q
	goto j
k:
	S = 0
	m.StepsLeft = f - 1
	Fn1016(m, j, 16805131, S)
	a = m.M
	f = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		V = j
		W = x
		X = b
		Y = l
		Z = n
		aa = o
		ab = p
		ac = q
		ad = r
		ae = s
		af = t
		ag = u
		ah = v
		ai = S
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	z = aT
	A = a4
	B = a3
	C = aU
	D = aV
	E = aW
	F = aX
	G = aY
	H = aZ
	I = a0
	J = a1
	K = a2
	goto o
p:
	m.StepsLeft = f - 1
	a6 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, z, C, D, E, F, G, H, I, J, K, B, A)
	a = m.M
	f = m.StepsLeft
	T = 1
	a7 = m.G1
	if a7 == T {
		V = g
		W = z
		X = A
		Y = B
		Z = C
		aa = D
		ab = E
		ac = F
		ad = G
		ae = H
		af = I
		ag = J
		ah = K
		ai = T
		goto b
	}
	U = a6
	goto q
r:
	m.StepsLeft = f
	return U
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, Q, R, S, T, U, b, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, g, y, c, h, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, am, an, ao, ap, aq, ar, as int32
	var N, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var aJ, O, aK, aL, P, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	e = 0
	Q = m.G1
	if Q == 2 {
		goto a
	}
	g = l0
	y = l1
	c = l2
	h = l3
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	N = e
d:
	at = m.G1
	if at == 0 {
		goto e
	}
	i = y
	j = c
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
f:
	aJ = m.G1
	O = 0
	if base.B2i32(aJ == O)|base.B2i32(N == O) != 0 {
		goto g
	}
	P = g
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 68
	U = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = V
	y = W
	c = X
	h = Y
	z = al
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
	I = ah
	J = ai
	K = aj
	L = ak
	goto b
j:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 68
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	N = as
	goto d
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	i = au
	j = aI
	k = aH
	l = av
	n = aw
	o = ax
	p = ay
	q = az
	r = aA
	s = aB
	t = aC
	u = aD
	v = aE
	w = aF
	x = aG
	goto f
g:
	m.StepsLeft = f - 1
	aK = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, w, x, k, j)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto j
	}
	P = aK
	goto h
i:
	m.StepsLeft = f
	return P
}
func Fn5391(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, c, ah, ai, u, a6 int32
	var a7, a8, a9, ba, bb, bc, f, bd, be, aj, ak, h, bf, v, d, bg int32
	var al, w, bh, bi, bj, bk, bl, x, bm, bn, bo, bp, N, am, an, ao int32
	var bq, br, bs, bt, bu, bv, bw, O, bx, by, P, bz, y, z, Q, A int32
	var bA, ap, bB, bC, B, bD, bE, aq, ar, bF, bG, as, bH, at, au, bI int32
	var av, aw, bJ, bK, bL, bM, bN, bO, C, bP, bQ, bR, ax, bS, i, bT int32
	var bU, ay, bV, D, bW, bX, E, bY, bZ, b0, b1, b2, j, b3, b4, b5 int32
	var b6, b7, R, F, az, S, aA, b8, b9, ca, cb, cc, cd, ce, T, cf int32
	var aB, U, V, W, cg, aC, ch, ci, g, cj, aD, ck, cl, aE, X, cm int32
	var aF, cn, co, aG, aH, aI, cp, cq, cr, cs, ct, cu, k, cv, cw, cx int32
	var aJ, cy, e, cz, cA, G, H, cB, aK, cC, cD, cE, cF, cG, I, cH int32
	var cI, cJ, cK, Y, Z, aa, aL, cL, cM, cN, cO, cP, cQ, cR, aM, cS int32
	var cT, l, ab, ac, cU, aN, ad, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var J, c4, c5, c6, c7, c8, K, aO, aP, n, aQ, ae, aR, aS, af, aT int32
	var ag, c9, da, aU, db, aV, dc, aW, dd, de, df, o, p, q, r, dg int32
	var dh, di, dj, dk, dl, L, dm, dn, do int32
	_, _ = cV, dd
	s = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	c = l0
	ah = s
	ai = s
	u = s
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	f = s
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	v = ah
	d = ai
o:
	bg = m.G1
	al = 0
	if base.B2i32(bg == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	i = v
q:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	D = u
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	e = c
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	G = i
	H = D
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	c8 = m.G1
	if c8 == 0 {
		goto B
	}
	aV = G
C:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a2
	ah = a5
	ai = a3
	u = a4
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = r
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = q
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	m.StepsLeft = b
	return 0
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto m
n:
	be = m.G0
	aj = be - 32
	m.G0 = aj
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	h = c + 4
b:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	v = bf
	d = aj
	goto o
d:
	switch c {
	case 0:
		h = 17863916
		goto b
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if c&1 != 0 {
		goto I
	}
	ak = 17865128
J:
	h = ak
	goto b
H:
	h = 17863912
	goto b
G:
	h = 17863908
	goto b
I:
	ak = 17863836
	goto J
p:
	w = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	N = v
	am = w
	an = w
	ao = w
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	O = w
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	y = N
	z = am
	Q = an
	A = ao
P:
	bA = m.G1
	ap = 0
	if base.B2i32(bA == ap)|base.B2i32(O == ap) != 0 {
		goto Q
	}
	B = y
R:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto S
	}
	aq = base.B2i32(B == 2)
T:
	if aq != 0 {
		goto U
	}
	ar = 1
V:
	if ar != 0 {
		goto W
	}
	au = z
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		o = c
		p = v
		q = u
		r = 0
		goto a
	}
	i = ax
	goto q
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	N = bm
	am = bp
	an = bn
	ao = bo
	goto L
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = av
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ax = 0
	goto e
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	O = bw
	goto N
O:
	by = m.G0
	P = by - 16
	m.G0 = P
	m.StepsLeft = b - 1
	bz = Fn2805(m, N)
	a = m.M
	b = m.StepsLeft
	y = bz
	z = 2
	Q = P
	A = P + 15
	goto P
Q:
	m.StepsLeft = b - 1
	bB = Fn4764(m, y, A, 2766)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		av = y
		aw = 0
		goto f
	}
	B = bB
	goto R
S:
	aq = A
	goto T
U:
	ar = bD
	goto V
W:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(O == 1) != 0 {
		goto Z
	}
	at = z
aa:
	au = at
	goto X
Z:
	m.StepsLeft = b - 1
	bG = Fn4014(m, B)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		av = B
		aw = as
		goto f
	}
	at = bG
	goto aa
Y:
	m.G0 = Q + 16
	ax = au
	goto e
r:
	m.StepsLeft = b - 1
	bU = Fn1043(m, c, 17214452)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bV = m.G1
	if bV == ay {
		o = c
		p = i
		q = u
		r = ay
		goto a
	}
	D = bU
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto u
v:
	E = 0
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	R = 16814469
	F = d
	az = E
	S = E
	aA = E
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	T = E
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	V = az
	W = aA
ag:
	cg = m.G1
	aC = 0
	if base.B2i32(cg == aC)|base.B2i32(T == aC) != 0 {
		goto ah
	}
	g = V
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	X = S
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(T == 1) != 0 {
		goto al
	}
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		o = c
		p = i
		q = D
		r = 2
		goto a
	}
	e = aJ
	goto w
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = b3
	F = b7
	az = b4
	S = b5
	aA = b6
	goto ac
h:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	aJ = 0
	goto g
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	T = ce
	goto ae
af:
	aB = m.G0
	U = aB - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = F
	V = aB
	W = U
	goto ag
ah:
	m.StepsLeft = b - 1
	ch = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aG = V
		aH = S
		aI = 0
		goto h
	}
	g = ch
	goto ai
aj:
	aD = g + 12
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ck&32 != 0 {
		goto ao
	}
	aE = aD
ap:
	X = aE
	goto ak
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cl
	goto ap
al:
	m.StepsLeft = b - 1
	Fn3923(m, g, X, R, F)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cn = m.G1
	if cn == aF {
		aG = g
		aH = X
		aI = aF
		goto h
	}
	goto am
an:
	m.G0 = W + 16
	aJ = g
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 3087
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	G = cA
	H = d + 20
	goto y
z:
	aK = 0
	cC = m.G1
	if cC == 2 {
		goto aq
	}
	Y = G
	Z = 3088
	aa = H
	aL = aK
ar:
	cL = m.G1
	if cL == 2 {
		goto as
	}
	aM = aK
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
	ab = Z
	ac = aL
av:
	cU = m.G1
	aN = 0
	if base.B2i32(cU == aN)|base.B2i32(aM == aN) != 0 {
		goto aw
	}
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c7 = m.G1
	if c7 == 1 {
		o = e
		p = G
		q = H
		r = 3
		goto a
	}
	goto A
aq:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Y = cH
	Z = cI
	aa = cJ
	aL = cK
	goto ar
az:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ad
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Y
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto i
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aM = cR
	goto at
au:
	cT = m.G0
	l = cT - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	ab = l + 8
	ac = l
	goto av
aw:
	ad = 0
	m.StepsLeft = b - 1
	cV = Fn3958(m, Y, 2338, ad, ab, ad)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto az
	}
	goto ax
ay:
	m.G0 = ac + 16
	goto i
B:
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if K == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if aO != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
c:
	ag = e + 12
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c9&32 != 0 {
		goto aB
	}
	aU = ag
aC:
	db = 35
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(db)
	aV = ag
	goto C
aA:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+552)))
	m.StepsLeft = b - 1
	n = Fn6057(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	aQ = aP + 4
	ae = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(ae) < uint32(n) {
		goto aD
	}
	aR = n
aE:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae - aR
	aS = aP + 632
	af = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(af) < uint32(n) {
		goto aF
	}
	aT = n
aG:
	*(*int32)(unsafe.Add(a, uint32(aS))) = af - aT
	goto c
aD:
	aR = ae
	goto aE
aF:
	aT = af
	goto aG
aB:
	da = *(*int32)(unsafe.Add(a, uint32(ag)))
	aU = da
	goto aC
D:
	aW = 1
	m.StepsLeft = b - 1
	dd = Fn4020(m, e, 16886834, aW)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == aW {
		o = e
		p = aV
		q = H
		r = 4
		goto a
	}
	goto E
F:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, N, O, P, Q, R, g, S, T, U, V, W, X, d, c, f int32
	var B, G, C, Y, Z, aa, ab, ac, ad, ae, h, af, ag, D, e, ah int32
	var H, ai, aj, i, ak, l, al, am, E, I, an, v, w, j, ao, ap int32
	var J, aq, K, ar, L, n, o, as, at, au, av, x, aw, ax, ay, az int32
	var y, z, A, aA, aB, F, aC, aD, aE, p, q, r, s, t, aF, aG int32
	var aH, aI, aJ, aK, k, aL, aM, aN int32
	u = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	d = l0
	c = l1
	f = l2
	B = u
	G = u
	C = u
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	h = u
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	e = G
j:
	ah = m.G1
	H = 0
	if base.B2i32(ah == H)|base.B2i32(h == H) != 0 {
		goto k
	}
	i = C
l:
	ak = m.G1
	if ak != 0 {
		goto m
	}
	l = base.B2i32(c == 0)
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	v = c
	w = l
	j = i
p:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	K = v
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	n = K
	o = w
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
b:
	av = m.G1
	if av != 0 {
		goto x
	}
	x = base.B2i32(f == 0)
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
c:
	az = m.G1
	if az == 0 {
		goto C
	}
	y = x
	z = o
	A = j
d:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	F = d
E:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	aE = m.G1
	if aE == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = S
	c = X
	f = T
	B = U
	G = V
	C = W
	goto f
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = t
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = b
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	goto h
i:
	ag = m.G0
	D = ag - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	e = D
	goto j
k:
	m.StepsLeft = b - 1
	ai = Fn1043(m, d, 17214496)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		p = d
		q = c
		r = B
		s = C
		t = 0
		goto a
	}
	i = ai
	goto l
m:
	l = B
	goto n
o:
	if l != 0 {
		y = c
		z = l
		A = i
		goto d
	}
	if c&3 != 0 {
		y = c
		z = l
		A = i
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	E = am & 31
	if int32(1)<<(uint(E)%32)&135267344 != 0 {
		goto I
	}
	I = 0
J:
	if I != 0 {
		y = c
		z = E
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	v = an
	w = e + 12
	j = e + 4
	goto p
I:
	I = base.B2i32(uint32(E) <= 27)
	goto J
q:
	m.StepsLeft = b - 1
	ap = Fn3956(m, v, w, 3094, j)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		p = d
		q = v
		r = w
		s = j
		t = J
		goto a
	}
	K = ap
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = L
	o = base.B2i32(L == 0)
	goto t
u:
	if o != 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn1499(m, d, n)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = d
		q = n
		r = o
		s = j
		t = 2
		goto a
	}
	goto b
x:
	x = n
	goto y
z:
	if x != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn1499(m, d, f)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		p = d
		q = x
		r = o
		s = j
		t = 3
		goto a
	}
	goto c
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
D:
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aB
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16844746, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = F
		q = y
		r = z
		s = A
		t = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, V, W, q, X, r, Y, i, s, t, u, v int32
	var w, x, y, Z, z, A, B, C, aa, D, j, E, F, ab, ac, c int32
	var g, d, e, ad, h, k, l, G, H, ae, af, n, o, I, ag, J int32
	var K, ah, ai, aj, ak, al, am, an, L, ao, ap, aq, ar, as, at, au int32
	var N, av, aw, f, p, ax, O, ay, az, aA, aB, aC, aD, aE, aF, P int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_ = ay
	Q = m.G1
	if Q == 2 {
		goto c
	}
	q = 0
d:
	X = m.G1
	if X == 0 {
		goto e
	}
f:
	ag = m.G1
	J = 0
	if base.B2i32(ag == J)|base.B2i32(q == J) != 0 {
		goto g
	}
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	m.StepsLeft = b
	return 0
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	q = W
	goto d
e:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= r {
		goto k
	}
	if 0 <= l1 {
		goto l
	}
	goto f
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))))
	m.StepsLeft = b
	return Y & 1
l:
	i = 0
	if l1 == i {
		d = i
		e = i
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))))
	u = s & int32(base.Ui32(int32(255))>>(uint(t)%32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))))
	if v == 0 {
		goto m
	}
	w = 0
	if l1 == 1 {
		d = w
		e = w
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	y = x&63 | u<<6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[88]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(Z+v<<4)+uint32(_consts[89]))))
	if z == 0 {
		goto n
	}
	A = 0
	if l1 == 2 {
		d = A
		e = A
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	C = B&63 | y<<6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[88]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa+z<<4)+uint32(_consts[89]))))
	if D == 0 {
		goto o
	}
	j = 0
	if l1 == 3 {
		d = j
		e = j
		goto a
	}
	E = 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[88]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+D<<(uint(E)%32))+uint32(_consts[89]))))
	if ac != 0 {
		d = j
		e = 0
		goto a
	}
	c = F&63 | C<<6
	g = E
b:
	if 256 <= uint32(c) {
		goto p
	}
	d = c
	e = g
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	m.StepsLeft = b
	return e & (0 - ad&1)
p:
	h = 0
	k = 1450
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = (int32(uint32(k-h)>>1) + h) & -2
	G = l << 2
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	ae = base.B2i32(uint32(c) < uint32(H))
	if ae == 0 {
		goto r
	}
	n = l
s:
	if uint32(c) < uint32(H) {
		goto t
	}
	o = l + 2
u:
	if uint32(o) < uint32(n) {
		h = o
		k = n
		goto q
	}
	I = 0
v:
	m.StepsLeft = b
	return I
m:
	c = u
	g = 1
	goto b
n:
	c = y
	g = 2
	goto b
o:
	c = C
	g = 3
	goto b
r:
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	if uint32(c) <= uint32(af) {
		I = g
		goto v
	}
	n = k
	goto s
t:
	o = h
	goto u
g:
	K = 0
	ah = m.G1
	if ah == 2 {
		goto w
	}
	L = K
x:
	ao = m.G1
	if ao == 2 {
		goto y
	}
	N = K
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	p = L
B:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(N == O) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
F:
	aL = m.G1
	if aL == 1 {
		goto j
	}
	goto h
w:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	L = an
	goto x
G:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + P
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = p
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + P
	goto F
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	N = au
	goto z
A:
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 2258
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16784324
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16864341
	*(*int32)(unsafe.Add(a, uint32(f))) = 16891962
	p = f
	goto B
C:
	m.StepsLeft = b - 1
	ay = Fn6012(m, 17843864, 16936608, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, T, U, p, V, q, W, r, d, s, t, u int32
	var v, w, x, X, y, z, A, Y, B, C, D, Z, aa, c, h, e int32
	var f, ab, i, j, k, E, F, ac, ad, l, n, G, ae, H, I, af int32
	var ag, ah, ai, aj, ak, al, J, am, an, ao, ap, aq, ar, as, K, at int32
	var au, g, o, av, L, aw, ax, ay, az, aA, aB, aC, aD, N, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	_ = aw
	O = m.G1
	if O == 2 {
		goto c
	}
	p = 0
d:
	V = m.G1
	if V == 0 {
		goto e
	}
f:
	ae = m.G1
	H = 0
	if base.B2i32(ae == H)|base.B2i32(p == H) != 0 {
		goto g
	}
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	m.StepsLeft = b
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto d
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= q {
		goto k
	}
	if 0 <= l1 {
		goto l
	}
	goto f
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))))
	r = 1
	m.StepsLeft = b
	return int32(uint32(W)>>(uint(r)%32)) & r
l:
	d = 0
	if l1 == d {
		e = d
		f = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))))
	u = s & int32(base.Ui32(int32(255))>>(uint(t)%32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[89]))))
	if v == 0 {
		goto m
	}
	if l1 == 1 {
		e = d
		f = 0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	x = w&63 | u<<6
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[88]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(X+v<<4)+uint32(_consts[89]))))
	if y == 0 {
		goto n
	}
	if l1 == 2 {
		e = d
		f = 0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	A = z&63 | x<<6
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[88]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y+y<<4)+uint32(_consts[89]))))
	if B == 0 {
		goto o
	}
	if l1 == 3 {
		e = d
		f = 0
		goto a
	}
	C = 4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[88]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+B<<(uint(C)%32))+uint32(_consts[89]))))
	if aa != 0 {
		e = d
		f = 0
		goto a
	}
	c = D&63 | A<<6
	h = C
b:
	if 256 <= uint32(c) {
		goto p
	}
	e = c
	f = h
a:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))))
	m.StepsLeft = b
	return f & (ab << 30 >> 31)
p:
	i = 0
	j = 1528
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = (int32(uint32(j-i)>>1) + i) & -2
	E = k << 2
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	ac = base.B2i32(uint32(c) < uint32(F))
	if ac == 0 {
		goto r
	}
	l = k
s:
	if uint32(c) < uint32(F) {
		goto t
	}
	n = k + 2
u:
	if uint32(n) < uint32(l) {
		i = n
		j = l
		goto q
	}
	G = 0
v:
	m.StepsLeft = b
	return G
m:
	c = u
	h = 1
	goto b
n:
	c = x
	h = 2
	goto b
o:
	c = A
	h = 3
	goto b
r:
	ad = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	if uint32(c) <= uint32(ad) {
		G = h
		goto v
	}
	l = j
	goto s
t:
	n = i
	goto u
g:
	I = 0
	af = m.G1
	if af == 2 {
		goto w
	}
	J = I
x:
	am = m.G1
	if am == 2 {
		goto y
	}
	K = I
z:
	at = m.G1
	if at == 0 {
		goto A
	}
	o = J
B:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(K == L) != 0 {
		goto C
	}
D:
	ay = m.G1
	if ay == 0 {
		goto E
	}
F:
	aJ = m.G1
	if aJ == 1 {
		goto j
	}
	goto h
w:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	J = al
	goto x
G:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + N
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = o
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + N
	goto F
y:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	K = as
	goto z
A:
	au = m.G0
	g = au - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 2258
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16784324
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16864341
	*(*int32)(unsafe.Add(a, uint32(g))) = 16891962
	o = g
	goto B
C:
	m.StepsLeft = b - 1
	aw = Fn6012(m, 17843864, 16936608, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, g, d, e int32
	var o, af, ag, aL, aM, aN, aO, aP, aQ, aR, k, aS, aT, ah, aU, p int32
	var l, aV, I, c, aW, aX, aY, aZ, ai, q, r, s, J, a0, t, u int32
	var v, w, x, a1, aj, a2, a3, K, L, N, O, P, a4, ak, a5, a6 int32
	var a7, a8, a9, ba, bb, al, bc, bd, be, bf, bg, bh, bi, am, bj, bk int32
	var h, Q, bl, an, bm, bn, bo, bp, bq, br, bs, bt, ao, bu, bv, bw int32
	var bx, by, ap, bz, bA, aq, R, S, T, U, bB, bC, y, bD, ar, bE int32
	var bF, bG, bH, bI, z, bJ, bK, bL, bM, V, W, A, as, bN, bO, bP int32
	var bQ, bR, bS, bT, at, bU, bV, X, Y, bW, au, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, B, b6, b7, b8, b9, ca, Z, aa, ab, ac, ad, cb int32
	var av, cc, cd, ce, cf, cg, ch, ci, aw, cj, ck, cl, cm, cn, co, cp int32
	var ax, cq, cr, i, ae, cs, ay, ct, cu, cv, cw, cx, cy, cz, cA, az int32
	var cB, cC, cD, cE, cF, cG, cH, C, D, E, F, G, H, cI, cJ, cK int32
	var cL, cM, cN, j, cO, cP, cQ int32
	_, _, _ = bm, bX, ct
	n = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	g = l0
	d = l1
	e = l2
	o = n
	af = n
	ag = n
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	k = n
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	p = af
	l = ag
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	t = g
	u = d
	v = e
	w = o
	x = p
l:
	a1 = m.G1
	aj = 0
	if base.B2i32(a1 == aj)|base.B2i32(k == aj) != 0 {
		goto m
	}
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	K = t
	L = u
	N = v
	O = w
	P = x
p:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	aq = K
	R = L
	S = N
	T = O
	U = P
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	y = aq
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	Z = y
	aa = R
	ab = S
	ac = T
	ad = U
c:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = aF
	d = aG
	e = aH
	o = aK
	af = aI
	ag = aJ
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto h
i:
	aT = m.G0
	ah = aT - 16
	m.G0 = ah
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	p = base.B2i32(aU != 68)
	l = ah
	goto j
k:
	if p != 0 {
		K = g
		L = d
		N = e
		O = o
		P = p
		goto p
	}
	I = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	m.StepsLeft = b - 1
	c = Fn6052(m, I)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if aW&3 == 0 {
		goto b
	}
	if I == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), I)
b:
	if c == 0 {
		aq = g
		R = d
		S = e
		T = o
		U = c
		goto t
	}
	aX = 82
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aX)
	aY = d | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = 1
	q = aZ + ai
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	if base.I32_popcnt(d) != ai {
		Z = r
		aa = d
		ab = s
		ac = q
		ad = c
		goto c
	}
	J = base.I32_ctz(d) - 2
	if 4 <= uint32(J) {
		Z = r
		aa = J
		ab = s
		ac = q
		ad = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[95])))
	t = r
	u = a0
	v = s
	w = c + 16
	x = c
	goto l
m:
	m.StepsLeft = b - 1
	Fn5572(m, w, u, v, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		C = t
		D = u
		E = v
		F = w
		G = x
		H = 0
		goto a
	}
	goto n
o:
	m.G0 = l + 16
	m.StepsLeft = b
	return x
q:
	ak = 0
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	al = ak
D:
	bc = m.G1
	if bc == 2 {
		goto E
	}
	am = ak
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	Q = al
H:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(am == an) != 0 {
		goto I
	}
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
L:
	ap = 1
	bz = m.G1
	if bz == ap {
		C = K
		D = L
		E = N
		F = O
		G = P
		H = ap
		goto a
	}
	goto r
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto D
M:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ao
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ao
	goto L
E:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	am = bi
	goto F
G:
	bk = m.G0
	h = bk - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4886
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16837101
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(h))) = 16872069
	Q = h
	goto H
I:
	m.StepsLeft = b - 1
	bm = Fn6012(m, 17843864, 16936608, Q)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l))) = 32
	bC = *(*int32)(unsafe.Add(a, _consts[94]))
	y = bC
	goto v
w:
	ar = 0
	bE = m.G1
	if bE == 2 {
		goto N
	}
	V = y
	W = 16925499
	A = l
	as = ar
O:
	bN = m.G1
	if bN == 2 {
		goto P
	}
	at = ar
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	Y = as
S:
	bW = m.G1
	au = 0
	if base.B2i32(bW == au)|base.B2i32(at == au) != 0 {
		goto T
	}
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b9 = m.G1
	if b9 == 1 {
		C = y
		D = R
		E = S
		F = T
		G = U
		H = 2
		goto a
	}
	goto x
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	V = bJ
	W = bK
	A = bL
	as = bM
	goto O
W:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto d
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	at = bT
	goto Q
R:
	bV = m.G0
	X = bV - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = A
	Y = X
	goto S
T:
	m.StepsLeft = b - 1
	bX = Fn5876(m, V, W, A)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto W
	}
	goto U
V:
	m.G0 = Y + 16
	goto d
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = 0
	cc = m.G1
	if cc == 2 {
		goto X
	}
	aw = av
Y:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	ax = av
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	ae = aw
ac:
	cs = m.G1
	ay = 0
	if base.B2i32(cs == ay)|base.B2i32(ax == ay) != 0 {
		goto ad
	}
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 1 {
		C = Z
		D = aa
		E = ab
		F = ac
		G = ad
		H = 3
		goto a
	}
	goto A
X:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aw = ci
	goto Y
ah:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + az
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + az
	goto ag
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ax = cp
	goto aa
ab:
	cr = m.G0
	i = cr - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4905
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16837101
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(i))) = 16912678
	ae = i
	goto ac
ad:
	m.StepsLeft = b - 1
	ct = Fn6012(m, 17843864, 16936608, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5754(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, ak, g, h, D int32
	var E, F, G, al, am, an, ao, ap, aq, ar, n, as, H, I, s, b int32
	var c, at, au, J, av, K, aw, o, e, ax, ay, az, p, aA, L, aB int32
	var aC, t, aD, u, aE, aF, q, v, aG, aH, N, aI, w, aJ, O, P int32
	var aK, r, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT, Q, aU, R, S int32
	var aV, aW, T, aX, aY, U, aZ, a0, V, W, a1, a2, a3, y, a4, X int32
	var a5, a6, a7, a8, a9, ba, bb, l, bc, Y, z, bd, be, bf, bg, bh int32
	var Z, f, bi, A, B, C, bj, bk, bl, bm, bn, bo, j, bp, bq, br int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	g = l0
	h = l1
	D = k
	E = k
	F = k
	G = k
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	n = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	s = E
	b = F
	c = G
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	o = D
	e = s
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	p = o
q:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(n == L) != 0 {
		goto r
	}
	t = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = g
	v = t
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	w = q
w:
	aJ = m.G1
	if aJ == 0 {
		z = w
		goto e
	}
	O = w
	P = v
x:
	aK = m.G1
	if aK == 0 {
		goto y
	}
	x = O
z:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
	Y = x
B:
	z = Y
e:
	bd = m.G1
	if bd|z == 0 {
		f = c
		goto a
	}
f:
	be = m.G1
	if be == 0 {
		goto C
	}
	Z = c
D:
	f = Z
a:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = af
	h = ak
	D = ag
	E = ah
	F = ai
	G = aj
	goto i
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = C
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = d
	return 0
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = ar
	goto k
l:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(h+32)))
	s = base.B2i32(I == H)
	b = I
	c = H
	goto m
n:
	if s != 0 {
		f = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(h+36)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(au-1))))
	if J == 33 {
		f = c
		goto a
	}
	if J == 63 {
		f = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+184)))
	K = av - b
	if K <= 0 {
		f = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+387))))
	o = base.B2i32(aw != 1)
	e = K
	goto o
p:
	if o != 0 {
		O = g
		P = o
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+288)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	p = az
	goto q
r:
	m.StepsLeft = d - 1
	aB = m.T0[p].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = g
		B = p
		C = 0
		goto c
	}
	t = aB
	goto s
t:
	if t != 0 {
		goto f
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if u == 95 {
		goto f
	}
	if 0 <= u {
		f = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+288)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	v = u
	goto u
v:
	m.StepsLeft = d - 1
	aH = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	d = m.StepsLeft
	N = 1
	aI = m.G1
	if aI == N {
		A = q
		B = v
		C = N
		goto c
	}
	w = aH
	goto w
y:
	r = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if !(0 <= r) {
		x = r
		goto z
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))))
	z = (aL | base.B2i32(r == 95)) & 1
	goto e
A:
	aN = m.G1
	if aN == 2 {
		goto F
	}
	Q = 0
G:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)&base.B2i32(R <= e) != 0 {
		goto H
	}
	a4 = m.G1
	X = 0
	if base.B2i32(a4 == X)|base.B2i32(Q == X) != 0 {
		goto I
	}
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		A = x
		B = P
		C = 2
		goto c
	}
	Y = l
	goto B
L:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	l = 0
	goto b
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto G
H:
	S = 0
	if e == S {
		y = S
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[88]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[89]))))
	if T == 0 {
		goto M
	}
	if e == 1 {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[88]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aY+T<<4)+uint32(_consts[89]))))
	if U == 0 {
		goto N
	}
	if e == 2 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a0+U<<4)+uint32(_consts[89]))))
	if V == 0 {
		goto O
	}
	if e == 3 {
		goto d
	}
	W = 4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[88]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+V<<(uint(W)%32))+uint32(_consts[89]))))
	if a3 == 0 {
		y = W
		goto g
	}
d:
	y = 0
g:
	l = y
	goto b
M:
	l = 1
	goto b
N:
	l = 2
	goto b
O:
	l = 3
	goto b
I:
	m.StepsLeft = d - 1
	Fn5941(m, 16891962, 16864341, 2288, 16828547)
	a = m.M
	d = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto L
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bf = *(*int32)(unsafe.Add(a, uint32(h+40)))
	if bf != 0 {
		f = c
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if bg != 0 {
		f = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+60)))
	Z = base.B2i32(bh == 0)
	goto D
E:
	m.StepsLeft = d
	return f
}
func Fn5896(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aq, ar, as, at, au, g, av, aw, ax, ay, az, j, A, B, k int32
	var r, aA, aB, aC, aD, aE, aF, aG, C, aH, aI, D, b, s, E, aJ int32
	var aK, F, G, H, I, aL, d, aM, J, l, aN, K, t, L, aO, u int32
	var v, w, n, aP, N, O, aQ, aR, P, aS, aT, Q, R, x, aU, aV int32
	var aW, aX, aY, aZ, a0, h, a1, a2, a3 int32
	var e, i, S, o, T, U, y, V, W, X, p, Y, Z, aa, ab, ac int64
	var ad, a4, a5, ae, a6, a7, af, ag, ah, z, ai, aj, ak, al, am, an int64
	var ao, ap, q int64
	f = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	j = l0
	A = f
	B = f
	k = f
	r = 17809332
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	C = f
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	b = A
	s = B
	E = f
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	u = j
	v = s
	w = k
	n = r
l:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(C == N) != 0 {
		goto m
	}
	P = n
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	R = v
p:
	x = R
b:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = ax
	A = ay
	B = az
	k = aw
	r = av
	goto f
r:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	C = aG
	goto h
i:
	aI = m.G0
	D = aI - 112
	m.G0 = D
	b = D
	s = 28
	E = base.B2i32(1 < uint32(k))
	goto j
k:
	if E != 0 {
		x = s
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(k)
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	F = 28
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 999999999 < uint32(G) {
		x = F
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(j)))
	if i < 0 {
		q = 0
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = b + 20
	aL = m.G0
	d = aL - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if i|int64(-9223372036854775807-1) == 0 {
		goto c
	}
	if uint64(i) < 2 {
		goto d
	}
	aM = m.G0
	J = 16
	l = aM - J
	m.G0 = l
	aN = m.G0
	K = aN - J
	m.G0 = K
	S = 3087900671
	o = 3671234140
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(o) {
		goto t
	}
	y = o
u:
	V = -4 - y*-1266874889709551616
	W = 4000000000
	X = base.I64_div_u_s(V, W)
	p = X
	Y = V - X*W
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(p) {
		goto w
	}
	ab = p
x:
	ac = ab + y<<32
	*(*int64)(unsafe.Add(a, uint32(l))) = ac
	ad = 9223372036
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ad
	t = 16
	m.G0 = K + t
	L = d + t
	*(*int64)(unsafe.Add(a, uint32(L))) = ac
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ad
	m.G0 = l + t
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(a4 == 0)&base.B2i32(uint64(a5) < uint64(i)) != 0 {
		goto c
	}
d:
	ae = 0
	m.StepsLeft = c - 1
	Fn6070(m, d, 1000000000, ae, i, ae)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	m.G0 = d + 48
	af = -1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = 0
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = ag - ah&1
	if aO|base.B2i32(z^ah != ag) != 0 {
		q = af
		goto a
	}
	if z < 0 {
		q = af
		goto a
	}
	ai = -1
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	ak = aj + base.I64_extend_i32_u(G)
	al = 0
	am = z + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj)))
	an = al - am&1
	if an < al {
		goto y
	}
	ao = ak
z:
	if an^am != 0 {
		goto A
	}
	ap = ao
B:
	q = ap
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	u = b + 60
	v = F
	w = b + 24
	n = b - -64
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto d
t:
	T = o - 1
	U = S + 4000000000
	if uint64(U) < 4294967296 {
		S = U
		o = T
		goto s
	}
	y = T
	goto u
w:
	Z = p - 1
	aa = Y + 4000000000
	if uint64(aa) < 4294967296 {
		p = Z
		Y = aa
		goto v
	}
	ab = Z
	goto x
y:
	ao = ai
	goto z
A:
	ap = ai
	goto B
m:
	O = 1
	m.StepsLeft = c - 1
	aQ = Fn5913(m, n, w, O, u)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == O {
		goto r
	}
	P = aQ
	goto n
o:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (aT|P)&65535 != 0 {
		goto C
	}
	Q = 0
D:
	R = Q
	goto p
C:
	Q = 58
	goto D
q:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, F, G, H, I, J, f, K, L, N, O, P, Q, l, n, b int32
	var o, s, t, R, S, T, U, V, W, X, u, Y, Z, v, w, j int32
	var c, p, aa, x, ab, ac, q, ad, i, ae, y, af, r, ag, ah, ai int32
	var aj, ak, al, g, am, an, ao int32
	var d, ap, aq, ar, as, z, h, A, B, C, D, E, at, au, av int64
	k = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	l = l0
	n = l1
	b = l2
	o = l3
	s = k
	t = k
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = k
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	j = o
	c = s
	p = t
g:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(u == x) != 0 {
		goto h
	}
	q = j
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = K
	n = L
	b = N
	o = O
	s = P
	t = Q
	goto c
k:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 24
	m.StepsLeft = e
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	Z = m.G0
	v = Z + -64
	m.G0 = v
	w = -1
	j = (o ^ w) & 1
	c = v
	p = w
	goto g
h:
	m.StepsLeft = e - 1
	ab = Fn5912(m, l, j, n, c)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto k
	}
	q = ab
	goto i
j:
	if q != 0 {
		goto l
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	h = 1000000000
	A = base.I64_div_u_s(z, h)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = base.I64_div_u_s(B, h)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = base.I64_div_u_s(D, h)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	at = D - E*h
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(at)
	au = B - C*h
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(au)
	av = z - A*h
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	y = (ae - 2) & 255
	if 5 < uint32(y) {
		r = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = af
	r = i
a:
	m.G0 = c - -64
	m.StepsLeft = e
	return r
l:
	*(*int32)(unsafe.Add(a, _consts[31])) = q
	r = p
	goto a
}
