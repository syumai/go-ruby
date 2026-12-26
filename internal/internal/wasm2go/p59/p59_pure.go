package p59

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p49"
	"math"
	"unsafe"
)

func Fn238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn2847(m, d, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aX, aY, aZ, a0, a1, n, a2, a3, a4, a5, a6, f, c, ar, V int32
	var as, a7, a8, a9, ba, bb, bc, bd, i, be, bf, at, G, o, bg, bh int32
	var bi, H, p, bj, au, av, bk, bl, bm, bn, bo, q, bp, bq, br, bs int32
	var bt, W, X, Y, Z, aw, bu, bv, bw, bx, by, bz, bA, ax, bB, aa int32
	var ay, bC, az, aA, ab, ac, bD, aB, I, aC, bE, bF, aD, bG, bH, bI int32
	var bJ, bK, bL, bM, r, bN, bO, bP, aE, bQ, d, bR, bS, bT, aF, bU int32
	var bV, ad, aG, aH, ae, aI, bW, aJ, J, bX, aK, s, t, bY, bZ, aL int32
	var af, u, K, b0, L, b1, b2, b3, e, v, b4, b5, ag, N, ah, w int32
	var b6, aM, b7, j, aN, aO, ai, x, aj, O, ak, b8, b9, ca, k, y int32
	var P, Q, cb, aP, cc, cd, ce, cf, cg, R, ch, ci, cj, ck, al, am int32
	var an, aQ, cl, cm, cn, co, cp, cq, cr, ao, cs, ct, l, S, T, h int32
	var cu, aR, cv, cw, cx, cy, ap, cz, aq, cA, cB, aS, cC, aT, aU, cD int32
	var cE, cF, cG, cH, cI, U, cJ, cK, cL, aV, cM, aW, g, cN, z, A int32
	var B, C, D, cO, cP, cQ, cR, cS, cT, E, cU, cV, cW int32
	F = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	f = l0
	c = l1
	ar = F
	V = F
	as = F
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = F
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	G = ar
	o = as
n:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	H = G
	p = V
p:
	bj = m.G1
	au = 0
	if base.B2i32(bj == au)|base.B2i32(i == au) != 0 {
		goto q
	}
	d = H
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	s = d
	t = p
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	aL = s
z:
	af = c
	u = aL
	K = t
e:
	b0 = m.G1
	if b0 != 0 {
		goto A
	}
	L = o + 12
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	x = f
	aj = L
	O = u
	ak = K
F:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	ca = m.G1
	if ca == 0 {
		g = x
		goto a
	}
	k = x
	y = aj
	P = O
	Q = ak
c:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
	aW = k
J:
	g = aW
a:
	cN = m.G1
	if cN == 0 {
		goto K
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
	f = a2
	c = a6
	ar = a3
	V = a4
	as = a5
	goto j
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = D
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(E))) = z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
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
	i = bd
	goto l
m:
	bf = m.G0
	at = bf - 16
	m.G0 = at
	G = base.B2i32(c&1 == 0)
	o = at
	goto n
o:
	if G != 0 {
		s = G
		t = V
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bi
	p = bh
	goto p
q:
	av = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	W = H
	X = p
	Y = 10
	Z = 20
	aw = av
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	ax = av
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	ab = W
	ac = aw
Q:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(ax == aB) != 0 {
		goto R
	}
	aD = ab
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		z = f
		A = c
		B = H
		C = p
		D = 0
		goto b
	}
	d = aE
	goto r
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	W = bp
	X = bq
	Y = br
	Z = bs
	aw = bt
	goto M
U:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ac
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	aE = 0
	goto f
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = bA
	goto O
P:
	aa = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aa != 0 {
		goto V
	}
	az = aa
	aA = 0
W:
	ab = az
	ac = aA
	goto Q
V:
	ay = aa + 12
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ay
	aA = bC
	goto W
R:
	I = 0
	aC = 1
	m.StepsLeft = b - 1
	bE = Fn1438(m, ac, X, Y, I, I, I, aC, Z)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aC {
		goto U
	}
	aD = bE
	goto S
T:
	aE = aD
	goto f
s:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bS&-253953 | 57344
	goto t
u:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bU = m.G1
	if bU == aF {
		z = f
		A = c
		B = d
		C = p
		D = aF
		goto b
	}
	goto v
w:
	ad = c >> 1
	aG = c >> 31
	aH = ad ^ aG - aG
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&16384 != 0 {
		goto X
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH
	aJ = 1
	J = ae
Y:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aJ
	bX = base.B2i32(0 <= ad)
	if 0 <= ad {
		af = bX
		u = d
		K = J
		goto e
	}
	aK = J & -8193
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	af = aK
	u = d
	K = J
	goto e
X:
	aI = ae&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = aH
	J = aI
	goto Y
y:
	if c == 0 {
		k = f
		y = c
		P = s
		Q = t
		goto c
	}
	if c&2 != 0 {
		k = f
		y = c
		P = s
		Q = t
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&31 != 10 {
		k = f
		y = c
		P = s
		Q = t
		goto c
	}
	aL = c
	goto z
A:
	L = af
	goto B
C:
	m.StepsLeft = b - 1
	Fn408(m, f, u, 0, L)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		z = f
		A = L
		B = u
		C = K
		D = 2
		goto b
	}
	goto D
E:
	e = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if e == 0 {
		g = e
		goto a
	}
	if e&3 != 0 {
		g = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&31 != 10 {
		g = e
		goto a
	}
	if v&16384 != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = b4
	N = b5
aa:
	if N == 0 {
		goto ab
	}
	ah = ag + N<<2 - 4
	w = N
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if b6 != 0 {
		goto ad
	}
	aM = w - 1
	if aM != 0 {
		ah = ah - 4
		w = aM
		goto ac
	}
	g = 1
	goto a
Z:
	ag = e + 8
	N = int32(uint32(v)>>15) & 7
	goto aa
ab:
	g = 1
	goto a
ad:
	b7 = base.B2i32(w != 1)
	if w != 1 {
		ai = b7
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	if v&8192 != 0 {
		goto ae
	}
	if 1073741824 < uint32(j) {
		ai = j
		goto d
	}
	aO = 1
	g = aO - j<<(uint(aO)%32)
	goto a
d:
	x = e
	aj = ai
	O = w
	ak = v
	goto F
ae:
	if 1073741823 < uint32(j) {
		ai = j
		goto d
	}
	aN = 1
	g = j<<(uint(aN)%32) | aN
	goto a
G:
	m.StepsLeft = b - 1
	Fn352(m, x, O)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		z = x
		A = aj
		B = O
		C = ak
		D = 3
		goto b
	}
	goto H
I:
	aP = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	al = k
	am = y
	an = 37
	aQ = aP
ag:
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	ao = aP
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	S = al
	T = am
	h = aQ
ak:
	cu = m.G1
	aR = 0
	if base.B2i32(cu == aR)|base.B2i32(ao == aR) != 0 {
		goto al
	}
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	ap = S
ao:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ao == 1) != 0 {
		goto ap
	}
	aS = T
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		z = k
		A = y
		B = P
		C = Q
		D = 4
		goto b
	}
	aW = aV
	goto J
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(R)+12))
	al = ch
	am = ci
	an = cj
	aQ = ck
	goto ag
h:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aV = 0
	goto g
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ao = cr
	goto ai
aj:
	ct = m.G0
	l = ct - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	S = l + 12
	T = l + 8
	h = l
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2639(m, S, T)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aT = S
		aU = 0
		goto h
	}
	goto am
an:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = cy
	goto ao
ap:
	aq = 1
	m.StepsLeft = b - 1
	cA = Fn5050(m, ap, an, aq, h)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aq {
		aT = ap
		aU = aq
		goto h
	}
	aS = cA
	goto aq
ar:
	m.G0 = h + 16
	aV = aS
	goto g
K:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
}
func Fn451(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, bp, bq, br, bs, d int32
	var al, D, N, O, A, am, E, bt, bu, bv, bw, bx, by, bz, e, bA int32
	var an, P, Q, bB, bC, F, bD, ao, ap, bE, bF, bG, bH, bI, B, bJ int32
	var bK, bL, bM, bN, R, S, T, U, aq, bO, bP, bQ, bR, bS, bT, bU int32
	var ar, bV, V, as, bW, at, au, W, X, bX, av, G, aw, bY, bZ, ax int32
	var b0, b1, b2, b3, b4, b5, b6, C, b7, b8, b9, ay, ca, b, cb, az int32
	var aA, aB, Y, f, cc, aC, cd, aD, ce, cf, aE, aF, aG, cg, ch, H int32
	var g, i, ci, cj, ck, Z, cl, t, cm, cn, co, h, cp, cq, aH, cr int32
	var cs, ct, I, aI, x, cu, aa, cv, cw, cx, cy, cz, aJ, cA, cB, u int32
	var aK, cC, cD, cE, cF, cG, cH, cI, aL, cJ, cK, aM, cL, aN, ab, cM int32
	var cN, aO, cO, aP, cP, cQ, aQ, cR, cS, aR, cT, cU, cV, cW, aS, aT int32
	var cX, aU, aV, cY, aW, aX, cZ, c0, c1, c2, c3, c4, c5, c6, aY, c7 int32
	var c8, c9, da, db, J, dc, dd, de, df, dg, ac, dh, di, dj, y, ad int32
	var ae, dk, dl, dm, dn, do, dp, dq, af, dr, aZ, ds, dt, z, du, ag int32
	var dv, ah, a0, a1, a2, a3, a4, a5, a6, K, a7, dw, dx, a8, dy, a9 int32
	var dz, dA, ba, bb, bc, bd, dB, dC, dD, dE, dF, dG, ai, dH, dI, dJ int32
	var be, dK, aj, dL, dM, L, dN, dO, dP, dQ, ak, dR, dS, dT, j, k int32
	var l, n, o, p, q, dU, dV, dW, dX, dY, dZ, v, d0, d1, d2 int32
	var w, bf int64
	r = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	d = l0
	al = r
	D = r
	N = r
	O = r
	A = r
	am = r
	E = r
j:
	bt = m.G1
	if bt == 2 {
		goto k
	}
	e = r
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	P = al
	Q = am
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	F = P
p:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(e == ao) != 0 {
		goto q
	}
	b = F
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	Y = N
	f = O
t:
	cc = m.G1
	if f != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	H = D
	g = Y
	i = E
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	Z = H
B:
	cl = m.G1
	if cl != 0 {
		goto C
	}
	t = d + 56
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	h = Z
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
H:
	cq = m.G1
	if f != 0 {
		goto I
	}
	aH = 1
J:
	if aH == 0 {
		x = f
		goto c
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	aI = f
N:
	x = aI
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
	aj = b
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	L = aj
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	dP = m.G1
	if dP == 0 {
		goto W
	}
	ak = L
X:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
d:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	br = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bl
	al = bs
	D = bm
	N = bn
	O = bo
	A = bp
	am = bq
	E = br
	goto j
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 32
	m.StepsLeft = c
	return 0
k:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	e = bz
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(d+56)))
	P = base.B2i32(an != d)
	Q = an
	goto n
o:
	if P != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bC
	goto p
q:
	ap = 0
	bE = m.G1
	if bE == 2 {
		goto aa
	}
	R = F
	S = d
	T = 28
	U = 80
	aq = ap
ab:
	bO = m.G1
	if bO == 2 {
		goto ac
	}
	ar = ap
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	W = R
	X = aq
af:
	bX = m.G1
	av = 0
	if base.B2i32(bX == av)|base.B2i32(ar == av) != 0 {
		goto ag
	}
	ax = W
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ca = m.G1
	if ca == 1 {
		j = F
		k = D
		l = N
		n = O
		o = A
		p = E
		q = 0
		goto a
	}
	b = ay
	goto r
aa:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	R = bJ
	S = bK
	T = bL
	U = bM
	aq = bN
	goto ab
aj:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = G
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = X
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	ay = 0
	goto e
ac:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ar = bU
	goto ad
ae:
	V = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if V != 0 {
		goto ak
	}
	at = V
	au = 0
al:
	W = at
	X = au
	goto af
ak:
	as = V + 12
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = as
	au = bW
	goto al
ag:
	G = 0
	aw = 1
	m.StepsLeft = c - 1
	bY = Fn1438(m, X, S, T, G, G, G, aw, U)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == aw {
		goto aj
	}
	ax = bY
	goto ah
ai:
	ay = ax
	goto e
s:
	az = b + 56
	w = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = w
	*(*int64)(unsafe.Add(a, uint32(b+72))) = w
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = w
	*(*int64)(unsafe.Add(a, uint32(b+48))) = w
	*(*int64)(unsafe.Add(a, uint32(b+40))) = w
	*(*int64)(unsafe.Add(a, uint32(b+32))) = w
	*(*int64)(unsafe.Add(a, uint32(b+24))) = w
	*(*int64)(unsafe.Add(a, uint32(b+16))) = w
	*(*int32)(unsafe.Add(a, uint32(az))) = b
	aA = 0
	aB = base.B2i32(b == aA)
	Y = aB
	f = aB | base.B2i32(b&3 != aA)
	goto t
u:
	aC = cc
	goto v
w:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 1) != 0 {
		goto am
	}
an:
	goto x
am:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	aD = 1
	ce = m.G1
	if ce == aD {
		j = b
		k = D
		l = Y
		n = f
		o = A
		p = E
		q = aD
		goto a
	}
	goto an
y:
	*(*int64)(unsafe.Add(a, uint32(b+60))) = 2
	aE = 12
	aF = b + aE
	aG = d + aE
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = ch
	g = aF
	i = aG
	goto z
A:
	m.StepsLeft = c - 1
	cj = Fn443(m, b, H)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = b
		k = H
		l = g
		n = f
		o = A
		p = i
		q = 2
		goto a
	}
	Z = cj
	goto B
C:
	t = A
	goto D
E:
	m.StepsLeft = c - 1
	cn = Fn443(m, d, b)
	a = m.M
	c = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = b
		k = Z
		l = g
		n = f
		o = t
		p = i
		q = 3
		goto a
	}
	h = cn
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto H
I:
	aH = cq
	goto J
K:
	m.StepsLeft = c - 1
	Fn1499(m, d, h)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = b
		k = h
		l = g
		n = f
		o = t
		p = i
		q = 4
		goto a
	}
	goto L
M:
	if d == h {
		x = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&31 == 27 {
		x = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I | 4096
	aI = I
	goto N
O:
	aa = 0
	cv = m.G1
	if cv == 2 {
		goto ao
	}
	u = h
	aK = aa
ap:
	cC = m.G1
	if cC == 2 {
		goto aq
	}
	aL = aa
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	aN = aa
	ab = aK
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
av:
	cS = m.G1
	aR = 0
	if base.B2i32(cS == aR)|base.B2i32(aL == aR) != 0 {
		goto aw
	}
ax:
	cU = m.G1
	if cU == 0 {
		goto b
	}
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
b:
	da = m.G1
	if da == 1 {
		j = b
		k = h
		l = g
		n = x
		o = t
		p = i
		q = 5
		goto a
	}
	goto P
ao:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = cA
	aK = cB
	goto ap
aA:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = u
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ab
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto b
aq:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = cI
	goto ar
as:
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = *(*int32)(unsafe.Add(a, uint32(cK+552)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+13))))
	aN = base.B2i32(cL&8 == 0)
	ab = aM
	goto at
au:
	if aN != 0 {
		goto ay
	}
	cN = *(*int32)(unsafe.Add(a, uint32(u&-65536)))
	aO = u & 65535
	cO = base.I32_div_u_s(aO, int32(640))
	aP = cN + cO<<2
	cP = *(*int32)(unsafe.Add(a, uint32(aP+456)))
	cQ = base.I32_div_u_s(aO, int32(20))
	aQ = int32(1) << (uint(cQ) % 32)
	if cP&aQ == 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aP+1280)))
	if cR&aQ != 0 {
		goto b
	}
	goto av
aw:
	m.StepsLeft = c - 1
	Fn1503(m, ab, u)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aA
	}
	goto ax
az:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cW&32 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u&-65536)))
	aT = u & 65535
	cX = base.I32_div_u_s(aT, int32(640))
	aU = aS + cX<<2 + 1692
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cY = base.I32_div_u_s(aT, int32(20))
	aW = int32(1) << (uint(cY) % 32)
	if aV&aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = int32(int64(aW) | int64(aV))
	aX = aS + 12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	c0 = cZ | 2
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(c0)
	goto b
Q:
	J = 0
	dc = m.G1
	if dc == 2 {
		goto aB
	}
	y = J
	ad = J
	ae = J
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	af = J
aE:
	dr = m.G1
	aZ = 0
	if base.B2i32(dr == aZ)|base.B2i32(af == aZ) != 0 {
		goto aF
	}
	z = ae
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	ag = ad
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
	K = y
	a7 = ag
aK:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(af == 1) != 0 {
		goto aL
	}
	a9 = K
aM:
	dz = m.G1
	if dz == 0 {
		goto aN
	}
f:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		j = b
		k = h
		l = g
		n = x
		o = t
		p = i
		q = 6
		goto a
	}
	aj = be
	goto R
aB:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	di = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	y = dh
	ad = di
	ae = dj
	goto aC
h:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bd
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ba
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bc
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	be = 0
	goto g
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	af = dq
	goto aE
aF:
	m.StepsLeft = c - 1
	ds = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ba = y
		bb = ad
		bc = ae
		bd = 0
		goto h
	}
	z = ds
	goto aG
aH:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(z))) = bf
	ag = base.B2i32(y <= 0)
	goto aI
aJ:
	if ag != 0 {
		goto f
	}
	ah = 2
	a0 = int32(uint32(y) >> 3)
	a1 = a0 | int32(uint32(int32(uint32(y)>>(uint(ah)%32))|y|a0)>>(uint(ah)%32))
	a2 = 4
	a3 = a1 | int32(uint32(a1)>>(uint(a2)%32))
	a4 = a3 | int32(uint32(a3)>>8)
	a5 = int32(uint32(a4) >> 16)
	a6 = (a4|a5)<<(uint(ah)%32) + a2
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	K = a6
	a7 = a5
	goto aK
aL:
	m.StepsLeft = c - 1
	dx = Fn1441(m, K, 8)
	a = m.M
	c = m.StepsLeft
	a8 = 1
	dy = m.G1
	if dy == a8 {
		ba = K
		bb = a7
		bc = z
		bd = a8
		goto h
	}
	a9 = dx
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a9
	goto f
aO:
	be = z
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	L = dM
	goto T
U:
	m.StepsLeft = c - 1
	Fn4375(m, L, 244, d)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		j = L
		k = h
		l = g
		n = x
		o = t
		p = i
		q = 7
		goto a
	}
	goto V
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = dQ
	goto X
Y:
	m.StepsLeft = c - 1
	Fn4375(m, ak, 245, d)
	a = m.M
	c = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = ak
		k = h
		l = g
		n = x
		o = t
		p = i
		q = 8
		goto a
	}
	goto d
Z:
	m.StepsLeft = c
	return base.B2i32(d == Q)
}
func Fn553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bg, bh, bi, bj, bk, z, bl, bm, bn, bo, k, at, au, av, bp int32
	var bq, br, bs, bt, bu, bv, e, bw, aw, r, bx, by, ax, d, A, c int32
	var n, bz, bA, ay, bB, o, az, B, bC, aA, aB, bD, bE, bF, bG, bH int32
	var aC, bI, bJ, s, aD, bK, bL, bM, bN, bO, bP, bQ, X, bR, C, bS int32
	var aE, aF, aG, aH, aI, Y, D, bT, aJ, bU, bV, Z, bW, E, aK, bX int32
	var bY, aL, bZ, aM, b0, aN, aO, aP, b1, b2, b3, b4, b5, b6, aQ, b7 int32
	var b8, b9, F, ca, aa, cb, G, H, cc, aR, cd, ce, cf, cg, ch, ab int32
	var ci, cj, ac, aS, ck, cl, cm, cn, co, cp, cq, ad, cr, cs, ct, I int32
	var ae, cu, aT, cv, cw, t, cx, cy, aU, cz, cA, aV, aW, cB, cC, cD int32
	var cE, cF, cG, af, cH, cI, cJ, aX, aY, cK, ag, cL, J, K, cM, ah int32
	var cN, cO, cP, cQ, cR, ai, cS, cT, cU, f, aZ, a0, cV, cW, cX, cY int32
	var cZ, c0, c1, aj, c2, a1, u, c3, c4, ak, L, c5, a2, c6, c7, al int32
	var c8, c9, N, da, db, a3, dc, a4, dd, a5, a6, a7, de, df, dg, dh int32
	var di, dj, am, dk, dl, dm, a8, dn, an, do, O, P, dp, dq, dr, ao int32
	var ds, p, v, dt, a9, du, dv, ba, l, q, dw, bb, dx, dy, dz, ap int32
	var dA, w, dB, dC, Q, bc, dD, dE, dF, aq, dG, x, dH, dI, R, dJ int32
	var bd, dK, dL, dM, ar, dN, S, dO, dP, dQ, T, U, dR, dS, dT, V int32
	var dU, dV, dW, be, dX, g, h, i, j, dY, dZ, d0, d1, d2, d3, W int32
	var d4, d5, d6 int32
	var d7, bf, d8, as float64
	y = 0
	bg = m.G1
	if bg == 2 {
		goto n
	}
	k = l0
	at = y
	au = y
	av = y
o:
	bp = m.G1
	if bp == 2 {
		goto p
	}
	e = y
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	d = k
	A = at
	c = au
	n = av
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	B = A
u:
	bC = m.G1
	aA = 0
	if base.B2i32(bC == aA)|base.B2i32(e == aA) != 0 {
		goto v
	}
	aa = d
w:
	cb = m.G1
	if cb == 0 {
		l = aa
		q = B
		goto b
	}
	G = aa
	H = B
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	ag = G
z:
	cL = m.G1
	if cL == 0 {
		l = ag
		q = H
		goto b
	}
	J = ag
	K = H
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	an = J
C:
	do = m.G1
	if do == 0 {
		l = an
		q = K
		goto b
	}
	O = an
	P = K
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	ao = O
F:
	ds = m.G1
	if ds == 0 {
		l = ao
		q = P
		goto b
	}
	p = ao
	v = P
f:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ba = p
H:
	l = ba
	q = v
b:
	dw = m.G1
	if c != 0 {
		goto I
	}
	bb = 1
J:
	if bb != 0 {
		goto K
	}
	w = l
L:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto M
	}
	Q = base.B2i32(c&3 == 0)
N:
	if Q != 0 {
		goto O
	}
	bc = 1
P:
	if bc != 0 {
		goto Q
	}
	x = w
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	R = Q
T:
	dJ = m.G1
	if R != 0 {
		goto U
	}
	bd = 1
V:
	if bd != 0 {
		goto W
	}
	S = x
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	T = R
	U = c
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	V = S
ab:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 9) != 0 {
		goto ac
	}
	be = V
ad:
	dX = m.G1
	if dX == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = bl
	at = bo
	au = bn
	av = bm
	goto o
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = j
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = n
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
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
	e = bv
	goto q
r:
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	r = k + 4
c:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = ax
	A = ax & 1
	c = bx
	n = by
	goto s
g:
	switch k {
	case 0:
		r = 17863916
		goto c
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if k&1 != 0 {
		goto ah
	}
	aw = 17865128
ai:
	r = aw
	goto c
ag:
	r = 17863912
	goto c
af:
	r = 17863908
	goto c
ah:
	aw = 17863836
	goto ai
t:
	if A != 0 {
		az = A
		goto aj
	}
	bA = base.B2i32(d == 0)
	if d == 0 {
		p = d
		v = bA
		goto f
	}
	ay = d & 2
	if ay != 0 {
		p = d
		v = ay
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	o = bB&31 - 4
	switch o {
	case 0:
		G = d
		H = o
		goto x
	default:
		p = d
		v = o
		goto f
	case 6:
		az = o
	case 10:
		O = d
		P = o
		goto D
	case 11:
		J = d
		K = o
		goto A
	}
aj:
	B = az
	goto u
v:
	aB = 0
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	s = d
	aD = aB
al:
	bK = m.G1
	if bK == 2 {
		goto am
	}
	X = aB
an:
	bR = m.G1
	if bR != 0 {
		goto ao
	}
	C = base.B2i32(s&1 == 0)
ap:
	bS = m.G1
	if bS == 0 {
		goto aq
	}
	Y = s
	D = C
ar:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(X == aJ) != 0 {
		goto as
	}
	Z = Y
at:
	bW = m.G1
	if bW == 0 {
		goto au
	}
	E = Z
	aK = D
av:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(X == 1) != 0 {
		goto aw
	}
	aM = E
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		g = d
		h = B
		i = c
		j = 0
		goto a
	}
	aa = F
	goto w
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	s = bI
	aD = bJ
	goto al
h:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aP
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	F = 0
	goto d
am:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	X = bQ
	goto an
ao:
	C = aD
	goto ap
aq:
	if C != 0 {
		E = s
		aK = C
		goto av
	}
	aE = 0
	aF = s >> 1
	aG = aE - aF
	aH = base.B2i32(aF == -1073741824)
	if aH != aE {
		Y = aH
		D = aG
		goto ar
	}
	aI = 1
	F = aG<<(uint(aI)%32) | aI
	goto d
as:
	m.StepsLeft = b - 1
	bU = Fn360(m, D)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aN = Y
		aO = D
		aP = 0
		goto h
	}
	Z = bU
	goto at
au:
	F = Z
	goto d
aw:
	m.StepsLeft = b - 1
	bY = Fn396(m, E)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bZ = m.G1
	if bZ == aL {
		aN = E
		aO = aK
		aP = aL
		goto h
	}
	aM = bY
	goto ax
ay:
	F = aM
	goto d
y:
	aR = 0
	cd = m.G1
	if cd == 2 {
		goto az
	}
	ac = G
	aS = aR
	bf = float64(0)
aA:
	ck = m.G1
	if ck == 2 {
		goto aB
	}
	ad = aR
aC:
	cr = m.G1
	if cr == 0 {
		goto aD
	}
	I = ac
	ae = aS
	as = bf
aE:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(ad == aT) != 0 {
		goto aF
	}
	t = I
aG:
	cx = m.G1
	if cx == 0 {
		goto aH
	}
aI:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ad == 1) != 0 {
		goto aJ
	}
aK:
	cA = m.G1
	if cA == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = 1
	cK = m.G1
	if cK == aY {
		g = G
		h = H
		i = c
		j = aY
		goto a
	}
	ag = aX
	goto z
az:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	d7 = *(*float64)(unsafe.Add(a, uint32(ab)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ci
	aS = cj
	bf = d7
	goto aA
j:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aV
	*(*float64)(unsafe.Add(a, uint32(af)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aX = 0
	goto i
aB:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ad = cq
	goto aC
aD:
	d8 = *(*float64)(unsafe.Add(a, uint32(ac+8)))
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ct
	ae = cs
	as = d8
	goto aE
aF:
	m.StepsLeft = b - 1
	cv = Fn1440(m, I, ae, 4, 16)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aV = I
		aW = 0
		goto j
	}
	t = cv
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(t+8))) = base.F64_neg(as)
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4765(m, t)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cz = m.G1
	if cz == aU {
		aV = t
		aW = aU
		goto j
	}
	goto aK
aL:
	aX = t
	goto i
B:
	ah = 0
	cN = m.G1
	if cN == 2 {
		goto aM
	}
	f = J
	aZ = ah
	a0 = ah
aN:
	cV = m.G1
	if cV == 2 {
		goto aO
	}
	aj = ah
aP:
	c2 = m.G1
	if c2 == 0 {
		goto aQ
	}
	ak = aZ
	L = a0
aR:
	c5 = m.G1
	a2 = 0
	if base.B2i32(c5 == a2)|base.B2i32(aj == a2) != 0 {
		goto aS
	}
	al = L
aT:
	c8 = m.G1
	if c8 == 0 {
		goto aU
	}
	N = f
aV:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aj == 1) != 0 {
		goto aW
	}
	a4 = N
aX:
	dd = m.G1
	if dd == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dn = m.G1
	if dn == 1 {
		g = J
		h = K
		i = c
		j = 2
		goto a
	}
	an = a8
	goto C
aM:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f = cS
	aZ = cT
	a0 = cU
	goto aN
l:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a7
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a5
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a6
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	a8 = 0
	goto k
aO:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aj = c1
	goto aP
aQ:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	u = f + 4
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	c4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ak = c3
	L = c4
	goto aR
m:
	switch f {
	case 0:
		u = 17863916
		goto e
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if f&1 != 0 {
		goto a1
	}
	a1 = 17865128
a2:
	u = a1
	goto e
a0:
	u = 17863912
	goto e
aZ:
	u = 17863908
	goto e
a1:
	a1 = 17863836
	goto a2
aS:
	m.StepsLeft = b - 1
	c6 = Fn2686(m, L)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		a5 = f
		a6 = L
		a7 = 0
		goto l
	}
	al = c6
	goto aT
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = c9
	goto aV
aW:
	m.StepsLeft = b - 1
	db = Fn3315(m, ak, al, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dc = m.G1
	if dc == a3 {
		a5 = N
		a6 = al
		a7 = a3
		goto l
	}
	a4 = db
	goto aX
aY:
	a8 = a4
	goto k
E:
	m.StepsLeft = b - 1
	dq = Fn531(m, O)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = O
		h = P
		i = c
		j = 3
		goto a
	}
	ao = dq
	goto F
G:
	a9 = 0
	m.StepsLeft = b - 1
	du = Fn5050(m, p, 133, a9, a9)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = p
		h = v
		i = c
		j = 4
		goto a
	}
	ba = du
	goto H
I:
	bb = dw
	goto J
K:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 5) != 0 {
		goto a3
	}
	ap = l
a4:
	dA = m.G1
	if dA == 0 {
		goto a5
	}
	w = ap
	goto L
a3:
	m.StepsLeft = b - 1
	dy = Fn527(m, n, c, l)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = l
		h = q
		i = c
		j = 5
		goto a
	}
	ap = dy
	goto a4
a5:
	m.StepsLeft = b
	return ap
M:
	Q = q
	goto N
O:
	bc = dB
	goto P
Q:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 6) != 0 {
		goto a6
	}
	aq = w
a7:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	x = aq
	goto R
a6:
	m.StepsLeft = b - 1
	dE = Fn527(m, n, c, w)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = w
		h = Q
		i = c
		j = 6
		goto a
	}
	aq = dE
	goto a7
a8:
	m.StepsLeft = b
	return aq
S:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	R = base.B2i32(dI&31 == 14)
	goto T
U:
	bd = dJ
	goto V
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 7) != 0 {
		goto a9
	}
	ar = x
ba:
	dN = m.G1
	if dN == 0 {
		goto bb
	}
	S = ar
	goto X
a9:
	m.StepsLeft = b - 1
	dL = Fn527(m, n, c, x)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = x
		h = R
		i = c
		j = 7
		goto a
	}
	ar = dL
	goto ba
bb:
	m.StepsLeft = b
	return ar
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = dP
	U = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = Fn533(m, U, S)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = S
		h = T
		i = U
		j = 8
		goto a
	}
	V = dS
	goto ab
ac:
	m.StepsLeft = b - 1
	dV = Fn527(m, n, T, V)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = V
		h = T
		i = U
		j = 9
		goto a
	}
	be = dV
	goto ad
ae:
	m.StepsLeft = b
	return be
}
func Fn573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, av, aw, ax, ay, az, i, aA, aB, aC, c, d, R, aD, aE, aF int32
	var aG, aH, aI, aJ, z, aK, S, H, e, aL, aM, j, T, k, aN, l int32
	var U, n, aO, o, V, p, aP, q, W, r, aQ, X, Y, aR, aS, aT int32
	var Z, aU, aV, aa, aW, aX, aY, A, aZ, a0, a1, a2, a3, s, a4, a5 int32
	var a6, a7, a8, t, u, ab, ac, ad, a9, ba, bb, bc, bd, be, bf, I int32
	var bg, bh, ae, B, C, v, bi, af, bj, ag, bk, bl, w, bm, J, bn int32
	var bo, K, bp, bq, ah, L, br, ai, aj, ak, bs, al, am, an, bt, bu int32
	var bv, bw, bx, by, x, bz, bA, bB, ao, bC, ap, bD, aq, ar, as, bE int32
	var at, g, bF, N, bG, bH, bI, bJ, bK, bL, y, bM, bN, bO int32
	var au, bP, bQ, h, f, bR, D, bS, O, E, F, P, Q float64
	G = 0
	au = float64(0)
	av = m.G1
	if av == 2 {
		goto n
	}
	c = l0
	d = l1
	R = G
	h = au
	f = au
o:
	aD = m.G1
	if aD == 2 {
		goto p
	}
	z = G
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	H = G
	e = R
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	X = H
u:
	Y = 0
	aR = m.G1
	if aR == Y {
		goto v
	}
w:
	aT = m.G1
	Z = 0
	if base.B2i32(aT == Z)|base.B2i32(z == Z) != 0 {
		goto x
	}
	D = h
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
	O = f
A:
	aX = m.G1
	if aX == 0 {
		ar = base.F64_ne(D, O)
		goto B
	}
	E = D
	F = O
f:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
	ap = c
D:
	bD = m.G1
	if bD != 0 {
		goto E
	}
	aq = base.B2i32(ap == 0)
F:
	ar = aq
B:
	if ar != 0 {
		goto G
	}
	as = 6
H:
	bE = m.G1
	if bE != 0 {
		goto I
	}
	at = as
J:
	g = at
a:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*float64)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aA
	d = aC
	R = aB
	h = bP
	f = bQ
	goto o
g:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = N
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(y)+12)) = P
	*(*float64)(unsafe.Add(a, uint32(y)+20)) = Q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return 0
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto q
r:
	S = 0
	H = base.B2i32(d == S)
	e = S
	goto s
t:
	if H != 0 {
		g = e
		goto a
	}
	if d&3 != 0 {
		g = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM&31 != 14 {
		g = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == 0 {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	k = j + 4
b:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l == 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	n = l + 4
c:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN != aO {
		g = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	p = o + 4
d:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if q == 0 {
		goto k
	}
	if q&3 != 0 {
		goto k
	}
	r = q + 4
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP != aQ {
		g = e
		goto a
	}
	X = base.B2i32(c == 0)
	goto u
h:
	switch j {
	case 0:
		k = 17863916
		goto b
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if j&1 != 0 {
		goto N
	}
	T = 17865128
O:
	k = T
	goto b
M:
	k = 17863912
	goto b
L:
	k = 17863908
	goto b
N:
	T = 17863836
	goto O
i:
	switch l {
	case 0:
		n = 17863916
		goto c
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if l&1 != 0 {
		goto R
	}
	U = 17865128
S:
	n = U
	goto c
Q:
	n = 17863912
	goto c
P:
	n = 17863908
	goto c
R:
	U = 17863836
	goto S
j:
	switch o {
	case 0:
		p = 17863916
		goto d
	default:
	case 2:
		goto T
	case 6:
		goto U
	}
	if o&1 != 0 {
		goto V
	}
	V = 17865128
W:
	p = V
	goto d
U:
	p = 17863912
	goto d
T:
	p = 17863908
	goto d
V:
	V = 17863836
	goto W
k:
	switch q {
	case 0:
		r = 17863916
		goto e
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if q&1 != 0 {
		goto Z
	}
	W = 17865128
aa:
	r = W
	goto e
Y:
	r = 17863912
	goto e
X:
	r = 17863908
	goto e
Z:
	W = 17863836
	goto aa
v:
	if X != 0 {
		E = h
		F = f
		goto f
	}
	if c&3 != 0 {
		E = h
		F = f
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&31 != 4 {
		E = h
		F = f
		goto f
	}
	goto w
x:
	m.StepsLeft = b - 1
	bR = Fn2869(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		P = h
		Q = f
		N = 0
		goto g
	}
	D = bR
	goto y
z:
	m.StepsLeft = b - 1
	bS = Fn2869(m, d)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aW = m.G1
	if aW == aa {
		P = D
		Q = f
		N = aa
		goto g
	}
	O = bS
	goto A
C:
	A = 0
	aZ = m.G1
	if aZ == 2 {
		goto ab
	}
	t = c
	u = d
	ab = A
	ac = A
	ad = A
ac:
	a9 = m.G1
	if a9 == 2 {
		goto ad
	}
	I = A
ae:
	bg = m.G1
	if bg == 0 {
		goto af
	}
	B = ab
	C = ac
	v = ad
ag:
	bi = m.G1
	if C != 0 {
		goto ah
	}
	af = 1
ai:
	if af != 0 {
		goto aj
	}
	ak = B
ak:
	bs = m.G1
	if bs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bC = m.G1
	if bC == 1 {
		P = E
		Q = F
		N = 2
		goto g
	}
	ap = ao
	goto D
ab:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = a4
	u = a8
	ab = a5
	ac = a6
	ad = a7
	goto ac
m:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	ao = 0
	goto l
ad:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = bf
	goto ae
af:
	bh = m.G0
	ae = bh - 16
	m.G0 = ae
	B = 6
	C = base.B2i32(t == u)
	v = ae
	goto ag
ah:
	af = bi
	goto ai
aj:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(I == ag) != 0 {
		goto am
	}
	w = B
an:
	bm = m.G1
	if bm != 0 {
		goto ao
	}
	J = base.B2i32(w != 10)
ap:
	bn = m.G1
	if bn == 0 {
		goto aq
	}
ar:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(I == 1) != 0 {
		goto as
	}
	ah = w
at:
	L = ah
au:
	br = m.G1
	if br != 0 {
		goto av
	}
	if L&-3 != 0 {
		goto aw
	}
	ai = 0
ax:
	aj = ai
ay:
	ak = aj
	goto ak
am:
	m.StepsLeft = b - 1
	bk = Fn4917(m, t, u)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		al = B
		am = C
		an = 0
		goto m
	}
	w = bk
	goto an
ao:
	J = C
	goto ap
aq:
	if J != 0 {
		L = w
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	goto ar
as:
	K = 1
	m.StepsLeft = b - 1
	bp = Fn5050(m, t, 140, K, v)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == K {
		al = w
		am = J
		an = K
		goto m
	}
	ah = bp
	goto at
av:
	aj = L
	goto ay
aw:
	ai = 6
	goto ax
al:
	m.G0 = v + 16
	ao = ak
	goto l
E:
	aq = d
	goto F
G:
	as = Y
	goto H
I:
	at = e
	goto J
K:
	m.StepsLeft = b
	return g
}
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, u, bJ, bK, bL, bM, bN, bO, n, r, aO int32
	var o, p, aP, bP, bQ, bR, bS, bT, bU, bV, c, bW, bX, ad, H, I int32
	var bY, bZ, aQ, b0, b1, aR, B, b2, J, b3, b4, b5, b6, C, b7, b8 int32
	var b9, aS, ca, cb, aT, K, cc, cd, aU, ce, D, cf, E, cg, aV, ch int32
	var ci, cj, ck, cl, v, cm, cn, co, cp, cq, cr, L, ae, af, ag, ah int32
	var aW, cs, ct, cu, cv, cw, cx, cy, aX, cz, cA, ai, cB, aY, cC, cD int32
	var aZ, cE, cF, cG, cH, cI, cJ, cK, w, cL, cM, cN, a0, cO, aj, cP int32
	var d, e, ak, cQ, al, cR, cS, cT, cU, cV, N, cW, cX, cY, cZ, O int32
	var am, an, ao, c0, c1, c2, c3, c4, c5, c6, c7, a1, a2, c8, c9, a3 int32
	var da, db, dc, dd, de, df, dg, P, dh, di, dj, a4, dk, Q, dl, ap int32
	var dm, a5, a6, a7, R, f, aq, dn, a8, do, dp, dq, dr, ds, a9, dt int32
	var du, S, ba, dv, dw, dx, dy, dz, dA, dB, bb, dC, dD, ar, dE, bc int32
	var dF, dG, bd, dH, dI, dJ, dK, dL, dM, dN, be, dO, dP, dQ, bf, dR int32
	var q, dS, dT, dU, F, dV, as, dW, dX, dY, dZ, d0, at, d1, d2, d3 int32
	var au, av, bg, d4, d5, d6, d7, d8, d9, ea, bh, eb, ec, T, aw, ed int32
	var bi, ee, ef, bj, eg, eh, ei, ej, ek, el, em, ax, en, eo, ep, bk int32
	var eq, s, er, bl, U, es, V, et, eu, ev, ew, ex, x, ey, ez, eA int32
	var eB, eC, eD, ay, W, az, G, aA, bm, eE, eF, eG, eH, eI, eJ, eK int32
	var aB, eL, eM, t, aC, X, aD, Y, eN, bn, aE, eO, bo, bp, eP, eQ int32
	var aF, eR, eS, aG, aH, eT, eU, bq, eV, br, eW, bs, bt, bu, bv, eX int32
	var eY, eZ, e0, e1, e2, y, e3, e4, e5, bw, e6, bx, e7, Z, aa, e8 int32
	var by, ab, aI, e9, fa, fb, ac, aJ, aK, aL, aM, fc, bz, bA, bB, bC int32
	var bD, fd, fe, aN, ff, fg, fh, g, h, i, j, k, l, fi, fj, fk int32
	var fl, fm, fn, z, fo, fp, fq int32
	_ = fa
	A = 0
	bE = m.G1
	if bE == 2 {
		goto i
	}
	n = l0
	r = l1
	aO = A
	o = A
	p = A
	aP = A
j:
	bP = m.G1
	if bP == 2 {
		goto k
	}
	c = A
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	H = aO
	I = aP
n:
	bY = m.G1
	if bY|H != 0 {
		goto o
	}
	B = r >> 1
p:
	b2 = m.G1
	if b2 != 0 {
		goto q
	}
	J = base.B2i32(B <= 0)
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	C = J
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	K = B
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	D = K
x:
	cf = m.G1
	if cf != 0 {
		goto y
	}
	E = I + 12
z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	aj = n
B:
	cP = m.G1
	if cP == 0 {
		ac = aj
		aJ = D
		aK = E
		aL = o
		aM = p
		goto b
	}
	d = aj
	e = D
	ak = E
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 3) != 0 {
		goto D
	}
	Q = ak
E:
	dl = m.G1
	if dl == 0 {
		goto F
	}
	R = Q
	f = o
	aq = p
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 4) != 0 {
		goto H
	}
	q = aq
I:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
	F = R
K:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 6) != 0 {
		goto L
	}
	s = e
M:
	er = m.G1
	if er == 0 {
		goto N
	}
	U = F
O:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(c == 7) != 0 {
		goto P
	}
	bx = s
Q:
	e7 = m.G1
	if e7 == 0 {
		goto R
	}
	ab = bx
	aI = U
S:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 8) != 0 {
		goto T
	}
U:
	ac = d
	aJ = ab
	aK = aI
	aL = f
	aM = q
b:
	fc = m.G1
	if fc == 0 {
		goto V
	}
	bz = ac
	bA = aJ
	bB = aK
	bC = aL
	bD = aM
W:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	aN = bz
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	fh = m.G1
	if fh == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = bJ
	r = bO
	aO = bK
	o = bL
	p = bN
	aP = bM
	goto j
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = l
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	c = bV
	goto l
m:
	bX = m.G0
	ad = bX - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = r
	H = base.B2i32(r&1 == 0)
	I = ad
	goto n
o:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(c == aQ) != 0 {
		goto ac
	}
	aR = r
ad:
	B = aR
	goto p
ac:
	m.StepsLeft = b - 1
	b0 = Fn2657(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = n
		h = r
		i = H
		j = o
		k = p
		l = 0
		goto a
	}
	aR = b0
	goto ad
q:
	J = H
	goto r
s:
	if J != 0 {
		bz = n
		bA = B
		bB = J
		bC = o
		bD = p
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	m.StepsLeft = b - 1
	b6 = Fn4896(m, b5)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(b6 != 0)
	goto t
u:
	if C != 0 {
		d = n
		e = B
		ak = C
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	m.StepsLeft = b - 1
	aS = Fn4907(m, b9)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto ae
	}
	aT = 0
af:
	K = aT
	goto v
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+20)))
	aT = cb
	goto af
w:
	m.StepsLeft = b - 1
	cd = Fn4347(m, K)
	a = m.M
	b = m.StepsLeft
	aU = 1
	ce = m.G1
	if ce == aU {
		g = n
		h = K
		i = C
		j = o
		k = p
		l = aU
		goto a
	}
	D = cd
	goto x
y:
	E = C
	goto z
A:
	aV = 0
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	L = n
	ae = D
	af = 1
	ag = E
	ah = 443
	aW = aV
ah:
	cs = m.G1
	if cs == 2 {
		goto ai
	}
	aX = aV
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	ai = aW
al:
	cB = m.G1
	aY = 0
	if base.B2i32(cB == aY)|base.B2i32(aX == aY) != 0 {
		goto am
	}
	aZ = L
an:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cO = m.G1
	if cO == 1 {
		g = n
		h = D
		i = E
		j = o
		k = p
		l = 2
		goto a
	}
	aj = a0
	goto B
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = cm
	ae = cn
	af = co
	ag = cp
	ah = cq
	aW = cr
	goto ah
ap:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	a0 = 0
	goto c
ai:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aX = cy
	goto aj
ak:
	m.StepsLeft = b - 1
	cA = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	ai = cA
	goto al
am:
	m.StepsLeft = b - 1
	cC = Fn869(m, L, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ap
	}
	aZ = cC
	goto an
ao:
	a0 = aZ
	goto c
D:
	al = 0
	cR = m.G1
	if cR == 2 {
		goto aq
	}
	O = d
	am = 3025
	an = al
	ao = al
ar:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto as
	}
	a1 = al
at:
	if base.B2i32(c0 == 0)|base.B2i32(a1 == 0) != 0 {
		goto au
	}
	a3 = O
av:
	da = m.G1
	if da == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		g = d
		h = e
		i = ak
		j = o
		k = p
		l = 3
		goto a
	}
	Q = a4
	goto E
aq:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	cX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cW
	am = cX
	an = cY
	ao = cZ
	goto ar
ax:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a2
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	a4 = 0
	goto d
as:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a1 = c7
	goto at
au:
	a2 = 0
	m.StepsLeft = b - 1
	c8 = Fn4928(m, O, am, an, ao, 10, a2)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ax
	}
	a3 = c8
	goto av
aw:
	a4 = a3
	goto d
F:
	ap = Q >> 1
	dm = base.B2i32(uint32(e) < uint32(ap))
	if uint32(e) < uint32(ap) {
		goto ay
	}
	a5 = ap
az:
	a6 = Q & 1
	if a6 != 0 {
		goto aA
	}
	a7 = e
aB:
	R = a6
	f = a7
	aq = dm
	goto G
ay:
	a5 = e
	goto az
aA:
	a7 = a5
	goto aB
H:
	a8 = 0
	do = m.G1
	if do == 2 {
		goto aC
	}
	S = f
	ba = a8
aD:
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	bb = a8
aF:
	dC = m.G1
	if dC == 0 {
		goto aG
	}
	ar = ba
aH:
	dE = m.G1
	bc = 0
	if base.B2i32(dE == bc)|base.B2i32(bb == bc) != 0 {
		goto aI
	}
	bd = S
aJ:
	dH = m.G1
	if dH == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dR = m.G1
	if dR == 1 {
		g = d
		h = e
		i = R
		j = f
		k = aq
		l = 4
		goto a
	}
	q = bf
	goto I
aC:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a9)))
	du = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	S = dt
	ba = du
	goto aD
aL:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(be))) = S
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ar
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bf = 0
	goto e
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bb = dB
	goto aF
aG:
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = dD
	goto aH
aI:
	m.StepsLeft = b - 1
	dF = Fn169(m, ar, S)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aL
	}
	bd = dF
	goto aJ
aK:
	bf = bd
	goto e
J:
	m.StepsLeft = b - 1
	dT = Fn2953(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		g = d
		h = e
		i = R
		j = f
		k = q
		l = 5
		goto a
	}
	F = dT
	goto K
L:
	as = 0
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	au = 5
	av = as
	bg = as
aN:
	d4 = m.G1
	if d4 == 2 {
		goto aO
	}
	bh = as
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
	T = au
	aw = bg
aR:
	ed = m.G1
	bi = 0
	if base.B2i32(ed == bi)|base.B2i32(bh == bi) != 0 {
		goto aS
	}
	bj = T
aT:
	eg = m.G1
	if eg == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eq = m.G1
	if eq == 1 {
		g = d
		h = e
		i = F
		j = f
		k = q
		l = 6
		goto a
	}
	s = bk
	goto M
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = d1
	av = d2
	bg = d3
	goto aN
aV:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bk = 0
	goto f
aO:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bh = ea
	goto aP
aQ:
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	T = au<<12 | 26
	aw = ec
	goto aR
aS:
	m.StepsLeft = b - 1
	ee = Fn1440(m, aw, av, T, 20)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aV
	}
	bj = ee
	goto aT
aU:
	bk = bj
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f
	*(*int32)(unsafe.Add(a, uint32(s+12))) = base.B2i32(F == 1) | base.B2i32(F < 0)
	bl = s + 8
	*(*int32)(unsafe.Add(a, uint32(bl))) = q
	U = bl
	goto O
P:
	V = 0
	et = m.G1
	if et == 2 {
		goto aW
	}
	ay = d
	W = 3073
	az = V
	G = 444
	aA = s
	bm = V
aX:
	eE = m.G1
	if eE == 2 {
		goto aY
	}
	aB = V
aZ:
	eL = m.G1
	if eL == 0 {
		goto a0
	}
	X = ay
	aD = az
	Y = bm
a1:
	eN = m.G1
	if X != 0 {
		goto a2
	}
	bn = 1
a3:
	aE = 0
	eO = m.G1
	if base.B2i32(eO == aE)|base.B2i32(aB == aE) != 0 {
		goto a4
	}
	bo = aE
a5:
	if bo != 0 {
		goto a6
	}
	aF = aD
a7:
	eR = m.G1
	if eR == 0 {
		goto a8
	}
	aG = X
	aH = W
a9:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aB == 1) != 0 {
		goto ba
	}
	br = G
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e6 = m.G1
	if e6 == 1 {
		g = d
		h = s
		i = U
		j = f
		k = q
		l = 7
		goto a
	}
	bx = bw
	goto Q
aW:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 24
	ex = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	ez = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ay = ey
	W = ez
	az = eA
	G = eB
	aA = eC
	bm = eD
	goto aX
h:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bv
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = Y
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	bw = 0
	goto g
aY:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aB = eK
	goto aZ
a0:
	eM = m.G0
	t = eM - 32
	m.G0 = t
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	X = base.B2i32(G == aC)
	aD = aC
	Y = t
	goto a1
a2:
	bn = eN
	goto a3
a4:
	bo = bn
	goto a5
a6:
	bp = 0
	m.StepsLeft = b - 1
	eP = Fn2940(m, G, aA, bp, -1)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bs = X
		bt = W
		bu = aD
		bv = bp
		goto h
	}
	aF = eP
	goto a7
a8:
	eS = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = Y + 12
	aH = eS
	goto a9
ba:
	m.StepsLeft = b - 1
	eU = Fn5061(m, 2859, aG, aF, aH)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eV = m.G1
	if eV == bq {
		bs = aG
		bt = aH
		bu = aF
		bv = bq
		goto h
	}
	br = eU
	goto bb
bc:
	m.G0 = Y + 32
	bw = br
	goto g
R:
	Z = *(*int32)(unsafe.Add(a, uint32(U)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&8192 != 0 {
		goto bd
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	by = e8
be:
	if by <= 0 {
		ac = d
		aJ = Z
		aK = aa
		aL = f
		aM = q
		goto b
	}
	ab = Z
	aI = aa
	goto S
bd:
	by = int32(uint32(aa)>>15) & 127
	goto be
T:
	m.StepsLeft = b - 1
	fa = Fn5057(m, ab)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = d
		h = ab
		i = aI
		j = f
		k = q
		l = 8
		goto a
	}
	goto U
V:
	m.G0 = I + 16
	m.StepsLeft = b
	return ac
X:
	fe = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = fe
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, aN, 16834236, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = aN
		h = bA
		i = bB
		j = bC
		k = bD
		l = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, an, c int32
	var r, s, ao, ap, P, a8, a9, ba, bb, bc, bd, be, f, bf, bg, aq int32
	var bh, bi, bj, bk, ar, v, d, t, bl, bm, bn, as, at, bo, bp, bq int32
	var br, bs, Q, bt, bu, bv, w, R, au, bw, bx, by, bz, bA, bB, bC int32
	var av, bD, bE, S, bF, aw, bG, bH, ax, bI, bJ, bK, bL, bM, bN, bO int32
	var T, bP, bQ, bR, ay, bS, az, g, bT, aA, aB, u, h, i, bU, bV int32
	var U, bW, bX, x, bY, y, bZ, b0, b1, aC, aD, b2, aE, V, z, b3 int32
	var b4, A, B, b5, b6, b7, b8, b9, ca, C, cb, cc, cd, ce, D, W int32
	var X, Y, cf, cg, ch, ci, cj, ck, cl, cm, aF, aG, cn, co, aH, cp int32
	var cq, cr, cs, ct, cu, cv, E, cw, cx, cy, aI, cz, Z, cA, aJ, cB int32
	var cC, cD, aa, cE, F, aK, cF, G, cG, cH, cI, cJ, cK, cL, H, cM int32
	var cN, cO, cP, I, ab, ac, ad, cQ, cR, cS, cT, cU, cV, cW, cX, aL int32
	var aM, cY, cZ, aN, c0, c1, c2, c3, c4, c5, c6, J, c7, c8, c9, aO int32
	var da, ae, db, aP, dc, dd, de, aQ, af, df, ag, aR, dg, aS, K, k int32
	var dh, di, ah, ai, dj, dk, dl, dm, dn, do, L, dp, dq, dr, ds, aj int32
	var ak, al, am, dt, du, dv, dw, dx, dy, dz, dA, aT, aU, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, N, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var aV, dT, l, n, o, p, q, dU, dV, dW, dX, dY, dZ, j, d0, d1 int32
	var d2 int32
	_ = dB
	O = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	an = l0
	c = l1
	r = l2
	s = l3
	ao = l4
	ap = O
	P = O
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	f = O
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	v = an
	d = ao
	t = ap
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
p:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(f == as) != 0 {
		goto q
	}
	az = v
r:
	g = az
d:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	u = r
	h = s
	i = P
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	x = g
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	y = x
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	aC = y
B:
	aD = aC
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	V = aD
	z = u
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	A = V
	B = z
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Z = A
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	F = Z
	aK = B
K:
	cF = m.G1
	if cF != 0 {
		goto L
	}
	G = d + 12
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	ae = F
O:
	db = m.G1
	if db == 0 {
		goto P
	}
	ag = ae
	aR = G
Q:
	dg = m.G1
	if dg != 0 {
		goto R
	}
	if ag == 0 {
		goto b
	}
	aS = c + 8
S:
	K = aR
	k = aS
c:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	ah = k
	ai = K
U:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
b:
	dT = m.G1
	if dT == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = a1
	c = a7
	r = a2
	s = a3
	ao = a4
	ap = a5
	P = a6
	goto j
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 28
	m.StepsLeft = b
	return 0
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = be
	goto l
m:
	bg = m.G0
	aq = bg - 16
	m.G0 = aq
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+552)))
	m.StepsLeft = b - 1
	Fn1501(m, bi, c)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&32 != 0 {
		goto Z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = bk
aa:
	v = 2
	d = aq
	t = ar
	goto n
Z:
	ar = c + 8
	goto aa
o:
	switch r {
	case 0:
		g = v
		goto d
	case 1:
		goto ab
	default:
	}
	goto p
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	g = bm
	goto d
q:
	at = 0
	bo = m.G1
	if bo == 2 {
		goto ac
	}
	w = r
	R = s
	au = at
ad:
	bw = m.G1
	if bw == 2 {
		goto ae
	}
	av = at
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
	S = au
ah:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(av == aw) != 0 {
		goto ai
	}
	ax = w
aj:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		l = v
		n = r
		o = s
		p = P
		q = 0
		goto a
	}
	az = ay
	goto r
ac:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	w = bt
	R = bu
	au = bv
	goto ad
al:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	ay = 0
	goto e
ae:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	av = bC
	goto af
ag:
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	S = bE
	goto ah
ai:
	m.StepsLeft = b - 1
	bG = Fn172(m, S, w, R)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto al
	}
	ax = bG
	goto aj
ak:
	ay = ax
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	aA = t + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	u = aA
	h = aB
	i = base.B2i32(aB != 2)
	goto t
u:
	if i != 0 {
		y = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto v
w:
	U = 1
	m.StepsLeft = b - 1
	bW = Fn171(m, U, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == U {
		l = g
		n = u
		o = h
		p = i
		q = U
		goto a
	}
	x = bW
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	aD = x
	goto C
A:
	m.StepsLeft = b - 1
	b0 = Fn183(m, h, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = y
		n = u
		o = h
		p = i
		q = 2
		goto a
	}
	aC = b0
	goto B
D:
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	V = aE
	z = base.B2i32(aE != 2)
	goto E
F:
	if z != 0 {
		F = V
		aK = z
		goto K
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	A = b4
	B = d + 12
	goto G
H:
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	D = A
	W = 141
	X = 1
	Y = B
an:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	aF = 0
ap:
	if base.B2i32(cf == 0)|base.B2i32(aF == 0) != 0 {
		goto aq
	}
	aH = D
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		l = A
		n = B
		o = h
		p = i
		q = 3
		goto a
	}
	Z = aI
	goto I
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = cb
	W = cc
	X = cd
	Y = ce
	goto an
at:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	aI = 0
	goto f
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aF = cm
	goto ap
aq:
	aG = 1
	m.StepsLeft = b - 1
	cn = Fn4948(m, D, W, X, Y, aG)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aG {
		goto at
	}
	aH = cn
	goto ar
as:
	aI = aH
	goto f
J:
	aJ = Z & -3
	cB = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+552)))
	m.StepsLeft = b - 1
	Fn1501(m, cC, c)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aa = cD & 32
	if aa != 0 {
		ag = aJ
		aR = aa
		goto Q
	}
	if aJ == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = aa
	k = cE
	goto c
L:
	G = aK
	goto M
N:
	cH = m.G1
	if cH == 2 {
		goto au
	}
	I = F
	ab = 3457
	ac = 1
	ad = G
av:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aw
	}
	aL = 0
ax:
	if base.B2i32(cQ == 0)|base.B2i32(aL == 0) != 0 {
		goto ay
	}
	aN = I
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	da = m.G1
	if da == 1 {
		l = F
		n = G
		o = h
		p = i
		q = 4
		goto a
	}
	ae = aO
	goto O
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cM
	ab = cN
	ac = cO
	ad = cP
	goto av
aB:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aO = 0
	goto g
aw:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aL = cX
	goto ax
ay:
	aM = 1
	m.StepsLeft = b - 1
	cY = Fn4948(m, I, ab, ac, ad, aM)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == aM {
		goto aB
	}
	aN = cY
	goto az
aA:
	aO = aN
	goto g
P:
	aP = ae & -3
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+552)))
	m.StepsLeft = b - 1
	Fn1501(m, dd, c)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = 0
	af = base.B2i32(de&32 == aQ)
	if af == aQ {
		goto aC
	}
	if aP == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = af
	k = df
	goto c
aC:
	if aP == 0 {
		goto b
	}
	K = af
	k = c + 8
	goto c
R:
	aS = ag
	goto S
T:
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ah = k + 8
	ai = di
	goto U
V:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	aj = ai
	ak = 136
	al = 1
	am = ah
aE:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aF
	}
	aT = 0
aG:
	if base.B2i32(dt == 0)|base.B2i32(aT == 0) != 0 {
		goto aH
	}
aI:
	dD = m.G1
	if dD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		l = ah
		n = ai
		o = h
		p = i
		q = 5
		goto a
	}
	goto W
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = dp
	ak = dq
	al = dr
	am = ds
	goto aE
aJ:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = am
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto h
aF:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aT = dA
	goto aG
aH:
	aU = 1
	m.StepsLeft = b - 1
	dB = Fn4948(m, aj, ak, al, am, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == aU {
		goto aJ
	}
	goto aI
X:
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+552)))
	m.StepsLeft = b - 1
	Fn1501(m, dQ, c)
	a = m.M
	b = m.StepsLeft
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dR&32 != 0 {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = dS
aL:
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = 2
	goto b
aK:
	aV = c + 8
	goto aL
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn854(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a1, a2, a3, a4, a5, t, a6, a7, a8, a9, ba, bb, d, V, B int32
	var W, C, D, bc, bd, be, bf, bg, bh, bi, h, bj, ar, bk, bl, c int32
	var bm, E, bn, as, X, i, F, u, bo, bp, Y, y, bq, br, at, au int32
	var av, bs, Z, G, f, g, bt, bu, bv, z, H, bw, aa, bx, by, bz int32
	var bA, bB, ab, bC, bD, bE, ac, ad, I, bF, bG, bH, bI, bJ, bK, bL int32
	var ae, bM, bN, aw, bO, bP, J, bQ, ax, ay, bR, bS, K, bT, bU, az int32
	var bV, aA, bW, aB, aC, bX, bY, bZ, b0, b1, b2, af, b3, b4, b5, aD int32
	var aE, b6, L, b7, aF, b8, e, N, b9, ca, aG, ag, j, cb, O, cc int32
	var aH, cd, ce, aI, aJ, P, ah, cf, cg, ch, ci, cj, ck, cl, cm, ai int32
	var cn, co, cp, cq, cr, cs, ct, aK, cu, aL, aM, cv, aj, cw, aN, cx int32
	var cy, cz, cA, cB, cC, cD, aO, cE, cF, cG, cH, cI, cJ, cK, v, ak int32
	var cL, cM, cN, w, cO, cP, cQ, cR, aP, al, aQ, aR, aS, aT, cS, aU int32
	var Q, A, R, S, T, cT, aV, am, an, ao, ap, cU, cV, U, cW, cX int32
	var cY, aW, aX, aY, aZ, a0, cZ, c0, aq, c1, c2, c3, k, l, n, o int32
	var p, q, r, c4, c5, c6, c7, c8, c9, x, da, db, dc int32
	s = 0
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	d = l0
	V = s
	B = s
	W = s
	C = s
	D = s
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	h = s
h:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(h == ar) != 0 {
		goto i
	}
	c = W
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	E = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	X = E
	i = B
	F = C
	u = D
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	Y = X
	y = F
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	Z = Y
	G = i
	f = y
	g = u
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	z = Z
	H = G
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	L = H
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	aG = z
x:
	ag = aG
	j = L
y:
	cb = m.G1
	if cb != 0 {
		goto z
	}
	O = base.B2i32(ag != c)
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	P = d
	ah = O
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	v = P
	ak = ah
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	w = ak
I:
	cO = m.G1
	if cO|w == 0 {
		aW = v
		aX = w
		aY = j
		aZ = f
		a0 = g
		goto J
	}
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aP = w
L:
	al = v
	aQ = aP
	aR = j
	aS = f
	aT = g
M:
	cS = m.G1
	if cS != 0 {
		goto N
	}
	aU = al
O:
	Q = al
	A = aU
	R = aR
	S = aS
	T = aT
b:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	aV = Q
	am = A
	an = R
	ao = S
	ap = T
Q:
	cU = m.G1
	if cU == 0 {
		goto R
	}
	U = aV
S:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	aW = U
	aX = am
	aY = an
	aZ = ao
	a0 = ap
J:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	aq = aW
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	c3 = m.G1
	if c3 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = r
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = b
	return 0
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = a6
	V = bb
	B = a7
	W = a8
	C = a9
	D = ba
	goto f
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto h
i:
	m.StepsLeft = b - 1
	bk = Fn1043(m, d, 17109224)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		k = d
		l = V
		n = B
		o = W
		p = C
		q = D
		r = 0
		goto a
	}
	c = bk
	goto j
k:
	E = V
	goto l
m:
	if E != 0 {
		aV = d
		am = E
		an = B
		ao = C
		ap = D
		goto Q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	X = 0
	i = as
	F = c + 12484
	u = as & 16
	goto n
o:
	if u != 0 {
		Q = d
		A = X
		R = i
		S = F
		T = u
		goto b
	}
	bp = i | 16
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bp)
	Y = d
	y = i & 3
	goto p
q:
	switch y {
	case 0:
		goto ab
	default:
	case 3:
		Q = d
		A = Y
		R = i
		S = y
		T = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = at + 24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bs = *(*int32)(unsafe.Add(a, uint32(av+12)))
	Z = av
	G = at
	f = au
	g = bs
	goto r
ab:
	br = i | 19
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = uint8(br)
	al = d
	aQ = c + 12484
	aR = i
	aS = y
	aT = u
	goto M
s:
	if g != 0 {
		ag = Z
		j = G
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	z = bu
	H = bv
	goto t
u:
	aa = 0
	bx = m.G1
	if bx == 2 {
		goto ac
	}
	ac = H
	ad = aa
	I = 17109224
ad:
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	ae = aa
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	aw = aa
ah:
	bO = m.G1
	if bO == 0 {
		goto ai
	}
	J = ac
aj:
	bQ = m.G1
	ax = 0
	if base.B2i32(bQ == ax)|base.B2i32(ae == ax) != 0 {
		goto ak
	}
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	K = J
an:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(ae == 1) != 0 {
		goto ao
	}
	aA = K
ap:
	bW = m.G1
	if bW == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b6 = m.G1
	if b6 == aE {
		k = d
		l = z
		n = H
		o = c
		p = f
		q = g
		r = aE
		goto a
	}
	L = aD
	goto v
ac:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = bC
	ad = bD
	I = bE
	goto ad
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aB
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = I
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aD = 0
	goto c
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ae = bL
	goto af
ag:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I+32))))
	aw = base.B2i32(bN&2 == 0)
	goto ah
ai:
	if aw != 0 {
		K = ac
		goto an
	}
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	J = bP
	goto aj
ak:
	ay = 0
	m.StepsLeft = b - 1
	Fn1016(m, J, 16865465, ay)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aB = J
		aC = ay
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	bU = Fn1446(m, K, 0, ad, I, 20)
	a = m.M
	b = m.StepsLeft
	az = 1
	bV = m.G1
	if bV == az {
		aB = K
		aC = az
		goto d
	}
	aA = bU
	goto ap
aq:
	aD = aA
	goto c
w:
	aF = 24
	b8 = *(*int32)(unsafe.Add(a, uint32(z+aF)))
	e = *(*int32)(unsafe.Add(a, uint32(b8+aF)))
	*(*int32)(unsafe.Add(a, uint32(z+132))) = e
	*(*int32)(unsafe.Add(a, uint32(L+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e+12))) = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = N
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = e + 18652
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = e + 12508
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = N
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = ca
	goto x
z:
	O = ag
	goto A
B:
	if O != 0 {
		v = d
		ak = O
		goto G
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	cd = base.B2i32(aH&16 == 0)
	if aH&16 == 0 {
		Q = cd
		A = d
		R = j
		S = f
		T = g
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+72)))
	aI = *(*int32)(unsafe.Add(a, uint32(ce+24)))
	aJ = aI + 60
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 5
	P = aI
	ah = aJ
	goto C
D:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	ai = P
as:
	cn = m.G1
	if cn == 2 {
		goto at
	}
	aK = 0
au:
	cu = m.G1
	if cu == 0 {
		goto av
	}
	aj = ai
aw:
	cw = m.G1
	aN = 0
	if base.B2i32(cw == aN)|base.B2i32(aK == aN) != 0 {
		goto ax
	}
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
aA:
	cJ = m.G1
	if cJ == 1 {
		k = P
		l = ah
		n = j
		o = c
		p = f
		q = g
		r = 2
		goto a
	}
	goto E
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ai = cm
	goto as
aB:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aO
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aj
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aO
	goto aA
at:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aK = ct
	goto au
av:
	aL = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(aL+16))) = aM
	cv = *(*int32)(unsafe.Add(a, uint32(aL+aM)))
	aj = cv
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5859(m, aj)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	cM = Fn1043(m, v, 17109224)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		k = v
		l = ak
		n = j
		o = c
		p = f
		q = g
		r = 3
		goto a
	}
	w = cM
	goto I
K:
	m.StepsLeft = b - 1
	cQ = Fn844(m, w, 2)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		k = v
		l = w
		n = j
		o = c
		p = f
		q = g
		r = 4
		goto a
	}
	aP = cQ
	goto L
N:
	aU = aQ
	goto O
P:
	m.StepsLeft = b
	return A
R:
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	U = cV
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = U
		l = am
		n = an
		o = c
		p = ao
		q = ap
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = c0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = aq
		l = aX
		n = aY
		o = c
		p = aZ
		q = a0
		r = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bF, bG, bH, bI, bJ, u, bK, bL, bM, bN, bO, bP, bQ, c, d int32
	var Q, v, w, C, ar, bR, bS, bT, bU, bV, bW, bX, g, bY, aO, bZ int32
	var b0, e, b1, G, b2, b3, R, b4, aP, b5, b6, b7, b8, b9, aQ, ca int32
	var cb, S, aR, cc, cd, ce, cf, cg, ch, ci, aS, cj, ck, as, cl, aT int32
	var cm, cn, aU, co, cp, cq, cr, cs, ct, cu, aV, cv, cw, cx, aW, aX int32
	var cy, f, cz, cA, T, cB, at, cC, cD, cE, cF, cG, U, cH, cI, cJ int32
	var cK, x, h, t, aY, cL, cM, cN, cO, cP, cQ, cR, H, cS, aZ, a0 int32
	var I, cT, au, J, cU, a1, a2, cV, cW, K, cX, cY, L, N, cZ, a3 int32
	var c0, a4, c1, V, c2, W, c3, a5, c4, c5, av, c6, a6, a7, aw, a8 int32
	var c7, a9, ba, bb, bc, c8, c9, ax, da, db, dc, X, Y, Z, aa, ab int32
	var dd, de, df, dg, dh, di, ac, dj, dk, dl, ay, dm, i, dn, bd, do int32
	var be, dp, az, aA, ad, dq, aB, dr, ds, dt, du, dv, aC, dw, dx, dy int32
	var ae, aD, bf, dz, dA, dB, dC, dD, dE, dF, bg, dG, dH, aE, dI, bh int32
	var aF, dJ, dK, bi, dL, dM, dN, dO, dP, dQ, dR, aG, dS, dT, dU, bj int32
	var dV, j, dW, dX, dY, O, dZ, y, d0, d1, d2, d3, d4, d5, P, d6 int32
	var d7, bk, bl, d8, d9, ea, bm, bn, eb, ec, ed, ee, ef, af, ag, eg int32
	var ah, eh, ei, ej, ek, el, D, em, en, eo, ep, eq, er, ai, z, aH int32
	var bo, bp, bq, es, et, eu, ev, ew, ex, ey, br, ez, eA, aj, bs, eB int32
	var eC, bt, bu, eD, eE, aI, ak, aJ, A, aK, eF, bv, bw, eG, eH, bx int32
	var eI, eJ, eK, eL, eM, eN, eO, E, eP, eQ, eR, by, eS, aL, eT, aM int32
	var al, am, an, ao, ap, eU, eV, aq, eW, eX, eY, bz, bA, bB, bC, bD int32
	var bE, eZ, e0, aN, e1, e2, e3, k, l, n, o, p, q, r, s, e4 int32
	var e5, e6, e7, e8, e9, B, fa, fb, fc int32
	F = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	c = l0
	d = l1
	Q = l2
	v = F
	w = F
	C = F
	ar = F
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	g = F
m:
	bY = m.G1
	aO = 0
	if base.B2i32(bY == aO)|base.B2i32(g == aO) != 0 {
		goto n
	}
	e = ar
o:
	b1 = m.G1
	if b1 != 0 {
		goto p
	}
	G = base.B2i32(e == 0)
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	R = G
s:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	f = C
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	T = R
w:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	i = T
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	aA = v
	ad = w
A:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	j = aA
C:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	O = ad
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	y = O
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
I:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
c:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	P = i
L:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto M
	}
	bk = base.B2i32(c <= 0)
N:
	if bk != 0 {
		goto O
	}
	bl = 1
P:
	if bl != 0 {
		goto Q
	}
	bn = c
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	af = bn
	ag = d
T:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 8) != 0 {
		goto U
	}
	aL = af
V:
	eT = m.G1
	if eT == 0 {
		goto W
	}
	aM = aL
	al = ag
	am = P
	an = j
	ao = y
	ap = f
e:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	aq = aM
Y:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 9) != 0 {
		goto Z
	}
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	bz = aq
	bA = al
	bB = am
	bC = an
	bD = ao
	bE = ap
ac:
	eZ = m.G1
	if eZ == 0 {
		goto ad
	}
	aN = bz
ae:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 10) != 0 {
		goto af
	}
ag:
	e3 = m.G1
	if e3 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bK
	d = bQ
	Q = bL
	v = bM
	w = bN
	C = bP
	ar = bO
	goto k
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = s
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 28
	m.StepsLeft = b
	return 0
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	g = bX
	goto m
n:
	m.StepsLeft = b - 1
	bZ = Fn1043(m, Q, 17109368)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = c
		l = d
		n = Q
		o = v
		p = w
		q = C
		r = ar
		s = 0
		goto a
	}
	e = bZ
	goto o
p:
	G = Q
	goto q
r:
	if G != 0 {
		aM = c
		al = d
		am = G
		an = v
		ao = w
		ap = C
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 == 10 {
		aM = c
		al = d
		am = G
		an = v
		ao = w
		ap = C
		goto e
	}
	R = c + 1
	goto s
t:
	aP = 0
	b5 = m.G1
	if b5 == 2 {
		goto ai
	}
	S = R
	aR = aP
aj:
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	aS = aP
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	as = aR
an:
	cl = m.G1
	aT = 0
	if base.B2i32(cl == aT)|base.B2i32(aS == aT) != 0 {
		goto ao
	}
	aU = S
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = 1
	cy = m.G1
	if cy == aX {
		k = c
		l = d
		n = R
		o = v
		p = w
		q = C
		r = e
		s = aX
		goto a
	}
	f = aW
	goto u
ai:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	S = ca
	aR = cb
	goto aj
ar:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = as
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	aW = 0
	goto f
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aS = ci
	goto al
am:
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	as = ck
	goto an
ao:
	m.StepsLeft = b - 1
	cm = Fn169(m, as, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ar
	}
	aU = cm
	goto ap
aq:
	aW = aU
	goto f
v:
	cA = *(*int32)(unsafe.Add(a, _consts[17]))
	T = cA
	goto w
x:
	at = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	x = T
	h = 4
	t = 17109672
	aY = at
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	H = at
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	a0 = at
	I = aY
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	J = I
az:
	cU = m.G1
	a1 = 0
	if base.B2i32(cU == a1)|base.B2i32(H == a1) != 0 {
		goto aA
	}
	K = t
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	L = K
	N = J
g:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(H == 1) != 0 {
		goto aD
	}
	V = L
aE:
	c2 = m.G1
	if c2 != 0 {
		goto aF
	}
	W = V + 16
aG:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(H == 2) != 0 {
		goto aH
	}
	av = h
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
aK:
	a6 = W
	a7 = av
	aw = V
	a8 = N
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
	a9 = a6
	ba = a7
	bb = aw
	bc = a8
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	ax = a9
aP:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(H == 3) != 0 {
		goto aQ
	}
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		k = c
		l = d
		n = T
		o = v
		p = w
		q = f
		r = e
		s = 2
		goto a
	}
	i = ay
	goto y
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	cI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = cH
	h = cI
	t = cJ
	aY = cK
	goto at
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = ab
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	ay = 0
	goto d
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	H = cR
	goto av
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(t+32)))
	a0 = base.B2i32(aZ&2 == 0)
	I = aZ
	goto ax
ay:
	if a0 != 0 {
		L = t
		N = I
		goto g
	}
	if I&1 == 0 {
		a9 = x
		ba = h
		bb = t
		bc = I
		goto aN
	}
	au = h + 16
	if 320 < uint32(au) {
		L = t
		N = au
		goto g
	}
	J = au
	goto az
aA:
	a2 = 0
	m.StepsLeft = b - 1
	cV = Fn1446(m, x, 2, a2, t, J)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		X = x
		Y = h
		Z = t
		aa = J
		ab = a2
		goto b
	}
	K = cV
	goto aB
aC:
	cY = base.B2i32(h == 0)
	if h == 0 {
		a6 = cY
		a7 = h
		aw = K
		a8 = J
		goto aL
	}
	base.MemoryFill(m, K+16, int32(0), h)
	ay = K
	goto d
aD:
	a3 = 0
	m.StepsLeft = b - 1
	c0 = Fn1446(m, x, a3, a3, L, 20)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	c1 = m.G1
	if c1 == a4 {
		X = x
		Y = h
		Z = L
		aa = N
		ab = a4
		goto b
	}
	V = c0
	goto aE
aF:
	W = x
	goto aG
aH:
	a5 = 1
	m.StepsLeft = b - 1
	c4 = Fn1441(m, a5, h)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a5 {
		X = W
		Y = h
		Z = V
		aa = N
		ab = 2
		goto b
	}
	av = c4
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(W))) = av
	goto aK
aM:
	ay = aw
	goto d
aO:
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = c9
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		X = ax
		Y = ba
		Z = bb
		aa = bc
		ab = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = i + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	be = do & 2
	if be == 0 {
		goto aT
	}
	az = bd
aU:
	*(*int32)(unsafe.Add(a, uint32(az))) = 10
	aA = az
	ad = be
	goto A
aT:
	dp = *(*int32)(unsafe.Add(a, uint32(bd)))
	az = dp
	goto aU
B:
	aB = 0
	dr = m.G1
	if dr == 2 {
		goto aV
	}
	ae = 592
	aD = aB
	bf = aB
aW:
	dz = m.G1
	if dz == 2 {
		goto aX
	}
	bg = aB
aY:
	dG = m.G1
	if dG == 0 {
		goto aZ
	}
	aE = bf
a0:
	dI = m.G1
	bh = 0
	if base.B2i32(dI == bh)|base.B2i32(bg == bh) != 0 {
		goto a1
	}
	bi = ae
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dV = m.G1
	if dV == 1 {
		k = c
		l = d
		n = i
		o = aA
		p = ad
		q = f
		r = e
		s = 3
		goto a
	}
	j = bj
	goto C
aV:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aC)))
	dx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ae = dw
	aD = dx
	bf = dy
	goto aW
a4:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aF
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bj = 0
	goto h
aX:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bg = dF
	goto aY
aZ:
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	aE = dH
	goto a0
a1:
	aF = 0
	m.StepsLeft = b - 1
	dJ = Fn5062(m, aE, 3089, aF, aF, ae, aD)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto a4
	}
	bi = dJ
	goto a2
a3:
	bj = bi
	goto h
D:
	m.StepsLeft = b - 1
	dX = Fn1043(m, i, 17109672)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		k = c
		l = d
		n = i
		o = j
		p = ad
		q = f
		r = e
		s = 4
		goto a
	}
	O = dX
	goto E
F:
	if O == 0 {
		bz = c
		bA = d
		bB = i
		bC = j
		bD = O
		bE = f
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	y = base.B2i32(j == 0)
	goto G
H:
	if y != 0 {
		goto c
	}
	if j&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1499(m, i, j)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = c
		l = d
		n = i
		o = j
		p = y
		q = f
		r = e
		s = 5
		goto a
	}
	goto c
K:
	m.StepsLeft = b - 1
	d4 = Fn183(m, f, i)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = c
		l = d
		n = i
		o = j
		p = y
		q = f
		r = e
		s = 6
		goto a
	}
	P = d4
	goto L
M:
	bk = P
	goto N
O:
	bl = d6
	goto P
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 7) != 0 {
		goto a5
	}
	bm = c
a6:
	bn = bm
	goto R
a5:
	m.StepsLeft = b - 1
	d9 = Fn185(m, f, d, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = d
		n = P
		o = j
		p = y
		q = f
		r = e
		s = 7
		goto a
	}
	bm = d9
	goto a6
S:
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+8)))
	m.StepsLeft = b - 1
	ef = Fn4895(m, ee)
	a = m.M
	b = m.StepsLeft
	af = ec
	ag = base.B2i32(ef != 0)
	goto T
U:
	ah = 0
	eh = m.G1
	if eh == 2 {
		goto a7
	}
	ai = af
	z = f
	aH = ag
	bo = ah
	bp = ah
	bq = ah
a8:
	es = m.G1
	if es == 2 {
		goto a9
	}
	br = ah
ba:
	ez = m.G1
	if ez == 0 {
		goto bb
	}
	aI = ai
	ak = z
	aJ = bo
	A = bp
	aK = bq
bc:
	eF = m.G1
	bv = 0
	if base.B2i32(eF == bv)|base.B2i32(br == bv) != 0 {
		goto bd
	}
	bx = ak
be:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		k = af
		l = ag
		n = P
		o = j
		p = y
		q = f
		r = e
		s = 8
		goto a
	}
	aL = by
	goto V
a7:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 24
	el = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	en = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	er = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ai = em
	z = en
	aH = eo
	bo = er
	bp = ep
	bq = eq
	goto a8
bg:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bw
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aJ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	by = 0
	goto i
a9:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	br = ey
	goto ba
bb:
	eA = m.G0
	aj = eA - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if bs&8192 != 0 {
		goto bh
	}
	eB = *(*int32)(unsafe.Add(a, uint32(z+16)))
	eC = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bt = eB
	bu = eC
bi:
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	aI = eE
	ak = bu
	aJ = bt
	A = aj
	aK = eD
	goto bc
bh:
	bt = z + 8
	bu = int32(uint32(bs)>>15) & 127
	goto bi
bd:
	bw = 0
	m.StepsLeft = b - 1
	eG = Fn5116(m, aK, aI, ak, aJ, aH, bw)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bg
	}
	bx = eG
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 12
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 8
	m.G0 = A + 16
	by = bx
	goto i
W:
	m.StepsLeft = b
	return aL
X:
	eV = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = eV
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16807101, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = aq
		l = al
		n = am
		o = an
		p = ao
		q = ap
		r = e
		s = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	e0 = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = e0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1016(m, aN, 16811292, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = aN
		l = bA
		n = bB
		o = bC
		p = bD
		q = bE
		r = e
		s = 10
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bX, bY, bZ, b0, b1, s, b2, b3, b4, b5, b6, c, q, aU, al int32
	var am, b7, b8, b9, ca, cb, cc, cd, d, ce, G, cf, aV, cg, ch, ci int32
	var cj, H, aW, I, t, ck, aX, cl, aY, cm, cn, an, co, J, aZ, a0 int32
	var a1, K, L, N, cp, a2, cq, cr, cs, ct, cu, ao, cv, cw, cx, O int32
	var ap, a3, cy, cz, cA, cB, cC, cD, cE, a4, cF, cG, aq, cH, a5, cI int32
	var cJ, a6, cK, cL, cM, cN, cO, cP, cQ, ar, cR, cS, cT, a7, a8, cU int32
	var as, cV, a9, ba, at, cW, bb, bc, bd, be, au, av, aw, cX, P, cY int32
	var cZ, c0, c1, c2, ax, c3, c4, c5, bf, bg, bh, c6, c7, c8, c9, da int32
	var db, dc, Q, dd, de, df, dg, u, v, R, dh, bi, di, bj, dj, dk int32
	var ay, dl, S, dm, dn, bk, do, r, dp, bl, az, dq, dr, ds, bm, dt int32
	var aA, aB, aC, du, dv, dw, dx, dy, dz, aD, dA, dB, dC, aE, dD, bn int32
	var bo, k, bp, dE, dF, dG, dH, T, U, dI, bq, dJ, br, dK, dL, dM int32
	var dN, dO, dP, dQ, bs, dR, dS, dT, dU, dV, dW, dX, bt, dY, dZ, V int32
	var d0, bu, bv, d1, d2, bw, d3, d4, d5, d6, d7, d8, bx, d9, ea, eb int32
	var ec, ed, by, ee, bz, l, ef, aF, eg, bA, eh, W, ei, aG, ej, ek int32
	var el, em, en, X, eo, ep, eq, er, o, e, n, bB, es, et, eu, ev int32
	var ew, ex, ey, w, ez, bC, bD, x, eA, aH, y, eB, bE, bF, eC, eD int32
	var z, eE, eF, A, B, eG, bG, eH, bH, eI, Y, eJ, Z, eK, bI, eL int32
	var eM, aI, eN, bJ, bK, aJ, bL, eO, bM, bN, bO, bP, eP, eQ, aK, eR int32
	var eS, eT, aa, ab, ac, ad, ae, eU, eV, eW, eX, eY, eZ, af, e0, e1 int32
	var e2, aL, e3, p, e4, aM, e5, e6, bQ, ag, e7, e8, e9, C, fa, fb int32
	var bR, bS, fc, fd, fe, bT, ff, bU, aN, fg, ah, aO, aP, aQ, fh, fi int32
	var fj, aR, ai, D, aj, fk, fl, fm, ak, fn, fo, fp, aS, fq, fr, fs int32
	var ft, fu, fv, fw, fx, aT, fy, fz, fA, fB, fC, fD, fE, fF, bV, fG int32
	var fH, fI, fJ, fK, fL, fM, bW, fN, fO, fP, fQ, fR, fS, fT, f, g int32
	var h, i, j, fU, fV, fW, fX, fY, fZ, E, f0, f1, f2 int32
	F = 0
	bX = m.G1
	if bX == 2 {
		goto i
	}
	c = l0
	q = l1
	aU = l2
	al = F
	am = F
j:
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	d = F
l:
	ce = m.G1
	if ce != 0 {
		goto m
	}
	G = base.B2i32(c <= 0)
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	H = G
	aW = F
	I = al
	t = am
p:
	ck = m.G1
	aX = 0
	if aW&base.B2i32(ck == aX) == aX {
		goto q
	}
	K = H
	L = I
	N = t
r:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	as = K
t:
	cV = m.G1
	if cV == 0 {
		bo = as
		k = L
		bp = N
		goto u
	}
	a9 = as
	ba = L
	at = N
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	bd = a9
	be = ba
x:
	au = bd
	av = be
	aw = at
y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	bn = au
A:
	bo = bn
	k = av
	bp = aw
u:
	dE = m.G1
	if dE == 0 {
		goto B
	}
	T = bo
	U = bp
C:
	dI = m.G1
	if U != 0 {
		goto D
	}
	bq = 1
E:
	if bq != 0 {
		goto F
	}
	l = T
G:
	ef = m.G1
	if ef == 0 {
		goto H
	}
	W = U
I:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	p = k
K:
	e4 = m.G1
	if e4 == 0 {
		goto L
	}
	ag = W
M:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	C = c
O:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto P
	}
	bR = base.B2i32(l == 2)
Q:
	if bR != 0 {
		goto R
	}
	bS = 1
S:
	if bS != 0 {
		goto T
	}
	aN = C
U:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	ah = aN
	aO = l
	aP = p
	aQ = ag
W:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	fj = m.G1
	if fj == 0 {
		goto Z
	}
	aR = ah
	ai = aO
	D = aP
	aj = aQ
aa:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
	ak = aR
ac:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 9) != 0 {
		goto ad
	}
	aS = ak
ae:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 10) != 0 {
		goto af
	}
ag:
	fT = m.G1
	if fT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = b2
	q = b3
	aU = b4
	al = b6
	am = b5
	goto j
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = j
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 20
	m.StepsLeft = b
	return 0
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	d = cd
	goto l
m:
	G = aU
	goto n
o:
	if G != 0 {
		a9 = G
		ba = al
		at = am
		goto v
	}
	aV = 2
	cg = *(*int32)(unsafe.Add(a, uint32(c<<(uint(aV)%32)+q-4)))
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	cj = Fn4895(m, ci)
	a = m.M
	b = m.StepsLeft
	H = c
	aW = base.B2i32(cj == 0)
	I = aV
	t = cg
	goto p
q:
	cl = m.G1
	aY = 0
	if base.B2i32(cl == aY)|base.B2i32(d == aY) != 0 {
		goto ai
	}
	an = I
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	a0 = H
	a1 = t
al:
	K = a0
	L = an
	N = a1
	goto r
ai:
	m.StepsLeft = b - 1
	cm = Fn1634(m, t)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = c
		g = H
		h = I
		i = t
		j = 0
		goto a
	}
	an = cm
	goto aj
ak:
	J = c - 1
	aZ = base.B2i32(J == 0)
	if J == 0 {
		au = J
		av = an
		aw = aZ
		goto y
	}
	a0 = J
	a1 = aZ
	goto al
s:
	a2 = 0
	cq = m.G1
	if cq == 2 {
		goto am
	}
	O = K
	ap = q
	a3 = a2
an:
	cy = m.G1
	if cy == 2 {
		goto ao
	}
	a4 = a2
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	aq = a3
ar:
	cH = m.G1
	a5 = 0
	if base.B2i32(cH == a5)|base.B2i32(a4 == a5) != 0 {
		goto as
	}
	a6 = O
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = 1
	cU = m.G1
	if cU == a8 {
		f = c
		g = K
		h = L
		i = N
		j = a8
		goto a
	}
	as = a7
	goto t
am:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ao)))
	cw = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	O = cv
	ap = cw
	a3 = cx
	goto an
av:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	a7 = 0
	goto f
ao:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a4 = cE
	goto ap
aq:
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = cG
	goto ar
as:
	m.StepsLeft = b - 1
	cI = Fn172(m, aq, O, ap)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto av
	}
	a6 = cI
	goto at
au:
	a7 = a6
	goto f
w:
	bb = 2
	bc = base.B2i32(c < 0)
	if c < 0 {
		ah = c
		aO = bc
		aP = bb
		aQ = at
		goto W
	}
	bd = bc
	be = bb
	goto x
z:
	P = 0
	cY = m.G1
	if cY == 2 {
		goto aw
	}
	bf = P
	bg = P
	bh = P
ax:
	c6 = m.G1
	if c6 == 2 {
		goto ay
	}
	Q = P
az:
	dd = m.G1
	if dd == 0 {
		goto aA
	}
	u = bf
	v = bg
	R = bh
aB:
	dh = m.G1
	if v != 0 {
		goto aC
	}
	bi = 1
aD:
	if bi != 0 {
		goto aE
	}
	S = u
aF:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(Q == 1) != 0 {
		goto aG
	}
	r = S
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	az = v
aJ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(Q == 2) != 0 {
		goto aK
	}
	bm = az
aL:
	dt = m.G1
	if dt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dD = m.G1
	if dD == 1 {
		f = c
		g = au
		h = av
		i = aw
		j = 2
		goto a
	}
	bn = aE
	goto A
aw:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bf = c3
	bg = c5
	bh = c4
	goto ax
d:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aC
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = R
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	aE = 0
	goto c
ay:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	Q = dc
	goto az
aA:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	df = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	u = de
	v = base.B2i32(df == 0)
	R = dg
	goto aB
aC:
	bi = dh
	goto aD
aE:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(Q == bj) != 0 {
		goto aN
	}
	ay = u
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	S = ay
	goto aF
aN:
	m.StepsLeft = b - 1
	dj = Fn1440(m, R, u, 8199, 8)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aA = u
		aB = v
		aC = 0
		goto d
	}
	ay = dj
	goto aO
aP:
	aE = ay
	goto c
aG:
	m.StepsLeft = b - 1
	dn = Fn1440(m, R, S, 7, 20)
	a = m.M
	b = m.StepsLeft
	bk = 1
	do = m.G1
	if do == bk {
		aA = S
		aB = v
		aC = bk
		goto d
	}
	r = dn
	goto aH
aI:
	bl = r + 12
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	az = bl
	goto aJ
aK:
	m.StepsLeft = b - 1
	dr = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		aA = r
		aB = az
		aC = 2
		goto d
	}
	bm = dr
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+16))) = bm
	aE = r
	goto c
B:
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.StepsLeft = b - 1
	dH = Fn4896(m, dG)
	a = m.M
	b = m.StepsLeft
	T = 2
	U = base.B2i32(base.B2i32(dH != 0) == 0)
	goto C
D:
	bq = dI
	goto E
F:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 3) != 0 {
		goto aQ
	}
	bz = T
aR:
	l = bz
	goto G
aQ:
	br = 0
	dK = m.G1
	if dK == 2 {
		goto aS
	}
	bs = br
aT:
	dR = m.G1
	if dR == 2 {
		goto aU
	}
	bt = br
aV:
	dY = m.G1
	if dY == 0 {
		goto aW
	}
	V = bs
aX:
	d0 = m.G1
	bu = 0
	if base.B2i32(d0 == bu)|base.B2i32(bt == bu) != 0 {
		goto aY
	}
	bw = V
aZ:
	d3 = m.G1
	if d3 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ee = m.G1
	if ee == 1 {
		f = c
		g = T
		h = k
		i = U
		j = 3
		goto a
	}
	bz = by
	goto aR
aS:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bs = dQ
	goto aT
a1:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bv
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bx
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = V
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bx
	by = 0
	goto g
aU:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bt = dX
	goto aV
aW:
	dZ = *(*int32)(unsafe.Add(a, _consts[19]))
	V = dZ
	goto aX
aY:
	bv = 0
	m.StepsLeft = b - 1
	d1 = Fn2943(m, V, bv)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto a1
	}
	bw = d1
	goto aZ
a0:
	by = bw
	goto g
H:
	if k != 2 {
		goto a2
	}
a3:
	eh = *(*int32)(unsafe.Add(a, _consts[20]))
	W = eh
	goto I
a2:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if aF&32768 == 0 {
		goto a4
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bA = eg
a5:
	if bA != 0 {
		aR = c
		ai = l
		D = k
		aj = aF
		goto aa
	}
	goto a3
a4:
	bA = int32(uint32(aF)>>16) & 15
	goto a5
J:
	aG = 0
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	o = W
	e = 4
	n = 17109780
	bB = aG
a7:
	es = m.G1
	if es == 2 {
		goto a8
	}
	w = aG
a9:
	ez = m.G1
	if ez == 0 {
		goto ba
	}
	bD = aG
	x = bB
bb:
	eA = m.G1
	if eA == 0 {
		goto bc
	}
	y = x
bd:
	eB = m.G1
	bE = 0
	if base.B2i32(eB == bE)|base.B2i32(w == bE) != 0 {
		goto be
	}
	z = n
bf:
	eE = m.G1
	if eE == 0 {
		goto bg
	}
	A = z
	B = y
h:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(w == 1) != 0 {
		goto bh
	}
	Y = A
bi:
	eJ = m.G1
	if eJ != 0 {
		goto bj
	}
	Z = Y + 16
bk:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(w == 2) != 0 {
		goto bl
	}
	aI = e
bm:
	eN = m.G1
	if eN == 0 {
		goto bn
	}
bo:
	bJ = Z
	bK = aI
	aJ = Y
	bL = B
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	bM = bJ
	bN = bK
	bO = aJ
	bP = bL
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	aK = bM
bt:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(w == 3) != 0 {
		goto bu
	}
bv:
	eT = m.G1
	if eT == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e3 = m.G1
	if e3 == 1 {
		f = c
		g = l
		h = k
		i = W
		j = 4
		goto a
	}
	p = aL
	goto K
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	er = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = eo
	e = ep
	n = eq
	bB = er
	goto a7
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ae
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aa
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	aL = 0
	goto e
a8:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	w = ey
	goto a9
ba:
	bC = *(*int32)(unsafe.Add(a, uint32(n+32)))
	bD = base.B2i32(bC&2 == 0)
	x = bC
	goto bb
bc:
	if bD != 0 {
		A = n
		B = x
		goto h
	}
	if x&1 == 0 {
		bM = o
		bN = e
		bO = n
		bP = x
		goto br
	}
	aH = e + 16
	if 320 < uint32(aH) {
		A = n
		B = aH
		goto h
	}
	y = aH
	goto bd
be:
	bF = 0
	m.StepsLeft = b - 1
	eC = Fn1446(m, o, 2, bF, n, y)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aa = o
		ab = e
		ac = n
		ad = y
		ae = bF
		goto b
	}
	z = eC
	goto bf
bg:
	eF = base.B2i32(e == 0)
	if e == 0 {
		bJ = eF
		bK = e
		aJ = z
		bL = y
		goto bp
	}
	base.MemoryFill(m, z+16, int32(0), e)
	aL = z
	goto e
bh:
	bG = 0
	m.StepsLeft = b - 1
	eH = Fn1446(m, o, bG, bG, A, 20)
	a = m.M
	b = m.StepsLeft
	bH = 1
	eI = m.G1
	if eI == bH {
		aa = o
		ab = e
		ac = A
		ad = B
		ae = bH
		goto b
	}
	Y = eH
	goto bi
bj:
	Z = o
	goto bk
bl:
	bI = 1
	m.StepsLeft = b - 1
	eL = Fn1441(m, bI, e)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bI {
		aa = Z
		ab = e
		ac = Y
		ad = B
		ae = 2
		goto b
	}
	aI = eL
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	goto bo
bq:
	aL = aJ
	goto e
bs:
	eQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = eQ
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1016(m, aK, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aa = aK
		ab = bN
		ac = bO
		ad = bP
		ae = 3
		goto b
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aM = p + 16
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	if e5&2 != 0 {
		goto bx
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	bQ = e6
by:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 10
	ag = aM
	goto M
bx:
	bQ = aM
	goto by
N:
	m.StepsLeft = b - 1
	e8 = Fn935(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = c
		g = l
		h = p
		i = ag
		j = 5
		goto a
	}
	C = e8
	goto O
P:
	bR = q
	goto Q
R:
	bS = fa
	goto S
T:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 6) != 0 {
		goto bz
	}
	bT = C
bA:
	ff = m.G1
	if ff != 0 {
		goto bB
	}
	bU = 2
bC:
	aN = bU
	goto U
bz:
	m.StepsLeft = b - 1
	fd = Fn970(m, C, l)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = C
		g = l
		h = p
		i = ag
		j = 6
		goto a
	}
	bT = fd
	goto bA
bB:
	bU = bT
	goto bC
V:
	m.StepsLeft = b
	return aN
X:
	m.StepsLeft = b - 1
	Fn4903(m, ah, 0, -1)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		f = ah
		g = aO
		h = aP
		i = aQ
		j = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	fl = Fn1672(m, D)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		f = aR
		g = ai
		h = D
		i = aj
		j = 8
		goto a
	}
	ak = fl
	goto ac
ad:
	m.StepsLeft = b - 1
	fo = Fn512(m, 16815667, ak)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		f = ak
		g = ai
		h = D
		i = aj
		j = 9
		goto a
	}
	aS = fo
	goto ae
af:
	fr = m.G1
	if fr == 2 {
		goto bD
	}
	aT = aS
bE:
	fy = m.G1
	fz = m.G1
	if fz == 2 {
		goto bF
	}
	bV = 0
bG:
	if base.B2i32(fy == 0)|base.B2i32(bV == 0) != 0 {
		goto bH
	}
bI:
	fH = m.G1
	if fH == 0 {
		goto bJ
	}
bK:
	fS = m.G1
	if fS == 1 {
		f = aS
		g = ai
		h = D
		i = aj
		j = 10
		goto a
	}
	goto ag
bD:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aT = fx
	goto bE
bL:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + bW
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aT
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + bW
	goto bK
bF:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bV = fF
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1149(m, aT, 6, 10)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bt, bu, bv, bw, bx, s, by, bz, bA, bB, bC, bD, bE, bF, d int32
	var c, aI, X, Y, aJ, Z, aa, bG, bH, bI, bJ, bK, bL, bM, f, bN int32
	var aK, aL, ab, y, bO, aM, z, bP, bQ, bR, bS, bT, bU, bV, aN, bW int32
	var bX, bY, bZ, b0, b1, b2, aO, b3, ac, b4, b5, aP, aQ, aR, K, aS int32
	var aT, b6, ad, aU, b7, aV, ae, af, b8, aW, aX, b9, ca, L, cb, cc int32
	var cd, ce, cf, cg, aY, ch, ci, cj, ck, cl, aZ, cm, ag, cn, N, co int32
	var cp, cq, cr, cs, ct, A, i, e, g, h, cu, cv, ah, ai, cw, aj int32
	var ak, cx, cy, al, cz, a0, O, P, cA, am, cB, a1, B, a2, cC, cD int32
	var Q, an, cE, a3, cF, ao, cG, a4, cH, C, t, cI, a5, a6, a7, ap int32
	var cJ, aq, cK, cL, cM, cN, cO, ar, cP, cQ, cR, R, a8, a9, cS, cT int32
	var cU, cV, cW, cX, cY, ba, cZ, c0, as, at, au, c1, bb, c2, c3, bc int32
	var c4, c5, c6, c7, c8, c9, da, av, db, dc, dd, bd, be, de, aw, df int32
	var ax, ay, dg, S, dh, di, dj, dk, dl, D, dm, dn, do, dp, dq, T int32
	var E, bf, bg, bh, dr, ds, dt, du, dv, dw, dx, az, dy, dz, bi, dA int32
	var dB, u, aA, dC, dD, dE, U, aB, dF, bj, bk, dG, dH, aC, dI, dJ int32
	var dK, aD, aE, aF, dL, aG, dM, dN, dO, bl, bm, bn, bo, dP, dQ, dR int32
	var dS, dT, dU, F, dV, dW, dX, dY, dZ, bp, j, d0, d1, d2, v, d3 int32
	var d4, d5, d6, d7, bq, d8, d9, ea, eb, ec, ed, ee, ef, br, bs, eg int32
	var eh, ei, ej, ek, el, em, en, G, H, eo, ep, eq, I, J, er, es int32
	var et, V, W, eu, ev, aH, ew, ex, ey, k, l, n, o, p, q, r int32
	var ez, eA, eB, eC, eD, eE, w, eF, eG, eH int32
	_ = dM
	x = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	d = l0
	c = l1
	aI = x
	X = x
	Y = x
	aJ = x
	Z = x
	aa = x
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	f = x
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	ab = aI
	y = aJ
s:
	bO = m.G1
	aM = 0
	if base.B2i32(bO == aM)|base.B2i32(f == aM) != 0 {
		goto t
	}
	ag = Y
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	A = ab
	i = X
	e = ag
	g = Z
	h = aa
w:
	cu = m.G1
	if cu == 0 {
		goto x
	}
	C = A
	t = i
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	ap = C
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aw = ap
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	ay = aw
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dZ = m.G1
	if dZ != 0 {
		goto H
	}
	bp = 0
I:
	j = bp
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	v = t
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
N:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	G = j
	H = v
c:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	eq = m.G1
	if eq == 0 {
		goto V
	}
	I = G
	J = H
d:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	V = I
	W = J
e:
	eu = m.G1
	if eu == 0 {
		goto Z
	}
	aH = d
aa:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	ey = m.G1
	if ey == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = by
	c = bF
	aI = bz
	X = bA
	Y = bC
	aJ = bB
	Z = bD
	aa = bE
	goto o
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = r
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 32
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	f = bM
	goto q
r:
	aK = m.G0
	aL = aK - 16
	m.G0 = aL
	ab = aK
	y = aL
	goto s
t:
	z = 0
	bP = m.G1
	if bP == 2 {
		goto ae
	}
	aN = z
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	aO = z
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	aR = z
	K = aN
	aS = z
	aT = z
aj:
	b6 = m.G1
	if b6 == 0 {
		goto ak
	}
	af = K
al:
	b8 = m.G1
	aW = 0
	if base.B2i32(b8 == aW)|base.B2i32(aO == aW) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	L = af
f:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cm = m.G1
	if cm == 1 {
		k = d
		l = ab
		n = X
		o = Y
		p = Z
		q = aa
		r = 0
		goto a
	}
	ag = aZ
	goto u
ae:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aN = bV
	goto af
aq:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aY
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = af
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aY
	aZ = 0
	goto g
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aO = b2
	goto ah
ai:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	aP = b4 + b5<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	aR = aQ
	K = 0
	aS = aP
	aT = base.B2i32(uint32(aP) <= uint32(aQ))
	goto aj
ak:
	if aT != 0 {
		L = K
		goto f
	}
	ad = aR
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if b7&128 == 0 {
		goto as
	}
	aV = ad + 28
	if uint32(aV) < uint32(aS) {
		ad = aV
		goto ar
	}
	L = K
	goto f
as:
	m.StepsLeft = b - 1
	ae = Fn4908(m, aU)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		L = ae
		goto f
	}
	af = ae
	goto al
am:
	aX = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, aX)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aZ = L
	goto g
v:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(N+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+48)))
	A = base.B2i32(ct == 0)
	i = co
	e = cr
	g = cp
	h = cq
	goto w
x:
	if A == 0 {
		goto at
	}
	if e != 0 {
		V = A
		W = i
		goto e
	}
au:
	ah = i + 28
	if ah == 0 {
		Q = i
		goto h
	}
	if h+g<<2 == ah {
		Q = i
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i+44)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cw&2 == 0 {
		goto av
	}
	a0 = ai
aw:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(a0-8)))
	if P == O {
		B = O
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	switch int32(uint32(cA)>>12)&15 - 2 {
	case 0:
		goto ax
	default:
		B = O
	case 4:
		goto ay
	}
b:
	a2 = B
az:
	if a2 != 0 {
		V = ah
		W = i
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+8)))
	Q = cD
h:
	an = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cE&2 == 0 {
		goto aA
	}
	a4 = an
aB:
	cH = *(*int32)(unsafe.Add(a, uint32(a4-4)))
	C = cH
	t = Q
	goto y
at:
	cv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cv == 0 {
		goto au
	}
	V = A
	W = i
	goto e
av:
	aj = ai
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	if ak != 0 {
		goto aD
	}
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	al = cy & -4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cz&2 == 0 {
		aj = al
		goto aC
	}
	a0 = al
	goto aw
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cx&61440 == 24576 {
		B = ak
		goto b
	}
	goto aE
ax:
	am = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if am == 0 {
		B = O
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	if cB&61440 == 24576 {
		goto aF
	}
	a1 = 0
aG:
	B = a1
	goto b
ay:
	a2 = P
	goto az
aF:
	a1 = am
	goto aG
aA:
	a3 = an
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = cF & -4
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cG&2 == 0 {
		a3 = ao
		goto aH
	}
	a4 = ao
	goto aB
z:
	a5 = 0
	if C == a5 {
		j = base.B2i32(c&3 != a5)
		goto J
	}
	if c == 0 {
		G = C
		H = t
		goto c
	}
	if c&3 != 0 {
		G = C
		H = t
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = base.B2i32(a6&31 != 3)
	if a6&31 != 3 {
		G = a7
		H = t
		goto c
	}
	ap = a7
	goto A
B:
	aq = 0
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	R = c
	a8 = aq
	a9 = aq
aJ:
	cS = m.G1
	if cS == 2 {
		goto aK
	}
	ba = aq
aL:
	cZ = m.G1
	if cZ == 0 {
		goto aM
	}
	at = a8
	au = a9
aN:
	c1 = m.G1
	bb = 0
	if base.B2i32(c1 == bb)|base.B2i32(ba == bb) != 0 {
		goto aO
	}
	bc = R
aP:
	c4 = m.G1
	if c4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = 1
	de = m.G1
	if de == be {
		k = d
		l = ap
		n = t
		o = e
		p = g
		q = h
		r = be
		goto a
	}
	aw = bd
	goto C
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	R = cP
	a8 = cR
	a9 = cQ
	goto aJ
aR:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(av))) = R
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bd = 0
	goto i
aK:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ba = cY
	goto aL
aM:
	c0 = m.G0
	as = c0 - 16
	m.G0 = as
	at = as + 15
	au = as
	goto aN
aO:
	m.StepsLeft = b - 1
	c2 = Fn4764(m, R, at, 2768)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aR
	}
	bc = c2
	goto aP
aQ:
	m.G0 = au + 16
	bd = bc
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = 16894171
	if aw&-3 != 0 {
		goto aS
	}
	ax = 16780945
aT:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ax
	ay = ax
	goto E
aS:
	ax = 16938476
	goto aT
F:
	S = 0
	dh = m.G1
	if dh == 2 {
		goto aU
	}
	T = 16893650
	E = y
	bf = S
	bg = S
	bh = S
aV:
	dr = m.G1
	if dr == 2 {
		goto aW
	}
	az = S
aX:
	dy = m.G1
	if dy == 0 {
		goto aY
	}
	u = bf
	aA = bg
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	U = aA
	aB = bh
a1:
	dF = m.G1
	bj = 0
	if base.B2i32(dF == bj)|base.B2i32(az == bj) != 0 {
		goto a2
	}
	aC = E
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	aD = T
	aE = aC
	aF = U
a5:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(az == 1) != 0 {
		goto a6
	}
j:
	dO = m.G1
	if dO == 0 {
		goto a7
	}
k:
	dY = m.G1
	if dY == 1 {
		k = d
		l = ay
		n = t
		o = e
		p = g
		q = h
		r = 2
		goto a
	}
	goto G
aU:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	T = dm
	E = dq
	bf = dn
	bg = do
	bh = dp
	goto aV
l:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	goto k
aW:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	az = dx
	goto aX
aY:
	dz = m.G0
	bi = dz - 16
	m.G0 = bi
	m.StepsLeft = b - 1
	dA = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	u = bi
	aA = base.B2i32(dB == 2)
	goto aZ
a0:
	if aA != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	m.StepsLeft = b - 1
	dD = Fn5106(m, u+8)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	U = dD
	aB = dE
	goto a1
a2:
	bk = 0
	m.StepsLeft = b - 1
	dG = Fn1023(m, bk, U, aB, T, E)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bl = T
		bm = E
		bn = U
		bo = bk
		goto l
	}
	aC = dG
	goto a3
a4:
	dJ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aC
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	aD = dJ
	aE = dK
	aF = u + 12
	goto a5
a6:
	aG = 1
	m.StepsLeft = b - 1
	dM = Fn5004(m, aD, aE, aG, aF)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aG {
		bl = aD
		bm = aE
		bn = aF
		bo = aG
		goto l
	}
	goto j
a7:
	m.G0 = u + 16
	goto k
H:
	bp = ay
	goto I
K:
	m.StepsLeft = b - 1
	d1 = Fn5128(m)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = d
		l = j
		n = t
		o = e
		p = g
		q = h
		r = 3
		goto a
	}
	v = d1
	goto L
M:
	if c == 0 {
		I = j
		J = v
		goto d
	}
	if j != 0 {
		I = j
		J = v
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d4&31 != 3 {
		I = j
		J = v
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1197(m, v, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = d
		l = j
		n = v
		o = e
		p = g
		q = h
		r = 4
		goto a
	}
	goto P
Q:
	bq = 0
	d8 = m.G1
	d9 = m.G1
	if d9 == 2 {
		goto a8
	}
	br = bq
a9:
	if base.B2i32(d8 == bq)|base.B2i32(br == 0) != 0 {
		goto ba
	}
m:
	em = m.G1
	if em == 1 {
		k = d
		l = j
		n = v
		o = e
		p = g
		q = h
		r = 5
		goto a
	}
	goto R
bb:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bs
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	goto m
a8:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	br = ef
	goto a9
ba:
	bs = 0
	m.StepsLeft = b - 1
	Fn1510(m, 2835, bs)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bb
	}
	goto m
S:
	m.G0 = y + 16
	m.StepsLeft = b
	return d
T:
	m.StepsLeft = b - 1
	Fn1019(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		k = d
		l = G
		n = H
		o = e
		p = g
		q = h
		r = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn1019(m, c, 3)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		k = d
		l = I
		n = J
		o = e
		p = g
		q = h
		r = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ev = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = ev
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, aH, 16824390, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		k = aH
		l = V
		n = W
		o = e
		p = g
		q = h
		r = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, g, s, l, n, G, H, t, aN, aO, aP, I, J int32
	var K, bR, bS, bT, bU, bV, bW, bX, u, bY, bZ, aQ, aR, v, e, L int32
	var b0, aS, w, N, O, b1, aT, aU, b2, b3, ao, b4, aV, aW, aX, aY int32
	var b5, aZ, k, h, a0, c, b6, ap, P, b7, Q, b8, R, b9, a1, S int32
	var ca, aq, o, a2, a3, a4, a5, ar, a6, a7, a8, as, a9, ba, cb, x int32
	var at, y, i, z, A, au, av, B, bb, cc, T, cd, U, ce, bc, V int32
	var cf, aw, p, bd, be, bf, bg, ax, bh, bi, bj, ay, bk, bl, cg, C int32
	var bm, W, X, D, q, r, E, ch, ci, bn, cj, Y, ck, Z, cl, aa int32
	var ab, F, cm, cn, co, az, cp, aA, ac, ad, aB, bo, bp, bq, aC, aD int32
	var aE, aF, cq, aG, aH, ae, aI, aJ, aK, aL, aM, cr, br, bs, bt, bu int32
	var bv, bw, bx, by, cs, ct, cu, af, ag, ah, ai, aj, ak, al, am, an int32
	var cv, cw, cx, cy, cz, cA, f, cB, cC, cD int32
	j = 0
	bz = m.G1
	if bz == 2 {
		goto j
	}
	g = l0
	s = l1
	l = l2
	n = l3
	G = l4
	H = l5
	t = l6
	aN = j
	aO = j
	aP = j
	I = j
	J = j
	K = j
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	u = j
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	v = aN
	e = aO
	L = aP
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	w = s
	N = v
	O = L
q:
	b1 = m.G1
	aT = 0
	if base.B2i32(b1 == aT)|base.B2i32(u == aT) != 0 {
		goto r
	}
	ao = l
s:
	b4 = m.G1
	if b4 == 0 {
		aG = g
		aH = w
		ae = ao
		aI = N
		aJ = O
		aK = I
		aL = J
		aM = K
		goto f
	}
	aV = w
	aW = ao
	aX = N
	aY = O
t:
	b5 = m.G1
	if b5 != 0 {
		goto u
	}
	aZ = g + 1
v:
	k = aV
	h = aW
	a0 = aX
	c = aZ
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	W = g
	X = h
	D = a0
	q = I
	r = J
	E = K
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	Y = W
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	Z = Y
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	aa = Z
	ab = X
	F = D
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	az = ab
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	bo = aa
	bp = F
	bq = c
I:
	aC = bo
	aD = az
	aE = bp
	aF = bq
g:
	cq = m.G1
	if cq == 0 {
		goto J
	}
K:
	aG = aC
	aH = k
	ae = aD
	aI = aE
	aJ = aF
	aK = q
	aL = r
	aM = E
f:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	br = aG
	bs = aH
	bt = ae
	bu = aI
	bv = aJ
	bw = aK
	bx = aL
	by = aM
M:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 52
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bE
	s = bQ
	l = bF
	n = bG
	G = bH
	H = bI
	t = bJ
	aN = bK
	aO = bL
	aP = bM
	I = bN
	J = bO
	K = bP
	goto k
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = an
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = am
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 52
	m.StepsLeft = b
	return 0
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	u = bX
	goto m
n:
	bZ = m.G0
	aQ = bZ - 32
	m.G0 = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = aR
	e = aQ
	L = base.B2i32(aR == 47)
	goto o
p:
	if L != 0 {
		aV = s
		aW = l
		aX = v
		aY = L
		goto t
	}
	aS = base.B2i32(v != 123)
	if v != 123 {
		k = s
		h = l
		a0 = aS
		c = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	w = e + 12
	N = aS
	O = g
	goto q
r:
	aU = 0
	m.StepsLeft = b - 1
	b2 = Fn1206(m, g, n, 742, w, t, aU)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		af = g
		ag = w
		ah = l
		ai = N
		aj = O
		ak = I
		al = J
		am = K
		an = aU
		goto a
	}
	ao = b2
	goto s
u:
	aZ = aY
	goto v
x:
	ap = c - g
	P = 0
	if h == P {
		y = g
		i = ap
		z = P
		A = P
		goto h
	}
	if ap != 0 {
		y = g
		i = ap
		z = P
		A = 0
		goto h
	}
	if h&3 == 0 {
		o = h
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b7 == 0 {
		goto Q
	}
	Q = h + 1
	if Q&3 == 0 {
		o = Q
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if b8 == 0 {
		x = Q
		goto c
	}
	R = h + 2
	if R&3 == 0 {
		o = R
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b9 == 0 {
		x = R
		goto c
	}
	a1 = 3
	S = h + a1
	if S&a1 == 0 {
		o = S
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ca == 0 {
		x = S
		goto c
	}
	aq = h + 4
	if aq&3 != 0 {
		x = aq
		goto c
	}
	o = aq
b:
	a2 = o - 5
	a3 = o - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 4
	a5 = a2 + a4
	ar = a3 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a7 = -2139062144
	if (16843008-a6|a6)&a7 == a7 {
		a2 = a5
		a3 = ar
		goto R
	}
	a8 = a5
	as = ar
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ba = a8 + a9
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cb != 0 {
		a8 = ba
		as = as + a9
		goto S
	}
	x = ba
c:
	at = x - h
T:
	y = h
	i = at
	z = at
	A = 1
h:
	au = -1
	av = i + 1
	if av < 0 {
		br = y
		bs = k
		bt = au
		bu = i
		bv = c
		bw = av
		bx = z
		by = A
		goto M
	}
	m.StepsLeft = b - 1
	B = Fn6052(m, av)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		aG = y
		aH = k
		ae = au
		aI = i
		aJ = c
		aK = B
		aL = z
		aM = A
		goto f
	}
	if i == 0 {
		goto i
	}
	if i == 0 {
		goto i
	}
	base.MemoryCopy(m, B, y, i)
i:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(bb)
	if c&3 == bb {
		p = c
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cc == 0 {
		goto U
	}
	T = c + 1
	if T&3 == 0 {
		p = T
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cd == 0 {
		C = T
		goto e
	}
	U = c + 2
	if U&3 == 0 {
		p = U
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ce == 0 {
		C = U
		goto e
	}
	bc = 3
	V = c + bc
	if V&bc == 0 {
		p = V
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cf == 0 {
		C = V
		goto e
	}
	aw = c + 4
	if aw&3 != 0 {
		C = aw
		goto e
	}
	p = aw
d:
	bd = p - 5
	be = p - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	ax = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = ax
		goto V
	}
	bj = bg
	ay = ax
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cg != 0 {
		bj = bl
		ay = ay + bk
		goto W
	}
	C = bl
e:
	bm = C - c
X:
	W = bm + c
	X = au
	D = i
	q = B
	r = z
	E = A
	goto y
Q:
	at = 0
	goto T
U:
	bm = 0
	goto X
z:
	m.StepsLeft = b - 1
	ci = Fn1207(m, c, W, n, t)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cj = m.G1
	if cj == bn {
		af = W
		ag = k
		ah = X
		ai = D
		aj = c
		ak = q
		al = r
		am = E
		an = bn
		goto a
	}
	Y = ci
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	Z = base.B2i32(Y == 0)
	goto C
D:
	if Z != 0 {
		aC = Z
		aD = X
		aE = D
		aF = c
		goto g
	}
	aa = D - r
	ab = e + 12
	F = e + 16
	goto E
F:
	m.StepsLeft = b - 1
	cn = Fn1208(m, k, q, r, aa, E, -2, ab, F, n, G, H, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		af = aa
		ag = k
		ah = ab
		ai = F
		aj = c
		ak = q
		al = r
		am = E
		an = 2
		goto a
	}
	az = cn
	goto G
H:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA == 0 {
		aC = aA
		aD = az
		aE = F
		aF = c
		goto g
	}
	ac = aA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aB != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn6053(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ac = ad
		goto Y
	}
	bo = ad
	bp = ad
	bq = aB
	goto I
Z:
	m.StepsLeft = b - 1
	Fn6053(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aa
J:
	m.StepsLeft = b - 1
	Fn6053(m, q)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.G0 = e + 32
	m.StepsLeft = b
	return ae
N:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		af = br
		ag = bs
		ah = bt
		ai = bu
		aj = bv
		ak = bw
		al = bx
		am = by
		an = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bD, bE, bF, bG, bH, f, bI, bJ, bK, bL, bM, bN, bO, bP, x int32
	var d, c, g, X, Y, aE, C, bQ, bR, bS, bT, bU, bV, bW, h, bX int32
	var bY, aF, e, bZ, aG, aH, b0, b1, b2, b3, b4, aI, b5, b6, D, aJ int32
	var b7, E, b8, b9, ca, cb, cc, cd, ce, cf, aK, cg, ch, Z, ci, aL int32
	var cj, ck, aa, cl, cm, cn, co, cp, cq, aM, cr, cs, ct, aN, cu, u int32
	var cv, cw, aO, F, cx, aP, cy, v, cz, cA, cB, cC, cD, G, cE, cF int32
	var cG, cH, aQ, aR, aS, aT, cI, cJ, cK, cL, cM, cN, cO, aU, cP, cQ int32
	var ab, H, aV, ac, ad, y, ae, aW, cR, I, cS, aX, cT, cU, af, cV int32
	var aY, aZ, a0, a1, a2, ag, cW, cX, cY, a3, cZ, c0, c1, c2, c3, c4 int32
	var J, c5, c6, c7, a4, a5, c8, a6, z, c9, da, a7, db, ah, a8, ai int32
	var j, K, k, dc, L, dd, a9, ba, bb, aj, de, df, dg, N, dh, bc int32
	var A, di, bd, dj, dk, B, ak, al, be, dl, bf, bg, bh, bi, O, bj int32
	var dm, bk, dn, bl, bm, do, am, bn, bo, P, bp, Q, dp, bq, dq, dr int32
	var br, R, S, T, ds, dt, du, an, dv, ao, ap, aq, ar, as, dw, bs int32
	var dx, dy, dz, dA, dB, dC, dD, bt, dE, dF, dG, dH, dI, dJ, dK, bu int32
	var dL, dM, at, dN, bv, bw, dO, dP, dQ, dR, dS, dT, dU, bx, dV, dW int32
	var dX, dY, dZ, d0, d1, by, au, U, av, aw, d2, d3, V, d4, d5, d6 int32
	var ax, d7, d8, d9, ea, eb, ec, ay, ed, ee, ef, W, az, aA, eg, eh int32
	var ei, ej, ek, el, em, aB, en, bz, eo, ep, aC, eq, bA, er, es, bB int32
	var bC, et, eu, ev, ew, ex, ey, aD, ez, eA, eB, eC, eD, l, n, o int32
	var p, q, r, s, t, eE, eF, eG, eH, eI, eJ, i, eK, eL, eM int32
	w = 0
	bD = m.G1
	if bD == 2 {
		goto g
	}
	x = l0
	d = l1
	c = l2
	g = l3
	X = w
	Y = w
	aE = w
	C = w
h:
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	h = w
j:
	bX = m.G1
	if bX == 0 {
		goto k
	}
	e = aE
l:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(h == aG) != 0 {
		goto m
	}
	u = X
n:
	cv = m.G1
	if cv == 0 {
		goto o
	}
	F = Y
p:
	cx = m.G1
	if F != 0 {
		goto q
	}
	aP = 1
r:
	if aP != 0 {
		goto s
	}
	z = u
t:
	c9 = m.G1
	if c9 == 0 {
		goto u
	}
	ai = x
	j = z
	K = F
	k = C
v:
	dc = m.G1
	if dc == 0 {
		goto w
	}
	L = ai
x:
	dd = m.G1
	if dd == 0 {
		goto y
	}
	aj = L
z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	N = aj
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	A = N
b:
	di = m.G1
	if di == 0 {
		goto D
	}
	bf = A
	bg = c
	bh = K
E:
	bi = bf
	O = bg
	bj = bh
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	bn = bi
	bo = O
H:
	P = bn
	bp = bo
	Q = bj
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	R = d
	S = bp
	T = g
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	an = S
M:
	dv = m.G1
	if dv == 0 {
		goto N
	}
	ao = P
	ap = R
	aq = an
	ar = T
	as = Q
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	d1 = m.G1
	if d1 == 0 {
		goto R
	}
	by = ao
	au = ap
	U = aq
	av = ar
	aw = as
S:
	d2 = m.G1
	if d2 == 0 {
		goto T
	}
	V = by
U:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	ax = au
W:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 32
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bI
	d = bP
	c = bJ
	g = bK
	X = bN
	Y = bL
	aE = bM
	C = bO
	goto h
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = t
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	m.StepsLeft = b
	return 0
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	h = bW
	goto j
k:
	bY = m.G0
	aF = bY - 32
	m.G0 = aF
	e = aF
	goto l
m:
	aH = 0
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	D = d
	aJ = aH
ab:
	b7 = m.G1
	if b7 != 0 {
		goto ac
	}
	E = 0
ad:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	aK = aH
af:
	if base.B2i32(b8 == 0)|base.B2i32(aK == 0) != 0 {
		goto ag
	}
	Z = D
ah:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		l = x
		n = d
		o = c
		p = g
		q = X
		r = Y
		s = C
		t = 0
		goto a
	}
	u = aN
	goto n
aj:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = D
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = E
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aN = 0
	goto c
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	D = b5
	aJ = b6
	goto ab
ac:
	E = aJ
	goto ad
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aK = cf
	goto af
ag:
	m.StepsLeft = b - 1
	cg = Fn604(m, D)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aj
	}
	Z = cg
	goto ah
ai:
	if Z < 0 {
		aa = E
		goto d
	}
	aL = Z & 16777215
	cj = *(*int32)(unsafe.Add(a, _consts[25]))
	if cj <= aL {
		aa = E
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aL*12)+uint32(_consts[26])))
	aa = ck
d:
	aN = aa
	goto c
o:
	if u == 0 {
		goto ak
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u+68)))
	aO = cw & 16777215
al:
	F = base.B2i32(aO != 2)
	goto p
ak:
	aO = 0
	goto al
q:
	aP = cx
	goto r
s:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto am
	}
	a6 = u
an:
	z = a6
	goto t
am:
	v = 0
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	aQ = v
	aR = v
	aS = v
	aT = v
ap:
	cI = m.G1
	if cI == 2 {
		goto aq
	}
	aU = v
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
	ac = aQ
	ad = aR
	y = aS
	ae = aT
	aW = v
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	I = ac
av:
	cS = m.G1
	aX = 0
	if base.B2i32(cS == aX)|base.B2i32(aU == aX) != 0 {
		goto aw
	}
	af = I
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	a2 = af
az:
	ag = a2
aA:
	cW = m.G1
	if cW == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = 1
	c8 = m.G1
	if c8 == a5 {
		l = x
		n = d
		o = c
		p = g
		q = u
		r = F
		s = C
		t = a5
		goto a
	}
	a6 = a4
	goto an
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aQ = cE
	aR = cH
	aS = cF
	aT = cG
	goto ap
aC:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	a4 = 0
	goto e
aq:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aU = cO
	goto ar
as:
	cQ = m.G0
	ab = cQ - 16
	m.G0 = ab
	H = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = H
	ad = aV
	y = ab
	ae = H
	aW = base.B2i32(aV == H)
	goto at
au:
	if aW != 0 {
		ag = ac
		goto aA
	}
	I = y + 12
	goto av
aw:
	m.StepsLeft = b - 1
	cT = Fn3944(m, ad, 16822849, I)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aC
	}
	af = cT
	goto ax
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aZ = 0
	if aZ < aY {
		goto aD
	}
	a0 = aZ
aE:
	if af != 0 {
		goto aF
	}
	a1 = 0
aG:
	a2 = a1
	goto az
aD:
	a0 = aY
	goto aE
aF:
	a1 = a0 & 16777215
	goto aG
aB:
	cX = *(*int32)(unsafe.Add(a, _consts[25]))
	if ag < cX {
		goto aH
	}
	a3 = ae
aI:
	m.G0 = y + 16
	a4 = a3
	goto e
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(ag*12)+uint32(_consts[26])))
	a3 = cY
	goto aI
u:
	if z == 0 {
		goto aJ
	}
	da = *(*int32)(unsafe.Add(a, uint32(z+68)))
	a7 = da & 16777215
aK:
	if a7 == 2 {
		goto aL
	}
	ah = z
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 795
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a8
	ai = a8
	j = ah
	K = -2
	k = base.B2i32(c == 2)
	goto v
aJ:
	a7 = 0
	goto aK
aL:
	db = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = db
	goto aM
w:
	if k != 0 {
		P = ai
		bp = c
		Q = K
		goto I
	}
	L = base.B2i32(c == 0)
	goto x
y:
	if L != 0 {
		A = L
		goto b
	}
	a9 = c & 3
	if a9 != 0 {
		A = a9
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.B2i32(ba&31 != 5)
	if ba&31 != 5 {
		A = bb
		goto b
	}
	aj = bb
	goto z
A:
	m.StepsLeft = b - 1
	df = Fn631(m, d, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = aj
		n = d
		o = c
		p = g
		q = j
		r = K
		s = k
		t = 2
		goto a
	}
	N = df
	goto B
C:
	bc = base.B2i32(N == 0)
	if N == 0 {
		A = bc
		goto b
	}
	bi = bc
	O = c
	bj = -2
	goto F
D:
	bd = c + 16
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if dj&2 == 0 {
		goto aN
	}
	B = bd
aO:
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak == 0 {
		ao = B
		ap = d
		aq = c
		ar = g
		as = ak
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == -1 {
		by = B
		au = d
		U = c
		av = g
		aw = al
		goto S
	}
	be = B + 4
	dl = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = dl
	bh = al
	goto E
aN:
	dk = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = dk
	goto aO
G:
	bk = O + 12
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	bl = 0
	bm = base.B2i32(dn&32 == bl)
	if bm == bl {
		goto aP
	}
	am = bk
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	bn = am
	bo = bm
	goto H
aP:
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	am = do
	goto aQ
J:
	bq = d + 12
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dq&32 != 0 {
		goto aR
	}
	br = bq
aS:
	R = g | -2147483648
	S = br
	T = e + 8
	goto K
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dr
	goto aS
L:
	m.StepsLeft = b - 1
	dt = Fn1204(m, S, Q, P, R, 17110516, T, j)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = P
		n = R
		o = S
		p = T
		q = j
		r = Q
		s = k
		t = 3
		goto a
	}
	an = dt
	goto M
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return an
P:
	bs = 0
	dx = m.G1
	if dx == 2 {
		goto aT
	}
	bt = bs
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bu = bs
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	at = bt
aY:
	dN = m.G1
	bv = 0
	if base.B2i32(dN == bv)|base.B2i32(bu == bv) != 0 {
		goto aZ
	}
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 1 {
		l = ao
		n = ap
		o = aq
		p = ar
		q = j
		r = as
		s = k
		t = 4
		goto a
	}
	goto Q
aT:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bt = dD
	goto aU
a3:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bw
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bx
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = at
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bx
	goto a2
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bu = dK
	goto aW
aX:
	dM = *(*int32)(unsafe.Add(a, _consts[28]))
	at = dM
	goto aY
aZ:
	bw = 0
	m.StepsLeft = b - 1
	Fn1016(m, at, 16777912, bw)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d3 = *(*int32)(unsafe.Add(a, _consts[29]))
	V = d3
	goto U
V:
	m.StepsLeft = b - 1
	d5 = Fn1217(m, U)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		l = V
		n = au
		o = U
		p = av
		q = j
		r = aw
		s = k
		t = 5
		goto a
	}
	ax = d5
	goto W
X:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	W = 16865237
	az = V
	aA = ax
a5:
	eg = m.G1
	if eg == 2 {
		goto a6
	}
	aB = 0
a7:
	en = m.G1
	bz = 0
	if base.B2i32(en == bz)|base.B2i32(aB == bz) != 0 {
		goto a8
	}
	aC = W
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aB == 1) != 0 {
		goto ba
	}
bb:
	es = m.G1
	if es == 0 {
		goto bc
	}
bd:
	eC = m.G1
	if eC == 1 {
		l = V
		n = ax
		o = U
		p = av
		q = j
		r = aw
		s = k
		t = 6
		goto a
	}
	goto Y
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	ee = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	W = ed
	az = ee
	aA = ef
	goto a5
f:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bC
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto bd
a6:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aB = em
	goto a7
a8:
	m.StepsLeft = b - 1
	eo = Fn1115(m, W, az, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bB = W
		bC = 0
		goto f
	}
	aC = eo
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1138(m, aC)
	a = m.M
	b = m.StepsLeft
	bA = 1
	er = m.G1
	if er == bA {
		bB = aC
		bC = bA
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bc, bd, be, bf, bg, r, bh, bi, bj, bk, bl, l, n, J, ap int32
	var K, bm, bn, bo, bp, bq, br, bs, d, bt, bu, L, c, bv, aq, bw int32
	var bx, j, by, bz, ar, as, bA, N, bB, bC, bD, bE, bF, bG, bH, k int32
	var bI, bJ, bK, bL, bM, bN, bO, O, bP, P, bQ, Q, at, au, av, bR int32
	var bS, aw, bT, bU, bV, ax, bW, bX, ay, bY, bZ, b0, b1, b2, az, b3 int32
	var b4, b5, b6, b7, aA, aB, b8, R, b9, ca, o, cb, aC, cc, cd, ce int32
	var cf, cg, ch, ci, y, cj, ck, cl, cm, cn, co, cp, z, cq, aD, cr int32
	var aE, cs, ct, A, cu, aF, aG, cv, cw, S, cx, aH, cy, cz, cA, T int32
	var cB, cC, cD, U, V, cE, cF, cG, cH, cI, aI, cJ, cK, cL, cM, cN int32
	var cO, cP, aJ, cQ, B, cR, cS, cT, cU, cV, cW, W, cX, cY, cZ, X int32
	var Y, Z, c0, c1, c2, c3, c4, c5, c6, aK, c7, c8, C, c9, aL, aM int32
	var da, db, aN, dc, dd, de, df, dg, dh, di, aa, dj, dk, dl, aO, dm int32
	var ab, dn, e, p, do, ac, dp, aP, dq, dr, D, ds, aQ, ad, dt, du int32
	var dv, s, dw, t, dx, ae, dy, dz, dA, dB, dC, u, dD, dE, dF, dG int32
	var dH, E, af, ag, ah, ai, dI, dJ, dK, dL, dM, dN, dO, dP, aR, aS int32
	var dQ, dR, aT, dS, dT, dU, dV, dW, dX, dY, v, dZ, d0, d1, aU, d2 int32
	var aj, d3, F, d4, ak, d5, d6, d7, d8, d9, aV, ea, eb, G, aW, ec int32
	var ed, ee, ef, eg, eh, ei, aX, ej, aY, q, aZ, ek, el, em, a0, en int32
	var eo, al, ep, a1, eq, er, es, et, eu, ev, ew, a2, ex, ey, ez, a3 int32
	var eA, a4, eB, eC, a5, H, am, eD, eE, eF, an, eG, a6, a7, a8, eH int32
	var eI, ao, I, a9, eJ, eK, eL, ba, bb, eM, f, g, h, i, eN, eO int32
	var eP, eQ, eR, eS, w, eT, eU, eV int32
	x = 0
	bc = m.G1
	if bc == 2 {
		goto m
	}
	l = l0
	n = l1
	J = x
	ap = x
	K = x
n:
	bm = m.G1
	if bm == 2 {
		goto o
	}
	d = x
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	c = ap
r:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(d == aq) != 0 {
		goto s
	}
	j = J
t:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto u
	}
	ar = base.B2i32(j == 2)
v:
	if ar != 0 {
		goto w
	}
	as = 1
x:
	if as != 0 {
		goto y
	}
	e = l
	p = n
z:
	do = m.G1
	if do != 0 {
		goto A
	}
	ac = base.B2i32(e == 0)
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	D = ac
D:
	ds = m.G1
	if D != 0 {
		goto E
	}
	aQ = 1
F:
	if aQ != 0 {
		goto G
	}
	t = D
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aj = e
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	F = aj
L:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
	a4 = F
N:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	a5 = a4
P:
	H = a5
	am = t
Q:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
	an = am
S:
	eG = m.G1
	if eG == 0 {
		goto T
	}
	I = H
	a9 = an
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
	ba = I
W:
	bb = ba
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = bh
	n = bl
	J = bi
	ap = bj
	K = bk
	goto n
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = i
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = K
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	m.StepsLeft = b
	return 0
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	d = bs
	goto p
q:
	bu = m.G0
	L = bu - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	c = L
	goto r
s:
	m.StepsLeft = b - 1
	bw = Fn2847(m, l, 11, 16873065, 3329)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = l
		g = n
		h = J
		i = 0
		goto a
	}
	j = bw
	goto t
u:
	ar = K
	goto v
w:
	as = by
	goto x
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto Z
	}
	R = l
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	o = R
ac:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 2) != 0 {
		goto ad
	}
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	B = n
ag:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
	ab = o
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	e = ab
	p = B
	goto z
Z:
	N = 0
	bB = m.G1
	if bB == 2 {
		goto ak
	}
	k = j
al:
	bI = m.G1
	if bI == 2 {
		goto am
	}
	O = N
an:
	bP = m.G1
	if bP != 0 {
		goto ao
	}
	P = base.B2i32(k == 0)
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
	au = P
	av = N
ar:
	bR = m.G1
	if bR == 0 {
		goto as
	}
at:
	bS = m.G1
	aw = 0
	if base.B2i32(bS == aw)|base.B2i32(O == aw) != 0 {
		goto au
	}
c:
	bU = m.G1
	if bU == 0 {
		goto av
	}
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto aw
	}
ax:
	bX = m.G1
	if bX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	b8 = m.G1
	if b8 == aB {
		f = l
		g = n
		h = j
		i = aB
		goto a
	}
	R = aA
	goto aa
ak:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto al
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + az
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + az
	aA = 0
	goto e
am:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	O = bO
	goto an
ao:
	P = N
	goto ap
aq:
	if P != 0 {
		goto b
	}
	if k&3 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	at = Q & 31
	if at == 27 {
		goto b
	}
	if Q&2048 != 0 {
		goto b
	}
	au = Q
	av = base.B2i32(at != 5)
	goto ar
as:
	if av != 0 {
		goto c
	}
	if au&49152 == 0 {
		goto c
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4019(m, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ay = 0
		goto f
	}
	goto c
av:
	aA = k
	goto e
aw:
	m.StepsLeft = b - 1
	Fn1119(m, k)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bW = m.G1
	if bW == ax {
		ay = ax
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(R+8)))
	o = ca
	goto ac
ad:
	aC = 0
	cc = m.G1
	if cc == 2 {
		goto az
	}
	y = o
aA:
	cj = m.G1
	if cj == 2 {
		goto aB
	}
	z = aC
aC:
	cq = m.G1
	if cq != 0 {
		goto aD
	}
	aD = base.B2i32(y == 0)
aE:
	cr = m.G1
	if cr == 0 {
		goto aF
	}
	A = y
aG:
	cu = m.G1
	aF = 0
	if base.B2i32(cu == aF)|base.B2i32(z == aF) != 0 {
		goto aH
	}
aI:
	cw = m.G1
	if cw == 0 {
		goto aJ
	}
	S = A
aK:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(z == 1) != 0 {
		goto aL
	}
aM:
	cz = m.G1
	if cz == 0 {
		goto aN
	}
	T = S
aO:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(z == 2) != 0 {
		goto aP
	}
aQ:
	cD = m.G1
	if cD == 0 {
		goto aR
	}
g:
	cO = m.G1
	if cO == 1 {
		f = o
		g = n
		h = j
		i = 2
		goto a
	}
	goto ae
az:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	y = ci
	goto aA
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = V
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aI
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + aI
	goto g
aB:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	z = cp
	goto aC
aD:
	aD = aC
	goto aE
aF:
	if aD != 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[28]))
		A = ct
		goto aG
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cs = base.B2i32(aE < 0)
	if aE < 0 {
		S = cs
		goto aK
	}
	goto g
aH:
	aG = 0
	m.StepsLeft = b - 1
	Fn1016(m, A, 16822976, aG)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		U = A
		V = aG
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cy = m.G1
	if cy == aH {
		U = S
		V = aH
		goto d
	}
	goto aM
aN:
	cA = *(*int32)(unsafe.Add(a, _consts[28]))
	T = cA
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1016(m, T, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		U = T
		V = 2
		goto d
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aJ = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(o+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cQ
	B = c + aJ
	goto ag
ah:
	cS = m.G1
	if cS == 2 {
		goto aS
	}
	X = o
	Y = 804
	Z = B
aT:
	c0 = m.G1
	if c0 == 2 {
		goto aU
	}
	aK = 0
aV:
	c7 = m.G1
	if c7 == 0 {
		goto aW
	}
	C = X
aX:
	c9 = m.G1
	aL = 0
	if base.B2i32(c9 == aL)|base.B2i32(aK == aL) != 0 {
		goto aY
	}
	aN = C
aZ:
	dc = m.G1
	if dc == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dm = m.G1
	if dm == 1 {
		f = o
		g = B
		h = j
		i = 3
		goto a
	}
	ab = aO
	goto ai
aS:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = cX
	Y = cY
	Z = cZ
	goto aT
a1:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aM
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	aO = 0
	goto h
aU:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aK = c6
	goto aV
aW:
	c8 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	C = c8
	goto aX
aY:
	aM = 0
	m.StepsLeft = b - 1
	da = Fn4423(m, Y, Z, C, aM)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto a1
	}
	aN = da
	goto aZ
a0:
	aO = aN
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	bb = ab
	goto X
A:
	ac = j
	goto B
C:
	if ac != 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = base.B2i32(aP&31 == 5)
	if aP&31 == 5 {
		H = e
		am = dq
		goto Q
	}
i:
	dr = *(*int32)(unsafe.Add(a, _consts[30]))
	D = dr
	goto D
E:
	aQ = ds
	goto F
G:
	ad = D
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 4) != 0 {
		goto a3
	}
	s = ad
a4:
	dw = m.G1
	if dw == 0 {
		goto a5
	}
a6:
	t = s
	goto H
a3:
	m.StepsLeft = b - 1
	du = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = e
		g = p
		h = ad
		i = 4
		goto a
	}
	s = du
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[30])) = s
	if s == 0 {
		ad = s
		goto a2
	}
	goto a6
I:
	ae = 0
	dy = m.G1
	if dy == 2 {
		goto a7
	}
	E = e
	af = t
	ag = ae
	ah = ae
	ai = e
a8:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto a9
	}
	aR = ae
ba:
	if base.B2i32(dI == 0)|base.B2i32(aR == 0) != 0 {
		goto bb
	}
	aT = E
bc:
	dS = m.G1
	if dS == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d2 = m.G1
	if d2 == 1 {
		f = e
		g = p
		h = t
		i = 5
		goto a
	}
	aj = aU
	goto J
a7:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	E = dD
	af = dE
	ag = dF
	ah = dG
	ai = dH
	goto a8
be:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aS
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ai
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	aU = 0
	goto j
a9:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aR = dP
	goto ba
bb:
	aS = 0
	m.StepsLeft = b - 1
	dQ = Fn4928(m, E, af, ag, ah, ai, aS)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto be
	}
	aT = dQ
	goto bc
bd:
	aU = aT
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	F = c + 8
	goto L
M:
	ak = 0
	d5 = m.G1
	if d5 == 2 {
		goto bf
	}
	G = F
	aW = ak
bg:
	ec = m.G1
	if ec == 2 {
		goto bh
	}
	aX = ak
bi:
	ej = m.G1
	if ej == 0 {
		goto bj
	}
	q = aW
	aZ = ak
bk:
	ek = m.G1
	if ek == 0 {
		goto bl
	}
bm:
	em = m.G1
	a0 = 0
	if base.B2i32(em == a0)|base.B2i32(aX == a0) != 0 {
		goto bn
	}
	al = q
bo:
	ep = m.G1
	if ep == 0 {
		goto bp
	}
bq:
	a1 = al
br:
	eq = m.G1
	if eq == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eA = m.G1
	if eA == 1 {
		f = F
		g = p
		h = t
		i = 6
		goto a
	}
	a4 = a3
	goto N
bf:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	eb = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	G = ea
	aW = eb
	goto bg
bt:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = G
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = q
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	a3 = 0
	goto k
bh:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aX = ei
	goto bi
bj:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	q = aY
	aZ = base.B2i32(aY == 0)
	goto bk
bl:
	if aZ != 0 {
		goto l
	}
	if q&3 != 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if el&31 == 5 {
		a1 = q
		goto br
	}
l:
	goto bm
bn:
	m.StepsLeft = b - 1
	en = Fn2845(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bt
	}
	al = en
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto bq
bs:
	a3 = a1
	goto k
O:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = eC
	goto P
R:
	m.StepsLeft = b - 1
	eE = Fn1278(m, H)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = H
		g = p
		h = am
		i = 7
		goto a
	}
	an = eE
	goto S
T:
	a6 = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = an
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = a7 + 12
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	if eH&32 != 0 {
		goto bu
	}
	ao = a8
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	I = c + 8
	a9 = ao
	goto U
bu:
	eI = *(*int32)(unsafe.Add(a, uint32(a8)))
	ao = eI
	goto bv
V:
	m.StepsLeft = b - 1
	eK = Fn4419(m, 805, I, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = I
		g = p
		h = a9
		i = 8
		goto a
	}
	ba = eK
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4
	m.G0 = c + 16
	m.StepsLeft = b
	return bb
}
func Fn1288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b7, b8, b9, ca, cb, p, cc, cd, ce, cf, cg, ch, ci, d, q int32
	var aM, aN, L, aO, ae, cj, ck, cl, cm, cn, co, cp, e, cq, cr, aP int32
	var aQ, aR, cs, ct, aS, af, w, A, cu, aT, aU, cv, cw, cx, cy, cz int32
	var aV, cA, cB, N, aW, cC, O, cD, cE, cF, cG, cH, cI, cJ, cK, aX int32
	var cL, cM, ag, cN, aY, cO, cP, ah, cQ, cR, cS, cT, cU, cV, aZ, cW int32
	var cX, cY, a0, cZ, r, c0, x, c1, c2, c3, c4, c5, P, c6, c7, c8 int32
	var c9, a1, a2, a3, a4, da, db, dc, dd, de, df, dg, a5, dh, di, ai int32
	var Q, a6, aj, ak, B, al, a7, dj, R, dk, a8, dl, dm, am, dn, a9 int32
	var ba, bb, bc, bd, an, do, dp, dq, be, dr, ds, dt, du, dv, dw, S int32
	var dx, dy, dz, bf, bg, dA, C, dB, dC, bh, bi, dD, dE, dF, dG, dH int32
	var dI, ao, dJ, dK, dL, T, ap, aq, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var bj, bk, dU, dV, bl, dW, dX, dY, dZ, d0, d1, d2, ar, d3, d4, d5 int32
	var bm, d6, U, d7, bn, bo, bp, d8, bq, br, as, h, d9, f, s, ea int32
	var bs, t, D, at, E, bt, bu, bv, bw, bx, V, y, by, au, bz, eb int32
	var F, ec, ed, ee, ef, eg, eh, ei, u, ej, ek, el, em, en, eo, ep int32
	var eq, bA, er, es, bB, av, et, aw, bC, ax, ay, eu, bD, ev, bE, G int32
	var ew, ex, ey, ez, eA, bF, eB, eC, eD, eE, eF, az, eG, c, eH, eI int32
	var W, eJ, X, eK, bG, Y, eL, aA, z, bH, bI, bJ, bK, aB, bL, bM int32
	var bN, aC, bO, bP, eM, H, bQ, i, eN, eO, eP, eQ, bR, eR, eS, aD int32
	var Z, eT, I, eU, eV, eW, eX, eY, aE, eZ, e0, e1, bS, bT, bU, e2 int32
	var e3, e4, e5, e6, e7, e8, bV, e9, fa, aF, aG, bW, aH, aI, J, bX int32
	var fb, aa, fc, bY, fd, fe, aJ, ff, bZ, b0, b1, b2, b3, b4, fg, fh int32
	var fi, fj, fk, fl, fm, aK, fn, fo, fp, b5, fq, ab, fr, fs, ft, b6 int32
	var fu, K, ac, ad, fv, fw, aL, fx, fy, fz, j, k, l, n, o, fA int32
	var fB, fC, fD, fE, fF, v, fG, fH, fI int32
	_ = eO
	g = 0
	b7 = m.G1
	if b7 == 2 {
		goto p
	}
	d = l0
	q = l1
	aM = g
	aN = g
	L = g
	aO = g
	ae = g
q:
	cj = m.G1
	if cj == 2 {
		goto r
	}
	e = g
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	af = aM
	w = aN
	A = aO
u:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(e == aT) != 0 {
		goto v
	}
	r = af
w:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	C = L
y:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto z
	}
	bh = base.B2i32(r == C)
A:
	if bh != 0 {
		goto B
	}
	bi = 1
C:
	if bi == 0 {
		as = r
		h = w
		goto h
	}
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	U = r
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	bq = U
	br = w
G:
	as = bq
	h = br
h:
	d9 = m.G1
	if d9 == 0 {
		goto H
	}
	f = as
	s = C
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
K:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	c = h
M:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	i = d
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	eQ = m.G1
	if eQ == 0 {
		goto R
	}
	Z = f
S:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	ab = i
U:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	b6 = ab
W:
	fu = m.G1
	if fu == 0 {
		goto X
	}
	K = b6
	ac = Z
	ad = c
e:
	fv = m.G1
	if fv == 0 {
		goto Y
	}
	aL = K
Z:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fz = m.G1
	if fz == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = cc
	q = ci
	aM = cd
	aN = ce
	L = cf
	aO = cg
	ae = ch
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = o
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = ae
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 28
	m.StepsLeft = b
	return 0
r:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	e = cp
	goto s
t:
	cr = m.G0
	aP = cr - 16
	m.G0 = aP
	aQ = d + 12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cs = base.B2i32(aR&32 == 0)
	if aR&32 == 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = ct
ae:
	af = cs
	w = aS
	A = aP
	goto u
ad:
	aS = aQ
	goto ae
v:
	aU = 0
	cv = m.G1
	if cv == 2 {
		goto af
	}
	N = d
	aW = aU
ag:
	cC = m.G1
	if cC != 0 {
		goto ah
	}
	O = 0
ai:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto aj
	}
	aX = aU
ak:
	if base.B2i32(cD == 0)|base.B2i32(aX == 0) != 0 {
		goto al
	}
	ag = N
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		j = d
		k = af
		l = w
		n = L
		o = 0
		goto a
	}
	r = a0
	goto w
ao:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = O
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a0 = 0
	goto i
af:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aV)))
	cB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	N = cA
	aW = cB
	goto ag
ah:
	O = aW
	goto ai
aj:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aX = cK
	goto ak
al:
	m.StepsLeft = b - 1
	cL = Fn604(m, N)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ao
	}
	ag = cL
	goto am
an:
	if ag < 0 {
		ah = O
		goto j
	}
	aY = ag & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	if cO <= aY {
		ah = O
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aY*12)+uint32(_consts[26])))
	ah = cP
j:
	a0 = ah
	goto i
x:
	x = 0
	c1 = m.G1
	if c1 == 2 {
		goto ap
	}
	a1 = x
	a2 = x
	a3 = x
	a4 = x
aq:
	da = m.G1
	if da == 2 {
		goto ar
	}
	a5 = x
as:
	dh = m.G1
	if dh == 0 {
		goto at
	}
	aj = a1
	ak = a2
	B = a3
	al = a4
	a7 = x
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	R = aj
aw:
	dk = m.G1
	a8 = 0
	if base.B2i32(dk == a8)|base.B2i32(a5 == a8) != 0 {
		goto ax
	}
	am = R
ay:
	dn = m.G1
	if dn == 0 {
		goto az
	}
	bd = am
aA:
	an = bd
aB:
	do = m.G1
	if do == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = 1
	dA = m.G1
	if dA == bg {
		j = d
		k = r
		l = w
		n = L
		o = bg
		goto a
	}
	C = bf
	goto y
ap:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a1 = c6
	a2 = c9
	a3 = c7
	a4 = c8
	goto aq
aD:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bf = 0
	goto k
ar:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	a5 = dg
	goto as
at:
	di = m.G0
	ai = di - 16
	m.G0 = ai
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = Q
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	aj = Q
	ak = a6
	B = ai
	al = Q
	a7 = base.B2i32(a6 == Q)
	goto au
av:
	if a7 != 0 {
		an = aj
		goto aB
	}
	R = B + 12
	goto aw
ax:
	m.StepsLeft = b - 1
	dl = Fn3944(m, ak, 16822849, R)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aD
	}
	am = dl
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = 0
	if ba < a9 {
		goto aE
	}
	bb = ba
aF:
	if am != 0 {
		goto aG
	}
	bc = 0
aH:
	bd = bc
	goto aA
aE:
	bb = a9
	goto aF
aG:
	bc = bb & 16777215
	goto aH
aC:
	dp = *(*int32)(unsafe.Add(a, _consts[25]))
	if an < dp {
		goto aI
	}
	be = al
aJ:
	m.G0 = B + 16
	bf = be
	goto k
aI:
	dq = *(*int32)(unsafe.Add(a, uint32(an*12)+uint32(_consts[26])))
	be = dq
	goto aJ
z:
	bh = ae
	goto A
B:
	bi = dB
	goto C
D:
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	T = d
	ap = r
	aq = C
aL:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto aM
	}
	bj = 0
aN:
	if base.B2i32(dM == 0)|base.B2i32(bj == 0) != 0 {
		goto aO
	}
	bl = T
aP:
	dW = m.G1
	if dW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		j = d
		k = r
		l = w
		n = C
		o = 2
		goto a
	}
	U = bm
	goto E
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	dK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	T = dJ
	ap = dK
	aq = dL
	goto aL
aR:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bk
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bm = 0
	goto l
aM:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bj = dT
	goto aN
aO:
	bk = 0
	m.StepsLeft = b - 1
	dU = Fn4011(m, T, ap, aq, bk)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aR
	}
	bl = dU
	goto aP
aQ:
	bm = bl
	goto l
F:
	bn = U + 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	bp = base.B2i32(bo&32 == 0)
	if bo&32 == 0 {
		as = bp
		h = bn
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bq = bp
	br = d8
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[29])) = 58
	f = 0
	s = 1
	goto I
J:
	if s != 0 {
		K = d
		ac = f
		ad = h
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bs == 0 {
		V = f
		y = g
		goto f
	}
	t = bs
	D = f
	at = h + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == 0 {
		goto aT
	}
	if t == E {
		goto m
	}
	if uint32(t-65) < 26 {
		goto aU
	}
	bt = t
aV:
	if uint32(E-65) < 26 {
		goto aW
	}
	bu = E
aX:
	if bt == bu {
		goto m
	}
	V = D
	y = t
f:
	if uint32(y-65) < 26 {
		goto aY
	}
	by = y
aZ:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32(au-65) < 26 {
		goto a0
	}
	bz = au
a1:
	if by-bz != 0 {
		K = d
		ac = f
		ad = h
		goto e
	}
	goto K
a2:
	V = bw
	y = g
	goto f
aT:
	V = D
	y = t
	goto f
m:
	bv = 1
	bw = D + bv
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bx != 0 {
		t = bx
		D = bw
		at = at + bv
		goto aS
	}
	goto a2
aU:
	bt = t | 32
	goto aV
aW:
	bu = E | 32
	goto aX
aY:
	by = y | 32
	goto aZ
a0:
	bz = au | 32
	goto a1
L:
	F = 0
	ec = m.G1
	if ec == 2 {
		goto a3
	}
	u = 16877611
a4:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto a5
	}
	bA = F
a6:
	if base.B2i32(ej == 0)|base.B2i32(bA == 0) != 0 {
		goto a7
	}
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eG = m.G1
	if eG == 1 {
		j = d
		k = f
		l = h
		n = s
		o = 3
		goto a
	}
	c = az
	goto M
a3:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	u = ei
	goto a4
ba:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bF
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = u
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bF
	az = 0
	goto g
a5:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bA = eq
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5922(m)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto ba
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	bB = Fn6040(m, u, 61)
	a = m.M
	b = m.StepsLeft
	if u == bB {
		goto bb
	}
	av = bB - u
	et = int32(*(*uint8)(unsafe.Add(a, uint32(av+u))))
	if et != 0 {
		G = F
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	if aw == 0 {
		G = F
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bC == 0 {
		G = F
		goto b
	}
	ax = bC
	ay = aw + 4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eu = Fn6047(m, u, ax, av)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto bd
	}
be:
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bE != 0 {
		ax = bE
		ay = ay + 4
		goto bc
	}
	G = F
b:
	az = G
	goto g
bb:
	az = 0
	goto g
bf:
	G = bD + 1
	goto b
bd:
	bD = ax + av
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ev == 61 {
		goto bf
	}
	goto be
N:
	if c == 0 {
		K = d
		ac = f
		ad = c
		goto e
	}
	if c&3 == 0 {
		z = c
		goto c
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eI == 0 {
		goto bg
	}
	W = c + 1
	if W&3 == 0 {
		z = W
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eJ == 0 {
		H = W
		goto d
	}
	X = c + 2
	if X&3 == 0 {
		z = X
		goto c
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eK == 0 {
		H = X
		goto d
	}
	bG = 3
	Y = c + bG
	if Y&bG == 0 {
		z = Y
		goto c
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if eL == 0 {
		H = Y
		goto d
	}
	aA = c + 4
	if aA&3 != 0 {
		H = aA
		goto d
	}
	z = aA
c:
	bH = z - 5
	bI = z - 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aB = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aB
		goto bh
	}
	bN = bK
	aC = aB
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eM != 0 {
		bN = bP
		aC = aC + bO
		goto bi
	}
	H = bP
d:
	bQ = H - c
bj:
	i = bQ
	goto O
bg:
	bQ = 0
	goto bj
P:
	m.StepsLeft = b - 1
	eO = Fn3980(m, q, i)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		j = i
		k = f
		l = c
		n = s
		o = 4
		goto a
	}
	goto Q
R:
	bR = q + 12
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if eR&32 != 0 {
		goto bk
	}
	aD = bR
bl:
	if i == 0 {
		goto n
	}
	if i == 0 {
		goto n
	}
	base.MemoryCopy(m, aD, c, i)
n:
	Z = aD
	goto S
bk:
	eS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aD = eS
	goto bl
T:
	I = 0
	eU = m.G1
	if eU == 2 {
		goto bm
	}
	bS = I
	bT = I
	bU = I
bn:
	e2 = m.G1
	if e2 == 2 {
		goto bo
	}
	bV = I
bp:
	e9 = m.G1
	if e9 == 0 {
		goto bq
	}
	aH = bS
	aI = bT
	J = bU
	bX = I
br:
	fb = m.G1
	if fb == 0 {
		goto bs
	}
	aa = aH
bt:
	fc = m.G1
	bY = 0
	if base.B2i32(fc == bY)|base.B2i32(bV == bY) != 0 {
		goto bu
	}
	aJ = aa
bv:
	ff = m.G1
	if ff == 0 {
		goto bw
	}
	b3 = aJ
bx:
	b4 = b3
by:
	fg = m.G1
	if fg == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fq = m.G1
	if fq == 1 {
		j = i
		k = Z
		l = c
		n = s
		o = 5
		goto a
	}
	ab = b5
	goto U
bm:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bS = eZ
	bT = e1
	bU = e0
	goto bn
bA:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	b5 = 0
	goto o
bo:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bV = e8
	goto bp
bq:
	fa = m.G0
	aF = fa - 16
	m.G0 = aF
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	bW = *(*int32)(unsafe.Add(a, _consts[24]))
	aH = aG
	aI = bW
	J = aF
	bX = base.B2i32(bW == aG)
	goto br
bs:
	if bX != 0 {
		b4 = aH
		goto by
	}
	aa = J + 12
	goto bt
bu:
	m.StepsLeft = b - 1
	fd = Fn3944(m, aI, 16822849, aa)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bA
	}
	aJ = fd
	goto bv
bw:
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	b0 = 0
	if b0 < bZ {
		goto bB
	}
	b1 = b0
bC:
	if aJ != 0 {
		goto bD
	}
	b2 = 0
bE:
	b3 = b2
	goto bx
bB:
	b1 = bZ
	goto bC
bD:
	b2 = b1
	goto bE
bz:
	m.G0 = J + 16
	b5 = b4
	goto o
V:
	m.StepsLeft = b - 1
	fs = Fn626(m, q, ab)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		j = ab
		k = Z
		l = c
		n = s
		o = 6
		goto a
	}
	b6 = fs
	goto W
X:
	m.G0 = A + 16
	m.StepsLeft = b
	return q
Y:
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	fw = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = fw
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1016(m, aL, 16782539, A)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = aL
		k = ac
		l = ad
		n = s
		o = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bI, bJ, bK, bL, bM, v, bN, bO, bP, bQ, bR, bS, e, r, aI int32
	var aJ, y, s, bT, bU, bV, bW, bX, bY, bZ, d, b0, b1, aK, c, D int32
	var b2, b3, aL, b4, b5, aM, n, b6, b7, V, b8, b9, ca, cb, cc, cd int32
	var ce, o, cf, cg, ch, ci, cj, ck, cl, W, cm, X, cn, Y, aN, aO int32
	var aP, co, cp, aQ, cq, cr, cs, aR, ct, cu, aS, cv, cw, cx, cy, cz int32
	var aT, cA, cB, cC, cD, cE, aU, aV, cF, Z, cG, cH, f, cI, aW, cJ int32
	var cK, cL, cM, cN, cO, cP, E, cQ, cR, cS, cT, cU, cV, cW, F, cX int32
	var aX, cY, aY, cZ, c0, G, c1, aZ, a0, c2, c3, aa, c4, a1, c5, c6 int32
	var c7, ab, c8, c9, da, ac, ad, db, dc, dd, de, df, a2, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, H, dp, a3, dq, dr, ds, a4, a5, dt, I int32
	var p, du, dv, dw, dx, dy, dz, ae, dA, dB, dC, af, ag, ah, dD, dE int32
	var dF, dG, dH, dI, dJ, a6, dK, dL, J, dM, a7, a8, dN, dO, a9, dP int32
	var dQ, dR, dS, dT, dU, dV, ai, dW, dX, dY, ba, dZ, aj, d0, ak, d1 int32
	var t, bb, z, bc, d2, bd, A, u, d3, d4, d5, K, d6, d7, d8, d9 int32
	var ea, eb, al, ec, ed, ee, L, am, an, ef, eg, eh, ei, ej, ek, el int32
	var ao, em, be, en, eo, ap, ep, bf, eq, er, bg, bh, es, et, eu, ev int32
	var ew, ex, aq, ey, ez, eA, eB, eC, bi, B, eD, C, eE, bj, eF, eG int32
	var eH, eI, eJ, ar, eK, eL, N, bk, eM, eN, eO, eP, eQ, eR, eS, bl int32
	var eT, eU, q, eV, eW, as, at, eX, bm, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, au, e7, e8, e9, fa, fb, bn, fc, fd, fe, ff, fg, fh, fi int32
	var O, fj, fk, fl, fm, fn, fo, fp, P, fq, bo, fr, bp, fs, ft, Q int32
	var fu, bq, br, fv, fw, av, fx, bs, fy, fz, fA, aw, fB, fC, fD, ax int32
	var ay, fE, fF, fG, fH, fI, bt, fJ, fK, fL, fM, fN, fO, bu, R, fP int32
	var S, fQ, fR, fS, fT, fU, fV, az, fW, fX, fY, aA, aB, aC, fZ, f0 int32
	var f1, f2, f3, f4, f5, bv, f6, f7, T, f8, bw, bx, f9, ga, by, gb int32
	var gc, gd, ge, gf, gg, gh, aD, gi, gj, gk, bz, gl, aE, gm, gn, aF int32
	var gp, g, h, i, j, k, l, gq, gr, gs, gt, gu, gv, w, gw, gx int32
	var gy int32
	var bA, bB, gz, bC, gA, U, gB, aG, bD, gC, bE, bF, gD, bG, gE, bH int64
	var aH int64
	_ = eY
	x = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	e = l0
	r = l1
	aI = x
	aJ = x
	y = x
	s = x
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	d = x
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	c = aI
	D = aJ
t:
	b2 = m.G1
	if b2|D != 0 {
		goto u
	}
	n = r >> 1
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	Z = r
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	f = Z
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	dm = m.G1
	if dm == 0 {
		goto E
	}
	H = y
F:
	dp = m.G1
	a3 = 0
	if H&base.B2i32(dp == a3) == a3 {
		goto G
	}
	a5 = e
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	I = a5
	p = H
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aj = I
L:
	d0 = m.G1
	if d0 != 0 {
		goto M
	}
	ak = base.B2i32(0 <= aj)
N:
	d1 = m.G1
	if d1 == 0 {
		goto O
	}
	t = n
P:
	bb = ak
	z = f
	bc = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto R
	}
	A = bb
	u = bc
S:
	d3 = m.G1
	if d3 == 0 {
		goto T
	}
	K = z
U:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
W:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	bi = A
	B = K
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	C = bi
aa:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	bu = C
	R = B
af:
	fP = m.G1
	if fP != 0 {
		goto ag
	}
	S = c + 40
ah:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	aE = S
aj:
	gm = m.G1
	if gm == 0 {
		goto ak
	}
al:
	aF = p
f:
	gp = m.G1
	if gp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bN
	r = bS
	aI = bO
	aJ = bP
	y = bQ
	s = bR
	goto p
a:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = l
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 24
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	d = bZ
	goto r
s:
	b1 = m.G0
	aK = b1 - 48
	m.G0 = aK
	c = aK
	D = base.B2i32(r&1 == 0)
	goto t
u:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(d == aL) != 0 {
		goto an
	}
	aM = D
ao:
	n = aM
	goto v
an:
	m.StepsLeft = b - 1
	b4 = Fn2657(m, r)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = e
		h = r
		i = D
		j = y
		k = s
		l = 0
		goto a
	}
	aM = b4
	goto ao
w:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	goto x
y:
	V = 0
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	o = e
aq:
	cf = m.G1
	if cf == 2 {
		goto ar
	}
	W = V
as:
	cm = m.G1
	if cm != 0 {
		goto at
	}
	X = base.B2i32(o == 0)
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	aO = X
	aP = V
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
ay:
	cp = m.G1
	aQ = 0
	if base.B2i32(cp == aQ)|base.B2i32(W == aQ) != 0 {
		goto az
	}
c:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(W == 1) != 0 {
		goto aB
	}
aC:
	cu = m.G1
	if cu == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = 1
	cF = m.G1
	if cF == aV {
		g = e
		h = r
		i = n
		j = y
		k = s
		l = aV
		goto a
	}
	Z = aU
	goto z
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	o = ce
	goto aq
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aS
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aT
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = o
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + aT
	aU = 0
	goto g
ar:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	W = cl
	goto as
at:
	X = V
	goto au
av:
	if X != 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = Y & 31
	if aN == 27 {
		goto b
	}
	if Y&2048 != 0 {
		goto b
	}
	aO = Y
	aP = base.B2i32(aN != 5)
	goto aw
ax:
	if aP != 0 {
		goto c
	}
	if aO&49152 == 0 {
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4019(m, o)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aS = 0
		goto h
	}
	goto c
aA:
	aU = o
	goto g
aB:
	m.StepsLeft = b - 1
	Fn1119(m, o)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ct = m.G1
	if ct == aR {
		aS = aR
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cH = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	f = cH
	goto B
C:
	aW = 0
	cJ = m.G1
	if cJ == 2 {
		goto aE
	}
	E = f
aF:
	cQ = m.G1
	if cQ == 2 {
		goto aG
	}
	F = aW
aH:
	cX = m.G1
	if cX != 0 {
		goto aI
	}
	aX = base.B2i32(E == 0)
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	G = E
aL:
	c1 = m.G1
	aZ = 0
	if base.B2i32(c1 == aZ)|base.B2i32(F == aZ) != 0 {
		goto aM
	}
aN:
	c3 = m.G1
	if c3 == 0 {
		goto aO
	}
	aa = G
aP:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(F == 1) != 0 {
		goto aQ
	}
aR:
	c6 = m.G1
	if c6 == 0 {
		goto aS
	}
	ab = aa
aT:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(F == 2) != 0 {
		goto aU
	}
aV:
	da = m.G1
	if da == 0 {
		goto aW
	}
i:
	dl = m.G1
	if dl == 1 {
		g = e
		h = f
		i = n
		j = y
		k = s
		l = 2
		goto a
	}
	goto D
aE:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	E = cP
	goto aF
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ac
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + a2
	goto i
aG:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	F = cW
	goto aH
aI:
	aX = aW
	goto aJ
aK:
	if aX != 0 {
		c0 = *(*int32)(unsafe.Add(a, _consts[28]))
		G = c0
		goto aL
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cZ = base.B2i32(aY < 0)
	if aY < 0 {
		aa = cZ
		goto aP
	}
	goto i
aM:
	a0 = 0
	m.StepsLeft = b - 1
	Fn1016(m, G, 16822976, a0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ac = G
		ad = a0
		goto d
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c5 = m.G1
	if c5 == a1 {
		ac = aa
		ad = a1
		goto d
	}
	goto aR
aS:
	c7 = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = c7
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1016(m, ab, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		ac = ab
		ad = 2
		goto d
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dn = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	H = base.B2i32(do&2 == 0)
	goto F
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 3) != 0 {
		goto aX
	}
	a4 = e
aY:
	a5 = a4
	goto H
aX:
	m.StepsLeft = b - 1
	dr = Fn1902(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = e
		h = f
		i = n
		j = H
		k = s
		l = 3
		goto a
	}
	a4 = dr
	goto aY
I:
	I = c + 40
	p = 1
	goto J
K:
	dv = m.G1
	if dv == 2 {
		goto aZ
	}
	af = f
	ag = 925
	ah = I
a0:
	dD = m.G1
	if dD == 2 {
		goto a1
	}
	a6 = 0
a2:
	dK = m.G1
	if dK == 0 {
		goto a3
	}
	J = af
a4:
	dM = m.G1
	a7 = 0
	if base.B2i32(dM == a7)|base.B2i32(a6 == a7) != 0 {
		goto a5
	}
	a9 = J
a6:
	dP = m.G1
	if dP == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dZ = m.G1
	if dZ == 1 {
		g = I
		h = f
		i = n
		j = p
		k = s
		l = 4
		goto a
	}
	aj = ba
	goto L
aZ:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = dA
	ag = dB
	ah = dC
	goto a0
a8:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = a8
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = J
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	ba = 0
	goto j
a1:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a6 = dJ
	goto a2
a3:
	dL = *(*int32)(unsafe.Add(a, uint32(af+8)))
	J = dL
	goto a4
a5:
	a8 = 0
	m.StepsLeft = b - 1
	dN = Fn4423(m, ag, ah, J, a8)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto a8
	}
	a9 = dN
	goto a6
a7:
	ba = a9
	goto j
M:
	ak = aj
	goto N
O:
	if ak != 0 {
		aF = p
		goto f
	}
	t = n & 4
	goto P
R:
	bd = *(*int32)(unsafe.Add(a, _consts[29]))
	A = bd
	u = bd - 2
	goto S
T:
	switch u {
	case 0, 4:
		goto a9
	default:
	case 25:
		bu = A
		R = z
		goto af
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	K = d5
	goto U
a9:
	d4 = base.B2i32(t == 0)
	if t == 0 {
		bi = d4
		B = z
		goto Y
	}
	aF = 0
	goto f
V:
	d7 = m.G1
	if d7 == 2 {
		goto ba
	}
	L = 16826247
	am = A
	an = K
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	ao = 0
bd:
	em = m.G1
	be = 0
	if base.B2i32(em == be)|base.B2i32(ao == be) != 0 {
		goto be
	}
	ap = L
bf:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ao == 1) != 0 {
		goto bg
	}
bh:
	er = m.G1
	if er == 0 {
		goto bi
	}
bj:
	eB = m.G1
	if eB == 1 {
		g = A
		h = K
		i = t
		j = p
		k = u
		l = 5
		goto a
	}
	goto W
ba:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(al)))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(al)+8))
	L = ec
	am = ed
	an = ee
	goto bb
k:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bh
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bj
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ao = el
	goto bd
be:
	m.StepsLeft = b - 1
	en = Fn1115(m, L, am, an)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bg = L
		bh = 0
		goto k
	}
	ap = en
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1138(m, ap)
	a = m.M
	b = m.StepsLeft
	bf = 1
	eq = m.G1
	if eq == bf {
		bg = ap
		bh = bf
		goto k
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bA = 100000
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA
	C = c + 8
	goto aa
ab:
	bj = 0
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	N = C
	bk = bj
	bC = 0
bl:
	eM = m.G1
	if eM == 2 {
		goto bm
	}
	bl = bj
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	as = N
	at = bk
	aH = bC
bp:
	eX = m.G1
	bm = 0
	if base.B2i32(eX == bm)|base.B2i32(bl == bm) != 0 {
		goto bq
	}
br:
	e0 = m.G1
	if e0 == 0 {
		goto bs
	}
l:
	fa = m.G1
	if fa == 1 {
		g = C
		h = B
		i = t
		j = p
		k = u
		l = 6
		goto a
	}
	goto ac
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	gz = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	N = eK
	bk = eL
	bC = gz
	goto bl
bt:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(au))) = as
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = aH
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	goto l
bm:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bl = eS
	goto bn
bo:
	eU = m.G0
	q = eU - 32
	m.G0 = q
	gA = *(*int64)(unsafe.Add(a, uint32(N)))
	U = 0
	m.StepsLeft = b - 1
	Fn6070(m, q, gA, U, 1000000000, U)
	a = m.M
	b = m.StepsLeft
	gB = *(*int64)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	Fn6070(m, q+16, gB, U, 1000, U)
	a = m.M
	b = m.StepsLeft
	aG = -1
	bD = *(*int64)(unsafe.Add(a, uint32(q)))
	gC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	bE = bD + gC
	if uint64(bE) < uint64(bD) {
		goto bu
	}
	bF = bE
bv:
	gD = *(*int64)(unsafe.Add(a, uint32(q)+24))
	if gD != 0 {
		goto bw
	}
	bG = bF
bx:
	gE = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if gE != 0 {
		goto by
	}
	bH = bG
bz:
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+28)))
	as = eW
	at = q
	aH = bH
	goto bp
bu:
	bF = aG
	goto bv
bw:
	bG = aG
	goto bx
by:
	bH = aG
	goto bz
bq:
	m.StepsLeft = b - 1
	eY = Fn4398(m, as, aH, 2)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bt
	}
	goto br
bs:
	m.G0 = at + 32
	goto l
ad:
	bn = 0
	fc = m.G1
	if fc == 2 {
		goto bA
	}
	O = B
bB:
	fj = m.G1
	if fj == 2 {
		goto bC
	}
	P = bn
bD:
	fq = m.G1
	if fq != 0 {
		goto bE
	}
	bo = base.B2i32(O == 0)
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	Q = O
bH:
	fu = m.G1
	bq = 0
	if base.B2i32(fu == bq)|base.B2i32(P == bq) != 0 {
		goto bI
	}
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
	av = Q
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	aw = av
bP:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
bR:
	fD = m.G1
	if fD == 0 {
		goto bS
	}
m:
	fO = m.G1
	if fO == 1 {
		g = C
		h = B
		i = t
		j = p
		k = u
		l = 7
		goto a
	}
	goto ae
bA:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	O = fi
	goto bB
e:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = ay
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + bt
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = ax
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + bt
	goto m
bC:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	P = fp
	goto bD
bE:
	bo = bn
	goto bF
bG:
	if bo != 0 {
		ft = *(*int32)(unsafe.Add(a, _consts[28]))
		Q = ft
		goto bH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O+8)))
	fs = base.B2i32(bp < 0)
	if bp < 0 {
		av = fs
		goto bL
	}
	goto m
bI:
	br = 0
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16822976, br)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		ax = Q
		ay = br
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	bs = 1
	fy = m.G1
	if fy == bs {
		ax = av
		ay = bs
		goto e
	}
	goto bN
bO:
	fA = *(*int32)(unsafe.Add(a, _consts[28]))
	aw = fA
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1016(m, aw, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ax = aw
		ay = 2
		goto e
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	S = bu
	goto ah
ai:
	fR = m.G1
	if fR == 2 {
		goto bT
	}
	aA = R
	aB = 925
	aC = S
bU:
	fZ = m.G1
	if fZ == 2 {
		goto bV
	}
	bv = 0
bW:
	f6 = m.G1
	if f6 == 0 {
		goto bX
	}
	T = aA
bY:
	f8 = m.G1
	bw = 0
	if base.B2i32(f8 == bw)|base.B2i32(bv == bw) != 0 {
		goto bZ
	}
	by = T
b0:
	gb = m.G1
	if gb == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gl = m.G1
	if gl == 1 {
		g = S
		h = R
		i = t
		j = p
		k = u
		l = 8
		goto a
	}
	aE = bz
	goto aj
bT:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(az)))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = fW
	aB = fX
	aC = fY
	goto bU
b2:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bx
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = T
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 12
	bz = 0
	goto n
bV:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bv = f5
	goto bW
bX:
	f7 = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	T = f7
	goto bY
bZ:
	bx = 0
	m.StepsLeft = b - 1
	f9 = Fn4423(m, aB, aC, T, bx)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto b2
	}
	by = f9
	goto b0
b1:
	bz = by
	goto n
ak:
	gn = base.B2i32(aE < 0)
	if aE < 0 {
		bb = gn
		z = R
		bc = u
		goto Q
	}
	goto al
am:
	m.G0 = c + 48
	m.StepsLeft = b
	return aF
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, f, u, g, D, E, F, G, H, I, J, aK, aL, aM, aN, aO int32
	var aP, aQ, v, aR, h, aS, K, aT, aU, w, aV, aW, L, aX, N, O int32
	var P, x, Q, R, aY, S, aZ, a0, T, l, n, i, o, j, k, y int32
	var a1, U, z, a2, V, a3, a4, A, a5, W, X, Y, p, q, Z, aa int32
	var B, a6, ab, r, s, a7, t, a8, ac, a9, ad, ba, ae, bb, bc, af int32
	var bd, ag, be, bf, bg, ah, bh, bi, bj, C, bk, ai, bl, bm, aj, bn int32
	var ak, al, bo, bp, am, an, ao, bq, ap, aq, ar, as, at, au, br, bs int32
	var bt, bu, bv, bw, d, bx, by, bz int32
	e = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	u = l1
	g = l2
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	v = e
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	l = D
	n = E
	i = F
	o = G
	j = H
	k = I
	y = J
i:
	a1 = m.G1
	if o != 0 {
		goto j
	}
	U = 1
k:
	z = 0
	a2 = m.G1
	if base.B2i32(a2 == z)|base.B2i32(v == z) != 0 {
		goto l
	}
	V = z
m:
	if V != 0 {
		goto n
	}
o:
	a4 = m.G1
	if a4 != 0 {
		goto p
	}
	A = base.B2i32(uint32(k) < 33)
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	W = A
	X = n
	Y = k
s:
	p = W
	q = X
	Z = o
	aa = j
	B = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	r = Z
	s = aa
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	t = s
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
z:
	ad = t
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
a:
	bb = m.G1
	if bb == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aA
	u = aJ
	g = aB
	D = aC
	E = aD
	F = aE
	G = aF
	H = aG
	I = aH
	J = aI
	goto e
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 40
	m.StepsLeft = b
	return
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	v = aQ
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(aS)
	K = h + 12
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aU = aT & 254
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aU)
	w = h + 456
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	L = 20
	aX = base.I32_div_u_s(aW, L)
	N = aV * aX
	O = *(*int32)(unsafe.Add(a, uint32(h+28)))
	P = O & 65535
	x = base.I32_div_u_s(P, L)
	Q = N + x
	R = Q & 31
	if R != 0 {
		goto E
	}
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	T = int32(uint32(a0^-1) >> (uint(x) % 32))
	l = T
	n = x
	i = h
	o = base.B2i32(T == 0)
	j = O
	k = Q
	y = w
	goto i
E:
	aY = base.I32_div_u_s(P, int32(640))
	S = w + aY<<2 + int32(uint32(N)>>3)&33554428
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(aZ) | int64(int32(-1)<<(uint(R)%32)))
	goto F
j:
	U = a1
	goto k
l:
	V = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn1603(m, f, j, l, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ap = l
		aq = n
		ar = o
		as = j
		at = k
		au = 0
		goto b
	}
	goto o
p:
	A = l
	goto q
r:
	if A != 0 {
		goto a
	}
	W = i + 460
	X = j + (32-n)*20
	Y = 1 - int32(uint32(k+31)>>5)
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	r = base.B2i32(ab == -1)
	s = ab
	goto v
w:
	if r != 0 {
		ad = s
		goto A
	}
	t = s ^ -1
	goto x
y:
	m.StepsLeft = b - 1
	Fn1603(m, f, q, t, g)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a9 = m.G1
	if a9 == ac {
		ap = p
		aq = q
		ar = r
		as = t
		at = B
		au = ac
		goto b
	}
	goto z
B:
	ae = B + 1
	if ae != 0 {
		p = p + 4
		q = q + 640
		Z = r
		aa = ad
		B = ae
		goto t
	}
	goto a
C:
	bc = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if bc == 0 {
		goto G
	}
H:
	af = i + 4
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ag = *(*int32)(unsafe.Add(a, uint32(g+8)))
	be = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bf = bd + (ag + be)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ah = bg + 20
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + bh
	bi = *(*int32)(unsafe.Add(a, uint32(f+460)))
	if bi == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+400)))
	if bj != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = *(*int32)(unsafe.Add(a, uint32(C+512)))
	ai = bk + 256
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(f+1164)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(int64(bl) | int64(int32(1)<<(uint(bm)%32)))
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if aj != 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(bn+140)))
	if ak != 0 {
		goto J
	}
	al = 24
	bo = *(*int32)(unsafe.Add(a, uint32(C+al)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+al)))
	am = bp
K:
	an = am
L:
	ao = an + 16
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bq | 4
c:
	goto D
G:
	base.MemoryCopy(m, y, i+868, int32(412))
	goto H
I:
	an = aj
	goto L
J:
	am = ak
	goto K
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, c, y, l, r, Q, aq, R, ar, as, S, T, bm, bn, bo int32
	var bp, bq, br, bs, s, bt, bu, at, au, z, g, t, bv, U, V, bw int32
	var av, aw, ax, ay, az, e, aA, j, n, W, bx, by, bz, k, X, bA int32
	var bB, aB, aC, A, h, bC, aD, aE, bD, bE, B, bF, bG, Y, u, v int32
	var bH, bI, C, w, bJ, Z, bK, bL, aF, bM, bN, aG, aH, aI, bO, bP int32
	var aa, aJ, ab, aK, ac, aL, aM, aN, o, p, q, bQ, aO, aP, aQ, ad int32
	var aR, aS, aT, bR, ae, af, ag, ah, ai, aj, bS, D, bT, bU, bV, bW int32
	var bX, bY, E, bZ, b0, b1, b2, F, ak, al, am, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, aU, aV, cb, cc, aW, cd, ce, cf, cg, ch, ci, cj, G int32
	var ck, cl, cm, aX, cn, an, co, aY, aZ, ao, a0, a1, a2, a3, cp, cq int32
	var ap, cr, cs, ct, a4, cu, a5, x, cv, H, I, J, K, L, N, O int32
	var P, cw, cx, cy, cz, cA, cB, f, cC, cD, cE int32
	i = 0
	a6 = m.G1
	if a6 == 2 {
		goto e
	}
	c = l0
	y = l1
	l = l2
	r = l3
	Q = i
	aq = i
	R = i
	ar = i
	as = i
	S = i
	T = i
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	s = i
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	z = aq
	g = ar
	t = as
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	av = Q
	aw = z
	ax = t
	ay = S
l:
	az = av
	e = aw
	aA = R
	j = ax
	n = ay
	W = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	k = az
	X = aA
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	A = X
	h = W
q:
	bC = m.G1
	aD = 0
	if base.B2i32(bC == aD)|base.B2i32(s == aD) != 0 {
		goto r
	}
	B = k
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	u = B
	v = A
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	C = u
	w = v
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	aF = C
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	aH = aF
	aI = w
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	aL = aH
	aM = aI
	aN = h
C:
	o = aL
	p = aM
	q = aN
a:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	aR = e
	aS = j
	aT = n
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	ae = o
	af = aR
	ag = p
	ah = aS
	ai = aT
	aj = q
G:
	bS = m.G1
	if bS != 0 {
		goto H
	}
	D = c + 12
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
	an = af
K:
	co = m.G1
	if co == 0 {
		x = an
		goto b
	}
	aY = D
	aZ = ae
	ao = an
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = aj
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	ap = aY
N:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(s == 3) != 0 {
		goto O
	}
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	a4 = ao
R:
	cu = m.G1
	if cu != 0 {
		goto S
	}
	a5 = 0
T:
	x = a5
b:
	cv = m.G1
	if cv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 44
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bb
	y = bl
	l = bc
	r = bd
	Q = be
	aq = bf
	R = bg
	ar = bh
	as = bi
	S = bj
	T = bk
	goto f
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = P
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = O
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 44
	m.StepsLeft = b
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	s = bs
	goto h
i:
	bu = m.G0
	at = bu - 16
	m.G0 = at
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	z = au & 32768
	g = at
	t = au
	goto j
k:
	if z != 0 {
		ae = Q
		af = z
		ag = R
		ah = t
		ai = S
		aj = T
		goto G
	}
	U = 0
	if t&983040 == U {
		x = U
		goto b
	}
	V = int32(uint32(t)>>20) & 15
	bw = base.B2i32(V == 0)
	if V == 0 {
		x = U
		goto b
	}
	av = bw
	aw = c + 16
	ax = c + 12
	ay = V
	goto l
n:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	k = bz
	X = base.B2i32(by != 255)
	goto o
p:
	if X == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aB = e + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aC
	A = aC
	h = aB
	goto q
V:
	bB = base.B2i32(k == 10)
	if k == 10 {
		o = k
		p = bB
		q = W
		goto a
	}
	goto W
r:
	aE = 0
	m.StepsLeft = b - 1
	bD = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, A, r, aE)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		H = c
		I = k
		J = e
		K = A
		L = j
		N = n
		O = h
		P = aE
		goto c
	}
	B = bD
	goto s
t:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = bG & 128
	if Y != 0 {
		aY = c
		aZ = B
		ao = e
		a0 = Y
		a1 = j
		a2 = n
		a3 = h
		goto L
	}
	u = B - 1
	v = Y
	goto u
v:
	switch u {
	case 0, 2:
		a4 = e
		goto R
	case 1:
		aH = u
		aI = v
		goto A
	case 3:
	default:
		o = u
		p = v
		q = h
		goto a
	}
	bI = base.B2i32(l == 0)
	if l == 0 {
		o = bI
		p = v
		q = h
		goto a
	}
	C = g + 12
	w = g + 8
	goto w
x:
	Z = 1
	m.StepsLeft = b - 1
	bK = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, w, r, Z)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == Z {
		H = c
		I = C
		J = e
		K = w
		L = j
		N = n
		O = h
		P = Z
		goto c
	}
	aF = bK
	goto y
z:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	o = aG
	p = w
	q = h
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	bP = 255
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bP)
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = 16
	ab = int32(uint32(aa)>>(uint(aJ)%32))&15 - 1
	aK = ab<<(uint(aJ)%32) | aa&-983041
	if ab != 0 {
		goto X
	}
	ac = aa & -16711681
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	aL = ac
	aM = ab
	aN = aK
	goto C
X:
	ac = aK
	goto Y
D:
	aO = 1
	aP = j + aO
	aQ = e + 8
	ad = n - aO
	if ad != 0 {
		az = o
		e = aQ
		aA = p
		j = aP
		n = ad
		W = q
		goto m
	}
	aR = aQ
	aS = aP
	aT = ad
	goto E
F:
	x = 0
	goto b
H:
	D = c
	goto I
J:
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	F = D
	ak = y
	al = l
	am = r
aa:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	aU = 0
ac:
	if base.B2i32(b3 == 0)|base.B2i32(aU == 0) != 0 {
		goto ad
	}
	aW = F
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		H = D
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = aj
		P = 2
		goto c
	}
	an = aX
	goto K
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bZ
	ak = b0
	al = b1
	am = b2
	goto aa
ag:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aX = 0
	goto d
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aU = ca
	goto ac
ad:
	aV = 1
	m.StepsLeft = b - 1
	cb = Fn3958(m, F, ak, al, am, aV)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aV {
		goto ag
	}
	aW = cb
	goto ae
af:
	aX = aW
	goto d
M:
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = cq
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 16818388, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		H = ap
		I = aZ
		J = ao
		K = a0
		L = a1
		N = a2
		O = a3
		P = 3
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a5 = a4
	goto T
U:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bb, bc, bd, be, bf, g, bg, bh, bi, bj, bk, bl, bm, D, U int32
	var e, V, as, E, h, bn, bo, bp, bq, br, bs, bt, f, bu, F, bv int32
	var at, au, av, bw, W, G, aw, ax, bx, by, H, v, I, X, bz, ay int32
	var az, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, bJ, Y, Z, aa, ab int32
	var aA, bK, bL, bM, bN, bO, bP, bQ, aB, bR, ac, aC, bS, aD, aE, ad int32
	var ae, bT, aF, J, aG, bU, bV, aH, bW, bX, bY, bZ, b0, b1, b2, x int32
	var b3, b4, b5, aI, b6, i, b7, b8, aJ, b9, af, ca, cb, aK, cc, ag int32
	var cd, d, y, aL, aM, ce, cf, aN, cg, K, L, t, ch, aO, ci, cj int32
	var ck, cl, cm, z, cn, co, cp, cq, cr, ah, ai, aj, ak, aP, cs, ct int32
	var cu, cv, cw, cx, cy, aQ, cz, al, aR, cA, aS, aT, am, an, cB, aU int32
	var N, aV, cC, cD, aW, cE, cF, cG, cH, cI, cJ, cK, A, cL, cM, cN int32
	var aX, cO, c, cP, O, cQ, P, cR, cS, cT, aY, cU, cV, aZ, a0, a1 int32
	var cW, cX, Q, cY, a2, a3, ao, cZ, c0, c1, a4, ap, c2, c3, a5, R int32
	var B, a6, aq, ar, c4, c5, j, c6, c7, c8, C, c9, da, S, a7, db int32
	var dc, dd, a8, a9, de, ba, T, df, k, l, n, o, p, q, r, dg int32
	var dh, di, dj, dk, dl, s, dm, dn, do int32
	u = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	D = l0
	U = l1
	e = l2
	V = u
	as = u
	E = u
	h = u
g:
	bn = m.G1
	if bn == 2 {
		goto h
	}
	f = u
i:
	bu = m.G1
	if bu != 0 {
		goto j
	}
	F = base.B2i32(D == 0)
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	H = D
	v = U
	I = V
	X = F
m:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(f == ay) != 0 {
		goto n
	}
	i = X
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	af = H
q:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	ag = af
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	d = ag
	y = v
	aL = I
	aM = i
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	K = aL
	L = aM
	t = E
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	c = L
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	O = K
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	P = O
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	aY = P
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	a0 = aY
G:
	a1 = a0
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	Q = a1
J:
	cY = m.G1
	if cY == 0 {
		goto K
	}
	ao = Q
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	a4 = ao
N:
	ap = a4
c:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	a5 = ap
P:
	R = d
	B = y
	a6 = a5
	aq = t
	ar = h
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	j = a6
S:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	C = aq
U:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto V
	}
	S = base.B2i32(C == 10)
W:
	if S != 0 {
		goto X
	}
	a7 = 1
Y:
	if a7 != 0 {
		goto Z
	}
	a9 = j
aa:
	de = m.G1
	if de == 0 {
		goto ab
	}
ac:
	T = c
b:
	df = m.G1
	if df == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = bg
	U = bm
	e = bh
	V = bi
	as = bj
	E = bk
	h = bl
	goto g
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = r
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 28
	m.StepsLeft = b
	return 0
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto i
j:
	F = as
	goto k
l:
	if F == 0 {
		goto ae
	}
	aw = V
	ax = F
af:
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	H = by
	v = bx
	I = aw
	X = ax
	goto m
ae:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at&32768 == 0 {
		goto ag
	}
	av = e + 24
	bw = *(*int32)(unsafe.Add(a, uint32(av)))
	W = av
	G = bw
ah:
	if G != 0 {
		d = D
		y = U
		aL = G
		aM = W
		goto u
	}
	aw = G
	ax = W
	goto af
ag:
	au = int32(uint32(at) >> 16)
	W = au
	G = au & 15
	goto ah
n:
	az = 0
	bA = m.G1
	if bA == 2 {
		goto ai
	}
	Y = H
	Z = v
	aa = 8
	ab = 48
	aA = az
aj:
	bK = m.G1
	if bK == 2 {
		goto ak
	}
	aB = az
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
	ad = Y
	ae = aA
an:
	bT = m.G1
	aF = 0
	if base.B2i32(bT == aF)|base.B2i32(aB == aF) != 0 {
		goto ao
	}
	aH = ad
ap:
	bW = m.G1
	if bW == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		k = H
		l = v
		n = I
		o = X
		p = E
		q = h
		r = 0
		goto a
	}
	i = aI
	goto o
ai:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Y = bF
	Z = bG
	aa = bH
	ab = bI
	aA = bJ
	goto aj
ar:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ae
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	aI = 0
	goto d
ak:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aB = bQ
	goto al
am:
	ac = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if ac != 0 {
		goto as
	}
	aD = ac
	aE = 0
at:
	ad = aD
	ae = aE
	goto an
as:
	aC = ac + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = bS
	goto at
ao:
	J = 0
	aG = 1
	m.StepsLeft = b - 1
	bU = Fn1438(m, ae, Z, aa, J, J, J, aG, ab)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aG {
		goto ar
	}
	aH = bU
	goto ap
aq:
	aI = aH
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b8&128 == 0 {
		T = i
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	b9 = base.B2i32(aJ != 17111232)
	if aJ != 17111232 {
		T = i
		goto b
	}
	af = b9
	goto q
r:
	m.StepsLeft = b - 1
	cb = Fn1679(m, i)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cc = m.G1
	if cc == aK {
		k = af
		l = v
		n = I
		o = i
		p = E
		q = h
		r = aK
		goto a
	}
	ag = cb
	goto s
t:
	m.StepsLeft = b
	return ag
v:
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	if 4 < uint32(d) {
		goto au
	}
	aN = 48
av:
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	K = cg
	L = cf
	t = aN
	goto w
au:
	aN = 44
	goto av
x:
	aO = 0
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	ah = L
	ai = K
	aj = 8
	ak = t
	aP = aO
ax:
	cs = m.G1
	if cs == 2 {
		goto ay
	}
	aQ = aO
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	am = ah
	an = aP
aB:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aQ == aU) != 0 {
		goto aC
	}
	aW = am
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		k = d
		l = y
		n = K
		o = L
		p = t
		q = h
		r = 2
		goto a
	}
	c = aX
	goto y
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ah = cn
	ai = co
	aj = cp
	ak = cq
	aP = cr
	goto ax
aF:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = N
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = an
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	aX = 0
	goto e
ay:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aQ = cy
	goto az
aA:
	al = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if al != 0 {
		goto aG
	}
	aS = al
	aT = 0
aH:
	am = aS
	an = aT
	goto aB
aG:
	aR = al + 12
	cA = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = aR
	aT = cA
	goto aH
aC:
	N = 0
	aV = 1
	m.StepsLeft = b - 1
	cC = Fn1438(m, an, ai, aj, N, N, N, aV, ak)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aV {
		goto aF
	}
	aW = cC
	goto aD
aE:
	aX = aW
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	O = base.B2i32(uint32(d) < 5)
	goto A
B:
	if O != 0 {
		a1 = O
		goto H
	}
	P = c + 12
	goto C
D:
	m.StepsLeft = b - 1
	cS = Fn3934(m, P, 17111240, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		k = d
		l = y
		n = P
		o = c
		p = t
		q = h
		r = 3
		goto a
	}
	aY = cS
	goto E
F:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cV | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto G
I:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	Q = base.B2i32(cX&128 == 0)
	goto J
K:
	if Q != 0 {
		ap = Q
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a3 = base.B2i32(a2 != 17111232)
	if a2 != 17111232 {
		ap = a3
		goto c
	}
	ao = a3
	goto L
M:
	m.StepsLeft = b - 1
	c0 = Fn1679(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = d
		l = y
		n = ao
		o = c
		p = t
		q = h
		r = 4
		goto a
	}
	a4 = c0
	goto N
O:
	c3 = base.B2i32(d <= 0)
	if d <= 0 {
		T = c
		goto b
	}
	a5 = c3
	goto P
R:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	j = c5
	goto S
T:
	m.StepsLeft = b - 1
	c7 = Fn1648(m, e, j, 10)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = R
		l = B
		n = j
		o = c
		p = aq
		q = ar
		r = 5
		goto a
	}
	C = c7
	goto U
V:
	S = ar
	goto W
X:
	a7 = c9
	goto Y
Z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 6) != 0 {
		goto aI
	}
	a8 = j
aJ:
	a9 = a8
	goto aa
aI:
	m.StepsLeft = b - 1
	dc = Fn1661(m, c, j, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = R
		l = B
		n = j
		o = c
		p = C
		q = S
		r = 6
		goto a
	}
	a8 = dc
	goto aJ
ab:
	ba = R - 1
	if ba != 0 {
		R = ba
		B = B + 4
		a6 = a9
		aq = C
		ar = S
		goto Q
	}
	goto ac
ad:
	m.StepsLeft = b
	return T
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bb, bc, bd, be, bf, r, bg, bh, bi, bj, bk, s, t, c, ao int32
	var ap, bl, bm, bn, bo, bp, bq, br, e, bs, bt, aq, o, u, bu, D int32
	var bv, ar, v, E, bw, bx, as, by, bz, at, l, bA, au, F, d, bB int32
	var bC, av, G, bD, aw, bE, bF, bG, bH, bI, ax, bJ, bK, H, ay, bL int32
	var bM, bN, bO, bP, bQ, bR, az, bS, bT, Z, bU, aA, bV, bW, aB, bX int32
	var bY, bZ, b0, b1, b2, b3, aC, b4, b5, b6, aD, aE, b7, w, b8, b9 int32
	var ca, aa, cb, cc, aF, I, cd, aG, ce, cf, cg, ch, ci, aH, cj, ck int32
	var J, aI, cl, cm, cn, co, cp, cq, cr, aJ, cs, ct, ab, cu, aK, cv int32
	var cw, aL, cx, cy, cz, cA, cB, cC, cD, aM, cE, cF, cG, aN, cH, f int32
	var cI, cJ, cK, aO, K, L, cL, aP, cM, N, x, cN, cO, cP, cQ, cR int32
	var cS, O, cT, cU, cV, cW, P, ac, ad, ae, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, aQ, aR, c5, c6, aS, c7, c8, c9, da, db, dc, dd, Q, de int32
	var df, dg, aT, dh, af, di, ag, p, dj, dk, y, dl, ah, dm, dn, do int32
	var dp, dq, R, dr, ds, dt, du, ai, aj, ak, al, dv, dw, dx, dy, dz int32
	var dA, dB, dC, aU, aV, dD, dE, dF, dG, dH, dI, dJ, dK, dL, S, dM int32
	var dN, dO, dP, dQ, aW, T, n, U, dR, aX, dS, aY, V, dT, aZ, dU int32
	var dV, dW, dX, dY, a0, dZ, d0, W, a1, d1, d2, d3, d4, d5, d6, d7 int32
	var a2, d8, d9, am, ea, a3, eb, ec, a4, ed, ee, ef, eg, eh, ei, ej int32
	var a5, ek, el, em, a6, en, X, eo, ep, q, z, A, B, eq, an, a7 int32
	var a8, a9, er, ba, es, et, g, h, i, j, k, eu, ev, ew, ex, ey int32
	var ez, C, eA, eB, eC int32
	_ = dD
	Y = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	s = l0
	t = l1
	c = l2
	ao = Y
	ap = Y
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = Y
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	o = ao
	u = ap
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	D = s
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	v = D
	E = t
q:
	bw = m.G1
	if bw|E == 0 {
		l = v >> 1
		goto r
	}
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(e == as) != 0 {
		goto s
	}
	at = E
t:
	l = at
r:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	F = v
	d = o
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	G = F
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	w = G
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		q = w
		z = l
		A = c
		B = d
		goto b
	}
	aa = w
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	I = aa
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	f = I
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	K = l
	L = c
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	N = K
	x = L
M:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	af = N
O:
	di = m.G1
	if di == 0 {
		q = f
		z = af
		A = x
		B = d
		goto b
	}
	ag = af
	p = x
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	y = ag
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	dQ = m.G1
	if dQ == 0 {
		q = f
		z = y
		A = p
		B = d
		goto b
	}
	aW = f
	T = y
	n = p
	U = d
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	V = aW
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	X = V
Y:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
aa:
	q = X
	z = T
	A = n
	B = U
b:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
	an = q
	a7 = z
	a8 = A
	a9 = B
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	et = m.G1
	if et == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bg
	t = bk
	c = bh
	ao = bi
	ap = bj
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto k
l:
	bt = m.G0
	aq = bt - 16
	m.G0 = aq
	o = base.B2i32(2 <= uint32(s))
	u = aq
	goto m
n:
	if o != 0 {
		an = s
		a7 = t
		a8 = c
		a9 = o
		goto ac
	}
	D = base.B2i32(s == 0)
	goto o
p:
	if D != 0 {
		aW = D
		T = t
		n = c
		U = o
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ar
	E = base.B2i32(ar&1 == 0)
	goto q
s:
	m.StepsLeft = b - 1
	by = Fn2657(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = v
		h = E
		i = c
		j = o
		k = 0
		goto a
	}
	at = by
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	F = au & 32768
	d = au
	goto v
w:
	if l != 0 {
		aa = F
		goto C
	}
	if F != 0 {
		goto ag
	}
	av = int32(uint32(d)>>16) & 15
ah:
	G = av
	goto x
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(c+24)))
	av = bC
	goto ah
y:
	aw = 0
	bE = m.G1
	if bE == 2 {
		goto ai
	}
	H = G
	ay = aw
aj:
	bL = m.G1
	if bL == 2 {
		goto ak
	}
	az = aw
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	Z = ay
an:
	bU = m.G1
	aA = 0
	if base.B2i32(bU == aA)|base.B2i32(az == aA) != 0 {
		goto ao
	}
	aB = H
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b7 = m.G1
	if b7 == aE {
		g = G
		h = l
		i = c
		j = d
		k = aE
		goto a
	}
	w = aD
	goto z
ai:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	H = bJ
	ay = bK
	goto aj
ar:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aD = 0
	goto c
ak:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	az = bR
	goto al
am:
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = bT
	goto an
ao:
	m.StepsLeft = b - 1
	bV = Fn169(m, Z, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ar
	}
	aB = bV
	goto ap
aq:
	aD = aB
	goto c
A:
	m.StepsLeft = b - 1
	Fn1626(m, c, 1133, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		g = w
		h = l
		i = c
		j = d
		k = 2
		goto a
	}
	goto B
D:
	if aa != 0 {
		goto as
	}
	aF = int32(uint32(d)>>16) & 15
at:
	I = aF << 1
	goto E
as:
	cc = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aF = cc
	goto at
F:
	aG = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	J = I
	aI = aG
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	aJ = aG
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	ab = aI
az:
	cu = m.G1
	aK = 0
	if base.B2i32(cu == aK)|base.B2i32(aJ == aK) != 0 {
		goto aA
	}
	aL = J
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		g = I
		h = l
		i = c
		j = d
		k = 3
		goto a
	}
	f = aN
	goto G
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	J = cj
	aI = ck
	goto av
aD:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = J
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	aN = 0
	goto d
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ax
ay:
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = ct
	goto az
aA:
	m.StepsLeft = b - 1
	cv = Fn169(m, ab, J)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aD
	}
	aL = cv
	goto aB
aC:
	aN = aL
	goto d
H:
	m.StepsLeft = b - 1
	Fn1626(m, c, 1145, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = f
		h = l
		i = c
		j = d
		k = 4
		goto a
	}
	goto I
J:
	aO = l - 1
	K = base.B2i32(aO <= 0)
	L = aO
	goto K
L:
	if K != 0 {
		ag = K
		p = L
		goto P
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L<<(uint(aP)%32) | aP
	cM = *(*int32)(unsafe.Add(a, _consts[33]))
	N = cM
	x = u + 12
	goto M
N:
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	P = f
	ac = N
	ad = 1
	ae = x
aF:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto aG
	}
	aQ = 0
aH:
	if base.B2i32(cX == 0)|base.B2i32(aQ == 0) != 0 {
		goto aI
	}
	aS = P
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		g = f
		h = N
		i = x
		j = d
		k = 5
		goto a
	}
	af = aT
	goto O
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cT
	ac = cU
	ad = cV
	ae = cW
	goto aF
aL:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aT = 0
	goto e
aG:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aQ = c4
	goto aH
aI:
	aR = 1
	m.StepsLeft = b - 1
	c5 = Fn4948(m, P, ac, ad, ae, aR)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aR {
		goto aL
	}
	aS = c5
	goto aJ
aK:
	aT = aS
	goto e
Q:
	if 0 <= p {
		q = f
		z = ag
		A = p
		B = d
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[33]))
	y = dk
	goto R
S:
	ah = 0
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	ai = f
	aj = y
	ak = ah
	al = ah
aN:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	aU = ah
aP:
	if base.B2i32(dv == 0)|base.B2i32(aU == 0) != 0 {
		goto aQ
	}
aR:
	dF = m.G1
	if dF == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dP = m.G1
	if dP == 1 {
		g = f
		h = y
		i = p
		j = d
		k = 6
		goto a
	}
	goto T
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ai = dr
	aj = ds
	ak = dt
	al = du
	goto aN
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto f
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aU = dC
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	dD = Fn4948(m, ai, aj, ak, al, aV)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aV {
		goto aS
	}
	goto aR
V:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if aX&32768 == 0 {
		goto aT
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n+24)))
	aY = dS
aU:
	V = aY << 1
	goto W
aT:
	aY = int32(uint32(aX)>>16) & 15
	goto aU
X:
	aZ = 0
	dU = m.G1
	if dU == 2 {
		goto aV
	}
	W = V
	a1 = aZ
aW:
	d1 = m.G1
	if d1 == 2 {
		goto aX
	}
	a2 = aZ
aY:
	d8 = m.G1
	if d8 == 0 {
		goto aZ
	}
	am = a1
a0:
	ea = m.G1
	a3 = 0
	if base.B2i32(ea == a3)|base.B2i32(a2 == a3) != 0 {
		goto a1
	}
	a4 = W
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		g = V
		h = T
		i = n
		j = U
		k = 7
		goto a
	}
	X = a6
	goto Y
aV:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	W = dZ
	a1 = d0
	goto aW
a4:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = am
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	a6 = 0
	goto g
aX:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	a2 = d7
	goto aY
aZ:
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	am = d9
	goto a0
a1:
	m.StepsLeft = b - 1
	eb = Fn169(m, am, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a4
	}
	a4 = eb
	goto a2
a3:
	a6 = a4
	goto g
Z:
	m.StepsLeft = b - 1
	Fn1626(m, n, 1145, X)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = X
		h = T
		i = n
		j = U
		k = 8
		goto a
	}
	goto aa
ab:
	m.G0 = u + 16
	m.StepsLeft = b
	return q
ad:
	ba = 1
	m.StepsLeft = b - 1
	Fn4903(m, an, 0, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == ba {
		g = an
		h = a7
		i = a8
		j = a9
		k = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, a8, a9, ba, bb, bc, h, bd, be, bf, bg, bh, bi, bj, e, d int32
	var b, f, ao, l, ap, bk, bl, bm, bn, bo, bp, bq, i, br, bs, aq int32
	var C, g, bt, ar, bu, as, D, bv, bw, bx, by, bz, bA, bB, at, bC int32
	var bD, bE, bF, bG, bH, bI, au, bJ, av, aw, ax, ay, bK, az, aA, E int32
	var F, bL, bM, bN, aB, bO, bP, aC, bQ, bR, aD, aE, bS, bT, bU, bV int32
	var bW, bX, bY, aF, bZ, b0, b1, b2, b3, b4, b5, b6, G, b7, b8, aG int32
	var H, b9, S, ca, cb, T, cc, U, V, cd, aH, ce, n, x, cf, aI int32
	var cg, W, ch, ci, cj, ck, cl, aJ, cm, cn, aK, X, co, cp, cq, cr int32
	var cs, ct, cu, aL, cv, cw, Y, cx, aM, cy, cz, I, cA, aN, cB, cC int32
	var Z, aa, cD, cE, cF, cG, cH, cI, aO, cJ, cK, cL, aP, cM, y, cN int32
	var cO, cP, cQ, cR, cS, cT, aQ, cU, cV, z, ab, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, aR, c4, c5, c6, c7, aS, c8, c9, da, db, dc, dd, aT int32
	var de, df, dg, dh, ac, di, dj, aU, J, dk, dl, aV, aW, K, A, L int32
	var dm, N, dn, do, dp, dq, dr, ds, ad, dt, du, dv, O, ae, af, dw int32
	var dx, dy, dz, dA, dB, dC, ag, dD, aX, aY, dE, dF, P, dG, dH, aZ int32
	var dI, a0, dJ, a1, a2, dK, dL, dM, dN, dO, dP, ah, dQ, dR, dS, a3 int32
	var dT, ai, dU, a4, aj, dV, Q, dW, dX, dY, ak, dZ, al, o, j, p int32
	var d0, a5, am, d1, a6, a7, an, d2, d3, R, d4, q, r, s, t, u int32
	var v, w, d5, d6, d7, d8, d9, ea, k, eb, ec, ed int32
	_, _ = bS, c4
	B = 0
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	e = l0
	d = l1
	b = l2
	f = l3
	ao = B
	l = B
	ap = B
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	i = B
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	C = ao
	g = ap
o:
	bt = m.G1
	if C != 0 {
		goto p
	}
	ar = 1
q:
	if ar == 0 {
		R = d
		goto b
	}
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(i == as) != 0 {
		goto r
	}
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	G = C
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	H = G
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	T = l
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
A:
	U = H
	V = T
d:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	n = U
	x = V
C:
	cf = m.G1
	if x != 0 {
		goto D
	}
	aI = 1
E:
	if aI != 0 {
		goto F
	}
	ac = x
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	K = e
	A = b
	L = f
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	N = K
K:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	ai = d
M:
	dU = m.G1
	if dU == 0 {
		R = ai
		goto b
	}
	a4 = N
	aj = ai
N:
	dV = m.G1
	if dV != 0 {
		goto O
	}
	Q = g + 4
P:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	ak = aj
R:
	dZ = m.G1
	if dZ == 0 {
		R = ak
		goto b
	}
	al = Q
	o = ak
	j = A
	p = L
e:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
T:
	R = o
b:
	d4 = m.G1
	if d4 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bd
	d = bj
	b = be
	f = bf
	ao = bg
	l = bh
	ap = bi
	goto k
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = w
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = g
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 28
	m.StepsLeft = c
	return 0
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto m
n:
	bs = m.G0
	aq = bs - 16
	m.G0 = aq
	C = base.B2i32(d <= 0)
	g = aq
	goto o
p:
	ar = bt
	goto q
r:
	D = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	at = D
W:
	bC = m.G1
	if bC == 2 {
		goto X
	}
	au = D
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	aA = D
	E = at
	F = D
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
ac:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(au == aD) != 0 {
		goto ad
	}
c:
	b4 = m.G1
	if b4 == 1 {
		q = e
		r = d
		s = b
		t = f
		u = C
		v = l
		w = 0
		goto a
	}
	goto s
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	at = bB
	goto W
ae:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aF
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = E
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aF
	goto c
X:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto Y
Z:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+72)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&8192 != 0 {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	az = bK
ag:
	aA = az
	E = aw
	F = av
	goto aa
af:
	az = int32(uint32(ay)>>15) & 127
	goto ag
ab:
	if aA == 0 {
		goto ah
	}
	aB = E + 52
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bP = bO & 191
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bP)
	aC = F + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ | 2
ai:
	goto ac
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(F+20)))
	if bM&(bN^-1) != 0 {
		goto ai
	}
	goto c
ad:
	aE = 1
	m.StepsLeft = c - 1
	bS = Fn4380(m, E, aE)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == aE {
		goto ae
	}
	goto c
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	G = b6
	goto u
v:
	if G != 0 {
		U = G
		V = l
		goto d
	}
	if f == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
	H = b + 32
	goto w
aj:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aG = b8 & 8
	if aG != 0 {
		U = aG
		V = l
		goto d
	}
	goto ak
x:
	S = 1
	m.StepsLeft = c - 1
	ca = Fn1544(m, 8192, S)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == S {
		q = e
		r = d
		s = b
		t = f
		u = H
		v = l
		w = S
		goto a
	}
	T = ca
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(H))) = T
	goto A
B:
	aH = b + 124
	ce = *(*int32)(unsafe.Add(a, uint32(aH)))
	n = aH
	x = base.B2i32(ce != 2)
	goto C
D:
	aI = cf
	goto E
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto al
	}
	y = x
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
ao:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto ap
	}
aq:
	ac = y
	goto G
al:
	W = 0
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	aK = W
	X = W
as:
	co = m.G1
	if co == 2 {
		goto at
	}
	aL = W
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	Y = aK
aw:
	cx = m.G1
	aM = 0
	if base.B2i32(cx == aM)|base.B2i32(aL == aM) != 0 {
		goto ax
	}
	I = X
ay:
	cA = m.G1
	if cA == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		q = e
		r = d
		s = b
		t = f
		u = n
		v = x
		w = 2
		goto a
	}
	y = aP
	goto am
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = cm
	X = cn
	goto as
aA:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aP = 0
	goto f
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aL = cu
	goto au
av:
	cw = *(*int32)(unsafe.Add(a, _consts[34]))
	Y = cw
	goto aw
ax:
	m.StepsLeft = c - 1
	cy = Fn1447(m, Y, 20, 17208608)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aA
	}
	I = cy
	goto ay
az:
	aN = I + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(I+12))))
	if cB&2 == 0 {
		goto aB
	}
	Z = aN
aC:
	aa = Z + 12
	*(*int32)(unsafe.Add(a, uint32(Z+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = aa
	aP = I
	goto f
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(aN)))
	Z = cC
	goto aC
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	goto ao
ap:
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	z = y
	ab = 1
aE:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	aR = 0
aG:
	if base.B2i32(cW == 0)|base.B2i32(aR == 0) != 0 {
		goto aH
	}
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
g:
	dh = m.G1
	if dh == 1 {
		q = e
		r = d
		s = b
		t = f
		u = n
		v = y
		w = 3
		goto a
	}
	goto aq
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	z = cU
	ab = cV
	goto aE
aK:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = z
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ab
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	goto g
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aR = c3
	goto aG
aH:
	m.StepsLeft = c - 1
	c4 = Fn1043(m, z, 17208608)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aK
	}
	goto aI
aJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab != 0 {
		goto aL
	}
	aS = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(z))) = c7&-8193 | aS
	goto g
aL:
	aS = 8192
	goto aM
H:
	if f == 0 {
		goto aN
	}
aO:
	J = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if J == 0 {
		al = e
		o = d
		j = b
		p = J
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+44)))
	dl = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if dl+d < dk {
		al = e
		o = d
		j = b
		p = J
		goto e
	}
	aV = J
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	aW = *(*int32)(unsafe.Add(a, uint32(b+124)))
	K = base.B2i32(aW == 2)
	A = aW
	L = aV
	goto I
aN:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aU = dj & 24
	if aU != 0 {
		aV = aU
		goto aP
	}
	goto aO
J:
	if K != 0 {
		a4 = K
		aj = d
		goto N
	}
	N = g + 4
	goto K
L:
	do = m.G1
	if do == 2 {
		goto aQ
	}
	O = A
	ae = 1208
	af = N
aR:
	dw = m.G1
	if dw == 2 {
		goto aS
	}
	ag = 0
aT:
	dD = m.G1
	aX = 0
	if base.B2i32(dD == aX)|base.B2i32(ag == aX) != 0 {
		goto aU
	}
	P = O
aV:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(ag == 1) != 0 {
		goto aW
	}
	a0 = P
aX:
	dJ = m.G1
	if dJ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		q = N
		r = d
		s = A
		t = L
		u = n
		v = ac
		w = 4
		goto a
	}
	ai = a3
	goto M
aQ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	du = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	O = dt
	ae = du
	af = dv
	goto aR
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = a2
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	a3 = 0
	goto h
aS:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ag = dC
	goto aT
aU:
	aY = 1
	m.StepsLeft = c - 1
	dE = Fn4387(m, O, aY)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == aY {
		a1 = O
		a2 = 0
		goto i
	}
	P = dE
	goto aV
aW:
	m.StepsLeft = c - 1
	dH = Fn1161(m, ae, af, 2542, P)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	dI = m.G1
	if dI == aZ {
		a1 = P
		a2 = aZ
		goto i
	}
	a0 = dH
	goto aX
aY:
	a3 = a0
	goto h
O:
	Q = a4
	goto P
Q:
	m.StepsLeft = c - 1
	dX = Fn1899(m, Q)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = Q
		r = aj
		s = A
		t = L
		u = n
		v = ac
		w = 5
		goto a
	}
	ak = dX
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if a5 != 0 {
		goto aZ
	}
	a7 = p
a0:
	an = j + 40
	if o != 0 {
		goto a1
	}
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = o + d3
	goto T
aZ:
	am = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if am != 0 {
		goto a3
	}
	a6 = p
a4:
	*(*int32)(unsafe.Add(a, uint32(j+36))) = 0
	a7 = a6
	goto a0
a3:
	if am != 0 {
		goto a5
	}
a6:
	d1 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	a6 = d1
	goto a4
a5:
	base.MemoryCopy(m, p, p+a5, am)
	goto a6
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(an)))
	base.MemoryCopy(m, d2+a7, al, o)
	goto a2
U:
	m.G0 = g + 16
	m.StepsLeft = c
	return R
}
func Fn1899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a9, ba, bb, bc, bd, k, be, bf, bg, bh, bi, bj, bk, bl, c int32
	var am, S, T, an, ao, U, V, bm, bn, bo, bp, bq, br, bs, o, bt int32
	var bu, ap, aq, bv, ar, A, l, bw, as, at, bx, au, av, B, C, D int32
	var d, g, E, by, aw, ax, ay, p, F, G, e, bz, bA, az, bB, aA int32
	var W, q, bC, aB, bD, bE, i, bF, bG, X, aC, bH, aD, aE, Y, H int32
	var Z, aa, bI, bJ, aF, bK, aG, f, h, ab, bL, bM, aH, bN, bO, bP int32
	var I, z, bQ, bR, bS, ac, bT, J, ad, aI, aJ, K, L, bU, N, bV int32
	var bW, bX, bY, bZ, b0, b1, aK, b2, b3, b4, b5, b6, b7, b8, aL, b9 int32
	var aM, aN, aO, aP, ca, aQ, aR, O, P, cb, cc, cd, aS, ce, cf, aT int32
	var cg, ch, aU, aV, ci, cj, ck, cl, cm, cn, co, aW, cp, cq, cr, cs int32
	var ct, cu, cv, cw, Q, cx, cy, cz, ae, aX, aY, cA, aZ, cB, a0, a1 int32
	var af, ag, ah, ai, aj, ak, R, cC, a2, a3, a4, a5, a6, a7, a8, cD int32
	var cE, al, cF, cG, cH, r, s, t, u, v, w, x, y, cI, cJ, cK int32
	var cL, cM, cN, n, cO, cP, cQ int32
	_ = ci
	j = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	c = l0
	am = j
	S = j
	T = j
	an = j
	ao = j
	U = j
	V = j
g:
	bm = m.G1
	if bm == 2 {
		goto h
	}
	o = j
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	ar = am
	A = an
	l = ao
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	au = ar
	av = U
m:
	B = au
	C = S
	D = T
	d = A
	g = av
	E = V
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto n
	}
	p = B
	F = C
	G = D
	e = E
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	W = F
	q = G
q:
	bC = m.G1
	aB = 0
	if base.B2i32(bC == aB)|base.B2i32(o == aB) != 0 {
		goto r
	}
	i = p
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	H = i
	Z = W
	aa = q
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	aG = H
w:
	f = aG
	h = Z
	ab = aa
d:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	I = f
	z = ab
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	ac = I
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	K = ac
	L = z
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	Q = c
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
I:
	cz = m.G1
	if cz == 0 {
		goto J
	}
	ae = Q
	aX = K
	aY = L
K:
	cA = m.G1
	if cA != 0 {
		goto L
	}
	aZ = ae + 8
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
M:
	af = a0
	ag = h
	ah = aY
	ai = d
	aj = g
	ak = e
	R = a1
e:
	cC = m.G1
	if cC == 0 {
		goto N
	}
	a2 = af
	a3 = R
	a4 = ag
	a5 = ah
	a6 = ai
	a7 = aj
	a8 = ak
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	al = a2
Q:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = be
	am = bl
	S = bg
	T = bf
	an = bh
	ao = bi
	U = bj
	V = bk
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 32
	m.StepsLeft = b
	return 0
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto i
j:
	bu = m.G0
	ap = bu - 16
	m.G0 = ap
	aq = c + 8
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = aq
	A = bv
	l = ap
	goto k
l:
	as = 0
	if A == as {
		af = c
		ag = S
		ah = T
		ai = A
		aj = U
		ak = V
		R = as
		goto e
	}
	at = c + 4
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	au = at
	av = bx
	goto m
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw + 40
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = aw
	F = base.B2i32(ay == 0)
	G = ay
	e = ax
	goto o
p:
	if F != 0 {
		H = p
		Z = F
		aa = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	bA = *(*int32)(unsafe.Add(a, uint32(p+32)))
	az = p + 36
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bA + bB
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	W = aA
	q = az
	goto q
r:
	m.StepsLeft = b - 1
	bD = Fn2146(m, p, l, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = c
		s = p
		t = W
		u = q
		v = d
		w = g
		x = e
		y = 0
		goto a
	}
	i = bD
	goto s
t:
	bG = base.B2i32(i < 0)
	if i < 0 {
		f = i
		h = bG
		ab = q
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X <= i {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = 0
	aE = X - i
	Y = bH + i
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	f = aD
	h = Y
	ab = q
	goto d
U:
	aC = 0
	aD = i - X
	aE = aC
	Y = aC
	goto V
v:
	m.StepsLeft = b - 1
	bJ = Fn2124(m, H, g, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bK = m.G1
	if bK == aF {
		r = c
		s = H
		t = Z
		u = aa
		v = d
		w = g
		x = e
		y = aF
		goto a
	}
	aG = bJ
	goto w
x:
	bM = base.B2i32(f == 0)
	if f == 0 {
		B = f
		C = h
		D = bM
		E = e
		goto b
	}
	if !(0 < f) {
		bN = *(*int32)(unsafe.Add(a, uint32(c)))
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		bP = *(*int32)(unsafe.Add(a, _consts[29]))
		I = bP
		z = bO
		goto y
	}
	aH = base.B2i32(f == d)
	if f == d {
		ae = c
		aX = f
		aY = aH
		goto K
	}
	B = f
	C = h
	D = aH
	d = d - f
	g = f + g
	E = e
	goto b
z:
	m.StepsLeft = b - 1
	bR = Fn1891(m, I, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		r = c
		s = I
		t = h
		u = z
		v = d
		w = g
		x = e
		y = 2
		goto a
	}
	ac = bR
	goto A
B:
	if ac == 0 {
		af = c
		ag = h
		ah = z
		ai = d
		aj = g
		ak = e
		R = -1
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(J == 0)
	if J == 0 {
		a2 = c
		a3 = J
		a4 = h
		a5 = ad
		a6 = d
		a7 = g
		a8 = e
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aJ = base.B2i32(0 <= aI)
	if 0 <= aI {
		B = aJ
		C = h
		D = ad
		E = e
		goto b
	}
	K = aJ
	L = ad
	goto C
D:
	N = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	aK = N
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aL = N
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aR = N
	O = aK
	P = N
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
ad:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(aL == aU) != 0 {
		goto ae
	}
c:
	cu = m.G1
	if cu == 1 {
		r = c
		s = K
		t = h
		u = L
		v = d
		w = g
		x = e
		y = 3
		goto a
	}
	goto E
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aK = b1
	goto X
af:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aW
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aW
	goto c
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aL = b8
	goto Z
aa:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+72)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP&8192 != 0 {
		goto ag
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	aQ = ca
ah:
	aR = aQ
	O = aN
	P = aM
	goto ab
ag:
	aQ = int32(uint32(aP)>>15) & 127
	goto ah
ac:
	if aR == 0 {
		goto ai
	}
	aS = O + 52
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cf = ce & 191
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cf)
	aT = P + 16
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cg | 2
aj:
	goto ad
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(P+16)))
	cd = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if cc&(cd^-1) != 0 {
		goto aj
	}
	goto c
ae:
	aV = 1
	m.StepsLeft = b - 1
	ci = Fn4380(m, O, aV)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aV {
		goto af
	}
	goto c
F:
	cw = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = cw
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, Q, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		r = Q
		s = K
		t = h
		u = L
		v = d
		w = g
		x = e
		y = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = ae
	a1 = aX
	goto M
N:
	m.G0 = l + 16
	m.StepsLeft = b
	return R
P:
	cE = *(*int32)(unsafe.Add(a, _consts[28]))
	al = cE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, al, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		r = al
		s = a3
		t = a4
		u = a5
		v = a6
		w = a7
		x = a8
		y = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, b6, b7, b8, b9, ca, ag, cb, cc, e, a4, cd, ce, cf, cg, ch int32
	var ci, cj, f, ck, E, cl, a5, w, a6, x, a7, cm, a8, ah, cn, a9 int32
	var y, co, cp, cq, cr, cs, z, ct, cu, cv, cw, cx, g, ba, bb, ai int32
	var aj, cy, cz, cA, cB, cC, cD, cE, F, cF, bc, G, H, cG, bd, cH int32
	var be, cI, cJ, n, cK, I, ak, J, K, cL, bf, bg, L, N, cM, bh int32
	var cN, cO, bi, cP, bj, al, cQ, cR, bk, cS, bl, bm, am, an, cT, cU int32
	var cV, cW, bn, o, cX, ao, ap, aq, ar, as, cY, cZ, c0, c1, c2, c3 int32
	var A, c4, c5, c6, c7, at, c8, s, c9, bo, bp, h, au, da, db, bq int32
	var dc, O, dd, br, av, de, df, dg, dh, P, di, dj, dk, bs, aw, bt int32
	var bu, bv, ax, ay, dl, az, dm, dn, do, dp, dq, aA, dr, ds, bw, bx int32
	var dt, du, dv, dw, dx, dy, dz, aB, dA, by, dB, dC, Q, aC, dD, bz int32
	var dE, dF, c, dG, dH, dI, bA, dJ, dK, bB, bC, bD, dL, bE, dM, bF int32
	var bG, dN, dO, dP, dQ, dR, dS, aD, dT, dU, dV, aE, dW, aF, dX, p int32
	var t, dY, dZ, d0, bH, aG, d1, d2, R, d3, d4, d5, aH, S, d6, T int32
	var d7, d8, d9, ea, eb, ec, ed, bI, ee, ef, eg, eh, ei, ej, ek, bJ int32
	var el, bK, bL, bM, bN, em, bO, bP, U, V, en, eo, ep, bQ, eq, er int32
	var bR, es, et, bS, bT, eu, ev, ew, ex, ey, ez, eA, bU, eB, eC, eD int32
	var eE, eF, eG, eH, eI, W, eJ, eK, eL, X, aI, eM, aJ, eN, eO, eP int32
	var eQ, eR, aK, eS, eT, eU, q, bV, bW, eV, eW, eX, eY, eZ, e0, e1 int32
	var Y, e2, e3, e4, Z, B, e5, bX, e6, e7, C, e8, aa, e9, fa, fb int32
	var ab, fc, fd, bY, fe, aL, ff, fg, fh, aM, aN, aO, aP, fi, fj, fk int32
	var fl, fm, fn, aQ, fo, fp, fq, fr, fs, aR, bZ, ft, fu, fv, aS, aT int32
	var fw, fx, fy, fz, fA, fB, aU, fC, fD, fE, ac, aV, aW, fF, fG, fH int32
	var fI, fJ, fK, fL, aX, fM, b0, fN, fO, aY, fP, b1, fQ, fR, b2, b3 int32
	var fS, fT, fU, fV, fW, fX, aZ, fY, fZ, f0, f1, f2, i, j, k, f3 int32
	var f4, f5, f6, f7, f8, a0, f9, ga, gb int32
	var gc, d, gd, D, ge, a1, ad, gf, r, b4, u, v, a2, ae, a3, b5 int64
	var l int64
	_, _ = eu, fd
	af = 0
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	e = l0
	a4 = af
	d = 0
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	f = af
p:
	ck = m.G1
	if ck != 0 {
		goto q
	}
	E = base.B2i32(e == 0)
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
	x = E
	a7 = af
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	ah = x
v:
	cn = m.G1
	a9 = 0
	if base.B2i32(cn == a9)|base.B2i32(f == a9) != 0 {
		goto w
	}
x:
	at = ah
h:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	h = e
	au = at
z:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	O = au
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	av = O
D:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	P = av
H:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	D = d
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	ax = h
	ay = P
	ad = D
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	aF = ax
N:
	dX = m.G1
	if dX == 0 {
		goto O
	}
	p = aF
	t = ay
	v = ad
c:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	bH = p
	aG = t
	a2 = v
S:
	d1 = m.G1
	if d1 == 0 {
		goto T
	}
	R = bH
U:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	d5 = m.G1
	if d5 == 0 {
		goto X
	}
	aH = R
	S = aG
	ae = a2
Y:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
	W = aH
ac:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	eL = m.G1
	if eL == 0 {
		goto af
	}
	X = W
	aI = S
	a3 = ae
ag:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	fs = m.G1
	if fs == 0 {
		goto aj
	}
	aR = X
	bZ = aI
	b5 = a3
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	aS = aR
	aT = bZ
am:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 10) != 0 {
		goto an
	}
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	gc = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e = cb
	a4 = cc
	d = gc
	goto n
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = k
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = i
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = l
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 16
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	f = cj
	goto p
q:
	E = a4
	goto r
s:
	if E != 0 {
		p = e
		t = E
		v = d
		goto c
	}
	a5 = e & 3
	if a5 != 0 {
		p = e
		t = a5
		v = d
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = w & 31
	if a6 == 27 {
		p = e
		t = w
		v = d
		goto c
	}
	if w&2048 != 0 {
		p = e
		t = w
		v = d
		goto c
	}
	x = w
	a7 = base.B2i32(a6 != 5)
	goto t
u:
	if a7 != 0 {
		at = x
		goto h
	}
	a8 = base.B2i32(x&49152 == 0)
	if x&49152 == 0 {
		at = a8
		goto h
	}
	ah = a8
	goto v
w:
	y = 0
	co = m.G1
	if co == 2 {
		goto aq
	}
	g = e
	ba = y
	bb = y
	ai = y
	aj = y
ar:
	cy = m.G1
	if cy == 2 {
		goto as
	}
	F = y
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	G = ba
	H = bb
av:
	cG = m.G1
	if H != 0 {
		goto aw
	}
	bd = 1
ax:
	if bd == 0 {
		o = G
		goto b
	}
	cH = m.G1
	be = 0
	if base.B2i32(cH == be)|base.B2i32(F == be) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	I = G
	ak = H
	J = ai
	K = aj
aB:
	cL = m.G1
	if cL == 0 {
		goto aC
	}
	L = I
	N = ak
aD:
	cM = m.G1
	if N != 0 {
		goto aE
	}
	bh = 1
aF:
	if bh != 0 {
		goto aG
	}
	al = L
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
	bl = al
	bm = N
aJ:
	am = bl
	an = bm
aK:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(F == 2) != 0 {
		goto aL
	}
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
	bn = am
aO:
	o = bn
b:
	cX = m.G1
	if cX == 0 {
		goto aP
	}
i:
	c7 = m.G1
	if c7 == 1 {
		i = e
		j = ah
		l = d
		k = 0
		goto a
	}
	goto x
aq:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = ct
	ba = cx
	bb = cu
	ai = cw
	aj = cv
	goto ar
d:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = as
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	goto i
as:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	F = cE
	goto at
au:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bc
	H = base.B2i32(bc&1074321408 == 0)
	goto av
aw:
	bd = cG
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3983(m, g)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ao = G
		ap = H
		aq = ai
		ar = aj
		as = 0
		goto d
	}
	goto az
aA:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&8192 == 0 {
		o = n
		goto b
	}
	if n&1073745920 == 0 {
		o = n
		goto b
	}
	if g == 0 {
		o = n
		goto b
	}
	if g&3 != 0 {
		o = n
		goto b
	}
	if n&31 == 27 {
		o = n
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	I = n
	ak = 1
	J = base.B2i32(uint32(n&532676608) < 12582912)
	K = cK
	goto aB
aC:
	if J != 0 {
		am = I
		an = ak
		goto aK
	}
	bf = 127
	bg = int32(uint32(I)>>22) & bf
	L = bg
	N = base.B2i32(bg != bf)
	goto aD
aE:
	bh = cM
	goto aF
aG:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(F == 1) != 0 {
		goto aQ
	}
	bj = L
aR:
	al = bj
	goto aH
aQ:
	m.StepsLeft = b - 1
	cO = Fn604(m, g)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cP = m.G1
	if cP == bi {
		ao = L
		ap = N
		aq = J
		ar = K
		as = bi
		goto d
	}
	bj = cO
	goto aR
aI:
	m.StepsLeft = b - 1
	cR = Fn611(m, al)
	a = m.M
	b = m.StepsLeft
	bk = cR + 12
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bk
	bm = cS
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn3975(m, g, K, 0, an)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ao = am
		ap = an
		aq = J
		ar = K
		as = 2
		goto d
	}
	goto aM
aN:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = cW
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(g))) = o & -3145729
	goto i
y:
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c9 = base.B2i32(s == 0)
	if s == 0 {
		bH = s
		aG = c9
		a2 = d
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bp = base.B2i32(bo < 0)
	if bo < 0 {
		aH = s
		S = bp
		ae = d
		goto Y
	}
	h = s
	au = bp
	goto z
A:
	m.StepsLeft = b - 1
	db = Fn1887(m, h)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dc = m.G1
	if dc == bq {
		i = h
		j = au
		l = d
		k = bq
		goto a
	}
	O = db
	goto B
C:
	br = base.B2i32(O < 0)
	if O < 0 {
		X = h
		aI = br
		a3 = d
		goto ag
	}
	av = br
	goto D
E:
	m.StepsLeft = b - 1
	Fn1893(m, h, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = h
		j = av
		l = d
		k = 2
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(h+8)))
	P = dh
	goto H
I:
	m.StepsLeft = b - 1
	gd = Fn5914(m, P)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = h
		j = P
		l = d
		k = 3
		goto a
	}
	D = gd
	goto J
K:
	bs = base.B2i32(0 <= D)
	if bs == 0 {
		goto aS
	}
	bt = bs
aT:
	ge = int64(*(*int32)(unsafe.Add(a, uint32(h+56))))
	a1 = D - ge
	bu = base.B2i32(2147483647 < uint64(a1+1073741824))
	if bu == 0 {
		goto aU
	}
	ax = bu
	ay = bt
	ad = a1
	goto L
aS:
	aw = *(*int32)(unsafe.Add(a, _consts[29]))
	if aw != 0 {
		aR = h
		bZ = aw
		b5 = D
		goto ak
	}
	bt = aw
	goto aT
aU:
	bv = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(a1)<<(uint(bv)%32) | bv
M:
	az = 0
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	r = ad
	bw = az
	bx = az
aW:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	aB = az
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	Q = bw
	aC = bx
a0:
	dD = m.G1
	bz = 0
	if base.B2i32(dD == bz)|base.B2i32(aB == bz) != 0 {
		goto a1
	}
	c = Q
a2:
	dG = m.G1
	if dG == 0 {
		goto a3
	}
a4:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aB == 1) != 0 {
		goto a5
	}
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dW = m.G1
	if dW == 1 {
		i = ax
		j = ay
		l = ad
		k = 4
		goto a
	}
	aF = aE
	goto N
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dq)))
	gf = *(*int64)(unsafe.Add(a, uint32(aA)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	r = gf
	bw = ds
	bx = dr
	goto aW
j:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bG
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = r
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	aE = 0
	goto e
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aB = dz
	goto aY
aZ:
	if !(uint64(r+1073741824) <= 2147483647) {
		dB = *(*int32)(unsafe.Add(a, _consts[0]))
		dC = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = dC
		aC = dB
		goto a0
	}
	by = 1
	aE = base.I32_wrap_i64(r)<<(uint(by)%32) | by
	goto e
a1:
	m.StepsLeft = b - 1
	dE = Fn1440(m, Q, aC, 10, 20)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bF = Q
		bG = 0
		goto j
	}
	c = dE
	goto a2
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH&-253953 | 90112
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dJ = m.G1
	if dJ == bA {
		bF = c
		bG = bA
		goto j
	}
	goto a6
a7:
	b4 = r >> 63
	u = b4 ^ r - b4
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&16384 != 0 {
		goto a8
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(dL))) = u
	if 4294967296 <= uint64(u) {
		goto a9
	}
	bE = base.B2i32(base.I32_wrap_i64(u) != 0)
ba:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bE
bb:
	if r < 0 {
		goto bc
	}
bd:
	aE = c
	goto e
a8:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto be
	}
	bC = 0
bf:
	if 4294967296 <= uint64(u) {
		goto bg
	}
	bD = bC
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = bB&-229377 | bD
	goto bb
be:
	bC = 32768
	goto bf
bg:
	bD = 65536
	goto bh
a9:
	bE = 2
	goto ba
bc:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM & -8193
	goto bd
O:
	m.StepsLeft = b
	return aF
P:
	m.StepsLeft = b - 1
	Fn1119(m, p)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = p
		j = t
		l = v
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d2 = *(*int32)(unsafe.Add(a, _consts[28]))
	R = d2
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, R, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = R
		j = aG
		l = a2
		k = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	T = 0
	d7 = m.G1
	if d7 == 2 {
		goto bi
	}
	bI = T
bj:
	ee = m.G1
	if ee == 2 {
		goto bk
	}
	bJ = T
bl:
	el = m.G1
	if el == 0 {
		goto bm
	}
	bP = T
	U = bI
	V = T
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
bp:
	et = m.G1
	bS = 0
	if base.B2i32(et == bS)|base.B2i32(bJ == bS) != 0 {
		goto bq
	}
f:
	eG = m.G1
	if eG == 1 {
		i = aH
		j = S
		l = ae
		k = 7
		goto a
	}
	goto aa
bi:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bI = ed
	goto bj
br:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bU
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = U
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bU
	goto f
bk:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bJ = ek
	goto bl
bm:
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+72)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN&8192 != 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	bO = em
bt:
	bP = bO
	U = bL
	V = bK
	goto bn
bs:
	bO = int32(uint32(bN)>>15) & 127
	goto bt
bo:
	if bP == 0 {
		goto bu
	}
	bQ = U + 52
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	er = eq & 191
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(er)
	bR = V + 16
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = es | 2
bv:
	goto bp
bu:
	eo = *(*int32)(unsafe.Add(a, uint32(V+16)))
	ep = *(*int32)(unsafe.Add(a, uint32(V+20)))
	if eo&(ep^-1) != 0 {
		goto bv
	}
	goto f
bq:
	bT = 1
	m.StepsLeft = b - 1
	eu = Fn4380(m, U, bT)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bT {
		goto br
	}
	goto f
ab:
	eI = *(*int32)(unsafe.Add(a, _consts[28]))
	W = eI
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1016(m, W, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = W
		j = S
		l = ae
		k = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aJ = 0
	eN = m.G1
	if eN == 2 {
		goto bw
	}
	q = X
	bV = aJ
	bW = aJ
bx:
	eV = m.G1
	if eV == 2 {
		goto by
	}
	Y = aJ
bz:
	e2 = m.G1
	if e2 == 0 {
		goto bA
	}
	Z = bV
	B = bW
bB:
	e5 = m.G1
	bX = 0
	if base.B2i32(e5 == bX)|base.B2i32(Y == bX) != 0 {
		goto bC
	}
	C = Z
bD:
	e8 = m.G1
	if e8 != 0 {
		goto bE
	}
	aa = base.B2i32(B != 64)
bF:
	e9 = m.G1
	if e9 == 0 {
		goto bG
	}
	ab = q
bH:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(Y == 1) != 0 {
		goto bI
	}
bJ:
	aL = ab
k:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(Y == 2) != 0 {
		goto bK
	}
bL:
	fh = m.G1
	if fh == 0 {
		goto bM
	}
bN:
	fr = m.G1
	if fr == 1 {
		i = X
		j = aI
		l = a3
		k = 9
		goto a
	}
	goto ai
bw:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	eT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	q = eS
	bV = eU
	bW = eT
	goto bx
g:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aP
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aN
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	goto bN
by:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	Y = e1
	goto bz
bA:
	e3 = *(*int32)(unsafe.Add(a, _consts[29]))
	e4 = *(*int32)(unsafe.Add(a, uint32(q+24)))
	Z = e4
	B = e3
	goto bB
bC:
	m.StepsLeft = b - 1
	e6 = Fn1115(m, 16836040, B, Z)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aM = q
		aN = Z
		aO = B
		aP = 0
		goto g
	}
	C = e6
	goto bD
bE:
	aa = B
	goto bF
bG:
	if aa != 0 {
		aL = q
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if fa&131072 == 0 {
		aL = q
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = fb
	goto bH
bI:
	m.StepsLeft = b - 1
	fd = Fn4816(m, C, ab, 27)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fe = m.G1
	if fe == bY {
		aM = ab
		aN = C
		aO = aa
		aP = bY
		goto g
	}
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1138(m, C)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		aM = aL
		aN = C
		aO = aa
		aP = 2
		goto g
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fu = *(*int32)(unsafe.Add(a, _consts[29]))
	fv = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	aS = fv
	aT = fu
	goto am
an:
	fx = m.G1
	if fx == 2 {
		goto bO
	}
	ac = 16823662
	aV = aT
	aW = aS
bP:
	fF = m.G1
	if fF == 2 {
		goto bQ
	}
	aX = 0
bR:
	fM = m.G1
	b0 = 0
	if base.B2i32(fM == b0)|base.B2i32(aX == b0) != 0 {
		goto bS
	}
	aY = ac
bT:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aX == 1) != 0 {
		goto bU
	}
bV:
	fR = m.G1
	if fR == 0 {
		goto bW
	}
bX:
	f1 = m.G1
	if f1 == 1 {
		i = aS
		j = aT
		l = b5
		k = 10
		goto a
	}
	goto ao
bO:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 12
	fB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aU)))
	fD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ac = fC
	aV = fD
	aW = fE
	goto bP
l:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = b3
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b2
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	goto bX
bQ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aX = fL
	goto bR
bS:
	m.StepsLeft = b - 1
	fN = Fn1115(m, ac, aV, aW)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		b2 = ac
		b3 = 0
		goto l
	}
	aY = fN
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1138(m, aY)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fQ = m.G1
	if fQ == b1 {
		b2 = aY
		b3 = b1
		goto l
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2042(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bi, bj, bk, bl, bm, R, bn, bo, bp, c, as, at, bq, br, bs int32
	var bt, bu, bv, bw, e, bx, by, au, x, o, bz, av, p, aw, q, ax int32
	var bA, ay, S, bB, az, r, bC, bD, bE, bF, bG, s, bH, bI, bJ, bK int32
	var bL, d, aA, aB, T, U, bM, bN, bO, bP, bQ, bR, bS, y, bT, aC int32
	var z, A, bU, aD, bV, aE, bW, bX, g, bY, B, V, C, D, bZ, aF int32
	var aG, E, F, b0, aH, b1, b2, aI, b3, aJ, W, b4, b5, aK, b6, aL int32
	var aM, X, Y, b7, b8, b9, ca, aN, k, cb, Z, aa, ab, ac, ad, cc int32
	var cd, ce, cf, cg, ch, t, ci, cj, ck, cl, ae, cm, f, cn, co, cp int32
	var aO, cq, u, cr, cs, aP, ct, af, cu, cv, G, cw, aQ, cx, cy, cz int32
	var cA, cB, aR, cC, cD, H, aS, cE, cF, cG, cH, cI, cJ, cK, aT, cL int32
	var cM, aU, v, cN, cO, ag, aV, cP, ah, aW, ai, cQ, aX, cR, cS, aj int32
	var cT, cU, cV, cW, cX, cY, cZ, aY, c0, c1, c2, aZ, c3, a0, ak, c4 int32
	var l, n, c5, c6, c7, a1, al, c8, c9, I, da, db, dc, am, J, dd int32
	var K, de, df, dg, dh, di, dj, dk, a2, dl, dm, dn, do, dp, dq, dr int32
	var a3, ds, a4, a5, a6, a7, dt, a8, a9, L, N, du, dv, dw, ba, dx int32
	var dy, bb, dz, dA, bc, bd, dB, dC, dD, dE, dF, dG, dH, be, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, O, dQ, dR, dS, bf, an, dT, dU, P, dV int32
	var dW, dX, bg, ao, dY, dZ, Q, d0, d1, d2, bh, ap, d3, d4, d5, d6 int32
	var aq, d7, d8, d9, h, i, j, ea, eb, ec, ed, ee, ef, ar, eg, eh int32
	var ei int32
	_ = dB
	w = 0
	bi = m.G1
	if bi == 2 {
		goto j
	}
	c = l0
	as = w
	at = w
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	e = w
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	x = as
	o = at
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	q = x
	ax = w
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	S = q
s:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(e == az) != 0 {
		goto t
	}
u:
	ae = S
f:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	u = ae
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	af = c
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	G = af
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	a0 = G
C:
	ak = a0
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	l = ak
	n = u
c:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	a1 = l
	al = n
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	I = a1
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	am = I
	J = al
O:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	O = am
S:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	bf = O
	an = J
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	P = bf
Y:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	dX = m.G1
	if dX == 0 {
		goto ab
	}
	bg = P
	ao = an
ac:
	dY = m.G1
	if dY == 0 {
		goto ad
	}
	Q = bg
ae:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	d2 = m.G1
	if d2 == 0 {
		goto ah
	}
	bh = Q
	ap = ao
ai:
	d3 = m.G1
	if d3 == 0 {
		goto aj
	}
	aq = bh
ak:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	d9 = m.G1
	if d9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = bn
	as = bo
	at = bp
	goto k
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = o
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	m.StepsLeft = b
	return 0
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto m
n:
	by = m.G0
	au = by - 16
	m.G0 = au
	x = base.B2i32(c == 0)
	o = au
	goto o
p:
	if x != 0 {
		l = c
		n = x
		goto c
	}
	av = c & 3
	if av != 0 {
		l = c
		n = av
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = p & 31
	if aw == 27 {
		l = c
		n = p
		goto c
	}
	if p&2048 != 0 {
		l = c
		n = p
		goto c
	}
	q = p
	ax = base.B2i32(aw != 5)
	goto q
r:
	if ax != 0 {
		ae = q
		goto f
	}
	ay = base.B2i32(q&49152 == 0)
	if q&49152 == 0 {
		ae = ay
		goto f
	}
	S = ay
	goto s
t:
	r = 0
	bC = m.G1
	if bC == 2 {
		goto ao
	}
	d = c
	aA = r
	aB = r
	T = r
	U = r
ap:
	bM = m.G1
	if bM == 2 {
		goto aq
	}
	y = r
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
	z = aA
	A = aB
at:
	bU = m.G1
	if A != 0 {
		goto au
	}
	aD = 1
av:
	if aD == 0 {
		k = z
		goto b
	}
	bV = m.G1
	aE = 0
	if base.B2i32(bV == aE)|base.B2i32(y == aE) != 0 {
		goto aw
	}
ax:
	bX = m.G1
	if bX == 0 {
		goto ay
	}
	B = z
	V = A
	C = T
	D = U
az:
	bZ = m.G1
	if bZ == 0 {
		goto aA
	}
	E = B
	F = V
aB:
	b0 = m.G1
	if F != 0 {
		goto aC
	}
	aH = 1
aD:
	if aH != 0 {
		goto aE
	}
	W = E
aF:
	b4 = m.G1
	if b4 == 0 {
		goto aG
	}
	aL = W
	aM = F
aH:
	X = aL
	Y = aM
aI:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(y == 2) != 0 {
		goto aJ
	}
aK:
	b9 = m.G1
	if b9 == 0 {
		goto aL
	}
	aN = X
aM:
	k = aN
b:
	cb = m.G1
	if cb == 0 {
		goto aN
	}
g:
	cl = m.G1
	if cl == 1 {
		h = c
		i = S
		j = 0
		goto a
	}
	goto u
ao:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bH
	aA = bL
	aB = bI
	T = bK
	U = bJ
	goto ap
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ad
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ab
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	goto g
aq:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	y = bS
	goto ar
as:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aC
	A = base.B2i32(aC&1074321408 == 0)
	goto at
au:
	aD = bU
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		Z = z
		aa = A
		ab = T
		ac = U
		ad = 0
		goto d
	}
	goto ax
ay:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&8192 == 0 {
		k = g
		goto b
	}
	if g&1073745920 == 0 {
		k = g
		goto b
	}
	if d == 0 {
		k = g
		goto b
	}
	if d&3 != 0 {
		k = g
		goto b
	}
	if g&31 == 27 {
		k = g
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d+8)))
	B = g
	V = 1
	C = base.B2i32(uint32(g&532676608) < 12582912)
	D = bY
	goto az
aA:
	if C != 0 {
		X = B
		Y = V
		goto aI
	}
	aF = 127
	aG = int32(uint32(B)>>22) & aF
	E = aG
	F = base.B2i32(aG != aF)
	goto aB
aC:
	aH = b0
	goto aD
aE:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(y == 1) != 0 {
		goto aO
	}
	aJ = E
aP:
	W = aJ
	goto aF
aO:
	m.StepsLeft = b - 1
	b2 = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b3 = m.G1
	if b3 == aI {
		Z = E
		aa = F
		ab = C
		ac = D
		ad = aI
		goto d
	}
	aJ = b2
	goto aP
aG:
	m.StepsLeft = b - 1
	b5 = Fn611(m, W)
	a = m.M
	b = m.StepsLeft
	aK = b5 + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = b6
	goto aH
aJ:
	m.StepsLeft = b - 1
	Fn3975(m, d, D, 0, Y)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Z = X
		aa = Y
		ab = C
		ac = D
		ad = 2
		goto d
	}
	goto aK
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = ca
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = k & -3145729
	goto g
v:
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f == 0 {
		a1 = c
		al = f
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cn < 0 {
		am = c
		J = f
		goto O
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if co&4 == 0 {
		bf = c
		an = f
		goto W
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if cp != 0 {
		bg = c
		ao = f
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if aO != 0 {
		goto aQ
	}
aR:
	u = f
	goto w
aQ:
	cq = *(*int32)(unsafe.Add(a, _consts[27]))
	if aO != cq {
		bh = c
		ap = f
		goto ai
	}
	goto aR
x:
	m.StepsLeft = b - 1
	cs = Fn2139(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ct = m.G1
	if ct == aP {
		h = c
		i = u
		j = aP
		goto a
	}
	af = cs
	goto y
z:
	if af == 0 {
		ak = 2
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u+68)))
	G = cv
	goto A
B:
	aQ = 0
	cx = m.G1
	if cx == 2 {
		goto aS
	}
	H = G
	aS = aQ
aT:
	cE = m.G1
	if cE == 2 {
		goto aU
	}
	aT = aQ
aV:
	cL = m.G1
	if cL == 0 {
		goto aW
	}
	v = aS
aX:
	cN = m.G1
	if cN == 0 {
		goto aY
	}
	ai = H
aZ:
	cQ = m.G1
	aX = 0
	if base.B2i32(cQ == aX)|base.B2i32(aT == aX) != 0 {
		goto a0
	}
a1:
	cS = m.G1
	if cS == 0 {
		goto a2
	}
	aj = ai
h:
	cT = m.G1
	if cT == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = m.G1
	if c3 == 1 {
		h = G
		i = u
		j = 2
		goto a
	}
	a0 = aZ
	goto C
aS:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aR)))
	cD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	H = cC
	aS = cD
	goto aT
a4:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = v
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aZ = 0
	goto i
aU:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aT = cK
	goto aV
aW:
	cM = m.G0
	aU = cM - 16
	m.G0 = aU
	v = aU
	goto aX
aY:
	if H == 0 {
		goto a5
	}
	cO = *(*int32)(unsafe.Add(a, uint32(H+68)))
	ag = cO & 16777215
	aV = base.B2i32(255 < uint32(ag))
	if aV == 0 {
		goto a6
	}
	aW = aV
a7:
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	ai = aW
	goto aZ
a5:
	aj = 2
	goto h
a6:
	cP = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	ah = Fn193(m, cP, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 2 {
		aj = ah
		goto h
	}
	aW = ah
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, v)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = v + 16
	aZ = aj
	goto i
E:
	m.G0 = o + 16
	m.StepsLeft = b
	return ak
F:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		h = l
		i = n
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c9 = *(*int32)(unsafe.Add(a, _consts[28]))
	I = c9
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = I
		i = al
		j = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	K = 0
	de = m.G1
	if de == 2 {
		goto a8
	}
	a2 = K
a9:
	dl = m.G1
	if dl == 2 {
		goto ba
	}
	a3 = K
bb:
	ds = m.G1
	if ds == 0 {
		goto bc
	}
	a9 = K
	L = a2
	N = K
bd:
	du = m.G1
	if du == 0 {
		goto be
	}
bf:
	dA = m.G1
	bc = 0
	if base.B2i32(dA == bc)|base.B2i32(a3 == bc) != 0 {
		goto bg
	}
e:
	dN = m.G1
	if dN == 1 {
		h = am
		i = J
		j = 5
		goto a
	}
	goto Q
a8:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a2 = dk
	goto a9
bh:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + be
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = L
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + be
	goto e
ba:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	a3 = dr
	goto bb
bc:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+72)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7&8192 != 0 {
		goto bi
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	a8 = dt
bj:
	a9 = a8
	L = a5
	N = a4
	goto bd
bi:
	a8 = int32(uint32(a7)>>15) & 127
	goto bj
be:
	if a9 == 0 {
		goto bk
	}
	ba = L + 52
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	dy = dx & 191
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(dy)
	bb = N + 16
	dz = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dz | 2
bl:
	goto bf
bk:
	dv = *(*int32)(unsafe.Add(a, uint32(N+16)))
	dw = *(*int32)(unsafe.Add(a, uint32(N+20)))
	if dv&(dw^-1) != 0 {
		goto bl
	}
	goto e
bg:
	bd = 1
	m.StepsLeft = b - 1
	dB = Fn4380(m, L, bd)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bd {
		goto bh
	}
	goto e
R:
	dP = *(*int32)(unsafe.Add(a, _consts[28]))
	O = dP
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, O, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = O
		i = J
		j = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dU = *(*int32)(unsafe.Add(a, _consts[4]))
	P = dU
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16847959, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		h = P
		i = an
		j = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = dZ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16789320, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = Q
		i = ao
		j = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap+68)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	d6 = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = d6
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16779002, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = ap
		j = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2120(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bx, by, bz, bA, bB, q, bC, bD, bE, bF, bG, bH, c, aQ, aR int32
	var an, aS, ao, bI, bJ, bK, bL, bM, bN, bO, e, bP, bQ, aT, aU, bR int32
	var D, r, l, bS, E, F, ap, aV, aW, aq, G, x, bT, aX, bU, bV int32
	var s, bW, bX, H, aY, bY, bZ, b0, b1, I, J, K, b2, ar, b3, b4 int32
	var b5, b6, b7, L, b8, b9, ca, cb, N, O, P, aZ, cc, Q, cd, ce int32
	var cf, cg, ch, ci, cj, as, ck, a0, cl, cm, y, cn, co, R, a1, cp int32
	var cq, a2, cr, S, cs, a3, ct, cu, cv, cw, a4, a5, cx, a6, a7, a8 int32
	var cy, cz, cA, cB, cC, cD, T, cE, cF, cG, at, a9, cH, ba, cI, t int32
	var u, d, cJ, cK, U, cL, V, W, au, bb, bc, v, av, z, cM, cN int32
	var cO, A, cP, X, cQ, cR, cS, cT, Y, Z, aa, cU, aw, cV, cW, cX int32
	var cY, cZ, ab, c0, c1, c2, c3, ac, ad, ae, bd, c4, be, c5, c6, c7 int32
	var c8, c9, da, db, ax, dc, bf, dd, de, B, df, dg, af, bg, dh, di int32
	var bh, dj, ag, dk, dl, dm, dn, do, dp, dq, bi, bj, bk, dr, ds, dt int32
	var du, dv, dw, ah, dx, dy, dz, dA, dB, n, C, o, dC, ay, bl, az int32
	var aA, aB, aC, dD, dE, ai, dF, dG, dH, bm, aD, aE, aF, aG, dI, dJ int32
	var aj, dK, dL, dM, aH, aI, ak, aJ, aK, dN, dO, al, dP, dQ, dR, dS int32
	var dT, dU, bn, dV, dW, am, aL, dX, dY, dZ, d0, d1, d2, d3, aM, d4 int32
	var bo, d5, d6, aN, d7, bp, d8, d9, bq, br, ea, eb, ec, ed, ee, ef int32
	var bs, eg, eh, ei, ej, ek, aO, bt, bu, bv, bw, el, em, aP, en, eo int32
	var ep, f, g, h, i, j, k, eq, er, es, et, eu, ev, w, ew, ex int32
	var ey int32
	p = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	c = l0
	aQ = p
	aR = p
	an = p
	aS = p
	ao = p
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	e = p
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	D = aQ
	r = aR
	l = aS
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aq = D
	G = an
	x = ao
p:
	bT = m.G1
	aX = 0
	if base.B2i32(bT == aX)|base.B2i32(e == aX) != 0 {
		goto q
	}
	s = aq
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	I = s
	J = G
	K = x
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	ba = J
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
x:
	t = I
	u = ba
	d = K
b:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	U = r
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	v = t
	av = U
	z = u
B:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	A = av
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	Y = v
	Z = A
	aa = z
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
J:
	n = Y
	C = Z
	o = aa
c:
	dC = m.G1
	if dC == 0 {
		goto K
	}
	az = n
	aA = C
	aB = o
	aC = d
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	ai = c
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	dH = m.G1
	if dH == 0 {
		goto Q
	}
	bm = ai
	aD = az
	aE = aA
	aF = aB
	aG = aC
R:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	aj = bm
T:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	aH = aj
	aI = aD
	ak = aE
	aJ = aF
	aK = aG
X:
	dN = m.G1
	if dN == 0 {
		goto Y
	}
	al = aH
Z:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	ek = m.G1
	if ek == 0 {
		goto ac
	}
	aO = al
	bt = aI
	bu = ak
	bv = aJ
	bw = aK
ad:
	el = m.G1
	if el == 0 {
		goto ae
	}
	aP = aO
af:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	ep = m.G1
	if ep == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = bC
	aQ = bG
	aR = bH
	an = bD
	aS = bE
	ao = bF
	goto j
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = k
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 24
	m.StepsLeft = b
	return 0
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	e = bO
	goto l
m:
	bQ = m.G0
	aT = bQ - 16
	m.G0 = aT
	aU = c + 32
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	D = base.B2i32(bR&1 == 0)
	r = aU
	l = aT
	goto n
o:
	if D != 0 {
		t = D
		u = an
		d = ao
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ap = base.B2i32(F == 0)
	if F == 0 {
		az = F
		aA = r
		aB = E
		aC = ap
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aW = base.B2i32(aV < 0)
	if aV < 0 {
		t = aW
		u = E
		d = ap
		goto b
	}
	aq = aW
	G = E
	x = ap
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn1924(m, G)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = c
		g = aq
		h = r
		i = G
		j = x
		k = 0
		goto a
	}
	s = bU
	goto r
s:
	bX = base.B2i32(s == 0)
	if s == 0 {
		t = s
		u = bX
		d = x
		goto b
	}
	H = s + 16
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = base.B2i32(aY == 0)
	if aY == 0 {
		t = H
		u = bY
		d = x
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	*(*int32)(unsafe.Add(a, uint32(b0+36))) = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = H
	J = b1
	K = l + 8
	goto t
u:
	ar = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	N = J
	O = K
	P = ar
	aZ = ar
ak:
	cc = m.G1
	if cc != 0 {
		goto al
	}
	Q = 0
am:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	as = ar
ao:
	ck = m.G1
	a0 = 0
	if base.B2i32(ck == a0)|base.B2i32(as == a0) != 0 {
		goto ap
	}
	y = P
aq:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto ar
	}
	R = base.B2i32(y == 2)
as:
	if R != 0 {
		goto at
	}
	a1 = 1
au:
	if a1 != 0 {
		goto av
	}
	a5 = Q
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = 1
	cH = m.G1
	if cH == a9 {
		f = c
		g = I
		h = r
		i = J
		j = K
		k = a9
		goto a
	}
	ba = at
	goto v
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = b8
	O = cb
	P = b9
	aZ = ca
	goto ak
f:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a8
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = Q
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	at = 0
	goto d
al:
	Q = aZ
	goto am
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	as = cj
	goto ao
ap:
	m.StepsLeft = b - 1
	cl = Fn3041(m, N, P)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		a6 = N
		a7 = P
		a8 = 0
		goto f
	}
	y = cl
	goto aq
ar:
	R = N
	goto as
at:
	a1 = cn
	goto au
av:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(as == 1) != 0 {
		goto ay
	}
	S = R
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
	a4 = Q
aB:
	a5 = a4
	goto aw
ay:
	m.StepsLeft = b - 1
	cq = Fn1043(m, y, 17120428)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cr = m.G1
	if cr == a2 {
		a6 = R
		a7 = y
		a8 = a2
		goto f
	}
	S = cq
	goto az
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if O != 0 {
		goto aC
	}
aD:
	if a3 == -1 {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	*(*int32)(unsafe.Add(a, uint32(cw+36))) = y
	a4 = a3
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	goto aD
aE:
	cu = *(*int32)(unsafe.Add(a, uint32(S+8)))
	*(*int32)(unsafe.Add(a, _consts[29])) = cu
	at = -1
	goto d
ax:
	at = a5
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto x
y:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = base.B2i32(cK&2 == 0)
	goto z
A:
	if U != 0 {
		n = t
		C = U
		o = u
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	au = base.B2i32(W == 0)
	if W == 0 {
		bm = c
		aD = V
		aE = W
		aF = au
		aG = d
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bc = base.B2i32(bb < 0)
	if bb < 0 {
		n = V
		C = bc
		o = au
		goto c
	}
	v = V
	av = bc
	z = au
	goto B
C:
	m.StepsLeft = b - 1
	cN = Fn1924(m, v)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = c
		g = v
		h = av
		i = z
		j = d
		k = 2
		goto a
	}
	A = cN
	goto D
E:
	if A == 0 {
		n = v
		C = A
		o = z
		goto c
	}
	X = A + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if cQ == 0 {
		n = v
		C = X
		o = z
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	*(*int32)(unsafe.Add(a, uint32(cS+36))) = 2
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = cT
	Z = X
	aa = l + 12
	goto F
G:
	aw = 0
	cV = m.G1
	if cV == 2 {
		goto aF
	}
	ac = Y
	ad = aa
	ae = aw
	bd = aw
aG:
	c4 = m.G1
	if c4 != 0 {
		goto aH
	}
	be = 0
aI:
	c5 = m.G1
	if c5 == 2 {
		goto aJ
	}
	ax = aw
aK:
	dc = m.G1
	bf = 0
	if base.B2i32(dc == bf)|base.B2i32(ax == bf) != 0 {
		goto aL
	}
	B = ae
aM:
	df = m.G1
	dg = m.G1
	if dg != 0 {
		goto aN
	}
	af = base.B2i32(B == 2)
aO:
	if af != 0 {
		goto aP
	}
	bg = 1
aQ:
	if bg != 0 {
		goto aR
	}
aS:
	dq = m.G1
	if dq == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		f = c
		g = Y
		h = Z
		i = aa
		j = d
		k = 3
		goto a
	}
	goto H
aF:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = c0
	ad = c3
	ae = c1
	bd = c2
	goto aG
g:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bk
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	goto e
aH:
	be = bd
	goto aI
aJ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ax = db
	goto aK
aL:
	m.StepsLeft = b - 1
	dd = Fn3041(m, ac, ae)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bi = ac
		bj = ae
		bk = 0
		goto g
	}
	B = dd
	goto aM
aN:
	af = ac
	goto aO
aP:
	bg = df
	goto aQ
aR:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ax == 1) != 0 {
		goto aT
	}
	ag = af
aU:
	dk = m.G1
	if dk == 0 {
		goto aV
	}
aW:
	goto aS
aT:
	m.StepsLeft = b - 1
	di = Fn1043(m, B, 17120428)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dj = m.G1
	if dj == bh {
		bi = af
		bj = B
		bk = bh
		goto g
	}
	ag = di
	goto aU
aV:
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ad != 0 {
		goto aX
	}
aY:
	if dl == -1 {
		goto aZ
	}
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*int32)(unsafe.Add(a, uint32(do+28)))
	*(*int32)(unsafe.Add(a, uint32(dp+36))) = B
	goto aW
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	goto aY
aZ:
	dn = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	*(*int32)(unsafe.Add(a, _consts[29])) = dn
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	goto J
K:
	ay = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if ay != 0 {
		aH = c
		aI = n
		ak = ay
		aJ = o
		aK = d
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if bl != 0 {
		aO = bl
		bt = n
		bu = ay
		bv = o
		bw = d
		goto ad
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
M:
	dE = *(*int32)(unsafe.Add(a, _consts[28]))
	ai = dE
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = ai
		g = az
		h = aA
		i = aB
		j = aC
		k = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dJ = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = dJ
	goto T
U:
	m.StepsLeft = b - 1
	Fn1016(m, aj, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = aj
		g = aD
		h = aE
		i = aF
		j = aG
		k = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dO = *(*int32)(unsafe.Add(a, uint32(aH+36)))
	al = dO
	goto Z
aa:
	dQ = m.G1
	if dQ == 2 {
		goto a0
	}
	am = al
	aL = ak
a1:
	dX = m.G1
	if dX == 2 {
		goto a2
	}
	aM = 0
a3:
	d4 = m.G1
	bo = 0
	if base.B2i32(d4 == bo)|base.B2i32(aM == bo) != 0 {
		goto a4
	}
	aN = am
a5:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aM == 1) != 0 {
		goto a6
	}
a7:
	d9 = m.G1
	if d9 == 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 1 {
		f = al
		g = aI
		h = ak
		i = aJ
		j = aK
		k = 6
		goto a
	}
	goto ab
a0:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bn)))
	dW = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	am = dV
	aL = dW
	goto a1
h:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = br
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aL
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	goto a9
a2:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aM = d3
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn1108(m, am, aL)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bq = am
		br = 0
		goto h
	}
	aN = d5
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1138(m, aN)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d8 = m.G1
	if d8 == bp {
		bq = aN
		br = bp
		goto h
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = em
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1016(m, aP, 16856669, l)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aP
		g = bt
		h = bu
		i = bv
		j = bw
		k = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, bO, bP, bQ, bR, bS, y, bT, bU, bV, bW, d, s, aj, aZ, bX int32
	var bY, bZ, b0, b1, b2, b3, e, b4, t, b5, a0, b6, a1, b7, a2, b8 int32
	var H, b9, a3, z, I, A, g, ca, a4, ak, cb, B, cc, cd, ce, cf int32
	var cg, C, ch, ci, cj, ck, cl, f, a5, a6, al, am, cm, cn, co, cp int32
	var cq, cr, cs, J, ct, a7, K, L, cu, a8, cv, a9, cw, cx, n, cy int32
	var N, an, O, P, cz, ba, bb, Q, R, cA, bc, cB, cC, bd, cD, be int32
	var ao, cE, cF, bf, cG, bg, bh, ap, aq, cH, cI, cJ, cK, bi, p, cL int32
	var ar, as, at, au, av, cM, cN, cO, cP, cQ, cR, D, cS, cT, cU, bj int32
	var cV, aw, cW, u, cX, bk, cY, cZ, o, ax, c0, c1, c2, S, c3, bl int32
	var ay, c4, bm, c5, c6, c7, T, c8, c9, da, bn, q, v, w, db, dc int32
	var dd, bo, az, aA, de, df, U, dg, dh, di, aB, V, W, dj, X, dk int32
	var dl, dm, dn, do, dp, dq, bp, dr, ds, dt, du, dv, dw, dx, bq, dy int32
	var br, bs, bt, bu, dz, bv, bw, Y, Z, dA, dB, dC, bx, dD, dE, by int32
	var dF, dG, bz, bA, dH, dI, dJ, dK, dL, dM, dN, bB, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, aa, dW, dX, dY, ab, aC, aD, dZ, aE, d0, d1, d2 int32
	var d3, d4, aF, d5, d6, d7, r, bC, bD, d8, d9, ea, eb, ec, ed, ee int32
	var ac, ef, eg, eh, ad, E, ei, bE, ej, ek, F, el, ae, em, en, eo int32
	var af, ep, eq, bF, er, aG, es, et, eu, aH, aI, aJ, aK, ev, ew, ex int32
	var ey, ez, eA, aL, eB, eC, eD, eE, eF, aM, bG, bH, eG, eH, eI, aN int32
	var aO, eJ, eK, eL, eM, eN, eO, aP, eP, eQ, eR, ag, aQ, aR, eS, eT int32
	var eU, eV, eW, eX, eY, aS, eZ, bI, e0, e1, aT, e2, bJ, e3, e4, bK int32
	var bL, e5, e6, e7, e8, e9, fa, aU, fb, fc, fd, fe, ff, h, i, j int32
	var k, fg, fh, fi, fj, fk, fl, G, fm, fn, fo int32
	var fp, aV, fq, bM, c, fr, ah, x, aW, ai, aX, bN, l int64
	_, _ = dH, eq
	aY = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	d = l0
	s = l1
	aj = l2
	aZ = aY
	aV = 0
l:
	bX = m.G1
	if bX == 2 {
		goto m
	}
	e = aY
n:
	b4 = m.G1
	if b4 != 0 {
		goto o
	}
	t = base.B2i32(s&1 == 0)
p:
	b5 = m.G1
	if t|b5 == 0 {
		goto q
	}
	b6 = m.G1
	a1 = 0
	if base.B2i32(b6 == a1)|base.B2i32(e == a1) != 0 {
		goto r
	}
	bM = aV
s:
	a2 = s
	c = bM
t:
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	H = base.B2i32(d == 0)
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	A = H
	g = t
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	ak = A
z:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	aw = ak
g:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	o = d
	ax = aw
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	S = ax
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	ay = S
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	T = ay
L:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	ah = c
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	q = o
	v = T
	w = g
	x = ah
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dd = m.G1
	if dd == 0 {
		goto R
	}
	bo = q
	az = v
	aA = w
	aW = x
S:
	de = m.G1
	if de == 0 {
		goto T
	}
	U = bo
U:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	aB = U
	V = az
	W = aA
	ai = aW
Y:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	dU = m.G1
	if dU == 0 {
		goto ab
	}
	aa = aB
ac:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	dY = m.G1
	if dY == 0 {
		goto af
	}
	ab = aa
	aC = V
	aD = W
	aX = ai
ag:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	eF = m.G1
	if eF == 0 {
		goto aj
	}
	aM = ab
	bG = aC
	bH = aD
	bN = aX
ak:
	eG = m.G1
	if eG == 0 {
		goto al
	}
	aN = aM
	aO = bG
am:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
ao:
	ff = m.G1
	if ff == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(y)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bT
	s = bW
	aj = bU
	aZ = bV
	aV = fp
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = k
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = l
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	m.StepsLeft = b
	return
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e = b3
	goto n
o:
	t = aZ
	goto p
q:
	a0 = s >> 1
	a2 = a0
	c = base.I64_extend_i32_s(a0)
	goto t
r:
	m.StepsLeft = b - 1
	fq = Fn2681(m, s)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		h = d
		i = s
		j = t
		l = aV
		k = 0
		goto a
	}
	bM = fq
	goto s
u:
	H = a2
	goto v
w:
	if H != 0 {
		q = d
		v = H
		w = t
		x = c
		goto c
	}
	a3 = d & 3
	if a3 != 0 {
		q = d
		v = a3
		w = t
		x = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	I = z & 31
	if I == 27 {
		q = d
		v = z
		w = I
		x = c
		goto c
	}
	if z&2048 != 0 {
		q = d
		v = z
		w = I
		x = c
		goto c
	}
	A = z
	g = base.B2i32(I != 5)
	goto x
y:
	if g != 0 {
		aw = A
		goto g
	}
	a4 = base.B2i32(A&49152 == 0)
	if A&49152 == 0 {
		aw = a4
		goto g
	}
	ak = a4
	goto z
A:
	B = 0
	cc = m.G1
	if cc == 2 {
		goto aq
	}
	f = d
	a5 = B
	a6 = B
	al = B
	am = B
ar:
	cm = m.G1
	if cm == 2 {
		goto as
	}
	J = B
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	K = a5
	L = a6
av:
	cu = m.G1
	if L != 0 {
		goto aw
	}
	a8 = 1
ax:
	if a8 == 0 {
		p = K
		goto b
	}
	cv = m.G1
	a9 = 0
	if base.B2i32(cv == a9)|base.B2i32(J == a9) != 0 {
		goto ay
	}
az:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	N = K
	an = L
	O = al
	P = am
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	Q = N
	R = an
aD:
	cA = m.G1
	if R != 0 {
		goto aE
	}
	bc = 1
aF:
	if bc != 0 {
		goto aG
	}
	ao = Q
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	bg = ao
	bh = R
aJ:
	ap = bg
	aq = bh
aK:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(J == 2) != 0 {
		goto aL
	}
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	bi = ap
aO:
	p = bi
b:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
h:
	bj = 1
	cV = m.G1
	if cV == bj {
		h = d
		i = ak
		j = g
		l = c
		k = bj
		goto a
	}
	goto B
aq:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = ch
	a5 = cl
	a6 = ci
	al = ck
	am = cj
	goto ar
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = av
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	goto h
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto at
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	K = a7
	L = base.B2i32(a7&1074321408 == 0)
	goto av
aw:
	a8 = cu
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3983(m, f)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		ar = K
		as = L
		at = al
		au = am
		av = 0
		goto d
	}
	goto az
aA:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n&8192 == 0 {
		p = n
		goto b
	}
	if n&1073745920 == 0 {
		p = n
		goto b
	}
	if f == 0 {
		p = n
		goto b
	}
	if f&3 != 0 {
		p = n
		goto b
	}
	if n&31 == 27 {
		p = n
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f+8)))
	N = n
	an = 1
	O = base.B2i32(uint32(n&532676608) < 12582912)
	P = cy
	goto aB
aC:
	if O != 0 {
		ap = N
		aq = an
		goto aK
	}
	ba = 127
	bb = int32(uint32(N)>>22) & ba
	Q = bb
	R = base.B2i32(bb != ba)
	goto aD
aE:
	bc = cA
	goto aF
aG:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(J == 1) != 0 {
		goto aQ
	}
	be = Q
aR:
	ao = be
	goto aH
aQ:
	m.StepsLeft = b - 1
	cC = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cD = m.G1
	if cD == bd {
		ar = Q
		as = R
		at = O
		au = P
		av = bd
		goto d
	}
	be = cC
	goto aR
aI:
	m.StepsLeft = b - 1
	cF = Fn611(m, ao)
	a = m.M
	b = m.StepsLeft
	bf = cF + 12
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = bf
	bh = cG
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn3975(m, f, P, 0, aq)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ar = ap
		as = aq
		at = O
		au = P
		av = 2
		goto d
	}
	goto aM
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = cK
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(f))) = p & -3145729
	goto h
C:
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cX = base.B2i32(u == 0)
	if u == 0 {
		bo = u
		az = cX
		aA = g
		aW = c
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u+8)))
	cY = base.B2i32(bk < 0)
	if bk < 0 {
		aB = u
		V = cY
		W = g
		ai = c
		goto Y
	}
	cZ = 17882132
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	o = u
	ax = cZ
	goto D
E:
	m.StepsLeft = b - 1
	c1 = Fn1887(m, o)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = o
		i = ax
		j = g
		l = c
		k = 2
		goto a
	}
	S = c1
	goto F
G:
	bl = base.B2i32(S < 0)
	if S < 0 {
		ab = o
		aC = bl
		aD = g
		aX = c
		goto ag
	}
	ay = bl
	goto H
I:
	bm = 1
	m.StepsLeft = b - 1
	Fn1893(m, o, bm)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bm {
		h = o
		i = ay
		j = g
		l = c
		k = 3
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	T = c7
	goto L
M:
	m.StepsLeft = b - 1
	fr = Fn5899(m, T, c, aj)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = o
		i = T
		j = g
		l = c
		k = 4
		goto a
	}
	ah = fr
	goto N
O:
	if ah < 0 {
		goto aS
	}
aT:
	m.StepsLeft = b
	return
aS:
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	if bn != 0 {
		aM = o
		bG = bn
		bH = g
		bN = ah
		goto ak
	}
	goto aT
P:
	m.StepsLeft = b - 1
	Fn1119(m, q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		h = q
		i = v
		j = w
		l = x
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	df = *(*int32)(unsafe.Add(a, _consts[28]))
	U = df
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = U
		i = az
		j = aA
		l = aW
		k = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	X = 0
	dk = m.G1
	if dk == 2 {
		goto aU
	}
	bp = X
aV:
	dr = m.G1
	if dr == 2 {
		goto aW
	}
	bq = X
aX:
	dy = m.G1
	if dy == 0 {
		goto aY
	}
	bw = X
	Y = bp
	Z = X
aZ:
	dA = m.G1
	if dA == 0 {
		goto a0
	}
a1:
	dG = m.G1
	bz = 0
	if base.B2i32(dG == bz)|base.B2i32(bq == bz) != 0 {
		goto a2
	}
e:
	dT = m.G1
	if dT == 1 {
		h = aB
		i = V
		j = W
		l = ai
		k = 7
		goto a
	}
	goto aa
aU:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bp = dq
	goto aV
a3:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bB
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = Y
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bB
	goto e
aW:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bq = dx
	goto aX
aY:
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+72)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu&8192 != 0 {
		goto a4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	bv = dz
a5:
	bw = bv
	Y = bs
	Z = br
	goto aZ
a4:
	bv = int32(uint32(bu)>>15) & 127
	goto a5
a0:
	if bw == 0 {
		goto a6
	}
	bx = Y + 52
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dE = dD & 191
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dE)
	by = Z + 16
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dF | 2
a7:
	goto a1
a6:
	dB = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	if dB&(dC^-1) != 0 {
		goto a7
	}
	goto e
a2:
	bA = 1
	m.StepsLeft = b - 1
	dH = Fn4380(m, Y, bA)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bA {
		goto a3
	}
	goto e
ab:
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = dV
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = V
		j = W
		l = ai
		k = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aE = 0
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	r = ab
	bC = aE
	bD = aE
a9:
	d8 = m.G1
	if d8 == 2 {
		goto ba
	}
	ac = aE
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	ad = bC
	E = bD
bd:
	ei = m.G1
	bE = 0
	if base.B2i32(ei == bE)|base.B2i32(ac == bE) != 0 {
		goto be
	}
	F = ad
bf:
	el = m.G1
	if el != 0 {
		goto bg
	}
	ae = base.B2i32(E != 64)
bh:
	em = m.G1
	if em == 0 {
		goto bi
	}
	af = r
bj:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ac == 1) != 0 {
		goto bk
	}
bl:
	aG = af
i:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(ac == 2) != 0 {
		goto bm
	}
bn:
	eu = m.G1
	if eu == 0 {
		goto bo
	}
bp:
	eE = m.G1
	if eE == 1 {
		h = ab
		i = aC
		j = aD
		l = aX
		k = 9
		goto a
	}
	goto ai
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	r = d5
	bC = d7
	bD = d6
	goto a9
f:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aK
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto bp
ba:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ac = ee
	goto bb
bc:
	eg = *(*int32)(unsafe.Add(a, _consts[29]))
	eh = *(*int32)(unsafe.Add(a, uint32(r+24)))
	ad = eh
	E = eg
	goto bd
be:
	m.StepsLeft = b - 1
	ej = Fn1115(m, 16836040, E, ad)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		aH = r
		aI = ad
		aJ = E
		aK = 0
		goto f
	}
	F = ej
	goto bf
bg:
	ae = E
	goto bh
bi:
	if ae != 0 {
		aG = r
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if en&131072 == 0 {
		aG = r
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, _consts[35]))
	af = eo
	goto bj
bk:
	m.StepsLeft = b - 1
	eq = Fn4816(m, F, af, 27)
	a = m.M
	b = m.StepsLeft
	bF = 1
	er = m.G1
	if er == bF {
		aH = af
		aI = F
		aJ = ae
		aK = bF
		goto f
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1138(m, F)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aH = aG
		aI = F
		aJ = ae
		aK = 2
		goto f
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eH = *(*int32)(unsafe.Add(a, _consts[29]))
	eI = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	aN = eI
	aO = eH
	goto am
an:
	eK = m.G1
	if eK == 2 {
		goto bq
	}
	ag = 16826197
	aQ = aO
	aR = aN
br:
	eS = m.G1
	if eS == 2 {
		goto bs
	}
	aS = 0
bt:
	eZ = m.G1
	bI = 0
	if base.B2i32(eZ == bI)|base.B2i32(aS == bI) != 0 {
		goto bu
	}
	aT = ag
bv:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aS == 1) != 0 {
		goto bw
	}
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
bz:
	fe = m.G1
	if fe == 1 {
		h = aN
		i = aO
		j = bH
		l = bN
		k = 10
		goto a
	}
	goto ao
bq:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ag = eP
	aQ = eQ
	aR = eR
	goto br
j:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bL
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	goto bz
bs:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aS = eY
	goto bt
bu:
	m.StepsLeft = b - 1
	e0 = Fn1115(m, ag, aQ, aR)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		bK = ag
		bL = 0
		goto j
	}
	aT = e0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1138(m, aT)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	e3 = m.G1
	if e3 == bJ {
		bK = aT
		bL = bJ
		goto j
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aN, aO, aP, aQ, aR, v, aS, aT, aU, aV, aW, aX, c, d, x int32
	var ac, q, y, aY, aZ, a0, a1, a2, a3, a4, e, a5, a6, B, a7, H int32
	var ad, ae, I, a8, af, ag, a9, J, ba, bb, z, ah, bc, bd, ai, be int32
	var g, bf, C, bg, bh, o, bi, bj, bk, bl, bm, bn, bo, bp, r, bq int32
	var br, bs, bt, bu, bv, bw, aj, bx, ak, by, K, bz, al, am, bA, bB int32
	var bC, bD, bE, bF, bG, an, bH, bI, bJ, bK, bL, L, bM, f, bN, ao int32
	var bO, bP, bQ, bR, ap, s, bS, bT, bU, p, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, t, b3, b4, b5, b6, b7, b8, b9, aq, ca, ar, cb, N, cc int32
	var as, at, cd, ce, cf, cg, ch, ci, cj, au, ck, cl, cm, cn, co, O int32
	var cp, u, cq, av, cr, cs, ct, cu, aw, P, cv, ax, ay, az, aA, cw int32
	var cx, aB, aC, aD, Q, aE, cy, cz, aF, aG, R, D, S, E, cA, cB int32
	var cC, F, T, U, V, W, cD, cE, cF, aH, X, Y, Z, aa, cG, cH int32
	var G, cI, cJ, cK, aI, aJ, aK, aL, aM, cL, cM, ab, cN, cO, cP, h int32
	var i, j, k, l, n, cQ, cR, cS, cT, cU, cV, w, cW, cX, cY int32
	A = 0
	aN = m.G1
	if aN == 2 {
		goto g
	}
	c = l0
	d = l1
	x = l2
	ac = A
	q = A
	y = A
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	e = A
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	B = ac
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	I = B
n:
	a8 = m.G1
	af = 0
	if base.B2i32(a8 == af)|base.B2i32(e == af) != 0 {
		goto o
	}
p:
	J = I
f:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto q
	}
	z = base.B2i32(3 <= uint32(c))
r:
	if z != 0 {
		goto s
	}
	ah = 1
t:
	if ah != 0 {
		goto u
	}
	F = c
	T = d
	U = z
	V = q
	W = y
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 7) != 0 {
		goto w
	}
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	aH = F
	X = T
	Y = U
	Z = V
	aa = W
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	G = aH
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 8) != 0 {
		goto C
	}
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	aI = G
	aJ = X
	aK = Y
	aL = Z
	aM = aa
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	ab = aI
H:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 9) != 0 {
		goto I
	}
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aS
	d = aX
	x = aT
	ac = aU
	q = aV
	y = aW
	goto h
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = n
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	e = a4
	goto j
k:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	B = a6
	goto l
m:
	if B != 0 {
		J = B
		goto f
	}
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(H)
	ad = *(*int32)(unsafe.Add(a, _consts[41]))
	ae = base.B2i32(base.B2i32(int32(uint32(ad)>>2)&H == 0) == 0)
	if base.B2i32(int32(uint32(ad)>>2)&H == 0) == 0 {
		J = ae
		goto f
	}
	I = ae
	goto n
o:
	ag = 0
	m.StepsLeft = b - 1
	Fn1027(m, 2, 16914699, ag)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		h = c
		i = d
		j = I
		k = q
		l = y
		n = ag
		goto a
	}
	goto p
q:
	z = J
	goto r
s:
	ah = ba
	goto t
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	g = y
M:
	bf = m.G1
	if bf != 0 {
		goto N
	}
	C = base.B2i32(c == 0)
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	o = C
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	f = q
S:
	bN = m.G1
	if bN != 0 {
		goto T
	}
	if f != 0 {
		aH = c
		X = d
		Y = o
		Z = f
		aa = g
		goto z
	}
	ao = base.B2i32(o&1 == 0)
U:
	bO = m.G1
	if ao|bO != 0 {
		goto V
	}
	s = o >> 1
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	p = c
Y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
	u = d
aa:
	cq = m.G1
	if cq != 0 {
		goto ab
	}
	if u != 0 {
		aI = p
		aJ = u
		aK = s
		aL = f
		aM = g
		goto F
	}
	av = base.B2i32(p&1 == 0)
ac:
	cr = m.G1
	if av|cr != 0 {
		goto ad
	}
	P = p >> 1
ae:
	cv = m.G1
	if cv == 0 {
		R = u
		D = s
		S = f
		E = P & 239
		goto af
	}
	ax = P
	ay = u
	az = s
	aA = f
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	aB = az
ai:
	aC = ax
	aD = ay
	Q = aB
	aE = aA
aj:
	cy = m.G1
	if cy != 0 {
		goto ak
	}
	cz = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(Q) < uint32(cz) {
		goto al
	}
	aF = 4
am:
	aG = aF
an:
	R = aD
	D = Q
	S = aE
	E = aG
af:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	cC = m.G1
	if cC == 0 {
		goto aq
	}
	F = E
	T = R
	U = D
	V = S
	W = g
	goto v
L:
	m.StepsLeft = b - 1
	bd = Fn1043(m, x, 17112008)
	a = m.M
	b = m.StepsLeft
	ai = 1
	be = m.G1
	if be == ai {
		h = c
		i = d
		j = z
		k = q
		l = y
		n = ai
		goto a
	}
	g = bd
	goto M
N:
	C = z
	goto O
P:
	if C != 0 {
		ax = c
		ay = d
		az = C
		aA = q
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	o = bh
	goto Q
R:
	bj = m.G1
	if bj == 2 {
		goto ar
	}
	r = o
as:
	bq = m.G1
	if bq == 2 {
		goto at
	}
	aj = 0
au:
	bx = m.G1
	if bx == 0 {
		goto av
	}
	K = r
aw:
	bz = m.G1
	al = 0
	if base.B2i32(bz == al)|base.B2i32(aj == al) != 0 {
		goto ax
	}
ay:
	bB = m.G1
	if bB == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bM = m.G1
	if bM == 1 {
		h = c
		i = d
		j = o
		k = q
		l = g
		n = 2
		goto a
	}
	f = L
	goto S
ar:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = bp
	goto as
aA:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = am
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + an
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = K
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + an
	L = 0
	goto b
at:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aj = bw
	goto au
av:
	if r&1 != 0 {
		goto aB
	}
	if r == 0 {
		goto c
	}
	if r&2 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if ak&31 != 10 {
		goto c
	}
	L = base.B2i32(ak&8192 == 0)
	goto b
aB:
	L = int32(uint32(r) >> 31)
	goto b
c:
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	K = by
	goto aw
ax:
	am = 0
	m.StepsLeft = b - 1
	Fn1016(m, K, 16811042, am)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aA
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = f
	goto U
V:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto aC
	}
	ap = o
aD:
	s = ap
	goto W
aC:
	m.StepsLeft = b - 1
	bQ = Fn2680(m, o)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		h = c
		i = d
		j = o
		k = f
		l = g
		n = 3
		goto a
	}
	ap = bQ
	goto aD
X:
	bT = base.B2i32(c != 2)
	if c != 2 {
		aC = bT
		aD = d
		Q = s
		aE = f
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = bU
	goto Y
Z:
	bW = m.G1
	if bW == 2 {
		goto aE
	}
	t = p
aF:
	b3 = m.G1
	if b3 == 2 {
		goto aG
	}
	aq = 0
aH:
	ca = m.G1
	if ca == 0 {
		goto aI
	}
	N = t
aJ:
	cc = m.G1
	as = 0
	if base.B2i32(cc == as)|base.B2i32(aq == as) != 0 {
		goto aK
	}
aL:
	ce = m.G1
	if ce == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cp = m.G1
	if cp == 1 {
		h = p
		i = d
		j = s
		k = f
		l = g
		n = 4
		goto a
	}
	u = O
	goto aa
aE:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	t = b2
	goto aF
aN:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = at
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + au
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = N
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + au
	O = 0
	goto d
aG:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aq = b9
	goto aH
aI:
	if t&1 != 0 {
		goto aO
	}
	if t == 0 {
		goto e
	}
	if t&2 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar&31 != 10 {
		goto e
	}
	O = base.B2i32(ar&8192 == 0)
	goto d
aO:
	O = int32(uint32(t) >> 31)
	goto d
e:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	N = cb
	goto aJ
aK:
	at = 0
	m.StepsLeft = b - 1
	Fn1016(m, N, 16811042, at)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aN
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	av = u
	goto ac
ad:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 5) != 0 {
		goto aP
	}
	aw = p
aQ:
	P = aw
	goto ae
aP:
	m.StepsLeft = b - 1
	ct = Fn2680(m, p)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = p
		i = u
		j = s
		k = f
		l = g
		n = 5
		goto a
	}
	aw = ct
	goto aQ
ah:
	cx = *(*int32)(unsafe.Add(a, _consts[39]))
	aB = cx
	goto ai
ak:
	aG = aC
	goto an
al:
	aF = 2
	goto am
ao:
	m.StepsLeft = b - 1
	Fn2177(m, x, g, 0, D, E, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = E
		i = R
		j = D
		k = S
		l = g
		n = 6
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b
	return x
w:
	m.StepsLeft = b - 1
	Fn4903(m, F, 0, 2)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = F
		i = T
		j = U
		k = V
		l = W
		n = 7
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	G = cH
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16914622, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = G
		i = X
		j = Y
		k = Z
		l = aa
		n = 8
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = cM
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, ab, 16914546, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = ab
		i = aJ
		j = aK
		k = aL
		l = aM
		n = 9
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ca, cb, cc, cd, ce, q, cf, cg, ch, ci, cj, ck, cl, cm, v int32
	var r, I, a7, a8, a9, ba, bb, cn, co, cp, cq, cr, cs, ct, e, cu int32
	var cv, aw, ax, cw, cx, bc, ac, w, J, K, ay, cy, bd, cz, cA, L int32
	var cB, cC, be, ad, ae, N, af, cD, cE, bf, cF, cG, cH, bg, az, cI int32
	var bh, bi, bj, bk, bl, cJ, cK, cL, bm, bn, bo, c, g, ag, f, d int32
	var cM, ah, cN, cO, bp, cP, O, cQ, B, cR, cS, cT, cU, cV, C, cW int32
	var cX, cY, cZ, c0, c1, x, bq, br, bs, bt, bu, c2, c3, c4, c5, c6 int32
	var c7, c8, D, c9, bv, bw, da, db, dc, P, y, E, F, ai, dd, bx int32
	var de, by, df, dg, Q, dh, di, bz, dj, bA, dk, R, aA, dl, dm, dn int32
	var z, do, aj, ak, dp, bB, dq, dr, al, ds, dt, du, dv, dw, dx, S int32
	var T, U, V, W, dy, dz, dA, dB, dC, dD, G, dE, dF, dG, aB, dH int32
	var s, dI, dJ, dK, aC, dL, aD, dM, dN, dO, dP, dQ, aE, dR, dS, dT int32
	var aF, h, bC, dU, dV, dW, dX, dY, dZ, d0, aG, d1, d2, aH, bD, am int32
	var d3, d4, d5, bE, d6, d7, aI, d8, an, d9, ea, bF, eb, bG, ec, bH int32
	var bI, ed, ee, ef, eg, eh, ei, aJ, ej, ek, el, bJ, em, bK, en, eo int32
	var X, ep, bL, eq, er, es, et, eu, aK, ev, ew, ex, aL, aM, bM, ey int32
	var ez, eA, eB, eC, eD, eE, aN, eF, eG, ao, ap, aq, eH, bN, eI, eJ int32
	var bO, eK, ar, eL, aO, eM, eN, bP, eO, bQ, bR, eP, eQ, eR, eS, eT int32
	var eU, aP, eV, eW, eX, bS, eY, H, eZ, e0, e1, as, e2, aQ, e3, e4 int32
	var e5, e6, e7, aR, e8, e9, fa, t, aS, aT, fb, fc, fd, fe, ff, fg int32
	var fh, at, fi, aU, fj, aV, bT, bU, bV, fk, fl, bW, fm, fn, bX, fo int32
	var fp, fq, fr, fs, aW, ft, fu, fv, fw, fx, fy, aX, fz, fA, fB, fC int32
	var fD, bY, aY, fE, fF, fG, bZ, aZ, fH, b0, fI, fJ, fK, fL, fM, a0 int32
	var fN, fO, fP, Y, Z, b1, fQ, fR, fS, fT, fU, fV, fW, au, fX, fY int32
	var b2, aa, fZ, f0, b3, f1, f2, b4, a1, f3, ab, f4, f5, b5, f6, a2 int32
	var f7, b6, f8, f9, b7, ga, a3, a4, a5, gb, gc, gd, ge, gf, gg, a6 int32
	var gh, gi, gj, b8, gk, b9, gl, av, gm, i, j, k, l, n, o, p int32
	var gn, gp, gq, gr, gs, gt, u, gu, gv, gw int32
	_ = dv
	A = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	v = l0
	r = l1
	I = l2
	a7 = A
	a8 = A
	a9 = A
	ba = A
	bb = A
q:
	cn = m.G1
	if cn == 2 {
		goto r
	}
	e = A
s:
	cu = m.G1
	if cu == 0 {
		goto t
	}
	ac = a7
	w = a8
	J = a9
	K = ba
	ay = bb
u:
	cy = m.G1
	bd = 0
	if base.B2i32(cy == bd)|base.B2i32(e == bd) != 0 {
		goto v
	}
	L = ac
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	ad = r
	ae = I
	N = L
	af = J
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
E:
	cH = m.G1
	if cH != 0 {
		goto F
	}
	bg = 1
G:
	az = bg
H:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	bi = az
	bj = ae
	bk = N
	bl = af
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	bm = v
	bn = K
L:
	bo = bm
	c = bi
	g = bj
	ag = bk
	f = bl
	d = bn
M:
	cM = m.G1
	if cM != 0 {
		goto N
	}
	ah = base.B2i32(g == 0)
O:
	cN = m.G1
	if cN == 0 {
		goto P
	}
	O = ah
Q:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	s = ag
S:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	aC = O
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	bK = aC
W:
	en = m.G1
	if en == 0 {
		goto X
	}
	X = bK
Y:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	H = s
aa:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	as = X
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	fD = m.G1
	if fD == 0 {
		av = H
		goto d
	}
	bY = as
	aY = H
af:
	fE = m.G1
	if fE == 0 {
		goto ag
	}
	aZ = f
ah:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
	b9 = aY
aj:
	gl = m.G1
	if gl == 0 {
		goto ak
	}
al:
	av = b9
d:
	gm = m.G1
	if gm == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 32
	ce = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	v = cf
	r = cm
	I = cg
	a7 = ch
	a8 = ci
	a9 = cj
	ba = ck
	bb = cl
	goto q
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = p
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = ay
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 32
	m.StepsLeft = b
	return 0
r:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	e = ct
	goto s
t:
	cv = m.G0
	aw = cv - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = r
	ax = r + 12
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cw&32 != 0 {
		goto an
	}
	bc = ax
ao:
	ac = bc
	w = aw
	J = ax
	K = 31
	ay = v + 452
	goto u
an:
	cx = *(*int32)(unsafe.Add(a, uint32(ax)))
	bc = cx
	goto ao
v:
	m.StepsLeft = b - 1
	cz = Fn5584(m, ay, ac)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = v
		j = r
		k = I
		l = ac
		n = J
		o = K
		p = 0
		goto a
	}
	L = cz
	goto w
x:
	switch L {
	case 0:
	default:
		bi = r
		bj = I
		bk = L
		bl = J
		goto J
	case 2:
		bo = v
		c = r
		g = I
		ag = L
		f = J
		d = K
		goto M
	}
	cC = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	be = base.I32_extend16_s(cC<<8) >> 14
	ad = 0
	ae = be + 1
	N = 2
	af = be
	goto y
z:
	switch ae {
	case 0:
		av = N
		goto d
	case 1:
		az = ad
		goto H
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	goto A
B:
	m.StepsLeft = b - 1
	Fn1035(m, 16861665, w)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cF = m.G1
	if cF == bf {
		i = v
		j = ad
		k = ae
		l = N
		n = af
		o = K
		p = bf
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bg = ad
	goto G
I:
	if az != 0 {
		goto ap
	}
	bh = -1
aq:
	*(*uint8)(unsafe.Add(a, uint32(v+445))) = uint8(bh)
	av = N
	goto d
ap:
	bh = 1
	goto aq
K:
	cK = 17882132
	cL = *(*int32)(unsafe.Add(a, _consts[29]))
	bm = cK
	bn = cL
	goto L
N:
	ah = bo
	goto O
P:
	if ah != 0 {
		bY = ah
		aY = ag
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, _consts[43]))
	if cO != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 17882212
ar:
	if uint32(d) <= 76 {
		goto as
	}
	bp = 0
at:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[44]))))
	O = cP + 17809408
	goto Q
as:
	bp = d
	goto at
R:
	B = 0
	cR = m.G1
	if cR == 2 {
		goto au
	}
	x = O
	bq = B
	br = B
	bs = B
	bt = B
	bu = B
av:
	c2 = m.G1
	if c2 == 2 {
		goto aw
	}
	D = B
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	P = bq
	y = br
	E = bs
	F = bt
	ai = bu
az:
	dd = m.G1
	if P != 0 {
		goto aA
	}
	bx = 1
aB:
	if bx != 0 {
		goto aC
	}
	R = x
	aA = P
aD:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
	z = aA
aF:
	do = m.G1
	if do == 0 {
		goto aG
	}
	aj = y
	ak = F
aH:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 3) != 0 {
		goto aI
	}
	al = aj
aJ:
	ds = m.G1
	if ds == 0 {
		goto aK
	}
aL:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(D == 4) != 0 {
		goto aM
	}
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dH = m.G1
	if dH == 1 {
		i = O
		j = c
		k = g
		l = ag
		n = f
		o = d
		p = 2
		goto a
	}
	s = aB
	goto S
au:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 24
	cV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	x = cW
	bq = c1
	br = cX
	bs = cY
	bt = cZ
	bu = c0
	goto av
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = W
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ai
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	aB = 0
	goto e
aw:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	D = c8
	goto ax
ay:
	m.StepsLeft = b - 1
	bv = Fn6046(m, x)
	a = m.M
	b = m.StepsLeft
	bw = bv + 13
	m.StepsLeft = b - 1
	da = Fn1448(m, bw)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = *(*int32)(unsafe.Add(a, _consts[45]))
	P = base.B2i32(da == 0)
	y = db
	E = bv
	F = bw
	ai = dc
	goto az
aA:
	bx = dd
	goto aB
aC:
	de = m.G1
	by = 0
	if base.B2i32(de == by)|base.B2i32(D == by) != 0 {
		goto aP
	}
	Q = P
aQ:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(D == 1) != 0 {
		goto aR
	}
	bA = x
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
	R = bA
	aA = Q
	goto aD
aP:
	m.StepsLeft = b - 1
	df = Fn1440(m, y, ai, 5, F)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		S = x
		T = P
		U = y
		V = F
		W = 0
		goto b
	}
	Q = df
	goto aQ
aR:
	m.StepsLeft = b - 1
	di = Fn4020(m, Q, x, E)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dj = m.G1
	if dj == bz {
		S = x
		T = Q
		U = y
		V = F
		W = bz
		goto b
	}
	bA = di
	goto aS
aT:
	aB = Q
	goto e
aE:
	m.StepsLeft = b - 1
	dm = Fn1440(m, y, ai, 8197, 20)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		S = R
		T = aA
		U = y
		V = F
		W = 2
		goto b
	}
	z = dm
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(z+16))) = E
	aj = E + 1
	ak = z + 12
	goto aH
aI:
	bB = 1
	m.StepsLeft = b - 1
	dq = Fn1544(m, aj, bB)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bB {
		S = R
		T = z
		U = aj
		V = ak
		W = 3
		goto b
	}
	al = dq
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(dt)
	goto aL
aM:
	m.StepsLeft = b - 1
	dv = Fn4020(m, z, R, E)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		S = R
		T = z
		U = al
		V = ak
		W = 4
		goto b
	}
	goto aN
aO:
	aB = z
	goto e
T:
	m.StepsLeft = b - 1
	dJ = Fn4020(m, s, 16920861, 4)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = O
		j = c
		k = g
		l = s
		n = f
		o = d
		p = 3
		goto a
	}
	aC = dJ
	goto U
V:
	aD = 0
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	aF = s
	h = c
	bC = aD
aV:
	dU = m.G1
	if dU == 2 {
		goto aW
	}
	aG = aD
aX:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	bD = aD
	am = bC
aZ:
	d3 = m.G1
	if d3 == 0 {
		goto a0
	}
a1:
	d5 = m.G1
	bE = 0
	if base.B2i32(d5 == bE)|base.B2i32(aG == bE) != 0 {
		goto a2
	}
	aI = h
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
a5:
	an = aI
a6:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aG == 1) != 0 {
		goto a7
	}
	bG = an
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		i = aC
		j = c
		k = g
		l = s
		n = f
		o = d
		p = 4
		goto a
	}
	bK = bJ
	goto W
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aE)))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = dR
	h = dS
	bC = dT
	goto aV
j:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bI
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aF
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = am
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bJ = 0
	goto i
aW:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aG = d0
	goto aX
aY:
	d2 = m.G0
	aH = d2 - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = h
	bD = base.B2i32(h == 0)
	am = aH
	goto aZ
a0:
	if bD != 0 {
		goto k
	}
	if h&3 != 0 {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if d4&31 == 5 {
		an = h
		goto a6
	}
k:
	goto a1
a2:
	m.StepsLeft = b - 1
	d6 = Fn2845(m, h, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bH = h
		bI = 0
		goto j
	}
	aI = d6
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aI
	goto a5
a7:
	m.StepsLeft = b - 1
	ea = Fn4079(m, aF, an)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eb = m.G1
	if eb == bF {
		bH = an
		bI = bF
		goto j
	}
	bG = ea
	goto a8
a9:
	m.G0 = am + 16
	bJ = bG
	goto i
X:
	eo = *(*int32)(unsafe.Add(a, _consts[46]))
	X = eo
	goto Y
Z:
	bL = 0
	eq = m.G1
	if eq == 2 {
		goto ba
	}
	aL = X
	aM = s
	bM = bL
bb:
	ey = m.G1
	if ey == 2 {
		goto bc
	}
	aN = bL
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
	ap = aM
	aq = bM
bf:
	eH = m.G1
	bN = 0
	if base.B2i32(eH == bN)|base.B2i32(aN == bN) != 0 {
		goto bg
	}
	bO = ap
bh:
	eK = m.G1
	if eK != 0 {
		goto bi
	}
	ar = aq + 12
bj:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aN == 1) != 0 {
		goto bk
	}
	bP = ar
bl:
	eO = m.G1
	if eO == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eY = m.G1
	if eY == 1 {
		i = X
		j = c
		k = g
		l = s
		n = f
		o = d
		p = 5
		goto a
	}
	H = bS
	goto aa
ba:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = ev
	aM = ex
	bM = ew
	goto bb
m:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bR
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aq
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 12
	bS = 0
	goto l
bc:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aN = eE
	goto bd
be:
	eG = m.G0
	ao = eG - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aM
	ap = ao + 12
	aq = ao
	goto bf
bg:
	m.StepsLeft = b - 1
	eI = Fn4050(m, ap)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		bQ = ap
		bR = 0
		goto m
	}
	bO = eI
	goto bh
bi:
	ar = bO
	goto bj
bk:
	aO = 1
	m.StepsLeft = b - 1
	eM = Fn2836(m, aO, ar, aL)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == aO {
		bQ = ar
		bR = aO
		goto m
	}
	bP = eM
	goto bl
bm:
	m.G0 = aq + 16
	bS = bP
	goto l
ab:
	m.StepsLeft = b - 1
	e0 = Fn4342(m, 16828788, 5)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = X
		j = c
		k = g
		l = H
		n = f
		o = d
		p = 6
		goto a
	}
	as = e0
	goto ac
ad:
	aQ = 0
	e3 = m.G1
	if e3 == 2 {
		goto bn
	}
	t = H
	aS = as
	aT = c
bo:
	fb = m.G1
	if fb == 2 {
		goto bp
	}
	at = aQ
bq:
	fi = m.G1
	if fi != 0 {
		goto br
	}
	aU = base.B2i32(t == 0)
bs:
	fj = m.G1
	if fj == 0 {
		goto bt
	}
	bU = aU
	bV = aQ
bu:
	fk = m.G1
	if fk == 0 {
		goto bv
	}
bw:
	fl = m.G1
	bW = 0
	if base.B2i32(fl == bW)|base.B2i32(at == bW) != 0 {
		goto bx
	}
f:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(at == 1) != 0 {
		goto by
	}
bz:
	fp = m.G1
	if fp == 0 {
		goto n
	}
c:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(at == 2) != 0 {
		goto bA
	}
bB:
	fs = m.G1
	if fs == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fC = m.G1
	if fC == 1 {
		i = as
		j = c
		k = g
		l = H
		n = f
		o = d
		p = 7
		goto a
	}
	goto ae
bn:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	t = e8
	aS = e9
	aT = fa
	goto bo
g:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aW
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = t
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aT
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 12
	goto n
bp:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	at = fh
	goto bq
br:
	aU = aQ
	goto bs
bt:
	if aU != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = aV & 31
	if bT == 27 {
		goto c
	}
	if aV&2048 != 0 {
		goto c
	}
	bU = aV
	bV = base.B2i32(bT != 5)
	goto bu
bv:
	if bV != 0 {
		goto f
	}
	if bU&49152 == 0 {
		goto f
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4019(m, t)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		aW = 0
		goto g
	}
	goto f
by:
	m.StepsLeft = b - 1
	Fn4817(m, t, aS, aT)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fo = m.G1
	if fo == bX {
		aW = bX
		goto g
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1119(m, t)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		aW = 2
		goto g
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fF&32 != 0 {
		goto bD
	}
	bZ = f
bE:
	aZ = bZ
	goto ah
bD:
	fG = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = fG
	goto bE
ai:
	b0 = 0
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	Y = d
	Z = aZ
	b1 = b0
bG:
	fQ = m.G1
	if fQ == 2 {
		goto bH
	}
	au = b0
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	aa = b1
bK:
	fZ = m.G1
	if fZ|Z != 0 {
		goto bL
	}
	a1 = 2
bM:
	f3 = m.G1
	if f3 == 0 {
		goto bN
	}
	ab = a1
bO:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(au == 1) != 0 {
		goto bP
	}
	a2 = Y
bQ:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(au == 2) != 0 {
		goto bR
	}
	b7 = ab
bS:
	ga = m.G1
	if ga == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gk = m.G1
	if gk == 1 {
		i = bY
		j = c
		k = g
		l = aY
		n = aZ
		o = d
		p = 8
		goto a
	}
	b9 = b8
	goto aj
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	fO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Y = fN
	Z = fP
	b1 = fO
	goto bG
h:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = a5
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aa
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	b8 = 0
	goto o
bH:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	au = fW
	goto bI
bJ:
	fY = m.G0
	b2 = fY - 16
	m.G0 = b2
	aa = b2
	goto bK
bL:
	f0 = m.G1
	b3 = 0
	if base.B2i32(f0 == b3)|base.B2i32(au == b3) != 0 {
		goto bU
	}
	b4 = Z
bV:
	a1 = b4
	goto bM
bU:
	m.StepsLeft = b - 1
	f1 = Fn4002(m, Z)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		a3 = Y
		a4 = Z
		a5 = 0
		goto h
	}
	b4 = f1
	goto bV
bN:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a1
	ab = aa + 12
	goto bO
bP:
	m.StepsLeft = b - 1
	f5 = Fn1109(m, Y)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	f6 = m.G1
	if f6 == b5 {
		a3 = Y
		a4 = ab
		a5 = b5
		goto h
	}
	a2 = f5
	goto bQ
bR:
	b6 = 1
	m.StepsLeft = b - 1
	f8 = Fn2836(m, b6, ab, a2)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == b6 {
		a3 = a2
		a4 = ab
		a5 = 2
		goto h
	}
	b7 = f8
	goto bS
bT:
	m.G0 = aa + 16
	b8 = b7
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w + 12
	goto al
am:
	m.G0 = w + 16
	m.StepsLeft = b
	return av
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, E, h, y, W, X, F, aq, G, Y, H, bh, bi, bj, bk, bl int32
	var bm, bn, i, bo, bp, Z, k, bq, ar, as, br, bs, bt, bu, bv, at int32
	var bw, bx, I, au, by, J, bz, bA, bB, bC, bD, bE, bF, bG, av, bH int32
	var bI, aa, bJ, aw, bK, bL, ab, bM, bN, bO, bP, bQ, bR, ax, bS, bT int32
	var bU, ay, bV, e, bW, bX, K, bY, az, aA, aB, bZ, L, ac, b0, aC int32
	var b1, b2, b3, b4, b5, N, b6, b7, b8, b9, ad, O, P, aD, ca, cb int32
	var cc, cd, ce, cf, cg, ae, ch, ci, aE, A, cj, aF, ck, cl, af, cm int32
	var ag, cn, ah, co, cp, aG, cq, aH, aI, cr, cs, ct, cu, cv, cw, Q int32
	var cx, cy, cz, aJ, aK, cA, ai, cB, c, l, aL, cC, cD, aM, B, R int32
	var f, n, cE, cF, cG, cH, cI, aN, aj, cJ, aO, aP, cK, aQ, cL, cM int32
	var ak, S, cN, aR, cO, T, o, al, cP, aS, cQ, cR, cS, cT, cU, aT int32
	var cV, cW, U, aU, cX, V, cY, cZ, c0, c1, c2, c3, c4, c5, aV, c6 int32
	var c7, am, c8, aW, c9, da, an, db, dc, dd, de, df, dg, aX, dh, di int32
	var dj, aY, dk, C, dl, aZ, dm, dn, ao, do, dp, dq, D, z, dr, ds int32
	var dt, du, dv, ap, dw, dx, dy, a0, a1, dz, p, q, r, s, t, u int32
	var v, w, x, dA, dB, dC, dD, dE, dF, g, dG, dH, dI int32
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	E = l0
	h = l1
	y = l2
	W = l3
	X = j
	F = j
	aq = j
	G = j
	Y = j
	H = j
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	i = j
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	k = aq
m:
	bq = m.G1
	ar = 0
	if base.B2i32(bq == ar)|base.B2i32(i == ar) != 0 {
		goto n
	}
	e = Y
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	K = X
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	L = E
	ac = K
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ai = y
u:
	cB = m.G1
	if cB == 0 {
		a1 = ai
		goto v
	}
	c = L
	l = ai
	aL = ac
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	B = aL
	R = F
	f = G
	n = H
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
E:
	cI = m.G1
	if cI != 0 {
		goto F
	}
	aN = 1
G:
	aj = aN
H:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
J:
	aP = aj
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	T = h
	o = aP
	al = R
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	C = al
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	D = T
	z = l
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	ap = D
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	a0 = z
W:
	a1 = a0
v:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = a7
	h = bg
	y = a8
	W = a9
	X = ba
	F = bc
	aq = bb
	G = bd
	Y = be
	H = bf
	goto i
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = x
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 40
	m.StepsLeft = b
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = bn
	goto k
l:
	bp = m.G0
	Z = bp - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	k = Z
	goto m
n:
	as = 0
	br = m.G1
	if br == 2 {
		goto Y
	}
	I = h
	au = as
Z:
	by = m.G1
	if by != 0 {
		goto aa
	}
	J = 0
ab:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto ac
	}
	av = as
ad:
	if base.B2i32(bz == 0)|base.B2i32(av == 0) != 0 {
		goto ae
	}
	aa = I
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = m.G1
	if bV == 1 {
		p = E
		q = h
		r = y
		s = X
		t = F
		u = G
		v = Y
		w = H
		x = 0
		goto a
	}
	e = ay
	goto o
ah:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = I
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = J
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	ay = 0
	goto b
Y:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	I = bw
	au = bx
	goto Z
aa:
	J = au
	goto ab
ac:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	av = bG
	goto ad
ae:
	m.StepsLeft = b - 1
	bH = Fn604(m, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ah
	}
	aa = bH
	goto af
ag:
	if aa < 0 {
		ab = J
		goto c
	}
	aw = aa & 16777215
	bK = *(*int32)(unsafe.Add(a, _consts[25]))
	if bK <= aw {
		ab = J
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aw*12)+uint32(_consts[26])))
	ab = bL
c:
	ay = ab
	goto b
p:
	bX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = base.B2i32(bX != 1)
	goto q
r:
	if K == 0 {
		goto ai
	}
	aB = K
aj:
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	L = bZ
	ac = aB
	goto s
ai:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	aA = base.B2i32(az&1 == 0)
	if az&1 == 0 {
		c = E
		l = y
		aL = aA
		goto w
	}
	aB = aA
	goto aj
t:
	aC = 0
	b1 = m.G1
	if b1 == 2 {
		goto ak
	}
	ad = L
	O = 16832591
	P = 23
	aD = aC
al:
	ca = m.G1
	if ca == 2 {
		goto am
	}
	ae = aC
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	A = aD
ap:
	cj = m.G1
	aF = 0
	if base.B2i32(cj == aF)|base.B2i32(ae == aF) != 0 {
		goto aq
	}
	af = O
ar:
	cm = m.G1
	if cm == 0 {
		goto as
	}
	ag = af
at:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
	aG = P
av:
	cq = m.G1
	if cq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 1
	cA = m.G1
	if cA == aK {
		p = L
		q = h
		r = y
		s = ac
		t = F
		u = G
		v = e
		w = H
		x = aK
		goto a
	}
	ai = aJ
	goto u
ak:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ad = b6
	O = b9
	P = b7
	aD = b8
	goto al
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aI
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aJ = 0
	goto d
am:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto an
ao:
	ci = m.G0
	aE = ci - 16
	m.G0 = aE
	A = aE
	goto ap
aq:
	m.StepsLeft = b - 1
	ck = Fn3997(m, O, P)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aH = O
		aI = 0
		goto e
	}
	af = ck
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = af
	ag = A + 12
	goto at
au:
	ah = 1
	m.StepsLeft = b - 1
	co = Fn2836(m, ah, ag, ad)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == ah {
		aH = ag
		aI = ah
		goto e
	}
	aG = co
	goto av
aw:
	m.G0 = A + 16
	aJ = aG
	goto d
x:
	cD = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	aM = base.I32_extend16_s(cD<<8) >> 14
	B = 0
	R = aM
	f = c + 396
	n = aM + 1
	goto y
z:
	switch n {
	case 0:
		aP = B
		goto K
	case 1:
		aj = B
		goto H
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	goto A
B:
	m.StepsLeft = b - 1
	Fn1035(m, 16861665, k)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = c
		q = h
		r = l
		s = B
		t = R
		u = f
		v = e
		w = n
		x = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aN = B
	goto G
I:
	if aj != 0 {
		goto ax
	}
	aO = -1
ay:
	*(*uint8)(unsafe.Add(a, uint32(f+49))) = uint8(aO)
	goto J
ax:
	aO = 1
	goto ay
L:
	aQ = h + 12
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cL&32 != 0 {
		goto az
	}
	ak = aQ
aA:
	S = c + 452
	cN = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(S))) = ak
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	cO = Fn6046(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5583(m, f+24, aR, cO)
	a = m.M
	b = m.StepsLeft
	T = c + 520
	o = S
	al = ak
	goto M
az:
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ak = cM
	goto aA
N:
	aS = 0
	cQ = m.G1
	if cQ == 2 {
		goto aB
	}
	U = l
	aU = aS
aC:
	cX = m.G1
	if cX != 0 {
		goto aD
	}
	V = 0
aE:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	aV = aS
aG:
	if base.B2i32(cY == 0)|base.B2i32(aV == 0) != 0 {
		goto aH
	}
	am = U
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		p = c
		q = T
		r = l
		s = o
		t = al
		u = f
		v = e
		w = n
		x = 3
		goto a
	}
	C = aY
	goto O
aK:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = V
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	aY = 0
	goto f
aB:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	cW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	U = cV
	aU = cW
	goto aC
aD:
	V = aU
	goto aE
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aV = c5
	goto aG
aH:
	m.StepsLeft = b - 1
	c6 = Fn604(m, U)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aK
	}
	am = c6
	goto aI
aJ:
	if am < 0 {
		an = V
		goto g
	}
	aW = am & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c9 <= aW {
		an = V
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(aW*12)+uint32(_consts[26])))
	an = da
g:
	aY = an
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	aZ = l + 12
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if dm&32 != 0 {
		goto aL
	}
	ao = aZ
aM:
	m.StepsLeft = b - 1
	do = Fn6046(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5583(m, f+8, ao, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(c+440))) = 2
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = dp
	z = dq
	goto Q
aL:
	dn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ao = dn
	goto aM
R:
	m.StepsLeft = b - 1
	Fn5618(m, c, D, z, f)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		p = c
		q = D
		r = z
		s = o
		t = C
		u = f
		v = e
		w = n
		x = 4
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn5626(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = c
		q = D
		r = z
		s = o
		t = C
		u = f
		v = e
		w = n
		x = 5
		goto a
	}
	ap = du
	goto U
V:
	m.StepsLeft = b - 1
	dx = Fn2311(m, c, ap, W)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		p = c
		q = ap
		r = z
		s = o
		t = C
		u = f
		v = e
		w = n
		x = 6
		goto a
	}
	a0 = dx
	goto W
X:
	m.G0 = k + 16
	m.StepsLeft = b
	return a1
}
func Fn2412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var c, h, f, z, k, ab, ac, ad, ae, aN, aO, aP, aQ, aR, aS, aT int32
	var i, aU, aV, af, ag, aW, aX, u, A, B, D, aY, ah, aZ, a0, a1 int32
	var a2, a3, a4, a5, ai, a6, aj, E, a7, a8, F, P, G, H, a9, I int32
	var Q, ba, ak, bb, bc, bd, be, bf, bg, bh, R, bi, d, bj, bk, J int32
	var bl, bm, e, bn, al, bo, bp, bq, K, br, am, S, T, bs, an, bt int32
	var bu, v, bv, ao, ap, L, N, bw, bx, by, O, bz, bA, aq, bB, bC int32
	var w, bD, U, ar, as, l, V, bE, at, au, bF, bG, x, bH, av, bI int32
	var W, bJ, aw, bK, bL, C, bM, ax, X, Y, Z, aa, ay, bN, bO, bP int32
	var n, o, p, q, r, s, t, bQ, bR, bS, bT, bU, bV, j, bW, bX int32
	var bY int32
	_ = a9
	y = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	c = l0
	h = l1
	f = l2
	z = l3
	k = l4
	ab = y
	ac = y
	ad = y
	ae = y
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	i = y
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	u = ab
	A = ac
	B = ad
	D = ae
i:
	aY = m.G1
	ah = 0
	if base.B2i32(aY == ah)|base.B2i32(i == ah) != 0 {
		goto j
	}
	d = A
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	J = u
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	e = J
o:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	K = h
s:
	br = m.G1
	if K != 0 {
		goto t
	}
	am = 1
u:
	if am != 0 {
		goto v
	}
	L = K
	N = k
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
	O = L
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	w = N
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
	l = O
	V = f
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 5) != 0 {
		goto F
	}
	x = w
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	W = V
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 6) != 0 {
		goto J
	}
	C = c
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	X = C
	Y = l
	Z = W
	aa = x
	ay = e
M:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 7) != 0 {
		goto N
	}
b:
	bP = m.G1
	if bP == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 36
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aE
	h = aM
	f = aF
	z = aG
	k = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	goto e
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = t
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = D
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 36
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto g
h:
	aV = m.G0
	af = aV - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(k+44)))
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(ag+364)))
	u = ag + 332
	A = aX
	B = af
	D = aW
	goto i
j:
	aZ = m.G1
	if aZ == 2 {
		goto Q
	}
	ai = 0
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
T:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(ai == ak) != 0 {
		goto U
	}
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		n = c
		o = h
		p = f
		q = k
		r = u
		s = A
		t = 0
		goto a
	}
	d = R
	goto k
X:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	R = 0
	goto c
Q:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ai = a5
	goto R
S:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(uint32(aj) <= uint32(D)) {
		goto T
	}
	E = D - aj
	a7 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	F = 0
	P = a7 - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(uint32(P-F)>>1) + F
	H = *(*int32)(unsafe.Add(a, uint32(a8+G<<2)))
	if H == E {
		goto Z
	}
	a9 = base.B2i32(uint32(H) < uint32(E))
	if uint32(H) < uint32(E) {
		goto aa
	}
	I = F
ab:
	if uint32(H) < uint32(E) {
		goto ac
	}
	Q = G - 1
ad:
	if uint32(I) <= uint32(Q) {
		F = I
		P = Q
		goto Y
	}
	R = I + A - 1
	goto c
Z:
	R = A + G
	goto c
aa:
	I = G + 1
	goto ab
ac:
	Q = P
	goto ad
U:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	J = base.B2i32(bk != 82)
	goto m
n:
	if J != 0 {
		X = c
		Y = h
		Z = f
		aa = k
		ay = J
		goto M
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e = bm
	goto o
p:
	m.StepsLeft = b - 1
	Fn2271(m, c, h, f, 0, k)
	a = m.M
	b = m.StepsLeft
	al = 1
	bo = m.G1
	if bo == al {
		n = c
		o = h
		p = f
		q = k
		r = e
		s = d
		t = al
		goto a
	}
	goto q
r:
	bq = *(*int32)(unsafe.Add(a, _consts[47]))
	K = bq
	goto s
t:
	am = br
	goto u
v:
	S = K
	T = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	v = S
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	ap = T
ai:
	L = v
	N = ap
	goto w
af:
	an = 2
	m.StepsLeft = b - 1
	bt = Fn4342(m, 16897136, an)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = c
		o = S
		p = f
		q = T
		r = e
		s = d
		t = an
		goto a
	}
	v = bt
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[47])) = v
	ao = base.B2i32(v == 0)
	if v == 0 {
		S = v
		T = ao
		goto ae
	}
	ap = ao
	goto ai
x:
	m.StepsLeft = b - 1
	bx = Fn4347(m, L)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = c
		o = L
		p = f
		q = N
		r = e
		s = d
		t = 3
		goto a
	}
	O = bx
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(B))) = O
	goto A
B:
	aq = 1
	m.StepsLeft = b - 1
	bB = Fn2247(m, c, d, e, 15, aq, B)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == aq {
		n = c
		o = O
		p = f
		q = N
		r = e
		s = d
		t = 4
		goto a
	}
	w = bB
	goto C
D:
	U = f + 12
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	as = ar + 4
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	l = U
	V = as
	goto E
F:
	at = 0
	au = 1
	m.StepsLeft = b - 1
	bF = Fn2281(m, c, d, e, 140, 3, at, au, at)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == au {
		n = c
		o = l
		p = V
		q = w
		r = e
		s = d
		t = 5
		goto a
	}
	x = bF
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = av
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(av+4))) = x
	bI = base.B2i32(z == 0)
	if z == 0 {
		goto b
	}
	W = bI
	goto I
J:
	aw = 0
	m.StepsLeft = b - 1
	bK = Fn2244(m, c, d, e, 39, aw, aw)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		n = c
		o = l
		p = W
		q = x
		r = e
		s = d
		t = 6
		goto a
	}
	C = bK
	goto K
L:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = C
	goto b
N:
	m.StepsLeft = b - 1
	Fn2271(m, X, Y, Z, z, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = X
		o = Y
		p = Z
		q = aa
		r = ay
		s = d
		t = 7
		goto a
	}
	goto b
O:
	m.G0 = B + 16
	goto P
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aF, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, f, p, q, r, E, F, G, H, af, ag, ah int32
	var I, J, K, aY, aZ, a0, a1, a2, a3, a4, s, a5, ai, a6, a7, i int32
	var l, n, a8, aj, a9, ba, bb, bc, bd, be, bf, ak, bg, al, t, bh int32
	var bi, u, L, v, w, bj, x, N, bk, am, bl, bm, bn, bo, bp, bq int32
	var br, O, bs, an, bt, bu, bv, P, Q, ao, ap, R, j, y, z, o int32
	var bw, S, aq, T, A, B, bx, U, by, bz, g, bA, V, ar, C, as int32
	var D, bB, h, W, at, au, av, bC, aw, ax, X, bD, ay, k, az, aA int32
	var Y, bE, bF, bG, aB, bH, aC, aD, aE, Z, aa, ab, ac, ad, ae, bI int32
	var bJ, bK, bL, bM, bN, d, bO, bP, bQ int32
	_ = bj
	e = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	f = l0
	p = l1
	q = l2
	r = l3
	E = l4
	F = l5
	G = l6
	H = l7
	af = e
	ag = e
	ah = e
	I = e
	J = e
	K = e
d:
	aY = m.G1
	if aY == 2 {
		goto e
	}
	s = e
f:
	a5 = m.G1
	if a5 == 0 {
		goto g
	}
	i = af
	l = ag
	n = ah
h:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(s == aj) != 0 {
		goto i
	}
	an = i
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	R = an
	j = l
	y = n
	z = I
	o = J
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	A = R
	B = j
n:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
	g = A
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	ar = y
r:
	C = g
	as = B
	D = ar
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	k = C
	az = as
	aA = D
	Y = z
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	aB = f
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 56
	aJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aK
	p = aX
	q = aL
	r = aM
	E = aN
	F = aO
	G = aP
	H = aR
	af = aS
	ag = aT
	ah = aU
	I = aV
	J = aW
	K = aQ
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 56
	m.StepsLeft = b
	return 0
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	s = a4
	goto f
g:
	ai = *(*int32)(unsafe.Add(a, uint32(p+44)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai+364)))
	i = ai + 332
	l = a7
	n = a6
	goto h
i:
	a9 = m.G1
	if a9 == 2 {
		goto y
	}
	ak = 0
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
B:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(ak == am) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		Z = i
		aa = l
		ab = n
		ac = I
		ad = J
		ae = 0
		goto a
	}
	an = O
	goto j
F:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	O = 0
	goto b
y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(uint32(al) <= uint32(n)) {
		goto B
	}
	t = n - al
	bh = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	u = 0
	L = bh - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(uint32(L-u)>>1) + u
	w = *(*int32)(unsafe.Add(a, uint32(bi+v<<2)))
	if w == t {
		goto H
	}
	bj = base.B2i32(uint32(w) < uint32(t))
	if uint32(w) < uint32(t) {
		goto I
	}
	x = u
J:
	if uint32(w) < uint32(t) {
		goto K
	}
	N = v - 1
L:
	if uint32(x) <= uint32(N) {
		u = x
		L = N
		goto G
	}
	O = x + l - 1
	goto b
H:
	O = l + v
	goto b
I:
	x = v + 1
	goto J
K:
	N = L
	goto L
C:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto F
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bu&4 != 0 {
		goto M
	}
	P = 0
N:
	Q = *(*int32)(unsafe.Add(a, uint32(P+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	R = base.B2i32(uint32(ap) < uint32(ao+36))
	j = ap
	y = ao
	z = P
	o = Q
	goto l
M:
	bv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	P = bv
	goto N
m:
	if R == 0 {
		goto O
	}
	if uint32(j) <= 35 {
		goto P
	}
	T = j
Q:
	A = T + 12
	B = T
	goto n
O:
	C = o
	as = j
	D = y
	goto s
P:
	S = j
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = S << 1
	if uint32(S) < 18 {
		S = aq
		goto R
	}
	T = aq
	goto Q
o:
	U = 1
	m.StepsLeft = b - 1
	by = Fn1544(m, A, U)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == U {
		Z = A
		aa = B
		ab = y
		ac = z
		ad = o
		ae = U
		goto a
	}
	g = by
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(z+32))) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = B
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	ar = V
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = D + 36
	h = C + D
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h+16))) = W
	at = 12
	au = h + at
	av = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bC = *(*int32)(unsafe.Add(a, uint32(f+at)))
	aw = bC + 56
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + av
	*(*int32)(unsafe.Add(a, uint32(h+40))) = W
	*(*int64)(unsafe.Add(a, uint32(h+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(h+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+24))) = ax
	X = h + 44
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ay = bD & 240
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ay)
	k = au
	az = X
	aA = ay
	Y = W
	goto u
v:
	m.StepsLeft = b - 1
	bF = Fn2304(m, f, p, q, r, k, E, F, G, K, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		Z = k
		aa = az
		ab = aA
		ac = Y
		ad = o
		ae = 2
		goto a
	}
	aB = bF
	goto w
x:
	if aB != 0 {
		goto S
	}
	aE = Y
T:
	m.StepsLeft = b
	return aE
S:
	aC = r + 12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(aC))) = k
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = k
	aE = 1
	goto T
}
func Fn2441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, au, av, aw, ax, ay, q, az, aA, aB, aC, aD, c, U, V, W int32
	var H, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, X, aN, aO, y, l int32
	var r, aP, Y, I, J, aQ, Z, aR, aS, n, aT, aa, ab, z, A, aU int32
	var ac, aV, aW, aX, aY, aZ, K, a0, a1, a2, B, L, ad, a3, a4, a5 int32
	var a6, a7, a8, a9, ae, ba, bb, N, bc, af, ag, bd, be, ah, bf, bg int32
	var bh, bi, bj, bk, bl, O, bm, bn, bo, ai, aj, bp, P, bq, br, C int32
	var ak, bs, bt, bu, o, bv, bw, bx, D, k, by, al, Q, bz, bA, bB int32
	var s, bC, E, bD, bE, am, bF, bG, d, bH, an, t, ao, ap, bI, R int32
	var bJ, bK, bL, S, bM, aq, ar, bN, u, v, F, bO, as, bP, bQ, bR int32
	var bS, at, T, bT, bU, bV, G, bW, bX, bY, w, bZ, f, g, h, i int32
	var j, b0, b1, b2, b3, b4, b5, x, b6, b7, b8 int32
	p = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	c = l0
	U = p
	V = p
	W = p
	H = p
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	e = p
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	y = U
	l = V
	r = W
k:
	aP = m.G1
	if y != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	z = y
	A = H
o:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	P = z
q:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto r
	}
	C = base.B2i32(P == 0)
s:
	if C != 0 {
		goto t
	}
	ak = 1
u:
	if ak == 0 {
		w = c
		goto b
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	o = l
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	D = C
	k = A
y:
	by = m.G1
	if D != 0 {
		goto z
	}
	al = 1
A:
	if al != 0 {
		goto B
	}
	E = D
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	d = E
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	R = o
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	S = c
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	u = S
	v = d
	F = R
M:
	bO = m.G1
	if v != 0 {
		goto N
	}
	as = 1
O:
	if as != 0 {
		goto P
	}
	T = v
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	G = u
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	w = G
b:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = az
	U = aD
	V = aA
	W = aB
	H = aC
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e = aK
	goto i
j:
	aM = m.G0
	X = aM - 16
	m.G0 = X
	aN = *(*int32)(unsafe.Add(a, _consts[48]))
	aO = *(*int32)(unsafe.Add(a, _consts[49]))
	y = aO
	l = aN
	r = X
	goto k
l:
	Y = aP
	goto m
n:
	I = y
	J = H
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(e == Z) != 0 {
		goto Y
	}
	n = I
Z:
	aT = m.G1
	if aT == 0 {
		goto aa
	}
	ab = J
ab:
	z = n
	A = ab
	goto o
Y:
	m.StepsLeft = b - 1
	aR = Fn4342(m, 16836408, 9)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = c
		g = I
		h = l
		i = J
		j = 0
		goto a
	}
	n = aR
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[49])) = n
	aa = base.B2i32(n == 0)
	if n == 0 {
		I = n
		J = aa
		goto X
	}
	ab = aa
	goto ab
p:
	ac = 0
	aV = m.G1
	if aV == 2 {
		goto ac
	}
	B = l
	L = z
	ad = ac
ad:
	a3 = m.G1
	if a3 == 2 {
		goto ae
	}
	ae = ac
af:
	ba = m.G1
	if ba == 0 {
		goto ag
	}
	N = ad
ah:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(ae == af) != 0 {
		goto ai
	}
	ah = B
aj:
	bf = m.G1
	if bf == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 1
	bp = m.G1
	if bp == aj {
		f = c
		g = z
		h = l
		i = A
		j = aj
		goto a
	}
	P = ai
	goto q
ac:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	B = a0
	L = a1
	ad = a2
	goto ad
al:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	ai = 0
	goto d
ae:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = a9
	goto af
ag:
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bb
	goto ah
ai:
	ag = 0
	m.StepsLeft = b - 1
	bd = Fn4926(m, N, B, L, ag)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto al
	}
	ah = bd
	goto aj
ak:
	ai = ah
	goto d
r:
	C = P
	goto s
t:
	ak = bq
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn2445(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		f = c
		g = C
		h = l
		i = A
		j = 2
		goto a
	}
	o = bt
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	D = bx
	k = bw
	goto y
z:
	al = by
	goto A
B:
	Q = D
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto an
	}
	s = Q
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
aq:
	E = s
	goto C
an:
	m.StepsLeft = b - 1
	bA = Fn4342(m, 16836408, 9)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = c
		g = Q
		h = o
		i = k
		j = 3
		goto a
	}
	s = bA
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[50])) = s
	if s == 0 {
		Q = s
		goto am
	}
	goto aq
D:
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	goto E
F:
	am = 1
	m.StepsLeft = b - 1
	bF = Fn5050(m, k, E, am, r)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == am {
		f = c
		g = E
		h = o
		i = k
		j = 4
		goto a
	}
	d = bF
	goto G
H:
	if d == o {
		w = c
		goto b
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	t = d + 4
c:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, _consts[48]))
	bI = base.B2i32(ao != ap)
	if ao != ap {
		w = c
		goto b
	}
	R = bI
	goto I
e:
	switch d {
	case 0:
		t = 17863916
		goto c
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if d&1 != 0 {
		goto at
	}
	an = 17865128
au:
	t = an
	goto c
as:
	t = 17863912
	goto c
ar:
	t = 17863908
	goto c
at:
	an = 17863836
	goto au
J:
	m.StepsLeft = b - 1
	bK = Fn1043(m, d, 17117908)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = c
		g = d
		h = R
		i = k
		j = 5
		goto a
	}
	S = bK
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	ar = aq + 8
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	u = aq
	v = bN
	F = ar
	goto M
N:
	as = bO
	goto O
P:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 6) != 0 {
		goto av
	}
aw:
	bR = m.G1
	if bR != 0 {
		goto ax
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	at = bS
ay:
	T = at
	goto Q
av:
	m.StepsLeft = b - 1
	Fn2265(m, u)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = u
		g = v
		h = F
		i = k
		j = 6
		goto a
	}
	goto aw
ax:
	at = v
	goto ay
R:
	bU = *(*int32)(unsafe.Add(a, uint32(T+60)))
	if bU != 0 {
		w = u
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[9]))
	G = bV
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16851226, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = G
		g = T
		h = F
		i = k
		j = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = r + 16
	m.StepsLeft = b
	return w
}
func Fn2471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ba, bb, bc, bd, be, ao, bf, bg, W, X, bh, bi, bj, bk, bl int32
	var bm, bn, Y, bo, ap, bp, bq, br, bs, bt, l, bu, bv, bw, bx, by int32
	var bz, E, Z, aa, aq, ab, F, bA, bB, bC, bD, bE, bF, bG, i, bH int32
	var bI, ar, e, bJ, as, G, bK, bL, bM, bN, bO, H, bP, bQ, bR, bS int32
	var j, c, g, at, bT, bU, bV, bW, bX, bY, bZ, w, b0, au, av, x int32
	var b1, ac, y, b2, aw, ax, b3, b4, z, b5, b6, A, B, b7, ay, b8 int32
	var az, b9, I, ca, J, cb, aA, cc, cd, ad, ce, aB, aC, ae, aD, cf int32
	var aE, aF, aG, aH, cg, ch, af, ci, cj, ck, K, L, N, O, P, cl int32
	var cm, cn, co, cp, cq, Q, cr, cs, ct, ag, cu, d, cv, aI, cw, aJ int32
	var cx, aK, R, ah, f, cy, ai, cz, cA, cB, cC, cD, aL, cE, cF, S int32
	var aM, cG, cH, cI, cJ, cK, cL, cM, aN, cN, aO, k, aP, cO, cP, cQ int32
	var aQ, cR, cS, aj, cT, aR, cU, cV, cW, cX, cY, cZ, c0, aS, c1, c2 int32
	var c3, aT, aU, c4, aV, c5, aW, aX, C, T, n, c6, aY, aZ, c7, c8 int32
	var a0, ak, U, c9, da, db, al, o, D, dc, dd, de, df, dg, dh, am int32
	var di, a1, a2, a3, dj, dk, an, dl, dm, dn, p, q, r, s, t, u int32
	var do, dp, dq, dr, ds, dt, v, du, dv, dw, a4, dx, V, dy, dz, a5 int32
	var dA, a6, dB, a7, a8, dC, dD, dE, dF, dG, dH, a9, dI, dJ, dK int32
	h = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	W = l0
	X = l1
k:
	bh = m.G1
	if bh == 2 {
		goto l
	}
	Y = h
m:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(Y == ap) != 0 {
		goto n
	}
	V = W
o:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(Y == 1) != 0 {
		goto p
	}
	a6 = V
q:
	dB = m.G1
	if dB == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	W = bf
	X = bg
	goto k
e:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a8
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = X
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	m.StepsLeft = b
	return 0
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Y = bn
	goto m
n:
	bp = m.G1
	if bp == 2 {
		goto s
	}
	E = X
	Z = h
	aa = h
	aq = h
	ab = h
	F = h
t:
	bA = m.G1
	if bA == 2 {
		goto u
	}
	i = h
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	e = aq
x:
	bJ = m.G1
	as = 0
	if base.B2i32(bJ == as)|base.B2i32(i == as) != 0 {
		goto y
	}
	d = ab
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	R = E
	ah = Z
	f = aa
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	aV = R
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	C = aV
	T = ah
	n = F
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	ak = C
	U = T
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	o = ak
	D = U
L:
	dc = m.G1
	if dc == 0 {
		goto M
	}
N:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	am = f
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	a1 = o
	a2 = D
	a3 = am
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	an = a1
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dx = m.G1
	if dx == 1 {
		a7 = W
		a8 = 0
		goto e
	}
	V = a4
	goto o
s:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = bu
	Z = bv
	aa = bz
	aq = bw
	ab = bx
	F = by
	goto t
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = u
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	a4 = 0
	goto f
u:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	i = bG
	goto v
w:
	bI = m.G0
	ar = bI - 16
	m.G0 = ar
	e = ar
	goto x
y:
	G = 0
	bK = m.G1
	if bK == 2 {
		goto Y
	}
	j = G
	c = 44
	g = 17112084
	at = G
Z:
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	w = G
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
	av = G
	x = at
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	y = x
af:
	b2 = m.G1
	aw = 0
	if base.B2i32(b2 == aw)|base.B2i32(w == aw) != 0 {
		goto ag
	}
	z = g
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	A = z
	B = y
g:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 1) != 0 {
		goto aj
	}
	I = A
ak:
	ca = m.G1
	if ca != 0 {
		goto al
	}
	J = I + 16
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(w == 2) != 0 {
		goto an
	}
	ad = c
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
aq:
	aB = J
	aC = ad
	ae = I
	aD = B
ar:
	cf = m.G1
	if cf == 0 {
		goto as
	}
	aE = aB
	aF = aC
	aG = ae
	aH = aD
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	af = aE
av:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(w == 3) != 0 {
		goto aw
	}
ax:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		p = E
		q = Z
		r = aa
		s = ab
		t = F
		u = 0
		goto a
	}
	d = ag
	goto z
Y:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = bP
	c = bQ
	g = bR
	at = bS
	goto Z
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = P
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	ag = 0
	goto d
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	w = bZ
	goto ab
ac:
	au = *(*int32)(unsafe.Add(a, uint32(g+32)))
	av = base.B2i32(au&2 == 0)
	x = au
	goto ad
ae:
	if av != 0 {
		A = g
		B = x
		goto g
	}
	if x&1 == 0 {
		aE = j
		aF = c
		aG = g
		aH = x
		goto at
	}
	ac = c + 16
	if 320 < uint32(ac) {
		A = g
		B = ac
		goto g
	}
	y = ac
	goto af
ag:
	ax = 0
	m.StepsLeft = b - 1
	b3 = Fn1446(m, j, 2, ax, g, y)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		K = j
		L = c
		N = g
		O = y
		P = ax
		goto b
	}
	z = b3
	goto ah
ai:
	b6 = base.B2i32(c == 0)
	if c == 0 {
		aB = b6
		aC = c
		ae = z
		aD = y
		goto ar
	}
	base.MemoryFill(m, z+16, int32(0), c)
	ag = z
	goto d
aj:
	ay = 0
	m.StepsLeft = b - 1
	b8 = Fn1446(m, j, ay, ay, A, 20)
	a = m.M
	b = m.StepsLeft
	az = 1
	b9 = m.G1
	if b9 == az {
		K = j
		L = c
		N = A
		O = B
		P = az
		goto b
	}
	I = b8
	goto ak
al:
	J = j
	goto am
an:
	aA = 1
	m.StepsLeft = b - 1
	cc = Fn1441(m, aA, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aA {
		K = J
		L = c
		N = I
		O = B
		P = 2
		goto b
	}
	ad = cc
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	goto aq
as:
	ag = ae
	goto d
au:
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	af = ch
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, af, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		K = af
		L = aF
		N = aG
		O = aH
		P = 3
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aI = d + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	aJ = cw & 2
	if aJ == 0 {
		goto az
	}
	aK = aI
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	R = e + 12
	ah = aJ
	f = aK
	goto B
az:
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = cx
	goto aA
C:
	ai = 0
	cz = m.G1
	if cz == 2 {
		goto aB
	}
	S = R
	aM = ai
aC:
	cG = m.G1
	if cG == 2 {
		goto aD
	}
	aN = ai
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	k = aM
	aP = ai
aG:
	cO = m.G1
	if cO == 0 {
		goto aH
	}
aI:
	cQ = m.G1
	aQ = 0
	if base.B2i32(cQ == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aJ
	}
	aj = k
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
aM:
	aR = aj
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = 1
	c4 = m.G1
	if c4 == aU {
		p = R
		q = ah
		r = f
		s = d
		t = F
		u = aU
		goto a
	}
	aV = aT
	goto D
aB:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	cF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	S = cE
	aM = cF
	goto aC
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = k
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	aT = 0
	goto h
aD:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aN = cM
	goto aE
aF:
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	k = aO
	aP = base.B2i32(aO == 0)
	goto aG
aH:
	if aP != 0 {
		goto i
	}
	if k&3 != 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if cP&31 == 5 {
		aR = k
		goto aN
	}
i:
	goto aI
aJ:
	m.StepsLeft = b - 1
	cR = Fn2845(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aP
	}
	aj = cR
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(S))) = aj
	goto aM
aO:
	aT = aR
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	C = aW
	T = base.B2i32(aX <= 39)
	n = aX
	goto F
G:
	if T != 0 {
		a1 = C
		a2 = T
		a3 = f
		goto S
	}
	aY = C + 12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	c7 = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto aQ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = c8
aR:
	ak = c7
	U = a0
	goto H
aQ:
	a0 = aY
	goto aR
I:
	m.StepsLeft = b - 1
	Fn2268(m, f, d, U, n)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = ak
		q = U
		r = f
		s = d
		t = n
		u = 2
		goto a
	}
	goto J
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = al
	o = al
	D = base.B2i32(al == 0)
	goto L
M:
	if D != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1499(m, d, o)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		p = o
		q = D
		r = f
		s = d
		t = n
		u = 3
		goto a
	}
	goto c
P:
	m.StepsLeft = b - 1
	dg = Fn2267(m, f, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = o
		q = D
		r = f
		s = d
		t = n
		u = 4
		goto a
	}
	am = dg
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 8
	m.G0 = e + 16
	a4 = am
	goto f
T:
	dk = *(*int32)(unsafe.Add(a, _consts[23]))
	an = dk
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, an, 16791353, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		p = an
		q = a2
		r = a3
		s = d
		t = n
		u = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	dz = Fn2445(m, V)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dA = m.G1
	if dA == a5 {
		a7 = V
		a8 = a5
		goto e
	}
	a6 = dz
	goto q
r:
	m.StepsLeft = b
	return a6
}
func Fn2472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, av, bq, br, aa, ab, bs, bt, bu, bv, bw int32
	var bx, by, bz, aw, bA, bB, bC, bD, bE, l, bF, bG, bH, bI, bJ, bK int32
	var E, ac, ad, ax, ae, F, bL, bM, bN, bO, bP, bQ, bR, h, bS, bT int32
	var ay, e, bU, az, G, bV, bW, bX, bY, bZ, H, b0, b1, b2, b3, i int32
	var c, g, aA, b4, b5, b6, b7, b8, b9, ca, v, cb, aB, aC, w, cc int32
	var af, x, cd, aD, aE, ce, cf, y, cg, ch, z, A, ci, aF, cj, aG int32
	var ck, I, cl, J, cm, aH, cn, co, ag, cp, aI, aJ, ah, aK, cq, aL int32
	var aM, aN, aO, cr, cs, ai, ct, cu, cv, K, L, N, O, P, cw, cx int32
	var cy, cz, cA, cB, Q, cC, cD, cE, aj, cF, d, cG, aP, cH, aQ, cI int32
	var aR, R, f, ak, cJ, al, cK, cL, cM, cN, cO, aS, cP, cQ, S, aT int32
	var cR, cS, cT, cU, cV, cW, cX, aU, cY, aV, j, aW, cZ, c0, c1, aX int32
	var c2, c3, am, c4, aY, c5, c6, c7, c8, c9, da, db, aZ, dc, dd, de int32
	var a0, a1, df, a2, dg, a3, a4, B, T, n, dh, a5, a6, di, dj, a7 int32
	var an, U, dk, dl, dm, ao, C, D, dn, do, dp, dq, dr, a8, ds, dt int32
	var V, W, du, ap, dv, dw, dx, dy, dz, X, dA, dB, dC, dD, Y, aq int32
	var a9, ba, dE, dF, dG, dH, dI, dJ, dK, bb, dL, dM, dN, ar, as, dO int32
	var bc, dP, dQ, bd, dR, dS, dT, dU, dV, dW, dX, Z, dY, dZ, d0, be int32
	var d1, at, d2, bf, bg, bh, d3, d4, au, d5, d6, d7, o, p, q, r int32
	var s, t, d8, d9, ea, eb, ec, ed, u, ee, ef, eg, bi, eh, bj, ei int32
	var ej, ek, el, em, en, eo, bk, ep, eq, er int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	aa = l0
	ab = l1
k:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto l
	}
	aw = 0
m:
	if base.B2i32(bs == 0)|base.B2i32(aw == 0) != 0 {
		goto n
	}
	bj = aa
o:
	ei = m.G1
	if ei == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	br = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aa = bq
	ab = br
	goto k
q:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aa
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ab
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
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
	aw = bz
	goto m
n:
	bA = m.G1
	if bA == 2 {
		goto r
	}
	E = ab
	ac = k
	ad = k
	ax = k
	ae = k
	F = k
s:
	bL = m.G1
	if bL == 2 {
		goto t
	}
	h = k
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	e = ax
w:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(h == az) != 0 {
		goto x
	}
	d = ae
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	R = E
	f = ac
	ak = ad
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	a2 = R
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	B = a2
	T = ak
	n = F
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	an = B
	U = T
G:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	C = an
	D = U
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
c:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	V = C
	W = f
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	at = W
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	bf = V
	bg = at
	bh = D
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
	au = bf
V:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	d7 = m.G1
	if d7 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eh = m.G1
	if eh == 1 {
		goto q
	}
	bj = bi
	goto o
r:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = bF
	ac = bK
	ad = bG
	ax = bH
	ae = bI
	F = bJ
	goto s
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = t
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 24
	bi = 0
	goto e
t:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	h = bR
	goto u
v:
	bT = m.G0
	ay = bT - 16
	m.G0 = ay
	e = ay
	goto w
x:
	G = 0
	bV = m.G1
	if bV == 2 {
		goto Z
	}
	i = G
	c = 44
	g = 17112084
	aA = G
aa:
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	v = G
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
	aC = G
	w = aA
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	x = w
ag:
	cd = m.G1
	aD = 0
	if base.B2i32(cd == aD)|base.B2i32(v == aD) != 0 {
		goto ah
	}
	y = g
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	z = y
	A = x
f:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	I = z
al:
	cl = m.G1
	if cl != 0 {
		goto am
	}
	J = I + 16
an:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
	ag = c
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
ar:
	aI = J
	aJ = ag
	ah = I
	aK = A
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
	aL = aI
	aM = aJ
	aN = ah
	aO = aK
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	ai = aL
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(v == 3) != 0 {
		goto ax
	}
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		o = E
		p = ac
		q = ad
		r = ae
		s = F
		t = 0
		goto a
	}
	d = aj
	goto y
Z:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = b0
	c = b1
	g = b2
	aA = b3
	goto aa
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = P
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aj = 0
	goto d
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	v = ca
	goto ac
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aC = base.B2i32(aB&2 == 0)
	w = aB
	goto ae
af:
	if aC != 0 {
		z = g
		A = w
		goto f
	}
	if w&1 == 0 {
		aL = i
		aM = c
		aN = g
		aO = w
		goto au
	}
	af = c + 16
	if 320 < uint32(af) {
		z = g
		A = af
		goto f
	}
	x = af
	goto ag
ah:
	aE = 0
	m.StepsLeft = b - 1
	ce = Fn1446(m, i, 2, aE, g, x)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		K = i
		L = c
		N = g
		O = x
		P = aE
		goto b
	}
	y = ce
	goto ai
aj:
	ch = base.B2i32(c == 0)
	if c == 0 {
		aI = ch
		aJ = c
		ah = y
		aK = x
		goto as
	}
	base.MemoryFill(m, y+16, int32(0), c)
	aj = y
	goto d
ak:
	aF = 0
	m.StepsLeft = b - 1
	cj = Fn1446(m, i, aF, aF, z, 20)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ck = m.G1
	if ck == aG {
		K = i
		L = c
		N = z
		O = A
		P = aG
		goto b
	}
	I = cj
	goto al
am:
	J = i
	goto an
ao:
	aH = 1
	m.StepsLeft = b - 1
	cn = Fn1441(m, aH, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aH {
		K = J
		L = c
		N = I
		O = A
		P = 2
		goto b
	}
	ag = cn
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = ag
	goto ar
at:
	aj = ah
	goto d
av:
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = cs
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		K = ai
		L = aM
		N = aN
		O = aO
		P = 3
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = d + 16
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	aQ = cH & 2
	if aQ == 0 {
		goto aA
	}
	aR = aP
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	R = e + 12
	f = aR
	ak = aQ
	goto A
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = cI
	goto aB
B:
	al = 0
	cK = m.G1
	if cK == 2 {
		goto aC
	}
	S = R
	aT = al
aD:
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	aU = al
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	j = aT
	aW = al
aH:
	cZ = m.G1
	if cZ == 0 {
		goto aI
	}
aJ:
	c1 = m.G1
	aX = 0
	if base.B2i32(c1 == aX)|base.B2i32(aU == aX) != 0 {
		goto aK
	}
	am = j
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
aN:
	aY = am
aO:
	c5 = m.G1
	if c5 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	df = m.G1
	if df == a1 {
		o = R
		p = f
		q = ak
		r = d
		s = F
		t = a1
		goto a
	}
	a2 = a0
	goto C
aC:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = cP
	aT = cQ
	goto aD
aQ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = j
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	a0 = 0
	goto g
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aU = cX
	goto aF
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	j = aV
	aW = base.B2i32(aV == 0)
	goto aH
aI:
	if aW != 0 {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c0&31 == 5 {
		aY = j
		goto aO
	}
h:
	goto aJ
aK:
	m.StepsLeft = b - 1
	c2 = Fn2845(m, j, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aQ
	}
	am = c2
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(S))) = am
	goto aN
aP:
	a0 = aY
	goto g
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	B = a3
	T = base.B2i32(a4 <= 39)
	n = a4
	goto E
F:
	if T != 0 {
		bf = B
		bg = f
		bh = T
		goto T
	}
	a5 = B + 12
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	di = base.B2i32(a6&32 == 0)
	if a6&32 == 0 {
		goto aR
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = dj
aS:
	an = di
	U = a7
	goto G
aR:
	a7 = a5
	goto aS
H:
	m.StepsLeft = b - 1
	Fn2268(m, f, d, U, n)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		o = an
		p = f
		q = U
		r = d
		s = n
		t = 2
		goto a
	}
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = ao
	C = ao
	D = base.B2i32(ao == 0)
	goto K
L:
	if D != 0 {
		goto c
	}
	if C&3 != 0 {
		goto c
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn1499(m, d, C)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = C
		p = f
		q = D
		r = d
		s = n
		t = 3
		goto a
	}
	goto c
O:
	dr = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ds = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	dt = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	V = dr + ds
	W = dt
	goto P
Q:
	ap = 0
	dv = m.G1
	if dv == 2 {
		goto aT
	}
	Y = V
	aq = W
	a9 = ap
	ba = ap
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bb = ap
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	ar = a9
	as = ba
aY:
	dO = m.G1
	bc = 0
	if base.B2i32(dO == bc)|base.B2i32(bb == bc) != 0 {
		goto aZ
	}
	bd = Y
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d1 = m.G1
	if d1 == 1 {
		o = V
		p = W
		q = D
		r = d
		s = n
		t = 4
		goto a
	}
	at = be
	goto R
aT:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = dA
	aq = dB
	a9 = dD
	ba = dC
	goto aU
a2:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ar
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	be = 0
	goto i
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bb = dK
	goto aW
aX:
	dM = *(*int32)(unsafe.Add(a, _consts[27]))
	dN = *(*int32)(unsafe.Add(a, _consts[45]))
	ar = dN
	as = dM
	goto aY
aZ:
	m.StepsLeft = b - 1
	dP = Fn3998(m, ar, Y, aq, as)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a2
	}
	bd = dP
	goto a0
a1:
	be = bd
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 8
	m.G0 = e + 16
	bi = at
	goto e
U:
	d4 = *(*int32)(unsafe.Add(a, _consts[23]))
	au = d4
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, au, 16791353, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = au
		p = bg
		q = bh
		r = d
		s = n
		t = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b
	return bj
}
func Fn2633(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ba, bb, bc, bd, be, F, bf, bg, bh, bi, k, ay, az, aA, bj int32
	var bk, bl, bm, bn, bo, bp, l, bq, br, aB, G, g, c, bs, bt, x int32
	var bu, aC, bv, aD, bw, bx, X, by, aE, bz, d, bA, Y, bB, bC, H int32
	var bD, bE, aF, f, aG, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, h int32
	var bP, bQ, bR, bS, bT, bU, bV, aH, bW, bX, bY, aI, I, bZ, aJ, aK int32
	var b0, b1, aL, b2, b3, b4, b5, b6, b7, aM, b8, b9, ca, cb, cc, Z int32
	var cd, aa, ce, o, cf, J, cg, ch, K, ci, cj, ck, cl, cm, cn, co int32
	var cp, L, cq, cr, cs, ct, cu, cv, cw, cx, aN, cy, cz, aO, cA, cB int32
	var cC, cD, cE, cF, aP, cG, cH, cI, cJ, cK, aQ, cL, N, cM, i, cN int32
	var ab, cO, cP, cQ, cR, cS, ac, cT, cU, cV, O, aR, ad, cW, cX, cY int32
	var cZ, c0, c1, c2, P, c3, c4, aS, y, c5, aT, c6, c7, z, c8, Q int32
	var c9, R, da, db, dc, S, dd, aU, de, df, T, dg, dh, di, ae, dj int32
	var dk, dl, af, ag, ah, dm, dn, do, dp, dq, dr, ai, ds, dt, du, dv int32
	var dw, aV, dx, dy, e, dz, aW, aj, ak, al, dA, dB, am, dC, dD, aX int32
	var an, aY, aZ, ao, j, p, ap, A, a0, a1, aq, a2, a3, a4, q, U int32
	var a5, ar, a6, as, at, au, av, dE, dF, aw, dG, dH, a7, V, a8, a9 int32
	var r, s, n, dI, B, C, D, dJ, dK, dL, ax, dM, dN, dO, t, u int32
	var v, w, dP, dQ, dR, dS, dT, dU, W, dV, dW, dX int32
	E = 0
	ba = m.G1
	if ba == 2 {
		goto m
	}
	k = l0
	ay = E
	az = E
	aA = E
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	l = E
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	G = ay
	g = az
	c = aA
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	x = G
t:
	bu = m.G1
	if x != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	aE = x
x:
	bz = m.G1
	if bz != 0 {
		goto y
	}
	d = g + 12
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	H = k
B:
	bD = m.G1
	if bD != 0 {
		goto C
	}
	bE = base.B2i32(H == 0)
	if H == 0 {
		r = bE
		s = d
		n = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = aF
	aG = base.B2i32(aF&255 == 14)
D:
	bF = m.G1
	if aG|bF == 0 {
		goto E
	}
F:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	aa = f
H:
	ce = m.G1
	if ce == 0 {
		i = aa
		goto g
	}
	o = aa
h:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	J = o
J:
	cg = m.G1
	if cg == 0 {
		goto K
	}
L:
	K = J
M:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	N = K
O:
	cM = m.G1
	if base.B2i32(cM == 0)&base.B2i32(N == 2) != 0 {
		B = N
		C = d
		D = c
		goto c
	}
	i = N
g:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	dw = m.G1
	if dw == 0 {
		goto R
	}
	a8 = i
	a9 = d
S:
	r = a8
	s = a9
	n = c
b:
	dI = m.G1
	if dI == 0 {
		goto T
	}
	B = r
	C = s
	D = n
c:
	dJ = m.G1
	if dJ == 0 {
		goto U
	}
	ax = B
V:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = bf
	ay = bi
	az = bg
	aA = bh
	goto n
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = w
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = v
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto p
q:
	br = m.G0
	aB = br - 16
	m.G0 = aB
	G = base.B2i32(k == 2)
	g = aB
	c = 0
	goto r
s:
	if G != 0 {
		r = k
		s = G
		n = c
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[51]))
	x = bt
	goto t
u:
	aC = bu
	goto v
w:
	bv = m.G1
	aD = 0
	if base.B2i32(bv == aD)|base.B2i32(l == aD) != 0 {
		goto Z
	}
	X = x
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
ac:
	aE = X
	goto x
Z:
	m.StepsLeft = b - 1
	bw = Fn4342(m, 16833493, 4)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		t = k
		u = x
		v = c
		w = 0
		goto a
	}
	X = bw
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[51])) = X
	goto ac
y:
	d = aE
	goto z
A:
	Y = 1
	m.StepsLeft = b - 1
	bB = Fn513(m, k, 17863768, Y, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == Y {
		t = k
		u = d
		v = c
		w = Y
		goto a
	}
	H = bB
	goto B
C:
	f = H
	aG = d
	goto D
E:
	if f == 0 {
		o = f
		goto h
	}
	if f&3 != 0 {
		o = f
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG&31 != 20 {
		J = f
		goto J
	}
	goto F
G:
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	h = f
ae:
	bP = m.G1
	if bP == 2 {
		goto af
	}
	aH = 0
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	I = h
ai:
	bZ = m.G1
	aJ = 0
	if base.B2i32(bZ == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aj
	}
	aL = I
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		t = f
		u = d
		v = c
		w = 2
		goto a
	}
	aa = Z
	goto H
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto ae
am:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aK
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aM
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = I
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aM
	Z = 0
	goto d
af:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aH = bV
	goto ag
ah:
	if h == 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX&31 == 20 {
		bY = *(*int32)(unsafe.Add(a, uint32(h+12)))
		Z = bY
		goto d
	}
i:
	if 43775 < uint32(h) {
		goto an
	}
	aI = 8
ao:
	I = int32(uint32(h) >> (uint(aI) % 32))
	goto ai
an:
	aI = 12
	goto ao
aj:
	aK = 0
	m.StepsLeft = b - 1
	b0 = Fn4333(m, I, aK)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto am
	}
	aL = b0
	goto ak
al:
	Z = aL
	goto d
I:
	if o != 2 {
		K = o
		goto M
	}
	r = o
	s = d
	n = c
	goto b
K:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if ch&31 == 5 {
		i = J
		goto g
	}
	goto L
N:
	cj = m.G1
	if cj == 2 {
		goto ap
	}
	L = K
aq:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	aN = 0
as:
	if base.B2i32(cq == 0)|base.B2i32(aN == 0) != 0 {
		goto at
	}
	aO = L
au:
	cA = m.G1
	if cA == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cL = m.G1
	if cL == 1 {
		t = K
		u = d
		v = c
		w = 3
		goto a
	}
	N = aQ
	goto O
ap:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	L = cp
	goto aq
aw:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aP
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = L
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aP
	aQ = 0
	goto j
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aN = cx
	goto as
at:
	m.StepsLeft = b - 1
	cy = Fn2847(m, L, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aw
	}
	aO = cy
	goto au
av:
	aQ = aO
	goto j
P:
	ab = 0
	cO = m.G1
	if cO == 2 {
		goto ax
	}
	O = i
	aR = ab
	ad = ab
ay:
	cW = m.G1
	if cW == 2 {
		goto az
	}
	P = ab
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	y = aR
aC:
	c5 = m.G1
	aT = 0
	if base.B2i32(c5 == aT)|base.B2i32(P == aT) != 0 {
		goto aD
	}
	z = O
aE:
	c8 = m.G1
	if c8 != 0 {
		goto aF
	}
	Q = base.B2i32(z == -1)
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	S = z
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(P == 1) != 0 {
		goto aJ
	}
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	T = S
k:
	dg = m.G1
	if dg == 0 {
		goto aM
	}
	ae = T
aN:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(P == 2) != 0 {
		goto aO
	}
aP:
	dl = m.G1
	if dl == 0 {
		goto aQ
	}
l:
	dv = m.G1
	if dv == 1 {
		t = i
		u = d
		v = c
		w = 4
		goto a
	}
	goto Q
ax:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	O = cT
	aR = cV
	ad = cU
	goto ay
e:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ah
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	goto l
az:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	P = c2
	goto aA
aB:
	c4 = m.G0
	aS = c4 - 16
	m.G0 = aS
	y = aS
	goto aC
aD:
	m.StepsLeft = b - 1
	c6 = Fn604(m, O)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		af = O
		ag = ad
		ah = 0
		goto e
	}
	z = c6
	goto aE
aF:
	Q = ad
	goto aG
aH:
	if Q != 0 {
		dc = *(*int32)(unsafe.Add(a, _consts[9]))
		S = dc
		goto aI
	}
	if 3 <= uint32(z) {
		goto aR
	}
aS:
	m.G0 = y + 16
	goto l
aR:
	m.StepsLeft = b - 1
	R = Fn611(m, z)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if da != 1 {
		T = R
		goto k
	}
	m.StepsLeft = b - 1
	db = Fn601(m, R)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		T = R
		goto k
	}
	goto aS
aJ:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	aU = 1
	de = m.G1
	if de == aU {
		af = S
		ag = Q
		ah = aU
		goto e
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(T+4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	di = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = di
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16802747, y)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		af = ae
		ag = Q
		ah = 2
		goto e
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aV = i + 12
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dx&32 != 0 {
		goto aT
	}
	e = aV
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aW = dz - 2
	switch aW {
	case 0:
		goto aV
	default:
		B = aW
		C = e
		D = c
		goto c
	case 2:
		goto aW
	}
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = dy
	goto aU
aV:
	at = e
	au = 16813198
	av = 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aY
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	aw = 1
	dG = int32(*(*int8)(unsafe.Add(a, uint32(dF)+uint32(_consts[53]))))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(dE)+uint32(_consts[53]))))
	a7 = dG - dH
	if a7 == 0 {
		at = at + aw
		au = au + aw
		av = av - aw
		goto aX
	}
	V = a7
aZ:
	if V != 0 {
		B = V
		C = e
		D = c
		goto c
	}
	a8 = V
	a9 = e
	goto S
aW:
	aj = e
	ak = 16821370
	al = 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto a1
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	am = 1
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB)+uint32(_consts[53]))))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(dA)+uint32(_consts[53]))))
	aX = dC - dD
	if aX == 0 {
		aj = aj + am
		ak = ak + am
		al = al - am
		goto a0
	}
	an = aX
a2:
	if an == 0 {
		goto a3
	}
	aY = 16815696
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aZ != 0 {
		goto a4
	}
	a4 = aY
a5:
	q = 0
	U = a4
f:
	if uint32(q-65) < 26 {
		goto a6
	}
	a5 = q
a7:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(ar-65) < 26 {
		goto a8
	}
	a6 = ar
a9:
	as = a5 - a6
	if as != 0 {
		B = as
		C = e
		D = c
		goto c
	}
	r = as
	s = e
	n = 2
	goto b
a1:
	an = 0
	goto a2
a3:
	r = an
	s = e
	n = 1
	goto b
a4:
	ao = e + 1
	j = aZ
	p = aY
	ap = 3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == 0 {
		q = j
		U = p
		goto f
	}
	if ap == 0 {
		q = j
		U = p
		goto f
	}
	if j != A {
		goto bb
	}
bc:
	aq = 1
	a2 = p + aq
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if a3 != 0 {
		ao = ao + aq
		j = a3
		p = a2
		ap = ap - aq
		goto ba
	}
	a4 = a2
	goto a5
bb:
	if uint32(j-65) < 26 {
		goto bd
	}
	a0 = j
be:
	if uint32(A-65) < 26 {
		goto bf
	}
	a1 = A
bg:
	if a0 != a1 {
		q = j
		U = p
		goto f
	}
	goto bc
bd:
	a0 = j | 32
	goto be
bf:
	a1 = A | 32
	goto bg
a6:
	a5 = q | 32
	goto a7
a8:
	a6 = ar | 32
	goto a9
aY:
	V = 0
	goto aZ
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
U:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	dL = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = dL
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 16923711, g)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = ax
		u = C
		v = D
		w = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, bB, bC, bD, bE, bF, q, bG, bH, bI, bJ, K, L, aI, aJ, bK int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, aK, d, z, bT, bU, bV, A int32
	var N, bW, aL, aM, bX, bY, bZ, b0, b1, B, b2, b3, b4, b5, b6, ah int32
	var ai, aj, ak, aN, b7, b8, b9, ca, cb, cc, cd, aO, ce, al, aP, cf int32
	var aQ, aR, am, an, cg, aS, O, aT, ch, ci, aU, cj, ck, cl, cm, cn int32
	var co, cp, C, cq, cr, cs, aV, ct, P, cu, h, c, cv, Q, cw, aW int32
	var aX, e, cx, cy, aY, aZ, cz, ao, ap, cA, cB, a0, cC, aq, cD, D int32
	var E, cE, R, F, cF, cG, cH, cI, cJ, S, cK, a1, cL, cM, ar, cN int32
	var as, T, cO, a2, at, cP, cQ, cR, cS, cT, cU, a3, cV, U, cW, cX int32
	var cY, cZ, c0, c1, c2, au, c3, a4, c4, c5, c6, a5, a6, c7, a7, c8 int32
	var c9, da, a8, db, dc, dd, de, df, dg, a9, dh, di, dj, dk, V, W int32
	var G, dl, dm, dn, X, Y, do, ba, dp, dq, dr, ds, dt, H, du, dv int32
	var dw, dx, dy, av, aw, ax, ay, bb, dz, dA, dB, dC, dD, dE, dF, bc int32
	var dG, az, bd, dH, be, bf, aA, aB, dI, bg, Z, bh, dJ, dK, bi, dL int32
	var dM, dN, dO, dP, dQ, dR, I, dS, dT, dU, bj, dV, aC, dW, bk, aa int32
	var bl, dX, dY, aD, dZ, j, k, l, n, d0, d1, d2, d3, d4, d5, r int32
	var d6, d7, d8 int32
	var bm, d9, ea, aE, i, eb, s, t, ec, J, f, ab, ac, bn, ad, bo float64
	var bp, bq, ed, ae, af, u, v, aF, br, ee, aG, ef, aH, eg, w, bs float64
	var bt, bu, bv, bw, bx, x, y, eh, by, bz, o, p float64
	var bA int64
	ag = 0
	bm = float64(0)
	bB = m.G1
	if bB == 2 {
		goto j
	}
	K = l0
	L = l1
	aI = ag
	aJ = ag
	aE = bm
	i = bm
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	g = ag
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	d = aI
	z = aJ
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	A = K
	N = L
	s = aE
q:
	bW = m.G1
	aL = 0
	if base.B2i32(bW == aL)|base.B2i32(g == aL) != 0 {
		goto r
	}
	P = N
s:
	cu = m.G1
	if cu == 0 {
		goto t
	}
	h = A
	c = P
	t = s
u:
	cv = m.G1
	if cv != 0 {
		goto v
	}
	Q = base.B2i32(c&1 == 0)
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	e = Q
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	ap = h
	ae = t
	af = i
A:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aq = c
C:
	cD = m.G1
	if cD == 0 {
		aD = aq
		goto d
	}
	D = ap
	E = aq
	u = ae
	v = af
b:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	R = D
	F = E
E:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	S = R
I:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	ar = F
K:
	cN = m.G1
	if cN == 0 {
		aD = ar
		goto d
	}
	as = S
	T = ar
	aF = u
	br = v
L:
	cO = m.G1
	if cO == 0 {
		goto M
	}
	at = as
	aG = br
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	bx = aF
P:
	V = at
	W = T
	G = e
	x = bx
	y = aG
c:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	X = V
	Y = W
R:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
	aC = Y
T:
	dW = m.G1
	if dW == 0 {
		goto U
	}
V:
	bk = X
	aa = aC
	bl = G
	by = x
	bz = y
W:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	aD = aa
d:
	dZ = m.G1
	if dZ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 32
	bF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d9 = *(*float64)(unsafe.Add(a, uint32(q)+12))
	ea = *(*float64)(unsafe.Add(a, uint32(q)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = bG
	L = bJ
	aI = bH
	aJ = bI
	aE = d9
	i = ea
	goto k
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = o
	*(*float64)(unsafe.Add(a, uint32(r)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 32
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
	g = bQ
	goto m
n:
	bS = m.G0
	aK = bS - 16
	m.G0 = aK
	d = aK
	z = base.B2i32(L != 5)
	goto o
p:
	if z != 0 {
		h = K
		c = L
		t = aE
		goto u
	}
	eb = *(*float64)(unsafe.Add(a, uint32(K+8)))
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	A = bV
	N = bU
	s = eb
	goto q
r:
	aM = 0
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	ah = A
	ai = N
	aj = 4
	ak = 16
	aN = aM
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	aO = aM
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	am = ah
	an = aN
af:
	cg = m.G1
	aS = 0
	if base.B2i32(cg == aS)|base.B2i32(aO == aS) != 0 {
		goto ag
	}
	aU = am
ah:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		j = A
		k = N
		l = z
		o = s
		p = i
		n = 0
		goto a
	}
	P = aV
	goto s
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ah = b2
	ai = b3
	aj = b4
	ak = b5
	aN = b6
	goto ab
aj:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = O
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	aV = 0
	goto e
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aO = cd
	goto ad
ae:
	al = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if al != 0 {
		goto ak
	}
	aQ = al
	aR = 0
al:
	am = aQ
	an = aR
	goto af
ak:
	aP = al + 12
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = aP
	aR = cf
	goto al
ag:
	O = 0
	aT = 1
	m.StepsLeft = b - 1
	ch = Fn1438(m, an, ai, aj, O, O, O, aT, ak)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aT {
		goto aj
	}
	aU = ch
	goto ah
ai:
	aV = aU
	goto e
t:
	*(*float64)(unsafe.Add(a, uint32(P+8))) = base.F64_mul(s, s)
	bk = A
	aa = P
	bl = z
	by = s
	bz = i
	goto W
v:
	Q = z
	goto w
x:
	if Q != 0 {
		e = base.B2i32(c == 0)
		goto y
	}
	aW = c >> 1
	aX = h + 8
	ec = *(*float64)(unsafe.Add(a, uint32(aX)))
	V = aX
	W = aW
	G = Q
	x = base.F64_convert_i32_s(aW)
	y = ec
	goto c
z:
	if e != 0 {
		D = h
		E = c
		u = t
		v = i
		goto b
	}
	if c&2 != 0 {
		D = h
		E = c
		u = t
		v = i
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cy&31 - 4 {
	case 0:
	default:
		D = h
		E = c
		u = t
		v = i
		goto b
	case 6:
		as = h
		T = c
		aF = t
		br = i
		goto L
	}
	aY = 8
	J = *(*float64)(unsafe.Add(a, uint32(h+aY)))
	f = *(*float64)(unsafe.Add(a, uint32(c+aY)))
	bA = base.I64_reinterpret_f64(f)
	aZ = base.I32_wrap_i64(int64(uint64(bA)>>52)) & 2047
	if uint32(aZ) <= 1074 {
		goto am
	}
	bp = f
an:
	bq = bp
ao:
	cz = base.B2i32(base.F64_lt(J, float64(0)) == 0)
	if base.F64_lt(J, float64(0)) == 0 {
		V = cz
		W = c
		G = e
		x = f
		y = J
		goto c
	}
	ao = base.F64_eq(f, bq)
	if ao != 0 {
		V = ao
		W = c
		G = e
		x = f
		y = J
		goto c
	}
	m.StepsLeft = b - 1
	ed = Fn5992(m, base.F64_neg(J), f)
	a = m.M
	b = m.StepsLeft
	ap = ao
	ae = f
	af = ed
	goto A
am:
	if uint32(aZ) <= 1021 {
		goto ap
	}
	ab = base.F64_abs(f)
	ac = base.F64_sub(base.F64_add(base.F64_add(ab, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), ab)
	if base.F64_gt(ac, float64(0.5)) != 0 {
		goto aq
	}
	bn = base.F64_add(ab, ac)
	if base.F64_le(ac, float64(-0.5)) == 0 {
		ad = bn
		goto f
	}
	ad = base.F64_add(bn, float64(1))
f:
	if bA < 0 {
		goto ar
	}
	bo = ad
as:
	bp = bo
	goto an
ap:
	bq = base.F64_mul(f, float64(0))
	goto ao
aq:
	ad = base.F64_add(base.F64_add(ab, ac), float64(-1))
	goto f
ar:
	bo = base.F64_neg(ad)
	goto as
B:
	m.StepsLeft = b - 1
	cB = Fn526(m, af, ae)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cC = m.G1
	if cC == a0 {
		j = ap
		k = c
		l = e
		o = ae
		p = af
		n = a0
		goto a
	}
	aq = cB
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	R = d + 12
	F = d + 8
	goto E
F:
	m.StepsLeft = b - 1
	Fn2639(m, R, F)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = R
		k = F
		l = e
		o = u
		p = v
		n = 2
		goto a
	}
	goto G
H:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = cJ
	goto I
J:
	a1 = 1
	m.StepsLeft = b - 1
	cL = Fn5050(m, S, 134, a1, d)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == a1 {
		j = S
		k = F
		l = e
		o = u
		p = v
		n = 3
		goto a
	}
	ar = cL
	goto K
M:
	a2 = as + 8
	ee = *(*float64)(unsafe.Add(a, uint32(a2)))
	at = a2
	aG = ee
	goto N
O:
	cQ = m.G1
	if cQ == 2 {
		goto at
	}
	U = T
	aH = float64(0)
au:
	cW = m.G1
	if cW == 2 {
		goto av
	}
	au = 0
aw:
	c3 = m.G1
	a4 = 0
	if base.B2i32(c3 == a4)|base.B2i32(au == a4) != 0 {
		goto ax
	}
	w = aH
ay:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto az
	}
	a5 = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
aA:
	if a5 != 0 {
		goto aB
	}
	a6 = 1
aC:
	if a6 != 0 {
		goto aD
	}
	bu = w
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dk = m.G1
	if dk == 1 {
		j = at
		k = T
		l = e
		o = aF
		p = aG
		n = 4
		goto a
	}
	bx = bw
	goto P
at:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	ef = *(*float64)(unsafe.Add(a, uint32(a3)+4))
	U = cV
	aH = ef
	goto au
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a8
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	*(*float64)(unsafe.Add(a, uint32(a9)+4)) = bv
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	bw = float64(0)
	goto g
av:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	au = c2
	goto aw
ax:
	m.StepsLeft = b - 1
	eg = Fn388(m, U)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bv = aH
		a8 = 0
		goto h
	}
	w = eg
	goto ay
az:
	a5 = U
	goto aA
aB:
	a6 = c5
	goto aC
aD:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(au == 1) != 0 {
		goto aG
	}
aH:
	c9 = m.G1
	if c9 != 0 {
		goto aI
	}
	if base.F64_lt(w, float64(0)) != 0 {
		goto aJ
	}
	bs = math.Float64frombits(uint64(0x7ff0000000000000))
aK:
	bt = bs
aL:
	bu = bt
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn1029(m, 16846603, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c8 = m.G1
	if c8 == a7 {
		bv = w
		a8 = a7
		goto h
	}
	goto aH
aI:
	bt = w
	goto aL
aJ:
	bs = math.Float64frombits(uint64(0xfff0000000000000))
	goto aK
aF:
	bw = bu
	goto g
Q:
	dm = *(*int32)(unsafe.Add(a, _consts[3]))
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	X = dn
	Y = dm
	goto R
S:
	ba = 0
	dp = m.G1
	if dp == 2 {
		goto aM
	}
	av = X
	aw = Y
	ax = 4
	ay = 16
	bb = ba
aN:
	dz = m.G1
	if dz == 2 {
		goto aO
	}
	bc = ba
aP:
	dG = m.G1
	if dG == 0 {
		goto aQ
	}
	aA = av
	aB = bb
aR:
	dI = m.G1
	bg = 0
	if base.B2i32(dI == bg)|base.B2i32(bc == bg) != 0 {
		goto aS
	}
	bi = aA
aT:
	dL = m.G1
	if dL == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		j = X
		k = Y
		l = G
		o = x
		p = y
		n = 5
		goto a
	}
	aC = bj
	goto T
aM:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+16))
	av = du
	aw = dv
	ax = dw
	ay = dx
	bb = dy
	goto aN
aV:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = Z
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aB
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
	bj = 0
	goto i
aO:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bc = dF
	goto aP
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if az != 0 {
		goto aW
	}
	be = az
	bf = 0
aX:
	aA = be
	aB = bf
	goto aR
aW:
	bd = az + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = bd
	bf = dH
	goto aX
aS:
	Z = 0
	bh = 1
	m.StepsLeft = b - 1
	dJ = Fn1438(m, aB, aw, ax, Z, Z, Z, bh, ay)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bh {
		goto aV
	}
	bi = dJ
	goto aT
aU:
	bj = bi
	goto i
U:
	m.StepsLeft = b - 1
	eh = Fn5992(m, y, x)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aC+8))) = eh
	goto V
X:
	m.StepsLeft = b - 1
	Fn4765(m, aa)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = bk
		k = aa
		l = bl
		o = by
		p = bz
		n = 6
		goto a
	}
	goto Y
Z:
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bu, bv, bw, bx, by, i, bz, bA, bB, bC, G, H, aE, aF, bD int32
	var bE, bF, bG, bH, bI, bJ, e, bK, bL, aG, v, w, bM, bN, bO, I int32
	var J, bP, aH, aI, bQ, bR, bS, bT, bU, x, bV, bW, bX, bY, bZ, Y int32
	var Z, aa, ab, aJ, b0, b1, b2, b3, b4, b5, b6, aK, b7, ac, aL, b8 int32
	var aM, aN, ad, ae, b9, aO, K, aP, ca, cb, aQ, cc, cd, ce, cf, cg int32
	var ch, ci, y, cj, ck, cl, aR, cm, j, cn, aS, af, co, aT, cp, cq int32
	var L, f, cr, N, cs, z, aU, ag, ct, g, cu, aV, cv, aW, cw, cx int32
	var O, P, Q, cy, aX, cz, cA, cB, cC, cD, A, cE, cF, cG, cH, cI int32
	var ah, ai, aj, ak, aY, cJ, cK, cL, cM, cN, cO, cP, aZ, cQ, al, a0 int32
	var cR, a1, a2, am, an, cS, a3, R, a4, cT, cU, a5, cV, cW, cX, cY int32
	var cZ, c0, c1, B, c2, c3, c4, a6, c5, k, c6, a7, ao, c7, c8, c9 int32
	var a8, C, ap, da, S, db, dc, a9, ba, aq, dd, ar, de, df, dg, dh int32
	var di, as, dj, dk, at, au, dl, dm, dn, do, dp, dq, dr, av, ds, bb int32
	var dt, du, d, dv, aw, dw, T, dx, dy, ax, U, V, ay, dz, bc, W int32
	var bd, be, az, dA, bf, dB, dC, bg, bh, bi, dD, dE, dF, dG, dH, dI int32
	var aA, dJ, dK, dL, l, dM, bj, D, dN, bk, dO, dP, dQ, bl, n, dR int32
	var o, p, q, r, dS, dT, dU, dV, dW, dX, s, dY, dZ, d0 int32
	var bm, d1, d2, bn, E, bo, c, d3, aB, bp, bq, br, bs, F, aC, bt float64
	var h, d4, aD, t, u float64
	_ = d3
	X = 0
	bm = float64(0)
	bu = m.G1
	if bu == 2 {
		goto k
	}
	G = l0
	H = l1
	aE = X
	aF = X
	bn = bm
	E = bm
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	e = X
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	v = aE
	w = aF
	c = bn
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	I = G
	J = H
r:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(e == aH) != 0 {
		goto s
	}
	j = I
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	af = J
v:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cq = m.G1
	if cq == 0 {
		n = j
		goto c
	}
	L = j
	f = af
y:
	cr = m.G1
	if cr != 0 {
		goto z
	}
	N = base.B2i32(f <= 0)
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	O = L
	P = f
	Q = N
	F = E
C:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	k = O
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	ao = P
G:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	c9 = m.G1
	if c9 == 0 {
		n = k
		goto c
	}
	a8 = k
	C = ao
	ap = Q
	aC = F
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	S = a8
	h = c
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	aq = S
N:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	bj = aq
P:
	D = bj
Q:
	dN = m.G1
	bk = 0
	if base.B2i32(dN == bk)&base.B2i32(bk <= C) != 0 {
		n = D
		goto c
	}
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	bl = D
S:
	n = bl
c:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 32
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d1 = *(*float64)(unsafe.Add(a, uint32(i)+12))
	d2 = *(*float64)(unsafe.Add(a, uint32(i)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bz
	H = bC
	aE = bA
	aF = bB
	bn = d1
	E = d2
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = r
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(s)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(s)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 32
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
	e = bJ
	goto n
o:
	bL = m.G0
	aG = bL - 16
	m.G0 = aG
	bo = *(*float64)(unsafe.Add(a, uint32(G+8)))
	v = base.F64_ne(bo, float64(0))
	w = aG
	c = bo
	goto p
q:
	if v != 0 {
		L = G
		f = H
		goto y
	}
	if H <= 0 {
		n = 1
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	I = bO
	J = bN
	goto r
s:
	aI = 0
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	Y = I
	Z = J
	aa = 4
	ab = 16
	aJ = aI
V:
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	aK = aI
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	ad = Y
	ae = aJ
Z:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(aK == aO) != 0 {
		goto aa
	}
	aQ = ad
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		o = I
		p = J
		q = v
		t = c
		u = E
		r = 0
		goto a
	}
	j = aR
	goto t
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Y = bV
	Z = bW
	aa = bX
	ab = bY
	aJ = bZ
	goto V
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = K
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ae
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	aR = 0
	goto f
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aK = b6
	goto X
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if ac != 0 {
		goto ae
	}
	aM = ac
	aN = 0
af:
	ad = aM
	ae = aN
	goto Z
ae:
	aL = ac + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = aL
	aN = b8
	goto af
aa:
	K = 0
	aP = 1
	m.StepsLeft = b - 1
	ca = Fn1438(m, ae, Z, aa, K, K, K, aP, ab)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aP {
		goto ad
	}
	aQ = ca
	goto ab
ac:
	aR = aQ
	goto f
u:
	aS = j + 8
	*(*float64)(unsafe.Add(a, uint32(aS))) = c
	af = aS
	goto v
w:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cp = m.G1
	if cp == aT {
		o = j
		p = af
		q = v
		t = c
		u = E
		r = aT
		goto a
	}
	goto x
z:
	N = v
	goto A
B:
	if N != 0 {
		a8 = L
		C = f
		ap = N
		aC = E
		goto J
	}
	z = w + 12
	aU = 2047
	ag = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & aU
	if ag != aU {
		goto ag
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 0 < g {
		goto ah
	}
	cu = base.I32_div_u_s(0-g, int32(3))
	aV = cu ^ -1
ai:
	if 17-aV <= f {
		n = L
		goto c
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	aB = Fn5992(m, float64(10), base.F64_convert_i32_u(f))
	a = m.M
	b = m.StepsLeft
	bp = base.F64_floor(base.F64_mul(aB, c))
	bq = base.F64_div(base.F64_add(bp, float64(1)), aB)
	if base.F64_lt(c, bq) != 0 {
		goto al
	}
	br = bq
am:
	bs = br
an:
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	O = cx
	P = cw
	Q = g
	F = bs
	goto C
ag:
	if ag != 0 {
		*(*int32)(unsafe.Add(a, uint32(z))) = ag - 1022
		goto e
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		d3 = Fn5982(m, base.F64_mul(c, float64(1.8446744073709552e+19)), z)
		a = m.M
		b = m.StepsLeft
		ct = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = ct + -64
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto e
ah:
	aV = int32(uint32(g) >> 2)
	goto ai
aj:
	if 0 < g {
		goto ao
	}
	aW = int32(uint32(0-g) >> 2)
ap:
	if f < aW {
		bs = float64(0)
		goto an
	}
	goto ak
ao:
	cv = base.I32_div_u_s(g, int32(3))
	aW = cv ^ -1
	goto ap
al:
	br = base.F64_div(bp, aB)
	goto am
D:
	aX = 0
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	ah = O
	ai = P
	aj = 4
	ak = 16
	aY = aX
ar:
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	aZ = aX
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	am = ah
	an = aY
av:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(aZ == a3) != 0 {
		goto aw
	}
	a5 = am
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		o = O
		p = P
		q = Q
		t = c
		u = F
		r = 2
		goto a
	}
	k = a6
	goto E
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = cE
	ai = cF
	aj = cG
	ak = cH
	aY = cI
	goto ar
az:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a6 = 0
	goto g
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aZ = cP
	goto at
au:
	al = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if al != 0 {
		goto aA
	}
	a1 = al
	a2 = 0
aB:
	am = a1
	an = a2
	goto av
aA:
	a0 = al + 12
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	a2 = cR
	goto aB
aw:
	R = 0
	a4 = 1
	m.StepsLeft = b - 1
	cT = Fn1438(m, an, ai, aj, R, R, R, a4, ak)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == a4 {
		goto az
	}
	a5 = cT
	goto ax
ay:
	a6 = a5
	goto g
F:
	a7 = k + 8
	*(*float64)(unsafe.Add(a, uint32(a7))) = F
	ao = a7
	goto G
H:
	m.StepsLeft = b - 1
	Fn4765(m, k)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		o = k
		p = ao
		q = Q
		t = c
		u = F
		r = 3
		goto a
	}
	goto I
K:
	bt = base.F64_floor(c)
	S = base.B2i32(base.F64_lt(bt, float64(1.073741824e+09)) == 0)
	h = bt
	goto L
M:
	if S != 0 {
		ba = S
		goto h
	}
	dc = base.B2i32(base.F64_ge(h, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(h, float64(-1.073741824e+09)) == 0 {
		ba = dc
		goto h
	}
	a9 = 1
	D = base.I32_trunc_sat_f64_s(h)<<(uint(a9)%32) | a9
	goto Q
h:
	aq = ba
	goto N
O:
	ar = 0
	de = m.G1
	if de == 2 {
		goto aC
	}
	aD = h
	at = ar
	au = ar
aD:
	dl = m.G1
	if dl == 2 {
		goto aE
	}
	av = ar
aF:
	ds = m.G1
	bb = 0
	if base.B2i32(ds == bb)|base.B2i32(av == bb) != 0 {
		goto aG
	}
	d = at
aH:
	dv = m.G1
	if dv != 0 {
		goto aI
	}
	aw = base.B2i32(d == 0)
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	az = aw
aL:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(av == 1) != 0 {
		goto aM
	}
d:
	dC = m.G1
	if dC == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dM = m.G1
	if dM == 1 {
		o = aq
		p = C
		q = ap
		t = h
		u = aC
		r = 4
		goto a
	}
	bj = l
	goto P
aC:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(di)))
	d4 = *(*float64)(unsafe.Add(a, uint32(as)))
	dj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aD = d4
	at = dk
	au = dj
	goto aD
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bi
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*float64)(unsafe.Add(a, uint32(aA))) = aD
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bh
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	l = 0
	goto b
aE:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	av = dr
	goto aF
aG:
	m.StepsLeft = b - 1
	dt = Fn386(m, aD)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bg = at
		bh = au
		bi = 0
		goto i
	}
	d = dt
	goto aH
aI:
	aw = au
	goto aJ
aK:
	if aw != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&31 != 10 {
		goto d
	}
	if T&16384 != 0 {
		goto aO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dy = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = dx
	U = dy
aP:
	if U == 0 {
		goto aQ
	}
	V = U
	ay = ax + U<<2 - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dz != 0 {
		goto aS
	}
	bc = V - 1
	if bc != 0 {
		V = bc
		ay = ay - 4
		goto aR
	}
	l = 1
	goto b
aO:
	ax = d + 8
	U = int32(uint32(T)>>15) & 7
	goto aP
aQ:
	l = 1
	goto b
aS:
	if V != 1 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(ax)))
	if T&8192 != 0 {
		goto aT
	}
	if !(1073741824 < uint32(W)) {
		be = 1
		l = be - W<<(uint(be)%32)
		goto b
	}
j:
	az = V
	goto aL
aT:
	if 1073741823 < uint32(W) {
		goto j
	}
	bd = 1
	l = W<<(uint(bd)%32) | bd
	goto b
aM:
	m.StepsLeft = b - 1
	Fn352(m, d, az)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dB = m.G1
	if dB == bf {
		bg = d
		bh = az
		bi = bf
		goto i
	}
	goto d
aN:
	l = d
	goto b
R:
	m.StepsLeft = b - 1
	dP = Fn2664(m, D, C)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = D
		p = C
		q = ap
		t = h
		u = aC
		r = 5
		goto a
	}
	bl = dP
	goto S
T:
	m.G0 = w + 16
	m.StepsLeft = b
	return n
}
func Fn2673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bU, bV, bW, bX, bY, z, bZ, b0, b1, b2, h, c, aP, aQ, b3 int32
	var b4, b5, b6, b7, b8, b9, i, ca, cb, aR, P, e, cc, ag, Q, r int32
	var A, ah, aS, R, cd, aT, ce, k, cf, S, cg, aU, ai, ch, ci, cj int32
	var ck, cl, aj, cm, cn, co, B, aV, aW, cp, cq, cr, cs, ct, cu, cv int32
	var ak, cw, cx, cy, T, al, cz, aX, cA, cB, f, cC, cD, cE, aY, cF int32
	var cG, aZ, a0, am, a1, cH, a2, a3, a4, a5, cI, cJ, cK, cL, cM, cN int32
	var an, cO, cP, cQ, a6, cR, C, cS, cT, a7, cU, ao, cV, U, V, cW int32
	var a8, a9, ap, ba, bb, bc, bd, aq, W, be, bf, bg, ar, X, bh, bi int32
	var as, bj, bk, Y, cX, cY, Z, s, cZ, bl, c0, c1, c2, c3, c4, D int32
	var c5, c6, c7, c8, c9, at, au, av, aw, bm, da, db, dc, dd, de, df int32
	var dg, bn, dh, ax, bo, di, bp, bq, ay, az, dj, br, aa, bs, dk, dl int32
	var bt, dm, dn, do, dp, dq, dr, ds, E, dt, du, dv, bu, dw, t, dx int32
	var bv, ab, dy, dz, dA, F, G, u, dB, ac, H, dC, dD, dE, dF, dG int32
	var ad, dH, bw, dI, dJ, bx, I, J, v, dK, aA, aB, aC, dL, by, dM int32
	var dN, dO, dP, dQ, dR, dS, bz, dT, dU, dV, dW, dX, dY, dZ, bA, d0 int32
	var d1, aD, d2, bB, bC, d3, d4, d5, d6, d7, d8, d9, bD, ea, eb, ec int32
	var ed, ee, ef, eg, l, n, o, p, eh, ei, ej, ek, el, em, K, en int32
	var eo, ep int32
	var eq, g, d, j, bE, bF, L, bG, aE, bH, bI, w, x, N, aF, q float64
	var O, aG, y, bJ, bK, bL, bM, aH, bN, bO, bP, aI, aJ, aK, bQ, bR int64
	var aL, aM, ae, aN, bS, aO, bT int64
	af = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	h = l0
	c = l1
	aP = af
	aQ = af
	g = float64(0)
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	i = af
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	P = aP
	e = aQ
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	R = P
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	k = R
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	S = h
x:
	cg = m.G1
	aU = 0
	if base.B2i32(cg == aU)|base.B2i32(i == aU) != 0 {
		goto y
	}
	C = S
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	ao = k
B:
	cV = m.G1
	if cV == 0 {
		I = C
		J = c
		v = ao
		N = g
		goto b
	}
	U = C
	V = ao
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	Z = U
	s = c
	w = g
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	t = V
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ab = Z
I:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	dA = m.G1
	if dA == 0 {
		I = ab
		J = s
		v = t
		N = w
		goto b
	}
	F = ab
	G = s
	u = t
	x = w
d:
	dB = m.G1
	if dB == 0 {
		goto L
	}
	ac = F
	H = G
M:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	dE = m.G1
	if dE == 0 {
		goto P
	}
	ad = ac
Q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	bx = u
S:
	I = ad
	J = H
	v = bx
	N = x
b:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	aA = I
	aB = J
	aC = v
	aF = N
e:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	eg = m.G1
	if eg == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eq = *(*float64)(unsafe.Add(a, uint32(z)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = bZ
	c = b2
	aP = b0
	aQ = b1
	g = eq
	goto n
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = p
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(K)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return 0
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto p
q:
	cb = m.G0
	aR = cb - 16
	m.G0 = aR
	P = base.B2i32(c&1 == 0)
	e = aR
	goto r
s:
	if P != 0 {
		R = base.B2i32(c == 0)
		goto t
	}
	if c == 1 {
		aA = h
		aB = c
		aC = P
		aF = g
		goto e
	}
	ag = 1
	Q = h >> (uint(ag) % 32)
	r = c >> (uint(ag) % 32)
	if base.B2i32(Q == -1073741824)&base.B2i32(r == -1) != 0 {
		I = Q
		J = r
		v = ag
		N = g
		goto b
	}
	A = base.I32_rem_s(Q, r)
	if 0 < r {
		goto X
	}
	if A <= 0 {
		ah = A
		goto f
	}
Y:
	ah = r + A
f:
	aS = 1
	I = Q
	J = r
	v = ah<<(uint(aS)%32) | aS
	N = g
	goto b
X:
	if A < 0 {
		goto Y
	}
	ah = A
	goto f
u:
	if R != 0 {
		F = h
		G = c
		u = R
		x = g
		goto d
	}
	aT = c & 2
	if aT != 0 {
		F = h
		G = c
		u = aT
		x = g
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	k = ce&31 - 4
	goto v
w:
	switch k {
	case 0:
		U = h
		V = k
		goto C
	default:
		F = h
		G = c
		u = k
		x = g
		goto d
	case 6:
	}
	S = h >> 1
	goto x
y:
	ai = 0
	ch = m.G1
	if ch == 2 {
		goto Z
	}
	B = S
	aV = ai
	aW = ai
aa:
	cp = m.G1
	if cp == 2 {
		goto ab
	}
	ak = ai
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	T = aV
	al = aW
ae:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(ak == aX) != 0 {
		goto af
	}
	f = T
ag:
	cC = m.G1
	if cC == 0 {
		goto ah
	}
ai:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ak == 1) != 0 {
		goto aj
	}
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		l = S
		n = c
		o = k
		q = g
		p = 0
		goto a
	}
	C = a6
	goto z
Z:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	B = cm
	aV = co
	aW = cn
	goto aa
h:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a5
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	a6 = 0
	goto g
ab:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ak = cv
	goto ac
ad:
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	T = cy
	al = cx
	goto ae
af:
	m.StepsLeft = b - 1
	cA = Fn1440(m, T, al, 10, 20)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		a4 = T
		a5 = 0
		goto h
	}
	f = cA
	goto ag
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cD&-253953 | 57344
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cF = m.G1
	if cF == aY {
		a4 = f
		a5 = aY
		goto h
	}
	goto ak
al:
	aZ = B >> 31
	a0 = aZ ^ B - aZ
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am&16384 != 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a0
	a2 = am
	a3 = 1
an:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a3
	if B < 0 {
		goto ao
	}
ap:
	a6 = f
	goto g
am:
	a1 = am&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	a2 = a1
	a3 = a0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 & -8193
	goto ap
A:
	m.StepsLeft = b - 1
	cT = Fn409(m, C, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cU = m.G1
	if cU == a7 {
		l = C
		n = c
		o = k
		q = g
		p = a7
		goto a
	}
	ao = cT
	goto B
D:
	d = *(*float64)(unsafe.Add(a, uint32(c+8)))
	if base.F64_eq(d, d) != 0 {
		goto aq
	}
	bI = d
ar:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = cY
	s = cX
	w = bI
	goto E
aq:
	if base.F64_eq(d, float64(0)) != 0 {
		aA = U
		aB = c
		aC = V
		aF = d
		goto e
	}
	a8 = U >> 1
	j = base.F64_convert_i32_s(a8)
	O = base.I64_reinterpret_f64(d)
	aG = O << 1
	if aG == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	y = base.I64_reinterpret_f64(j)
	a9 = 2047
	ap = base.I32_wrap_i64(int64(uint64(y)>>52)) & a9
	if ap != a9 {
		goto as
	}
i:
	bE = base.F64_mul(j, d)
	L = base.F64_div(bE, bE)
c:
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	bG = j
au:
	if a8 != 0 {
		goto av
	}
	aE = j
aw:
	if base.F64_lt(base.F64_mul(d, aE), float64(0)) != 0 {
		goto ax
	}
	bH = math.Float64frombits(uint64(0x8000000000000000))
ay:
	bI = base.F64_add(aE, bH)
	goto ar
as:
	bJ = y << 1
	if uint64(bJ) <= uint64(aG) {
		goto az
	}
	ba = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if ap == 0 {
		goto aA
	}
	W = ap
	aH = y&4503599627370495 | 4503599627370496
aB:
	if ba == 0 {
		goto aC
	}
	X = ba
	aI = O&4503599627370495 | 4503599627370496
aD:
	if X < W {
		goto aE
	}
	aL = aH
	as = W
aF:
	aM = aL - aI
	if aM < 0 {
		ae = aL
		goto j
	}
	if aM != 0 {
		ae = aM
		goto j
	}
	L = base.F64_mul(j, float64(0))
	goto c
az:
	if aG == bJ {
		goto aG
	}
	bF = j
aH:
	L = bF
	goto c
aG:
	bF = base.F64_mul(j, float64(0))
	goto aH
aA:
	bb = 0
	bK = y << 12
	if 0 <= bK {
		goto aI
	}
	aq = bb
aJ:
	W = aq
	aH = y << (uint(base.I64_extend_i32_u(1-aq)) % 64)
	goto aB
aI:
	bL = bK
	bc = bb
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc - 1
	bM = bL << 1
	if 0 <= bM {
		bL = bM
		bc = bd
		goto aK
	}
	aq = bd
	goto aJ
aC:
	be = 0
	bN = O << 12
	if 0 <= bN {
		goto aL
	}
	ar = be
aM:
	X = ar
	aI = O << (uint(base.I64_extend_i32_u(1-ar)) % 64)
	goto aD
aL:
	bO = bN
	bf = be
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf - 1
	bP = bO << 1
	if 0 <= bP {
		bO = bP
		bf = bg
		goto aN
	}
	ar = bg
	goto aM
aE:
	aJ = aH
	bh = W
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = aJ - aI
	if aK < 0 {
		bQ = aJ
		goto k
	}
	if aK != 0 {
		bQ = aK
		goto k
	}
	L = base.F64_mul(j, float64(0))
	goto c
aP:
	aL = bR
	as = X
	goto aF
k:
	bR = bQ << 1
	bi = bh - 1
	if X < bi {
		aJ = bR
		bh = bi
		goto aO
	}
	goto aP
j:
	if uint64(ae) <= 4503599627370495 {
		goto aQ
	}
	aO = ae
	Y = as
aR:
	if 0 < Y {
		goto aS
	}
	bT = int64(uint64(aO) >> (uint(base.I64_extend_i32_u(1-Y)) % 64))
aT:
	L = base.F64_reinterpret_i64(bT | y&int64(-9223372036854775807-1))
	goto c
aQ:
	aN = ae
	bj = as
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj - 1
	bS = aN << 1
	if uint64(aN) < 2251799813685248 {
		aN = bS
		bj = bk
		goto aU
	}
	aO = bS
	Y = bk
	goto aR
aS:
	bT = aO - 4503599627370496 | base.I64_extend_i32_u(Y)<<52
	goto aT
at:
	bG = L
	goto au
av:
	aE = bG
	goto aw
ax:
	bH = d
	goto ay
F:
	bl = 0
	c0 = m.G1
	if c0 == 2 {
		goto aV
	}
	at = Z
	au = s
	av = 4
	aw = 16
	bm = bl
aW:
	da = m.G1
	if da == 2 {
		goto aX
	}
	bn = bl
aY:
	dh = m.G1
	if dh == 0 {
		goto aZ
	}
	ay = at
	az = bm
a0:
	dj = m.G1
	br = 0
	if base.B2i32(dj == br)|base.B2i32(bn == br) != 0 {
		goto a1
	}
	bt = ay
a2:
	dm = m.G1
	if dm == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dw = m.G1
	if dw == 1 {
		l = Z
		n = s
		o = V
		q = w
		p = 2
		goto a
	}
	t = bu
	goto G
aV:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	at = c5
	au = c6
	av = c7
	aw = c8
	bm = c9
	goto aW
a4:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aa
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = az
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	bu = 0
	goto l
aX:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bn = dg
	goto aY
aZ:
	ax = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if ax != 0 {
		goto a5
	}
	bp = ax
	bq = 0
a6:
	ay = bp
	az = bq
	goto a0
a5:
	bo = ax + 12
	di = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bo
	bq = di
	goto a6
a1:
	aa = 0
	bs = 1
	m.StepsLeft = b - 1
	dk = Fn1438(m, az, au, av, aa, aa, aa, bs, aw)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bs {
		goto a4
	}
	bt = dk
	goto a2
a3:
	bu = bt
	goto l
H:
	bv = t + 8
	*(*float64)(unsafe.Add(a, uint32(bv))) = w
	ab = bv
	goto I
J:
	m.StepsLeft = b - 1
	Fn4765(m, t)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		l = ab
		n = s
		o = t
		q = w
		p = 3
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	ac = e + 12
	H = e + 8
	goto M
N:
	m.StepsLeft = b - 1
	Fn2639(m, ac, H)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		l = ac
		n = H
		o = u
		q = x
		p = 4
		goto a
	}
	goto O
P:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = dG
	goto Q
R:
	bw = 1
	m.StepsLeft = b - 1
	dI = Fn5050(m, ad, 37, bw, e)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bw {
		l = ad
		n = H
		o = u
		q = x
		p = 5
		goto a
	}
	bx = dI
	goto S
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
U:
	by = 0
	dM = m.G1
	if dM == 2 {
		goto a7
	}
	bz = by
a8:
	dT = m.G1
	if dT == 2 {
		goto a9
	}
	bA = by
ba:
	d0 = m.G1
	if d0 == 0 {
		goto bb
	}
	aD = bz
bc:
	d2 = m.G1
	bB = 0
	if base.B2i32(d2 == bB)|base.B2i32(bA == bB) != 0 {
		goto bd
	}
be:
	d4 = m.G1
	if d4 == 0 {
		goto bf
	}
bg:
	ef = m.G1
	if ef == 1 {
		l = aA
		n = aB
		o = aC
		q = aF
		p = 6
		goto a
	}
	goto V
a7:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bz = dS
	goto a8
bh:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bD
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aD
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bD
	goto bg
a9:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bA = dZ
	goto ba
bb:
	d1 = *(*int32)(unsafe.Add(a, _consts[54]))
	aD = d1
	goto bc
bd:
	bC = 0
	m.StepsLeft = b - 1
	Fn1016(m, aD, 16891770, bC)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2680(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aS, aT, aU, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, ac, a7, a8, a9, ba, bb, D, bc, bd, be, bf, E, ad, N, ae int32
	var bg, bh, bi, bj, bk, bl, bm, g, bn, bo, af, F, h, bp, ag, c int32
	var ah, d, bq, O, G, br, ai, bs, n, bt, aj, bu, o, p, bv, ak int32
	var al, bw, bx, by, bz, bA, am, bB, bC, q, an, bD, bE, bF, bG, bH int32
	var bI, bJ, ao, bK, bL, P, H, bM, ap, bN, bO, bP, aq, bQ, bR, bS int32
	var bT, bU, bV, bW, ar, bX, bY, bZ, as, b0, I, b1, b2, at, b3, b4 int32
	var r, Q, s, b5, au, b6, b7, b8, b9, ca, av, cb, cc, t, R, cd int32
	var ce, cf, cg, ch, ci, cj, S, ck, aw, cl, cm, u, cn, co, ax, cp int32
	var T, cq, ay, cr, cs, az, aA, aB, ct, cu, cv, cw, cx, cy, aC, cz int32
	var cA, cB, aD, cC, J, cD, cE, i, v, j, cF, U, cG, cH, cI, cJ int32
	var cK, V, cL, cM, cN, e, aE, aF, cO, cP, cQ, cR, cS, cT, cU, W int32
	var cV, cW, cX, aG, cY, X, Y, cZ, aH, c0, c1, f, c2, c3, c4, c5 int32
	var aI, c6, c7, aJ, aK, c8, c9, da, db, dc, dd, Z, de, df, dg, K int32
	var dh, w, di, aL, aM, aN, aa, aO, dj, dk, ab, dl, dm, dn, k, do int32
	var x, y, z, A, dp, dq, dr, ds, dt, du, L, dv, dw, dx, aP, dy int32
	var aQ, dz, dA, dB, dC, dD, dE, aR, dF, dG, dH, dI, dJ int32
	var l, dK float64
	_ = bN
	B = 0
	aS = m.G1
	if aS == 2 {
		goto m
	}
	C = l0
n:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto o
	}
	ac = 0
p:
	if base.B2i32(aZ == 0)|base.B2i32(ac == 0) != 0 {
		goto q
	}
	aQ = C
r:
	dz = m.G1
	if dz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	C = aY
	goto n
t:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + aR
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = C
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + aR
	m.StepsLeft = b
	return 0
o:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ac = a6
	goto p
q:
	a7 = m.G1
	if a7 == 2 {
		goto u
	}
	E = C
	ad = B
	N = B
	ae = B
v:
	bg = m.G1
	if bg == 2 {
		goto w
	}
	g = B
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	F = ad
	h = ae
z:
	bp = m.G1
	if F != 0 {
		goto A
	}
	ag = 1
B:
	if ag != 0 {
		goto C
	}
	aN = E
	aa = F
	aO = N
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	ab = aN
F:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	k = aa
a:
	do = m.G1
	if do == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dy = m.G1
	if dy == 1 {
		goto t
	}
	aQ = aP
	goto r
u:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = bc
	ad = bf
	N = be
	ae = bd
	goto v
b:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = A
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	aP = 0
	goto g
w:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto x
y:
	bo = m.G0
	af = bo - 48
	m.G0 = af
	F = base.B2i32(E == 2)
	h = af
	goto z
A:
	ag = bp
	goto B
C:
	c = E
	ah = F
	d = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto L
	}
	G = ah
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	n = G
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	o = n
	p = d
Q:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(g == ak) != 0 {
		goto R
	}
	I = c
S:
	b1 = m.G1
	if b1 == 0 {
		goto T
	}
U:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
	r = I
	Q = o
	s = p
Y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 2) != 0 {
		goto Z
	}
	J = Q
aa:
	cD = m.G1
	if cD == 0 {
		goto ab
	}
	i = r
	v = J
	j = s
d:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	w = i
ad:
	di = m.G1
	if di == 0 {
		goto ae
	}
	aM = v
af:
	aN = w
	aa = aM
	aO = j
	goto D
L:
	if c&1 == 0 {
		G = base.B2i32(c == 0)
		goto M
	}
	O = c >> 1
	if d == 0 {
		k = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(O) >> 31)
	k = O
	goto a
N:
	if G != 0 {
		i = c
		v = G
		j = d
		goto d
	}
	ai = c & 2
	if ai != 0 {
		i = c
		v = ai
		j = d
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	n = bs&31 - 4
	goto O
P:
	switch n {
	case 0:
	default:
		i = c
		v = n
		j = d
		goto d
	case 6:
		r = c
		Q = n
		s = d
		goto Y
	}
	l = *(*float64)(unsafe.Add(a, uint32(c+8)))
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto h
	}
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if d != 0 {
		goto ag
	}
ah:
	if base.F64_ge(l, float64(0)) != 0 {
		goto ai
	}
	aj = base.I32_trunc_sat_f64_s(l)
aj:
	k = aj
	goto a
h:
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	o = h + 16
	p = bu
	goto Q
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_le(l, float64(-1))
	goto ah
ai:
	aj = base.I32_trunc_sat_f64_u(l)
	goto aj
R:
	al = 0
	bw = m.G1
	if bw == 2 {
		goto ak
	}
	q = o
	an = al
al:
	bD = m.G1
	if bD == 2 {
		goto am
	}
	ao = al
an:
	bK = m.G1
	if bK == 0 {
		goto ao
	}
	H = an
ap:
	bM = m.G1
	ap = 0
	if base.B2i32(bM == ap)|base.B2i32(ao == ap) != 0 {
		goto aq
	}
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b0 = m.G1
	if b0 == 1 {
		x = c
		y = o
		z = p
		A = 0
		goto b
	}
	I = as
	goto S
ak:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	bC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	q = bB
	an = bC
	goto al
at:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = H
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	as = 0
	goto i
am:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ao = bJ
	goto an
ao:
	bL = m.G0
	P = bL - 16
	m.G0 = P
	dK = *(*float64)(unsafe.Add(a, uint32(c+8)))
	*(*float64)(unsafe.Add(a, uint32(P))) = dK
	H = P
	goto ap
aq:
	m.StepsLeft = b - 1
	bN = Fn3927(m, q, 24, 16833216, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto at
	}
	goto ar
as:
	m.StepsLeft = b - 1
	aq = Fn6039(m, q, 32)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto au
	}
av:
	m.G0 = H + 16
	as = q
	goto i
au:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bQ)
	goto av
T:
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16810903, h)
	a = m.M
	b = m.StepsLeft
	at = 1
	b3 = m.G1
	if b3 == at {
		x = I
		y = o
		z = p
		A = at
		goto b
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	au = 0
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	t = r
	R = au
ax:
	cd = m.G1
	if cd == 2 {
		goto ay
	}
	S = au
az:
	ck = m.G1
	aw = 0
	if base.B2i32(ck == aw)|base.B2i32(S == aw) != 0 {
		goto aA
	}
	u = R
aB:
	cn = m.G1
	if cn == 0 {
		goto aC
	}
	T = t
aD:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(S == 1) != 0 {
		goto aE
	}
aF:
	cs = m.G1
	if cs == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cC = m.G1
	if cC == 1 {
		x = r
		y = Q
		z = s
		A = 2
		goto b
	}
	J = aD
	goto aa
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	cc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	t = cb
	R = cc
	goto ax
k:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aD = 0
	goto j
ay:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto az
aA:
	m.StepsLeft = b - 1
	cl = Fn383(m, t, 16830227)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		az = t
		aA = R
		aB = 0
		goto k
	}
	u = cl
	goto aB
aC:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if co&32 != 0 {
		goto aH
	}
	if 2147483648 < uint32(u) {
		goto aI
	}
	ax = 0 - u
aJ:
	aD = ax
	goto j
aI:
	cp = *(*int32)(unsafe.Add(a, _consts[55]))
	T = cp
	goto aD
aH:
	ax = u
	goto aJ
aE:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16830204, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cr = m.G1
	if cr == ay {
		az = T
		aA = u
		aB = ay
		goto k
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if s == 0 {
		k = J
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32(cE^-1)>>13) & 1
	k = J
	goto a
ac:
	U = 0
	cG = m.G1
	if cG == 2 {
		goto aK
	}
	e = i
	aE = U
	aF = U
aL:
	cO = m.G1
	if cO == 2 {
		goto aM
	}
	W = U
aN:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	X = aE
	Y = aF
aP:
	cZ = m.G1
	aH = 0
	if base.B2i32(cZ == aH)|base.B2i32(W == aH) != 0 {
		goto aQ
	}
	f = X
aR:
	c2 = m.G1
	if c2 == 0 {
		goto aS
	}
aT:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(W == 1) != 0 {
		goto aU
	}
aV:
	c7 = m.G1
	if c7 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dh = m.G1
	if dh == 1 {
		x = i
		y = v
		z = j
		A = 3
		goto b
	}
	w = K
	goto ad
aK:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	cM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = cL
	aE = cN
	aF = cM
	goto aL
l:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aK
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	K = 0
	goto c
aM:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	W = cU
	goto aN
aO:
	if e&1 != 0 {
		goto aX
	}
	if e == 0 {
		goto e
	}
	if e&2 != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW&31 != 10 {
		goto e
	}
	K = e
	goto c
aX:
	K = e
	goto c
e:
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cX + 8
	cY = *(*int32)(unsafe.Add(a, uint32(aG)))
	X = aG
	Y = cY
	goto aP
aQ:
	m.StepsLeft = b - 1
	c0 = Fn2843(m, e, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aJ = X
		aK = 0
		goto l
	}
	f = c0
	goto aR
aS:
	if f&1 == 0 {
		goto aY
	}
aZ:
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c4+8))) = Y
	K = f
	goto c
f:
	goto aT
aY:
	if f == 0 {
		goto f
	}
	if f&2 != 0 {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c3&31 != 10 {
		goto f
	}
	goto aZ
aU:
	m.StepsLeft = b - 1
	Fn2844(m, e, 16811085, 16784433, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c6 = m.G1
	if c6 == aI {
		aJ = f
		aK = aI
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aL = base.B2i32(w != 2)
	if w != 2 {
		c = w
		ah = aL
		d = j
		goto K
	}
	aM = aL
	goto af
E:
	dk = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = dk
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, ab, 16810967, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		x = ab
		y = aa
		z = aO
		A = 4
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = h + 48
	aP = k
	goto g
s:
	m.StepsLeft = b
	return aQ
}
func Fn2710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cr, cs, ct, cu, cv, F, cw, cx, cy, cz, t, i, a3, ab, cA int32
	var cB, cC, cD, cE, cF, cG, d, cH, x, cI, c, cJ, a4, cK, a5, ac int32
	var cL, cM, cN, cO, cP, ad, cQ, cR, cS, j, a6, a7, cT, cU, cV, cW int32
	var cX, cY, cZ, ae, c0, c1, c2, a8, c3, af, ag, c4, a9, c5, c6, s int32
	var c7, c8, c9, da, ba, db, dc, bb, bc, dd, de, df, dg, dh, di, ah int32
	var dj, dk, dl, G, dm, bd, dn, H, do, be, dp, y, bf, dq, ai, dr int32
	var ds, dt, du, dv, aj, dw, dx, dy, z, bg, bh, dz, dA, dB, dC, dD int32
	var dE, dF, ak, dG, dH, dI, I, al, dJ, bi, dK, dL, e, dM, dN, dO int32
	var bj, dP, dQ, bk, bl, am, bm, dR, bn, bo, bp, bq, dS, dT, dU, dV int32
	var dW, dX, an, dY, dZ, d0, br, bs, d1, J, d2, d3, d4, ao, d5, K int32
	var d6, ap, u, L, aq, d7, bt, r, v, d8, bu, ar, d9, as, ea, eb int32
	var ec, ed, ee, at, ef, eg, eh, A, bv, bw, ei, ej, ek, el, em, en int32
	var eo, au, ep, eq, er, N, av, es, bx, et, eu, f, ev, ew, ex, by int32
	var ey, ez, bz, bA, aw, bB, eA, bC, bD, bE, bF, eB, eC, eD, eE, eF int32
	var eG, ax, eH, eI, eJ, bG, eK, ay, eL, az, eM, aA, eN, eO, eP, eQ int32
	var eR, aB, eS, eT, eU, B, bH, bI, eV, eW, eX, eY, eZ, e0, e1, aC int32
	var e2, e3, e4, O, aD, e5, bJ, e6, e7, g, e8, e9, fa, bK, fb, fc int32
	var bL, bM, aE, bN, fd, bO, bP, bQ, bR, fe, ff, fg, fh, fi, fj, aF int32
	var fk, fl, fm, bS, fn, aG, fo, bT, bU, P, aH, bV, fp, Q, fq, fr int32
	var fs, aI, ft, C, aJ, R, fu, aK, fv, fw, fx, fy, fz, aL, fA, fB int32
	var fC, S, bW, bX, fD, fE, fF, fG, fH, fI, fJ, aM, fK, fL, fM, T int32
	var aN, fN, bY, fO, fP, k, fQ, fR, fS, bZ, fT, fU, b0, fV, b1, b2 int32
	var b3, fW, fX, fY, fZ, f0, f1, aO, f2, f3, f4, b4, f5, U, f6, f7 int32
	var f8, aP, f9, b5, aQ, aR, ga, aS, b6, b7, b8, V, aT, gb, aU, gc int32
	var gd, ge, gf, gg, aV, gh, gi, gj, D, b9, ca, gk, gl, gm, gn, gp int32
	var gq, gr, aW, gs, gt, gu, W, aX, gv, cb, gw, gx, h, gy, gz, gA int32
	var cc, gB, gC, cd, ce, aY, cf, gD, cg, ch, ci, cj, gE, gF, gG, gH int32
	var gI, gJ, aZ, gK, gL, gM, ck, gN, a0, gO, X, cl, cm, gP, cn, w int32
	var a1, co, cp, gQ, Y, gR, a2, gS, gT, gU, cq, E, gV, l, n, o int32
	var p, q, gW, gX, gY, gZ, g0, g1, Z, g2, g3, g4 int32
	aa = 0
	cr = m.G1
	if cr == 2 {
		goto q
	}
	t = l0
	i = l1
	a3 = aa
	ab = aa
r:
	cA = m.G1
	if cA == 2 {
		goto s
	}
	d = aa
t:
	cH = m.G1
	if cH != 0 {
		goto u
	}
	x = base.B2i32(t&1 == 0)
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	c = ab
x:
	cJ = m.G1
	if c != 0 {
		goto y
	}
	a4 = 1
z:
	if a4 != 0 {
		goto A
	}
	H = t
B:
	do = m.G1
	be = 1
	dp = m.G1
	if dp != 0 {
		goto C
	}
	y = i & be
D:
	if y != 0 {
		goto E
	}
	bf = be
F:
	if bf != 0 {
		goto G
	}
	K = H
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	u = K
	L = i
	aq = y
J:
	d7 = m.G1
	if d7 == 0 {
		goto K
	}
	r = L
	v = aq
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
	ar = u
N:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	ay = ar
P:
	eL = m.G1
	if eL == 0 {
		P = ay
		aH = v
		goto Q
	}
	az = ay
R:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	aG = az
T:
	fo = m.G1
	if fo == 0 {
		goto U
	}
	bU = v
V:
	P = aG
	aH = bU
Q:
	bV = 1
	fp = m.G1
	if fp != 0 {
		goto W
	}
	Q = r<<(uint(bV)%32) | bV
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	aI = P
Z:
	ft = m.G1
	if ft == 0 {
		goto aa
	}
	C = aI
	aJ = Q
	R = aH
ab:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 6) != 0 {
		goto ac
	}
	U = aJ
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aP = C
af:
	f9 = m.G1
	if f9 == 0 {
		goto ag
	}
	b5 = aP
	aQ = U
	aR = R
ah:
	ga = m.G1
	if ga == 0 {
		goto ai
	}
	V = b5
	aT = aQ
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	a0 = V
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	X = a0
	cl = aT
	cm = aR
an:
	gP = m.G1
	if gP == 0 {
		goto ao
	}
	w = X
	a1 = cl
	co = cm
	cp = c
ap:
	gQ = m.G1
	if gQ == 0 {
		goto aq
	}
	a2 = co
ar:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
	cq = a2
at:
	E = cq
b:
	gV = m.G1
	if gV == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	t = cw
	i = cz
	a3 = cx
	ab = cy
	goto r
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = q
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = l
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = p
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	m.StepsLeft = b
	return 0
s:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	d = cG
	goto t
u:
	x = a3
	goto v
w:
	if x != 0 {
		w = t
		a1 = i
		co = x
		cp = ab
		goto ap
	}
	c = t >> 1
	goto x
y:
	a4 = cJ
	goto z
A:
	cK = m.G1
	a5 = 0
	if base.B2i32(cK == a5)|base.B2i32(d == a5) != 0 {
		goto av
	}
	bd = t
aw:
	dn = m.G1
	if dn == 0 {
		goto ax
	}
	H = bd
	goto B
av:
	ac = 0
	cL = m.G1
	if cL == 2 {
		goto ay
	}
	j = i
	a6 = ac
	a7 = ac
az:
	cT = m.G1
	if cT == 2 {
		goto aA
	}
	ae = ac
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	af = a6
	ag = a7
aD:
	c4 = m.G1
	a9 = 0
	if base.B2i32(c4 == a9)|base.B2i32(ae == a9) != 0 {
		goto aE
	}
	s = af
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
aH:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ae == 1) != 0 {
		goto aI
	}
aJ:
	dc = m.G1
	if dc == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		l = t
		n = i
		o = x
		p = c
		q = 0
		goto a
	}
	bd = G
	goto aw
ay:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j = cQ
	a6 = cS
	a7 = cR
	goto az
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bc
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	G = 0
	goto c
aA:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ae = cZ
	goto aB
aC:
	if j&1 != 0 {
		goto aL
	}
	if j == 0 {
		goto d
	}
	if j&2 != 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c1&31 != 10 {
		goto d
	}
	G = j
	goto c
aL:
	G = j
	goto c
d:
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = c2 + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	af = a8
	ag = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	c5 = Fn2843(m, j, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bb = af
		bc = 0
		goto f
	}
	s = c5
	goto aF
aG:
	if s&1 == 0 {
		goto aM
	}
aN:
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c9+8))) = ag
	G = s
	goto c
e:
	goto aH
aM:
	if s == 0 {
		goto e
	}
	if s&2 != 0 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c8&31 != 10 {
		goto e
	}
	goto aN
aI:
	m.StepsLeft = b - 1
	Fn2844(m, j, 16811085, 16784433, s)
	a = m.M
	b = m.StepsLeft
	ba = 1
	db = m.G1
	if db == ba {
		bb = s
		bc = ba
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b
	return 1
C:
	y = x
	goto D
E:
	bf = do
	goto F
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 1) != 0 {
		goto aO
	}
	J = H
aP:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 2) != 0 {
		goto aQ
	}
	ao = J
aR:
	d5 = m.G1
	if d5 == 0 {
		goto aS
	}
	K = ao
	goto H
aO:
	ai = 0
	dr = m.G1
	if dr == 2 {
		goto aT
	}
	z = c
	bg = ai
	bh = ai
aU:
	dz = m.G1
	if dz == 2 {
		goto aV
	}
	ak = ai
aW:
	dG = m.G1
	if dG == 0 {
		goto aX
	}
	I = bg
	al = bh
aY:
	dJ = m.G1
	bi = 0
	if base.B2i32(dJ == bi)|base.B2i32(ak == bi) != 0 {
		goto aZ
	}
	e = I
a0:
	dM = m.G1
	if dM == 0 {
		goto a1
	}
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ak == 1) != 0 {
		goto a3
	}
a4:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	d1 = m.G1
	if d1 == bs {
		l = H
		n = i
		o = y
		p = c
		q = bs
		goto a
	}
	J = br
	goto aP
aT:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	z = dw
	bg = dy
	bh = dx
	goto aU
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bq
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	br = 0
	goto g
aV:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ak = dF
	goto aW
aX:
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	I = dI
	al = dH
	goto aY
aZ:
	m.StepsLeft = b - 1
	dK = Fn1440(m, I, al, 10, 20)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = I
		bq = 0
		goto h
	}
	e = dK
	goto a0
a1:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dN&-253953 | 57344
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dP = m.G1
	if dP == bj {
		bp = e
		bq = bj
		goto h
	}
	goto a4
a5:
	bk = z >> 31
	bl = bk ^ z - bk
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am&16384 != 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bl
	bn = am
	bo = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bo
	if z < 0 {
		goto a8
	}
a9:
	br = e
	goto g
a6:
	bm = am&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	bn = bm
	bo = bl
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(e))) = bn & -8193
	goto a9
aQ:
	m.StepsLeft = b - 1
	d3 = Fn423(m, J, i)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = J
		n = i
		o = y
		p = c
		q = 2
		goto a
	}
	ao = d3
	goto aR
aS:
	m.StepsLeft = b
	return ao
I:
	ap = i >> 1
	if ap == 0 {
		E = K
		goto b
	}
	u = ap
	L = base.B2i32(0 <= ap)
	aq = K
	goto J
K:
	if L != 0 {
		X = u
		cl = L
		cm = aq
		goto an
	}
	bt = 0 - u
	r = bt
	v = base.B2i32(31 < uint32(bt))
	goto L
M:
	if v != 0 {
		az = u
		goto R
	}
	bu = base.B2i32(int32(uint32(c)>>(uint(u+31)%32)) == 0)
	if int32(uint32(c)>>(uint(u+31)%32)) == 0 {
		b5 = bu
		aQ = r
		aR = v
		goto ah
	}
	ar = bu
	goto N
O:
	as = 0
	ea = m.G1
	if ea == 2 {
		goto ba
	}
	A = c
	bv = as
	bw = as
bb:
	ei = m.G1
	if ei == 2 {
		goto bc
	}
	au = as
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
	N = bv
	av = bw
bf:
	es = m.G1
	bx = 0
	if base.B2i32(es == bx)|base.B2i32(au == bx) != 0 {
		goto bg
	}
	f = N
bh:
	ev = m.G1
	if ev == 0 {
		goto bi
	}
bj:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(au == 1) != 0 {
		goto bk
	}
bl:
	ez = m.G1
	if ez == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eK = m.G1
	if eK == 1 {
		l = ar
		n = r
		o = v
		p = c
		q = 3
		goto a
	}
	ay = bG
	goto P
ba:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	eg = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = ef
	bv = eh
	bw = eg
	goto bb
j:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bF
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = av
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bG = 0
	goto i
bc:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	au = eo
	goto bd
be:
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	N = er
	av = eq
	goto bf
bg:
	m.StepsLeft = b - 1
	et = Fn1440(m, N, av, 10, 20)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bE = N
		bF = 0
		goto j
	}
	f = et
	goto bh
bi:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ew&-253953 | 57344
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	by = 1
	ey = m.G1
	if ey == by {
		bE = f
		bF = by
		goto j
	}
	goto bl
bm:
	bz = A >> 31
	bA = bz ^ A - bz
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw&16384 != 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bA
	bC = aw
	bD = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bD
	if A < 0 {
		goto bp
	}
bq:
	bG = f
	goto i
bn:
	bB = aw&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	bC = bB
	bD = bA
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(f))) = bC & -8193
	goto bq
S:
	aA = 0
	eN = m.G1
	if eN == 2 {
		goto br
	}
	B = c
	bH = aA
	bI = aA
bs:
	eV = m.G1
	if eV == 2 {
		goto bt
	}
	aC = aA
bu:
	e2 = m.G1
	if e2 == 0 {
		goto bv
	}
	O = bH
	aD = bI
bw:
	e5 = m.G1
	bJ = 0
	if base.B2i32(e5 == bJ)|base.B2i32(aC == bJ) != 0 {
		goto bx
	}
	g = O
by:
	e8 = m.G1
	if e8 == 0 {
		goto bz
	}
bA:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aC == 1) != 0 {
		goto bB
	}
bC:
	fc = m.G1
	if fc == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fn = m.G1
	if fn == 1 {
		l = az
		n = r
		o = v
		p = c
		q = 4
		goto a
	}
	aG = bS
	goto T
br:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	B = eS
	bH = eU
	bI = eT
	goto bs
l:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bR
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aD
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	bS = 0
	goto k
bt:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aC = e1
	goto bu
bv:
	e3 = *(*int32)(unsafe.Add(a, _consts[0]))
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = e4
	aD = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	e6 = Fn1440(m, O, aD, 10, 20)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bQ = O
		bR = 0
		goto l
	}
	g = e6
	goto by
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e9&-253953 | 57344
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4765(m, g)
	a = m.M
	b = m.StepsLeft
	bK = 1
	fb = m.G1
	if fb == bK {
		bQ = g
		bR = bK
		goto l
	}
	goto bC
bD:
	bL = B >> 31
	bM = bL ^ B - bL
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE&16384 != 0 {
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bM
	bO = aE
	bP = 1
bF:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bP
	if B < 0 {
		goto bG
	}
bH:
	bS = g
	goto k
bE:
	bN = aE&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	bO = bN
	bP = bM
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(g))) = bO & -8193
	goto bH
U:
	bT = base.B2i32(1073741823 < uint32(r))
	if 1073741823 < uint32(r) {
		C = aG
		aJ = r
		R = bT
		goto ab
	}
	bU = bT
	goto V
W:
	Q = r
	goto X
Y:
	m.StepsLeft = b - 1
	fr = Fn421(m, P, Q)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		l = P
		n = Q
		o = aH
		p = c
		q = 5
		goto a
	}
	aI = fr
	goto Z
aa:
	m.StepsLeft = b
	return aI
ac:
	aK = 0
	fv = m.G1
	if fv == 2 {
		goto bI
	}
	S = 1073741824
	bW = aK
	bX = aK
bJ:
	fD = m.G1
	if fD == 2 {
		goto bK
	}
	aM = aK
bL:
	fK = m.G1
	if fK == 0 {
		goto bM
	}
	T = bW
	aN = bX
bN:
	fN = m.G1
	bY = 0
	if base.B2i32(fN == bY)|base.B2i32(aM == bY) != 0 {
		goto bO
	}
	k = T
bP:
	fQ = m.G1
	if fQ == 0 {
		goto bQ
	}
bR:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aM == 1) != 0 {
		goto bS
	}
bT:
	fU = m.G1
	if fU == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		l = C
		n = aJ
		o = R
		p = c
		q = 6
		goto a
	}
	U = b4
	goto ad
bI:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aL)))
	fB = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	S = fA
	bW = fC
	bX = fB
	goto bJ
n:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = b3
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	b4 = 0
	goto m
bK:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aM = fJ
	goto bL
bM:
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	T = fM
	aN = fL
	goto bN
bO:
	m.StepsLeft = b - 1
	fO = Fn1440(m, T, aN, 10, 20)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		b2 = T
		b3 = 0
		goto n
	}
	k = fO
	goto bP
bQ:
	fR = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fR&-253953 | 57344
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4765(m, k)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fT = m.G1
	if fT == bZ {
		b2 = k
		b3 = bZ
		goto n
	}
	goto bT
bU:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b0&16384 != 0 {
		goto bV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = S
	b1 = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b1
	b4 = k
	goto m
bV:
	*(*int32)(unsafe.Add(a, uint32(k))) = b0&-229377 | 32768
	b1 = S
	goto bW
ae:
	m.StepsLeft = b - 1
	f7 = Fn421(m, C, U)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		l = C
		n = U
		o = R
		p = c
		q = 7
		goto a
	}
	aP = f7
	goto af
ag:
	m.StepsLeft = b
	return aP
ai:
	aS = c << (uint(aQ) % 32)
	b6 = 0
	b7 = base.B2i32(int32(int64(aS)+int64(int32(1073741824))) < b6)
	if b7 != b6 {
		V = aS
		aT = b7
		goto aj
	}
	b8 = 1
	m.StepsLeft = b
	return aS<<(uint(b8)%32) | b8
ak:
	aU = 0
	gc = m.G1
	if gc == 2 {
		goto bX
	}
	D = V
	b9 = aU
	ca = aU
bY:
	gk = m.G1
	if gk == 2 {
		goto bZ
	}
	aW = aU
b0:
	gs = m.G1
	if gs == 0 {
		goto b1
	}
	W = b9
	aX = ca
b2:
	gv = m.G1
	cb = 0
	if base.B2i32(gv == cb)|base.B2i32(aW == cb) != 0 {
		goto b3
	}
	h = W
b4:
	gy = m.G1
	if gy == 0 {
		goto b5
	}
b6:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(aW == 1) != 0 {
		goto b7
	}
b8:
	gC = m.G1
	if gC == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gN = m.G1
	if gN == 1 {
		l = V
		n = aT
		o = aR
		p = c
		q = 8
		goto a
	}
	a0 = ck
	goto al
bX:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aV)))
	gi = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	D = gh
	b9 = gj
	ca = gi
	goto bY
p:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cj
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = D
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	ck = 0
	goto o
bZ:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	aW = gr
	goto b0
b1:
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gu
	aX = gt
	goto b2
b3:
	m.StepsLeft = b - 1
	gw = Fn1440(m, W, aX, 10, 20)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		ci = W
		cj = 0
		goto p
	}
	h = gw
	goto b4
b5:
	gz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gz&-253953 | 57344
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4765(m, h)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gB = m.G1
	if gB == cc {
		ci = h
		cj = cc
		goto p
	}
	goto b8
b9:
	cd = D >> 31
	ce = cd ^ D - cd
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY&16384 != 0 {
		goto ca
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ce
	cg = aY
	ch = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ch
	if D < 0 {
		goto cc
	}
cd:
	ck = h
	goto o
ca:
	cf = aY&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	cg = cf
	ch = ce
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(h))) = cg & -8193
	goto cd
am:
	m.StepsLeft = b
	return a0
ao:
	if !(31 <= uint32(X)) {
		cn = 1
		m.StepsLeft = b
		return c>>(uint(X)%32)<<(uint(cn)%32) | cn
	}
	m.StepsLeft = b
	return c>>31 | 1
aq:
	Y = 2
	if w == 0 {
		E = Y
		goto b
	}
	if w&2 != 0 {
		E = Y
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(w)))
	if gR&31 != 10 {
		E = Y
		goto b
	}
	a2 = Y
	goto ar
as:
	m.StepsLeft = b - 1
	gT = Fn423(m, w, a1)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		l = w
		n = a1
		o = a2
		p = cp
		q = 9
		goto a
	}
	cq = gT
	goto at
au:
	m.StepsLeft = b
	return E
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var c, g, u, v, H, af, ag, ah, I, aS, aT, aU, aV, aW, aX, aY int32
	var j, aZ, a0, ai, J, d, a1, K, a2, a3, a4, L, w, a5, aj, x int32
	var N, y, a6, ak, a7, a8, O, a9, al, am, an, P, Q, R, ao, ba int32
	var S, T, U, bb, bc, ap, aq, h, V, z, k, bd, ar, W, X, be int32
	var as, at, A, Y, Z, aa, ab, bf, au, bg, bh, av, ac, i, l, B int32
	var bi, ad, bj, bk, bl, C, bm, aw, bn, bo, ax, bp, ay, D, E, bq int32
	var br, F, bs, bt, bu, az, bv, aA, bw, G, bx, by, bz, ae, bA, aB int32
	var aC, aD, bB, bC, o, p, q, r, s, t, bD, bE, bF, bG, bH, bI int32
	var f, bJ, bK, bL int32
	n = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	c = l0
	g = l1
	u = l2
	v = l3
	H = l4
	af = n
	ag = n
	ah = n
	I = n
e:
	aS = m.G1
	if aS == 2 {
		goto f
	}
	j = n
g:
	aZ = m.G1
	if aZ == 0 {
		goto h
	}
	J = af
	d = ag
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	x = J
	N = ah
	y = I
k:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(j == ak) != 0 {
		goto l
	}
	O = N
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	am = x
	an = y
o:
	P = am
	Q = O
	R = an
p:
	ao = 0
	ba = m.G1
	if ba == ao {
		h = P
		V = Q
		z = R
		k = ao
		goto q
	}
	S = P
	T = Q
	U = R
c:
	bb = m.G1
	if bb != 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = bc
	aq = 1
s:
	h = S
	V = T
	z = ap
	k = aq
q:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	as = k
	at = g
u:
	A = as
	Y = at
	Z = h
	aa = V
	ab = z
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	av = A
	ac = Y
	i = Z
	l = aa
	B = ab
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	ad = base.B2i32(l == 2)
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	C = ad
D:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	ax = C
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	D = ax
	E = ac
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	F = D
J:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	az = F
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	G = az
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	ae = G
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	aC = ae
V:
	aD = aC
W:
	bB = m.G1
	if bB == 0 {
		goto X
	}
b:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 36
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aJ
	g = aR
	u = aK
	v = aL
	H = aM
	af = aN
	ag = aO
	ah = aP
	I = aQ
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = t
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 36
	m.StepsLeft = b
	return 0
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	j = aY
	goto g
h:
	a0 = m.G0
	ai = a0 - 16
	m.G0 = ai
	J = base.B2i32(c <= 0)
	d = ai
	goto i
j:
	if J == 0 {
		goto Z
	}
	w = 0
	a5 = base.B2i32(c < w)
	if c < w {
		A = c
		Y = g
		Z = w
		aa = a5
		ab = I
		goto v
	}
	aj = 2
	P = w
	Q = aj
	R = aj
	goto p
aa:
	x = a2
	N = K
	y = L
	goto k
Z:
	K = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<(uint(K)%32)+g-4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	L = Fn4895(m, a4)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto aa
	}
	S = c
	T = K
	U = L
	goto c
l:
	m.StepsLeft = b - 1
	a7 = Fn1634(m, x)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = c
		p = g
		q = x
		r = N
		s = y
		t = 0
		goto a
	}
	O = a7
	goto m
n:
	al = c - 1
	if al != 0 {
		S = al
		T = O
		U = y
		goto c
	}
	am = 0
	an = 2
	goto o
r:
	ap = U
	aq = c
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(u))) = z
	if uint32(h) <= uint32(k) {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k<<2+g)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	W = k + 1
	X = ar
ac:
	be = base.B2i32(W == h)
	if W == h {
		av = be
		ac = X
		i = h
		l = V
		B = z
		goto z
	}
	as = h
	at = X
	goto u
ab:
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	W = k
	X = g
	goto ac
w:
	m.StepsLeft = b - 1
	Fn4903(m, A, 0, 2)
	a = m.M
	b = m.StepsLeft
	au = 1
	bg = m.G1
	if bg == au {
		o = A
		p = Y
		q = Z
		r = aa
		s = ab
		t = au
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ad = av
	goto B
C:
	if ad != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	C = d + 8
	goto D
E:
	aw = 2
	m.StepsLeft = b - 1
	bn = Fn513(m, l, C, aw, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		o = C
		p = ac
		q = i
		r = l
		s = B
		t = aw
		goto a
	}
	ax = bn
	goto F
G:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ay
	E = base.B2i32(ay == 10)
	goto H
I:
	if E != 0 {
		az = D
		goto N
	}
	if i == 0 {
		ae = D
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	F = br
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16851690, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = F
		p = E
		q = i
		r = l
		s = B
		t = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA == 10 {
		goto b
	}
	if uint32(i) < 2 {
		aD = aA
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	G = bw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16851670, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		o = G
		p = E
		q = i
		r = l
		s = B
		t = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == 10 {
		goto b
	}
	aC = aB
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	goto b
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var aB, X, Y, u, a7, a8, Z, G, aa, ct, cu, cv, cw, cx, cy, cz int32
	var o, cA, cB, H, a9, ab, e, j, cC, ba, aC, cD, cE, cF, cG, cH int32
	var bb, cI, cJ, ac, bc, cK, cL, cM, cN, cO, cP, cQ, bd, cR, be, p int32
	var bf, cS, cT, cU, bg, cV, cW, aD, cX, bh, cY, cZ, c0, c1, c2, c3 int32
	var c4, bi, c5, c6, c7, bj, c8, bk, c9, da, ad, db, aE, dc, dd, de int32
	var df, dg, aF, dh, di, dj, ae, bl, aG, dk, dl, dm, dn, do, dp, dq int32
	var af, dr, ds, bm, I, dt, bn, du, dv, J, dw, ag, dx, ah, dy, dz int32
	var dA, ai, dB, bo, dC, dD, aj, dE, dF, dG, aH, dH, dI, dJ, aI, aJ int32
	var aK, dK, dL, dM, dN, dO, dP, aL, dQ, dR, dS, bp, dT, dU, aM, bq int32
	var dV, dW, aN, c, k, v, dX, d, br, dY, bs, K, bt, bu, L, dZ int32
	var bv, N, bw, bx, O, d0, aO, P, by, bz, Q, d1, bA, bB, f, g int32
	var l, d2, ak, aP, d3, bC, bD, bE, bF, aQ, aR, al, w, x, am, bG int32
	var d4, bH, bI, bJ, bK, d5, bL, an, R, q, d6, ao, d7, bM, d8, d9 int32
	var ea, eb, ec, aS, ed, ee, ef, aT, S, bN, eg, eh, ei, ej, ek, el int32
	var em, ap, en, T, eo, ep, aq, eq, bO, bP, er, es, U, et, eu, bQ int32
	var ev, V, ew, ex, ey, ez, aU, eA, aV, aW, aX, eB, eC, eD, eE, eF int32
	var eG, aY, eH, eI, eJ, bR, eK, aZ, eL, bS, eM, bT, a0, bU, ar, eN int32
	var as, eO, bV, eP, eQ, bW, bX, at, r, s, y, eR, bY, eS, eT, eU int32
	var eV, eW, bZ, eX, eY, au, b0, eZ, av, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, b1, e8, e9, a1, fa, b2, fb, fc, a2, fd, fe, ff, fg, fh, fi int32
	var b3, fj, fk, fl, b4, fm, aw, fn, fo, fp, fq, a3, a4, b5, b6, fr int32
	var b7, fs, b8, ax, ay, az, aA, ft, b9, ca, cb, cc, fu, fv, a5, fw int32
	var fx, fy, z, A, B, C, D, E, fz, fA, fB, fC, fD, fE, i, fF int32
	var fG, fH int32
	var fI, n, cd, fJ, a6, W, ce, F float64
	t = 0
	cf = m.G1
	if cf == 2 {
		goto t
	}
	aB = l0
	X = l1
	Y = l2
	u = l3
	a7 = t
	a8 = t
	Z = t
	G = t
	aa = t
	n = float64(0)
u:
	ct = m.G1
	if ct == 2 {
		goto v
	}
	o = t
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	ab = aB
	e = a7
	j = a8
y:
	cC = m.G1
	ba = 0
	if base.B2i32(cC == ba)|base.B2i32(o == ba) != 0 {
		goto z
	}
	bk = ab
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	ad = bk
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	c = ad
	k = Z
	v = aa
G:
	dX = m.G1
	if dX == 0 {
		goto H
	}
	an = j
	R = k
	q = G
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	ao = an
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(o == 2) != 0 {
		goto L
	}
	aZ = ao
M:
	eL = m.G1
	if eL == 0 {
		ar = aZ
		goto N
	}
	bS = aZ
O:
	eM = m.G1
	if eM == 0 {
		goto P
	}
	bU = bS
Q:
	ar = bU
N:
	eN = m.G1
	if eN == 0 {
		goto R
	}
S:
	as = ar
g:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	bW = c
	bX = R
U:
	at = bW
	r = as
	s = bX
	y = q
h:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(o == 3) != 0 {
		goto V
	}
	aw = at
W:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(o == 4) != 0 {
		goto X
	}
	a6 = n
Y:
	fp = m.G1
	if fp == 0 {
		goto Z
	}
	b8 = aw
aa:
	ax = b8
	ay = r
	az = s
	aA = y
	W = a6
d:
	ft = m.G1
	if ft == 0 {
		goto ab
	}
	b9 = ax
	ca = ay
	cb = az
	cc = aA
	ce = W
ac:
	fu = m.G1
	if fu == 0 {
		goto ad
	}
	a5 = b9
ae:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
ag:
	fy = m.G1
	if fy == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 44
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fI = *(*float64)(unsafe.Add(a, uint32(h)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = ck
	X = cs
	Y = cl
	u = cm
	a7 = cn
	a8 = co
	Z = cp
	G = cq
	aa = cr
	n = fI
	goto u
b:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = E
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = F
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 44
	m.StepsLeft = b
	return float64(0)
v:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	o = cz
	goto w
x:
	cB = m.G0
	H = cB - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aB
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	ab = H + 12
	e = H
	j = a9
	goto y
z:
	aC = 0
	cD = m.G1
	if cD == 2 {
		goto ai
	}
	ac = ab
	bc = aC
aj:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	bd = aC
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	p = bc
	bf = aC
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
ap:
	cU = m.G1
	bg = 0
	if base.B2i32(cU == bg)|base.B2i32(bd == bg) != 0 {
		goto aq
	}
	aD = p
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
at:
	bh = aD
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c8 = m.G1
	if c8 == 1 {
		z = ab
		A = j
		B = Z
		C = G
		D = aa
		F = n
		E = 0
		goto b
	}
	bk = bj
	goto A
ai:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ac = cI
	bc = cJ
	goto aj
aw:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	bj = 0
	goto i
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bd = cQ
	goto al
am:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	p = be
	bf = base.B2i32(be == 0)
	goto an
ao:
	if bf != 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if cT&31 == 5 {
		bh = p
		goto au
	}
j:
	goto ap
aq:
	m.StepsLeft = b - 1
	cV = Fn2845(m, p, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aw
	}
	aD = cV
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD
	goto at
av:
	bj = bh
	goto i
B:
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = da
	goto C
D:
	aE = 0
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	ae = ad
	bl = aE
	aG = aE
ay:
	dk = m.G1
	if dk == 2 {
		goto az
	}
	af = aE
aA:
	dr = m.G1
	if dr == 0 {
		goto aB
	}
	I = bl
aC:
	dt = m.G1
	bn = 0
	if base.B2i32(dt == bn)|base.B2i32(af == bn) != 0 {
		goto aD
	}
	J = ae
aE:
	dw = m.G1
	if dw != 0 {
		goto aF
	}
	ag = base.B2i32(J == -1)
aG:
	dx = m.G1
	if dx == 0 {
		goto aH
	}
	ai = J
aI:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(af == 1) != 0 {
		goto aJ
	}
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	aj = ai
k:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	aH = aj
aN:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(af == 2) != 0 {
		goto aO
	}
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
l:
	bp = 1
	dT = m.G1
	if dT == bp {
		z = ad
		A = j
		B = Z
		C = G
		D = aa
		F = n
		E = bp
		goto b
	}
	goto E
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	di = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ae = dh
	bl = dj
	aG = di
	goto ay
e:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aK
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aJ
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	goto l
az:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	af = dq
	goto aA
aB:
	ds = m.G0
	bm = ds - 16
	m.G0 = bm
	I = bm
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn604(m, ae)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aI = ae
		aJ = aG
		aK = 0
		goto e
	}
	J = du
	goto aE
aF:
	ag = aG
	goto aG
aH:
	if ag != 0 {
		dA = *(*int32)(unsafe.Add(a, _consts[9]))
		ai = dA
		goto aI
	}
	if 3 <= uint32(J) {
		goto aR
	}
aS:
	m.G0 = I + 16
	goto l
aR:
	m.StepsLeft = b - 1
	ah = Fn611(m, J)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if dy != 1 {
		aj = ah
		goto k
	}
	m.StepsLeft = b - 1
	dz = Fn601(m, ah)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		aj = ah
		goto k
	}
	goto aS
aJ:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dC = m.G1
	if dC == bo {
		aI = ai
		aJ = ag
		aK = bo
		goto e
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dF = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	dG = *(*int32)(unsafe.Add(a, _consts[52]))
	aH = dG
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, aH, 16802747, I)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aI = aH
		aJ = ag
		aK = 2
		goto e
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = aM + 12
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if dV&32 != 0 {
		goto aT
	}
	aN = bq
aU:
	c = aN
	k = aM
	v = base.B2i32(aN == 0)
	goto G
aT:
	dW = *(*int32)(unsafe.Add(a, uint32(bq)))
	aN = dW
	goto aU
H:
	if v != 0 {
		at = c
		r = j
		s = k
		y = G
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		goto m
	}
	br = 0
	if c&3 == br {
		goto n
	}
	if d == 0 {
		goto n
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dY == 0 {
		goto aV
	}
	bs = 1
	K = d - bs
	bt = 0
	bu = base.B2i32(K != bt)
	L = c + bs
	if L&3 == bt {
		f = L
		g = K
		l = bu
		goto a
	}
	if K == 0 {
		f = L
		g = K
		l = bu
		goto a
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dZ == 0 {
		w = L
		x = K
		goto c
	}
	bv = 2
	N = d - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = c + bv
	if O&3 == bw {
		f = O
		g = N
		l = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		l = bx
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d0 == 0 {
		w = O
		x = N
		goto c
	}
	aO = 3
	P = d - aO
	by = 0
	bz = base.B2i32(P != by)
	Q = c + aO
	if Q&aO == by {
		f = Q
		g = P
		l = bz
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		l = bz
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d1 == 0 {
		w = Q
		x = P
		goto c
	}
	bA = 4
	bB = d - bA
	f = c + bA
	g = bB
	l = base.B2i32(bB != 0)
a:
	if l == 0 {
		goto o
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d2 == 0 {
		aR = f
		al = g
		goto p
	}
	if uint32(g) < 4 {
		aR = f
		al = g
		goto p
	}
	ak = f
	aP = g
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bC = d3 ^ 0
	bD = -2139062144
	if (16843008-bC|bC)&bD != bD {
		w = ak
		x = aP
		goto c
	}
	bE = 4
	bF = ak + bE
	aQ = aP - bE
	if 3 < uint32(aQ) {
		ak = bF
		aP = aQ
		goto aW
	}
	aR = bF
	al = aQ
p:
	if al == 0 {
		goto o
	}
	w = aR
	x = al
c:
	am = w
	bG = x
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if 0 == d4 {
		goto aY
	}
	bH = 1
	bI = bG - bH
	if bI != 0 {
		am = am + bH
		bG = bI
		goto aX
	}
o:
	bJ = 0
aZ:
	if bJ == 0 {
		goto m
	}
	if Y != 0 {
		b9 = c
		ca = j
		cb = k
		cc = d
		ce = n
		goto ac
	}
	cd = float64(0)
	bK = base.B2i32(u == 0)
	if u == 0 {
		ax = bK
		ay = j
		az = k
		aA = d
		W = cd
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	ax = bK
	ay = j
	az = k
	aA = d
	W = cd
	goto d
m:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if d5 == 0 {
		goto a0
	}
	bL = d + 1
	an = base.B2i32(uint32(bL) < 1024)
	R = bL
	q = d
	goto I
n:
	f = c
	g = d
	l = base.B2i32(d != br)
	goto a
aV:
	w = c
	x = d
	goto c
aY:
	bJ = am
	goto aZ
a0:
	at = c
	r = c
	s = k
	y = d
	goto h
J:
	if an != 0 {
		bS = an
		goto O
	}
	ao = e + 8
	goto K
L:
	bM = 0
	d8 = m.G1
	if d8 == 2 {
		goto a1
	}
	aT = ao
	S = R
	bN = bM
a2:
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	ap = bM
a4:
	en = m.G1
	if en != 0 {
		goto a5
	}
	T = base.B2i32(0 <= S)
a6:
	eo = m.G1
	if eo == 0 {
		goto a7
	}
	aq = aT
a8:
	eq = m.G1
	bO = 0
	if base.B2i32(eq == bO)|base.B2i32(ap == bO) != 0 {
		goto a9
	}
ba:
	es = m.G1
	if es == 0 {
		goto bb
	}
	U = aq
bc:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ap == 1) != 0 {
		goto bd
	}
	V = T
be:
	ew = m.G1
	if ew == 0 {
		goto bf
	}
bg:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ap == 2) != 0 {
		goto bh
	}
	aU = U
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eK = m.G1
	if eK == 1 {
		z = c
		A = ao
		B = R
		C = q
		D = v
		F = n
		E = 2
		goto b
	}
	aZ = bR
	goto M
a1:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	ee = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = ed
	S = ef
	bN = ee
	goto a2
f:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aX
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bR = 0
	goto q
a3:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ap = em
	goto a4
a5:
	T = bN
	goto a6
a7:
	if T != 0 {
		U = aT
		goto bc
	}
	ep = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = ep
	goto a8
a9:
	bP = 0
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16903467, bP)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aV = aq
		aW = T
		aX = bP
		goto f
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	eu = Fn1437(m, 0, 32794, 20)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ev = m.G1
	if ev == bQ {
		aV = U
		aW = T
		aX = bQ
		goto f
	}
	V = eu
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	goto bg
bh:
	m.StepsLeft = b - 1
	ey = Fn1509(m, S)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aV = U
		aW = V
		aX = 2
		goto f
	}
	aU = ey
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(V+16))) = int32(uint32(S+3) >> 2)
	*(*int32)(unsafe.Add(a, uint32(V+8))) = aU
	bR = aU
	goto q
P:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT
	a0 = e - (R+15)&-16
	m.G0 = a0
	if q == bT {
		as = a0
		goto g
	}
	bU = a0
	goto Q
R:
	if q == 0 {
		as = ar
		goto g
	}
	base.MemoryCopy(m, ar, c, q)
	goto S
T:
	bV = as + q
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = bV
	bX = eQ
	goto U
V:
	bY = 0
	eS = m.G1
	if eS == 2 {
		goto bk
	}
	au = s
	b0 = bY
bl:
	eZ = m.G1
	if eZ != 0 {
		goto bm
	}
	av = 0
bn:
	e0 = m.G1
	e1 = m.G1
	if e1 == 2 {
		goto bo
	}
	b1 = bY
bp:
	if base.B2i32(e0 == 0)|base.B2i32(b1 == 0) != 0 {
		goto bq
	}
	a1 = au
br:
	fa = m.G1
	if fa == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fm = m.G1
	if fm == 1 {
		z = at
		A = r
		B = s
		C = y
		D = v
		F = n
		E = 3
		goto b
	}
	aw = b4
	goto W
bt:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = au
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = av
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	b4 = 0
	goto r
bk:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	au = eX
	b0 = eY
	goto bl
bm:
	av = b0
	goto bn
bo:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	b1 = e7
	goto bp
bq:
	m.StepsLeft = b - 1
	e8 = Fn604(m, au)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bt
	}
	a1 = e8
	goto br
bs:
	if a1 < 0 {
		a2 = av
		goto s
	}
	b2 = a1 & 16777215
	fb = *(*int32)(unsafe.Add(a, _consts[25]))
	if fb <= b2 {
		a2 = av
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b2*12)+uint32(_consts[26])))
	a2 = fc
s:
	b4 = a2
	goto r
X:
	m.StepsLeft = b - 1
	fJ = Fn2857(m, r, aw, X, Y, u)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		z = aw
		A = r
		B = s
		C = y
		D = v
		F = n
		E = 4
		goto b
	}
	a6 = fJ
	goto Y
Z:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fq == 0 {
		b7 = e + 12
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = b7
		fs = *(*int32)(unsafe.Add(a, uint32(b7)))
		b8 = fs
		goto aa
	}
	a3 = e + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	if a4 != 0 {
		goto bu
	}
bv:
	ax = a3
	ay = r
	az = s
	aA = y
	W = a6
	goto d
bu:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(a4+16))) = b5
	b6 = a4 + 8
	fr = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	m.StepsLeft = b - 1
	Fn1451(m, fr)
	a = m.M
	b = m.StepsLeft
	goto bv
ab:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
ad:
	fv = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = fv
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1016(m, a5, 16835797, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		z = a5
		A = ca
		B = cb
		C = cc
		D = v
		F = ce
		E = 5
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2994(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bb, bc, bd, be, bf, aa, bg, bh, o, H, bi, bj, bk, bl, bm int32
	var bn, bo, I, bp, ab, bq, br, p, bs, bt, bu, bv, q, J, bw, bx int32
	var by, bz, bA, bB, r, bC, bD, bE, bF, K, ac, s, ad, bG, bH, bI int32
	var bJ, bK, bL, bM, L, bN, bO, ae, af, bP, ag, ah, ai, aj, ak, i int32
	var d, c, al, bQ, bR, g, bS, N, bT, bU, am, an, ao, bV, ap, aq int32
	var bW, ar, as, bX, t, bY, at, O, bZ, b0, b1, b2, b3, u, b4, b5 int32
	var b6, b7, h, P, au, av, b8, b9, ca, cb, cc, cd, ce, v, cf, cg int32
	var aw, ax, ay, ch, e, j, k, ci, az, aA, cj, ck, cl, cm, cn, w int32
	var co, aB, cp, cq, Q, cr, cs, aC, ct, cu, x, cv, cw, aD, cx, R int32
	var cy, cz, S, cA, cB, cC, cD, cE, aE, cF, cG, cH, aF, l, cI, cJ int32
	var cK, cL, aG, T, U, cM, cN, cO, cP, cQ, cR, y, cS, cT, cU, aH int32
	var cV, V, cW, z, aI, cX, cY, aJ, aK, A, aL, cZ, c0, aM, aN, aO int32
	var c1, aP, aQ, B, C, D, c2, c3, aR, c4, c5, W, E, c6, aS, c7 int32
	var c8, aT, aU, X, F, c9, aV, aW, f, da, aX, aY, aZ, a0, db, dc int32
	var dd, de, df, dg, G, dh, di, dj, a1, a2, dk, Y, dl, a3, a4, a5 int32
	var a6, Z, a7, a8, a9, dm, dn, do, dp, dq, dr, ba, ds, dt, du int32
	n = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	o = l0
	H = n
k:
	bi = m.G1
	if bi == 2 {
		goto l
	}
	I = n
m:
	bp = m.G1
	ab = 0
	if base.B2i32(bp == ab)|base.B2i32(I == ab) != 0 {
		goto n
	}
	p = o
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	q = p
	J = H
q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(I == 1) != 0 {
		goto r
	}
	Y = q
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o = bg
	H = bh
	goto k
d:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a9
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	m.StepsLeft = b
	return 0
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	I = bo
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn1043(m, o, 17120260)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		a7 = o
		a8 = H
		a9 = 0
		goto d
	}
	p = bq
	goto o
p:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, _consts[58]))
	bv = *(*int32)(unsafe.Add(a, uint32(p+16)))
	q = bv
	J = bu + bt
	goto q
r:
	bx = m.G1
	if bx == 2 {
		goto u
	}
	K = q
	ac = 0
	s = J
	ad = n
v:
	bG = m.G1
	if bG == 2 {
		goto w
	}
	L = n
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aj = K
	ak = ac
	i = ad
z:
	d = aj
	c = ak
	al = s
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	g = al
C:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	t = g
E:
	bY = m.G1
	at = 0
	if base.B2i32(bY == at)|base.B2i32(L == at) != 0 {
		goto F
	}
	V = c
G:
	cW = m.G1
	if cW == 0 {
		f = V
		goto a
	}
	z = V
	aI = t
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	A = z
	aL = aI
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	B = d
	C = A
	D = aL
e:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
M:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(L == 1) != 0 {
		goto N
	}
O:
	c5 = m.G1
	if c5 == 0 {
		goto P
	}
	W = B
	E = C
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	X = W
	F = E
f:
	c9 = m.G1
	if c9 == 0 {
		goto S
	}
T:
	f = F
a:
	da = m.G1
	if da == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	dk = m.G1
	if dk == a2 {
		a7 = q
		a8 = J
		a9 = a2
		goto d
	}
	Y = a1
	goto s
u:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	K = bF
	ac = bD
	s = bC
	ad = bE
	goto v
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	a1 = 0
	goto g
w:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	L = bM
	goto x
y:
	bO = m.G0
	ae = bO - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = 15
	ah = s + bP&ag
	ai = int32(uint32(ah*-862048943)>>(uint(ag)%32)) | ah*1520566272 ^ s
	aj = af
	ak = int32(uint32(ai*461845907)>>21) | ai*967612416
	i = ae
	goto z
B:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = bR & 15
	goto C
D:
	switch g {
	case 0:
		W = d
		E = c
		goto Q
	case 1:
		goto V
	case 2, 3:
		goto W
	case 4:
	case 5, 7, 8:
		f = c
		goto a
	case 6:
		goto X
	case 9:
		A = c
		aL = g
		goto J
	case 10:
		z = c
		aI = g
		goto H
	case 11:
		goto Y
	default:
		B = d
		C = c
		D = g
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = bX
	goto E
W:
	bW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ar = c + bW
	as = int32(uint32(ar*-862048943)>>15) | ar*1520566272 ^ c
	f = int32(uint32(as*461845907)>>21) | as*967612416
	goto a
V:
	bU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = c + bU
	an = int32(uint32(am*-862048943)>>15) | am*1520566272 ^ c
	ao = int32(uint32(an*461845907)>>21) | an*967612416
	bV = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao + bV
	aq = int32(uint32(ap*-862048943)>>15) | ap*1520566272 ^ ao
	f = int32(uint32(aq*461845907)>>21) | aq*967612416
	goto a
X:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = bT
	F = c
	goto f
Y:
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if N == 0 {
		B = N
		C = c
		D = g
		goto e
	}
	X = N
	F = c
	goto f
F:
	O = 0
	bZ = m.G1
	if bZ == 2 {
		goto Z
	}
	h = c
	P = t
	au = O
	av = O
aa:
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	v = O
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
	e = P
	j = au
	k = av
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	w = j
ag:
	co = m.G1
	aB = 0
	if base.B2i32(co == aB)|base.B2i32(v == aB) != 0 {
		goto ah
	}
	Q = w
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	aC = Q
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	x = aC
am:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(v == 1) != 0 {
		goto an
	}
	R = x
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	S = R
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
as:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(v == 2) != 0 {
		goto at
	}
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
aw:
	cE = m.G1
	if cE != 0 {
		goto ax
	}
	aE = 8
	cF = *(*int32)(unsafe.Add(a, uint32(e+aE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+aE)))
	m.StepsLeft = b - 1
	cH = Fn3964(m, h, cG)
	a = m.M
	b = m.StepsLeft
	aF = cH
ay:
	l = aF
b:
	cI = m.G1
	if cI == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cV = m.G1
	if cV == 1 {
		aX = d
		aY = c
		aZ = t
		a0 = 0
		goto h
	}
	V = aH
	goto G
Z:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = b4
	P = b7
	au = b5
	av = b6
	goto aa
c:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	aH = 0
	goto i
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	v = ce
	goto ac
ad:
	cg = m.G0
	aw = 16
	ax = cg - aw
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(P+aw)))
	ch = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	e = ay
	j = ch
	k = ax
	goto ae
af:
	switch j {
	case 0:
		goto aw
	case 1:
		goto aA
	case 2:
	case 3:
		aC = j
		goto ak
	default:
		S = j
		goto aq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	w = cn
	goto ag
aA:
	az = 8
	aA = *(*int32)(unsafe.Add(a, uint32(e+az)))
	cj = *(*int32)(unsafe.Add(a, uint32(aA+az)))
	m.StepsLeft = b - 1
	ck = Fn3964(m, h, cj)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	m.StepsLeft = b - 1
	cm = Fn3964(m, ck, cl)
	a = m.M
	b = m.StepsLeft
	l = cm
	goto b
ah:
	m.StepsLeft = b - 1
	cp = Fn1614(m, w)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		T = w
		U = 0
		goto c
	}
	Q = cp
	goto ai
aj:
	m.StepsLeft = b - 1
	cs = Fn3964(m, h, Q)
	a = m.M
	b = m.StepsLeft
	l = cs
	goto b
al:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	x = cu
	goto am
an:
	m.StepsLeft = b - 1
	cw = Fn1614(m, x)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cx = m.G1
	if cx == aD {
		T = x
		U = aD
		goto c
	}
	R = cw
	goto ao
ap:
	m.StepsLeft = b - 1
	cz = Fn3964(m, h, R)
	a = m.M
	b = m.StepsLeft
	l = cz
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	goto as
at:
	m.StepsLeft = b - 1
	Fn1035(m, 16862249, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		T = S
		U = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aF = h
	goto ay
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cJ != 1 {
		goto aB
	}
	aG = l
aC:
	m.G0 = k + 16
	aH = aG
	goto i
aB:
	cK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	cL = Fn3964(m, l, cK)
	a = m.M
	b = m.StepsLeft
	aG = cL
	goto aC
I:
	cY = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aJ = z + cY
	aK = int32(uint32(aJ*-862048943)>>15) | aJ*1520566272 ^ z
	f = int32(uint32(aK*461845907)>>21) | aK*967612416
	goto a
K:
	c0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aM = A + c0
	aN = int32(uint32(aM*-862048943)>>15) | aM*1520566272 ^ A
	aO = int32(uint32(aN*461845907)>>21) | aN*967612416
	c1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aP = aO + c1
	aQ = int32(uint32(aP*-862048943)>>15) | aP*1520566272 ^ aO
	f = int32(uint32(aQ*461845907)>>21) | aQ*967612416
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	goto M
N:
	m.StepsLeft = b - 1
	Fn1035(m, 16905992, i)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c4 = m.G1
	if c4 == aR {
		aX = B
		aY = C
		aZ = D
		a0 = aR
		goto h
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aS = 8
	c7 = *(*int32)(unsafe.Add(a, uint32(W+aS)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+aS)))
	aT = E + c8
	aU = int32(uint32(aT*-862048943)>>15) | aT*1520566272 ^ E
	f = int32(uint32(aU*461845907)>>21) | aU*967612416
	goto a
S:
	aV = X + 8
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		d = aW
		c = F
		al = aV
		goto A
	}
	goto T
U:
	m.G0 = i + 16
	a1 = f
	goto g
t:
	a3 = 16
	a4 = (int32(uint32(Y)>>(uint(a3)%32)) ^ Y) * -2048144789
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477387
	a6 = int32(uint32(a5)>>(uint(a3)%32)) ^ a5
	Z = 1
	m.StepsLeft = b
	return (int32(uint32(a6)>>(uint(Z)%32))&1073741824|a6&1073741823)<<(uint(Z)%32) | Z
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bg, bh, bi, bj, bk, q, bl, bm, bn, bo, bp, d, g, ao, r int32
	var ap, bq, br, bs, bt, bu, bv, bw, f, bx, by, aq, bz, e, y, bA int32
	var ar, z, bB, bC, bD, bE, bF, A, bG, bH, bI, bJ, s, as, at, au int32
	var bK, bL, bM, bN, bO, bP, bQ, av, bR, bS, aw, bT, t, T, bU, bV int32
	var ax, ay, bW, bX, az, aA, aB, aC, U, V, bY, aD, bZ, b0, W, b1 int32
	var b2, aE, aF, X, b3, b4, b5, b6, b7, b8, b9, B, ca, cb, cc, aG int32
	var cd, u, ce, aH, cf, Y, cg, ch, C, ci, cj, D, ck, Z, cl, cm int32
	var cn, co, cp, E, cq, cr, cs, ct, F, G, aI, aJ, cu, cv, cw, cx int32
	var cy, cz, cA, aa, cB, aK, cC, cD, cE, aL, aM, cF, v, ab, cG, aN int32
	var cH, aO, cI, cJ, ac, cK, ad, cL, cM, aP, cN, cO, cP, cQ, aQ, cR int32
	var cS, cT, aR, aS, cU, cV, cW, cX, cY, cZ, H, c0, c1, c2, c3, aT int32
	var c, c4, c5, w, c6, aU, c7, c8, c9, aV, da, db, aW, I, dc, aX int32
	var dd, de, J, df, dg, dh, di, ae, dj, p, dk, dl, aY, aZ, dm, a0 int32
	var dn, do, dp, a1, dq, a2, dr, a3, K, L, ds, dt, du, af, dv, a4 int32
	var N, dw, dx, O, dy, ag, dz, dA, dB, dC, dD, ah, dE, dF, dG, n int32
	var a5, a6, dH, dI, dJ, dK, dL, dM, dN, ai, dO, dP, dQ, a7, dR, aj int32
	var ak, dS, a8, dT, dU, o, dV, dW, dX, dY, a9, dZ, d0, ba, bb, d1 int32
	var d2, d3, d4, d5, d6, al, d7, d8, d9, P, ea, bc, Q, bd, eb, ec int32
	var R, ed, ee, ef, am, eg, an, be, eh, bf, ei, ej, h, i, j, k int32
	var l, ek, el, em, en, eo, ep, x, eq, er, es int32
	_ = cM
	S = 0
	bg = m.G1
	if bg == 2 {
		goto j
	}
	d = l0
	g = l1
	ao = l2
	r = S
	ap = S
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	f = S
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	e = ao
	y = ap
o:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(f == ar) != 0 {
		goto p
	}
	u = y
q:
	ce = m.G1
	if u != 0 {
		goto r
	}
	aH = 1
s:
	if aH != 0 {
		goto t
	}
	aT = r
	c = u
u:
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	w = aT
w:
	c6 = m.G1
	if w != 0 {
		goto x
	}
	aU = 1
y:
	if aU != 0 {
		goto z
	}
	p = w
A:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto B
	}
	aY = base.B2i32(2 <= uint32(d))
C:
	if aY != 0 {
		goto D
	}
	aZ = 1
E:
	if aZ != 0 {
		goto F
	}
	an = d
	be = g
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 10) != 0 {
		goto H
	}
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bl
	g = bp
	ao = bm
	r = bn
	ap = bo
	goto k
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 20
	m.StepsLeft = b
	return 0
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto m
n:
	by = m.G0
	aq = by - 32
	m.G0 = aq
	bz = *(*int32)(unsafe.Add(a, _consts[59]))
	e = aq
	y = bz
	goto o
p:
	z = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	s = y
	as = z
	at = z
	au = z
L:
	bK = m.G1
	if bK == 2 {
		goto M
	}
	av = z
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	t = as
	T = at
P:
	bU = m.G1
	if bU == 0 {
		goto Q
	}
	U = T
	V = au
R:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(av == aD) != 0 {
		goto S
	}
	W = s
T:
	b1 = m.G1
	if b1 != 0 {
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if W != 0 {
		goto V
	}
	aE = 0
W:
	aF = aE
X:
	X = aF
e:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		h = d
		i = g
		j = r
		k = y
		l = 0
		goto a
	}
	u = aG
	goto q
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = bG
	as = bJ
	at = bH
	au = bI
	goto L
Z:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aG = 0
	goto f
M:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	av = bQ
	goto N
O:
	bS = m.G0
	aw = bS - 16
	m.G0 = aw
	bT = *(*int32)(unsafe.Add(a, _consts[60]))
	t = aw
	T = bT
	goto P
Q:
	if T == 0 {
		goto aa
	}
ab:
	az = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if az == 10 {
		goto ac
	}
	aA = az
ad:
	X = aA
	goto e
ae:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	if aC == aB {
		X = aB
		goto e
	}
	U = aC
	V = t + 12
	goto R
aa:
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	bW = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+20)))
	if ay != bX {
		goto ae
	}
	goto ab
ac:
	aA = 0
	goto ad
S:
	m.StepsLeft = b - 1
	bZ = Fn3944(m, U, s, V)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto Z
	}
	W = bZ
	goto T
U:
	aF = W
	goto X
V:
	aE = b2
	goto W
Y:
	m.G0 = t + 16
	aG = X
	goto f
r:
	aH = ce
	goto s
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto af
	}
	C = u
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	D = r
ai:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto aj
	}
ak:
	aT = D
	c = C
	goto u
af:
	Y = 1
	m.StepsLeft = b - 1
	cg = Fn1441(m, Y, 2508)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == Y {
		h = d
		i = g
		j = r
		k = u
		l = Y
		goto a
	}
	C = cg
	goto ag
ah:
	cj = *(*int32)(unsafe.Add(a, _consts[59]))
	D = cj
	goto ai
aj:
	Z = 0
	cl = m.G1
	if cl == 2 {
		goto al
	}
	F = D
	G = C
	aI = Z
	aJ = Z
am:
	cu = m.G1
	if cu == 2 {
		goto an
	}
	aa = Z
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	v = aI
	ab = aJ
aq:
	cG = m.G1
	if v != 0 {
		goto ar
	}
	aN = 1
as:
	if aN != 0 {
		goto at
	}
	ad = v
au:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
g:
	c3 = m.G1
	if c3 == 1 {
		h = d
		i = g
		j = D
		k = C
		l = 2
		goto a
	}
	goto ak
al:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = cq
	G = ct
	aI = cr
	aJ = cs
	goto am
h:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aS
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	goto g
an:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aa = cA
	goto ao
ap:
	aK = *(*int32)(unsafe.Add(a, _consts[60]))
	if aK != 0 {
		goto ay
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	aL = cE
az:
	aM = aL + 172
	cF = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = cF
	ab = aM
	goto aq
ay:
	aL = aK
	goto az
ar:
	aN = cG
	goto as
at:
	cH = m.G1
	aO = 0
	if base.B2i32(cH == aO)|base.B2i32(aa == aO) != 0 {
		goto aA
	}
	ac = v
aB:
	cK = m.G1
	if cK == 0 {
		goto aC
	}
aD:
	ad = ac
	goto au
aA:
	m.StepsLeft = b - 1
	cI = Fn3937(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aR = v
		aS = 0
		goto h
	}
	ac = cI
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto aD
av:
	m.StepsLeft = b - 1
	cM = Fn3947(m, ad, F, G)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cN = m.G1
	if cN == aP {
		aR = ad
		aS = aP
		goto h
	}
	goto aw
ax:
	cP = *(*int32)(unsafe.Add(a, _consts[60]))
	if cP == 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(F+4))) = G
aG:
	goto g
aE:
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+20)))
	if cR != cT {
		goto aG
	}
	goto aF
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	w = c5
	goto w
x:
	aU = c6
	goto y
z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 3) != 0 {
		goto aH
	}
	aV = w
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	I = aV
aK:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	J = I
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
aO:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto aP
	}
	ae = J
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
aS:
	p = ae
	goto A
aH:
	m.StepsLeft = b - 1
	c8 = Fn3221(m, e, 16, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = d
		i = g
		j = w
		k = c
		l = 3
		goto a
	}
	aV = c8
	goto aI
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(db) <= 1 {
		goto aT
	}
	aW = 4
aU:
	I = aW
	goto aK
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	aW = 5
	goto aU
aL:
	aX = 4
	m.StepsLeft = b - 1
	dd = Fn364(m, e, I, aX, 0, 66)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = d
		i = g
		j = I
		k = c
		l = aX
		goto a
	}
	J = dd
	goto aM
aN:
	base.MemoryFill(m, e, int32(0), int32(16))
	goto aO
aP:
	m.StepsLeft = b - 1
	dh = Fn3222(m, 17121368, c, J)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = d
		i = g
		j = J
		k = c
		l = 5
		goto a
	}
	ae = dh
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	goto aS
B:
	aY = p
	goto C
D:
	aZ = dk
	goto E
F:
	dm = m.G1
	if d != 0 {
		goto aV
	}
	a0 = 1
aW:
	if a0 != 0 {
		goto aX
	}
	a4 = d
	N = g
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	O = a4
a0:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 8) != 0 {
		goto a1
	}
	bc = O
a2:
	Q = bc
	bd = N
a3:
	eb = m.G1
	if eb == 0 {
		goto a4
	}
	R = bd
a5:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 9) != 0 {
		goto a6
	}
	am = Q
a7:
	eg = m.G1
	if eg == 0 {
		goto a8
	}
	an = am
	be = R
	goto G
aV:
	a0 = dm
	goto aW
aX:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
	a1 = d
ba:
	dq = m.G1
	if dq == 0 {
		goto bb
	}
	K = a1
	L = g
bc:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 7) != 0 {
		goto bd
	}
	af = K
be:
	dv = m.G1
	if dv == 0 {
		goto bf
	}
	a4 = af
	N = L
	goto aY
a9:
	m.StepsLeft = b - 1
	do = Fn3221(m, e, 16, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = d
		i = g
		j = p
		k = c
		l = 6
		goto a
	}
	a1 = do
	goto ba
bb:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = base.B2i32(1 < uint32(a2))
	if 1 < uint32(a2) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	a3 = 5
bh:
	K = a3
	L = dr
	goto bc
bg:
	a3 = 4
	goto bh
bd:
	m.StepsLeft = b - 1
	dt = Fn364(m, e, K, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = K
		i = L
		j = p
		k = c
		l = 7
		goto a
	}
	af = dt
	goto be
bf:
	base.MemoryFill(m, e, int32(0), int32(16))
	Q = af
	bd = L
	goto a3
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	O = dx
	goto a0
a1:
	ag = 0
	dz = m.G1
	if dz == 2 {
		goto bi
	}
	n = O
	a5 = ag
	a6 = ag
bj:
	dH = m.G1
	if dH == 2 {
		goto bk
	}
	ai = ag
bl:
	dO = m.G1
	if dO == 0 {
		goto bm
	}
	aj = a5
	ak = a6
bn:
	dS = m.G1
	a8 = 0
	if base.B2i32(dS == a8)|base.B2i32(ai == a8) != 0 {
		goto bo
	}
	o = aj
bp:
	dV = m.G1
	if dV == 0 {
		goto bq
	}
br:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ai == 1) != 0 {
		goto bs
	}
bt:
	d0 = m.G1
	if d0 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ea = m.G1
	if ea == 1 {
		h = O
		i = N
		j = p
		k = c
		l = 8
		goto a
	}
	bc = P
	goto a2
bi:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n = dE
	a5 = dG
	a6 = dF
	goto bj
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bb
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = n
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	P = 0
	goto b
bk:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ai = dN
	goto bl
bm:
	if n&1 != 0 {
		goto bv
	}
	if n == 0 {
		goto c
	}
	if n&2 != 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if dP&31 != 10 {
		goto c
	}
	P = n
	goto b
bv:
	P = n
	goto b
c:
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = dQ + 8
	dR = *(*int32)(unsafe.Add(a, uint32(a7)))
	aj = a7
	ak = dR
	goto bn
bo:
	m.StepsLeft = b - 1
	dT = Fn2843(m, n, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = aj
		bb = 0
		goto i
	}
	o = dT
	goto bp
bq:
	if o&1 == 0 {
		goto bw
	}
bx:
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dX+8))) = ak
	P = o
	goto b
d:
	goto br
bw:
	if o == 0 {
		goto d
	}
	if o&2 != 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)))
	if dW&31 != 10 {
		goto d
	}
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn2844(m, n, 16811085, 16784433, o)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dZ = m.G1
	if dZ == a9 {
		ba = o
		bb = a9
		goto i
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ec
	goto a5
a6:
	m.StepsLeft = b - 1
	ee = Fn3222(m, 17121368, c, Q)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = Q
		i = R
		j = p
		k = c
		l = 9
		goto a
	}
	am = ee
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	m.G0 = e + 32
	m.StepsLeft = b
	return R
H:
	bf = 1
	m.StepsLeft = b - 1
	Fn4903(m, an, 0, bf)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bf {
		h = an
		i = be
		j = p
		k = c
		l = 10
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, bW, bX, bY, bZ, b0, r, b1, b2, b3, b4, b5, p, w, x, y int32
	var aR, b6, b7, b8, b9, ca, cb, cc, d, cd, ce, z, aS, cf, aT, cg int32
	var aU, aV, ch, ci, Z, cj, ck, cl, cm, cn, aa, co, cp, aW, aX, cq int32
	var cr, cs, ct, cu, cv, cw, ab, cx, cy, cz, J, ac, cA, aY, cB, cC int32
	var A, cD, cE, aZ, cF, cG, a0, a1, cH, cI, cJ, cK, cL, cM, ad, cN int32
	var cO, cP, a2, a3, cQ, ae, cR, a4, cS, a5, a6, e, K, B, cT, L int32
	var cU, a7, a8, a9, af, ag, cV, ba, cW, cX, cY, cZ, c0, bb, c1, c2 int32
	var f, bc, c3, c4, c5, c6, c7, c8, c9, bd, da, db, ah, dc, be, ai int32
	var dd, de, q, df, bf, dg, bg, N, dh, di, dj, dk, dl, dm, bh, dn int32
	var do, dp, C, dq, s, dr, bi, aj, ds, bj, dt, du, ak, dv, t, O int32
	var P, dw, bk, dx, dy, dz, dA, dB, bl, dC, dD, n, bm, dE, dF, dG int32
	var dH, dI, dJ, dK, al, dL, am, dM, dN, dO, Q, dP, bn, dQ, dR, an int32
	var dS, dT, dU, bo, dV, bp, bq, dW, br, bs, dX, dY, dZ, d0, d1, d2 int32
	var bt, d3, d4, d5, ao, d6, o, d7, D, d8, bu, ap, aq, R, d9, bv int32
	var ea, eb, bw, ar, ec, as, ed, ee, ef, eg, eh, at, ei, ej, bx, by int32
	var ek, el, em, en, eo, ep, eq, au, er, es, et, S, av, eu, bz, ev int32
	var ew, E, ex, ey, bA, ez, eA, bB, bC, eB, eC, eD, eE, eF, eG, aw int32
	var eH, eI, eJ, bD, eK, ax, eL, T, ay, eM, eN, eO, bE, az, aA, U int32
	var eP, V, aB, aC, eQ, bF, eR, eS, bG, bH, bI, eT, aD, eU, eV, eW int32
	var eX, eY, bJ, eZ, e0, bK, bL, e1, e2, e3, e4, e5, e6, e7, aE, e8 int32
	var e9, aF, fa, W, aG, fb, bM, bN, fc, fd, aH, fe, bO, ff, fg, bP int32
	var bQ, fh, fi, fj, fk, fl, fm, bR, fn, fo, fp, fq, fr, g, h, i int32
	var j, fs, ft, fu, fv, fw, fx, u, fy, fz, fA int32
	var bS, fB, fC, F, c, fD, X, fE, aI, v, G, H, fF, I, bT, Y float64
	var fG, aJ, aK, aL, aM, aN, aO, aP, bU, bV, k, l float64
	aQ = 0
	bS = float64(0)
	bW = m.G1
	if bW == 2 {
		goto p
	}
	p = l0
	w = l1
	x = l2
	y = l3
	aR = aQ
	F = bS
	c = bS
q:
	b6 = m.G1
	if b6 == 2 {
		goto r
	}
	d = aQ
s:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto t
	}
	z = base.B2i32(2 <= uint32(p))
u:
	if z != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	V = p
	aB = w
	aC = z
	aO = F
	aP = c
y:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 8) != 0 {
		goto z
	}
A:
	eS = m.G1
	if eS == 0 {
		goto B
	}
	bG = V
	bH = aB
	bI = aC
	bU = aO
	bV = aP
C:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 9) != 0 {
		goto D
	}
E:
	fr = m.G1
	if fr == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fB = *(*float64)(unsafe.Add(a, uint32(r)+20))
	fC = *(*float64)(unsafe.Add(a, uint32(r)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = b1
	w = b5
	x = b2
	y = b3
	aR = b4
	F = fB
	c = fC
	goto q
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = j
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = k
	*(*float64)(unsafe.Add(a, uint32(u)+28)) = l
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 36
	m.StepsLeft = b
	return 0
r:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	d = cc
	goto s
t:
	z = aR
	goto u
v:
	aS = cd
	goto w
x:
	cf = m.G1
	if p != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	a4 = p
	v = F
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	e = a4
	K = w
	B = z
L:
	cT = m.G1
	if cT == 0 {
		goto M
	}
	L = K
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
	ag = L
P:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
	s = ag
R:
	dr = m.G1
	if dr == 0 {
		goto S
	}
	aj = B
T:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
	ak = e
V:
	dv = m.G1
	if dv == 0 {
		goto W
	}
	t = ak
	O = s
	P = aj
f:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	o = O
Y:
	d7 = m.G1
	if d7 != 0 {
		goto Z
	}
	D = base.B2i32(o == 2)
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	aq = t
	R = D
	H = v
ac:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	I = c
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
	ar = aq
	Y = H
ag:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	ax = ar
ai:
	eL = m.G1
	if eL == 0 {
		goto aj
	}
	T = ax
	ay = R
	aK = Y
	aL = I
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
	bE = ay
am:
	az = T
	aA = o
	U = bE
	aM = aK
	aN = aL
g:
	eP = m.G1
	if eP == 0 {
		goto an
	}
	V = az
	aB = aA
	aC = U
	aO = aM
	aP = aN
	goto y
G:
	aT = cf
	goto H
I:
	cg = m.G1
	aU = 0
	if base.B2i32(cg == aU)|base.B2i32(d == aU) != 0 {
		goto ao
	}
	X = F
ap:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 1) != 0 {
		goto aq
	}
	ae = p
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	a4 = ae
	v = X
	goto J
ao:
	aV = 1
	m.StepsLeft = b - 1
	fD = Fn3225(m, x, y, aV)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aV {
		g = p
		h = w
		i = z
		k = F
		l = c
		j = 0
		goto a
	}
	X = fD
	goto ap
aq:
	Z = 0
	cj = m.G1
	if cj == 2 {
		goto at
	}
	aI = X
	aW = Z
	aX = Z
au:
	cq = m.G1
	if cq == 2 {
		goto av
	}
	ab = Z
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	J = aW
	ac = aX
ay:
	cA = m.G1
	aY = 0
	if base.B2i32(cA == aY)|base.B2i32(ab == aY) != 0 {
		goto az
	}
	A = J
aA:
	cD = m.G1
	if cD == 0 {
		goto aB
	}
aC:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ab == 1) != 0 {
		goto aD
	}
aE:
	cG = m.G1
	if cG == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = 1
	cQ = m.G1
	if cQ == a3 {
		g = p
		h = w
		i = z
		k = X
		l = c
		j = a3
		goto a
	}
	ae = a2
	goto ar
at:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cn)))
	fE = *(*float64)(unsafe.Add(a, uint32(aa)))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aI = fE
	aW = cp
	aX = co
	goto au
i:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a1
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*float64)(unsafe.Add(a, uint32(ad))) = aI
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	a2 = 0
	goto h
av:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ab = cw
	goto aw
ax:
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	J = cz
	ac = cy
	goto ay
az:
	m.StepsLeft = b - 1
	cB = Fn1440(m, J, ac, 4, 16)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		a0 = J
		a1 = 0
		goto i
	}
	A = cB
	goto aA
aB:
	*(*float64)(unsafe.Add(a, uint32(A+8))) = aI
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4765(m, A)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cF = m.G1
	if cF == aZ {
		a0 = A
		a1 = aZ
		goto i
	}
	goto aE
aF:
	a2 = A
	goto h
as:
	m.StepsLeft = b
	return ae
K:
	a5 = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	e = a6
	K = base.B2i32(a6 == a5)
	B = a5
	goto L
M:
	if K != 0 {
		az = e
		aA = K
		U = B
		aM = v
		aN = c
		goto g
	}
	L = base.B2i32(e == 0)
	goto N
O:
	if L != 0 {
		af = L
		goto j
	}
	a7 = e & 3
	if a7 != 0 {
		af = a7
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = base.B2i32(a8&31 == 4)
	if a8&31 == 4 {
		t = e
		O = a9
		P = B
		goto f
	}
	af = a9
j:
	ag = af
	goto P
Q:
	ba = 0
	cW = m.G1
	if cW == 2 {
		goto aG
	}
	f = e
	bc = ba
aH:
	c3 = m.G1
	if c3 == 2 {
		goto aI
	}
	bd = ba
aJ:
	da = m.G1
	if da == 0 {
		goto aK
	}
	ah = bc
aL:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(bd == be) != 0 {
		goto aM
	}
	q = f
aN:
	df = m.G1
	if df == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dq = m.G1
	if dq == 1 {
		g = e
		h = ag
		i = B
		k = v
		l = c
		j = 2
		goto a
	}
	s = C
	goto R
aG:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	f = c1
	bc = c2
	goto aH
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = ai
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = f
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ah
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	C = 0
	goto b
aI:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bd = c9
	goto aJ
aK:
	if f&1 != 0 {
		goto aQ
	}
	if f == 0 {
		goto c
	}
	if f&2 != 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if db&31 != 10 {
		goto c
	}
	C = f
	goto b
aQ:
	C = f
	goto b
c:
	ah = 2
	goto aL
aM:
	ai = 0
	m.StepsLeft = b - 1
	dd = Fn5042(m, f, 3233, ai, ai)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aP
	}
	q = dd
	goto aN
aO:
	if q == 10 {
		N = ah
		goto d
	}
	if q&1 != 0 {
		goto aR
	}
	bf = 2
	if q == 0 {
		N = bf
		goto d
	}
	if q&2 != 0 {
		N = bf
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if dg&31 != 10 {
		goto aS
	}
	bg = q
aT:
	N = bg
d:
	C = N
	goto b
aR:
	C = q
	goto b
aS:
	bg = 2
	goto aT
S:
	bi = base.B2i32(s == 2)
	if s == 2 {
		t = e
		O = s
		P = bi
		goto f
	}
	aj = bi
	goto T
U:
	bj = 1
	m.StepsLeft = b - 1
	dt = Fn3252(m, x, y, s, bj)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == bj {
		g = e
		h = s
		i = aj
		k = v
		l = c
		j = 3
		goto a
	}
	ak = dt
	goto V
W:
	m.StepsLeft = b
	return ak
X:
	bk = 0
	dx = m.G1
	if dx == 2 {
		goto aU
	}
	n = t
	bm = bk
aV:
	dE = m.G1
	if dE == 2 {
		goto aW
	}
	al = bk
aX:
	dL = m.G1
	if dL != 0 {
		goto aY
	}
	am = base.B2i32(n == 0)
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	Q = am
a1:
	dP = m.G1
	bn = 0
	if base.B2i32(dP == bn)|base.B2i32(al == bn) != 0 {
		goto a2
	}
	an = Q
a3:
	dS = m.G1
	if dS|an == 0 {
		goto a4
	}
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(al == 1) != 0 {
		goto a5
	}
	bp = n
a6:
	bq = bp
a7:
	dW = m.G1
	if dW == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = t
		h = O
		i = P
		k = v
		l = c
		j = 4
		goto a
	}
	o = ao
	goto Y
aU:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bl)))
	dD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	n = dC
	bm = dD
	goto aV
k:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bs
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = n
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	ao = 0
	goto e
aW:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	al = dK
	goto aX
aY:
	am = bm
	goto aZ
a0:
	if am != 0 {
		goto l
	}
	if n&3 != 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if dN&31 == 4 {
		bq = n
		goto a7
	}
l:
	dO = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = dO
	goto a1
a2:
	m.StepsLeft = b - 1
	dQ = Fn2825(m, n, Q)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		br = Q
		bs = 0
		goto k
	}
	an = dQ
	goto a3
a4:
	ao = 2
	goto e
a5:
	m.StepsLeft = b - 1
	dU = Fn2847(m, n, 4, 16791325, 3393)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dV = m.G1
	if dV == bo {
		br = an
		bs = bo
		goto k
	}
	bp = dU
	goto a6
a8:
	ao = bq
	goto e
Z:
	D = P
	goto aa
ab:
	if D != 0 {
		T = t
		ay = D
		aK = v
		aL = c
		goto ak
	}
	G = *(*float64)(unsafe.Add(a, uint32(o+8)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(G)&9223372036854775807) {
		bG = t
		bH = o
		bI = D
		bU = G
		bV = c
		goto C
	}
	bu = 2
	ap = base.F64_lt(G, float64(0))
	if ap != 0 {
		az = ap
		aA = o
		U = bu
		aM = G
		aN = c
		goto g
	}
	aq = ap
	R = bu
	H = G
	goto ac
ad:
	bv = 1
	m.StepsLeft = b - 1
	fF = Fn3225(m, x, y, bv)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == bv {
		g = aq
		h = o
		i = R
		k = H
		l = c
		j = 5
		goto a
	}
	I = fF
	goto ae
af:
	bw = base.F64_gt(H, float64(0))
	if bw != 0 {
		goto a9
	}
	bT = I
ba:
	ar = bw
	Y = bT
	goto ag
a9:
	bT = base.F64_mul(H, I)
	goto ba
ah:
	as = 0
	ed = m.G1
	if ed == 2 {
		goto bb
	}
	aJ = Y
	bx = as
	by = as
bc:
	ek = m.G1
	if ek == 2 {
		goto bd
	}
	au = as
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	S = bx
	av = by
bg:
	eu = m.G1
	bz = 0
	if base.B2i32(eu == bz)|base.B2i32(au == bz) != 0 {
		goto bh
	}
	E = S
bi:
	ex = m.G1
	if ex == 0 {
		goto bj
	}
bk:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(au == 1) != 0 {
		goto bl
	}
bm:
	eA = m.G1
	if eA == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eK = m.G1
	if eK == 1 {
		g = ar
		h = o
		i = R
		k = Y
		l = I
		j = 6
		goto a
	}
	ax = bD
	goto ai
bb:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eh)))
	fG = *(*float64)(unsafe.Add(a, uint32(at)))
	ei = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(at)+8))
	aJ = fG
	bx = ej
	by = ei
	goto bc
n:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bC
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bD = 0
	goto m
bd:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	au = eq
	goto be
bf:
	es = *(*int32)(unsafe.Add(a, _consts[3]))
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	S = et
	av = es
	goto bg
bh:
	m.StepsLeft = b - 1
	ev = Fn1440(m, S, av, 4, 16)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bB = S
		bC = 0
		goto n
	}
	E = ev
	goto bi
bj:
	*(*float64)(unsafe.Add(a, uint32(E+8))) = aJ
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4765(m, E)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ez = m.G1
	if ez == bA {
		bB = E
		bC = bA
		goto n
	}
	goto bm
bn:
	bD = E
	goto m
aj:
	m.StepsLeft = b
	return ax
al:
	m.StepsLeft = b - 1
	eN = Fn3251(m, x, y, T)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = T
		h = o
		i = ay
		k = aK
		l = aL
		j = 7
		goto a
	}
	bE = eN
	goto am
an:
	m.StepsLeft = b
	return U
z:
	bF = 1
	m.StepsLeft = b - 1
	Fn4903(m, V, 0, bF)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bF {
		g = V
		h = aB
		i = aC
		k = aO
		l = aP
		j = 8
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aD = 0
	eU = m.G1
	if eU == 2 {
		goto bo
	}
	bK = aD
	bL = aD
bp:
	e1 = m.G1
	if e1 == 2 {
		goto bq
	}
	aE = aD
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
	W = bK
	aG = bL
bt:
	fb = m.G1
	bM = 0
	if base.B2i32(fb == bM)|base.B2i32(aE == bM) != 0 {
		goto bu
	}
	aH = W
bv:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(aE == 1) != 0 {
		goto bw
	}
bx:
	fg = m.G1
	if fg == 0 {
		goto by
	}
bz:
	fq = m.G1
	if fq == 1 {
		g = bG
		h = bH
		i = bI
		k = bU
		l = bV
		j = 9
		goto a
	}
	goto E
bo:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 8
	eY = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = eZ
	bL = e0
	goto bp
o:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bQ
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aG
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 8
	goto bz
bq:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aE = e7
	goto br
bs:
	e9 = m.G0
	aF = e9 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 37
	fa = *(*int32)(unsafe.Add(a, _consts[62]))
	W = aF + 12
	aG = fa
	goto bt
bu:
	bN = 1
	m.StepsLeft = b - 1
	fc = Fn2836(m, bN, W, aG)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == bN {
		bP = W
		bQ = 0
		goto o
	}
	aH = fc
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1138(m, aH)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ff = m.G1
	if ff == bO {
		bP = aH
		bQ = bO
		goto o
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, br, j, c, aI, C int32
	var f, bs, bt, bu, bv, bw, bx, by, k, bz, D, bA, aJ, bB, bC, bD int32
	var N, O, bE, aK, bF, bG, al, bH, g, aL, P, bI, bJ, E, bK, aM int32
	var d, am, bL, bM, aN, aO, bN, h, aP, bO, aQ, aR, aS, x, y, F int32
	var G, bP, aT, bQ, bR, bS, H, bT, bU, bV, Q, I, R, bW, bX, aU int32
	var an, ao, bY, aV, ap, bZ, aq, b0, b1, b2, b3, b4, ar, b5, b6, aW int32
	var aX, b7, b8, b9, ca, cb, cc, cd, as, ce, cf, cg, S, at, ch, aY int32
	var ci, cj, J, ck, cl, aZ, cm, cn, a0, a1, co, cp, cq, cr, cs, ct int32
	var au, cu, cv, cw, a2, cx, av, cy, z, a3, a4, a5, cz, a6, cA, a7 int32
	var cB, cC, cD, T, U, V, W, cE, cF, cG, aw, cH, A, K, X, Y int32
	var Z, cI, a8, cJ, cK, cL, cM, cN, aa, cO, cP, cQ, cR, ax, ay, az int32
	var a9, cS, cT, cU, cV, cW, cX, cY, aA, cZ, c0, B, ab, ac, n, c1 int32
	var ba, c2, c3, c4, c5, aB, c6, aC, c7, c8, bb, c9, bc, bd, da, db int32
	var dc, dd, de, df, ad, dg, dh, di, be, dj, bf, dk, o, p, q, r int32
	var s, t, dl, dm, dn, do, dp, dq, u, dr, ds, dt int32
	var bg, du, dv, i, e, dw, ae, dx, af, ag, ah, dy, bh, aD, aE, dz float64
	var ai, dA, aF, aG, aH, aj, ak, v, w float64
	L = 0
	bg = float64(0)
	bi = m.G1
	if bi == 2 {
		goto i
	}
	j = l0
	c = l1
	aI = L
	C = L
	f = L
	i = bg
	e = bg
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	k = L
l:
	bz = m.G1
	if bz != 0 {
		goto m
	}
	D = c & 1
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	N = D
	O = C
p:
	bE = m.G1
	aK = 0
	if base.B2i32(bE == aK)|base.B2i32(k == aK) != 0 {
		goto q
	}
	al = j
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	g = al
	aL = N
	P = O
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	E = aL
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	d = E
	am = P
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	F = am
	G = f
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	ae = i
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	H = g
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	af = e
F:
	bV = m.G1
	if bV == 0 {
		aU = H
		an = F
		ao = G
		aD = af
		aE = base.F64_div(ae, af)
		goto G
	}
	Q = H
	I = F
	R = G
	ag = ae
	ah = af
d:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	bh = ag
I:
	aU = Q
	an = I
	ao = R
	aD = ah
	aE = bh
G:
	bY = m.G1
	if bY == 0 {
		goto J
	}
	ap = aU
	ai = aE
K:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
	av = ap
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	z = av
	a3 = d
	a4 = an
	a5 = ao
	aG = ai
	aH = aD
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	T = c
	U = a3
	V = a4
	W = a5
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	aw = z
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	A = aw
	K = T
	X = U
	Y = V
	Z = W
	aj = aG
	ak = aH
c:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 6) != 0 {
		goto U
	}
	bf = A
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 36
	bm = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = *(*float64)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dv = *(*float64)(unsafe.Add(a, uint32(l)+28))
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = bn
	c = br
	aI = bo
	C = bp
	f = bq
	i = du
	e = dv
	goto j
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = t
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(u)+28)) = w
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 36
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
	k = by
	goto l
m:
	D = aI
	goto n
o:
	if D == 0 {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(j+8)))
	N = bD
	O = bC
	goto p
X:
	if c == 0 {
		A = j
		K = c
		X = D
		Y = C
		Z = f
		aj = i
		ak = e
		goto c
	}
	if c&2 != 0 {
		A = j
		K = c
		X = D
		Y = C
		Z = f
		aj = i
		ak = e
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = base.B2i32(aJ&31 != 10)
	if aJ&31 != 10 {
		g = j
		aL = bB
		P = C
		goto t
	}
	goto Y
q:
	m.StepsLeft = b - 1
	bF = Fn3321(m, j, N, O, c, 3, 42)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = j
		p = c
		q = N
		r = O
		s = f
		v = i
		w = e
		t = 0
		goto a
	}
	al = bF
	goto r
s:
	m.StepsLeft = b
	return al
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	E = bJ&31 - 4
	goto v
w:
	switch E {
	case 0:
	default:
		A = g
		K = c
		X = E
		Y = P
		Z = f
		aj = i
		ak = e
		goto c
	case 11:
		z = g
		a3 = E
		a4 = P
		a5 = f
		aG = i
		aH = e
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d = aM
	am = aM & 1
	goto x
y:
	if am == 0 {
		goto Z
	}
aa:
	h = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aP = h & 1
	if aP != 0 {
		Q = g
		I = h
		R = aP
		ag = i
		ah = e
		goto d
	}
	bO = base.B2i32(h == 0)
	if h == 0 {
		x = h
		y = bO
		goto b
	}
	aQ = h & 2
	if aQ != 0 {
		x = h
		y = aQ
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = base.B2i32(aR&31 == 10)
	if aR&31 == 10 {
		Q = g
		I = h
		R = aS
		ag = i
		ah = e
		goto d
	}
	x = h
	y = aS
b:
	F = x
	G = y
	goto z
Z:
	bM = base.B2i32(d == 0)
	if d == 0 {
		x = bM
		y = f
		goto b
	}
	aN = d & 2
	if aN != 0 {
		x = aN
		y = f
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = base.B2i32(aO&31 != 10)
	if aO&31 != 10 {
		x = bN
		y = f
		goto b
	}
	goto aa
A:
	m.StepsLeft = b - 1
	dw = Fn2869(m, d)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bQ = m.G1
	if bQ == aT {
		o = g
		p = c
		q = d
		r = F
		s = G
		v = i
		w = e
		t = aT
		goto a
	}
	ae = dw
	goto B
C:
	bS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	H = bS
	goto D
E:
	m.StepsLeft = b - 1
	dx = Fn2869(m, H)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = H
		p = c
		q = d
		r = F
		s = G
		v = ae
		w = e
		t = 2
		goto a
	}
	af = dx
	goto F
H:
	m.StepsLeft = b - 1
	dy = Fn2690(m, d, I)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = Q
		p = c
		q = d
		r = I
		s = R
		v = ag
		w = ah
		t = 3
		goto a
	}
	bh = dy
	goto I
J:
	aV = c + 8
	dz = *(*float64)(unsafe.Add(a, uint32(aV)))
	ap = aV
	ai = base.F64_mul(aE, dz)
	goto K
L:
	aq = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aF = ai
	aW = aq
	aX = aq
ac:
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	as = aq
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	S = aW
	at = aX
ag:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(as == aY) != 0 {
		goto ah
	}
	J = S
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
ak:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(as == 1) != 0 {
		goto al
	}
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		o = ap
		p = c
		q = d
		r = an
		s = ao
		v = ai
		w = aD
		t = 4
		goto a
	}
	av = a2
	goto M
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b4)))
	dA = *(*float64)(unsafe.Add(a, uint32(ar)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aF = dA
	aW = b6
	aX = b5
	goto ac
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = a1
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*float64)(unsafe.Add(a, uint32(au))) = aF
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	a2 = 0
	goto e
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	as = cd
	goto ae
af:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	S = cg
	at = cf
	goto ag
ah:
	m.StepsLeft = b - 1
	ci = Fn1440(m, S, at, 4, 16)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		a0 = S
		a1 = 0
		goto f
	}
	J = ci
	goto ai
aj:
	*(*float64)(unsafe.Add(a, uint32(J+8))) = aF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4765(m, J)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cm = m.G1
	if cm == aZ {
		a0 = J
		a1 = aZ
		goto f
	}
	goto am
an:
	a2 = J
	goto e
N:
	m.StepsLeft = b
	return av
P:
	a6 = 8
	cA = *(*int32)(unsafe.Add(a, uint32(z+a6)))
	a7 = 12
	cB = *(*int32)(unsafe.Add(a, uint32(z+a7)))
	cC = *(*int32)(unsafe.Add(a, uint32(c+a6)))
	cD = *(*int32)(unsafe.Add(a, uint32(c+a7)))
	T = cD
	U = cA
	V = cB
	W = cC
	goto Q
R:
	m.StepsLeft = b - 1
	cF = Fn3321(m, z, U, V, W, T, 42)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		o = z
		p = T
		q = U
		r = V
		s = W
		v = aG
		w = aH
		t = 5
		goto a
	}
	aw = cF
	goto S
T:
	m.StepsLeft = b
	return aw
U:
	a8 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ao
	}
	ax = A
	ay = K
	az = 42
	a9 = a8
ap:
	cS = m.G1
	if cS == 2 {
		goto aq
	}
	aA = a8
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
	ab = ax
	ac = ay
	n = a9
at:
	c1 = m.G1
	ba = 0
	if base.B2i32(c1 == ba)|base.B2i32(aA == ba) != 0 {
		goto au
	}
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aB = ab
ax:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aA == 1) != 0 {
		goto ay
	}
	bb = ac
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		o = A
		p = K
		q = X
		r = Y
		s = Z
		v = aj
		w = ak
		t = 6
		goto a
	}
	bf = be
	goto V
ao:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ax = cO
	ay = cP
	az = cQ
	a9 = cR
	goto ap
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bd
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bc
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	be = 0
	goto g
aq:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aA = cY
	goto ar
as:
	c0 = m.G0
	B = c0 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ax
	ab = B + 12
	ac = B + 8
	n = B
	goto at
au:
	m.StepsLeft = b - 1
	Fn2639(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		bc = ab
		bd = 0
		goto h
	}
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = c5
	goto ax
ay:
	aC = 1
	m.StepsLeft = b - 1
	c7 = Fn5050(m, aB, az, aC, n)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aC {
		bc = aB
		bd = aC
		goto h
	}
	bb = c7
	goto az
aA:
	m.G0 = n + 16
	be = bb
	goto g
W:
	m.StepsLeft = b
	return bf
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bH, bI, bJ, bK, bL, h, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var r, d, s, E, F, G, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1 int32
	var i, b2, b3, aN, e, Z, b4, H, aO, aa, ab, b5, aP, aQ, ac, b6 int32
	var b7, b8, b9, ca, ad, cb, cc, cd, ae, aR, aS, ce, cf, cg, ch, ci int32
	var cj, ck, aT, cl, I, cm, t, cn, co, cp, cq, cr, cs, aU, ct, cu int32
	var af, cv, aV, cw, ag, cx, J, ah, ai, cy, aW, aX, cz, cA, cB, cC int32
	var cD, cE, cF, aj, cG, cH, cI, cJ, cK, y, z, cL, aY, K, L, cM int32
	var cN, aZ, cO, f, cP, cQ, N, a0, cR, a1, ak, cS, cT, cU, cV, cW int32
	var al, cX, cY, cZ, am, a2, a3, c0, c1, c2, c3, c4, c5, c6, a4, c7 int32
	var O, c8, u, c9, da, db, dc, dd, de, a5, df, dg, an, dh, a6, di int32
	var ao, dj, P, ap, aq, dk, a7, a8, dl, dm, dn, do, dp, dq, dr, ar int32
	var ds, dt, du, dv, dw, dx, dy, dz, Q, R, dA, a9, dB, dC, dD, dE int32
	var dF, A, dG, dH, dI, dJ, dK, as, at, au, av, ba, dL, dM, dN, dO int32
	var dP, dQ, dR, bb, dS, aw, bc, dT, bd, be, ax, ay, dU, bf, S, bg int32
	var dV, dW, bh, dX, dY, dZ, d0, d1, d2, d3, B, d4, d5, d6, bi, d7 int32
	var c, d8, d9, az, bj, bk, C, x, bl, bm, ea, bn, eb, ec, ed, ee int32
	var ef, bo, eg, eh, v, bp, ei, ej, ek, el, em, en, eo, bq, ep, eq int32
	var aA, er, es, aB, et, br, bs, eu, ev, bt, bu, ew, ex, ey, ez, eA int32
	var eB, eC, bv, eD, eE, eF, bw, eG, g, eH, eI, eJ, eK, bx, eL, by int32
	var T, eM, U, eN, eO, eP, eQ, aC, eR, eS, eT, eU, eV, aD, eW, eX int32
	var eY, aE, bz, bA, eZ, e0, e1, e2, e3, e4, e5, bB, e6, V, e7, w int32
	var e8, e9, fa, fb, fc, fd, bC, fe, ff, aF, fg, bD, fh, aG, fi, W int32
	var aH, aI, fj, bE, bF, fk, fl, fm, fn, fo, fp, fq, aJ, fr, fs, ft int32
	var fu, fv, X, fw, k, l, n, o, p, q, fx, fy, fz, fA, fB, fC int32
	var j, fD, fE, fF int32
	var bG, Y, fG, fH int64
	D = 0
	bH = m.G1
	if bH == 2 {
		goto n
	}
	r = l0
	d = l1
	s = l2
	E = l3
	F = l4
	G = l5
	aK = D
	aL = D
	aM = D
o:
	bV = m.G1
	if bV == 2 {
		goto p
	}
	i = D
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	e = aK
	Z = aL
s:
	b4 = m.G1
	if b4|Z == 0 {
		goto t
	}
	aa = Z
	ab = aM
u:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(i == aP) != 0 {
		goto v
	}
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	y = aa
	z = ab
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	K = s
	L = E
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	f = L
C:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto D
	}
	N = base.B2i32(f != -1)
E:
	if N != 0 {
		goto F
	}
	a0 = 1
G:
	if a0 != 0 {
		goto H
	}
I:
	dx = m.G1
	if dx == 0 {
		goto J
	}
	Q = N
	R = y
K:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	c = Q
M:
	d8 = m.G1
	d9 = m.G1
	if d9 != 0 {
		goto N
	}
	az = c + 16
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(az))) = Y
	bj = c + 8
	*(*int64)(unsafe.Add(a, uint32(bj))) = Y
	bk = c + 24
	*(*int64)(unsafe.Add(a, uint32(bk))) = Y
	*(*int64)(unsafe.Add(a, uint32(c+32))) = Y
	fG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(az))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(bk))) = fH
	C = az
	x = bj
	bl = base.B2i32(F == 0)
O:
	if bl != 0 {
		goto P
	}
	bm = 1
Q:
	if bm != 0 {
		goto R
	}
	bx = d
S:
	eL = m.G1
	if eL == 0 {
		goto T
	}
	by = bx
U:
	T = by
b:
	eM = m.G1
	if eM == 0 {
		goto V
	}
	U = T
W:
	eN = m.G1
	if eN == 0 {
		goto X
	}
Y:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
c:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(i == 7) != 0 {
		goto aa
	}
ab:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
ad:
	X = f
d:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 36
	bL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = bM
	d = bU
	s = bN
	E = bO
	F = bP
	G = bQ
	aK = bR
	aL = bS
	aM = bT
	goto o
a:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = q
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = p
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 36
	m.StepsLeft = b
	return 0
p:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	i = b1
	goto q
r:
	b3 = m.G0
	aN = b3 - 32
	m.G0 = aN
	e = aN
	Z = base.B2i32(s < 0)
	goto s
t:
	H = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aO = base.B2i32(s <= H)
	if s <= H {
		y = H
		z = aO
		goto y
	}
	aa = H
	ab = aO
	goto u
v:
	aQ = 2
	ac = 0
	b6 = m.G1
	if b6 == aQ {
		goto af
	}
	ae = aQ
	aR = ac
	aS = ac
ag:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	aT = ac
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	ah = aR
	ai = aS
ak:
	cy = m.G1
	aW = 0
	if base.B2i32(cy == aW)|base.B2i32(aT == aW) != 0 {
		goto al
	}
h:
	cJ = m.G1
	if cJ == 1 {
		k = d
		l = s
		n = E
		o = aa
		p = ab
		q = 0
		goto a
	}
	goto w
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = cb
	aR = cc
	aS = cd
	goto ag
am:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ae
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto h
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aT = ck
	goto ai
aj:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*int32)(unsafe.Add(a, uint32(I+8)))
	t = cm
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if cn != 0 {
		goto ao
	}
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(t+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq&2147418113 == 1717960705 {
		goto aq
	}
	aU = t + 28
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	cu = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(aU) < uint32(ct+cu<<2) {
		t = aU
		goto an
	}
	J = 0
e:
	ah = J
	ai = I
	goto ak
ar:
	af = *(*int32)(unsafe.Add(a, uint32(t+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cv&2 != 0 {
		J = af
		goto e
	}
	aV = af
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	ag = cw & -4
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cx&2 == 0 {
		aV = ag
		goto as
	}
	J = ag
	goto e
ao:
	co = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if co != 0 {
		goto ar
	}
	goto ap
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(t+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	J = cs
	goto e
al:
	aX = 1
	m.StepsLeft = b - 1
	Fn4951(m, ai, ah, aX, ae)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aX {
		goto am
	}
	goto h
x:
	X = -1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	if E != 0 {
		goto at
	}
	aY = y
au:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aY
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bG
	K = e + 24
	L = e + 8
	goto A
at:
	aY = 0
	goto au
B:
	m.StepsLeft = b - 1
	cN = Fn3393(m, r, d, K, L)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cO = m.G1
	if cO == aZ {
		k = d
		l = K
		n = L
		o = y
		p = z
		q = aZ
		goto a
	}
	f = cN
	goto C
D:
	N = K
	goto E
F:
	a0 = cP
	goto G
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 2) != 0 {
		goto av
	}
aw:
	dw = m.G1
	if dw == 0 {
		X = f
		goto d
	}
	goto I
av:
	a1 = 2
	ak = 0
	cS = m.G1
	if cS == a1 {
		goto ax
	}
	am = a1
	a2 = ak
	a3 = ak
ay:
	c0 = m.G1
	if c0 == 2 {
		goto az
	}
	a4 = ak
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	ap = a2
	aq = a3
aC:
	dk = m.G1
	a7 = 0
	if base.B2i32(dk == a7)|base.B2i32(a4 == a7) != 0 {
		goto aD
	}
i:
	dv = m.G1
	if dv == 1 {
		k = d
		l = N
		n = f
		o = y
		p = z
		q = 2
		goto a
	}
	goto aw
ax:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	cY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = cX
	a2 = cY
	a3 = cZ
	goto ay
aE:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = am
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	goto i
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a4 = c6
	goto aA
aB:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	u = c8
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c9 != 0 {
		goto aG
	}
aH:
	db = *(*int32)(unsafe.Add(a, uint32(u+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc&2147418113 == 1717960705 {
		goto aI
	}
	a5 = u + 28
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	dg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if uint32(a5) < uint32(df+dg<<2) {
		u = a5
		goto aF
	}
	P = 0
f:
	ap = P
	aq = O
	goto aC
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(u+16)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dh&2 != 0 {
		P = an
		goto f
	}
	a6 = an
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	ao = di & -4
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dj&2 == 0 {
		a6 = ao
		goto aK
	}
	P = ao
	goto f
aG:
	da = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if da != 0 {
		goto aJ
	}
	goto aH
aI:
	dd = *(*int32)(unsafe.Add(a, uint32(u+8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	P = de
	goto f
aD:
	a8 = 1
	m.StepsLeft = b - 1
	Fn4951(m, aq, ap, a8, am)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == a8 {
		goto aE
	}
	goto i
J:
	dy = *(*int32)(unsafe.Add(a, _consts[63]))
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = dz
	R = dy
	goto K
L:
	a9 = 0
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	as = Q
	at = R
	au = 13
	av = 40
	ba = a9
aM:
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	bb = a9
aO:
	dS = m.G1
	if dS == 0 {
		goto aP
	}
	ax = as
	ay = ba
aQ:
	dU = m.G1
	bf = 0
	if base.B2i32(dU == bf)|base.B2i32(bb == bf) != 0 {
		goto aR
	}
	bh = ax
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d7 = m.G1
	if d7 == 1 {
		k = d
		l = Q
		n = f
		o = R
		p = z
		q = 3
		goto a
	}
	c = bi
	goto M
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	as = dG
	at = dH
	au = dI
	av = dJ
	ba = dK
	goto aM
aU:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = S
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ay
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bi = 0
	goto j
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bb = dR
	goto aO
aP:
	aw = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if aw != 0 {
		goto aV
	}
	bd = aw
	be = 0
aW:
	ax = bd
	ay = be
	goto aQ
aV:
	bc = aw + 12
	dT = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = bc
	be = dT
	goto aW
aR:
	S = 0
	bg = 1
	m.StepsLeft = b - 1
	dV = Fn1438(m, ay, at, au, S, S, S, bg, av)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bg {
		goto aU
	}
	bh = dV
	goto aS
aT:
	bi = bh
	goto j
N:
	C = R
	x = z
	bl = F
	goto O
P:
	bm = d8
	goto Q
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 4) != 0 {
		goto aX
	}
	g = d
aY:
	eH = m.G1
	if eH == 0 {
		goto aZ
	}
a0:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 5) != 0 {
		goto a1
	}
a2:
	eK = m.G1
	if eK == 0 {
		T = g
		goto b
	}
	bx = g
	goto S
aX:
	bn = 0
	eb = m.G1
	if eb == 2 {
		goto a3
	}
	v = d
	bp = bn
a4:
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	bq = bn
a6:
	ep = m.G1
	if ep == 0 {
		goto a7
	}
	aA = bp
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
	aB = aA
ba:
	et = m.G1
	br = 0
	if base.B2i32(et == br)|base.B2i32(bq == br) != 0 {
		goto bb
	}
	bt = v
bc:
	bu = bt
bd:
	ew = m.G1
	if ew == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eG = m.G1
	if eG == 1 {
		k = d
		l = c
		n = f
		o = C
		p = x
		q = 4
		goto a
	}
	g = bw
	goto aY
a3:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bo)))
	eh = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	v = eg
	bp = eh
	goto a4
bf:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aB
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	bw = 0
	goto k
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bq = eo
	goto a6
a7:
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = base.B2i32(eq&51200 == 2048)
	goto a8
a9:
	if aA != 0 {
		bu = v
		goto bd
	}
	m.StepsLeft = b - 1
	es = Fn2806(m, v)
	a = m.M
	b = m.StepsLeft
	aB = es
	goto ba
bb:
	bs = 1
	m.StepsLeft = b - 1
	eu = Fn3985(m, aB, v, bs)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bs {
		goto bf
	}
	bt = eu
	goto bc
be:
	bw = bu
	goto k
aZ:
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	if g == 0 {
		T = g
		goto b
	}
	if g&3 != 0 {
		T = g
		goto b
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1499(m, c, g)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		k = g
		l = c
		n = f
		o = C
		p = x
		q = 5
		goto a
	}
	goto a2
T:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
l:
	by = c
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	U = base.B2i32(r == 0)
	goto W
X:
	if U != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1499(m, c, r)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		k = U
		l = c
		n = f
		o = C
		p = x
		q = 6
		goto a
	}
	goto c
aa:
	aC = 0
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aE = c
	bz = aC
	bA = aC
bh:
	eZ = m.G1
	if eZ == 2 {
		goto bi
	}
	bB = aC
bj:
	e6 = m.G1
	if e6 == 0 {
		goto bk
	}
	aH = bz
	aI = bA
bl:
	fj = m.G1
	bE = 0
	if base.B2i32(fj == bE)|base.B2i32(bB == bE) != 0 {
		goto bm
	}
m:
	fu = m.G1
	if fu == 1 {
		k = U
		l = c
		n = f
		o = C
		p = x
		q = 7
		goto a
	}
	goto ab
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(aD)))
	eX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = eW
	bz = eX
	bA = eY
	goto bh
bn:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aE
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	goto m
bi:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bB = e5
	goto bj
bk:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	w = e7
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if e8 != 0 {
		goto bp
	}
bq:
	fa = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if fb&2147418113 == 1717960705 {
		goto br
	}
	bC = w + 28
	fe = *(*int32)(unsafe.Add(a, uint32(V)))
	ff = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if uint32(bC) < uint32(fe+ff<<2) {
		w = bC
		goto bo
	}
	W = 0
g:
	aH = W
	aI = V
	goto bl
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(w+16)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if fg&2 != 0 {
		W = aF
		goto g
	}
	bD = aF
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bD-4)))
	aG = fh & -4
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if fi&2 == 0 {
		bD = aG
		goto bt
	}
	W = aG
	goto g
bp:
	e9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if e9 != 0 {
		goto bs
	}
	goto bq
br:
	fc = *(*int32)(unsafe.Add(a, uint32(w+8)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	W = fd
	goto g
bm:
	bF = 1
	m.StepsLeft = b - 1
	Fn4951(m, aI, aH, bF, aE)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == bF {
		goto bn
	}
	goto m
ac:
	if G == 0 {
		X = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto ad
ae:
	m.G0 = e + 32
	m.StepsLeft = b
	return X
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, a5, a6, a7, a8, a9, s, ba, bb, bc, bd, be, bf, bg, b, c int32
	var aw, ax, h, y, e, bh, bi, bj, bk, bl, bm, bn, z, bo, ai, r int32
	var bp, v, f, ay, g, A, bq, br, az, aA, j, aj, bs, bt, aB, w int32
	var ak, aC, al, am, aD, aE, aF, an, aG, bu, bv, bw, aH, aI, B, K int32
	var L, N, x, bx, aJ, by, aK, bz, bA, aL, bB, bC, aM, C, D, bD int32
	var bE, aN, aO, O, aP, aQ, bF, bG, aR, bH, aS, P, bI, Q, ao, aT int32
	var ap, aq, bJ, bK, aU, bL, bM, aV, aW, ar, as, aX, bN, bO, aY, at int32
	var aZ, au, a0, a1, a2, a3, a4, k, l, i, n, o, p, q, bP, R int32
	var E, F, G, H, I, J, bQ, bR, S, bS, bT, bU, T, U, V, W int32
	var X, Y, Z, bV, bW, av, bX, bY, bZ, aa, ab, ac, ad, ae, af, ag int32
	var ah, b0, b1, b2, b3, b4, b5, t, b6, b7, b8 int32
	u = 0
	a5 = m.G1
	if a5 == 2 {
		goto f
	}
	b = l0
	c = l1
	aw = u
	ax = u
	h = u
	y = u
	e = u
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	z = u
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	ai = aw
	r = ax
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	B = ai
	K = r
	L = h
	N = y
	x = e
m:
	bx = m.G1
	if L != 0 {
		goto n
	}
	aJ = 1
o:
	if aJ != 0 {
		goto p
	}
	C = K
	D = N
q:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto r
	}
	aN = 127
	aO = int32(uint32(D)>>22) & aN
	O = aO
	aP = base.B2i32(aO != aN)
s:
	if aP != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
	P = O
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	a1 = b
	a2 = c
	a3 = B
	a4 = C
y:
	k = a1
	l = a2
	i = a3
	n = a4
	o = P
	p = D
	q = x
a:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	R = k
	E = l
	F = i
	G = n
	H = o
	I = p
	J = q
c:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	S = R
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	T = S
	U = E
	V = F
	W = G
	X = H
	Y = I
	Z = J
d:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	av = T
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(z == 3) != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	be = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = ba
	c = bg
	aw = bb
	ax = bc
	h = bd
	y = be
	e = bf
	goto g
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ah
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ag
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 28
	m.StepsLeft = d
	return 0
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto i
j:
	ai = 6
	r = base.B2i32(b == c)
	goto k
l:
	if r != 0 {
		k = b
		l = c
		i = ai
		n = r
		o = h
		p = y
		q = e
		goto a
	}
	v = 0
	if c == v {
		k = b
		l = c
		i = v
		n = r
		o = h
		p = y
		q = e
		goto a
	}
	if c&3 != 0 {
		k = b
		l = c
		i = v
		n = r
		o = h
		p = y
		q = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 6 {
		k = b
		l = c
		i = v
		n = r
		o = h
		p = f
		q = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay == 0 {
		R = b
		E = c
		F = v
		G = r
		H = h
		I = f
		J = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if g == 0 {
		R = b
		E = c
		F = v
		G = g
		H = h
		I = f
		J = e
		goto c
	}
	A = g + 12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bq&32 != 0 {
		goto K
	}
	az = A
L:
	if az == 0 {
		R = b
		E = c
		F = A
		G = g
		H = h
		I = f
		J = e
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		T = b
		U = c
		V = A
		W = g
		X = h
		Y = f
		Z = e
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		T = b
		U = c
		V = A
		W = g
		X = j
		Y = f
		Z = e
		goto d
	}
	aj = j + 12
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bs&32 != 0 {
		goto M
	}
	aB = aj
N:
	if aB == 0 {
		T = b
		U = c
		V = aj
		W = g
		X = j
		Y = f
		Z = e
		goto d
	}
	w = 0
	if b == w {
		al = e
		am = w
		goto e
	}
	if b&3 != 0 {
		al = e
		am = 0
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak&31 != 27 {
		goto O
	}
	aC = 0
P:
	al = ak
	am = aC
e:
	if am != f&65536 {
		k = b
		l = c
		i = w
		n = g
		o = j
		p = f
		q = al
		goto a
	}
	aD = 52
	aE = *(*int32)(unsafe.Add(a, uint32(ay+aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aA+aD)))
	an = base.B2i32(aE != aF)
	if aE != aF {
		k = b
		l = c
		i = w
		n = g
		o = j
		p = f
		q = an
		goto a
	}
	aG = 8
	bu = *(*int32)(unsafe.Add(a, uint32(g+aG)))
	bv = *(*int32)(unsafe.Add(a, uint32(j+aG)))
	if bu != bv {
		k = b
		l = c
		i = w
		n = g
		o = j
		p = f
		q = an
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = 127
	aI = int32(uint32(bw)>>22) & aH
	B = w
	K = aI
	L = base.B2i32(aI != aH)
	N = f
	x = an
	goto m
K:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	az = br
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bt
	goto N
O:
	aC = ak & 65536
	goto P
n:
	aJ = bx
	goto o
p:
	by = m.G1
	aK = 0
	if base.B2i32(by == aK)|base.B2i32(z == aK) != 0 {
		goto Q
	}
	aL = K
R:
	bB = m.G1
	if bB != 0 {
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bC
T:
	C = aL
	D = aM
	goto q
Q:
	m.StepsLeft = d - 1
	bz = Fn604(m, b)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aa = b
		ab = c
		ac = B
		ad = K
		ae = L
		af = N
		ag = x
		ah = 0
		goto b
	}
	aL = bz
	goto R
S:
	aM = N
	goto T
r:
	O = L
	aP = x
	goto s
t:
	aQ = bD
	goto u
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	aS = O
V:
	P = aS
	goto w
U:
	m.StepsLeft = d - 1
	bG = Fn604(m, c)
	a = m.M
	d = m.StepsLeft
	aR = 1
	bH = m.G1
	if bH == aR {
		aa = b
		ab = c
		ac = B
		ad = C
		ae = O
		af = D
		ag = x
		ah = aR
		goto b
	}
	aS = bG
	goto V
x:
	if C != P {
		k = b
		l = c
		i = B
		n = C
		o = P
		p = D
		q = x
		goto a
	}
	Q = 12
	ao = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	aT = ao + Q
	ap = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	aq = ap + Q
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if bJ&32 != 0 {
		goto W
	}
	aU = aT
X:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if bL&32 != 0 {
		goto Y
	}
	aV = aq
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if aW != 0 {
		goto aa
	}
ab:
	au = 0
ac:
	if au != 0 {
		goto ad
	}
	a0 = 6
ae:
	a1 = au
	a2 = aq
	a3 = a0
	a4 = ap
	goto y
W:
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bK
	goto X
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	aV = bM
	goto Z
aa:
	ar = aU
	as = aV
	aX = aW
af:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	aY = bN - bO
	if aY != 0 {
		au = aY
		goto ac
	}
	at = 1
	aZ = aX - at
	if aZ != 0 {
		ar = ar + at
		as = as + at
		aX = aZ
		goto af
	}
	goto ab
ad:
	a0 = 0
	goto ae
z:
	m.StepsLeft = d
	return i
A:
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	S = bR
	goto B
C:
	m.StepsLeft = d - 1
	Fn1016(m, S, 16812938, 0)
	a = m.M
	d = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aa = S
		ab = E
		ac = F
		ad = G
		ae = H
		af = I
		ag = J
		ah = 2
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	av = bW
	goto G
H:
	m.StepsLeft = d - 1
	Fn1016(m, av, 16812938, 0)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aa = av
		ab = U
		ac = V
		ad = W
		ae = X
		af = Y
		ag = Z
		ah = 3
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, by, bz, bA, bB, bC, d, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, c, k, l, V, aU, aV, y, W, z, A, B, C int32
	var D, bQ, bR, bS, bT, bU, bV, bW, r, bX, bY, X, s, bZ, aW, av int32
	var b0, aX, aY, b1, b2, b3, b4, b5, aZ, b6, b7, Y, a0, b8, b9, ca int32
	var cb, cc, cd, ce, a1, cf, cg, aw, ch, a2, ci, cj, a3, ck, cl, cm int32
	var cn, co, cp, cq, a4, cr, cs, ct, a5, cu, h, cv, E, cw, ax, ay int32
	var Z, i, j, cx, t, u, v, w, x, f, a6, a7, aa, cy, a8, ab int32
	var F, cz, cA, az, ac, cB, ad, cC, ae, cD, af, cE, cF, cG, ag, ah int32
	var ai, cH, cI, cJ, cK, cL, cM, aA, cN, cO, cP, aj, aB, ak, cQ, cR int32
	var cS, cT, cU, cV, cW, aC, cX, a9, cY, cZ, al, c0, ba, c1, c2, bb int32
	var bc, c3, c4, c5, c6, c7, c8, aD, c9, da, db, bd, be, dc, bf, n int32
	var o, p, dd, de, df, dg, am, bg, bh, bi, dh, bj, q, aE, an, ao int32
	var ap, aq, ar, as, at, di, dj, aF, dk, bk, au, aG, dl, dm, dn, bl int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, do, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, dp, dq, aT, dr, ds, dt, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, du, dv, dw int32
	var dx, dy, dz, e, dA, dB, dC int32
	_ = de
	g = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	c = l0
	k = l1
	l = l2
	V = l3
	aU = g
	aV = g
	y = g
	W = g
	z = g
	A = g
	B = g
	C = g
	D = g
h:
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	r = g
j:
	bX = m.G1
	if bX == 0 {
		goto k
	}
	X = aU
	s = aV
l:
	bZ = m.G1
	if X != 0 {
		goto m
	}
	aW = 1
n:
	av = 0
	b0 = m.G1
	if base.B2i32(b0 == av)|base.B2i32(r == av) != 0 {
		goto o
	}
	aX = av
p:
	if aX != 0 {
		goto q
	}
	h = V
r:
	cv = m.G1
	if cv != 0 {
		goto s
	}
	E = base.B2i32(l == 0)
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	Z = l
	i = s
	j = W
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	t = z
	u = A
	v = B
	w = C
	x = D
x:
	f = k
	a6 = Z
	a7 = E
	aa = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto z
	}
	ab = a6
	F = a7
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	ag = ab
	ah = F
	ai = aa
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
	bf = ag
E:
	n = bf
	o = ah
	p = ai
b:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	dg = m.G1
	if dg == 0 {
		goto H
	}
	bh = f
	bi = n
I:
	dh = m.G1
	if dh != 0 {
		goto J
	}
	bj = i
K:
	q = bj
	aE = bi
	an = o
	ao = p
	ap = t
	aq = u
	ar = v
	as = w
	at = x
L:
	di = m.G1
	if di == 0 {
		goto M
	}
	au = c
	aG = aE
N:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	bl = au
P:
	aH = bl
	aI = q
	aJ = aG
	aK = an
	aL = i
	aM = ao
	aN = j
	aO = ap
	aP = aq
	aQ = ar
	aR = as
	aS = at
c:
	do = m.G1
	if do == 0 {
		goto Q
	}
	bm = aH
	bn = aI
	bo = aJ
	bp = aK
	bq = aL
	br = aM
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
	bw = aR
	bx = aS
R:
	dp = m.G1
	if dp == 0 {
		goto S
	}
	aT = bm
T:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(r == 4) != 0 {
		goto U
	}
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 52
	bC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bD
	k = bP
	l = bE
	V = bF
	aU = bG
	aV = bH
	y = bI
	W = bJ
	z = bK
	A = bL
	B = bM
	C = bN
	D = bO
	goto h
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = U
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 52
	m.StepsLeft = b
	return 0
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	r = bW
	goto j
k:
	bY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	X = base.B2i32(V != 2)
	s = bY
	goto l
m:
	aW = bZ
	goto n
o:
	aX = aW
	goto p
q:
	aY = 0
	b1 = m.G1
	if b1 == 2 {
		goto X
	}
	Y = l
	a0 = aY
Y:
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	a1 = aY
aa:
	cf = m.G1
	if cf == 0 {
		goto ab
	}
	aw = a0
ac:
	ch = m.G1
	a2 = 0
	if base.B2i32(ch == a2)|base.B2i32(a1 == a2) != 0 {
		goto ad
	}
	a3 = Y
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		G = c
		H = k
		I = l
		J = V
		K = X
		L = s
		N = y
		O = W
		P = z
		Q = A
		R = B
		S = C
		T = D
		U = 0
		goto a
	}
	h = a5
	goto r
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Y = b6
	a0 = b7
	goto Y
ag:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Y
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aw
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	a5 = 0
	goto d
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a1 = ce
	goto aa
ab:
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = cg
	goto ac
ad:
	m.StepsLeft = b - 1
	ci = Fn169(m, aw, Y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ag
	}
	a3 = ci
	goto ae
af:
	a5 = a3
	goto d
s:
	E = X
	goto t
u:
	if E != 0 {
		aH = c
		aI = k
		aJ = l
		aK = E
		aL = s
		aM = y
		aN = W
		aO = z
		aP = A
		aQ = B
		aR = C
		aS = D
		goto c
	}
	ax = k + l
	if s < ax {
		goto ah
	}
	ay = ax
ai:
	Z = base.B2i32(ay <= k)
	i = ay
	j = ax
	goto v
ah:
	ay = s
	goto ai
w:
	if Z != 0 {
		q = k
		aE = Z
		an = E
		ao = y
		ap = z
		aq = A
		ar = B
		as = C
		at = D
		goto L
	}
	t = c + 12
	u = c + 20
	v = c + 24
	w = c + 28
	x = c + 8
	goto x
z:
	a8 = 2
	ab = a8
	F = base.B2i32(c == a8)
	goto A
B:
	if F != 0 {
		n = ab
		o = F
		p = aa
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA == 0 {
		bm = c
		bn = f
		bo = ab
		bp = F
		bq = i
		br = aa
		bs = j
		bt = t
		bu = u
		bv = v
		bw = w
		bx = x
		goto R
	}
	az = 2
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = base.B2i32(ac <= f)
	if ac <= f {
		n = az
		o = cB
		p = ac
		goto b
	}
	if f < 0 {
		goto aj
	}
	ae = f
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(cD+ae<<2)))
	if af == -1 {
		n = az
		o = ae
		p = af
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+ae<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = cG
	ah = cF - af
	ai = af
	goto C
aj:
	ad = f + ac
	cC = base.B2i32(ad <= 0)
	if ad <= 0 {
		n = az
		o = ad
		p = cC
		goto b
	}
	ae = ad
	goto ak
D:
	cI = m.G1
	if cI == 2 {
		goto al
	}
	aj = ag
	aB = ai
	ak = ah
am:
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	aC = 0
ao:
	cX = m.G1
	a9 = 0
	if base.B2i32(cX == a9)|base.B2i32(aC == a9) != 0 {
		goto ap
	}
	al = ak
aq:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aC == 1) != 0 {
		goto ar
	}
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = 1
	dc = m.G1
	if dc == be {
		G = c
		H = f
		I = ag
		J = h
		K = ah
		L = i
		N = ai
		O = j
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = be
		goto a
	}
	bf = bd
	goto E
al:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aA)))
	cO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aj = cN
	aB = cO
	ak = cP
	goto am
f:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bc
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bb
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bd = 0
	goto e
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto ao
ap:
	m.StepsLeft = b - 1
	cY = Fn4066(m, aj, aB, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bb = ak
		bc = 0
		goto f
	}
	al = cY
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4052(m, al, aj)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c1 = m.G1
	if c1 == ba {
		bb = al
		bc = ba
		goto f
	}
	goto as
at:
	bd = al
	goto e
F:
	m.StepsLeft = b - 1
	de = Fn183(m, h, n)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		G = c
		H = f
		I = n
		J = h
		K = o
		L = i
		N = p
		O = j
		P = t
		Q = u
		R = v
		S = w
		T = x
		U = 2
		goto a
	}
	goto G
H:
	am = f + 1
	bg = base.B2i32(i != am)
	if i != am {
		f = am
		a6 = bg
		a7 = o
		aa = p
		goto y
	}
	bh = am
	bi = bg
	goto I
J:
	bj = bh
	goto K
M:
	dj = base.B2i32(j <= q)
	if j <= q {
		aH = dj
		aI = q
		aJ = aE
		aK = an
		aL = i
		aM = ao
		aN = j
		aO = ap
		aP = aq
		aQ = ar
		aR = as
		aS = at
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if aF&8192 != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bk = dk
av:
	au = bk + (j - q)
	aG = aF
	goto N
au:
	bk = int32(uint32(aF)>>15) & 127
	goto av
O:
	m.StepsLeft = b - 1
	dm = Fn202(m, h, au)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		G = au
		H = q
		I = aG
		J = h
		K = an
		L = i
		N = ao
		O = j
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = 3
		goto a
	}
	bl = dm
	goto P
Q:
	m.StepsLeft = b
	return h
S:
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = dq
	goto T
U:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		G = aT
		H = bn
		I = bo
		J = h
		K = bp
		L = bq
		N = br
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, O, e, P, Q, p, h, q, R, r, i, S, s, t, T, j int32
	var u, v, U, V, w, x, W, y, X, k, Y, Z, aa, ab, l, ac int32
	var z, ad, ae, A, f, af, B, ag, C, ah, D, E, ai, aj, ak, al int32
	var F, n, G, H, am, I, J, K, o, an, g, ao, L, ap, N, aq int32
	var ar, as, c int32
	d = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P {
	case 0:
		goto b
	case 1, 3:
		goto c
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	default:
		c = d
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if base.I32_popcnt(K) != 1 {
		goto k
	}
	switch base.I32_ctz(K) {
	case 0:
		goto l
	case 1, 2, 3:
		goto m
	default:
		c = d
		goto a
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak <= 0 {
		c = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	m.StepsLeft = b - 1
	F = Fn3512(m, al, l1, l2)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		c = F
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		goto n
	}
	J = d
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	c = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = d
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = d
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai - aj
	c = d
	goto a
i:
	f = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	B = Fn3512(m, af, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		c = B
		goto a
	}
	if l0 == f {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ah) <= uint32(C) {
		goto r
	}
	D = C
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
r:
	E = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if E != 0 {
		f = E
		goto p
	}
	c = 0
	goto a
h:
	l = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	z = Fn3512(m, ac, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		c = z
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + ae
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A != 0 {
		l = A
		goto t
	}
	c = 0
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if Y&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ab = Fn3512(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = ab
	goto a
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if Q&128 != 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if p != 0 {
		goto w
	}
	h = l0 + 12
x:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	if R < q {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2+104)))
	if r != 0 {
		goto z
	}
	i = l2 + 72
A:
	S = *(*int32)(unsafe.Add(a, uint32(i+q<<2)))
	m.StepsLeft = b - 1
	s = Fn3512(m, S, l1, l2)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		c = s
		goto a
	}
	t = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T < 2 {
		goto B
	}
	j = h + 4
	u = 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	if U < v {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+v<<2)))
	m.StepsLeft = b - 1
	w = Fn3512(m, V, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		c = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) < uint32(W) {
		goto E
	}
F:
	y = u + 1
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if y < X {
		j = j + 4
		u = y
		goto C
	}
	c = 0
	goto a
v:
	c = d
	goto a
w:
	h = p
	goto x
y:
	c = -208
	goto a
z:
	i = r
	goto A
B:
	c = 0
	goto a
D:
	c = -208
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto F
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if Z&1 != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(k+28)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = aa
		c = d
		goto a
	}
	c = d
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ag
	goto s
n:
	G = -1
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = base.I32_div_u_s(G, n)
	if uint32(am) <= uint32(H) {
		goto G
	}
	I = H * n
H:
	J = I
	goto o
G:
	I = G
	goto H
k:
	c = d
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	as = Fn3512(m, ar, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = as
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o&1 != 0 {
		goto I
	}
	if o&8 != 0 {
		goto J
	}
	g = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(g))) = o | 8
	ao = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	L = Fn3512(m, ao, l1, l2)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	N = ap & -9
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if L != 0 {
		c = L
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N | 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = aq
	c = 0
	goto a
I:
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	c = d
	goto a
J:
	c = d
	goto a
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, w, x, y, d, z, A, h, ak, B, i, al, q, am, C int32
	var D, E, an, ao, F, G, H, j, I, k, ap, r, aq, J, K, L int32
	var f, N, l, ar, s, O, as, at, P, Q, R, S, T, U, V, au int32
	var av, W, X, Y, g, Z, n, aw, t, aa, ax, ab, ac, ad, ae, c int32
	var af, o, ag, p, ay, u, az, aA, ah, ai, aj, aB int32
	e = base.I32_div_u_s(l1+l2-1, l1)
	if l4 != 0 {
		goto h
	}
	switch l1 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		d = 12
		goto b
	default:
	}
	d = 13
b:
	z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	h = A + 1
	if uint32(h) <= uint32(z) {
		goto k
	}
	B = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = B << 1
	if uint32(i) < uint32(h) {
		B = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = i
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	q = Fn6055(m, al, i)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	am = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	C = q
	D = am
m:
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(d)
	E = l3 + 4
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(h) <= uint32(an) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h
d:
	switch d - 7 {
	case 0, 4, 5:
		goto c
	default:
	case 6:
		goto n
	case 8:
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	c = ao
a:
	af = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = c + l2
	if uint32(af) < uint32(o) {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	ah = c
	ai = aA
q:
	if l2 != 0 {
		goto r
	}
s:
	aj = l3 + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(o) <= uint32(aB) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = o
e:
	m.StepsLeft = b
	return
h:
	if e == 1 {
		goto t
	}
	v = 15
u:
	d = v
	goto b
t:
	v = 14
	goto u
j:
	if 3 <= uint32(e-1) {
		goto v
	}
	y = e + 7
w:
	d = y
	goto b
i:
	w = 1
	if 5 <= uint32(e-w) {
		goto x
	}
	x = e + w
y:
	d = x
	goto b
x:
	x = 7
	goto y
v:
	y = 11
	goto w
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = ak
	D = A
	goto m
c:
	av = base.I32_div_u_s(l2, l1)
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l3+X)))
	g = Y + X
	if uint32(W) < uint32(g) {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = Y
	ac = ax
A:
	*(*int32)(unsafe.Add(a, uint32(ab+ac))) = av
	ad = l3 + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(g) <= uint32(ae) {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	c = g
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(T+U))) = l1
	V = l3 + 4
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(j) <= uint32(au) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = l2
	R = l3 + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(f) <= uint32(S) {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	c = f
	goto a
B:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = L
	Q = at
	goto g
C:
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = as
	U = H
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(l3+K)))
	f = L + K
	if uint32(f) <= uint32(J) {
		goto B
	}
	N = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = N << 1
	if uint32(l) < uint32(f) {
		N = l
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	s = Fn6055(m, ar, l)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if s == 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	P = O
	Q = s
	goto g
n:
	F = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	G = 4
	H = *(*int32)(unsafe.Add(a, uint32(l3+G)))
	j = H + G
	if uint32(j) <= uint32(F) {
		goto C
	}
	I = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = I << 1
	if uint32(k) < uint32(j) {
		I = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	r = Fn6055(m, ap, k)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	aq = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	T = r
	U = aq
	goto f
z:
	Z = W
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = Z << 1
	if uint32(n) < uint32(g) {
		Z = n
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = n
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	t = Fn6055(m, aw, n)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if t == 0 {
		c = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	ab = aa
	ac = t
	goto A
p:
	ag = af
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ag << 1
	if uint32(p) < uint32(o) {
		ag = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = p
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	u = Fn6055(m, ay, p)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	az = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ah = az
	ai = u
	goto q
r:
	base.MemoryCopy(m, ah+ai, l0, l2)
	goto s
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, S, e, T, i, U, q, f, j, k, r, s, t, u, l, V int32
	var v, w, W, x, X, Y, y, Z, aa, z, ab, ac, ad, A, ae, B int32
	var C, D, E, n, F, G, af, ag, H, I, ah, J, ai, aj, ak, al int32
	var am, an, K, o, g, L, ao, N, O, P, p, ap, h, aq, Q, ar int32
	var R, as, at, au, c int32
	d = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch T {
	case 0:
		goto b
	case 1, 3:
		goto c
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	default:
		c = d
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if base.I32_popcnt(P) != 1 {
		goto k
	}
	switch base.I32_ctz(P) {
	case 0:
		goto l
	case 1, 2, 3:
		goto m
	default:
		c = d
		goto a
	}
f:
	am = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if am == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	m.StepsLeft = b - 1
	K = Fn3528(m, an, l1, l2)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		c = K
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	switch g + 1 {
	case 0:
		goto p
	case 1:
		O = g
		goto q
	default:
	}
	L = -1
	ao = base.I32_div_u_s(L, g)
	if uint32(ao) <= uint32(o) {
		goto r
	}
	N = g * o
s:
	O = N
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	c = 0
	goto a
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if aj&128 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = d
	goto a
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if ad&128 != 0 {
		goto u
	}
	A = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae <= 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+104)))
	if B != 0 {
		goto v
	}
	C = l2 + 72
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if D != 0 {
		goto x
	}
	E = l0 + 12
y:
	n = E
	F = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	if af < G {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C+G<<2)))
	m.StepsLeft = b - 1
	H = Fn3528(m, ag, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		c = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ah) < uint32(I) {
		goto B
	}
C:
	J = F + 1
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if J < ai {
		n = n + 4
		F = J
		goto z
	}
	c = 0
	goto a
c:
	z = 8
	ab = *(*int32)(unsafe.Add(a, uint32(l2+z)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+z)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = d
	goto a
d:
	y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l2+y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	c = d
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X - Y
	c = d
	goto a
i:
	l = l0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	v = Fn3528(m, V, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		c = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(W) < uint32(w) {
		goto E
	}
F:
	x = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if x != 0 {
		l = x
		goto D
	}
	c = 0
	goto a
h:
	i = l0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	q = Fn3528(m, U, e+12, l2)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		c = q
		goto a
	}
	f = -1
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == f {
		goto H
	}
	r = j + k
I:
	if k == -1 {
		goto J
	}
	s = r
K:
	if uint32(j^-1) < uint32(k) {
		goto L
	}
	t = s
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if u != 0 {
		i = u
		goto G
	}
	c = 0
	goto a
H:
	r = f
	goto I
J:
	s = f
	goto K
L:
	t = f
	goto M
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto F
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = d
	goto a
v:
	C = B
	goto w
x:
	E = D
	goto y
A:
	c = -208
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto C
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.StepsLeft = b - 1
	al = Fn3528(m, ak, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = al
	goto a
n:
	c = d
	goto a
o:
	c = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = 0
	goto a
r:
	N = L
	goto s
k:
	c = d
	goto a
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	au = Fn3528(m, at, l1, l2)
	a = m.M
	b = m.StepsLeft
	c = au
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p&2 != 0 {
		goto N
	}
	if p&8 != 0 {
		goto O
	}
	h = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = p | 8
	aq = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	Q = Fn3528(m, aq, l1, l2)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	R = ar & -9
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if Q != 0 {
		c = Q
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R | 2
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = as
	c = 0
	goto a
N:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	c = 0
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = 0
	goto a
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var C, S, T, U, V, W, c, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, i, j, g, t, u, h, k, n, o, p, v, ai, aj, ak int32
	var al, am, an, ao, q, ap, D, aq, ar, l, as, at, au, E, av, r int32
	var aw, ax, F, ay, d, az, w, G, aA, aB, H, I, J, x, K, L int32
	var aC, aD, s, aE, aF, aG, b, aH, N, O, aI, aJ, P, aK, y, z int32
	var A, B, aL, aM, aN, aO, aP, aQ, e, aR, aS, aT int32
	var aU, aV, Q, aW, aX, R, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	C = 0
	S = m.G1
	if S == 2 {
		goto b
	}
	i = l0
	j = l1
	g = l2
	t = l3
	u = l4
	h = l5
	k = l6
	n = l7
	o = l8
	p = l9
	v = C
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	q = C
e:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(q == D) != 0 {
		goto f
	}
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	l = base.B2i32(g == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	r = g
k:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	d = r
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	I = h
	J = l
o:
	x = d
	K = I
	L = J
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	s = K
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 2) != 0 {
		goto s
	}
	b = s
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 44
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = X
	j = ah
	g = Y
	t = Z
	u = aa
	h = ab
	k = ac
	n = ad
	o = ae
	p = af
	v = ag
	goto c
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 44
	m.StepsLeft = f
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ao
	goto e
f:
	m.StepsLeft = f - 1
	Fn3783(m, i, g)
	a = m.M
	f = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = g
		z = h
		A = v
		B = 0
		goto a
	}
	goto g
h:
	l = v
	goto i
j:
	if l != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(i+172)))
		r = av
		goto k
	}
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aV
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	E = at&32767 | au<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	x = g
	K = E
	L = l
	goto p
l:
	m.StepsLeft = f - 1
	ax = Fn2626(m, r, 44, 24)
	a = m.M
	f = m.StepsLeft
	F = 1
	ay = m.G1
	if ay == F {
		y = r
		z = h
		A = l
		B = F
		goto a
	}
	d = ax
	goto m
n:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = Q
	*(*int64)(unsafe.Add(a, uint32(d+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11264
	aW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aX
	w = i + 176
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = G
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aA&32767 | aB<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = H
	J = w
	goto o
q:
	aD = *(*int32)(unsafe.Add(a, uint32(i+172)))
	s = aD
	goto r
s:
	m.StepsLeft = f - 1
	aF = Fn2626(m, s, 31, 104)
	a = m.M
	f = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		y = x
		z = s
		A = L
		B = 2
		goto a
	}
	b = aF
	goto t
u:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = R
	*(*int64)(unsafe.Add(a, uint32(b+12))) = R
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	aY = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aZ
	N = i + 176
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = u
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = a1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	P = aJ & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = aI<<15 | P
	a2 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b+80))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = a7
	if j != 0 {
		goto v
	}
w:
	m.StepsLeft = f
	return b
v:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P | aK&-32768
	goto w
}
func Fn3812(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var b, H, W, o, j, A, X, p, B, aM, aN, aO, aP, aQ, aR, aS int32
	var k, aT, aU, Y, aV, C, q, aW, Z, I, aX, aa, aY, aZ, a0, D int32
	var a1, J, K, L, ab, a2, e, N, i, l, n, a3, O, a4, a5, f int32
	var a6, E, a7, ac, a8, a9, r, ba, ad, ae, F, P, bb, Q, af, bc int32
	var R, S, T, bd, be, ag, ah, ai, aj, ak, al, bf, am, an, G, U int32
	var s, ao, ap, aq, bg, ar, as, bh, V, at, au, av, aw, ax, bi, bj int32
	var bk, bl, t, u, v, w, x, y, z, bm, bn, bo, bp, bq, br, g int32
	var bs, bt, bu int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	b = l0
	H = l1
	W = h
	o = h
	j = h
	A = h
	X = h
	p = h
	B = h
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	k = h
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	C = W
	q = X
h:
	aW = m.G1
	if C != 0 {
		goto i
	}
	Z = 1
j:
	I = 0
	aX = m.G1
	if base.B2i32(aX == I)|base.B2i32(k == I) != 0 {
		goto k
	}
	aa = I
l:
	if aa != 0 {
		goto m
	}
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	D = C
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	e = D
	N = o
	i = A
	l = p
	n = B
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	f = N
t:
	a6 = m.G1
	if a6 != 0 {
		goto u
	}
	E = e + 1
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	r = E
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	R = e
	S = r
	T = i
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	ag = R
	ah = f
	ai = S
	aj = T
	ak = l
	al = n
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	V = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = al
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
G:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	m.StepsLeft = c
	return
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aD
	H = aL
	W = aE
	o = aF
	j = aG
	A = aH
	X = aI
	p = aJ
	B = aK
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 36
	m.StepsLeft = c
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = aS
	goto f
g:
	aU = m.G0
	Y = aU - 16
	m.G0 = Y
	aV = *(*int32)(unsafe.Add(a, uint32(b+152)))
	C = base.B2i32(aV == 0)
	q = Y
	goto h
i:
	Z = aW
	goto j
k:
	aa = Z
	goto l
m:
	m.StepsLeft = c - 1
	Fn3656(m, b, 321, 9123)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		t = C
		u = o
		v = j
		w = A
		x = p
		y = B
		z = 0
		goto a
	}
	goto n
o:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+210))))
	D = base.B2i32(a0&1 == 0)
	goto p
q:
	if D != 0 {
		ag = D
		ah = o
		ai = j
		aj = A
		ak = p
		al = B
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+44)))
	K = *(*int32)(unsafe.Add(a, uint32(b+48)))
	L = J - K
	if L < 0 {
		V = L
		at = o
		au = j
		av = K
		aw = p
		ax = J
		goto E
	}
	ab = b + 128
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = L
	N = ab
	i = K
	l = a2
	n = J
	goto r
s:
	O = 1
	m.StepsLeft = c - 1
	a4 = Fn1441(m, O, 16)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == O {
		t = e
		u = N
		v = j
		w = i
		x = l
		y = n
		z = O
		goto a
	}
	f = a4
	goto t
u:
	E = j
	goto v
w:
	ac = 1
	m.StepsLeft = c - 1
	a8 = Fn1441(m, E, ac)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == ac {
		t = e
		u = f
		v = E
		w = i
		x = l
		y = n
		z = 2
		goto a
	}
	r = a8
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	if i == 0 {
		goto b
	}
	if i == n {
		goto b
	}
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, r, i, e)
b:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	ae = 4
	F = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	P = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	bb = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(F+ae))) = bb - Q
	*(*int32)(unsafe.Add(a, uint32(F+8))) = P
	af = F + 12
	bc = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bc - Q
	R = af
	S = Q
	T = P
	goto z
A:
	m.StepsLeft = c - 1
	Fn3810(m, b, f, 358, H)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		t = R
		u = f
		v = S
		w = T
		x = l
		y = n
		z = 3
		goto a
	}
	goto B
D:
	am = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b+40))) = am
	an = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+an)))
	U = 8
	s = *(*int32)(unsafe.Add(a, uint32(b+U)))
	ao = 12
	ap = *(*int32)(unsafe.Add(a, uint32(s+ao)))
	*(*int32)(unsafe.Add(a, uint32(G+U))) = ap
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	aq = 16
	bg = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	as = *(*int32)(unsafe.Add(a, uint32(s+U)))
	*(*int32)(unsafe.Add(a, uint32(G+ao))) = bg + (ar + as)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s+21))))
	*(*int32)(unsafe.Add(a, uint32(G+an))) = as - (ar + int32(uint32(bh)>>5)&1) - 2
	m.G0 = q + aq
	m.StepsLeft = c
	return
F:
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	goto G
H:
	m.StepsLeft = c - 1
	Fn1035(m, 16855107, q)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		t = V
		u = at
		v = au
		w = av
		x = aw
		y = ax
		z = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ci, cj, ck, cl, cm, e, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var c, O, a6, a7, a8, P, a9, ba, t, cw, cx, cy, cz, cA, cB, cC int32
	var u, cD, cE, bb, cF, cG, bc, cH, v, Q, w, R, x, cI, bd, cJ int32
	var cK, j, cL, S, cM, cN, be, aE, cO, k, cP, cQ, cR, cS, cT, f int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, d, y, aF, T, aG, bf, bg int32
	var bh, aH, c3, c4, c5, c6, c7, c8, c9, aI, da, db, bi, dc, dd, de int32
	var bj, bk, df, dg, U, V, aJ, aK, dh, bl, di, dj, bm, dk, bn, dl int32
	var bo, dm, dn, do, W, aL, aM, aN, dp, dq, bp, dr, bq, ds, br, bs int32
	var bt, bu, bv, dt, du, dv, dw, dx, dy, g, dz, dA, dB, bw, dC, dD int32
	var l, dE, aO, bx, by, dF, dG, bz, bA, X, Y, z, Z, dH, bB, dI int32
	var aa, ab, dJ, aP, dK, dL, dM, dN, dO, A, dP, dQ, dR, dS, aQ, p int32
	var q, bC, dT, dU, dV, dW, dX, dY, dZ, B, d0, d1, bD, n, bE, d2 int32
	var bF, bG, d3, d4, ac, d5, bH, d6, d7, C, d8, d9, ea, D, ad, eb int32
	var ec, bI, ed, E, ee, aR, aS, aT, ef, eg, eh, bJ, bK, bL, ei, ej int32
	var ek, ae, af, ag, ah, el, em, en, eo, ep, eq, F, er, es, et, bM int32
	var eu, aU, ev, bN, bO, ew, bP, aV, bQ, ex, bR, bS, ey, aW, bT, ai int32
	var aj, G, aX, aY, ez, bU, ak, bV, eA, al, am, an, eB, aZ, eC, eD int32
	var eE, eF, eG, H, eH, eI, eJ, eK, a0, r, s, bW, eL, eM, eN, eO int32
	var eP, eQ, eR, I, eS, eT, bX, o, bY, eU, bZ, b0, eV, eW, ao, eX int32
	var b1, eY, eZ, J, e0, e1, e2, K, ap, e3, e4, b2, e5, L, e6, a1 int32
	var a2, a3, e7, e8, e9, b3, b4, b5, fa, fb, fc, aq, ar, as, at, fd int32
	var fe, ff, fg, fh, fi, N, fj, fk, fl, b6, fm, au, fn, fo, fp, b7 int32
	var b8, b9, fq, fr, ca, cb, cc, cd, fs, av, ft, aw, ax, ay, az, aA int32
	var aB, aC, aD, fu, fv, fw, fx, fy, fz, h, fA, fB, fC int32
	var fD, ce, cf, a4, fE, cg, ch, a5 int64
	i = 0
	ci = m.G1
	if ci == 2 {
		goto i
	}
	c = l0
	O = l1
	a6 = i
	a7 = i
	a8 = i
	P = i
	a9 = i
	ba = i
	t = i
j:
	cw = m.G1
	if cw == 2 {
		goto k
	}
	u = i
l:
	cD = m.G1
	if cD == 0 {
		goto m
	}
	v = a6
	Q = a7
	w = a8
	R = a9
	x = ba
n:
	cI = m.G1
	bd = 0
	if base.B2i32(cI == bd)|base.B2i32(u == bd) != 0 {
		goto o
	}
	j = R
p:
	cL = m.G1
	if cL != 0 {
		goto q
	}
	S = base.B2i32(0 < j)
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	aE = O
t:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	dD = m.G1
	if dD == 0 {
		goto w
	}
	l = aE
x:
	dE = m.G1
	if dE == 0 {
		goto y
	}
	X = v
	Y = S
	z = w
	Z = P
z:
	dH = m.G1
	if dH == 0 {
		goto A
	}
	aa = X
	ab = Y
B:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	aU = aa
D:
	ev = m.G1
	if ev == 0 {
		goto E
	}
F:
	bN = aU
	bO = ab
G:
	ew = m.G1
	if ew == 0 {
		goto H
	}
	ai = bN
	aj = bO
	G = z
	aX = Z
	aY = t
I:
	ez = m.G1
	if ez == 0 {
		goto J
	}
	al = ai
	am = aj
	an = aX
K:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(u == 3) != 0 {
		goto L
	}
	au = al
M:
	fn = m.G1
	if fn == 0 {
		goto N
	}
	b7 = au
	b8 = am
	b9 = an
O:
	fq = m.G1
	if fq == 0 {
		goto P
	}
	ca = b7
Q:
	cb = ca
	cc = b8
	cd = b9
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
T:
	av = l
d:
	ft = m.G1
	if ft == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 36
	cm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cn
	O = cv
	a6 = co
	a7 = cp
	a8 = cq
	P = cr
	a9 = cs
	ba = ct
	t = cu
	goto j
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aD
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aC
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 36
	m.StepsLeft = b
	return 0
k:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	u = cC
	goto l
m:
	cE = m.G0
	bb = cE - 16
	m.G0 = bb
	cF = *(*int32)(unsafe.Add(a, uint32(c+44)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bc = c + 128
	cH = *(*int32)(unsafe.Add(a, uint32(bc)))
	v = bc
	Q = cG - 1
	w = cF
	R = cH
	x = bb
	goto n
o:
	m.StepsLeft = b - 1
	cJ = Fn637(m, Q, w, R)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aw = O
		ax = v
		ay = Q
		az = w
		aA = P
		aB = R
		aC = t
		aD = 0
		goto a
	}
	j = cJ
	goto p
q:
	S = Q
	goto r
s:
	if S != 0 {
		l = O
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	be = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	aE = be
	goto t
u:
	k = 0
	cP = m.G1
	if cP == 2 {
		goto V
	}
	d = c
	y = k
	aF = 16900201
	T = x
	aG = k
	bf = k
	bg = k
	bh = k
	aH = k
W:
	c3 = m.G1
	if c3 == 2 {
		goto X
	}
	aI = k
Y:
	da = m.G1
	if da == 0 {
		goto Z
	}
	U = y
	V = bf
	aJ = bg
	aK = bh
aa:
	dh = m.G1
	bl = 0
	if base.B2i32(dh == bl)|base.B2i32(aI == bl) != 0 {
		goto ab
	}
	bm = U
ac:
	dk = m.G1
	if dk == 0 {
		goto ad
	}
	W = d
	aL = bm
	aM = aG
	aN = aH
ae:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aI == 1) != 0 {
		goto af
	}
	bq = W
ag:
	ds = m.G1
	if ds == 0 {
		goto ah
	}
e:
	bw = 1
	dC = m.G1
	if dC == bw {
		aw = aE
		ax = v
		ay = S
		az = w
		aA = P
		aB = j
		aC = t
		aD = bw
		goto a
	}
	goto v
V:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 36
	cT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cU
	y = c2
	aF = cV
	T = cW
	aG = cX
	bf = cY
	bg = cZ
	bh = c0
	aH = c1
	goto W
f:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bv
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bu
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 36
	goto e
X:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aI = c9
	goto Y
Z:
	db = m.G0
	bi = db - 16
	m.G0 = bi
	if y != 0 {
		goto ai
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d+40)))
	de = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bj = dd - de
	bk = d + 116
aj:
	df = *(*int32)(unsafe.Add(a, uint32(bk)))
	dg = *(*int32)(unsafe.Add(a, uint32(d+148)))
	U = dg
	V = bi
	aJ = bj
	aK = df
	goto aa
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bj = dc
	bk = y + 8
	goto aj
ab:
	m.StepsLeft = b - 1
	di = Fn1903(m, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		br = d
		bs = U
		bt = aG
		bu = aH
		bv = 0
		goto f
	}
	bm = di
	goto ac
ad:
	bn = d + 208
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dl | 512
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	bo = d + 212
	dm = *(*int32)(unsafe.Add(a, uint32(bo)))
	dn = *(*int32)(unsafe.Add(a, uint32(d+124)))
	do = *(*int32)(unsafe.Add(a, uint32(d+128)))
	W = do
	aL = bo
	aM = dm
	aN = dn
	goto ae
af:
	m.StepsLeft = b - 1
	dq = Fn1015(m, aM, aN, aK, aJ, W, aF, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dr = m.G1
	if dr == bp {
		br = W
		bs = aL
		bt = aM
		bu = aN
		bv = bp
		goto f
	}
	bq = dq
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq
	m.G0 = V + 16
	goto e
w:
	av = -1
	goto d
y:
	aO = c + 76
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx + 1
	by = c + 96
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*uint8)(unsafe.Add(a, uint32(dF+bx))) = uint8(l)
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	bz = c + 80
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	X = bz
	Y = bA
	z = by
	Z = base.B2i32(dG < bA)
	goto z
A:
	if Z != 0 {
		bN = X
		bO = Y
		goto G
	}
	bB = Y << 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = dI
	ab = bB
	goto B
C:
	aP = 0
	dK = m.G1
	if dK == 2 {
		goto ak
	}
	aQ = aa
	p = ab
	q = 1
	bC = aP
	ce = 0
al:
	dT = m.G1
	if dT == 2 {
		goto am
	}
	B = aP
an:
	d0 = m.G1
	if d0 == 0 {
		goto ao
	}
	n = bC
	bE = aP
	a4 = ce
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	ac = aQ
ar:
	d5 = m.G1
	bH = 0
	if base.B2i32(d5 == bH)|base.B2i32(B == bH) != 0 {
		goto as
	}
at:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	C = ac
av:
	d8 = m.G1
	if d8 == 0 {
		goto aw
	}
	D = p
	ad = q
ax:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(B == 1) != 0 {
		goto ay
	}
	E = ad
az:
	ee = m.G1
	if ee == 0 {
		goto aA
	}
	aR = C
	aS = D
	aT = E
aB:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(B == 2) != 0 {
		goto aC
	}
aD:
	eh = m.G1
	if eh == 0 {
		goto aE
	}
	bJ = aR
	bK = aS
	bL = aT
aF:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(B == 3) != 0 {
		goto aG
	}
aH:
	ek = m.G1
	if ek == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eu = m.G1
	if eu == 1 {
		aw = l
		ax = aa
		ay = ab
		az = z
		aA = Z
		aB = j
		aC = t
		aD = 2
		goto a
	}
	aU = bM
	goto D
ak:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fD = *(*int64)(unsafe.Add(a, uint32(A)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aQ = dP
	p = dS
	q = dQ
	bC = dR
	ce = fD
	goto al
b:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ah
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = a4
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 24
	bM = 0
	goto g
am:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	B = dZ
	goto an
ao:
	d1 = m.G0
	bD = d1 - 16
	m.G0 = bD
	cf = base.I64_extend_i32_u(p) * base.I64_extend_i32_u(q)
	n = bD
	bE = base.B2i32(int64(uint64(cf)>>32) == 0)
	a4 = cf
	goto ap
aq:
	if bE != 0 {
		C = aQ
		goto av
	}
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	if bG != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	ac = bF
	goto ar
aJ:
	d3 = *(*int32)(unsafe.Add(a, uint32(bG+552)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+12))))
	if d4&32 != 0 {
		aR = bF
		aS = p
		aT = q
		goto aB
	}
	goto aK
as:
	m.StepsLeft = b - 1
	Fn1433(m, ac, 16781206, n)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		ae = ac
		af = p
		ag = q
		ah = 0
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+552)))
	D = ea
	ad = base.I32_wrap_i64(a4)
	goto ax
ay:
	m.StepsLeft = b - 1
	ec = Fn1473(m, D, C, ad)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ed = m.G1
	if ed == bI {
		ae = C
		af = D
		ag = ad
		ah = bI
		goto b
	}
	E = ec
	goto az
aA:
	if E == 0 {
		bJ = C
		bK = D
		bL = E
		goto aF
	}
	m.G0 = n + 16
	bM = E
	goto g
aC:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ae = aR
		af = aS
		ag = aT
		ah = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		ae = bJ
		af = bK
		ag = bL
		ah = 3
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	goto F
H:
	bP = 1
	aV = j - bP
	bQ = c + 40
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = aV + ex
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if j == bP {
		av = l
		goto d
	}
	bS = c + 76
	ey = *(*int32)(unsafe.Add(a, uint32(bS)))
	aW = aV + ey
	*(*int32)(unsafe.Add(a, uint32(bS))) = aW
	bT = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ai = bT
	aj = aW
	G = aV
	aX = bR
	aY = base.B2i32(aW < bT)
	goto I
J:
	if aY != 0 {
		b7 = ai
		b8 = aj
		b9 = aX
		goto O
	}
	bU = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = bU << 1
	if ak < aj {
		bU = ak
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ak
	bV = c + 96
	eA = *(*int32)(unsafe.Add(a, uint32(bV)))
	al = ak
	am = bV
	an = eA
	goto K
L:
	aZ = 0
	eC = m.G1
	if eC == 2 {
		goto aM
	}
	a0 = an
	r = al
	s = 1
	bW = aZ
	cg = 0
aN:
	eL = m.G1
	if eL == 2 {
		goto aO
	}
	I = aZ
aP:
	eS = m.G1
	if eS == 0 {
		goto aQ
	}
	o = bW
	bY = aZ
	a5 = cg
aR:
	eU = m.G1
	if eU == 0 {
		goto aS
	}
	ao = a0
aT:
	eX = m.G1
	b1 = 0
	if base.B2i32(eX == b1)|base.B2i32(I == b1) != 0 {
		goto aU
	}
aV:
	eZ = m.G1
	if eZ == 0 {
		goto aW
	}
	J = ao
aX:
	e0 = m.G1
	if e0 == 0 {
		goto aY
	}
	K = r
	ap = s
aZ:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(I == 1) != 0 {
		goto a0
	}
	L = ap
a1:
	e6 = m.G1
	if e6 == 0 {
		goto a2
	}
	a1 = J
	a2 = K
	a3 = L
a3:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(I == 2) != 0 {
		goto a4
	}
a5:
	e9 = m.G1
	if e9 == 0 {
		goto a6
	}
	b3 = a1
	b4 = a2
	b5 = a3
a7:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(I == 3) != 0 {
		goto a8
	}
a9:
	fc = m.G1
	if fc == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fm = m.G1
	if fm == 1 {
		aw = l
		ax = al
		ay = am
		az = G
		aA = an
		aB = j
		aC = aY
		aD = 3
		goto a
	}
	au = b6
	goto M
aM:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	eI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = eH
	r = eK
	s = eI
	bW = eJ
	cg = fE
	goto aN
c:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = at
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = a5
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 24
	b6 = 0
	goto h
aO:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	I = eR
	goto aP
aQ:
	eT = m.G0
	bX = eT - 16
	m.G0 = bX
	ch = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(s)
	o = bX
	bY = base.B2i32(int64(uint64(ch)>>32) == 0)
	a5 = ch
	goto aR
aS:
	if bY != 0 {
		J = a0
		goto aX
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b0 != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	ao = bZ
	goto aT
bb:
	eV = *(*int32)(unsafe.Add(a, uint32(b0+552)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV+12))))
	if eW&32 != 0 {
		a1 = bZ
		a2 = r
		a3 = s
		goto a3
	}
	goto bc
aU:
	m.StepsLeft = b - 1
	Fn1433(m, ao, 16781206, o)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		aq = ao
		ar = r
		as = s
		at = 0
		goto c
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	e1 = *(*int32)(unsafe.Add(a, _consts[2]))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+552)))
	K = e2
	ap = base.I32_wrap_i64(a5)
	goto aZ
a0:
	m.StepsLeft = b - 1
	e4 = Fn1473(m, K, J, ap)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e5 = m.G1
	if e5 == b2 {
		aq = J
		ar = K
		as = ap
		at = b2
		goto c
	}
	L = e4
	goto a1
a2:
	if L == 0 {
		b3 = J
		b4 = K
		b5 = L
		goto a7
	}
	m.G0 = o + 16
	b6 = L
	goto h
a4:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		aq = a1
		ar = a2
		as = a3
		at = 2
		goto c
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		aq = b3
		ar = b4
		as = b5
		at = 3
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(am))) = au
	fo = *(*int32)(unsafe.Add(a, uint32(c+40)))
	fp = *(*int32)(unsafe.Add(a, uint32(c+76)))
	cb = au
	cc = fp
	cd = fo
	goto R
P:
	fr = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ca = fr
	goto Q
S:
	if G == 0 {
		av = l
		goto d
	}
	base.MemoryCopy(m, cb+(cc-G), cd-j+1, G)
	goto T
U:
	m.G0 = x + 16
	m.StepsLeft = b
	return av
}
func Fn3828(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bq, br, bs, bt, bu, h, bv, bw, bx, by, bz, bA, bB, b, B int32
	var aw, ax, ay, U, V, bC, bD, bE, bF, bG, bH, bI, i, bJ, bK, az int32
	var aA, W, aB, aC, C, X, bL, aD, aE, aF, aG, aH, aI, bM, D, v int32
	var Y, d, bN, bO, aJ, aK, E, n, F, bP, aL, aM, aN, w, x, G int32
	var y, bQ, bR, H, bS, aO, Z, bT, bU, aP, bV, bW, aQ, bX, aR, aS int32
	var aT, aU, aV, aa, ab, ac, ad, bY, aW, bZ, b0, aX, aY, ae, af, ag int32
	var ah, ai, b1, b2, b3, aZ, b4, a0, a1, aj, a2, a3, a4, j, I, J int32
	var K, z, b5, o, b6, b7, b8, b9, ca, f, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, e, A, ak, L, al, a5, a6, a7, am, ck, cl, cm, cn int32
	var co, cp, cq, an, cr, cs, a8, ct, cu, cv, a9, ba, cw, cx, N, O int32
	var ao, ap, cy, bb, cz, cA, bc, cB, bd, cC, be, cD, cE, cF, P, aq int32
	var ar, as, cG, cH, bf, cI, bg, cJ, bh, bi, bj, bk, bl, cK, cL, cM int32
	var cN, cO, cP, g, cQ, cR, cS, cT, cU, cV, Q, cW, cX, cY, R, S int32
	var T, cZ, c0, at, au, bm, c1, c2, c3, bn, av, bo, c4, c5, bp, c6 int32
	var p, q, r, s, t, u, c7, c8, c9, da, db, dc, k, dd, de, df int32
	l = 0
	bq = m.G1
	if bq == 2 {
		goto d
	}
	b = l0
	B = l1
	aw = l
	ax = l
	ay = l
	U = l
	V = l
e:
	bC = m.G1
	if bC == 2 {
		goto f
	}
	i = l
g:
	bJ = m.G1
	if bJ == 0 {
		goto h
	}
	D = B
	v = aw
	Y = ax
	d = ay
i:
	bN = m.G1
	if bN == 0 {
		goto j
	}
	E = D
	n = v
	F = Y
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	w = E
	x = F
	G = U
	y = V
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	H = G
o:
	bS = m.G1
	aO = 0
	if base.B2i32(bS == aO)|base.B2i32(i == aO) != 0 {
		goto p
	}
	aP = w
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	aT = aP
	aU = n
	aV = y
s:
	aa = aT
	ab = aU
	ac = H
	ad = aV
t:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aY = aa
x:
	ae = aY
	af = ab
	ag = x
	ah = ac
	ai = ad
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	j = ae
	I = af
	J = ag
	K = ah
	z = ai
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	Q = I
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	R = Q
	S = J
	T = z
I:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	at = R
	au = S
	bm = T
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	bn = j
	av = at
	bo = au
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
R:
	bp = bo
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = bv
	B = bB
	aw = bw
	ax = bx
	ay = by
	U = bz
	V = bA
	goto e
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = u
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = c
	return 0
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	i = bI
	goto g
h:
	bK = m.G0
	az = bK - 32
	m.G0 = az
	aA = b + 40
	W = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 2
	aC = aB
	C = W
	X = 0
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[66]))))
	if 15 < uint32(aD) {
		aH = C
		aI = X
		goto V
	}
	aE = 1
	aF = X<<4 | aD
	aG = aC - aE
	if aG != 0 {
		aC = aG
		C = C + aE
		X = aF
		goto U
	}
	aH = W + aB
	aI = aF
V:
	*(*int32)(unsafe.Add(a, uint32(B))) = aH - W
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	D = bM
	v = aA
	Y = aI
	d = az
	goto i
j:
	if D != 0 {
		bn = D
		av = v
		bo = Y
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = bO - 2
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+152)))
	E = aJ
	n = aK
	F = base.B2i32(aK == 0)
	goto k
l:
	if F != 0 {
		ae = E
		af = n
		ag = F
		ah = U
		ai = V
		goto y
	}
	aL = b + 48
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = E - aM
	w = aN
	x = aL
	G = base.B2i32(aN <= 0)
	y = aM
	goto m
n:
	if G != 0 {
		aa = w
		ab = n
		ac = G
		ad = y
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+128)))
	H = bR
	goto o
p:
	Z = 0
	m.StepsLeft = c - 1
	bT = Fn3811(m, b, n, y, w, H, Z, Z)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = w
		q = n
		r = x
		s = H
		t = y
		u = Z
		goto a
	}
	aP = bT
	goto q
r:
	bW = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = bW
	aQ = b + 168
	bX = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aS = bX - aR
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS
	aT = aQ
	aU = aS
	aV = aR
	goto s
u:
	m.StepsLeft = c - 1
	Fn3656(m, b, 321, 8639)
	a = m.M
	c = m.StepsLeft
	aW = 1
	bZ = m.G1
	if bZ == aW {
		p = aa
		q = ab
		r = x
		s = ac
		t = ad
		u = aW
		goto a
	}
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	aY = aX
	goto x
z:
	m.StepsLeft = c - 1
	Fn3657(m, b, 321, 8642)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		p = ae
		q = af
		r = ag
		s = ah
		t = ai
		u = 2
		goto a
	}
	goto A
B:
	aZ = b + 40
	b4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = b4 + 2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = b + 116
	aj = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	a2 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16841017
	a4 = a0 - a3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a2 - a3
	j = aj
	I = d + 16
	J = a4
	K = a2
	z = a1
	goto C
D:
	o = 0
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	e = b
	A = I
	ak = 16804314
	L = d
	al = o
	a5 = o
	a6 = o
	a7 = o
	am = o
X:
	ck = m.G1
	if ck == 2 {
		goto Y
	}
	an = o
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	N = A
	O = a5
	ao = a6
	ap = a7
ab:
	cy = m.G1
	bb = 0
	if base.B2i32(cy == bb)|base.B2i32(an == bb) != 0 {
		goto ac
	}
	bc = N
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	P = e
	aq = bc
	ar = al
	as = am
af:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(an == 1) != 0 {
		goto ag
	}
	bg = P
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
b:
	cT = m.G1
	if cT == 1 {
		p = j
		q = I
		r = J
		s = K
		t = z
		u = 3
		goto a
	}
	goto E
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = cb
	A = cj
	ak = cc
	L = cd
	al = ce
	a5 = cf
	a6 = cg
	a7 = ch
	am = ci
	goto X
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bl
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bk
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	goto b
Y:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	an = cq
	goto Z
aa:
	cs = m.G0
	a8 = cs - 16
	m.G0 = a8
	if A != 0 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cv = *(*int32)(unsafe.Add(a, uint32(e+36)))
	a9 = cu - cv
	ba = e + 116
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(ba)))
	cx = *(*int32)(unsafe.Add(a, uint32(e+148)))
	N = cx
	O = a8
	ao = a9
	ap = cw
	goto ab
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(A+12)))
	a9 = ct
	ba = A + 8
	goto ak
ac:
	m.StepsLeft = c - 1
	cz = Fn1903(m, N)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bh = e
		bi = N
		bj = al
		bk = am
		bl = 0
		goto c
	}
	bc = cz
	goto ad
ae:
	bd = e + 208
	cC = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cC | 512
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	be = e + 212
	cD = *(*int32)(unsafe.Add(a, uint32(be)))
	cE = *(*int32)(unsafe.Add(a, uint32(e+124)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+128)))
	P = cF
	aq = be
	ar = cD
	as = cE
	goto af
ag:
	m.StepsLeft = c - 1
	cH = Fn1015(m, ar, as, ap, ao, P, ak, L)
	a = m.M
	c = m.StepsLeft
	bf = 1
	cI = m.G1
	if cI == bf {
		bh = P
		bi = aq
		bj = ar
		bk = as
		bl = bf
		goto c
	}
	bg = cH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg
	m.G0 = O + 16
	goto b
F:
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = base.B2i32(cV != j)
	goto G
H:
	if Q != 0 {
		at = Q
		au = J
		bm = z
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(b+212)))
	R = cY
	S = d + 16
	T = cX
	goto I
J:
	m.StepsLeft = c - 1
	Fn3778(m, b, R, S, j, T)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = j
		q = R
		r = S
		s = K
		t = T
		u = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = c - 1
	Fn3657(m, b, 321, 7908)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		p = j
		q = at
		r = au
		s = K
		t = bm
		u = 5
		goto a
	}
	goto N
O:
	bp = 0
	goto S
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bn + c5
	goto R
T:
	m.G0 = d + 32
	m.StepsLeft = c
	return bp
}
func Fn3855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a9, ba, bb, bc, bd, y, be, bf, bg, bh, c, av, F, aw, bi int32
	var bj, bk, bl, bm, bn, bo, e, bp, bq, ax, Y, z, br, G, bs, ay int32
	var az, s, o, bt, aA, bu, H, I, bv, aB, bw, bx, p, by, aC, Z int32
	var bz, aD, bA, bB, aE, aF, bC, aG, bD, J, K, bE, bF, bG, q, bH int32
	var L, bI, aa, ab, bJ, bK, ac, bL, aH, bM, N, A, bN, bO, bP, r int32
	var bQ, bR, bS, bT, ad, ae, bU, aI, af, bV, ag, bW, bX, bY, bZ, b0 int32
	var ah, b1, b2, aJ, aK, b3, b4, b5, b6, b7, b8, b9, ai, ca, cb, cc int32
	var O, aj, cd, aL, ce, cf, B, cg, ch, aM, ci, cj, aN, aO, ck, cl int32
	var cm, cn, co, cp, ak, cq, cr, cs, aP, ct, al, cu, t, u, v, cv int32
	var am, cw, cx, cy, cz, cA, aQ, cB, cC, f, aR, cD, cE, cF, cG, cH int32
	var cI, cJ, aS, cK, P, aT, cL, cM, an, ao, cN, aU, cO, cP, aV, Q int32
	var cQ, cR, cS, cT, cU, cV, cW, aW, cX, cY, cZ, R, c0, S, c1, c2 int32
	var c3, c4, C, ap, aX, c5, c6, aY, c7, c8, c9, da, db, aZ, dc, dd int32
	var g, a0, de, df, dg, dh, di, dj, dk, a1, dl, aq, dm, T, dn, do int32
	var ar, U, V, as, dp, a2, W, a3, a4, at, dq, a5, dr, ds, dt, du int32
	var dv, dw, dx, dy, a6, dz, dA, dB, w, dC, a7, n, dD, h, i, j int32
	var k, dE, dF, dG, dH, dI, dJ, D, dK, dL, dM int32
	var dN, d, dO, X, dP, au, x, a8, l float64
	E = 0
	a9 = m.G1
	if a9 == 2 {
		goto m
	}
	c = l0
	av = E
	F = E
	aw = E
	d = float64(0)
n:
	bi = m.G1
	if bi == 2 {
		goto o
	}
	e = E
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	Y = av
	z = aw
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	G = Y
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	s = G
	o = F
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	H = s
	I = o
x:
	bv = m.G1
	aB = 0
	if base.B2i32(bv == aB)|base.B2i32(e == aB) != 0 {
		goto y
	}
	p = H
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	Z = I
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
D:
	bB = m.G1
	if bB == 0 {
		n = c
		goto b
	}
	aE = p
	aF = Z
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	J = aE
	K = aF
G:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	q = J
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	L = K
K:
	bI = m.G1
	if bI == 0 {
		goto L
	}
	ab = L
M:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	ac = ab
h:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	N = q
	A = ac
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	r = N
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
U:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 0 {
		n = c
		goto b
	}
	ad = r
	ae = A
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	af = c
	X = d
Z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	al = af
ab:
	cu = m.G1
	if cu == 0 {
		n = al
		goto b
	}
	t = al
	u = ad
	v = ae
	x = X
f:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	S = t
ad:
	c1 = m.G1
	if c1 == 0 {
		goto ae
	}
af:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	c4 = m.G1
	if c4 == 0 {
		goto ai
	}
	C = S
	ap = u
	aX = v
	a8 = x
aj:
	c5 = m.G1
	if c5 == 0 {
		goto ak
	}
al:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
	a7 = C
an:
	n = a7
b:
	dD = m.G1
	if dD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dN = *(*float64)(unsafe.Add(a, uint32(y)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = be
	av = bh
	F = bf
	aw = bg
	d = dN
	goto n
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = k
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = z
	*(*float64)(unsafe.Add(a, uint32(D)+16)) = l
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	m.StepsLeft = b
	return 0
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto p
q:
	bq = m.G0
	ax = bq - 16
	m.G0 = ax
	Y = base.B2i32(c&1 == 0)
	z = ax
	goto r
s:
	if Y != 0 {
		G = base.B2i32(c == 0)
		goto t
	}
	n = 1 - c&-2
	goto b
u:
	if G != 0 {
		t = c
		u = G
		v = F
		x = d
		goto f
	}
	ay = c & 2
	if ay != 0 {
		t = c
		u = ay
		v = F
		x = d
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	s = az
	o = az&31 - 4
	goto v
w:
	switch o {
	case 0:
		ad = s
		ae = o
		goto X
	default:
		t = c
		u = s
		v = o
		x = d
		goto f
	case 6:
		C = c
		ap = s
		aX = o
		a8 = d
		goto aj
	case 10:
		aE = s
		aF = o
		goto E
	case 11:
	}
	aA = c + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = bu
	I = aA
	goto x
y:
	m.StepsLeft = b - 1
	bw = Fn3855(m, H)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = c
		i = H
		j = I
		l = d
		k = 0
		goto a
	}
	p = bw
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	if p == 0 {
		n = c
		goto b
	}
	aC = p & 3
	if aC != 0 {
		n = c
		goto b
	}
	Z = aC
	goto B
C:
	m.StepsLeft = b - 1
	Fn1499(m, c, p)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		h = c
		i = p
		j = Z
		l = d
		k = aD
		goto a
	}
	goto D
F:
	aG = c + 8
	bD = *(*int32)(unsafe.Add(a, uint32(aG)))
	J = bD
	K = aG
	goto G
H:
	m.StepsLeft = b - 1
	bF = Fn3855(m, J)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = c
		i = J
		j = K
		l = d
		k = 2
		goto a
	}
	q = bF
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	L = base.B2i32(q == 0)
	goto K
L:
	if L != 0 {
		ac = L
		goto h
	}
	aa = q & 3
	if aa != 0 {
		ac = aa
		goto h
	}
	ab = aa
	goto M
N:
	m.StepsLeft = b - 1
	Fn1499(m, c, q)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = c
		i = q
		j = ab
		l = d
		k = 3
		goto a
	}
	goto O
P:
	aH = c + 12
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = bM
	A = aH
	goto Q
R:
	m.StepsLeft = b - 1
	bO = Fn3855(m, N)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = c
		i = N
		j = A
		l = d
		k = 4
		goto a
	}
	r = bO
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	if r == 0 {
		n = c
		goto b
	}
	if r&3 != 0 {
		n = c
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1499(m, c, r)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = c
		i = r
		j = A
		l = d
		k = 5
		goto a
	}
	goto W
Y:
	aI = c + 8
	dO = *(*float64)(unsafe.Add(a, uint32(aI)))
	af = aI
	X = base.F64_neg(dO)
	goto Z
aa:
	ag = 0
	bW = m.G1
	if bW == 2 {
		goto ap
	}
	au = X
	aJ = ag
	aK = ag
aq:
	b3 = m.G1
	if b3 == 2 {
		goto ar
	}
	ai = ag
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	O = aJ
	aj = aK
au:
	cd = m.G1
	aL = 0
	if base.B2i32(cd == aL)|base.B2i32(ai == aL) != 0 {
		goto av
	}
	B = O
aw:
	cg = m.G1
	if cg == 0 {
		goto ax
	}
ay:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ai == 1) != 0 {
		goto az
	}
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ct = m.G1
	if ct == 1 {
		h = af
		i = ad
		j = ae
		l = X
		k = 6
		goto a
	}
	al = aP
	goto ab
ap:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b0)))
	dP = *(*float64)(unsafe.Add(a, uint32(ah)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	au = dP
	aJ = b2
	aK = b1
	goto aq
j:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aO
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*float64)(unsafe.Add(a, uint32(ak))) = au
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	aP = 0
	goto i
ar:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ai = b9
	goto as
at:
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	O = cc
	aj = cb
	goto au
av:
	m.StepsLeft = b - 1
	ce = Fn1440(m, O, aj, 4, 16)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aN = O
		aO = 0
		goto j
	}
	B = ce
	goto aw
ax:
	*(*float64)(unsafe.Add(a, uint32(B+8))) = au
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4765(m, B)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aN = B
		aO = aM
		goto j
	}
	goto aA
aB:
	aP = B
	goto i
ac:
	am = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	f = t
	aR = am
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	aS = am
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	P = aR
	aT = am
aH:
	cL = m.G1
	if cL == 0 {
		goto aI
	}
	ao = P
aJ:
	cN = m.G1
	aU = 0
	if base.B2i32(cN == aU)|base.B2i32(aS == aU) != 0 {
		goto aK
	}
	aV = ao
aL:
	Q = aV
g:
	cQ = m.G1
	if cQ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		h = t
		i = u
		j = v
		l = x
		k = 7
		goto a
	}
	S = R
	goto ad
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	f = cB
	aR = cC
	goto aD
aN:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ao
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	R = 0
	goto d
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aS = cJ
	goto aF
aG:
	if f == 2 {
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	P = 16823582
	aT = base.B2i32(f&254 == 14)
	goto aH
aO:
	R = 16824280
	goto d
aP:
	R = 16811085
	goto d
aI:
	if aT != 0 {
		Q = P
		goto g
	}
	if f == 0 {
		goto k
	}
	if f&2 != 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM&31 == 20 {
		Q = P
		goto g
	}
k:
	if f == 6 {
		goto aQ
	}
	an = 16839630
aR:
	switch f {
	case 0, 6:
		Q = an
		goto g
	default:
	}
	ao = an
	goto aJ
aQ:
	an = 16834881
	goto aR
aK:
	m.StepsLeft = b - 1
	cO = Fn4778(m, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aN
	}
	aV = cO
	goto aL
aM:
	R = Q
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1035(m, 16863764, z)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		h = S
		i = u
		j = v
		l = x
		k = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(C))) = ap ^ 8192
	goto al
am:
	aY = 0
	c7 = m.G1
	if c7 == 2 {
		goto aS
	}
	g = C
	a0 = aY
aT:
	de = m.G1
	if de == 2 {
		goto aU
	}
	a1 = aY
aV:
	dl = m.G1
	if dl != 0 {
		goto aW
	}
	aq = base.B2i32(g == 0)
aX:
	dm = m.G1
	if dm == 0 {
		goto aY
	}
	at = aq
aZ:
	dq = m.G1
	a5 = 0
	if base.B2i32(dq == a5)|base.B2i32(a1 == a5) != 0 {
		goto a0
	}
e:
	ds = m.G1
	if ds == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dC = m.G1
	if dC == 1 {
		h = C
		i = ap
		j = aX
		l = a8
		k = 9
		goto a
	}
	a7 = w
	goto an
aS:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g = dc
	a0 = dd
	goto aT
a2:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = g
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = at
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	w = 0
	goto c
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a1 = dk
	goto aV
aW:
	aq = a0
	goto aX
aY:
	if aq != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T&31 != 10 {
		goto e
	}
	if T&16384 != 0 {
		goto a3
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g+12)))
	do = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ar = dn
	U = do
a4:
	if U == 0 {
		goto a5
	}
	V = U
	as = ar + U<<2 - 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if dp != 0 {
		goto a7
	}
	a2 = V - 1
	if a2 != 0 {
		V = a2
		as = as - 4
		goto a6
	}
	w = 1
	goto c
a3:
	ar = g + 8
	U = int32(uint32(T)>>15) & 7
	goto a4
a5:
	w = 1
	goto c
a7:
	if V != 1 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(ar)))
	if T&8192 != 0 {
		goto a8
	}
	if !(1073741824 < uint32(W)) {
		a4 = 1
		w = a4 - W<<(uint(a4)%32)
		goto c
	}
l:
	at = V
	goto aZ
a8:
	if 1073741823 < uint32(W) {
		goto l
	}
	a3 = 1
	w = W<<(uint(a3)%32) | a3
	goto c
a0:
	m.StepsLeft = b - 1
	Fn352(m, g, at)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto a2
	}
	goto e
a1:
	w = g
	goto c
ao:
	m.G0 = z + 16
	m.StepsLeft = b
	return n
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bG, bH, bI, bJ, bK, e, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, i, o, S, ay, az, aA, aB, aC, aD, aE, bV, bW, bX, bY, bZ int32
	var b0, b1, j, b2, b3, k, T, b4, x, aF, aG, aH, U, aI, b5, aJ int32
	var aK, aL, b6, aM, aN, b7, aO, V, d, H, W, h, y, X, Y, b8 int32
	var aP, aQ, b9, ca, cb, cc, cd, aR, ce, cf, p, aS, cg, ch, ci, cj int32
	var ck, cl, cm, I, cn, J, co, cp, cq, z, cr, aT, cs, ct, A, cu int32
	var Z, aa, cv, aU, cw, cx, aV, aW, cy, cz, cA, ab, ac, ad, cB, cC int32
	var cD, cE, cF, cG, aX, cH, cI, cJ, aY, cK, l, cL, cM, cN, cO, cP int32
	var cQ, cR, aZ, cS, cT, c, a0, cU, cV, ae, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, a1, c4, a2, c5, af, c6, a3, c7, c8, c9, da, db, dc, dd int32
	var a4, de, df, dg, a5, a6, dh, K, di, a7, a8, dj, B, ag, C, dk int32
	var a9, dl, dm, L, dn, N, do, ba, bb, D, bc, ah, bd, be, ai, bf int32
	var dp, O, dq, dr, P, ds, dt, du, bg, dv, aj, ak, al, n, dw, dx int32
	var E, dy, q, dz, dA, dB, dC, dD, Q, dE, dF, dG, dH, F, bh, bi int32
	var bj, dI, dJ, dK, dL, dM, dN, dO, bk, dP, dQ, bl, bm, dR, am, an int32
	var dS, bn, bo, bp, bq, dT, dU, ao, br, ap, aq, ar, bs, bt, as, dV int32
	var bu, dW, dX, dY, dZ, d0, d1, d2, d3, R, d4, d5, d6, bv, d7, at int32
	var d8, bw, bx, G, by, au, bz, bA, av, bB, d9, ea, eb, ec, ed, ee int32
	var ef, eg, aw, eh, ei, ej, ek, el, em, en, bC, eo, bD, ep, ax, eq int32
	var bE, er, es, et, eu, ev, ew, ex, bF, ey, ez, eA, eB, eC, eD, eE int32
	var r, s, t, u, v, w, eF, eG, eH, eI, eJ, eK, f, eL, eM, eN int32
	_ = dt
	g = 0
	bG = m.G1
	if bG == 2 {
		goto i
	}
	i = l0
	o = l1
	S = l2
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
	aE = g
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	j = g
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	d = ay
	H = az
	W = aA
	h = aB
	y = aC
	X = aD
	Y = aE
n:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(j == aP) != 0 {
		goto o
	}
	l = W
p:
	cL = m.G1
	if cL == 0 {
		goto q
	}
r:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	K = H
t:
	di = m.G1
	if di == 0 {
		goto u
	}
	B = o
	ag = K
	C = l
v:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	L = ag
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	O = i
z:
	dq = m.G1
	if dq == 0 {
		goto A
	}
	P = O
B:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bg = P
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	aj = bg
	ak = B
	al = L
	n = C
G:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	E = d
I:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	at = al
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
M:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	eE = m.G1
	if eE == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 40
	bK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bL
	o = bU
	S = bM
	ay = bN
	az = bO
	aA = bP
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	goto j
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = w
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 40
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
	j = b1
	goto l
m:
	b3 = m.G0
	k = b3 - 48
	m.G0 = k
	T = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = x + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG | 2
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 10
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aH
	U = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if U == T {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aJ = aI + 32
	aK = aI
	aL = b5
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = base.B2i32(aL != b6)
	if aM == 0 {
		goto S
	}
	aO = aM
	V = T
T:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = V
	d = k
	H = aO
	W = V
	h = x
	y = aG
	X = b4
	Y = aH
	goto n
Q:
	aJ = 32
	aK = g
	aL = 0
	goto R
S:
	aN = aK + 36
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = aN
	V = b7
	goto T
o:
	aQ = 0
	b9 = m.G1
	if b9 == 2 {
		goto U
	}
	p = 6168
	aS = aQ
V:
	cg = m.G1
	if cg == 2 {
		goto W
	}
	I = aQ
X:
	cn = m.G1
	if cn != 0 {
		goto Y
	}
	J = base.B2i32(p < 0)
Z:
	co = m.G1
	if co == 0 {
		goto aa
	}
	z = J
ab:
	cr = m.G1
	aT = 0
	if base.B2i32(cr == aT)|base.B2i32(I == aT) != 0 {
		goto ac
	}
	A = p
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	Z = A
	aa = z
af:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(I == 1) != 0 {
		goto ag
	}
ah:
	cx = m.G1
	if cx == 0 {
		goto ai
	}
	aV = Z
	aW = aa
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(I == 2) != 0 {
		goto ak
	}
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		r = i
		s = o
		t = d
		u = H
		v = W
		w = 0
		goto a
	}
	l = aY
	goto p
U:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	p = ce
	aS = cf
	goto V
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ad
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ac
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 8
	aY = 0
	goto f
W:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	I = cm
	goto X
Y:
	J = aS
	goto Z
aa:
	if J != 0 {
		Z = p
		aa = J
		goto af
	}
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+552)))
	z = cq
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn1430(m, z, p)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ab = p
		ac = z
		ad = 0
		goto b
	}
	A = cs
	goto ad
ae:
	if A == 0 {
		aV = A
		aW = z
		goto aj
	}
	aY = A
	goto f
ag:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ab = Z
		ac = aa
		ad = aU
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ab = aV
		ac = aW
		ad = 2
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	goto r
s:
	cN = m.G1
	if cN == 2 {
		goto an
	}
	c = l
	a0 = 0
ao:
	cU = m.G0
	cV = m.G1
	if cV != 0 {
		goto ap
	}
	ae = cU
aq:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	a1 = 0
as:
	if base.B2i32(cW == 0)|base.B2i32(a1 == 0) != 0 {
		goto at
	}
	a3 = c
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	dh = m.G1
	if dh == a6 {
		r = i
		s = o
		t = d
		u = H
		v = l
		w = a6
		goto a
	}
	K = a5
	goto t
aw:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a5 = 0
	goto g
an:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	c = cS
	a0 = cT
	goto ao
ap:
	ae = a0
	goto aq
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a1 = c3
	goto as
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	switch c4 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	case 3:
		goto az
	}
	m.StepsLeft = b - 1
	Fn5941(m, 16912567, 16864219, 108, 16825460)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c6 = m.G1
	if c6 == 1 {
		goto aw
	}
	a3 = af
	goto au
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 6152
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	m.StepsLeft = b - 1
	Fn6071(m, c)
	a = m.M
	b = m.StepsLeft
	af = -1
	goto c
az:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 2
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	af = c5
	goto c
ay:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = 2
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = a2
	af = a2
	goto c
av:
	m.G0 = ae
	a5 = a3
	goto g
u:
	if K != 0 {
		aj = i
		ak = o
		al = K
		n = l
		goto G
	}
	a7 = h + 12
	a8 = d + 20
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	dj = *(*int32)(unsafe.Add(a, _consts[72]))
	B = dj
	ag = a8
	C = a7
	goto v
w:
	a9 = 2
	m.StepsLeft = b - 1
	dl = Fn5050(m, i, B, a9, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		r = i
		s = B
		t = d
		u = ag
		v = C
		w = a9
		goto a
	}
	L = dl
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	do = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if N == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6053(m, N)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = y
	dp = *(*int32)(unsafe.Add(a, uint32(h+16)))
	O = base.B2i32(dp&(y^-1) == 0)
	goto z
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+552)))
	m.StepsLeft = b - 1
	D = Fn6057(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, N)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto d
	}
	bc = bb + 4
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(ah) < uint32(D) {
		goto aB
	}
	bd = D
aC:
	*(*int32)(unsafe.Add(a, uint32(bc))) = ah - bd
	be = bb + 632
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(ai) < uint32(D) {
		goto aD
	}
	bf = D
aE:
	*(*int32)(unsafe.Add(a, uint32(be))) = ai - bf
	goto d
aB:
	bd = ah
	goto aC
aD:
	bf = ai
	goto aE
A:
	if O != 0 {
		bg = O
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h+28)))
	P = dr
	goto B
C:
	m.StepsLeft = b - 1
	dt = Fn4380(m, P, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = P
		s = B
		t = d
		u = L
		v = C
		w = 3
		goto a
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, _consts[29])) = X
	m.G0 = d + 48
	m.StepsLeft = b
	return L
H:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = dx
	goto I
J:
	q = 0
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	F = E
	bh = q
	bi = q
	bj = q
aG:
	dI = m.G1
	if dI == 2 {
		goto aH
	}
	bk = q
aI:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bm = bl + 16
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = am
	an = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if an == am {
		goto aK
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(an+16)))
	bo = bn
	bp = dS
	bq = bn + 32
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dT == bp {
		goto aM
	}
	ao = am
aN:
	br = *(*int32)(unsafe.Add(a, uint32(bl+20)))
	ap = br
	aq = dR
	ar = ao
	bs = base.B2i32(ao == br)
aO:
	if bs != 0 {
		goto aP
	}
	bt = 1
aQ:
	as = 0
	dV = m.G1
	if base.B2i32(dV == as)|base.B2i32(bk == as) != 0 {
		goto aR
	}
	bu = as
aS:
	if bu != 0 {
		goto aT
	}
aU:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d7 = m.G1
	if d7 == 1 {
		r = aj
		s = ak
		t = E
		u = al
		v = n
		w = 4
		goto a
	}
	at = bv
	goto K
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	dF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	F = dE
	bh = dF
	bi = dH
	bj = dG
	goto aG
aW:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = F
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aq
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bv = 0
	goto h
aH:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bk = dO
	goto aI
aJ:
	ap = bh
	aq = bi
	ar = bj
	bs = q
	goto aO
aK:
	bo = 0
	bp = q
	bq = 32
	goto aL
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(bo+36)))
	ao = dU
	goto aN
aP:
	bt = dP
	goto aQ
aR:
	bu = bt
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5346(m, F, ap, ar)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aW
	}
	goto aU
aV:
	bv = aq
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = Y
	if n == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	if bw != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = y
	goto M
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+552)))
	m.StepsLeft = b - 1
	G = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto e
	}
	by = bx + 4
	au = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(au) < uint32(G) {
		goto aY
	}
	bz = G
aZ:
	*(*int32)(unsafe.Add(a, uint32(by))) = au - bz
	bA = bx + 632
	av = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(av) < uint32(G) {
		goto a0
	}
	bB = G
a1:
	*(*int32)(unsafe.Add(a, uint32(bA))) = av - bB
	goto e
aY:
	bz = au
	goto aZ
a0:
	bB = av
	goto a1
N:
	ea = m.G1
	if ea == 2 {
		goto a2
	}
	aw = h
a3:
	eh = m.G1
	if eh == 2 {
		goto a4
	}
	bC = 0
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	ax = aw
a7:
	eq = m.G1
	bE = 0
	if base.B2i32(eq == bE)|base.B2i32(bC == bE) != 0 {
		goto a8
	}
a9:
	es = m.G1
	if es == 0 {
		goto ba
	}
bb:
	eD = m.G1
	if eD == 1 {
		r = aj
		s = ak
		t = E
		u = at
		v = n
		w = 5
		goto a
	}
	goto O
a2:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aw = eg
	goto a3
bc:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + bF
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ax
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bF
	goto bb
a4:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bC = en
	goto a5
a6:
	bD = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(bD+16))) = at
	ep = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	ax = ep
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5859(m, ax)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, f, i, C, aK, V, W, X, Y int32
	var Z, aL, aa, ab, ac, ad, ae, af, ag, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, aM, bN, bO, E, ah, bP, aN, bQ, bR, p, bS, bT, aO, aP int32
	var q, F, G, H, I, J, r, s, t, u, v, w, x, bU, bV, K int32
	var bW, aQ, ai, aR, aS, bX, aT, bY, aU, aV, aW, h, j, n, k, g int32
	var aX, l, aj, bZ, b0, L, b1, N, b2, b3, b4, O, P, b5, b6, aY int32
	var b7, y, b8, aZ, ak, a0, a1, a2, a3, al, b9, a4, Q, a5, a6, a7 int32
	var a8, ca, R, S, T, z, cb, a9, ba, am, A, an, cc, bb, ao, ap int32
	var aq, ar, bc, as, at, au, cd, B, ce, cf, cg, U, ch, av, bd, ci int32
	var be, bf, bg, cj, bh, ck, cl, bi, o, cm, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	e = 0
	bj = m.G1
	if bj == 2 {
		goto e
	}
	f = l0
	i = l1
	C = l2
	aK = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aL = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
f:
	bF = m.G1
	if bF == 2 {
		goto g
	}
	D = e
h:
	bM = m.G1
	if bM == 0 {
		goto i
	}
	E = aK
	ah = aL
j:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(D == aN) != 0 {
		goto k
	}
	p = E
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	aP = W
	q = Z
	F = aa
	G = ab
	H = ac
	I = ad
n:
	J = p
	r = V
	s = aP
	t = X
	u = Y
	v = ae
	w = af
	x = ag
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto o
	}
	K = J
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	aU = K
	aV = r
	aW = s
	h = u
	j = v
	n = w
	k = x
r:
	g = aU
	aX = aV
	l = aW
	aj = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	L = aX
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	O = L
	P = aj
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(D == 1) != 0 {
		goto x
	}
	y = O
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	a1 = y
	a2 = P
A:
	a3 = a1
	al = a2
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	a6 = g
	a7 = a3
	a8 = l
D:
	ca = m.G1
	if ca == 0 {
		o = h
		goto a
	}
	R = a6
	S = a7
	T = a8
	z = al
d:
	cb = m.G1
	if z != 0 {
		goto E
	}
	a9 = 1
F:
	if a9 == 0 {
		J = R
		r = S
		s = T
		t = z
		u = h
		v = j
		w = n
		x = k
		goto b
	}
	ba = R
	am = S
	A = T
	an = z
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	ao = ba
	ap = am
	aq = A
	ar = an
	bc = h
	as = j
	at = n
	au = k
I:
	cd = m.G1
	if cd != 0 {
		goto J
	}
	B = 0
K:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(D == 2) != 0 {
		goto L
	}
	U = ao
M:
	ch = m.G1
	if ch == 0 {
		goto N
	}
	bd = aq
O:
	ci = m.G1
	if ci != 0 {
		goto P
	}
	be = U - 2
Q:
	bf = be
	bg = B
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	bi = bg
T:
	o = bi
a:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bo
	i = bE
	C = bp
	aK = bq
	V = bs
	W = br
	X = bt
	Y = bu
	Z = bv
	aL = bw
	aa = bx
	ab = by
	ac = bz
	ad = bA
	ae = bB
	af = bC
	ag = bD
	goto f
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aJ
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aI
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 68
	m.StepsLeft = b
	return 0
g:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	D = bL
	goto h
i:
	aM = f + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	E = bO
	ah = aM
	goto j
k:
	m.StepsLeft = b - 1
	bQ = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aw = E
		ax = V
		ay = W
		az = X
		aA = Y
		aB = Z
		aC = aa
		aD = ab
		aE = ac
		aF = ad
		aG = ae
		aH = af
		aI = ag
		aJ = 0
		goto c
	}
	p = bQ
	goto l
m:
	bT = base.B2i32(p == -1)
	if p == -1 {
		goto V
	}
	aO = p
W:
	aP = bT
	q = aO
	F = f + 16
	G = f + 24
	H = f + 20
	I = f + 28
	goto n
V:
	aO = 0
	goto W
o:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	K = bV
	goto p
q:
	if K != 0 {
		ao = K
		ap = r
		aq = s
		ar = t
		bc = u
		as = v
		at = w
		au = x
		goto I
	}
	aQ = 0
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aR) <= uint32(ai) {
		o = aQ
		goto a
	}
	aS = f + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = ai * 12
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = aT + bY
	aV = aT
	aW = ai
	h = aQ
	j = aR
	n = aS
	k = bX
	goto r
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = base.B2i32(q != b0)
	goto u
v:
	if L != 0 {
		a3 = L
		al = aj
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b2 = base.B2i32(N == i)
	if N == i {
		ba = g
		am = N
		A = l
		an = b2
		goto G
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	O = N
	P = b4
	goto w
x:
	m.StepsLeft = b - 1
	b6 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, i, O)
	a = m.M
	b = m.StepsLeft
	aY = 1
	b7 = m.G1
	if b7 == aY {
		aw = g
		ax = O
		ay = l
		az = P
		aA = h
		aB = q
		aC = F
		aD = G
		aE = H
		aF = I
		aG = j
		aH = n
		aI = k
		aJ = aY
		goto c
	}
	y = b6
	goto y
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(k != aZ)
	if k != aZ {
		R = g
		S = y
		T = l
		z = ak
		goto d
	}
	a0 = base.B2i32(y == 0)
	if y == 0 {
		R = g
		S = a0
		T = l
		z = ak
		goto d
	}
	a1 = a0
	a2 = ak
	goto A
C:
	a4 = g + 12
	Q = l + 1
	a5 = base.B2i32(j != Q)
	if j != Q {
		g = a4
		aX = a5
		l = Q
		aj = al
		goto s
	}
	a6 = a4
	a7 = a5
	a8 = Q
	goto D
E:
	a9 = cb
	goto F
H:
	bb = A + 2
	switch bb {
	case 0:
		J = bb
		r = am
		s = A
		t = an
		u = h
		v = j
		w = n
		x = k
		goto b
	case 1:
		o = h
		goto a
	default:
		bf = A
		bg = h
		goto R
	}
J:
	B = bc
	goto K
L:
	m.StepsLeft = b - 1
	cf = Fn3945(m, f, q, i)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aw = ao
		ax = ap
		ay = aq
		az = ar
		aA = B
		aB = q
		aC = F
		aD = G
		aE = H
		aF = I
		aG = as
		aH = at
		aI = au
		aJ = 2
		goto c
	}
	U = cf
	goto M
N:
	av = U + 2
	switch av {
	case 0:
		J = U
		r = ap
		s = av
		t = ar
		u = B
		v = as
		w = at
		x = au
		goto b
	case 1:
		o = B
		goto a
	default:
	}
	bd = av
	goto O
P:
	be = bd
	goto Q
S:
	bh = 1
	if C == 0 {
		o = bh
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+bf*12+8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	bi = bh
	goto T
U:
	m.StepsLeft = b
	return o
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, f, i, C, aK, V, W, X, Y int32
	var Z, aL, aa, ab, ac, ad, ae, af, ag, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, aM, bN, bO, E, ah, bP, aN, bQ, bR, p, bS, bT, aO, aP int32
	var q, F, G, H, I, J, r, s, t, u, v, w, x, bU, bV, K int32
	var bW, aQ, ai, aR, aS, bX, aT, bY, aU, aV, aW, h, j, n, k, g int32
	var aX, l, aj, bZ, b0, L, b1, N, b2, b3, b4, O, P, b5, b6, aY int32
	var b7, y, b8, aZ, ak, a0, a1, a2, a3, al, b9, a4, Q, a5, a6, a7 int32
	var a8, ca, R, S, T, z, cb, a9, ba, am, A, an, cc, bb, ao, ap int32
	var aq, ar, bc, as, at, au, cd, B, ce, cf, cg, U, ch, av, bd, ci int32
	var be, bf, bg, cj, bh, ck, cl, bi, o, cm, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	e = 0
	bj = m.G1
	if bj == 2 {
		goto e
	}
	f = l0
	i = l1
	C = l2
	aK = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aL = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
f:
	bF = m.G1
	if bF == 2 {
		goto g
	}
	D = e
h:
	bM = m.G1
	if bM == 0 {
		goto i
	}
	E = aK
	ah = aL
j:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(D == aN) != 0 {
		goto k
	}
	p = E
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	aP = W
	q = Z
	F = aa
	G = ab
	H = ac
	I = ad
n:
	J = p
	r = V
	s = aP
	t = X
	u = Y
	v = ae
	w = af
	x = ag
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto o
	}
	K = J
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	aU = K
	aV = r
	aW = s
	h = u
	j = v
	n = w
	k = x
r:
	g = aU
	aX = aV
	l = aW
	aj = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	L = aX
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	O = L
	P = aj
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(D == 1) != 0 {
		goto x
	}
	y = O
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	a1 = y
	a2 = P
A:
	a3 = a1
	al = a2
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	a6 = g
	a7 = a3
	a8 = l
D:
	ca = m.G1
	if ca == 0 {
		o = h
		goto a
	}
	R = a6
	S = a7
	T = a8
	z = al
d:
	cb = m.G1
	if z != 0 {
		goto E
	}
	a9 = 1
F:
	if a9 == 0 {
		J = R
		r = S
		s = T
		t = z
		u = h
		v = j
		w = n
		x = k
		goto b
	}
	ba = R
	am = S
	A = T
	an = z
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	ao = ba
	ap = am
	aq = A
	ar = an
	bc = h
	as = j
	at = n
	au = k
I:
	cd = m.G1
	if cd != 0 {
		goto J
	}
	B = 0
K:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(D == 2) != 0 {
		goto L
	}
	U = ao
M:
	ch = m.G1
	if ch == 0 {
		goto N
	}
	bd = aq
O:
	ci = m.G1
	if ci != 0 {
		goto P
	}
	be = U - 2
Q:
	bf = be
	bg = B
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	bi = bg
T:
	o = bi
a:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bo
	i = bE
	C = bp
	aK = bq
	V = bs
	W = br
	X = bt
	Y = bu
	Z = bv
	aL = bw
	aa = bx
	ab = by
	ac = bz
	ad = bA
	ae = bB
	af = bC
	ag = bD
	goto f
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aJ
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aI
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 68
	m.StepsLeft = b
	return 0
g:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	D = bL
	goto h
i:
	aM = f + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	E = bO
	ah = aM
	goto j
k:
	m.StepsLeft = b - 1
	bQ = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aw = E
		ax = V
		ay = W
		az = X
		aA = Y
		aB = Z
		aC = aa
		aD = ab
		aE = ac
		aF = ad
		aG = ae
		aH = af
		aI = ag
		aJ = 0
		goto c
	}
	p = bQ
	goto l
m:
	bT = base.B2i32(p == -1)
	if p == -1 {
		goto V
	}
	aO = p
W:
	aP = bT
	q = aO
	F = f + 16
	G = f + 24
	H = f + 20
	I = f + 28
	goto n
V:
	aO = 0
	goto W
o:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	K = bV
	goto p
q:
	if K != 0 {
		ao = K
		ap = r
		aq = s
		ar = t
		bc = u
		as = v
		at = w
		au = x
		goto I
	}
	aQ = 0
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aR) <= uint32(ai) {
		o = aQ
		goto a
	}
	aS = f + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = ai * 12
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = aT + bY
	aV = aT
	aW = ai
	h = aQ
	j = aR
	n = aS
	k = bX
	goto r
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = base.B2i32(q != b0)
	goto u
v:
	if L != 0 {
		a3 = L
		al = aj
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b2 = base.B2i32(N == i)
	if N == i {
		ba = g
		am = N
		A = l
		an = b2
		goto G
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	O = N
	P = b4
	goto w
x:
	m.StepsLeft = b - 1
	b6 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, i, O)
	a = m.M
	b = m.StepsLeft
	aY = 1
	b7 = m.G1
	if b7 == aY {
		aw = g
		ax = O
		ay = l
		az = P
		aA = h
		aB = q
		aC = F
		aD = G
		aE = H
		aF = I
		aG = j
		aH = n
		aI = k
		aJ = aY
		goto c
	}
	y = b6
	goto y
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(k != aZ)
	if k != aZ {
		R = g
		S = y
		T = l
		z = ak
		goto d
	}
	a0 = base.B2i32(y == 0)
	if y == 0 {
		R = g
		S = a0
		T = l
		z = ak
		goto d
	}
	a1 = a0
	a2 = ak
	goto A
C:
	a4 = g + 12
	Q = l + 1
	a5 = base.B2i32(j != Q)
	if j != Q {
		g = a4
		aX = a5
		l = Q
		aj = al
		goto s
	}
	a6 = a4
	a7 = a5
	a8 = Q
	goto D
E:
	a9 = cb
	goto F
H:
	bb = A + 2
	switch bb {
	case 0:
		J = bb
		r = am
		s = A
		t = an
		u = h
		v = j
		w = n
		x = k
		goto b
	case 1:
		o = h
		goto a
	default:
		bf = A
		bg = h
		goto R
	}
J:
	B = bc
	goto K
L:
	m.StepsLeft = b - 1
	cf = Fn3945(m, f, q, i)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aw = ao
		ax = ap
		ay = aq
		az = ar
		aA = B
		aB = q
		aC = F
		aD = G
		aE = H
		aF = I
		aG = as
		aH = at
		aI = au
		aJ = 2
		goto c
	}
	U = cf
	goto M
N:
	av = U + 2
	switch av {
	case 0:
		J = U
		r = ap
		s = av
		t = ar
		u = B
		v = as
		w = at
		x = au
		goto b
	case 1:
		o = B
		goto a
	default:
	}
	bd = av
	goto O
P:
	be = bd
	goto Q
S:
	bh = 1
	if C == 0 {
		o = bh
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+bf*12+4)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	bi = bh
	goto T
U:
	m.StepsLeft = b
	return o
}
func Fn4115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, e, f, J int32
	var aa, ab, t, aO, aP, aQ, aR, aS, aT, aU, g, aV, aW, K, w, c int32
	var aX, ac, ad, ae, L, N, aY, af, aZ, a0, O, a1, d, ag, a2, ah int32
	var x, y, a3, ai, aj, z, A, a4, ak, a5, a6, al, a7, am, B, a8 int32
	var an, P, ao, a9, ba, Q, bb, bc, bd, ap, C, D, E, be, bf, bg int32
	var R, bh, bi, aq, ar, j, S, u, bj, F, bk, bl, as, bm, at, au int32
	var G, h, av, aw, bn, bo, bp, ax, H, bq, T, ay, br, bs, k, az int32
	var bt, bu, aA, U, bv, bw, bx, I, by, bz, bA, v, V, W, bB, bC int32
	var bD, bE, X, bF, bG, aB, Y, Z, aC, bH, bI, bJ, l, n, o, p int32
	var q, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = l0
	f = l1
	J = s
	aa = s
	ab = s
	t = s
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	g = s
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = aa
	c = ab
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = w
m:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(g == af) != 0 {
		goto n
	}
	O = e
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	d = O
	ag = N
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	x = J
	y = ag
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	z = x
	A = y
v:
	a4 = m.G1
	if z != 0 {
		goto w
	}
	ak = 1
x:
	if ak != 0 {
		goto y
	}
	B = A
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	C = z
	D = B
	E = t
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	R = C
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	ar = D
F:
	j = R
	S = ar
	u = E
G:
	bj = m.G1
	if bj != 0 {
		goto H
	}
	F = base.B2i32(j == 3145728)
I:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto J
	}
	if F != 0 {
		aA = F
		U = S
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 127
	au = int32(uint32(bm)>>22) & at
	G = au
	h = as
	av = base.B2i32(au != at)
L:
	if av != 0 {
		goto M
	}
	aw = 1
N:
	if aw != 0 {
		goto O
	}
	H = G
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	aA = H
	U = h
K:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	I = aA
S:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	v = I
	V = j
	W = U
b:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	Y = v
	Z = V
	aC = W
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aI
	f = aN
	J = aJ
	aa = aK
	ab = aL
	t = aM
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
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
	g = aU
	goto i
j:
	aW = m.G0
	K = aW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = e
	w = base.B2i32(e == 0)
	c = K
	goto k
l:
	if w != 0 {
		L = w
		goto c
	}
	ac = e & 3
	if ac != 0 {
		L = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = base.B2i32(ad&31 == 5)
	if ad&31 == 5 {
		d = e
		ag = ae
		goto r
	}
	L = ae
c:
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn2845(m, e, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = e
		n = J
		o = N
		p = t
		q = 0
		goto a
	}
	O = aZ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ah & 3145728
	y = ah
	goto t
u:
	if x != 0 {
		j = x
		S = y
		u = t
		goto G
	}
	ai = 127
	aj = int32(uint32(y)>>22) & ai
	z = base.B2i32(aj != ai)
	A = aj
	goto v
w:
	ak = a4
	goto x
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	am = A
ac:
	B = am
	goto z
ab:
	m.StepsLeft = b - 1
	a6 = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	a7 = m.G1
	if a7 == al {
		l = d
		n = z
		o = A
		p = t
		q = al
		goto a
	}
	am = a6
	goto ac
A:
	an = d + 12
	P = 0
	if B < P {
		Q = P
		goto d
	}
	ao = B & 16777215
	a9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a9 <= ao {
		Q = P
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao*12)+uint32(_consts[26])))
	Q = ba
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&32 != 0 {
		goto ad
	}
	ap = an
ae:
	C = ap
	D = Q
	E = bb
	goto B
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = bd
	goto ae
C:
	m.StepsLeft = b - 1
	bf = Fn3992(m, C, E, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = d
		n = C
		o = D
		p = E
		q = 2
		goto a
	}
	R = bf
	goto D
E:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = R | bi&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = aq
	goto F
H:
	F = d
	goto I
J:
	G = F
	h = S
	av = u
	goto L
M:
	aw = bk
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	ax = G
ag:
	H = ax
	goto P
af:
	m.StepsLeft = b - 1
	bo = Fn604(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = G
		n = j
		o = h
		p = u
		q = 3
		goto a
	}
	ax = bo
	goto ag
Q:
	T = 0
	if H < T {
		k = T
		goto e
	}
	ay = H & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[25]))
	if br <= ay {
		k = T
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay*12)+uint32(_consts[26])))
	k = bs
e:
	if j == 1048576 {
		goto ah
	}
	bu = base.B2i32(k != f)
	if k != f {
		v = k
		V = bu
		W = h
		goto b
	}
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
ah:
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bt = base.B2i32(az == 1)
	if az == 1 {
		goto ai
	}
	v = k
	V = bt
	W = h
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	I = bx
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16911288, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		l = I
		n = j
		o = U
		p = u
		q = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bC = *(*int32)(unsafe.Add(a, _consts[52]))
	bD = *(*int32)(unsafe.Add(a, _consts[27]))
	if bD == f {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	X = bE
ak:
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	if bF == v {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = bG
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = c + 16
	Z = bC
	aC = X
	goto X
aj:
	X = 16907015
	goto ak
al:
	aB = 16907015
	goto am
Y:
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16801837, Y)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		l = Y
		n = Z
		o = aC
		p = u
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, r, s, c, ah int32
	var Q, aZ, a0, a1, a2, a3, a4, a5, i, a6, a7, ai, f, a8, aj, a9 int32
	var ba, d, bb, bc, t, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm int32
	var e, ak, al, R, S, bn, bo, bp, bq, br, bs, bt, x, bu, am, y int32
	var z, bv, an, bw, ao, bx, by, g, bz, A, T, B, C, bA, ap, aq int32
	var D, E, bB, ar, bC, bD, as, bE, at, U, bF, bG, au, bH, av, aw int32
	var V, W, bI, bJ, bK, bL, ax, j, bM, ay, X, Y, Z, aa, ab, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV, az, bW, bX, bY, aA, aB, F int32
	var G, bZ, aC, b0, b1, b2, aD, H, b3, ac, aE, b4, b5, I, b6, ad int32
	var h, b7, b8, b9, aF, aG, ca, aH, cb, cc, J, cd, ae, p, aI, aJ int32
	var aK, ce, aL, aM, cf, cg, K, ch, ci, cj, af, ck, L, cl, N, cm int32
	var cn, co, aN, cp, O, cq, cr, cs, ag, ct, cu, cv, cw, cx, cy, aO int32
	var k, l, n, o, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	P = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = l0
	s = l1
	c = l2
	ah = P
	Q = P
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	i = P
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	f = ah
p:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(i == aj) != 0 {
		goto q
	}
	d = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	F = r
	G = s
x:
	bZ = m.G1
	if F != 0 {
		goto y
	}
	aC = 1
z:
	if aC != 0 {
		goto A
	}
	H = G
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ad = F
	h = H
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	K = ad
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	af = K
e:
	ck = m.G1
	if ck != 0 {
		goto J
	}
	L = base.B2i32(uint32(d) < 4194304)
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	N = L
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto c
	}
	aN = N
P:
	cp = m.G1
	if cp != 0 {
		goto Q
	}
	O = f + 12
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	ag = O
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cv = m.G1
	if cv == 0 {
		goto c
	}
f:
	cw = m.G1
	if cw == 0 {
		goto W
	}
c:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aU
	s = aY
	c = aV
	ah = aW
	Q = aX
	goto l
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = o
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	m.StepsLeft = b
	return 0
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	i = a5
	goto n
o:
	a7 = m.G0
	ai = a7 - 16
	m.G0 = ai
	f = ai
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn4259(m, r, s, 8192)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = r
		l = s
		n = Q
		o = 0
		goto a
	}
	d = a9
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	goto t
u:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	e = c
	ak = t
	al = t
	R = t
	S = t
Z:
	bn = m.G1
	if bn == 2 {
		goto aa
	}
	x = t
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	y = ak
	z = al
ad:
	bv = m.G1
	if z != 0 {
		goto ae
	}
	an = 1
af:
	if an == 0 {
		j = y
		goto b
	}
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(x == ao) != 0 {
		goto ag
	}
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	A = y
	T = z
	B = R
	C = S
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	D = A
	E = T
al:
	bB = m.G1
	if E != 0 {
		goto am
	}
	ar = 1
an:
	if ar != 0 {
		goto ao
	}
	U = D
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
	av = U
	aw = E
ar:
	V = av
	W = aw
as:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(x == 2) != 0 {
		goto at
	}
au:
	bK = m.G1
	if bK == 0 {
		goto av
	}
	ax = V
aw:
	j = ax
b:
	bM = m.G1
	ay = 3145728
	if base.B2i32(bM == 0)&base.B2i32(j&ay == ay) != 0 {
		goto ax
	}
g:
	az = 1
	bW = m.G1
	if bW == az {
		k = r
		l = s
		n = d
		o = az
		goto a
	}
	goto v
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bi
	ak = bm
	al = bj
	R = bl
	S = bk
	goto Z
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto g
aa:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	x = bt
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	y = am
	z = base.B2i32(am&1074321408 == 0)
	goto ad
ae:
	an = bv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		X = y
		Y = z
		Z = R
		aa = S
		ab = 0
		goto d
	}
	goto ah
ai:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&8192 == 0 {
		j = g
		goto b
	}
	if g&1073745920 == 0 {
		j = g
		goto b
	}
	if e == 0 {
		j = g
		goto b
	}
	if e&3 != 0 {
		j = g
		goto b
	}
	if g&31 == 27 {
		j = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = g
	T = 1
	B = base.B2i32(uint32(g&532676608) < 12582912)
	C = bz
	goto aj
ak:
	if B != 0 {
		V = A
		W = T
		goto as
	}
	ap = 127
	aq = int32(uint32(A)>>22) & ap
	D = aq
	E = base.B2i32(aq != ap)
	goto al
am:
	ar = bB
	goto an
ao:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(x == 1) != 0 {
		goto ay
	}
	at = D
az:
	U = at
	goto ap
ay:
	m.StepsLeft = b - 1
	bD = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		X = D
		Y = E
		Z = B
		aa = C
		ab = as
		goto d
	}
	at = bD
	goto az
aq:
	m.StepsLeft = b - 1
	bG = Fn611(m, U)
	a = m.M
	b = m.StepsLeft
	au = bG + 12
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	aw = bH
	goto ar
at:
	m.StepsLeft = b - 1
	Fn3975(m, e, C, 0, W)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		X = V
		Y = W
		Z = B
		aa = C
		ab = 2
		goto d
	}
	goto au
av:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bL
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -3145729
	goto g
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 127
	aB = int32(uint32(bY)>>22) & aA
	F = base.B2i32(aB != aA)
	G = aB
	goto x
y:
	aC = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto aA
	}
	aD = G
aB:
	H = aD
	goto B
aA:
	m.StepsLeft = b - 1
	b1 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = F
		l = G
		n = d
		o = 2
		goto a
	}
	aD = b1
	goto aB
C:
	ac = 0
	if H < ac {
		I = ac
		goto h
	}
	aE = H & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b4 <= aE {
		I = ac
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aE*12)+uint32(_consts[26])))
	I = b5
h:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	ad = b6 & 1
	h = I
	goto D
E:
	if ad != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
		*(*int32)(unsafe.Add(a, uint32(f))) = cf
		cg = *(*int32)(unsafe.Add(a, _consts[52]))
		K = cg
		goto F
	}
	if 4194304 <= uint32(d) {
		goto aC
	}
aD:
	aF = d & 1048576
	if aF != 0 {
		af = aF
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = base.B2i32(aG&3145728 != 1048576)
	if aG&3145728 != 1048576 {
		af = ca
		goto e
	}
i:
	aH = c + 12
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cb&32 != 0 {
		goto aE
	}
	J = aH
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = J + cd
	if uint32(ae) <= uint32(J) {
		goto c
	}
	p = J
	aI = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 26 <= uint32((aJ-97)&255) {
		goto aG
	}
	ce = aJ - 32
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ce)
	aL = 1
	aM = p + aL
	if aM != ae {
		p = aM
		aI = aL
		goto j
	}
	goto f
aC:
	b8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if h == b8 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b9 == 1 {
		goto i
	}
	goto aD
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = cc
	goto aF
aG:
	aK = p + 1
	if aK != ae {
		p = aK
		goto j
	}
	if aI == 0 {
		goto c
	}
	goto f
G:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16802348, f)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = K
		l = h
		n = d
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	L = af
	goto K
L:
	if L != 0 {
		aN = L
		goto P
	}
	N = f + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn4260(m, c, c, N, h)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = N
		l = h
		n = d
		o = 4
		goto a
	}
	goto O
Q:
	O = aN
	goto R
S:
	m.StepsLeft = b - 1
	cr = Fn4261(m, c, O, h)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		k = O
		l = h
		n = d
		o = 5
		goto a
	}
	ag = cr
	goto T
U:
	m.StepsLeft = b - 1
	Fn4034(m, c, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		k = ag
		l = h
		n = d
		o = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d | 262144
	goto c
X:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if cy&262144 != 0 {
		goto aH
	}
	aO = 2
aI:
	m.StepsLeft = b
	return aO
aH:
	aO = c
	goto aI
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, r, s, c, ah int32
	var Q, aZ, a0, a1, a2, a3, a4, a5, i, a6, a7, ai, f, a8, aj, a9 int32
	var ba, d, bb, bc, t, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm int32
	var e, ak, al, R, S, bn, bo, bp, bq, br, bs, bt, x, bu, am, y int32
	var z, bv, an, bw, ao, bx, by, g, bz, A, T, B, C, bA, ap, aq int32
	var D, E, bB, ar, bC, bD, as, bE, at, U, bF, bG, au, bH, av, aw int32
	var V, W, bI, bJ, bK, bL, ax, j, bM, ay, X, Y, Z, aa, ab, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV, az, bW, bX, bY, aA, aB, F int32
	var G, bZ, aC, b0, b1, b2, aD, H, b3, ac, aE, b4, b5, I, b6, ad int32
	var h, b7, b8, b9, aF, aG, ca, aH, cb, cc, J, cd, ae, p, aI, aJ int32
	var aK, ce, aL, aM, cf, cg, K, ch, ci, cj, af, ck, L, cl, N, cm int32
	var cn, co, aN, cp, O, cq, cr, cs, ag, ct, cu, cv, cw, cx, cy, aO int32
	var k, l, n, o, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	P = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = l0
	s = l1
	c = l2
	ah = P
	Q = P
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	i = P
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	f = ah
p:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(i == aj) != 0 {
		goto q
	}
	d = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	F = r
	G = s
x:
	bZ = m.G1
	if F != 0 {
		goto y
	}
	aC = 1
z:
	if aC != 0 {
		goto A
	}
	H = G
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ad = F
	h = H
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	K = ad
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	af = K
e:
	ck = m.G1
	if ck != 0 {
		goto J
	}
	L = base.B2i32(uint32(d) < 4194304)
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	N = L
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto c
	}
	aN = N
P:
	cp = m.G1
	if cp != 0 {
		goto Q
	}
	O = f + 12
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	ag = O
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cv = m.G1
	if cv == 0 {
		goto c
	}
f:
	cw = m.G1
	if cw == 0 {
		goto W
	}
c:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aU
	s = aY
	c = aV
	ah = aW
	Q = aX
	goto l
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = o
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	m.StepsLeft = b
	return 0
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	i = a5
	goto n
o:
	a7 = m.G0
	ai = a7 - 16
	m.G0 = ai
	f = ai
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn4259(m, r, s, 16384)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = r
		l = s
		n = Q
		o = 0
		goto a
	}
	d = a9
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	goto t
u:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	e = c
	ak = t
	al = t
	R = t
	S = t
Z:
	bn = m.G1
	if bn == 2 {
		goto aa
	}
	x = t
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	y = ak
	z = al
ad:
	bv = m.G1
	if z != 0 {
		goto ae
	}
	an = 1
af:
	if an == 0 {
		j = y
		goto b
	}
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(x == ao) != 0 {
		goto ag
	}
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	A = y
	T = z
	B = R
	C = S
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	D = A
	E = T
al:
	bB = m.G1
	if E != 0 {
		goto am
	}
	ar = 1
an:
	if ar != 0 {
		goto ao
	}
	U = D
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
	av = U
	aw = E
ar:
	V = av
	W = aw
as:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(x == 2) != 0 {
		goto at
	}
au:
	bK = m.G1
	if bK == 0 {
		goto av
	}
	ax = V
aw:
	j = ax
b:
	bM = m.G1
	ay = 3145728
	if base.B2i32(bM == 0)&base.B2i32(j&ay == ay) != 0 {
		goto ax
	}
g:
	az = 1
	bW = m.G1
	if bW == az {
		k = r
		l = s
		n = d
		o = az
		goto a
	}
	goto v
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bi
	ak = bm
	al = bj
	R = bl
	S = bk
	goto Z
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto g
aa:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	x = bt
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	y = am
	z = base.B2i32(am&1074321408 == 0)
	goto ad
ae:
	an = bv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		X = y
		Y = z
		Z = R
		aa = S
		ab = 0
		goto d
	}
	goto ah
ai:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&8192 == 0 {
		j = g
		goto b
	}
	if g&1073745920 == 0 {
		j = g
		goto b
	}
	if e == 0 {
		j = g
		goto b
	}
	if e&3 != 0 {
		j = g
		goto b
	}
	if g&31 == 27 {
		j = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = g
	T = 1
	B = base.B2i32(uint32(g&532676608) < 12582912)
	C = bz
	goto aj
ak:
	if B != 0 {
		V = A
		W = T
		goto as
	}
	ap = 127
	aq = int32(uint32(A)>>22) & ap
	D = aq
	E = base.B2i32(aq != ap)
	goto al
am:
	ar = bB
	goto an
ao:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(x == 1) != 0 {
		goto ay
	}
	at = D
az:
	U = at
	goto ap
ay:
	m.StepsLeft = b - 1
	bD = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		X = D
		Y = E
		Z = B
		aa = C
		ab = as
		goto d
	}
	at = bD
	goto az
aq:
	m.StepsLeft = b - 1
	bG = Fn611(m, U)
	a = m.M
	b = m.StepsLeft
	au = bG + 12
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	aw = bH
	goto ar
at:
	m.StepsLeft = b - 1
	Fn3975(m, e, C, 0, W)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		X = V
		Y = W
		Z = B
		aa = C
		ab = 2
		goto d
	}
	goto au
av:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bL
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -3145729
	goto g
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 127
	aB = int32(uint32(bY)>>22) & aA
	F = base.B2i32(aB != aA)
	G = aB
	goto x
y:
	aC = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto aA
	}
	aD = G
aB:
	H = aD
	goto B
aA:
	m.StepsLeft = b - 1
	b1 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = F
		l = G
		n = d
		o = 2
		goto a
	}
	aD = b1
	goto aB
C:
	ac = 0
	if H < ac {
		I = ac
		goto h
	}
	aE = H & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b4 <= aE {
		I = ac
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aE*12)+uint32(_consts[26])))
	I = b5
h:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	ad = b6 & 1
	h = I
	goto D
E:
	if ad != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(h+4)))
		*(*int32)(unsafe.Add(a, uint32(f))) = cf
		cg = *(*int32)(unsafe.Add(a, _consts[52]))
		K = cg
		goto F
	}
	if 4194304 <= uint32(d) {
		goto aC
	}
aD:
	aF = d & 1048576
	if aF != 0 {
		af = aF
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = base.B2i32(aG&3145728 != 1048576)
	if aG&3145728 != 1048576 {
		af = ca
		goto e
	}
i:
	aH = c + 12
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cb&32 != 0 {
		goto aE
	}
	J = aH
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = J + cd
	if uint32(ae) <= uint32(J) {
		goto c
	}
	p = J
	aI = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 26 <= uint32((aJ-65)&255) {
		goto aG
	}
	ce = aJ | 32
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ce)
	aL = 1
	aM = p + aL
	if aM != ae {
		p = aM
		aI = aL
		goto j
	}
	goto f
aC:
	b8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if h == b8 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b9 == 1 {
		goto i
	}
	goto aD
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = cc
	goto aF
aG:
	aK = p + 1
	if aK != ae {
		p = aK
		goto j
	}
	if aI == 0 {
		goto c
	}
	goto f
G:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16802348, f)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = K
		l = h
		n = d
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	L = af
	goto K
L:
	if L != 0 {
		aN = L
		goto P
	}
	N = f + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn4260(m, c, c, N, h)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = N
		l = h
		n = d
		o = 4
		goto a
	}
	goto O
Q:
	O = aN
	goto R
S:
	m.StepsLeft = b - 1
	cr = Fn4261(m, c, O, h)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		k = O
		l = h
		n = d
		o = 5
		goto a
	}
	ag = cr
	goto T
U:
	m.StepsLeft = b - 1
	Fn4034(m, c, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		k = ag
		l = h
		n = d
		o = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d | 262144
	goto c
X:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if cy&262144 != 0 {
		goto aH
	}
	aO = 2
aI:
	m.StepsLeft = b
	return aO
aH:
	aO = c
	goto aI
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bE, bF, bG, bH, bI, e, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var i, aD, w, aE, D, x, H, y, z, bS, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, aF, aG, U, ae, b1, aH, af, b2, aI, b3, b4, V, b5 int32
	var ag, aJ, b6, b7, W, b8, I, X, b9, aK, ca, cb, aL, cc, E, cd int32
	var aM, aN, aO, ah, ce, ai, cf, cg, ch, ci, cj, aj, ck, cl, cm, J int32
	var aP, aQ, cn, co, cp, cq, cr, cs, ct, ak, cu, cv, cw, Y, al, cx int32
	var aR, cy, cz, c, cA, cB, cC, aS, cD, cE, aT, aU, am, aV, cF, aW int32
	var aX, aY, aZ, cG, cH, cI, cJ, cK, cL, an, cM, cN, cO, a0, cP, ao int32
	var cQ, A, j, cR, cS, a1, K, L, cT, ap, aq, cU, cV, cW, N, cX int32
	var ar, cY, as, cZ, c0, c1, a2, B, F, c2, a3, c3, a4, a5, c4, at int32
	var a6, a7, a8, a9, ba, C, bb, bc, bd, Z, g, aa, G, c5, be, O int32
	var P, au, c6, c7, c8, Q, c9, bf, bg, bh, bi, bj, bk, bl, bm, R int32
	var S, ab, av, aw, ax, da, bn, db, dc, dd, de, df, dg, dh, di, T int32
	var dj, dk, dl, dm, dn, do, dp, bo, dq, dr, bp, ds, dt, du, dv, dw int32
	var dx, dy, bq, dz, dA, dB, dC, dD, dE, dF, dG, br, bs, dH, ay, dI int32
	var dJ, dK, dL, dM, az, dN, dO, dP, ac, bt, bu, dQ, dR, dS, dT, dU int32
	var dV, dW, aA, dX, dY, dZ, ad, aB, d0, bv, d1, d2, d, d3, d4, d5 int32
	var bw, d6, d7, bx, d8, by, bz, bA, d9, ea, eb, ec, ed, ee, aC, ef int32
	var eg, eh, bB, ei, bC, bD, ej, k, l, n, o, p, q, r, s, t int32
	var u, ek, el, em, en, eo, ep, h, eq, er, es int32
	v = 0
	bE = m.G1
	if bE == 2 {
		goto i
	}
	i = l0
	aD = l1
	w = l2
	aE = v
	D = v
	x = v
	H = v
	y = v
	z = v
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	f = v
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	U = aD
	ae = aE
n:
	b1 = m.G1
	if U != 0 {
		goto o
	}
	aH = 1
p:
	af = 0
	b2 = m.G1
	if base.B2i32(b2 == af)|base.B2i32(f == af) != 0 {
		goto q
	}
	aI = af
r:
	if aI != 0 {
		goto s
	}
	V = ae
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	I = U
	X = V
v:
	b9 = m.G1
	if I != 0 {
		goto w
	}
	aK = 1
x:
	if aK != 0 {
		goto y
	}
	A = i
	j = X
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	K = I
	L = H
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	aq = D
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	N = aq
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
H:
	ar = N
I:
	cY = m.G1
	if cY != 0 {
		goto J
	}
	as = 0
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a2 = ar
M:
	B = a2
	F = as
b:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	a7 = A
	a8 = K
	a9 = w
	ba = j
	C = y
	bb = z
O:
	bc = a7
	bd = a8
	Z = a9
	g = ba
	aa = x
	G = bb
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	O = bc
	P = bd
	au = Z
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	Q = aa
T:
	c9 = m.G1
	if c9 == 0 {
		goto U
	}
	bj = au
	bk = g
	bl = Q
	bm = G
V:
	R = O
	S = P
	ab = bj
	av = bk
	aw = bl
	ax = bm
W:
	da = m.G1
	if F != 0 {
		goto X
	}
	bn = 1
Y:
	if bn != 0 {
		goto Z
	}
aa:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto ab
	}
	br = base.B2i32(uint32(R) < 1073741824)
ac:
	if br != 0 {
		goto ad
	}
	bs = 1
ae:
	if bs != 0 {
		goto af
	}
	bD = S
ag:
	ej = m.G1
	if ej == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bJ
	aD = bR
	w = bK
	aE = bL
	D = bM
	x = bO
	H = bN
	y = bP
	z = bQ
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = u
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 36
	m.StepsLeft = b
	return 0
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	f = bY
	goto l
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = 127
	aG = int32(uint32(b0)>>22) & aF
	U = base.B2i32(aG != aF)
	ae = aG
	goto n
o:
	aH = b1
	goto p
q:
	aI = aH
	goto r
s:
	m.StepsLeft = b - 1
	b3 = Fn604(m, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = i
		l = U
		n = w
		o = ae
		p = D
		q = x
		r = H
		s = y
		t = z
		u = 0
		goto a
	}
	V = b3
	goto t
u:
	ag = 0
	if V < ag {
		W = ag
		goto c
	}
	aJ = V & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b6 <= aJ {
		W = ag
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ*12)+uint32(_consts[26])))
	W = b7
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(W+72)))
	I = b8 & 1
	X = W
	goto v
w:
	aK = b9
	goto x
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	E = X
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	ah = i
al:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 2) != 0 {
		goto am
	}
	ao = ah
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	A = ao
	j = E
	goto z
ai:
	m.StepsLeft = b - 1
	cb = Fn4045(m, i, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cc = m.G1
	if cc == aL {
		k = i
		l = I
		n = w
		o = X
		p = D
		q = x
		r = H
		s = y
		t = z
		u = aL
		goto a
	}
	E = cb
	goto aj
ak:
	aM = 0
	aN = base.B2i32(E+1073741824 < aM)
	if aN != aM {
		ah = aN
		goto al
	}
	aO = 1
	m.StepsLeft = b
	return E<<(uint(aO)%32) | aO
am:
	ai = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	J = E
	aP = ai
	aQ = ai
aq:
	cn = m.G1
	if cn == 2 {
		goto ar
	}
	ak = ai
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	Y = aP
	al = aQ
au:
	cx = m.G1
	aR = 0
	if base.B2i32(cx == aR)|base.B2i32(ak == aR) != 0 {
		goto av
	}
	c = Y
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
ay:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ak == 1) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		k = ah
		l = I
		n = w
		o = E
		p = D
		q = x
		r = H
		s = y
		t = z
		u = 2
		goto a
	}
	ao = a0
	goto an
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J = ck
	aP = cm
	aQ = cl
	goto aq
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	a0 = 0
	goto d
ar:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ak = ct
	goto as
at:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = cw
	al = cv
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn1440(m, Y, al, 10, 20)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aY = Y
		aZ = 0
		goto e
	}
	c = cy
	goto aw
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB&-253953 | 57344
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cD = m.G1
	if cD == aS {
		aY = c
		aZ = aS
		goto e
	}
	goto aA
aB:
	aT = J >> 31
	aU = aT ^ J - aT
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&16384 != 0 {
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aU
	aW = am
	aX = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aX
	if J < 0 {
		goto aE
	}
aF:
	a0 = c
	goto d
aC:
	aV = am&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	aW = aV
	aX = aU
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW & -8193
	goto aF
ao:
	m.StepsLeft = b
	return ao
A:
	if j == 0 {
		goto aG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j+68)))
	a1 = cS & 16777215
aH:
	K = base.B2i32(a1 != 1)
	L = 1
	goto B
aG:
	a1 = 0
	goto aH
C:
	if K != 0 {
		ar = D
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, _consts[74]))
	if ap != 0 {
		B = ap
		F = L
		goto b
	}
	aq = ap
	goto D
E:
	m.StepsLeft = b - 1
	cV = Fn4283(m, j)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = A
		l = K
		n = w
		o = j
		p = aq
		q = x
		r = L
		s = y
		t = z
		u = 3
		goto a
	}
	N = cV
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	if N != 0 {
		B = N
		F = L
		goto b
	}
	goto H
J:
	as = L
	goto K
L:
	m.StepsLeft = b - 1
	c0 = Fn4283(m, j)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = A
		l = K
		n = w
		o = j
		p = ar
		q = x
		r = as
		s = y
		t = z
		u = 4
		goto a
	}
	a2 = c0
	goto M
N:
	a3 = A + 12
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	a4 = 0
	a5 = base.B2i32(c3&32 == a4)
	if a5 == a4 {
		goto aI
	}
	at = a3
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a7 = a6
	a8 = a5
	a9 = 1
	ba = at
	C = at + a6
	bb = 0
	goto O
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	at = c4
	goto aJ
Q:
	be = base.B2i32(uint32(C) <= uint32(g))
	if uint32(C) <= uint32(g) {
		R = G
		S = Z
		ab = be
		av = g
		aw = aa
		ax = G
		goto W
	}
	O = G
	P = Z
	au = be
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn3557(m, B, g, C, g, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = O
		l = P
		n = au
		o = g
		p = B
		q = aa
		r = F
		s = C
		t = G
		u = 5
		goto a
	}
	Q = c7
	goto T
U:
	bf = g + Q
	bg = P + 2
	bh = O + 1
	bi = base.B2i32(0 < Q)
	if 0 < Q {
		bc = O
		bd = P
		Z = bg
		g = bf
		aa = bi
		G = bh
		goto P
	}
	bj = bg
	bk = bf
	bl = bi
	bm = bh
	goto V
X:
	bn = da
	goto Y
Z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 6) != 0 {
		goto aK
	}
aL:
	goto aa
aK:
	dc = m.G1
	if dc == 2 {
		goto aM
	}
	T = B
aN:
	dj = m.G1
	if dj == 2 {
		goto aO
	}
	bo = 0
aP:
	dq = m.G1
	if dq|T != 0 {
		goto aQ
	}
f:
	dE = m.G1
	if dE == 1 {
		k = R
		l = S
		n = ab
		o = av
		p = B
		q = aw
		r = F
		s = C
		t = ax
		u = 6
		goto a
	}
	goto aL
aM:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	T = di
	goto aN
aR:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bq
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = T
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bq
	goto f
aO:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bo = dp
	goto aP
aQ:
	dr = m.G1
	bp = 0
	if base.B2i32(dr == bp)|base.B2i32(bo == bp) != 0 {
		goto aS
	}
aT:
	dt = m.G1
	if dt == 0 {
		goto aU
	}
aV:
	goto f
aS:
	m.StepsLeft = b - 1
	Fn3489(m, T)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aR
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6053(m, T)
	a = m.M
	b = m.StepsLeft
	goto aV
ab:
	br = ab
	goto ac
ad:
	bs = dF
	goto ae
af:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 7) != 0 {
		goto aW
	}
	bC = S
aX:
	bD = bC
	goto ag
aW:
	ay = 0
	dI = m.G1
	if dI == 2 {
		goto aY
	}
	ac = R
	bt = ay
	bu = ay
aZ:
	dQ = m.G1
	if dQ == 2 {
		goto a0
	}
	aA = ay
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
	ad = bt
	aB = bu
a3:
	d0 = m.G1
	bv = 0
	if base.B2i32(d0 == bv)|base.B2i32(aA == bv) != 0 {
		goto a4
	}
	d = ad
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
a7:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aA == 1) != 0 {
		goto a8
	}
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ei = m.G1
	if ei == 1 {
		k = R
		l = S
		n = ab
		o = av
		p = B
		q = aw
		r = F
		s = C
		t = ax
		u = 7
		goto a
	}
	bC = bB
	goto aX
aY:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	dO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ac = dN
	bt = dP
	bu = dO
	goto aZ
h:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bA
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bB = 0
	goto g
a0:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aA = dW
	goto a1
a2:
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = dZ
	aB = dY
	goto a3
a4:
	m.StepsLeft = b - 1
	d1 = Fn1440(m, ad, aB, 10, 20)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bz = ad
		bA = 0
		goto h
	}
	d = d1
	goto a5
a6:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = d4&-253953 | 57344
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d6 = m.G1
	if d6 == bw {
		bz = d
		bA = bw
		goto h
	}
	goto a9
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&16384 != 0 {
		goto bb
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ac
	by = 1
bc:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = by
	bB = d
	goto g
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&-229377 | 32768
	by = ac
	goto bc
ah:
	m.StepsLeft = b
	return bD
}
func Fn4562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, k, B, C, l int32
	var D, a0, a1, a2, a3, a4, a5, a6, s, a7, ab, a8, a9, ba, bb, bc int32
	var bd, be, t, bf, bg, bh, bi, bj, bk, bl, bm, ac, bn, bo, ad, bp int32
	var bq, br, bs, bt, bu, ae, bv, bw, bx, by, bz, af, bA, f, bB, u int32
	var bC, ag, bD, bE, ah, d, e, bF, ai, bG, bH, bI, bJ, bK, aj, bL int32
	var bM, v, ak, bN, w, bO, bP, bQ, bR, bS, bT, bU, bV, al, bW, bX int32
	var E, bY, am, bZ, b0, F, b1, b2, b3, b4, b5, b6, an, b7, b8, b9 int32
	var ao, ap, ca, x, cb, cc, cd, aq, ar, ce, g, as, at, au, G, H int32
	var I, av, n, o, aw, ax, ay, J, K, L, az, aA, aB, aC, cf, aD int32
	var cg, p, N, O, P, aE, y, Q, aF, ch, ci, cj, R, ck, h, q int32
	var S, T, cl, U, aG, aH, z, A, aI, cm, aJ, aK, aL, aM, aN, V int32
	var aO, aP, c, cn, W, X, Y, Z, aa, co, cp, cq, cr, cs, ct, r int32
	var cu, cv, cw int32
	i = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	k = l0
	B = i
	C = i
	l = i
	D = i
l:
	a0 = m.G1
	if a0 == 2 {
		goto m
	}
	s = i
n:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(s == ab) != 0 {
		goto o
	}
	f = B
p:
	bB = m.G1
	if bB != 0 {
		goto q
	}
	u = base.B2i32(f == 2)
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	d = k
	e = u
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	x = l
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	y = d
	Q = e
	aF = x
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
	R = y
z:
	ck = m.G1
	if ck == 0 {
		c = R
		goto a
	}
	h = R
	q = f
	S = Q
	T = D
d:
	cl = m.G1
	if cl != 0 {
		goto A
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if uint32(U-58) < 4294967286 {
		c = h
		goto a
	}
	if 53 < U {
		c = h
		goto a
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	if uint32(aG-58) < 4294967286 {
		c = h
		goto a
	}
	aH = T + (U*10+aG)*60 - 1900800
B:
	z = h
	A = S
	aI = aH
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	c = z
a:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aV
	B = aZ
	C = aW
	l = aX
	D = aY
	goto l
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	m.StepsLeft = b
	return 0
m:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = a6
	goto n
o:
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	t = k
G:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto H
	}
	ac = 0
I:
	if base.B2i32(bf == 0)|base.B2i32(ac == 0) != 0 {
		goto J
	}
	ad = t
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		W = k
		X = B
		Y = C
		Z = l
		aa = 0
		goto b
	}
	f = af
	goto p
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	t = be
	goto G
M:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + ae
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = t
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ae
	af = 0
	goto e
H:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = bm
	goto I
J:
	m.StepsLeft = b - 1
	bn = Fn2847(m, t, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto M
	}
	ad = bn
	goto K
L:
	af = ad
	goto e
q:
	u = C
	goto r
s:
	if u != 0 {
		y = k
		Q = u
		aF = l
		goto x
	}
	ag = f + 12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bD&32 != 0 {
		goto N
	}
	ah = ag
O:
	d = 2
	e = ah
	goto t
N:
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bE
	goto O
u:
	ai = 0
	bG = m.G1
	if bG == 2 {
		goto P
	}
	v = f
	ak = ai
Q:
	bN = m.G1
	if bN != 0 {
		goto R
	}
	w = 0
S:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto T
	}
	al = ai
U:
	if base.B2i32(bO == 0)|base.B2i32(al == 0) != 0 {
		goto V
	}
	E = v
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	ca = m.G1
	if ca == ap {
		W = d
		X = f
		Y = e
		Z = l
		aa = ap
		goto b
	}
	x = ao
	goto v
Y:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = w
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	ao = 0
	goto f
P:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	bM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v = bL
	ak = bM
	goto Q
R:
	w = ak
	goto S
T:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn604(m, v)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto Y
	}
	E = bW
	goto W
X:
	if E < 0 {
		F = w
		goto g
	}
	am = E & 16777215
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if bZ <= am {
		F = w
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(am*12)+uint32(_consts[26])))
	F = b0
g:
	ao = F
	goto f
w:
	cc = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cc != 1 {
		c = d
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	if cd&1 != 0 {
		c = d
		goto a
	}
	aq = 0
	ar = 3
	ce = *(*int32)(unsafe.Add(a, uint32(f+8)))
	switch ce - 1 {
	case 0:
		goto Z
	default:
		c = d
		goto a
	case 2:
		goto aa
	case 4:
		p = aq
		N = ar
		goto c
	case 5:
		aD = aq
		goto h
	case 6:
		goto ab
	case 8:
		goto ac
	}
i:
	z = d
	A = e
	aI = -1900800
	goto C
c:
	O = e + N
	if p != 0 {
		goto ad
	}
	if O != 0 {
		h = d
		q = O
		S = e
		T = -31680
		goto d
	}
	goto i
ab:
	p = e + 5
	N = ar
	goto c
h:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if cg == 58 {
		p = aD
		N = 4
		goto c
	}
	c = d
	goto a
ac:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if cf != 58 {
		c = d
		goto a
	}
	aD = e + 7
	goto h
aa:
	H = 16883466
	I = e
	av = 3
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if o != 0 {
		goto af
	}
	aw = 0
ag:
	if aw == 0 {
		goto ah
	}
	if uint32((n-65)&255) < 26 {
		goto ai
	}
	J = n
aj:
	if uint32((o-65)&255) < 26 {
		goto ak
	}
	K = o
al:
	if J == K&255 {
		goto am
	}
	if base.I32_extend8_s(K) < base.I32_extend8_s(J) {
		goto an
	}
	aA = -1
ao:
	aB = aA
ap:
	aC = aB
aq:
	if aC != 0 {
		goto i
	}
	m.StepsLeft = b
	return 10
Z:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 90 {
		goto ar
	}
	as = g - 65
	if uint32(as&255) <= 8 {
		G = g + -64
		goto j
	}
	at = 2
	au = 255
	if uint32((g-75)&au) <= uint32(at) {
		G = as & au
		goto j
	}
	if 11 < uint32((g-78)&255) {
		c = at
		goto a
	}
	G = base.I32_extend8_s(77 - g)
j:
	m.StepsLeft = b
	return G*7200 | 1
ar:
	m.StepsLeft = b
	return 10
af:
	aw = n
	goto ag
ah:
	if o&255 != 0 {
		goto as
	}
	ax = 0
at:
	if n != 0 {
		goto au
	}
	ay = ax
av:
	aC = ay
	goto aq
as:
	ax = -1
	goto at
au:
	ay = 1
	goto av
ai:
	J = n | 32
	goto aj
ak:
	K = o | 32
	goto al
am:
	L = 1
	az = av - L
	if az == 0 {
		aB = 0
		goto ap
	}
	H = H + L
	I = I + L
	av = az
	goto ae
an:
	aA = 1
	goto ao
ad:
	P = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(P-58) < 4294967286 {
		c = d
		goto a
	}
	if 53 < P {
		c = d
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if uint32(aE-58) < 4294967286 {
		c = d
		goto a
	}
	h = d
	q = O
	S = e
	T = P*10 + aE - 32208
	goto d
y:
	m.StepsLeft = b - 1
	ci = Fn4571(m, y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		W = y
		X = f
		Y = Q
		Z = aF
		aa = 2
		goto b
	}
	R = ci
	goto z
A:
	aH = q
	goto B
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch aJ - 43 {
	case 0, 2:
	default:
		c = z
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	if uint32(aK-58) < 4294967286 {
		c = z
		goto a
	}
	aL = 2
	aM = int32(*(*int8)(unsafe.Add(a, uint32(A+aL))))
	if uint32(aM-58) < 4294967286 {
		c = aL
		goto a
	}
	aN = 10
	V = (aK*aN+aM)*3600 + aI
	if aJ == 45 {
		goto aw
	}
	aO = V
ax:
	aP = 1
	m.StepsLeft = b
	return aO<<(uint(aP)%32) | aP
aw:
	if V == 0 {
		c = aN
		goto a
	}
	aO = 0 - V
	goto ax
E:
	m.StepsLeft = b
	return c
}
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, aO, e, f, L int32
	var N, O, P, aP, aQ, aR, aS, aT, aU, aV, q, aW, aX, Q, R, aY int32
	var t, aZ, S, T, U, V, W, X, Y, Z, l, aa, g, i, n, a0 int32
	var a1, u, a2, ab, ac, a3, a4, D, a5, ad, ae, af, v, a6, ag, ah int32
	var c, d, E, a7, a8, w, a9, ai, aj, ak, F, ba, bb, al, bc, x int32
	var bd, h, r, be, bf, am, bg, bh, G, bi, bj, bk, an, ao, s, bl int32
	var bm, H, I, bn, J, K, bo, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, o, bp, aD, y, z, A, B, C, bq, br, bs int32
	var bt, bu, bv, p, bw, bx, by int32
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	e = l0
	f = l1
	L = j
	N = j
	O = j
	P = j
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	q = j
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	l = L
	aa = j
	g = N
	i = O
	n = P
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	u = n
m:
	a2 = m.G1
	ab = 0
	if base.B2i32(a2 == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
	D = l
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	ae = D
q:
	af = ae
	v = u
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	c = e
	d = f
	E = af
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = E
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	F = w
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	x = c
z:
	bd = m.G1
	if bd == 0 {
		ao = x
		s = x >> 1
		goto A
	}
	h = x
	r = F
c:
	be = m.G1
	if be == 0 {
		goto B
	}
C:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	G = r
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
	an = d
G:
	ao = h
	s = an
A:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	H = ao
	I = s
d:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	J = H
	K = I
e:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	aC = g
K:
	o = aC
a:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e = aJ
	f = aK
	L = aL
	N = aM
	O = aO
	P = aN
	goto g
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = C
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	m.StepsLeft = b
	return 0
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto i
j:
	aX = m.G0
	Q = aX - 32
	m.G0 = Q
	R = 20
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e+R))))
	t = 63
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f+R))))
	S = 16
	T = *(*int32)(unsafe.Add(a, uint32(e+S)))
	U = 23
	V = *(*int32)(unsafe.Add(a, uint32(f+S)))
	W = 18
	X = 31
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	l = Y
	aa = base.B2i32(Y&Z&1 == 0)
	g = aY&t - aZ&t + (int32(uint32(T)>>(uint(U)%32))&t-int32(uint32(V)>>(uint(U)%32))&t)*60 + (int32(uint32(T)>>(uint(W)%32))&X-int32(uint32(V)>>(uint(W)%32))&X)*3600
	i = Q
	n = Z
	goto k
l:
	if aa != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
		u = i + 16
		goto m
	}
	a1 = base.B2i32(l != n)
	if l != n {
		af = a1
		v = n
		goto r
	}
	J = e
	K = f
	goto e
n:
	ac = 1
	m.StepsLeft = b - 1
	a3 = Fn5050(m, l, 140, ac, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ac {
		y = e
		z = f
		A = l
		B = u
		C = 0
		goto b
	}
	D = a3
	goto o
p:
	ad = D & -3
	if ad != 0 {
		J = e
		K = f
		goto e
	}
	ae = ad
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ag
	d = ah
	E = base.B2i32(ag&ah&1 == 0)
	goto t
u:
	if E != 0 {
		w = base.B2i32(c == 0)
		goto v
	}
	a8 = base.B2i32(c < d)
	if c < d {
		H = a8
		I = d
		goto d
	}
	o = g + 86400
	goto a
w:
	if w != 0 {
		h = c
		r = w
		goto c
	}
	ai = c & 3
	if ai != 0 {
		h = c
		r = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		h = c
		r = ak
		goto c
	}
	F = ak
	goto x
y:
	m.StepsLeft = b - 1
	bb = Fn390(m, c, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bc = m.G1
	if bc == al {
		y = c
		z = d
		A = F
		B = v
		C = al
		goto b
	}
	x = bb
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto C
D:
	am = 1
	m.StepsLeft = b - 1
	bg = Fn5050(m, h, 135, am, i)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == am {
		y = h
		z = d
		A = r
		B = v
		C = 2
		goto b
	}
	G = bg
	goto E
F:
	m.StepsLeft = b - 1
	bj = Fn355(m, G, h, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		y = h
		z = d
		A = G
		B = v
		C = 3
		goto b
	}
	an = bj
	goto G
H:
	bm = base.B2i32(s < 0)
	if s < 0 {
		H = bm
		I = s
		goto d
	}
	o = g + 86400
	goto a
I:
	o = g - 86400
	goto a
J:
	ap = 16
	aq = *(*int32)(unsafe.Add(a, uint32(J+ap)))
	ar = 9
	as = 15
	at = int32(uint32(aq)>>(uint(ar)%32)) & as
	au = *(*int32)(unsafe.Add(a, uint32(K+ap)))
	av = int32(uint32(au)>>(uint(ar)%32)) & as
	if at != av {
		goto M
	}
	ax = 13
	ay = 31
	az = int32(uint32(aq)>>(uint(ax)%32)) & ay
	aA = int32(uint32(au)>>(uint(ax)%32)) & ay
	if az == aA {
		o = g
		goto a
	}
	if uint32(az) < uint32(aA) {
		goto N
	}
	aB = 86400
O:
	aC = g + aB
	goto K
M:
	if uint32(at) < uint32(av) {
		goto P
	}
	aw = 86400
Q:
	o = g + aw
	goto a
P:
	aw = -86400
	goto Q
N:
	aB = -86400
	goto O
L:
	m.G0 = i + 32
	aD = 1
	m.StepsLeft = b
	return o<<(uint(aD)%32) | aD
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, aj, n, ak, al, am, d, c, C, an, ao, ap int32
	var aq, ar, as, at, D, au, o, av, E, aw, F, ax, G, ay, az, aA int32
	var H, I, aB, aC, J, aD, p, aE, K, aF, aG, aH, aI, aJ, h, aK int32
	var aL, aM, aN, aO, L, f, g, N, O, aP, aQ, aR, aS, aT, aU, aV int32
	var P, aW, Q, R, aX, i, k, l, aY, S, aZ, T, a0, a1, U, a2 int32
	var V, a3, a4, q, W, a5, a6, r, s, t, X, a7, a8, Y, u, Z int32
	var aa, ab, ac, v, a9, ba, bb, bc, bd, be, bf, j, bg, bh, bi, w int32
	var bj, x, bk, y, z, ad, bl, ae, A, bm, bn, bo, bp, bq, br, bs int32
	var B, bt, bu, bv int32
	var bw, bx float64
	e = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	d = l0
	c = l1
	C = e
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	D = e
j:
	au = m.G1
	if au != 0 {
		goto k
	}
	o = base.B2i32(d&c&1 == 0)
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	p = o
n:
	aE = m.G1
	K = 0
	if base.B2i32(aE == K)|base.B2i32(D == K) != 0 {
		goto o
	}
	x = d
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	y = x
	z = p
c:
	if y == c {
		goto r
	}
	ad = 0
s:
	bl = m.G1
	if bl != 0 {
		goto t
	}
	ae = ad
u:
	A = ae
d:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = ak
	c = al
	C = am
	goto h
w:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto j
k:
	o = C
	goto l
m:
	if o == 0 {
		goto x
	}
y:
	if d&255 != 14 {
		goto e
	}
	if c&255 != 14 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	ax = base.B2i32(F&64 == 0)
	if F&64 == 0 {
		y = d
		z = ax
		goto c
	}
e:
	if d == 0 {
		goto z
	}
	if d&3 != 0 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	if G != ay {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 4 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aA&2 != 0 {
		goto a
	}
	H = 8
	bw = *(*float64)(unsafe.Add(a, uint32(d+H)))
	bx = *(*float64)(unsafe.Add(a, uint32(c+H)))
	if base.F64_eq(bw, bx) != 0 {
		goto B
	}
	I = 0
C:
	m.StepsLeft = b
	return I
x:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	aw = base.B2i32(E&1 == 0)
	if E&1 == 0 {
		y = d
		z = aw
		goto c
	}
	goto y
z:
	m.StepsLeft = b
	return 10
A:
	m.StepsLeft = b
	return 10
a:
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	if G != aB {
		goto D
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aC&4 != 0 {
		goto E
	}
	if d == c {
		A = 6
		goto d
	}
	if c == 0 {
		goto F
	}
	if c&3 != 0 {
		goto G
	}
	J = 10
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 5 {
		A = J
		goto d
	}
	p = J
	goto n
B:
	I = 6
	goto C
D:
	m.StepsLeft = b
	return 10
E:
	m.StepsLeft = b
	return 10
F:
	m.StepsLeft = b
	return 10
G:
	m.StepsLeft = b
	return 10
o:
	aF = m.G1
	if aF == 2 {
		goto H
	}
	L = e
	f = c
	g = d
	N = e
	O = e
I:
	aP = m.G1
	if aP == 2 {
		goto J
	}
	P = e
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	i = L
	k = N
	l = O
M:
	aY = m.G1
	if k != 0 {
		goto N
	}
	S = 1
O:
	if S == 0 {
		v = i
		goto f
	}
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(P == T) != 0 {
		goto P
	}
	U = k
Q:
	a2 = m.G1
	if a2 == 0 {
		goto R
	}
	ac = i
S:
	v = ac
f:
	a9 = m.G1
	if a9 == 0 {
		w = v
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bj = m.G1
	if bj == 1 {
		goto w
	}
	x = w
	goto p
H:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = aL
	f = aK
	g = aO
	N = aM
	O = aN
	goto I
T:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	w = 0
	goto b
J:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	P = aV
	goto K
L:
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	aX = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	i = 0
	k = base.B2i32(R != aX)
	l = R
	goto M
N:
	S = aY
	goto O
P:
	m.StepsLeft = b - 1
	a0 = Fn4085(m, f, g)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto T
	}
	U = a0
	goto Q
R:
	if U == 0 {
		v = i
		goto f
	}
	V = f + 12
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a3&32 != 0 {
		goto U
	}
	q = V
V:
	W = g + 12
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a5&32 != 0 {
		goto W
	}
	r = W
X:
	if q == r {
		w = 6
		goto b
	}
	if l != 0 {
		goto Y
	}
Z:
	aa = 0
aa:
	if aa != 0 {
		goto ab
	}
	ab = 6
ac:
	ac = ab
	goto S
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	q = a4
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	r = a6
	goto X
Y:
	s = q
	t = r
	X = l
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = a7 - a8
	if Y != 0 {
		aa = Y
		goto aa
	}
	u = 1
	Z = X - u
	if Z != 0 {
		s = s + u
		t = t + u
		X = Z
		goto ad
	}
	goto Z
ab:
	ab = 0
	goto ac
q:
	m.StepsLeft = b
	return x
r:
	ad = 6
	goto s
t:
	ae = z
	goto u
v:
	m.StepsLeft = b
	return A
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, k, h, o, aq, ar, i, as, x, L, l, bq, br, bs, bt, bu int32
	var bv, bw, y, bx, at, au, av, N, d, j, by, bz, aw, p, bA, ax int32
	var ay, az, bB, aA, O, z, n, aB, A, B, bC, aC, bD, q, r, s int32
	var t, u, P, Q, R, S, T, bE, aD, bF, bG, U, bH, aE, V, W int32
	var aF, aG, aH, bI, aI, aJ, aK, aL, v, aM, C, g, X, w, D, bJ int32
	var bK, E, bL, Y, aN, aO, F, aP, G, aQ, H, bM, I, bN, bO, bP int32
	var Z, aa, aR, aS, aT, aU, aV, ab, aW, ac, bQ, aX, aY, J, ad, aZ int32
	var ae, af, K, bR, bS, a0, bT, ag, bU, a1, a2, a3, a4, bV, a5, bW int32
	var bX, bY, bZ, b0, b1, b2, a6, b3, b4, b5, b6, b7, b8, b9, a7, ca int32
	var cb, ah, cc, a8, a9, cd, ce, cf, cg, ch, ci, cj, ba, ck, cl, cm int32
	var cn, co, cp, cq, ai, aj, ak, al, am, an, ao, ap, cr, cs, ct, cu int32
	var cv, cw, e, cx, cy, cz int32
	f = 0
	bb = m.G1
	if bb == 2 {
		goto d
	}
	k = l0
	h = l1
	o = l2
	aq = f
	ar = f
	i = f
	as = f
	x = f
	L = f
	l = f
e:
	bq = m.G1
	if bq == 2 {
		goto f
	}
	y = f
g:
	bx = m.G1
	if bx == 0 {
		goto h
	}
	N = aq
	d = ar
	j = as
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	P = N
	Q = d
	R = i
	S = x
	T = l
k:
	bE = m.G1
	aD = 0
	if base.B2i32(bE == aD)|base.B2i32(y == aD) != 0 {
		goto l
	}
	U = k
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	aE = U
	V = P
	W = Q
	aF = R
	aG = S
	aH = T
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	aJ = V
	aK = aF
	aL = L
q:
	v = aE
	aM = aJ
	C = W
	g = aK
	X = aG
	w = aL
	D = aH
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	E = aM
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	ae = E
	af = C
	K = X
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	ag = v
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	a1 = ag
	a2 = ae
	a3 = af
	a4 = K
z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 40
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = bg
	h = bp
	o = bh
	aq = bi
	ar = bj
	i = bk
	as = bl
	x = bm
	L = bn
	l = bo
	goto e
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ap
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 40
	m.StepsLeft = b
	return 0
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	y = bw
	goto g
h:
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+at)))
	av = *(*int32)(unsafe.Add(a, uint32(au-at)))
	N = base.B2i32(av == 2)
	d = av
	j = au
	goto i
j:
	if N == 0 {
		goto D
	}
E:
	z = j - 8
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aB & 8192
	if A != 0 {
		aE = k
		V = aB
		W = n
		aF = i
		aG = A
		aH = z
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bC = base.B2i32(128 < B)
	if 128 < B {
		q = bC
		r = n
		s = B
		t = A
		u = z
		goto a
	}
	aC = n + 16
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = k
	aM = aC
	C = n
	g = B
	X = A
	w = bD
	D = z
	goto r
a:
	P = q
	Q = r
	R = s
	S = t
	T = u
	goto k
D:
	bz = base.B2i32(d == 0)
	if d == 0 {
		q = bz
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	aw = d & 3
	if aw != 0 {
		q = aw
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = base.B2i32(p&31 != 8)
	if p&31 != 8 {
		q = p
		r = d
		s = i
		t = bA
		u = l
		goto a
	}
	ax = p & 32768
	if ax == 0 {
		goto F
	}
	az = d + 24
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	O = bB
G:
	if O != 0 {
		q = aA
		r = O
		s = i
		t = ax
		u = l
		goto a
	}
	goto E
F:
	ay = int32(uint32(p) >> 16)
	aA = ay
	O = ay & 15
	goto G
l:
	m.StepsLeft = b - 1
	bF = Fn5190(m, k, h, o)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ai = k
		aj = P
		ak = Q
		al = R
		am = S
		an = L
		ao = T
		ap = 0
		goto b
	}
	U = bF
	goto m
n:
	m.StepsLeft = b
	return U
p:
	aI = int32(uint32(V) >> 15)
	aJ = aI
	aK = aI & 127
	aL = W + 8
	goto q
s:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(o+20))) = uint8(bK)
	E = base.B2i32(uint32(h) <= uint32(j+g<<2+28))
	goto t
u:
	if E != 0 {
		a1 = v
		a2 = E
		a3 = C
		a4 = X
		goto z
	}
	Y = j - 12
	if g <= 0 {
		J = Y
		ad = C
		goto c
	}
	aN = g & 3
	aO = 0
	if 4 <= uint32(g) {
		goto H
	}
	aS = Y
	aT = aO
I:
	aU = aN
	aV = aS
	ab = w + aT<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 4
	ac = aV + aW
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bQ
	aX = ab + aW
	aY = aU - 1
	if aY != 0 {
		aU = aY
		aV = ac
		ab = aX
		goto J
	}
	J = ac
	ad = aX
c:
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(h+aZ))) = J + aZ
	ae = J
	af = ad
	K = Y
	goto v
H:
	F = aO
	aP = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + j
	aQ = 8
	H = F + w
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G-aQ))) = bM
	I = 4
	bN = *(*int32)(unsafe.Add(a, uint32(H+I)))
	*(*int32)(unsafe.Add(a, uint32(G-I))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(H+aQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(G+I))) = bP
	Z = F + 16
	aa = aP - I
	if 0-g&2147483644 != aa {
		F = Z
		aP = aa
		goto K
	}
	aR = Z + j - 12
	if aN == 0 {
		J = aR
		ad = Z
		goto c
	}
	aS = aR
	aT = 0 - aa
	goto I
w:
	m.StepsLeft = b - 1
	bS = Fn5240(m, v, h, o, g, D, K)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bT = m.G1
	if bT == a0 {
		ai = v
		aj = ae
		ak = af
		al = g
		am = K
		an = w
		ao = D
		ap = a0
		goto b
	}
	ag = bS
	goto x
y:
	m.StepsLeft = b
	return ag
A:
	a5 = 0
	bW = m.G1
	if bW == 2 {
		goto L
	}
	a6 = a5
M:
	b3 = m.G1
	if b3 == 2 {
		goto N
	}
	a7 = a5
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	ah = a6
Q:
	cc = m.G1
	a8 = 0
	if base.B2i32(cc == a8)|base.B2i32(a7 == a8) != 0 {
		goto R
	}
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
U:
	cp = m.G1
	if cp == 1 {
		ai = a1
		aj = a2
		ak = a3
		al = g
		am = a4
		an = w
		ao = D
		ap = 2
		goto b
	}
	goto B
L:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a6 = b2
	goto M
V:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + ba
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ah
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + ba
	goto U
N:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	a7 = b9
	goto O
P:
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = cb
	goto Q
R:
	a9 = 1
	m.StepsLeft = b - 1
	Fn4899(m, ah, a9)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == a9 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a3, a4, a5, a6, a7, h, a8, a9, ba, bb, bc, bd, be, c, S int32
	var T, U, l, V, n, bf, bg, bh, bi, bj, bk, bl, o, bm, al, bn int32
	var bo, e, bp, am, an, G, H, t, bq, ao, br, ap, bs, bt, bu, bv int32
	var bw, aq, I, J, bx, by, bz, K, u, L, bA, bB, bC, v, bD, ar int32
	var bE, p, as, W, at, i, bF, bG, bH, bI, bJ, X, au, av, bK, aw int32
	var Y, Z, aa, ab, d, bL, N, bM, bN, bO, bP, bQ, ax, bR, bS, ay int32
	var az, bT, bU, bV, bW, bX, bY, bZ, aA, b0, aB, w, b1, aC, q, ac int32
	var b2, b3, b4, b5, ad, aD, b6, b7, O, ae, aE, b8, b9, aF, ca, cb int32
	var cc, cd, ce, cf, cg, aG, ch, ci, cj, ck, cl, P, aH, aI, aJ, af int32
	var aK, cm, cn, aL, co, r, aM, ag, aN, j, cp, cq, cr, cs, ct, ah int32
	var aO, aP, cu, cv, aQ, aR, f, aS, cw, Q, cx, cy, cz, cA, cB, aT int32
	var cC, cD, aU, aV, cE, cF, cG, cH, cI, cJ, cK, aW, cL, aX, x, cM int32
	var aY, s, ai, cN, cO, cP, cQ, aj, aZ, cR, cS, R, ak, a0, cT, cU int32
	var a1, cV, cW, cX, cY, cZ, c0, c1, a2, c2, c3, c4, c5, c6, y, z int32
	var A, B, C, D, E, F, c7, c8, c9, da, db, dc, k, dd, de, df int32
	_ = bu
	g = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	c = l0
	S = g
	T = g
	U = g
	l = g
	V = g
	n = g
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	o = g
j:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(o == al) != 0 {
		goto k
	}
	e = V
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	G = S
	H = T
	t = U
n:
	bq = m.G1
	if t != 0 {
		goto o
	}
	ao = 1
p:
	if ao != 0 {
		goto q
	}
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	I = G
	J = H
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	K = I
	u = J
	L = t
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	v = l
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	Y = c
	Z = K
	aa = u
	ab = L
	d = n
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
B:
	cl = m.G1
	if cl == 0 {
		goto a
	}
	P = Y
	aH = Z
	aI = aa
	aJ = ab
	af = v
	aK = d
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	aQ = aH
	aR = aI
	f = aJ
	aS = af
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(o == 4) != 0 {
		goto F
	}
a:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = a8
	S = a9
	T = ba
	U = bb
	l = be
	V = bc
	n = bd
	goto h
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = E
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	o = bl
	goto j
k:
	m.StepsLeft = b - 1
	bn = Fn1043(m, c, 17214384)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		y = c
		z = S
		A = T
		B = U
		C = l
		D = V
		E = n
		F = 0
		goto b
	}
	e = bn
	goto l
m:
	am = e + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	G = am
	H = an
	t = base.B2i32(an == 0)
	goto n
o:
	ao = bq
	goto p
q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	goto r
H:
	m.StepsLeft = b - 1
	Fn1626(m, H, 3036, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		y = c
		z = G
		A = H
		B = t
		C = l
		D = e
		E = n
		F = ap
		goto b
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bu = 17868204
	bv = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = bv - 1
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aq
	J = base.B2i32(aq == 0)
	goto t
u:
	if J != 0 {
		P = c
		aH = I
		aI = J
		aJ = t
		af = l
		aK = n
		goto C
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(I+8)))
	K = bz
	u = by
	L = 0
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn1043(m, K, 17212264)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = c
		z = K
		A = u
		B = L
		C = l
		D = e
		E = n
		F = 2
		goto b
	}
	v = bB
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if ar != 0 {
		goto K
	}
	p = L
L:
	as = p + 8
	W = *(*int32)(unsafe.Add(a, uint32(as)))
	if W != 0 {
		goto M
	}
	au = W
	av = u
N:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(p+20))))
	if bK != 1 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aw != 0 {
		goto a
	}
	Y = aw
	Z = au
	aa = av
	ab = p
	d = as
	goto z
K:
	bE = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	p = bE
	goto L
M:
	at = base.B2i32(v == 1)
	i = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bF != 3035 {
		goto e
	}
	if at == 0 {
		goto P
	}
Q:
	if base.B2i32(c == 10) == 0 {
		goto R
	}
S:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(p+20))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ | 2
e:
	X = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if X != 0 {
		i = X
		goto O
	}
	au = X
	av = at
	goto N
P:
	bG = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if v != bG {
		goto e
	}
	goto Q
R:
	bH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bH != c {
		goto e
	}
	goto S
A:
	N = 0
	bM = m.G1
	if bM == 2 {
		goto T
	}
	ay = N
	az = N
U:
	bT = m.G1
	if bT == 2 {
		goto V
	}
	aA = N
W:
	b0 = m.G1
	if b0 != 0 {
		goto X
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(aB)
	w = d + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 0 {
		goto Y
	}
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	O = b6
	ae = b1
	aE = base.B2i32(b7 != 1)
aa:
	b8 = m.G1
	if aE|b8 == 0 {
		goto ab
	}
	b9 = m.G1
	aF = 0
	if base.B2i32(b9 == aF)|base.B2i32(aA == aF) != 0 {
		goto ac
	}
c:
	ck = m.G1
	if ck == 1 {
		y = Y
		z = Z
		A = aa
		B = ab
		C = v
		D = e
		E = d
		F = 3
		goto b
	}
	goto B
T:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bR
	az = bS
	goto U
ad:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = O
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ae
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto c
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aA = bZ
	goto W
X:
	O = ay
	ae = az
	aE = N
	goto aa
Y:
	q = aC
	ac = d
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if b2&2 != 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b4 | b5
	ad = q + 16
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aD != 0 {
		q = aD
		ac = ad
		goto ae
	}
	goto Z
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	m.StepsLeft = b - 1
	Fn1451(m, q)
	a = m.M
	b = m.StepsLeft
	ad = ac
	goto ag
ab:
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1451(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
ac:
	m.StepsLeft = b - 1
	Fn5349(m, ae, O)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	goto c
D:
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(cn+28)))
	if aL != 0 {
		goto ah
	}
	r = 0
ai:
	aM = r + 8
	ag = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ag != 0 {
		goto aj
	}
	aO = ag
	aP = af
ak:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r+20))))
	if cu != 1 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if cv != 0 {
		goto a
	}
	aQ = aO
	aR = r
	f = aM
	aS = aP
	goto E
ah:
	co = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	r = co
	goto ai
aj:
	aN = base.B2i32(P == 10)
	j = ag
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cp != 3035 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if cq != 0 {
		goto f
	}
	if aN == 0 {
		goto am
	}
an:
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(r+20))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ct | 2
f:
	ah = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ah != 0 {
		j = ah
		goto al
	}
	aO = ah
	aP = aN
	goto ak
am:
	cr = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cr != P {
		goto f
	}
	goto an
F:
	Q = 0
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	aU = Q
	aV = Q
ap:
	cE = m.G1
	if cE == 2 {
		goto aq
	}
	aW = Q
ar:
	cL = m.G1
	if cL != 0 {
		goto as
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(f+12))) = uint8(aX)
	x = f + 4
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY != 0 {
		goto at
	}
au:
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	R = cR
	ak = cM
	a0 = base.B2i32(cS != 1)
av:
	cT = m.G1
	if a0|cT == 0 {
		goto aw
	}
	cU = m.G1
	a1 = 0
	if base.B2i32(cU == a1)|base.B2i32(aW == a1) != 0 {
		goto ax
	}
d:
	c5 = m.G1
	if c5 == 1 {
		y = P
		z = aQ
		A = aR
		B = f
		C = aS
		D = e
		E = aK
		F = 4
		goto b
	}
	goto a
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = cC
	aV = cD
	goto ap
ay:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto d
aq:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aW = cK
	goto ar
as:
	R = aU
	ak = aV
	a0 = Q
	goto av
at:
	s = aY
	ai = f
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cN&2 != 0 {
		goto aA
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)))
	cQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cP | cQ
	aj = s + 16
aB:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aZ != 0 {
		s = aZ
		ai = aj
		goto az
	}
	goto au
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	m.StepsLeft = b - 1
	Fn1451(m, s)
	a = m.M
	b = m.StepsLeft
	aj = ai
	goto aB
aw:
	if R != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1451(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	m.StepsLeft = b - 1
	Fn5349(m, ak, R)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ay
	}
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(e+4))) = 0
	m.StepsLeft = b
	return 10
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bV, bW, bX, bY, bZ, d, b0, b1, b2, b3, b4, b5, b6, e, f int32
	var c, w, aF, aG, aH, b7, b8, b9, ca, cb, cc, cd, x, ce, cf, aI int32
	var aJ, J, k, K, cg, aK, al, aL, aM, aN, aO, am, an, ch, aP, aQ int32
	var ci, cj, ck, cl, cm, cn, co, aR, cp, cq, cr, cs, ct, cu, cv, aS int32
	var cw, cx, p, ao, cy, aT, cz, cA, cB, cC, cD, cE, cF, cG, aU, cH int32
	var cI, cJ, cK, cL, cM, cN, aV, aW, cO, aX, cP, cQ, cR, y, l, n int32
	var h, cS, cT, cU, cV, cW, cX, cY, cZ, aY, c0, aZ, z, c1, a0, L int32
	var ap, N, O, c2, A, aq, c3, c4, a1, c5, c6, c7, c8, c9, da, db int32
	var a2, dc, dd, o, a3, de, df, P, a4, a5, a6, dg, a7, a8, a9, ba int32
	var ar, Q, as, R, dh, bb, di, dj, dk, B, i, q, r, dl, dm, dn int32
	var do, dp, dq, dr, ds, bc, dt, bd, C, du, be, S, at, T, U, dv int32
	var D, au, dw, dx, bf, dy, dz, dA, dB, dC, dD, dE, dF, dG, bg, av int32
	var aw, bh, bi, bj, dH, bk, dI, dJ, dK, dL, dM, dN, dO, bl, dP, dQ int32
	var dR, dS, dT, dU, dV, bm, dW, dX, s, ax, dY, bn, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, bo, d7, d8, d9, ea, eb, ec, ed, bp, V, ee, ef int32
	var ay, az, eg, t, u, eh, bq, W, ei, br, aA, E, bs, ej, bt, bu int32
	var bv, F, bw, bx, by, bz, aB, aC, bA, bB, bC, bD, G, H, bE, bF int32
	var ek, X, Y, Z, aa, ab, ac, ad, el, em, en, eo, ep, eq, g, er int32
	var es, et, bG, bH int32
	var bI, eu, ev, ae, j, bJ, af, bK, bL, bM, bN, bO, bP, ag, I, ew int64
	var aD, aE, bQ, bR, bS, bT, bU, ah, ai, aj, ak int64
	_, _, _, _ = cz, c2, dv, dZ
	v = 0
	bI = 0
	bV = m.G1
	if bV == 2 {
		goto i
	}
	e = l0
	f = l1
	c = l2
	w = v
	aF = v
	aG = v
	aH = v
	ae = bI
	j = bI
j:
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	x = v
l:
	ce = m.G1
	if ce == 0 {
		goto m
	}
	J = aF
	k = aG
	K = aH
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	am = J
	an = K
p:
	ch = m.G1
	aP = 0
	if base.B2i32(ch == aP)|base.B2i32(x == aP) != 0 {
		goto q
	}
r:
	cN = m.G1
	if cN == 0 {
		goto s
	}
	aV = am
	aW = an
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	y = f
	l = w
	n = aV
	h = aW
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
x:
	dd = m.G1
	if dd == 0 {
		goto y
	}
	P = y
	a4 = l
	a5 = n
	a6 = h
z:
	dg = m.G1
	if dg != 0 {
		goto A
	}
	a7 = P + 24
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(a7))))
	bM = 0 - bL
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(P+28))))
	if a8 != 0 {
		goto B
	}
	bN = bL
C:
	a9 = a8
	ba = a7
	bO = bM
	bP = bN
D:
	ar = a9
	Q = a4
	as = ba
	R = a6
	ag = bO
	I = bP
g:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	B = e
	i = ar
	q = c
	r = as
F:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(x == 2) != 0 {
		goto G
	}
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	bg = B
	av = i
	aw = q
	bh = Q
	bi = r
	bj = R
	aD = I
	aE = ag
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(x == 3) != 0 {
		goto K
	}
L:
	ed = m.G1
	if ed == 0 {
		goto M
	}
	bp = av
	V = aw
	bQ = aD
	bR = aE
N:
	ee = m.G1
	if ee != 0 {
		goto O
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(V+24))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(V+28))))
	if ef != 0 {
		goto P
	}
	bT = bS
Q:
	bU = bT
R:
	ay = bp
	az = V
	ah = bQ
	ai = bU
h:
	eg = m.G1
	if eg == 0 {
		bF = base.B2i32(ai < ah) - base.B2i32(ah < ai)
		goto S
	}
	t = ay
	u = az
T:
	eh = m.G1
	if eh != 0 {
		goto U
	}
	bq = 16
	bG = 28
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t+bG))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(u+bG))))
	if W != ei {
		goto V
	}
	if W != 0 {
		goto W
	}
	aA = 1
X:
	if W != 0 {
		goto Y
	}
	E = -1
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if bs == 0 {
		goto aa
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+bq)))
	bw = *(*int32)(unsafe.Add(a, uint32(u+bq)))
	if uint32(F) < uint32(bw) {
		G = E
		goto a
	}
	if uint32(bw) < uint32(F) {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if bx == 0 {
		goto d
	}
	if F == 0 {
		goto ab
	}
	by = F<<2 - 4
	bz = F
	aB = bx + by
	aC = bs + by
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aC)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(bA) < uint32(bB) {
		G = E
		goto a
	}
	if uint32(bB) < uint32(bA) {
		goto d
	}
	bC = 4
	bD = bz - 1
	if bD != 0 {
		bz = bD
		aB = aB - bC
		aC = aC - bC
		goto ac
	}
	H = 0
b:
	bE = H
ad:
	bF = bE
S:
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 44
	bZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eu = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ev = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = b0
	f = b1
	c = b2
	w = b6
	aF = b3
	aG = b4
	aH = b5
	ae = eu
	j = ev
	goto j
c:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ad
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aa
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 44
	m.StepsLeft = b
	return 0
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	x = cd
	goto l
m:
	cf = m.G0
	aI = cf - 16
	m.G0 = aI
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	J = aJ
	k = aI
	K = base.B2i32(aJ == 138)
	goto n
o:
	if K != 0 {
		aV = J
		aW = K
		goto t
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	al = base.B2i32(aK != 138)
	if aK != 138 {
		t = f
		u = c
		goto T
	}
	aL = base.B2i32(J != 82)
	if aL != 0 {
		am = aL
		an = al
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aN = base.B2i32(aM == 0)
	if aM == 0 {
		P = f
		a4 = w
		a5 = aN
		a6 = al
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f+28))))
	if aO != 0 {
		goto af
	}
	bJ = 9223372036854775807
ag:
	ar = aO
	Q = w
	as = aN
	R = al
	ag = j
	I = bJ
	goto g
af:
	bJ = int64(-9223372036854775807 - 1)
	goto ag
q:
	aQ = 0
	ci = m.G1
	if ci == 2 {
		goto ah
	}
	aR = aQ
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	aS = aQ
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	ao = aR
am:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(aS == aT) != 0 {
		goto an
	}
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
aq:
	cM = m.G1
	if cM == 1 {
		X = e
		Y = f
		Z = c
		aa = w
		ab = am
		ac = an
		aj = ae
		ak = j
		ad = 0
		goto c
	}
	goto r
ah:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aR = co
	goto ai
ar:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aU
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ao
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aU
	goto aq
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aS = cv
	goto ak
al:
	cx = m.G0
	p = cx - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 245
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16835176
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(p))) = 16912678
	ao = p
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn6012(m, 17843864, 16936608, ao)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = 8
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(f+aX)))
	y = cR
	l = cQ
	n = k + aX
	h = cP
	goto v
w:
	cT = m.G1
	if cT == 2 {
		goto as
	}
	aY = 0
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
av:
	c4 = m.G1
	a1 = 0
	if base.B2i32(c4 == a1)|base.B2i32(aY == a1) != 0 {
		goto aw
	}
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
e:
	a2 = 1
	dc = m.G1
	if dc == a2 {
		X = e
		Y = y
		Z = c
		aa = l
		ab = n
		ac = h
		aj = ae
		ak = j
		ad = a2
		goto c
	}
	goto x
az:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	goto e
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aY = cZ
	goto at
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(uint32(aZ) <= uint32(y)) {
		goto av
	}
	z = y - aZ
	c1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	L = 0
	ap = c1 - 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(uint32(ap-L)>>1) + L
	O = *(*int32)(unsafe.Add(a, uint32(a0+N<<2)))
	if O == z {
		goto aB
	}
	c2 = base.B2i32(uint32(O) < uint32(z))
	if uint32(O) < uint32(z) {
		goto aC
	}
	A = L
aD:
	if uint32(O) < uint32(z) {
		goto aE
	}
	aq = N - 1
aF:
	if uint32(A) <= uint32(aq) {
		L = A
		ap = aq
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + l - 1
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+A<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z - c3
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = l + N
	goto e
aC:
	A = N + 1
	goto aD
aE:
	aq = ap
	goto aF
aw:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto az
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	af = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	a3 = base.B2i32(o == 138)
	if o == 138 {
		ar = o
		Q = l
		as = a3
		R = h
		ag = j
		I = af
		goto g
	}
	if o != 82 {
		bg = e
		av = o
		aw = c
		bh = l
		bi = a3
		bj = h
		aD = af
		aE = j
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if de == 0 {
		bp = o
		V = c
		bQ = af
		bR = j
		goto N
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if df != 0 {
		goto aG
	}
	bK = 9223372036854775807
aH:
	ay = o
	az = c
	ah = af
	ai = bK
	goto h
aG:
	bK = int64(-9223372036854775807 - 1)
	goto aH
A:
	a9 = P
	ba = a5
	bO = j
	bP = ae
	goto D
B:
	bN = bM
	goto C
E:
	bb = 8
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	dk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = dk
	i = k + bb
	q = dj
	r = di
	goto F
G:
	dm = m.G1
	if dm == 2 {
		goto aI
	}
	bc = 0
aJ:
	dt = m.G1
	if dt == 0 {
		goto aK
	}
aL:
	dx = m.G1
	bf = 0
	if base.B2i32(dx == bf)|base.B2i32(bc == bf) != 0 {
		goto aM
	}
aN:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
f:
	dF = m.G1
	if dF == 1 {
		X = B
		Y = i
		Z = q
		aa = Q
		ab = r
		ac = R
		aj = I
		ak = ag
		ad = 2
		goto c
	}
	goto H
aP:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	goto f
aI:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bc = ds
	goto aJ
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(uint32(bd) <= uint32(q)) {
		goto aL
	}
	C = q - bd
	du = *(*int32)(unsafe.Add(a, uint32(r+4)))
	be = *(*int32)(unsafe.Add(a, uint32(r+12)))
	S = 0
	at = du - 1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(uint32(at-S)>>1) + S
	U = *(*int32)(unsafe.Add(a, uint32(be+T<<2)))
	if U == C {
		goto aR
	}
	dv = base.B2i32(uint32(U) < uint32(C))
	if uint32(U) < uint32(C) {
		goto aS
	}
	D = S
aT:
	if uint32(U) < uint32(C) {
		goto aU
	}
	au = T - 1
aV:
	if uint32(D) <= uint32(au) {
		S = D
		at = au
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + B - 1
	dw = *(*int32)(unsafe.Add(a, uint32(be+D<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C - dw
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = B + T
	goto f
aS:
	D = T + 1
	goto aT
aU:
	au = at
	goto aV
aM:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aP
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ew = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	ay = i
	az = q
	ah = I
	ai = ew
	goto h
K:
	bk = 0
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	bl = bk
aX:
	dP = m.G1
	if dP == 2 {
		goto aY
	}
	bm = bk
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	ax = bl
a1:
	dY = m.G1
	bn = 0
	if base.B2i32(dY == bn)|base.B2i32(bm == bn) != 0 {
		goto a2
	}
a3:
	d1 = m.G1
	if d1 == 0 {
		goto a4
	}
a5:
	ec = m.G1
	if ec == 1 {
		X = bg
		Y = av
		Z = aw
		aa = bh
		ab = bi
		ac = bj
		aj = aD
		ak = aE
		ad = 3
		goto c
	}
	goto L
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bl = dO
	goto aX
a6:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bo
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ax
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bo
	goto a5
aY:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bm = dV
	goto aZ
a0:
	dX = m.G0
	s = dX - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 245
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16835176
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(s))) = 16912678
	ax = s
	goto a1
a2:
	m.StepsLeft = b - 1
	dZ = Fn6012(m, 17843864, 16936608, ax)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bU = bR
	goto R
P:
	bT = 0 - bS
	goto Q
U:
	bE = t
	goto ad
V:
	if W != 0 {
		goto a7
	}
	br = 1
a8:
	H = br
	goto b
a7:
	br = -1
	goto a8
W:
	aA = -1
	goto X
Y:
	E = 1
	goto Z
a:
	H = G
	goto b
aa:
	ej = *(*int32)(unsafe.Add(a, uint32(u+20)))
	if ej != 0 {
		G = E
		goto a
	}
	bH = 24
	bt = *(*int32)(unsafe.Add(a, uint32(t+bH)))
	bu = *(*int32)(unsafe.Add(a, uint32(u+bH)))
	if uint32(bt) < uint32(bu) {
		G = E
		goto a
	}
	if uint32(bu) < uint32(bt) {
		goto a9
	}
	bv = 0
ba:
	H = bv
	goto b
a9:
	bv = aA
	goto ba
d:
	G = aA
	goto a
ab:
	H = 0
	goto b
ae:
	m.G0 = k + 16
	m.StepsLeft = b
	return bF
}
func Fn5604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bf, bg, bh, bi, bj, c, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, e, j, h, L, N, at, au, u, av, O, P int32
	var v, w, x, by, bz, bA, bB, bC, bD, bE, y, bF, aw, bG, z, g int32
	var bH, i, ax, ay, az, aA, k, l, bI, A, B, C, n, bJ, aB, aC int32
	var aD, D, aE, E, o, F, aF, bK, bL, aG, p, q, bM, aH, bN, aI int32
	var bO, bP, Q, bQ, bR, aJ, r, bS, aK, G, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, bT, bU, aV, aW, R, S, T, s, H, U, V, W int32
	var X, bV, bW, aX, bX, Y, bY, bZ, aY, aZ, a0, Z, a1, aa, a2, a3 int32
	var t, I, ab, b0, b1, b2, a4, b3, J, ac, a5, a6, a7, K, ad, b4 int32
	var ae, af, b5, ag, ah, a8, a9, ba, ai, b6, bb, b7, bc, bd, b8, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, b9, ca, cb, cc, cd, ce, d int32
	var cf, cg, ch int32
	var be int64
	f = 0
	bf = m.G1
	if bf == 2 {
		goto d
	}
	e = l0
	j = l1
	h = l2
	L = l3
	N = l4
	at = f
	au = f
	u = f
	av = f
	O = f
	P = f
	v = f
	w = f
	x = f
e:
	by = m.G1
	if by == 2 {
		goto f
	}
	y = f
g:
	bF = m.G1
	if bF == 0 {
		goto h
	}
	z = at
	g = au
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	A = z
	B = av
	C = O
	n = P
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	aC = u
	aD = v
	D = w
m:
	aE = A
	E = g
	o = aC
	F = aD
	aF = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto o
	}
	p = aE
	q = aF
p:
	bM = m.G1
	aH = 0
	if q&base.B2i32(bM == aH) == aH {
		goto q
	}
	r = E
r:
	bS = m.G1
	if bS == 0 {
		goto s
	}
	aM = p
	aN = o
	aO = F
t:
	aP = aM
	aQ = r
	aR = aN
	aS = aO
	aT = D
	aU = q
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	aW = aP
w:
	R = aW
	S = aQ
	T = aR
	s = B
	H = C
	U = n
	V = aS
	W = aT
	X = aU
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
	Y = R
z:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = Y & s
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<2)))
	Z = aZ
	a1 = a0
	aa = aY
	a2 = base.B2i32(a0 == 0)
B:
	if a2 != 0 {
		goto C
	}
	a3 = 1
D:
	if a3 != 0 {
		goto E
	}
	K = Z
	ad = aa
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	ae = K
	af = ad
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	a8 = ae
	a9 = af
J:
	ba = a8
	ai = a9
K:
	b6 = m.G1
	if b6 == 0 {
		goto L
	}
	bc = ba
	bd = ai
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 56
	bj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bk
	j = bx
	h = bl
	L = bm
	N = bn
	at = bo
	au = bp
	u = bq
	av = br
	O = bs
	P = bt
	v = bu
	w = bv
	x = bw
	goto e
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = as
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ar
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 56
	m.StepsLeft = b
	return 0
f:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	y = bE
	goto g
h:
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = base.B2i32(uint32(aw) <= uint32(bG<<1))
	g = aw
	goto i
j:
	if z == 0 {
		goto O
	}
	if g != 0 {
		goto P
	}
	i = 4
Q:
	ax = 4
	ay = 0
	if i == ay {
		k = ay
		goto c
	}
	be = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(ax)
	az = base.I32_wrap_i64(be)
	if uint32(i|ax) < 65536 {
		k = az
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != 0 {
		goto R
	}
	aA = az
S:
	k = aA
c:
	m.StepsLeft = b - 1
	l = Fn6052(m, k)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if bI&3 == 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	base.MemoryFill(m, l, int32(0), k)
b:
	if l == 0 {
		goto T
	}
	A = base.B2i32(g == 0)
	B = i - 1
	C = i
	n = l
	goto k
O:
	R = z
	S = g
	T = u
	s = g - 1
	H = O
	U = P
	V = v
	W = w
	X = x
	goto x
P:
	i = g << 1
	goto Q
R:
	aA = -1
	goto S
T:
	m.StepsLeft = b
	return 0
l:
	if A != 0 {
		aP = A
		aQ = g
		aR = u
		aS = v
		aT = w
		aU = x
		goto u
	}
	aB = 0
	aC = aB
	aD = aB
	D = e + 8
	goto m
o:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(o+bL)))
	p = aG
	q = base.B2i32(aG == 0)
	goto p
q:
	bN = m.G1
	aI = 0
	if base.B2i32(bN == aI)|base.B2i32(y == aI) != 0 {
		goto U
	}
	Q = E
V:
	bQ = m.G1
	if bQ != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n+Q&B<<2))) = p
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	aJ = bR
X:
	r = aJ
	goto r
U:
	m.StepsLeft = b - 1
	bO = Fn5609(m, j, p)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aj = p
		ak = E
		al = o
		am = B
		an = C
		ao = n
		ap = F
		aq = D
		ar = q
		as = 0
		goto a
	}
	Q = bO
	goto V
W:
	aJ = Q
	goto X
s:
	aK = o + 4
	G = F + 1
	aL = base.B2i32(uint32(G) < uint32(r))
	if uint32(G) < uint32(r) {
		aE = aL
		E = r
		o = aK
		F = G
		aF = q
		goto n
	}
	aM = aL
	aN = aK
	aO = G
	goto t
v:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6053(m, bU)
	a = m.M
	b = m.StepsLeft
	aV = e + 8
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	aW = aV
	goto w
y:
	m.StepsLeft = b - 1
	bW = Fn5609(m, j, h)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bX = m.G1
	if bX == aX {
		aj = R
		ak = S
		al = T
		am = s
		an = H
		ao = U
		ap = V
		aq = W
		ar = X
		as = aX
		goto a
	}
	Y = bW
	goto z
A:
	Z = Y
	a1 = S
	aa = T
	a2 = H
	goto B
C:
	a3 = bY
	goto D
E:
	t = Z
	I = a1
	ab = aa
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(y == 2) != 0 {
		goto Z
	}
	a4 = I
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	a6 = t
	a7 = ab
ac:
	K = a6
	ad = a7
	goto F
Z:
	m.StepsLeft = b - 1
	b1 = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, j, I, h)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aj = t
		ak = I
		al = ab
		am = s
		an = H
		ao = U
		ap = V
		aq = W
		ar = X
		as = 2
		goto a
	}
	a4 = b1
	goto aa
ab:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		ae = t
		af = J
		goto H
	}
	ac = s & (t + 1)
	a5 = *(*int32)(unsafe.Add(a, uint32(J+ac<<2)))
	if a5 != 0 {
		t = ac
		I = a5
		ab = J
		goto Y
	}
	a6 = ac
	a7 = J
	goto ac
G:
	ba = K
	ai = ad + K<<2
	goto K
I:
	ag = af + ae<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		bc = ah
		bd = ag
		goto M
	}
	a8 = ah
	a9 = ag
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(ai))) = h
	bb = e + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b7 + 1
	m.StepsLeft = b
	return 0
N:
	if L != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return bc
ad:
	*(*int32)(unsafe.Add(a, uint32(bd))) = h
	goto ae
}
func Fn5669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, f int32
	var c, q, B, C, aj, r, s, a5, a6, a7, a8, a9, ba, bb, D, bc int32
	var bd, ak, be, E, t, bf, v, n, al, F, G, H, I, w, bg, J int32
	var o, am, bh, K, bi, bj, an, ao, ap, aq, bk, bl, bm, bn, x, ar int32
	var L, N, bo, as, i, at, au, j, av, aw, g, O, k, bp, bq, l int32
	var y, P, br, bs, z, u, bt, ax, bu, bv, bw, ay, A, az, aA, aB int32
	var aC, aD, aE, Q, R, S, T, U, V, bx, W, X, Y, Z, aa, ab int32
	var by, ac, ad, ae, af, ag, ah, bz, aF, bA, bB, bC, bD, bE, bF, bG int32
	var aG, bH, bI, bJ, bK, bL, bM, bN, aH, bO, bP, p, ai, bQ, aI, bR int32
	var bS, bT, bU, bV, bW, bX, bY, aJ, bZ, b0, b1, b2, b3, aK, b4, b5 int32
	var aL, aM, aN, aO, aP, aQ, aR, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	_, _ = bu, bR
	d = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = l0
	c = l1
	q = d
	B = d
	C = d
	aj = d
	r = d
	s = d
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	D = d
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	E = d
	t = aj
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	x = c
	ar = E
	L = B
	N = C
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	i = q
	at = L
	au = r
	j = s
p:
	av = x
	aw = ar
	g = at
	O = N
	k = au
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto r
	}
	z = av
	u = O
s:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(D == ax) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	aC = z
	aD = g
	aE = k
w:
	Q = aC
	R = i
	S = aD
	T = u
	U = aE
	V = j
b:
	bx = m.G1
	if bx == 0 {
		goto x
	}
y:
	W = Q
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
c:
	by = m.G1
	if by == 0 {
		goto z
	}
	ac = W
	ad = X
	ae = Y
	af = Z
	ag = aa
	ah = ab
d:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	m.StepsLeft = b
	return
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = aX
	c = aY
	q = a4
	B = aZ
	C = a0
	aj = a1
	r = a2
	s = a3
	goto h
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aR
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	D = bb
	goto j
k:
	bd = m.G0
	ak = bd - 16
	m.G0 = ak
	be = *(*int32)(unsafe.Add(a, uint32(f+200)))
	E = be - 103
	t = ak
	goto l
m:
	switch E {
	case 0, 2:
		goto D
	default:
	}
	v = f + 372
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	al = 0
	F = base.B2i32(c == al)
	if F == al {
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	x = base.B2i32(bn == 0)
	ar = n
	L = v
	N = F
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(f+372))) = c
	W = c
	X = q
	Y = B
	Z = C
	aa = r
	ab = s
	goto c
E:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + G
	if uint32(I) < uint32(H) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(I) < uint32(w) {
		goto F
	}
	if w != 0 {
		goto G
	}
	J = 4
H:
	if uint32(J) < uint32(w) {
		goto a
	}
	o = J
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(I) {
		goto J
	}
	am = c + 8
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	m.StepsLeft = b - 1
	K = Fn6055(m, bh, o<<2)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int32)(unsafe.Add(a, uint32(am))) = K
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bi
	ao = bj
	ap = K
K:
	aq = an << 2
	if aq != 0 {
		goto L
	}
M:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + bm
a:
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	W = c
	X = q
	Y = v
	Z = F
	aa = r
	ab = s
	goto c
F:
	bg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	an = G
	ao = H
	ap = bg
	goto K
G:
	J = w << 1
	goto H
J:
	if 0 <= o {
		o = o << 1
		goto I
	}
	goto a
L:
	bk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	base.MemoryCopy(m, ap+ao<<2, bk, aq)
	goto M
o:
	if x != 0 {
		Q = x
		R = q
		S = L
		T = N
		U = r
		V = s
		goto b
	}
	as = 0
	i = f + 372
	at = as
	au = as
	j = f + 264
	goto p
r:
	bq = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	l = *(*int32)(unsafe.Add(a, uint32(g+bq)))
	if l == 0 {
		Q = l
		R = i
		S = g
		T = O
		U = k
		V = j
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch y - 107 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		ac = l
		ad = i
		ae = g
		af = y
		ag = k
		ah = j
		goto d
	case 17:
		goto O
	default:
	}
	if y != 17 {
		ac = l
		ad = i
		ae = g
		af = y
		ag = k
		ah = j
		goto d
	}
	P = 16828094
f:
	br = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	z = bs
	u = br
	goto s
O:
	P = 16815608
	goto f
N:
	P = 16782146
	goto f
t:
	m.StepsLeft = b - 1
	bu = Fn5592(m, j, z, u, 143, t)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aL = z
		aM = i
		aN = g
		aO = u
		aP = k
		aQ = j
		aR = 0
		goto e
	}
	goto u
v:
	ay = g + 4
	A = k + 1
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = base.B2i32(uint32(A) < uint32(aA))
	if uint32(A) < uint32(aA) {
		av = aB
		aw = az
		g = ay
		O = u
		k = A
		goto q
	}
	aC = aB
	aD = ay
	aE = A
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f+372))) = 0
	goto y
z:
	m.G0 = t + 16
	m.StepsLeft = b
	return
A:
	aF = 0
	bA = m.G1
	if bA == 2 {
		goto P
	}
	aG = aF
Q:
	bH = m.G1
	if bH == 2 {
		goto R
	}
	aH = aF
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	ai = aG
U:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(aH == aI) != 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
Y:
	aK = 1
	b4 = m.G1
	if b4 == aK {
		aL = ac
		aM = ad
		aN = ae
		aO = af
		aP = ag
		aQ = ah
		aR = aK
		goto e
	}
	goto B
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aG = bG
	goto Q
Z:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aJ
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ai
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aJ
	goto Y
R:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aH = bN
	goto S
T:
	bP = m.G0
	p = bP - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 15885
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16792783
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(p))) = 16912678
	ai = p
	goto U
V:
	m.StepsLeft = b - 1
	bR = Fn6012(m, 17843864, 16936608, ai)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, by, bz, bA, bB, bC, H, bD, bE, bF, e, d, ae, bG, bH, bI int32
	var bJ, bK, bL, bM, af, bN, ag, bO, bP, ah, bQ, ai, aj, ak, al, am int32
	var an, ao, ap, c, bR, I, aq, ar, bS, bT, bU, as, bV, at, q, r int32
	var bW, J, f, au, bX, K, av, aw, ax, ay, az, bY, aA, bZ, b0, aB int32
	var s, t, b1, L, g, aC, b2, N, aD, aE, aF, aG, O, b3, b4, u int32
	var aH, b5, b6, aI, v, w, b7, P, h, aJ, b8, Q, aK, aL, aM, aN int32
	var aO, R, aP, b9, ca, aQ, aR, cb, aS, x, y, cc, S, i, aT, cd int32
	var T, aU, aV, aW, aX, aY, ce, aZ, a0, cf, a1, z, A, cg, U, j int32
	var a2, ch, V, a3, a4, a5, a6, a7, ci, cj, a8, B, C, ck, W, k int32
	var a9, cl, X, ba, bb, bc, bd, be, cm, cn, bf, D, E, co, Y, l int32
	var bg, cp, Z, bh, bi, bj, bk, cq, bl, bm, cr, cs, ct, cu, cv, cw int32
	var cx, bn, cy, cz, cA, cB, cC, cD, cE, bo, cF, cG, n, aa, cH, bp int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, bq, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, br, cY, cZ, c0, bs, F, G, c1, ab, o, bt, c2, ac, bu, bv int32
	var bw, bx, c3, c4, c5, c6, c7, c8, ad, c9, da, db int32
	_ = cI
	p = 0
	by = m.G1
	if by == 2 {
		goto n
	}
	e = l0
	d = l1
	ae = p
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	af = p
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	ao = p
	ap = p
	c = ae
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
u:
	cq = m.G1
	bl = 0
	if base.B2i32(cq == bl)|base.B2i32(af == bl) != 0 {
		goto v
	}
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
j:
	cX = m.G1
	if cX == 0 {
		goto y
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = bD
	d = bE
	ae = bF
	goto o
B:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	m.StepsLeft = b
	return
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	af = bM
	goto q
r:
	ag = e + 24
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bO != 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bP != 0 {
		goto k
	}
	ah = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = bQ
k:
	ai = 12
	aj = e + ai
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	if uint32(al) < uint32(ak) {
		goto C
	}
	am = al
D:
	*(*int32)(unsafe.Add(a, uint32(aj))) = am
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ao = an
	ap = an - 48
	c = ag
	goto s
C:
	am = ak
	goto D
t:
	switch ap {
	case 0:
		goto E
	case 1:
		goto F
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38:
		goto G
	case 37:
		goto H
	case 39:
		goto l
	default:
	}
	switch ao - 141 {
	case 0:
		goto I
	default:
	case 9:
		goto l
	}
G:
	goto u
l:
	be = e + 2
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	cn = cm & 65521
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(cn)
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	D = bf + 1
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(D) < uint32(E) {
		goto J
	}
	if E != 0 {
		goto K
	}
	Y = 4
L:
	if uint32(Y) < uint32(E) {
		goto c
	}
	l = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(D) {
		goto N
	}
	bg = c + 8
	cp = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	Z = Fn6055(m, cp, l<<2)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l
	*(*int32)(unsafe.Add(a, uint32(bg))) = Z
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bh
	bj = Z
	bk = bh + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	*(*int32)(unsafe.Add(a, uint32(bj+bi<<2))) = d
c:
	m.StepsLeft = b
	return
F:
	a7 = e + 2
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cj = ci & 65521
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(cj)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	B = a8 + 1
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(B) < uint32(C) {
		goto P
	}
	if C != 0 {
		goto Q
	}
	W = 4
R:
	if uint32(W) < uint32(C) {
		goto d
	}
	k = W
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(B) {
		goto T
	}
	a9 = c + 8
	cl = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	X = Fn6055(m, cl, k<<2)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	*(*int32)(unsafe.Add(a, uint32(a9))) = X
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = ba
	bc = X
	bd = ba + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	*(*int32)(unsafe.Add(a, uint32(bc+bb<<2))) = d
d:
	m.StepsLeft = b
	return
E:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if O == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if b3 != 1 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O+24)))
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	if u != 0 {
		goto V
	}
m:
	aH = e + 2
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	b6 = b5 & 65521
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(b6)
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aI + 1
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(v) < uint32(w) {
		goto W
	}
	if w != 0 {
		goto X
	}
	P = 4
Y:
	if uint32(P) < uint32(w) {
		goto e
	}
	h = P
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(v) {
		goto aa
	}
	aJ = c + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	Q = Fn6055(m, b8, h<<2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = aK
	aM = Q
	aN = aK + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM+aL<<2))) = d
e:
	m.StepsLeft = b
	return
H:
	az = 2
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+az))))
	if bY&az != 0 {
		goto b
	}
	aA = e + 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	b0 = bZ & 65521
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(b0)
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aB + 1
	if s == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(s) < uint32(t) {
		goto ac
	}
	if t != 0 {
		goto ad
	}
	L = 4
ae:
	if uint32(L) < uint32(t) {
		goto f
	}
	g = L
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(s) {
		goto ag
	}
	aC = c + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	N = Fn6055(m, b2, g<<2)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	*(*int32)(unsafe.Add(a, uint32(aC))) = N
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = aD
	aF = N
	aG = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF+aE<<2))) = d
f:
	m.StepsLeft = b
	return
I:
	I = d + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aq&16 == 0 {
		goto ai
	}
	as = aq
aj:
	bV = as&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bV)
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	q = at + 1
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(q) < uint32(r) {
		goto ak
	}
	if r != 0 {
		goto al
	}
	J = 4
am:
	if uint32(J) < uint32(r) {
		goto g
	}
	f = J
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(q) {
		goto ao
	}
	au = c + 8
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	K = Fn6055(m, bX, f<<2)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = av
	ax = K
	ay = av + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	*(*int32)(unsafe.Add(a, uint32(ax+aw<<2))) = d
g:
	m.StepsLeft = b
	return
ai:
	ar = e + 2
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bT = bS & 65533
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bT)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	as = bU
	goto aj
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = at
	ax = bW
	ay = q
	goto ap
al:
	J = r << 1
	goto am
ao:
	if 0 <= f {
		f = f << 1
		goto an
	}
	goto g
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aE = aB
	aF = b1
	aG = s
	goto ah
ad:
	L = t << 1
	goto ae
ag:
	if 0 <= g {
		g = g << 1
		goto af
	}
	goto f
V:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aO != 85 {
		goto aq
	}
	aY = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u+aY))))
	if ce&aY == 0 {
		goto j
	}
	aZ = 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e+aZ))))
	if a0&aZ == 0 {
		goto b
	}
	cf = a0&65523 | 8
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(cf)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = a1 + 1
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(z) < uint32(A) {
		goto ar
	}
	if A != 0 {
		goto as
	}
	U = 4
at:
	if uint32(U) < uint32(A) {
		goto h
	}
	j = U
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(z) {
		goto av
	}
	a2 = c + 8
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	V = Fn6055(m, ch, j<<2)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	*(*int32)(unsafe.Add(a, uint32(a2))) = V
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = a3
	a5 = V
	a6 = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	*(*int32)(unsafe.Add(a, uint32(a5+a4<<2))) = d
h:
	m.StepsLeft = b
	return
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aL = aI
	aM = b7
	aN = v
	goto ab
X:
	P = w << 1
	goto Y
aa:
	if 0 <= h {
		h = h << 1
		goto Z
	}
	goto e
aq:
	if aO != 141 {
		goto j
	}
	R = 2
	aP = u + R
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	ca = b9&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(ca)
	aQ = e + R
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if aR&R == 0 {
		goto b
	}
	cb = aR&65523 | 8
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(cb)
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aS + 1
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(x) < uint32(y) {
		goto ax
	}
	if y != 0 {
		goto ay
	}
	S = 4
az:
	if uint32(S) < uint32(y) {
		goto i
	}
	i = S
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(x) {
		goto aB
	}
	aT = c + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b - 1
	T = Fn6055(m, cd, i<<2)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i
	*(*int32)(unsafe.Add(a, uint32(aT))) = T
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = aU
	aW = T
	aX = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	*(*int32)(unsafe.Add(a, uint32(aW+aV<<2))) = d
i:
	m.StepsLeft = b
	return
ax:
	cc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aV = aS
	aW = cc
	aX = x
	goto aC
ay:
	S = y << 1
	goto az
aB:
	if 0 <= i {
		i = i << 1
		goto aA
	}
	goto i
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a4 = a1
	a5 = cg
	a6 = z
	goto aw
as:
	U = A << 1
	goto at
av:
	if 0 <= j {
		j = j << 1
		goto au
	}
	goto h
P:
	ck = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bb = a8
	bc = ck
	bd = B
	goto U
Q:
	W = C << 1
	goto R
T:
	if 0 <= k {
		k = k << 1
		goto S
	}
	goto d
J:
	co = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bi = bf
	bj = co
	bk = D
	goto O
K:
	Y = E << 1
	goto L
N:
	if 0 <= l {
		l = l << 1
		goto M
	}
	goto c
v:
	bm = 0
	cr = m.G1
	if cr == 2 {
		goto aD
	}
	bn = bm
aE:
	cy = m.G1
	if cy == 2 {
		goto aF
	}
	bo = bm
aG:
	cF = m.G1
	if cF == 0 {
		goto aH
	}
	aa = bn
aI:
	cH = m.G1
	bp = 0
	if base.B2i32(cH == bp)|base.B2i32(bo == bp) != 0 {
		goto aJ
	}
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
aM:
	cV = m.G1
	if cV == 1 {
		goto B
	}
	goto w
aD:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bn = cx
	goto aE
aN:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bq
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aa
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bq
	goto aM
aF:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bo = cE
	goto aG
aH:
	cG = m.G0
	n = cG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 5345
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16853879
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(n))) = 16912591
	aa = n
	goto aI
aJ:
	m.StepsLeft = b - 1
	cI = Fn6012(m, 17843864, 16936608, aa)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	br = e + 2
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	cZ = cY & 65521
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(cZ)
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	F = bs + 1
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(F) < uint32(G) {
		goto aO
	}
	if G != 0 {
		goto aP
	}
	ab = 4
aQ:
	if uint32(ab) < uint32(G) {
		goto a
	}
	o = ab
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(F) {
		goto aS
	}
	bt = c + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.StepsLeft = b - 1
	ac = Fn6055(m, c2, o<<2)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = bu
	bw = ac
	bx = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	*(*int32)(unsafe.Add(a, uint32(bw+bv<<2))) = d
a:
	goto A
aO:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bv = bs
	bw = c1
	bx = F
	goto aT
aP:
	ab = G << 1
	goto aQ
aS:
	if 0 <= o {
		o = o << 1
		goto aR
	}
	goto a
	goto a
}
func Fn5713(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, d, b int32
	var N, O, P, j, k, aq, ar, as, at, au, av, aw, f, ax, ay, Q int32
	var R, t, l, u, az, aA, S, aB, aC, aD, aE, aF, aG, v, w, aH int32
	var F, aI, aJ, aK, aL, aM, y, aN, aO, aP, aQ, G, g, z, T, aR int32
	var aS, aT, aU, aV, aW, aX, U, aY, aZ, V, x, W, a0, a1, X, a2 int32
	var H, a3, Y, a4, a5, a6, a7, a8, a9, ba, bb, bc, A, bd, be, bf int32
	var Z, bg, bh, bi, bj, bk, aa, I, bl, ab, J, bm, bn, bo, bp, B int32
	var ac, bq, br, ad, bs, C, D, E, bt, bu, bv, K, bw, L, bx, by int32
	var bz, bA, bB, n, o, p, q, r, s, bC, bD, bE, bF, bG, bH, h int32
	var bI, bJ, bK int32
	var bL, bM, bN, bO int64
	_, _ = a4, by
	i = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	d = l0
	b = l1
	N = i
	O = i
	P = i
	j = i
	k = i
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	f = i
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	t = N
	l = O
	u = P
j:
	az = m.G1
	if az == 0 {
		goto k
	}
l:
	aA = m.G1
	S = 0
	if base.B2i32(aA == S)|base.B2i32(f == S) != 0 {
		goto m
	}
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	v = t
	w = l
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	aa = v
	I = w
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	J = aa
z:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	B = J
	ac = I
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	C = ac
	D = j
	E = k
F:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	K = B
H:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	L = b
J:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	bA = m.G1
	if bA == 0 {
		goto M
	}
c:
	bB = m.G1
	if bB == 0 {
		goto N
	}
O:
	m.StepsLeft = c
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aj
	b = ap
	N = ak
	O = al
	P = am
	j = ao
	k = an
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = s
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 28
	m.StepsLeft = c
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto h
i:
	ay = m.G0
	Q = ay - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(b+200)))
	t = R
	l = R - 5
	u = Q
	goto j
k:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 35, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 82, 83, 84, 85, 86, 87, 89, 90, 91, 92, 93, 94, 95, 97, 99, 101, 102, 103, 104, 113:
	default:
		B = t
		ac = l
		goto D
	case 12, 17, 19, 20, 21, 25, 26, 28, 45, 46, 48, 54, 55, 56, 108, 109, 110, 111, 114, 120, 127, 131, 136, 138, 140, 146, 147, 151, 152, 153, 154, 155:
		aa = t
		I = l
		goto x
	case 60:
		goto p
	}
	goto l
m:
	m.StepsLeft = c - 1
	Fn5627(m, b)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		n = b
		o = t
		p = l
		q = j
		r = k
		s = 0
		goto a
	}
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b+196)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	bL = *(*int64)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bL
	goto c
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b+208)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+204)))
	v = aG
	w = aF
	goto r
s:
	F = 0
	aI = m.G1
	if aI == 2 {
		goto P
	}
	G = b
	g = v
	z = w
	T = F
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	U = F
S:
	aY = m.G1
	if aY == 0 {
		goto T
	}
	x = T
	W = F
U:
	a0 = m.G1
	if a0 == 0 {
		goto V
	}
	H = G
W:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(U == Y) != 0 {
		goto X
	}
b:
	a6 = m.G1
	if a6 == 0 {
		goto Y
	}
d:
	Z = 1
	bg = m.G1
	if bg == Z {
		n = b
		o = v
		p = w
		q = j
		r = k
		s = Z
		goto a
	}
	goto t
P:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	G = aN
	g = aO
	z = aP
	T = aQ
	goto Q
Z:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(A))) = H
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto d
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto S
T:
	aZ = m.G0
	V = aZ - 16
	m.G0 = V
	x = V
	W = base.B2i32(z-g != 2)
	goto U
V:
	if W != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a1 != 95 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if X == 48 {
		goto b
	}
	m.StepsLeft = c - 1
	a2 = Fn5562(m, X)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	H = G + 264
	goto W
X:
	m.StepsLeft = c - 1
	a4 = Fn5592(m, H, g, z, 211, x)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto Z
	}
	goto b
Y:
	m.G0 = x + 16
	goto d
u:
	m.StepsLeft = c - 1
	Fn5627(m, b)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		n = b
		o = v
		p = w
		q = j
		r = k
		s = 2
		goto a
	}
	goto v
w:
	bk = *(*int32)(unsafe.Add(a, uint32(b+196)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	bM = *(*int64)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bM
	goto c
y:
	ab = b + 4
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8
	J = ab
	goto z
A:
	m.StepsLeft = c - 1
	Fn5627(m, b)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		n = b
		o = J
		p = I
		q = j
		r = k
		s = 3
		goto a
	}
	goto B
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b+196)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	bN = *(*int64)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bN
	goto c
E:
	br = *(*int32)(unsafe.Add(a, uint32(b+208)))
	ad = b + 204
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = ad
	D = bs
	E = br
	goto F
G:
	m.StepsLeft = c - 1
	bu = Fn5600(m, B)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		n = b
		o = B
		p = C
		q = D
		r = E
		s = 4
		goto a
	}
	K = bu
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	L = b + 264
	goto J
K:
	m.StepsLeft = c - 1
	by = Fn5592(m, L, D, E, 63, u)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = L
		o = K
		p = C
		q = D
		r = E
		s = 5
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = 163
	bO = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bO
	goto c
N:
	m.G0 = u + 16
	goto O
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aS, aT, aU, aV, aW, g, aX, aY, aZ, a0, a1, a2, a3, a4, e int32
	var f, d, am, R, v, w, an, a5, a6, a7, a8, a9, ba, bb, o, bc int32
	var ao, ap, S, p, bd, aq, be, bf, l, bg, x, bh, bi, bj, y, z int32
	var A, bk, T, bl, bm, bn, bo, bp, bq, br, U, bs, ar, h, as, bt int32
	var bu, bv, bw, at, bx, by, bz, au, bA, bB, av, bC, bD, bE, bF, bG int32
	var aw, ax, bH, ay, az, aA, aB, bI, bJ, V, W, bK, aC, X, q, bL int32
	var c, B, n, i, bM, bN, bO, Y, bP, aD, r, bQ, Z, aE, bR, bS int32
	var C, bT, bU, s, t, u, aF, bV, bW, bX, D, E, aa, ab, bY, aG int32
	var bZ, b0, b1, b2, b3, ac, b4, b5, b6, F, ad, ae, b7, b8, b9, ca int32
	var cb, cc, cd, ce, aH, cf, cg, aI, ch, ci, cj, ck, cl, cm, cn, af int32
	var co, cp, cq, aJ, cr, ag, cs, aK, aL, aM, aN, ct, cu, ah, cv, aO int32
	var cw, cx, cy, cz, cA, G, cB, cC, cD, cE, ai, aj, H, aP, cF, cG int32
	var cH, cI, cJ, cK, cL, aQ, cM, cN, ak, al, cO, aR, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, I, cY, cZ, c0, c1, c2, J, K, L, N, O int32
	var P, Q, c3, c4, c5, c6, c7, c8, j, c9, da, db int32
	var dc, dd int64
	_ = cP
	k = 0
	aS = m.G1
	if aS == 2 {
		goto h
	}
	e = l0
	f = l1
	d = l2
	am = k
	R = k
	v = k
	w = k
	an = k
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	o = k
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	S = am
	p = an
m:
	bd = m.G1
	aq = 0
	if base.B2i32(bd == aq)|base.B2i32(o == aq) != 0 {
		goto n
	}
	l = S
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	x = base.B2i32(l == 0)
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	y = l
	z = x
	A = v
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	ay = y
u:
	az = ay
	aA = z
	aB = A
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	c = az
	B = aA
	n = aB
	i = w
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	D = e
	E = f
	aa = B
	ab = i
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ag = D
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	aK = ag
	aL = E
	aM = aa
	aN = ab
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	ah = aK
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aX
	f = a4
	d = aY
	am = aZ
	R = a0
	v = a1
	w = a2
	an = a3
	goto i
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = p
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto k
l:
	ao = m.G0
	ap = ao - 16
	m.G0 = ap
	S = ao
	p = ap
	goto m
n:
	m.StepsLeft = b - 1
	be = Fn5663(m, e, f)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		J = e
		K = f
		L = S
		N = R
		O = v
		P = w
		Q = 0
		goto a
	}
	l = be
	goto o
p:
	x = R
	goto q
r:
	if x != 0 {
		az = l
		aA = x
		aB = v
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	y = bj
	z = e + 264
	A = bi
	goto s
t:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto J
	}
	U = T
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	h = T
	as = T
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	bw = m.G1
	at = 0
	if base.B2i32(bw == at)|base.B2i32(U == at) != 0 {
		goto O
	}
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(U == 1) != 0 {
		goto R
	}
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	bH = m.G1
	if bH == ax {
		J = e
		K = f
		L = y
		N = z
		O = A
		P = w
		Q = ax
		goto a
	}
	ay = aw
	goto u
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = av
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	aw = 0
	goto d
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	U = br
	goto K
L:
	m.StepsLeft = b - 1
	ar = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	h = ar
	as = base.B2i32(ar == 0)
	goto M
N:
	if as == 0 {
		goto U
	}
V:
	aw = base.B2i32(h != 0)
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bv
	m.StepsLeft = b - 1
	Fn5589(m, z, h)
	a = m.M
	b = m.StepsLeft
	goto V
O:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		av = 0
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	au = 1
	bA = m.G1
	if bA == au {
		av = au
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bJ == 133 {
		goto W
	}
	V = 0
X:
	W = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if W != 0 {
		goto Y
	}
Z:
	aC = V | 256
aa:
	X = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = b - 1
	q = Fn6052(m, X)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q-4))))
	if bL&3 == 0 {
		goto c
	}
	if X == 0 {
		goto c
	}
	base.MemoryFill(m, q, int32(0), X)
c:
	c = q
	B = aC
	n = W
	i = base.B2i32(q == 0)
	goto x
W:
	V = 32
	goto X
Y:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if bK != 12 {
		aC = V
		goto aa
	}
	goto Z
y:
	if i != 0 {
		aK = e
		aL = f
		aM = B
		aN = i
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(B)
	bN = 19
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	if n != 0 {
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bR != 0 {
		goto ac
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C != 0 {
		goto ad
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	s = C
	t = i
	u = bU
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aF = 16
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = f
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bV
	dc = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = dc
	*(*int32)(unsafe.Add(a, uint32(c+60))) = n
	bW = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bX
	dd = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(c+52))) = dd
	D = e + 316
	E = c + 28
	aa = s
	ab = t
	goto z
ab:
	aD = 12
	r = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+aD)))
	if bQ == 0 {
		s = r
		t = i
		u = r
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(r) < uint32(Z) {
		goto ae
	}
	aE = r
af:
	s = r
	t = Z
	u = aE
	goto b
ae:
	aE = Z
	goto af
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	s = Y
	t = i
	u = bS
	goto b
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(C+12)))
	s = C
	t = i
	u = bT
	goto b
A:
	aG = 2
	bZ = m.G1
	if bZ == aG {
		goto ag
	}
	F = D
	ad = 16868006
	ae = aG
ah:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	aH = 0
aj:
	if base.B2i32(b7 == 0)|base.B2i32(aH == 0) != 0 {
		goto ak
	}
	aI = F
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cr = m.G1
	if cr == 1 {
		J = D
		K = E
		L = c
		N = aa
		O = n
		P = ab
		Q = 2
		goto a
	}
	ag = aJ
	goto B
ag:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	F = b4
	ad = b5
	ae = b6
	goto ah
an:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 12
	aJ = 0
	goto f
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aH = ce
	goto aj
ak:
	m.StepsLeft = b - 1
	cf = Fn5569(m, F, ad, ae, 2)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto an
	}
	aI = cf
	goto al
am:
	aJ = aI
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	m.G0 = p + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = 64
	cu = *(*int32)(unsafe.Add(a, _consts[79]))
	ah = cu
	goto F
G:
	aO = 0
	cw = m.G1
	if cw == 2 {
		goto ao
	}
	ai = ah
	aj = 16925499
	H = p
	aP = aO
ap:
	cF = m.G1
	if cF == 2 {
		goto aq
	}
	aQ = aO
ar:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	al = aP
at:
	cO = m.G1
	aR = 0
	if base.B2i32(cO == aR)|base.B2i32(aQ == aR) != 0 {
		goto au
	}
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		J = ah
		K = aL
		L = c
		N = aM
		O = n
		P = aN
		Q = 3
		goto a
	}
	goto H
ao:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ai = cB
	aj = cC
	H = cD
	aP = cE
	goto ap
ax:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = al
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	goto g
aq:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = cL
	goto ar
as:
	cN = m.G0
	ak = cN - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = H
	al = ak
	goto at
au:
	m.StepsLeft = b - 1
	cP = Fn5876(m, ai, aj, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ax
	}
	goto av
aw:
	m.G0 = al + 16
	goto g
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5931(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aU, aV, aW, aX, aY, l, aZ, a0, a1, a2, f, ad, ae, n, a3 int32
	var a4, a5, a6, a7, a8, a9, o, ba, bb, af, p, g, bc, h, bd, ag int32
	var ah, be, bf, H, bg, q, ai, bh, bi, r, s, bj, aj, bk, bl, bm int32
	var bn, bo, i, bp, bq, br, bs, bt, t, u, v, I, ak, bu, bv, bw int32
	var bx, by, bz, bA, J, bB, bC, K, w, x, bD, y, bE, al, am, bF int32
	var bG, L, bH, N, bI, bJ, an, bK, ao, ap, bL, aq, ar, bM, bN, bO int32
	var bP, bQ, bR, j, bS, bT, bU, as, at, bV, au, z, av, aw, bW, ax int32
	var O, P, bX, bY, A, bZ, b0, b1, b2, b3, b4, ay, b5, b6, B, Q int32
	var b7, b8, b9, ca, cb, cc, cd, ce, az, cf, cg, ch, ci, cj, R, ck int32
	var cl, cm, C, aA, c, cn, co, cp, cq, cr, cs, ct, aB, cu, cv, D int32
	var cw, E, cx, aC, F, cy, S, e, aD, aE, aF, aG, T, aH, aI, aJ int32
	var U, aK, aL, cz, k, aM, V, cA, aN, cB, cC, aO, cD, cE, cF, cG int32
	var cH, cI, cJ, W, cK, cL, cM, aP, cN, X, cO, aQ, cP, cQ, cR, cS int32
	var cT, cU, aR, cV, cW, cX, Y, cY, aS, aT, cZ, Z, aa, ab, ac, c0 int32
	var c1, c2, c3, c4, c5, G, c6, c7, c8 int32
	d = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	f = l0
	ad = d
	ae = d
	n = d
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	o = d
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	p = ad
	g = ae
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	h = p
o:
	bd = m.G1
	ag = 0
	if base.B2i32(bd == ag)|base.B2i32(o == ag) != 0 {
		goto p
	}
	H = f
q:
	bg = m.G1
	if bg == 0 {
		z = H
		av = h
		aw = n
		goto r
	}
	q = H
	ai = h
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	r = ai
	s = n
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	au = q
w:
	z = au
	av = r
	aw = s
r:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	O = av
	P = aw
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	A = O
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aS = A
C:
	aT = aS
D:
	cZ = m.G1
	if cZ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aZ
	ad = a2
	ae = a0
	n = a1
	goto i
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ac
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	m.StepsLeft = b
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = a9
	goto k
l:
	bb = m.G0
	af = bb - 16
	m.G0 = af
	p = 0
	g = af
	goto m
n:
	if p != 0 {
		q = f
		ai = p
		goto s
	}
	h = g + 12
	goto o
p:
	ah = 1
	m.StepsLeft = b - 1
	be = Fn5921(m, f, h, 17882164, 17882168, ah)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ah {
		Z = f
		aa = h
		ab = n
		ac = 0
		goto c
	}
	H = be
	goto q
t:
	bi = *(*int32)(unsafe.Add(a, _consts[80]))
	r = g + 12
	s = bi
	goto u
v:
	aj = 0
	bk = m.G1
	if bk == 2 {
		goto F
	}
	t = q
	u = r
	v = 17882164
	I = s
	ak = aj
G:
	bu = m.G1
	if bu == 2 {
		goto H
	}
	J = aj
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	w = I
	x = ak
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
	y = w
M:
	bE = m.G1
	al = 0
	if base.B2i32(bE == al)|base.B2i32(J == al) != 0 {
		goto N
	}
	L = y
O:
	bH = m.G1
	if bH == 0 {
		ap = L
		goto P
	}
	N = L
Q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(J == 1) != 0 {
		goto R
	}
	ao = N
S:
	ap = ao
P:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bV = m.G1
	if bV == at {
		Z = q
		aa = r
		ab = s
		ac = at
		goto c
	}
	au = as
	goto w
F:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = bp
	u = bt
	v = bq
	I = br
	ak = bs
	goto G
f:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ar
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	as = 0
	goto e
H:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	J = bA
	goto I
J:
	bC = m.G0
	K = bC - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	w = 0
	x = K
	goto K
L:
	if w != 0 {
		N = w
		goto Q
	}
	y = x + 12
	goto M
N:
	am = 0
	m.StepsLeft = b - 1
	bF = Fn5921(m, t, u, v, y, am)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aq = y
		ar = am
		goto f
	}
	L = bF
	goto O
R:
	m.StepsLeft = b - 1
	bJ = Fn5937(m, t, u, v)
	a = m.M
	b = m.StepsLeft
	an = 1
	bK = m.G1
	if bK == an {
		aq = N
		ar = an
		goto f
	}
	ao = bJ
	goto S
T:
	m.G0 = x + 16
	as = ap
	goto e
x:
	ax = -1
	O = ax
	P = base.B2i32(z != ax)
	goto y
z:
	if P != 0 {
		bY = *(*int32)(unsafe.Add(a, _consts[81]))
		A = bY
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	aT = O
	goto D
B:
	b0 = m.G1
	if b0 == 2 {
		goto U
	}
	B = A
	Q = z
V:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	az = 0
X:
	if base.B2i32(b7 == 0)|base.B2i32(az == 0) != 0 {
		goto Y
	}
	X = B
Z:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		Z = z
		aa = A
		ab = P
		ac = 2
		goto c
	}
	aS = Y
	goto C
U:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	B = b6
	Q = b5
	goto V
ab:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = B
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	Y = 0
	goto d
W:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	az = ce
	goto X
Y:
	cf = m.G1
	if cf == 2 {
		goto ac
	}
	C = Q
	aA = d
	c = B
ad:
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	aB = d
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	V = aA
ah:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(aB == aN) != 0 {
		goto ai
	}
	aO = C
aj:
	cD = m.G1
	if cD == 0 {
		aP = aO & 65535
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		goto ab
	}
	X = aP
	goto Z
ac:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	C = ck
	aA = cm
	c = cl
	goto ad
ak:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto g
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aB = ct
	goto af
ag:
	if c&3 == 0 {
		e = c
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cv == 0 {
		goto al
	}
	D = c + 1
	if D&3 == 0 {
		e = D
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cw == 0 {
		k = D
		goto b
	}
	E = c + 2
	if E&3 == 0 {
		e = E
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cx == 0 {
		k = E
		goto b
	}
	aC = 3
	F = c + aC
	if F&aC == 0 {
		e = F
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cy == 0 {
		k = F
		goto b
	}
	S = c + 4
	if S&3 != 0 {
		k = S
		goto b
	}
	e = S
a:
	aD = e - 5
	aE = e - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	T = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = T
		goto am
	}
	aJ = aG
	U = T
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cz != 0 {
		aJ = aL
		U = U + aK
		goto an
	}
	k = aL
b:
	aM = k - c
ao:
	V = aM
	goto ah
al:
	aM = 0
	goto ao
ai:
	m.StepsLeft = b - 1
	cB = m.Wasi_snapshot_preview1.Path_unlink_file(m, C, c, V)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto ak
	}
	aO = cB
	goto aj
aa:
	aQ = 0
	if X == aQ {
		Y = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = X
	Y = -1
	goto d
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return aT
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, b, q int32
	var j, Q, R, S, T, aL, aM, aN, aO, aP, aQ, aR, B, aS, aT, aU int32
	var g, C, U, V, W, aV, r, D, k, s, X, Y, aW, Z, aa, aX int32
	var aY, aZ, a0, a1, l, a2, a3, a4, a5, a6, ab, ac, n, E, F, a7 int32
	var a8, a9, ba, bb, bc, bd, ad, be, bf, ae, af, o, G, bg, t, bh int32
	var ag, bi, bj, H, bk, bl, ah, I, bm, bn, bo, bp, bq, br, bs, p int32
	var bt, bu, bv, ai, bw, J, bx, u, by, aj, bz, bA, bB, bC, bD, v int32
	var bE, bF, bG, bH, K, L, N, ak, bI, bJ, bK, bL, bM, bN, bO, al int32
	var bP, bQ, h, O, w, x, bR, am, an, bS, bT, y, bU, ao, bV, ap int32
	var bW, bX, bY, bZ, b0, b1, z, b2, b3, b4, aq, ar, b5, as, i, b6 int32
	var at, b7, au, av, A, b8, aw, b9, P, ax, ay, ca, cb, cc, cd, ce int32
	var cf, f, cg, ch, ci int32
	d = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	b = l0
	q = l1
	j = l2
	Q = d
	R = d
	S = d
	T = d
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	B = d
i:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto j
	}
	aU = m.G0
	g = aU - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	V = 0
	W = j - base.B2i32(C != V)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = C
	D = U
	k = g
	s = aV
	X = base.B2i32(W == V)
k:
	if X != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	u = r
o:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
	as = u
q:
	i = as
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = aE
	q = aF
	j = aG
	Q = aH
	R = aK
	S = aI
	T = aJ
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ay
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = c
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = aR
	goto i
j:
	r = Q
	D = R
	k = S
	s = T
	X = 0
	goto k
l:
	Y = aS
	goto m
n:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(B == Z) != 0 {
		goto t
	}
	J = r
u:
	bx = m.G1
	if bx == 0 {
		i = J
		goto r
	}
	u = J
	goto o
t:
	aa = 2
	aX = m.G1
	if aX == aa {
		goto v
	}
	ab = d
	ac = d
	n = aa
	E = s
	F = k
w:
	a7 = m.G1
	if a7 == 2 {
		goto x
	}
	ad = d
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	af = 0
	o = ab
	G = ac
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	t = G
C:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(ad == ag) != 0 {
		goto D
	}
	H = n
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	ah = t
G:
	I = ah
b:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		ax = r
		ay = 0
		goto a
	}
	J = ai
	goto u
v:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = a6
	ac = a5
	n = a4
	E = a2
	F = a3
	goto w
I:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	ai = 0
	goto c
x:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto y
z:
	bf = m.G0
	ae = bf - 16
	m.G0 = ae
	af = base.B2i32(0 <= n)
	o = ae
	G = -1
	goto A
B:
	if af != 0 {
		t = o + 12
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	I = G
	goto b
D:
	m.StepsLeft = c - 1
	bi = Fn5909(m, E, F, n, t)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto I
	}
	H = bi
	goto E
F:
	if H == 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
		ah = bl
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = H
	I = -1
	goto b
H:
	m.G0 = o + 16
	ai = I
	goto c
p:
	aj = 0
	bz = m.G1
	if bz == 2 {
		goto J
	}
	K = s
	L = D
	N = u
	ak = aj
K:
	bI = m.G1
	if bI == 2 {
		goto L
	}
	al = aj
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	O = L
	w = N
	x = ak
O:
	bR = m.G1
	am = 0
	if base.B2i32(bR == am)|base.B2i32(al == am) != 0 {
		goto P
	}
	y = w
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	b5 = m.G1
	if b5 == ar {
		ax = u
		ay = ar
		goto a
	}
	as = aq
	goto q
J:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = bE
	L = bF
	N = bG
	ak = bH
	goto K
S:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	aq = 0
	goto d
L:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	al = bO
	goto M
N:
	bQ = m.G0
	h = bQ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	O = h + 8
	w = h + 4
	x = h
	goto O
P:
	an = 1
	m.StepsLeft = c - 1
	bS = Fn5909(m, K, O, an, w)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == an {
		goto S
	}
	y = bS
	goto Q
R:
	if y != 0 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ap = bV
U:
	m.G0 = x + 16
	aq = ap
	goto d
T:
	if y == 76 {
		goto V
	}
	ao = y
W:
	*(*int32)(unsafe.Add(a, _consts[29])) = ao
	ap = -1
	goto U
V:
	ao = 8
	goto W
s:
	at = 0
	if i <= at {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(i) <= uint32(av) {
		goto Y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + (i - av)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b8 != 0 {
		goto Z
	}
aa:
	P = j
e:
	m.G0 = k + 16
	m.StepsLeft = c
	return P
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto ab
	}
	au = 16
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 | au
	P = at
	goto e
ab:
	au = 32
	goto ac
Y:
	P = i
	goto e
Z:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + aw
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(q+j-aw))) = uint8(b9)
	goto aa
}
func Fn6008(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, z, V, u, g int32
	var h, a8, a9, ba, bb, bc, bd, be, e, bf, al, bg, A, B, bh, bi int32
	var C, bj, am, bk, bl, an, ao, v, bm, bn, D, bo, bp, E, bq, br int32
	var ap, bs, W, bt, aq, ar, X, bu, as, Y, F, bv, at, c, w, au int32
	var av, x, bw, aw, bx, G, y, by, bz, H, bA, ax, bB, bC, ay, bD int32
	var az, aA, aB, I, J, K, bE, bF, L, bG, aC, bH, aD, bI, N, O int32
	var P, Q, bJ, Z, aE, aF, aa, aG, aH, aI, bK, d, aJ, aK, ab, ac int32
	var bL, aL, bM, R, ad, bN, bO, S, bP, aM, bQ, bR, aN, bS, aO, ae int32
	var bT, aP, aQ, af, ag, ah, bU, bV, ai, bW, aR, bX, bY, aS, i, j int32
	var k, l, n, o, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7 int32
	var b8, q, r, T, b9, aT, aU, aV, U, aW, aj, ak, ca, aX, s int64
	_ = ca
	t = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	z = l0
	V = t
	u = t
	g = t
	h = t
	q = 0
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	e = t
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	A = z
	B = V
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	C = A
l:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(e == am) != 0 {
		goto m
	}
	an = B
n:
	ao = C
	v = an
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	D = ao
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	E = D
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	W = E
u:
	bt = m.G1
	if bt != 0 {
		goto v
	}
	aq = W | v
w:
	ar = W
	X = aq
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	Y = ar
	F = u
z:
	bv = m.G1
	if F != 0 {
		goto A
	}
	at = 1
B:
	if at != 0 {
		goto C
	}
	aF = Y
	aa = X
	aG = F
	aH = g
	aI = h
	aW = q
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	d = aF
	aJ = aa
	aK = aG
	ab = aH
	ac = aI
	aj = aW
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	R = aJ
	ad = aK
H:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	S = R
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aN = S
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	ae = aN
b:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	af = ae
	ag = ad
	ah = ab
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ai = af
	ak = aj
Q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
c:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = a3
	V = a7
	u = a4
	g = a5
	h = a6
	q = b8
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = o
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto h
i:
	if z != 0 {
		d = z
		aJ = V
		aK = u
		ab = g
		ac = h
		aj = q
		goto F
	}
	al = 0
	bg = *(*int32)(unsafe.Add(a, _consts[82]))
	A = base.B2i32(bg == al)
	B = al
	goto j
k:
	if A != 0 {
		ao = A
		v = B
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, _consts[82]))
	C = bi
	goto l
m:
	m.StepsLeft = b - 1
	bk = Fn6008(m, C)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = C
		j = B
		k = u
		l = g
		n = h
		s = q
		o = 0
		goto a
	}
	an = bk
	goto n
p:
	bn = *(*int32)(unsafe.Add(a, _consts[83]))
	D = base.B2i32(bn == 0)
	goto q
r:
	if D != 0 {
		ar = D
		X = v
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, _consts[83]))
	E = bp
	goto s
t:
	m.StepsLeft = b - 1
	br = Fn6008(m, E)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		i = E
		j = v
		k = u
		l = g
		n = h
		s = q
		o = ap
		goto a
	}
	W = br
	goto u
v:
	aq = v
	goto w
y:
	as = *(*int32)(unsafe.Add(a, _consts[84]))
	Y = as
	F = base.B2i32(as == 0)
	goto z
A:
	at = bv
	goto B
C:
	c = Y
	w = X
	au = F
	av = g
	x = h
	r = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto U
	}
	G = au
	y = av
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	H = G
X:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	ay = H
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	I = ay
	J = y
	K = x
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	L = I
	T = r
ad:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	aT = T
af:
	aD = L
	aU = aT
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
ai:
	N = w
	O = aD
	P = J
	Q = K
	U = aU
d:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aE = c
ak:
	aF = aE
	aa = N
	aG = O
	aH = P
	aI = Q
	aW = U
	goto D
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = base.B2i32(aw == bx)
	y = aw
	goto V
W:
	if G != 0 {
		N = w
		O = G
		P = y
		Q = x
		U = r
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bz
	goto X
Y:
	ax = 0
	m.StepsLeft = b - 1
	bB = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, ax)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = c
		j = w
		k = H
		l = y
		n = x
		s = r
		o = 2
		goto a
	}
	ay = bB
	goto Z
aa:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = aA
		J = aB
		K = base.B2i32(aA == aB)
		goto ab
	}
	N = -1
	O = az
	P = y
	Q = x
	U = r
	goto d
ac:
	if K != 0 {
		aD = I
		aU = r
		goto ag
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = bF
	T = base.I64_extend_i32_s(I - J)
	goto ad
ae:
	aC = 1
	m.StepsLeft = b - 1
	b9 = m.T0[L].(func(*base.Module, int32, int64, int32) int64)(m, c, T, aC)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == aC {
		i = c
		j = w
		k = L
		l = J
		n = K
		s = T
		o = 3
		goto a
	}
	aT = b9
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aV
	goto ai
aj:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 0 {
		c = Z
		w = N
		au = O
		av = P
		x = Q
		r = U
		goto T
	}
	aE = Z
	goto ak
E:
	m.StepsLeft = b
	return aa
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = base.B2i32(aL == bM)
	ad = aL
	goto H
I:
	if R != 0 {
		ae = R
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	S = bO
	goto J
K:
	aM = 0
	m.StepsLeft = b - 1
	bQ = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, aM)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = d
		j = S
		k = ad
		l = ab
		n = ac
		s = aj
		o = 4
		goto a
	}
	aN = bQ
	goto L
M:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aO != 0 {
		ae = aO
		goto b
	}
	m.StepsLeft = b
	return -1
N:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = base.B2i32(aP == aQ)
	ag = aP
	ah = aQ
	goto O
P:
	if af != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = bV
	ak = base.I64_extend_i32_s(ag - ah)
	goto Q
R:
	aR = 1
	m.StepsLeft = b - 1
	ca = m.T0[ai].(func(*base.Module, int32, int64, int32) int64)(m, d, ak, aR)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aR {
		i = d
		j = ai
		k = ag
		l = ah
		n = ac
		s = ak
		o = 5
		goto a
	}
	goto c
S:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aX
	m.StepsLeft = b
	return aS
}
