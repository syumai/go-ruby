package p93

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p83"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, b, s, f, a1 int32
	var F, ce, cf, cg, ch, ci, cj, ck, g, cl, G, cm, H, cn, a2, ac int32
	var a3, co, cp, ad, cq, a4, cr, I, ae, af, a5, cs, ag, a6, ah, a7 int32
	var ai, ct, cu, y, cv, cw, a8, cx, cy, aj, cz, ak, al, am, cA, a9 int32
	var ba, an, cB, bb, ao, cC, bc, cD, cE, bd, be, bf, bg, bh, ap, v int32
	var cF, aq, bi, ar, J, cG, bj, bk, as, w, cH, at, cI, bl, cJ, K int32
	var cK, cL, au, cM, cN, cO, L, cP, cQ, bm, N, av, cR, O, cS, aw int32
	var cT, cU, ax, cV, cW, bn, cX, ay, bo, az, cY, P, cZ, aA, c0, c1 int32
	var Q, c2, c3, bp, t, bq, br, e, c4, c5, aB, c6, R, bs, bt, aC int32
	var S, c7, c8, c9, aD, da, aE, bu, bv, bw, db, h, dc, T, dd, bx int32
	var by, de, df, dg, bz, bA, bB, dh, bC, di, dj, bD, bE, bF, dk, bG int32
	var dl, dm, U, z, dn, bH, do, aF, V, dp, W, X, A, bI, dq, aG int32
	var bJ, aH, bK, aI, dr, ds, B, dt, du, bL, dv, dw, Y, bM, dx, aJ int32
	var bN, bO, bP, aK, aL, aM, dy, bQ, aN, dz, dA, aO, dB, aP, bR, bS int32
	var bT, dC, d, i, k, j, dD, C, dE, bU, bV, dF, dG, aQ, dH, bW int32
	var dI, aR, aS, dJ, Z, aT, aU, bX, dK, aV, bY, aW, bZ, aX, dL, dM int32
	var D, dN, dO, b0, dP, dQ, aY, dR, aa, b1, dS, aZ, b2, dT, dU, a0 int32
	var dV, b3, dW, u, dX, l, n, o, p, q, r, dY, dZ, d0, d1, d2 int32
	var d3, E, d4, d5, d6 int32
	ab = 0
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	b = l0
	s = l1
	f = l2
	a1 = ab
	F = ab
j:
	ce = m.G1
	if ce == 2 {
		goto k
	}
	g = ab
l:
	cl = m.G1
	if cl != 0 {
		goto m
	}
	G = base.B2i32(f == 0)
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	H = G
p:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(g == a2) != 0 {
		goto q
	}
	ad = F
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	bb = H
	ao = ad
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	be = s
	bf = bb
	bg = ao
v:
	bh = be
	ap = bf
	v = bg
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	ar = bh
	J = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	as = ar
	w = J
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	K = as
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	au = K
E:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	L = au
G:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	bm = L
I:
	N = bm
	av = w
e:
	cR = m.G1
	if cR != 0 {
		goto J
	}
	O = 0
K:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	ax = N
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	ay = ax
	bo = O
	az = v
O:
	cY = m.G1
	if cY != 0 {
		goto P
	}
	P = 0
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	Q = f
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bp = Q
U:
	t = ay
	bq = bp
	br = P
	e = az
V:
	c4 = m.G1
	if c4 == 0 {
		goto W
	}
	aB = bq
X:
	c6 = m.G1
	if c6|aB == 0 {
		goto Y
	}
	aC = aB
	S = br
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aD = aC
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
	bu = aD
ad:
	bv = bu
	bw = S
ae:
	db = m.G1
	if db == 0 {
		goto af
	}
	aF = bv
	V = bw
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	aK = aF
	aL = V
	aM = e
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	aO = b
ak:
	dB = m.G1
	if dB == 0 {
		goto al
	}
	aP = aO
	bR = aK
	bS = aL
	bT = aM
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	d = aP
	i = bR
	k = bS
	j = bT
b:
	dD = m.G1
	if dD != 0 {
		goto ao
	}
	C = 0
ap:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aQ = i
ar:
	dH = m.G1
	if dH == 0 {
		goto as
	}
	aR = aQ
	aS = j
at:
	dJ = m.G1
	if dJ == 0 {
		goto au
	}
	b1 = aR
av:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	a0 = d
ax:
	dV = m.G1
	if dV == 0 {
		goto ay
	}
	b3 = a0
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
aB:
	u = C
c:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = b9
	s = cd
	f = ca
	a1 = cb
	F = cc
	goto j
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = c
	return 0
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto l
m:
	G = a1
	goto n
o:
	if G != 0 {
		bb = G
		ao = F
		goto t
	}
	H = 0
	goto p
q:
	ac = 1
	a3 = 0
	m.StepsLeft = c - 1
	co = Fn586(m, b, 16777378, ac, ac, a3)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == ac {
		l = b
		n = s
		o = f
		p = H
		q = F
		r = a3
		goto a
	}
	ad = co
	goto r
s:
	if ad == 0 {
		u = H
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == cr {
		goto aD
	}
	ak = a4
aE:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = ak + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = 0
	if a9 < al {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA + ba
	an = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an + 1
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == 10 {
		bh = s
		ap = am
		v = an
		goto w
	}
	t = s
	bq = f
	br = am
	e = an
	goto V
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aD:
	I = b + 116
	ae = b + 124
	af = b + 120
	a5 = 0
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = cs - ag
	if 1073741822 < a6 {
		aj = a5
		goto f
	}
	ah = 1
	a7 = a6 << (uint(ah) % 32)
	if uint32(a7) <= uint32(ah) {
		goto aI
	}
	ai = a7
aJ:
	if ag != 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	cu = Fn9751(m, ai)
	a = m.M
	c = m.StepsLeft
	y = cu
aL:
	if y == 0 {
		aj = a5
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y + (cv - cw)
	a8 = 1
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y + (cx-cy)<<(uint(a8)%32)
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	aj = a8
f:
	if aj == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	ak = cz
	goto aE
aI:
	ai = ah
	goto aJ
aK:
	m.StepsLeft = c - 1
	ct = Fn9754(m, ag, ai)
	a = m.M
	c = m.StepsLeft
	y = ct
	goto aL
aF:
	ba = al
	goto aG
u:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = base.B2i32(bc != 10)
	if bc != 10 {
		ay = s
		bo = cD
		az = ao
		goto O
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	be = bd
	bf = cE
	bg = bd - 1
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	aq = ap - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ar = bi
	J = aq
	goto y
z:
	if f != 0 {
		N = ar
		av = J
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = base.B2i32(bj == 0)
	if bj == 0 {
		N = bk
		av = J
		goto e
	}
	as = bk
	w = 0
	goto A
B:
	at = 0
	m.StepsLeft = c - 1
	cI = Fn586(m, b, 16955375, at, at, at)
	a = m.M
	c = m.StepsLeft
	bl = 1
	cJ = m.G1
	if cJ == bl {
		l = b
		n = as
		o = f
		p = w
		q = v
		r = bl
		goto a
	}
	K = cI
	goto C
D:
	cL = base.B2i32(K == 0)
	if K == 0 {
		u = w
		goto c
	}
	au = cL
	goto E
F:
	m.StepsLeft = c - 1
	cN = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = b
		n = au
		o = f
		p = w
		q = v
		r = 2
		goto a
	}
	L = cN
	goto G
H:
	cQ = base.B2i32(L == 0)
	if L == 0 {
		u = w
		goto c
	}
	bm = cQ
	goto I
J:
	O = av
	goto K
L:
	aw = 0
	m.StepsLeft = c - 1
	cT = Fn586(m, b, 16777334, aw, aw, aw)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = b
		n = N
		o = f
		p = O
		q = v
		r = 3
		goto a
	}
	ax = cT
	goto M
N:
	if ax == 0 {
		u = O
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = cW - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	m.StepsLeft = c
	return 1
P:
	P = bo
	goto Q
R:
	aA = 0
	m.StepsLeft = c - 1
	c0 = Fn586(m, b, 16955375, aA, aA, aA)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = b
		n = ay
		o = f
		p = P
		q = az
		r = 4
		goto a
	}
	Q = c0
	goto S
T:
	c3 = base.B2i32(Q == 0)
	if Q == 0 {
		u = P
		goto c
	}
	bp = c3
	goto U
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = c5
	goto X
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bt = base.B2i32(bs <= R)
	if bs <= R {
		bv = bt
		bw = R
		goto ae
	}
	aC = bt
	S = R
	goto Z
aa:
	m.StepsLeft = c - 1
	c8 = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		l = b
		n = t
		o = aC
		p = S
		q = e
		r = 5
		goto a
	}
	aD = c8
	goto ab
ac:
	if aD == 0 {
		goto aM
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE != 0 {
		d = b
		i = aE
		k = S
		j = e
		goto b
	}
	bu = aE
	goto ad
aM:
	m.StepsLeft = c
	return 0
af:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	T = dc - 5
	switch T {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		d = b
		i = h
		k = T
		j = e
		goto b
	case 4:
		goto aQ
	}
d:
	dn = base.B2i32(128 < uint32(z))
	if 128 < uint32(z) {
		d = b
		i = dn
		k = U
		j = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aF = bH
	V = base.B2i32(bH != do)
	goto ag
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bE = base.B2i32(bD-h < 112)
	if bD-h < 112 {
		d = b
		i = h
		k = bE
		j = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dk = base.B2i32(bF != 10)
	if bF != 10 {
		d = b
		i = dk
		k = bE
		j = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bG
	z = bG + (dl + dm)
	goto d
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = base.B2i32(bz-h < 112)
	if bz-h < 112 {
		d = b
		i = h
		k = bA
		j = e
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dh = base.B2i32(bB != 8)
	if bB != 8 {
		d = b
		i = dh
		k = bA
		j = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	di = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bC
	z = bC + (di + dj)
	goto d
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bx != 0 {
		d = b
		i = bx
		k = T
		j = e
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+216))
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = by
	z = by + (de + (df + dg))
	goto d
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = T
	z = dd
	goto d
ah:
	if V == 0 {
		goto aR
	}
	aJ = aF
	bN = V
	bO = e
aS:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 9
	bP = aJ + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	aK = bP
	aL = bN
	aM = bO
	goto ai
aR:
	W = b + 84
	X = b + 92
	A = b + 88
	bI = 0
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	bJ = dq - aG
	if 1073741822 < bJ {
		Y = bI
		goto g
	}
	aH = 1
	bK = bJ << (uint(aH) % 32)
	if uint32(bK) <= uint32(aH) {
		goto aT
	}
	aI = bK
aU:
	if aG != 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	ds = Fn9751(m, aI)
	a = m.M
	c = m.StepsLeft
	B = ds
aW:
	if B == 0 {
		Y = bI
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B + (dt - du)
	bL = 1
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + (dv-dw)<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	Y = bL
g:
	bM = base.B2i32(Y == 0)
	if Y == 0 {
		aP = b
		bR = X
		bS = bM
		bT = A
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	aJ = dx
	bN = bM
	bO = A
	goto aS
aT:
	aI = aH
	goto aU
aV:
	m.StepsLeft = c - 1
	dr = Fn9754(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	B = dr
	goto aW
aj:
	bQ = 0
	aN = 1
	m.StepsLeft = c - 1
	dz = Fn584(m, b, t, bQ, bQ, aN, aN)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == aN {
		l = b
		n = t
		o = aK
		p = aL
		q = aM
		r = 6
		goto a
	}
	aO = dz
	goto ak
al:
	m.StepsLeft = c
	return aO
an:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	m.StepsLeft = c
	return 0
ao:
	C = k
	goto ap
aq:
	bU = 1
	bV = 0
	m.StepsLeft = c - 1
	dF = Fn586(m, d, 16937945, bU, bV, bV)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bU {
		l = d
		n = t
		o = i
		p = C
		q = j
		r = 7
		goto a
	}
	aQ = dF
	goto ar
as:
	if aQ == 0 {
		u = C
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aR = bW
	aS = base.B2i32(bW != dI)
	goto at
au:
	if aS == 0 {
		goto aX
	}
	aa = aR
aY:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aa + 4
	b1 = aa
	goto av
aX:
	Z = d + 84
	aT = d + 92
	aU = d + 88
	bX = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = dK - aV
	if 1073741822 < bY {
		aY = bX
		goto h
	}
	aW = 1
	bZ = bY << (uint(aW) % 32)
	if uint32(bZ) <= uint32(aW) {
		goto aZ
	}
	aX = bZ
a0:
	if aV != 0 {
		goto a1
	}
	m.StepsLeft = c - 1
	dM = Fn9751(m, aX)
	a = m.M
	c = m.StepsLeft
	D = dM
a2:
	if D == 0 {
		aY = bX
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D + (dN - dO)
	b0 = 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = D + (dP-dQ)<<(uint(b0)%32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	aY = b0
h:
	if aY == 0 {
		b3 = d
		goto az
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = dR
	goto aY
aZ:
	aX = aW
	goto a0
a1:
	m.StepsLeft = c - 1
	dL = Fn9754(m, aV, aX)
	a = m.M
	c = m.StepsLeft
	D = dL
	goto a2
aw:
	aZ = 0
	b2 = 1
	m.StepsLeft = c - 1
	dT = Fn584(m, d, t, aZ, aZ, b2, aZ)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == b2 {
		l = d
		n = t
		o = b1
		p = C
		q = aS
		r = 8
		goto a
	}
	a0 = dT
	goto ax
ay:
	m.StepsLeft = c
	return a0
aA:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	goto aB
aC:
	m.StepsLeft = c
	return u
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, bq, br, b, c int32
	var g, au, av, aw, A, bs, bt, bu, bv, bw, bx, by, r, bz, bA, ax int32
	var bB, n, s, B, bC, ay, bD, az, bE, aA, bF, bG, t, bH, T, bI int32
	var bJ, aB, aC, C, bK, aD, bL, D, U, V, aE, bM, W, aF, X, aG int32
	var Y, bN, bO, u, bP, bQ, aH, bR, bS, Z, bT, E, aI, bU, aJ, aK int32
	var bV, aL, F, aa, bW, aM, ab, G, H, bX, bY, aN, bZ, I, b0, ac int32
	var ad, v, b1, b2, aO, ae, aP, h, o, aQ, aR, b3, af, b4, aS, ag int32
	var w, b5, b6, b7, ah, b8, J, b9, ca, aT, aU, aV, aW, i, x, cb int32
	var aX, cc, cd, aY, ce, aZ, cf, a0, cg, ai, aj, ch, K, L, y, a1 int32
	var ci, ak, a2, al, a3, am, cj, ck, z, cl, cm, a4, cn, co, an, cp int32
	var N, a5, ao, ap, cq, a6, cr, cs, aq, ct, a7, a8, cu, j, ar, cv int32
	var cw, a9, cx, cy, ba, cz, cA, bb, bc, cB, cC, as, bd, cD, cE, at int32
	var cF, be, bf, e, cG, O, P, Q, R, S, cH, cI, cJ, cK, cL, cM int32
	var k, cN, cO, cP int32
	var cQ, l, cR, cS, p, cT, cU, cV, cW int64
	q = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	b = l0
	c = l1
	g = l2
	au = q
	av = q
	aw = q
	A = q
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	r = q
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	n = au
	s = av
	B = aw
m:
	bC = m.G1
	if s != 0 {
		goto n
	}
	ay = 1
o:
	if ay != 0 {
		goto p
	}
	F = n
	aa = s
q:
	bW = m.G1
	if F != 0 {
		goto r
	}
	aM = 1
s:
	if aM == 0 {
		ac = F
		ad = aa
		v = A
		goto c
	}
	ab = F
	G = aa
	H = A
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	I = ab
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	ac = I
	ad = G
	v = H
c:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto x
	}
	aO = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == aO {
		e = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = ae
	o = aP
	aQ = base.B2i32(aP == 11)
y:
	if aQ != 0 {
		goto z
	}
	aR = 1
A:
	if aR == 0 {
		j = h
		ar = o
		goto d
	}
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	ag = g
	w = o
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	ah = ag
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	aT = ah
	aU = h
	aV = w
G:
	aW = aT
	i = aU
	x = aV
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	ai = aW
	aj = i
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	ao = aj
	ap = x
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 3) != 0 {
		goto M
	}
	aq = ap
N:
	ct = m.G1
	if ct == 0 {
		e = aq
		goto a
	}
	a7 = ao
	a8 = aq
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	j = a7
	ar = a8
d:
	cv = m.G1
	if cv == 0 {
		goto Q
	}
	as = j
	bd = ar
R:
	cD = m.G1
	if cD == 0 {
		goto S
	}
	bf = bd
T:
	e = bf
a:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 28
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bl
	c = br
	g = bm
	au = bn
	av = bo
	aw = bp
	A = bq
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = S
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = R
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = d
	return 0
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	r = by
	goto k
l:
	bA = m.G0
	ax = bA - 32
	m.G0 = ax
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = bB
	s = base.B2i32(g == 0)
	B = ax
	goto m
n:
	ay = bC
	goto o
p:
	bD = m.G1
	if n != 0 {
		goto V
	}
	az = 1
W:
	if az == 0 {
		T = n
		goto e
	}
	bE = m.G1
	aA = 0
	if base.B2i32(bE == aA)|base.B2i32(r == aA) != 0 {
		goto X
	}
	t = n
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	T = t
e:
	bI = m.G1
	if bI != 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aB = bJ
ab:
	aC = T
	C = aB
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	F = aC
	aa = C
	goto q
V:
	az = bD
	goto W
X:
	m.StepsLeft = d - 1
	bF = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = g
		P = n
		Q = s
		R = A
		S = 0
		goto b
	}
	t = bF
	goto Y
Z:
	if t != 0 {
		T = t
		goto e
	}
	aC = t
	C = 0
	goto ac
aa:
	aB = s
	goto ab
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aD == bL {
		goto ae
	}
	E = aD
af:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = E + 12
	aI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	cQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = aJ + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = base.B2i32(bV == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	ab = aL
	G = aK
	H = aI
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ae:
	D = b + 208
	U = b + 216
	V = b + 212
	aE = 0
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = bM - W
	if 1073741822 < aF {
		Z = aE
		goto f
	}
	X = 1
	aG = aF << (uint(X) % 32)
	if uint32(aG) <= uint32(X) {
		goto ah
	}
	Y = aG
ai:
	if W != 0 {
		goto aj
	}
	m.StepsLeft = d - 1
	bO = Fn9751(m, Y)
	a = m.M
	d = m.StepsLeft
	u = bO
ak:
	if u == 0 {
		Z = aE
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(U))) = u + (bP - bQ)
	aH = 1
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(V))) = u + (bR-bS)<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	Z = aH
f:
	if Z == 0 {
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	E = bT
	goto af
ah:
	Y = X
	goto ai
aj:
	m.StepsLeft = d - 1
	bN = Fn9754(m, W, Y)
	a = m.M
	d = m.StepsLeft
	u = bN
	goto ak
r:
	aM = bW
	goto s
u:
	m.StepsLeft = d - 1
	bY = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		O = g
		P = ab
		Q = G
		R = H
		S = aN
		goto b
	}
	I = bY
	goto v
w:
	if I != 0 {
		ac = I
		ad = G
		v = H
		goto c
	}
	e = 0
	goto a
x:
	h = ac
	o = ad
	aQ = v
	goto y
z:
	aR = b1
	goto A
B:
	if g != 0 {
		aW = g
		i = h
		x = o
		goto H
	}
	if o != 15 {
		as = h
		bd = o
		goto R
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aS = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	ag = aS
	w = af
	goto C
D:
	m.StepsLeft = d - 1
	b6 = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		O = ag
		P = h
		Q = w
		R = v
		S = 2
		goto b
	}
	ah = b6
	goto E
F:
	if ah == 0 {
		e = w
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b9 = base.B2i32(J == 0)
	if J == 0 {
		e = w
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	aT = b9
	aU = J
	aV = ca
	goto G
I:
	switch x - 11 {
	case 0:
		j = i
		ar = x
		goto d
	default:
	case 5:
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ai = base.B2i32(a0 != cg)
	aj = a0
	goto J
al:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = l
	cR = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cR
	cc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cc
	cS = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cS
	cd = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	aY = 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 40
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cf == 2)
	e = aY
	goto a
K:
	if ai == 0 {
		goto am
	}
	N = aj
	a5 = x
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N + 4
	ao = N
	ap = a5
	goto L
am:
	K = b + 192
	L = b + 200
	y = b + 196
	a1 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	a2 = ci - ak
	if 1073741822 < a2 {
		an = a1
		goto g
	}
	al = 1
	a3 = a2 << (uint(al) % 32)
	if uint32(a3) <= uint32(al) {
		goto ao
	}
	am = a3
ap:
	if ak != 0 {
		goto aq
	}
	m.StepsLeft = d - 1
	ck = Fn9751(m, am)
	a = m.M
	d = m.StepsLeft
	z = ck
ar:
	if z == 0 {
		an = a1
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z + (cl - cm)
	a4 = 1
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + (cn-co)<<(uint(a4)%32)
	*(*int32)(unsafe.Add(a, uint32(K))) = z
	an = a4
g:
	if an == 0 {
		a7 = L
		a8 = y
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	N = cp
	a5 = y
	goto an
ao:
	am = al
	goto ap
aq:
	m.StepsLeft = d - 1
	cj = Fn9754(m, ak, am)
	a = m.M
	d = m.StepsLeft
	z = cj
	goto ar
M:
	a6 = 0
	m.StepsLeft = d - 1
	cr = Fn632(m, b, c, a6, a6)
	a = m.M
	d = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		O = ai
		P = ao
		Q = ap
		R = v
		S = 3
		goto b
	}
	aq = cr
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
Q:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a9 = cw - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a9
	cx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx - 12
	cy = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cz
	cT = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cT
	cA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cA
	cU = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb + 40
	bc = 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB + bc
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cC == 2)
	e = bc
	goto a
S:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	at = cE - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = at
	cF = *(*int32)(unsafe.Add(a, uint32(at)+8))
	be = *(*int32)(unsafe.Add(a, uint32(as)+24))
	cV = *(*int64)(unsafe.Add(a, uint32(as)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16887531
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16975651
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = be
	bf = 0
	goto T
U:
	m.G0 = B + 32
	m.StepsLeft = d
	return e
}
func Fn696(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var b, a9, ba, aq, bb, bc, bd, be, bf, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bg, bh, ar, e, j, cD, as, cE, bi, bj, at, cF, cG int32
	var v, bk, c, bl, bm, w, cH, cI, cJ, cK, s, x, y, cL, bn, bo int32
	var cM, bp, cN, cO, bq, au, av, aw, cP, P, k, z, ax, cQ, br, bs int32
	var cR, cS, cT, cU, cV, Q, cW, cX, cY, cZ, R, ay, az, bt, c0, c1 int32
	var c2, c3, c4, c5, c6, bu, c7, c8, aA, c9, bv, da, db, bw, dc, dd int32
	var de, df, dg, dh, di, S, dj, dk, dl, bx, dm, aB, dn, do, T, A int32
	var dp, aC, dq, dr, by, ds, dt, du, bz, U, bA, aD, aE, dv, bB, bC int32
	var dw, bD, dx, dy, bE, aF, aG, aH, dz, V, t, B, aI, dA, bF, dB int32
	var dC, dD, dE, dF, W, dG, dH, dI, dJ, X, aJ, aK, bG, dK, dL, dM int32
	var dN, dO, dP, dQ, bH, dR, dS, aL, dT, bI, dU, dV, bJ, dW, dX, dY int32
	var dZ, d0, d1, d2, Y, d3, d4, d5, bK, d6, aM, d7, d8, Z, C, d9 int32
	var bL, ea, eb, bM, ec, ed, aN, aa, bN, aO, aP, ee, bO, bP, ef, bQ int32
	var eg, eh, bR, aQ, aR, aS, ei, ab, u, E, aT, ej, bS, ek, el, em int32
	var en, eo, ac, ep, eq, er, es, ad, aU, aV, bT, et, eu, ev, ew, ex int32
	var ey, ez, bU, eA, eB, aW, eC, bV, eD, eE, bW, eF, eG, eH, eI, eJ int32
	var eK, eL, ae, eM, eN, eO, bX, eP, aX, eQ, eR, af, F, eS, bY, eT int32
	var eU, bZ, eV, eW, eX, b0, b1, ag, G, H, ah, eY, ai, b2, aY, aZ int32
	var eZ, b3, a0, e0, b4, e1, e2, b5, a1, a2, a3, a4, e3, aj, a5, D int32
	var I, ak, e4, b6, e5, e6, e7, e8, e9, al, fa, fb, fc, fd, am, a6 int32
	var a7, b7, fe, ff, fg, fh, fi, fj, fk, b8, fl, fm, a8, fn, b9, fo int32
	var fp, ca, fq, fr, fs, ft, fu, fv, fw, an, fx, fy, fz, cb, fA, ao int32
	var fB, fC, ap, fD, cc, fE, fF, cd, fG, fH, fI, J, K, L, N, O int32
	var fJ, ce, fK, fL, fM, fN, cf, fO, fP, l, n, o, p, q, r, fQ int32
	var fR, fS, fT, fU, fV, h, fW, fX, fY int32
	i = 0
	cg = m.G1
	if cg == 2 {
		goto n
	}
	b = l0
	a9 = i
	ba = i
	aq = 1
	bb = i
	bc = i
	bd = i
	be = i
	bf = i
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	g = i
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	ar = a9
	e = bd
	j = be
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	bi = ar
	bj = ba
	at = aq
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	v = bf
w:
	bk = bi
	c = bj
	bl = at
	bm = bb
	w = bc
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cH = m.G1
	if cH == 0 {
		goto y
	}
	s = bk
	x = bl
	y = bm
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	P = s
	k = x
	z = y
	ax = w
B:
	cQ = m.G1
	br = 0
	if base.B2i32(cQ == br)|base.B2i32(g == br) != 0 {
		goto C
	}
	aB = P
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	T = aB
	A = ax
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	by = T
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	U = by
	bA = k
	aD = z
	aE = A
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	V = U
	t = bA
	B = aD
	aI = aE
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	aM = V
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	Z = aM
	C = aI
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bM = Z
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	aa = bM
	bN = t
	aO = B
	aP = C
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	ab = aa
	u = bN
	E = aO
	aT = aP
V:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	aX = ab
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	af = aX
	F = aT
Z:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	bZ = af
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	b1 = bZ
ad:
	ag = b1
	G = u
	H = E
	ah = F
e:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	ai = ag
	b2 = G
	aY = H
	aZ = ah
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	aj = ai
	a5 = c
	D = b2
	I = aY
	ak = aZ
ah:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	ao = a5
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	ap = aj
al:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	cd = ap
an:
	fG = m.G1
	if fG == 0 {
		goto ao
	}
	J = cd
	K = ao
	L = D
	N = I
	O = ak
c:
	fJ = m.G1
	if fJ == 0 {
		goto ap
	}
aq:
	fK = m.G1
	if fK == 0 {
		goto d
	}
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
d:
	fO = m.G1
	if fO == 0 {
		goto at
	}
b:
	fP = m.G1
	if fP == 0 {
		goto au
	}
av:
	m.StepsLeft = d
	return
n:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	co = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = cl
	a9 = ct
	ba = cm
	aq = cs
	bb = cn
	bc = co
	bd = cp
	be = cq
	bf = cr
	goto o
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = r
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	m.StepsLeft = d
	return
p:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto q
r:
	cC = m.G0
	bg = cC + -64
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = base.B2i32(bh == 0)
	e = bg
	j = bh
	goto s
t:
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cE = base.B2i32(as == 0)
	if as == 0 {
		goto b
	}
	bi = cE
	bj = as
	at = base.B2i32(aq == 0)
	goto u
v:
	if at != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cG
	goto w
y:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	s = cK
	x = int32(uint32(cJ)>>8)&127 - 14
	y = cI
	goto z
A:
	switch x {
	case 0:
	case 1:
		U = s
		bA = x
		aD = y
		aE = w
		goto J
	case 2:
		aa = s
		bN = x
		aO = y
		aP = w
		goto T
	default:
		ai = s
		b2 = x
		aY = y
		aZ = w
		goto af
	}
	bn = 0
	if s != y {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != s {
		au = bn
		av = 0
		aw = bo
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq + bp
	au = cO
	av = cM
	aw = bq
f:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	P = cP
	k = au
	z = av
	ax = aw
	goto B
aw:
	au = bn
	av = 0
	aw = w
	goto f
C:
	bs = 0
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	R = 16854487
	ay = 13
	az = P
	bt = bs
ay:
	c0 = m.G1
	if c0 == 2 {
		goto az
	}
	bu = bs
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	aA = bt
aC:
	c9 = m.G1
	bv = 0
	if base.B2i32(c9 == bv)|base.B2i32(bu == bv) != 0 {
		goto aD
	}
	bw = R
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		l = P
		n = c
		o = k
		p = z
		q = ax
		r = 0
		goto a
	}
	aB = bx
	goto D
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cW
	ay = cX
	az = cY
	bt = cZ
	goto ay
aG:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bx = 0
	goto g
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bu = c6
	goto aA
aB:
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn7417(m, aA, R, ay, az)
	a = m.M
	d = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aG
	}
	bw = da
	goto aE
aF:
	bx = bw
	goto g
E:
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	T = e + 16
	A = do
	goto F
G:
	aC = 1
	m.StepsLeft = d - 1
	dq = Fn8516(m, A, v, aC, T)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == aC {
		l = T
		n = c
		o = k
		p = z
		q = A
		r = aC
		goto a
	}
	by = dq
	goto H
I:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	du = dt | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(du)
	bz = base.B2i32(k == 0)
	if k == 0 {
		J = bz
		K = c
		L = k
		N = z
		O = A
		goto c
	}
	ag = bz
	G = k
	H = z
	ah = A
	goto e
K:
	bB = 0
	if U != aD {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC != U {
		aF = bB
		aG = 0
		aH = bC
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE + bD
	aF = dy
	aG = dw
	aH = bE
h:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	V = dz
	t = aF
	B = aG
	aI = aH
	goto L
aH:
	aF = bB
	aG = 0
	aH = aE
	goto h
M:
	bF = 0
	dB = m.G1
	if dB == 2 {
		goto aI
	}
	X = 16785534
	aJ = 12
	aK = V
	bG = bF
aJ:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	bH = bF
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	aL = bG
aN:
	dT = m.G1
	bI = 0
	if base.B2i32(dT == bI)|base.B2i32(bH == bI) != 0 {
		goto aO
	}
	bJ = X
aP:
	dW = m.G1
	if dW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = m.G1
	if d6 == 1 {
		l = V
		n = c
		o = t
		p = B
		q = aI
		r = 2
		goto a
	}
	aM = bK
	goto N
aI:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dG
	aJ = dH
	aK = dI
	bG = dJ
	goto aJ
aR:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bK = 0
	goto i
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bH = dQ
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn7417(m, aL, X, aJ, aK)
	a = m.M
	d = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aR
	}
	bJ = dU
	goto aP
aQ:
	bK = bJ
	goto i
O:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	Z = e + 32
	C = d8
	goto P
Q:
	bL = 1
	m.StepsLeft = d - 1
	ea = Fn8516(m, C, v, bL, Z)
	a = m.M
	d = m.StepsLeft
	eb = m.G1
	if eb == bL {
		l = Z
		n = c
		o = t
		p = B
		q = C
		r = 3
		goto a
	}
	bM = ea
	goto R
S:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	aN = ed | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aN)
	if t != 0 {
		ag = aN
		G = t
		H = B
		ah = C
		goto e
	}
	J = aN
	K = c
	L = t
	N = B
	O = C
	goto c
U:
	bO = 0
	if aa != aO {
		goto aS
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bP != aa {
		aQ = bO
		aR = 0
		aS = bP
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ + eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR + bQ
	aQ = eh
	aR = ef
	aS = bR
j:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ab = ei
	u = aQ
	E = aR
	aT = aS
	goto V
aS:
	aQ = bO
	aR = 0
	aS = aP
	goto j
W:
	bS = 0
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	ad = 16836264
	aU = 12
	aV = ab
	bT = bS
aU:
	et = m.G1
	if et == 2 {
		goto aV
	}
	bU = bS
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	aW = bT
aY:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bU == bV) != 0 {
		goto aZ
	}
	bW = ad
a0:
	eF = m.G1
	if eF == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		l = ab
		n = c
		o = u
		p = E
		q = aT
		r = 4
		goto a
	}
	aX = bX
	goto X
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ep
	aU = eq
	aV = er
	bT = es
	goto aU
a2:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aW
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	bX = 0
	goto k
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bU = ez
	goto aW
aX:
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn7417(m, aW, ad, aU, aV)
	a = m.M
	d = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a2
	}
	bW = eD
	goto a0
a1:
	bX = bW
	goto k
Y:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aX
	af = e + 48
	F = eR
	goto Z
aa:
	bY = 1
	m.StepsLeft = d - 1
	eT = Fn8516(m, F, v, bY, af)
	a = m.M
	d = m.StepsLeft
	eU = m.G1
	if eU == bY {
		l = af
		n = c
		o = u
		p = E
		q = F
		r = 5
		goto a
	}
	bZ = eT
	goto ab
ac:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	eX = eW | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(eX)
	b0 = base.B2i32(u == 0)
	if u == 0 {
		J = b0
		K = c
		L = u
		N = E
		O = F
		goto c
	}
	b1 = b0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	J = ag
	K = c
	L = G
	N = H
	O = ah
	goto c
ag:
	b3 = 0
	if ai != aY {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a0 != ai {
		a1 = c
		a2 = b3
		a3 = 0
		a4 = a0
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5 + b4
	a1 = b5
	a2 = e2
	a3 = e0
	a4 = a0
l:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aj = e3
	a5 = a1
	D = a2
	I = a3
	ak = a4
	goto ah
a3:
	a1 = c
	a2 = b3
	a3 = 0
	a4 = aZ
	goto l
ai:
	b6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto a4
	}
	am = 16883803
	a6 = 15
	a7 = aj
	b7 = b6
a5:
	fe = m.G1
	if fe == 2 {
		goto a6
	}
	b8 = b6
a7:
	fl = m.G1
	if fl == 0 {
		goto a8
	}
	a8 = b7
a9:
	fn = m.G1
	b9 = 0
	if base.B2i32(fn == b9)|base.B2i32(b8 == b9) != 0 {
		goto ba
	}
	ca = am
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		l = aj
		n = a5
		o = D
		p = I
		q = ak
		r = 6
		goto a
	}
	ao = cb
	goto aj
a4:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	fb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = fa
	a6 = fb
	a7 = fc
	b7 = fd
	goto a5
bd:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	cb = 0
	goto m
a6:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b8 = fk
	goto a7
a8:
	fm = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn7417(m, a8, am, a6, a7)
	a = m.M
	d = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bd
	}
	ca = fo
	goto bb
bc:
	cb = ca
	goto m
ak:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = fC
	goto al
am:
	cc = 1
	m.StepsLeft = d - 1
	fE = Fn8516(m, ap, v, cc, e)
	a = m.M
	d = m.StepsLeft
	fF = m.G1
	if fF == cc {
		l = ap
		n = ao
		o = D
		p = I
		q = ak
		r = 7
		goto a
	}
	cd = fE
	goto an
ao:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(fI)
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto d
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ce != 0 {
		bk = J
		c = ce
		bl = L
		bm = N
		w = O
		goto x
	}
	goto aq
as:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM < fN {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cf == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = j
	goto b
au:
	m.G0 = e - -64
	goto av
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var o, p, K, L, N, q, e, r, s, b, t, O, P, f, k, Q int32
	var a0, R, l, a1, S, T, u, U, V, a2, W, a3, a4, X, Y, a5 int32
	var v, Z, c, a6, aa, ab, ac, w, ad, ae, a7, af, a8, a9, ag, ah int32
	var ba, x, n, ai, bb, aj, y, z, ak, al, bc, am, bd, be, an, ao int32
	var g, A, B, ap, aq, ar, bf, as, bg, bh, at, bi, bj, au, av, C int32
	var D, aw, ax, bk, ay, bl, bm, az, aA, h, E, F, aB, aC, aD, bn int32
	var aE, bo, bp, aF, bq, br, aG, G, H, aH, aI, bs, aJ, bt, bu, aK int32
	var aL, i, I, J, aM, aN, aO, bv, aP, bw, bx, aQ, by, bz, j, aR int32
	var bA, aS, aT, aU, aV, aW, aX, aY, aZ int32
	_ = bA
	o = 0
	if o <= l2 {
		goto c
	}
d:
	m.StepsLeft = d
	return
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if p != 0 {
		goto e
	}
	K = 3
f:
	if p != 0 {
		goto g
	}
	L = 138
h:
	N = l0 + 2684
	q = L
	e = o
	r = K
	s = -1
	b = p
	t = o
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	O = 1
	P = t + O
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+P<<2)+2)))
	k = e + O
	if q <= k {
		goto b
	}
	if b != f {
		goto b
	}
	aW = q
	aX = k
	aY = r
	aZ = s
j:
	if l2 != t {
		q = aW
		e = aX
		r = aY
		s = aZ
		b = f
		t = P
		goto i
	}
	goto d
e:
	K = 4
	goto f
g:
	L = 7
	goto h
b:
	if k < r {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if b != 0 {
		goto l
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))))
	if e <= 9 {
		goto m
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	G = int32(int64(au) | int64(aG<<(uint(c)%32)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-H < c {
		goto n
	}
	i = H + c
	I = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = i
	J = e + 65526
	if 10 <= i {
		goto p
	}
	bz = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(bz)
	j = i + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = j
q:
	aR = 0
	if f == aR {
		goto r
	}
	bA = base.B2i32(b == f)
	if b == f {
		goto s
	}
	aS = 7
t:
	if b == f {
		goto u
	}
	aT = 4
v:
	aU = aS
	aV = aT
w:
	aW = aU
	aX = aR
	aY = aV
	aZ = b
	goto j
k:
	Q = N + b<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	R = k
	l = a0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	T = int32(int64(a1) | int64(S<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(T)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if 16-u < l {
		goto y
	}
	v = l + u
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = v
	Z = R - 1
	if Z != 0 {
		R = Z
		l = v
		goto x
	}
	goto q
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(U+a2))) = uint8(T)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	a5 = int32(uint32(S) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(a5)
	v = Y + u - X
	goto z
l:
	if s == b {
		goto A
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))))
	aa = N + b<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(ac)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if 16-w < c {
		goto B
	}
	x = w + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = x
	n = x
	ai = e
D:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-z < n {
		goto E
	}
	g = z + n
	A = y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = g
	B = ai + 65533
	if 15 <= g {
		goto G
	}
	bj = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(bj)
	j = g + 2
	goto a
A:
	n = c
	ai = k
	goto D
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ae
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(ac)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + ae
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(ba)
	x = w + ah - ag
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	ao = 16
	g = z + an - ao
	A = int32(uint32(aj) >> (uint(ao-an) % 32))
	goto F
G:
	ap = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(bi)
	j = at - 14
	goto a
m:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	C = int32(int64(au) | int64(av<<(uint(c)%32)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-D < c {
		goto H
	}
	h = D + c
	E = C
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = h
	F = e + 65534
	if 14 <= h {
		goto J
	}
	br = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(br)
	j = h + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(C)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	aA = 16
	h = D + az - aA
	E = int32(uint32(av) >> (uint(aA-az) % 32))
	goto I
J:
	aB = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(bq)
	j = aF - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(G)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	aL = 16
	i = H + aK - aL
	I = int32(uint32(aG) >> (uint(aL-aK) % 32))
	goto o
p:
	aM = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[3]))) = uint16(by)
	j = aQ - 9
	goto a
r:
	aU = 138
	aV = 3
	goto w
s:
	aS = 6
	goto t
u:
	aT = 3
	goto v
}
func Fn1427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, x, b8, b9, ca, cb, cc, cd, h, d, g int32
	var O, a4, P, ce, cf, cg, ch, ci, cj, ck, i, cl, y, cm, cn, a5 int32
	var a6, aB, e, j, co, ag, aC, aD, cp, a7, cq, cr, a8, cs, a9, ah int32
	var ct, ba, cu, ai, f, cv, cw, cx, cy, cz, cA, bb, cB, cC, aE, aF int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, bc, cL, cM, Q, cN, bd, cO, cP int32
	var aj, cQ, cR, cS, cT, cU, cV, cW, be, cX, cY, cZ, bf, bg, c0, c int32
	var c1, c2, c3, bh, c4, c5, bi, bj, c6, bk, bl, ak, aG, z, c7, al int32
	var aH, aI, c8, c9, da, bm, db, bn, am, dc, aJ, an, ao, dd, de, df int32
	var dg, dh, di, R, dj, dk, dl, dm, dn, bo, bp, t, A, B, do, dp int32
	var dq, dr, ds, dt, du, v, dv, bq, k, aK, dw, br, dx, bs, ap, dy int32
	var S, dz, bt, aL, dA, bu, dB, dC, aq, bv, ar, aM, dD, bw, dE, dF int32
	var as, aN, C, dG, aO, dH, dI, dJ, dK, dL, bx, dM, dN, D, by, dO int32
	var dP, dQ, dR, dS, dT, dU, aP, dV, bz, at, bA, dW, au, dX, bB, dY int32
	var dZ, aQ, d0, T, bC, d1, d2, aR, d3, d4, bD, d5, bE, d6, bF, bG int32
	var bH, d7, d8, d9, ea, eb, ec, bI, ed, ee, ef, aS, eg, w, eh, U int32
	var ei, ej, ek, el, bJ, av, em, aT, en, eo, ep, eq, er, bK, es, et int32
	var E, bL, eu, ev, ew, ex, ey, ez, eA, aU, eB, bM, aw, bN, eC, ax int32
	var eD, bO, eE, eF, aV, eG, V, bP, eH, eI, aW, eJ, eK, bQ, eL, bR int32
	var eM, bS, bT, bU, eN, eO, eP, eQ, eR, eS, bV, eT, eU, eV, aX, eW int32
	var F, eX, eY, eZ, e0, e1, G, H, I, J, e2, e3, e4, e5, e6, e7 int32
	var W, e8, e9, fa, fb, fc, fd, X, Y, K, Z, aa, ab, fe, ff, fg int32
	var bW, aY, aZ, a0, a1, a2, fh, fi, ay, fj, fk, fl, az, ac, L, ad int32
	var ae, af, fm, fn, aA, fo, fp, fq, bX, bY, bZ, b0, b1, b2, fr, fs int32
	var a3, ft, fu, fv, l, n, o, p, q, r, s, fw, fx, fy, fz, fA int32
	var fB, N, fC, fD, fE int32
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	h = l0
	d = l1
	g = l2
	O = u
	a4 = u
	P = u
n:
	ce = m.G1
	if ce == 2 {
		goto o
	}
	i = u
p:
	cl = m.G1
	if cl != 0 {
		goto q
	}
	y = base.B2i32(g == 0)
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	aB = O
	e = y
	j = P
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	aD = aB
v:
	cp = m.G1
	a7 = 0
	if base.B2i32(cp == a7)|base.B2i32(i == a7) != 0 {
		goto w
	}
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	a8 = aD
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ai = g
	f = a8
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	c = ai
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	bh = h
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ak = bh
	aG = d
	z = j
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	aI = aG
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	bm = aI
N:
	db = m.G1
	if db == 0 {
		goto O
	}
	an = ak
	ao = bm
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	fc = m.G1
	if fc == 0 {
		goto S
	}
	X = an
	Y = ao
	K = c
	Z = f
	aa = e
	ab = z
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	bW = X
	aY = Y
	aZ = K
	a0 = Z
	a1 = aa
	a2 = ab
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	ay = bW
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	fl = m.G1
	if fl == 0 {
		goto ab
	}
	az = ay
	ac = aY
	L = aZ
	ad = a0
	ae = a1
	af = a2
e:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	aA = az
ad:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	fq = m.G1
	if fq == 0 {
		goto ag
	}
	bX = aA
	bY = ac
	bZ = L
	b0 = ad
	b1 = ae
	b2 = af
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	a3 = bX
aj:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 8) != 0 {
		goto ak
	}
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = b8
	d = cd
	g = b9
	O = ca
	a4 = cb
	P = cc
	goto n
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = s
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = r
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	m.StepsLeft = b
	return 0
o:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	i = ck
	goto p
q:
	y = a4
	goto r
s:
	if y != 0 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	if g&3 != 0 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn&31 != 12 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = a5 & -2
	aB = a6
	e = a6
	j = a5
	goto t
u:
	ag = aB
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17920772 {
		a8 = ag
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	if aC != 0 {
		ag = aC
		goto an
	}
	aD = aC
	goto v
w:
	m.StepsLeft = b - 1
	Fn3913(m, e, 17920772)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = h
		n = d
		o = g
		p = aD
		q = e
		r = j
		s = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = g + 20
	if j&1 == 0 {
		goto ao
	}
	ba = a9
ap:
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = cu
	f = ba
	goto B
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	ct = base.B2i32(ah == 0)
	if ah == 0 {
		bW = h
		aY = d
		aZ = ct
		a0 = ah
		a1 = e
		a2 = j
		goto W
	}
	ba = ah
	goto ap
C:
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	aE = ai
	aF = 0
ar:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto as
	}
	bc = 0
at:
	if base.B2i32(cD == 0)|base.B2i32(bc == 0) != 0 {
		goto au
	}
	Q = aF
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = 1
	c0 = m.G1
	if c0 == bg {
		l = h
		n = d
		o = ai
		p = f
		q = e
		r = j
		s = bg
		goto a
	}
	c = bf
	goto D
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aE = cB
	aF = cC
	goto ar
ax:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aE
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aF
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	bf = 0
	goto i
as:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bc = cK
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn4367(m, aE, 104, 17920708)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ax
	}
	Q = cL
	goto av
aw:
	bd = Q + 20
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if cO&1 == 0 {
		goto ay
	}
	aj = bd
az:
	m.StepsLeft = b - 1
	Fn1332(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+84)) = Q
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = cQ
	bf = Q
	goto i
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(bd)))
	aj = cP
	goto az
E:
	m.StepsLeft = b - 1
	c2 = Fn1394(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = h
		n = d
		o = c
		p = f
		q = e
		r = j
		s = 2
		goto a
	}
	bh = c2
	goto F
G:
	c5 = base.B2i32(c == 0)
	if c == 0 {
		az = c5
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bi = c & 3
	if bi != 0 {
		az = bi
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		az = c6
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = bk & -2
	ak = bk
	aG = bl
	z = bl
	goto H
I:
	al = aG
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17920708 {
		bm = al
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aH != 0 {
		al = aH
		goto aA
	}
	aI = aH
	goto J
K:
	m.StepsLeft = b - 1
	Fn3913(m, z, 17920708)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		l = ak
		n = aI
		o = c
		p = f
		q = e
		r = z
		s = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bn = c + 20
	if ak&1 == 0 {
		goto aB
	}
	aJ = bn
aC:
	an = aJ + 96
	ao = aJ
	goto P
aB:
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	dc = base.B2i32(am == 0)
	if am == 0 {
		bX = dc
		bY = am
		bZ = c
		b0 = f
		b1 = e
		b2 = z
		goto ah
	}
	aJ = am
	goto aC
Q:
	de = m.G1
	if de == 2 {
		goto aD
	}
	bo = u
	bp = u
	t = an
	A = c
	B = f
aE:
	do = m.G1
	if do == 2 {
		goto aF
	}
	v = u
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	k = bo
	aK = bp
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	ap = aK
aK:
	dy = m.G1
	if dy == 0 {
		goto aL
	}
	S = ap
aM:
	dz = m.G1
	if S != 0 {
		goto aN
	}
	bt = 1
aO:
	aL = 0
	dA = m.G1
	if base.B2i32(dA == aL)|base.B2i32(v == aL) != 0 {
		goto aP
	}
	bu = aL
aQ:
	if bu != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	ar = k
	aM = B
aU:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(v == 1) != 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto b
	}
	as = ar
	aN = S
	C = aM
aX:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(v == 2) != 0 {
		goto aY
	}
	w = as
aZ:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	U = aN
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
a3:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 3) != 0 {
		goto a4
	}
f:
	el = m.G1
	if el == 0 {
		goto a5
	}
	av = w
a6:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(v == 4) != 0 {
		goto a7
	}
	F = av
a8:
	eX = m.G1
	if eX == 0 {
		goto a9
	}
ba:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(v == 5) != 0 {
		goto bb
	}
bc:
	e0 = m.G1
	if e0 == 0 {
		goto b
	}
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
b:
	fb = m.G1
	if fb == 1 {
		l = an
		n = ao
		o = c
		p = f
		q = e
		r = z
		s = 4
		goto a
	}
	goto R
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	dk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bo = dn
	bp = dl
	t = dk
	A = dj
	B = dm
	goto aE
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = J
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = H
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	goto b
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	v = du
	goto aG
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	k = bq
	aK = base.B2i32(bq&-3 == 0)
	goto aI
aJ:
	if aK != 0 {
		goto bd
	}
	if k == 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	br = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if dx&2048 == br {
		bs = br
		goto bf
	}
j:
	bs = 6
bf:
	ap = base.B2i32(bs == 0)
	goto aK
aL:
	if ap != 0 {
		as = k
		aN = ap
		C = B
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	S = k & 3
	goto aM
aN:
	bt = dz
	goto aO
aP:
	bu = bt
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4361(m, A, k)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		G = k
		H = S
		I = B
		J = 0
		goto c
	}
	goto aS
aT:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	if aq == 0 {
		goto b
	}
	bv = aq & 3
	if bv != 0 {
		goto b
	}
	ar = aq
	aM = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4361(m, A, ar)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dE = m.G1
	if dE == bw {
		G = ar
		H = S
		I = aM
		J = bw
		goto c
	}
	goto aW
aY:
	aO = 0
	dH = m.G1
	if dH == 2 {
		goto bg
	}
	D = as
	by = aO
bh:
	dO = m.G1
	if dO == 2 {
		goto bi
	}
	aP = aO
bj:
	dV = m.G1
	if dV == 0 {
		goto bk
	}
	at = by
	bA = aO
bl:
	dW = m.G1
	if dW == 0 {
		goto bm
	}
	au = at
bn:
	dX = m.G1
	bB = 0
	if base.B2i32(dX == bB)|base.B2i32(aP == bB) != 0 {
		goto bo
	}
	aQ = D
bp:
	d0 = m.G1
	if d0 == 0 {
		goto bq
	}
	T = aQ
	bC = au
br:
	d1 = m.G1
	if d1 == 0 {
		goto bs
	}
	aR = bC
bt:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aP == 1) != 0 {
		goto bu
	}
	bE = T
bv:
	d6 = m.G1
	if d6 == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eg = m.G1
	if eg == 1 {
		G = as
		H = aN
		I = C
		J = 2
		goto c
	}
	w = aS
	goto aZ
bg:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)))
	dN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	D = dM
	by = dN
	goto bh
k:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bH
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	aS = 0
	goto g
bi:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aP = dU
	goto bj
bk:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	at = bz
	bA = bz & 32768
	goto bl
bm:
	if bA != 0 {
		T = D
		bC = at
		goto br
	}
	au = int32(uint32(at)>>16) & 15
	goto bn
bo:
	m.StepsLeft = b - 1
	dY = Fn4637(m, D, au)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bF = D
		bG = au
		bH = 0
		goto k
	}
	aQ = dY
	goto bp
bq:
	aS = aQ
	goto g
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aR = d2
	goto bt
bu:
	m.StepsLeft = b - 1
	d4 = Fn4637(m, T, aR)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d5 = m.G1
	if d5 == bD {
		bF = T
		bG = aR
		bH = bD
		goto k
	}
	bE = d4
	goto bv
bw:
	aS = bE
	goto g
a0:
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	U = base.B2i32(w == 0)
	goto a1
a2:
	if U != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4361(m, A, w)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		G = w
		H = U
		I = C
		J = 3
		goto c
	}
	goto f
a5:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bJ != 2 {
		av = bJ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	goto b
a7:
	aT = 0
	en = m.G1
	if en == 2 {
		goto bx
	}
	E = av
	bL = aT
by:
	eu = m.G1
	if eu == 2 {
		goto bz
	}
	aU = aT
bA:
	eB = m.G1
	if eB == 0 {
		goto bB
	}
	aw = bL
	bN = aT
bC:
	eC = m.G1
	if eC == 0 {
		goto bD
	}
	ax = aw
bE:
	eD = m.G1
	bO = 0
	if base.B2i32(eD == bO)|base.B2i32(aU == bO) != 0 {
		goto bF
	}
	aV = E
bG:
	eG = m.G1
	if eG == 0 {
		goto bH
	}
	V = aV
	bP = ax
bI:
	eH = m.G1
	if eH == 0 {
		goto bJ
	}
	aW = bP
bK:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aU == 1) != 0 {
		goto bL
	}
	bR = V
bM:
	eM = m.G1
	if eM == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eW = m.G1
	if eW == 1 {
		G = av
		H = U
		I = C
		J = 4
		goto c
	}
	F = aX
	goto a8
bx:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bK)))
	et = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	E = es
	bL = et
	goto by
l:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bU
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	aX = 0
	goto h
bz:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aU = eA
	goto bA
bB:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	aw = bM
	bN = bM & 32768
	goto bC
bD:
	if bN != 0 {
		V = E
		bP = aw
		goto bI
	}
	ax = int32(uint32(aw)>>16) & 15
	goto bE
bF:
	m.StepsLeft = b - 1
	eE = Fn4637(m, E, ax)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bS = E
		bT = ax
		bU = 0
		goto l
	}
	aV = eE
	goto bG
bH:
	aX = aV
	goto h
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aW = eI
	goto bK
bL:
	m.StepsLeft = b - 1
	eK = Fn4637(m, V, aW)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eL = m.G1
	if eL == bQ {
		bS = V
		bT = aW
		bU = bQ
		goto l
	}
	bR = eK
	goto bM
bN:
	aX = bR
	goto h
a9:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4361(m, A, F)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		G = F
		H = U
		I = C
		J = 5
		goto c
	}
	goto bc
be:
	*(*int64)(unsafe.Add(a, uint32(t))) = 8589934594
	goto b
S:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(ao)+93)) = uint16(fd)
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b - 1
	Fn3914(m, K, 16778581)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		l = X
		n = Y
		o = K
		p = Z
		q = aa
		r = ab
		s = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = fi
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3887(m, ay, 16797410, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = ay
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fn = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = fn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3914(m, L, aA)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		l = aA
		n = ac
		o = L
		p = ad
		q = ae
		r = af
		s = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fs = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = fs
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3887(m, a3, 16797623, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		l = a3
		n = bY
		o = bZ
		p = b0
		q = b1
		r = b2
		s = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eG, eH, eI, eJ, eK, w, eL, eM, eN, eO, eP, eQ, eR, eS, c int32
	var o, ai, x, r, cJ, bs, p, eT, eU, eV, eW, eX, eY, eZ, e, e0 int32
	var e1, bt, B, e2, cK, aj, e3, e4, e5, e6, e7, bu, e8, e9, fa, y int32
	var L, cL, fb, fc, fd, fe, ff, fg, fh, bv, fi, F, fj, fk, cM, cN int32
	var cO, ak, al, fl, bw, cP, fm, cQ, fn, fo, fp, cR, fq, cS, am, an int32
	var fr, cT, fs, ft, cU, cV, cW, fu, fv, fw, fx, fy, fz, bx, fA, fB int32
	var fC, cX, fD, d, fE, fF, ao, fG, fH, N, fI, cY, fJ, fK, cZ, fL int32
	var by, fM, ap, fN, bz, fO, fP, fQ, fR, fS, aq, fT, fU, fV, fW, bA int32
	var ar, c0, c1, fX, fY, fZ, f0, f1, f2, f3, c2, f4, f5, bB, c3, bC int32
	var bD, f6, c4, c5, f7, f8, c6, f9, ga, gb, gc, gd, ge, gf, as, gg int32
	var gh, gi, c7, gj, at, gk, gl, O, gm, c8, gn, gp, gq, bE, gr, au int32
	var gs, c9, gt, gu, G, da, gv, av, gw, gx, gy, gz, db, P, gA, dc int32
	var dd, de, s, gB, gC, Q, gD, df, gE, gF, gG, bF, gH, aw, gI, bG int32
	var gJ, gK, gL, gM, gN, bH, gO, gP, gQ, z, bI, dg, gR, gS, gT, gU int32
	var gV, gW, gX, bJ, gY, dh, bK, H, gZ, g0, g1, di, dj, g2, dk, g3 int32
	var g4, bL, g5, bM, g6, g7, dl, g8, dm, ax, g9, dn, do, ha, hb, hc int32
	var hd, he, hf, bN, hg, hh, hi, dp, hj, R, hk, dq, hl, I, hm, hn int32
	var ho, hp, hq, S, hr, hs, ht, hu, hv, dr, ds, dt, bO, ay, hw, hx int32
	var hy, hz, hA, hB, hC, az, hD, hE, du, hF, hG, T, aA, aB, hH, dv int32
	var hI, dw, hJ, hK, bP, hL, aC, hM, dx, aD, hN, hO, dy, hP, U, hQ int32
	var dz, dA, bQ, bR, hR, hS, hT, dB, hU, dC, hV, bS, bT, bU, bV, hW int32
	var hX, hY, hZ, h0, h1, V, h2, h3, h4, dD, h5, aE, h6, h7, h8, h9 int32
	var ia, ib, bW, ic, id, ie, aF, aG, aH, ig, ih, ii, ij, ik, il, im int32
	var aI, in, dE, io, ip, aJ, iq, dF, ir, is, it, iu, iv, bX, bY, iw int32
	var ix, iy, iz, iA, iB, bZ, iC, iD, iE, dG, iF, dH, b0, iG, b1, iH int32
	var iI, iJ, iK, iL, aK, iM, iN, iO, iP, aL, W, dI, dJ, iQ, iR, iS int32
	var iT, iU, iV, iW, b2, iX, iY, iZ, b3, b4, i0, dK, i1, i2, aM, i3 int32
	var i4, i5, dL, i6, dM, i7, dN, dO, i8, i9, ja, jb, jc, jd, aN, je int32
	var jf, jg, b5, jh, q, ji, jj, aO, jk, b6, jl, jm, jn, jo, jp, b7 int32
	var jq, jr, js, aP, b8, b9, jt, ju, jv, jw, jx, jy, jz, jA, dP, dQ int32
	var jB, jC, dR, jD, jE, jF, jG, jH, jI, jJ, ca, jK, jL, jM, dS, jN int32
	var t, jO, jP, jQ, jR, jS, jT, cb, jU, jV, jW, aQ, aR, aS, jX, jY int32
	var jZ, j0, j1, j2, j3, aT, j4, dT, j5, j6, aU, j7, dU, j8, j9, ka int32
	var kb, kc, cc, cd, kd, ke, kf, kg, kh, ki, ce, kj, kk, kl, dV, km int32
	var cf, kn, J, ko, kp, kq, kr, ks, X, kt, ku, kv, kw, kx, dW, dX int32
	var dY, cg, aV, ky, kz, kA, kB, kC, kD, kE, aW, kF, kG, dZ, kH, kI int32
	var Y, aX, aY, kJ, d0, kK, d1, kL, kM, ch, kN, aZ, kO, d2, a0, kP int32
	var kQ, d3, kR, Z, kS, d4, d5, ci, cj, kT, kU, kV, d6, kW, d7, kX int32
	var ck, cl, cm, cn, kY, kZ, k0, k1, k2, k3, aa, k4, k5, k6, d8, k7 int32
	var a1, k8, k9, la, lb, lc, ld, co, le, lf, lg, a2, a3, a4, lh, li int32
	var lj, lk, ll, lm, ln, a5, lo, d9, lp, lq, a6, lr, ea, ls, lt, lu int32
	var lv, lw, cp, cq, lx, ly, lz, lA, lB, lC, cr, lD, lE, lF, eb, lG int32
	var ec, lH, lI, ab, a7, lJ, a8, lK, lL, lM, lN, lO, cs, lP, lQ, lR int32
	var ac, ed, ee, lS, lT, lU, lV, lW, lX, lY, ad, lZ, l3, ef, eg, C int32
	var eh, ae, l4, l5, l6, ei, l7, l8, ct, l9, a9, ma, af, mb, mc, ej int32
	var md, ba, me, ek, mf, bb, mg, mh, mi, cu, mj, cv, mk, ml, mm, bc int32
	var bd, be, mn, mo, mp, mq, mr, ms, cw, mt, mu, mv, el, mw, D, mx int32
	var cx, my, mz, mA, mB, mC, u, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var ag, cy, cz, cA, cB, cC, cD, bf, em, mM, bg, mN, mO, mP, mQ, mR int32
	var mS, mT, cE, mU, en, bh, mV, mW, bi, mX, mY, mZ, m0, eo, m1, ep int32
	var eq, m2, er, es, m3, m4, m5, m6, m7, m8, v, m9, na, nb, et, nc int32
	var ah, nd, ne, K, nf, ng, nh, ni, nj, eu, nk, bj, nl, nm, nn, no int32
	var bk, bl, bm, bn, bo, np, nq, nr, ns, nt, nu, nv, nw, bp, nx, ny int32
	var nz, nA, nB, nC, nD, cF, nE, ev, nF, nG, bq, nH, nI, ew, nJ, ex int32
	var nK, ey, ez, nL, nM, nN, nO, nP, eA, nQ, nR, nS, nT, nU, eB, nV int32
	var br, nW, nX, nY, cG, eC, eD, cH, eE, eF, nZ, n0, cI, n1, n2, n3 int32
	var f, g, h, i, j, k, l, n, n4, n5, n6, n7, n8, n9, A, oa int32
	var ob, oc int32
	_, _, _ = it, ka, lu
	E = 0
	eG = m.G1
	if eG == 2 {
		goto D
	}
	c = l0
	o = l1
	ai = l2
	x = E
	r = E
	cJ = E
	bs = E
	p = E
E:
	eT = m.G1
	if eT == 2 {
		goto F
	}
	e = E
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	B = cJ
I:
	e2 = m.G1
	cK = 0
	if base.B2i32(e2 == cK)|base.B2i32(e == cK) != 0 {
		goto J
	}
	d = bs
K:
	fE = m.G1
	if fE == 0 {
		goto L
	}
	ao = ai
M:
	fG = m.G1
	if fG == 0 {
		goto N
	}
	N = ao
O:
	fI = m.G1
	if N != 0 {
		goto P
	}
	cY = 1
Q:
	if cY != 0 {
		goto R
	}
	ap = N
S:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	at = ap
U:
	gk = m.G1
	if gk == 0 {
		goto V
	}
	O = at
W:
	gm = m.G1
	if O != 0 {
		goto X
	}
	c8 = 1
Y:
	if c8 != 0 {
		goto Z
	}
	au = O
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	G = au
ac:
	da = 1
	gv = m.G1
	if gv != 0 {
		goto ad
	}
	av = base.B2i32(G&da == 0)
ae:
	gw = m.G1
	if av|gw == 0 {
		P = G >> (uint(da) % 32)
		goto af
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	db = av
ah:
	P = db
af:
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	dd = G
aj:
	de = dd
	s = P
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	Q = de
am:
	gD = m.G1
	if Q != 0 {
		goto an
	}
	df = 1
ao:
	if df != 0 {
		goto ap
	}
	aw = Q
aq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
	R = aw
as:
	hk = m.G1
	if R != 0 {
		goto at
	}
	dq = 1
au:
	if dq != 0 {
		goto av
	}
	b0 = R
aw:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	q = b0
ay:
	ji = m.G1
	if ji == 0 {
		goto az
	}
	aO = r
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	t = aO
aC:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 12) != 0 {
		goto aD
	}
	cf = o
aE:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 13) != 0 {
		goto aF
	}
	a1 = cf
aG:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 14) != 0 {
		goto aH
	}
	ec = a1
aI:
	lH = m.G1
	if lH == 0 {
		goto aJ
	}
	ab = ec
	a7 = p
aK:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(e == 15) != 0 {
		goto aL
	}
	D = a7
aM:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 16) != 0 {
		goto aN
	}
	ah = ab
aO:
	nd = m.G1
	if nd == 0 {
		goto aP
	}
	K = s
aQ:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(e == 17) != 0 {
		goto aR
	}
aS:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	eu = ah
aU:
	nk = m.G1
	if nk == 0 {
		goto aV
	}
	bj = eu
aW:
	nl = m.G1
	if nl == 0 {
		goto aX
	}
aY:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 19) != 0 {
		goto aZ
	}
c:
	no = m.G1
	if no == 0 {
		goto a0
	}
	bk = bj
	bl = q
	bm = K
	bn = t
	bo = D
a1:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	br = c
a3:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(e == 21) != 0 {
		goto a4
	}
a5:
	nY = m.G1
	if nY == 0 {
		goto a6
	}
	cG = br
	eC = bk
	eD = bl
	cH = bm
	eE = bn
	eF = bo
a7:
	nZ = m.G1
	if nZ == 0 {
		goto a8
	}
	cI = cG
a9:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 22) != 0 {
		goto ba
	}
bb:
	n3 = m.G1
	if n3 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 32
	eK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = eL
	o = eS
	ai = eM
	x = eN
	r = eO
	cJ = eP
	bs = eQ
	p = eR
	goto E
a:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 32
	m.StepsLeft = b
	return 0
F:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e = eZ
	goto G
H:
	e1 = m.G0
	bt = e1 - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ai
	B = bt
	goto I
J:
	aj = 0
	e3 = m.G1
	if e3 == 2 {
		goto bd
	}
	y = c
	L = aj
	cL = aj
be:
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	bv = aj
bg:
	fi = m.G1
	if fi != 0 {
		goto bh
	}
	F = base.B2i32(y == 0)
bi:
	fj = m.G1
	if fj == 0 {
		goto bj
	}
	cO = aj
	ak = L
	al = F
bk:
	fl = m.G1
	if fl == 0 {
		goto bl
	}
bm:
	fm = m.G1
	cQ = 0
	if base.B2i32(fm == cQ)|base.B2i32(bv == cQ) != 0 {
		goto bn
	}
bo:
	fo = m.G1
	if fo == 0 {
		goto bp
	}
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	am = ak
	an = al
d:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bv == 1) != 0 {
		goto bs
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fD = m.G1
	if fD == 1 {
		f = c
		g = o
		h = ai
		i = x
		j = r
		k = bs
		l = p
		n = 0
		goto a
	}
	d = cX
	goto K
bd:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	y = e8
	L = fa
	cL = e9
	goto be
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cW
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = y
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cU
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	cX = 0
	goto l
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bv = fh
	goto bg
bh:
	F = cL
	goto bi
bj:
	if F != 0 {
		am = L
		an = F
		goto d
	}
	if y&3 != 0 {
		am = L
		an = F
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)))
	if fk&31 != 12 {
		am = L
		an = F
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cN = cM & -2
	cO = cN
	ak = cM
	al = cN
	goto bk
bl:
	bw = cO
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 17921028 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	if cP != 0 {
		bw = cP
		goto bv
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3913(m, al, 17921028)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cU = ak
		cV = al
		cW = 0
		goto m
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cR = y + 20
	if ak&1 != 0 {
		goto bw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fq
bx:
	cX = cS
	goto l
bw:
	cS = cR
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn3914(m, y, 16872366)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fs = m.G1
	if fs == cT {
		cU = am
		cV = an
		cW = cT
		goto m
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(fF == 0)
	goto M
N:
	if ao != 0 {
		bk = o
		bl = ao
		bm = x
		bn = r
		bo = p
		goto a1
	}
	fH = *(*int32)(unsafe.Add(a, _consts[9]))
	N = fH
	goto O
P:
	cY = fI
	goto Q
R:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 1) != 0 {
		goto by
	}
	by = N
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
bB:
	ap = by
	goto S
by:
	m.StepsLeft = b - 1
	fK = Fn7829(m, 16777847, 5)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	fL = m.G1
	if fL == cZ {
		f = c
		g = o
		h = N
		i = x
		j = r
		k = d
		l = p
		n = cZ
		goto a
	}
	by = fK
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[9])) = by
	goto bB
T:
	bz = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	bA = o
	ar = ap
	c0 = bz
	c1 = bz
bD:
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	c2 = bz
bF:
	f4 = m.G1
	if f4 == 0 {
		goto bG
	}
	bC = c0
	bD = c1
bH:
	f6 = m.G1
	c4 = 0
	if base.B2i32(f6 == c4)|base.B2i32(c2 == c4) != 0 {
		goto bI
	}
	c6 = ar
bJ:
	f9 = m.G1
	if f9 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		f = c
		g = o
		h = ap
		i = x
		j = r
		k = d
		l = p
		n = 2
		goto a
	}
	at = c7
	goto U
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aq)))
	fU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bA = fT
	ar = fU
	c0 = fW
	c1 = fV
	goto bD
bL:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = c5
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bC
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	c7 = 0
	goto n
bE:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c2 = f3
	goto bF
bG:
	f5 = m.G0
	bB = f5 - 16
	m.G0 = bB
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c3
	bC = c3
	bD = bB
	goto bH
bI:
	c5 = 0
	m.StepsLeft = b - 1
	f7 = Fn8526(m, bC, bA, ar, c5)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bL
	}
	c6 = f7
	goto bJ
bK:
	m.G0 = bD + 16
	c7 = c6
	goto n
V:
	if at != 0 {
		gl = *(*int32)(unsafe.Add(a, _consts[11]))
		O = gl
		goto W
	}
	de = at
	s = -1
	goto ak
X:
	c8 = gm
	goto Y
Z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 3) != 0 {
		goto bM
	}
	bE = O
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	au = bE
	goto aa
bM:
	m.StepsLeft = b - 1
	gp = Fn7829(m, 16777847, 5)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = c
		g = o
		h = O
		i = x
		j = r
		k = d
		l = p
		n = 3
		goto a
	}
	bE = gp
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[11])) = bE
	goto bP
ab:
	c9 = 0
	m.StepsLeft = b - 1
	gt = Fn8516(m, o, au, c9, c9)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = c
		g = o
		h = au
		i = x
		j = r
		k = d
		l = p
		n = 4
		goto a
	}
	G = gt
	goto ac
ad:
	av = x
	goto ae
ag:
	m.StepsLeft = b - 1
	gy = Fn5792(m, G)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = c
		g = o
		h = G
		i = av
		j = r
		k = d
		l = p
		n = 5
		goto a
	}
	db = gy
	goto ah
ai:
	dc = base.B2i32(uint32(P-128) <= 4294967166)
	if uint32(P-128) <= 4294967166 {
		cG = c
		eC = o
		eD = dc
		cH = P
		eE = r
		eF = p
		goto a7
	}
	dd = dc
	goto aj
al:
	gC = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = gC
	goto am
an:
	df = gD
	goto ao
ap:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 6) != 0 {
		goto bQ
	}
	bF = Q
bR:
	gH = m.G1
	if gH == 0 {
		goto bS
	}
bT:
	aw = bF
	goto aq
bQ:
	m.StepsLeft = b - 1
	gF = Fn7829(m, 16803829, 12)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = c
		g = o
		h = Q
		i = s
		j = r
		k = d
		l = p
		n = 6
		goto a
	}
	bF = gF
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[12])) = bF
	goto bT
ar:
	bG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bU
	}
	z = c
	bI = aw
	dg = bG
bV:
	gR = m.G1
	if gR == 2 {
		goto bW
	}
	bJ = bG
bX:
	gY = m.G1
	if gY == 0 {
		goto bY
	}
	bK = bG
	H = dg
bZ:
	gZ = m.G1
	g0 = m.G1
	if g0 != 0 {
		goto b0
	}
	if bK != 0 {
		ax = H
		goto e
	}
	if z&3 != 0 {
		ax = H
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	di = base.B2i32(g1&30 != 2)
b1:
	if di != 0 {
		goto b2
	}
	dj = 1
b3:
	if dj != 0 {
		goto b4
	}
	bM = z
b5:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dm = H
b7:
	ax = dm
e:
	g9 = m.G1
	if g9 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hj = m.G1
	if hj == 1 {
		f = c
		g = o
		h = aw
		i = s
		j = r
		k = d
		l = p
		n = 7
		goto a
	}
	R = dp
	goto as
bU:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bH)))
	gP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	z = gO
	bI = gP
	dg = gQ
	goto bV
p:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = do
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = H
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	dp = 0
	goto o
bW:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bJ = gX
	goto bX
bY:
	dh = 0
	bK = base.B2i32(z == dh)
	H = dh
	goto bZ
b0:
	di = bK
	goto b1
b2:
	dj = gZ
	goto b3
b4:
	g2 = m.G1
	dk = 0
	if base.B2i32(g2 == dk)|base.B2i32(bJ == dk) != 0 {
		goto b9
	}
	bL = z
ca:
	g5 = m.G1
	if g5|bL == 0 {
		ax = H
		goto e
	}
	bM = bL
	goto b5
b9:
	m.StepsLeft = b - 1
	g3 = Fn8369(m, z)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		dn = z
		do = 0
		goto p
	}
	bL = g3
	goto ca
b6:
	m.StepsLeft = b - 1
	g7 = Fn8399(m, bM, bI)
	a = m.M
	b = m.StepsLeft
	dl = 1
	g8 = m.G1
	if g8 == dl {
		dn = bM
		do = dl
		goto p
	}
	dm = g7
	goto b7
b8:
	dp = ax
	goto o
at:
	dq = hk
	goto au
av:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 8) != 0 {
		goto cb
	}
	aE = R
cc:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 9) != 0 {
		goto cd
	}
	dH = aE
ce:
	b0 = dH
	goto aw
cb:
	I = 0
	hm = m.G1
	if hm == 2 {
		goto cf
	}
	dr = I
	ds = I
	dt = I
	bO = I
	ay = I
cg:
	hw = m.G1
	if hw == 2 {
		goto ch
	}
	az = I
ci:
	hD = m.G1
	if hD == 0 {
		goto cj
	}
	T = dr
	aA = ds
	aB = dt
ck:
	hH = m.G1
	if aA != 0 {
		goto cl
	}
	dv = 1
cm:
	if dv != 0 {
		goto cn
	}
	aC = T
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	aD = aA
cq:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(az == 1) != 0 {
		goto cr
	}
	U = aC
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
	bQ = aD
	bR = ay
cu:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(az == 2) != 0 {
		goto cv
	}
	dB = bO
cw:
	hU = m.G1
	if hU == 0 {
		goto cx
	}
cy:
	dC = U
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h5 = m.G1
	if h5 == 1 {
		f = c
		g = o
		h = R
		i = s
		j = r
		k = d
		l = p
		n = 8
		goto a
	}
	aE = dD
	goto cc
cf:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(S)))
	hs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dr = hr
	ds = hs
	dt = ht
	bO = hv
	ay = hu
	goto cg
f:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bV
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bO
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 20
	dD = 0
	goto q
ch:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	az = hC
	goto ci
cj:
	hE = m.G0
	du = hE - 16
	m.G0 = du
	hF = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	hG = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	T = hF
	aA = base.B2i32(hG == 0)
	aB = du
	goto ck
cl:
	dv = hH
	goto cm
cn:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(az == dw) != 0 {
		goto cB
	}
	bP = T
cC:
	hL = m.G1
	if hL == 0 {
		dC = bP
		goto cz
	}
	aC = bP
	goto co
cB:
	m.StepsLeft = b - 1
	hJ = Fn4357(m, T, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bS = T
		bT = aA
		bU = ay
		bV = 0
		goto f
	}
	bP = hJ
	goto cC
cp:
	dx = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dx
	aD = dx
	goto cq
cr:
	m.StepsLeft = b - 1
	hO = Fn4356(m, aD, aC, 7, 24)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hP = m.G1
	if hP == dy {
		bS = aC
		bT = aD
		bU = ay
		bV = dy
		goto f
	}
	U = hO
	goto cs
ct:
	dz = U + 20
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = U + 12
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	bQ = dz
	bR = dA
	goto cu
cv:
	m.StepsLeft = b - 1
	hS = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		bS = U
		bT = bQ
		bU = bR
		bV = 2
		goto f
	}
	dB = hS
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dB
	goto cy
cA:
	m.G0 = aB + 16
	dD = dC
	goto q
cd:
	h7 = m.G1
	if h7 == 2 {
		goto cD
	}
	aF = c
	aG = 16803829
	aH = aE
cE:
	ig = m.G1
	if ig == 2 {
		goto cF
	}
	aI = 0
cG:
	in = m.G1
	dE = 0
	if base.B2i32(in == dE)|base.B2i32(aI == dE) != 0 {
		goto cH
	}
	aJ = aG
cI:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aI == 1) != 0 {
		goto cJ
	}
cK:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(aI == 2) != 0 {
		goto cL
	}
cM:
	iv = m.G1
	if iv == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iF = m.G1
	if iF == 1 {
		f = c
		g = o
		h = aE
		i = s
		j = r
		k = d
		l = p
		n = 9
		goto a
	}
	dH = dG
	goto ce
cD:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bW)))
	id = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aF = ic
	aG = id
	aH = ie
	goto cE
g:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bY
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aH
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	dG = 0
	goto r
cF:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	aI = im
	goto cG
cH:
	m.StepsLeft = b - 1
	io = Fn7830(m, aG)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bX = aG
		bY = 0
		goto g
	}
	aJ = io
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8389(m, aF)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ir = m.G1
	if ir == dF {
		bX = aJ
		bY = dF
		goto g
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	it = Fn8392(m, aF, aJ, aH)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		bX = aJ
		bY = 2
		goto g
	}
	goto cM
cN:
	dG = aH
	goto r
ax:
	b1 = 0
	iH = m.G1
	if iH == 2 {
		goto cO
	}
	aL = c
	W = 16803829
	dI = b1
	dJ = b1
cP:
	iQ = m.G1
	if iQ == 2 {
		goto cQ
	}
	b2 = b1
cR:
	iX = m.G1
	if iX == 0 {
		goto cS
	}
	b3 = dI
	b4 = dJ
cT:
	i0 = m.G1
	dK = 0
	if base.B2i32(i0 == dK)|base.B2i32(b2 == dK) != 0 {
		goto cU
	}
	aM = W
cV:
	i3 = m.G1
	if i3|aM == 0 {
		goto cW
	}
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(b2 == 1) != 0 {
		goto cX
	}
	dM = aL
cY:
	i7 = m.G1
	if i7 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jh = m.G1
	if jh == 1 {
		f = c
		g = o
		h = b0
		i = s
		j = r
		k = d
		l = p
		n = 10
		goto a
	}
	q = b5
	goto ay
cO:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 16
	iL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(aK)))
	iN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = iM
	W = iP
	dI = iN
	dJ = iO
	goto cP
s:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = dO
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 16
	b5 = 0
	goto h
cQ:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	b2 = iW
	goto cR
cS:
	m.StepsLeft = b - 1
	iY = Fn9743(m, W)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, _consts[14]))
	b3 = iZ
	b4 = iY
	goto cT
cU:
	m.StepsLeft = b - 1
	i1 = Fn7850(m, W, b4, b3)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		dN = W
		dO = 0
		goto s
	}
	aM = i1
	goto cV
cW:
	b5 = 2
	goto h
cX:
	m.StepsLeft = b - 1
	i5 = Fn8376(m, aL, aM, 2)
	a = m.M
	b = m.StepsLeft
	dL = 1
	i6 = m.G1
	if i6 == dL {
		dN = aM
		dO = dL
		goto s
	}
	dM = i5
	goto cY
cZ:
	b5 = dM
	goto h
az:
	jj = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = jj
	goto aA
aB:
	b6 = 0
	jl = m.G1
	if jl == 2 {
		goto c0
	}
	aP = b6
	b8 = b6
	b9 = aO
c1:
	jt = m.G1
	ju = m.G1
	if ju == 2 {
		goto c2
	}
	dP = b6
c3:
	if base.B2i32(jt == 0)|base.B2i32(dP == 0) != 0 {
		goto c4
	}
	dR = aP
c5:
	jD = m.G1
	if jD == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jN = m.G1
	if jN == 1 {
		f = c
		g = o
		h = q
		i = s
		j = aO
		k = d
		l = p
		n = 11
		goto a
	}
	t = dS
	goto aC
c0:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 12
	jp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(b7)))
	jr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	js = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aP = jq
	b8 = jr
	b9 = js
	goto c1
c7:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = dQ
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aP
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 12
	dS = 0
	goto t
c2:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dP = jA
	goto c3
c4:
	dQ = 0
	m.StepsLeft = b - 1
	jB = Fn5977(m, aP, b8, b9, dQ)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c7
	}
	dR = jB
	goto c5
c6:
	dS = dR
	goto t
aD:
	jP = m.G1
	if jP == 2 {
		goto c8
	}
	aQ = t
	aR = 16802674
	aS = o
c9:
	jX = m.G1
	if jX == 2 {
		goto da
	}
	aT = 0
db:
	j4 = m.G1
	dT = 0
	if base.B2i32(j4 == dT)|base.B2i32(aT == dT) != 0 {
		goto dc
	}
	aU = aR
dd:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aT == 1) != 0 {
		goto de
	}
df:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aT == 2) != 0 {
		goto dg
	}
dh:
	kc = m.G1
	if kc == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	km = m.G1
	if km == 1 {
		f = c
		g = o
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 12
		goto a
	}
	cf = dV
	goto aE
c8:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 12
	jT = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(cb)))
	jV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aQ = jU
	aR = jV
	aS = jW
	goto c9
i:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cd
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aS
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	dV = 0
	goto u
da:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	aT = j3
	goto db
dc:
	m.StepsLeft = b - 1
	j5 = Fn7830(m, aR)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		cc = aR
		cd = 0
		goto i
	}
	aU = j5
	goto dd
de:
	m.StepsLeft = b - 1
	Fn8389(m, aQ)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j8 = m.G1
	if j8 == dU {
		cc = aU
		cd = dU
		goto i
	}
	goto df
dg:
	m.StepsLeft = b - 1
	ka = Fn8392(m, aQ, aU, aS)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cc = aU
		cd = 2
		goto i
	}
	goto dh
di:
	dV = aS
	goto u
aF:
	J = 0
	ko = m.G1
	if ko == 2 {
		goto dj
	}
	dW = J
	dX = J
	dY = J
	cg = J
	aV = J
dk:
	ky = m.G1
	if ky == 2 {
		goto dl
	}
	aW = J
dm:
	kF = m.G1
	if kF == 0 {
		goto dn
	}
	Y = dW
	aX = dX
	aY = dY
do:
	kJ = m.G1
	if aX != 0 {
		goto dp
	}
	d0 = 1
dq:
	if d0 != 0 {
		goto dr
	}
	aZ = Y
ds:
	kO = m.G1
	if kO == 0 {
		goto dt
	}
	a0 = aX
du:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(aW == 1) != 0 {
		goto dv
	}
	Z = aZ
dw:
	kS = m.G1
	if kS == 0 {
		goto dx
	}
	ci = a0
	cj = aV
dy:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(aW == 2) != 0 {
		goto dz
	}
	d6 = cg
dA:
	kW = m.G1
	if kW == 0 {
		goto dB
	}
dC:
	d7 = Z
dD:
	kX = m.G1
	if kX == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k7 = m.G1
	if k7 == 1 {
		f = c
		g = cf
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 13
		goto a
	}
	a1 = d8
	goto aG
dj:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 20
	ks = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	ku = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dW = kt
	dX = ku
	dY = kv
	cg = kx
	aV = kw
	goto dk
j:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cn
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cg
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 20
	d8 = 0
	goto v
dl:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	aW = kE
	goto dm
dn:
	kG = m.G0
	dZ = kG - 16
	m.G0 = dZ
	kH = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	kI = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = kH
	aX = base.B2i32(kI == 0)
	aY = dZ
	goto do
dp:
	d0 = kJ
	goto dq
dr:
	kK = m.G1
	d1 = 0
	if base.B2i32(kK == d1)|base.B2i32(aW == d1) != 0 {
		goto dF
	}
	ch = Y
dG:
	kN = m.G1
	if kN == 0 {
		d7 = ch
		goto dD
	}
	aZ = ch
	goto ds
dF:
	m.StepsLeft = b - 1
	kL = Fn4357(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ck = Y
		cl = aX
		cm = aV
		cn = 0
		goto j
	}
	ch = kL
	goto dG
dt:
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d2
	a0 = d2
	goto du
dv:
	m.StepsLeft = b - 1
	kQ = Fn4356(m, a0, aZ, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	kR = m.G1
	if kR == d3 {
		ck = aZ
		cl = a0
		cm = aV
		cn = d3
		goto j
	}
	Z = kQ
	goto dw
dx:
	d4 = Z + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = Z + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	ci = d4
	cj = d5
	goto dy
dz:
	m.StepsLeft = b - 1
	kU = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		ck = Z
		cl = ci
		cm = cj
		cn = 2
		goto j
	}
	d6 = kU
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = d6
	goto dC
dE:
	m.G0 = aY + 16
	d8 = d7
	goto v
aH:
	k9 = m.G1
	if k9 == 2 {
		goto dH
	}
	a2 = t
	a3 = 16809911
	a4 = a1
dI:
	lh = m.G1
	if lh == 2 {
		goto dJ
	}
	a5 = 0
dK:
	lo = m.G1
	d9 = 0
	if base.B2i32(lo == d9)|base.B2i32(a5 == d9) != 0 {
		goto dL
	}
	a6 = a3
dM:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(a5 == 1) != 0 {
		goto dN
	}
dO:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(a5 == 2) != 0 {
		goto dP
	}
dQ:
	lw = m.G1
	if lw == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lG = m.G1
	if lG == 1 {
		f = c
		g = a1
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 14
		goto a
	}
	ec = eb
	goto aI
dH:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 12
	ld = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(co)))
	lf = *(*int32)(unsafe.Add(a, uint32(co)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(co)+8))
	a2 = le
	a3 = lf
	a4 = lg
	goto dI
k:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = cq
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a2
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = a4
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	eb = 0
	goto w
dJ:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	a5 = ln
	goto dK
dL:
	m.StepsLeft = b - 1
	lp = Fn7830(m, a3)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		cp = a3
		cq = 0
		goto k
	}
	a6 = lp
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn8389(m, a2)
	a = m.M
	b = m.StepsLeft
	ea = 1
	ls = m.G1
	if ls == ea {
		cp = a6
		cq = ea
		goto k
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	lu = Fn8392(m, a2, a6, a4)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		cp = a6
		cq = 2
		goto k
	}
	goto dQ
dR:
	eb = a4
	goto w
aJ:
	lI = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = lI
	a7 = B + 12
	goto aK
aL:
	a8 = 0
	lK = m.G1
	if lK == 2 {
		goto dS
	}
	ac = a7
	ed = a8
	ee = a8
dT:
	lS = m.G1
	if lS == 2 {
		goto dU
	}
	ad = a8
dV:
	lZ = m.G1
	if lZ == 0 {
		goto dW
	}
	C = ed
	eh = a8
	ae = ee
dX:
	l4 = m.G1
	if l4 == 0 {
		goto dY
	}
dZ:
	l6 = m.G1
	ei = 0
	if base.B2i32(l6 == ei)|base.B2i32(ad == ei) != 0 {
		goto d0
	}
	ct = C
d1:
	l9 = m.G1
	if l9 == 0 {
		goto d2
	}
d3:
	a9 = ct
d4:
	ma = m.G1
	if ma != 0 {
		goto d5
	}
	af = ae + 12
d6:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(ad == 1) != 0 {
		goto d7
	}
	ba = a9
d8:
	me = m.G1
	if me == 0 {
		goto d9
	}
	bb = ba
ea:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(ad == 2) != 0 {
		goto eb
	}
ec:
	mi = m.G1
	if mi == 0 {
		goto ed
	}
	cu = bb
ee:
	mj = m.G1
	if mj == 0 {
		goto ef
	}
	cv = cu
eg:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ad == 3) != 0 {
		goto eh
	}
ei:
	mm = m.G1
	if mm == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mw = m.G1
	if mw == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = a7
		n = 15
		goto a
	}
	D = el
	goto aM
dS:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 12
	lO = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	lQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ac = lP
	ed = lQ
	ee = lR
	goto dT
b:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = be
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bc
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ae
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	el = 0
	goto x
dU:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	ad = lY
	goto dV
dW:
	l3 = m.G0
	ef = l3 - 16
	m.G0 = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = eg
	eh = base.B2i32(eg == 0)
	ae = ef
	goto dX
dY:
	if eh != 0 {
		goto y
	}
	if C&3 != 0 {
		goto y
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if l5&31 == 5 {
		a9 = C
		goto d4
	}
y:
	goto dZ
d0:
	m.StepsLeft = b - 1
	l7 = Fn5985(m, C, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		bc = ac
		bd = C
		be = 0
		goto b
	}
	ct = l7
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	goto d3
d5:
	af = ac
	goto d6
d7:
	m.StepsLeft = b - 1
	mc = Fn7504(m, a9, af)
	a = m.M
	b = m.StepsLeft
	ej = 1
	md = m.G1
	if md == ej {
		bc = af
		bd = a9
		be = ej
		goto b
	}
	ba = mc
	goto d8
d9:
	if ba != 0 {
		cu = ba
		goto ee
	}
	ek = *(*int32)(unsafe.Add(a, _consts[7]))
	mf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if mf != 0 {
		cv = ek
		goto eg
	}
	bb = ek
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn3887(m, bb, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		bc = af
		bd = bb
		be = 2
		goto b
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.G0 = ae + 16
	el = cu
	goto x
eh:
	m.StepsLeft = b - 1
	Fn3887(m, cv, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		bc = af
		bd = cv
		be = 3
		goto b
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cx = 0
	my = m.G1
	if my == 2 {
		goto ek
	}
	ag = ab
	cy = D
	cz = s
	cA = 1
	cB = t
	cC = cx
	cD = 988
	bf = 989
	em = cx
el:
	mM = m.G1
	if mM != 0 {
		goto em
	}
	bg = 0
en:
	mN = m.G1
	if mN == 2 {
		goto eo
	}
	cE = cx
ep:
	mU = m.G1
	en = 0
	if base.B2i32(mU == en)|base.B2i32(cE == en) != 0 {
		goto eq
	}
	bi = bf
er:
	mX = m.G1
	if mX|bi == 0 {
		goto es
	}
et:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(cE == 1) != 0 {
		goto eu
	}
	ep = bg
ev:
	eq = ep
ew:
	m2 = m.G1
	if m2 == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nc = m.G1
	if nc == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = D
		n = 16
		goto a
	}
	ah = et
	goto aO
ek:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 36
	mC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(u)))
	mE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	mK = *(*int32)(unsafe.Add(a, uint32(u)+32))
	mL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = mD
	cy = mL
	cz = mE
	cA = mF
	cB = mG
	cC = mH
	cD = mI
	bf = mJ
	em = mK
	goto el
A:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = es
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = er
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bg
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 36
	et = 0
	goto z
em:
	bg = em
	goto en
eo:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cE = mT
	goto ep
eq:
	bh = 0
	m.StepsLeft = b - 1
	mV = Fn1813(m, ag, cy, cz, cA, cB, cC, cD, bf, bh, bh, bh)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		er = bf
		es = bh
		goto A
	}
	bi = mV
	goto er
es:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if mY == 0 {
		eq = bg
		goto ew
	}
	goto et
eu:
	m.StepsLeft = b - 1
	m0 = Fn1643(m, ag, bi)
	a = m.M
	b = m.StepsLeft
	eo = 1
	m1 = m.G1
	if m1 == eo {
		er = bi
		es = eo
		goto A
	}
	ep = m0
	goto ev
ex:
	et = eq
	goto z
aP:
	ne = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ne
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1474(m, K, ah)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 17
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	ni = Fn2972(m, q, t)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 18
		goto a
	}
	eu = ni
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	bj = base.B2i32(q == 0)
	goto aW
aX:
	if bj != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4361(m, c, q)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = c
		g = bj
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 19
		goto a
	}
	goto c
a0:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
a2:
	nq = m.G1
	if nq == 2 {
		goto ey
	}
	bp = 16838476
ez:
	nx = m.G1
	if nx == 2 {
		goto eA
	}
	cF = 0
eB:
	nE = m.G1
	ev = 0
	if base.B2i32(nE == ev)|base.B2i32(cF == ev) != 0 {
		goto eC
	}
	bq = bp
eD:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(cF == 1) != 0 {
		goto eE
	}
	ex = bq
eF:
	nK = m.G1
	if nK == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nV = m.G1
	if nV == 1 {
		f = c
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 20
		goto a
	}
	br = eB
	goto a3
ey:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	bp = nw
	goto ez
C:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = ez
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	eA = 4
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + eA
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = ey
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + eA
	eB = 0
	goto B
eA:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	cF = nD
	goto eB
eC:
	m.StepsLeft = b - 1
	nF = Fn7437(m, bp)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		ey = bp
		ez = 0
		goto C
	}
	bq = nF
	goto eD
eE:
	m.StepsLeft = b - 1
	nI = Fn8326(m, bq)
	a = m.M
	b = m.StepsLeft
	ew = 1
	nJ = m.G1
	if nJ == ew {
		ey = bq
		ez = ew
		goto C
	}
	ex = nI
	goto eF
eG:
	eB = ex
	goto B
a4:
	m.StepsLeft = b - 1
	Fn3887(m, br, 16872254, 0)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		f = br
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 21
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cH
	n0 = *(*int32)(unsafe.Add(a, _consts[7]))
	cI = n0
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3887(m, cI, 16943539, B)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		f = cI
		g = eC
		h = eD
		i = cH
		j = eE
		k = d
		l = eF
		n = 22
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1622(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, i, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, d, B, al, am, an, ao, ap, aq, ar, as, a8, a9, ba, bb, bc int32
	var bd, be, l, bf, bg, C, at, au, c, T, av, v, aw, D, ax, ay int32
	var bh, az, w, aA, U, h, V, n, E, F, bi, bj, bk, G, aB, aC int32
	var bl, H, aD, bm, x, bn, aE, aF, bo, aG, bp, aH, W, bq, br, bs int32
	var bt, bu, I, e, t, bv, aI, bw, bx, X, by, y, bz, bA, J, bB int32
	var aJ, bC, bD, Y, bE, aK, bF, aL, Z, K, aa, L, bG, bH, bI, z int32
	var aM, ab, bJ, bK, aN, aO, N, O, bL, bM, bN, bO, bP, bQ, P, Q int32
	var bR, bS, bT, A, bU, u, bV, R, bW, bX, bY, ac, bZ, aP, b0, ad int32
	var S, ae, b1, b2, b3, af, ag, b4, aQ, aR, b5, b6, ah, ai, aj, ak int32
	var b7, b8, f, g, b9, aS, ca, o, p, q, r, s, cb, cc, cd, ce int32
	var cf, cg, j, ch, ci, cj int32
	k = 0
	aT = m.G1
	if aT == 2 {
		goto e
	}
	d = l0
	B = l1
	al = k
	am = k
	an = k
	ao = k
	ap = k
	aq = k
	ar = k
	as = k
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	l = k
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	at = al
	au = am
	c = an
	T = ar
j:
	av = at
	v = au
	aw = ao
	D = ap
	ax = aq
	ay = as
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto l
	}
	h = av
	V = v
	n = aw
	E = ax
	F = ay
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	I = V
	e = n
	t = D
o:
	bv = m.G1
	aI = 0
	if base.B2i32(bv == aI)|base.B2i32(l == aI) != 0 {
		goto p
	}
	X = I
q:
	by = m.G1
	if by != 0 {
		goto r
	}
	y = base.B2i32(X == 0)
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	J = h
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	K = J
	aa = y
	L = t
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	z = K
	aM = aa
	ab = L
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	N = aM
	O = ab
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	P = N
	Q = O
M:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	A = P
O:
	bU = m.G1
	if bU != 0 {
		goto P
	}
	u = base.B2i32(4294963200 < uint32(A-4096))
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	R = z
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	S = R
	ae = A
W:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	af = S
	ag = ae
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	ai = af
	aj = e
	ak = u
ac:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 7) != 0 {
		goto ad
	}
ae:
	f = aj
	g = ak
a:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 40
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aY
	B = a7
	al = aZ
	am = a0
	an = a1
	ao = a2
	ap = a3
	aq = a4
	ar = a5
	as = a6
	goto f
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	l = be
	goto h
i:
	bg = m.G0
	C = bg - 4368
	m.G0 = C
	at = C + 16
	au = 0
	c = C
	T = C + 32
	goto j
l:
	az = B + v
	w = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+az))))
	if aA == 0 {
		goto d
	}
	if aA == 47 {
		goto d
	}
	w = w + 1
	goto aj
ak:
	U = w + v
	h = w
	V = base.B2i32(U <= v)
	n = az
	E = U
	F = U + B
	goto m
d:
	goto ak
n:
	if V != 0 {
		f = n
		g = D
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 46 {
		goto al
	}
	if h == 1 {
		f = n
		g = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h != 2 {
		x = G
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	aC = base.B2i32(aB != 46)
	if aB != 46 {
		x = G
		goto c
	}
	if G < 2 {
		f = n
		g = aC
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = G - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H+bl))))
	bm = base.B2i32(aD != 47)
	if aD != 47 {
		H = H - 1
		goto am
	}
	f = bm
	g = aC
	goto a
c:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(h+x+2 < bn)
	if aE == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = 47
	*(*uint8)(unsafe.Add(a, uint32(aF+x))) = uint8(bo)
	if h != 0 {
		goto ao
	}
	aH = aF
ap:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W + h
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 0 {
		f = W
		g = aH
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(h+(W+br)))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, _consts[16]))
	I = c + 4224
	e = bt
	t = bu
	goto o
al:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bk
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = n
	g = aE
	goto a
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, aG+bp, n, h)
	aH = aG
	goto ap
p:
	m.StepsLeft = b - 1
	bw = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = h
		p = I
		q = e
		r = t
		s = 0
		goto b
	}
	X = bw
	goto q
r:
	y = X
	goto s
t:
	if y != 0 {
		z = h
		aM = y
		ab = t
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, _consts[17]))
	if bA == 44 {
		f = e
		g = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16877957
	J = c + 96
	goto u
v:
	m.StepsLeft = b - 1
	Fn1577(m, 14, 16911088, J)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bC = m.G1
	if bC == aJ {
		o = J
		p = y
		q = e
		r = t
		s = aJ
		goto b
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	if bE != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 18894020
aq:
	if uint32(Y) <= 76 {
		goto ar
	}
	aK = 0
as:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[19]))))
	aL = bF + 18656096
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aL
	if e != 0 {
		goto at
	}
	Z = 17010062
au:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16798466
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	K = c - -64
	aa = Z
	L = aL
	goto y
ar:
	aK = Y
	goto as
at:
	Z = e
	goto au
z:
	m.StepsLeft = b - 1
	Fn1577(m, 14, 16818984, K)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = K
		p = aa
		q = e
		r = L
		s = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = L
	goto a
D:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if bK&61440 != 40960 {
		f = e
		g = ab
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	N = base.B2i32(aN < 201)
	O = aO
	goto E
F:
	if N != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 16877957
	goto G
H:
	m.StepsLeft = b - 1
	Fn1577(m, 14, 16911088, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = z
		p = N
		q = e
		r = O
		s = 3
		goto b
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = O
	goto a
L:
	bQ = *(*int32)(unsafe.Add(a, _consts[21]))
	P = c + 112
	Q = bQ
	goto M
N:
	m.StepsLeft = b - 1
	bS = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, P, 4096)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = z
		p = P
		q = e
		r = Q
		s = 4
		goto b
	}
	A = bS
	goto O
P:
	u = Q
	goto Q
R:
	if u != 0 {
		af = z
		ag = A
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16877957
	R = c + 48
	goto S
T:
	m.StepsLeft = b - 1
	Fn1577(m, 14, 16911088, R)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = R
		p = A
		q = e
		r = u
		s = 5
		goto b
	}
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bZ != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 18894020
av:
	if uint32(ac) <= 76 {
		goto aw
	}
	aP = 0
ax:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 18656096
	if e != 0 {
		goto ay
	}
	ad = 17010062
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16851691
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	S = c + 16
	ae = ad
	goto W
aw:
	aP = ac
	goto ax
ay:
	ad = e
	goto az
X:
	m.StepsLeft = b - 1
	Fn1577(m, 14, 16818984, S)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		o = S
		p = ae
		q = e
		r = u
		s = 6
		goto b
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = u
	goto a
ab:
	aQ = 0
	aR = c + 112
	*(*uint8)(unsafe.Add(a, uint32(aR+ag))) = uint8(aQ)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if b5 != 47 {
		goto aA
	}
	ah = aQ
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = c + 112
	aj = ah
	ak = aR
	goto ac
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = b6 + (af ^ -1)
	goto aB
ad:
	m.StepsLeft = b - 1
	Fn1622(m, d, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = ai
		p = ag
		q = aj
		r = ak
		s = 7
		goto b
	}
	goto ae
af:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aS != 0 {
		av = aS
		v = E + 1
		aw = f
		D = g
		ax = E
		ay = F
		goto k
	}
	goto ag
ah:
	m.G0 = c + 4368
	goto ai
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, d, j, J, v, K, w, c, D, L, N, O, P int32
	var Q, bs, bt, bu, bv, bw, bx, by, g, bz, aG, bA, aH, aI, bB, bC int32
	var an, bD, r, bE, bF, R, bG, bH, S, bI, bJ, aJ, bK, z, bL, bM int32
	var bN, E, bO, bP, bQ, t, bR, bS, T, bT, bU, bV, ao, bW, bX, bY int32
	var ap, bZ, b0, b1, F, b2, aK, U, b3, b4, V, b5, b6, b7, W, b8 int32
	var aL, G, A, b9, ca, X, cb, aM, cc, cd, aq, ce, Y, aN, ar, Z int32
	var cf, cg, ch, aO, aa, ci, H, cj, aP, as, aQ, aR, x, y, ck, cl int32
	var cm, B, e, s, cn, co, cp, cq, C, cr, at, au, cs, ct, cu, cv int32
	var ab, cw, cx, ac, cy, cz, cA, av, cB, cC, cD, cE, cF, aS, aT, aU int32
	var aw, cG, cH, ad, cI, cJ, ae, af, ag, ah, I, cK, ax, cL, aV, ay int32
	var az, aA, ai, aj, cM, aB, cN, cO, cP, cQ, cR, aW, cS, cT, h, ak int32
	var cU, cV, cW, cX, cY, cZ, c0, aX, c1, c2, al, aY, c3, c4, aZ, am int32
	var c5, a0, c6, aC, aD, aE, c7, a1, c8, c9, a2, da, db, dc, dd, de int32
	var df, dg, dh, a3, di, dj, dk, aF, dl, a4, a5, dm, k, l, n, o int32
	var p, q, dn, do, dp, dq, dr, ds, i, dt, du, dv int32
	var a6, a7, a8, a9 int64
	_, _, _, _ = bX, b0, cC, cE
	u = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	j = l1
	J = l2
	v = l3
	K = u
	w = u
	c = 1078
	D = u
	L = u
	N = u
	O = u
	P = 1100
	Q = 1
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	g = u
m:
	bz = m.G1
	if c != 0 {
		goto n
	}
	aG = 1
o:
	if aG != 0 {
		goto p
	}
	r = D
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	R = K
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	S = R
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	z = S
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	E = w
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = z
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	T = E
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ao = T
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	aK = t
	U = ao
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	V = aK
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	W = V
K:
	b8 = m.G1
	if W != 0 {
		goto L
	}
	aL = 1
M:
	if aL == 0 {
		B = j
		e = W
		s = U
		goto c
	}
	G = W
	A = U
f:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	X = j
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	ar = X
	Z = G
Q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ch = m.G1
	if ch == 0 {
		goto T
	}
	aQ = ar
	aR = Z
U:
	x = aQ
	y = aR
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	B = x
	e = y
	s = A
c:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
Z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	C = r
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	au = B
ad:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	ab = au
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	ac = ab
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	av = c
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	aT = ac
an:
	aU = aT
	aw = av
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ad = aU
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ae = ad
	af = e
	ag = s
	ah = aw
	I = C
g:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	aV = ah
au:
	ay = ae
	az = af
	aA = ag
	ai = aV
	aj = I
h:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 11) != 0 {
		goto av
	}
	a4 = ai
aw:
	a5 = a4
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 52
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bf
	j = br
	J = bg
	v = bi
	K = bp
	w = bq
	c = bo
	D = bn
	L = bm
	N = bl
	O = bk
	P = bj
	Q = bh
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = n
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 52
	m.StepsLeft = b
	return 0
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto m
n:
	aG = bz
	goto o
p:
	bA = m.G1
	aH = 0
	if base.B2i32(bA == aH)|base.B2i32(g == aH) != 0 {
		goto az
	}
	an = D
aA:
	bD = m.G1
	if bD == 0 {
		ae = j
		af = K
		ag = w
		ah = c
		I = an
		goto g
	}
	r = an
	goto q
az:
	aI = 0
	m.StepsLeft = b - 1
	bB = Fn1813(m, d, j, J, Q, v, P, O, N, L, D, aI)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = j
		l = K
		n = w
		o = c
		p = D
		q = aI
		goto a
	}
	an = bB
	goto aA
r:
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	R = base.B2i32(bF == 0)
	goto s
t:
	if R != 0 {
		aK = R
		U = w
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	S = bH
	goto u
v:
	m.StepsLeft = b - 1
	bJ = m.T0[S].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bK = m.G1
	if bK == aJ {
		k = j
		l = S
		n = w
		o = c
		p = r
		q = aJ
		goto a
	}
	z = bJ
	goto w
x:
	bM = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(bM) <= 11 {
		goto aB
	}
aC:
	a6 = *(*int64)(unsafe.Add(a, _consts[25]))
	if a6 <= 0 {
		goto d
	}
	a7 = base.I64_extend_i32_s(z)
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if a6-a7 <= a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
d:
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	E = bN
	goto y
aB:
	*(*int32)(unsafe.Add(a, _consts[24])) = 12
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	a9 = *(*int64)(unsafe.Add(a, _consts[29]))
	if a9 == 0 {
		goto d
	}
	if a8 < a9-a7 {
		goto d
	}
	G = z
	A = w
	goto f
z:
	m.StepsLeft = b - 1
	bP = m.T0[E].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = j
		l = z
		n = E
		o = c
		p = r
		q = 2
		goto a
	}
	t = bP
	goto A
B:
	if t == 0 {
		G = t
		A = E
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, _consts[30]))
	T = bS
	goto C
D:
	m.StepsLeft = b - 1
	bU = m.T0[T].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = j
		l = t
		n = T
		o = c
		p = r
		q = 3
		goto a
	}
	ao = bU
	goto E
F:
	bX = 18703064
	bY = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = bY + ao
	*(*int32)(unsafe.Add(a, _consts[26])) = ap
	bZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(bZ) < uint32(ap) {
		goto aE
	}
aF:
	b0 = 18703100
	b1 = *(*int32)(unsafe.Add(a, _consts[32]))
	F = b1 + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	b2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(F) <= uint32(b2) {
		B = j
		e = t
		s = F
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = F
	B = j
	e = t
	s = F
	goto c
aE:
	*(*int32)(unsafe.Add(a, _consts[31])) = ap
	goto aF
H:
	b4 = *(*int32)(unsafe.Add(a, _consts[28]))
	V = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = m.T0[V].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = V
		n = U
		o = c
		p = r
		q = 4
		goto a
	}
	W = b6
	goto K
L:
	aL = b8
	goto M
N:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	X = ca
	goto O
P:
	if X != 0 {
		x = X
		y = G
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		x = aM
		y = G
		goto b
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cd {
		goto aG
	}
aH:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aq)
	ce = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ce + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+288))
	aN = base.B2i32(Y == aq)
	if Y == aq {
		x = aN
		y = Y
		goto b
	}
	ar = aN
	Z = Y
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aH
R:
	m.StepsLeft = b - 1
	Fn1644(m, Z, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = ar
		l = Z
		n = A
		o = c
		p = r
		q = 5
		goto a
	}
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	ci = base.B2i32(aa == 0)
	if aa == 0 {
		x = ci
		y = aa
		goto b
	}
	H = aa
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	cj = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aP = cj + 1
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = aP
	as = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if as != 0 {
		H = as
		goto aI
	}
	aQ = aP
	aR = as
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = x
		l = y
		n = A
		o = c
		p = r
		q = 6
		goto a
	}
	goto W
X:
	ay = x
	az = y
	aA = A
	ai = c
	aj = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	cp = Fn1813(m, d, B, J, Q, v, P, O, N, L, r, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = B
		l = e
		n = s
		o = c
		p = r
		q = 7
		goto a
	}
	C = cp
	goto ab
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 0 {
		ae = at
		af = e
		ag = s
		ah = c
		I = C
		goto g
	}
	au = at
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = au
		l = e
		n = s
		o = c
		p = C
		q = 8
		goto a
	}
	goto af
ag:
	cv = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = base.B2i32(cv == 0)
	goto ah
ai:
	if ab != 0 {
		aU = ab
		aw = c
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = cx
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = m.T0[ac].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = ac
		l = e
		n = s
		o = c
		p = C
		q = 9
		goto a
	}
	av = cz
	goto al
am:
	cC = 18703064
	cD = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = cD - av
	cE = 18703100
	cF = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = cF - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aS
	aT = aS
	goto an
ap:
	cH = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = cH
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = ad
		l = e
		n = s
		o = aw
		p = C
		q = 10
		goto a
	}
	goto as
at:
	if I != 0 {
		ay = ae
		az = af
		aA = ag
		ai = ah
		aj = I
		goto h
	}
	ax = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if cL == ax {
		a5 = ax
		goto ax
	}
	aV = ax
	goto au
av:
	aB = 0
	cN = m.G1
	if cN == 2 {
		goto aJ
	}
	h = d
	ak = aj
aK:
	cU = m.G1
	if cU == 2 {
		goto aL
	}
	aX = aB
aM:
	c1 = m.G1
	if c1 == 0 {
		goto aN
	}
	al = aB
	aY = aB
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aE = ak
aQ:
	c7 = m.G1
	a1 = 0
	if base.B2i32(c7 == a1)|base.B2i32(aX == a1) != 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if c9 == 0 {
		goto aT
	}
	a2 = aE
aU:
	da = m.G1
	if da == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		k = ay
		l = az
		n = aA
		o = ai
		p = aj
		q = 11
		goto a
	}
	a4 = aF
	goto aw
aJ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h = cS
	ak = cT
	goto aK
aW:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aE
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aF = 0
	goto e
aL:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aX = c0
	goto aM
aN:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	al = c2
	aY = base.B2i32(ak == 3082)
	goto aO
aP:
	if aY|al&255 == 0 {
		a2 = ak
		goto aU
	}
	c4 = base.B2i32(al&255 == 0)
	if al&255 == 0 {
		aD = c4
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if aZ != 0 {
		aD = aZ
		goto i
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = am
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(am)
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+328))
	a0 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = a0
	if a0 == am {
		goto aX
	}
	aC = am
aY:
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aC)
	aD = aC
i:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	aE = aD
	goto aQ
aX:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	aC = c6
	goto aY
aR:
	m.StepsLeft = b - 1
	Fn1651(m, h, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aW
	}
	goto aS
aT:
	aF = 7
	goto e
aV:
	db = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aF = a2 & db
	goto e
ay:
	m.StepsLeft = b
	return a5
}
func Fn1837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bM, bN, bO, bP, bQ, r, bR, bS, bT, bU, bV, bW, s, T, aJ int32
	var U, V, W, bX, bY, bZ, b0, b1, b2, b3, e, b4, X, b5, b6, aq int32
	var Y, b7, aK, A, t, aL, aM, ar, b8, B, b9, aN, aO, ca, C, D int32
	var Z, E, cb, F, cc, aP, cd, ce, G, cf, H, aa, cg, aQ, aR, aS int32
	var aT, aU, as, ab, aV, aW, aX, ch, aY, ci, cj, p, ac, aZ, a0, a1 int32
	var ck, I, u, ad, a2, a3, a4, a5, J, a6, ae, a7, af, a8, at, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, cl int32
	var c, au, K, f, g, v, cm, cn, ag, co, cp, ah, cq, cr, bp, cs int32
	var L, ct, cu, cv, N, cw, cx, cy, q, cz, cA, ai, cB, cC, cD, av int32
	var cE, cF, cG, aw, cH, cI, cJ, w, bq, br, bs, aj, ax, cK, cL, O int32
	var cM, cN, cO, ak, cP, al, am, d, cQ, bt, bu, bv, bw, ay, az, cR int32
	var aA, aB, aC, aD, cS, cT, cU, bx, P, by, bz, Q, cV, bA, R, x int32
	var cW, bB, cX, cY, cZ, aE, c0, bC, bD, S, c1, an, bE, aF, aG, c2 int32
	var c3, ao, c4, c5, ap, c6, c7, c8, aH, c9, da, db, dc, dd, bF, bG int32
	var bH, de, df, aI, dg, dh, di, h, i, j, k, l, n, o, dj, dk int32
	var dl, dm, dn, do, y, dp, dq, dr int32
	var bI, bJ, bK, bL int64
	_, _, _, _ = cF, cI, da, dc
	z = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	s = l0
	T = l1
	aJ = z
	U = z
	V = z
	W = z
g:
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = z
i:
	b4 = m.G1
	if b4 != 0 {
		goto j
	}
	X = base.B2i32(s == 0)
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	aq = T
	Y = X
m:
	b7 = m.G1
	if Y != 0 {
		goto n
	}
	aK = 1
o:
	if aK != 0 {
		goto p
	}
	as = s
	ab = aq
	aV = Y
	aW = U
	aX = V
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	p = as
	ac = ab
	aZ = aV
	a0 = aW
	a1 = aX
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	bd = p
	be = ac
	bf = aZ
	bg = a0
	bh = a1
	bi = W
u:
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
	bo = bi
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	c = bj
	au = bk
	K = bl
	f = bm
	g = bn
	v = bo
d:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	ag = au
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ah = ag
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	L = ah
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	N = K
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	q = v
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	ai = L
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	av = ai
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	bs = av
	aj = N
	ax = q
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	O = bs
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	ak = ax
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	al = O
	am = aj
	d = ak
b:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	aB = al
	aC = am
	aD = f
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bx = g
V:
	P = aB
	by = aC
	bz = aD
	Q = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto X
	}
	R = by
	x = bz
Y:
	cW = m.G1
	if x != 0 {
		goto Z
	}
	bB = 1
aa:
	if bB != 0 {
		goto ab
	}
	bD = R
	S = Q
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	aF = P
	aG = bD
ae:
	c2 = m.G1
	if c2 == 0 {
		goto af
	}
	ao = c
ag:
	c4 = m.G1
	if c4 == 0 {
		goto ah
	}
	ap = ao
ai:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	aH = ap
ak:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	bG = aH
am:
	bH = bG
an:
	de = m.G1
	if de == 0 {
		goto ao
	}
	aI = bH
ap:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bR
	T = bW
	aJ = bS
	U = bT
	V = bU
	W = bV
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = o
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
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
	e = b3
	goto i
j:
	X = aJ
	goto k
l:
	if X != 0 {
		bj = s
		bk = T
		bl = X
		bm = U
		bn = V
		bo = W
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = T - 1
	Y = base.B2i32(uint32(b6) < 4001)
	goto m
n:
	aK = b7
	goto o
p:
	A = s
	t = aq
	aL = Y
	aM = U
	ar = V
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	C = A
	D = aL
	Z = aM
	E = ar
av:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
	F = Z
ax:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(e == aP) != 0 {
		goto ay
	}
	G = C
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	H = G
	aa = F
e:
	cg = m.G1
	if cg == 0 {
		goto aB
	}
	aT = t
	aU = D
aC:
	as = H
	ab = aT
	aV = aU
	aW = aa
	aX = E
	goto q
au:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b9 = base.B2i32(B == 0)
	if B == 0 {
		p = A
		ac = t
		aZ = B
		a0 = b9
		a1 = ar
		goto s
	}
	aN = base.I32_div_u_s(t, B)
	aO = aN<<2 + A
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	C = ca
	D = B
	Z = aO
	E = aN
	goto av
aw:
	if C != 0 {
		H = C
		aa = Z
		goto e
	}
	F = Z + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn1836(m, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = C
		i = t
		j = D
		k = F
		l = E
		n = W
		o = 0
		goto a
	}
	G = cd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		H = G
		aa = F
		goto e
	}
	m.StepsLeft = b
	return 7
aB:
	aQ = t - D*E
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(4000 < uint32(aR))
	if 4000 < uint32(aR) {
		A = H
		t = aQ
		aL = aS
		aM = aa
		ar = E
		goto at
	}
	aT = aQ
	aU = aS
	goto aC
r:
	aY = int32(uint32(ab)>>3) + as
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	cj = int32(int64(ci) | int64(int32(1)<<(uint(ab&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+12)) = uint8(cj)
	m.StepsLeft = b
	return 0
t:
	I = ac + 1
	u = p + 12
	ad = base.I32_rem_u_s(ac, int32(125))
	a2 = *(*int32)(unsafe.Add(a, uint32(u+ad<<2)))
	if a2 != 0 {
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = base.B2i32(124 <= uint32(af))
	if 124 <= uint32(af) {
		c = p
		au = ad
		K = af
		f = u
		g = I
		v = a8
		goto d
	}
	at = ad
	a9 = af
	ba = a8
aE:
	bb = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb
	bc = u + at<<2
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	bd = bc
	be = at
	bf = bb
	bg = u
	bh = I
	bi = ba
	goto u
aD:
	a3 = ad
	a4 = a2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == I {
		goto aG
	}
	a5 = a3 + 1
	if 124 < uint32(a5) {
		goto aH
	}
	J = a5
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(u+J<<2)))
	if a6 != 0 {
		a3 = J
		a4 = a6
		goto aF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = base.B2i32(uint32(ae) < 62)
	if uint32(ae) < 62 {
		at = J
		a9 = ae
		ba = a7
		goto aE
	}
	c = p
	au = J
	K = ae
	f = u
	g = I
	v = a7
	goto d
aG:
	m.StepsLeft = b
	return 0
aH:
	J = 0
	goto aI
w:
	m.StepsLeft = b
	return 0
x:
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = base.B2i32(cn == 0)
	goto y
z:
	if ag != 0 {
		bs = ag
		aj = K
		ax = v
		goto M
	}
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = cp
	goto A
B:
	m.StepsLeft = b - 1
	cr = m.T0[ah].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cs = m.G1
	if cs == bp {
		h = c
		i = ah
		j = K
		k = f
		l = g
		n = v
		o = bp
		goto a
	}
	L = cr
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(cu) <= 499 {
		goto aJ
	}
aK:
	bI = *(*int64)(unsafe.Add(a, _consts[25]))
	if bI <= 0 {
		goto c
	}
	bJ = base.I64_extend_i32_s(L)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if bI-bJ <= bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
c:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cv
	goto E
aJ:
	*(*int32)(unsafe.Add(a, _consts[24])) = 500
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[29]))
	if bL == 0 {
		goto c
	}
	if bK < bL-bJ {
		goto c
	}
	m.StepsLeft = b
	return 7
F:
	m.StepsLeft = b - 1
	cx = m.T0[N].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = c
		i = L
		j = N
		k = f
		l = g
		n = v
		o = 2
		goto a
	}
	q = cx
	goto G
H:
	if q != 0 {
		cA = *(*int32)(unsafe.Add(a, _consts[30]))
		ai = cA
		goto I
	}
	m.StepsLeft = b
	return 7
J:
	m.StepsLeft = b - 1
	cC = m.T0[ai].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ai
		j = N
		k = f
		l = g
		n = q
		o = 3
		goto a
	}
	av = cC
	goto K
L:
	cF = 18703064
	cG = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = cG + av
	*(*int32)(unsafe.Add(a, _consts[26])) = aw
	cH = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cH) < uint32(aw) {
		goto aM
	}
aN:
	cI = 18703100
	cJ = *(*int32)(unsafe.Add(a, _consts[32]))
	w = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = w
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	br = base.B2i32(uint32(w) <= uint32(bq))
	if uint32(w) <= uint32(bq) {
		al = w
		am = br
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = w
	al = w
	am = br
	d = q
	goto b
aM:
	*(*int32)(unsafe.Add(a, _consts[31])) = aw
	goto aN
N:
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	O = cL
	goto O
P:
	m.StepsLeft = b - 1
	cN = m.T0[O].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = c
		i = O
		j = aj
		k = f
		l = g
		n = ax
		o = 4
		goto a
	}
	ak = cN
	goto Q
R:
	if ak != 0 {
		al = O
		am = aj
		d = ak
		goto b
	}
	m.StepsLeft = b
	return 7
S:
	bt = 500
	base.MemoryCopy(m, d, f, bt)
	base.MemoryFill(m, f, int32(0), bt)
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = 125
	bw = base.I32_div_u_s(bu, bv)
	ay = bw + base.B2i32(bw*bv != bu)
	az = 4000
	cR = base.B2i32(uint32(az) < uint32(ay))
	if uint32(az) < uint32(ay) {
		goto aO
	}
	aA = az
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = 0
	aC = aA
	aD = cR
	goto T
aO:
	aA = ay
	goto aP
U:
	m.StepsLeft = b - 1
	cT = Fn1837(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = c
		i = aB
		j = aC
		k = aD
		l = g
		n = d
		o = 5
		goto a
	}
	bx = cT
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P+d)))
	R = bA
	x = base.B2i32(bA == 0)
	goto Y
Z:
	bB = cW
	goto aa
ab:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 6) != 0 {
		goto aQ
	}
	aE = R
aR:
	c0 = m.G1
	if c0 != 0 {
		goto aS
	}
	bC = aE | Q
aT:
	bD = aE
	S = bC
	goto ac
aQ:
	m.StepsLeft = b - 1
	cY = Fn1837(m, c, R)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = c
		i = P
		j = R
		k = x
		l = Q
		n = d
		o = 6
		goto a
	}
	aE = cY
	goto aR
aS:
	bC = Q
	goto aT
ad:
	an = P + 4
	bE = base.B2i32(an != 500)
	if an != 500 {
		P = an
		by = bE
		bz = x
		Q = S
		goto W
	}
	aF = an
	aG = bE
	goto ae
af:
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = base.B2i32(c3 == 0)
	goto ag
ah:
	if ao != 0 {
		bH = ao
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = c5
	goto ai
aj:
	m.StepsLeft = b - 1
	c7 = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = ap
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 7
		goto a
	}
	aH = c7
	goto ak
al:
	da = 18703064
	db = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = db - aH
	dc = 18703100
	dd = *(*int32)(unsafe.Add(a, _consts[32]))
	bF = dd - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bF
	bG = bF
	goto am
ao:
	df = *(*int32)(unsafe.Add(a, _consts[34]))
	aI = df
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = aI
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return S
}
func Fn2058(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var p, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, e, n, A, B int32
	var C, aY, aZ, a0, a1, a2, a3, a4, D, a5, a6, E, F, t, u, d int32
	var a7, b, G, H, I, J, K, L, N, O, g, P, a8, v, a9, c int32
	var Q, R, S, T, U, V, W, X, h, Y, Z, aa, q, ab, ba, r int32
	var bb, ac, ad, bc, bd, s, be, bf, w, ae, af, bg, ag, ah, ai, aj int32
	var ak, al, am, an, x, bh, ao, ap, bi, bj, bk, bl, bm, bn, bo, o int32
	var bp, bq, br int32
	var bs, y, aq, ar, as, at, au, av, aw, ax, bt, i, bu, z, ay, az int64
	var aA, aB, aC, aD, aE, aF, bv, j, bw, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, bx, k int64
	p = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	e = l0
	n = l1
	A = p
	B = p
	C = p
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	D = p
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	y = 0
	t = A
	u = B
	d = C
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	Z = t
	aa = u
m:
	q = Z
	ab = aa
n:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ba = m.G1
	if ba != 0 {
		goto o
	}
	r = d + 12
p:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(D == ac) != 0 {
		goto q
	}
	s = r
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	af = s
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
v:
	x = af
d:
	bh = m.G1
	if bh != 0 {
		goto w
	}
	ao = 0
x:
	ap = ao
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aT
	n = aX
	A = aU
	B = aV
	C = aW
	goto g
A:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	m.StepsLeft = f
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = a4
	goto i
j:
	a6 = m.G0
	E = a6 - 32
	m.G0 = E
	bs = *(*int64)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = bs
	t = F
	u = base.B2i32(F == 0)
	d = E
	goto k
l:
	if u == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+40))
	z = base.I64_rem_s(y, base.I64_extend_i32_s(P))
	a8 = base.B2i32(z == 0)
	if z == 0 {
		Y = a8
		goto e
	}
	v = base.I32_wrap_i64(z)
	if P-v < 9 {
		Y = v
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c = a9 + v
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ay = base.I64_extend_i32_u(Q) & 255
	if 0 <= Q {
		j = ay
		h = c
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	az = base.I64_extend_i32_u(R)&255 ^ ay<<7
	if R < 0 {
		goto C
	}
	j = az & 16383
	h = c + 1
a:
	*(*int64)(unsafe.Add(a, uint32(n))) = j
	bw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bw + base.I64_extend_i32_u((h-c+1)&255)
	x = h
	goto d
B:
	b = t + base.I32_wrap_i64(y)
	G = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aq = base.I64_extend_i32_u(G) & 255
	if 0 <= G {
		i = aq
		g = b
		goto b
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	ar = base.I64_extend_i32_u(H)&255 ^ aq<<7
	if H < 0 {
		goto D
	}
	i = ar & 16383
	g = b + 1
b:
	*(*int64)(unsafe.Add(a, uint32(n))) = i
	bu = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bu + base.I64_extend_i32_u((g-b+1)&255)
	x = g
	goto d
D:
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	as = base.I64_extend_i32_u(I)&255 ^ ar<<7
	if !(I < 0) {
		i = as ^ 2113536
		g = b + 2
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	at = base.I64_extend_i32_u(J)&255 ^ as<<7 ^ 270548992
	if 0 <= J {
		i = at
		g = b + 3
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	au = base.I64_extend_i32_u(K)&255 ^ at<<7 ^ 16384
	if 0 <= K {
		i = au
		g = b + 4
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	av = base.I64_extend_i32_u(L)&255 ^ au<<7 ^ 16384
	if 0 <= L {
		i = av
		g = b + 5
		goto b
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aw = base.I64_extend_i32_u(N)&255 ^ av<<7 ^ 16384
	if 0 <= N {
		i = aw
		g = b + 6
		goto b
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ax = base.I64_extend_i32_u(O)&255 ^ aw<<7 ^ 16384
	if 0 <= O {
		i = ax
		g = b + 7
		goto b
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	i = bt | ax<<8 ^ 32768
	g = b + 8
	goto b
e:
	Z = 0
	aa = Y
	goto m
C:
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	aA = base.I64_extend_i32_u(S)&255 ^ az<<7
	if !(S < 0) {
		j = aA ^ 2113536
		h = c + 2
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aB = base.I64_extend_i32_u(T)&255 ^ aA<<7 ^ 270548992
	if 0 <= T {
		j = aB
		h = c + 3
		goto a
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	aC = base.I64_extend_i32_u(U)&255 ^ aB<<7 ^ 16384
	if 0 <= U {
		j = aC
		h = c + 4
		goto a
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	aD = base.I64_extend_i32_u(V)&255 ^ aC<<7 ^ 16384
	if 0 <= V {
		j = aD
		h = c + 5
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aE = base.I64_extend_i32_u(W)&255 ^ aD<<7 ^ 16384
	if 0 <= W {
		j = aE
		h = c + 6
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aF = base.I64_extend_i32_u(X)&255 ^ aE<<7 ^ 16384
	if 0 <= X {
		j = aF
		h = c + 7
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j = bv | aF<<8 ^ 32768
	h = c + 8
	goto a
o:
	r = ab
	goto p
q:
	ad = 1
	m.StepsLeft = f - 1
	bc = Fn2059(m, e, ad, r)
	a = m.M
	f = m.StepsLeft
	bd = m.G1
	if bd == ad {
		goto A
	}
	s = bc
	goto r
s:
	if s != 0 {
		ap = s
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(d+16|q&15))) = uint8(w)
	ae = base.B2i32(w < 0)
	if w < 0 {
		q = q + 1
		ab = ae
		goto n
	}
	af = ae
	goto t
u:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	aG = base.I64_extend_i32_u(ag) & 255
	if 0 <= ag {
		k = aG
		goto c
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+17)))
	aH = base.I64_extend_i32_u(ah)&255 ^ aG<<7
	if ah < 0 {
		goto E
	}
	k = aH & 16383
c:
	*(*int64)(unsafe.Add(a, uint32(n))) = k
	goto v
E:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+18)))
	aI = base.I64_extend_i32_u(ai)&255 ^ aH<<7
	if !(ai < 0) {
		k = aI ^ 2113536
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+19)))
	aJ = base.I64_extend_i32_u(aj)&255 ^ aI<<7 ^ 270548992
	if 0 <= aj {
		k = aJ
		goto c
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+20)))
	aK = base.I64_extend_i32_u(ak)&255 ^ aJ<<7 ^ 16384
	if 0 <= ak {
		k = aK
		goto c
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+21)))
	aL = base.I64_extend_i32_u(al)&255 ^ aK<<7 ^ 16384
	if 0 <= al {
		k = aL
		goto c
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+22)))
	aM = base.I64_extend_i32_u(am)&255 ^ aL<<7 ^ 16384
	if 0 <= am {
		k = aM
		goto c
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+23)))
	aN = base.I64_extend_i32_u(an)&255 ^ aM<<7 ^ 16384
	if 0 <= an {
		k = aN
		goto c
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	k = bx | aN<<8 ^ 32768
	goto c
w:
	ao = x
	goto x
z:
	m.G0 = d + 32
	m.StepsLeft = f
	return ap
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, bs, aE, d int32
	var v, aj, G, H, ak, bt, bu, bv, bw, bx, by, bz, f, bA, aF, I int32
	var bB, bC, J, bD, K, bE, aG, L, bF, al, w, aH, aI, aJ, aK, am int32
	var aL, aM, aN, an, aO, aP, bG, D, aQ, x, bH, ao, aR, bI, aS, bJ int32
	var aT, ap, N, aU, aq, O, aV, ar, as, at, P, aW, Q, R, aX, bK int32
	var aY, au, S, r, bL, aZ, bM, bN, c, bO, bP, T, bQ, bR, a0, bS int32
	var y, bT, bU, U, bV, bW, V, bX, bY, bZ, av, b0, b1, b2, b3, b4 int32
	var a1, a2, a3, aw, b5, b6, W, b7, b8, b9, ax, X, ca, cb, a4, a5 int32
	var a6, a7, Y, z, h, s, cc, cd, Z, ce, cf, aa, cg, ch, ci, A int32
	var cj, ck, cl, ab, cm, cn, co, i, cp, cq, ac, cr, cs, ct, ay, cu int32
	var cv, cw, az, cx, cy, cz, aA, cA, a8, a9, cB, cC, ad, cD, cE, cF int32
	var ae, cG, ba, aB, cH, bb, bc, bd, cI, e, cJ, aC, cK, j, k, l int32
	var n, o, cL, cM, cN, cO, cP, cQ, p, cR, cS, cT int32
	var cU, E, af, cV, B, t, cW, C, aD, be, F, bf, ag, ah, bg, u int64
	var cX, q int64
	_, _, _, _, _ = b1, b3, cb, cv, cy
	ai = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	aE = l0
	d = l1
	v = l2
	aj = l3
	G = l4
	H = ai
	ak = ai
	E = 0
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	f = ai
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = aE
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	au = I
	S = H
	r = ak
	af = E
r:
	bL = m.G1
	aZ = 0
	if base.B2i32(bL == aZ)|base.B2i32(f == aZ) != 0 {
		goto s
	}
	c = au
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	T = S
	B = af
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	y = T
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	U = d
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	V = U
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	av = y
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a2 = V
F:
	a3 = a2
	aw = av
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	W = a3
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	ax = W
	X = aw
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	Y = c
	z = ax
	h = X
	s = r
	C = B
d:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	Z = Y
P:
	ce = m.G1
	if ce == 0 {
		goto Q
	}
	aa = Z
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	A = aa
T:
	cj = m.G1
	if cj == 0 {
		goto U
	}
	ab = z
	ah = C
V:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	i = A
X:
	cp = m.G1
	if cp == 0 {
		goto Y
	}
	ac = ab
Z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	ay = ac
ab:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
	a8 = i
	a9 = ay
	bg = ah
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ad = a8
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ae = ad
ah:
	cG = m.G1
	if ae != 0 {
		goto ai
	}
	ba = 1
aj:
	if ba == 0 {
		e = ae
		goto e
	}
	aB = ae
h:
	cH = m.G1
	if cH != 0 {
		goto ak
	}
	bb = 7
al:
	bc = aB
	bd = bb
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	e = bc
e:
	cJ = m.G1
	if cJ == 0 {
		goto ao
	}
ap:
	aC = e
i:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 36
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = bm
	d = bs
	v = bn
	aj = bo
	G = bp
	H = bq
	ak = br
	E = cU
	goto l
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = o
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 36
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto n
o:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	I = base.B2i32(d == aF)
	goto p
q:
	if I != 0 {
		Y = I
		z = d
		h = H
		s = ak
		C = E
		goto d
	}
	if d&3 == 0 {
		w = d
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		goto ar
	}
	J = d + 1
	if J&3 == 0 {
		w = J
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 0 {
		D = J
		goto c
	}
	K = d + 2
	if K&3 == 0 {
		w = K
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bE == 0 {
		D = K
		goto c
	}
	aG = 3
	L = d + aG
	if L&aG == 0 {
		w = L
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bF == 0 {
		D = L
		goto c
	}
	al = d + 4
	if al&3 != 0 {
		D = al
		goto c
	}
	w = al
b:
	aH = w - 5
	aI = w - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	am = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = am
		goto as
	}
	aN = aK
	an = am
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bG != 0 {
		aN = aP
		an = an + aO
		goto at
	}
	D = aP
c:
	aQ = D - d
au:
	x = aQ & 1073741823
	bH = base.B2i32(uint32(x) < 2)
	if uint32(x) < 2 {
		Y = bH
		z = d
		h = H
		s = x
		C = E
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aR = base.B2i32(ao == 92)
	if aR == 0 {
		goto av
	}
aw:
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	if aS <= 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[36]))
	aT = aS
	ap = bJ
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+52))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if O == 0 {
		Q = aq
		R = O
		goto f
	}
	if aq != O {
		Q = aq
		R = O
		goto f
	}
	aV = 1
	ar = aU + aV
	as = d + aV
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if P == 0 {
		Q = at
		R = P
		goto f
	}
	aW = 1
	if at == P {
		ar = ar + aW
		as = as + aW
		goto ay
	}
	Q = at
	R = P
f:
	if R-Q != 0 {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)+48))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = bK + 1
	aC = N
	goto i
ar:
	aQ = 0
	goto au
av:
	bI = base.B2i32(ao != 47)
	if ao != 47 {
		Y = bI
		z = d
		h = aR
		s = x
		C = E
		goto d
	}
	goto aw
j:
	aY = x + 59
	au = aY
	S = 7
	r = x
	af = base.I64_extend_i32_u(aY)
	goto r
az:
	aX = aT - 1
	if aX != 0 {
		aT = aX
		ap = ap + 4
		goto ax
	}
	goto j
s:
	m.StepsLeft = b - 1
	bM = Fn1588(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = au
		k = d
		l = S
		n = r
		q = af
		o = 0
		goto a
	}
	c = bM
	goto t
u:
	if c == 0 {
		bc = c
		bd = S
		goto am
	}
	cV = int64(*(*int32)(unsafe.Add(a, _consts[35])))
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	T = bP
	B = cV<<2 + 4
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn1591(m, T, B)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bS = m.G1
	if bS == a0 {
		j = c
		k = d
		l = T
		n = r
		q = B
		o = a0
		goto a
	}
	y = bR
	goto x
y:
	if y != 0 {
		ax = d
		X = y
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	U = base.B2i32(bU == 0)
	goto z
A:
	if U != 0 {
		a3 = U
		aw = y
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	V = bW
	goto B
C:
	m.StepsLeft = b - 1
	bY = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = c
		k = V
		l = y
		n = r
		q = B
		o = 2
		goto a
	}
	av = bY
	goto D
E:
	b1 = 18703064
	b2 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b2 - av
	b3 = 18703100
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a1 = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a1
	a2 = a1
	goto F
H:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	W = b6
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = W
		l = aw
		n = r
		q = B
		o = 3
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 7
N:
	cb = 18703336
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a4<<2+X))) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, _consts[36])) = X
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[35])) = a4 + a5
	a6 = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	cW = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	a7 = r + a5
	if a7 != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	aC = c
	goto i
aA:
	base.MemoryCopy(m, a6, ax, a7)
	goto aB
O:
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = base.B2i32(cd == 0)
	goto P
Q:
	if Z != 0 {
		a8 = Z
		a9 = z
		bg = C
		goto ad
	}
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = cf
	goto R
S:
	m.StepsLeft = b - 1
	ch = m.T0[aa].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aa
		k = z
		l = h
		n = s
		q = C
		o = 4
		goto a
	}
	A = ch
	goto T
U:
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ck) <= 55 {
		goto aC
	}
aD:
	aD = *(*int64)(unsafe.Add(a, _consts[25]))
	if aD <= 0 {
		ag = aD
		goto g
	}
	be = base.I64_extend_i32_s(A)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if aD-be <= F {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	ag = F
g:
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = cl
	ah = ag
	goto V
aC:
	*(*int32)(unsafe.Add(a, _consts[24])) = 56
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	bf = *(*int64)(unsafe.Add(a, _consts[29]))
	if bf == 0 {
		ag = F
		goto g
	}
	if F < bf-be {
		ag = F
		goto g
	}
	aB = A
	goto h
W:
	m.StepsLeft = b - 1
	cn = m.T0[ab].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = A
		k = ab
		l = h
		n = s
		q = ah
		o = 5
		goto a
	}
	i = cn
	goto X
Y:
	if i == 0 {
		aB = i
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = cq
	goto Z
aa:
	m.StepsLeft = b - 1
	cs = m.T0[ac].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		k = ac
		l = h
		n = s
		q = ah
		o = 6
		goto a
	}
	ay = cs
	goto ab
ac:
	cv = 18703064
	cw = *(*int32)(unsafe.Add(a, _consts[26]))
	az = cw + ay
	*(*int32)(unsafe.Add(a, _consts[26])) = az
	cx = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cx) < uint32(az) {
		goto aF
	}
aG:
	cy = 18703100
	cz = *(*int32)(unsafe.Add(a, _consts[32]))
	aA = cz + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aA
	cA = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(aA) <= uint32(cA) {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = aA
	e = i
	goto e
aF:
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	goto aG
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = cC
	goto af
ag:
	m.StepsLeft = b - 1
	cE = m.T0[ad].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = ad
		k = a9
		l = h
		n = s
		q = bg
		o = 7
		goto a
	}
	ae = cE
	goto ah
ai:
	ba = cG
	goto aj
ak:
	bb = h
	goto al
an:
	m.StepsLeft = b
	return bd
ao:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 3
	cX = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cX
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	if G != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(v))) = 17924664
	m.StepsLeft = b
	return 0
aH:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj | 128
	goto aI
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var G, bj, bk, bl, bm, bn, v, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var c, f, g, ax, ay, i, Q, az, h, bx, by, bz, bA, bB, bC, bD int32
	var j, bE, aA, aB, bF, b, al, R, bG, aC, bH, aD, aE, am, bI, aF int32
	var bJ, bK, S, bL, aG, aH, aI, d, bM, an, aJ, bN, x, bO, bP, Z int32
	var y, bQ, bR, L, bS, aK, bT, aL, bU, bV, bW, bX, bY, H, bZ, aM int32
	var T, aa, b0, b1, b2, aN, aO, ao, b3, b4, aP, aQ, ab, z, b5, U int32
	var b6, aR, b7, b8, b9, ac, ca, aS, aT, cb, ap, cc, aU, aV, aW, aX int32
	var N, I, cd, aY, ce, cf, aZ, cg, a0, a1, V, W, X, ch, ci, cj int32
	var ck, cl, ad, cm, cn, co, a2, cp, ae, cq, cr, cs, aq, ct, cu, a3 int32
	var cv, a4, a5, a6, ar, af, as, cw, cx, at, ag, ah, cy, a7, a8, a9 int32
	var ba, bb, cz, bc, J, au, O, k, K, cA, cB, bd, cC, ai, be, bf int32
	var cD, cE, cF, av, cG, aj, cH, cI, P, bg, bh, ak, cJ, Y, cK, cL int32
	var cM, cN, cO, cP, bi, A, B, C, D, E, F, cQ, cR, aw, cS, cT int32
	var cU, l, n, o, p, q, r, s, t, cV, cW, cX, cY, cZ, c0, w int32
	var c1, c2, c3 int32
	var u int64
	G = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	ax = G
	ay = G
	i = G
	Q = G
	az = G
	h = G
g:
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = G
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	b = ax
	al = ay
	R = az
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	am = al
m:
	bI = m.G1
	aF = 0
	if base.B2i32(bI == aF)|base.B2i32(j == aF) != 0 {
		goto n
	}
	S = R
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	aH = am
q:
	aI = aH
	d = S
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	aJ = aI
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	Z = aJ
	y = Q
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	L = Z
x:
	bS = m.G1
	if L != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	H = y
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	T = f
	aa = L
F:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	b2 = m.G1
	if b2 == 0 {
		A = T
		B = aa
		C = i
		D = H
		E = d
		F = h
		goto b
	}
	aN = T
	aO = aa
	ao = H
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	aP = ao
K:
	aQ = aN
	ab = aO
	z = aP
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	U = aQ
N:
	b6 = m.G1
	if U != 0 {
		goto O
	}
	aR = 1
P:
	if aR != 0 {
		goto Q
	}
	aT = U
R:
	cb = m.G1
	if cb != 0 {
		goto S
	}
	ap = base.B2i32(z == 1)
	cc = base.B2i32(g == 0)
	if g == 0 {
		a7 = ap
		a8 = cc
		a9 = i
		ba = z
		bb = h
		goto T
	}
	aU = ap
	aV = ap
U:
	aW = aU
	aX = i
	N = z
	I = aV
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	V = aW
	W = aX
	X = h
X:
	ch = m.G1
	if ch == 0 {
		goto Y
	}
Z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
ad:
	cl = m.G1
	if cl != 0 {
		goto ae
	}
	ad = b + 116
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	a2 = ad
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	ar = a2
	af = W
	as = X
aj:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	at = ar
	ag = af
	ah = as
d:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	a7 = at
	a8 = I
	a9 = ag
	ba = N
	bb = ah
T:
	cz = m.G1
	if cz != 0 {
		goto an
	}
	bc = 0
ao:
	J = a7
	au = a8
	O = bc
	k = ba
	K = bb
e:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ai = bd
	be = base.B2i32(bd < cC)
aq:
	if be != 0 {
		goto ar
	}
	bf = 1
as:
	if bf != 0 {
		goto at
	}
	aj = ai
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	bh = aj
aw:
	ak = bh
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	bi = O
az:
	A = J
	B = ak
	C = bi
	D = k
	E = d
	F = K
b:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	aw = c
aB:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 9) != 0 {
		goto aC
	}
c:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
aE:
	m.StepsLeft = e
	return
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	br = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bo
	f = bw
	g = bp
	ax = bq
	ay = br
	i = bs
	Q = bt
	az = bu
	h = bv
	goto g
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = t
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = e
	return
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto i
j:
	aA = m.G0
	aB = aA - 144
	m.G0 = aB
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = aB
	al = aA
	R = bF
	goto k
l:
	if R != 0 {
		aI = al
		d = R
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC == 0 {
		goto aF
	}
	aE = aC
aG:
	am = aE
	goto m
aF:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	aD = bH | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aD)
	aE = aD
	goto aG
n:
	m.StepsLeft = e - 1
	bJ = Fn1764(m, c)
	a = m.M
	e = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		l = c
		n = f
		o = am
		p = i
		q = Q
		r = R
		s = h
		t = 0
		goto a
	}
	S = bJ
	goto o
p:
	aG = base.B2i32(S == 0)
	if S == 0 {
		A = f
		B = aG
		C = i
		D = Q
		E = S
		F = h
		goto b
	}
	aH = aG
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if an != 0 {
		A = f
		B = an
		C = i
		D = Q
		E = d
		F = h
		goto b
	}
	aJ = an
	goto t
u:
	if f != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(c)))
		bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Z = base.B2i32(bP == 0)
		y = bO
		goto v
	}
	x = 0
	if g != 0 {
		aW = x
		aX = x
		N = x
		I = x
		goto V
	}
	J = x
	au = x
	O = x
	k = x
	K = h
	goto e
w:
	if Z != 0 {
		aN = f
		aO = Z
		ao = y
		goto I
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	L = base.B2i32(bR == 0)
	goto x
y:
	aK = bS
	goto z
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 1) != 0 {
		goto aH
	}
aI:
	bV = m.G1
	if bV == 0 {
		A = f
		B = L
		C = i
		D = y
		E = d
		F = h
		goto b
	}
	goto B
aH:
	m.StepsLeft = e - 1
	Fn1644(m, c, 16872097, 0)
	a = m.M
	e = m.StepsLeft
	aL = 1
	bU = m.G1
	if bU == aL {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = aL
		goto a
	}
	goto aI
C:
	m.StepsLeft = e - 1
	bX = Fn2212(m, y, f)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = 2
		goto a
	}
	H = bX
	goto D
E:
	aM = base.B2i32(0 <= H)
	if 0 <= H {
		aQ = f
		ab = aM
		z = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	T = b + 16
	aa = aM
	goto F
G:
	m.StepsLeft = e - 1
	Fn1644(m, c, 16915491, T)
	a = m.M
	e = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = T
		o = aa
		p = i
		q = H
		r = d
		s = h
		t = 3
		goto a
	}
	goto H
J:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+200)))
	aP = b4
	goto K
M:
	if base.B2i32(g == 0)&base.B2i32(z == 1) != 0 {
		goto c
	}
	U = base.B2i32(z != 1)
	goto N
O:
	aR = b6
	goto P
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 4) != 0 {
		goto aJ
	}
	ac = U
aK:
	ca = m.G1
	if ac != 0 {
		goto aL
	}
	aS = 1
aM:
	if aS == 0 {
		A = ac
		B = ab
		C = i
		D = z
		E = d
		F = h
		goto b
	}
	aT = ac
	goto R
aJ:
	m.StepsLeft = e - 1
	b8 = Fn1661(m, c)
	a = m.M
	e = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = c
		n = U
		o = ab
		p = i
		q = z
		r = d
		s = h
		t = 4
		goto a
	}
	ac = b8
	goto aK
aL:
	aS = ca
	goto aM
S:
	aU = aT
	aV = ab
	goto U
W:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	ce = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = ce + cf
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1143
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1144
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+140))
	a1 = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	V = a0
	W = base.B2i32(aZ <= a0)
	X = a1
	goto X
Y:
	if W != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto Z
aa:
	m.StepsLeft = e - 1
	Fn1644(m, c, 16966677, b)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		l = c
		n = V
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 5
		goto a
	}
	goto ab
ac:
	at = V
	ag = 0
	ah = X
	goto d
ae:
	ad = V
	goto af
ag:
	m.StepsLeft = e - 1
	cn = Fn1763(m, ad, g)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = c
		n = ad
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 6
		goto a
	}
	a2 = cn
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+248))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(ae)+248)) = cq - cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = cs & 32784
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq | ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cu <= 0 {
		goto aN
	}
	a4 = ae
aO:
	at = a4
	ag = 0
	ah = aq
	goto d
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	ar = a5
	af = a6
	as = aq
	goto aj
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	cv = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		goto aP
	}
	a4 = cv
	goto aO
ak:
	m.StepsLeft = e - 1
	Fn2210(m, c, g, af)
	a = m.M
	e = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		l = c
		n = ar
		o = I
		p = af
		q = N
		r = d
		s = as
		t = 7
		goto a
	}
	goto al
am:
	J = I
	au = I
	O = ag
	k = N
	K = ah
	goto e
an:
	bc = a9
	goto ao
ap:
	ai = au
	be = K
	goto aq
ar:
	bf = cA
	goto as
at:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 8) != 0 {
		goto aQ
	}
	av = ai
aR:
	cG = m.G1
	if cG == 0 {
		ak = av
		goto ax
	}
	aj = av
	goto au
aQ:
	m.StepsLeft = e - 1
	cE = Fn1777(m, d, 5, k, O, 0)
	a = m.M
	e = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = c
		n = J
		o = ai
		p = O
		q = k
		r = d
		s = K
		t = 8
		goto a
	}
	av = cE
	goto aR
av:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aj + 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	P = cI + aj*20
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P))) = 5
	bh = P
	goto aw
ay:
	Y = int32(1) << (uint(k) % 32)
	cK = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = int32(int64(Y) | int64(cK))
	if J != 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+k<<4)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+9)))
	if cO == 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = int32(int64(Y) | int64(cP))
	bi = Y
	goto az
aA:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = cR
	goto aB
aC:
	m.StepsLeft = e - 1
	Fn1583(m, aw, g)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = aw
		n = A
		o = B
		p = C
		q = D
		r = E
		s = F
		t = 9
		goto a
	}
	goto c
aD:
	m.G0 = b + 144
	goto aE
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bW, bX, bY, bZ, b0, k, b1, b2, b3, b4, b5, b6, b7, c, z int32
	var G, aW, as, aa, ab, b8, b9, ca, cb, cc, cd, ce, l, cf, cg, ac int32
	var ch, aX, aY, ad, ci, aZ, at, au, cj, ck, cl, cm, cn, a0, co, cp int32
	var cq, cr, cs, a1, a2, av, o, ct, cu, cv, cw, cx, H, ae, aw, I int32
	var J, K, cy, a3, cz, a4, cA, cB, a5, cC, af, cD, cE, L, e, N int32
	var O, a6, a7, a8, ax, cF, cG, a9, cH, A, P, Q, cI, ba, cJ, cK int32
	var bb, cL, ay, cM, az, cN, bc, B, bd, be, bf, bg, bh, bi, cO, cP int32
	var cQ, cR, cS, bj, cT, h, f, i, ag, R, bk, C, cU, cV, S, cW int32
	var cX, cY, cZ, j, c0, c1, aA, bl, ah, bm, aB, bn, c2, bo, c3, c4 int32
	var c5, aC, aD, aE, bp, bq, D, aF, c6, aG, br, c7, bs, bt, bu, bv int32
	var bw, bx, ai, d, aj, c8, c9, ak, da, al, db, by, am, dc, aH, E int32
	var bz, bA, bB, bC, aI, bD, bE, bF, aJ, bG, bH, dd, T, bI, aK, bJ int32
	var aL, U, de, df, dg, bK, dh, bL, di, dj, aM, bM, bN, aN, aO, dk int32
	var g, dl, dm, dn, do, aP, dp, aQ, dq, aR, an, ao, dr, ds, dt, bO int32
	var bP, V, du, bQ, p, bR, W, bS, X, aS, dv, bT, dw, ap, aq, dx int32
	var bU, dy, dz, dA, dB, dC, dD, bV, aT, dE, dF, q, r, s, t, u int32
	var v, w, x, dG, dH, dI, dJ, dK, dL, n, dM, dN, dO int32
	var dP, Y, dQ, Z, ar, aU, aV, y int64
	F = 0
	bW = m.G1
	if bW == 2 {
		goto e
	}
	c = l0
	z = l1
	G = l2
	aW = F
	as = F
	aa = F
	ab = F
	Y = 0
f:
	b8 = m.G1
	if b8 == 2 {
		goto g
	}
	l = F
h:
	cf = m.G1
	if cf == 0 {
		goto i
	}
	ac = aW
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	at = ac
	au = as
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	H = z
	ae = G
	aw = at
	I = au
	J = aa
	K = ab
n:
	cy = m.G1
	if ae != 0 {
		goto o
	}
	a3 = 1
p:
	if a3 != 0 {
		goto q
	}
	af = c
r:
	cD = m.G1
	if cD == 0 {
		goto s
	}
	e = af
	N = H
	O = ae
	a6 = aw
	a7 = I
	a8 = J
	ax = K
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	A = a6
	P = a7
	Q = a8
v:
	cI = m.G1
	if Q != 0 {
		goto w
	}
	ba = 1
x:
	if ba != 0 {
		goto y
	}
	az = O
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	be = A
	bf = Q
B:
	bg = az
	bh = be
	bi = bf
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	h = e
	f = N
	i = bg
	ag = bh
	R = P
	bk = bi
	C = ax
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	S = bk
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	Z = Y
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
	j = S
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bu = ag
	bv = R
	bw = C
M:
	bx = bu
	ai = bv
	d = j
	aj = bw
	ar = Z
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	aL = f
	U = bx
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	bK = aL
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	aM = bK
	bM = U
	bN = ai
	aN = d
	aO = aj
	aU = ar
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	aR = h
	an = bM
	ao = bN
V:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
X:
	dt = m.G1
	if dt == 0 {
		goto Y
	}
	p = aR
	bR = aM
	W = an
	bS = ao
	X = aN
	aS = aO
	aV = aU
Z:
	dv = m.G1
	if dv == 0 {
		goto aa
	}
	ap = bR
	aq = bS
ab:
	dx = m.G1
	if ap != 0 {
		goto ac
	}
	bU = 1
ad:
	if bU != 0 {
		goto ae
	}
af:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	aT = ap
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 6) != 0 {
		goto ai
	}
a:
	m.StepsLeft = b
	return
e:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dP = *(*int64)(unsafe.Add(a, uint32(k)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = b1
	z = b7
	G = b2
	aW = b3
	as = b4
	aa = b5
	ab = b6
	Y = dP
	goto f
b:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = x
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 36
	m.StepsLeft = b
	return
g:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto h
i:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+30)))
	ac = base.B2i32(cg&1 == 0)
	goto j
k:
	if ac != 0 {
		h = c
		f = z
		i = G
		ag = ac
		R = as
		bk = aa
		C = ab
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if aY != 0 {
		goto aj
	}
	ad = aX
ak:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+27)))
	aZ = ci | 2
	*(*uint16)(unsafe.Add(a, uint32(ad)+27)) = uint16(aZ)
	at = ad
	au = aZ
	goto l
aj:
	ad = aY
	goto ak
m:
	if G != 0 {
		e = c
		N = z
		O = G
		a6 = at
		a7 = au
		a8 = aa
		ax = ab
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+83)))
	if cl == 0 {
		goto al
	}
am:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	av = cr
	o = 18703480
an:
	ct = 96
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	H = cu
	ae = base.B2i32(av < cx)
	aw = o
	I = av
	J = cv
	K = cw
	goto n
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a2 = 20
	av = a1
	o = cs + a1*a2 - a2
	goto an
al:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a0 = cm + cn*20
	*(*int32)(unsafe.Add(a, uint32(a0-4))) = z
	co = 251
	*(*uint8)(unsafe.Add(a, uint32(a0-19))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+83)))
	if cq == 0 {
		goto ao
	}
	goto am
o:
	a3 = cy
	goto p
q:
	cz = m.G1
	a4 = 0
	if base.B2i32(cz == a4)|base.B2i32(l == a4) != 0 {
		goto ap
	}
	a5 = c
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	af = a5
	goto r
ap:
	m.StepsLeft = b - 1
	cA = Fn1777(m, c, 98, K, J, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = c
		r = H
		s = ae
		t = aw
		u = I
		v = J
		w = K
		y = Y
		x = 0
		goto b
	}
	a5 = cA
	goto aq
ar:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = I + 1
	cE = *(*int32)(unsafe.Add(a, uint32(af)+104))
	L = cE + I*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = 98
	m.StepsLeft = b
	return
u:
	cG = int32(*(*int16)(unsafe.Add(a, uint32(N)+36)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+112))
	A = a9
	P = cG
	Q = base.B2i32(a9 < cH)
	goto v
w:
	ba = cI
	goto x
y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(l == 1) != 0 {
		goto as
	}
	ay = O
at:
	cM = m.G1
	if cM == 0 {
		bg = ay
		bh = A
		bi = Q
		goto C
	}
	az = ay
	goto z
as:
	m.StepsLeft = b - 1
	cK = Fn1777(m, e, 96, O, P, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cL = m.G1
	if cL == bb {
		q = e
		r = N
		s = O
		t = A
		u = P
		v = Q
		w = ax
		y = Y
		x = bb
		goto b
	}
	ay = cK
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = A + 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)+104))
	B = bc + A*20
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(B))) = 96
	be = B
	bf = bc
	goto B
D:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+83)))
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bj = cR + cS*20
	*(*int32)(unsafe.Add(a, uint32(bj-4))) = N
	cT = 251
	*(*uint8)(unsafe.Add(a, uint32(bj-19))) = uint8(cT)
	m.StepsLeft = b
	return
F:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = cV
	goto G
H:
	if S != 0 {
		bx = ag
		ai = R
		d = S
		aj = C
		ar = Y
		goto N
	}
	dQ = int64(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	Z = dQ + 1
	goto I
J:
	m.StepsLeft = b - 1
	cY = Fn1588(m, Z)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = h
		r = f
		s = i
		t = ag
		u = R
		v = S
		w = C
		y = Z
		x = 2
		goto b
	}
	j = cY
	goto K
L:
	c1 = base.B2i32(j == 0)
	if j == 0 {
		aM = f
		bM = c1
		bN = R
		aN = j
		aO = C
		aU = Z
		goto T
	}
	aA = 0
	bl = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if aA < bl {
		goto au
	}
	bp = aA
	bq = C
av:
	D = bp
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(aF)
	c6 = base.B2i32(D <= aF)
	if D <= aF {
		bs = D
		bt = c6
		goto ax
	}
	aG = D - 1
	br = int32(*(*int8)(unsafe.Add(a, uint32(j+aG))))
	c7 = base.B2i32(br < 66)
	if br < 66 {
		D = aG
		goto aw
	}
	bs = aG
	bt = c7
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bu = bs
	bv = bt
	bw = bq
	goto M
au:
	ah = aA
	bm = bl
	aB = 5
	bn = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = c2 + aB
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo+5))))
	if c3&32 == 0 {
		goto az
	}
	aC = ah
	aD = bm
aA:
	aE = bn + 1
	if aE < base.I32_extend16_s(aD) {
		ah = aC
		bm = aD
		aB = aB + 12
		bn = aE
		goto ay
	}
	bp = aC
	bq = aE
	goto av
az:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(ah+j))) = uint8(c4)
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+34)))
	aC = ah + 1
	aD = c5
	goto aA
O:
	if d&3 == 0 {
		E = d
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c9 == 0 {
		goto aB
	}
	ak = d + 1
	if ak&3 == 0 {
		E = ak
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if da == 0 {
		T = ak
		goto d
	}
	al = d + 2
	if al&3 == 0 {
		E = al
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if db == 0 {
		T = al
		goto d
	}
	by = 3
	am = d + by
	if am&by == 0 {
		E = am
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dc == 0 {
		T = am
		goto d
	}
	aH = d + 4
	if aH&3 != 0 {
		T = aH
		goto d
	}
	E = aH
c:
	bz = E - 5
	bA = E - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aI = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aI)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aI
		goto aC
	}
	bF = bC
	aJ = aI
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dd != 0 {
		bF = bH
		aJ = aJ + bG
		goto aD
	}
	T = bH
d:
	bI = T - d
aE:
	aK = bI & 1073741823
	if aK == 0 {
		goto a
	}
	bJ = base.B2i32(i == 0)
	if i == 0 {
		p = h
		bR = bJ
		W = aK
		bS = ai
		X = d
		aS = aj
		aV = ar
		goto Z
	}
	aL = bJ
	U = aK
	goto P
aB:
	bI = 0
	goto aE
Q:
	m.StepsLeft = b - 1
	df = Fn2208(m, h, 97, i, U, 0, d, U)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = h
		r = aL
		s = i
		t = U
		u = ai
		v = d
		w = aj
		y = ar
		x = 3
		goto b
	}
	bK = df
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if bL <= 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+104))
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(di+bL*20-18))) = uint16(dj)
	m.StepsLeft = b
	return
U:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dm != 0 {
		goto a
	}
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < do {
		goto aF
	}
aG:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aP)
	dp = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dp + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+288))
	dq = base.B2i32(aQ == aP)
	if aQ == aP {
		goto a
	}
	aR = dq
	an = g
	ao = aQ
	goto V
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto aG
W:
	m.StepsLeft = b - 1
	Fn1644(m, ao, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		q = aR
		r = aM
		s = i
		t = an
		u = ao
		v = aN
		w = aO
		y = aU
		x = 4
		goto b
	}
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(an)+288))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+164))
	if bP == 0 {
		goto a
	}
	V = bP
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 7
	du = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = du + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+164))
	if bQ != 0 {
		V = bQ
		goto aH
	}
	goto a
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+83)))
	ap = base.B2i32(dw == 0)
	aq = bT
	goto ab
ac:
	bU = dx
	goto ad
ae:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 5) != 0 {
		goto aI
	}
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
	goto af
aI:
	m.StepsLeft = b - 1
	Fn1781(m, aq, W, X)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		q = p
		r = ap
		s = i
		t = W
		u = aq
		v = X
		w = aS
		y = aV
		x = 5
		goto b
	}
	goto aJ
aK:
	m.StepsLeft = b
	return
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+104))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+108))
	bV = 20
	aT = dC + dD*bV - bV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1767(m, p, aT, X, W)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = p
		r = aT
		s = i
		t = W
		u = aq
		v = X
		w = aS
		y = aV
		x = 6
		goto b
	}
	goto a
	goto a
}
func Fn2246(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bM, bN, bO, bP, bQ, f, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, c, k, aI, aJ, aK, aL, R, aM, aN, aO, aP, b2, b3, b4 int32
	var b5, b6, b7, b8, l, b9, ca, aQ, aR, aS, cb, aj, aT, aU, cc, aV int32
	var B, S, aW, ak, aX, aY, aZ, a0, al, a1, cd, ce, a2, a3, am, a4 int32
	var a5, a6, a7, a8, a9, C, cf, cg, an, ao, T, ap, aq, ba, ch, bb int32
	var ar, as, bc, at, au, av, aw, bd, U, H, V, h, W, X, p, D int32
	var I, ci, be, cj, ck, cl, cm, ax, n, o, Y, cn, co, cp, bf, Z int32
	var J, K, cq, bg, cr, cs, ay, ct, az, cu, bh, aA, aa, ab, cv, bi int32
	var bj, ac, cw, cx, bk, cy, aB, cz, bl, E, F, q, i, j, cA, cB int32
	var L, cC, bm, cD, bn, bo, aC, cE, cF, cG, ad, cH, cI, bp, bq, d int32
	var cJ, br, cK, bs, cL, ae, aD, cM, cN, cO, cP, cQ, cR, cS, aE, cT int32
	var bt, N, r, s, O, cU, bu, cV, bv, cW, cX, aF, cY, bw, cZ, bx int32
	var by, G, bz, bA, bB, bC, c0, c1, bD, c2, P, af, ag, c3, bE, c4 int32
	var bF, c5, c6, aG, c7, ah, c8, bG, Q, bH, bI, bJ, ai, bK, c9, da int32
	var db, dc, dd, bL, aH, de, df, dg, t, u, v, w, x, y, z, A int32
	var dh, di, dj, dk, dl, dm, g, dn, do, dp int32
	e = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	c = l0
	k = l1
	aI = e
	aJ = e
	aK = e
	aL = e
	R = e
	aM = e
	aN = e
	aO = e
	aP = e
g:
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	l = e
i:
	b9 = m.G1
	if b9 == 0 {
		goto j
	}
	U = aI
	H = aJ
	V = aK
	h = aL
	W = R
	X = aM
	p = aN
	D = aO
	I = aP
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	ax = U
	n = V
	o = W
	Y = X
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	Z = ax
	J = Y
	K = I
o:
	cq = m.G1
	bg = 0
	if base.B2i32(cq == bg)|base.B2i32(l == bg) != 0 {
		goto p
	}
	ay = Z
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	bh = ay
s:
	aA = bh
	aa = J
	ab = K
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	ac = aA
v:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	aB = ac
x:
	cz = m.G1
	if aB != 0 {
		goto y
	}
	bl = 1
z:
	if bl == 0 {
		goto b
	}
	E = aB
	F = n
	q = o
	i = aa
	j = ab
c:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	L = H
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	aC = E
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	ad = L
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	bp = aC
H:
	bq = bp
	d = ad
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	ae = bq
	aD = F
K:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	cO = m.G1
	if cO == 0 {
		goto N
	}
	N = c
	r = ae
	s = aD
	O = q
O:
	cU = m.G1
	if N != 0 {
		goto P
	}
	bu = 1
Q:
	if bu != 0 {
		goto R
	}
	bw = N
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bz = bw
	bA = r
U:
	bB = bz
	bC = bA
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	P = bB
	af = bC
	ag = O
X:
	c3 = m.G1
	if P != 0 {
		goto Y
	}
	bE = 1
Z:
	if bE != 0 {
		goto aa
	}
	ah = af
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	bH = P
	bI = s
ad:
	bJ = bH
	ai = ah
	bK = bI
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	aH = bJ
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
b:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bR
	k = b1
	aI = bS
	aJ = bT
	aK = bU
	aL = bV
	R = bW
	aM = bX
	aN = bY
	aO = bZ
	aP = b0
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = A
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = z
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 44
	m.StepsLeft = b
	return
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto i
j:
	ca = m.G0
	aQ = ca - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS == 0 {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aj = cb + 12
	aT = -1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + 1
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cc != aS {
		aj = aj + 16
		aT = aU
		goto al
	}
	aV = aU
am:
	B = *(*int32)(unsafe.Add(a, uint32(k)+28))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aW == 0 {
		goto an
	}
	ak = S + 1
	aX = aW
	aY = e
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = (aY + aX&223) * -1640531535
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a0 != 0 {
		ak = ak + 1
		aX = a0
		aY = aZ
		goto ao
	}
	al = aZ
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto aq
	}
	a3 = B + 12
	am = B + 16
ar:
	a4 = 18703460
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a5 == 0 {
		at = a4
		au = B
		av = R
		aw = am
		goto d
	}
	a6 = B
	a7 = R
	a8 = am
	a9 = a5
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if al != cf {
		ar = a6
		as = a7
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	an = S
	ao = cg
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if T == ap {
		goto au
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))))
	ch = base.B2i32(aq != ba)
	if aq != ba {
		ar = ch
		as = aq
		goto e
	}
av:
	bb = 1
	an = an + bb
	ao = ao + bb
	goto at
ak:
	aV = -32768
	goto am
an:
	al = e
	goto ap
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = base.I32_rem_u_s(al, cd)
	a2 = a1 + ce<<3
	a3 = a2
	am = a2 + 4
	goto ar
d:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+8))
	U = base.B2i32(bd == 0)
	H = bd
	V = au
	h = aV
	W = av
	X = aw
	p = aR
	D = aQ
	I = S
	goto k
aw:
	at = a4
	au = ar
	av = as
	aw = C
	goto d
e:
	bc = a9 - 1
	if bc != 0 {
		a6 = ar
		a7 = as
		a8 = C
		a9 = bc
		goto as
	}
	goto aw
au:
	if T != 0 {
		goto av
	}
	at = C
	au = T
	av = ap
	aw = C
	goto d
l:
	if U != 0 {
		E = U
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+388))
	cj = base.B2i32(be == 0)
	if be == 0 {
		E = cj
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+h<<4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+201)))
	ax = p
	n = base.B2i32(h == 1)
	o = cl
	Y = cm
	goto m
n:
	if Y != 0 {
		aA = ax
		aa = Y
		ab = I
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if n != 0 {
		goto ax
	}
	bf = 16
ay:
	Z = bf
	J = co
	K = cp
	goto o
ax:
	bf = 14
	goto ay
p:
	m.StepsLeft = b - 1
	cr = Fn2211(m, c, Z, J, K, o)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = c
		u = Z
		v = H
		w = n
		x = o
		y = J
		z = K
		A = 0
		goto a
	}
	ay = cr
	goto q
r:
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(az)+388))
	if cu == 0 {
		E = az
		F = n
		q = o
		i = J
		j = K
		goto c
	}
	bh = az
	goto s
u:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+201)))
	if bi != 0 {
		E = bi
		F = n
		q = o
		i = aa
		j = ab
		goto c
	}
	if n != 0 {
		goto az
	}
	bj = 16825689
aA:
	ac = bj
	goto v
az:
	bj = 16825670
	goto aA
w:
	m.StepsLeft = b - 1
	cx = Fn2211(m, c, 9, ac, 0, o)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cy = m.G1
	if cy == bk {
		t = c
		u = ac
		v = H
		w = n
		x = o
		y = aa
		z = ab
		A = bk
		goto a
	}
	aB = cx
	goto x
y:
	bl = cz
	goto z
A:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = cB
	goto B
C:
	if L != 0 {
		bq = E
		d = L
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bm == 0 {
		goto aB
	}
	bo = bm
aC:
	aC = bo
	goto D
aB:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bn = cD | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bn)
	bo = bn
	goto aC
E:
	m.StepsLeft = b - 1
	cF = Fn1764(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = c
		u = aC
		v = L
		w = F
		x = q
		y = i
		z = j
		A = 2
		goto a
	}
	ad = cF
	goto F
G:
	cI = base.B2i32(ad == 0)
	if ad == 0 {
		goto b
	}
	bp = cI
	goto H
J:
	br = h << 4
	cK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br+cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	ae = br
	aD = bs
	goto K
L:
	m.StepsLeft = b - 1
	Fn2227(m, c, 16974604, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		t = c
		u = ae
		v = d
		w = aD
		x = q
		y = i
		z = j
		A = 3
		goto a
	}
	goto M
N:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+ae)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	N = base.B2i32(bt < cT)
	r = aE
	s = cS + 1
	O = bt
	goto O
P:
	bu = cU
	goto Q
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 4) != 0 {
		goto aD
	}
	aF = N
aE:
	cY = m.G1
	if cY == 0 {
		bB = aF
		bC = r
		goto V
	}
	bw = aF
	goto S
aD:
	bv = 1
	m.StepsLeft = b - 1
	cW = Fn1777(m, r, 101, h, bv, s)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bv {
		t = N
		u = r
		v = d
		w = s
		x = O
		y = i
		z = j
		A = 4
		goto a
	}
	aF = cW
	goto aE
T:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = O + bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+104))
	G = by + O*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G))) = 101
	bz = by
	bA = G
	goto U
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	P = base.B2i32(bD < c2)
	af = bD
	ag = c1
	goto X
Y:
	bE = c3
	goto Z
aa:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 5) != 0 {
		goto aF
	}
	aG = af
aG:
	c7 = m.G1
	if c7 == 0 {
		bJ = P
		ai = aG
		bK = s
		goto ae
	}
	ah = aG
	goto ab
aF:
	bF = 0
	m.StepsLeft = b - 1
	c5 = Fn1777(m, d, 158, h, bF, bF)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		t = P
		u = af
		v = d
		w = s
		x = ag
		y = i
		z = j
		A = 5
		goto a
	}
	aG = c5
	goto aG
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ah + 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Q = bG + ah*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q))) = 158
	bH = bG
	bI = Q
	goto ad
af:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+83)))
	if db != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ai < 0 {
		goto aH
	}
	bL = ai
aI:
	aH = dc + bL*20
	goto ag
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bL = dd - 1
	goto aI
ah:
	m.StepsLeft = b - 1
	Fn1767(m, d, aH, ag, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		t = aH
		u = ai
		v = d
		w = bK
		x = ag
		y = i
		z = j
		A = 6
		goto a
	}
	goto b
ai:
	m.G0 = D + 16
	goto aj
}
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cn, co, cp, cq, cr, d, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, n, U, e, a4, a5, a6, K, a7, a8, a9, cC, cD, cE, cF, cG int32
	var cH, cI, o, cJ, cK, ba, cL, cM, cN, cO, bb, bc, ax, f, q, g int32
	var r, k, cP, cQ, cR, bd, be, bf, bg, ay, az, aA, cS, bh, cT, cU int32
	var cV, cW, cX, bi, cY, cZ, ae, af, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var bj, c8, c9, bk, da, db, dc, dd, de, df, dg, dh, bl, di, dj, dk int32
	var aB, dl, bm, V, i, L, dm, bn, W, ag, dn, do, ah, dp, aC, dq int32
	var dr, bo, ds, s, dt, ai, du, aD, bp, bq, aE, t, N, dv, br, dw int32
	var dx, bs, aF, dy, bt, dz, dA, bu, bv, c, dB, aj, dC, O, dD, aG int32
	var bw, P, bx, dE, by, aH, bz, aI, X, bA, bB, bC, aJ, bD, aK, aL int32
	var aM, aN, aO, dF, ak, aP, aQ, aR, aS, aT, dG, bE, dH, dI, bF, dJ int32
	var Y, Z, bG, al, aU, aa, dK, bH, bI, bJ, aV, bK, bL, bM, bN, bO int32
	var ab, bP, bQ, bR, j, bS, am, dL, bT, dM, aW, an, dN, bU, bV, dO int32
	var bW, bX, bY, bZ, b0, b1, b2, dP, dQ, b3, u, v, ao, ap, aq, Q int32
	var w, R, dR, b4, b5, x, ac, ar, dS, aX, b6, dT, dU, aY, aZ, dV int32
	var b7, dW, dX, b8, y, as, dY, a0, b9, ca, at, S, au, dZ, d0, d1 int32
	var d2, cb, d3, d4, cc, av, d5, d6, cd, ce, d7, a1, ad, d8, cf, d9 int32
	var cg, ea, eb, ec, ed, ee, ch, ef, T, eg, eh, ei, ej, ek, el, em int32
	var ci, en, eo, ep, cj, ck, a2, eq, cl, er, es, et, eu, ev, ew, ex int32
	var ey, ez, cm, eA, eB, eC, eD, eE, eF, eG, eH, z, A, B, C, D int32
	var E, F, G, H, I, eI, eJ, eK, eL, eM, eN, h, eO, eP, eQ int32
	var eR, p, aw, eS, a3, J int64
	l = 0
	cn = m.G1
	if cn == 2 {
		goto i
	}
	n = l0
	U = l1
	e = l2
	a4 = l
	a5 = l
	a6 = l
	K = l
	a7 = l
	a8 = l
	a9 = l
	p = 0
j:
	cC = m.G1
	if cC == 2 {
		goto k
	}
	o = l
l:
	cJ = m.G1
	if cJ == 0 {
		goto m
	}
	ax = a4
	f = a5
	q = a6
	g = a7
	r = a8
	k = a9
n:
	cP = m.G1
	if cP == 0 {
		goto o
	}
	az = ax
	aA = q
p:
	cS = m.G1
	bh = 0
	if base.B2i32(cS == bh)|base.B2i32(o == bh) != 0 {
		goto q
	}
	bm = az
r:
	V = f
	i = aA
	L = bm
c:
	dm = m.G1
	if dm == 0 {
		goto s
	}
	W = L
	ag = V
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	ah = n
v:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	bo = ah
x:
	ds = m.G1
	if ds == 0 {
		goto a
	}
	s = bo
y:
	dt = m.G1
	if dt != 0 {
		goto z
	}
	ai = base.B2i32(U != 3)
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	aE = ai
	t = W
	N = ag
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aF = aE
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	bu = K
G:
	bv = aF
	c = bu
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	aj = bv
J:
	dC = m.G1
	if dC == 0 {
		goto K
	}
	ak = s
	aP = aj
	aQ = t
	aR = N
	aS = i
	aT = k
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	bF = ak
N:
	dJ = m.G1
	if dJ == 0 {
		goto a
	}
	Y = bF
	Z = aP
	bG = aQ
	al = aR
	aU = aS
	aa = aT
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	bW = Y
	bX = Z
	bY = bG
	bZ = al
	b0 = aU
	b1 = c
	b2 = aa
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	b3 = bX
S:
	u = bW
	v = b3
	ao = bY
	ap = bZ
	aq = b0
	Q = b1
	w = g
	R = b2
d:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	x = ao
	ac = ap
	ar = aq
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	aZ = ar
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto X
	}
	b8 = ac
Y:
	y = b8
	as = aZ
e:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	at = e
	S = x
	au = as
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
ac:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	cc = S
ae:
	av = cc
af:
	d5 = m.G1
	if d5 == 0 {
		goto ag
	}
	a1 = u
	ad = av
	aw = p
ah:
	d8 = m.G1
	if a1 != 0 {
		goto ai
	}
	cf = 1
aj:
	if cf != 0 {
		goto ak
	}
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
a:
	eH = m.G1
	if eH == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 48
	cr = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = cs
	U = cB
	e = ct
	a4 = cu
	a5 = cv
	a6 = cw
	K = cx
	a7 = cy
	a8 = cz
	a9 = cA
	p = eR
	goto j
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = I
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = J
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 48
	m.StepsLeft = b
	return
k:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	o = cI
	goto l
m:
	cK = m.G0
	ba = cK - 16
	m.G0 = ba
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+16)))
	ax = base.B2i32(bc&2 == 0)
	f = bb
	q = bc
	g = cM
	r = ba
	k = cO
	goto n
o:
	if ax != 0 {
		goto ap
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cQ == 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(f)+12))
		V = f
		i = q
		L = cR
		goto c
	}
ap:
	if q&16 != 0 {
		goto aq
	}
	bg = 0
	ay = q & 1
	if ay != 0 {
		V = f
		i = ay
		L = bg
		goto c
	}
	az = bg
	aA = ay
	goto p
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = base.B2i32(q&1024 == 0)
	if q&1024 == 0 {
		V = f
		i = be
		L = bd
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bf
	i = be
	L = bf + bd
	goto c
q:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	ae = f
	af = 1
as:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(c0 == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bk = af
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		z = n
		A = U
		B = e
		C = az
		D = f
		E = aA
		F = K
		G = g
		H = k
		J = p
		I = 0
		goto b
	}
	bm = aB
	goto r
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ae = cY
	af = cZ
	goto as
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aB = 0
	goto f
at:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bj = c7
	goto au
av:
	m.StepsLeft = b - 1
	c8 = Fn1596(m, ae, af)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ay
	}
	bk = c8
	goto aw
ax:
	if bk != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		aB = db
		goto f
	}
	aB = 0
	goto f
s:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+160))
	W = base.B2i32(L <= bn)
	ag = bn
	goto t
u:
	if W != 0 {
		s = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = do
	goto v
w:
	aC = 1
	m.StepsLeft = b - 1
	dq = Fn1648(m, ah, 16782502, -1, aC, -1)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == aC {
		z = ah
		A = U
		B = e
		C = W
		D = ag
		E = i
		F = K
		G = g
		H = k
		J = p
		I = aC
		goto b
	}
	bo = dq
	goto x
z:
	ai = U
	goto A
B:
	if ai != 0 {
		bW = s
		bX = ai
		bY = W
		bZ = ag
		b0 = i
		b1 = K
		b2 = k
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+16)))
	bq = 514
	aE = base.B2i32(bp&bq != bq)
	t = aD
	N = bp
	goto C
D:
	if aE != 0 {
		goto az
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	dw = base.B2i32(br != 1)
	if br == 1 {
		dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bv = dw
		c = dx
		goto H
	}
az:
	bs = N & 1
	if bs != 0 {
		goto a
	}
	aF = bs
	goto E
F:
	bt = 1
	m.StepsLeft = b - 1
	dz = Fn1596(m, t, bt)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bt {
		z = s
		A = aF
		B = e
		C = t
		D = N
		E = i
		F = K
		G = g
		H = k
		J = p
		I = 2
		goto b
	}
	bu = dz
	goto G
I:
	if c == 0 {
		goto a
	}
	aj = base.B2i32(c == -1)
	goto J
K:
	if aj != 0 {
		aK = aj
		aL = t
		aM = N
		aN = i
		aO = k
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dD = base.B2i32(O == 0)
	if O == 0 {
		aK = O
		aL = dD
		aM = N
		aN = i
		aO = k
		goto g
	}
	aG = c
	bw = O
	P = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw&255) < 192 {
		goto aB
	}
	by = aG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = by + 1
	bz = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bz < -64 {
		by = aH
		goto aC
	}
	aI = aH
	X = bz
aD:
	bA = 0
	bB = base.B2i32(X&255 == bA)
	if bB == bA {
		goto aE
	}
	aJ = bB
aF:
	bD = base.B2i32(P == 0)
	if P == 0 {
		Y = s
		Z = O
		bG = bD
		al = X
		aU = aJ
		aa = P
		goto O
	}
	aK = O
	aL = bD
	aM = X
	aN = aJ
	aO = P
g:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = dF
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	aT = aO
	goto L
aB:
	bx = aG + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aI = bx
	X = dE
	goto aD
aE:
	bC = P + 1
	if aI != -1 {
		aG = aI
		bw = X
		P = bC
		goto aA
	}
	aJ = bC
	goto aF
M:
	bE = 1
	m.StepsLeft = b - 1
	dH = Fn1648(m, ak, 16827421, -1, bE, -1)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		z = ak
		A = aP
		B = e
		C = aQ
		D = aR
		E = aS
		F = c
		G = g
		H = aT
		J = p
		I = 3
		goto b
	}
	bF = dH
	goto N
P:
	if 192 <= uint32(Z) {
		goto aG
	}
	j = Z
	bS = al
	am = aU
aH:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != dL {
		goto aI
	}
aJ:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	an = int32(uint32(aW) >> 8)
	if j == aW&255 {
		goto aK
	}
aL:
	bU = r + 12
	bV = base.B2i32(an&255 != j)
	if an&255 != j {
		u = Y
		v = j
		ao = bV
		ap = an
		aq = am
		Q = c
		w = bU
		R = aa
		goto d
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(dO)
	u = Y
	v = j
	ao = bV
	ap = an
	aq = am
	Q = c
	w = bU
	R = aa
	goto d
aG:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[39]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bI <= -65 {
		goto aM
	}
	bO = al
	ab = bH
aN:
	bP = 65533
	if ab&-2048 == 55296 {
		goto aO
	}
	bQ = ab
aP:
	if uint32(ab) < 128 {
		goto aQ
	}
	bR = bQ
aR:
	j = bR
	bS = bO
	am = ab
	goto aH
aM:
	bJ = bI
	aV = c + 2
	bK = bH
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bJ&63 | bK<<6
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bN = aV + 1
	if bM < -64 {
		bJ = bM
		aV = bN
		bK = bL
		goto aS
	}
	bO = bN
	ab = bL
	goto aN
aO:
	bQ = bP
	goto aP
aQ:
	bR = bP
	goto aR
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dM = base.B2i32(bT != j)
	if bT != j {
		u = Y
		v = j
		ao = dM
		ap = bS
		aq = am
		Q = c
		w = g
		R = aa
		goto d
	}
	goto aJ
aK:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(dN)
	goto aL
R:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b3 = dQ
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = 0
	x = b4
	ac = b5
	ar = base.B2i32(b4 == b5)
	goto U
V:
	if ar != 0 {
		y = ac
		as = ar
		goto e
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	b6 = 514
	if aX&b6 != b6 {
		goto aT
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if dT == 1 {
		dU = *(*int32)(unsafe.Add(a, uint32(x)+8))
		y = dU
		as = aX
		goto e
	}
aT:
	aY = aX & 1
	if aY != 0 {
		y = ac
		as = aY
		goto e
	}
	aZ = aY
	goto W
X:
	b7 = 1
	m.StepsLeft = b - 1
	dW = Fn1596(m, x, b7)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b7 {
		z = u
		A = v
		B = e
		C = x
		D = ac
		E = aZ
		F = Q
		G = w
		H = R
		J = p
		I = 4
		goto b
	}
	b8 = dW
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		goto a
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+16)))
	ca = 514
	at = b9
	S = a0
	au = base.B2i32(b9&ca != ca)
	goto aa
ab:
	if au != 0 {
		goto aU
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	if d0 == 1 {
		d1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
		av = d1
		goto af
	}
aU:
	if at&1 != 0 {
		goto a
	}
	goto ac
ad:
	cb = 1
	m.StepsLeft = b - 1
	d3 = Fn1596(m, S, cb)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cb {
		z = u
		A = v
		B = at
		C = S
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = p
		I = 5
		goto b
	}
	cc = d3
	goto ae
ag:
	if av == 0 {
		goto a
	}
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d6 = Fn1790(m, y, av, w, v)
	a = m.M
	b = m.StepsLeft
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+17)))
	a1 = base.B2i32(d7&144 == cd)
	ad = ce
	aw = base.I64_extend_i32_u(base.B2i32(d6 == cd))
	goto ah
ai:
	cf = d8
	goto aj
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(o == 6) != 0 {
		goto aV
	}
aW:
	eE = m.G1
	if eE == 0 {
		goto a
	}
	goto al
aV:
	cg = 0
	ea = m.G1
	if ea == 2 {
		goto aX
	}
	T = ad
	a3 = aw
aY:
	eg = m.G1
	if eg == 2 {
		goto aZ
	}
	ci = cg
a0:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto a1
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	cj = base.B2i32(ep&144 == 0)
a2:
	if cj != 0 {
		goto a3
	}
	ck = 1
a4:
	a2 = 0
	eq = m.G1
	if base.B2i32(eq == a2)|base.B2i32(ci == a2) != 0 {
		goto a5
	}
	cl = a2
a6:
	if cl != 0 {
		goto a7
	}
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
h:
	eD = m.G1
	if eD == 1 {
		z = a1
		A = v
		B = at
		C = ad
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = aw
		I = 6
		goto b
	}
	goto aW
aX:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ch)))
	eS = *(*int64)(unsafe.Add(a, uint32(ch)+4))
	T = ef
	a3 = eS
	goto aY
ba:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = a3
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	goto h
aZ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ci = em
	goto a0
a1:
	cj = cg
	goto a2
a3:
	ck = en
	goto a4
a5:
	cl = ck
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1649(m, T)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto ba
	}
	goto a8
a9:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(T))) = a3
	goto h
am:
	eG = 4
	*(*uint16)(unsafe.Add(a, uint32(ad)+16)) = uint16(eG)
	*(*int64)(unsafe.Add(a, uint32(ad))) = aw
	goto a
an:
	m.G0 = r + 16
	goto ao
}
func Fn2587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c6, c7, c8, c9, da, c, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, I, J, bW, K, bX int32
	var L, N, O, P, bY, Q, R, bv, bw, S, T, aY, U, V, W, dv int32
	var dw, dx, dy, dz, dA, dB, D, dC, dD, bZ, dE, bx, by, s, dF, b0 int32
	var t, E, dG, X, Y, bz, dH, dI, dJ, b1, dK, b2, b3, b4, f, i int32
	var o, k, p, u, b5, aZ, bA, Z, a0, a1, a2, b6, a3, b7, bB, dL int32
	var b8, b9, a4, l, q, dM, a5, a6, ca, cb, cc, cd, r, n, ce, x int32
	var bC, j, a7, a8, F, dN, dO, aa, dP, dQ, dR, a9, ba, bD, cf, bE int32
	var cg, dS, ch, bF, y, bG, z, dT, bb, ci, cj, ck, bH, dU, cl, cm int32
	var bc, dV, cn, co, cp, cq, dW, dX, bI, bJ, bK, cr, dY, dZ, cs, ct int32
	var cu, cv, bd, cw, d0, d1, bL, bM, bN, cx, d2, d3, cy, cz, be, d4 int32
	var d5, d6, cA, bf, cB, d7, cC, cD, cE, d8, cF, cG, d9, cH, h, bg int32
	var G, v, w, A, ea, cI, bh, g, eb, ec, ed, cJ, ee, cK, cL, cM int32
	var bi, ef, cN, eg, eh, bO, ei, ej, bj, ek, el, bk, em, en, cO, eo int32
	var bP, ep, eq, er, es, et, cP, cQ, cR, bQ, eu, ev, bl, ew, ex, B int32
	var C, ey, ez, bR, bm, bn, eA, cS, eB, eC, eD, eE, eF, bo, eG, eH int32
	var eI, eJ, bS, bT, ab, cT, eK, eL, eM, eN, eO, eP, eQ, cU, eR, eS int32
	var bU, bV, eT, cV, eU, eV, cW, eW, eX, eY, eZ, e0, e1, e2, bp, e3 int32
	var e4, e5, cX, e6, bq, e7, br, ac, ad, ae, af, ag, ah, e8, bs, cY int32
	var cZ, c0, bt, ai, aj, ak, al, am, an, ao, ap, e9, bu, c1, c2, c3 int32
	var H, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, fa, fb, fc, c4, c5, fd, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, fe, ff, fg, fh, fi, fj, d int32
	var fk, fl, fm int32
	_, _ = eq, es
	e = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	I = l0
	J = l1
	bW = e
	K = e
	bX = e
	L = e
	N = e
	O = e
	P = e
	bY = e
	Q = e
	R = e
	bv = e
	bw = e
	S = e
	T = e
	aY = e
	U = e
	V = e
	W = e
q:
	dv = m.G1
	if dv == 2 {
		goto r
	}
	D = e
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	bx = bW
	by = bX
	s = bY
u:
	dF = m.G1
	if dF == 0 {
		goto v
	}
	t = bx
	E = by
w:
	dG = m.G1
	if dG == 0 {
		goto x
	}
	b2 = K
	b3 = E
	b4 = L
	f = Q
	i = R
	o = bv
	k = bw
	p = aY
	u = U
y:
	b5 = t
	aZ = b2
	bA = b3
	Z = b4
	a0 = N
	a1 = O
	a2 = P
	b6 = S
	a3 = T
	b7 = V
	bB = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto A
	}
	a4 = b5
	l = b6
	q = b7
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	cb = a4
	cc = bA
	cd = a2
	r = a3
	n = bB
D:
	ce = cb
	x = aZ
	bC = cc
	j = Z
	a7 = a0
	a8 = a1
	F = cd
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto F
	}
	aa = ce
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	h = aa
	bg = x
	G = bC
	v = a7
	w = a8
	A = F
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	bh = bg
	g = j
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	bi = bh
M:
	ef = m.G1
	cN = 0
	if base.B2i32(ef == cN)|base.B2i32(D == cN) != 0 {
		goto N
	}
O:
	eh = m.G1
	if eh == 0 {
		B = bi
		C = g
		goto b
	}
	bO = bi
h:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	bj = bO
Q:
	ek = m.G1
	if ek == 0 {
		goto R
	}
	bk = bj
S:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
	bP = g
U:
	ep = m.G1
	if ep == 0 {
		goto V
	}
	cQ = bk
W:
	cR = cQ
	bQ = bP
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	bl = cR
Z:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(D == 2) != 0 {
		goto aa
	}
ab:
	B = bl
	C = bQ
b:
	ey = m.G1
	if ey == 0 {
		goto ac
	}
	bm = h
	bn = G
ad:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(D == 3) != 0 {
		goto ae
	}
	bq = bm
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	br = bq
	ac = B
	ad = bn
	ae = C
	af = v
	ag = w
	ah = A
d:
	e8 = m.G1
	if e8 == 0 {
		goto ah
	}
	cZ = br
	c0 = ah
ai:
	bt = cZ
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	an = c0
	ao = r
	ap = n
e:
	e9 = m.G1
	if e9 == 0 {
		goto aj
	}
	c2 = bt
	c3 = ak
ak:
	H = c2
	aq = ai
	ar = aj
	as = c3
	at = al
	au = am
	av = an
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = ao
	aC = p
	aD = u
	aE = q
	aF = ap
c:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(D == 4) != 0 {
		goto al
	}
am:
	fc = m.G1
	if fc != 0 {
		goto an
	}
	c4 = 0
ao:
	c5 = c4
ap:
	fd = m.G1
	if fd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 80
	da = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	do = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = db
	J = du
	bW = dc
	K = dd
	bX = de
	L = df
	N = dg
	O = di
	P = dh
	bY = dj
	Q = dk
	R = dl
	bv = dm
	bw = dn
	S = do
	T = dt
	aY = dp
	U = dq
	V = dr
	W = ds
	goto q
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aX
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aS
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 80
	m.StepsLeft = b
	return 0
r:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto s
t:
	dD = m.G0
	bZ = dD - 16
	m.G0 = bZ
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	bx = 1
	by = dE & 1056
	s = bZ
	goto u
v:
	if by != 0 {
		c5 = bx
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	t = b0
	E = base.B2i32(b0 == 0)
	goto w
x:
	if E != 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = bv
		az = bw
		aA = S
		aB = T
		aC = aY
		aD = U
		aE = V
		aF = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = T
		aC = aY
		aD = U
		aE = V
		aF = W
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if bz < 2 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = T
		aC = bz
		aD = U
		aE = V
		aF = W
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	b1 = dI + dJ*12
	dK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = t + 16
	b3 = b1
	b4 = 1
	f = dK
	i = dH
	o = X
	k = Y
	p = bz
	u = t + 8
	goto y
A:
	b8 = u + Z*48
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+13)))
	a4 = base.B2i32(b9&2048 == 0)
	l = b8
	q = b9
	goto B
C:
	if a4 != 0 {
		bt = a4
		ai = aZ
		aj = bA
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = a3
		ap = bB
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ca = base.B2i32(a6 <= 0)
	if a6 <= 0 {
		bt = a5
		ai = aZ
		aj = ca
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = a3
		ap = a6
		goto e
	}
	cb = a5
	cc = ca
	cd = 0
	r = a5 + 4
	n = a6
	goto D
F:
	dO = *(*int32)(unsafe.Add(a, uint32(r+F<<2)))
	aa = dO
	goto G
H:
	if aa == 0 {
		goto ar
	}
	dR = base.B2i32(f == 0)
	if f == 0 {
		br = aa
		ac = x
		ad = dR
		ae = j
		af = a7
		ag = a8
		ah = F
		goto d
	}
	a9 = aa
	ba = f
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bD == cf {
		goto at
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[38]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[38]))))
	dS = base.B2i32(bE != cg)
	if bE != cg {
		br = a9
		ac = x
		ad = ba
		ae = j
		af = dS
		ag = bE
		ah = F
		goto d
	}
au:
	ch = 1
	a9 = a9 + ch
	ba = ba + ch
	goto as
i:
	bF = x
	y = 1
	bG = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	if z == 0 {
		goto j
	}
	dT = int32(*(*int16)(unsafe.Add(a, uint32(z)+34)))
	if dT <= 0 {
		goto j
	}
	bb = 0
	if f == bb {
		bc = bb
		goto k
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ci == 0 {
		bc = bb
		goto k
	}
	cj = ci
	ck = bb
	bH = f + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cj&255)+uint32(_consts[38]))))
	cl = dU + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if cm != 0 {
		cj = cm
		ck = cl
		bH = bH + 1
		goto aw
	}
	bc = cl
k:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(z)+34)))
	cn = bc & 255
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z+bc&15)+64)))
	cq = co + cp*12
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+7)))
	if cn != dW {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cq)))
	bI = dX
	bJ = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK == cr {
		goto ay
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[38]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[38]))))
	if dY != dZ {
		goto l
	}
az:
	cs = 1
	bI = bI + cs
	bJ = bJ + cs
	goto ax
ar:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		goto i
	}
	br = dQ
	ac = x
	ad = bC
	ae = j
	af = a7
	ag = a8
	ah = F
	goto d
at:
	if bD != 0 {
		goto au
	}
	goto i
aA:
	if z != k {
		goto aB
	}
aC:
	cC = int32(uint32(q)>>13) & 1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if cD != 0 {
		goto aD
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+276))
	cF = d8
	cG = 16919212
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = cH
	bg = base.B2i32(cH == 0)
	G = cC
	v = cG
	w = d9
	A = bf
	goto I
f:
	goto aA
m:
	cA = 1
	bF = bF + 48
	y = y + cA
	bG = bG + cA
	goto av
j:
	d6 = base.B2i32(uint32(j) <= uint32(y))
	if uint32(j) <= uint32(y) {
		bf = d6
		goto f
	}
	goto m
aF:
	d4 = base.B2i32(0 <= be)
	if 0 <= be {
		bf = d4
		goto f
	}
	d5 = base.B2i32(uint32(y) < uint32(j))
	if uint32(y) < uint32(j) {
		goto m
	}
	bf = d5
	goto f
g:
	goto aF
l:
	ct = 1
	cu = base.I32_extend16_s(dV)
	if cu <= ct {
		goto aG
	}
	cv = cu
aH:
	bd = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = co + bd*12
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+7)))
	if d0 != cn {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	bL = d1
	bM = f
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if bN == cx {
		goto aK
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[38]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[38]))))
	if d2 != d3 {
		goto n
	}
aL:
	cy = 1
	bL = bL + cy
	bM = bM + cy
	goto aJ
ay:
	if bK != 0 {
		goto az
	}
	be = cp
	goto g
aG:
	cv = ct
	goto aH
aM:
	be = -1
	goto g
n:
	cz = bd + 1
	if cz != cv {
		bd = cz
		goto aI
	}
	goto aM
aK:
	if bN != 0 {
		goto aL
	}
	be = bd
	goto g
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d7 = base.B2i32(k != cB)
	if k != cB {
		bt = d7
		ai = x
		aj = y
		ak = j
		al = z
		am = bG
		an = bf
		ao = r
		ap = n
		goto e
	}
	goto aC
aD:
	if cC != 0 {
		goto aN
	}
	cE = 16913491
aO:
	cF = cD
	cG = cE
	goto aE
aN:
	cE = 16913483
	goto aO
J:
	if bg != 0 {
		B = bg
		C = j
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = base.B2i32(cI == 0)
	g = cI
	goto K
L:
	if bh != 0 {
		bO = bh
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(ec) <= uint32(h) {
		goto aP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(ed) <= uint32(h) {
		goto aQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(h) < uint32(ee)) {
		cK = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(h))) = cK
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = h
		B = cK
		C = g
		goto b
	}
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		bO = cM
		goto h
	}
	bi = cM
	goto M
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = h
	B = cJ
	C = g
	goto b
N:
	m.StepsLeft = b - 1
	Fn1582(m, g, h)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aG = h
		aH = bi
		aI = G
		aJ = g
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 0
		goto a
	}
	goto O
P:
	ej = *(*int32)(unsafe.Add(a, _consts[22]))
	bj = base.B2i32(ej == 0)
	goto Q
R:
	if bj != 0 {
		cR = bj
		bQ = g
		goto X
	}
	el = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = el
	goto S
T:
	m.StepsLeft = b - 1
	en = m.T0[bk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cO = 1
	eo = m.G1
	if eo == cO {
		aG = h
		aH = bk
		aI = G
		aJ = g
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = cO
		goto a
	}
	bP = en
	goto U
V:
	eq = 18703064
	er = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = er - bP
	es = 18703100
	et = *(*int32)(unsafe.Add(a, _consts[32]))
	cP = et - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = cP
	cQ = cP
	goto W
Y:
	ev = *(*int32)(unsafe.Add(a, _consts[34]))
	bl = ev
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aG = h
		aH = bl
		aI = G
		aJ = bQ
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 2
		goto a
	}
	goto ab
ac:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = v
	if G != 0 {
		goto aR
	}
	bR = 16870713
aS:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	bm = ez
	bn = bR
	goto ad
aR:
	bR = 16922033
	goto aS
ae:
	cS = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	bS = bm
	bT = 16812645
	ab = s
	cT = cS
aU:
	eK = m.G1
	if eK == 2 {
		goto aV
	}
	cU = cS
aW:
	eR = m.G1
	if eR == 0 {
		goto aX
	}
	bV = cT
aY:
	eT = m.G1
	cV = 0
	if base.B2i32(eT == cV)|base.B2i32(cU == cV) != 0 {
		goto aZ
	}
	cW = ab
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		aG = bm
		aH = B
		aI = bn
		aJ = C
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 3
		goto a
	}
	bq = cX
	goto af
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bo)))
	eH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bS = eG
	bT = eH
	ab = eI
	cT = eJ
	goto aU
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bS
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	cX = 0
	goto o
aV:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cU = eQ
	goto aW
aX:
	eS = m.G0
	bU = eS - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ab
	bV = bU
	goto aY
aZ:
	m.StepsLeft = b - 1
	eU = Fn1659(m, bS, bT, ab)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a2
	}
	cW = eU
	goto a0
a1:
	m.G0 = bV + 16
	cX = cW
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bq
	H = bq
	aq = B
	ar = bn
	as = C
	at = v
	au = w
	av = A
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = r
	aC = p
	aD = u
	aE = q
	aF = n
	goto c
ah:
	bs = ah + 1
	cY = base.B2i32(n != bs)
	if n != bs {
		ce = cY
		x = ac
		bC = ad
		j = ae
		a7 = af
		a8 = ag
		F = bs
		goto E
	}
	cZ = cY
	c0 = bs
	goto ai
aj:
	bu = ak + 1
	c1 = base.B2i32(p != bu)
	if p != bu {
		b5 = c1
		aZ = ai
		bA = aj
		Z = bu
		a0 = al
		a1 = am
		a2 = an
		b6 = l
		a3 = ao
		b7 = q
		bB = ap
		goto z
	}
	c2 = c1
	c3 = bu
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2435(m, I, J)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		aG = H
		aH = aq
		aI = ar
		aJ = as
		aK = at
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		aQ = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = 4
		goto a
	}
	goto am
an:
	c4 = H
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return c5
}
func Fn2889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b5, b6, b7, b8, b9, d, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, c, a5, a6, aa, a7, ab, v, a8, ac, a9 int32
	var w, ad, ae, ba, x, cp, cq, cr, cs, ct, cu, cv, q, cw, cx, bb int32
	var cy, bc, ax, cz, bd, cA, cB, ay, az, o, i, p, aA, cC, cD, l int32
	var y, cE, be, cF, bf, cG, cH, af, cI, bg, ag, cJ, cK, cL, bh, cM int32
	var ah, cN, bi, bj, bk, cO, bl, bm, bn, ai, cP, bo, bp, bq, br, bs int32
	var g, cQ, aB, aC, aD, r, cR, bt, bu, h, z, bv, bw, aE, aF, cS int32
	var aj, ak, cT, cU, cV, al, cW, bx, by, am, aG, an, cX, cY, bz, ao int32
	var bA, bB, bC, bD, bE, bF, bG, cZ, bH, ap, aq, ar, aH, aI, aJ, j int32
	var aK, aL, c0, bI, bJ, s, as, A, c1, bK, t, c2, B, aM, aN, C int32
	var bL, c3, D, bM, bN, c4, u, k, E, aO, F, c5, c6, G, c7, bO int32
	var c8, c9, da, aP, db, bP, bQ, dc, aQ, aR, dd, de, df, at, dg, bR int32
	var dh, bS, aS, n, bT, bU, di, aT, aU, bV, bW, dj, au, dk, dl, aV int32
	var dm, bX, H, dn, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var do, dp, dq, dr, ds, dt, e, du, dv, dw int32
	var dx, V, W, bY, bZ, aW, b0, X, aX, aY, dy, b1, av, aZ, dz, b2 int64
	var Y, a0, a1, dA, b3, aw, a2, a3, b4, a4, Z int64
	f = 0
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = l0
	a5 = f
	a6 = f
	aa = f
	a7 = f
	ab = f
	v = f
	a8 = f
	ac = f
	a9 = f
	w = f
	ad = f
	ae = f
	ba = f
	x = f
	V = 0
j:
	cp = m.G1
	if cp == 2 {
		goto k
	}
	q = f
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	ay = a5
	az = a6
	o = a7
	i = a8
	p = a9
	aA = ba
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	l = ay
	y = az
p:
	cE = m.G1
	if y != 0 {
		goto q
	}
	be = 1
r:
	if be != 0 {
		goto s
	}
	ag = y
t:
	cJ = m.G1
	if cJ != 0 {
		goto u
	}
	W = base.I64_extend_i32_u(l)
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	ah = o
x:
	cN = m.G1
	if ah != 0 {
		goto y
	}
	bi = 1
z:
	if bi == 0 {
		bn = ag
		ai = ah
		bZ = W
		goto A
	}
	bj = ag
	bk = ah
	bY = W
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	bn = bj
	ai = bk
	bZ = bY
A:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	bq = bn
E:
	br = l
	bs = bq
	g = ai
	aW = bZ
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aC = bs
	aD = ab
	r = ac
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	bt = br
	bu = aC
J:
	h = bt
	z = bu
	bv = aa
	bw = aD
	aE = ad
	aF = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if cS == 0 {
		goto L
	}
	aj = bv
	ak = bw
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	al = aj
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bB = h
	bC = z
	bD = al
	bE = ak
	bF = aE
	bG = aF
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	bH = bE
	ap = bF
	aq = bG
	ar = x
S:
	aH = bB
	aI = bC
	aJ = bD
	j = bH
	aK = v
	aL = w
	X = aW
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	u = aH
	k = aI
	E = aJ
	aO = aK
	F = aL
	a2 = X
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	G = aO
W:
	c7 = m.G1
	if G != 0 {
		goto X
	}
	bO = 1
Y:
	if bO != 0 {
		goto Z
	}
	bQ = G
aa:
	dc = m.G1
	if dc == 0 {
		goto ab
	}
	aR = F
	a3 = a2
ac:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
	at = u
ae:
	dg = m.G1
	if dg == 0 {
		goto af
	}
ag:
	bR = at
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	au = j
e:
	dk = m.G1
	if dk == 0 {
		goto aj
	}
	aV = au
f:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	bX = r
al:
	H = bX
b:
	dn = m.G1
	if dn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 68
	b9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = ca
	a5 = cb
	a6 = co
	aa = cn
	a7 = cc
	ab = cd
	v = cg
	a8 = ce
	ac = cf
	a9 = ch
	w = ci
	ad = cj
	ae = ck
	ba = cl
	x = cm
	V = dx
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = U
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 68
	m.StepsLeft = b
	return 0
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	q = cv
	goto l
m:
	cx = m.G0
	bb = cx - 16
	m.G0 = bb
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ax != 0 {
		goto an
	}
	bd = 0
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ay = bc
	az = ax
	o = cB
	i = bd
	p = bb
	aA = cA
	goto n
an:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bd = cz
	goto ao
o:
	if o != 0 {
		br = ay
		bs = az
		g = o
		aW = V
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, _consts[40]))
	l = i * 24
	y = cD
	goto p
q:
	be = cE
	goto r
s:
	cF = m.G1
	bf = 0
	if base.B2i32(cF == bf)|base.B2i32(q == bf) != 0 {
		goto ap
	}
	af = y
aq:
	cI = m.G1
	if af != 0 {
		goto ar
	}
	bg = 1
as:
	if bg == 0 {
		bj = af
		bk = o
		bY = V
		goto B
	}
	ag = af
	goto t
ap:
	m.StepsLeft = b - 1
	cG = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		I = l
		J = y
		K = aa
		L = o
		N = ab
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		Z = V
		U = 0
		goto a
	}
	af = cG
	goto aq
ar:
	bg = cI
	goto as
u:
	W = V
	goto v
w:
	m.StepsLeft = b - 1
	cL = Fn1588(m, W)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cM = m.G1
	if cM == bh {
		I = l
		J = ag
		K = aa
		L = o
		N = ab
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		Z = W
		U = bh
		goto a
	}
	ah = cL
	goto x
y:
	bi = cN
	goto z
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bl
	if l != 0 {
		goto at
	}
	bm = bl
au:
	H = bm
	goto b
at:
	bm = 7
	goto au
D:
	bo = 0
	bp = base.B2i32(l == bo)
	if bp == bo {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ai
	bq = bp
	goto E
av:
	base.MemoryFill(m, ai, int32(0), l)
	goto aw
G:
	aB = 0
	aC = base.B2i32(i <= aB)
	aD = aB
	r = aB
	goto H
I:
	if aC != 0 {
		au = aD
		goto e
	}
	bt = g + 8
	bu = 0
	goto J
L:
	aj = p + 12
	ak = p + 8
	goto M
N:
	m.StepsLeft = b - 1
	cU = Fn2900(m, c, z, aj, ak)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		I = h
		J = z
		K = aj
		L = g
		N = ak
		O = v
		P = r
		Q = w
		R = aE
		S = aF
		T = x
		Z = aW
		U = 2
		goto a
	}
	al = cU
	goto O
P:
	if al != 0 {
		goto ax
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = b0
	bx = 8
	by = h + bx
	*(*int64)(unsafe.Add(a, uint32(by))) = b0
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h-4))) = am
	aG = h - bx
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = an
	m.StepsLeft = b - 1
	cX = Fn2827(m, an, am, h, by)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto ay
	}
az:
	bz = h + 24
	ao = z + 1
	bA = base.B2i32(ao < i)
	if ao < i {
		h = bz
		z = ao
		bv = bA
		bw = an
		aE = am
		aF = aG
		goto K
	}
	bB = bz
	bC = ao
	bD = bA
	bE = an
	bF = am
	bG = aG
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	H = al
	goto b
ay:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(cY)
	goto az
R:
	bH = 0
	ap = i & 2147483646
	aq = g + 40
	ar = i & 1
	goto S
T:
	bI = -1
	bJ = 0
	if i != 1 {
		goto aA
	}
	aN = bJ
	C = bI
	a0 = X
aB:
	bL = g + aN*24
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+13)))
	if c3 != 0 {
		D = C
		aw = a0
		goto c
	}
	if 0 <= C {
		goto aC
	}
	b3 = a0
aD:
	D = aN
	aw = b3
c:
	if D < 0 {
		au = j
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bN = j + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	u = c4
	k = bN
	E = D
	aO = base.B2i32(bN < bM)
	F = bM
	a2 = aw
	goto U
aA:
	s = aq
	as = bJ
	A = bI
	aX = X
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(s-27))))
	if c1 != 0 {
		t = A
		av = aX
		goto g
	}
	if 0 <= A {
		goto aF
	}
	b1 = aX
aG:
	t = as
	av = b1
g:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(s-3))))
	if c2 != 0 {
		B = t
		Y = av
		goto h
	}
	if 0 <= t {
		goto aH
	}
	b2 = av
aI:
	B = as + 1
	Y = b2
h:
	aM = as + 2
	if ap != aM {
		s = s + 48
		as = aM
		A = B
		aX = Y
		goto aE
	}
	if ar == 0 {
		D = B
		aw = Y
		goto c
	}
	aN = aM
	C = B
	a0 = Y
	goto aB
aF:
	bK = 24
	aY = *(*int64)(unsafe.Add(a, uint32(s-bK)))
	dy = *(*int64)(unsafe.Add(a, uint32(g+A*bK)+16))
	if dy <= aY {
		t = A
		av = aY
		goto g
	}
	b1 = aY
	goto aG
aH:
	aZ = *(*int64)(unsafe.Add(a, uint32(s)))
	dz = *(*int64)(unsafe.Add(a, uint32(g+t*24)+16))
	if dz <= aZ {
		B = t
		Y = aZ
		goto h
	}
	b2 = aZ
	goto aI
aC:
	a1 = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(g+C*24)+16))
	if dA <= a1 {
		D = C
		aw = a1
		goto c
	}
	b3 = a1
	goto aD
V:
	if aO != 0 {
		bR = u
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[40]))
	G = c6
	goto W
X:
	bO = c7
	goto Y
Z:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 3) != 0 {
		goto aJ
	}
	aP = G
aK:
	db = m.G1
	if aP != 0 {
		goto aL
	}
	bP = 1
aM:
	if bP == 0 {
		aV = j
		goto f
	}
	bQ = aP
	goto aa
aJ:
	m.StepsLeft = b - 1
	c9 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		O = G
		P = r
		Q = F
		R = ap
		S = aq
		T = ar
		Z = a2
		U = 3
		goto a
	}
	aP = c9
	goto aK
aL:
	bP = db
	goto aM
ab:
	if F != 0 {
		goto aN
	}
	aQ = 32
aO:
	aR = aQ
	a3 = base.I64_extend_i32_u(aQ * 12)
	goto ac
aN:
	aQ = F << 1
	goto aO
ad:
	m.StepsLeft = b - 1
	de = Fn1591(m, u, a3)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		O = bQ
		P = r
		Q = aR
		R = ap
		S = aq
		T = ar
		Z = a3
		U = 4
		goto a
	}
	at = de
	goto ae
af:
	if at == 0 {
		aV = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = at
	goto ag
ai:
	bS = 12
	aS = k*bS + bR
	*(*int32)(unsafe.Add(a, uint32(aS-bS))) = E
	n = g + E*24
	b4 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	bT = 2147483647
	*(*int32)(unsafe.Add(a, uint32(aS-4))) = base.I32_wrap_i64(b4) & bT
	a4 = int64(uint64(b4) >> 32)
	bU = base.I32_wrap_i64(a4) & bT
	*(*int32)(unsafe.Add(a, uint32(aS-8))) = bU
	if aA <= bU {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = n + 8
	m.StepsLeft = b - 1
	bV = Fn2827(m, di, aT, aU, n+16)
	a = m.M
	b = m.StepsLeft
	bW = base.B2i32(bV == 0)
	if bV == 0 {
		aH = n
		aI = k
		aJ = bW
		j = k
		aK = aU
		aL = aT
		X = a4
		goto d
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(dj)
	aH = n
	aI = k
	aJ = bW
	j = k
	aK = aU
	aL = aT
	X = a4
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	H = 267
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = au
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dl & -9
	H = r
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aV
	bX = 7
	goto al
am:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
}
func Fn3759(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cq, cr, cs, ct, cu, A, cv, cw, cx, cy, cz, cA, cB, e, Q int32
	var R, S, bE, g, d, cC, cD, cE, cF, cG, cH, cI, c, cJ, K, cK int32
	var cL, bF, bG, bH, T, bc, s, bI, cM, U, cN, bJ, bd, be, bf, cO int32
	var bK, cP, cQ, bL, au, cR, bM, cS, B, bg, cT, f, r, C, cU, cV int32
	var bN, bO, cW, bP, bQ, bh, D, E, cX, V, bR, bi, bj, bk, cY, bS int32
	var cZ, c0, bT, av, c1, bU, c2, x, c3, bV, c4, c5, bl, bm, aw, c6 int32
	var bn, c7, c8, c9, da, db, ax, dc, dd, de, df, ay, bo, bp, bq, dg int32
	var dh, di, dj, dk, dl, dm, dn, bW, bX, do, dp, bY, dq, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bZ, dA, b0, dB, t, h, b1, b2, u int32
	var F, G, dC, L, H, dD, dE, b3, y, dF, b4, b5, br, I, aA, N int32
	var dG, aB, bs, bt, dH, dI, dJ, b6, dK, b7, dL, b8, dM, b9, ca, aC int32
	var W, aD, dN, dO, dP, bu, dQ, X, aE, v, cb, cc, cd, Y, dR, ce int32
	var dS, w, aF, aG, dT, cf, dU, dV, dW, bv, dX, cg, dY, ch, ci, dZ int32
	var d0, bw, bx, d1, cj, d2, aH, Z, aI, aa, ab, d3, d4, d5, d6, d7 int32
	var d8, ac, d9, ea, eb, ec, ed, aJ, by, bz, bA, bB, ee, ef, eg, eh int32
	var ei, ej, ek, el, ck, em, en, cl, eo, ep, eq, er, es, et, eu, ad int32
	var ev, ew, ex, cm, ey, ae, ez, cn, eA, co, cp, aK, aL, aM, af, aN int32
	var aO, aP, eB, O, ag, ah, ai, aj, ak, al, eC, eD, eE, bC, aQ, aR int32
	var aS, aT, aU, aV, eF, eG, aW, eH, eI, eJ, am, P, an, ao, ap, aq int32
	var ar, as, eK, eL, eM, bD, aX, aY, aZ, a0, a1, a2, a3, eN, eO, a4 int32
	var eP, eQ, eR, a5, a6, at, a7, a8, a9, ba, bb, eS, eT, eU, i, j int32
	var k, l, n, o, p, q, eV, eW, eX, eY, eZ, e0, J, e1, e2, e3 int32
	z = 0
	cq = m.G1
	if cq == 2 {
		goto k
	}
	e = l0
	Q = z
	R = z
	S = z
	bE = z
	g = z
	d = z
l:
	cC = m.G1
	if cC == 2 {
		goto m
	}
	c = z
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	K = base.B2i32(e == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = Q
	bc = R
	s = S
	bI = K
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	be = bc
	bf = bI
t:
	cO = m.G1
	bK = 0
	if base.B2i32(cO == bK)|base.B2i32(c == bK) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	bL = be
	au = bf
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	f = T
	r = bL
	C = au
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bh = e
	D = s
	E = g
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	bj = bh
	bk = C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 1) != 0 {
		goto E
	}
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	bT = bj
	av = bk
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	bl = bT
	bm = f
	aw = av
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
	b0 = D
L:
	dB = m.G1
	if dB != 0 {
		goto M
	}
	t = r + 36
N:
	h = bl
	b1 = bm
	b2 = r
	u = b0
	F = aw
	G = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto P
	}
	br = b1
	I = b2
	aA = F
	N = G
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	bt = br
S:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
U:
	dJ = m.G1
	if dJ == 0 {
		goto V
	}
	b6 = bt
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	aC = h
	W = b6
	aD = aA
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
	bu = u
aa:
	dQ = m.G1
	if dQ == 0 {
		h = aC
		b1 = W
		b2 = I
		u = bu
		F = aD
		G = N
		goto O
	}
	X = aC
	aE = W
	v = I
	cb = bu
	cc = aD
	cd = N
	Y = t
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	w = cb
	aF = cc
	aG = cd
ad:
	dT = m.G1
	if aF != 0 {
		goto ae
	}
	cf = 1
af:
	if cf != 0 {
		goto ag
	}
	cg = X
ah:
	dY = m.G1
	if dY == 0 {
		goto ai
	}
	aH = cg
	Z = aE
	aI = w
	aa = aF
	ab = aG
aj:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	ae = aI
al:
	ez = m.G1
	if ez == 0 {
		goto am
	}
	co = aH
	cp = ae
an:
	aK = co
	aL = Z
	aM = v
	af = cp
	aN = aa
	aO = ab
	aP = Y
b:
	eB = m.G1
	if eB == 0 {
		goto ao
	}
	O = aK
	ag = aL
	ah = aM
	ai = af
	aj = aN
	ak = aO
	al = aP
c:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
aq:
	eE = m.G1
	if eE == 0 {
		goto ar
	}
	bC = O
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	aU = ak
	aV = al
f:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	aW = bC
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if eJ == 0 {
		goto aw
	}
	am = aW
	P = aQ
	an = aR
	ao = aS
	ap = aT
	aq = c
	ar = aU
	as = aV
d:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 9) != 0 {
		goto ax
	}
ay:
	eM = m.G1
	if eM == 0 {
		goto az
	}
	bD = am
	aX = P
	aY = an
	aZ = ao
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
g:
	eN = m.G1
	if eN == 0 {
		goto aA
	}
	a4 = bD
aB:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(a1 == 10) != 0 {
		goto aC
	}
aD:
	eR = m.G1
	if eR == 0 {
		goto aE
	}
	a5 = a4
	a6 = aX
	at = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
e:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(a9 == 11) != 0 {
		goto aF
	}
aG:
	eU = m.G1
	if eU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = cv
	Q = cw
	R = cx
	S = cB
	bE = cy
	g = cz
	d = cA
	goto l
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = q
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
m:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	c = cI
	goto n
o:
	K = bE
	goto p
q:
	if K != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	if e&3 != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if cL&31 != 12 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	bF = e + 16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = bG & -2
	T = bG
	bc = bH
	s = bH
	bI = bF
	goto r
s:
	U = bc
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = base.B2i32(U == 17957248)
	if U == 17957248 {
		bL = U
		au = cN
		goto x
	}
	bJ = U + 52
	bd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bd != 0 {
		U = bd
		goto aI
	}
	be = bd
	bf = bJ
	goto t
u:
	m.StepsLeft = b - 1
	Fn3913(m, s, 17957248)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = e
		j = T
		k = be
		l = s
		n = bf
		o = g
		p = d
		q = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = e + 20
	if T&1 == 0 {
		goto aJ
	}
	B = bM
aK:
	if B == 0 {
		bC = e
		aQ = T
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg == 10 {
		bC = e
		aQ = bg
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B+36)))
	f = bg
	r = B
	C = base.B2i32(cT == 0)
	goto z
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	B = cS
	goto aK
A:
	if C != 0 {
		X = e
		aE = f
		v = r
		cb = s
		cc = C
		cd = g
		Y = d
		goto ab
	}
	cV = base.B2i32(f == 0)
	if f == 0 {
		am = cV
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bN = f & 3
	if bN != 0 {
		am = bN
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = base.B2i32(bO&31 != 12)
	if bO&31 != 12 {
		am = cW
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bQ = bP & -2
	bh = bQ
	D = bP
	E = bQ
	goto B
C:
	V = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = base.B2i32(V == 17957480)
	if V == 17957480 {
		bT = V
		av = bR
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if bi != 0 {
		V = bi
		goto aL
	}
	bj = bi
	bk = bR
	goto D
E:
	m.StepsLeft = b - 1
	Fn3913(m, E, 17957480)
	a = m.M
	b = m.StepsLeft
	bS = 1
	cZ = m.G1
	if cZ == bS {
		i = bj
		j = f
		k = r
		l = D
		n = bk
		o = E
		p = d
		q = bS
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bU = f + 20
	if D&1 == 0 {
		goto aM
	}
	x = bU
aN:
	c3 = base.B2i32(x == 0)
	if x == 0 {
		bD = c3
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	c4 = base.B2i32(bV == 10)
	if bV == 10 {
		bD = c4
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bl = 0
	bm = x
	aw = c5
	goto J
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = c2
	goto aN
K:
	bn = 0
	c7 = m.G1
	if c7 == 2 {
		goto aO
	}
	ay = aw
	bo = 3121
	bp = bn
	bq = bn
aP:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto aQ
	}
	bW = bn
aR:
	if base.B2i32(dg == 0)|base.B2i32(bW == 0) != 0 {
		goto aS
	}
	bY = ay
aT:
	dq = m.G1
	if dq == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dA = m.G1
	if dA == 1 {
		i = bl
		j = bm
		k = r
		l = D
		n = aw
		o = E
		p = d
		q = 2
		goto a
	}
	b0 = bZ
	goto L
aO:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = dc
	bo = dd
	bp = de
	bq = df
	goto aP
aV:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bX
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bZ = 0
	goto h
aQ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bW = dn
	goto aR
aS:
	bX = 0
	m.StepsLeft = b - 1
	do = Fn8528(m, ay, bo, bp, bq, 10, bX)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aV
	}
	bY = do
	goto aT
aU:
	bZ = bY
	goto h
M:
	t = d
	goto N
P:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(L)))
	if H&8192 == 0 {
		goto aW
	}
	if int32(uint32(H)>>15)&127 <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	b3 = L + 12
aX:
	y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	if y == 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	if y&3 != 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF&31 != 12 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	b5 = b4 & -2
	br = b5
	I = y
	aA = b5
	N = b4
	goto Q
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dD <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(L+20)))
	b3 = dE
	goto aX
R:
	aB = br
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 17957544 {
		b6 = aB
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if bs != 0 {
		aB = bs
		goto aY
	}
	bt = bs
	goto S
T:
	m.StepsLeft = b - 1
	Fn3913(m, aA, 17957544)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = h
		j = bt
		k = I
		l = u
		n = aA
		o = N
		p = t
		q = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b7 = I + 20
	if N&1 != 0 {
		goto aZ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dL
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	b9 = dM + 4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 0 {
		goto a1
	}
	aC = h + 1
	W = ca
	aD = b9
	goto Y
aZ:
	b8 = b7
	goto a0
a1:
	m.StepsLeft = b
	return 2
Z:
	m.StepsLeft = b - 1
	dO = m.T0[W].(func(*base.Module, int32, int32) int32)(m, I, u)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = aC
		j = W
		k = I
		l = u
		n = aD
		o = N
		p = t
		q = 4
		goto a
	}
	bu = dO
	goto aa
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(v+40)))
	dS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	w = dS
	aF = base.B2i32(ce == 0)
	aG = ce
	goto ad
ae:
	cf = dT
	goto af
ag:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 5) != 0 {
		goto a2
	}
	bv = X
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	cg = bv
	goto ah
a2:
	m.StepsLeft = b - 1
	dV = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, w, X)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = X
		j = aE
		k = v
		l = w
		n = aF
		o = aG
		p = Y
		q = 5
		goto a
	}
	bv = dV
	goto a3
a4:
	m.StepsLeft = b
	return bv
ai:
	if w == 0 {
		goto a5
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if ci&8192 != 0 {
		goto a6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	d0 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bw = dZ
	bx = d0
i:
	d1 = *(*int32)(unsafe.Add(a, uint32(v+44)))
	cj = v + 32
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = bx
	Z = bw
	aI = d2
	aa = d1
	ab = cj
	goto aj
a5:
	ch = 0
	bw = ch
	bx = ch
	goto i
a6:
	bw = int32(uint32(ci)>>15) & 127
	bx = w + 12
	goto i
ak:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aJ = aI
	by = 3569
	bz = Z
	bA = aH
	bB = aa
a8:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a9
	}
	ck = 0
ba:
	if base.B2i32(ee == 0)|base.B2i32(ck == 0) != 0 {
		goto bb
	}
	cl = aJ
bc:
	eo = m.G1
	if eo == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		i = aH
		j = Z
		k = v
		l = aI
		n = aa
		o = ab
		p = Y
		q = 6
		goto a
	}
	ae = cm
	goto al
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aJ = d9
	by = ea
	bz = eb
	bA = ec
	bB = ed
	goto a8
be:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	cm = 0
	goto j
a9:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ck = el
	goto ba
bb:
	m.StepsLeft = b - 1
	em = Fn8528(m, aJ, by, bz, bA, 10, bB)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto be
	}
	cl = em
	goto bc
bd:
	cm = cl
	goto j
am:
	cn = base.B2i32(ae != 10)
	if ae != 10 {
		aK = cn
		aL = Z
		aM = v
		af = ae
		aN = aa
		aO = ab
		aP = Y
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	co = cn
	cp = eA
	goto an
ao:
	m.StepsLeft = b
	return af
ap:
	m.StepsLeft = b - 1
	Fn3914(m, O, 16823119)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = O
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = eG
	goto at
au:
	m.StepsLeft = b - 1
	Fn3887(m, aW, 16823082, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		i = aW
		j = aQ
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn3914(m, P, 16823062)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = am
		j = P
		k = an
		l = ao
		n = ap
		o = ar
		p = as
		q = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = eO
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3887(m, a4, 16823026, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = a4
		j = aX
		k = aY
		l = aZ
		n = a0
		o = a2
		p = a3
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn3914(m, at, 16778268)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = a5
		j = a6
		k = at
		l = a7
		n = a8
		o = ba
		p = bb
		q = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, db, dc, dd, de, df, z, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var c, A, i, bX, bY, bZ, ab, ac, ad, dp, dq, dr, ds, dt, du, dv int32
	var f, dw, dx, b0, b1, P, ae, dy, b2, bd, dz, b3, be, dA, bf, F int32
	var g, dB, b4, dC, G, b5, dD, K, Q, b6, dE, af, H, R, ag, dF int32
	var b7, b8, dG, dH, L, ah, b9, dI, bg, bh, S, ca, dJ, T, ai, aj int32
	var ak, al, am, dK, cb, dL, dM, dN, dO, dP, cc, dQ, dR, an, bi, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, cd, bj, ce, d0, d1, cf, d2, d3, d4 int32
	var d5, d6, d7, d8, cg, d9, ea, eb, ch, ec, bk, ed, U, ao, ap, aq int32
	var ar, as, at, ee, bl, ef, eg, V, au, av, aw, ax, ay, az, eh, ci int32
	var ei, ej, bm, bn, bo, aA, bp, bq, aB, ek, cj, ck, cl, br, u, e int32
	var aC, v, w, el, em, en, W, aD, eo, ep, eq, er, cm, C, es, y int32
	var et, eu, ev, aE, ew, ex, ey, cn, co, ez, I, eA, bs, aF, bt, eB int32
	var eC, N, O, x, d, s, h, t, eD, bu, X, eE, aG, eF, eG, eH int32
	var eI, cp, aH, eJ, eK, cq, eL, cr, Y, eM, bv, eN, eO, eP, eQ, eR int32
	var cs, eS, eT, bw, ct, eU, bx, eV, eW, eX, eY, eZ, e0, e1, e2, cu int32
	var e3, e4, by, e5, cv, e6, e7, bz, e8, e9, fa, fb, fc, fd, cw, fe int32
	var ff, fg, cx, fh, aI, fi, bA, fj, fk, fl, fm, fn, aJ, fo, fp, fq int32
	var fr, bB, aK, bC, cy, fs, ft, fu, fv, fw, fx, fy, bD, fz, fA, aL int32
	var fB, fC, aM, fD, cz, cA, fE, fF, Z, fG, fH, fI, bE, bF, fJ, fK int32
	var cB, fL, cC, fM, cD, cE, cF, cG, fN, fO, fP, fQ, fR, fS, aN, fT int32
	var fU, fV, cH, fW, D, fX, aO, fY, aP, fZ, bG, f0, f1, f2, f3, f4 int32
	var cI, f5, f6, aQ, cJ, f7, f8, f9, ga, gb, gc, gd, cK, ge, cL, J int32
	var cM, gf, gg, gh, cN, gi, gj, bH, gk, cO, gl, gm, gn, gp, gq, gr int32
	var gs, cP, gt, gu, gv, cQ, gw, aa, gx, aR, gy, aS, gz, cR, gA, gB int32
	var gC, gD, gE, aT, gF, gG, gH, gI, bI, bJ, aU, cS, gJ, gK, gL, gM int32
	var gN, gO, gP, cT, gQ, gR, bK, bL, gS, cU, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, aV, g2, g3, g4, g5, bM, g6, g7, cV, g8, g9, ha, hb int32
	var hc, aW, hd, he, hf, hg, bN, bO, aX, cW, hh, hi, hj, hk, hl, hm int32
	var hn, cX, ho, hp, bP, bQ, hq, cY, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, aY, hA, hB, hC, hD, aZ, a0, hE, a1, hF, hG, hH, hI, hJ, hK int32
	var cZ, hL, hM, a2, bR, hN, hO, hP, hQ, hR, hS, hT, hU, c0, c1, hV int32
	var hW, c2, hX, hY, hZ, h0, h1, h2, h3, c3, h4, h5, h6, c4, h7, c5 int32
	var h8, h9, a3, ia, ib, ic, id, ie, ig, bS, ih, ii, ij, a4, bT, a5 int32
	var ik, il, im, in, io, ip, iq, bU, ir, c6, is, it, iu, c7, iv, iw int32
	var c8, ix, iy, iz, iA, iB, iC, bV, iD, iE, iF, c9, iG, da, iH, a6 int32
	var a7, a8, a9, ba, bb, bc, iI, iJ, bW, iK, iL, iM, j, k, l, n int32
	var o, p, q, r, iN, iO, iP, iQ, iR, iS, B, iT, iU, iV int32
	_, _, _ = gT, hr, iu
	E = 0
	db = m.G1
	if db == 2 {
		goto u
	}
	c = l0
	A = l1
	i = l2
	bX = E
	bY = E
	bZ = E
	ab = E
	ac = E
	ad = E
v:
	dp = m.G1
	if dp == 2 {
		goto w
	}
	f = E
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	bf = bX
	F = bY
	g = bZ
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	T = c
	ai = A
	aj = bf
	ak = ab
	al = ac
	am = ad
B:
	dK = m.G1
	cb = 0
	if base.B2i32(dK == cb)|base.B2i32(f == cb) != 0 {
		goto C
	}
	bk = F
D:
	ed = m.G1
	if ed == 0 {
		N = T
		O = ai
		x = aj
		d = bk
		s = ak
		h = al
		t = am
		goto b
	}
	U = T
	ao = ai
	ap = aj
	aq = bk
	ar = ak
	as = al
	at = am
e:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	eg = m.G1
	if eg == 0 {
		goto G
	}
	V = U
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
f:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	bm = V
	bn = au
	bo = av
	aA = aw
	bp = ax
	bq = ay
	aB = az
g:
	ek = m.G1
	if ek == 0 {
		goto K
	}
	cj = bo
	ck = aA
L:
	cl = bm
	br = bn
	u = cj
	e = ck
	aC = bp
	v = bq
	w = aB
M:
	el = m.G1
	if el == 0 {
		goto N
	}
	W = cl
	aD = br
O:
	eo = m.G1
	if eo|aD != 0 {
		goto P
	}
	C = e >> 1
Q:
	es = m.G1
	if es != 0 {
		goto R
	}
	y = g + 24
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	aE = W
U:
	ew = m.G1
	if ew == 0 {
		goto V
	}
	aF = aE
	bt = C
W:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	N = aF
	O = bt
	x = u
	d = e
	s = y
	h = v
	t = w
b:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	bu = N
	X = O
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aG = bu
ac:
	eF = m.G1
	if eF|aG != 0 {
		goto ad
	}
	aH = d >> 1
ae:
	eJ = m.G1
	if eJ == 0 {
		goto af
	}
	cr = aH
ag:
	Y = cr
ah:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
	aI = X
aj:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	D = Y
al:
	fX = m.G1
	if fX != 0 {
		goto am
	}
	aO = base.B2i32(x == 2)
an:
	fY = m.G1
	if fY == 0 {
		goto ao
	}
	aP = aO
ap:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	aa = aP
ar:
	gx = m.G1
	if gx != 0 {
		goto as
	}
	aR = base.B2i32(h == 2)
at:
	gy = m.G1
	if gy == 0 {
		goto au
	}
	aS = aR
av:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	bM = aS
ay:
	g6 = m.G1
	if g6 == 0 {
		goto az
	}
aA:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 11) != 0 {
		goto aB
	}
aC:
	aZ = aa
	a0 = bM
aD:
	hE = m.G1
	if hE == 0 {
		goto aE
	}
	a1 = D
aF:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
	c5 = a1
aH:
	h8 = m.G1
	if h8 == 0 {
		goto aI
	}
	a3 = c5
aJ:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	da = a3
aL:
	iH = m.G1
	if iH == 0 {
		goto aM
	}
	a6 = da
	a7 = aZ
	a8 = a0
	a9 = d
	ba = s
	bb = h
	bc = t
d:
	iI = m.G1
	if iI == 0 {
		goto aN
	}
	bW = a6
aO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 14) != 0 {
		goto aP
	}
aQ:
	iM = m.G1
	if iM == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 36
	df = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	di = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+32))
	do = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dg
	A = do
	i = dh
	bX = di
	bY = dj
	bZ = dk
	ab = dl
	ac = dm
	ad = dn
	goto v
a:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = r
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 36
	m.StepsLeft = b
	return 0
w:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	f = dv
	goto x
y:
	dx = m.G0
	b0 = dx - 32
	m.G0 = b0
	if i == 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	P = i + 4
c:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aS
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dy&8220 != 0 {
		goto aT
	}
	b3 = ae
aU:
	be = b3
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[41]))
	bf = base.B2i32(be != dA)
	F = be
	g = b0
	goto z
h:
	switch i {
	case 0:
		P = 18728596
		goto c
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if i&1 != 0 {
		goto aY
	}
	b1 = 18730076
aZ:
	P = b1
	goto c
aX:
	P = 18728592
	goto c
aW:
	P = 18728588
	goto c
aY:
	b1 = 18728524
	goto aZ
aS:
	be = 0
	goto aV
aT:
	b2 = ae
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b2+20)))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dz&8220 != 0 {
		b2 = bd
		goto a0
	}
	b3 = bd
	goto aU
A:
	if bf == 0 {
		goto a1
	}
	dG = base.B2i32(c < 0)
	if c < 0 {
		V = c
		au = A
		av = dG
		aw = F
		ax = ab
		ay = ac
		az = ad
		goto f
	}
	if c == 0 {
		goto a2
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	L = 1
	ah = dH
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ah
	if uint32(c) <= uint32(L) {
		goto a4
	}
	b9 = L << 2
	dI = *(*int32)(unsafe.Add(a, uint32(b9+A)))
	bg = b9
	bh = dI
	S = L + 1
a5:
	ca = base.B2i32(c != S)
	if c != S {
		V = c
		au = ca
		av = ah
		aw = F
		ax = bg
		ay = bh
		az = S
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[42]))
	T = dJ
	ai = ca
	aj = ah
	ak = bg
	al = bh
	am = S
	goto B
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	b4 = 1
	dC = base.B2i32(c <= 0)
	if c <= 0 {
		U = c
		ao = A
		ap = b4
		aq = dC
		ar = ab
		as = ac
		at = ad
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	b5 = 2
	if c != 1 {
		goto a6
	}
	K = b4
	Q = b5
a7:
	if uint32(c) <= uint32(K) {
		goto a8
	}
	b6 = K << 2
	dE = *(*int32)(unsafe.Add(a, uint32(b6+A)))
	af = b6
	H = K + 1
	R = dE
a9:
	ag = base.B2i32(c != H)
	if c != H {
		U = c
		ao = ag
		ap = af
		aq = G
		ar = H
		as = R
		at = Q
		goto e
	}
	dF = base.B2i32(c != 1)
	if c != 1 {
		bm = dF
		bn = ag
		bo = af
		aA = G
		bp = H
		bq = R
		aB = Q
		goto g
	}
	b7 = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		bm = b7
		bn = ag
		bo = af
		aA = G
		bp = H
		bq = R
		aB = Q
		goto g
	}
	b8 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b8
	cl = b7
	br = ag
	u = b8
	e = G
	aC = H
	v = R
	w = Q
	goto M
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(A+4)))
	K = 2
	Q = dD
	goto a7
a8:
	af = K
	H = K
	R = b5
	goto a9
a2:
	L = 0
	ah = 2
	goto a3
a4:
	bg = L
	bh = 2
	S = L
	goto a5
C:
	dL = m.G1
	if dL == 2 {
		goto ba
	}
	an = F
	bi = T
bb:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto bc
	}
	cd = 0
bd:
	if base.B2i32(dS == 0)|base.B2i32(cd == 0) != 0 {
		goto be
	}
	cf = an
bf:
	d2 = m.G1
	if d2 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		j = T
		k = ai
		l = aj
		n = F
		o = ak
		p = al
		q = am
		r = 0
		goto a
	}
	bk = ch
	goto D
ba:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	dR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	an = dQ
	bi = dR
	goto bb
bh:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bj
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = an
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = bi
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	ch = 0
	goto i
bc:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	cd = dZ
	goto bd
be:
	bj = 0
	ce = 1
	m.StepsLeft = b - 1
	d0 = Fn8429(m, an, bi, bj, ce, bj)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == ce {
		goto bh
	}
	cf = d0
	goto bf
bg:
	ch = cf
	goto i
E:
	bl = 1
	m.StepsLeft = b - 1
	Fn8492(m, U, bl, 3)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bl {
		j = U
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = bl
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ci = 2
	m.StepsLeft = b - 1
	Fn8492(m, V, 0, ci)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = V
		k = au
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = ci
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cj = aA
	ck = aB
	goto L
N:
	em = base.B2i32(e == 2)
	if e == 2 {
		N = em
		O = br
		x = u
		d = e
		s = aC
		h = v
		t = w
		goto b
	}
	en = *(*int32)(unsafe.Add(a, _consts[43]))
	W = en
	aD = base.B2i32(e&1 == 0)
	goto O
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 3) != 0 {
		goto bi
	}
	cm = aD
bj:
	C = cm
	goto Q
bi:
	m.StepsLeft = b - 1
	eq = Fn5792(m, e)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = W
		k = aD
		l = u
		n = e
		o = aC
		p = v
		q = w
		r = 3
		goto a
	}
	cm = eq
	goto bj
R:
	y = aC
	goto S
T:
	m.StepsLeft = b - 1
	eu = Fn7354(m, W, C, y)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		j = W
		k = C
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 4
		goto a
	}
	aE = eu
	goto U
V:
	ex = base.B2i32(aE == 0)
	if aE == 0 {
		N = ex
		O = C
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	ey = base.B2i32(i == 0)
	if i == 0 {
		a6 = ey
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	cn = i & 3
	if cn != 0 {
		a6 = cn
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	ez = base.B2i32(co&31 != 1)
	if co&31 != 1 {
		a6 = ez
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = I
	eA = base.B2i32(I == 0)
	if I == 0 {
		N = I
		O = eA
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	bs = I & 3
	if bs != 0 {
		N = I
		O = bs
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	aF = I
	bt = bs
	goto W
X:
	m.StepsLeft = b - 1
	Fn4361(m, i, aF)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = aF
		k = bt
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 5
		goto a
	}
	goto Y
Z:
	bu = 16823752
	X = base.B2i32(d == 2)
	goto aa
ab:
	if X != 0 {
		Y = bu
		goto ah
	}
	aG = base.B2i32(d&1 == 0)
	goto ac
ad:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 6) != 0 {
		goto bk
	}
	cp = aG
bl:
	aH = cp
	goto ae
bk:
	m.StepsLeft = b - 1
	eH = Fn5792(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = aG
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 6
		goto a
	}
	cp = eH
	goto bl
af:
	eK = *(*int32)(unsafe.Add(a, _consts[18]))
	if eK != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 18894020
bm:
	if uint32(aH) <= 76 {
		goto bn
	}
	cq = 0
bo:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(cq<<1)+uint32(_consts[19]))))
	cr = eL + 18656096
	goto ag
bn:
	cq = aH
	goto bo
ai:
	bv = 0
	eN = m.G1
	if eN == 2 {
		goto bp
	}
	bw = bv
	ct = bv
bq:
	eU = m.G1
	if eU != 0 {
		goto br
	}
	bx = 0
bs:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bt
	}
	cu = bv
bu:
	if base.B2i32(eV == 0)|base.B2i32(cu == 0) != 0 {
		goto bv
	}
	by = bw
bw:
	e5 = m.G1
	if e5 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fh = m.G1
	if fh == 1 {
		j = Y
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 7
		goto a
	}
	aI = cx
	goto aj
bp:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cs)))
	eT = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	bw = eT
	ct = eS
	goto bq
by:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bx
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bw
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	cx = 0
	goto j
br:
	bx = ct
	goto bs
bt:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cu = e2
	goto bu
bv:
	m.StepsLeft = b - 1
	e3 = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto by
	}
	by = e3
	goto bw
bx:
	if by < 0 {
		bz = bx
		goto k
	}
	cv = by & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if e6 <= cv {
		bz = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cv<<4)+uint32(_consts[45])))
	bz = e7
k:
	cx = bz
	goto j
ak:
	bA = 0
	fj = m.G1
	if fj == 2 {
		goto bz
	}
	bB = Y
	aK = aI
	bC = bA
	cy = bA
bA:
	fs = m.G1
	if fs == 2 {
		goto bB
	}
	bD = bA
bC:
	fz = m.G1
	if fz == 0 {
		goto bD
	}
	aL = cy
bE:
	fB = m.G1
	if fB == 0 {
		goto bF
	}
	aM = bB
bG:
	fD = m.G1
	cz = 0
	if base.B2i32(fD == cz)|base.B2i32(bD == cz) != 0 {
		goto bH
	}
bI:
	fF = m.G1
	if fF == 0 {
		goto bJ
	}
	Z = aM
bK:
	fG = m.G1
	if fG == 0 {
		goto bL
	}
	bE = bC
	bF = aL
bM:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(bD == 1) != 0 {
		goto bN
	}
	cC = Z
bO:
	fM = m.G1
	if fM == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		j = Y
		k = aI
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 8
		goto a
	}
	D = cH
	goto al
bz:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 16
	fn = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bB = fo
	aK = fp
	bC = fr
	cy = fq
	goto bA
m:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cG
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cE
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	cH = 0
	goto l
bB:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bD = fy
	goto bC
bD:
	fA = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aL = base.B2i32(fA == 1)
	goto bE
bF:
	if aL != 0 {
		Z = bB
		goto bK
	}
	fC = *(*int32)(unsafe.Add(a, _consts[7]))
	aM = fC
	goto bG
bH:
	cA = 0
	m.StepsLeft = b - 1
	Fn3887(m, aM, 16844774, cA)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		cD = aM
		cE = bC
		cF = aL
		cG = cA
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	fI = Fn9743(m, Z)
	a = m.M
	b = m.StepsLeft
	bE = fI
	bF = fH
	goto bM
bN:
	m.StepsLeft = b - 1
	fK = Fn7417(m, bF, Z, bE, aK)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fL = m.G1
	if fL == cB {
		cD = Z
		cE = bE
		cF = bF
		cG = cB
		goto m
	}
	cC = fK
	goto bO
bP:
	cH = cC
	goto l
am:
	aO = aI
	goto an
ao:
	if aO != 0 {
		aZ = aO
		a0 = x
		goto aD
	}
	aP = g + 28
	goto ap
aq:
	bG = 0
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	aQ = aP
	cJ = bG
bR:
	f7 = m.G1
	if f7 == 2 {
		goto bS
	}
	cK = bG
bT:
	ge = m.G1
	if ge == 0 {
		goto bU
	}
	J = cJ
	cM = bG
bV:
	gf = m.G1
	if gf == 0 {
		goto bW
	}
bX:
	gh = m.G1
	cN = 0
	if base.B2i32(gh == cN)|base.B2i32(cK == cN) != 0 {
		goto bY
	}
	bH = J
bZ:
	gk = m.G1
	if gk == 0 {
		goto b0
	}
b1:
	cO = bH
b2:
	gl = m.G1
	if gl == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
		j = D
		k = aP
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 9
		goto a
	}
	aa = cQ
	goto ar
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aQ = f5
	cJ = f6
	goto bR
b4:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = J
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	cQ = 0
	goto n
bS:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cK = gd
	goto bT
bU:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = cL
	cM = base.B2i32(cL == 0)
	goto bV
bW:
	if cM != 0 {
		goto o
	}
	if J&3 != 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if gg&31 == 5 {
		cO = J
		goto b2
	}
o:
	goto bX
bY:
	m.StepsLeft = b - 1
	gi = Fn5985(m, J, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto b4
	}
	bH = gi
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
	goto b1
b3:
	cQ = cO
	goto n
as:
	aR = x
	goto at
au:
	if aR != 0 {
		bM = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aS = g + 16
	goto av
aw:
	cR = 0
	gA = m.G1
	if gA == 2 {
		goto b5
	}
	bI = D
	bJ = 16992574
	aU = aS
	cS = cR
b6:
	gJ = m.G1
	if gJ == 2 {
		goto b7
	}
	cT = cR
b8:
	gQ = m.G1
	if gQ == 0 {
		goto b9
	}
	bL = cS
ca:
	gS = m.G1
	cU = 0
	if base.B2i32(gS == cU)|base.B2i32(cT == cU) != 0 {
		goto cb
	}
cc:
	gV = m.G1
	if gV == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = m.G1
	if g5 == 1 {
		j = D
		k = aa
		l = aS
		n = d
		o = s
		p = h
		q = t
		r = 10
		goto a
	}
	goto ax
b5:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aT)))
	gG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bI = gF
	bJ = gG
	aU = gH
	cS = gI
	goto b6
ce:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bI
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bL
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	goto p
b7:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cT = gP
	goto b8
b9:
	gR = m.G0
	bK = gR - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = aU
	bL = bK
	goto ca
cb:
	m.StepsLeft = b - 1
	gT = Fn7330(m, bI, bJ, aU)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto ce
	}
	goto cc
cd:
	m.G0 = bL + 16
	goto p
az:
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto aA
aB:
	cV = 0
	g8 = m.G1
	if g8 == 2 {
		goto cf
	}
	bN = D
	bO = 16993911
	aX = g
	cW = cV
cg:
	hh = m.G1
	if hh == 2 {
		goto ch
	}
	cX = cV
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	bQ = cW
ck:
	hq = m.G1
	cY = 0
	if base.B2i32(hq == cY)|base.B2i32(cX == cY) != 0 {
		goto cl
	}
cm:
	ht = m.G1
	if ht == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hD = m.G1
	if hD == 1 {
		j = D
		k = aa
		l = bM
		n = d
		o = s
		p = h
		q = t
		r = 11
		goto a
	}
	goto aC
cf:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 16
	hc = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(aW)))
	he = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bN = hd
	bO = he
	aX = hf
	cW = hg
	goto cg
co:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bQ
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 16
	goto q
ch:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	cX = hn
	goto ci
cj:
	hp = m.G0
	bP = hp - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aX
	bQ = bP
	goto ck
cl:
	m.StepsLeft = b - 1
	hr = Fn7330(m, bN, bO, aX)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto co
	}
	goto cm
cn:
	m.G0 = bQ + 16
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	a1 = g + 28
	goto aF
aG:
	hG = m.G1
	if hG == 2 {
		goto cp
	}
	a2 = 1
	bR = a1
cq:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cr
	}
	c0 = 0
cs:
	if base.B2i32(hN == 0)|base.B2i32(c0 == 0) != 0 {
		goto ct
	}
	c2 = a2
cu:
	hX = m.G1
	if hX == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h7 = m.G1
	if h7 == 1 {
		j = a1
		k = aZ
		l = a0
		n = d
		o = s
		p = h
		q = t
		r = 12
		goto a
	}
	c5 = c4
	goto aH
cp:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 8
	hK = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hM = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	a2 = hL
	bR = hM
	goto cq
cw:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = c1
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bR
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 8
	c4 = 0
	goto r
cr:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	c0 = hU
	goto cs
ct:
	c1 = 0
	m.StepsLeft = b - 1
	hV = Fn8588(m, a2, bR, c1)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cw
	}
	c2 = hV
	goto cu
cv:
	c4 = c2
	goto r
aI:
	h9 = *(*int32)(unsafe.Add(a, _consts[46]))
	a3 = h9
	goto aJ
aK:
	ib = m.G1
	if ib == 2 {
		goto cx
	}
	a4 = i
	bT = a3
	a5 = d
cy:
	ik = m.G1
	if ik == 2 {
		goto cz
	}
	bU = 0
cA:
	ir = m.G1
	c6 = 0
	if base.B2i32(ir == c6)|base.B2i32(bU == c6) != 0 {
		goto cB
	}
cC:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(bU == 1) != 0 {
		goto cD
	}
cE:
	iw = m.G1
	if iw == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iG = m.G1
	if iG == 1 {
		j = a3
		k = aZ
		l = a0
		n = d
		o = s
		p = h
		q = t
		r = 13
		goto a
	}
	da = c9
	goto aL
cx:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bS)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	a4 = ih
	bT = ii
	a5 = ij
	goto cy
t:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = c8
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = a4
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = a5
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	c9 = 0
	goto s
cz:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bU = iq
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn8389(m, a4)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		c8 = 0
		goto t
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	iu = Fn8392(m, a4, bT, a5)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	iv = m.G1
	if iv == c7 {
		c8 = c7
		goto t
	}
	goto cE
cF:
	c9 = a5
	goto s
aM:
	m.G0 = g + 32
	m.StepsLeft = b
	return i
aN:
	iJ = *(*int32)(unsafe.Add(a, _consts[47]))
	bW = iJ
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3887(m, bW, 16873932, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = bW
		k = a7
		l = a8
		n = a9
		o = ba
		p = bb
		q = bc
		r = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, eT, eU, eV, eW, eX, u, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, cF, D, al, cG, E, am, F, G, L, an, N, H int32
	var I, fb, fc, fd, fe, ff, fg, fh, c, fi, fj, cH, Z, v, fk, fl int32
	var cI, cJ, bu, O, P, fm, ao, cK, bv, bw, bx, fn, cL, fo, fp, cM int32
	var aa, fq, cN, fr, by, fs, aF, bz, ft, aG, fu, fv, fw, fx, fy, aH int32
	var fz, fA, fB, fC, w, cO, ab, cP, fD, fE, fF, fG, fH, fI, fJ, bA int32
	var fK, ac, S, fL, fM, cQ, cR, bB, ap, aq, fN, aI, bC, bD, fO, cS int32
	var fP, fQ, cT, fR, cU, bE, fS, cV, cW, bF, aJ, bG, bH, fT, ar, aK int32
	var aL, aM, fU, cX, fV, fW, cY, cZ, c0, c1, c2, fX, fY, fZ, f0, f1 int32
	var f2, aN, f3, f4, f5, c3, c4, f6, bI, f7, f8, c5, f9, bJ, Q, ga int32
	var c6, gb, aO, d, gc, c7, gd, ge, gf, gg, gh, c8, gi, gj, aP, c9 int32
	var gk, gl, gm, gn, gp, gq, gr, da, gs, gt, bK, gu, db, gv, gw, dc int32
	var gx, gy, gz, gA, gB, gC, gD, dd, gE, gF, gG, de, gH, e, gI, gJ int32
	var aQ, gK, df, dg, dh, A, x, di, dj, bL, dk, aR, as, B, ad, gL int32
	var gM, dl, dm, dn, gN, gO, f, aS, aT, gP, bM, gQ, gR, gS, gT, gU int32
	var aU, gV, gW, gX, gY, aV, bN, do, dp, gZ, g0, g1, g2, g3, g4, g5 int32
	var dq, g6, g7, g8, bO, bP, g9, dr, ha, hb, ds, hc, hd, he, hf, hg int32
	var hh, hi, aW, hj, hk, hl, dt, hm, C, hn, du, at, aX, dv, ho, hp int32
	var bQ, hq, hr, hs, ht, hu, bR, hv, hw, hx, au, dw, dx, hy, hz, hA int32
	var hB, hC, hD, hE, dy, hF, dz, hG, aY, aZ, hH, dA, bS, hI, hJ, T int32
	var hK, bT, dB, hL, dC, dD, hM, hN, hO, hP, hQ, hR, bU, hS, hT, hU int32
	var dE, hV, dF, ae, hW, dG, av, a0, dH, hX, hY, bV, hZ, h0, h1, h2 int32
	var h3, bW, h4, h5, h6, aw, dI, dJ, h7, h8, h9, ia, ib, ic, id, dK int32
	var ie, dL, ig, a1, a2, ih, dM, bX, ii, ij, U, ik, bY, dN, il, dO int32
	var dP, im, in, io, ip, iq, ir, bZ, is, it, iu, dQ, iv, dR, af, iw int32
	var dS, ax, a3, dT, ix, iy, b0, iz, iA, iB, iC, iD, b1, iE, iF, iG int32
	var ay, dU, dV, iH, iI, iJ, iK, iL, iM, iN, dW, iO, dX, iP, a4, a5 int32
	var iQ, dY, b2, iR, iS, V, iT, b3, dZ, iU, d0, d1, iV, iW, iX, iY int32
	var iZ, i0, b4, i1, i2, i3, d2, i4, d3, ag, i5, d4, az, J, d5, i6 int32
	var i7, b5, i8, i9, ja, jb, jc, b6, jd, je, jf, aA, d6, d7, jg, jh int32
	var ji, jj, jk, jl, jm, d8, jn, d9, jo, a6, a7, jp, ea, b7, jq, jr int32
	var W, js, b8, eb, jt, ec, ed, ju, jv, jw, jx, jy, jz, b9, jA, jB int32
	var jC, ee, jD, ef, R, jE, a8, jF, jG, jH, X, jI, jJ, eg, jK, a9 int32
	var Y, jL, ca, jM, jN, jO, jP, jQ, cb, jR, jS, jT, aB, eh, ei, jU int32
	var jV, jW, jX, jY, jZ, j0, ej, j1, j2, j3, cc, cd, j4, ek, el, j5 int32
	var j6, em, j7, j8, j9, ka, kb, kc, kd, ce, ke, kf, kg, en, kh, ah int32
	var ki, kj, kk, cf, cg, aC, kl, km, kn, ba, ko, kp, kq, eo, kr, ep int32
	var bb, eq, er, es, et, eu, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var ks, ai, kt, ku, kv, kw, kx, aj, ky, kz, kA, kB, kC, kD, K, ev int32
	var ew, bc, cr, bd, kE, kF, kG, kH, kI, kJ, kK, cs, kL, ct, kM, ex int32
	var ey, be, cu, kN, cv, cw, cx, ez, kO, aD, bf, bg, bh, bi, kP, eA int32
	var kQ, kR, cy, kS, cz, cA, cB, cC, cD, kT, kU, eB, kV, kW, eC, eD int32
	var eE, eF, eG, eH, kX, kY, kZ, k0, k1, k2, ak, k3, k4, k5, k6, eI int32
	var eJ, eK, eL, eM, eN, eO, cE, eP, eQ, eR, eS, k7, bj, aE, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, k8, k9, la, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, lb, lc, ld, le, lf, lg, y, lh int32
	var li, lj int32
	_ = kU
	z = 0
	eT = m.G1
	if eT == 2 {
		goto r
	}
	cF = l0
	D = l1
	al = z
	cG = z
	E = z
	am = z
	F = z
	G = z
	L = z
	an = z
	N = z
	H = z
	I = z
s:
	fb = m.G1
	if fb == 2 {
		goto t
	}
	c = z
u:
	fi = m.G1
	if fi == 0 {
		goto v
	}
	Z = cF
	v = cG
w:
	fk = m.G1
	if fk == 0 {
		goto x
	}
	bu = Z
	O = am
	P = an
y:
	fm = m.G1
	if fm == 0 {
		goto z
	}
	bw = bu
	bx = al
A:
	fn = m.G1
	cL = 0
	if base.B2i32(fn == cL)|base.B2i32(c == cL) != 0 {
		goto B
	}
C:
	fp = m.G1
	if fp == 0 {
		goto D
	}
	cM = bw
	aa = bx
E:
	fq = m.G1
	if fq == 0 {
		goto F
	}
	aF = cM
	bz = D
G:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	bI = aF
I:
	f7 = m.G1
	if f7 == 0 {
		goto J
	}
	bJ = bI
	Q = bz
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aO = bJ
	d = N
M:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	e = L
O:
	gI = m.G1
	if gI == 0 {
		goto P
	}
	aQ = aO
Q:
	gK = m.G1
	if gK == 0 {
		goto R
	}
	dg = aQ
	dh = P
	A = I
S:
	x = dg
	di = Q
	dj = aa
	bL = E
	dk = O
	aR = F
	as = G
	B = dh
	ad = H
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto U
	}
	f = di
	aS = dj
	aT = dk
V:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 3) != 0 {
		goto W
	}
	C = aT
X:
	hn = m.G1
	if hn == 0 {
		goto Y
	}
	at = aS
	aX = bL
Z:
	dv = 1
	ho = m.G1
	if ho|aX == 0 {
		ae = at<<(uint(dv)%32) | dv
		goto aa
	}
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	dF = at
ac:
	ae = dF
aa:
	hW = m.G1
	if hW == 0 {
		goto ad
	}
	av = aX
	a0 = aR
ae:
	dH = 1
	hX = m.G1
	if hX|a0 == 0 {
		af = av<<(uint(dH)%32) | dH
		goto af
	}
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 5) != 0 {
		goto ag
	}
	dR = av
ah:
	af = dR
af:
	iw = m.G1
	if iw == 0 {
		goto ai
	}
	ax = a0
	a3 = as
aj:
	dT = 1
	ix = m.G1
	if ix|a3 == 0 {
		ag = ax<<(uint(dT)%32) | dT
		goto ak
	}
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	d3 = ax
am:
	ag = d3
ak:
	i5 = m.G1
	if i5 == 0 {
		goto an
	}
	az = a3
	J = ad
ao:
	d5 = 1
	i6 = m.G1
	if i6|J == 0 {
		R = az<<(uint(d5)%32) | d5
		goto ap
	}
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(c == 7) != 0 {
		goto aq
	}
	ef = az
ar:
	R = ef
ap:
	jE = m.G1
	if jE == 0 {
		goto as
	}
	a8 = ae
at:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	X = a8
av:
	jI = m.G1
	if jI == 0 {
		goto aw
	}
	a9 = f
	Y = af
ax:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	ah = a9
az:
	ki = m.G1
	if ki == 0 {
		goto aA
	}
	cg = ah
	aC = ag
aB:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
	ba = cg
aD:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 11) != 0 {
		goto aE
	}
	eo = ba
aF:
	kr = m.G1
	if kr == 0 {
		goto aG
	}
	es = x
	et = eo
	eu = B
aH:
	ch = es
	ci = et
	cj = X
	ck = Y
	cl = C
	cm = aC
	cn = R
	co = eu
	cp = J
	cq = A
aI:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c == 12) != 0 {
		goto aJ
	}
aK:
	eI = ch
	eJ = ci
	eK = cj
	eL = ck
	eM = cl
	eN = cm
	eO = cn
	cE = e
	eP = co
	eQ = d
	eR = cp
	eS = cq
aL:
	k7 = m.G1
	if k7 == 0 {
		goto aM
	}
	bj = eI
	aE = eJ
	bk = eK
	bl = eL
	bm = eM
	bn = eN
	bo = eO
	bp = cE
	bq = eP
	br = eQ
	bs = eR
	bt = eS
c:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(c == 13) != 0 {
		goto aN
	}
aO:
	la = m.G1
	if la == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 52
	eX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = eY
	D = fa
	al = eZ
	cG = e0
	E = e1
	am = e2
	F = e3
	G = e4
	L = e6
	an = e5
	N = e7
	H = e9
	I = e8
	goto s
a:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = t
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = r
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 52
	m.StepsLeft = b
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	c = fh
	goto u
v:
	fj = m.G0
	cH = fj - 32
	m.G0 = cH
	Z = base.B2i32(D == 0)
	v = cH
	goto w
x:
	if Z != 0 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	if D&3 != 0 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if fl&31 != 12 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D+16)))
	cJ = cI & -2
	bu = cJ
	O = cJ
	P = cI
	goto y
z:
	ao = bu
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = base.B2i32(ao == 17959996)
	if ao == 17959996 {
		cM = ao
		aa = cK
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if bv != 0 {
		ao = bv
		goto aQ
	}
	bw = bv
	bx = cK
	goto A
B:
	m.StepsLeft = b - 1
	Fn3913(m, O, 17959996)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = bw
		h = D
		i = bx
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = N
		r = H
		s = I
		t = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cN = D + 20
	if P&1 == 0 {
		goto aR
	}
	by = cN
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(by)))
	aF = fs
	bz = by
	goto G
aR:
	fr = *(*int32)(unsafe.Add(a, uint32(cN)))
	by = fr
	goto aS
H:
	aG = 0
	fu = m.G1
	if fu == 2 {
		goto aT
	}
	w = aF
	cO = aG
	ab = aG
	cP = aG
aU:
	fD = m.G1
	if fD == 2 {
		goto aV
	}
	bA = aG
aW:
	fK = m.G1
	if fK == 0 {
		goto aX
	}
	ac = cO
	S = cP
aY:
	fL = m.G1
	if fL == 0 {
		goto aZ
	}
	bB = ac
	ap = ab
	aq = S
a0:
	fN = m.G1
	if fN == 0 {
		goto a1
	}
	bD = bB
a2:
	fO = m.G1
	cS = 0
	if base.B2i32(fO == cS)|base.B2i32(bA == cS) != 0 {
		goto a3
	}
a4:
	fQ = m.G1
	if fQ == 0 {
		goto a5
	}
	cT = bD
a6:
	fR = m.G1
	if fR == 0 {
		goto a7
	}
	cV = w
	cW = cT
a8:
	bF = cV
	aJ = cW
	bG = ap
	bH = aq
e:
	fT = m.G1
	if fT == 0 {
		goto a9
	}
	ar = bF
	aK = aJ
	aL = bG
	aM = bH
d:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(bA == 1) != 0 {
		goto ba
	}
bb:
	fW = m.G1
	if fW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = 1
	f6 = m.G1
	if f6 == c4 {
		g = aF
		h = bz
		i = aa
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = N
		r = H
		s = I
		t = c4
		goto a
	}
	bI = c3
	goto I
aT:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(aH)))
	fA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	w = fz
	cO = fA
	ab = fC
	cP = fB
	goto aU
g:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = c2
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cY
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	c3 = 0
	goto f
aV:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	bA = fJ
	goto aW
aX:
	ac = 0
	S = base.B2i32(w == 2)
	goto aY
aZ:
	if S != 0 {
		bF = w
		aJ = ac
		bG = ab
		bH = S
		goto e
	}
	if w == 0 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	if w&3 != 0 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(w)))
	if fM&31 != 12 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cR = cQ & -2
	bB = cR
	ap = cQ
	aq = cR
	goto a0
a1:
	aI = bB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 18072204 {
		cT = aI
		goto a6
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aI+52)))
	if bC != 0 {
		aI = bC
		goto bd
	}
	bD = bC
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3913(m, aq, 18072204)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cY = w
		cZ = bD
		c0 = ap
		c1 = aq
		c2 = 0
		goto g
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	cU = w + 20
	bE = ap & 1
	if bE != 0 {
		bF = bE
		aJ = cU
		bG = ap
		bH = aq
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = bE
	cW = fS
	goto a8
a9:
	c3 = aJ
	goto f
ba:
	m.StepsLeft = b - 1
	Fn3914(m, ar, 16913965)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fV = m.G1
	if fV == cX {
		cY = ar
		cZ = aK
		c0 = aL
		c1 = aM
		c2 = cX
		goto g
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	c5 = f8 + 12
	f9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bJ = c5
	Q = f9
	goto K
L:
	if Q != 0 {
		c6 = Q + 8
		gb = *(*int32)(unsafe.Add(a, uint32(c6)))
		aO = gb
		d = c6
		goto M
	}
	eI = bJ
	eJ = Q
	eK = aa
	eL = E
	eM = O
	eN = F
	eO = G
	cE = 2
	eP = P
	eQ = N
	eR = H
	eS = I
	goto aL
N:
	c7 = 0
	gd = m.G1
	if gd == 2 {
		goto be
	}
	aP = aO
	c9 = c7
bf:
	gk = m.G1
	if gk == 2 {
		goto bg
	}
	da = c7
bh:
	gs = m.G1
	if gs == 0 {
		goto bi
	}
	bK = c9
bj:
	gu = m.G1
	db = 0
	if base.B2i32(gu == db)|base.B2i32(da == db) != 0 {
		goto bk
	}
	dc = aP
bl:
	gx = m.G1
	if gx == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gH = m.G1
	if gH == 1 {
		g = aO
		h = Q
		i = aa
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = d
		r = H
		s = I
		t = 2
		goto a
	}
	e = de
	goto O
be:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	gj = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aP = gi
	c9 = gj
	goto bf
bn:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aP
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bK
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	de = 0
	goto h
bg:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	da = gr
	goto bh
bi:
	gt = *(*int32)(unsafe.Add(a, _consts[13]))
	bK = gt
	goto bj
bk:
	m.StepsLeft = b - 1
	gv = Fn2958(m, bK, aP)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bn
	}
	dc = gv
	goto bl
bm:
	de = dc
	goto h
P:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(gJ <= 0)
	goto Q
R:
	if aQ != 0 {
		ch = aQ
		ci = Q
		cj = aa
		ck = E
		cl = O
		cm = F
		cn = G
		co = P
		cp = H
		cq = I
		goto aI
	}
	df = 0
	dg = df
	dh = df
	A = Q + 4
	goto S
U:
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	dl = *(*int32)(unsafe.Add(a, uint32(gM+x)))
	dm = 8
	dn = *(*int32)(unsafe.Add(a, uint32(dl+dm)))
	gN = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	gO = *(*int32)(unsafe.Add(a, uint32(dn+dm)))
	f = dl
	aS = gN
	aT = gO
	goto V
W:
	bM = 0
	gQ = m.G1
	if gQ == 2 {
		goto bo
	}
	aV = aS
	bN = aT
	do = bM
	dp = bM
bp:
	gZ = m.G1
	if gZ == 2 {
		goto bq
	}
	dq = bM
br:
	g6 = m.G1
	if g6 == 0 {
		goto bs
	}
	bO = do
	bP = dp
bt:
	g9 = m.G1
	dr = 0
	if base.B2i32(g9 == dr)|base.B2i32(dq == dr) != 0 {
		goto bu
	}
	ds = aV
bv:
	hc = m.G1
	if hc == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hm = m.G1
	if hm == 1 {
		g = x
		h = f
		i = aS
		j = bL
		k = aT
		l = aR
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 3
		goto a
	}
	C = dt
	goto X
bo:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 16
	gU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	gW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = gV
	bN = gW
	do = gY
	dp = gX
	goto bp
bx:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bO
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	dt = 0
	goto i
bq:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dq = g5
	goto br
bs:
	g7 = *(*int32)(unsafe.Add(a, _consts[48]))
	g8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = g8
	bP = g7
	goto bt
bu:
	m.StepsLeft = b - 1
	ha = Fn7417(m, bO, aV, bN, bP)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto bx
	}
	ds = ha
	goto bv
bw:
	dt = ds
	goto i
Y:
	du = *(*int32)(unsafe.Add(a, uint32(f+12)))
	at = du
	aX = base.B2i32(du+1073741824 < 0)
	goto Z
ab:
	bQ = 0
	hq = m.G1
	if hq == 2 {
		goto by
	}
	au = at
	dw = bQ
	dx = bQ
bz:
	hy = m.G1
	if hy == 2 {
		goto bA
	}
	dy = bQ
bB:
	hF = m.G1
	if hF == 0 {
		goto bC
	}
	aY = dw
	aZ = dx
bD:
	hH = m.G1
	dA = 0
	if base.B2i32(hH == dA)|base.B2i32(dy == dA) != 0 {
		goto bE
	}
	T = aY
bF:
	hK = m.G1
	if hK == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hV = m.G1
	if hV == 1 {
		g = x
		h = f
		i = at
		j = aX
		k = C
		l = aR
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 4
		goto a
	}
	dF = dE
	goto ac
by:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bR)))
	hw = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	au = hv
	dw = hw
	dx = hx
	goto bz
bH:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aZ
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	dE = 0
	goto j
bA:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dy = hE
	goto bB
bC:
	dz = au >> 31
	hG = *(*int32)(unsafe.Add(a, _consts[49]))
	aY = hG
	aZ = dz ^ au - dz
	goto bD
bE:
	bS = 1
	m.StepsLeft = b - 1
	hI = Fn3147(m, aY, bS, bS)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == bS {
		goto bH
	}
	T = hI
	goto bF
bG:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT&16384 != 0 {
		goto bI
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = aZ
	dC = bT
	dD = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = dD
	if au < 0 {
		goto bK
	}
bL:
	dE = T
	goto j
bI:
	dB = bT&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	dC = dB
	dD = aZ
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(T))) = dC & -8193
	goto bL
ad:
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = dG
	a0 = base.B2i32(dG+1073741824 < 0)
	goto ae
ag:
	bV = 0
	hZ = m.G1
	if hZ == 2 {
		goto bM
	}
	aw = av
	dI = bV
	dJ = bV
bN:
	h7 = m.G1
	if h7 == 2 {
		goto bO
	}
	dK = bV
bP:
	ie = m.G1
	if ie == 0 {
		goto bQ
	}
	a1 = dI
	a2 = dJ
bR:
	ih = m.G1
	dM = 0
	if base.B2i32(ih == dM)|base.B2i32(dK == dM) != 0 {
		goto bS
	}
	U = a1
bT:
	ik = m.G1
	if ik == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iv = m.G1
	if iv == 1 {
		g = x
		h = f
		i = ae
		j = av
		k = C
		l = a0
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 5
		goto a
	}
	dR = dQ
	goto ah
bM:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aw = h4
	dI = h5
	dJ = h6
	goto bN
bV:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = a2
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 12
	dQ = 0
	goto k
bO:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dK = id
	goto bP
bQ:
	dL = aw >> 31
	ig = *(*int32)(unsafe.Add(a, _consts[49]))
	a1 = ig
	a2 = dL ^ aw - dL
	goto bR
bS:
	bX = 1
	m.StepsLeft = b - 1
	ii = Fn3147(m, a1, bX, bX)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == bX {
		goto bV
	}
	U = ii
	goto bT
bU:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if bY&16384 != 0 {
		goto bW
	}
	il = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(il))) = a2
	dO = bY
	dP = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dP
	if aw < 0 {
		goto bY
	}
bZ:
	dQ = U
	goto k
bW:
	dN = bY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dN
	dO = dN
	dP = a2
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(U))) = dO & -8193
	goto bZ
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ax = dS
	a3 = base.B2i32(dS+1073741824 < 0)
	goto aj
al:
	b0 = 0
	iz = m.G1
	if iz == 2 {
		goto b0
	}
	ay = ax
	dU = b0
	dV = b0
b1:
	iH = m.G1
	if iH == 2 {
		goto b2
	}
	dW = b0
b3:
	iO = m.G1
	if iO == 0 {
		goto b4
	}
	a4 = dU
	a5 = dV
b5:
	iQ = m.G1
	dY = 0
	if base.B2i32(iQ == dY)|base.B2i32(dW == dY) != 0 {
		goto b6
	}
	V = a4
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i4 = m.G1
	if i4 == 1 {
		g = x
		h = f
		i = ae
		j = af
		k = C
		l = ax
		n = a3
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 6
		goto a
	}
	d3 = d2
	goto am
b0:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b1)))
	iF = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ay = iE
	dU = iF
	dV = iG
	goto b1
b9:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = a5
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	d2 = 0
	goto l
b2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dW = iN
	goto b3
b4:
	dX = ay >> 31
	iP = *(*int32)(unsafe.Add(a, _consts[49]))
	a4 = iP
	a5 = dX ^ ay - dX
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	iR = Fn3147(m, a4, b2, b2)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == b2 {
		goto b9
	}
	V = iR
	goto b7
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b3&16384 != 0 {
		goto ca
	}
	iU = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = a5
	d0 = b3
	d1 = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = d1
	if ay < 0 {
		goto cc
	}
cd:
	d2 = V
	goto l
ca:
	dZ = b3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	d0 = dZ
	d1 = a5
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(V))) = d0 & -8193
	goto cd
an:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	az = d4
	J = base.B2i32(d4+1073741824 < 0)
	goto ao
aq:
	b5 = 0
	i8 = m.G1
	if i8 == 2 {
		goto ce
	}
	aA = az
	d6 = b5
	d7 = b5
cf:
	jg = m.G1
	if jg == 2 {
		goto cg
	}
	d8 = b5
ch:
	jn = m.G1
	if jn == 0 {
		goto ci
	}
	a6 = d6
	a7 = d7
cj:
	jp = m.G1
	ea = 0
	if base.B2i32(jp == ea)|base.B2i32(d8 == ea) != 0 {
		goto ck
	}
	W = a6
cl:
	js = m.G1
	if js == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jD = m.G1
	if jD == 1 {
		g = x
		h = f
		i = ae
		j = af
		k = C
		l = ag
		n = az
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 7
		goto a
	}
	ef = ee
	goto ar
ce:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 12
	jc = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(b6)))
	je = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aA = jd
	d6 = je
	d7 = jf
	goto cf
cn:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a7
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 12
	ee = 0
	goto m
cg:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	d8 = jm
	goto ch
ci:
	d9 = aA >> 31
	jo = *(*int32)(unsafe.Add(a, _consts[49]))
	a6 = jo
	a7 = d9 ^ aA - d9
	goto cj
ck:
	b7 = 1
	m.StepsLeft = b - 1
	jq = Fn3147(m, a6, b7, b7)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == b7 {
		goto cn
	}
	W = jq
	goto cl
cm:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b8&16384 != 0 {
		goto co
	}
	jt = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = a7
	ec = b8
	ed = 1
cp:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = ed
	if aA < 0 {
		goto cq
	}
cr:
	ee = W
	goto m
co:
	eb = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	ec = eb
	ed = a7
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(W))) = ec & -8193
	goto cr
as:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ae
	a8 = v + 16
	goto at
au:
	m.StepsLeft = b - 1
	jG = Fn2960(m, 4, a8)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		g = x
		h = f
		i = a8
		j = af
		k = C
		l = ag
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 8
		goto a
	}
	X = jG
	goto av
aw:
	jJ = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = 1
	jK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a9 = jK
	Y = jJ<<(uint(eg)%32) | eg
	goto ax
ay:
	ca = 0
	jM = m.G1
	if jM == 2 {
		goto cs
	}
	aB = a9
	eh = ca
	ei = ca
ct:
	jU = m.G1
	if jU == 2 {
		goto cu
	}
	ej = ca
cv:
	j1 = m.G1
	if j1 == 0 {
		goto cw
	}
	cc = eh
	cd = ei
cx:
	j4 = m.G1
	ek = 0
	if base.B2i32(j4 == ek)|base.B2i32(ej == ek) != 0 {
		goto cy
	}
	em = aB
cz:
	j7 = m.G1
	if j7 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kh = m.G1
	if kh == 1 {
		g = x
		h = a9
		i = X
		j = Y
		k = C
		l = ag
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 9
		goto a
	}
	ah = en
	goto az
cs:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 12
	jQ = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	jS = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aB = jR
	eh = jT
	ei = jS
	goto ct
cB:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = el
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aB
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cc
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 12
	en = 0
	goto n
cu:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ej = j0
	goto cv
cw:
	m.StepsLeft = b - 1
	j2 = Fn9743(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = *(*int32)(unsafe.Add(a, _consts[14]))
	cc = j2
	cd = j3
	goto cx
cy:
	el = 0
	m.StepsLeft = b - 1
	j5 = Fn7828(m, aB, cc, cd, el)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto cB
	}
	em = j5
	goto cz
cA:
	en = em
	goto n
aA:
	kj = base.B2i32(ah&1 == 0)
	if ah&1 == 0 {
		goto cC
	}
	cf = ah<<8 | 14
cD:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	cg = cf
	aC = kj
	goto aB
cC:
	m.StepsLeft = b - 1
	kk = Fn7835(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = kk
	goto cD
aC:
	m.StepsLeft = b - 1
	km = Fn2960(m, 4, v)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		g = x
		h = cg
		i = X
		j = Y
		k = C
		l = aC
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 10
		goto a
	}
	ba = km
	goto aD
aE:
	m.StepsLeft = b - 1
	kp = Fn2972(m, e, ba)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = x
		h = ba
		i = X
		j = Y
		k = C
		l = aC
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 11
		goto a
	}
	eo = kp
	goto aF
aG:
	ep = x + 4
	bb = B + 1
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	er = base.B2i32(bb < eq)
	if bb < eq {
		x = ep
		di = er
		dj = X
		bL = Y
		dk = C
		aR = aC
		as = R
		B = bb
		ad = J
		goto T
	}
	es = ep
	et = er
	eu = bb
	goto aH
aJ:
	ai = 0
	kt = m.G1
	if kt == 2 {
		goto cE
	}
	K = e
	ev = ai
	ew = ai
	bc = ai
	cr = ai
	bd = ai
cF:
	kE = m.G1
	if kE == 2 {
		goto cG
	}
	cs = ai
cH:
	kL = m.G1
	if kL != 0 {
		goto cI
	}
	ct = base.B2i32(K == 0)
cJ:
	kM = m.G1
	if kM == 0 {
		goto cK
	}
	be = ct
	cu = ew
cL:
	kN = m.G1
	if kN == 0 {
		goto cM
	}
	aD = be
	bf = cu
	bg = bc
	bh = cr
	bi = bd
cN:
	kP = m.G1
	eA = 0
	if base.B2i32(kP == eA)|base.B2i32(cs == eA) != 0 {
		goto cO
	}
	cy = bf
cP:
	kS = m.G1
	if kS == 0 {
		goto cQ
	}
cR:
	cz = aD
	cA = cy
	cB = bg
	cC = bh
	cD = bi
o:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(cs == 1) != 0 {
		goto cS
	}
b:
	kW = m.G1
	if kW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k6 = m.G1
	if k6 == 1 {
		g = ch
		h = ci
		i = cj
		j = ck
		k = cl
		l = cm
		n = cn
		o = e
		p = co
		q = d
		r = cp
		s = cq
		t = 12
		goto a
	}
	goto aK
cE:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 24
	kx = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	kz = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	K = ky
	ev = kz
	ew = kD
	bc = kA
	cr = kB
	bd = kC
	goto cF
q:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = eH
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = eG
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 24
	goto p
cG:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	cs = kK
	goto cH
cI:
	ct = ev
	goto cJ
cK:
	if ct != 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	ey = ex & 2048
	if ey != 0 {
		goto b
	}
	be = ex & 16789504
	cu = ey
	goto cL
cM:
	if be != 0 {
		cz = be
		cA = cu
		cB = bc
		cC = cr
		cD = bd
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cw = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx <= cv {
		cz = cv
		cA = cx
		cB = bc
		cC = cw
		cD = bd
		goto o
	}
	ez = K + 20
	kO = *(*int32)(unsafe.Add(a, uint32(ez)))
	aD = cv
	bf = cx
	bg = kO
	bh = cw
	bi = ez
	goto cN
cO:
	m.StepsLeft = b - 1
	kQ = Fn4504(m, bg, aD, 4, bf)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		eC = aD
		eD = bf
		eE = bg
		eF = bh
		eG = bi
		eH = 0
		goto q
	}
	cy = kQ
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(bh))) = aD
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy
	goto cR
cS:
	m.StepsLeft = b - 1
	kU = Fn5968(m, K)
	a = m.M
	b = m.StepsLeft
	eB = 1
	kV = m.G1
	if kV == eB {
		eC = cz
		eD = cA
		eE = cB
		eF = cC
		eG = cD
		eH = eB
		goto q
	}
	goto b
aM:
	m.G0 = v + 32
	m.StepsLeft = b
	return cE
aN:
	m.StepsLeft = b - 1
	Fn3914(m, aE, 16883635)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		g = bj
		h = aE
		i = bk
		j = bl
		k = bm
		l = bn
		n = bo
		o = bp
		p = bq
		q = br
		r = bs
		s = bt
		t = 13
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c6, c7, c8, c9, da, E, db, dc, dd, de, df, dg, n, bT, bU int32
	var R, t, bV, dh, di, dj, dk, dl, dm, dn, d, do, dp, bW, bX, aj int32
	var ak, z, dq, bY, s, dr, bZ, aY, aZ, al, l, am, ds, b0, a0, dt int32
	var b1, du, dv, an, b2, p, S, ao, dw, dx, ap, dy, dz, b3, dA, aq int32
	var dB, dC, dD, A, c, dE, T, dF, b4, dG, dH, dI, ar, dJ, dK, b5 int32
	var dL, b6, b7, b8, r, dM, a1, a2, a3, B, dN, dO, dP, F, dQ, dR int32
	var as, b9, dS, dT, ca, a4, cb, dU, dV, at, U, dW, V, dX, dY, dZ int32
	var d0, d1, G, d2, d3, d4, d5, d6, d7, au, av, aw, cc, a5, cd, d8 int32
	var d9, ea, eb, ec, ed, ee, a6, ef, eg, ce, ax, ay, eh, cf, ei, ej int32
	var W, ek, el, cg, ch, em, en, ci, eo, az, ep, cj, eq, ck, er, cl int32
	var es, cm, a7, et, cn, co, eu, ev, ew, ex, ey, ez, H, eA, eB, eC int32
	var cp, eD, a8, eE, e, a9, q, o, eF, I, eG, ba, aA, eH, cq, eI int32
	var eJ, eK, bb, eL, aB, eM, cr, eN, eO, eP, eQ, eR, bc, eS, eT, eU int32
	var aC, bd, aD, eV, eW, eX, eY, eZ, e0, e1, be, e2, cs, e3, e4, e5 int32
	var ct, e6, e7, cu, e8, e9, fa, fb, fc, fd, bf, fe, ff, fg, cv, fh int32
	var cw, bg, J, fi, fj, fk, K, fl, fm, aE, cx, fn, fo, cy, bh, cz int32
	var fp, fq, aF, aG, fr, X, fs, ft, fu, fv, fw, L, fx, fy, fz, fA int32
	var fB, fC, aH, aI, aJ, cA, bi, cB, fD, fE, fF, fG, fH, fI, fJ, bj int32
	var fK, fL, cC, aK, aL, fM, cD, fN, fO, Y, fP, fQ, cE, cF, fR, fS int32
	var cG, fT, aM, fU, cH, fV, cI, fW, cJ, fX, cK, bk, fY, cL, cM, fZ int32
	var f0, f1, f2, f3, f4, N, f5, f6, f7, cN, f8, cO, f9, u, v, w int32
	var x, y, ga, cP, bl, bm, bn, bo, gb, gc, aN, gd, ge, gf, Z, aa int32
	var O, ab, ac, gg, gh, gi, cQ, bp, bq, br, bs, gj, gk, aO, gl, gm int32
	var gn, cR, bt, bu, bv, aP, gp, gq, aQ, gr, gs, gt, gu, gv, gw, bw int32
	var gx, gy, gz, aR, bx, by, gA, gB, gC, gD, gE, gF, gG, bz, gH, cS int32
	var gI, gJ, bA, gK, cT, gL, gM, cU, cV, gN, gO, gP, gQ, gR, gS, bB int32
	var gT, gU, gV, gW, gX, bC, aS, bD, bE, bF, gY, bG, gZ, g0, g1, g2 int32
	var g3, bH, g4, g5, g6, C, cW, cX, g7, g8, g9, ha, hb, hc, hd, aT int32
	var he, hf, hg, aU, ad, hh, cY, hi, hj, ae, hk, aV, hl, hm, hn, aW int32
	var ho, hp, cZ, hq, bI, hr, hs, ht, bJ, bK, bL, bM, hu, hv, hw, hx int32
	var hy, hz, bN, hA, hB, hC, hD, hE, c0, bO, bP, bQ, bR, hF, hG, aX int32
	var hH, hI, hJ, P, af, ag, ah, ai, hK, hL, hM, c1, c2, c3, c4, c5 int32
	var hN, hO, bS, hP, hQ, hR, f, g, h, i, j, k, hS, hT, hU, hV int32
	var hW, hX, Q, hY, hZ, h0 int32
	_, _ = e5, hp
	D = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	n = l0
	bT = D
	bU = D
	R = D
	t = D
	bV = D
q:
	dh = m.G1
	if dh == 2 {
		goto r
	}
	d = D
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	aj = bT
	ak = bU
	z = bV
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	al = aj
	l = ak
	am = R
w:
	ds = m.G1
	if al != 0 {
		goto x
	}
	b0 = 1
y:
	a0 = 0
	dt = m.G1
	if base.B2i32(dt == a0)|base.B2i32(d == a0) != 0 {
		goto z
	}
	b1 = a0
A:
	if b1 != 0 {
		goto B
	}
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	p = al
	S = am
	ao = t
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	ap = ao
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	aq = S
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	A = aq
	c = ap
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	T = n
M:
	dF = m.G1
	if T != 0 {
		goto N
	}
	b4 = 1
O:
	if b4 != 0 {
		goto P
	}
	b8 = T
	r = A
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	a3 = b8
	B = p
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	F = l
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	at = a3
	U = F
W:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	a8 = at
Y:
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	e = a8
	a9 = B
	q = U
	o = r
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	I = a9
ac:
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	aA = I
ae:
	eH = m.G1
	if aA != 0 {
		goto af
	}
	cq = 1
ag:
	if cq != 0 {
		goto ah
	}
ai:
	eK = m.G1
	if eK == 0 {
		goto aj
	}
	aB = aA
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	cw = e
am:
	bg = cw
	J = aB
an:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	K = q
ap:
	fl = m.G1
	if fl == 0 {
		goto aq
	}
	aF = bg
	aG = K
ar:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	cO = aF
at:
	f9 = m.G1
	if f9 == 0 {
		goto au
	}
av:
	u = cO
	v = J
	w = aG
	x = o
	y = c
b:
	ga = m.G1
	if ga == 0 {
		goto aw
	}
	cP = u
	bl = v
	bm = w
	bn = x
	bo = y
ax:
	gb = m.G1
	if gb == 0 {
		goto ay
	}
	aN = cP
az:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
aB:
	gf = m.G1
	if gf == 0 {
		goto aC
	}
	Z = aN
	aa = bl
	O = bm
	ab = bn
	ac = bo
c:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gi = m.G1
	if gi == 0 {
		goto aF
	}
	cQ = Z
	bp = aa
	bq = O
	br = ab
	bs = ac
aG:
	gj = m.G1
	if gj == 0 {
		goto aH
	}
	aO = cQ
aI:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	gn = m.G1
	if gn == 0 {
		goto aL
	}
	cR = aO
	bt = bp
	bu = bq
	bv = br
	aP = bs
aM:
	gp = m.G1
	if gp == 0 {
		goto aN
	}
	aQ = cR
aO:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 12) != 0 {
		goto aP
	}
aQ:
	gX = m.G1
	if gX == 0 {
		goto aR
	}
	bC = aQ
	aS = bt
	bD = bu
	bE = bv
	bF = aP
aS:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	hE = m.G1
	if hE == 0 {
		goto aV
	}
	c0 = bC
	bO = aS
	bP = bD
	bQ = bE
	bR = bF
aW:
	hF = m.G1
	if hF == 0 {
		goto aX
	}
	aX = c0
aY:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
a0:
	hJ = m.G1
	if hJ == 0 {
		goto a1
	}
	P = aX
	af = bO
	ag = bP
	ah = bQ
	ai = bR
d:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
a3:
	hM = m.G1
	if hM == 0 {
		goto a4
	}
	c1 = P
	c2 = af
	c3 = ag
	c4 = ah
	c5 = ai
a5:
	hN = m.G1
	if hN == 0 {
		goto a6
	}
	bS = c1
a7:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 16) != 0 {
		goto a8
	}
a9:
	hR = m.G1
	if hR == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 24
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	n = db
	bT = dc
	bU = dg
	R = dd
	t = de
	bV = df
	goto q
a:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = k
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = z
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	m.StepsLeft = b
	return 0
r:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	d = dn
	goto s
t:
	dp = m.G0
	bW = dp - 144
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aj = base.B2i32(bX == 0)
	ak = bX
	z = bW
	goto u
v:
	if aj != 0 {
		cP = n
		bl = aj
		bm = ak
		bn = R
		bo = t
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ak - -64)))
	if bY != 0 {
		goto bb
	}
	s = n
bc:
	dr = base.B2i32(s == 0)
	if s == 0 {
		Z = n
		aa = dr
		O = s
		ab = R
		ac = t
		goto c
	}
	bZ = s & 3
	if bZ != 0 {
		Z = n
		aa = bZ
		O = s
		ab = R
		ac = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = aY & 2048
	if aZ != 0 {
		Z = n
		aa = aY
		O = s
		ab = aZ
		ac = t
		goto c
	}
	al = base.B2i32(aY&16415 != 16389)
	l = s
	am = aZ
	goto w
bb:
	s = bY
	goto bc
x:
	b0 = ds
	goto y
z:
	b1 = b0
	goto A
B:
	m.StepsLeft = b - 1
	Fn7454(m, l)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = n
		g = al
		h = l
		i = am
		j = t
		k = 0
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if an == 0 {
		cQ = n
		bp = an
		bq = l
		br = am
		bs = t
		goto aG
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	p = an
	S = b2
	ao = base.B2i32(b2 < 0)
	goto E
F:
	if ao != 0 {
		u = n
		v = p
		w = l
		x = S
		y = ao
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ap = dx
	goto G
H:
	m.StepsLeft = b - 1
	dz = Fn9579(m, S, z)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dA = m.G1
	if dA == b3 {
		f = n
		g = p
		h = l
		i = S
		j = ap
		k = b3
		goto a
	}
	aq = dz
	goto I
J:
	if aq < 0 {
		cR = n
		bt = p
		bu = l
		bv = aq
		aP = ap
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	A = dD
	c = base.B2i32(dC&61440 != 49152)
	goto K
L:
	if c != 0 {
		e = n
		a9 = p
		q = l
		o = A
		goto aa
	}
	T = base.B2i32(A&2 == 0)
	goto M
N:
	b4 = dF
	goto O
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 2) != 0 {
		goto bd
	}
	ar = T
be:
	dJ = m.G1
	if dJ != 0 {
		goto bf
	}
	dK = base.B2i32(ar < 0)
	if ar < 0 {
		bC = dK
		aS = p
		bD = l
		bE = A
		bF = c
		goto aS
	}
	b5 = p + 12
	dL = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = b5
	b7 = dL
bg:
	b8 = b6
	r = b7
	goto Q
bd:
	m.StepsLeft = b - 1
	dH = Fn4909(m, p)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		f = T
		g = p
		h = l
		i = A
		j = c
		k = 2
		goto a
	}
	ar = dH
	goto be
bf:
	b6 = ar
	b7 = A
	goto bg
R:
	a1 = r & -3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = a1
	a2 = r & 1
	if a2 != 0 {
		u = a2
		v = a1
		w = l
		x = r
		y = c
		goto b
	}
	a3 = a2
	B = a1
	goto S
T:
	m.StepsLeft = b - 1
	dO = Fn4949(m, l)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = a3
		g = B
		h = l
		i = r
		j = c
		k = 3
		goto a
	}
	F = dO
	goto U
V:
	dR = base.B2i32(F == 0)
	if F == 0 {
		u = dR
		v = B
		w = F
		x = r
		y = c
		goto b
	}
	as = F + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = base.B2i32(b9 == 0)
	if b9 == 0 {
		u = dS
		v = B
		w = as
		x = r
		y = c
		goto b
	}
	dT = m.G0
	ca = 16
	a4 = dT - ca
	m.G0 = a4
	cb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cb
	dU = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	*(*int32)(unsafe.Add(a, uint32(dU+144))) = 2
	m.G0 = a4 + ca
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	at = dV
	U = as
	goto W
X:
	V = 0
	dX = m.G1
	if dX == 2 {
		goto bh
	}
	au = at
	av = z
	aw = V
	cc = V
	a5 = V
	cd = V
bi:
	d8 = m.G1
	if d8 == 2 {
		goto bj
	}
	a6 = V
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	ax = cc
	ay = cd
bm:
	eh = m.G1
	cf = 0
	if base.B2i32(eh == cf)|base.B2i32(a6 == cf) != 0 {
		goto bn
	}
	W = aw
bo:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto bp
	}
	cg = base.B2i32(W == 2)
bq:
	if cg != 0 {
		goto br
	}
	ch = 1
bs:
	if ch == 0 {
		a7 = ax
		goto f
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(a6 == 1) != 0 {
		goto bt
	}
	az = a5
bu:
	ep = m.G1
	if ep == 0 {
		goto bv
	}
	cm = ax
bw:
	a7 = cm
f:
	et = m.G1
	if et == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eD = m.G1
	if eD == 1 {
		f = at
		g = B
		h = U
		i = r
		j = c
		k = 4
		goto a
	}
	a8 = cp
	goto Y
bh:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = d2
	av = d7
	aw = d3
	cc = d4
	a5 = d6
	cd = d5
	goto bi
h:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = co
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a5
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 24
	cp = 0
	goto g
bj:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a6 = ee
	goto bk
bl:
	eg = m.G0
	ce = eg - 16
	m.G0 = ce
	ax = 0
	ay = ce
	goto bm
bn:
	m.StepsLeft = b - 1
	ei = Fn6425(m, au, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cn = aw
		co = 0
		goto h
	}
	W = ei
	goto bo
bp:
	cg = au
	goto bq
br:
	ch = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	en = Fn3915(m, W, 18066044)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eo = m.G1
	if eo == ci {
		cn = W
		co = ci
		goto h
	}
	az = en
	goto bu
bv:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	if av != 0 {
		goto by
	}
bz:
	ck = -1
	if cj == ck {
		goto bA
	}
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cl
	es = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	*(*int32)(unsafe.Add(a, uint32(es+144))) = W
	cm = cj
	goto bw
by:
	eq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	goto bz
bA:
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	*(*int32)(unsafe.Add(a, _consts[17])) = er
	a7 = ck
	goto f
bx:
	m.G0 = ay + 16
	cp = a7
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	u = a8
	v = B
	w = U
	x = r
	y = c
	goto b
ab:
	if o&33 == 1 {
		c0 = e
		bO = a9
		bP = q
		bQ = o
		bR = c
		goto aW
	}
	I = base.B2i32(e == q)
	goto ac
ad:
	if I != 0 {
		bg = e
		J = I
		goto an
	}
	if e == 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	if e&3 != 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba&2048 != 0 {
		P = e
		af = ba
		ag = q
		ah = o
		ai = c
		goto d
	}
	aA = base.B2i32(ba&16415 != 16389)
	goto ae
af:
	cq = eH
	goto ag
ah:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 5) != 0 {
		goto bB
	}
bC:
	goto ai
bB:
	m.StepsLeft = b - 1
	Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		f = e
		g = aA
		h = q
		i = o
		j = c
		k = 5
		goto a
	}
	goto bC
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bb == 0 {
		c1 = e
		c2 = bb
		c3 = q
		c4 = o
		c5 = c
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb - -64))) = 0
	eL = *(*int32)(unsafe.Add(a, _consts[51]))
	aB = eL
	goto ak
al:
	cr = 2
	eN = m.G1
	if eN == cr {
		goto bD
	}
	aC = e
	bd = aB
	aD = cr
bE:
	eV = m.G1
	if eV == 2 {
		goto bF
	}
	be = 0
bG:
	e2 = m.G1
	cs = 0
	if base.B2i32(e2 == cs)|base.B2i32(be == cs) != 0 {
		goto bH
	}
bI:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(be == 1) != 0 {
		goto bJ
	}
bK:
	e7 = m.G1
	if e7 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fh = m.G1
	if fh == 1 {
		f = e
		g = aB
		h = q
		i = o
		j = c
		k = 6
		goto a
	}
	cw = cv
	goto am
bD:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bc)))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aC = eS
	bd = eT
	aD = eU
	goto bE
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cu
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aC
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aD
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	cv = 0
	goto i
bF:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	be = e1
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn8389(m, aC)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cu = 0
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	e5 = Fn8392(m, aC, bd, aD)
	a = m.M
	b = m.StepsLeft
	ct = 1
	e6 = m.G1
	if e6 == ct {
		cu = ct
		goto j
	}
	goto bK
bL:
	cv = aD
	goto i
ao:
	m.StepsLeft = b - 1
	fj = Fn4949(m, q)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		f = bg
		g = J
		h = q
		i = o
		j = c
		k = 7
		goto a
	}
	K = fj
	goto ap
aq:
	fm = base.B2i32(K == 0)
	if K == 0 {
		u = fm
		v = J
		w = K
		x = o
		y = c
		goto b
	}
	aE = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(aE)))
	fn = base.B2i32(cx == 0)
	if cx == 0 {
		u = fn
		v = J
		w = aE
		x = o
		y = c
		goto b
	}
	fo = m.G0
	cy = 16
	bh = fo - cy
	m.G0 = bh
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cz
	fp = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	*(*int32)(unsafe.Add(a, uint32(fp+144))) = 2
	m.G0 = bh + cy
	fq = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = fq
	aG = aE
	goto ar
as:
	X = 0
	fs = m.G1
	if fs == 2 {
		goto bM
	}
	aH = aF
	aI = z
	aJ = X
	cA = X
	bi = X
	cB = X
bN:
	fD = m.G1
	if fD == 2 {
		goto bO
	}
	bj = X
bP:
	fK = m.G1
	if fK == 0 {
		goto bQ
	}
	aK = cA
	aL = cB
bR:
	fM = m.G1
	cD = 0
	if base.B2i32(fM == cD)|base.B2i32(bj == cD) != 0 {
		goto bS
	}
	Y = aJ
bT:
	fP = m.G1
	fQ = m.G1
	if fQ != 0 {
		goto bU
	}
	cE = base.B2i32(Y == 2)
bV:
	if cE != 0 {
		goto bW
	}
	cF = 1
bX:
	if cF == 0 {
		bk = aK
		goto k
	}
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bj == 1) != 0 {
		goto bY
	}
	aM = bi
bZ:
	fU = m.G1
	if fU == 0 {
		goto b0
	}
	cK = aK
b1:
	bk = cK
k:
	fY = m.G1
	if fY == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f8 = m.G1
	if f8 == 1 {
		f = aF
		g = J
		h = aG
		i = o
		j = c
		k = 8
		goto a
	}
	cO = cN
	goto at
bM:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 24
	fw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	fy = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = fx
	aI = fC
	aJ = fy
	cA = fz
	bi = fB
	cB = fA
	goto bN
m:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cM
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bi
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	cN = 0
	goto l
bO:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	bj = fJ
	goto bP
bQ:
	fL = m.G0
	cC = fL - 16
	m.G0 = cC
	aK = 0
	aL = cC
	goto bR
bS:
	m.StepsLeft = b - 1
	fN = Fn6425(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		cL = aJ
		cM = 0
		goto m
	}
	Y = fN
	goto bT
bU:
	cE = aH
	goto bV
bW:
	cF = fP
	goto bX
bY:
	m.StepsLeft = b - 1
	fS = Fn3915(m, Y, 18066044)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fT = m.G1
	if fT == cG {
		cL = Y
		cM = cG
		goto m
	}
	aM = fS
	goto bZ
b0:
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aI != 0 {
		goto b3
	}
b4:
	cI = -1
	if cH == cI {
		goto b5
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cJ
	fX = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	*(*int32)(unsafe.Add(a, uint32(fX+144))) = Y
	cK = cH
	goto b1
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fV
	goto b4
b5:
	fW = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	*(*int32)(unsafe.Add(a, _consts[17])) = fW
	bk = cI
	goto k
b2:
	m.G0 = aL + 16
	cN = bk
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto av
aw:
	m.G0 = z + 144
	m.StepsLeft = b
	return 2
ay:
	gc = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = gc
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3887(m, aN, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		f = aN
		g = bl
		h = bm
		i = bn
		j = bo
		k = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn3997(m, O)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		f = Z
		g = aa
		h = O
		i = ab
		j = ac
		k = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gk = *(*int32)(unsafe.Add(a, _consts[50]))
	aO = gk
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3887(m, aO, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		f = aO
		g = bp
		h = bq
		i = br
		j = bs
		k = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gq = *(*int32)(unsafe.Add(a, _consts[17]))
	aQ = gq
	goto aO
aP:
	gs = m.G1
	if gs == 2 {
		goto b6
	}
	aR = 16796192
	bx = aQ
	by = aP
b7:
	gA = m.G1
	if gA == 2 {
		goto b8
	}
	bz = 0
b9:
	gH = m.G1
	cS = 0
	if base.B2i32(gH == cS)|base.B2i32(bz == cS) != 0 {
		goto ca
	}
	bA = aR
cb:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(bz == 1) != 0 {
		goto cc
	}
cd:
	gM = m.G1
	if gM == 0 {
		goto ce
	}
cf:
	gW = m.G1
	if gW == 1 {
		f = aQ
		g = bt
		h = bu
		i = bv
		j = aP
		k = 12
		goto a
	}
	goto aQ
b6:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bw)))
	gy = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aR = gx
	bx = gy
	by = gz
	goto b7
n:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cV
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	goto cf
b8:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bz = gG
	goto b9
ca:
	m.StepsLeft = b - 1
	gI = Fn3993(m, aR, bx, by)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		cU = aR
		cV = 0
		goto n
	}
	bA = gI
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4016(m, bA)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gL = m.G1
	if gL == cT {
		cU = bA
		cV = cT
		goto n
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bG = 0
	gZ = m.G1
	if gZ == 2 {
		goto cg
	}
	C = aS
	cW = bG
	cX = bG
ch:
	g7 = m.G1
	if g7 == 2 {
		goto ci
	}
	aT = bG
cj:
	he = m.G1
	if he == 0 {
		goto ck
	}
	aU = cW
	ad = cX
cl:
	hh = m.G1
	cY = 0
	if base.B2i32(hh == cY)|base.B2i32(aT == cY) != 0 {
		goto cm
	}
	ae = aU
cn:
	hk = m.G1
	if hk != 0 {
		goto co
	}
	aV = base.B2i32(ad != 64)
cp:
	hl = m.G1
	if hl == 0 {
		goto cq
	}
	aW = C
cr:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aT == 1) != 0 {
		goto cs
	}
ct:
	bI = aW
o:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aT == 2) != 0 {
		goto cu
	}
cv:
	ht = m.G1
	if ht == 0 {
		goto cw
	}
cx:
	hD = m.G1
	if hD == 1 {
		f = bC
		g = aS
		h = bD
		i = bE
		j = bF
		k = 13
		goto a
	}
	goto aU
cg:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	C = g4
	cW = g6
	cX = g5
	goto ch
e:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bM
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bK
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 12
	goto cx
ci:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	aT = hd
	goto cj
ck:
	hf = *(*int32)(unsafe.Add(a, _consts[17]))
	hg = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hg
	ad = hf
	goto cl
cm:
	m.StepsLeft = b - 1
	hi = Fn3993(m, 16866916, ad, aU)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bJ = C
		bK = aU
		bL = ad
		bM = 0
		goto e
	}
	ae = hi
	goto cn
co:
	aV = ad
	goto cp
cq:
	if aV != 0 {
		bI = C
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if hm&131072 == 0 {
		bI = C
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, _consts[52]))
	aW = hn
	goto cr
cs:
	m.StepsLeft = b - 1
	hp = Fn8391(m, ae, aW, 27)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hq = m.G1
	if hq == cZ {
		bJ = aW
		bK = ae
		bL = aV
		bM = cZ
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4016(m, ae)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		bJ = bI
		bK = ae
		bL = aV
		bM = 2
		goto e
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hG = *(*int32)(unsafe.Add(a, _consts[50]))
	aX = hG
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3887(m, aX, 16858116, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		f = aX
		g = bO
		h = bP
		i = bQ
		j = bR
		k = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn3997(m, P)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		f = P
		g = af
		h = ag
		i = ah
		j = ai
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hO = *(*int32)(unsafe.Add(a, _consts[50]))
	bS = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3887(m, bS, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = bS
		g = c2
		h = c3
		i = c4
		j = c5
		k = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cJ, cK, cL, cM, cN, h, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, e, ai, Q, y, d, bk, bl, bm, w, f, cY, cZ, c0, c1, c2 int32
	var c3, c4, g, c5, bn, aR, bo, c, aj, aS, c6, bp, aT, c7, c8, c9 int32
	var da, db, aU, dc, dd, de, i, bq, br, df, dg, dh, di, dj, dk, dl int32
	var R, dm, dn, bs, ak, F, do, dp, dq, S, dr, bt, ds, bu, dt, du int32
	var aV, dv, T, dw, bv, dx, bw, dy, aW, dz, al, dA, dB, dC, bx, dD int32
	var dE, by, am, bz, dF, dG, dH, bA, dI, an, ao, ap, dJ, dK, dL, dM int32
	var dN, dO, aX, dP, dQ, dR, bB, dS, U, dT, bC, bD, bE, bF, bG, aY int32
	var aZ, aq, dU, dV, ar, dW, dX, bH, dY, z, dZ, G, bI, as, a0, A int32
	var d0, d1, d2, d3, d4, d5, d6, d7, at, d8, d9, ea, eb, ec, ed, ee int32
	var ef, bJ, eg, eh, bK, ei, ej, ek, el, em, en, bL, eo, ep, eq, er int32
	var es, bM, et, x, eu, V, a1, bN, ev, au, bO, bP, bQ, bR, bS, bT int32
	var j, B, ew, a2, bU, bV, av, H, I, ex, bW, bX, bY, aw, ey, a3 int32
	var ez, eA, eB, eC, eD, bZ, eE, eF, J, b0, eG, eH, eI, eJ, eK, eL int32
	var eM, a4, eN, b1, ax, b2, eO, ay, eP, b3, eQ, eR, a5, eS, W, b4 int32
	var eT, eU, a6, eV, eW, b5, eX, b6, eY, b7, b8, b9, eZ, e0, e1, e2 int32
	var e3, e4, ca, e5, e6, e7, a7, e8, az, e9, cb, cc, X, Y, Z, fa int32
	var fb, cd, ce, a8, K, L, a9, fc, fd, ba, aa, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, fe, cp, ff, cq, aA, aB, ab, bb, bc, bd, be int32
	var fg, fh, aC, aD, C, ac, N, D, fi, fj, fk, cr, aE, O, aF, fl int32
	var cs, bf, bg, fm, fn, fo, fp, fq, fr, fs, ft, aG, fu, fv, fw, fx int32
	var fy, fz, fA, fB, ct, cu, fC, fD, cv, fE, fF, fG, fH, fI, fJ, cw int32
	var fK, fL, fM, fN, fO, cx, fP, cy, bh, P, fQ, fR, fS, cz, ad, ae int32
	var af, fT, fU, fV, ag, fW, cA, aH, aI, fX, fY, fZ, bi, f0, aJ, aK int32
	var aL, aM, aN, ah, aO, aP, aQ, f1, f2, f3, cB, cC, cD, cE, cF, bj int32
	var cG, cH, cI, f4, f5, f6, k, l, n, o, p, q, r, s, t, u int32
	var f7, f8, f9, ga, gb, gc, v, gd, ge, gf int32
	E = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	e = l0
	ai = l1
	Q = l2
	y = l3
	d = l4
	bk = E
	bl = E
	bm = E
	w = E
	f = E
n:
	cY = m.G1
	if cY == 2 {
		goto o
	}
	g = E
p:
	c5 = m.G1
	if c5 == 0 {
		goto q
	}
	c = bk
	aj = bl
	aS = bm
r:
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(g == bp) != 0 {
		goto s
	}
	U = aj
t:
	dT = m.G1
	if dT == 0 {
		goto u
	}
	aY = ai
	aZ = Q
	aq = aS
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	ar = aY
x:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	z = U
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	as = ar
	a0 = aZ
	A = aq
B:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	x = y
D:
	eu = m.G1
	if eu == 0 {
		goto E
	}
	bS = as
	bT = a0
	j = z
	B = w
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	av = bS
	H = bT
	I = x
H:
	ex = m.G1
	if ex == 0 {
		goto I
	}
	aw = av
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	az = I
L:
	e9 = m.G1
	if e9 == 0 {
		goto M
	}
	X = aw
	Y = az
	Z = j
b:
	fa = m.G1
	if fa != 0 {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(B)))
	cd = 1
	ce = fb
O:
	a8 = Y
	K = Z
	L = cd
	a9 = ce
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	cg = H
	ch = L
	ci = f
R:
	cj = a9
	ck = cg
	cl = a8
	cm = K
	cn = ch
	co = ci
S:
	fe = m.G1
	if fe == 0 {
		goto T
	}
	cq = cn
U:
	aA = cj
	aB = ck
	ab = cl
	bb = cm
	bc = cq
	bd = B
	be = co
e:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	aC = aA
	aD = aB
	C = bb
	ac = bc
	N = bd
	D = be
W:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	fk = m.G1
	if fk == 0 {
		goto Z
	}
	aE = aC
	O = aD
	aF = ab
aa:
	fl = m.G1
	if fl == 0 {
		goto ab
	}
	bg = aE
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	cy = aF
ae:
	bh = bg
	P = cy
f:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	ad = bh
	ae = O
	af = ac
ag:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	ag = N
ai:
	fW = m.G1
	if fW == 0 {
		goto aj
	}
	aH = e
	aI = d
ak:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
	bi = ad
am:
	f0 = m.G1
	if f0 == 0 {
		goto an
	}
	aJ = aH
	aK = bi
	aL = ae
	aM = P
	aN = aI
	ah = C
	aO = af
	aP = ag
	aQ = D
g:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
ap:
	f3 = m.G1
	if f3 == 0 {
		goto aq
	}
	cB = aJ
	cC = aK
	cD = aL
	cE = aM
	cF = aN
	bj = ah
	cG = aO
	cH = aP
	cI = aQ
ar:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(g == 9) != 0 {
		goto as
	}
at:
	f6 = m.G1
	if f6 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 40
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = cO
	ai = cX
	Q = cP
	y = cQ
	d = cR
	bk = cS
	bl = cT
	bm = cU
	w = cV
	f = cW
	goto n
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = u
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 40
	m.StepsLeft = b
	return
o:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g = c4
	goto p
q:
	bn = m.G0
	aR = bn - 48
	m.G0 = aR
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bo
	c = aR
	aj = bo
	aS = bn
	goto r
s:
	aT = 0
	c7 = m.G1
	if c7 == 2 {
		goto av
	}
	i = aj
	bq = aT
	br = aT
aw:
	df = m.G1
	if df == 2 {
		goto ax
	}
	R = aT
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	ak = bq
	F = br
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	S = ak
aC:
	dr = m.G1
	if S != 0 {
		goto aD
	}
	bt = 1
aE:
	if bt != 0 {
		goto aF
	}
	T = S
aG:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(R == 1) != 0 {
		goto aH
	}
	aW = i
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
	al = aW
aK:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(R == 2) != 0 {
		goto aL
	}
	bx = al
aM:
	dD = m.G1
	if dD == 0 {
		goto aN
	}
	by = bx
aO:
	am = by
	bz = T
aP:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(R == 3) != 0 {
		goto aQ
	}
	bA = am
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dS = m.G1
	if dS == 1 {
		k = e
		l = ai
		n = Q
		o = y
		p = d
		q = aj
		r = aS
		s = w
		t = f
		u = 0
		goto a
	}
	U = bB
	goto t
av:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aU)))
	dd = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	i = dc
	bq = de
	br = dd
	goto aw
c:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = ap
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = an
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = F
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bB = 0
	goto h
ax:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	R = dl
	goto ay
az:
	dn = m.G0
	bs = dn - 16
	m.G0 = bs
	ak = base.B2i32(i == 0)
	F = bs
	goto aA
aB:
	if ak != 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp&31 == 5 {
		am = i
		bz = ak
		goto aP
	}
i:
	dq = *(*int32)(unsafe.Add(a, _consts[53]))
	S = dq
	goto aC
aD:
	bt = dr
	goto aE
aF:
	ds = m.G1
	bu = 0
	if base.B2i32(ds == bu)|base.B2i32(R == bu) != 0 {
		goto aT
	}
	aV = S
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
aW:
	T = aV
	goto aG
aT:
	m.StepsLeft = b - 1
	dt = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		an = i
		ao = S
		ap = 0
		goto c
	}
	aV = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[53])) = aV
	goto aW
aH:
	bv = 0
	m.StepsLeft = b - 1
	dx = Fn8654(m, i, T, bv, bv, i)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dy = m.G1
	if dy == bw {
		an = i
		ao = T
		ap = bw
		goto c
	}
	aW = dx
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aW
	al = F + 12
	goto aK
aL:
	m.StepsLeft = b - 1
	dB = Fn7496(m, al)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		an = al
		ao = T
		ap = 2
		goto c
	}
	bx = dB
	goto aM
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	by = dE
	goto aO
aQ:
	m.StepsLeft = b - 1
	dG = Fn4177(m, am)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		an = am
		ao = bz
		ap = 3
		goto c
	}
	bA = dG
	goto aR
aS:
	m.G0 = F + 16
	bB = bA
	goto h
u:
	bC = 8
	bD = c + bC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(bD))) = U
	bE = 4
	bF = d + bE
	bG = Q + bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(d))) = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d+bC))) = 0
	aY = base.B2i32(y != 2)
	aZ = bG
	aq = bF
	goto v
w:
	if aY != 0 {
		dV = *(*int32)(unsafe.Add(a, _consts[54]))
		ar = dV
		goto x
	}
	aA = 134217729
	aB = 877
	ab = 2
	bb = U
	bc = aq
	bd = w
	be = f
	goto e
y:
	m.StepsLeft = b - 1
	dX = Fn4652(m, y, ar)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dY = m.G1
	if dY == bH {
		k = e
		l = ar
		n = aZ
		o = y
		p = d
		q = U
		r = aq
		s = w
		t = f
		u = bH
		goto a
	}
	z = dX
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	G = 2
	bI = base.B2i32(z == G)
	if z == G {
		aA = G
		aB = G
		ab = y
		bb = z
		bc = bI
		bd = w
		be = f
		goto e
	}
	as = G
	a0 = G
	A = bI
	goto B
C:
	d1 = m.G1
	if d1 == 2 {
		goto aX
	}
	at = z
aY:
	d8 = m.G1
	d9 = m.G1
	if d9 == 2 {
		goto aZ
	}
	bJ = 0
a0:
	if base.B2i32(d8 == 0)|base.B2i32(bJ == 0) != 0 {
		goto a1
	}
	bK = at
a2:
	ei = m.G1
	if ei == 0 {
		bM = bK
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	et = m.G1
	if et == 1 {
		k = e
		l = as
		n = a0
		o = y
		p = d
		q = z
		r = A
		s = w
		t = f
		u = 2
		goto a
	}
	x = bM
	goto D
aX:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	at = d7
	goto aY
a3:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bL
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = at
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bL
	bM = 0
	goto j
aZ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bJ = ef
	goto a0
a1:
	m.StepsLeft = b - 1
	eg = Fn5985(m, at, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a3
	}
	bK = eg
	goto a2
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&8192 == 0 {
		goto a4
	}
	au = int32(uint32(V)>>15) & 127
	bO = base.B2i32(4 <= uint32(au))
	if 4 <= uint32(au) {
		aJ = e
		aK = bO
		aL = V
		aM = x
		aN = d
		ah = au
		aO = A
		aP = w
		aQ = f
		goto g
	}
	bP = bO
	bQ = au
	bR = x + 12
a5:
	bS = bP
	bT = V
	j = bQ
	B = bR
	goto F
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 3 < uint32(a1) {
		aJ = e
		aK = as
		aL = V
		aM = x
		aN = d
		ah = a1
		aO = A
		aP = w
		aQ = f
		goto g
	}
	bN = x + 20
	ev = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = bN
	bQ = a1
	bR = ev
	goto a5
G:
	if j != 0 {
		bU = 2
		bV = *(*int32)(unsafe.Add(a, uint32(B+j<<(uint(bU)%32)-4)))
		av = base.B2i32(bV == 0)
		H = bV
		I = bU
		goto H
	}
	a2 = 2
	cj = a2
	ck = a2
	cl = a2
	cm = j
	cn = A
	co = f
	goto S
I:
	if av != 0 {
		X = av
		Y = I
		Z = j
		goto b
	}
	bW = H & 3
	if bW != 0 {
		X = bW
		Y = I
		Z = j
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = base.B2i32(bX&31 != 8)
	if bX&31 != 8 {
		X = bY
		Y = I
		Z = j
		goto b
	}
	aw = bY
	goto J
K:
	a3 = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	J = H
	b0 = a3
a7:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	a4 = a3
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	ax = b0
	b2 = a3
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	ay = ax
bd:
	eP = m.G1
	b3 = 0
	if base.B2i32(eP == b3)|base.B2i32(a4 == b3) != 0 {
		goto be
	}
	a5 = J
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	W = a5
	b4 = ay
bh:
	eT = m.G1
	if eT == 0 {
		goto bi
	}
	a6 = b4
bj:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a4 == 1) != 0 {
		goto bk
	}
	b6 = W
bl:
	eY = m.G1
	if eY == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e8 = m.G1
	if e8 == 1 {
		k = e
		l = aw
		n = H
		o = I
		p = d
		q = j
		r = A
		s = B
		t = f
		u = 3
		goto a
	}
	az = a7
	goto L
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	J = eE
	b0 = eF
	goto a7
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b9
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	a7 = 0
	goto d
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a4 = eM
	goto a9
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = b1
	b2 = b1 & 32768
	goto bb
bc:
	if b2 != 0 {
		W = J
		b4 = ax
		goto bh
	}
	ay = int32(uint32(ax)>>16) & 15
	goto bd
be:
	m.StepsLeft = b - 1
	eQ = Fn4637(m, J, ay)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		b7 = J
		b8 = ay
		b9 = 0
		goto k
	}
	a5 = eQ
	goto bf
bg:
	a7 = a5
	goto d
bi:
	eU = *(*int32)(unsafe.Add(a, uint32(W+28)))
	a6 = eU
	goto bj
bk:
	m.StepsLeft = b - 1
	eW = Fn4637(m, W, a6)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eX = m.G1
	if eX == b5 {
		b7 = W
		b8 = a6
		b9 = b5
		goto k
	}
	b6 = eW
	goto bl
bm:
	a7 = b6
	goto d
M:
	cb = j - 1
	if cb != 0 {
		X = aw
		Y = az
		Z = cb
		goto b
	}
	cc = 0
	a8 = az
	K = cc
	L = cc
	a9 = 2
	goto P
N:
	cd = A
	ce = X
	goto O
Q:
	if uint32(K) <= uint32(L) {
		goto bn
	}
	fd = *(*int32)(unsafe.Add(a, uint32(B+L<<2)))
	ba = fd
	aa = L + 1
bo:
	cf = base.B2i32(aa != K)
	if aa != K {
		cB = e
		cC = a9
		cD = ba
		cE = a8
		cF = d
		bj = K
		cG = cf
		cH = B
		cI = aa
		goto ar
	}
	cg = ba
	ch = cf
	ci = aa
	goto R
bn:
	ba = 2
	aa = L
	goto bo
T:
	cp = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	ff = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = ff
	goto U
V:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	aC = c + 40
	aD = c + 36
	C = fh
	ac = c + 32
	N = c + 12
	D = c + 28
	goto W
X:
	m.StepsLeft = b - 1
	Fn4958(m, aC, aD, ab, ac, D, N)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = e
		l = aC
		n = aD
		o = ab
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 4
		goto a
	}
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = base.B2i32(cr == 2)
	O = cr
	aF = 438
	goto aa
ab:
	if aE != 0 {
		bh = aE
		P = aF
		goto f
	}
	cs = 0
	bf = base.B2i32(O&1 == cs)
	if bf != cs {
		bg = bf
		goto ac
	}
	bh = bf
	P = O >> 1
	goto f
ad:
	fn = m.G1
	if fn == 2 {
		goto bp
	}
	aG = O
bq:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto br
	}
	ct = 0
bs:
	if base.B2i32(fu == 0)|base.B2i32(ct == 0) != 0 {
		goto bt
	}
	cv = aG
bu:
	fE = m.G1
	if fE == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fP = m.G1
	if fP == 1 {
		k = e
		l = bg
		n = O
		o = aF
		p = d
		q = C
		r = ac
		s = N
		t = D
		u = 5
		goto a
	}
	cy = cx
	goto ae
bp:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aG = ft
	goto bq
bw:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cu
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + cw
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aG
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + cw
	cx = 0
	goto l
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ct = fB
	goto bs
bt:
	cu = 0
	m.StepsLeft = b - 1
	fC = Fn5817(m, aG, cu)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bw
	}
	cv = fC
	goto bu
bv:
	cx = cv
	goto l
af:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cz
	ad = fS
	ae = fR
	af = cz
	goto ag
ah:
	m.StepsLeft = b - 1
	fU = Fn4353(m, af, e, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		k = e
		l = ad
		n = ae
		o = P
		p = d
		q = C
		r = af
		s = N
		t = D
		u = 6
		goto a
	}
	ag = fU
	goto ai
aj:
	cA = 12
	*(*int32)(unsafe.Add(a, uint32(ag+cA))) = 0
	aH = d + 8
	aI = c + cA
	goto ak
al:
	m.StepsLeft = b - 1
	fY = Fn4962(m, ag, C, ad, ae, aI, P)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = aH
		l = ad
		n = ae
		o = P
		p = aI
		q = C
		r = af
		s = ag
		t = D
		u = 7
		goto a
	}
	bi = fY
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi
	m.G0 = c + 48
	m.StepsLeft = b
	return
ao:
	m.StepsLeft = b - 1
	Fn8492(m, ah, 0, 3)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		k = aJ
		l = aK
		n = aL
		o = aM
		p = aN
		q = ah
		r = aO
		s = aP
		t = aQ
		u = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn8492(m, bj, 0, 2)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		k = cB
		l = cC
		n = cD
		o = cE
		p = cF
		q = bj
		r = cG
		s = cH
		t = cI
		u = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, y, j, N, O, a8, a9, ba, bb, bc, bd, cz, cA, cB, cC, cD int32
	var cE, cF, c, cG, be, bf, bg, k, q, U, z, A, l, cH, cI, B int32
	var V, cJ, r, cK, bh, cL, bi, cM, cN, aA, cO, aB, cP, cQ, W, cR int32
	var bj, cS, cT, cU, cV, cW, X, cX, cY, cZ, c0, aC, aD, aE, bk, c1 int32
	var c2, c3, c4, c5, c6, c7, bl, c8, c9, C, aF, Y, Z, da, bm, bn int32
	var db, dc, aa, dd, bo, de, bp, df, dg, dh, di, dj, dk, ab, dl, dm int32
	var dn, bq, br, do, aG, dp, aH, aI, dq, dr, ac, ds, dt, du, bs, s int32
	var aJ, dv, dw, D, dx, dy, ad, dz, dA, dB, dC, dD, dE, dF, dG, ae int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, bt, dP, dQ, bu, dR, bv, dS, dT int32
	var dU, dV, dW, dX, dY, bw, dZ, d0, d1, d2, d3, bx, d4, af, d5, d6 int32
	var d7, t, u, d8, by, d9, ea, eb, ec, ed, ee, ef, eg, ag, eh, ei int32
	var ej, ek, el, em, en, aK, eo, bz, ep, eq, aL, er, aM, es, et, bA int32
	var bB, eu, ev, ew, ex, ey, bC, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, aN, eJ, ah, bD, eK, aO, bE, bF, bG, ai, E, n, eL, aj, eM int32
	var eN, ak, eO, eP, eQ, F, eR, bH, aP, al, eS, eT, eU, aQ, eV, bI int32
	var bJ, eW, eX, eY, P, am, eZ, bK, e0, e1, e2, e3, e4, bL, e5, e6 int32
	var an, bM, e7, aR, e8, e9, fa, fb, fc, fd, fe, ff, bN, fg, fh, aS int32
	var fi, fj, fk, bO, fl, fm, fn, fo, fp, fq, bP, fr, fs, ft, bQ, fu int32
	var G, fv, v, fw, ao, fx, fy, fz, aT, fA, aU, fB, aV, bR, bS, ap int32
	var aq, fC, H, fD, fE, fF, fG, fH, I, fI, fJ, fK, fL, fM, fN, ar int32
	var as, at, au, J, bT, fO, fP, fQ, fR, fS, fT, fU, aW, fV, fW, bU int32
	var w, bV, fX, bW, aX, fY, bX, fZ, f0, aY, f1, aZ, f2, f3, bY, f4 int32
	var bZ, a0, f5, b0, b1, f6, f7, f8, f9, ga, gb, K, gc, gd, ge, b2 int32
	var gf, b3, L, a1, av, gg, b4, b5, a2, b6, x, gh, gi, o, gj, gk int32
	var aw, gl, gm, gn, gp, gq, gr, gs, gt, ax, gu, gv, gw, gx, gy, gz int32
	var gA, gB, b7, gC, gD, b8, gE, b9, gF, gG, gH, gI, gJ, gK, gL, ca int32
	var gM, gN, gO, gP, gQ, cb, gR, ay, gS, gT, gU, Q, gV, cc, gW, gX int32
	var gY, a3, gZ, R, g0, g1, g2, g3, g4, g5, g6, g7, az, g8, g9, ha int32
	var hb, hc, hd, he, a4, hf, cd, hg, hh, a5, hi, a6, hj, hk, ce, cf int32
	var hl, hm, hn, ho, hp, cg, hq, hr, hs, ht, hu, hv, hw, a7, hx, hy int32
	var ch, hz, ci, hA, S, hB, d, e, f, g, hC, hD, hE, hF, hG, hH int32
	var i, hI, hJ, hK int32
	var hL, T, cj, hM int64
	_, _ = es, hj
	p = 0
	ck = m.G1
	if ck == 2 {
		goto r
	}
	y = l0
	j = l1
	N = l2
	O = l3
	T = l4
	a8 = p
	a9 = p
	ba = p
	bb = p
	bc = p
	bd = p
s:
	cz = m.G1
	if cz == 2 {
		goto t
	}
	c = p
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	bg = a8
	k = ba
	q = bb
	U = bd
w:
	z = bg
	A = a9
	l = bc
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto x
	}
	B = z
	V = A
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	r = V
A:
	cK = m.G1
	if r != 0 {
		goto B
	}
	bh = 1
C:
	if bh != 0 {
		goto D
	}
	aB = B
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	W = aB
G:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	aG = W
I:
	dp = m.G1
	if dp == 0 {
		s = aG
		aJ = r
		goto e
	}
	aH = aG
	aI = r
J:
	dq = m.G1
	if dq == 0 {
		goto K
	}
	ac = aH
L:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	bs = ac
N:
	s = bs
	aJ = aI
e:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	D = aJ
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
	ad = s
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 3) != 0 {
		goto S
	}
	af = ad
T:
	d5 = m.G1
	if d5 == 0 {
		goto U
	}
	t = af
	u = D
V:
	d8 = m.G1
	if u != 0 {
		goto W
	}
	by = 1
X:
	if by != 0 {
		goto Y
	}
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 5) != 0 {
		goto aa
	}
	aN = t
ab:
	eJ = m.G1
	if eJ == 0 {
		z = aN
		A = u
		goto b
	}
	ah = aN
	bD = u
ac:
	eK = m.G1
	if eK == 0 {
		goto ad
	}
	bF = bD
	bG = l
ae:
	ai = ah
	E = bF
	n = bG
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL != 0 {
		goto af
	}
	aj = base.B2i32(y == 0)
ag:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	ak = aj
ai:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	F = ak
ak:
	eR = m.G1
	if eR == 0 {
		goto al
	}
	al = E
am:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	aQ = F
ao:
	eV = m.G1
	if eV == 0 {
		L = aQ
		a1 = al
		av = n
		goto f
	}
	bI = aQ
	bJ = al
ap:
	eW = m.G1
	if eW == 0 {
		goto aq
	}
	P = bI
	am = bJ
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 8) != 0 {
		goto as
	}
	G = am
at:
	fv = m.G1
	if fv != 0 {
		goto au
	}
	v = base.B2i32(G == 2)
av:
	fw = m.G1
	if fw == 0 {
		goto aw
	}
	ao = P
ax:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	aT = ao
az:
	fA = m.G1
	if fA == 0 {
		z = aT
		A = G
		l = v
		goto b
	}
	aU = aT
aA:
	fB = m.G1
	if fB == 0 {
		goto aB
	}
	ap = aU
	aq = G
aC:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 10) != 0 {
		goto aD
	}
	b3 = ap
aE:
	L = b3
	a1 = aq
	av = v
f:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
	b5 = a1
aG:
	a2 = L
	b6 = b5
	x = av
aH:
	gh = m.G1
	if gh == 0 {
		goto aI
	}
	o = b6
aJ:
	gj = m.G1
	if gj == 0 {
		goto aK
	}
	aw = a2
aL:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 11) != 0 {
		goto aM
	}
	ay = aw
aN:
	gS = m.G1
	if gS == 0 {
		goto aO
	}
	Q = ay
aP:
	gV = m.G1
	if y != 0 {
		goto aQ
	}
	cc = 1
aR:
	if cc != 0 {
		goto aS
	}
	R = Q
aT:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(c == 13) != 0 {
		goto aU
	}
aV:
	hw = m.G1
	if hw == 0 {
		ai = R
		E = o
		n = x
		goto d
	}
	a7 = R
aW:
	hx = m.G1
	if hx == 0 {
		goto aX
	}
	ch = a7
aY:
	hz = m.G1
	if hz == 0 {
		goto aZ
	}
a0:
	S = ch
c:
	hB = m.G1
	if hB == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hL = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = cp
	j = cy
	N = cq
	O = cr
	T = hL
	a8 = cs
	a9 = ct
	ba = cu
	bb = cv
	bc = cw
	bd = cx
	goto s
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = g
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = U
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 48
	m.StepsLeft = b
	return 0
t:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	c = cF
	goto u
v:
	be = m.G0
	bf = be - 4112
	m.G0 = bf
	bg = be
	k = bf
	q = j - -64
	U = j + 32
	goto w
x:
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	B = cI
	V = base.B2i32(0 <= T)
	goto y
z:
	if V != 0 {
		aH = B
		aI = V
		goto J
	}
	r = base.B2i32(y == 0)
	goto A
B:
	bh = cK
	goto C
D:
	cL = m.G1
	bi = 0
	if base.B2i32(cL == bi)|base.B2i32(c == bi) != 0 {
		goto a2
	}
	aA = B
a3:
	cO = m.G1
	if cO == 0 {
		s = aA
		aJ = r
		goto e
	}
	aB = aA
	goto E
a2:
	m.StepsLeft = b - 1
	cM = Fn4928(m, B, N, O)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		d = B
		e = r
		f = l
		g = 0
		goto a
	}
	aA = cM
	goto a3
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	W = cQ
	goto G
H:
	bj = 0
	cS = m.G1
	if cS == 2 {
		goto a4
	}
	aC = W
	aD = N
	aE = O
	bk = bj
a5:
	c1 = m.G1
	if c1 == 2 {
		goto a6
	}
	bl = bj
a7:
	c8 = m.G1
	if c8 == 0 {
		goto a8
	}
	aF = aD
	Y = aE
	Z = bk
a9:
	da = m.G1
	bm = 0
	if base.B2i32(da == bm)|base.B2i32(bl == bm) != 0 {
		goto ba
	}
	aa = Y
bb:
	dd = m.G1
	if dd == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	do = m.G1
	if do == br {
		d = W
		e = r
		f = l
		g = br
		goto a
	}
	aG = bq
	goto I
a4:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	cY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aC = cX
	aD = cY
	aE = cZ
	bk = c0
	goto a5
bd:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bq = 0
	goto g
a6:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bl = c7
	goto a7
a8:
	c9 = m.G0
	C = c9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	aF = C + 8
	Y = C + 4
	Z = C
	goto a9
ba:
	bn = 1
	m.StepsLeft = b - 1
	db = Fn9600(m, aC, aF, bn, Y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bn {
		goto bd
	}
	aa = db
	goto bb
bc:
	if aa != 0 {
		goto be
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bp = de
bf:
	m.G0 = Z + 16
	bq = bp
	goto g
be:
	if aa == 76 {
		goto bg
	}
	bo = aa
bh:
	*(*int32)(unsafe.Add(a, _consts[17])) = bo
	bp = -1
	goto bf
bg:
	bo = 8
	goto bh
K:
	dr = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	ac = dr
	goto L
M:
	m.StepsLeft = b - 1
	dt = Fn9589(m, ac, N, O, T)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		d = ac
		e = aI
		f = l
		g = 2
		goto a
	}
	bs = dt
	goto N
O:
	if s == 0 {
		goto bi
	}
	if 0 <= s {
		S = s
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, _consts[17]))
	D = base.B2i32(dw != 27)
	goto P
bi:
	S = 0
	goto c
Q:
	if D != 0 {
		ah = s
		bD = D
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = dy
	goto R
S:
	dA = m.G1
	if dA == 2 {
		goto bj
	}
	ae = ad
bk:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto bl
	}
	bt = 0
bm:
	if base.B2i32(dH == 0)|base.B2i32(bt == 0) != 0 {
		goto bn
	}
	bu = ae
bo:
	dR = m.G1
	if dR == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		d = ad
		e = D
		f = l
		g = 3
		goto a
	}
	af = bx
	goto T
bj:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ae = dG
	goto bk
bq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bw
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ae
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bw
	bx = 0
	goto h
bl:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bt = dO
	goto bm
bn:
	m.StepsLeft = b - 1
	dP = Fn3915(m, ae, 18080544)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto bq
	}
	bu = dP
	goto bo
bp:
	bv = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	dT = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	bx = base.B2i32(dS&(dT^-1)&10 != 0)
	goto h
U:
	d6 = base.B2i32(af == 0)
	if af == 0 {
		z = d6
		A = D
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	t = d7
	u = base.B2i32(y == 0)
	goto V
W:
	by = d8
	goto X
Y:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 4) != 0 {
		goto br
	}
bs:
	eF = m.G1
	if eF == 0 {
		z = t
		A = u
		goto b
	}
	goto Z
br:
	ea = m.G1
	if ea == 2 {
		goto bt
	}
	ag = t
bu:
	eh = m.G1
	if eh == 2 {
		goto bv
	}
	aK = 0
bw:
	eo = m.G1
	bz = 0
	if base.B2i32(eo == bz)|base.B2i32(aK == bz) != 0 {
		goto bx
	}
	aL = ag
by:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aK == 1) != 0 {
		goto bz
	}
i:
	eE = m.G1
	if eE == 1 {
		d = t
		e = u
		f = l
		g = 4
		goto a
	}
	goto bs
bt:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	ag = eg
	goto bu
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bB
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bC
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bC
	goto i
bv:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aK = en
	goto bw
bx:
	m.StepsLeft = b - 1
	ep = Fn3915(m, ag, 18080544)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bA = ag
		bB = 0
		goto j
	}
	aL = ep
	goto by
bz:
	aM = 1
	m.StepsLeft = b - 1
	es = Fn7903(m, aL, aM)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == aM {
		bA = aL
		bB = aM
		goto j
	}
	goto i
aa:
	m.StepsLeft = b - 1
	eH = Fn7995(m, 2942, t)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = t
		e = u
		f = l
		g = 5
		goto a
	}
	aN = eH
	goto ab
ad:
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = base.B2i32(aO == 6)
	if bE != 0 {
		bF = aO
		bG = bE
		goto ae
	}
	if aO != 52 {
		ch = ah
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 16901592
	S = ah
	goto c
af:
	aj = ai
	goto ag
ah:
	if aj != 0 {
		bI = aj
		bJ = E
		goto ap
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = eN
	goto ai
aj:
	m.StepsLeft = b - 1
	eP = Fn4915(m, ak, 3, 2)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = ak
		e = E
		f = n
		g = 6
		goto a
	}
	F = eP
	goto ak
al:
	bH = 0
	aP = base.B2i32(F&1 == bH)
	if aP != bH {
		al = aP
		goto am
	}
	L = F >> 1
	a1 = aP
	av = n
	goto f
an:
	m.StepsLeft = b - 1
	eT = Fn5792(m, F)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		d = F
		e = al
		f = n
		g = 7
		goto a
	}
	aQ = eT
	goto ao
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(q)))
	eY = *(*int32)(unsafe.Add(a, uint32(U)))
	P = eY
	am = eX
	goto ar
as:
	bK = 0
	e0 = m.G1
	if e0 == 2 {
		goto bA
	}
	an = am
	bM = bK
bB:
	e7 = m.G1
	if e7 != 0 {
		goto bC
	}
	aR = 2
bD:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bE
	}
	bN = bK
bF:
	if base.B2i32(e8 == 0)|base.B2i32(bN == 0) != 0 {
		goto bG
	}
	aS = an
bH:
	fi = m.G1
	if fi == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		d = P
		e = am
		f = n
		g = 8
		goto a
	}
	G = bQ
	goto at
bJ:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aR
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	bQ = 0
	goto k
bA:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	an = e5
	bM = e6
	goto bB
bC:
	aR = bM
	goto bD
bE:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bN = ff
	goto bF
bG:
	m.StepsLeft = b - 1
	fg = Fn3915(m, an, 18080544)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bJ
	}
	aS = fg
	goto bH
bI:
	fj = *(*int32)(unsafe.Add(a, uint32(aS+248)))
	if fj != 0 {
		goto bK
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aS+244)))
	bO = fk
bL:
	bQ = bO
	goto k
bK:
	bO = aR
	goto bL
au:
	v = n
	goto av
aw:
	if v != 0 {
		aU = P
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	ao = k + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	fy = Fn7995(m, 2939, ao)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = ao
		e = G
		f = v
		g = 9
		goto a
	}
	aT = fy
	goto az
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	bR = base.B2i32(aV != -1)
	if bR != 0 {
		bS = 1
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = bS
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aV
		ap = aV + bS
		aq = k + 12
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	a2 = -1
	b6 = bR
	x = v
	goto aH
aD:
	H = 0
	fD = m.G1
	if fD == 2 {
		goto bM
	}
	ar = ap
	as = aq
	at = H
	au = H
	J = H
	bT = H
bN:
	fO = m.G1
	if fO == 2 {
		goto bO
	}
	aW = H
bP:
	fV = m.G1
	if fV == 0 {
		goto bQ
	}
	w = bT
	bV = H
bR:
	fX = m.G1
	if fX == 0 {
		goto bS
	}
	aX = J
bT:
	fY = m.G1
	bX = 0
	if base.B2i32(fY == bX)|base.B2i32(aW == bX) != 0 {
		goto bU
	}
	aY = aX
bV:
	f1 = m.G1
	if f1 == 0 {
		a0 = aY
		goto l
	}
	aZ = aY
bW:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aW == 1) != 0 {
		goto bX
	}
	bZ = aZ
bY:
	a0 = bZ
l:
	f5 = m.G1
	if f5 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gf = m.G1
	if gf == 1 {
		d = ap
		e = aq
		f = v
		g = 10
		goto a
	}
	b3 = b2
	goto aE
bM:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ar = fI
	as = fJ
	at = fK
	au = fL
	J = fM
	bT = fN
	goto bN
n:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = b1
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = w
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	b2 = 0
	goto m
bO:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aW = fU
	goto bP
bQ:
	fW = m.G0
	bU = fW - 16
	m.G0 = bU
	w = bU
	bV = base.B2i32(J == 0)
	goto bR
bS:
	if bV != 0 {
		aZ = J
		goto bW
	}
	cj = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if !(1000000 <= uint64(cj)) {
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
		hM = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(w))) = hM
		bW = base.I32_wrap_i64(cj) * 1000
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = bW
		aX = bW
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	a0 = -1
	goto l
bU:
	m.StepsLeft = b - 1
	fZ = Fn9577(m, ar, as, at, au, w)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		b0 = aX
		b1 = 0
		goto n
	}
	aY = fZ
	goto bV
bX:
	m.StepsLeft = b - 1
	f3 = Fn9577(m, ar, as, at, au, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	f4 = m.G1
	if f4 == bY {
		b0 = aZ
		b1 = bY
		goto n
	}
	bZ = f3
	goto bY
bZ:
	m.G0 = w + 16
	b2 = a0
	goto m
aF:
	b4 = base.B2i32(0 <= L)
	if 0 <= L {
		z = L
		A = b4
		l = av
		goto b
	}
	b5 = b4
	goto aG
aI:
	gi = *(*int32)(unsafe.Add(a, _consts[17]))
	o = base.B2i32(gi != 27)
	goto aJ
aK:
	if o != 0 {
		a7 = a2
		goto aW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = gk
	goto aL
aM:
	gm = m.G1
	if gm == 2 {
		goto b0
	}
	ax = aw
b1:
	gu = m.G1
	gv = m.G1
	if gv == 2 {
		goto b2
	}
	b7 = 0
b3:
	if base.B2i32(gu == 0)|base.B2i32(b7 == 0) != 0 {
		goto b4
	}
	b8 = ax
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gR = m.G1
	if gR == 1 {
		d = aw
		e = o
		f = x
		g = 11
		goto a
	}
	ay = cb
	goto aN
b0:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ax = gt
	goto b1
b7:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + ca
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = ax
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + ca
	cb = 0
	goto o
b2:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	b7 = gB
	goto b3
b4:
	m.StepsLeft = b - 1
	gC = Fn3915(m, ax, 18080544)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto b7
	}
	b8 = gC
	goto b5
b6:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+24)))
	gF = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	gG = *(*int32)(unsafe.Add(a, uint32(b9+20)))
	cb = base.B2i32(gF&(gG^-1)&10 != 0)
	goto o
aO:
	gT = base.B2i32(ay == 0)
	if ay == 0 {
		ai = gT
		E = o
		n = x
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = gU
	goto aP
aQ:
	cc = gV
	goto aR
aS:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(c == 12) != 0 {
		goto b8
	}
	a3 = Q
b9:
	gZ = m.G1
	if gZ == 0 {
		ai = a3
		E = o
		n = x
		goto d
	}
	R = a3
	goto aT
b8:
	m.StepsLeft = b - 1
	gX = Fn7995(m, 2942, Q)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		d = Q
		e = o
		f = x
		g = 12
		goto a
	}
	a3 = gX
	goto b9
aU:
	g1 = m.G1
	if g1 == 2 {
		goto ca
	}
	az = R
cb:
	g8 = m.G1
	if g8 == 2 {
		goto cc
	}
	a4 = 0
cd:
	hf = m.G1
	cd = 0
	if base.B2i32(hf == cd)|base.B2i32(a4 == cd) != 0 {
		goto ce
	}
	a5 = az
cf:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(a4 == 1) != 0 {
		goto cg
	}
p:
	hv = m.G1
	if hv == 1 {
		d = R
		e = o
		f = x
		g = 13
		goto a
	}
	goto aV
ca:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	az = g7
	goto cb
q:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cf
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + cg
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ce
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + cg
	goto p
cc:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	a4 = he
	goto cd
ce:
	m.StepsLeft = b - 1
	hg = Fn3915(m, az, 18080544)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		ce = az
		cf = 0
		goto q
	}
	a5 = hg
	goto cf
cg:
	a6 = 1
	m.StepsLeft = b - 1
	hj = Fn7903(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == a6 {
		ce = a5
		cf = a6
		goto q
	}
	goto p
aX:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 16797227
	hy = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hy
	S = a7
	goto c
aZ:
	if T < 0 {
		goto ch
	}
	ci = 16901592
ci:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = ci
	hA = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hA
	goto a0
ch:
	ci = 16902110
	goto ci
a1:
	m.G0 = k + 4112
	m.StepsLeft = b
	return S
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cg, ch, ci, cj, ck, v, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var c, u, d, i, bl, ar, bm, as, at, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bn, O, e, cD, bo, bp, bq, cE, br, cF, bs, bt, bu int32
	var P, au, C, f, cG, bv, Q, cH, cI, cJ, cK, cL, D, cM, cN, cO int32
	var cP, cQ, av, aw, R, bw, bx, cR, cS, cT, cU, cV, cW, cX, by, cY int32
	var cZ, ax, bz, c0, c1, c2, ay, az, c3, bA, c4, c5, bB, c6, c7, c8 int32
	var c9, da, db, dc, E, dd, de, df, bC, dg, w, dh, bD, di, dj, bE int32
	var S, dk, aA, aB, dl, bF, dm, T, dn, bG, U, h, do, V, dp, dq int32
	var dr, ds, dt, F, du, dv, dw, dx, dy, aC, aD, W, bH, bI, dz, dA int32
	var dB, dC, dD, dE, dF, bJ, dG, dH, aE, bK, dI, dJ, dK, aF, aG, dL int32
	var bL, dM, dN, bM, dO, dP, dQ, dR, dS, dT, dU, G, dV, dW, dX, bN int32
	var dY, t, dZ, bO, d0, d1, bP, X, d2, aH, aI, d3, d4, H, d5, bQ int32
	var d6, bR, bS, aJ, B, aK, I, bT, aL, bU, bV, Y, Z, bW, bX, d7 int32
	var bY, aM, y, aN, z, aO, d8, J, d9, bZ, aP, aQ, b0, ea, aR, aS int32
	var aT, aU, eb, ec, aa, ed, ee, ef, b1, aV, aW, aX, aY, aZ, eg, eh int32
	var ab, ei, ej, ek, b2, a0, a1, a2, a3, a4, el, em, ac, en, eo, ep int32
	var a5, ad, K, L, N, ae, af, eq, er, ag, ah, es, et, eu, b3, b4 int32
	var a6, ai, a7, a8, a9, ev, ew, aj, ak, ex, ey, ez, b5, b6, ba, al int32
	var bb, bc, bd, eA, eB, am, an, eC, eD, eE, b7, b8, ao, be, bf, bg int32
	var bh, bi, eF, eG, ap, aq, eH, eI, eJ, b9, ca, bj, cb, cc, cd, ce int32
	var cf, eK, eL, bk, eM, eN, eO, j, k, l, n, o, p, q, r, s int32
	var eP, eQ, eR, eS, eT, eU, x, eV, eW, eX int32
	A = 0
	cg = m.G1
	if cg == 2 {
		goto h
	}
	c = l0
	u = l1
	d = l2
	i = l3
	bl = A
	ar = A
	bm = A
	as = A
	at = A
i:
	cu = m.G1
	if cu == 2 {
		goto j
	}
	g = A
k:
	cB = m.G1
	if cB == 0 {
		goto l
	}
	O = bl
	e = bm
m:
	cD = m.G1
	if cD == 0 {
		goto n
	}
	P = O
	au = ar
	C = as
	f = at
o:
	cG = m.G1
	bv = 0
	if base.B2i32(cG == bv)|base.B2i32(g == bv) != 0 {
		goto p
	}
	w = P
q:
	dh = m.G1
	if dh == 0 {
		goto r
	}
	S = au
s:
	dk = m.G1
	if dk == 0 {
		goto t
	}
	aB = S
u:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	T = aB
c:
	dn = m.G1
	if dn == 0 {
		goto x
	}
	U = w
	h = C
y:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = U
A:
	dZ = m.G1
	if dZ == 0 {
		goto B
	}
	X = T
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	aI = X
E:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	H = aI
d:
	d5 = m.G1
	if d5 == 0 {
		goto H
	}
	aR = t
	aS = H
	aT = h
	aU = f
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	aa = c
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	b1 = aa
	aV = u
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	ab = b1
Q:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	b2 = ab
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
U:
	el = m.G1
	if el == 0 {
		goto V
	}
	ac = b2
W:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	ep = m.G1
	if ep == 0 {
		goto Z
	}
	a5 = ac
	ad = a0
	K = i
	L = a1
	N = a2
	ae = a3
	af = a4
e:
	eq = m.G1
	if eq == 0 {
		goto aa
	}
	ag = a5
	ah = ad
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	eu = m.G1
	if eu == 0 {
		goto ae
	}
	b3 = ag
	b4 = ah
	a6 = K
	ai = L
	a7 = N
	a8 = ae
	a9 = af
af:
	ev = m.G1
	if ev == 0 {
		goto ag
	}
	aj = b3
	ak = b4
ah:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
aj:
	ez = m.G1
	if ez == 0 {
		goto ak
	}
	b5 = aj
	b6 = ak
	ba = a6
	al = ai
	bb = a7
	bc = a8
	bd = a9
al:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	am = b5
	an = b6
an:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	eE = m.G1
	if eE == 0 {
		goto aq
	}
	b7 = am
	b8 = an
	ao = d
	be = ba
	bf = al
	bg = bb
	bh = bc
	bi = bd
ar:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	ap = b7
	aq = b8
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if eJ == 0 {
		goto aw
	}
	b9 = ap
	ca = aq
	bj = ao
	cb = be
	cc = bf
	cd = bg
	ce = bh
	cf = bi
ax:
	eK = m.G1
	if eK == 0 {
		goto ay
	}
	bk = b9
az:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
aB:
	eO = m.G1
	if eO == 0 {
		goto aC
	}
	m.StepsLeft = b
	return
h:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	co = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cl
	u = ct
	d = cm
	i = cn
	bl = co
	ar = cp
	bm = cq
	as = cr
	at = cs
	goto i
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = s
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = b
	return
j:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto k
l:
	cC = m.G0
	bn = cC - 80
	m.G0 = bn
	O = base.B2i32(uint32(i) <= 47)
	e = bn
	goto m
n:
	if O != 0 {
		aR = O
		aS = ar
		aT = as
		aU = at
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	bo = c + 8
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	bp = 32
	*(*int32)(unsafe.Add(a, uint32(c+bp))) = u
	bq = 12
	cE = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	*(*int32)(unsafe.Add(a, uint32(c+bq))) = cE
	br = 24
	cF = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	*(*int32)(unsafe.Add(a, uint32(c+br))) = cF
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(c+bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d+bs)))
	P = bu<<2 + 4
	au = bt
	C = bu
	f = bo
	goto o
p:
	Q = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	av = Q
	aw = P
	R = 17961488
	bw = Q
	bx = Q
aE:
	cR = m.G1
	if cR == 2 {
		goto aF
	}
	by = Q
aG:
	cY = m.G1
	if cY == 0 {
		goto aH
	}
	ay = bw
	az = bx
aI:
	c3 = m.G1
	bA = 0
	if base.B2i32(c3 == bA)|base.B2i32(by == bA) != 0 {
		goto aJ
	}
	bB = R
aK:
	c6 = m.G1
	if c6 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		j = c
		k = u
		l = d
		n = i
		o = P
		p = au
		q = C
		r = f
		s = 0
		goto a
	}
	w = bC
	goto q
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	av = cM
	aw = cN
	R = cO
	bw = cQ
	bx = cP
	goto aE
aM:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ay
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	bC = 0
	goto f
aF:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	by = cX
	goto aG
aH:
	cZ = m.G0
	ax = cZ - 16
	m.G0 = ax
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	c0 = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ay = c2
	az = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn4368(m, ay, av, aw, R)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aM
	}
	bB = c4
	goto aK
aL:
	m.G0 = az + 16
	bC = bB
	goto f
r:
	bD = w + 20
	di = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if di&1 != 0 {
		goto aN
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dj
aO:
	*(*int32)(unsafe.Add(a, uint32(bE))) = C
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
	S = base.B2i32(w == 0)
	goto s
aN:
	bE = bD
	goto aO
t:
	if S != 0 {
		T = S
		goto c
	}
	aA = w & 3
	if aA != 0 {
		T = aA
		goto c
	}
	aB = aA
	goto u
v:
	m.StepsLeft = b - 1
	Fn4361(m, u, w)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dm = m.G1
	if dm == bF {
		j = c
		k = u
		l = d
		n = i
		o = w
		p = aB
		q = C
		r = f
		s = bF
		goto a
	}
	goto w
x:
	bG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = bG<<2 + 4
	h = bG
	goto y
z:
	V = 0
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	aC = V
	aD = U
	W = 17961488
	bH = V
	bI = V
aQ:
	dz = m.G1
	if dz == 2 {
		goto aR
	}
	bJ = V
aS:
	dG = m.G1
	if dG == 0 {
		goto aT
	}
	aF = bH
	aG = bI
aU:
	dL = m.G1
	bL = 0
	if base.B2i32(dL == bL)|base.B2i32(bJ == bL) != 0 {
		goto aV
	}
	bM = W
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		j = c
		k = u
		l = d
		n = i
		o = U
		p = T
		q = h
		r = f
		s = 2
		goto a
	}
	t = bN
	goto A
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aC = du
	aD = dv
	W = dw
	bH = dy
	bI = dx
	goto aQ
aY:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bN = 0
	goto g
aR:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bJ = dF
	goto aS
aT:
	dH = m.G0
	aE = dH - 16
	m.G0 = aE
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bK
	dI = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+328)))
	aF = dK
	aG = aE
	goto aU
aV:
	m.StepsLeft = b - 1
	dM = Fn4368(m, aF, aC, aD, W)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aY
	}
	bM = dM
	goto aW
aX:
	m.G0 = aG + 16
	bN = bM
	goto g
B:
	bO = t + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if d0&1 != 0 {
		goto aZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = d1
a0:
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	X = base.B2i32(t == 0)
	goto C
aZ:
	bP = bO
	goto a0
D:
	if X != 0 {
		H = X
		goto d
	}
	aH = t & 3
	if aH != 0 {
		H = aH
		goto d
	}
	aI = aH
	goto E
F:
	m.StepsLeft = b - 1
	Fn4361(m, u, t)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = c
		k = u
		l = d
		n = i
		o = t
		p = aI
		q = h
		r = f
		s = 3
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	d6 = base.B2i32(uint32(i) < uint32(bQ))
	if uint32(i) < uint32(bQ) {
		b1 = c
		aV = d6
		aW = t
		aX = H
		aY = h
		aZ = f
		goto O
	}
	bR = 16934889
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bS == 0 {
		goto a1
	}
	aJ = d + 1
	B = bR
	aK = 3
	I = bS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if I != bT {
		Y = B
		Z = I
		goto b
	}
	if bT == 0 {
		Y = B
		Z = I
		goto b
	}
	if aK == 0 {
		Y = B
		Z = I
		goto b
	}
	aL = 1
	bU = B + aL
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bV != 0 {
		aJ = aJ + aL
		B = bU
		aK = aK - aL
		I = bV
		goto a2
	}
	Y = bU
	Z = 0
b:
	bW = Y
	bX = Z
a3:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bY = bX - d7
	if bY != 0 {
		b2 = c
		a0 = bY
		a1 = t
		a2 = H
		a3 = h
		a4 = f
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	if aN != z {
		a5 = c
		ad = aN
		K = y
		L = aM
		N = z
		ae = h
		af = f
		goto e
	}
	if y != aM {
		a5 = c
		ad = aN
		K = y
		L = aM
		N = z
		ae = h
		af = f
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+44))))
	d8 = base.B2i32(aO != 108)
	if aO != 108 {
		b3 = c
		b4 = d8
		a6 = y
		ai = aO
		a7 = z
		a8 = h
		a9 = f
		goto af
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+45))))
	d9 = base.B2i32(J != 4)
	if J != 4 {
		b5 = c
		b6 = d9
		ba = y
		al = J
		bb = z
		bc = h
		bd = f
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aP = bZ & 3
	if aP != 0 {
		b7 = c
		b8 = aP
		ao = bZ
		be = y
		bf = J
		bg = z
		bh = h
		bi = f
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ea = base.B2i32(uint32(b0) <= uint32(aQ))
	if uint32(b0) <= uint32(aQ) {
		b9 = ea
		ca = aP
		bj = aQ
		cb = y
		cc = J
		cd = z
		ce = h
		cf = f
		goto ax
	}
	m.G0 = e + 80
	m.StepsLeft = b
	return
a1:
	bW = bR
	bX = 0
	goto a3
J:
	ec = *(*int32)(unsafe.Add(a, _consts[57]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn3887(m, aa, 16798716, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aa
		k = u
		l = d
		n = i
		o = aR
		p = aS
		q = aT
		r = aU
		s = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eh = *(*int32)(unsafe.Add(a, _consts[57]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3887(m, ab, 16798716, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		j = ab
		k = aV
		l = d
		n = i
		o = aW
		p = aX
		q = aY
		r = aZ
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	em = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn3887(m, ac, 16798694, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = ac
		k = a0
		l = d
		n = i
		o = a1
		p = a2
		q = a3
		r = a4
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = K
	er = *(*int32)(unsafe.Add(a, _consts[57]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3887(m, ag, 16956603, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = ag
		k = ah
		l = d
		n = K
		o = L
		p = N
		q = ae
		r = af
		s = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ai
	ew = *(*int32)(unsafe.Add(a, _consts[57]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3887(m, aj, 16907393, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = aj
		k = ak
		l = d
		n = a6
		o = ai
		p = a7
		q = a8
		r = a9
		s = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	eB = *(*int32)(unsafe.Add(a, _consts[57]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3887(m, am, 16904661, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = am
		k = an
		l = d
		n = ba
		o = al
		p = bb
		q = bc
		r = bd
		s = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = eG
	aq = e + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn3887(m, ap, 16784786, aq)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = ap
		k = aq
		l = ao
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	eL = *(*int32)(unsafe.Add(a, _consts[7]))
	bk = eL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3887(m, bk, 16784845, e)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = bk
		k = ca
		l = bj
		n = cb
		o = cc
		p = cd
		q = ce
		r = cf
		s = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dl, dm, dn, do, dp, d, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, c, X, L, bM, bd, av, aw int32
	var ax, C, bN, G, H, I, J, V, z, A, B, dI, dJ, dK, dL, dM int32
	var dN, dO, g, dP, bO, bP, be, ay, dQ, bQ, bR, dR, dS, dT, dU, dV int32
	var bS, dW, dX, az, bT, dY, bf, dZ, d0, d1, d2, d3, d4, d5, d6, bU int32
	var d7, d8, bg, d9, bV, ea, eb, bh, ec, ed, ee, ef, eg, eh, bW, ei int32
	var ej, ek, bX, el, aA, em, aB, en, bY, eo, ep, eq, er, es, et, eu int32
	var ag, ev, ew, ex, ey, ez, eA, eB, bZ, eC, eD, eE, b0, b1, bi, eF int32
	var b2, bj, eG, eH, b3, eI, eJ, eK, eL, eM, eN, b4, eO, eP, eQ, eR int32
	var eS, b5, b6, eT, Y, eU, b7, aC, eV, eW, eX, b8, eY, eZ, e0, e1 int32
	var ah, e2, b9, Z, aa, e3, ca, cb, bk, cc, cd, aD, ce, e4, cf, e5 int32
	var e6, e7, aE, N, D, O, P, e8, cg, e9, fa, fb, fc, fd, ai, fe int32
	var ff, fg, fh, fi, bl, bm, bn, bo, bp, fj, fk, fl, fm, fn, fo, fp int32
	var bq, fq, ch, fr, fs, aF, ft, ci, fu, fv, cj, ck, fw, fx, fy, fz int32
	var fA, fB, aj, fC, fD, fE, cl, fF, ak, fG, fH, fI, fJ, aG, fK, fL int32
	var fM, E, fN, fO, al, fP, cm, fQ, fR, fS, br, fT, ab, fU, fV, aH int32
	var fW, aI, fX, fY, fZ, f0, f1, am, f2, f3, f4, f5, f6, W, an, cn int32
	var co, cp, f7, f8, f9, ga, gb, gc, gd, aJ, ge, gf, cq, cr, ao, aK int32
	var ap, gg, cs, gh, ct, gi, gj, aL, gk, gl, gm, aM, bs, gn, ac, gp int32
	var gq, cu, gr, bt, gs, cv, gt, gu, gv, cw, gw, bu, gx, cx, aN, gy int32
	var bv, bw, bx, gz, gA, gB, gC, gD, gE, aq, gF, gG, gH, cy, gI, by int32
	var gJ, bz, gK, gL, aO, gM, gN, gO, gP, gQ, gR, cz, gS, gT, aP, bA int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, cA, cB, bB, g2, g3, cC, g4, g5 int32
	var g6, g7, g8, g9, ha, cD, hb, hc, hd, cE, he, F, hf, hg, aQ, cF int32
	var cG, cH, bC, cI, hh, hi, cJ, cK, aR, aS, aT, K, S, T, Q, U int32
	var hj, cL, hk, hl, hm, hn, ho, cM, hp, hq, aU, cN, hr, hs, ht, hu int32
	var hv, hw, hx, cO, hy, hz, bD, hA, cP, hB, hC, cQ, hD, hE, hF, hG int32
	var hH, hI, hJ, cR, hK, hL, hM, cS, hN, R, hO, hP, aV, hQ, cT, cU int32
	var ar, as, cV, ad, at, cW, cX, hR, hS, cY, cZ, hT, hU, aW, ae, af int32
	var hV, c0, hW, hX, hY, hZ, h0, aX, h1, h2, h3, h4, aY, bE, bF, c1 int32
	var h5, h6, h7, h8, h9, ia, ib, c2, ic, id, bG, ie, c3, ig, ih, c4 int32
	var ii, ij, ik, il, im, in, io, aZ, ip, iq, ir, c5, is, a0, it, iu int32
	var iv, c6, iw, c7, bH, a1, c8, c9, da, db, dc, bI, a2, a3, a4, a5 int32
	var a6, a7, ix, iy, a8, au, iz, dd, iA, iB, iC, iD, iE, a9, iF, iG int32
	var iH, iI, ba, bJ, bK, de, iJ, iK, iL, iM, iN, iO, iP, df, iQ, iR int32
	var bL, iS, dg, iT, iU, dh, iV, iW, iX, iY, iZ, i0, i1, bb, i2, i3 int32
	var i4, di, i5, bc, i6, i7, i8, dj, dk, i9, ja, jb, jc, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, jd, je int32
	var jf, jg, jh, ji, e, jj, jk, jl int32
	_, _, _ = e0, i7, ja
	f = 0
	dl = m.G1
	if dl == 2 {
		goto q
	}
	c = l0
	X = l1
	L = l2
	bM = f
	bd = f
	av = f
	aw = f
	ax = f
	C = f
	bN = f
	G = f
	H = f
	I = f
	J = f
	V = f
	z = f
	A = f
	B = f
r:
	dI = m.G1
	if dI == 2 {
		goto s
	}
	g = f
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	be = bM
	ay = bN
v:
	dQ = m.G1
	bQ = 0
	if base.B2i32(dQ == bQ)|base.B2i32(g == bQ) != 0 {
		goto w
	}
	aA = be
x:
	em = m.G1
	if em == 0 {
		goto y
	}
	aB = bd
z:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	Y = aA
B:
	eU = m.G1
	if eU == 0 {
		goto C
	}
	aE = Y
	N = aB
	D = av
	O = aw
	P = ax
D:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ak = aE
F:
	fG = m.G1
	if fG == 0 {
		goto G
	}
H:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aG = ak
J:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	E = V
L:
	fN = m.G1
	if fN == 0 {
		goto M
	}
	al = aG
N:
	fP = m.G1
	if al != 0 {
		goto O
	}
	cm = 1
P:
	if cm != 0 {
		goto Q
	}
	ab = al
R:
	fU = m.G1
	if fU == 0 {
		goto S
	}
	aH = L
T:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	by = aH
V:
	gJ = m.G1
	if gJ != 0 {
		goto W
	}
	bz = base.B2i32(by == 0)
X:
	gK = m.G1
	if gK == 0 {
		goto Y
	}
	aO = bz
Z:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	F = P
ab:
	hf = m.G1
	if hf == 0 {
		goto ac
	}
	aR = aO
	aS = ab
	aT = N
	K = O
	S = G
	T = H
	Q = I
	U = J
ad:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
	R = C
af:
	hO = m.G1
	if hO == 0 {
		goto ag
	}
	aV = aR
ah:
	hQ = m.G1
	if hQ == 0 {
		goto ai
	}
	cT = aS
	cU = aT
	ar = z
	as = A
aj:
	cV = aV
	ad = cT
	at = cU
	cW = D
	cX = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = m.G1
	if hR == 0 {
		goto al
	}
	aW = cV
	ae = cW
	af = cX
am:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	a0 = aW
ao:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	c6 = a0
aq:
	iw = m.G1
	if iw == 0 {
		goto ar
	}
	da = c6
	db = ad
	dc = at
as:
	bI = da
	a2 = db
	a3 = dc
	a4 = ae
	a5 = ar
	a6 = as
	a7 = af
at:
	ix = m.G1
	if ix == 0 {
		goto au
	}
	a8 = c
	au = bI
av:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	bc = a8
ax:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 12) != 0 {
		goto ay
	}
az:
	dj = bc
	dk = au
aA:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
b:
	jc = m.G1
	if jc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 72
	dp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = dq
	X = dH
	L = dr
	bM = ds
	bd = dt
	av = du
	aw = dv
	ax = dw
	C = dy
	bN = dx
	G = dz
	H = dA
	I = dB
	J = dC
	V = dD
	z = dE
	A = dF
	B = dG
	goto r
a:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = y
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 72
	m.StepsLeft = b
	return 0
s:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	g = dO
	goto t
u:
	bO = m.G0
	bP = bO - 16
	m.G0 = bP
	be = bO
	ay = bP
	goto v
w:
	bR = 0
	dR = m.G1
	if dR == 2 {
		goto aD
	}
	az = X
	bT = bR
aE:
	dY = m.G1
	if dY != 0 {
		goto aF
	}
	bf = 0
aG:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto aH
	}
	bU = bR
aI:
	if base.B2i32(dZ == 0)|base.B2i32(bU == 0) != 0 {
		goto aJ
	}
	bg = az
aK:
	d9 = m.G1
	if d9 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	el = m.G1
	if el == 1 {
		h = c
		i = L
		j = be
		k = bd
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 0
		goto a
	}
	aA = bX
	goto x
aM:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bf
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	bX = 0
	goto f
aD:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)))
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = dW
	bT = dX
	goto aE
aF:
	bf = bT
	goto aG
aH:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bU = d6
	goto aI
aJ:
	m.StepsLeft = b - 1
	d7 = Fn3462(m, az)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aM
	}
	bg = d7
	goto aK
aL:
	if bg < 0 {
		bh = bf
		goto g
	}
	bV = bg & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[44]))
	if ea <= bV {
		bh = 0
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[45])))
	bh = eb
g:
	bX = bh
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = X
	*(*int32)(unsafe.Add(a, uint32(c+108))) = aA
	aB = c + 28
	goto z
A:
	bY = 0
	eo = m.G1
	if eo == 2 {
		goto aN
	}
	ag = X
aO:
	ev = m.G1
	if ev == 2 {
		goto aP
	}
	bZ = bY
aQ:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto aR
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	b0 = eE & 8
aS:
	if b0 != 0 {
		goto aT
	}
	b1 = 1
aU:
	bi = 0
	eF = m.G1
	if base.B2i32(eF == bi)|base.B2i32(bZ == bi) != 0 {
		goto aV
	}
	b2 = bi
aW:
	if b2 != 0 {
		goto aX
	}
	b3 = ag
aY:
	eI = m.G1
	if eI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b6 = 1
	eT = m.G1
	if eT == b6 {
		h = c
		i = L
		j = aA
		k = aB
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = b6
		goto a
	}
	Y = b5
	goto B
aN:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ag = eu
	goto aO
a0:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bj
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + b4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ag
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + b4
	b5 = 0
	goto h
aP:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bZ = eB
	goto aQ
aR:
	b0 = bY
	goto aS
aT:
	b1 = eC
	goto aU
aV:
	b2 = b1
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	eG = Fn7422(m, bj, ag, bj)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto a0
	}
	b3 = eG
	goto aY
aZ:
	b5 = b3
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Y
	b7 = Y + 16
	aC = c + 8
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if eW&32 != 0 {
		goto a1
	}
	b8 = b7
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = b - 1
	Fn9474(m, eV+8, b8, eY)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	e0 = Fn9195(m, 16946600, 3, eZ+40)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e2 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e2) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn7981(m, b9)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	aa = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	e3 = base.B2i32(uint32(aa) <= uint32(Z))
	if e3 == 0 {
		goto a3
	}
	ca = (Z-aa)>>2 + 1
a4:
	cb = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	bk = int32(uint32(cb) >> 2)
	if bk != 0 {
		goto a5
	}
a6:
	if uint32(aa) <= uint32(Z) {
		goto a7
	}
	cd = (aa - Z) >> 2
a8:
	aD = (bk + 1073739776 - cd) << 2
c:
	*(*int32)(unsafe.Add(a, uint32(e1+28))) = aD
	ce = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cf+ce)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = e6
	N = e7
	D = e4
	O = c + ce
	P = e5
	goto D
a1:
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eX
	goto a2
a3:
	ca = (aa - Z) >> 2
	goto a4
a5:
	cc = 0
	if uint32(cb) < 8196 {
		aD = cc
		goto c
	}
	if uint32(bk-2048) < uint32(ca) {
		aD = cc
		goto c
	}
	goto a6
a7:
	cd = (Z-aa)>>2 + 1
	goto a8
E:
	cg = 0
	e9 = m.G1
	if e9 == 2 {
		goto a9
	}
	bl = D
	bm = P
	bn = aE
	bo = N
	bp = cg
ba:
	fj = m.G1
	if fj == 2 {
		goto bb
	}
	bq = cg
bc:
	fq = m.G1
	ch = 0
	if base.B2i32(fq == ch)|base.B2i32(bq == ch) != 0 {
		goto bd
	}
	aF = bp
be:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bq == 1) != 0 {
		goto bf
	}
bg:
	fv = m.G1
	if fv == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fF = m.G1
	if fF == 1 {
		h = c
		i = L
		j = aE
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 2
		goto a
	}
	ak = cl
	goto F
a9:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 20
	fd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(ai)))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bl = fe
	bm = ff
	bn = fg
	bo = fh
	bp = fi
	goto ba
j:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ck
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cj
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 20
	cl = 0
	goto i
bb:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bq = fp
	goto bc
bd:
	m.StepsLeft = b - 1
	fr = Fn4485(m, 576)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cj = bp
		ck = 0
		goto j
	}
	aF = fr
	goto be
bf:
	m.StepsLeft = b - 1
	Fn9250(m, bl, aF, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fu = m.G1
	if fu == ci {
		cj = aF
		ck = ci
		goto j
	}
	goto bg
bh:
	cl = aF
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(O))) = ak
	goto H
I:
	m.StepsLeft = b - 1
	fI = Fn9257(m, ak)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = L
		j = ak
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 3
		goto a
	}
	aG = fI
	goto J
K:
	m.StepsLeft = b - 1
	fL = Fn5382(m, c, aG, L)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = c
		i = L
		j = aG
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 4
		goto a
	}
	E = fL
	goto L
M:
	fO = *(*int32)(unsafe.Add(a, _consts[58]))
	al = fO
	goto N
O:
	cm = fP
	goto P
Q:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 5) != 0 {
		goto bi
	}
	br = al
bj:
	fT = m.G1
	if fT == 0 {
		goto bk
	}
bl:
	ab = br
	goto R
bi:
	m.StepsLeft = b - 1
	fR = Fn7829(m, 16910732, 14)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		h = c
		i = L
		j = al
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 5
		goto a
	}
	br = fR
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[58])) = br
	goto bl
S:
	fV = *(*int32)(unsafe.Add(a, _consts[59]))
	aH = fV
	goto T
U:
	aI = 0
	fX = m.G1
	if fX == 2 {
		goto bm
	}
	W = aH
	an = ab
	cn = aI
	co = aI
	cp = aI
bn:
	f7 = m.G1
	if f7 == 2 {
		goto bo
	}
	aJ = aI
bp:
	ge = m.G1
	if ge == 0 {
		goto bq
	}
	ao = cn
	aK = co
	ap = cp
br:
	gg = m.G1
	if aK != 0 {
		goto bs
	}
	cs = 1
bt:
	if cs == 0 {
		aN = ao
		goto d
	}
	gh = m.G1
	ct = 0
	if base.B2i32(gh == ct)|base.B2i32(aJ == ct) != 0 {
		goto bu
	}
	aL = aK
bv:
	gk = m.G1
	if gk == 0 {
		goto bw
	}
	aM = ao
	bs = aL
bx:
	gn = m.G1
	if gn == 0 {
		goto by
	}
	ac = aM
bz:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aJ == 1) != 0 {
		goto bA
	}
	bt = bs
bB:
	gs = m.G1
	if bt != 0 {
		goto bC
	}
	cv = 1
bD:
	if cv == 0 {
		bu = ac
		goto k
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aJ == 2) != 0 {
		goto bE
	}
	cw = W
bF:
	gw = m.G1
	if cw|gw == 0 {
		aN = ac
		goto d
	}
	bu = ac
k:
	gx = m.G1
	if gx != 0 {
		goto bG
	}
	cx = 6
bH:
	aN = cx
d:
	gy = m.G1
	if gy == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gI = m.G1
	if gI == 1 {
		h = c
		i = aH
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 6
		goto a
	}
	by = cy
	goto V
bm:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(am)))
	f3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	W = f2
	an = f6
	cn = f3
	co = f4
	cp = f5
	goto bn
e:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bx
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = ap
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	cy = 0
	goto l
bo:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	aJ = gd
	goto bp
bq:
	gf = m.G0
	cq = gf - 16
	m.G0 = cq
	cr = 0
	ao = cr
	aK = base.B2i32(W == cr)
	ap = cq
	goto br
bs:
	cs = gg
	goto bt
bu:
	m.StepsLeft = b - 1
	gi = Fn8439(m, W, an, ap)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bv = ao
		bw = aK
		bx = 0
		goto e
	}
	aL = gi
	goto bv
bw:
	gl = base.B2i32(aL == 0)
	if aL == 0 {
		aN = ao
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aM = base.B2i32(gm != 10)
	bs = gl
	goto bx
by:
	if aM != 0 {
		bu = aM
		goto k
	}
	ac = 0
	goto bz
bA:
	m.StepsLeft = b - 1
	gq = Fn8420(m, W, an, 0)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gr = m.G1
	if gr == cu {
		bv = ac
		bw = bs
		bx = cu
		goto e
	}
	bt = gq
	goto bB
bC:
	cv = gs
	goto bD
bE:
	m.StepsLeft = b - 1
	gu = Fn8418(m, W, an)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bv = ac
		bw = bt
		bx = 2
		goto e
	}
	cw = gu
	goto bF
bG:
	cx = bu
	goto bH
bI:
	m.G0 = ap + 16
	cy = aN
	goto l
W:
	bz = by
	goto X
Y:
	if bz != 0 {
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, _consts[59]))
	aO = gL
	goto Z
aa:
	gN = m.G1
	if gN == 2 {
		goto bJ
	}
	aP = aO
	bA = ab
bK:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto bL
	}
	cA = 0
bM:
	if base.B2i32(gU == 0)|base.B2i32(cA == 0) != 0 {
		goto bN
	}
	cC = aP
bO:
	g4 = m.G1
	if g4 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	he = m.G1
	if he == 1 {
		h = c
		i = aO
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 7
		goto a
	}
	F = cE
	goto ab
bJ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 8
	gR = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cz)))
	gT = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aP = gS
	bA = gT
	goto bK
bQ:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = bB
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bA
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	cE = 0
	goto m
bL:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cA = g1
	goto bM
bN:
	cB = 1
	bB = 0
	m.StepsLeft = b - 1
	g2 = Fn8429(m, aP, bA, cB, bB, bB)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == cB {
		goto bQ
	}
	cC = g2
	goto bO
bP:
	cE = cC
	goto m
ac:
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg&31 != 8 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cF = aQ + 380
	cG = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ+176)))
	bC = *(*int32)(unsafe.Add(a, uint32(cF)))
	cI = bC << 2
	hh = *(*int32)(unsafe.Add(a, uint32(aQ+388)))
	hi = *(*int32)(unsafe.Add(a, uint32(cI+hh-4)))
	cJ = cG + hi
	cK = base.B2i32(cH == cJ)
	aR = bC - cK
	aS = bC
	aT = cI
	K = cF
	S = cG
	T = cH
	Q = cJ
	U = cK
	goto ad
ae:
	cL = 0
	hk = m.G1
	if hk == 2 {
		goto bR
	}
	aU = aR
	cN = cL
bS:
	hr = m.G1
	if hr == 2 {
		goto bT
	}
	cO = cL
bU:
	hy = m.G1
	if hy == 0 {
		goto bV
	}
	bD = cN
bW:
	hA = m.G1
	cP = 0
	if base.B2i32(hA == cP)|base.B2i32(cO == cP) != 0 {
		goto bX
	}
	cQ = aU
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hN = m.G1
	if hN == 1 {
		h = c
		i = aR
		j = aS
		k = aT
		l = D
		n = K
		o = F
		p = C
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = z
		w = A
		x = B
		y = 8
		goto a
	}
	R = cS
	goto af
bR:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(cM)))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aU = hp
	cN = hq
	goto bS
b0:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aU
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bD
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 8
	cS = 0
	goto n
bT:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	cO = hx
	goto bU
bV:
	hz = *(*int32)(unsafe.Add(a, _consts[13]))
	bD = hz
	goto bW
bX:
	m.StepsLeft = b - 1
	hB = Fn2958(m, bD, aU)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto b0
	}
	cQ = hB
	goto bY
bZ:
	cS = cQ
	goto n
ag:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = base.B2i32(hP == 1)
	goto ah
ai:
	if aV != 0 {
		bI = aV
		a2 = aS
		a3 = aT
		a4 = D
		a5 = z
		a6 = A
		a7 = B
		goto at
	}
	cT = 4
	cU = 0
	ar = K + 8
	as = c + 100
	goto aj
al:
	hS = *(*int32)(unsafe.Add(a, uint32(ar)))
	cY = ad + hS
	cZ = *(*int32)(unsafe.Add(a, uint32(cY-4)))
	hT = *(*int32)(unsafe.Add(a, uint32(cY)))
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = hT - cZ
	ae = hU
	af = S + cZ
	goto am
an:
	c0 = 0
	hW = m.G1
	if hW == 2 {
		goto b1
	}
	aY = af
	bE = aW
	bF = ae
	c1 = c0
b2:
	h5 = m.G1
	if h5 == 2 {
		goto b3
	}
	c2 = c0
b4:
	ic = m.G1
	if ic == 0 {
		goto b5
	}
	bG = c1
b6:
	ie = m.G1
	c3 = 0
	if base.B2i32(ie == c3)|base.B2i32(c2 == c3) != 0 {
		goto b7
	}
	c4 = aY
b8:
	ii = m.G1
	if ii == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	is = m.G1
	if is == 1 {
		h = c
		i = aW
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 9
		goto a
	}
	a0 = c5
	goto ao
b1:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 16
	h0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h1
	bE = h2
	bF = h3
	c1 = h4
	goto b2
ca:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bG
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	c5 = 0
	goto o
b3:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	c2 = ib
	goto b4
b5:
	id = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = id
	goto b6
b7:
	m.StepsLeft = b - 1
	ig = Fn7417(m, bG, aY, bE, bF)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto ca
	}
	c4 = ig
	goto b8
b9:
	c5 = c4
	goto o
ap:
	m.StepsLeft = b - 1
	iu = Fn2972(m, R, a0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		h = c
		i = a0
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 10
		goto a
	}
	c6 = iu
	goto aq
ar:
	c7 = ad + 4
	bH = 1
	a1 = at + bH
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	c9 = base.B2i32(uint32(a1) < uint32(c8-bH))
	if uint32(a1) < uint32(c8-bH) {
		cV = c9
		ad = c7
		at = a1
		cW = ae
		cX = af
		goto ak
	}
	da = c9
	db = c7
	dc = a1
	goto as
au:
	if U != 0 {
		dj = c
		dk = bI
		goto aA
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c+100)))
	a8 = iy
	au = T - Q
	goto av
aw:
	dd = 0
	iA = m.G1
	if iA == 2 {
		goto cb
	}
	ba = Q
	bJ = au
	bK = a8
	de = dd
cc:
	iJ = m.G1
	if iJ == 2 {
		goto cd
	}
	df = dd
ce:
	iQ = m.G1
	if iQ == 0 {
		goto cf
	}
	bL = de
cg:
	iS = m.G1
	dg = 0
	if base.B2i32(iS == dg)|base.B2i32(df == dg) != 0 {
		goto ch
	}
	dh = ba
ci:
	iV = m.G1
	if iV == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i5 = m.G1
	if i5 == 1 {
		h = a8
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 11
		goto a
	}
	bc = di
	goto ax
cb:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(a9)))
	iG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = iF
	bJ = iG
	bK = iH
	de = iI
	goto cc
ck:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bL
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 16
	di = 0
	goto p
cd:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	df = iP
	goto ce
cf:
	iR = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = iR
	goto cg
ch:
	m.StepsLeft = b - 1
	iT = Fn7417(m, bL, ba, bJ, bK)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		goto ck
	}
	dh = iT
	goto ci
cj:
	di = dh
	goto p
ay:
	m.StepsLeft = b - 1
	i7 = Fn2972(m, R, bc)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		h = bc
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 12
		goto a
	}
	goto az
aB:
	m.StepsLeft = b - 1
	ja = Fn4667(m, F, X, R)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		h = dj
		i = dk
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 13
		goto a
	}
	goto b
aC:
	m.G0 = ay + 16
	m.StepsLeft = b
	return E
}
func Fn5664(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, c1, c2, c3, c4, c5, z, c6, c7, c8, c9, da, db, dc, dd, de int32
	var b, bv, bw, bx, by, bz, f, d, e, df, dg, dh, di, dj, dk, dl int32
	var l, dm, dn, bA, bB, n, aO, g, do, an, P, bC, dp, bD, dq, aP int32
	var bE, dr, ds, bF, ao, h, i, dt, du, dv, C, dw, bG, aQ, dx, dy int32
	var dz, dA, dB, ap, dC, dD, dE, dF, aq, aR, aS, aT, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, bH, bI, dO, dP, bJ, dQ, dR, dS, dT, dU, dV, dW int32
	var ar, dX, dY, dZ, bK, d0, j, d1, bL, bM, d2, bN, R, d3, bO, bP int32
	var aU, d4, bQ, d5, S, aV, d6, bR, aW, as, k, d7, bS, bT, d8, aX int32
	var d9, ea, eb, ec, ed, aY, ee, ef, eg, T, bU, bV, eh, ei, ej, ek int32
	var el, em, en, bW, eo, bX, ep, at, au, eq, bY, aZ, er, es, F, et int32
	var a0, bZ, eu, b0, b1, ev, ew, ex, ey, ez, eA, a1, eB, eC, eD, b2 int32
	var b3, eE, b4, eF, eG, b5, av, b6, G, eH, eI, aw, D, eJ, eK, eL int32
	var eM, eN, eO, ax, eP, eQ, eR, eS, ay, a2, a3, a4, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, b7, b8, e1, e2, b9, e3, e4, e5, e6, e7, e8, e9 int32
	var az, fa, fb, fc, ca, fd, E, fe, cb, ff, fg, aA, fh, a5, fi, fj int32
	var fk, fl, fm, cc, fn, fo, aB, cd, fp, fq, fr, fs, ft, fu, fv, ce int32
	var fw, cf, H, cg, fx, fy, fz, ch, fA, fB, a6, fC, ci, fD, fE, fF int32
	var fG, fH, fI, fJ, cj, fK, fL, fM, ck, fN, cl, fO, a7, U, fP, cm int32
	var fQ, cn, co, A, aC, aD, aE, aF, V, aG, fR, cp, fS, cq, fT, fU int32
	var a8, fV, fW, cr, aH, a9, fX, cs, fY, fZ, ct, cu, cv, f0, f1, cw int32
	var cx, ba, bb, W, aI, bc, aJ, aK, f2, cy, bd, be, cz, f3, f4, X int32
	var o, I, J, K, L, N, O, f5, cA, cB, cC, bf, f6, f7, f8, cD int32
	var Y, Z, aa, ab, ac, ad, ae, Q, f9, cE, bg, bh, bi, bj, bk, bl int32
	var bm, ga, gb, aL, gc, gd, ge, af, ag, ah, ai, aj, ak, al, am, gf int32
	var cF, gg, gh, gi, gj, gk, gl, gm, cG, gn, gp, gq, gr, gs, gt, gu int32
	var cH, gv, gw, bn, gx, cI, cJ, gy, gz, gA, gB, gC, gD, gE, cK, gF int32
	var gG, gH, gI, gJ, gK, gL, cL, bo, cM, bp, bq, br, bs, bt, gM, gN int32
	var aM, aN, gO, gP, gQ, cN, cO, cP, cQ, cR, cS, cT, cU, gR, cV, gS int32
	var gT, gU, gV, gW, gX, gY, cW, gZ, g0, g1, g2, g3, g4, g5, cX, g6 int32
	var g7, bu, g8, cY, cZ, g9, ha, hb, hc, hd, he, hf, c0, hg, hh, hi int32
	var hj, hk, hl, hm, p, q, r, s, t, u, v, w, x, hn, ho, hp int32
	var hq, hr, hs, B, ht, hu, hv int32
	y = 0
	c1 = m.G1
	if c1 == 2 {
		goto m
	}
	b = l0
	bv = y
	bw = y
	bx = y
	by = y
	bz = y
	f = y
	d = y
	e = y
n:
	df = m.G1
	if df == 2 {
		goto o
	}
	l = y
p:
	dm = m.G1
	if dm == 0 {
		goto q
	}
	n = bv
	aO = bw
	g = bz
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	ao = aO
	h = bx
	i = by
t:
	dt = m.G1
	if dt == 0 {
		goto u
	}
	C = ao
v:
	dw = m.G1
	bG = 0
	if base.B2i32(dw == bG)|base.B2i32(l == bG) != 0 {
		goto w
	}
	j = n
x:
	d1 = m.G1
	if d1 == 0 {
		goto y
	}
	S = j
	aV = C
z:
	d6 = m.G1
	if d6 == 0 {
		goto A
	}
	as = aV
	k = h
B:
	d7 = m.G1
	if d7|as == 0 {
		goto C
	}
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	b4 = i
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	b5 = S
G:
	av = b5
	b6 = as
	G = b4
H:
	eH = m.G1
	if eH == 0 {
		goto I
	}
	aw = b6
	D = f
J:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	E = av
L:
	fe = m.G1
	if fe == 0 {
		goto M
	}
	aA = aw
N:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	cl = aA
P:
	fO = m.G1
	if fO == 0 {
		goto Q
	}
	A = E
	aC = cl
	aD = k
	aE = G
	aF = D
	V = d
	aG = e
R:
	fR = m.G1
	if aC != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	aH = aE
	a9 = V
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	cw = aC
	cx = aD
X:
	ba = A
	bb = cw
	W = cx
	aI = aH
	bc = aF
	aJ = a9
	aK = aG
f:
	f2 = m.G1
	if f2 == 0 {
		goto Y
	}
	X = b
	o = ba
	I = bb
	J = W
	K = aI
	L = bc
	N = aJ
	O = aK
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	bf = X
aa:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(l == 5) != 0 {
		goto ab
	}
	cD = bf
ac:
	Y = o
	Z = I
	aa = J
	ab = K
	ac = L
	ad = N
	ae = O
	Q = cD
c:
	f9 = m.G1
	if f9 == 0 {
		goto ad
	}
	cE = Q
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
	bl = ad
	bm = ae
ae:
	ga = m.G1
	if ga == 0 {
		goto af
	}
	aL = cE
ag:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
ai:
	ge = m.G1
	if ge == 0 {
		goto aj
	}
	af = aL
	ag = bg
	ah = bh
	ai = bi
	aj = bj
	ak = bk
	al = bl
	am = bm
d:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(l == 7) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	cL = af
	bo = ag
	cM = ah
	bp = ai
	bq = aj
	br = ak
	bs = al
	bt = am
an:
	gM = m.G1
	if gM == 0 {
		goto ao
	}
	aM = cL
	aN = cM
ap:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(l == 8) != 0 {
		goto aq
	}
ar:
	gQ = m.G1
	if gQ == 0 {
		goto as
	}
	cN = aM
	cO = bo
	cP = aN
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
at:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(l == 9) != 0 {
		goto au
	}
av:
	hm = m.G1
	if hm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	da = *(*int32)(unsafe.Add(a, uint32(z)+20))
	db = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	de = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b = c6
	bv = de
	bw = c7
	bx = c8
	by = da
	bz = c9
	f = db
	d = dc
	e = dd
	goto n
a:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = x
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = w
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 36
	m.StepsLeft = c
	return 0
o:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	l = dl
	goto p
q:
	dn = m.G0
	bA = dn - 32
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	n = bB
	aO = base.B2i32(bB == 0)
	g = bA
	goto r
s:
	if aO != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&31 != 5 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dp = base.B2i32(bC <= P)
	if bC <= P {
		af = b
		ag = n
		ah = dp
		ai = an
		aj = P
		ak = f
		al = d
		am = e
		goto d
	}
	bD = n + 16
	if an&8192 != 0 {
		goto ax
	}
	aP = bD
ay:
	bE = b + 20
	*(*int32)(unsafe.Add(a, uint32(bE))) = P + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP+P))))
	Y = aP
	Z = bE
	aa = an
	ab = P
	ac = f
	ad = d
	ae = e
	Q = dr
	goto c
e:
	ds = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = base.B2i32(0 < bF)
	h = ds
	i = bF
	goto t
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	aP = dq
	goto ay
u:
	if ao != 0 {
		S = n
		aV = ao
		goto z
	}
	du = base.B2i32(0 < h)
	if 0 < h {
		ba = n
		bb = du
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, _consts[60]))
	C = dv
	goto v
w:
	aQ = 0
	dx = m.G1
	if dx == 2 {
		goto az
	}
	aq = n
	aR = C
	aS = aQ
	aT = aQ
aA:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	bH = aQ
aC:
	if base.B2i32(dG == 0)|base.B2i32(bH == 0) != 0 {
		goto aD
	}
	bJ = aq
aE:
	dQ = m.G1
	if dQ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		p = b
		q = n
		r = C
		s = h
		t = i
		u = f
		v = d
		w = e
		x = 0
		goto a
	}
	j = bK
	goto x
az:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dC
	aR = dD
	aS = dE
	aT = dF
	goto aA
aG:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aT
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bK = 0
	goto g
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bH = dN
	goto aC
aD:
	bI = 1
	m.StepsLeft = c - 1
	dO = Fn8540(m, aq, aR, aS, aT, bI)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == bI {
		goto aG
	}
	bJ = dO
	goto aE
aF:
	bK = bJ
	goto g
y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	bM = base.B2i32(bL == 0)
	if bL == 0 {
		cL = bM
		bo = j
		cM = C
		bp = h
		bq = i
		br = f
		bs = d
		bt = e
		goto an
	}
	if j == 2 {
		cN = bM
		cO = j
		cP = C
		cQ = h
		cR = i
		cS = f
		cT = d
		cU = e
		goto at
	}
	d2 = base.B2i32(j == 0)
	if j == 0 {
		X = d2
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bN = j & 3
	if bN != 0 {
		X = bN
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	d3 = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		X = R
		o = j
		I = d3
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bP = base.B2i32(bO <= 0)
	if bO <= 0 {
		X = R
		o = j
		I = bP
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	aU = j + 16
	if R&8192 != 0 {
		goto aH
	}
	bQ = aU
aI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	Y = aU
	Z = bP
	aa = h
	ab = i
	ac = f
	ad = d
	ae = e
	Q = d5
	goto c
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	bQ = d4
	goto aI
A:
	if h != 0 {
		ba = S
		bb = aV
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < bR {
		goto aJ
	}
	aW = bR
aK:
	as = base.B2i32(aW+1073741824 < 0)
	k = aW
	goto B
aJ:
	aW = i
	goto aK
C:
	bS = 1
	bT = k << (uint(bS) % 32)
	av = S
	b6 = bT
	G = bT | bS
	goto H
D:
	aX = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	T = k
	bU = aX
	bV = aX
aM:
	eh = m.G1
	if eh == 2 {
		goto aN
	}
	bW = aX
aO:
	eo = m.G1
	if eo == 0 {
		goto aP
	}
	at = bU
	au = bV
aQ:
	eq = m.G1
	bY = 0
	if base.B2i32(eq == bY)|base.B2i32(bW == bY) != 0 {
		goto aR
	}
	F = at
aS:
	et = m.G1
	if et == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = 1
	eE = m.G1
	if eE == b3 {
		p = b
		q = S
		r = as
		s = k
		t = i
		u = f
		v = d
		w = e
		x = b3
		goto a
	}
	b4 = b2
	goto E
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aY)))
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	T = ee
	bU = ef
	bV = eg
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = au
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	b2 = 0
	goto h
aN:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bW = en
	goto aO
aP:
	bX = T >> 31
	ep = *(*int32)(unsafe.Add(a, _consts[49]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn3147(m, at, aZ, aZ)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == aZ {
		goto aU
	}
	F = er
	goto aS
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0&16384 != 0 {
		goto aV
	}
	eu = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = au
	b0 = a0
	b1 = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = b1
	if T < 0 {
		goto aX
	}
aY:
	b2 = F
	goto h
aV:
	bZ = a0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	b0 = bZ
	b1 = au
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(F))) = b0 & -8193
	goto aY
F:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = eG
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	eI = *(*int32)(unsafe.Add(a, _consts[61]))
	aw = g + 24
	D = eI
	goto J
K:
	eK = m.G1
	if eK == 2 {
		goto aZ
	}
	ay = av
	a2 = D
	a3 = 1
	a4 = aw
a0:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto a1
	}
	b7 = 0
a2:
	if base.B2i32(eT == 0)|base.B2i32(b7 == 0) != 0 {
		goto a3
	}
	b9 = ay
a4:
	e3 = m.G1
	if e3 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		p = b
		q = av
		r = aw
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 2
		goto a
	}
	E = ca
	goto L
aZ:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = eP
	a2 = eQ
	a3 = eR
	a4 = eS
	goto a0
a6:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	ca = 0
	goto i
a1:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b7 = e0
	goto a2
a3:
	b8 = 1
	m.StepsLeft = c - 1
	e1 = Fn8540(m, ay, a2, a3, a4, b8)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == b8 {
		goto a6
	}
	b9 = e1
	goto a4
a5:
	ca = b9
	goto i
M:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	ff = base.B2i32(cb == 0)
	if cb == 0 {
		cE = b
		bg = E
		bh = ff
		bi = k
		bj = G
		bk = D
		bl = d
		bm = e
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	fg = base.B2i32(E == 2)
	if E == 2 {
		af = b
		ag = E
		ah = fg
		ai = k
		aj = G
		ak = D
		al = d
		am = e
		goto d
	}
	aA = g + 28
	goto N
O:
	a5 = 0
	fi = m.G1
	if fi == 2 {
		goto a7
	}
	aB = aA
	cd = a5
a8:
	fp = m.G1
	if fp == 2 {
		goto a9
	}
	ce = a5
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	H = cd
	cg = a5
bc:
	fx = m.G1
	if fx == 0 {
		goto bd
	}
be:
	fz = m.G1
	ch = 0
	if base.B2i32(fz == ch)|base.B2i32(ce == ch) != 0 {
		goto bf
	}
	a6 = H
bg:
	fC = m.G1
	if fC == 0 {
		goto bh
	}
bi:
	ci = a6
bj:
	fD = m.G1
	if fD == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fN = m.G1
	if fN == 1 {
		p = b
		q = E
		r = aA
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 3
		goto a
	}
	cl = ck
	goto P
a7:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cc)))
	fo = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aB = fn
	cd = fo
	goto a8
bl:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	ck = 0
	goto j
a9:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	ce = fv
	goto ba
bb:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	H = cf
	cg = base.B2i32(cf == 0)
	goto bc
bd:
	if cg != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if fy&31 == 5 {
		ci = H
		goto bj
	}
k:
	goto be
bf:
	m.StepsLeft = c - 1
	fA = Fn5985(m, H, 5, 16859653, 3377)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bl
	}
	a6 = fA
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6
	goto bi
bk:
	ck = ci
	goto j
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	U = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	fP = base.B2i32(U < k)
	if U < k {
		af = b
		ag = U
		ah = fP
		ai = k
		aj = a7
		ak = D
		al = d
		am = e
		goto d
	}
	cm = b + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	A = U
	aC = base.B2i32(U <= co)
	aD = cm
	aE = a7
	aF = co
	V = fQ
	aG = cn
	goto R
S:
	cp = fR
	goto T
U:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(l == 4) != 0 {
		goto bm
	}
	a8 = V
bn:
	fV = m.G1
	if fV != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = A
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8
	fW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cr = fW
bp:
	aH = cr
	a9 = a8
	goto V
bm:
	cq = 1
	m.StepsLeft = c - 1
	fT = Fn4504(m, V, A, cq, aF)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == cq {
		p = b
		q = A
		r = aC
		s = aD
		t = aE
		u = aF
		v = V
		w = aG
		x = 4
		goto a
	}
	a8 = fT
	goto bn
bo:
	cr = aE
	goto bp
W:
	cs = aH + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fY&32 != 0 {
		goto bq
	}
	ct = cs
br:
	if A == 0 {
		goto l
	}
	if A == 0 {
		goto l
	}
	base.MemoryCopy(m, a9, ct, A)
l:
	cu = b + 12
	*(*int32)(unsafe.Add(a, uint32(cu))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	cv = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cv
	f0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = f1
	cx = f0
	goto X
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fZ
	goto br
Y:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W - cy
	bd = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	cz = be + cy
	*(*int32)(unsafe.Add(a, uint32(bd))) = cz
	f3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(be+f3))))
	Y = be
	Z = bd
	aa = W
	ab = aI
	ac = cz
	ad = aJ
	ae = aK
	Q = f4
	goto c
Z:
	cA = 1
	cB = 0
	cC = base.B2i32(o&cA == cB)
	if cC == cB {
		Y = o
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		Q = o >> (uint(cA) % 32)
		goto c
	}
	bf = cC
	goto aa
ab:
	m.StepsLeft = c - 1
	f7 = Fn5792(m, o)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		p = bf
		q = o
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	cD = f7
	goto ac
ad:
	m.G0 = g + 32
	m.StepsLeft = c
	return Q & 255
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = 16902110
	gb = *(*int32)(unsafe.Add(a, _consts[57]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn3887(m, aL, 16812421, g)
	a = m.M
	c = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		p = aL
		q = bg
		r = bh
		s = bi
		t = bj
		u = bk
		v = bl
		w = bm
		x = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cF = 0
	gg = m.G1
	if gg == 2 {
		goto bs
	}
	cG = cF
bt:
	gn = m.G1
	if gn == 2 {
		goto bu
	}
	cH = cF
bv:
	gv = m.G1
	if gv == 0 {
		goto bw
	}
	bn = cG
bx:
	gx = m.G1
	cI = 0
	if base.B2i32(gx == cI)|base.B2i32(cH == cI) != 0 {
		goto by
	}
bz:
	gz = m.G1
	if gz == 0 {
		goto bA
	}
bB:
	gK = m.G1
	if gK == 1 {
		p = af
		q = ag
		r = ah
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = 7
		goto a
	}
	goto al
bs:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cG = gm
	goto bt
bC:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cJ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + cK
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bn
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + cK
	goto bB
bu:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cH = gu
	goto bv
bw:
	gw = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = gw
	goto bx
by:
	cJ = 0
	m.StepsLeft = c - 1
	Fn3887(m, bn, 16787638, cJ)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16866561
	gN = *(*int32)(unsafe.Add(a, _consts[57]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn3887(m, aN, 16812421, aM)
	a = m.M
	c = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		p = aM
		q = bo
		r = aN
		s = bp
		t = bq
		u = br
		v = bs
		w = bt
		x = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cV = 0
	gS = m.G1
	if gS == 2 {
		goto bD
	}
	cW = cV
bE:
	gZ = m.G1
	if gZ == 2 {
		goto bF
	}
	cX = cV
bG:
	g6 = m.G1
	if g6 == 0 {
		goto bH
	}
	bu = cW
bI:
	g8 = m.G1
	cY = 0
	if base.B2i32(g8 == cY)|base.B2i32(cX == cY) != 0 {
		goto bJ
	}
bK:
	ha = m.G1
	if ha == 0 {
		goto bL
	}
bM:
	hl = m.G1
	if hl == 1 {
		p = cN
		q = cO
		r = cP
		s = cQ
		t = cR
		u = cS
		v = cT
		w = cU
		x = 9
		goto a
	}
	goto av
bD:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cW = gY
	goto bE
bN:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + c0
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bu
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + c0
	goto bM
bF:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cX = g5
	goto bG
bH:
	g7 = *(*int32)(unsafe.Add(a, _consts[62]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn3887(m, bu, 16900681, cZ)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bN
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6508(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bQ, bR, bS, bT, bU, A, bV, bW, bX, bY, bZ, b0, b1, E, z int32
	var aT, O, P, aU, at, b2, b3, b4, b5, b6, b7, b8, Q, b9, aV, R int32
	var F, ca, aW, au, cb, aX, av, cc, cd, ce, cf, cg, aw, ch, ci, cj int32
	var S, aY, aZ, ck, cl, cm, cn, co, cp, cq, a0, cr, cs, a1, ax, y int32
	var ct, ay, a2, az, a3, a4, cu, G, a5, cv, aA, aB, cw, cx, aC, a6 int32
	var a7, cy, a8, a9, cz, aD, cA, ba, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, aE, cK, cL, cM, cN, cO, bb, cP, T, U, cQ, bc, bd, V, be int32
	var W, bf, H, cR, cS, cT, X, cU, bg, cV, cW, bh, Y, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, cX, br, bs, cY, bt, bu, bv, bw, c, d int32
	var bx, e, f, by, h, i, cZ, c0, bz, c1, s, g, c2, c3, Z, c4 int32
	var c5, c6, aF, c7, c8, aa, c9, da, db, aG, dc, dd, ab, de, df, dg int32
	var aH, dh, di, ac, dj, dk, dl, aI, dm, dn, ad, do, dp, dq, aJ, dr int32
	var ds, ae, dt, du, dv, af, dw, dx, dy, ag, I, dz, aK, dA, dB, dC int32
	var dD, dE, J, dF, dG, dH, dI, dJ, bA, bB, bC, ah, ai, dK, dL, dM int32
	var dN, dO, dP, dQ, aL, dR, dS, bD, bE, bF, K, aM, dT, bG, aj, ak int32
	var dU, al, dV, dW, dX, bH, am, an, dY, bI, dZ, bJ, d0, d1, bK, bL int32
	var bM, bN, d2, d3, d4, d5, d6, d7, L, d8, d9, ea, eb, ec, aN, ao int32
	var ed, ee, ap, ef, eg, eh, aO, aq, ei, ej, ar, ek, el, em, N, bO int32
	var en, eo, D, ep, eq, er, es, as, et, eu, ev, aP, aQ, ew, ex, aR int32
	var ey, ez, u, v, w, t, x, eA, aS, bP, eB, j, k, l, n, o int32
	var p, q, r, eC, eD, eE, eF, eG, eH, B, eI, eJ, eK int32
	_ = cB
	C = 0
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	E = l0
	z = l1
	aT = C
	O = C
	P = C
	aU = C
	at = C
j:
	b2 = m.G1
	if b2 == 2 {
		goto k
	}
	Q = C
l:
	b9 = m.G1
	if b9 == 0 {
		goto m
	}
	R = aT
	F = aU
n:
	ca = m.G1
	if R != 0 {
		goto o
	}
	aW = 1
p:
	au = 0
	cb = m.G1
	if base.B2i32(cb == au)|base.B2i32(Q == au) != 0 {
		goto q
	}
	aX = au
r:
	if aX != 0 {
		goto s
	}
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	T = R
	U = at
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	bd = T
	V = O
	be = F
x:
	W = bd
	bf = P
	H = be
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	if cR == 0 {
		goto z
	}
	X = bf
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(Q == 1) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	bk = W
	bl = X
	bm = H
E:
	bn = bk
	bo = V
	bp = bl
	bq = bm
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	bt = bn
	bu = bo
	bv = bq
	bw = U
H:
	c = E
	d = z
	bx = bt
	e = Q
	f = bu
	by = bp
	h = bv
	i = bw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	s = bx
	g = by
K:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
	Z = s
M:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	c6 = m.G1
	if c6 == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aF = Z
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	aa = aF
R:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	db = m.G1
	if db == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aG = aa
U:
	dc = m.G1
	if dc == 0 {
		goto V
	}
	ab = aG
W:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	dg = m.G1
	if dg == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aH = ab
Z:
	dh = m.G1
	if dh == 0 {
		goto aa
	}
	ac = aH
ab:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	dl = m.G1
	if dl == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aI = ac
ae:
	dm = m.G1
	if dm == 0 {
		goto af
	}
	ad = aI
ag:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	dq = m.G1
	if dq == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	aJ = ad
aj:
	dr = m.G1
	if dr == 0 {
		goto ak
	}
	ae = aJ
al:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	dv = m.G1
	if dv == 0 {
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	af = ae
ao:
	dw = m.G1
	if dw == 0 {
		goto ap
	}
	ag = af
	I = g
aq:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	ec = m.G1
	if ec == 0 {
		u = c
		v = d
		w = e
		t = f
		x = I
		goto b
	}
	aN = ag
	ao = I
at:
	ed = m.G1
	if ed == 0 {
		goto au
	}
	ap = aN
av:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	eh = m.G1
	if eh == 0 {
		u = c
		v = d
		w = e
		t = f
		x = ao
		goto b
	}
	aO = ap
	aq = ao
ay:
	ei = m.G1
	if ei == 0 {
		goto az
	}
	ar = aO
aA:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	em = m.G1
	if em == 0 {
		u = c
		v = d
		w = e
		t = f
		x = aq
		goto b
	}
	N = ar
	bO = aq
aD:
	en = m.G1
	if en == 0 {
		goto aE
	}
	D = bO
aF:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	er = m.G1
	if er == 0 {
		goto aI
	}
	as = N
aJ:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	ev = m.G1
	if ev == 0 {
		u = c
		v = d
		w = e
		t = f
		x = D
		goto b
	}
	aP = as
	aQ = D
aM:
	ew = m.G1
	if ew == 0 {
		goto aN
	}
	aR = aP
aO:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	u = c
	v = d
	w = e
	t = f
	x = aQ
b:
	eA = m.G1
	if eA == 0 {
		goto aR
	}
c:
	m.StepsLeft = b
	return
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	E = bV
	z = bW
	aT = bX
	O = b1
	P = bY
	aU = bZ
	at = b0
	goto j
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = r
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	m.StepsLeft = b
	return
k:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	Q = b8
	goto l
m:
	if z == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z+32)))
	R = base.B2i32(aV == 0)
	F = aV
	goto n
o:
	aW = ca
	goto p
q:
	aX = aW
	goto r
s:
	av = 0
	cc = m.G1
	if cc == 2 {
		goto aS
	}
	S = F
	aY = av
	aZ = av
aT:
	ck = m.G1
	if ck == 2 {
		goto aU
	}
	a0 = av
aV:
	cr = m.G1
	if cr == 0 {
		goto aW
	}
	ax = aY
	y = aZ
aX:
	ct = m.G1
	if ct == 0 {
		goto aY
	}
	aD = ax
aZ:
	cA = m.G1
	ba = 0
	if base.B2i32(cA == ba)|base.B2i32(a0 == ba) != 0 {
		goto a0
	}
e:
	cD = m.G1
	if cD == 0 {
		goto a1
	}
f:
	cN = m.G1
	if cN == 1 {
		j = E
		k = z
		l = R
		n = O
		o = P
		p = F
		q = at
		r = 0
		goto a
	}
	goto t
aS:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	S = ch
	aY = cj
	aZ = ci
	goto aT
a2:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = S
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto f
aU:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	a0 = cq
	goto aV
aW:
	cs = m.G0
	a1 = cs - 16
	m.G0 = a1
	ax = base.B2i32(S == 0)
	y = a1
	goto aX
aY:
	if ax != 0 {
		goto e
	}
	ay = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a2 == ay {
		goto a3
	}
	G = a2
a4:
	a5 = G + 156
	if G != 0 {
		goto a5
	}
a6:
	aA = G
	aB = a5
g:
	m.StepsLeft = b - 1
	cw = Fn4342(m, aA)
	a = m.M
	b = m.StepsLeft
	aC = aB
	a6 = cw
a7:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aC
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if a7 != 0 {
		goto a8
	}
	a8 = 0
a9:
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+13)) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(a9)
	cz = a8 & 1
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(cz)
	aD = y + 4
	goto aZ
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(G+328)))
	aC = a5
	a6 = cx
	goto a7
a3:
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	a3 = 156
	if az == 0 {
		aA = ay
		aB = a3
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if a4 == 0 {
		aA = ay
		aB = a3
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	G = cu
	goto a4
a5:
	cv = *(*int32)(unsafe.Add(a, _consts[64]))
	if cv == 0 {
		goto ba
	}
	goto a6
a8:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	a8 = cy
	goto a9
a0:
	m.StepsLeft = b - 1
	cB = Fn7370(m, S, 2451, aD)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto a2
	}
	goto e
a1:
	m.G0 = y + 16
	goto f
u:
	bb = z + 20
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = base.B2i32(cP == 0)
	U = bb
	goto v
w:
	if T != 0 {
		bn = T
		bo = O
		bp = P
		bq = F
		goto F
	}
	bc = 0
	bd = bc
	V = z + 16
	be = bc
	goto x
z:
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	cT = *(*int32)(unsafe.Add(a, uint32(H+cS)))
	X = cT
	goto A
B:
	m.StepsLeft = b - 1
	Fn4408(m, E, X)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cV = m.G1
	if cV == bg {
		j = E
		k = z
		l = W
		n = V
		o = X
		p = H
		q = U
		r = bg
		goto a
	}
	goto C
D:
	bh = H + 4
	Y = W + 1
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	bj = base.B2i32(uint32(Y) < uint32(bi))
	if uint32(Y) < uint32(bi) {
		W = Y
		bf = bj
		H = bh
		goto y
	}
	bk = Y
	bl = bj
	bm = bh
	goto E
G:
	br = z + 8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	cY = base.B2i32(bs == 0)
	if bs == 0 {
		goto c
	}
	bt = cY
	bu = br
	bv = 24
	bw = 0
	goto H
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = h + c0
	c1 = *(*int32)(unsafe.Add(a, uint32(bz-24)))
	s = bz
	g = c1
	goto K
L:
	switch g {
	case 0:
	case 1:
		af = s
		goto ao
	case 2:
		aJ = s
		goto aj
	case 3:
		aN = s
		ao = g
		goto at
	case 4:
		aO = s
		aq = g
		goto ay
	case 5:
		aF = s
		goto P
	case 6:
		aG = s
		goto U
	case 7:
		aH = s
		goto Z
	case 8:
		aI = s
		goto ae
	case 9:
		N = s
		bO = g
		goto aD
	case 10:
		aP = s
		aQ = g
		goto aM
	default:
		u = c
		v = d
		w = e
		t = f
		x = g
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = c3
	goto M
N:
	m.StepsLeft = b - 1
	Fn4408(m, c, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = c
		k = d
		l = Z
		n = f
		o = g
		p = h
		q = i
		r = 2
		goto a
	}
	goto O
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aa = c8
	goto R
S:
	m.StepsLeft = b - 1
	Fn4408(m, c, aa)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = c
		k = d
		l = aa
		n = f
		o = g
		p = h
		q = i
		r = 3
		goto a
	}
	goto T
V:
	dd = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ab = dd
	goto W
X:
	m.StepsLeft = b - 1
	Fn4408(m, c, ab)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = c
		k = d
		l = ab
		n = f
		o = g
		p = h
		q = i
		r = 4
		goto a
	}
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	ac = di
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4408(m, c, ac)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = c
		k = d
		l = ac
		n = f
		o = g
		p = h
		q = i
		r = 5
		goto a
	}
	goto ad
af:
	dn = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ad = dn
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4408(m, c, ad)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = c
		k = d
		l = ad
		n = f
		o = g
		p = h
		q = i
		r = 6
		goto a
	}
	goto ai
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	ae = ds
	goto al
am:
	m.StepsLeft = b - 1
	Fn4408(m, c, ae)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = c
		k = d
		l = ae
		n = f
		o = g
		p = h
		q = i
		r = 7
		goto a
	}
	goto an
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(af)))
	dy = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = dy
	I = dx
	goto aq
ar:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto bb
	}
	bA = aK
	bB = aK
	bC = I
	ah = ag
	ai = c
bc:
	dK = m.G1
	if dK == 2 {
		goto bd
	}
	aL = aK
be:
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	bD = bB
bg:
	bE = bA
	bF = bD
	K = bC
	aM = ah
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto bi
	}
	aj = bE
	ak = bF
bj:
	dU = m.G1
	al = 0
	dV = m.G1
	if base.B2i32(aj&base.B2i32(dU == al) == al)&(base.B2i32(dV == al)|base.B2i32(aL == al)) != 0 {
		goto bk
	}
bl:
	dX = m.G1
	if dX == 0 {
		goto bm
	}
	am = aj
	an = ak
bn:
	dY = m.G1
	bI = 0
	if am&base.B2i32(dY == bI) == bI {
		goto bo
	}
bp:
	d1 = m.G1
	if d1 == 0 {
		goto bq
	}
d:
	eb = m.G1
	if eb == 1 {
		j = c
		k = d
		l = ag
		n = f
		o = I
		p = h
		q = i
		r = 8
		goto a
	}
	goto as
bb:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bA = dJ
	bB = dI
	bC = dG
	ah = dH
	ai = dF
	goto bc
h:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bN
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bL
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	goto d
bd:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aL = dQ
	goto be
bf:
	dS = base.B2i32(ah <= 0)
	if ah <= 0 {
		goto d
	}
	bD = dS
	goto bg
bi:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = base.B2i32(bG == 0)
	ak = bG
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4408(m, ai, ak)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bL = aj
		bM = ak
		bN = 0
		goto h
	}
	goto bl
bm:
	bH = *(*int32)(unsafe.Add(a, uint32(K+4)))
	am = base.B2i32(bH == 0)
	an = bH
	goto bn
bo:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	goto bp
br:
	m.StepsLeft = b - 1
	Fn4408(m, ai, an)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	d0 = m.G1
	if d0 == bJ {
		bL = am
		bM = an
		bN = bJ
		goto h
	}
	goto bs
bq:
	bK = aM - 1
	if bK != 0 {
		bE = am
		bF = an
		K = K + 12
		aM = bK
		goto bh
	}
	goto d
au:
	ee = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	ap = ee
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4408(m, c, ap)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = c
		k = d
		l = ap
		n = f
		o = ao
		p = h
		q = i
		r = 9
		goto a
	}
	goto ax
az:
	ej = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	ar = ej
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4408(m, c, ar)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = c
		k = d
		l = ar
		n = f
		o = aq
		p = h
		q = i
		r = 10
		goto a
	}
	goto aC
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	D = eo
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4408(m, c, D)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = c
		k = d
		l = N
		n = f
		o = D
		p = h
		q = i
		r = 11
		goto a
	}
	goto aH
aI:
	es = *(*int32)(unsafe.Add(a, uint32(N+16)))
	as = es
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4408(m, c, as)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		j = c
		k = d
		l = as
		n = f
		o = D
		p = h
		q = i
		r = 12
		goto a
	}
	goto aL
aN:
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = ex
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4408(m, c, aR)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = c
		k = d
		l = aR
		n = f
		o = aQ
		p = h
		q = i
		r = 13
		goto a
	}
	goto aQ
aR:
	aS = i + 1
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	eB = base.B2i32(uint32(aS) < uint32(bP))
	if uint32(aS) < uint32(bP) {
		c = u
		d = v
		bx = eB
		e = w
		f = t
		by = x
		h = h + 56
		i = aS
		goto I
	}
	goto c
	goto c
}
func Fn6544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, gC, gD, gE, gF, gG, aa, gH, gI, gJ, gK, gL, j, l, dr, ds int32
	var D, gM, gN, gO, gP, gQ, gR, gS, d, gT, gU, dt, aD, r, gV, gW int32
	var du, dv, dw, dx, ab, gX, bC, gY, gZ, dy, aE, g0, bD, dz, g1, g2 int32
	var bE, dA, g3, g4, bF, dB, g5, g6, dC, aF, g7, bG, bH, G, bI, g8 int32
	var dD, g9, ha, ac, hb, dE, hc, hd, dF, he, aG, hf, hg, aH, hh, hi int32
	var hj, hk, hl, ad, hm, hn, ho, hp, hq, bJ, aI, dG, bK, dH, hr, hs int32
	var ht, hu, hv, hw, hx, bL, hy, dI, bM, bN, bO, hz, dJ, hA, hB, P int32
	var hC, dK, hD, hE, dL, bP, hF, dM, hG, hH, dN, dO, dP, hI, hJ, hK int32
	var hL, hM, hN, ae, hO, hP, hQ, dQ, hR, bQ, hS, s, hT, dR, hU, hV int32
	var B, dS, C, hW, dT, af, dU, dV, ag, hX, dW, ah, dX, dY, ai, hY int32
	var bR, aj, dZ, d0, ak, hZ, d1, d2, u, v, E, h0, aJ, bS, h1, d3 int32
	var d4, d5, d6, bT, bU, aK, Q, R, aL, d7, h2, d8, d9, ea, aM, al int32
	var h3, h4, bV, h5, eb, ec, ed, ee, h6, bW, h7, ef, bX, eg, eh, ei int32
	var ej, bY, aN, h8, h9, ia, aO, ib, ek, bZ, b0, ic, id, ie, el, am int32
	var an, ao, ig, aP, ih, aQ, ii, ij, ik, il, im, ap, in, io, ip, iq int32
	var ir, b1, aR, em, b2, en, is, it, iu, iv, iw, ix, iy, b3, iz, eo int32
	var b4, b5, b6, iA, ep, iB, iC, S, iD, eq, iE, iF, er, b7, iG, es int32
	var iH, iI, et, eu, ev, iJ, iK, iL, iM, iN, iO, aq, iP, iQ, iR, ew int32
	var iS, b8, iT, F, c, aS, k, iU, ex, iV, H, ey, iW, iX, iY, b9 int32
	var iZ, I, i0, i1, ez, i2, i3, i4, i5, i6, ca, i7, i8, i9, aT, J int32
	var eA, ja, jb, jc, jd, je, jf, jg, aU, jh, ji, cb, n, jj, eB, cc int32
	var jk, eC, jl, jm, aV, jn, jo, jp, aW, jq, jr, eD, js, cd, jt, aX int32
	var ce, ju, jv, jw, eE, jx, cf, cg, ch, jy, jz, jA, jB, jC, jD, ci int32
	var jE, jF, jG, eF, jH, cj, jI, ck, jJ, eG, jK, jL, jM, jN, jO, cl int32
	var jP, jQ, jR, aY, K, eH, jS, jT, jU, jV, jW, jX, jY, aZ, jZ, j0 int32
	var cm, o, j1, eI, cn, j2, eJ, j3, j4, a0, j5, j6, j7, a1, j8, j9 int32
	var eK, ka, co, kb, a2, cp, kc, kd, ke, eL, kf, cq, cr, cs, kg, kh int32
	var ki, kj, kk, kl, ct, km, kn, ko, eM, kp, cu, kq, cv, kr, eN, ks int32
	var kt, ku, kv, kw, cw, kx, ky, kz, a3, L, eO, kA, kB, kC, kD, kE int32
	var kF, kG, a4, kH, kI, cx, p, kJ, eP, cy, kK, eQ, kL, kM, a5, kN int32
	var kO, kP, a6, kQ, kR, eR, kS, cz, kT, a7, cA, kU, kV, kW, eS, kX int32
	var cB, cC, cD, kY, kZ, k0, k1, k2, k3, cE, k4, k5, k6, eT, k7, cF int32
	var k8, w, k9, a8, la, lb, ar, lc, ld, cG, le, eU, eV, eW, eX, lf int32
	var cH, lg, cI, lh, li, eY, eZ, a9, lj, lk, ll, cJ, lm, ba, ln, bb int32
	var lo, lp, lq, lr, ls, as, lt, lu, lv, lw, lx, cK, bc, e0, cL, e1 int32
	var ly, lz, lA, lB, lC, lD, lE, cM, lF, e2, cN, cO, cP, lG, e3, lH int32
	var lI, T, lJ, e4, lK, lL, e5, cQ, lM, e6, lN, lO, e7, e8, e9, lP int32
	var lQ, lR, lS, lT, lU, at, lV, lW, lX, fa, lY, cR, lZ, au, av, l2 int32
	var l3, l4, bd, l5, fb, l6, l7, l8, l9, ma, fc, mb, mc, x, U, md int32
	var me, mf, mg, mh, mi, mj, cS, mk, fd, ml, mm, fe, mn, mo, ff, mp int32
	var mq, fg, mr, fh, cT, ms, fi, mt, mu, cU, mv, fj, fk, mw, mx, fl int32
	var my, fm, be, mz, fn, fo, mA, mB, mC, mD, mE, mF, fp, mG, mH, mI int32
	var fq, mJ, cV, mK, bf, bg, mL, bh, mM, mN, mO, mP, mQ, bi, mR, mS int32
	var mT, mU, cW, fr, fs, ft, mV, mW, mX, mY, mZ, m0, m1, cX, m2, m3 int32
	var cY, m4, bj, bk, cZ, bl, m5, fu, m6, m7, bm, m8, m9, fv, fw, na int32
	var nb, fx, nc, fy, fz, nd, fA, fB, ne, nf, ng, nh, ni, nj, bn, nk int32
	var nl, nm, fC, nn, bo, no, fD, np, nq, nr, ns, nt, fE, nu, nv, y int32
	var V, nw, nx, ny, nz, nA, nB, nC, c0, nD, fF, nE, nF, fG, nG, nH int32
	var fH, nI, nJ, fI, nK, fJ, c1, nL, fK, nM, nN, c2, nO, fL, fM, nP int32
	var nQ, fN, nR, fO, bp, nS, fP, fQ, nT, nU, nV, nW, nX, nY, fR, nZ int32
	var n0, n1, fS, n2, c3, n3, q, c4, n4, n5, n6, c5, fT, fU, bq, n7 int32
	var fV, n8, n9, aw, oa, ob, ax, ay, oc, od, oe, br, of, fW, og, oh int32
	var oi, oj, ok, fX, ol, om, z, W, on, oo, op, oq, or, os, ot, c6 int32
	var ou, fY, ov, ow, fZ, ox, oy, f0, oz, oA, f1, oB, f2, c7, oC, f3 int32
	var oD, oE, c8, oF, f4, f5, oG, oH, f6, oI, f7, bs, oJ, f8, f9, oK int32
	var oL, oM, oN, oO, oP, ga, oQ, oR, oS, gb, oT, c9, oU, X, bt, bu int32
	var oV, gc, oW, oX, oY, oZ, o0, da, o1, o2, o3, N, O, gd, o4, o5 int32
	var o6, o7, o8, o9, pa, bv, pb, ge, Y, pc, bw, db, pd, gf, pe, pf int32
	var t, pg, gg, ph, pi, gh, pj, pk, bx, pl, pm, gi, pn, gj, dc, po int32
	var pp, gk, pq, dd, pr, gl, gm, ps, pt, pu, gn, by, pv, de, df, dg int32
	var dh, pw, px, py, pz, pA, pB, di, pC, pD, pE, gp, pF, dj, pG, bz int32
	var pH, bA, pI, pJ, pK, pL, pM, az, pN, pO, pP, pQ, pR, dk, bB, gq int32
	var dl, gr, pS, pT, pU, pV, pW, pX, pY, dm, pZ, gs, dn, do, dp, p0 int32
	var gt, p1, p2, Z, p3, gu, p4, p5, gv, dq, p6, gw, p7, p8, gx, gy int32
	var gz, p9, qa, qb, qc, qd, qe, aA, qf, qg, qh, gA, qi, gB, A, qj int32
	var e, f, g, h, i, qk, ql, qm, qn, qo, qp, aB, qq, qr, qs int32
	aC = 0
	gC = m.G1
	if gC == 2 {
		goto aa
	}
	j = l0
	l = l1
	dr = aC
	ds = aC
	D = aC
ab:
	gM = m.G1
	if gM == 2 {
		goto ac
	}
	d = aC
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	aD = dr
	r = ds
af:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
	G = j
	bI = aD
ah:
	g8 = m.G1
	dD = 0
	if base.B2i32(g8 == dD)|base.B2i32(d == dD) != 0 {
		goto ai
	}
	ac = bI
aj:
	hb = m.G1
	if ac != 0 {
		goto ak
	}
	dE = 1
al:
	if dE != 0 {
		goto am
	}
	s = G
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	aM = ac
	al = D
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bY = l
	aN = aM
ar:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 3) != 0 {
		goto as
	}
	aO = bY
at:
	ib = m.G1
	if aO != 0 {
		goto au
	}
	ek = 1
av:
	if ek == 0 {
		am = s
		an = aO
		ao = aN
		goto f
	}
	bZ = aO
	b0 = aN
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 4) != 0 {
		goto ax
	}
	el = s
ay:
	am = el
	an = bZ
	ao = b0
f:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	aP = am
aA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	b8 = aP
aC:
	iT = m.G1
	if iT == 0 {
		A = b8
		goto b
	}
	F = b8
	c = an
	aS = ao
	k = al
g:
	iU = m.G1
	ex = 1
	iV = m.G1
	if iV != 0 {
		goto aD
	}
	H = base.B2i32(F&ex == 0)
aE:
	if H != 0 {
		goto aF
	}
	ey = ex
aG:
	if ey != 0 {
		goto aH
	}
	I = F
aI:
	i0 = m.G1
	if i0 == 0 {
		goto aJ
	}
aK:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	cj = I
aM:
	jI = m.G1
	if jI == 0 {
		A = cj
		goto b
	}
	ck = cj
aN:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	cu = ck
aP:
	kq = m.G1
	if kq == 0 {
		A = cu
		goto b
	}
	cv = cu
aQ:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 9) != 0 {
		goto aR
	}
	cF = cv
aS:
	k8 = m.G1
	if k8 == 0 {
		A = cF
		goto b
	}
	w = cF
aT:
	k9 = m.G1
	if k9 != 0 {
		goto aU
	}
	a8 = w & 2
aV:
	la = m.G1
	if la == 0 {
		goto aW
	}
	ar = a8
aX:
	lc = m.G1
	if lc == 0 {
		goto aY
	}
	cI = ar
aZ:
	lh = m.G1
	if lh|cI == 0 {
		goto a0
	}
	a9 = cI
a1:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
	cJ = w
a3:
	lm = m.G1
	if lm == 0 {
		goto a4
	}
	ba = cJ
a5:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(d == 11) != 0 {
		goto a6
	}
	cR = ba
a7:
	lZ = m.G1
	if lZ == 0 {
		A = cR
		goto b
	}
	au = cR
	av = a9
r:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(d == 12) != 0 {
		goto a8
	}
	bd = au
a9:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 13) != 0 {
		goto ba
	}
	cV = bd
bb:
	mK = m.G1
	if mK == 0 {
		A = cV
		goto b
	}
	bf = cV
	bg = av
bc:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
	bo = bf
be:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
	c3 = bo
bg:
	n3 = m.G1
	if n3 == 0 {
		A = c3
		goto b
	}
	q = c3
	c4 = bg
s:
	n4 = m.G1
	if n4 == 0 {
		goto bh
	}
	bq = c4
bi:
	n7 = m.G1
	if n7 == 0 {
		goto bj
	}
	ax = bq
	ay = k
bk:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 16) != 0 {
		goto bl
	}
	br = q
bm:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(d == 17) != 0 {
		goto bn
	}
	c9 = br
bo:
	oU = m.G1
	if oU == 0 {
		A = c9
		goto b
	}
	X = c9
	bt = ax
	bu = ay
t:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(d == 18) != 0 {
		goto bp
	}
	dj = bt
bq:
	pG = m.G1
	if pG == 0 {
		goto br
	}
	bz = X
bs:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(d == 19) != 0 {
		goto bt
	}
	gB = bz
bu:
	A = gB
b:
	qj = m.G1
	if qj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aa)))
	gI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = gH
	l = gL
	dr = gI
	ds = gJ
	D = gK
	goto ab
a:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = i
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = h
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 20
	m.StepsLeft = b
	return 0
ac:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	d = gS
	goto ad
ae:
	gU = m.G0
	dt = gU + -64
	m.G0 = dt
	aD = base.B2i32(j&255 == 14)
	r = dt
	goto af
ag:
	if aD == 0 {
		goto bw
	}
	dx = aD
bx:
	ab = 0
	gX = m.G0
	bC = gX - 16
	if j == ab {
		goto h
	}
	if j&3 != 0 {
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)))
	if gY&31 != 20 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bH = gZ
u:
	G = bH
	bI = dx
	goto ah
bw:
	gW = base.B2i32(j == 0)
	if j == 0 {
		F = j
		c = l
		aS = gW
		k = D
		goto g
	}
	du = j & 3
	if du != 0 {
		F = j
		c = l
		aS = du
		k = D
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = base.B2i32(dv&31 != 20)
	if dv&31 != 20 {
		F = j
		c = l
		aS = dw
		k = D
		goto g
	}
	dx = dw
	goto bx
h:
	if 44799 < uint32(j) {
		goto by
	}
	dy = 8
bz:
	aE = int32(uint32(j) >> (uint(dy) % 32))
	if aE == 0 {
		bG = ab
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(g0) <= uint32(aE) {
		bG = ab
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = bD
	dz = bD + 20
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bD+16))))
	if g1&1 == 0 {
		goto bA
	}
	bE = dz
bB:
	dA = int32(uint32(aE) >> 9)
	g3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(g3) <= uint32(dA) {
		aF = ab
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(g4+dA<<2)))
	if bF == 0 {
		aF = ab
		goto w
	}
	dB = bF + 20
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+16))))
	if g5&1 != 0 {
		goto bC
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = g6
bD:
	aF = dC + aE&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bC + 12
	if aF == 0 {
		goto bE
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bG = g7
v:
	bH = bG
	goto u
by:
	dy = 12
	goto bz
bA:
	g2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	bE = g2
	goto bB
bC:
	dC = dB
	goto bD
bE:
	bH = 0
	goto u
ai:
	m.StepsLeft = b - 1
	g9 = Fn7562(m, G)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		e = G
		f = l
		g = bI
		h = D
		i = 0
		goto a
	}
	ac = g9
	goto aj
ak:
	dE = hb
	goto al
am:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 1) != 0 {
		goto bF
	}
	aG = G
bG:
	hf = m.G1
	if hf == 0 {
		goto bH
	}
bI:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(d == 2) != 0 {
		goto bJ
	}
	bQ = aG
bK:
	hS = m.G1
	if hS == 0 {
		A = bQ
		goto b
	}
	s = bQ
	goto an
bF:
	m.StepsLeft = b - 1
	hd = Fn7549(m, G)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		e = G
		f = l
		g = ac
		h = D
		i = dF
		goto a
	}
	aG = hd
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	goto bI
bJ:
	aH = 0
	hh = m.G1
	if hh == 2 {
		goto bL
	}
	bJ = 16980485
	aI = r
	dG = aH
	bK = aH
	dH = aH
bM:
	hr = m.G1
	if hr == 2 {
		goto bN
	}
	bL = aH
bO:
	hy = m.G1
	if hy == 0 {
		goto bP
	}
	bN = dG
	bO = dH
bQ:
	hz = m.G1
	dJ = 0
	if base.B2i32(hz == dJ)|base.B2i32(bL == dJ) != 0 {
		goto bR
	}
	P = bN
bS:
	hC = m.G1
	if hC == 0 {
		goto bT
	}
	bP = bK
bU:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(bL == 1) != 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hR = m.G1
	if hR == 1 {
		e = aG
		f = l
		g = ac
		h = D
		i = 2
		goto a
	}
	bQ = dQ
	goto bK
bL:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 20
	hl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bJ = hm
	aI = hq
	dG = hn
	bK = ho
	dH = hp
	goto bM
y:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dP
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bO
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 20
	dQ = 0
	goto x
bN:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bL = hx
	goto bO
bP:
	dI = m.G0
	bM = dI - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aI
	bN = dI
	bO = bM
	goto bQ
bR:
	m.StepsLeft = b - 1
	hA = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		dN = bN
		dO = bK
		dP = 0
		goto y
	}
	P = hA
	goto bS
bT:
	dK = P + 16
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if hD&32 != 0 {
		goto bY
	}
	dL = dK
bZ:
	bP = dL
	goto bU
bY:
	hE = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = hE
	goto bZ
bV:
	m.StepsLeft = b - 1
	Fn7335(m, P, bP, bJ, aI)
	a = m.M
	b = m.StepsLeft
	dM = 1
	hG = m.G1
	if hG == dM {
		dN = P
		dO = bP
		dP = dM
		goto y
	}
	goto bW
bX:
	m.G0 = bO + 16
	dQ = P
	goto x
ao:
	dR = s + 16
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hU&32 != 0 {
		goto b0
	}
	B = dR
b1:
	dS = 0
	C = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if B&3 == dS {
		goto z
	}
	if C == 0 {
		goto z
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hW == 0 {
		goto b2
	}
	dT = 1
	af = C - dT
	dU = 0
	dV = base.B2i32(af != dU)
	ag = B + dT
	if ag&3 == dU {
		u = ag
		v = af
		E = dV
		goto c
	}
	if af == 0 {
		u = ag
		v = af
		E = dV
		goto c
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hX == 0 {
		Q = ag
		R = af
		goto d
	}
	dW = 2
	ah = C - dW
	dX = 0
	dY = base.B2i32(ah != dX)
	ai = B + dW
	if ai&3 == dX {
		u = ai
		v = ah
		E = dY
		goto c
	}
	if ah == 0 {
		u = ai
		v = ah
		E = dY
		goto c
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hY == 0 {
		Q = ai
		R = ah
		goto d
	}
	bR = 3
	aj = C - bR
	dZ = 0
	d0 = base.B2i32(aj != dZ)
	ak = B + bR
	if ak&bR == dZ {
		u = ak
		v = aj
		E = d0
		goto c
	}
	if aj == 0 {
		u = ak
		v = aj
		E = d0
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if hZ == 0 {
		Q = ak
		R = aj
		goto d
	}
	d1 = 4
	d2 = C - d1
	u = B + d1
	v = d2
	E = base.B2i32(d2 != 0)
c:
	if E == 0 {
		goto A
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h0 == 0 {
		bU = u
		aK = v
		goto B
	}
	if uint32(v) < 4 {
		bU = u
		aK = v
		goto B
	}
	aJ = u
	bS = v
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d3 = h1 ^ 0
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		Q = aJ
		R = bS
		goto d
	}
	d5 = 4
	d6 = aJ + d5
	bT = bS - d5
	if 3 < uint32(bT) {
		aJ = d6
		bS = bT
		goto b3
	}
	bU = d6
	aK = bT
B:
	if aK == 0 {
		goto A
	}
	Q = bU
	R = aK
d:
	aL = Q
	d7 = R
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 0 == h2 {
		goto b5
	}
	d8 = 1
	d9 = d7 - d8
	if d9 != 0 {
		aL = aL + d8
		d7 = d9
		goto b4
	}
A:
	ea = 0
b6:
	aM = ea
	al = C
	goto ap
b0:
	hV = *(*int32)(unsafe.Add(a, uint32(dR)))
	B = hV
	goto b1
z:
	u = B
	v = C
	E = base.B2i32(C != dS)
	goto c
b2:
	Q = B
	R = C
	goto d
b5:
	ea = aL
	goto b6
aq:
	if aM != 0 {
		bZ = l
		b0 = aM
		goto aw
	}
	h4 = m.G0
	bV = h4 - 16
	m.G0 = bV
	h5 = *(*int32)(unsafe.Add(a, _consts[67]))
	eb = *(*int32)(unsafe.Add(a, _consts[63]))
	if eb != 0 {
		bW = eb
		goto C
	}
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ec
	ed = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ec+28)))
	if ee == ed {
		bW = ed
		goto C
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	bW = h6
C:
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+44)))
	m.G0 = bV + 16
	ef = base.B2i32(h7 == bW)
	if ef == 0 {
		goto b7
	}
	ei = l
	ej = ef
b8:
	bY = ei
	aN = ej
	goto ar
b7:
	bX = base.B2i32(l == 0)
	if l == 0 {
		am = s
		an = l
		ao = bX
		goto f
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+17))))
	eh = base.B2i32(eg != 1)
	if eg != 1 {
		am = s
		an = eh
		ao = bX
		goto f
	}
	ei = eh
	ej = bX
	goto b8
as:
	m.StepsLeft = b - 1
	h9 = Fn7432(m, s)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = s
		f = bY
		g = aN
		h = al
		i = 3
		goto a
	}
	aO = h9
	goto at
au:
	ek = ib
	goto av
ax:
	m.StepsLeft = b - 1
	id = Fn7549(m, s)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = s
		f = bZ
		g = b0
		h = al
		i = 4
		goto a
	}
	el = id
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = am
	aP = r + 16
	goto aA
aB:
	aQ = 0
	ii = m.G1
	if ii == 2 {
		goto b9
	}
	b1 = 16991139
	aR = aP
	em = aQ
	b2 = aQ
	en = aQ
ca:
	is = m.G1
	if is == 2 {
		goto cb
	}
	b3 = aQ
cc:
	iz = m.G1
	if iz == 0 {
		goto cd
	}
	b5 = em
	b6 = en
ce:
	iA = m.G1
	ep = 0
	if base.B2i32(iA == ep)|base.B2i32(b3 == ep) != 0 {
		goto cf
	}
	S = b5
cg:
	iD = m.G1
	if iD == 0 {
		goto ch
	}
	b7 = b2
ci:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(b3 == 1) != 0 {
		goto cj
	}
ck:
	iI = m.G1
	if iI == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iS = m.G1
	if iS == 1 {
		e = aP
		f = an
		g = ao
		h = al
		i = 5
		goto a
	}
	b8 = ew
	goto aC
b9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 20
	im = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	io = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b1 = in
	aR = ir
	em = io
	b2 = ip
	en = iq
	goto ca
E:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = ev
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b6
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	ew = 0
	goto D
cb:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	b3 = iy
	goto cc
cd:
	eo = m.G0
	b4 = eo - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aR
	b5 = eo
	b6 = b4
	goto ce
cf:
	m.StepsLeft = b - 1
	iB = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		et = b5
		eu = b2
		ev = 0
		goto E
	}
	S = iB
	goto cg
ch:
	eq = S + 16
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if iE&32 != 0 {
		goto cm
	}
	er = eq
cn:
	b7 = er
	goto ci
cm:
	iF = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = iF
	goto cn
cj:
	m.StepsLeft = b - 1
	Fn7335(m, S, b7, b1, aR)
	a = m.M
	b = m.StepsLeft
	es = 1
	iH = m.G1
	if iH == es {
		et = S
		eu = b7
		ev = es
		goto E
	}
	goto ck
cl:
	m.G0 = b6 + 16
	ew = S
	goto D
aD:
	H = aS
	goto aE
aF:
	ey = iU
	goto aG
aH:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 6) != 0 {
		goto co
	}
	b9 = F
cp:
	iZ = m.G1
	if iZ == 0 {
		A = b9
		goto b
	}
	I = b9
	goto aI
co:
	m.StepsLeft = b - 1
	iX = Fn5829(m, F, 10)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		e = F
		f = c
		g = H
		h = k
		i = 6
		goto a
	}
	b9 = iX
	goto cp
aJ:
	switch I {
	case 0:
		cv = I
		goto aQ
	default:
		w = I
		goto aT
	case 2:
	case 6:
		ck = I
		goto aN
	}
	goto aK
aL:
	ez = 0
	i2 = m.G1
	if i2 == 2 {
		goto cq
	}
	aT = 16849188
	J = 3
	eA = ez
cr:
	ja = m.G1
	if ja == 2 {
		goto cs
	}
	aU = ez
ct:
	jh = m.G1
	if jh == 0 {
		goto cu
	}
	n = eA
cv:
	jj = m.G1
	if jj == 0 {
		goto cw
	}
	cc = aT
cx:
	jk = m.G1
	eC = 0
	if base.B2i32(jk == eC)|base.B2i32(aU == eC) != 0 {
		goto cy
	}
cz:
	jm = m.G1
	if jm == 0 {
		goto cA
	}
	aV = cc
F:
	jn = m.G1
	if jn == 0 {
		goto cB
	}
	aW = aV
cC:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aU == 1) != 0 {
		goto cD
	}
	cd = aW
cE:
	jt = m.G1
	if jt == 0 {
		goto cF
	}
	aX = cd
	ce = J
cG:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(aU == 2) != 0 {
		goto cH
	}
	eE = aX
cI:
	jx = m.G1
	if jx == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	jH = m.G1
	if jH == 1 {
		e = I
		f = c
		g = H
		h = k
		i = 7
		goto a
	}
	cj = eF
	goto aM
cq:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aT = i7
	J = i9
	eA = i8
	goto cr
i:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = ch
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	eF = 0
	goto G
cs:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	aU = jg
	goto ct
cu:
	ji = m.G0
	cb = ji - 32
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = 1610612736
	n = cb
	goto cv
cw:
	if aT != 0 {
		aV = aT
		goto F
	}
	eB = 17010062
	if J == 0 {
		aV = eB
		goto F
	}
	cc = eB
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		cf = cc
		cg = J
		ch = 0
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jo
	jp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+30)) = uint16(jp)
	aW = n + 4
	goto cC
cD:
	m.StepsLeft = b - 1
	jr = Fn7419(m, aW)
	a = m.M
	b = m.StepsLeft
	eD = 1
	js = m.G1
	if js == eD {
		cf = aW
		cg = J
		ch = eD
		goto i
	}
	cd = jr
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cd
	aX = n + 4
	ce = n + 30
	goto cG
cH:
	m.StepsLeft = b - 1
	jv = Fn7403(m, 18730032, aX, ce)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		cf = aX
		cg = ce
		ch = 2
		goto i
	}
	eE = jv
	goto cI
cJ:
	m.G0 = n + 32
	eF = eE
	goto G
aO:
	eG = 0
	jK = m.G1
	if jK == 2 {
		goto cK
	}
	aY = 16865314
	K = 4
	eH = eG
cL:
	jS = m.G1
	if jS == 2 {
		goto cM
	}
	aZ = eG
cN:
	jZ = m.G1
	if jZ == 0 {
		goto cO
	}
	o = eH
cP:
	j1 = m.G1
	if j1 == 0 {
		goto cQ
	}
	cn = aY
cR:
	j2 = m.G1
	eJ = 0
	if base.B2i32(j2 == eJ)|base.B2i32(aZ == eJ) != 0 {
		goto cS
	}
cT:
	j4 = m.G1
	if j4 == 0 {
		goto cU
	}
	a0 = cn
H:
	j5 = m.G1
	if j5 == 0 {
		goto cV
	}
	a1 = a0
cW:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(aZ == 1) != 0 {
		goto cX
	}
	co = a1
cY:
	kb = m.G1
	if kb == 0 {
		goto cZ
	}
	a2 = co
	cp = K
c0:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aZ == 2) != 0 {
		goto c1
	}
	eL = a2
c2:
	kf = m.G1
	if kf == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kp = m.G1
	if kp == 1 {
		e = ck
		f = c
		g = H
		h = k
		i = 8
		goto a
	}
	cu = eM
	goto aP
cK:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(cl)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aY = jP
	K = jR
	eH = jQ
	goto cL
j:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = cs
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = o
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 12
	eM = 0
	goto I
cM:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	aZ = jY
	goto cN
cO:
	j0 = m.G0
	cm = j0 - 32
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = 1610612736
	o = cm
	goto cP
cQ:
	if aY != 0 {
		a0 = aY
		goto H
	}
	eI = 17010062
	if K == 0 {
		a0 = eI
		goto H
	}
	cn = eI
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		cq = cn
		cr = K
		cs = 0
		goto j
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j6
	j7 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(j7)
	a1 = o + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	j9 = Fn7419(m, a1)
	a = m.M
	b = m.StepsLeft
	eK = 1
	ka = m.G1
	if ka == eK {
		cq = a1
		cr = K
		cs = eK
		goto j
	}
	co = j9
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = co
	a2 = o + 4
	cp = o + 30
	goto c0
c1:
	m.StepsLeft = b - 1
	kd = Fn7403(m, 18730032, a2, cp)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		cq = a2
		cr = cp
		cs = 2
		goto j
	}
	eL = kd
	goto c2
c3:
	m.G0 = o + 32
	eM = eL
	goto I
aR:
	eN = 0
	ks = m.G1
	if ks == 2 {
		goto c4
	}
	a3 = 16871428
	L = 5
	eO = eN
c5:
	kA = m.G1
	if kA == 2 {
		goto c6
	}
	a4 = eN
c7:
	kH = m.G1
	if kH == 0 {
		goto c8
	}
	p = eO
c9:
	kJ = m.G1
	if kJ == 0 {
		goto da
	}
	cy = a3
db:
	kK = m.G1
	eQ = 0
	if base.B2i32(kK == eQ)|base.B2i32(a4 == eQ) != 0 {
		goto dc
	}
dd:
	kM = m.G1
	if kM == 0 {
		goto de
	}
	a5 = cy
J:
	kN = m.G1
	if kN == 0 {
		goto df
	}
	a6 = a5
dg:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(a4 == 1) != 0 {
		goto dh
	}
	cz = a6
di:
	kT = m.G1
	if kT == 0 {
		goto dj
	}
	a7 = cz
	cA = L
dk:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a4 == 2) != 0 {
		goto dl
	}
	eS = a7
dm:
	kX = m.G1
	if kX == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	k7 = m.G1
	if k7 == 1 {
		e = cv
		f = c
		g = H
		h = k
		i = 9
		goto a
	}
	cF = eT
	goto aS
c4:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ky = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a3 = kx
	L = kz
	eO = ky
	goto c5
k:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cD
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = p
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 12
	eT = 0
	goto K
c6:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	a4 = kG
	goto c7
c8:
	kI = m.G0
	cx = kI - 32
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = 1610612736
	p = cx
	goto c9
da:
	if a3 != 0 {
		a5 = a3
		goto J
	}
	eP = 17010062
	if L == 0 {
		a5 = eP
		goto J
	}
	cy = eP
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cB = cy
		cC = L
		cD = 0
		goto k
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	kO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = kO
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(kP)
	a6 = p + 4
	goto dg
dh:
	m.StepsLeft = b - 1
	kR = Fn7419(m, a6)
	a = m.M
	b = m.StepsLeft
	eR = 1
	kS = m.G1
	if kS == eR {
		cB = a6
		cC = L
		cD = eR
		goto k
	}
	cz = kR
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cz
	a7 = p + 4
	cA = p + 30
	goto dk
dl:
	m.StepsLeft = b - 1
	kV = Fn7403(m, 18730032, a7, cA)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		cB = a7
		cC = cA
		cD = 2
		goto k
	}
	eS = kV
	goto dm
dn:
	m.G0 = p + 32
	eT = eS
	goto K
aU:
	a8 = H
	goto aV
aW:
	if a8 != 0 {
		q = w
		c4 = a8
		goto s
	}
	lb = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = lb&31 - 2
	goto aX
aY:
	switch ar {
	case 0, 1:
		bf = w
		bg = ar
		goto bc
	default:
		q = w
		c4 = ar
		goto s
	case 3:
	}
	ld = m.G0
	cG = ld - 16
	m.G0 = cG
	le = *(*int32)(unsafe.Add(a, _consts[67]))
	eU = *(*int32)(unsafe.Add(a, _consts[63]))
	if eU != 0 {
		cH = eU
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, uint32(eV+28)))
	if eX == eW {
		cH = eW
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	cH = lf
L:
	lg = *(*int32)(unsafe.Add(a, uint32(le+44)))
	m.G0 = cG + 16
	cI = base.B2i32(lg == cH)
	goto aZ
a0:
	li = base.B2i32(c == 0)
	if c == 0 {
		au = w
		av = li
		goto r
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	eZ = base.B2i32(eY != 1)
	if eY != 1 {
		au = w
		av = eZ
		goto r
	}
	a9 = eZ
	goto a1
a2:
	m.StepsLeft = b - 1
	lk = Fn7549(m, w)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		e = w
		f = c
		g = a9
		h = k
		i = 10
		goto a
	}
	cJ = lk
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = cJ
	ba = r + 48
	goto a5
a6:
	bb = 0
	lo = m.G1
	if lo == 2 {
		goto do
	}
	cK = 16980547
	bc = ba
	e0 = bb
	cL = bb
	e1 = bb
dp:
	ly = m.G1
	if ly == 2 {
		goto dq
	}
	cM = bb
dr:
	lF = m.G1
	if lF == 0 {
		goto ds
	}
	cO = e0
	cP = e1
dt:
	lG = m.G1
	e3 = 0
	if base.B2i32(lG == e3)|base.B2i32(cM == e3) != 0 {
		goto du
	}
	T = cO
dv:
	lJ = m.G1
	if lJ == 0 {
		goto dw
	}
	cQ = cL
dx:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(cM == 1) != 0 {
		goto dy
	}
dz:
	lO = m.G1
	if lO == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	lY = m.G1
	if lY == 1 {
		e = ba
		f = c
		g = a9
		h = k
		i = 11
		goto a
	}
	cR = fa
	goto a7
do:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 20
	ls = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(as)))
	lu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cK = lt
	bc = lx
	e0 = lu
	cL = lv
	e1 = lw
	goto dp
N:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = e9
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = e8
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cP
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 20
	fa = 0
	goto M
dq:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cM = lE
	goto dr
ds:
	e2 = m.G0
	cN = e2 - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = bc
	cO = e2
	cP = cN
	goto dt
du:
	m.StepsLeft = b - 1
	lH = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		e7 = cO
		e8 = cL
		e9 = 0
		goto N
	}
	T = lH
	goto dv
dw:
	e4 = T + 16
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if lK&32 != 0 {
		goto dB
	}
	e5 = e4
dC:
	cQ = e5
	goto dx
dB:
	lL = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = lL
	goto dC
dy:
	m.StepsLeft = b - 1
	Fn7335(m, T, cQ, cK, bc)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	lN = m.G1
	if lN == e6 {
		e7 = T
		e8 = cQ
		e9 = e6
		goto N
	}
	goto dz
dA:
	m.G0 = cP + 16
	fa = T
	goto M
a8:
	m.StepsLeft = b - 1
	l3 = Fn7550(m, au)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = au
		f = c
		g = av
		h = k
		i = 12
		goto a
	}
	bd = l3
	goto a9
ba:
	fb = 0
	l6 = m.G1
	if l6 == 2 {
		goto dD
	}
	x = bd
	U = c
dE:
	md = m.G1
	if md == 2 {
		goto dF
	}
	cS = fb
dG:
	mk = m.G1
	if mk == 0 {
		goto dH
	}
	ff = fb
dI:
	mp = m.G1
	if mp == 0 {
		goto dJ
	}
	cT = U
dK:
	ms = m.G1
	fi = 0
	if base.B2i32(ms == fi)|base.B2i32(cS == fi) != 0 {
		goto dL
	}
	cU = cT
dM:
	mv = m.G1
	if cU != 0 {
		goto dN
	}
	fj = 1
dO:
	if fj == 0 {
		be = x
		goto l
	}
	fk = cU
dP:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(cS == 1) != 0 {
		goto dQ
	}
	fm = x
dR:
	be = fm
l:
	mz = m.G1
	if mz == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mJ = m.G1
	if mJ == 1 {
		e = bd
		f = c
		g = av
		h = k
		i = 13
		goto a
	}
	cV = fq
	goto bb
dD:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fc)))
	mc = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	x = mb
	U = mc
	goto dE
P:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = fo
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = x
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 8
	fq = 0
	goto O
dF:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	cS = mj
	goto dG
dH:
	fd = x + 16
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ml&32 != 0 {
		goto dT
	}
	fe = fd
dU:
	mn = *(*int32)(unsafe.Add(a, uint32(x+12)))
	m.StepsLeft = b - 1
	mo = Fn9733(m, fe, 0, mn)
	a = m.M
	b = m.StepsLeft
	ff = mo
	goto dI
dT:
	mm = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = mm
	goto dU
dJ:
	if ff != 0 {
		fk = U
		goto dP
	}
	m.StepsLeft = b - 1
	mq = Fn8974(m)
	a = m.M
	b = m.StepsLeft
	if mq == 0 {
		goto dV
	}
	fh = U
dW:
	cT = fh
	goto dK
dV:
	if U == 0 {
		be = x
		goto l
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(U+17))))
	mr = base.B2i32(fg != 1)
	if fg != 1 {
		be = x
		goto l
	}
	fh = mr
	goto dW
dL:
	m.StepsLeft = b - 1
	mt = Fn7432(m, x)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		fn = cT
		fo = 0
		goto P
	}
	cU = mt
	goto dM
dN:
	fj = mv
	goto dO
dQ:
	m.StepsLeft = b - 1
	mx = Fn7549(m, x)
	a = m.M
	b = m.StepsLeft
	fl = 1
	my = m.G1
	if my == fl {
		fn = fk
		fo = fl
		goto P
	}
	fm = mx
	goto dR
dS:
	fq = be
	goto O
bd:
	bh = 0
	mM = m.G1
	if mM == 2 {
		goto dX
	}
	cW = bf
	fr = bh
	fs = bh
	ft = bh
dY:
	mV = m.G1
	if mV == 2 {
		goto dZ
	}
	cX = bh
d0:
	m2 = m.G1
	if m2 == 0 {
		goto d1
	}
	bj = cW
	bk = fr
	cZ = fs
	bl = ft
d2:
	m5 = m.G1
	fu = 0
	if base.B2i32(m5 == fu)|base.B2i32(cX == fu) != 0 {
		goto d3
	}
	bm = bj
d4:
	m8 = m.G1
	m9 = m.G1
	if m9 != 0 {
		goto d5
	}
	fv = base.B2i32(bm == 2)
d6:
	if fv != 0 {
		goto d7
	}
	fw = 1
d8:
	if fw != 0 {
		goto d9
	}
	fz = bk
ea:
	nd = m.G1
	if nd == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	nn = m.G1
	if nn == 1 {
		e = bf
		f = c
		g = bg
		h = k
		i = 14
		goto a
	}
	bo = fC
	goto be
dX:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 16
	mQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(bi)))
	mS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	cW = mR
	fr = mU
	fs = mS
	ft = mT
	goto dY
R:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = fB
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fA
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bl
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 16
	fC = 0
	goto Q
dZ:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	cX = m1
	goto d0
d1:
	m3 = m.G0
	cY = m3 - 16
	m.G0 = cY
	m.StepsLeft = b - 1
	m4 = Fn5947(m, cW)
	a = m.M
	b = m.StepsLeft
	bj = m4
	bk = 2
	cZ = cY
	bl = cY + 15
	goto d2
d3:
	m.StepsLeft = b - 1
	m6 = Fn8321(m, bj, bl, 4561)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		fA = bj
		fB = 0
		goto R
	}
	bm = m6
	goto d4
d5:
	fv = bl
	goto d6
d7:
	fw = m8
	goto d8
d9:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(cX == 1) != 0 {
		goto ec
	}
	fy = bk
ed:
	fz = fy
	goto ea
ec:
	m.StepsLeft = b - 1
	nb = Fn7450(m, bm)
	a = m.M
	b = m.StepsLeft
	fx = 1
	nc = m.G1
	if nc == fx {
		fA = bm
		fB = fx
		goto R
	}
	fy = nb
	goto ed
eb:
	m.G0 = cZ + 16
	fC = fz
	goto Q
bf:
	fD = 0
	np = m.G1
	if np == 2 {
		goto ee
	}
	y = bo
	V = c
ef:
	nw = m.G1
	if nw == 2 {
		goto eg
	}
	c0 = fD
eh:
	nD = m.G1
	if nD == 0 {
		goto ei
	}
	fH = fD
ej:
	nI = m.G1
	if nI == 0 {
		goto ek
	}
	c1 = V
el:
	nL = m.G1
	fK = 0
	if base.B2i32(nL == fK)|base.B2i32(c0 == fK) != 0 {
		goto em
	}
	c2 = c1
en:
	nO = m.G1
	if c2 != 0 {
		goto eo
	}
	fL = 1
ep:
	if fL == 0 {
		bp = y
		goto m
	}
	fM = c2
eq:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(c0 == 1) != 0 {
		goto er
	}
	fO = y
es:
	bp = fO
m:
	nS = m.G1
	if nS == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	n2 = m.G1
	if n2 == 1 {
		e = bo
		f = c
		g = bg
		h = k
		i = 15
		goto a
	}
	c3 = fS
	goto bg
ee:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 8
	nt = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(fE)))
	nv = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	y = nu
	V = nv
	goto ef
T:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = fQ
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = y
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = fP
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fS = 0
	goto S
eg:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	c0 = nC
	goto eh
ei:
	fF = y + 16
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if nE&32 != 0 {
		goto eu
	}
	fG = fF
ev:
	nG = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	nH = Fn9733(m, fG, 0, nG)
	a = m.M
	b = m.StepsLeft
	fH = nH
	goto ej
eu:
	nF = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = nF
	goto ev
ek:
	if fH != 0 {
		fM = V
		goto eq
	}
	m.StepsLeft = b - 1
	nJ = Fn8974(m)
	a = m.M
	b = m.StepsLeft
	if nJ == 0 {
		goto ew
	}
	fJ = V
ex:
	c1 = fJ
	goto el
ew:
	if V == 0 {
		bp = y
		goto m
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(V+17))))
	nK = base.B2i32(fI != 1)
	if fI != 1 {
		bp = y
		goto m
	}
	fJ = nK
	goto ex
em:
	m.StepsLeft = b - 1
	nM = Fn7432(m, y)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		fP = c1
		fQ = 0
		goto T
	}
	c2 = nM
	goto en
eo:
	fL = nO
	goto ep
er:
	m.StepsLeft = b - 1
	nQ = Fn7549(m, y)
	a = m.M
	b = m.StepsLeft
	fN = 1
	nR = m.G1
	if nR == fN {
		fP = fM
		fQ = fN
		goto T
	}
	fO = nQ
	goto es
et:
	fS = bp
	goto S
bh:
	if q == 0 {
		goto n
	}
	if q&3 != 0 {
		goto n
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if n5&31 != 12 {
		goto n
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c5 = n6 & -2
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 == 18065712 {
		fU = 6
		goto ez
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c5+52)))
	if fT != 0 {
		c5 = fT
		goto ey
	}
n:
	fU = 0
ez:
	bq = base.B2i32(fU == 0)
	goto bi
bj:
	if bq != 0 {
		X = q
		bt = bq
		bu = k
		goto t
	}
	fV = q + 20
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if n8&1 == 0 {
		goto eA
	}
	aw = fV
eB:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if oa == 2 {
		X = q
		bt = aw
		bu = k
		goto t
	}
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ax = aw
	ay = ob << 22 >> 31 & 16967102
	goto bk
eA:
	n9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	aw = n9
	goto eB
bl:
	m.StepsLeft = b - 1
	od = Fn6327(m, q, ax, ay)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		e = q
		f = c
		g = ax
		h = ay
		i = 16
		goto a
	}
	br = od
	goto bm
bn:
	fW = 0
	og = m.G1
	if og == 2 {
		goto eC
	}
	z = br
	W = c
eD:
	on = m.G1
	if on == 2 {
		goto eE
	}
	c6 = fW
eF:
	ou = m.G1
	if ou == 0 {
		goto eG
	}
	f0 = fW
eH:
	oz = m.G1
	if oz == 0 {
		goto eI
	}
	c7 = W
eJ:
	oC = m.G1
	f3 = 0
	if base.B2i32(oC == f3)|base.B2i32(c6 == f3) != 0 {
		goto eK
	}
	c8 = c7
eL:
	oF = m.G1
	if c8 != 0 {
		goto eM
	}
	f4 = 1
eN:
	if f4 == 0 {
		bs = z
		goto o
	}
	f5 = c8
eO:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c6 == 1) != 0 {
		goto eP
	}
	f7 = z
eQ:
	bs = f7
o:
	oJ = m.G1
	if oJ == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	oT = m.G1
	if oT == 1 {
		e = br
		f = c
		g = ax
		h = ay
		i = 17
		goto a
	}
	c9 = gb
	goto bo
eC:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(fX)))
	om = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	z = ol
	W = om
	goto eD
V:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = f9
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = z
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = f8
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	gb = 0
	goto U
eE:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c6 = ot
	goto eF
eG:
	fY = z + 16
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if ov&32 != 0 {
		goto eS
	}
	fZ = fY
eT:
	ox = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	oy = Fn9733(m, fZ, 0, ox)
	a = m.M
	b = m.StepsLeft
	f0 = oy
	goto eH
eS:
	ow = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = ow
	goto eT
eI:
	if f0 != 0 {
		f5 = W
		goto eO
	}
	m.StepsLeft = b - 1
	oA = Fn8974(m)
	a = m.M
	b = m.StepsLeft
	if oA == 0 {
		goto eU
	}
	f2 = W
eV:
	c7 = f2
	goto eJ
eU:
	if W == 0 {
		bs = z
		goto o
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	oB = base.B2i32(f1 != 1)
	if f1 != 1 {
		bs = z
		goto o
	}
	f2 = oB
	goto eV
eK:
	m.StepsLeft = b - 1
	oD = Fn7432(m, z)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		f8 = c7
		f9 = 0
		goto V
	}
	c8 = oD
	goto eL
eM:
	f4 = oF
	goto eN
eP:
	m.StepsLeft = b - 1
	oH = Fn7549(m, z)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	oI = m.G1
	if oI == f6 {
		f8 = f5
		f9 = f6
		goto V
	}
	f7 = oH
	goto eQ
eR:
	gb = bs
	goto U
bp:
	gc = 0
	oW = m.G1
	if oW == 2 {
		goto eW
	}
	N = X
	O = c
	gd = gc
eX:
	o4 = m.G1
	if o4 == 2 {
		goto eY
	}
	bv = gc
eZ:
	pb = m.G1
	if pb == 0 {
		goto e0
	}
	bw = N
	db = gd
e1:
	pd = m.G1
	gf = 0
	if base.B2i32(pd == gf)|base.B2i32(bv == gf) != 0 {
		goto e2
	}
	t = bw
e3:
	pg = m.G1
	if pg == 0 {
		goto e4
	}
	bx = db
e5:
	pl = m.G1
	if pl == 0 {
		goto e6
	}
	dc = O
e7:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(bv == 1) != 0 {
		goto e8
	}
	dd = dc
e9:
	pr = m.G1
	if dd != 0 {
		goto fa
	}
	gl = 1
fb:
	if gl == 0 {
		by = t
		goto p
	}
	gm = dd
fc:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(bv == 2) != 0 {
		goto fd
	}
	gn = t
fe:
	by = gn
p:
	pv = m.G1
	if pv == 0 {
		goto ff
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	pF = m.G1
	if pF == 1 {
		e = X
		f = c
		g = bt
		h = bu
		i = 18
		goto a
	}
	dj = gp
	goto bq
eW:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 12
	o0 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(da)))
	o2 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	o3 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	N = o1
	O = o3
	gd = o2
	goto eX
q:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = dh
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(di))) = de
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = dg
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 12
	gp = 0
	goto W
eY:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	bv = pa
	goto eZ
e0:
	if N == 0 {
		goto X
	}
	if N&3 != 0 {
		goto X
	}
	Y = N + 4
e:
	pc = *(*int32)(unsafe.Add(a, uint32(Y)))
	bw = pc
	db = Y
	goto e1
X:
	switch N {
	case 0:
		Y = 18728596
		goto e
	default:
	case 2:
		goto fg
	case 6:
		goto fh
	}
	if N&1 != 0 {
		goto fi
	}
	ge = 18730076
fj:
	Y = ge
	goto e
fh:
	Y = 18728592
	goto e
fg:
	Y = 18728588
	goto e
fi:
	ge = 18728524
	goto fj
e2:
	m.StepsLeft = b - 1
	pe = Fn8329(m, bw)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		de = bw
		df = O
		dg = db
		dh = 0
		goto q
	}
	t = pe
	goto e3
e4:
	gg = t + 16
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ph&32 != 0 {
		goto fk
	}
	gh = gg
fl:
	pj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	m.StepsLeft = b - 1
	pk = Fn9733(m, gh, 0, pj)
	a = m.M
	b = m.StepsLeft
	bx = pk
	goto e5
fk:
	pi = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = pi
	goto fl
e6:
	if bx != 0 {
		gm = O
		goto fc
	}
	m.StepsLeft = b - 1
	pm = Fn8974(m)
	a = m.M
	b = m.StepsLeft
	if pm == 0 {
		goto fm
	}
	gj = O
fn:
	dc = gj
	goto e7
fm:
	if O == 0 {
		by = t
		goto p
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	pn = base.B2i32(gi != 1)
	if gi != 1 {
		by = t
		goto p
	}
	gj = pn
	goto fn
e8:
	m.StepsLeft = b - 1
	pp = Fn7432(m, t)
	a = m.M
	b = m.StepsLeft
	gk = 1
	pq = m.G1
	if pq == gk {
		de = t
		df = dc
		dg = bx
		dh = gk
		goto q
	}
	dd = pp
	goto e9
fa:
	gl = pr
	goto fb
fd:
	m.StepsLeft = b - 1
	pt = Fn7549(m, t)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		de = t
		df = gm
		dg = bx
		dh = 2
		goto q
	}
	gn = pt
	goto fe
ff:
	gp = by
	goto W
br:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dj
	bz = r + 32
	goto bs
bt:
	bA = 0
	pI = m.G1
	if pI == 2 {
		goto fo
	}
	dk = 16938196
	bB = bz
	gq = bA
	dl = bA
	gr = bA
fp:
	pS = m.G1
	if pS == 2 {
		goto fq
	}
	dm = bA
fr:
	pZ = m.G1
	if pZ == 0 {
		goto fs
	}
	do = gq
	dp = gr
ft:
	p0 = m.G1
	gt = 0
	if base.B2i32(p0 == gt)|base.B2i32(dm == gt) != 0 {
		goto fu
	}
	Z = do
fv:
	p3 = m.G1
	if p3 == 0 {
		goto fw
	}
	dq = dl
fx:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(dm == 1) != 0 {
		goto fy
	}
fz:
	p8 = m.G1
	if p8 == 0 {
		goto fA
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qi = m.G1
	if qi == 1 {
		e = bz
		f = c
		g = dj
		h = bu
		i = 19
		goto a
	}
	gB = gA
	goto bu
fo:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 20
	pM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(az)))
	pO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dk = pN
	bB = pR
	gq = pO
	dl = pP
	gr = pQ
	goto fp
Z:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = gz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dp
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 20
	gA = 0
	goto Y
fq:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	dm = pY
	goto fr
fs:
	gs = m.G0
	dn = gs - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = bB
	do = gs
	dp = dn
	goto ft
fu:
	m.StepsLeft = b - 1
	p1 = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		gx = do
		gy = dl
		gz = 0
		goto Z
	}
	Z = p1
	goto fv
fw:
	gu = Z + 16
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if p4&32 != 0 {
		goto fB
	}
	gv = gu
fC:
	dq = gv
	goto fx
fB:
	p5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = p5
	goto fC
fy:
	m.StepsLeft = b - 1
	Fn7335(m, Z, dq, dk, bB)
	a = m.M
	b = m.StepsLeft
	gw = 1
	p7 = m.G1
	if p7 == gw {
		gx = Z
		gy = dq
		gz = gw
		goto Z
	}
	goto fz
fA:
	m.G0 = dp + 16
	gA = Z
	goto Y
bv:
	m.G0 = r - -64
	m.StepsLeft = b
	return A
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, ds, dt, du, dv, dw, t, dx, dy, dz, dA, dB, dC, dD, E, Q int32
	var K, v, k, bK, bL, dE, dF, dG, dH, dI, dJ, dK, c, dL, dM, bM int32
	var q, l, dN, bN, dO, bO, dP, Z, dQ, bP, dR, dS, bQ, dT, dU, dV int32
	var bR, dW, bS, L, N, dX, bT, dY, aS, dZ, d0, aa, d1, d2, d3, d4 int32
	var d5, ab, d6, d7, d8, bU, bV, bW, d9, ea, eb, ec, ed, ee, ef, aT int32
	var eg, eh, aU, bX, ei, ac, ad, aV, ej, bY, ek, el, w, em, aW, en int32
	var eo, ep, bZ, eq, er, b0, b1, b2, es, et, eu, ev, ew, ex, ae, ey int32
	var ez, eA, b3, eB, aX, eC, b4, eD, b5, eE, af, ag, eF, eG, eH, aY int32
	var eI, eJ, ah, eK, eL, eM, b6, aZ, a0, eN, b7, b8, a1, ai, eO, aj int32
	var eP, eQ, eR, eS, eT, ak, eU, eV, eW, b9, ca, cb, eX, eY, eZ, e0 int32
	var e1, e2, e3, a2, e4, e5, a3, cc, e6, al, am, a4, e7, cd, e8, e9 int32
	var x, fa, a5, fb, fc, fd, ce, fe, ff, cf, cg, ch, fg, fh, fi, fj int32
	var fk, fl, an, fm, fn, fo, ci, fp, a6, fq, cj, a7, fr, a8, R, ck int32
	var ao, n, ap, fs, cl, cm, cn, a9, ba, ft, co, fu, fv, fw, fx, fy int32
	var cp, fz, fA, r, cq, fB, fC, fD, fE, fF, fG, fH, cr, fI, fJ, bb int32
	var fK, cs, bc, fL, fM, y, fN, ct, fO, cu, aq, fP, fQ, fR, fS, fT int32
	var fU, cv, fV, fW, fX, S, fY, F, fZ, cw, ar, f0, cx, f1, f2, bd int32
	var f3, as, at, f4, cy, f5, f6, f7, f8, f9, cz, ga, gb, o, cA, gc int32
	var gd, ge, gf, gg, gh, gi, au, gj, av, gk, cB, gl, gm, aw, gn, cC int32
	var gp, gq, ax, gr, be, gs, gt, ay, gu, gv, cD, gw, az, gx, cE, gy int32
	var gz, cF, gA, gB, gC, cG, bf, gD, bg, bh, gE, gF, gG, gH, gI, gJ int32
	var cH, gK, gL, gM, aA, gN, O, gO, p, gP, cI, bi, bj, bk, gQ, aB int32
	var gR, gS, gT, cJ, gU, gV, gW, cK, gX, cL, T, U, gY, cM, gZ, cN int32
	var g0, g1, g2, cO, g3, aC, aD, g4, g5, g6, bl, g7, g8, aE, g9, ha int32
	var hb, cP, bm, bn, hc, cQ, cR, cS, cT, cU, aF, hd, cV, bo, he, aG int32
	var hf, hg, hh, hi, hj, aH, hk, hl, hm, cW, cX, cY, hn, ho, hp, hq int32
	var hr, hs, ht, bp, hu, hv, bq, cZ, hw, aI, aJ, br, hx, c0, hy, hz int32
	var z, hA, bs, hB, hC, hD, c1, hE, hF, c2, c3, c4, hG, hH, hI, hJ int32
	var hK, hL, aK, hM, hN, hO, c5, hP, bt, hQ, bu, aL, hR, hS, hT, c6 int32
	var A, G, H, hU, aM, bv, bw, hV, c7, hW, hX, c8, c9, da, hY, bx int32
	var hZ, h0, h1, h2, h3, db, h4, h5, dc, dd, h6, h7, h8, h9, ia, ib int32
	var ic, by, id, ie, bz, ig, aN, bA, ih, de, df, ii, ij, bB, ik, dg int32
	var il, im, dh, di, in, io, ip, iq, ir, is, dj, it, iu, iv, iw, ix int32
	var d, e, f, g, iy, iz, iA, iB, iC, iD, u, iE, iF, iG int32
	var dk, iH, iI, B, s, iJ, V, iK, bC, aO, dl, dm, W, aP, iL, bD float64
	var C, j, X, D, iM, bE, aQ, dn, do, P, dp, Y, iN, bF, bG, bH float64
	var I, J, bI, bJ, dq, dr, h, i float64
	aR = 0
	dk = float64(0)
	ds = m.G1
	if ds == 2 {
		goto v
	}
	E = l0
	Q = l1
	K = l2
	v = l3
	k = l4
	bK = aR
	bL = aR
	B = dk
	s = dk
w:
	dE = m.G1
	if dE == 2 {
		goto x
	}
	c = aR
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	q = bK
	l = bL
A:
	dN = m.G1
	if l != 0 {
		goto B
	}
	bN = 1
C:
	if bN != 0 {
		goto D
	}
	aM = E
	bv = Q
	bw = l
	bI = B
	bJ = s
E:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 15) != 0 {
		goto F
	}
G:
	hX = m.G1
	if hX == 0 {
		goto H
	}
	c8 = aM
	c9 = bv
	da = bw
	dq = bI
	dr = bJ
I:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 16) != 0 {
		goto J
	}
K:
	ix = m.G1
	if ix == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 44
	dw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	iH = *(*float64)(unsafe.Add(a, uint32(t)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	iI = *(*float64)(unsafe.Add(a, uint32(t)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = dx
	Q = dD
	K = dy
	v = dz
	k = dA
	bK = dB
	bL = dC
	B = iH
	s = iI
	goto w
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = g
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(u)+36)) = i
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 44
	m.StepsLeft = b
	return 0
x:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	c = dK
	goto y
z:
	dM = m.G0
	bM = dM - 16
	m.G0 = bM
	q = bM
	l = base.B2i32(2 <= uint32(E))
	goto A
B:
	bN = dN
	goto C
D:
	dO = m.G1
	if E != 0 {
		goto M
	}
	bO = 1
N:
	if bO != 0 {
		goto O
	}
	cj = E
	a7 = Q
	C = B
	j = s
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	ao = cj
	n = a7
	ap = l
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	ba = ao
T:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(c == 6) != 0 {
		goto U
	}
	F = ba
V:
	fZ = m.G1
	if fZ == 0 {
		goto W
	}
	ar = ap
X:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 7) != 0 {
		goto Y
	}
	bd = F
Z:
	f3 = m.G1
	if f3 == 0 {
		A = bd
		G = n
		H = ar
		I = C
		J = j
		goto b
	}
	as = bd
	at = ar
k:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 8) != 0 {
		goto aa
	}
	O = as
ab:
	gO = m.G1
	if gO != 0 {
		goto ac
	}
	p = base.B2i32(O == 2)
ad:
	gP = m.G1
	if gP == 0 {
		goto ae
	}
	bj = O
	bk = n
	D = C
af:
	gQ = m.G1
	if gQ == 0 {
		goto ag
	}
	aB = bj
ah:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 9) != 0 {
		goto ai
	}
	cJ = aB
aj:
	gU = m.G1
	if gU == 0 {
		goto ak
	}
	cK = cJ
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	T = cK
	U = bk
an:
	gY = m.G1
	if U != 0 {
		goto ao
	}
	cM = 1
ap:
	if cM != 0 {
		goto aq
	}
	aQ = j
ar:
	g2 = m.G1
	if g2 == 0 {
		goto as
	}
	aC = T
	aD = U
at:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(c == 11) != 0 {
		goto au
	}
	bl = aD
av:
	g7 = m.G1
	if g7 == 0 {
		goto aw
	}
	aE = aC
ax:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 12) != 0 {
		goto ay
	}
	cP = aE
az:
	bm = bl
	dn = aQ
	bn = cP
aA:
	hc = m.G1
	if hc == 0 {
		goto aB
	}
	cS = bn
	cT = bm
	do = dn
aC:
	cU = cS
	aF = cT
	P = do
aD:
	hd = m.G1
	if hd == 0 {
		goto aE
	}
	bo = cU
	Y = D
aF:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 13) != 0 {
		goto aG
	}
	bt = bo
aH:
	hQ = m.G1
	if hQ == 0 {
		A = bt
		G = aF
		H = p
		I = Y
		J = P
		goto b
	}
	bu = bt
	aL = aF
	bG = Y
	bH = P
aI:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 14) != 0 {
		goto aJ
	}
	c6 = bu
aK:
	A = c6
	G = aL
	H = p
	I = bG
	J = bH
b:
	hU = m.G1
	if hU == 0 {
		goto aL
	}
	aM = A
	bv = G
	bw = H
	bI = I
	bJ = J
	goto E
M:
	bO = dO
	goto N
O:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
	Z = E
aN:
	dQ = m.G1
	bP = 0
	if base.B2i32(dQ == bP)|base.B2i32(c == bP) != 0 {
		goto aO
	}
	bQ = Z
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	bR = bQ
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	L = bR
	N = Q
aT:
	dX = m.G1
	if N != 0 {
		goto aU
	}
	bT = 1
aV:
	if bT != 0 {
		goto aW
	}
	b4 = L
	aO = B
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	af = b4
	ag = N
aZ:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(c == 3) != 0 {
		goto a0
	}
	aY = ag
a1:
	eI = m.G1
	if eI == 0 {
		goto a2
	}
	ah = af
a3:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 4) != 0 {
		goto a4
	}
	b6 = ah
a5:
	aZ = aY
	dl = aO
	a0 = b6
a6:
	eN = m.G1
	if eN == 0 {
		goto a7
	}
	a1 = a0
	ai = aZ
	W = dl
	aP = s
a8:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 5) != 0 {
		goto a9
	}
	a6 = a1
ba:
	fq = m.G1
	if fq == 0 {
		A = a6
		G = ai
		H = l
		I = W
		J = aP
		goto b
	}
	cj = a6
	a7 = ai
	C = W
	j = aP
	goto P
aM:
	if k != 0 {
		bR = E
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	Z = q + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	dR = Fn6668(m, K, Z, 8)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = Z
		e = Q
		f = l
		h = B
		i = s
		g = 0
		goto a
	}
	bQ = dR
	goto aP
aQ:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aZ = dU
	dl = B
	a0 = dV
	goto a6
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(v+24)))
	L = bS
	N = base.B2i32(bS == 0)
	goto aT
aU:
	bT = dX
	goto aV
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 1) != 0 {
		goto bb
	}
	V = B
bc:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 2) != 0 {
		goto bd
	}
	aX = L
be:
	eC = m.G1
	if eC == 0 {
		A = aX
		G = N
		H = l
		I = V
		J = s
		goto b
	}
	b4 = aX
	aO = V
	goto aX
bb:
	aS = 1
	m.StepsLeft = b - 1
	iJ = m.T0[L].(func(*base.Module, int32, int32) float64)(m, k, aS)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == aS {
		d = L
		e = N
		f = l
		h = B
		i = s
		g = aS
		goto a
	}
	V = iJ
	goto bc
bd:
	aa = 0
	d1 = m.G1
	if d1 == 2 {
		goto bf
	}
	bC = V
	bU = aa
	bV = aa
	bW = aa
bg:
	d9 = m.G1
	if d9 == 2 {
		goto bh
	}
	aT = aa
bi:
	eg = m.G1
	if eg == 0 {
		goto bj
	}
	ac = bU
	ad = bV
	aV = bW
bk:
	ej = m.G1
	bY = 0
	if base.B2i32(ej == bY)|base.B2i32(aT == bY) != 0 {
		goto bl
	}
	w = ac
bm:
	em = m.G1
	if em == 0 {
		goto bn
	}
	aW = ad
bo:
	en = m.G1
	if en == 0 {
		goto bp
	}
bq:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aT == 1) != 0 {
		goto br
	}
d:
	er = m.G1
	if er == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eB = m.G1
	if eB == 1 {
		d = L
		e = N
		f = l
		h = V
		i = s
		g = 2
		goto a
	}
	aX = b3
	goto be
bf:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 20
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	iK = *(*float64)(unsafe.Add(a, uint32(ab)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bC = iK
	bU = d8
	bV = d6
	bW = d7
	goto bg
m:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = b2
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = bC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aV
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	b3 = 0
	goto l
bh:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aT = ef
	goto bi
bj:
	eh = m.G0
	aU = eh - 16
	m.G0 = aU
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bX
	ei = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = bX
	ad = ei
	aV = aU
	goto bk
bl:
	m.StepsLeft = b - 1
	ek = Fn4356(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		b0 = ac
		b1 = ad
		b2 = 0
		goto m
	}
	w = ek
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = bC
	aW = base.B2i32(w == 0)
	goto bo
bp:
	if aW != 0 {
		goto d
	}
	if w&3 != 0 {
		goto d
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eo&8 != 0 {
		goto d
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8322(m, w)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eq = m.G1
	if eq == bZ {
		b0 = w
		b1 = aW
		b2 = bZ
		goto m
	}
	goto d
bs:
	m.G0 = aV + 16
	b3 = w
	goto l
aY:
	b5 = v + 16
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	af = b5
	ag = eE
	goto aZ
a0:
	m.StepsLeft = b - 1
	eG = m.T0[ag].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		d = af
		e = ag
		f = l
		h = aO
		i = s
		g = 3
		goto a
	}
	aY = eG
	goto a1
a2:
	eJ = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = eJ
	goto a3
a4:
	m.StepsLeft = b - 1
	eL = m.T0[ah].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = ah
		e = aY
		f = l
		h = aO
		i = s
		g = 4
		goto a
	}
	b6 = eL
	goto a5
a7:
	b7 = int32(uint32(aZ) >> 5)
	b8 = int32(uint32(a0) >> 6)
	dm = base.F64_convert_i32_u(b8)
	a1 = b8
	ai = b7
	W = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(b7), float64(6.7108864e+07)), dm), float64(1.1102230246251565e-16))
	aP = dm
	goto a8
a9:
	aj = 0
	eP = m.G1
	if eP == 2 {
		goto bt
	}
	bD = W
	b9 = aj
	ca = aj
	cb = aj
bu:
	eX = m.G1
	if eX == 2 {
		goto bv
	}
	a2 = aj
bw:
	e4 = m.G1
	if e4 == 0 {
		goto bx
	}
	al = b9
	am = ca
	a4 = cb
by:
	e7 = m.G1
	cd = 0
	if base.B2i32(e7 == cd)|base.B2i32(a2 == cd) != 0 {
		goto bz
	}
	x = al
bA:
	fa = m.G1
	if fa == 0 {
		goto bB
	}
	a5 = am
bC:
	fb = m.G1
	if fb == 0 {
		goto bD
	}
bE:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(a2 == 1) != 0 {
		goto bF
	}
e:
	ff = m.G1
	if ff == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fp = m.G1
	if fp == 1 {
		d = a1
		e = ai
		f = l
		h = W
		i = aP
		g = 5
		goto a
	}
	a6 = ci
	goto ba
bt:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eT)))
	iL = *(*float64)(unsafe.Add(a, uint32(ak)))
	eU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bD = iL
	b9 = eW
	ca = eU
	cb = eV
	goto bu
o:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = ch
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*float64)(unsafe.Add(a, uint32(an))) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = a4
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	ci = 0
	goto n
bv:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	a2 = e3
	goto bw
bx:
	e5 = m.G0
	a3 = e5 - 16
	m.G0 = a3
	cc = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cc
	e6 = *(*int32)(unsafe.Add(a, _consts[68]))
	al = cc
	am = e6
	a4 = a3
	goto by
bz:
	m.StepsLeft = b - 1
	e8 = Fn4356(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cf = al
		cg = am
		ch = 0
		goto o
	}
	x = e8
	goto bA
bB:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bD
	a5 = base.B2i32(x == 0)
	goto bC
bD:
	if a5 != 0 {
		goto e
	}
	if x&3 != 0 {
		goto e
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fc&8 != 0 {
		goto e
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn8322(m, x)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fe = m.G1
	if fe == ce {
		cf = x
		cg = a5
		ch = ce
		goto o
	}
	goto e
bG:
	m.G0 = a4 + 16
	ci = x
	goto n
Q:
	a8 = 2
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = base.B2i32(R == a8)
	if R == a8 {
		A = a8
		G = R
		H = ck
		I = C
		J = j
		goto b
	}
	ao = base.B2i32(R == 0)
	n = R
	ap = ck
	goto R
S:
	if ao != 0 {
		a9 = ao
		goto p
	}
	cl = n & 3
	if cl != 0 {
		a9 = cl
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = base.B2i32(cm&31 == 4)
	if cm&31 == 4 {
		as = cn
		at = ap
		goto k
	}
	a9 = cn
p:
	ba = a9
	goto T
U:
	co = 0
	fu = m.G1
	if fu == 2 {
		goto bH
	}
	r = n
	cq = co
bI:
	fB = m.G1
	if fB == 2 {
		goto bJ
	}
	cr = co
bK:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	bb = cq
bM:
	fK = m.G1
	cs = 0
	if base.B2i32(fK == cs)|base.B2i32(cr == cs) != 0 {
		goto bN
	}
	y = r
bO:
	fN = m.G1
	if fN == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fY = m.G1
	if fY == 1 {
		d = ba
		e = n
		f = ap
		h = C
		i = j
		g = 6
		goto a
	}
	F = S
	goto V
bH:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cp)))
	fA = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	r = fz
	cq = fA
	goto bI
bQ:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bc
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = r
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bb
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	S = 0
	goto c
bJ:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cr = fH
	goto bK
bL:
	if r&1 != 0 {
		goto bR
	}
	if r == 0 {
		goto h
	}
	if r&2 != 0 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if fJ&31 != 10 {
		goto h
	}
	S = r
	goto c
bR:
	S = r
	goto c
h:
	bb = 2
	goto bM
bN:
	bc = 0
	m.StepsLeft = b - 1
	fL = Fn8653(m, r, 3345, bc, bc)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bQ
	}
	y = fL
	goto bO
bP:
	if y == 10 {
		aq = bb
		goto i
	}
	if y&1 != 0 {
		goto bS
	}
	ct = 2
	if y == 0 {
		aq = ct
		goto i
	}
	if y&2 != 0 {
		aq = ct
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if fO&31 != 10 {
		goto bT
	}
	cu = y
bU:
	aq = cu
i:
	S = aq
	goto c
bS:
	S = y
	goto c
bT:
	cu = 2
	goto bU
W:
	cw = base.B2i32(F == 2)
	if F == 2 {
		as = F
		at = cw
		goto k
	}
	ar = cw
	goto X
Y:
	cx = 1
	m.StepsLeft = b - 1
	f1 = Fn6696(m, K, v, k, F, cx)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cx {
		d = F
		e = n
		f = ar
		h = C
		i = j
		g = 7
		goto a
	}
	bd = f1
	goto Z
aa:
	cy = 0
	f5 = m.G1
	if f5 == 2 {
		goto bV
	}
	o = n
	cA = cy
bW:
	gc = m.G1
	if gc == 2 {
		goto bX
	}
	au = cy
bY:
	gj = m.G1
	if gj != 0 {
		goto bZ
	}
	av = base.B2i32(o == 0)
b0:
	gk = m.G1
	if gk == 0 {
		goto b1
	}
	aw = av
b2:
	gn = m.G1
	cC = 0
	if base.B2i32(gn == cC)|base.B2i32(au == cC) != 0 {
		goto b3
	}
	ax = aw
b4:
	gr = m.G1
	if gr == 0 {
		goto b5
	}
	be = ax
q:
	gs = m.G1
	if gs == 0 {
		goto b6
	}
	ay = be
b7:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(au == 1) != 0 {
		goto b8
	}
	az = ay
b9:
	gx = m.G1
	if gx == 0 {
		goto ca
	}
	cE = az
cb:
	gy = m.G1
	if gy == 0 {
		goto cc
	}
cd:
	cF = cE
ce:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(au == 2) != 0 {
		goto cf
	}
	cG = o
cg:
	bf = cG
r:
	gD = m.G1
	if gD == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gN = m.G1
	if gN == 1 {
		d = as
		e = n
		f = at
		h = C
		i = j
		g = 8
		goto a
	}
	O = aA
	goto ab
bV:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cz)))
	gb = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	o = ga
	cA = gb
	goto bW
j:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = bh
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bg
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 8
	aA = 0
	goto f
bX:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	au = gi
	goto bY
bZ:
	av = cA
	goto b0
b1:
	if av != 0 {
		be = av
		goto q
	}
	cB = o & 3
	if cB != 0 {
		be = cB
		goto q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	if gl&31 == 4 {
		bf = o
		goto r
	}
	gm = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = gm
	goto b2
b3:
	m.StepsLeft = b - 1
	gp = Fn5966(m, o, aw)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bg = aw
		bh = 0
		goto j
	}
	ax = gp
	goto b4
b5:
	if ax != 0 {
		cE = ax
		goto cb
	}
	aA = 2
	goto f
b6:
	gt = *(*int32)(unsafe.Add(a, _consts[69]))
	ay = gt
	goto b7
b8:
	m.StepsLeft = b - 1
	gv = Fn5966(m, o, ay)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gw = m.G1
	if gw == cD {
		bg = ay
		bh = cD
		goto j
	}
	az = gv
	goto b9
ca:
	if az != 0 {
		cF = az
		goto ce
	}
	aA = 2
	goto f
cc:
	gz = *(*int32)(unsafe.Add(a, uint32(o)))
	if gz&31 == 4 {
		bf = o
		goto r
	}
	goto cd
cf:
	m.StepsLeft = b - 1
	gB = Fn5987(m, o, 4, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bg = cF
		bh = 2
		goto j
	}
	cG = gB
	goto cg
ch:
	aA = bf
	goto f
ac:
	p = at
	goto ad
ae:
	if p != 0 {
		bu = O
		aL = n
		bG = C
		bH = j
		goto aI
	}
	X = *(*float64)(unsafe.Add(a, uint32(O+12)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(X)&9223372036854775807) {
		c8 = O
		c9 = n
		da = p
		dq = X
		dr = j
		goto I
	}
	cI = 2
	bi = base.F64_lt(X, float64(0))
	if bi != 0 {
		A = cI
		G = bi
		H = p
		I = X
		J = j
		goto b
	}
	bj = cI
	bk = bi
	D = X
	goto af
ag:
	if k != 0 {
		cK = bj
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aB = q + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	gS = Fn6668(m, K, aB, 8)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		d = aB
		e = bk
		f = p
		h = D
		i = j
		g = 9
		goto a
	}
	cJ = gS
	goto aj
ak:
	gV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = gV
	dn = j
	bn = gW
	goto aA
am:
	cL = *(*int32)(unsafe.Add(a, uint32(v+24)))
	T = cL
	U = base.B2i32(cL == 0)
	goto an
ao:
	cM = gY
	goto ap
aq:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 10) != 0 {
		goto ci
	}
	bE = j
cj:
	g1 = m.G1
	if g1 == 0 {
		cU = T
		aF = U
		P = bE
		goto aD
	}
	aQ = bE
	goto ar
ci:
	cN = 1
	m.StepsLeft = b - 1
	iM = m.T0[T].(func(*base.Module, int32, int32) float64)(m, k, cN)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == cN {
		d = T
		e = U
		f = p
		h = D
		i = j
		g = 10
		goto a
	}
	bE = iM
	goto cj
as:
	cO = v + 16
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	aC = cO
	aD = g3
	goto at
au:
	m.StepsLeft = b - 1
	g5 = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		d = aC
		e = aD
		f = p
		h = D
		i = aQ
		g = 11
		goto a
	}
	bl = g5
	goto av
aw:
	g8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = g8
	goto ax
ay:
	m.StepsLeft = b - 1
	ha = m.T0[aE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		d = aE
		e = bl
		f = p
		h = D
		i = aQ
		g = 12
		goto a
	}
	cP = ha
	goto az
aB:
	cQ = int32(uint32(bm) >> 5)
	cR = int32(uint32(bn) >> 6)
	cS = cR
	cT = cQ
	do = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(cQ), float64(6.7108864e+07)), base.F64_convert_i32_u(cR)), float64(1.1102230246251565e-16))
	goto aC
aE:
	cV = base.F64_gt(D, float64(0))
	if cV != 0 {
		goto ck
	}
	dp = P
cl:
	bo = cV
	Y = dp
	goto aF
ck:
	dp = base.F64_mul(D, P)
	goto cl
aG:
	aG = 0
	hf = m.G1
	if hf == 2 {
		goto cm
	}
	bF = Y
	cW = aG
	cX = aG
	cY = aG
cn:
	hn = m.G1
	if hn == 2 {
		goto co
	}
	bp = aG
cp:
	hu = m.G1
	if hu == 0 {
		goto cq
	}
	aI = cW
	aJ = cX
	br = cY
cr:
	hx = m.G1
	c0 = 0
	if base.B2i32(hx == c0)|base.B2i32(bp == c0) != 0 {
		goto cs
	}
	z = aI
ct:
	hA = m.G1
	if hA == 0 {
		goto cu
	}
	bs = aJ
cv:
	hB = m.G1
	if hB == 0 {
		goto cw
	}
cx:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bp == 1) != 0 {
		goto cy
	}
g:
	hF = m.G1
	if hF == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hP = m.G1
	if hP == 1 {
		d = bo
		e = aF
		f = p
		h = Y
		i = P
		g = 13
		goto a
	}
	bt = c5
	goto aH
cm:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hj)))
	iN = *(*float64)(unsafe.Add(a, uint32(aH)))
	hk = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bF = iN
	cW = hm
	cX = hk
	cY = hl
	goto cn
t:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = c4
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*float64)(unsafe.Add(a, uint32(aK))) = bF
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = br
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	c5 = 0
	goto s
co:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	bp = ht
	goto cp
cq:
	hv = m.G0
	bq = hv - 16
	m.G0 = bq
	cZ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cZ
	hw = *(*int32)(unsafe.Add(a, _consts[68]))
	aI = cZ
	aJ = hw
	br = bq
	goto cr
cs:
	m.StepsLeft = b - 1
	hy = Fn4356(m, aI, aJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		c2 = aI
		c3 = aJ
		c4 = 0
		goto t
	}
	z = hy
	goto ct
cu:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bF
	bs = base.B2i32(z == 0)
	goto cv
cw:
	if bs != 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hC&8 != 0 {
		goto g
	}
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn8322(m, z)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hE = m.G1
	if hE == c1 {
		c2 = z
		c3 = bs
		c4 = c1
		goto t
	}
	goto g
cz:
	m.G0 = br + 16
	c5 = z
	goto s
aJ:
	m.StepsLeft = b - 1
	hS = Fn6695(m, K, v, k, aL)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		d = bu
		e = aL
		f = p
		h = bG
		i = bH
		g = 14
		goto a
	}
	c6 = hS
	goto aK
aL:
	m.G0 = q + 16
	m.StepsLeft = b
	return A
F:
	c7 = 1
	m.StepsLeft = b - 1
	Fn8492(m, aM, 0, c7)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == c7 {
		d = aM
		e = bv
		f = bw
		h = bI
		i = bJ
		g = 15
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	hZ = m.G1
	if hZ == 2 {
		goto cA
	}
	dc = bx
	dd = bx
cB:
	h6 = m.G1
	if h6 == 2 {
		goto cC
	}
	by = bx
cD:
	id = m.G1
	if id == 0 {
		goto cE
	}
	aN = dc
	bA = dd
cF:
	ih = m.G1
	de = 0
	if base.B2i32(ih == de)|base.B2i32(by == de) != 0 {
		goto cG
	}
	bB = aN
cH:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(by == 1) != 0 {
		goto cI
	}
cJ:
	im = m.G1
	if im == 0 {
		goto cK
	}
cL:
	iw = m.G1
	if iw == 1 {
		d = c8
		e = c9
		f = da
		h = dq
		i = dr
		g = 16
		goto a
	}
	goto K
cA:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(db)))
	h5 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = h4
	dd = h5
	goto cB
u:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = di
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dh
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bA
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 8
	goto cL
cC:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	by = ic
	goto cD
cE:
	ie = m.G0
	bz = ie - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 37
	ig = *(*int32)(unsafe.Add(a, _consts[41]))
	aN = bz + 12
	bA = ig
	goto cF
cG:
	df = 1
	m.StepsLeft = b - 1
	ii = Fn5978(m, df, aN, bA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == df {
		dh = aN
		di = 0
		goto u
	}
	bB = ii
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4016(m, bB)
	a = m.M
	b = m.StepsLeft
	dg = 1
	il = m.G1
	if il == dg {
		dh = bB
		di = dg
		goto u
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var d, c, aJ, aK, aL, R, S, aM, z, bx, by, bz, bA, bB, bC, bD int32
	var i, bE, bF, aN, bG, bH, ak, bI, bJ, bK, T, j, f, w, bL, aO int32
	var bM, bN, al, bO, U, bP, bQ, bR, am, aP, bS, an, g, e, bT, bU int32
	var V, bV, W, bW, bX, aQ, bY, ao, bZ, aR, b0, ap, aS, H, b1, X int32
	var b2, Y, b3, b4, b5, Z, b6, b7, aT, aU, aq, b8, b9, ar, ca, as int32
	var aa, I, cb, cc, cd, ab, ce, cf, aV, aW, J, A, B, cg, ch, ci int32
	var ac, cj, aX, ck, cl, D, cm, aY, at, cn, co, cp, au, cq, K, L int32
	var N, O, cr, cs, ct, aZ, a0, x, ad, ae, cu, cv, a1, af, a2, a3 int32
	var cw, a4, a5, cx, a6, a7, av, a8, a9, ba, aw, C, cy, cz, cA, E int32
	var cB, cC, ax, cD, cE, cF, ay, cG, y, P, bb, F, az, aA, aB, cH int32
	var ag, cI, ah, cJ, cK, cL, ai, cM, cN, bc, bd, be, cO, cP, aC, bf int32
	var aD, aE, aF, Q, aj, cQ, cR, cS, bg, cT, aG, aH, cU, aI, bh, G int32
	var cV, bi, h, cW, k, l, n, o, p, q, r, s, cX, cY, cZ, c0 int32
	var c1, c2, u, c3, c4, c5 int32
	v = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	d = l0
	c = l1
	aJ = v
	aK = v
	aL = v
	R = v
	S = v
	aM = v
	z = v
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	i = v
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	T = aJ
	j = aK
	f = aL
	w = aM
r:
	bL = m.G1
	aO = 0
	if base.B2i32(bL == aO)|base.B2i32(i == aO) != 0 {
		goto s
	}
	al = T
t:
	bO = m.G1
	if bO != 0 {
		goto u
	}
	U = base.B2i32(al == 0)
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	an = U
	g = R
	e = S
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	V = an
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	W = V
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	ao = z
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
F:
	aS = W
	H = ao
G:
	b1 = m.G1
	if b1 != 0 {
		goto H
	}
	X = base.B2i32(j == 2)
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	Y = X
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	Z = j
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
	aT = Z
O:
	aU = Y
	aq = aT
P:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	aa = aU
	I = aq
R:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	ab = g
T:
	ce = m.G1
	if ce == 0 {
		goto U
	}
	aV = I
V:
	aW = aa
	J = aV
	A = ab
	B = H
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	ac = aW
Y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	D = ac
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	at = J
ac:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
	au = at
ae:
	cq = m.G1
	if cq == 0 {
		a0 = D
		x = au
		ad = A
		ae = B
		goto af
	}
	K = D
	L = au
	N = A
	O = B
e:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aZ = L
ah:
	a0 = K
	x = aZ
	ad = N
	ae = O
af:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	aw = d
	C = a0
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	E = c
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	ax = aw
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	ay = ax
ap:
	cG = m.G1
	if cG == 0 {
		goto aq
	}
	y = ay
	P = E
	bb = C
	F = x
	az = ad
	aA = e
	aB = ae
ar:
	cH = m.G1
	if cH != 0 {
		goto as
	}
	ag = base.B2i32(F == 2)
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	ah = ag
av:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 9) != 0 {
		goto aw
	}
	ai = F
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
	bc = ai
az:
	bd = ah
	be = bc
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	aF = y
	Q = bd
	aj = be
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 10) != 0 {
		goto aD
	}
	bg = aF
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
	aG = Q
	aH = aj
f:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	bh = aG
aH:
	G = bh
c:
	cV = m.G1
	if cV != 0 {
		goto aI
	}
	bi = 6
aJ:
	h = bi
a:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bo
	c = bw
	aJ = bp
	aK = bq
	aL = br
	R = bt
	S = bs
	aM = bu
	z = bv
	goto n
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 36
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	i = bD
	goto p
q:
	bF = m.G0
	aN = bF - 32
	m.G0 = aN
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if bG&4064 != 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = bH
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bK = *(*int32)(unsafe.Add(a, _consts[70]))
	T = bK
	j = bJ
	f = bI
	w = aN
	goto r
aL:
	ak = d + 16
	goto aM
s:
	m.StepsLeft = b - 1
	bM = Fn5966(m, c, T)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = d
		l = c
		n = T
		o = j
		p = R
		q = S
		r = z
		s = 0
		goto b
	}
	al = bM
	goto t
u:
	U = al
	goto v
w:
	if U != 0 {
		y = d
		P = c
		bb = U
		F = j
		az = R
		aA = S
		aB = z
		goto ar
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bQ&4064 != 0 {
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	am = bR
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	if f == 2 {
		goto g
	}
	if aP != 2 {
		goto g
	}
	h = 0
	goto a
aN:
	am = c + 16
	goto aO
g:
	an = base.B2i32(j == 2)
	g = bS
	e = aP
	goto x
y:
	if an == 0 {
		goto aP
	}
	bU = base.B2i32(g == 2)
	if g == 2 {
		aW = bU
		J = j
		A = g
		B = z
		goto W
	}
aQ:
	V = base.B2i32(e == 2)
	goto z
aP:
	if g != 2 {
		goto aQ
	}
	h = 0
	goto a
A:
	if V != 0 {
		aS = V
		H = z
		goto G
	}
	W = 0
	goto B
C:
	m.StepsLeft = b - 1
	bX = Fn6743(m, g, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bY = m.G1
	if bY == aQ {
		k = d
		l = c
		n = W
		o = j
		p = g
		q = e
		r = z
		s = aQ
		goto b
	}
	ao = bX
	goto D
E:
	aR = 0
	if c == aR {
		ap = aR
		goto h
	}
	if c&3 != 0 {
		ap = 0
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = b0 >> 31
h:
	if ap < ao {
		h = W
		goto a
	}
	goto F
H:
	X = aS
	goto I
J:
	if X != 0 {
		aU = X
		aq = j
		goto P
	}
	Y = 0
	goto K
L:
	m.StepsLeft = b - 1
	b4 = Fn6743(m, j, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		k = d
		l = c
		n = Y
		o = j
		p = g
		q = e
		r = H
		s = 2
		goto b
	}
	Z = b4
	goto M
N:
	b7 = base.B2i32(0 < Z)
	if 0 < Z {
		h = Y
		goto a
	}
	aT = b7
	goto O
Q:
	b9 = base.B2i32(f == 2)
	if f == 2 {
		K = b9
		L = aq
		N = g
		O = H
		goto e
	}
	ar = 0
	if d == ar {
		as = ar
		goto i
	}
	if d&3 != 0 {
		as = 0
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	as = ca >> 31
i:
	aa = ar
	I = as
	goto R
S:
	m.StepsLeft = b - 1
	cc = Fn6743(m, g, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = d
		l = c
		n = aa
		o = I
		p = g
		q = e
		r = H
		s = 3
		goto b
	}
	ab = cc
	goto T
U:
	cf = base.B2i32(I < ab)
	if I < ab {
		h = aa
		goto a
	}
	aV = cf
	goto V
X:
	ch = base.B2i32(f == 2)
	if f == 2 {
		K = ch
		L = J
		N = A
		O = B
		goto e
	}
	ci = base.B2i32(e == 2)
	if e == 2 {
		K = ci
		L = J
		N = A
		O = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	ac = w + 16
	goto Y
Z:
	aX = 1
	m.StepsLeft = b - 1
	ck = Fn8516(m, f, 135, aX, ac)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aX {
		k = d
		l = c
		n = ac
		o = J
		p = A
		q = e
		r = B
		s = 4
		goto b
	}
	D = ck
	goto aa
ab:
	aY = base.B2i32(D != 2)
	if aY != 0 {
		at = aY
		goto ac
	}
	h = 0
	goto a
ad:
	m.StepsLeft = b - 1
	co = Fn3158(m, D, f, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = d
		l = c
		n = D
		o = at
		p = A
		q = e
		r = B
		s = 5
		goto b
	}
	au = co
	goto ae
ag:
	m.StepsLeft = b - 1
	cs = Fn6743(m, f, e)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = d
		l = c
		n = K
		o = L
		p = N
		q = e
		r = O
		s = 6
		goto b
	}
	aZ = cs
	goto ah
ai:
	cv = base.B2i32(d == 0)
	if d == 0 {
		a5 = cv
		goto j
	}
	a1 = d & 3
	if a1 != 0 {
		a5 = a1
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 0
	a3 = base.B2i32(c == a2)
	if a3 == a2 {
		goto aR
	}
	a4 = a3
aS:
	if 0 <= af {
		goto d
	}
	aG = a4
	aH = x
	goto f
k:
	if 0 <= x {
		G = a8
		goto c
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	aw = ba
	C = a9
	goto aj
aT:
	if af < 0 {
		aG = a7
		aH = x
		goto f
	}
	a8 = a7
	goto k
d:
	av = 0
	if av <= x {
		G = av
		goto c
	}
	h = av
	goto a
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = base.B2i32(a6^af < 0)
	if a6^af < 0 {
		goto aT
	}
	goto d
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= cx {
		goto d
	}
	a8 = a5
	goto k
aR:
	cw = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		goto aU
	}
	a4 = cw
	goto aS
ak:
	m.StepsLeft = b - 1
	cz = Fn4040(m, 3783, c, 0, 2, w)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = aw
		l = c
		n = C
		o = x
		p = ad
		q = e
		r = ae
		s = 7
		goto b
	}
	E = cz
	goto al
am:
	cC = base.B2i32(E == 2)
	if E == 2 {
		h = C
		goto a
	}
	ax = cC
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn6743(m, f, E)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = ax
		l = E
		n = C
		o = x
		p = ad
		q = e
		r = ae
		s = 8
		goto b
	}
	ay = cE
	goto ap
aq:
	if 0 <= ay {
		G = C
		goto c
	}
	h = C
	goto a
as:
	ag = bb
	goto at
au:
	if ag != 0 {
		bd = ag
		be = F
		goto aA
	}
	ah = 0
	goto av
aw:
	m.StepsLeft = b - 1
	cK = Fn6743(m, F, P)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = y
		l = P
		n = ah
		o = F
		p = az
		q = aA
		r = aB
		s = 9
		goto b
	}
	ai = cK
	goto ax
ay:
	cN = base.B2i32(0 < ai)
	if 0 < ai {
		h = ah
		goto a
	}
	bc = cN
	goto az
aB:
	cP = base.B2i32(f == 2)
	if f == 2 {
		G = cP
		goto c
	}
	aC = 0
	if y == aC {
		aD = y
		aE = aC
		goto l
	}
	if y&3 != 0 {
		aD = y
		aE = 0
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = bf
	aE = bf >> 31
l:
	aF = aD
	Q = aC
	aj = aE
	goto aC
aD:
	m.StepsLeft = b - 1
	cR = Fn6743(m, P, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = aF
		l = P
		n = Q
		o = aj
		p = az
		q = aA
		r = aB
		s = 10
		goto b
	}
	bg = cR
	goto aE
aF:
	if aj < bg {
		h = Q
		goto a
	}
	G = Q
	goto c
aG:
	aI = 0
	if aH <= aI {
		h = aI
		goto a
	}
	bh = aI
	goto aH
aI:
	bi = G
	goto aJ
aK:
	m.G0 = w + 32
	m.StepsLeft = b
	return h
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c1, c2, c3, c4, c5, v, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, B, P, y, bS, bT, bU, bV, bW, a9, C, D, dh, di, dj int32
	var dk, dl, dm, dn, g, do, dp, ba, bX, dq, bb, dr, ds, bY, at, i int32
	var h, e, z, dt, au, du, bZ, b0, b1, bc, bd, dv, b2, b3, dw, dx int32
	var W, b4, dy, av, X, Y, dz, dA, b5, dB, aw, dC, dD, dE, b6, b7 int32
	var b8, d, b9, be, dF, bf, ca, dG, ax, Q, c, f, dH, Z, dI, cb int32
	var dJ, dK, dL, ay, dM, cc, cd, ce, dN, dO, aa, cf, dP, dQ, dR, az int32
	var dS, dT, bg, dU, cg, ch, ci, H, F, aA, dV, ab, ac, ad, dW, dX int32
	var dY, dZ, aB, d0, cj, ck, cl, cm, cn, bh, R, S, T, d1, co, cp int32
	var cq, cr, I, ae, bi, bj, aC, d2, cs, aD, ct, cu, cv, cw, cx, cy int32
	var cz, bk, bl, af, J, ag, ah, U, ai, d3, d4, d5, aE, d6, cA, bm int32
	var cB, bn, bo, cC, bp, bq, aj, br, d7, cD, cE, cF, cG, K, L, ak int32
	var G, E, aF, N, O, d8, d9, cH, cI, ea, eb, ec, aG, ed, cJ, bs int32
	var ee, ef, al, eg, cK, cL, bt, aH, cM, am, aI, aJ, aK, aL, aM, aN int32
	var eh, ei, an, ej, bu, ek, el, em, en, eo, cN, ep, eq, w, cO, er int32
	var es, et, eu, ev, ew, ex, cP, ey, aO, cQ, ez, eA, bv, bw, eB, cR int32
	var eC, eD, cS, aP, eE, eF, eG, eH, eI, eJ, eK, cT, eL, eM, eN, aQ int32
	var eO, aR, eP, eQ, eR, eS, cU, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var eT, eU, aS, eV, eW, eX, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var eY, cV, aT, aU, aV, aW, aX, ao, aY, aZ, a0, a1, eZ, cW, V, ap int32
	var aq, a2, a3, bQ, ar, as, a4, a5, e0, e1, a6, e2, e3, e4, a7, e5 int32
	var cX, a8, cY, cZ, bR, c0, e6, e7, e8, j, k, l, n, o, p, q int32
	var r, s, t, u, e9, fa, fb, fc, fd, fe, x, ff, fg, fh int32
	A = 0
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	B = l0
	P = l1
	y = l2
	bS = A
	bT = A
	bU = A
	bV = A
	bW = A
	a9 = A
	C = A
	D = A
m:
	dh = m.G1
	if dh == 2 {
		goto n
	}
	g = A
o:
	do = m.G1
	if do == 0 {
		goto p
	}
	at = bS
	i = bT
	h = bU
	e = bV
	z = bW
q:
	dt = m.G1
	if dt == 0 {
		goto r
	}
	bc = at
	bd = a9
s:
	dv = m.G1
	b2 = 0
	if base.B2i32(dv == b2)|base.B2i32(g == b2) != 0 {
		goto t
	}
u:
	dx = m.G1
	if dx == 0 {
		goto v
	}
	W = bc
	b4 = bd
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	av = B
	X = P
	Y = b4
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aw = av
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	dD = base.B2i32(aw == 0)
	if aw == 0 {
		bt = dD
		aH = X
		cM = y
		am = W
		aI = i
		aJ = h
		aK = z
		aL = Y
		aM = C
		aN = D
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b6 = dE
	b7 = e + 8
D:
	b8 = X
	d = b6
	b9 = Y
	be = b7
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	ax = be
	Q = b8
	c = y
	f = b9
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	Z = ax
I:
	dI = m.G1
	if Z != 0 {
		goto J
	}
	cb = 1
K:
	if cb != 0 {
		goto L
	}
	ce = Z
M:
	dN = m.G1
	dO = m.G1
	if dO != 0 {
		goto N
	}
	aa = base.B2i32(i == 2)
O:
	if aa != 0 {
		goto P
	}
	cf = 1
Q:
	if cf == 0 {
		bg = aa
		goto e
	}
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	az = aa
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	bg = az
e:
	dU = m.G1
	if dU != 0 {
		goto U
	}
	cg = d
	ch = 0
	ci = -1
V:
	H = cg
	F = ch
	aA = ci
W:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	ab = i
	ac = z
	ad = C
Y:
	dW = m.G1
	if dW|ab == 0 {
		goto Z
	}
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	aB = ab
ab:
	d0 = m.G1
	if d0 == 0 {
		goto ac
	}
	ck = aB
	cl = h
	cm = ac
	cn = ad
ad:
	bh = ck
	R = cl
	S = cm
	T = cn
f:
	d1 = m.G1
	if d1 == 0 {
		goto ae
	}
	cq = aA
	cr = H
	I = bh
	ae = R
	bi = S
	bj = T
	aC = F
af:
	d2 = m.G1
	if d2 == 0 {
		goto ag
	}
	cw = cq
	cx = cr
	cy = d
	cz = bj
ah:
	bk = cw
	bl = cx
	af = cy
	J = I
	ag = ae
	ah = bi
	U = cz
	ai = aC
ai:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	aE = bk
ak:
	d6 = m.G1
	if d6 == 0 {
		goto al
	}
	cB = aE
	bn = bl
	bo = af
	cC = J
	bp = ag
	bq = ah
	aj = U
	br = ai
am:
	d7 = m.G1
	if d7 == 0 {
		goto an
	}
	cF = cB
	cG = cC
ao:
	K = cF
	L = bn
	ak = bo
	G = cG
	E = bp
	aF = bq
	N = aj
	O = br
g:
	d8 = m.G1
	d9 = m.G1
	if d9 != 0 {
		goto ap
	}
	cH = base.B2i32(E == 2)
aq:
	if cH != 0 {
		goto ar
	}
	cI = 1
as:
	if cI != 0 {
		goto at
	}
	bs = ak
au:
	ee = m.G1
	if ee == 0 {
		goto av
	}
	al = bs
aw:
	eg = m.G1
	if eg == 0 {
		goto ax
	}
	bt = K
	aH = L
	cM = c
	am = al
	aI = G
	aJ = E
	aK = aF
	aL = f
	aM = N
	aN = O
C:
	eh = m.G1
	if eh == 0 {
		goto ay
	}
	an = cM
az:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 7) != 0 {
		goto aA
	}
	aR = bt
aB:
	eP = m.G1
	if eP == 0 {
		goto aC
	}
aD:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	eS = m.G1
	if eS == 0 {
		goto aG
	}
	cU = aR
	bx = aH
	by = an
	bz = am
	bA = aI
	bB = aJ
	bC = aK
	bD = aL
	bE = aM
	bF = aN
aH:
	eT = m.G1
	if eT == 0 {
		goto aI
	}
	aS = cU
aJ:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	eX = m.G1
	if eX == 0 {
		goto aM
	}
	bG = aS
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	bO = bE
	bP = bF
h:
	eY = m.G1
	if eY != 0 {
		goto aN
	}
	cV = -1
aO:
	aT = bG
	aU = bH
	aV = bI
	aW = bJ
	aX = bK
	ao = bL
	aY = cV
	aZ = bN
	a0 = bO
	a1 = bP
c:
	eZ = m.G1
	if eZ != 0 {
		goto aP
	}
	cW = ao
aQ:
	V = aT
	ap = aU
	aq = cW
	a2 = aW
	a3 = aX
	bQ = ao
	ar = aY
	as = aZ
	a4 = a0
	a5 = a1
i:
	e0 = m.G1
	if e0 == 0 {
		goto aR
	}
	a6 = bQ
aS:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 10) != 0 {
		goto aT
	}
	a7 = a2
aU:
	e5 = m.G1
	if e5 == 0 {
		goto aV
	}
	bR = V
	c0 = a6
aW:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 11) != 0 {
		goto aX
	}
aY:
	e8 = m.G1
	if e8 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 44
	c5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	da = *(*int32)(unsafe.Add(a, uint32(v)+20))
	db = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+32))
	de = *(*int32)(unsafe.Add(a, uint32(v)+36))
	df = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = c6
	P = dg
	y = c7
	bS = c8
	bT = c9
	bU = da
	bV = db
	bW = dc
	a9 = dd
	C = de
	D = df
	goto m
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = u
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = t
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
n:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	g = dn
	goto o
p:
	dp = m.G0
	ba = dp - 16
	m.G0 = ba
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if bX&1040384 != 0 {
		goto a0
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bb = dq
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = bY
	at = base.B2i32(B <= bY)
	i = ds
	h = dr
	e = ba
	z = bX
	goto q
a0:
	bb = y + 16
	goto a1
r:
	if at != 0 {
		b0 = at
		b1 = a9
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	du = base.B2i32(B == 1)
	if B == 1 {
		W = au
		b4 = du
		goto w
	}
	bZ = base.B2i32(B != 2)
	if B != 2 {
		b0 = au
		b1 = bZ
		goto j
	}
	b8 = P
	d = au
	b9 = bZ
	be = P + 4
	goto E
j:
	bc = b0
	bd = b1
	goto s
t:
	b3 = 1
	m.StepsLeft = b - 1
	Fn8492(m, B, b3, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == b3 {
		j = B
		k = P
		l = y
		n = bc
		o = i
		p = h
		q = z
		r = bd
		s = C
		t = D
		u = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	av = e + 12
	X = e + 8
	Y = e + 4
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn6708(m, W, av, X, Y)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	dB = m.G1
	if dB == b5 {
		j = av
		k = X
		l = y
		n = W
		o = i
		p = h
		q = z
		r = Y
		s = C
		t = D
		u = b5
		goto a
	}
	aw = dA
	goto A
B:
	b6 = W
	b7 = aw
	goto D
F:
	bf = 0
	ca = base.B2i32(y&3 == bf) & base.B2i32(y != bf)
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	ax = base.B2i32(d == 2)
	Q = ca
	c = dG
	f = ca & base.B2i32(z < bf)
	goto G
H:
	if ax != 0 {
		cq = ax
		cr = Q
		I = i
		ae = h
		bi = z
		bj = C
		aC = D
		goto af
	}
	Z = base.B2i32(c == 2)
	goto I
J:
	cb = dI
	goto K
L:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 2) != 0 {
		goto a2
	}
	ay = Z
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
	cd = ay
a5:
	ce = cd
	goto M
a2:
	m.StepsLeft = b - 1
	dK = Fn6758(m, d, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		j = Z
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 2
		goto a
	}
	ay = dK
	goto a3
a4:
	cc = base.B2i32(0 < ay)
	if 0 < ay {
		cU = cc
		bx = Q
		by = c
		bz = d
		bA = i
		bB = h
		bC = z
		bD = f
		bE = C
		bF = D
		goto aH
	}
	cd = cc
	goto a5
N:
	aa = ce
	goto O
P:
	cf = dN
	goto Q
R:
	m.StepsLeft = b - 1
	dQ = Fn6758(m, i, d)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		j = aa
		k = Q
		l = c
		n = d
		o = i
		p = h
		q = z
		r = f
		s = C
		t = D
		u = 3
		goto a
	}
	az = dQ
	goto S
T:
	dT = base.B2i32(az < 0)
	if az < 0 {
		bg = dT
		goto e
	}
	H = i
	F = 1
	aA = 0
	goto W
U:
	cg = Q
	ch = D
	ci = bg
	goto V
X:
	ab = base.B2i32(h != 2)
	ac = 0
	ad = 1
	goto Y
Z:
	bh = ab
	R = 2
	S = ac
	T = ad
	goto f
aa:
	m.StepsLeft = b - 1
	dY = Fn6758(m, h, d)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = aA
		k = H
		l = c
		n = d
		o = ab
		p = h
		q = ac
		r = f
		s = ad
		t = F
		u = 4
		goto a
	}
	aB = dY
	goto ab
ac:
	cj = base.B2i32(0 <= aB)
	if 0 <= aB {
		bh = cj
		R = h
		S = ac
		T = ad
		goto f
	}
	ck = cj
	cl = d
	cm = -1
	cn = 0
	goto ad
ae:
	co = base.B2i32(c == 2)
	if c == 2 {
		aT = aA
		aU = H
		aV = c
		aW = d
		aX = co
		ao = R
		aY = S
		aZ = f
		a0 = T
		a1 = F
		goto c
	}
	cp = base.B2i32(F == 0)
	if F == 0 {
		cB = cp
		bn = H
		bo = d
		cC = co
		bp = R
		bq = S
		aj = T
		br = F
		goto am
	}
	bk = cp
	bl = H
	af = d
	J = H
	ag = R
	ah = S
	U = T
	ai = F
	goto ai
ag:
	if c == 2 {
		goto a6
	}
	aD = 2
	ct = 1
	cu = 0
	cv = base.B2i32(I == aD)
	if I == aD {
		K = cu
		L = aD
		ak = cv
		G = I
		E = ae
		aF = bi
		N = ct
		O = aC
		goto g
	}
	cw = cu
	cx = aD
	cy = cv
	cz = ct
	goto ah
a6:
	cs = 0
	V = cs
	ap = I
	aq = ae
	a2 = d
	a3 = I
	bQ = ae
	ar = cs
	as = f
	a4 = bj
	a5 = aC
	goto i
aj:
	m.StepsLeft = b - 1
	d4 = Fn6758(m, J, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = bk
		k = bl
		l = c
		n = af
		o = J
		p = ag
		q = ah
		r = f
		s = U
		t = ai
		u = 5
		goto a
	}
	aE = d4
	goto ak
al:
	cA = base.B2i32(0 < aE)
	if 0 < aE {
		goto a7
	}
	bm = J
a8:
	if U != 0 {
		K = cA
		L = bm
		ak = af
		G = J
		E = ag
		aF = ah
		N = U
		O = ai
		goto g
	}
	bG = cA
	bH = bm
	bI = c
	bJ = af
	bK = J
	bL = ag
	bM = ah
	bN = f
	bO = U
	bP = ai
	goto h
a7:
	bm = c
	goto a8
an:
	cD = -1
	cE = base.B2i32(aj == 0)
	if aj == 0 {
		bG = cD
		bH = bn
		bI = c
		bJ = bo
		bK = cE
		bL = bp
		bM = bq
		bN = f
		bO = aj
		bP = br
		goto h
	}
	cF = cD
	cG = cE
	goto ao
ap:
	cH = G
	goto aq
ar:
	cI = d8
	goto as
at:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 6) != 0 {
		goto a9
	}
	aG = ak
ba:
	ed = m.G1
	cJ = 0
	if base.B2i32(ed == cJ)&base.B2i32(aG <= cJ) != 0 {
		al = aG
		goto aw
	}
	bs = aG
	goto au
a9:
	m.StepsLeft = b - 1
	eb = Fn6758(m, E, c)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = K
		k = L
		l = c
		n = ak
		o = G
		p = E
		q = aF
		r = f
		s = N
		t = O
		u = 6
		goto a
	}
	aG = eb
	goto ba
av:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = K
	ap = L
	aq = c
	a2 = bs
	a3 = G
	bQ = E
	ar = 1
	as = ef
	a4 = N
	a5 = O
	goto i
ax:
	cK = 0
	if al != 0 {
		aT = K
		aU = L
		aV = c
		aW = al
		aX = G
		ao = E
		aY = cK
		aZ = f
		a0 = N
		a1 = O
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = K
	aU = L
	aV = cL
	aW = al
	aX = G
	ao = E
	aY = cK
	aZ = f | cL
	a0 = N
	a1 = O
	goto c
ay:
	ei = *(*int32)(unsafe.Add(a, _consts[47]))
	an = ei
	goto az
aA:
	bu = 0
	ek = m.G1
	if ek == 2 {
		goto bb
	}
	w = am
	cO = bu
bc:
	er = m.G1
	if er == 2 {
		goto bd
	}
	cP = bu
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	aO = cO
	cQ = bu
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	bw = aO
bi:
	eB = m.G1
	cR = 0
	if base.B2i32(eB == cR)|base.B2i32(cP == cR) != 0 {
		goto bj
	}
	cS = bw
bk:
	aP = cS
d:
	eE = m.G1
	if eE == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eO = m.G1
	if eO == 1 {
		j = bt
		k = aH
		l = an
		n = am
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = aN
		u = 7
		goto a
	}
	aR = aQ
	goto aB
bb:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)))
	eq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	w = ep
	cO = eq
	goto bc
bm:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = w
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bw
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	aQ = 0
	goto b
bd:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cP = ex
	goto be
bf:
	if w == 2 {
		goto bn
	}
	if w&1 != 0 {
		goto bo
	}
	aO = 16848188
	cQ = base.B2i32(w&254 == 14)
	goto bg
bn:
	aQ = 16849188
	goto b
bo:
	aQ = 16829187
	goto b
bh:
	if cQ != 0 {
		aP = aO
		goto d
	}
	if w == 0 {
		goto k
	}
	if w&2 != 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if eA&31 == 20 {
		aP = aO
		goto d
	}
k:
	if w == 6 {
		goto bp
	}
	bv = 16871428
bq:
	switch w {
	case 0, 6:
		aP = bv
		goto d
	default:
	}
	bw = bv
	goto bi
bp:
	bv = 16865314
	goto bq
bj:
	m.StepsLeft = b - 1
	eC = Fn8331(m, w)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bm
	}
	cS = eC
	goto bk
bl:
	aQ = aP
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3887(m, an, 16964665, e)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = aR
		k = aH
		l = an
		n = am
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = aN
		u = 8
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	eU = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = eU
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3887(m, aS, 16790053, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		j = aS
		k = bx
		l = by
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cV = bM
	goto aO
aP:
	cW = aV
	goto aQ
aR:
	e1 = *(*int32)(unsafe.Add(a, _consts[70]))
	a6 = e1
	goto aS
aT:
	m.StepsLeft = b - 1
	e3 = Fn5959(m, a6)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = V
		k = ap
		l = aq
		n = a2
		o = a3
		p = a6
		q = ar
		r = as
		s = a4
		t = a5
		u = 10
		goto a
	}
	a7 = e3
	goto aU
aV:
	cX = 6
	if as != 0 {
		goto br
	}
	a8 = 0
bs:
	if V == ar {
		goto bt
	}
	cY = a8
bu:
	if V != 0 {
		goto bv
	}
	cZ = a8
bw:
	bR = cZ
	c0 = a8
	goto aW
br:
	a8 = cX
	goto bs
bt:
	cY = cX
	goto bu
bv:
	cZ = cY
	goto bw
aX:
	m.StepsLeft = b - 1
	Fn6707(m, a7, ap, aq, bR)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		j = bR
		k = ap
		l = aq
		n = a7
		o = a3
		p = c0
		q = ar
		r = as
		s = a4
		t = a5
		u = 11
		goto a
	}
	goto aY
aZ:
	m.G0 = e + 16
	m.StepsLeft = b
	return a7
}
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dt, du, dv, dw, dx, y, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, c, d, F, bJ, ae, bK, af, ag, ah, aY, dI, dJ, dK, dL, dM int32
	var dN, dO, f, dP, bL, bM, ai, W, dQ, bN, dR, dS, e, dT, dU, bO int32
	var dV, z, dW, bP, bQ, bR, aZ, a0, g, dX, dY, bS, dZ, bT, bU, bV int32
	var bW, X, d0, bX, aj, L, Y, d1, a1, d2, d3, d4, d5, d6, N, d7 int32
	var d8, d9, ea, eb, ec, a2, ak, al, am, bY, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, a3, ek, el, a4, b0, em, en, eo, an, ao, a5, ep, b1, b2 int32
	var eq, er, I, es, et, b3, ap, aq, a6, eu, b4, b5, b6, ev, b7, b8 int32
	var b9, ca, ew, cb, ex, ey, cc, cd, ce, cf, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH, cg, eI, u, eJ, eK, ch, eL, eM, eN, ar, eO, ci int32
	var eP, a7, a8, eQ, eR, as, eS, cj, at, a9, w, v, eT, eU, eV, x int32
	var eW, ck, P, eX, cl, au, av, A, eY, ba, eZ, e0, e1, e2, e3, Q int32
	var e4, e5, e6, e7, e8, e9, bb, aw, ax, ay, cm, cn, fa, fb, fc, fd int32
	var fe, ff, fg, bc, fh, fi, bd, co, fj, fk, fl, az, aA, be, fm, cp int32
	var cq, fn, fo, J, fp, fq, cr, aB, aC, bf, fr, cs, ct, cu, fs, cv int32
	var cw, cx, cy, ft, cz, fu, fv, cA, cB, cC, cD, fw, fx, fy, fz, fA int32
	var fB, R, fC, fD, fE, cE, fF, t, fG, aD, fH, bg, bh, fI, fJ, bi int32
	var fK, G, fL, fM, fN, fO, fP, fQ, fR, h, fS, fT, fU, fV, fW, bj int32
	var fX, cF, bk, B, fY, cG, fZ, bl, cH, bm, f0, cI, f1, f2, f3, f4 int32
	var f5, cJ, f6, f7, Z, cK, f8, f9, ga, gb, gc, gd, ge, bn, gf, aE int32
	var gg, cL, cM, cN, cO, cP, bo, aF, gh, cQ, gi, gj, bp, gk, aG, cR int32
	var gl, gm, cS, gn, cT, gp, cU, cV, cW, gq, gr, gs, gt, gu, gv, cX int32
	var gw, gx, gy, aH, gz, aa, gA, gB, aI, gC, cY, gD, gE, gF, gG, gH int32
	var bq, gI, gJ, gK, S, ab, cZ, gL, gM, gN, gO, gP, gQ, gR, aJ, gS int32
	var c0, gT, aK, c1, gU, c2, gV, gW, br, gX, C, gY, aL, gZ, g0, g1 int32
	var g2, c3, g3, bs, g4, T, g5, g6, g7, c4, g8, bt, bu, bv, g9, ha int32
	var hb, hc, hd, he, bw, hf, hg, hh, aM, hi, aN, hj, c5, hk, hl, hm int32
	var hn, ho, c6, hp, hq, ac, c7, hr, hs, ht, hu, hv, hw, hx, bx, hy int32
	var aO, hz, c8, c9, da, db, dc, by, aP, hA, dd, hB, hC, bz, hD, aQ int32
	var de, hE, hF, df, hG, dg, hH, dh, di, dj, hI, hJ, hK, hL, hM, hN int32
	var dk, hO, hP, hQ, aR, hR, bA, hS, aS, bB, hT, hU, aT, hV, dl, hW int32
	var hX, hY, hZ, h0, bC, h1, h2, h3, U, ad, dm, h4, h5, h6, h7, h8 int32
	var h9, ia, aU, ib, dn, ic, aV, do, id, dp, ie, ig, bD, ih, D, ii int32
	var aW, ij, ik, il, im, dq, in, bE, io, V, ip, iq, ir, dr, is, bF int32
	var bG, bH, it, iu, iv, iw, ix, iy, bI, iz, iA, iB, aX, iC, ds, K int32
	var iD, i, j, k, l, n, o, p, q, r, s, iE, iF, iG, iH, iI int32
	var iJ, E, iK, iL, iM int32
	H = 0
	dt = m.G1
	if dt == 2 {
		goto A
	}
	c = l0
	d = l1
	F = l2
	bJ = H
	ae = H
	bK = H
	af = H
	ag = H
	ah = H
	aY = H
B:
	dI = m.G1
	if dI == 2 {
		goto C
	}
	f = H
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ai = bJ
	W = bK
F:
	dQ = m.G1
	bN = 0
	if base.B2i32(dQ == bN)|base.B2i32(f == bN) != 0 {
		goto G
	}
	e = aY
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	z = ai
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	aZ = ae
	a0 = af
	g = ag
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	aj = aZ
	L = a0
	Y = ah
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	u = aj
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
R:
	eK = m.G1
	ch = 0
	if g&base.B2i32(eK == ch) == ch {
		goto S
	}
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ar = z
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	a8 = ar
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	as = a8
j:
	eS = m.G1
	if eS != 0 {
		goto aa
	}
	cj = u
ab:
	at = cj
	a9 = u
	w = L
	v = Y
ac:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	x = at
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	au = c
	av = F
	A = a9
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	t = au
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aD = av
ak:
	fH = m.G1
	if fH == 0 {
		goto al
	}
	bh = aD
am:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	bi = bh
q:
	fK = m.G1
	if fK == 0 {
		goto ap
	}
	G = bi
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
as:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
c:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	h = t
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
ax:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	bj = d
az:
	fX = m.G1
	if fX == 0 {
		goto aA
	}
	bk = bj
	B = x
aB:
	fY = m.G1
	if fY == 0 {
		goto aC
	}
	bm = bk
aD:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	aa = bm
aF:
	gA = m.G1
	if gA == 0 {
		goto aG
	}
	aI = h
aH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	aN = aI
aJ:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	bA = aN
aL:
	hS = m.G1
	if hS == 0 {
		K = bA
		goto b
	}
	aS = bA
	bB = aa
r:
	hT = m.G1
	if hT == 0 {
		goto aM
	}
	aT = aS
aN:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	ds = aT
aP:
	K = ds
b:
	iD = m.G1
	if iD == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 40
	dx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dy
	d = dH
	F = dz
	bJ = dA
	ae = dB
	bK = dC
	af = dD
	ag = dE
	ah = dF
	aY = dG
	goto B
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = s
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 40
	m.StepsLeft = b
	return 0
C:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	f = dO
	goto D
E:
	bL = m.G0
	bM = bL - 16
	m.G0 = bM
	ai = bL
	W = bM
	goto F
G:
	m.StepsLeft = b - 1
	dR = Fn5841(m, 21, d)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = aY
		s = 0
		goto a
	}
	e = dR
	goto H
I:
	m.StepsLeft = b - 1
	dU = Fn6766(m, c, e)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dV = m.G1
	if dV == bO {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = bO
		goto a
	}
	z = dU
	goto J
K:
	bP = 0
	bQ = base.B2i32(z&3 != bP)
	bR = base.B2i32(z == bP)
	aZ = bQ
	a0 = bR
	g = bQ | bR
	goto L
M:
	if g != 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	switch dY&31 - 4 {
	case 0:
		goto aS
	default:
	case 11:
		goto aT
	}
aR:
	bV = c & 3
	if c == 0 {
		goto s
	}
	if bV != 0 {
		goto s
	}
	X = c + 4
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bX
	aj = d0
	L = bX
	Y = bV
	goto N
aT:
	at = z
	a9 = aZ
	w = a0
	v = c & 3
	goto ac
aS:
	bS = 1
	if d&bS != 0 {
		goto aU
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bT = base.B2i32(dZ&32 == 0)
aV:
	if bT != 0 {
		goto aW
	}
	bU = c
aX:
	K = bU
	goto b
aU:
	bT = int32(uint32(d) >> 31)
	goto aV
aW:
	bU = bS
	goto aX
s:
	switch c {
	case 0:
		X = 18728596
		goto d
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if c&1 != 0 {
		goto a0
	}
	bW = 18730076
a1:
	X = bW
	goto d
aZ:
	X = 18728592
	goto d
aY:
	X = 18728588
	goto d
a0:
	bW = 18728524
	goto a1
O:
	a1 = 0
	d2 = m.G1
	if d2 == 2 {
		goto a2
	}
	a2 = L
	ak = aj
	al = 15
	am = 20
	bY = a1
	bZ = a1
a3:
	ed = m.G1
	if ed == 2 {
		goto a4
	}
	a3 = a1
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	an = a2
	ao = bY
	a5 = bZ
a7:
	ep = m.G1
	b1 = 0
	if base.B2i32(ep == b1)|base.B2i32(a3 == b1) != 0 {
		goto a8
	}
	I = an
a9:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto ba
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if I&3 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap&31 != 26 {
		goto k
	}
	if ap&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap & -131078
	b5 = ap
	b6 = b3
bb:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(ev&64 == 0)
bc:
	if b9 != 0 {
		goto bd
	}
	ca = 1
be:
	if ca != 0 {
		goto bf
	}
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eI = m.G1
	if eI == 1 {
		i = c
		j = d
		k = F
		l = z
		n = aj
		o = L
		p = g
		q = Y
		r = e
		s = 2
		goto a
	}
	u = cg
	goto P
a2:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a2 = d7
	ak = ec
	al = d8
	am = d9
	bY = ea
	bZ = eb
	goto a3
u:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cf
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a5
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	cg = 0
	goto t
a4:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a3 = ej
	goto a5
a6:
	el = m.G0
	a4 = el - 16
	m.G0 = a4
	b0 = 12
	em = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+b0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	an = eo
	ao = a4
	a5 = a4 + b0
	goto a7
a8:
	b2 = 1
	m.StepsLeft = b - 1
	eq = Fn4354(m, an, ak, al, b2, am, a5)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == b2 {
		cc = an
		cd = al
		ce = am
		cf = 0
		goto u
	}
	I = eq
	goto a9
ba:
	b7 = al
	b8 = am
	b9 = ak
	goto bc
k:
	aq = int32(uint32(b3-12) >> 2)
	a6 = 127
	eu = base.B2i32(uint32(aq) < uint32(a6))
	if uint32(aq) < uint32(a6) {
		goto bi
	}
	b4 = a6
bj:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b4<<19 | 1610612736
	b5 = eu
	b6 = aq
	goto bb
bi:
	b4 = aq
	goto bj
bd:
	ca = es
	goto be
bf:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(a3 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn4355(m, I)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ex = m.G1
	if ex == cb {
		cc = I
		cd = b7
		ce = b8
		cf = cb
		goto u
	}
	goto bl
bh:
	m.G0 = ao + 16
	cg = I
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = z
	goto R
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 3) != 0 {
		goto bm
	}
bn:
	goto T
bm:
	m.StepsLeft = b - 1
	Fn4361(m, u, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		i = c
		j = d
		k = F
		l = z
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 3
		goto a
	}
	goto bn
U:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = 3
	ar = base.B2i32(u == 0)
	goto V
W:
	if ar != 0 {
		as = ar
		goto j
	}
	ci = u & 3
	if ci != 0 {
		as = ci
		goto j
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a7 = eP & 8
	if a7 != 0 {
		as = a7
		goto j
	}
	a8 = a7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8322(m, u)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = c
		j = d
		k = F
		l = a8
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 4
		goto a
	}
	goto Z
aa:
	cj = as
	goto ab
ad:
	m.StepsLeft = b - 1
	eU = m.T0[F].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = d
		k = F
		l = at
		n = a9
		o = w
		p = g
		q = v
		r = e
		s = 5
		goto a
	}
	x = eU
	goto ae
af:
	if c == 0 {
		goto v
	}
	if v != 0 {
		goto v
	}
	P = c + 4
e:
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	cl = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cl
	au = eX
	av = cl
	A = P
	goto ag
v:
	switch c {
	case 0:
		P = 18728596
		goto e
	default:
	case 2:
		goto bo
	case 6:
		goto bp
	}
	if c&1 != 0 {
		goto bq
	}
	ck = 18730076
br:
	P = ck
	goto e
bp:
	P = 18728592
	goto e
bo:
	P = 18728588
	goto e
bq:
	ck = 18728524
	goto br
ah:
	ba = 0
	eZ = m.G1
	if eZ == 2 {
		goto bs
	}
	bb = av
	aw = au
	ax = 15
	ay = 20
	cm = ba
	cn = ba
bt:
	fa = m.G1
	if fa == 2 {
		goto bu
	}
	bc = ba
bv:
	fh = m.G1
	if fh == 0 {
		goto bw
	}
	az = bb
	aA = cm
	be = cn
bx:
	fm = m.G1
	cp = 0
	if base.B2i32(fm == cp)|base.B2i32(bc == cp) != 0 {
		goto by
	}
	J = az
bz:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if J&3 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if aB&31 != 26 {
		goto l
	}
	if aB&127002 == 53274 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB & -131078
	ct = aB
	cu = cr
bB:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	cv = ct
	cw = cu
	cx = base.B2i32(fs&64 == 0)
bC:
	if cx != 0 {
		goto bD
	}
	cy = 1
bE:
	if cy != 0 {
		goto bF
	}
bG:
	fv = m.G1
	if fv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fF = m.G1
	if fF == 1 {
		i = au
		j = d
		k = av
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 6
		goto a
	}
	t = cE
	goto ai
bs:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bb = e4
	aw = e9
	ax = e5
	ay = e6
	cm = e7
	cn = e8
	goto bt
x:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cD
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = be
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cE = 0
	goto w
bu:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bc = fg
	goto bv
bw:
	fi = m.G0
	bd = fi - 16
	m.G0 = bd
	co = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+co)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	az = fl
	aA = bd
	be = bd + co
	goto bx
by:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn4354(m, az, aw, ax, cq, ay, be)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		cA = az
		cB = ax
		cC = ay
		cD = 0
		goto x
	}
	J = fn
	goto bz
bA:
	cv = ax
	cw = ay
	cx = aw
	goto bC
l:
	aC = int32(uint32(cr-12) >> 2)
	bf = 127
	fr = base.B2i32(uint32(aC) < uint32(bf))
	if uint32(aC) < uint32(bf) {
		goto bI
	}
	cs = bf
bJ:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cs<<19 | 1610612736
	ct = fr
	cu = aC
	goto bB
bI:
	cs = aC
	goto bJ
bD:
	cy = fp
	goto bE
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bc == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn4355(m, J)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fu = m.G1
	if fu == cz {
		cA = J
		cB = cv
		cC = cw
		cD = cz
		goto x
	}
	goto bL
bH:
	m.G0 = aA + 16
	cE = J
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = x
	aD = base.B2i32(x == 0)
	goto ak
al:
	if aD != 0 {
		bi = aD
		goto q
	}
	bg = x & 3
	if bg != 0 {
		bi = bg
		goto q
	}
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	Fn4361(m, t, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = t
		j = d
		k = bh
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 7
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 3
	G = base.B2i32(t == 0)
	goto aq
ar:
	if G != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if fM&8 != 0 {
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn8322(m, t)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 8
		goto a
	}
	goto c
au:
	m.StepsLeft = b - 1
	fQ = Fn6770(m, t, e)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 9
		goto a
	}
	h = fQ
	goto av
aw:
	if h == 0 {
		K = h
		goto b
	}
	if h&3 != 0 {
		K = h
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if fT&31 != 15 {
		K = h
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	fV = Fn5845(m, d, 3)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		i = h
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 10
		goto a
	}
	bj = fV
	goto az
aA:
	if 0 <= bj {
		K = h
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = base.B2i32(cF&1 == 0)
	B = cF
	goto aB
aC:
	if bk == 0 {
		goto bM
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bl = fZ & 32
	if bl != 0 {
		aS = h
		bB = bl
		goto r
	}
	cH = bl
bN:
	bm = cH
	goto aD
bM:
	cG = base.B2i32(B < 0)
	if B < 0 {
		cH = cG
		goto bN
	}
	aS = h
	bB = cG
	goto r
aE:
	cI = 0
	f1 = m.G1
	if f1 == 2 {
		goto bO
	}
	Z = B
	cK = cI
bP:
	f8 = m.G1
	if f8 == 2 {
		goto bQ
	}
	bn = cI
bR:
	gf = m.G1
	if gf != 0 {
		goto bS
	}
	aE = base.B2i32(Z&1 == 0)
bT:
	gg = m.G1
	if gg == 0 {
		goto bU
	}
	bo = Z
	aF = aE
bV:
	gh = m.G1
	cQ = 0
	if base.B2i32(gh == cQ)|base.B2i32(bn == cQ) != 0 {
		goto bW
	}
	bp = bo
bX:
	gk = m.G1
	if gk == 0 {
		goto bY
	}
	aG = bp
	cR = aF
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto b0
	}
	cT = aG
b1:
	gp = m.G1
	if gp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gz = m.G1
	if gz == 1 {
		i = h
		j = bm
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 11
		goto a
	}
	aa = aH
	goto aF
bO:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Z = f6
	cK = f7
	goto bP
y:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cW
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cU
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	aH = 0
	goto f
bQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = ge
	goto bR
bS:
	aE = cK
	goto bT
bU:
	if aE != 0 {
		aG = Z
		cR = aE
		goto bZ
	}
	cL = 0
	cM = Z >> 1
	cN = cL - cM
	cO = base.B2i32(cM == -1073741824)
	if cO != cL {
		bo = cO
		aF = cN
		goto bV
	}
	cP = 1
	aH = cN<<(uint(cP)%32) | cP
	goto f
bW:
	m.StepsLeft = b - 1
	gi = Fn3164(m, aF)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cU = bo
		cV = aF
		cW = 0
		goto y
	}
	bp = gi
	goto bX
bY:
	aH = bp
	goto f
b0:
	m.StepsLeft = b - 1
	gm = Fn3203(m, aG)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gn = m.G1
	if gn == cS {
		cU = aG
		cV = cR
		cW = cS
		goto y
	}
	cT = gm
	goto b1
b2:
	aH = cT
	goto f
aG:
	gB = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = gB
	goto aH
aI:
	cY = 0
	gD = m.G1
	if gD == 2 {
		goto b3
	}
	S = aa
	ab = aI
	cZ = cY
b4:
	gL = m.G1
	if gL == 2 {
		goto b5
	}
	aJ = cY
b6:
	gS = m.G1
	c0 = 1
	gT = m.G1
	if gT != 0 {
		goto b7
	}
	aK = base.B2i32(S&c0 == 0)
b8:
	if aK != 0 {
		goto b9
	}
	c1 = c0
ca:
	if c1 != 0 {
		goto cb
	}
	C = S
cc:
	gY = m.G1
	if gY != 0 {
		goto cd
	}
	aL = base.B2i32(C == 0)
ce:
	gZ = m.G1
	if gZ == 0 {
		goto cf
	}
cg:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aJ == 1) != 0 {
		goto ch
	}
	bs = C
ci:
	g4 = m.G1
	if g4 == 0 {
		goto cj
	}
	T = bs
m:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 2) != 0 {
		goto ck
	}
	c4 = T
cl:
	g8 = m.G1
	if g8 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hi = m.G1
	if hi == 1 {
		i = aI
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 12
		goto a
	}
	aN = aM
	goto aJ
b3:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bq)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	S = gI
	ab = gK
	cZ = gJ
	goto b4
n:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	aM = 0
	goto g
b5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = gR
	goto b6
b7:
	aK = cZ
	goto b8
b9:
	c1 = gS
	goto ca
cb:
	gU = m.G1
	c2 = 0
	if base.B2i32(gU == c2)|base.B2i32(aJ == c2) != 0 {
		goto cn
	}
	br = S
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
	C = br
	goto cc
cn:
	m.StepsLeft = b - 1
	gV = Fn5803(m, S, ab, 3697)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bt = S
		bu = aK
		bv = 0
		goto n
	}
	br = gV
	goto co
cp:
	aM = br
	goto g
cd:
	aL = aK
	goto ce
cf:
	if aL != 0 {
		T = C
		goto m
	}
	if C&2 != 0 {
		T = C
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g0&31 != 10 {
		T = C
		goto m
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	g2 = Fn3216(m, C, ab)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g3 = m.G1
	if g3 == c3 {
		bt = C
		bu = aL
		bv = c3
		goto n
	}
	bs = g2
	goto ci
cj:
	aM = bs
	goto g
ck:
	m.StepsLeft = b - 1
	g6 = Fn5834(m, T, ab)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bt = T
		bu = aL
		bv = 2
		goto n
	}
	c4 = g6
	goto cl
cm:
	aM = c4
	goto g
aK:
	c5 = 0
	hk = m.G1
	if hk == 2 {
		goto cq
	}
	ac = aN
	c7 = c5
cr:
	hr = m.G1
	if hr == 2 {
		goto cs
	}
	bx = c5
ct:
	hy = m.G1
	if hy != 0 {
		goto cu
	}
	aO = base.B2i32(ac&1 == 0)
cv:
	hz = m.G1
	if hz == 0 {
		goto cw
	}
	by = ac
	aP = aO
cx:
	hA = m.G1
	dd = 0
	if base.B2i32(hA == dd)|base.B2i32(bx == dd) != 0 {
		goto cy
	}
	bz = by
cz:
	hD = m.G1
	if hD == 0 {
		goto cA
	}
	aQ = bz
	de = aP
cB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(bx == 1) != 0 {
		goto cC
	}
	dg = aQ
cD:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hR = m.G1
	if hR == 1 {
		i = aN
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 13
		goto a
	}
	bA = aR
	goto aL
cq:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(c6)))
	hq = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ac = hp
	c7 = hq
	goto cr
z:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dj
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = di
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 8
	aR = 0
	goto h
cs:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bx = hx
	goto ct
cu:
	aO = c7
	goto cv
cw:
	if aO != 0 {
		aQ = ac
		de = aO
		goto cB
	}
	c8 = 0
	c9 = ac >> 1
	da = c8 - c9
	db = base.B2i32(c9 == -1073741824)
	if db != c8 {
		by = db
		aP = da
		goto cx
	}
	dc = 1
	aR = da<<(uint(dc)%32) | dc
	goto h
cy:
	m.StepsLeft = b - 1
	hB = Fn3164(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		dh = by
		di = aP
		dj = 0
		goto z
	}
	bz = hB
	goto cz
cA:
	aR = bz
	goto h
cC:
	m.StepsLeft = b - 1
	hF = Fn3203(m, aQ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hG = m.G1
	if hG == df {
		dh = aQ
		di = de
		dj = df
		goto z
	}
	dg = hF
	goto cD
cE:
	aR = dg
	goto h
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = hU
	goto aN
aO:
	dl = 0
	hW = m.G1
	if hW == 2 {
		goto cF
	}
	U = B
	ad = aT
	dm = dl
cG:
	h4 = m.G1
	if h4 == 2 {
		goto cH
	}
	aU = dl
cI:
	ib = m.G1
	dn = 1
	ic = m.G1
	if ic != 0 {
		goto cJ
	}
	aV = base.B2i32(U&dn == 0)
cK:
	if aV != 0 {
		goto cL
	}
	do = dn
cM:
	if do != 0 {
		goto cN
	}
	D = U
cO:
	ii = m.G1
	if ii != 0 {
		goto cP
	}
	aW = base.B2i32(D == 0)
cQ:
	ij = m.G1
	if ij == 0 {
		goto cR
	}
cS:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aU == 1) != 0 {
		goto cT
	}
	bE = D
cU:
	io = m.G1
	if io == 0 {
		goto cV
	}
	V = bE
o:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aU == 2) != 0 {
		goto cW
	}
	dr = V
cX:
	is = m.G1
	if is == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iC = m.G1
	if iC == 1 {
		i = aT
		j = bB
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 14
		goto a
	}
	ds = aX
	goto aP
cF:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	U = h1
	ad = h3
	dm = h2
	goto cG
p:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bH
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	aX = 0
	goto i
cH:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	aU = ia
	goto cI
cJ:
	aV = dm
	goto cK
cL:
	do = ib
	goto cM
cN:
	id = m.G1
	dp = 0
	if base.B2i32(id == dp)|base.B2i32(aU == dp) != 0 {
		goto cZ
	}
	bD = U
c0:
	ih = m.G1
	if ih == 0 {
		goto c1
	}
	D = bD
	goto cO
cZ:
	m.StepsLeft = b - 1
	ie = Fn5803(m, U, ad, 3697)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bF = U
		bG = aV
		bH = 0
		goto p
	}
	bD = ie
	goto c0
c1:
	aX = bD
	goto i
cP:
	aW = aV
	goto cQ
cR:
	if aW != 0 {
		V = D
		goto o
	}
	if D&2 != 0 {
		V = D
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)))
	if ik&31 != 10 {
		V = D
		goto o
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	im = Fn3216(m, D, ad)
	a = m.M
	b = m.StepsLeft
	dq = 1
	in = m.G1
	if in == dq {
		bF = D
		bG = aW
		bH = dq
		goto p
	}
	bE = im
	goto cU
cV:
	aX = bE
	goto i
cW:
	m.StepsLeft = b - 1
	iq = Fn5834(m, V, ad)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bF = V
		bG = aW
		bH = 2
		goto p
	}
	dr = iq
	goto cX
cY:
	aX = dr
	goto i
aQ:
	m.G0 = W + 16
	m.StepsLeft = b
	return K
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, cq, cr, cs, ct, h, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, l, e, d, n, a6, a7, a8, a9, q, r, cE, cF, cG, cH, cI int32
	var cJ, cK, o, cL, cM, ba, bb, cN, i, p, f, g, cO, G, bc, bd int32
	var aB, aC, aD, cP, cQ, S, T, cR, be, cS, cT, U, cU, C, aE, V int32
	var bf, bg, W, E, bh, aF, bi, bj, bk, bl, bm, bn, cV, X, H, bo int32
	var bp, aG, aH, cW, cX, Y, Z, cY, cZ, bq, c0, aa, c1, br, aI, bs int32
	var I, aJ, ab, c2, J, c3, c4, ac, ad, ae, c5, c6, c7, F, c8, aK int32
	var c9, aL, bt, bu, bv, bw, da, bx, by, aM, bz, bA, db, bB, dc, af int32
	var bC, bD, bE, bF, bG, dd, bH, bI, bJ, bK, bL, ag, bM, bN, bO, ah int32
	var ai, K, bP, bQ, L, bR, de, aN, bS, df, aj, ak, N, dg, bT, dh int32
	var di, dj, bU, dk, dl, dm, bV, bW, aO, al, O, dn, aP, am, bX, bY int32
	var bZ, b0, do, D, an, b1, b2, aQ, ao, aR, aS, dp, b3, dq, dr, ap int32
	var aq, ds, dt, du, ar, dv, aT, aU, b4, dw, b5, b6, as, at, b7, au int32
	var aV, av, aW, aX, dx, dy, b8, dz, aw, aY, dA, dB, dC, aZ, dD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, dE, j, P, ch, ci, a0, Q, a1, a2 int32
	var dF, cj, ax, R, dG, ck, dH, dI, dJ, ay, dK, dL, dM, az, dN, dO int32
	var cl, cm, dP, cn, a3, dQ, dR, a4, dS, dT, dU, a5, dV, aA, dW, co int32
	var c, dX, s, t, u, v, w, x, y, z, A, dY, dZ, d0, d1, d2 int32
	var d3, k, d4, d5, d6 int32
	B = 0
	cp = m.G1
	if cp == 2 {
		goto d
	}
	l = l0
	e = l1
	d = l2
	n = l3
	a6 = B
	a7 = B
	a8 = B
	a9 = B
	q = B
	r = B
e:
	cE = m.G1
	if cE == 2 {
		goto f
	}
	o = B
g:
	cL = m.G1
	if cL == 0 {
		goto h
	}
	i = a6
	p = a7
	f = a8
	g = a9
i:
	cO = m.G1
	if cO == 0 {
		goto j
	}
k:
	G = l
	bc = n
	bd = i
	aB = p
	aC = q
	aD = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto m
	}
	S = bc
	T = bd
n:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(o == be) != 0 {
		goto o
	}
	U = T
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	bi = G
	bj = S
	bk = U
	bl = aB
	bm = aC
	bn = aD
r:
	cV = m.G1
	if cV == 0 {
		goto s
	}
	X = bi
	H = bj
	bo = bk
	bp = bl
	aG = bm
	aH = bn
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	Y = bo
	Z = bp
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aa = Y
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	br = Z
z:
	aI = X
	bs = aa
	I = br
	aJ = aG
	ab = aH
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	ac = aI
	ad = bs
	ae = aJ
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	F = ad
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	bu = I
	bv = ae
	bw = ab
G:
	da = m.G1
	if da == 0 {
		c = F
		goto a
	}
	bx = ac
	by = F
	aM = bu
	bz = bv
	bA = bw
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	af = bx
	bC = H
	bD = by
	bE = aM
	bF = bz
	bG = bA
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	bL = af
	ag = e
	bM = bC
	bN = bD
	bO = f
	ah = bF
L:
	ai = bL
	K = bM
	bP = bN
	bQ = bE
	L = bO
	bR = bG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto N
	}
	aj = bP
	ak = bQ
	N = bR
O:
	dg = m.G1
	if N != 0 {
		goto P
	}
	bT = 1
Q:
	if bT != 0 {
		goto R
	}
	aO = ai
	al = ak
	O = L
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	bY = aO
	bZ = K
	b0 = aj
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	D = bY
	an = ag
	b1 = bZ
	b2 = b0
	aQ = al
	ao = O
	aR = ah
	aS = N
W:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	ap = b1
	aq = b2
Y:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ar = aq
aa:
	dv = m.G1
	if dv == 0 {
		goto ab
	}
	as = D
	at = an
	b7 = ap
	au = ar
	aV = aQ
	av = ao
	aW = aR
	aX = aS
ac:
	dx = m.G1
	if dx == 0 {
		goto ad
	}
	aw = as
	aY = b7
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	aZ = au
ag:
	dD = m.G1
	if dD == 0 {
		c = aZ
		goto a
	}
	b9 = aw
	ca = at
	cb = aY
	cc = aZ
	cd = aV
	ce = av
	cf = aW
	cg = aX
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	j = b9
	P = ca
	ch = cb
	ci = cc
	a0 = cd
	Q = ce
	a1 = cf
	a2 = cg
aj:
	dF = m.G1
	if dF == 0 {
		goto ak
	}
	ax = ch
	R = ci
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	ay = ax
an:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
	az = R
ap:
	dN = m.G1
	if dN == 0 {
		goto aq
	}
	cn = ay
	a3 = az
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
	a4 = j
at:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(o == 7) != 0 {
		goto au
	}
	a5 = a3
av:
	dV = m.G1
	if dV == 0 {
		c = a5
		goto a
	}
	aA = a5
c:
	dW = m.G1
	if dW != 0 {
		goto aw
	}
	co = -1
ax:
	c = co
a:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 40
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cu
	e = cD
	d = cv
	n = cw
	a6 = cx
	a7 = cy
	a8 = cz
	a9 = cA
	q = cB
	r = cC
	goto e
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = A
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 40
	m.StepsLeft = b
	return 0
f:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	o = cK
	goto g
h:
	cM = m.G0
	ba = cM - 16
	m.G0 = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	i = bb
	p = cN
	f = n + 1
	g = ba
	goto i
j:
	switch p {
	case 0:
		af = l
		bC = n
		bD = i
		bE = p
		bF = q
		bG = r
		goto J
	case 1, 2, 3:
		b9 = l
		ca = e
		cb = n
		cc = i
		cd = p
		ce = f
		cf = q
		cg = r
		goto ah
	default:
		aA = i
		goto c
	case 5:
		D = l
		an = e
		b1 = n
		b2 = i
		aQ = p
		ao = f
		aR = q
		aS = r
		goto W
	case 6:
		j = l
		P = e
		ch = n
		ci = i
		a0 = p
		Q = f
		a1 = q
		a2 = r
		goto aj
	case 7:
		c = i
		goto a
	case 8:
	case 9:
		X = l
		H = n
		bo = i
		bp = p
		aG = q
		aH = r
		goto t
	case 10:
		as = l
		at = e
		b7 = n
		au = i
		aV = p
		av = f
		aW = q
		aX = r
		goto ac
	}
	goto k
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	S = cQ
	T = g + 12
	goto n
o:
	m.StepsLeft = b - 1
	cS = Fn6985(m, S, e, T, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		s = G
		t = e
		u = S
		v = T
		w = aB
		x = f
		y = aC
		z = aD
		A = 0
		goto b
	}
	U = cS
	goto p
q:
	if U != 0 {
		c = U
		goto a
	}
	C = -1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == C {
		goto az
	}
	bf = aE + V
aA:
	bg = base.B2i32(V == -1)
	if V == -1 {
		goto aB
	}
	W = bf
aC:
	if uint32(aE^-1) < uint32(V) {
		goto aD
	}
	E = W
aE:
	bh = base.B2i32(E < 0)
	if E < 0 {
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF != 0 {
		G = aF
		bc = E
		bd = C
		aB = bh
		aC = W
		aD = bg
		goto l
	}
	bi = aF
	bj = E
	bk = C
	bl = bh
	bm = W
	bn = bg
	goto r
az:
	bf = C
	goto aA
aB:
	W = C
	goto aC
aD:
	E = C
	goto aE
s:
	c = 0
	goto a
u:
	cX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = cX
	Z = g + 12
	goto v
w:
	m.StepsLeft = b - 1
	cZ = Fn6985(m, Y, e, Z, f)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c0 = m.G1
	if c0 == bq {
		s = X
		t = e
		u = H
		v = Y
		w = Z
		x = f
		y = aG
		z = aH
		A = bq
		goto b
	}
	aa = cZ
	goto x
y:
	if aa != 0 {
		c = aa
		goto a
	}
	br = 0
	goto z
B:
	J = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c3 = base.B2i32(J == 0)
	if J == 0 {
		bx = J
		by = c3
		aM = I
		bz = aJ
		bA = ab
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ac = J
	ad = c4
	ae = g + 8
	goto C
D:
	m.StepsLeft = b - 1
	c6 = Fn6985(m, ad, e, ae, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		s = ac
		t = e
		u = H
		v = ad
		w = I
		x = f
		y = ae
		z = ab
		A = 2
		goto b
	}
	F = c6
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK != c9 {
		goto aF
	}
	aL = I
aG:
	bt = base.B2i32(F == 0)
	if F == 0 {
		aI = ac
		bs = F
		I = aL
		aJ = bt
		ab = aK
		goto A
	}
	bu = aL
	bv = bt
	bw = aK
	goto G
aF:
	aL = 1
	goto aG
I:
	if aM == 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = dc
		c = 0
		goto a
	}
	if H != 0 {
		goto aH
	}
	bB = -2
aI:
	c = bB
	goto a
aH:
	bB = -1
	goto aI
K:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(af+4)))
	bJ = af + 8
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bK) <= uint32(bI) {
		c = bH
		goto a
	}
	bL = 0
	ag = e + 60
	bM = bI
	bN = bH
	bO = bK
	ah = bJ
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	df = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aj = aN
	ak = bS
	N = base.B2i32(bS == df)
	goto O
P:
	bT = dg
	goto Q
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto aJ
	}
	bU = ak
aK:
	dk = m.G1
	if dk != 0 {
		goto aL
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = dl
	bW = dm
aM:
	aO = bW
	al = bU
	O = bV
	goto S
aJ:
	m.StepsLeft = b - 1
	di = Fn6993(m, K, L, aj)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		s = ai
		t = ag
		u = K
		v = aj
		w = ak
		x = L
		y = ah
		z = N
		A = 3
		goto b
	}
	bU = di
	goto aK
aL:
	bV = L
	bW = ai
	goto aM
T:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	am = K + al
	bX = base.B2i32(uint32(am) < uint32(O))
	if uint32(am) < uint32(O) {
		ai = aP
		K = am
		bP = bX
		bQ = al
		L = O
		bR = N
		goto M
	}
	bY = aP
	bZ = am
	b0 = bX
	goto U
V:
	c = 0
	goto a
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != dq {
		aA = b3
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ap = dr
	aq = g + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dt = Fn6985(m, ap, an, aq, ao)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = D
		t = an
		u = ap
		v = aq
		w = aQ
		x = ao
		y = aR
		z = aS
		A = 4
		goto b
	}
	ar = dt
	goto aa
ab:
	if ar != 0 {
		c = ar
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aT != 0 {
		goto aN
	}
	b6 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	c = 0
	goto a
aN:
	aU = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dw = base.I32_div_u_s(aU, aT)
	if uint32(dw) <= uint32(b4) {
		c = aU
		goto a
	}
	b5 = aT * b4
	if b5 < 0 {
		c = aU
		goto a
	}
	b6 = b5
	goto aO
ad:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(as+4))))
	b8 = dy & 128
	if b8 != 0 {
		aA = au
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aw = dz
	aY = b8
	goto ae
af:
	m.StepsLeft = b - 1
	dB = Fn6985(m, aw, at, d, av)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		s = aw
		t = at
		u = aY
		v = au
		w = aV
		x = av
		y = aW
		z = aX
		A = 5
		goto b
	}
	aZ = dB
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = 0
	goto a
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if base.I32_popcnt(cj) == 1 {
		ax = base.I32_ctz(cj)
		R = 0
		goto al
	}
	c = 0
	goto a
am:
	switch ax {
	case 0:
	case 1, 2, 3:
		cn = ax
		a3 = R
		goto ar
	default:
		c = R
		goto a
	}
	ck = 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j+ck))))
	if dH&ck == 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(j+24)))
		ay = dJ
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	c = 0
	goto a
ao:
	m.StepsLeft = b - 1
	dL = Fn6985(m, ay, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = j
		t = P
		u = ay
		v = R
		w = a0
		x = Q
		y = a1
		z = a2
		A = 6
		goto b
	}
	az = dL
	goto ap
aq:
	if az != 0 {
		c = az
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = dO
	cl = 4
	cm = j + cl
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dP | cl
	c = 0
	goto a
as:
	dR = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a4 = dR
	goto at
au:
	m.StepsLeft = b - 1
	dT = Fn6985(m, a4, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		s = a4
		t = P
		u = cn
		v = a3
		w = a0
		x = Q
		y = a1
		z = a2
		A = 7
		goto b
	}
	a5 = dT
	goto av
aw:
	co = aA
	goto ax
ay:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, dP, dQ, dR, dS, dT, B, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, C, g, c, ck, h, O, af, i, z, j, k, d5, d6, d7 int32
	var d8, d9, ea, eb, d, ec, aL, ed, cl, aM, aN, aO, ee, cm, ef, cn int32
	var eg, eh, ei, co, ag, ej, D, ek, K, el, em, E, en, eo, cp, cq int32
	var ep, eq, cr, bf, cs, er, es, et, aP, A, F, eu, ct, cu, aQ, aR int32
	var bg, ev, ah, cv, bh, bi, bj, ew, cw, ex, ey, cx, cy, ez, cz, cA int32
	var eA, bk, cB, cC, cD, G, P, Q, R, H, L, bl, cE, eB, aS, eC int32
	var eD, cF, eE, ai, aT, eF, cG, eG, eH, eI, cH, e, eJ, eK, aU, eL int32
	var cI, aj, aV, eM, cJ, bm, eN, cK, bn, cL, eO, eP, cM, eQ, bo, bp int32
	var eR, cN, eS, eT, eU, eV, eW, eX, eY, f, eZ, e0, e1, e2, e3, e4 int32
	var e5, bq, e6, cO, aW, e7, e8, cP, cQ, br, ak, cR, e9, cS, bs, cT int32
	var fa, cU, fb, fc, fd, cV, fe, ff, bt, fg, Z, fh, fi, cW, fj, cX int32
	var fk, cY, cZ, fl, fm, fn, fo, fp, c0, fq, fr, fs, ft, fu, bu, fv int32
	var c1, l, aa, fw, fx, fy, aX, fz, fA, bv, bw, fB, fC, al, fD, bx int32
	var by, bz, bA, bB, bC, bD, bE, fE, fF, fG, aY, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, fH, c2, fI, fJ, c3, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, fK, fL, aZ, fM, fN, fO, am, an, ao, ap, aq, ar, as, at int32
	var au, av, fP, fQ, fR, a0, S, aw, T, I, U, V, W, X, Y, fS int32
	var fT, a1, fU, bX, fV, fW, fX, fY, fZ, a2, f0, f1, f2, f3, bY, a3 int32
	var c4, c5, f4, f5, f6, f7, f8, f9, ga, c6, gb, gc, bZ, c7, b0, b1 int32
	var gd, c8, c9, ge, gf, da, gg, gh, gi, gj, gk, gl, gm, a4, gn, gp int32
	var gq, db, gr, b2, gs, ax, gt, gu, a5, gv, b3, gw, gx, gy, gz, gA int32
	var a6, gB, gC, gD, gE, b4, a7, dc, dd, gF, gG, gH, gI, gJ, gK, gL int32
	var de, gM, gN, b5, df, b6, b7, gO, dg, dh, gP, gQ, di, gR, gS, gT int32
	var gU, gV, gW, gX, a8, gY, gZ, g0, dj, g1, a9, g2, dk, dl, dm, ba int32
	var g3, g4, dn, b8, do, g5, g6, dp, bb, g7, bc, g8, g9, ha, hb, hc int32
	var ac, hd, he, hf, hg, hh, hi, b9, bd, ca, ay, cb, dq, hj, hk, hl int32
	var hm, hn, ho, hp, cc, hq, hr, ab, cd, be, ce, az, hs, dr, cf, ht int32
	var ds, dt, hu, hv, cg, hw, du, ch, ci, hx, hy, dv, hz, dw, hA, dx int32
	var dy, dz, dA, hB, hC, hD, hE, hF, hG, ad, hH, hI, hJ, dB, hK, dC int32
	var aA, aB, ae, aC, aD, aE, aF, aG, aH, aI, aJ, aK, hL, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, hM, hN, cj, hO, hP, hQ, n int32
	var o, p, q, r, s, t, u, v, w, x, y, hR, hS, hT, hU, hV int32
	var hW, J, hX, hY, hZ int32
	N = 0
	dP = m.G1
	if dP == 2 {
		goto s
	}
	C = l0
	g = l1
	c = l2
	ck = N
	h = N
	O = N
	af = N
	i = N
	z = N
	j = N
	k = N
t:
	d5 = m.G1
	if d5 == 2 {
		goto u
	}
	d = N
v:
	ec = m.G1
	if ec != 0 {
		goto w
	}
	aL = base.B2i32(c == 0)
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	aN = aL
	aO = af
z:
	ee = m.G1
	if aO != 0 {
		goto A
	}
	cm = 1
B:
	if cm != 0 {
		goto C
	}
	ag = aN
D:
	ej = m.G1
	if ej != 0 {
		goto E
	}
	D = ag & 8192
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	K = ag
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	aP = C
	A = O
	F = z
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	aQ = aP
	aR = g
	bg = K
L:
	ev = m.G1
	if ev == 0 {
		goto M
	}
	bi = bg
	bj = D
N:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
P:
	ey = m.G1
	if ey == 0 {
		goto Q
	}
	cx = bi
	cy = bj
R:
	ez = m.G1
	if ez == 0 {
		goto S
	}
	cC = aQ
	cD = aR
	G = cy
	P = i
	Q = j
	R = k
T:
	H = cC
	L = cD
	bl = cx
	cE = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto V
	}
	ai = bl
	aT = cE
W:
	eF = m.G1
	if aT != 0 {
		goto X
	}
	cG = 1
Y:
	if cG != 0 {
		goto Z
	}
	e = ai
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aU = aT
ac:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	bp = aU
ae:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	c1 = e
ag:
	l = c1
	aa = bp
b:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	aX = aa
ai:
	fz = m.G1
	if fz == 0 {
		goto aj
	}
	bw = aX
ak:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
am:
	al = bw
g:
	fD = m.G1
	if fD == 0 {
		goto an
	}
	bx = H
	by = L
	bz = l
	bA = al
	bB = G
	bC = P
	bD = Q
	bE = R
ao:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 6) != 0 {
		goto ap
	}
aq:
	fG = m.G1
	if fG == 0 {
		goto ar
	}
	aY = bx
	bF = by
	bG = bz
	bH = bA
	bI = A
	bJ = bB
	bK = bC
	bL = F
	bM = bD
	bN = bE
as:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
au:
	fJ = m.G1
	if fJ == 0 {
		goto av
	}
	c3 = aY
	bO = bF
	bP = bG
	bQ = bH
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
aw:
	fK = m.G1
	if fK == 0 {
		goto ax
	}
	aZ = c3
ay:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
aA:
	fO = m.G1
	if fO == 0 {
		goto aB
	}
	am = aZ
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
	at = bU
	au = bV
	av = bW
h:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	fR = m.G1
	if fR == 0 {
		goto aE
	}
	a0 = am
	S = an
	aw = ao
	T = ap
	I = aq
	U = ar
	V = as
	W = at
	X = au
	Y = av
i:
	fS = m.G1
	if fS == 0 {
		goto aF
	}
	a1 = a0
aG:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	b2 = a1
aI:
	gs = m.G1
	if gs != 0 {
		goto aJ
	}
	ax = base.B2i32(b2 == 0)
aK:
	gt = m.G1
	if gt == 0 {
		goto aL
	}
	a5 = aw
aM:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 11) != 0 {
		goto aN
	}
	a9 = ax
aO:
	g2 = m.G1
	if g2 == 0 {
		goto aP
	}
	dl = a9
aQ:
	dm = dl
	ba = a5
aR:
	g3 = m.G1
	if g3 == 0 {
		goto aS
	}
	bb = dm
aT:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	dC = bb
aV:
	aA = dC
	aB = S
	ae = c
	aC = ba
	aD = T
	aE = d
	aF = I
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = Y
c:
	hL = m.G1
	if hL == 0 {
		goto aW
	}
	dD = aA
	dE = aB
	dF = ae
	dG = aC
	dH = aD
	dI = aE
	dJ = aF
	dK = aG
	dL = aH
	dM = aI
	dN = aJ
	dO = aK
aX:
	hM = m.G1
	if hM == 0 {
		goto aY
	}
	cj = dD
aZ:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(dI == 13) != 0 {
		goto a0
	}
a1:
	hQ = m.G1
	if hQ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 44
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = dU
	g = d4
	c = dV
	ck = dW
	h = dX
	O = dY
	af = dZ
	i = d0
	z = d1
	j = d2
	k = d3
	goto t
a:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = y
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = x
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 44
	m.StepsLeft = b
	return 0
u:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	d = eb
	goto v
w:
	aL = ck
	goto x
y:
	if aL != 0 {
		am = C
		an = g
		ao = aL
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	cl = c & 3
	if cl != 0 {
		am = C
		an = g
		ao = cl
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&2048 != 0 {
		am = C
		an = g
		ao = aM
		ap = h
		aq = O
		ar = af
		as = i
		at = z
		au = j
		av = k
		goto h
	}
	aN = aM
	aO = base.B2i32(aM&16415 != 16389)
	goto z
A:
	cm = ee
	goto B
C:
	ef = m.G1
	cn = 0
	if base.B2i32(ef == cn)|base.B2i32(d == cn) != 0 {
		goto a3
	}
a4:
	eh = m.G1
	if eh != 0 {
		goto a5
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	co = ei
a6:
	ag = co
	goto D
a3:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		n = C
		o = g
		p = c
		q = aN
		r = h
		s = O
		t = aO
		u = i
		v = z
		w = j
		x = k
		y = 0
		goto a
	}
	goto a4
a5:
	co = aN
	goto a6
E:
	D = aO
	goto F
G:
	if D != 0 {
		c3 = C
		bO = g
		bP = ag
		bQ = h
		bR = O
		bS = D
		bT = i
		bU = z
		bV = j
		bW = k
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag | 8192
	K = base.B2i32(2 <= uint32(C))
	goto H
I:
	if K != 0 {
		aY = C
		bF = g
		bG = K
		bH = h
		bI = O
		bJ = D
		bK = i
		bL = z
		bM = j
		bN = k
		goto as
	}
	em = base.B2i32(C != 1)
	if C != 1 {
		aA = em
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = O
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	en = base.B2i32(E == 2)
	if E == 2 {
		aA = en
		aB = g
		ae = c
		aC = K
		aD = h
		aE = d
		aF = E
		aG = D
		aH = i
		aI = z
		aJ = j
		aK = k
		goto c
	}
	eo = base.B2i32(E == 0)
	if E == 0 {
		a0 = eo
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cp = E & 3
	if cp != 0 {
		a0 = cp
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	ep = base.B2i32(cq&31 != 7)
	if cq&31 != 7 {
		a0 = ep
		S = g
		aw = K
		T = h
		I = E
		U = D
		V = i
		W = z
		X = j
		Y = k
		goto i
	}
	eq = m.G0
	cr = 16
	bf = eq - cr
	m.G0 = bf
	cs = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cs
	er = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.StepsLeft = b - 1
	es = Fn8479(m, er)
	a = m.M
	b = m.StepsLeft
	m.G0 = bf + cr
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(et&31 != 12)
	A = E
	F = base.B2i32(es != 0)
	goto J
K:
	if aP != 0 {
		bx = aP
		by = g
		bz = K
		bA = h
		bB = D
		bC = i
		bD = j
		bE = k
		goto ao
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cu = ct & -2
	aQ = ct
	aR = cu
	bg = cu
	goto L
M:
	ah = bg
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = base.B2i32(ah == 18072396)
	if ah == 18072396 {
		cx = ah
		cy = cv
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if bh != 0 {
		ah = bh
		goto a7
	}
	bi = bh
	bj = cv
	goto N
O:
	m.StepsLeft = b - 1
	Fn3913(m, aR, 18072396)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ex = m.G1
	if ex == cw {
		n = aQ
		o = aR
		p = c
		q = bi
		r = h
		s = A
		t = bj
		u = i
		v = F
		w = j
		x = k
		y = cw
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cz = 20
	cA = c + cz
	if aQ&1 == 0 {
		goto a8
	}
	bk = cA
a9:
	cB = 0
	cC = cB
	cD = cB
	G = A + 12
	P = bk
	Q = A + cz
	R = bk + 8
	goto T
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(cA)))
	bk = eA
	goto a9
V:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if aS&8192 == 0 {
		goto ba
	}
	if uint32(int32(uint32(aS)>>15)&127) <= uint32(H) {
		aA = H
		aB = L
		ae = c
		aC = G
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	cF = G
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(L+cF)))
	ai = eE
	aT = base.B2i32(F == 0)
	goto W
ba:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if eC <= H {
		aA = H
		aB = L
		ae = c
		aC = bl
		aD = aS
		aE = d
		aF = A
		aG = G
		aH = P
		aI = F
		aJ = Q
		aK = R
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	cF = eD
	goto bb
X:
	cG = eF
	goto Y
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 2) != 0 {
		goto bc
	}
	cH = ai
bd:
	e = cH
	goto aa
bc:
	m.StepsLeft = b - 1
	eH = Fn8668(m, ai)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		n = H
		o = L
		p = c
		q = ai
		r = aT
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 2
		goto a
	}
	cH = eH
	goto bd
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	aU = base.B2i32(eK == 18072460)
	goto ac
ad:
	if aU != 0 {
		l = e
		aa = aU
		goto b
	}
	if e == 0 {
		goto m
	}
	if e&3 != 0 {
		goto m
	}
	aj = e + 4
d:
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aV == 0 {
		goto be
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if eM&8220 != 0 {
		goto bf
	}
	cK = aV
bg:
	bn = cK
bh:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	eO = base.B2i32(bn != cL)
	if bn != cL {
		l = e
		aa = eO
		goto b
	}
	eP = base.B2i32(e == 0)
	if e == 0 {
		l = e
		aa = eP
		goto b
	}
	cM = e & 3
	if cM != 0 {
		l = e
		aa = cM
		goto b
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bo = eQ & 8
	if bo != 0 {
		l = e
		aa = bo
		goto b
	}
	bp = bo
	goto ae
m:
	switch e {
	case 0:
		aj = 18728596
		goto d
	default:
	case 2:
		goto bi
	case 6:
		goto bj
	}
	if e&1 != 0 {
		goto bk
	}
	cI = 18730076
bl:
	aj = cI
	goto d
bj:
	aj = 18728592
	goto d
bi:
	aj = 18728588
	goto d
bk:
	cI = 18728524
	goto bl
be:
	bn = 0
	goto bh
bf:
	cJ = aV
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if eN&8220 != 0 {
		cJ = bm
		goto bm
	}
	cK = bm
	goto bg
af:
	cN = 0
	eS = m.G1
	if eS == 2 {
		goto bn
	}
	f = e
bo:
	eZ = m.G1
	if eZ == 2 {
		goto bp
	}
	bq = cN
bq:
	e6 = m.G1
	if e6 == 0 {
		goto br
	}
	aW = cN
bs:
	e7 = m.G1
	if e7 == 0 {
		goto bt
	}
bu:
	fd = m.G1
	cV = 0
	if base.B2i32(fd == cV)|base.B2i32(bq == cV) != 0 {
		goto bv
	}
	bt = f
bw:
	fg = m.G1
	if fg == 0 {
		goto bx
	}
	Z = bt
e:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bq == 1) != 0 {
		goto by
	}
	cX = Z
bz:
	fk = m.G1
	if fk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fv = m.G1
	if fv == 1 {
		n = H
		o = L
		p = c
		q = e
		r = bp
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 3
		goto a
	}
	c1 = bu
	goto ag
bn:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	f = eY
	goto bo
n:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cZ
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + c0
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cY
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + c0
	bu = 0
	goto j
bp:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bq = e5
	goto bq
br:
	cO = 0
	aW = base.B2i32(f == cO) | base.B2i32(f&3 != cO)
	goto bs
bt:
	if aW == 0 {
		goto bB
	}
	cP = base.I32_rotl(f, int32(31))
	if int32(1)<<(uint(cP)%32)&43 != 0 {
		goto bC
	}
	cQ = 0
bD:
	if cQ != 0 {
		goto f
	}
	br = f&1 | 20
bE:
	if uint32(br) < 4 {
		goto k
	}
	if br == 26 {
		goto bF
	}
	if aW != 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs&31 != 26 {
		goto f
	}
	if bs&127002 == 53274 {
		goto f
	}
	if bs&131072 != 0 {
		goto bG
	}
	cT = 1610612736
bH:
	cU = cT
bI:
	if cU&67633151 != 0 {
		Z = f
		goto e
	}
k:
	fb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	if fb != fc {
		Z = f
		goto e
	}
	goto bu
bJ:
	if ak&131072 != 0 {
		Z = f
		goto e
	}
	goto k
f:
	fa = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cU = fa
	goto bI
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = e8 & 31
	goto bE
bC:
	cQ = base.B2i32(uint32(cP) <= 5)
	goto bD
bF:
	if aW != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&127007 == 53274 {
		goto bJ
	}
	if ak&31 != 26 {
		goto l
	}
	if ak&127002 == 53274 {
		goto l
	}
	if ak&131072 != 0 {
		goto bK
	}
	cR = 1610612736
bL:
	cS = cR
bM:
	if cS&67633151 == 0 {
		goto k
	}
	Z = f
	goto e
l:
	e9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cS = e9
	goto bM
bK:
	cR = 1879048193
	goto bL
bG:
	cT = 1879048193
	goto bH
bv:
	m.StepsLeft = b - 1
	fe = Fn7416(m, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		cY = f
		cZ = 0
		goto n
	}
	bt = fe
	goto bw
bx:
	bu = bt
	goto j
by:
	m.StepsLeft = b - 1
	fi = Fn7462(m, Z)
	a = m.M
	b = m.StepsLeft
	cW = 1
	fj = m.G1
	if fj == cW {
		cY = Z
		cZ = cW
		goto n
	}
	cX = fi
	goto bz
bA:
	bu = cX
	goto j
ah:
	m.StepsLeft = b - 1
	fx = Fn7390(m, P, l)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		n = H
		o = L
		p = c
		q = l
		r = aa
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 4
		goto a
	}
	aX = fx
	goto ai
aj:
	if aX != 0 {
		al = aX
		goto g
	}
	fA = base.B2i32(l == 0)
	if l == 0 {
		al = fA
		goto g
	}
	bv = l & 3
	if bv != 0 {
		al = bv
		goto g
	}
	bw = bv
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4361(m, c, l)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = H
		o = L
		p = c
		q = l
		r = bw
		s = A
		t = G
		u = P
		v = F
		w = Q
		x = R
		y = 5
		goto a
	}
	goto am
an:
	H = H + 1
	L = L + 4
	bl = l
	cE = al
	goto U
ap:
	m.StepsLeft = b - 1
	Fn3914(m, c, 16796180)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		n = bx
		o = by
		p = c
		q = bz
		r = bA
		s = A
		t = bB
		u = bC
		v = F
		w = bD
		x = bE
		y = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c2 = 1
	m.StepsLeft = b - 1
	Fn8492(m, aY, 0, c2)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == c2 {
		n = aY
		o = bF
		p = c
		q = bG
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		w = bM
		x = bN
		y = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fL = *(*int32)(unsafe.Add(a, _consts[57]))
	aZ = fL
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3887(m, aZ, 16796074, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		n = aZ
		o = bO
		p = c
		q = bP
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = bV
		x = bW
		y = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn3997(m, c)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		n = am
		o = an
		p = c
		q = ao
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = av
		y = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fT = *(*int32)(unsafe.Add(a, _consts[72]))
	a1 = fT
	goto aG
aH:
	bX = 0
	fV = m.G1
	if fV == 2 {
		goto bN
	}
	bY = I
	a3 = a1
	c4 = bX
	c5 = bX
bO:
	f4 = m.G1
	if f4 == 2 {
		goto bP
	}
	c6 = bX
bQ:
	gb = m.G1
	if gb == 0 {
		goto bR
	}
	b0 = c4
	b1 = c5
bS:
	gd = m.G1
	c8 = 0
	if base.B2i32(gd == c8)|base.B2i32(c6 == c8) != 0 {
		goto bT
	}
	da = a3
bU:
	gg = m.G1
	if gg == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gr = m.G1
	if gr == 1 {
		n = a1
		o = S
		p = c
		q = aw
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 10
		goto a
	}
	b2 = db
	goto aI
bN:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	bY = f0
	a3 = f1
	c4 = f3
	c5 = f2
	goto bO
bW:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = c9
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bY
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	db = 0
	goto o
bP:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	c6 = ga
	goto bQ
bR:
	gc = m.G0
	bZ = gc - 16
	m.G0 = bZ
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = c7
	b0 = c7
	b1 = bZ
	goto bS
bT:
	c9 = 0
	m.StepsLeft = b - 1
	ge = Fn8526(m, b0, bY, a3, c9)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bW
	}
	da = ge
	goto bU
bV:
	m.G0 = b1 + 16
	db = da
	goto o
aJ:
	ax = b2
	goto aK
aL:
	if ax != 0 {
		a5 = 3169
		goto aM
	}
	gu = *(*int32)(unsafe.Add(a, _consts[72]))
	dm = ax
	ba = gu
	goto aR
aN:
	b3 = 0
	gw = m.G1
	if gw == 2 {
		goto bX
	}
	b4 = I
	a7 = 3169
	dc = b3
	dd = b3
bY:
	gF = m.G1
	if gF == 2 {
		goto bZ
	}
	de = b3
b0:
	gM = m.G1
	if gM == 0 {
		goto b1
	}
	b6 = dc
	b7 = dd
b2:
	gO = m.G1
	dg = 0
	if base.B2i32(gO == dg)|base.B2i32(de == dg) != 0 {
		goto b3
	}
	di = a7
b4:
	gR = m.G1
	if gR == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g1 = m.G1
	if g1 == 1 {
		n = ax
		o = S
		p = c
		q = a5
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 11
		goto a
	}
	a9 = dj
	goto aO
bX:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(a6)))
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	b4 = gB
	a7 = gC
	dc = gE
	dd = gD
	goto bY
b6:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = dh
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = b4
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b6
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	dj = 0
	goto p
bZ:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	de = gL
	goto b0
b1:
	gN = m.G0
	b5 = gN - 16
	m.G0 = b5
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = df
	b6 = df
	b7 = b5
	goto b2
b3:
	dh = 0
	m.StepsLeft = b - 1
	gP = Fn8526(m, b6, b4, a7, dh)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto b6
	}
	di = gP
	goto b4
b5:
	m.G0 = b7 + 16
	dj = di
	goto p
aP:
	dk = base.B2i32(a9 == 0)
	if a9 == 0 {
		dD = dk
		dE = S
		dF = c
		dG = a5
		dH = T
		dI = d
		dJ = I
		dK = U
		dL = V
		dM = W
		dN = X
		dO = Y
		goto aX
	}
	dl = dk
	goto aQ
aS:
	g4 = m.G0
	dn = 16
	b8 = g4 - dn
	m.G0 = b8
	do = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = do
	g5 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	m.StepsLeft = b - 1
	g6 = Fn8479(m, g5)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + dn
	if g6 != 0 {
		goto b7
	}
	dp = 4022
b8:
	bb = dp
	goto aT
b7:
	dp = 4021
	goto b8
aU:
	bc = 0
	g8 = m.G1
	if g8 == 2 {
		goto b9
	}
	b9 = I
	bd = ba
	ca = bc
	ay = bb
	cb = c
	dq = bc
ca:
	hj = m.G1
	if hj == 2 {
		goto cb
	}
	cc = bc
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	be = b9
	ce = ca
	az = dq
ce:
	hs = m.G1
	if be != 0 {
		goto cf
	}
	dr = 1
cg:
	cf = 0
	ht = m.G1
	if base.B2i32(ht == cf)|base.B2i32(cc == cf) != 0 {
		goto ch
	}
	ds = cf
ci:
	if ds != 0 {
		goto cj
	}
	cg = ce
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	ch = be
	ci = bd
cm:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(cc == 1) != 0 {
		goto cn
	}
	dw = ay
co:
	hA = m.G1
	if hA == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hK = m.G1
	if hK == 1 {
		n = bb
		o = S
		p = c
		q = ba
		r = T
		s = I
		t = U
		u = V
		v = W
		w = X
		x = Y
		y = 12
		goto a
	}
	dC = dB
	goto aV
b9:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 24
	hc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	he = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	b9 = hd
	bd = he
	ca = hf
	ay = hg
	cb = hh
	dq = hi
	goto ca
r:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = dA
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dx
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = az
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 24
	dB = 0
	goto q
cb:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	cc = hp
	goto cc
cd:
	hr = m.G0
	ab = hr - 32
	m.G0 = ab
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = b9
	be = base.B2i32(ay == cd)
	ce = cd
	az = ab
	goto ce
cf:
	dr = hs
	goto cg
ch:
	ds = dr
	goto ci
cj:
	dt = 0
	m.StepsLeft = b - 1
	hu = Fn6304(m, ay, cb, dt, -1)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		dx = be
		dy = bd
		dz = ce
		dA = dt
		goto r
	}
	cg = hu
	goto ck
cl:
	du = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = du
	ch = az + 8
	ci = du
	goto cm
cn:
	m.StepsLeft = b - 1
	hy = Fn8675(m, 4660, ch, cg, ci)
	a = m.M
	b = m.StepsLeft
	dv = 1
	hz = m.G1
	if hz == dv {
		dx = ch
		dy = ci
		dz = cg
		dA = dv
		goto r
	}
	dw = hy
	goto co
cp:
	m.G0 = az + 32
	dB = dw
	goto q
aW:
	m.StepsLeft = b
	return ae
aY:
	hN = *(*int32)(unsafe.Add(a, _consts[7]))
	cj = hN
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3887(m, cj, 16879760, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		n = cj
		o = dE
		p = dF
		q = dG
		r = dH
		s = dJ
		t = dK
		u = dL
		v = dM
		w = dN
		x = dO
		y = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7258(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, i, j, b0, P, Q, b1, R, k, f, g, h, dI, dJ, dK int32
	var dL, dM, dN, dO, l, dP, dQ, a6, dR, aF, E, dS, b2, dT, dU, a7 int32
	var dV, aG, dW, dX, b3, b4, dY, b5, b6, b7, b8, a8, Y, Z, dZ, ae int32
	var d0, b9, a9, ba, bb, d1, ca, d2, d3, aH, cb, d4, cc, d5, bc, af int32
	var aI, d6, d7, d8, e, cd, aJ, F, G, d9, ea, ce, aK, eb, aL, aa int32
	var ec, cf, cg, ed, ch, ci, aM, bd, aN, ee, ag, cj, be, bf, bg, ef int32
	var eg, eh, ck, cl, ei, cm, cn, co, ej, bh, cp, cq, cr, cs, B, S int32
	var T, U, bi, ah, C, H, ek, el, em, ct, cu, en, cv, eo, ep, aO int32
	var c, eq, cw, ai, aP, er, cx, bj, es, cy, bk, cz, et, eu, cA, ev int32
	var bl, bm, ew, cB, ex, ey, ez, eA, eB, eC, eD, d, eE, eF, eG, eH int32
	var eI, eJ, eK, bn, eL, cC, aQ, eM, eN, cD, cE, bo, aj, cF, eO, cG int32
	var bp, cH, eP, cI, eQ, eR, eS, cJ, eT, eU, bq, eV, V, eW, eX, cK int32
	var eY, cL, eZ, cM, cN, e0, e1, e2, e3, e4, cO, e5, e6, e7, e8, e9 int32
	var br, fa, cP, W, n, fb, fc, fd, aR, fe, ff, bs, bt, fg, fh, ak int32
	var fi, fj, al, am, an, ao, ap, aq, ar, as, fk, fl, fm, ab, at, au int32
	var av, aw, ax, ay, az, aA, fn, fo, fp, D, aS, aB, I, J, K, L int32
	var N, O, fq, fr, aT, fs, bu, ft, fu, fv, fw, fx, aU, fy, fz, fA int32
	var fB, bv, aV, cQ, cR, fC, fD, fE, fF, fG, fH, fI, cS, fJ, fK, bw int32
	var cT, bx, by, fL, cU, cV, fM, fN, cW, fO, fP, fQ, fR, fS, fT, fU int32
	var aW, fV, fW, fX, cX, fY, bz, fZ, aC, f0, f1, aX, f2, bA, f3, f4 int32
	var f5, f6, f7, aY, f8, f9, ga, gb, bB, aZ, cY, cZ, gc, gd, ge, gf int32
	var gg, gh, gi, c0, gj, gk, bC, c1, bD, bE, gl, c2, c3, gm, gn, c4 int32
	var gp, gq, gr, gs, gt, gu, gv, a0, gw, gx, gy, c5, gz, a1, gA, bF int32
	var a2, gB, a3, gC, gD, gE, gF, gG, ac, gH, gI, gJ, gK, gL, gM, bG int32
	var a4, bH, aD, bI, c6, gN, gO, gP, gQ, gR, gS, gT, bJ, gU, gV, X int32
	var bK, a5, bL, aE, gW, c7, bM, gX, c8, c9, gY, gZ, bN, g0, da, bO int32
	var bP, g1, g2, db, g3, dc, g4, dd, de, df, dg, g5, g6, g7, g8, g9 int32
	var ha, ad, hb, hc, hd, dh, he, di, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, hf, dj, dk, dl, dm, dn, do, dp, dq, dr, hg, hh, bZ, hi, hj int32
	var hk, o, p, q, r, s, t, u, v, w, x, hl, hm, hn, ho, hp int32
	var hq, z, hr, hs, ht int32
	A = 0
	ds = m.G1
	if ds == 2 {
		goto u
	}
	i = l0
	j = l1
	b0 = A
	P = A
	Q = A
	b1 = A
	R = A
	k = A
	f = A
	g = A
	h = A
v:
	dI = m.G1
	if dI == 2 {
		goto w
	}
	l = A
x:
	dP = m.G1
	if dP == 0 {
		goto y
	}
	aF = b0
	E = b1
z:
	dS = m.G1
	b2 = 0
	if base.B2i32(dS == b2)|base.B2i32(l == b2) != 0 {
		goto A
	}
	a7 = aF
B:
	dV = m.G1
	if dV != 0 {
		goto C
	}
	aG = base.B2i32(a7 == 0)
D:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	b8 = aG
	a8 = P
	Y = Q
	Z = R
F:
	dZ = m.G1
	if dZ == 0 {
		goto G
	}
	ba = b8
	bb = a8
H:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	aH = ba
	cb = bb
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	af = i
	aI = cb
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
P:
	d8 = m.G1
	if d8 == 0 {
		bQ = af
		bR = aH
		bS = aI
		bT = Y
		bU = Z
		bV = k
		bW = f
		bX = g
		bY = h
		goto m
	}
	e = af
	cd = aH
	aJ = aI
	F = Y
	G = Z
Q:
	d9 = m.G1
	if d9 == 0 {
		goto R
	}
	aL = cd
	aa = aJ
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	aM = aL
	bd = F
	aN = G
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	bf = bd
	bg = k
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	ck = bf
	cl = bg
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	cq = aM
	cr = ck
	cs = aN
	B = cl
	S = f
	T = g
	U = h
ac:
	bi = cq
	ah = aa
	C = cr
	H = cs
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	aO = bi
	c = ah
af:
	eq = m.G1
	if eq == 0 {
		goto ag
	}
	bm = aO
ah:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 4) != 0 {
		goto ai
	}
	cP = c
aj:
	W = bm
	n = cP
b:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	aR = W
al:
	fe = m.G1
	if fe == 0 {
		goto am
	}
	bt = aR
an:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	ak = bt
f:
	fi = m.G1
	if fi == 0 {
		goto aq
	}
	al = ak
	am = n
	an = C
	ao = H
	ap = B
	aq = S
	ar = T
	as = U
g:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(l == 7) != 0 {
		goto ar
	}
as:
	fm = m.G1
	if fm == 0 {
		goto at
	}
	ab = e
	at = al
	au = am
	av = an
	aw = ao
	ax = ap
	ay = aq
	az = ar
	aA = as
h:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(l == 8) != 0 {
		goto au
	}
av:
	fp = m.G1
	if fp == 0 {
		goto aw
	}
	D = ab
	aS = at
	aB = au
	I = av
	J = aw
	K = ax
	L = ay
	N = az
	O = aA
i:
	fq = m.G1
	if fq == 0 {
		goto ax
	}
	aT = aS
ay:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(l == 9) != 0 {
		goto az
	}
	bz = aT
aA:
	fZ = m.G1
	if fZ != 0 {
		goto aB
	}
	aC = base.B2i32(bz == 0)
aC:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	aX = aB
aE:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(l == 10) != 0 {
		goto aF
	}
	a1 = aC
aG:
	gA = m.G1
	if gA|a1 == 0 {
		dj = D
		dk = a1
		dl = aX
		dm = I
		dn = J
		do = K
		dp = L
		dq = N
		dr = O
		goto aH
	}
	bF = a1
	a2 = aX
aI:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(l == 11) != 0 {
		goto aJ
	}
	di = D
aK:
	bQ = di
	bR = bF
	bS = a2
	bT = I
	bU = J
	bV = K
	bW = L
	bX = N
	bY = O
m:
	hf = m.G1
	if hf == 0 {
		goto aL
	}
	dj = bQ
	dk = bR
	dl = bS
	dm = bT
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
aH:
	hg = m.G1
	if hg == 0 {
		goto aM
	}
	bZ = dj
aN:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(l == 12) != 0 {
		goto aO
	}
aP:
	hk = m.G1
	if hk == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
u:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 44
	dw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = dx
	j = dH
	b0 = dy
	P = dz
	Q = dA
	b1 = dB
	R = dC
	k = dD
	f = dE
	g = dF
	h = dG
	goto v
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = w
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 44
	m.StepsLeft = b
	return
w:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	l = dO
	goto x
y:
	dQ = m.G0
	a6 = dQ - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = j
	dR = *(*int32)(unsafe.Add(a, _consts[73]))
	aF = dR
	E = a6
	goto z
A:
	m.StepsLeft = b - 1
	dT = Fn5966(m, j, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = i
		p = aF
		q = P
		r = Q
		s = R
		t = k
		u = f
		v = g
		w = h
		x = 0
		goto a
	}
	a7 = dT
	goto B
C:
	aG = a7
	goto D
E:
	if aG != 0 {
		e = i
		cd = aG
		aJ = P
		F = Q
		G = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		ab = i
		at = dX
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b3 = i & 3
	if b3 != 0 {
		ab = i
		at = b3
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = base.B2i32(b4&31 != 12)
	if b4&31 != 12 {
		ab = i
		at = dY
		au = P
		av = Q
		aw = R
		ax = k
		ay = f
		az = g
		aA = h
		goto h
	}
	b5 = i + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = b6 & -2
	b8 = b5
	a8 = b7
	Y = b6
	Z = b7
	goto F
G:
	ae = a8
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = base.B2i32(ae == 18072396)
	if ae == 18072396 {
		aH = d0
		cb = ae
		goto L
	}
	b9 = ae + 52
	a9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a9 != 0 {
		ae = a9
		goto aR
	}
	ba = b9
	bb = a9
	goto H
I:
	m.StepsLeft = b - 1
	Fn3913(m, Z, 18072396)
	a = m.M
	b = m.StepsLeft
	ca = 1
	d2 = m.G1
	if d2 == ca {
		o = i
		p = ba
		q = bb
		r = Y
		s = Z
		t = k
		u = f
		v = g
		w = h
		x = ca
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cc = i + 20
	if Y&1 == 0 {
		goto aS
	}
	bc = cc
aT:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	af = E + 4
	aI = bc
	goto N
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	bc = d5
	goto aT
O:
	m.StepsLeft = b - 1
	Fn7195(m, j, 4043, af)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = af
		p = aH
		q = aI
		r = Y
		s = Z
		t = k
		u = f
		v = g
		w = h
		x = 2
		goto a
	}
	goto P
R:
	ea = base.B2i32(j == 0)
	if j == 0 {
		D = e
		aS = ea
		aB = aJ
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	ce = j & 3
	if ce != 0 {
		D = e
		aS = ce
		aB = aJ
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	eb = base.B2i32(aK&31 != 7)
	if aK&31 != 7 {
		D = e
		aS = eb
		aB = aK
		I = F
		J = G
		K = k
		L = f
		N = g
		O = h
		goto i
	}
	aL = base.B2i32(e == 0)
	aa = aK
	goto S
T:
	if aL != 0 {
		al = aL
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	cf = e & 3
	if cf != 0 {
		al = cf
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = base.B2i32(cg&31 != 12)
	if cg&31 != 12 {
		al = ed
		am = aa
		an = F
		ao = G
		ap = k
		aq = f
		ar = g
		as = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ci = ch & -2
	aM = ci
	bd = ci
	aN = ch
	goto U
V:
	ag = bd
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = base.B2i32(ag == 18072396)
	if ag == 18072396 {
		ck = ag
		cl = cj
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if be != 0 {
		ag = be
		goto aU
	}
	bf = be
	bg = cj
	goto W
X:
	m.StepsLeft = b - 1
	Fn3913(m, aM, 18072396)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = e
		p = aM
		q = aa
		r = bf
		s = aN
		t = bg
		u = f
		v = g
		w = h
		x = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cm = 20
	cn = e + cm
	co = aN & 1
	if co == 0 {
		goto aV
	}
	bh = cn
aW:
	cp = 0
	cq = co
	cr = cp
	cs = cp
	B = j + 12
	S = bh
	T = j + cm
	U = bh + 8
	goto ac
aV:
	ej = *(*int32)(unsafe.Add(a, uint32(cn)))
	bh = ej
	goto aW
ae:
	if ah&8192 == 0 {
		goto aX
	}
	if uint32(C) < uint32(int32(uint32(ah)>>15)&127) {
		cv = B
		goto n
	}
	ct = B
aY:
	cu = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cu
	en = *(*int32)(unsafe.Add(a, uint32(cu)))
	bQ = en
	bR = ct
	bS = ah
	bT = C
	bU = H
	bV = B
	bW = S
	bX = T
	bY = U
	goto m
n:
	eo = *(*int32)(unsafe.Add(a, uint32(cv+H)))
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = base.B2i32(ep == 18072460)
	c = eo
	goto af
aX:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if el <= C {
		ct = bi
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	cv = em
	goto n
ag:
	if aO != 0 {
		W = aO
		n = c
		goto b
	}
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	ai = c + 4
c:
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aP == 0 {
		goto aZ
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if er&8220 != 0 {
		goto a0
	}
	cy = aP
a1:
	bk = cy
a2:
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	et = base.B2i32(bk != cz)
	if bk != cz {
		W = et
		n = c
		goto b
	}
	eu = base.B2i32(c == 0)
	if c == 0 {
		W = eu
		n = c
		goto b
	}
	cA = c & 3
	if cA != 0 {
		W = cA
		n = c
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bl = ev & 8
	if bl != 0 {
		W = bl
		n = c
		goto b
	}
	bm = bl
	goto ah
o:
	switch c {
	case 0:
		ai = 18728596
		goto c
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if c&1 != 0 {
		goto a5
	}
	cw = 18730076
a6:
	ai = cw
	goto c
a4:
	ai = 18728592
	goto c
a3:
	ai = 18728588
	goto c
a5:
	cw = 18728524
	goto a6
aZ:
	bk = 0
	goto a2
a0:
	cx = aP
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cx+20)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if es&8220 != 0 {
		cx = bj
		goto a7
	}
	cy = bj
	goto a1
ai:
	cB = 0
	ex = m.G1
	if ex == 2 {
		goto a8
	}
	d = c
a9:
	eE = m.G1
	if eE == 2 {
		goto ba
	}
	bn = cB
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
	aQ = cB
bd:
	eM = m.G1
	if eM == 0 {
		goto be
	}
bf:
	eS = m.G1
	cJ = 0
	if base.B2i32(eS == cJ)|base.B2i32(bn == cJ) != 0 {
		goto bg
	}
	bq = d
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	V = bq
d:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(bn == 1) != 0 {
		goto bj
	}
	cL = V
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		o = e
		p = bm
		q = c
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 4
		goto a
	}
	cP = br
	goto aj
a8:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	d = eD
	goto a9
p:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cN
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + cO
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cM
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + cO
	br = 0
	goto j
ba:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bn = eK
	goto bb
bc:
	cC = 0
	aQ = base.B2i32(d == cC) | base.B2i32(d&3 != cC)
	goto bd
be:
	if aQ == 0 {
		goto bm
	}
	cD = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(cD)%32)&43 != 0 {
		goto bn
	}
	cE = 0
bo:
	if cE != 0 {
		goto e
	}
	bo = d&1 | 20
bp:
	if uint32(bo) < 4 {
		goto k
	}
	if bo == 26 {
		goto bq
	}
	if aQ != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp&31 != 26 {
		goto e
	}
	if bp&127002 == 53274 {
		goto e
	}
	if bp&131072 != 0 {
		goto br
	}
	cH = 1610612736
bs:
	cI = cH
bt:
	if cI&67633151 != 0 {
		V = d
		goto d
	}
k:
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	if eQ != eR {
		V = d
		goto d
	}
	goto bf
bu:
	if aj&131072 != 0 {
		V = d
		goto d
	}
	goto k
e:
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cI = eP
	goto bt
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = eN & 31
	goto bp
bn:
	cE = base.B2i32(uint32(cD) <= 5)
	goto bo
bq:
	if aQ != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&127007 == 53274 {
		goto bu
	}
	if aj&31 != 26 {
		goto l
	}
	if aj&127002 == 53274 {
		goto l
	}
	if aj&131072 != 0 {
		goto bv
	}
	cF = 1610612736
bw:
	cG = cF
bx:
	if cG&67633151 == 0 {
		goto k
	}
	V = d
	goto d
l:
	eO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cG = eO
	goto bx
bv:
	cF = 1879048193
	goto bw
br:
	cH = 1879048193
	goto bs
bg:
	m.StepsLeft = b - 1
	eT = Fn7416(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cM = d
		cN = 0
		goto p
	}
	bq = eT
	goto bh
bi:
	br = bq
	goto j
bj:
	m.StepsLeft = b - 1
	eX = Fn7462(m, V)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eY = m.G1
	if eY == cK {
		cM = V
		cN = cK
		goto p
	}
	cL = eX
	goto bk
bl:
	br = cL
	goto j
ak:
	m.StepsLeft = b - 1
	fc = Fn7390(m, S, n)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = e
		p = W
		q = n
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 5
		goto a
	}
	aR = fc
	goto al
am:
	if aR != 0 {
		ak = aR
		goto f
	}
	ff = base.B2i32(n == 0)
	if n == 0 {
		ak = ff
		goto f
	}
	bs = n & 3
	if bs != 0 {
		ak = bs
		goto f
	}
	bt = bs
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4361(m, e, n)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = e
		p = bt
		q = n
		r = C
		s = H
		t = B
		u = S
		v = T
		w = U
		x = 6
		goto a
	}
	goto ap
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = ak
	ah = fj
	C = C + 1
	H = H + 4
	goto ad
ar:
	m.StepsLeft = b - 1
	Fn3914(m, e, 16796180)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		o = e
		p = al
		q = am
		r = an
		s = ao
		t = ap
		u = aq
		v = ar
		w = as
		x = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn3914(m, ab, 16796180)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		o = ab
		p = at
		q = au
		r = av
		s = aw
		t = ax
		u = ay
		v = az
		w = aA
		x = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fr = *(*int32)(unsafe.Add(a, _consts[72]))
	aT = fr
	goto ay
az:
	bu = 0
	ft = m.G1
	if ft == 2 {
		goto by
	}
	bv = j
	aV = aT
	cQ = bu
	cR = bu
bz:
	fC = m.G1
	if fC == 2 {
		goto bA
	}
	cS = bu
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	bx = cQ
	by = cR
bD:
	fL = m.G1
	cU = 0
	if base.B2i32(fL == cU)|base.B2i32(cS == cU) != 0 {
		goto bE
	}
	cW = aV
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fY = m.G1
	if fY == 1 {
		o = D
		p = aT
		q = aB
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 9
		goto a
	}
	bz = cX
	goto aA
by:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bv = fy
	aV = fz
	cQ = fB
	cR = fA
	goto bz
bH:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cV
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bv
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bx
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cX = 0
	goto q
bA:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cS = fI
	goto bB
bC:
	fK = m.G0
	bw = fK - 16
	m.G0 = bw
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	bx = cT
	by = bw
	goto bD
bE:
	cV = 0
	m.StepsLeft = b - 1
	fM = Fn8526(m, bx, bv, aV, cV)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bH
	}
	cW = fM
	goto bF
bG:
	m.G0 = by + 16
	cX = cW
	goto q
aB:
	aC = bz
	goto aC
aD:
	if aC != 0 {
		aX = 3169
		goto aE
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[72]))
	bF = aC
	a2 = f1
	goto aI
aF:
	bA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bI
	}
	bB = j
	aZ = 3169
	cY = bA
	cZ = bA
bJ:
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	c0 = bA
bL:
	gj = m.G1
	if gj == 0 {
		goto bM
	}
	bD = cY
	bE = cZ
bN:
	gl = m.G1
	c2 = 0
	if base.B2i32(gl == c2)|base.B2i32(c0 == c2) != 0 {
		goto bO
	}
	c4 = aZ
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gz = m.G1
	if gz == 1 {
		o = D
		p = aC
		q = aX
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 10
		goto a
	}
	a1 = c5
	goto aG
bI:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 16
	f7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bB = f8
	aZ = f9
	cY = gb
	cZ = ga
	goto bJ
bR:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c3
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bD
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 16
	c5 = 0
	goto r
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	c0 = gi
	goto bL
bM:
	gk = m.G0
	bC = gk - 16
	m.G0 = bC
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c1
	bD = c1
	bE = bC
	goto bN
bO:
	c3 = 0
	m.StepsLeft = b - 1
	gm = Fn8526(m, bD, bB, aZ, c3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto bR
	}
	c4 = gm
	goto bP
bQ:
	m.G0 = bE + 16
	c5 = c4
	goto r
aJ:
	a3 = 0
	gC = m.G1
	if gC == 2 {
		goto bS
	}
	bG = j
	a4 = a2
	bH = a3
	aD = 4044
	bI = D
	c6 = a3
bT:
	gN = m.G1
	if gN == 2 {
		goto bU
	}
	bJ = a3
bV:
	gU = m.G1
	if gU == 0 {
		goto bW
	}
	a5 = bG
	bL = bH
	aE = c6
bX:
	gW = m.G1
	if a5 != 0 {
		goto bY
	}
	c7 = 1
bZ:
	bM = 0
	gX = m.G1
	if base.B2i32(gX == bM)|base.B2i32(bJ == bM) != 0 {
		goto b0
	}
	c8 = bM
b1:
	if c8 != 0 {
		goto b2
	}
	bN = bL
b3:
	g0 = m.G1
	if g0 == 0 {
		goto b4
	}
	bO = a5
	bP = a4
b5:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dc = aD
b7:
	g4 = m.G1
	if g4 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		o = D
		p = bF
		q = a2
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 11
		goto a
	}
	di = dh
	goto aK
bS:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 24
	gG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	gI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	bG = gH
	a4 = gI
	bH = gJ
	aD = gK
	bI = gL
	c6 = gM
	goto bT
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dg
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = aE
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 24
	dh = 0
	goto s
bU:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bJ = gT
	goto bV
bW:
	gV = m.G0
	X = gV - 32
	m.G0 = X
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bG
	a5 = base.B2i32(aD == bK)
	bL = bK
	aE = X
	goto bX
bY:
	c7 = gW
	goto bZ
b0:
	c8 = c7
	goto b1
b2:
	c9 = 0
	m.StepsLeft = b - 1
	gY = Fn6304(m, aD, bI, c9, -1)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dd = a5
		de = a4
		df = bL
		dg = c9
		goto t
	}
	bN = gY
	goto b3
b4:
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = da
	bO = aE + 8
	bP = da
	goto b5
b6:
	m.StepsLeft = b - 1
	g2 = Fn8675(m, 4660, bO, bN, bP)
	a = m.M
	b = m.StepsLeft
	db = 1
	g3 = m.G1
	if g3 == db {
		dd = bO
		de = bP
		df = bN
		dg = db
		goto t
	}
	dc = g2
	goto b7
b8:
	m.G0 = aE + 32
	dh = dc
	goto s
aL:
	m.G0 = E + 16
	m.StepsLeft = b
	return
aM:
	hh = *(*int32)(unsafe.Add(a, _consts[7]))
	bZ = hh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3887(m, bZ, 16879760, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		o = bZ
		p = dk
		q = dl
		r = dm
		s = dn
		t = do
		u = dp
		v = dq
		w = dr
		x = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7451(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bV, bW, bX, bY, bZ, t, b0, b1, b2, b3, b4, b5, b6, b7, b int32
	var e, aU, aV, d, aW, f, I, b8, b9, ca, cb, cc, cd, ce, g, cf int32
	var cg, aX, aY, i, ad, j, ch, ae, ci, aZ, a0, a1, au, av, cj, a2 int32
	var ck, y, z, cl, cm, cn, co, cp, cq, cr, cs, J, ct, cu, cv, cw int32
	var cx, cy, cz, a3, cA, cB, cC, aw, cD, a4, a5, cE, cF, cG, cH, cI int32
	var cJ, cK, a6, cL, cM, cN, cO, cP, a7, cQ, cR, a8, cS, cT, cU, cV int32
	var cW, cX, cY, x, cZ, c0, c1, c2, c3, c4, c5, ax, c6, ay, c7, c8 int32
	var a9, ba, bb, az, c9, bc, da, db, dc, bd, dd, de, be, df, dg, dh int32
	var di, dj, bf, dk, dl, dm, dn, do, dp, dq, dr, bg, K, bh, ds, af int32
	var ag, dt, bi, bj, ah, ai, du, bk, dv, dw, dx, bl, aj, dy, bm, bn int32
	var dz, dA, aA, dB, dC, bo, bp, k, bq, h, br, dD, A, dE, bs, dF int32
	var aB, bt, dG, dH, bu, dI, dJ, L, bv, bw, B, aC, dK, bx, N, C int32
	var dL, by, dM, dN, dO, dP, dQ, dR, dS, dT, ak, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, bz, d2, d3, bA, d4, d5, d6, d7, d8, d9, bB, ea, eb int32
	var ec, ed, ee, bC, ef, O, eg, bD, aD, eh, bE, ei, bF, bG, aE, aF int32
	var ej, aG, al, ek, el, u, D, aH, em, bH, am, E, en, P, eo, bI int32
	var ep, aI, Q, F, eq, bJ, er, es, et, eu, ev, bK, ew, ex, an, bL int32
	var ey, aJ, ez, eA, eB, eC, eD, eE, eF, eG, bM, eH, eI, aK, eJ, bN int32
	var eK, eL, aL, eM, eN, eO, eP, eQ, eR, bO, eS, eT, eU, bP, eV, R int32
	var eW, S, eX, eY, eZ, bQ, e0, e1, e2, ao, T, ap, aq, e3, U, V int32
	var ar, W, e4, bR, X, Y, Z, G, e5, H, aa, ab, ac, e6, bS, e7 int32
	var bT, bU, e8, aM, aN, aO, aP, e9, fa, as, fb, fc, fd, aQ, at, aR int32
	var aS, aT, fe, ff, fg, fh, l, n, o, p, q, r, s, fi, fj, fk int32
	var fl, fm, fn, v, fo, fp, fq int32
	w = 0
	bV = m.G1
	if bV == 2 {
		goto r
	}
	b = l0
	e = l1
	aU = w
	aV = w
	d = w
	aW = w
	f = w
	I = w
s:
	b8 = m.G1
	if b8 == 2 {
		goto t
	}
	g = w
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	i = aU
	ad = aV
	j = aW
w:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	ae = ad
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	au = i
	av = ae
A:
	cj = m.G1
	a2 = 0
	if base.B2i32(cj == a2)|base.B2i32(g == a2) != 0 {
		goto B
	}
C:
	y = au
	z = av
f:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
	bg = y
I:
	K = bg
	bh = z
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	af = bh
	ag = I
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	ah = K
	ai = af
N:
	du = m.G1
	if ai != 0 {
		goto O
	}
	bk = 1
P:
	if bk != 0 {
		goto Q
	}
	aj = ah
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
	bo = aj
	bp = ag
T:
	k = bo
	bq = ai
	h = bp
U:
	br = 12288
	dD = m.G1
	if dD != 0 {
		goto V
	}
	A = base.B2i32(k&br == br)
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	B = k
	aC = A
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	N = aC
	C = f
aa:
	dL = m.G1
	if C != 0 {
		goto ab
	}
	by = 1
ac:
	if by != 0 {
		goto ad
	}
	aE = B
	aF = N
ae:
	ej = m.G1
	if ej == 0 {
		X = aF
		Y = d
		Z = C
		G = aE&-3145729 | 1048576
		goto b
	}
	aG = aE
	al = aF
h:
	ek = m.G1
	if ek == 0 {
		goto af
	}
	u = aG
	D = al
	aH = C
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	am = d
	E = aH
ai:
	en = m.G1
	if en == 0 {
		goto aj
	}
	P = am
ak:
	eo = m.G1
	if eo == 0 {
		goto al
	}
	Q = u
	F = D
am:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	R = E
ao:
	eW = m.G1
	if eW != 0 {
		goto ap
	}
	S = j + 12
aq:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
	bQ = Q
as:
	e0 = m.G1
	if e0 == 0 {
		goto at
	}
	ao = bQ
	T = F
	ap = S
	aq = R
au:
	e3 = m.G1
	if e3 == 0 {
		goto av
	}
	U = ao
	V = T
	ar = ap
	W = aq
aw:
	e4 = m.G1
	if e4 != 0 {
		goto ax
	}
	if uint32(W) <= uint32(e) {
		H = U
		aa = V
		ab = ar
		ac = W
		goto c
	}
	if V == 1048576 {
		H = U
		aa = V
		ab = ar
		ac = W
		goto c
	}
	bR = U & -3145729
ay:
	X = V
	Y = ar
	Z = W
	G = bR
b:
	e5 = m.G1
	if e5 == 0 {
		goto az
	}
aA:
	H = G
	aa = X
	ab = Y
	ac = Z
c:
	e6 = m.G1
	if e6 == 0 {
		goto aB
	}
	aM = H
	aN = aa
	aO = ab
	aP = ac
aC:
	e9 = m.G1
	if e9 == 0 {
		goto aD
	}
	as = b
aE:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 7) != 0 {
		goto aF
	}
aG:
	fd = m.G1
	if fd == 0 {
		goto aH
	}
	aQ = as
	at = aM
	aR = aN
	aS = aO
	aT = aP
i:
	fe = m.G1
	if fe == 0 {
		goto aI
	}
aJ:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 8) != 0 {
		goto aK
	}
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	m.StepsLeft = c
	return
r:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 32
	bZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = b0
	e = b7
	aU = b1
	aV = b2
	d = b3
	aW = b4
	f = b5
	I = b6
	goto s
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = s
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 32
	m.StepsLeft = c
	return
t:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	g = ce
	goto u
v:
	cg = m.G0
	aX = cg - 16
	m.G0 = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aY
	ad = base.B2i32(aY&542720 == 0)
	j = aX
	goto w
x:
	if ad != 0 {
		K = i
		bh = ad
		goto J
	}
	ae = base.B2i32(b == 0)
	goto y
z:
	if ae != 0 {
		y = i
		z = ae
		goto f
	}
	aZ = b & 3
	if aZ != 0 {
		y = i
		z = aZ
		goto f
	}
	a0 = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		y = i
		z = a0
		goto f
	}
	a1 = i & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	au = a1
	av = a0
	goto A
B:
	m.StepsLeft = c - 1
	Fn3999(m, b)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = b
		n = au
		o = av
		p = d
		q = f
		r = I
		s = 0
		goto a
	}
	goto C
D:
	cm = m.G1
	if cm == 2 {
		goto aN
	}
	J = b
aO:
	ct = m.G1
	if ct == 2 {
		goto aP
	}
	a3 = 0
aQ:
	cA = m.G1
	if cA == 0 {
		goto aR
	}
	aw = J
aS:
	cD = m.G1
	a4 = 0
	if base.B2i32(cD == a4)|base.B2i32(a3 == a4) != 0 {
		goto aT
	}
aU:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
d:
	a7 = 1
	cQ = m.G1
	if cQ == a7 {
		l = b
		n = y
		o = z
		p = d
		q = f
		r = I
		s = a7
		goto a
	}
	goto E
aN:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto aO
aW:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a5
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a6
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aw
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a6
	goto d
aP:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a3 = cz
	goto aQ
aR:
	if J == 0 {
		goto d
	}
	if J&3 != 0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if cB&8 == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, _consts[57]))
	aw = cC
	goto aS
aT:
	a5 = 0
	m.StepsLeft = c - 1
	Fn3887(m, aw, 16899486, a5)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aW
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a8 = 0
	cS = m.G1
	if cS == 2 {
		goto aX
	}
	x = b
aY:
	cZ = m.G1
	if cZ == 2 {
		goto aZ
	}
	ax = a8
a0:
	c6 = m.G1
	if c6 != 0 {
		goto a1
	}
	ay = base.B2i32(x == 0)
a2:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto a3
	}
	if ay != 0 {
		goto g
	}
	if x&3 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a9&2048 != 0 {
		goto g
	}
	ba = base.B2i32(a9&16415 != 16389)
a4:
	if ba != 0 {
		goto a5
	}
	bb = 1
a6:
	az = 0
	c9 = m.G1
	if base.B2i32(c9 == az)|base.B2i32(ax == az) != 0 {
		goto a7
	}
	bc = az
a8:
	if bc != 0 {
		goto a9
	}
ba:
	db = m.G1
	if db == 0 {
		goto j
	}
g:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ax == 1) != 0 {
		goto bb
	}
bc:
	de = m.G1
	if de == 0 {
		goto bd
	}
j:
	dp = m.G1
	if dp == 1 {
		l = b
		n = y
		o = z
		p = d
		q = f
		r = I
		s = 2
		goto a
	}
	goto G
aX:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	x = cY
	goto aY
k:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = be
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bf
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = x
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + bf
	goto j
aZ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ax = c5
	goto a0
a1:
	ay = a8
	goto a2
a3:
	ba = ay
	goto a4
a5:
	bb = c7
	goto a6
a7:
	bc = bb
	goto a8
a9:
	m.StepsLeft = c - 1
	Fn7454(m, x)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		be = 0
		goto k
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn3997(m, x)
	a = m.M
	c = m.StepsLeft
	bd = 1
	dd = m.G1
	if dd == bd {
		be = bd
		goto k
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = dr
	goto I
K:
	af = base.B2i32(uint32(K&532676608) < 12582912)
	ag = 1
	goto L
M:
	if af != 0 {
		k = K
		bq = af
		h = ag
		goto U
	}
	bi = 127
	bj = int32(uint32(K)>>22) & bi
	ah = bj
	ai = base.B2i32(bj != bi)
	goto N
O:
	bk = du
	goto P
Q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bl = ah
bf:
	aj = bl
	goto R
be:
	m.StepsLeft = c - 1
	dw = Fn3462(m, b)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = b
		n = ah
		o = ai
		p = d
		q = f
		r = ag
		s = 3
		goto a
	}
	bl = dw
	goto bf
S:
	bm = 0
	if aj < bm {
		aA = bm
		goto l
	}
	bn = aj & 16777215
	dz = *(*int32)(unsafe.Add(a, _consts[44]))
	if dz <= bn {
		aA = 0
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[45])))
	aA = dA
l:
	dB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = dC
	bp = dB
	goto T
V:
	A = bq
	goto W
X:
	if A != 0 {
		aM = k
		aN = A
		aO = d
		aP = f
		goto aC
	}
	if k&8192 == 0 {
		goto bg
	}
	if k&1073745920 != 0 {
		goto bh
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = dJ
m:
	if e < 0 {
		aQ = b
		at = L
		aR = A
		aS = d
		aT = f
		goto i
	}
	if L < e {
		aQ = b
		at = L
		aR = A
		aS = d
		aT = f
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	bw = bv & 3145728
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bw
	B = bv
	aC = bw
	goto Y
bg:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	if k&31 != 26 {
		goto e
	}
	if k&118810 == 53274 {
		goto e
	}
	if k&131072 != 0 {
		goto bi
	}
	bs = 1610612736
bj:
	aB = bs
bk:
	bt = 66584576
	if aB&bt != bt {
		goto bl
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG+16))))
	bu = dH
bm:
	L = bu - h - 16
	goto m
e:
	dF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aB = dF
	goto bk
bi:
	bs = 1879048193
	goto bj
bl:
	bu = int32(uint32(aB)>>17)&508 + 12
	goto bm
bh:
	dI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = dI
	goto m
Z:
	if e != 0 {
		u = B
		D = aC
		aH = f
		goto ag
	}
	bx = int32(uint32(B)>>22) & 127
	N = bx
	C = base.B2i32(uint32(bx) < 3)
	goto aa
ab:
	by = dL
	goto ac
ad:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 4) != 0 {
		goto bn
	}
	O = B
bo:
	eg = m.G1
	if eg != 0 {
		goto bp
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aD = base.B2i32(bD != 1)
	if bD != 1 {
		aG = O
		al = aD
		goto h
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	bE = eh & 1
	if bE != 0 {
		aG = bE
		al = aD
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = aD
	bG = ei
bq:
	aE = bG
	aF = bF
	goto ae
bn:
	dN = m.G1
	if dN == 2 {
		goto br
	}
	ak = N
bs:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto bt
	}
	bz = 0
bu:
	if base.B2i32(dU == 0)|base.B2i32(bz == 0) != 0 {
		goto bv
	}
	bA = ak
bw:
	d4 = m.G1
	if d4 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ef = m.G1
	if ef == 1 {
		l = b
		n = B
		o = N
		p = d
		q = C
		r = h
		s = 4
		goto a
	}
	O = bC
	goto bo
br:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ak = dT
	goto bs
by:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bB
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ak
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bB
	bC = 0
	goto n
bt:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bz = d1
	goto bu
bv:
	m.StepsLeft = c - 1
	d2 = Fn3484(m, ak)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto by
	}
	bA = d2
	goto bw
bx:
	bC = bA
	goto n
bp:
	bF = N
	bG = O
	goto bq
af:
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	X = al
	Y = d
	Z = C
	G = el&-3145729 | 2097152
	goto b
ah:
	if D == 0 {
		H = u
		aa = D
		ab = d
		ac = aH
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = base.B2i32(e <= bH)
	E = bH
	goto ai
aj:
	if am != 0 {
		U = u
		V = D
		ar = am
		W = E
		goto aw
	}
	P = base.B2i32((int32(uint32(u)>>1)^u)&1048576 == 0)
	goto ak
al:
	if P != 0 {
		ao = u
		T = D
		ap = P
		aq = E
		goto au
	}
	bI = b + 16
	if u&8192 != 0 {
		goto bz
	}
	aI = bI
bA:
	Q = aI + E
	F = e + aI
	goto am
bz:
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	aI = ep
	goto bA
an:
	bJ = 0
	er = m.G1
	if er == 2 {
		goto bB
	}
	an = b
	bL = bJ
bC:
	ey = m.G1
	if ey != 0 {
		goto bD
	}
	aJ = 0
bE:
	ez = m.G1
	eA = m.G1
	if eA == 2 {
		goto bF
	}
	bM = bJ
bG:
	if base.B2i32(ez == 0)|base.B2i32(bM == 0) != 0 {
		goto bH
	}
	aK = an
bI:
	eJ = m.G1
	if eJ == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eV = m.G1
	if eV == 1 {
		l = b
		n = Q
		o = F
		p = P
		q = E
		r = h
		s = 5
		goto a
	}
	R = bP
	goto ao
bK:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = an
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aJ
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	bP = 0
	goto o
bB:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bK)))
	ex = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	an = ew
	bL = ex
	goto bC
bD:
	aJ = bL
	goto bE
bF:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bM = eG
	goto bG
bH:
	m.StepsLeft = c - 1
	eH = Fn3462(m, an)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bK
	}
	aK = eH
	goto bI
bJ:
	if aK < 0 {
		aL = aJ
		goto p
	}
	bN = aK & 16777215
	eK = *(*int32)(unsafe.Add(a, _consts[44]))
	if eK <= bN {
		aL = 0
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[45])))
	aL = eL
p:
	bP = aL
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	eY = Fn7429(m, Q, F, R, S)
	a = m.M
	c = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		l = b
		n = Q
		o = F
		p = S
		q = R
		r = h
		s = 6
		goto a
	}
	bQ = eY
	goto as
at:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = F
	Y = S
	Z = R
	G = e1 | e2&-3145729
	goto b
av:
	if T != 3145728 {
		H = ao
		aa = T
		ab = ap
		ac = aq
		goto c
	}
	X = T
	Y = ap
	Z = aq
	G = ao & -3145729
	goto b
ax:
	bR = U
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	bS = b + 16
	if H&8192 != 0 {
		goto bL
	}
	bT = bS
bM:
	bU = bT + e
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(e8)
	if h < 2 {
		goto q
	}
	if h == 0 {
		goto q
	}
	base.MemoryFill(m, bU, int32(0), h)
q:
	m.G0 = j + 16
	m.StepsLeft = c
	return
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = e7
	goto bM
aD:
	fa = *(*int32)(unsafe.Add(a, _consts[57]))
	as = fa
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn3887(m, as, 16859398, 0)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = as
		n = aM
		o = aN
		p = aO
		q = aP
		r = h
		s = 7
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	goto aJ
aK:
	m.StepsLeft = c - 1
	Fn3907(m, 16892602, j)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		l = aQ
		n = at
		o = aR
		p = aS
		q = aT
		r = h
		s = 8
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, cc, e int32
	var q, aR, aS, aT, aU, S, aV, cd, ce, cf, cg, ch, ci, cj, B, ck int32
	var as, aW, cl, aX, cm, c, C, d, T, U, cn, aY, co, aZ, a0, cp int32
	var cq, cr, cs, ct, a1, cu, cv, V, at, cw, cx, cy, cz, cA, cB, cC int32
	var a2, cD, cE, cF, a3, a4, au, a5, a6, av, cG, a7, cH, cI, a8, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, a9, cR, cS, cT, ba, cU, r, cV, W int32
	var cW, D, s, cX, cY, cZ, c0, c1, c2, t, c3, c4, c5, c6, c7, c8 int32
	var aw, u, X, bb, ax, bc, c9, da, db, dc, dd, de, df, bd, dg, be int32
	var ay, E, dh, az, bf, v, di, Y, bg, dj, bh, bi, aA, dk, bj, dl int32
	var dm, bk, dn, aB, do, bl, dp, dq, dr, ds, dt, du, dv, w, dw, dx int32
	var dy, aC, bm, dz, Z, dA, bn, dB, aD, dC, dD, dE, dF, dG, F, dH int32
	var dI, dJ, dK, dL, j, k, l, G, bo, dM, dN, dO, dP, dQ, dR, dS int32
	var bp, dT, bq, br, x, dU, aa, bs, dV, bt, bu, bv, bw, dW, aE, dX int32
	var bx, by, dY, dZ, d0, bz, aF, aG, d1, bA, d2, bB, ab, d3, d4, d5 int32
	var d6, d7, d8, d9, H, ea, eb, ec, aH, ed, aI, ee, n, ac, aJ, ad int32
	var aK, ef, ae, bC, eg, bD, I, bE, bF, J, eh, bG, K, bH, bI, L int32
	var ei, aL, N, bJ, bK, O, ej, bL, bM, f, g, o, ek, af, aM, el int32
	var bN, bO, bP, bQ, aN, aO, ag, y, z, ah, bR, em, bS, bT, bU, A int32
	var en, aP, ai, aj, aQ, eo, bV, ep, bW, eq, er, es, bX, bY, et, eu int32
	var bZ, ak, P, ev, Q, R, ew, ex, al, am, an, ao, ap, aq, ar, ey int32
	var ez, eA, eB, eC, eD, p, eE, eF, eG int32
	h = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	e = l0
	q = l1
	aR = h
	aS = h
	aT = h
	aU = h
	S = h
	aV = h
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	B = h
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	c = aR
	C = aS
	d = aT
	T = aU
	U = aV
v:
	cn = m.G1
	if C != 0 {
		goto w
	}
	aY = 1
x:
	if aY == 0 {
		n = e
		ac = q
		aJ = C
		ad = T
		aK = S
		goto j
	}
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(B == aZ) != 0 {
		goto y
	}
	r = S
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	D = C
	s = T
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	Z = q
D:
	dA = m.G1
	if Z != 0 {
		goto E
	}
	bn = 1
F:
	if bn == 0 {
		ak = c
		P = D
		goto f
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(B == 2) != 0 {
		goto G
	}
	aI = e
H:
	ee = m.G1
	if ee == 0 {
		goto I
	}
	n = aI
	ac = Z
	aJ = D
	ad = s
	aK = r
j:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	ai = ac
	aj = c
	aQ = aJ
K:
	eo = m.G1
	if aj != 0 {
		goto L
	}
	bV = 1
M:
	if bV != 0 {
		goto N
	}
	bY = ai
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	bZ = aQ
Q:
	ak = aj
	P = bZ
f:
	ev = m.G1
	if ev == 0 {
		goto R
	}
	Q = ak
	R = P
c:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = b5
	q = cc
	aR = b6
	aS = b7
	aT = b8
	aU = b9
	S = cb
	aV = ca
	goto r
d:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ar
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aq
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	B = cj
	goto t
u:
	as = e + 16
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&8192 != 0 {
		goto T
	}
	aX = as
U:
	cm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c = aX
	C = base.B2i32(uint32(aW&532676608) < 12582912)
	d = cm
	T = 1
	U = as
	goto v
T:
	cl = *(*int32)(unsafe.Add(a, uint32(as)))
	aX = cl
	goto U
w:
	aY = cn
	goto x
y:
	a0 = 0
	cp = m.G1
	if cp == 2 {
		goto V
	}
	V = e
	at = a0
W:
	cw = m.G1
	if cw == 2 {
		goto X
	}
	a2 = a0
Y:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = 127
	a4 = int32(uint32(cF)>>22) & a3
	au = a4
	a5 = base.B2i32(a4 != a3)
aa:
	if a5 != 0 {
		goto ab
	}
	a6 = 1
ac:
	av = 0
	cG = m.G1
	if base.B2i32(cG == av)|base.B2i32(a2 == av) != 0 {
		goto ad
	}
	a7 = av
ae:
	if a7 != 0 {
		goto af
	}
	a8 = au
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cU = m.G1
	if cU == 1 {
		al = e
		am = q
		an = c
		ao = C
		ap = T
		aq = S
		ar = 0
		goto d
	}
	r = ba
	goto z
V:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a1)))
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	V = cu
	at = cv
	goto W
ai:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = V
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = au
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ba = 0
	goto k
X:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a2 = cC
	goto Y
Z:
	au = at
	a5 = at
	goto aa
ab:
	a6 = cD
	goto ac
ad:
	a7 = a6
	goto ae
af:
	m.StepsLeft = b - 1
	cH = Fn3462(m, V)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ai
	}
	a8 = cH
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn3469(m, a8)
	a = m.M
	b = m.StepsLeft
	ba = cK
	goto k
A:
	W = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cW = base.B2i32(W < 2)
	if W < 2 {
		n = e
		ac = q
		aJ = cW
		ad = W
		aK = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	D = 0
	s = W
	goto B
C:
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	aw = d
	u = s
	X = c
	bb = h
	ax = r
	bc = h
ak:
	c9 = m.G1
	if c9 == 2 {
		goto al
	}
	bd = h
am:
	dg = m.G1
	if dg == 0 {
		goto an
	}
	ay = aw
	E = bc
ao:
	dh = m.G1
	if dh == 0 {
		goto ap
	}
	az = bb
aq:
	bf = ay
	v = X
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto as
	}
	aA = bf
at:
	dk = m.G1
	bj = 0
	if base.B2i32(dk == bj)|base.B2i32(bd == bj) != 0 {
		goto au
	}
	bk = aA
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
l:
	bl = 0
	dp = m.G1
	if dp == bl {
		aC = bl
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dz = m.G1
	if dz == bm {
		al = e
		am = q
		an = c
		ao = D
		ap = s
		aq = r
		ar = bm
		goto d
	}
	Z = aC
	goto D
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 24
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aw = c4
	u = c5
	X = c3
	bb = c8
	ax = c6
	bc = c7
	goto ak
ax:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = az
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	aC = 0
	goto g
al:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bd = df
	goto am
an:
	be = aw + X
	ay = base.B2i32(uint32(be) < uint32(u+X))
	E = be
	goto ao
ap:
	if ay != 0 {
		goto l
	}
	az = u + 1
	goto aq
as:
	Y = v
	bg = az
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dj != 0 {
		goto az
	}
	bh = 1
	bi = bg - bh
	if 2 <= bi {
		Y = Y + bh
		bg = bi
		goto ay
	}
	aC = v
	goto g
az:
	aA = Y
	goto at
au:
	m.StepsLeft = b - 1
	dl = Fn3502(m, v, E, ax)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto ax
	}
	bk = dl
	goto av
aw:
	aB = bk + v
	do = base.B2i32(uint32(u+aB) <= uint32(E))
	if uint32(u+aB) <= uint32(E) {
		bf = do
		v = aB
		goto ar
	}
	goto l
E:
	bn = dA
	goto F
G:
	aD = 0
	dC = m.G1
	if dC == 2 {
		goto aA
	}
	j = c
	k = e
	l = s
	G = d
	bo = aD
aB:
	dM = m.G1
	if dM == 2 {
		goto aC
	}
	bp = aD
aD:
	dT = m.G1
	if dT == 0 {
		goto aE
	}
	br = aD
	x = bo
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	aE = j
aH:
	dX = m.G1
	bx = 0
	if base.B2i32(dX == bx)|base.B2i32(bp == bx) != 0 {
		goto aI
	}
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	bz = x
aL:
	aF = aE
	aG = bz
m:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	bB = aF
aN:
	ab = bB
h:
	d3 = m.G1
	if d3 == 0 {
		aH = ab
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		al = e
		am = Z
		an = c
		ao = D
		ap = s
		aq = r
		ar = 2
		goto d
	}
	aI = aH
	goto H
aA:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	j = dI
	k = dH
	l = dK
	G = dJ
	bo = dL
	goto aB
aO:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = by
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = x
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	aH = 0
	goto i
aC:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bp = dS
	goto aD
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = base.B2i32(bq&8192 == 0)
	x = bq
	goto aF
aG:
	if br != 0 {
		goto e
	}
	if k == 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	if x&1073745920 == 0 {
		goto e
	}
	if l <= 0 {
		aF = j
		aG = x
		goto m
	}
	aa = j + G
	bs = l + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dV != 0 {
		goto aQ
	}
	bt = 1
	bu = aa + bt
	bv = bs - bt
	if 2 <= bv {
		aa = bu
		bs = bv
		goto aP
	}
	aF = bu
	aG = x
	goto m
aQ:
	aE = aa
	goto aH
e:
	bw = j + G
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dW)
	if l < 2 {
		ab = j
		goto h
	}
	if l == 0 {
		ab = j
		goto h
	}
	base.MemoryFill(m, bw, int32(0), l)
	aH = j
	goto i
aI:
	by = 0
	m.StepsLeft = b - 1
	Fn7411(m, k, G, by, l)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aO
	}
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = d0
	goto aL
aM:
	bA = k + 16
	if aG&8192 == 0 {
		ab = bA
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d2
	goto aN
I:
	m.StepsLeft = b
	return aI
J:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if c == ae {
		ak = c
		P = ae
		goto f
	}
	bC = 0
	if c&3 == bC {
		goto n
	}
	if d == 0 {
		goto n
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eg == 0 {
		goto aR
	}
	bD = 1
	I = d - bD
	bE = 0
	bF = base.B2i32(I != bE)
	J = c + bD
	if J&3 == bE {
		f = J
		g = I
		o = bF
		goto a
	}
	if I == 0 {
		f = J
		g = I
		o = bF
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eh == 0 {
		y = J
		z = I
		goto b
	}
	bG = 2
	K = d - bG
	bH = 0
	bI = base.B2i32(K != bH)
	L = c + bG
	if L&3 == bH {
		f = L
		g = K
		o = bI
		goto a
	}
	if K == 0 {
		f = L
		g = K
		o = bI
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ei == 0 {
		y = L
		z = K
		goto b
	}
	aL = 3
	N = d - aL
	bJ = 0
	bK = base.B2i32(N != bJ)
	O = c + aL
	if O&aL == bJ {
		f = O
		g = N
		o = bK
		goto a
	}
	if N == 0 {
		f = O
		g = N
		o = bK
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ej == 0 {
		y = O
		z = N
		goto b
	}
	bL = 4
	bM = d - bL
	f = c + bL
	g = bM
	o = base.B2i32(bM != 0)
a:
	if o == 0 {
		goto o
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ek == 0 {
		aO = f
		ag = g
		goto p
	}
	if uint32(g) < 4 {
		aO = f
		ag = g
		goto p
	}
	af = f
	aM = g
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	bN = el ^ 0
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		y = af
		z = aM
		goto b
	}
	bP = 4
	bQ = af + bP
	aN = aM - bP
	if 3 < uint32(aN) {
		af = bQ
		aM = aN
		goto aS
	}
	aO = bQ
	ag = aN
p:
	if ag == 0 {
		goto o
	}
	y = aO
	z = ag
b:
	ah = y
	bR = z
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 0 == em {
		goto aU
	}
	bS = 1
	bT = bR - bS
	if bT != 0 {
		ah = ah + bS
		bR = bT
		goto aT
	}
o:
	bU = 0
aV:
	if bU != 0 {
		ak = c
		P = ae
		goto f
	}
	A = c + d
	en = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if en == 0 {
		goto aW
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP&8192 == 0 {
		Q = c
		R = A
		goto c
	}
	if n == 0 {
		Q = c
		R = A
		goto c
	}
	if n&3 != 0 {
		Q = c
		R = A
		goto c
	}
	if aP&1073745920 == 0 {
		Q = c
		R = A
		goto c
	}
	ai = aP
	aj = base.B2i32(ad <= 0)
	aQ = A
	goto K
n:
	f = c
	g = d
	o = base.B2i32(d != bC)
	goto a
aR:
	y = c
	z = d
	goto b
aU:
	bU = ah
	goto aV
aW:
	m.StepsLeft = b
	return c
L:
	bV = eo
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(B == 3) != 0 {
		goto aX
	}
aY:
	er = m.G1
	if er != 0 {
		goto aZ
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = es
a0:
	bY = bX
	goto O
aX:
	bW = 1
	m.StepsLeft = b - 1
	Fn7411(m, n, d, 0, bW)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == bW {
		al = n
		am = ai
		an = aj
		ao = aQ
		ap = ad
		aq = aK
		ar = 3
		goto d
	}
	goto aY
aZ:
	bX = ai
	goto a0
P:
	if bY&8192 != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(U)))
		bZ = eu
		goto Q
	}
	m.StepsLeft = b
	return U
R:
	m.StepsLeft = b
	return P
S:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ex)
	m.StepsLeft = b
	return Q
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bo, bp, bq, br, bs, s, bt, bu, bv, bw, bx, by, bz, bA, I int32
	var p, q, aK, y, n, aL, o, bB, bC, bD, bE, bF, bG, bH, e, bI int32
	var bJ, aM, J, z, bK, aN, r, ah, bL, aO, aP, bM, bN, bO, K, L int32
	var bP, aQ, bQ, bR, ai, N, bS, aj, bT, bU, bV, aR, bW, aS, O, bX int32
	var aT, P, ak, bY, bZ, b0, b1, aU, al, b2, b3, am, b4, b5, aV, ax int32
	var ay, b6, b7, an, az, aA, b8, b9, ca, aW, aX, aB, cb, cc, aY, c int32
	var d, aC, cd, ce, aZ, aD, a0, a1, a2, t, A, cf, cg, a3, ch, ci int32
	var cj, a4, ck, cl, u, cm, a5, aE, cn, co, cp, ao, cq, a6, a7, cr int32
	var aF, a8, a9, ap, Q, aq, R, cs, ba, ct, cu, cv, bb, ar, cw, bc int32
	var bd, cx, cy, aG, cz, as, at, cA, cB, cC, be, F, S, T, U, cD int32
	var cE, cF, V, cG, cH, cI, B, aH, aI, au, v, cJ, W, w, cK, cL int32
	var cM, C, cN, cO, cP, av, cQ, cR, cS, cT, X, Y, cU, cV, cW, D int32
	var G, Z, aa, ab, cX, cY, bf, cZ, c0, c1, bg, aw, c2, bh, c3, H int32
	var ac, ad, ae, af, ag, c4, bi, bj, bk, bl, bm, bn, c5, c6, aJ, c7 int32
	var c8, c9, f, g, h, i, j, k, l, da, db, dc, dd, de, df, x int32
	var dg, dh, di int32
	E = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	I = l0
	p = l1
	q = l2
	aK = E
	y = E
	n = E
	aL = E
	o = E
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	e = E
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	J = aK
	z = aL
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	r = I
	ah = J
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	K = ah
	L = y
q:
	bP = m.G1
	aQ = 0
	if base.B2i32(bP == aQ)|base.B2i32(e == aQ) != 0 {
		goto r
	}
s:
	bR = m.G1
	if bR == 0 {
		aV = r
		ax = K
		ay = L
		goto t
	}
	ai = K
	N = L
c:
	bS = m.G1
	if bS != 0 {
		goto u
	}
	aj = base.B2i32(r&1 == 0)
v:
	bT = m.G1
	if aj|bT != 0 {
		goto w
	}
	O = r >> 1
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = aj
	ak = N
z:
	bY = m.G1
	if bY|ak == 0 {
		al = P >> 1
		goto A
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	aU = P
C:
	al = aU
A:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	am = ak
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	aV = O
	ax = al
	ay = am
t:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	an = aV
	az = ax
	aA = ay
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	aW = an
	aX = az
	aB = aA
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	c = aW
	d = p
	aC = aX
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	t = aC
	A = aB
Q:
	cf = m.G1
	if cf == 0 {
		goto R
	}
S:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
U:
	ci = m.G1
	if ci == 0 {
		H = c
		ac = d
		ad = t
		ae = A
		af = n
		ag = o
		goto b
	}
V:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	u = t
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	aE = A
Z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	ao = aE
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	ap = u
	Q = ao
	aq = n
	R = o
ad:
	cs = m.G1
	if aq != 0 {
		goto ae
	}
	ba = 1
af:
	if ba != 0 {
		goto ag
	}
	ar = ap
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	as = ar
	at = aq
aj:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
	be = as
al:
	F = be
	S = Q
	T = at
	U = R
am:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
	V = d
ao:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 11) != 0 {
		goto ap
	}
aq:
	cI = m.G1
	if cI == 0 {
		H = c
		ac = V
		ad = F
		ae = S
		af = T
		ag = U
		goto b
	}
	B = V
	aH = F
	aI = S
	au = T
	v = U
d:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	W = aH
	w = aI
as:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	C = au
au:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 13) != 0 {
		goto av
	}
	av = W
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
	X = B
	Y = av
ay:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 14) != 0 {
		goto az
	}
aA:
	cW = m.G1
	if cW == 0 {
		H = c
		ac = X
		ad = Y
		ae = w
		af = C
		ag = v
		goto b
	}
	D = X
	G = Y
	Z = w
	aa = C
	ab = v
e:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aB
	}
	bf = base.B2i32(D&1 == 0)
aC:
	if cX|bf != 0 {
		goto aD
	}
	aw = D >> 1
aE:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 16) != 0 {
		goto aF
	}
aG:
	H = c
	ac = aw
	ad = G
	ae = Z
	af = aa
	ag = ab
b:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	bi = H
	bj = ac
	bk = ad
	bl = ae
	bm = af
	bn = ag
aI:
	c5 = m.G1
	if c5 == 0 {
		goto aJ
	}
	aJ = bi
aK:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 17) != 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	by = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	I = bt
	p = bA
	q = bu
	aK = bv
	y = bw
	n = bx
	aL = by
	o = bz
	goto i
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = l
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 32
	m.StepsLeft = b
	return 0
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto k
l:
	bJ = m.G0
	aM = bJ - 16
	m.G0 = aM
	J = I - 2
	z = aM
	goto m
n:
	switch J {
	case 0:
		aW = I
		aX = J
		aB = y
		goto M
	case 1:
	default:
		an = I
		az = J
		aA = y
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aN
	ah = base.B2i32(aN == 0)
	goto o
p:
	if ah != 0 {
		ai = ah
		N = y
		goto c
	}
	aO = r & 3
	if aO != 0 {
		ai = aO
		N = y
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = base.B2i32(aP&31 != 6)
	if aP&31 != 6 {
		ai = bM
		N = y
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	K = bO
	L = bN
	goto q
r:
	m.StepsLeft = b - 1
	Fn7710(m, q, r, K, L)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = r
		g = p
		h = K
		i = L
		j = n
		k = o
		l = 0
		goto a
	}
	goto s
u:
	aj = ai
	goto v
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 1) != 0 {
		goto aO
	}
	aS = r
aP:
	O = aS
	goto x
aO:
	m.StepsLeft = b - 1
	bV = Fn5792(m, r)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bW = m.G1
	if bW == aR {
		f = r
		g = p
		h = aj
		i = N
		j = n
		k = o
		l = aR
		goto a
	}
	aS = bV
	goto aP
y:
	aT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	P = aT
	ak = base.B2i32(aT&1 == 0)
	goto z
B:
	m.StepsLeft = b - 1
	b0 = Fn5792(m, P)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = O
		g = p
		h = P
		i = ak
		j = n
		k = o
		l = 2
		goto a
	}
	aU = b0
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	am = b3
	goto E
F:
	m.StepsLeft = b - 1
	Fn7542(m, q, O, al, am)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		f = O
		g = p
		h = al
		i = am
		j = n
		k = o
		l = 3
		goto a
	}
	goto G
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	H = b7
	ac = p
	ad = ax
	ae = ay
	af = n
	ag = o
	goto b
J:
	m.StepsLeft = b - 1
	Fn8492(m, an, 2, 3)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		f = an
		g = p
		h = az
		i = aA
		j = n
		k = o
		l = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	c = cc
	d = aY
	aC = base.B2i32(aY == 0)
	goto O
P:
	if aC != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = aB
	a2 = ce & 31
aQ:
	t = a2 - 5
	A = a1
	goto Q
f:
	aZ = base.I32_rotl(d, int32(31))
	aD = base.B2i32(5 < uint32(aZ))
	if aD == 0 {
		goto aR
	}
aS:
	a1 = aD
	a2 = d&1 | 20
	goto aQ
aR:
	a0 = int32(1) << (uint(aZ) % 32) & 43
	if a0 != 0 {
		B = d
		aH = a0
		aI = aD
		au = n
		v = o
		goto d
	}
	goto aS
R:
	switch t {
	case 0:
		goto V
	case 1:
	default:
		B = d
		aH = t
		aI = A
		au = n
		v = o
		goto d
	case 16:
		D = d
		G = t
		Z = A
		aa = n
		ab = o
		goto e
	}
	goto S
T:
	a3 = 1
	m.StepsLeft = b - 1
	Fn7710(m, q, d, a3, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == a3 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 5
		goto a
	}
	goto U
W:
	a4 = 0
	m.StepsLeft = b - 1
	ck = Fn7548(m, q, d, a4, a4)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 6
		goto a
	}
	u = ck
	goto X
Y:
	a5 = base.B2i32(u < 0)
	if u < 0 {
		bi = c
		bj = d
		bk = u
		bl = a5
		bm = n
		bn = o
		goto aI
	}
	aE = a5
	goto Z
aa:
	m.StepsLeft = b - 1
	co = Fn7492(m, q)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = c
		g = d
		h = u
		i = aE
		j = n
		k = o
		l = 7
		goto a
	}
	ao = co
	goto ab
ac:
	if ao != 0 {
		F = u
		S = ao
		T = n
		U = o
		goto am
	}
	a6 = q + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a7&8192 != 0 {
		goto aT
	}
	aF = a6
aU:
	a8 = 127
	a9 = int32(uint32(a7)>>22) & a8
	ap = a9
	Q = aF
	aq = base.B2i32(a9 != a8)
	R = u + aF
	goto ad
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(a6)))
	aF = cr
	goto aU
ae:
	ba = cs
	goto af
ag:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	bb = ap
aW:
	ar = bb
	goto ah
aV:
	m.StepsLeft = b - 1
	cu = Fn3462(m, q)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = d
		h = ap
		i = Q
		j = aq
		k = R
		l = 8
		goto a
	}
	bb = cu
	goto aW
ai:
	bc = 0
	if ar < bc {
		aG = bc
		goto g
	}
	bd = ar & 16777215
	cx = *(*int32)(unsafe.Add(a, _consts[44]))
	if cx <= bd {
		aG = 0
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[45])))
	aG = cy
g:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	as = aG
	at = cz & 3145728
	goto aj
ak:
	m.StepsLeft = b - 1
	cB = Fn7490(m, Q, R, as, at)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		f = c
		g = d
		h = as
		i = Q
		j = at
		k = R
		l = 9
		goto a
	}
	be = cB
	goto al
an:
	m.StepsLeft = b - 1
	cE = Fn7491(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		f = c
		g = d
		h = F
		i = S
		j = T
		k = U
		l = 10
		goto a
	}
	V = cE
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7542(m, q, F, V, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = V
		h = F
		i = S
		j = T
		k = U
		l = 11
		goto a
	}
	goto aq
ar:
	W = z + 12
	w = z + 8
	goto as
at:
	m.StepsLeft = b - 1
	cL = Fn7491(m, q, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = c
		g = B
		h = W
		i = w
		j = au
		k = v
		l = 12
		goto a
	}
	C = cL
	goto au
av:
	m.StepsLeft = b - 1
	cO = Fn6710(m, B, W, w, C, 2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = B
		h = W
		i = w
		j = C
		k = v
		l = 13
		goto a
	}
	av = cO
	goto aw
ax:
	cR = base.B2i32(av == 0)
	if av == 0 {
		D = B
		G = cR
		Z = w
		aa = C
		ab = v
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	X = cT
	Y = cS
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7542(m, q, X, Y, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		f = c
		g = X
		h = Y
		i = w
		j = C
		k = v
		l = 14
		goto a
	}
	goto aA
aB:
	bf = G
	goto aC
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 15) != 0 {
		goto aX
	}
	bg = D
aY:
	aw = bg
	goto aE
aX:
	m.StepsLeft = b - 1
	c0 = Fn5792(m, D)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = c
		g = D
		h = G
		i = Z
		j = aa
		k = ab
		l = 15
		goto a
	}
	bg = c0
	goto aY
aF:
	bh = 1
	m.StepsLeft = b - 1
	Fn7542(m, q, aw, bh, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == bh {
		f = c
		g = aw
		h = G
		i = Z
		j = aa
		k = ab
		l = 16
		goto a
	}
	goto aG
aH:
	m.G0 = z + 16
	m.StepsLeft = b
	return H
aJ:
	c6 = *(*int32)(unsafe.Add(a, _consts[74]))
	aJ = c6
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3887(m, aJ, 16900561, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = aJ
		g = bj
		h = bk
		i = bl
		j = bm
		k = bn
		l = 17
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, c, X, bc, U, Y, A, bd, B, aH, C, D, E, cB int32
	var cC, cD, cE, cF, cG, cH, e, cI, be, aI, aJ, G, cJ, bf, bg, cK int32
	var cL, cM, cN, cO, bh, cP, cQ, Z, bi, cR, aK, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, bj, c0, c1, aL, c2, bk, c3, c4, aM, c5, c6, c7, c8 int32
	var c9, da, bl, db, dc, dd, bm, de, x, df, bn, H, aa, dg, bo, ab int32
	var bp, aN, aO, aP, aQ, dh, di, bq, dj, ac, dk, dl, br, y, aR, K int32
	var dm, ad, dn, bs, bt, ae, af, do, bu, dp, dq, dr, bv, ag, ds, bw int32
	var bx, by, dt, du, aS, dv, dw, dx, bz, ah, ai, aj, dy, dz, dA, aT int32
	var dB, dC, bA, bB, L, N, V, dD, ak, dE, bC, dF, dG, bD, dH, O int32
	var dI, bE, dJ, dK, dL, dM, dN, bF, dO, dP, al, bG, dQ, aU, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bH, dZ, d0, aV, d1, bI, d2, d3, aW, d4 int32
	var d5, d6, d7, d8, d9, bJ, ea, eb, ec, bK, ed, P, ee, bL, ef, bM int32
	var bN, bO, W, Q, R, eg, eh, am, ei, ej, ek, bP, f, bQ, bR, I int32
	var el, bS, bT, aX, g, j, em, bU, bV, aY, aZ, en, eo, a0, a1, ep int32
	var bW, a2, a3, bX, eq, er, bY, a4, bZ, b0, an, ao, z, F, S, J int32
	var es, b1, b2, ap, aq, et, b3, eu, ev, ew, b4, ar, ex, b5, b6, ey int32
	var ez, a5, eA, eB, b7, eC, as, at, au, eD, eE, eF, a6, eG, eH, a7 int32
	var av, aw, eI, a8, eJ, b8, ax, ay, eK, b9, ca, az, aA, eL, cb, eM int32
	var eN, eO, cc, aB, eP, cd, ce, eQ, eR, a9, eS, eT, cf, eU, aC, aD int32
	var aE, eV, eW, eX, ba, eY, eZ, bb, cg, ch, e0, aF, aG, e1, e2, e3 int32
	var ci, e4, e5, cj, T, e6, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	i = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	c = l0
	X = l1
	bc = i
	U = i
	Y = i
	A = i
	bd = i
	B = i
	aH = i
	C = i
	D = i
	E = i
m:
	cB = m.G1
	if cB == 2 {
		goto n
	}
	e = i
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	aJ = bc
	G = bd
q:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(e == bf) != 0 {
		goto r
	}
	x = aH
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	H = X
	aa = aJ
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = aa
	aQ = U
w:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	ac = H
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	br = aQ
A:
	y = ac
	aR = aP
	K = br
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	ad = K & 3145728
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	ae = aR
	af = ad
F:
	do = m.G1
	if ae != 0 {
		goto G
	}
	bu = 1
H:
	if bu != 0 {
		goto I
	}
	ag = af
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ah = ae
	ai = K
	aj = ag
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	aT = aj
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	bB = ah
P:
	L = bB
	N = ai
	V = aT
Q:
	dD = m.G1
	if dD != 0 {
		goto R
	}
	ak = base.B2i32(V != 3145728)
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	O = ak
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	P = N
W:
	ee = m.G1
	if ee == 0 {
		goto X
	}
	bO = L
Y:
	W = O
	Q = bO
	R = P
c:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	am = W
aa:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bP = x
ac:
	f = am
	bQ = Q
	bR = R
	I = bP
ad:
	el = m.G1
	if el == 0 {
		goto ae
	}
	aX = bQ
	g = bR
	j = V
af:
	em = m.G1
	if em == 0 {
		goto ag
	}
	an = aX
	ao = A
	z = B
	F = C
	S = D
	J = E
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ap = an
	aq = ao
aj:
	et = m.G1
	if aq != 0 {
		goto ak
	}
	b3 = 1
al:
	if b3 != 0 {
		goto am
	}
	ar = ap
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	as = ar
	at = aq
	au = S
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	a6 = as
ar:
	eG = m.G1
	if eG == 0 {
		goto as
	}
at:
	a7 = a6
	av = at
	aw = au
au:
	eI = m.G1
	if eI != 0 {
		goto av
	}
	a8 = base.B2i32(a7 != 3145728)
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
	ax = a8
	ay = a7
ay:
	eK = m.G1
	if eK == 0 {
		goto az
	}
	az = ax
	aA = ay
aA:
	eL = m.G1
	if aA != 0 {
		goto aB
	}
	cb = 1
aC:
	if cb != 0 {
		goto aD
	}
	aB = az
aE:
	eP = m.G1
	if eP == 0 {
		goto aF
	}
	aC = aB
	aD = aA
	aE = F
aG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	ba = aC
aI:
	eY = m.G1
	if eY == 0 {
		goto aJ
	}
aK:
	bb = ba
	cg = aD
	ch = aE
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = c
	aG = bb
aN:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	ci = aF
aP:
	e4 = m.G1
	if base.B2i32(e4 == 0)&base.B2i32(ci != aG) != 0 {
		T = g
		goto b
	}
aQ:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	cj = j
aS:
	T = cj
b:
	e6 = m.G1
	if e6 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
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
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	X = cA
	bc = cq
	U = cr
	Y = cs
	A = ct
	bd = cu
	B = cv
	aH = cw
	C = cx
	D = cy
	E = cz
	goto m
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = w
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = v
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 48
	m.StepsLeft = b
	return 0
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto o
p:
	be = m.G0
	aI = be - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = X
	aJ = be
	G = aI
	goto q
r:
	bg = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	Z = c
	bi = bg
aV:
	cR = m.G1
	if cR != 0 {
		goto aW
	}
	aK = 0
aX:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aY
	}
	bj = bg
aZ:
	if base.B2i32(cS == 0)|base.B2i32(bj == 0) != 0 {
		goto a0
	}
	aL = Z
a1:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = m.G1
	if de == 1 {
		k = c
		l = X
		n = aJ
		o = U
		p = Y
		q = A
		r = B
		s = aH
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	x = bm
	goto s
a3:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aK
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bm = 0
	goto d
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Z = cP
	bi = cQ
	goto aV
aW:
	aK = bi
	goto aX
aY:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bj = cZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	c0 = Fn3462(m, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	aL = c0
	goto a1
a2:
	if aL < 0 {
		aM = aK
		goto e
	}
	bk = aL & 16777215
	c3 = *(*int32)(unsafe.Add(a, _consts[44]))
	if c3 <= bk {
		aM = 0
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[45])))
	aM = c4
e:
	bm = aM
	goto d
t:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bn
	aa = base.B2i32(bn == 0)
	goto u
v:
	if aa != 0 {
		aN = aa
		aO = U
		goto f
	}
	bo = H & 3
	if bo != 0 {
		aN = bo
		aO = U
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		y = H
		aR = bp
		K = ab
		goto B
	}
	aN = bp
	aO = ab
f:
	aP = aN
	aQ = aO
	goto w
x:
	m.StepsLeft = b - 1
	di = Fn5985(m, H, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dj = m.G1
	if dj == bq {
		k = c
		l = H
		n = aP
		o = aQ
		p = Y
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = bq
		goto a
	}
	ac = di
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = dl
	goto A
C:
	ad = Y
	goto D
E:
	if ad != 0 {
		L = aR
		N = K
		V = ad
		goto Q
	}
	bs = 127
	bt = int32(uint32(K)>>22) & bs
	ae = base.B2i32(bt != bs)
	af = bt
	goto F
G:
	bu = do
	goto H
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto a4
	}
	bv = af
a5:
	ag = bv
	goto J
a4:
	m.StepsLeft = b - 1
	dq = Fn3462(m, y)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = c
		l = y
		n = ae
		o = K
		p = af
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	bv = dq
	goto a5
K:
	bw = y + 16
	bx = 0
	if ag < bx {
		aS = bx
		goto g
	}
	by = ag & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[44]))
	if dt <= by {
		aS = 0
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[45])))
	aS = du
g:
	dv = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dw&32 != 0 {
		goto a6
	}
	bz = bw
a7:
	ah = dv
	ai = bz
	aj = aS
	goto L
a6:
	dx = *(*int32)(unsafe.Add(a, uint32(bw)))
	bz = dx
	goto a7
M:
	m.StepsLeft = b - 1
	dz = Fn7430(m, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = y
		n = ah
		o = ai
		p = aj
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	aT = dz
	goto N
O:
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	bA = aT | dC&-3145729
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	bB = bA
	goto P
R:
	ak = y
	goto S
T:
	if ak != 0 {
		W = ak
		Q = L
		R = N
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dF = base.B2i32(bC != 1)
	if bC != 1 {
		W = dF
		Q = L
		R = N
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	bD = dG & 1
	if bD != 0 {
		W = bD
		Q = L
		R = N
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	O = dH
	goto U
V:
	bE = 0
	dJ = m.G1
	if dJ == 2 {
		goto a8
	}
	al = O
	bG = bE
a9:
	dQ = m.G1
	if dQ != 0 {
		goto ba
	}
	aU = 0
bb:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto bc
	}
	bH = bE
bd:
	if base.B2i32(dR == 0)|base.B2i32(bH == 0) != 0 {
		goto be
	}
	aV = al
bf:
	d1 = m.G1
	if d1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		k = c
		l = O
		n = L
		o = N
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	P = bK
	goto W
bh:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aU
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bK = 0
	goto h
a8:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bF)))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	al = dO
	bG = dP
	goto a9
ba:
	aU = bG
	goto bb
bc:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bH = dY
	goto bd
be:
	m.StepsLeft = b - 1
	dZ = Fn3462(m, al)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto bh
	}
	aV = dZ
	goto bf
bg:
	if aV < 0 {
		aW = aU
		goto i
	}
	bI = aV & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if d2 <= bI {
		aW = 0
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[45])))
	aW = d3
i:
	bK = aW
	goto h
X:
	bL = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ef = base.B2i32(bL != 1)
	if bL != 1 {
		W = O
		Q = ef
		R = P
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	bN = base.B2i32(bM&1 == 0)
	if bM&1 == 0 {
		f = O
		bQ = bN
		bR = P
		I = x
		goto ad
	}
	bO = bN
	goto Y
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = eh
	goto aa
ab:
	m.StepsLeft = b - 1
	ej = Fn3496(m, c, am)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = am
		n = Q
		o = R
		p = V
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	bP = ej
	goto ac
ae:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aX = base.B2i32(bT <= bS)
	g = bS
	j = bT
	goto af
ag:
	if aX != 0 {
		T = g
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bU < j {
		T = g
		goto b
	}
	bV = 16
	aY = c + bV
	aZ = f + bV
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if en&32 != 0 {
		goto bi
	}
	a0 = aY
bj:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1&8192 != 0 {
		goto bk
	}
	bW = aZ
bl:
	if j != 0 {
		goto bm
	}
bn:
	b0 = 0
bo:
	if b0 != 0 {
		T = g
		goto b
	}
	an = a1 & 3145728
	ao = a1
	z = a0
	F = aY
	S = aZ
	J = bU
	goto ah
bi:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = eo
	goto bj
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bW = ep
	goto bl
bm:
	a2 = a0
	a3 = bW
	bX = j
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bY = eq - er
	if bY != 0 {
		b0 = bY
		goto bo
	}
	a4 = 1
	bZ = bX - a4
	if bZ != 0 {
		a2 = a2 + a4
		a3 = a3 + a4
		bX = bZ
		goto bp
	}
	goto bn
ai:
	if an != 0 {
		a7 = an
		av = ao
		aw = S
		goto au
	}
	b1 = 127
	b2 = int32(uint32(ao)>>22) & b1
	ap = b2
	aq = base.B2i32(b2 != b1)
	goto aj
ak:
	b3 = et
	goto al
am:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b4 = ap
br:
	ar = b4
	goto an
bq:
	m.StepsLeft = b - 1
	ev = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = c
		l = f
		n = ap
		o = g
		p = j
		q = aq
		r = z
		s = I
		t = F
		u = S
		v = J
		w = 6
		goto a
	}
	b4 = ev
	goto br
ao:
	b5 = 0
	if ar < b5 {
		a5 = b5
		goto j
	}
	b6 = ar & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[44]))
	if ey <= b6 {
		a5 = 0
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[45])))
	a5 = ez
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eA&32 != 0 {
		goto bs
	}
	b7 = S
bt:
	eC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	as = a5
	at = eC
	au = b7
	goto ap
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	b7 = eB
	goto bt
aq:
	m.StepsLeft = b - 1
	eE = Fn7430(m, au, at, as)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = c
		l = f
		n = as
		o = g
		p = j
		q = at
		r = z
		s = I
		t = F
		u = au
		v = J
		w = 7
		goto a
	}
	a6 = eE
	goto ar
as:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eH&-3145729 | a6
	goto at
av:
	a8 = f
	goto aw
ax:
	if a8 != 0 {
		goto aQ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b8 & 3145728
	ay = b8
	goto ay
az:
	if ax != 0 {
		bb = ax
		cg = ay
		ch = F
		goto aL
	}
	b9 = 127
	ca = int32(uint32(ay)>>22) & b9
	az = ca
	aA = base.B2i32(ca != b9)
	goto aA
aB:
	cb = eL
	goto aC
aD:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto bu
	}
	cc = az
bv:
	aB = cc
	goto aE
bu:
	m.StepsLeft = b - 1
	eN = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = c
		l = az
		n = aA
		o = g
		p = j
		q = av
		r = z
		s = I
		t = F
		u = aw
		v = J
		w = 8
		goto a
	}
	cc = eN
	goto bv
aF:
	cd = 0
	if aB < cd {
		a9 = cd
		goto k
	}
	ce = aB & 16777215
	eQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if eQ <= ce {
		a9 = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[45])))
	a9 = eR
k:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eS&32 != 0 {
		goto bw
	}
	cf = F
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = a9
	aD = eU
	aE = cf
	goto aG
bw:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = eT
	goto bx
aH:
	m.StepsLeft = b - 1
	eW = Fn7430(m, aE, aD, aC)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = c
		l = aC
		n = aD
		o = g
		p = j
		q = av
		r = z
		s = I
		t = aE
		u = aw
		v = J
		w = 9
		goto a
	}
	ba = eW
	goto aI
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ&-3145729 | ba
	goto aK
aM:
	if bb != 3145728 {
		T = g
		goto b
	}
	aF = z + J
	aG = j + z
	goto aN
aO:
	m.StepsLeft = b - 1
	e2 = Fn6995(m, I, z, aG, aF)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		k = aF
		l = aG
		n = cg
		o = g
		p = j
		q = av
		r = z
		s = I
		t = ch
		u = aw
		v = J
		w = 10
		goto a
	}
	ci = e2
	goto aP
aR:
	cj = g
	goto aS
aT:
	m.G0 = G + 16
	m.StepsLeft = b
	return T
}
func Fn8115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, I, J, aL, bL int32
	var aj, c4, c5, c6, c7, c8, c9, da, f, db, dc, bM, c, dd, bN, K int32
	var de, df, dg, dh, di, L, dj, dk, dl, dm, dn, q, N, O, bO, bP int32
	var do, dp, dq, dr, ds, dt, du, ak, dv, dw, bQ, A, P, dx, dy, bR int32
	var bS, aM, Q, R, dz, al, aN, aO, dA, bT, dB, dC, bU, dD, bV, dE int32
	var am, dF, S, T, U, dG, bW, dH, dI, bX, bY, bZ, dJ, dK, dL, aP int32
	var dM, dN, dO, aQ, aR, aS, aT, dP, dQ, dR, dS, dT, dU, V, dV, dW int32
	var dX, b0, dY, an, dZ, aU, d0, d1, d2, d3, d4, W, d5, d6, d7, d8 int32
	var d9, aV, aW, ao, b1, b2, ea, eb, ec, ed, ee, ef, eg, b3, eh, ei int32
	var aX, b4, ej, ek, el, aY, aZ, em, b5, en, eo, b6, ep, eq, er, es int32
	var et, eu, ev, X, ew, ex, ey, b7, b8, ez, d, eA, ap, b9, eB, eC int32
	var aq, ca, eD, eE, eF, eG, cb, e, ar, Y, eH, eI, eJ, a0, eK, as int32
	var eL, cc, o, a1, eM, eN, eO, cd, eP, t, ce, cf, g, at, eQ, cg int32
	var ch, ci, a2, eR, a3, eS, eT, eU, eV, eW, a4, eX, eY, eZ, au, B int32
	var cj, e0, e1, e2, e3, e4, e5, e6, ck, e7, e8, cl, C, e9, cm, fa int32
	var fb, u, fc, cn, co, fd, fe, a5, cp, av, a6, Z, a7, cq, cr, ff int32
	var a8, fg, cs, a9, fh, fi, fj, fk, fl, fm, ba, fn, fo, fp, ct, fq int32
	var aw, fr, fs, ax, ft, aa, fu, fv, fw, fx, fy, r, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, ab, bb, bc, bd, be, bf, cu, bg, bh, fI, fJ int32
	var fK, fL, fM, fN, fO, bi, fP, fQ, bj, v, fR, cv, fS, fT, bk, fU int32
	var cw, cx, w, cy, bl, bm, bn, fV, fW, bo, bp, bq, ay, br, bs, fX int32
	var fY, cz, fZ, cA, f0, cB, cC, cD, cE, f1, f2, f3, f4, f5, f6, s int32
	var f7, f8, f9, cF, ga, D, gb, cG, gc, cH, bt, cI, ac, gd, E, F int32
	var ge, az, aA, gf, gg, gh, cJ, x, aB, gi, gj, bu, bv, gk, gl, aC int32
	var gm, cK, ad, aD, gn, bw, bx, gp, gq, by, gr, cL, ae, aE, gs, bz int32
	var bA, gt, gu, bB, gv, cM, af, aF, gw, bC, bD, gx, gy, bE, gz, cN int32
	var ag, aG, gA, gB, gC, gD, cO, gE, gF, cP, cQ, gG, gH, bF, gI, gJ int32
	var gK, h, i, j, k, l, gL, gM, gN, gO, gP, gQ, G, gR, gS, gT int32
	var gU, aH, bG, p, aI, aJ, cR, aK, cS, bH, ah, y, gV, gW, bI, bJ int64
	var gX, bK, gY, H, cT, n int64
	ai = 0
	cU = m.G1
	if cU == 2 {
		goto u
	}
	I = l0
	J = l1
	aL = ai
	bL = ai
	aj = ai
	aH = 0
v:
	c4 = m.G1
	if c4 == 2 {
		goto w
	}
	f = ai
x:
	db = m.G1
	if db == 0 {
		goto y
	}
	c = bL
z:
	dd = m.G1
	bN = 0
	if base.B2i32(dd == bN)|base.B2i32(f == bN) != 0 {
		goto A
	}
	an = aL
B:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	d = aj
D:
	eA = m.G1
	if eA == 0 {
		goto E
	}
	e = I
	ar = J
	Y = an
	p = aH
F:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	a0 = ar
H:
	eK = m.G1
	if eK != 0 {
		goto I
	}
	as = base.B2i32(a0 == 0)
J:
	eL = m.G1
	if eL == 0 {
		goto K
	}
	o = as
	a1 = Y
L:
	eM = m.G1
	if eM == 0 {
		goto M
	}
	g = o
	at = a1
N:
	eQ = m.G1
	if eQ == 0 {
		goto O
	}
	a2 = at
P:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	aw = a2
R:
	fr = m.G1
	if fr == 0 {
		goto S
	}
	ax = aw
	aI = p
T:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	D = ax
V:
	gb = m.G1
	if gb == 0 {
		goto W
	}
	ac = D
	ah = aI
c:
	gd = m.G1
	if gd == 0 {
		goto X
	}
Y:
	E = g
	F = ac
	y = ah
b:
	ge = m.G1
	if ge == 0 {
		goto Z
	}
	az = E
	aA = F
aa:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	x = az
	aB = aA
	bJ = y
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	bv = aB
ag:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	aC = bv
d:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	ad = x
	aD = aC
	H = bJ
ak:
	gn = m.G1
	if gn == 0 {
		goto al
	}
	bx = aD
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	by = bx
j:
	gr = m.G1
	if gr == 0 {
		goto ap
	}
	ae = ad
	aE = by
aq:
	gs = m.G1
	if gs == 0 {
		goto ar
	}
	bA = aE
as:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	bB = bA
k:
	gv = m.G1
	if gv == 0 {
		goto av
	}
	af = ae
	aF = bB
aw:
	gw = m.G1
	if gw == 0 {
		goto ax
	}
	bD = aF
ay:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
aA:
	bE = bD
l:
	gz = m.G1
	if gz == 0 {
		goto aB
	}
	ag = af
	aG = bE
aC:
	gA = m.G1
	if gA == 0 {
		goto aD
	}
aE:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
e:
	gD = m.G1
	if gD == 0 {
		goto aG
	}
	cP = ag
	cQ = aG
	cT = H
aH:
	gG = m.G1
	if gG == 0 {
		goto aI
	}
	bF = e
aJ:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 11) != 0 {
		goto aK
	}
aL:
	gK = m.G1
	if gK == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 28
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gU = *(*int64)(unsafe.Add(a, uint32(z)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	I = cZ
	J = c3
	aL = c0
	bL = c1
	aj = c2
	aH = gU
	goto v
a:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = l
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 28
	m.StepsLeft = b
	return 0
w:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	f = da
	goto x
y:
	dc = m.G0
	bM = dc - 80
	m.G0 = bM
	c = bM
	goto z
A:
	K = 0
	de = m.G1
	if de == 2 {
		goto aN
	}
	q = J
	N = K
	O = K
	bO = K
	bP = K
aO:
	do = m.G1
	if do == 2 {
		goto aP
	}
	ak = K
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
	A = bO
	P = bP
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	aM = N
	Q = O
	R = A
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aO = aM
aW:
	dA = m.G1
	bT = 0
	if base.B2i32(dA == bT)|base.B2i32(ak == bT) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	bU = aO
a0:
	dD = m.G1
	if dD == 0 {
		goto a1
	}
	S = bU
	T = Q
	U = R
f:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(ak == 1) != 0 {
		goto a2
	}
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	bX = S
	bY = T
	bZ = U
a5:
	dJ = m.G1
	if dJ == 0 {
		goto a6
	}
	aP = bX
a7:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ak == 2) != 0 {
		goto a8
	}
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dY = m.G1
	if dY == 1 {
		h = I
		i = J
		j = aL
		k = aj
		n = aH
		l = 0
		goto a
	}
	an = b0
	goto B
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+16))
	q = dj
	N = dk
	O = dn
	bO = dl
	bP = dm
	goto aO
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aT
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aR
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	b0 = 0
	goto m
aP:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ak = du
	goto aQ
aR:
	dw = m.G0
	bQ = dw - 16
	m.G0 = bQ
	A = base.B2i32(q == 0)
	P = bQ
	goto aS
aT:
	if A != 0 {
		S = N
		T = O
		U = A
		goto f
	}
	if q&3 != 0 {
		S = N
		T = O
		U = A
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if dy&31 != 12 {
		S = N
		T = O
		U = A
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bS = bR & -2
	aM = bS
	Q = bR
	R = bS
	goto aU
aV:
	al = aM
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 18076992 {
		bU = al
		goto a0
	}
	aN = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aN != 0 {
		al = aN
		goto bb
	}
	aO = aN
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3913(m, R, 18076992)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aQ = aO
		aR = Q
		aS = R
		aT = 0
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bV = q + 20
	if Q&1 == 0 {
		goto bc
	}
	am = bV
bd:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	if dF&14336 == 6144 {
		bX = am
		bY = Q
		bZ = R
		goto a5
	}
	m.G0 = P + 16
	b0 = am
	goto m
bc:
	dE = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = dE
	goto bd
a2:
	m.StepsLeft = b - 1
	Fn3914(m, q, 16875815)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dH = m.G1
	if dH == bW {
		aQ = S
		aR = T
		aS = U
		aT = bW
		goto g
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dK = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	dL = Fn5948(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	aP = dK
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3887(m, aP, 16992442, P)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aQ = aP
		aR = bY
		aS = bZ
		aT = 2
		goto g
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aU = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	aV = I
	aW = 32
	ao = 18076992
	b1 = aU
	b2 = aU
bf:
	ea = m.G1
	if ea == 2 {
		goto bg
	}
	b3 = aU
bh:
	eh = m.G1
	if eh == 0 {
		goto bi
	}
	aY = b1
	aZ = b2
bj:
	em = m.G1
	b5 = 0
	if base.B2i32(em == b5)|base.B2i32(b3 == b5) != 0 {
		goto bk
	}
	b6 = ao
bl:
	ep = m.G1
	if ep == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = 1
	ez = m.G1
	if ez == b8 {
		h = I
		i = J
		j = an
		k = aj
		n = aH
		l = b8
		goto a
	}
	d = b7
	goto D
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 20
	d4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aV = d5
	aW = d6
	ao = d7
	b1 = d9
	b2 = d8
	goto bf
bn:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aY
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	b7 = 0
	goto n
bg:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b3 = eg
	goto bh
bi:
	ei = m.G0
	aX = ei - 16
	m.G0 = aX
	b4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b4
	ej = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+328)))
	aY = el
	aZ = aX
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn4368(m, aY, aV, aW, ao)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bn
	}
	b6 = en
	goto bl
bm:
	m.G0 = aZ + 16
	b7 = b6
	goto n
E:
	ap = d + 20
	b9 = d + 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eB&1 == 0 {
		goto bo
	}
	aq = ap
bp:
	*(*int64)(unsafe.Add(a, uint32(aq))) = 1
	*(*int32)(unsafe.Add(a, uint32(aq+20))) = 2
	ca = aq + 28
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	eE = eD&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(eE)
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eF&1 == 0 {
		goto bq
	}
	cb = ap
br:
	bG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG
	e = cb
	ar = c + 16
	Y = c + 48
	p = bG
	goto F
bo:
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = eC
	goto bp
bq:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	cb = eG
	goto br
G:
	m.StepsLeft = b - 1
	eI = Fn8113(m, ar, Y)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = e
		i = ar
		j = Y
		k = d
		n = p
		l = 2
		goto a
	}
	a0 = eI
	goto H
I:
	as = a0
	goto J
K:
	if as != 0 {
		cP = as
		cQ = Y
		cT = p
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = cc
	a1 = base.B2i32(cc == 0)
	goto L
M:
	if a1 != 0 {
		t = o
		goto h
	}
	if o&3 != 0 {
		t = o
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN&31 != 15 {
		t = o
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cd = base.B2i32(eO == 3)
	if cd == 0 {
		goto bs
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	t = eP
h:
	ce = 0
	cf = base.B2i32(t&1 == ce)
	if cf == ce {
		goto bt
	}
	g = t
	at = base.B2i32(t == 0)
	goto N
bs:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o)
	E = o
	F = cd
	y = p
	goto b
bt:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(t)
	E = t
	F = cf
	y = p
	goto b
O:
	if at != 0 {
		ac = at
		ah = p
		goto c
	}
	cg = g & 2
	if cg != 0 {
		ac = cg
		ah = p
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = base.B2i32(ch&31 != 10)
	if ch&31 != 10 {
		ac = ci
		ah = p
		goto c
	}
	a2 = ci
	goto P
Q:
	a3 = 0
	eS = m.G1
	if eS == 2 {
		goto bu
	}
	au = g
	B = a3
	cj = a3
bv:
	e0 = m.G1
	if e0 == 2 {
		goto bw
	}
	ck = a3
bx:
	e7 = m.G1
	if e7 == 0 {
		goto by
	}
	C = cj
bz:
	e9 = m.G1
	cm = 0
	if base.B2i32(e9 == cm)|base.B2i32(ck == cm) != 0 {
		goto bA
	}
	u = au
bB:
	fc = m.G1
	if fc == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fq = m.G1
	if fq == 1 {
		h = e
		i = g
		j = a2
		k = d
		n = p
		l = 3
		goto a
	}
	aw = ct
	goto R
bu:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	eY = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	au = eX
	B = eZ
	cj = eY
	goto bv
bD:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = au
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = C
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	ct = 0
	goto o
bw:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ck = e6
	goto bx
by:
	e8 = m.G0
	cl = e8 - 16
	m.G0 = cl
	C = cl
	goto bz
bA:
	m.StepsLeft = b - 1
	fa = Fn5989(m, au)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bD
	}
	u = fa
	goto bB
bC:
	if u&1 != 0 {
		goto bE
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if co&16384 == 0 {
		goto bF
	}
	a5 = u + 12
	cp = int32(uint32(co)>>15) & 511
bG:
	av = a5
	a6 = cp<<2 + a5
bH:
	Z = a6
	a7 = av - a6
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(av) {
		goto bJ
	}
	cq = 4
	cr = Z - cq
	ff = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ff == 0 {
		Z = cr
		a7 = a7 + cq
		goto bI
	}
bJ:
	if Z == av {
		goto bK
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	cs = base.I32_clz(fg)
	if B != 0 {
		goto bL
	}
bM:
	a9 = 0 - (a7 + int32(uint32(cs)>>3))
p:
	m.G0 = C + 16
	ct = a9
	goto o
bE:
	cn = u >> 31
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = u>>1 ^ cn - cn
	av = C + 12
	a6 = C + 16
	goto bH
bF:
	fd = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fe = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a5 = fd
	cp = fe
	goto bG
bK:
	a8 = 0
	if B == a8 {
		a9 = a8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	a9 = a8
	goto p
bL:
	*(*int32)(unsafe.Add(a, uint32(B))) = cs & 7
	goto bM
S:
	fs = base.B2i32(8 < uint32(aw))
	if 8 < uint32(aw) {
		ac = fs
		ah = p
		goto c
	}
	ax = c + 72
	aI = 1
	goto T
U:
	aa = 0
	fu = m.G1
	if fu == 2 {
		goto bN
	}
	ab = g
	bb = ax
	bc = 1
	bd = 8
	be = aa
	bf = 64
	cu = aa
	bg = aa
	bh = aa
bO:
	fI = m.G1
	if fI == 2 {
		goto bP
	}
	bi = aa
bQ:
	fP = m.G1
	if fP == 0 {
		goto bR
	}
	v = cu
bS:
	fR = m.G1
	cv = 0
	if base.B2i32(fR == cv)|base.B2i32(bi == cv) != 0 {
		goto bT
	}
	bk = ab
bU:
	fU = m.G1
	if fU == 0 {
		goto bV
	}
	ay = bk
	br = bg
	bs = bh
bW:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bi == 1) != 0 {
		goto bX
	}
	cA = ay
bY:
	f0 = m.G1
	if f0 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ga = m.G1
	if ga == 1 {
		h = e
		i = g
		j = ax
		k = d
		n = aI
		l = 4
		goto a
	}
	D = cF
	goto V
bN:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 36
	fy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(r)))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(r)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(r)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = fz
	bb = fH
	bc = fA
	bd = fB
	be = fC
	bf = fD
	cu = fE
	bg = fF
	bh = fG
	goto bO
r:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cE
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cC
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cD
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 36
	cF = 0
	goto q
bP:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bi = fO
	goto bQ
bR:
	fQ = m.G0
	bj = fQ - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ab
	v = bj
	goto bS
bT:
	m.StepsLeft = b - 1
	fS = Fn5989(m, ab)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cB = ab
		cC = bg
		cD = bh
		cE = 0
		goto r
	}
	bk = fS
	goto bU
bV:
	cw = v + 12
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = bk
	cx = 1
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w&cx != 0 {
		goto b0
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if bm&8192 != 0 {
		goto b1
	}
	bn = -1
b2:
	if bm&16384 == 0 {
		goto b3
	}
	bo = int32(uint32(bm)>>15) & 511
	bp = bn
	bq = w + 12
s:
	ay = bq
	br = bo
	bs = bp
	goto bW
b0:
	cy = 1
	bl = w >> 31
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w>>(uint(cy)%32) ^ bl - bl
	bo = cx
	bp = bl | cy
	bq = v + 8
	goto s
b1:
	bn = 1
	goto b2
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	fW = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bo = fV
	bp = bn
	bq = fW
	goto s
bX:
	m.StepsLeft = b - 1
	fY = Fn3167(m, bs, ay, br, bb, bc, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fZ = m.G1
	if fZ == cz {
		cB = ay
		cC = br
		cD = bs
		cE = cz
		goto r
	}
	cA = fY
	goto bY
bZ:
	m.G0 = v + 16
	cF = cA
	goto q
W:
	switch D + 1 {
	case 0:
		goto b4
	case 1:
		cI = D
		bH = aI
		goto t
	default:
	}
	gc = base.B2i32(D != 1)
	if D != 1 {
		bt = gc
		goto i
	}
	aK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cH = base.B2i32(4611686018427387903 < uint64(aK))
	if 4611686018427387903 < uint64(aK) {
		bt = cH
		goto i
	}
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK<<(uint(cS)%64) | cS
	E = g
	F = cH
	y = aK
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	E = g
	F = cI
	y = bH
	goto b
i:
	cI = bt
	bH = base.I64_extend_i32_u(g)
	goto t
b4:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cG = base.B2i32(4611686018427387904 < uint64(aJ))
	if 4611686018427387904 < uint64(aJ) {
		bt = cG
		goto i
	}
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR - aJ<<(uint(cR)%64)
	E = g
	F = cG
	y = aJ
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g)
	goto Y
Z:
	gV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = gW
	az = c + 32
	aA = c + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn8125(m, az, aA, c)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = e
		i = az
		j = aA
		k = d
		n = y
		l = 5
		goto a
	}
	goto ac
ad:
	bI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	cJ = base.I32_wrap_i64(bI)
	x = cJ
	aB = cJ & 1
	bJ = bI
	goto ae
af:
	if aB != 0 {
		aC = aB
		goto d
	}
	gj = base.B2i32(x == 0)
	if x == 0 {
		aC = gj
		goto d
	}
	bu = x & 2
	if bu != 0 {
		aC = bu
		goto d
	}
	bv = bu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4361(m, d, x)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = e
		i = x
		j = bv
		k = d
		n = bJ
		l = 6
		goto a
	}
	goto ai
aj:
	gX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = gX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	bK = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2
	gY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = gY
	cK = base.I32_wrap_i64(bK)
	ad = cK
	aD = base.B2i32(cK == 0)
	H = bK
	goto ak
al:
	if aD != 0 {
		by = aD
		goto j
	}
	bw = ad & 3
	if bw != 0 {
		by = bw
		goto j
	}
	bx = bw
	goto am
an:
	m.StepsLeft = b - 1
	Fn4361(m, d, ad)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		h = e
		i = ad
		j = bx
		k = d
		n = H
		l = 7
		goto a
	}
	goto ao
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ae = cL
	aE = base.B2i32(cL == 0)
	goto aq
ar:
	if aE != 0 {
		bB = aE
		goto k
	}
	bz = ae & 3
	if bz != 0 {
		bB = bz
		goto k
	}
	bA = bz
	goto as
at:
	m.StepsLeft = b - 1
	Fn4361(m, d, ae)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		h = e
		i = ae
		j = bA
		k = d
		n = H
		l = 8
		goto a
	}
	goto au
av:
	cM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	af = cM
	aF = base.B2i32(cM == 0)
	goto aw
ax:
	if aF != 0 {
		bE = aF
		goto l
	}
	bC = af & 3
	if bC != 0 {
		bE = bC
		goto l
	}
	bD = bC
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4361(m, d, af)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		h = e
		i = af
		j = bD
		k = d
		n = H
		l = 9
		goto a
	}
	goto aA
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ag = cN
	aG = base.B2i32(cN == 0)
	goto aC
aD:
	if aG != 0 {
		goto e
	}
	if ag&3 != 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4361(m, d, ag)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = e
		i = ag
		j = aG
		k = d
		n = H
		l = 10
		goto a
	}
	goto e
aG:
	cO = e + 28
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	gF = gE&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(gF)
	m.G0 = c + 80
	m.StepsLeft = b
	return d
aI:
	gH = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = gH
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3887(m, bF, 16823844, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		h = bF
		i = cP
		j = cQ
		k = d
		n = cT
		l = 11
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b2, b3, b4, b5, b6, g, b7, b8, b9, ca, cb, cc, cd, ce, d int32
	var h, o, al, a0, F, G, H, cf, cg, ch, ci, cj, ck, cl, z, cm int32
	var cn, co, am, an, a1, a2, cp, cq, cr, cs, ao, a3, a4, ct, cu, a5 int32
	var cv, A, cw, cx, a6, ap, cy, cz, cA, cB, cC, a7, cD, cE, a8, a9 int32
	var cF, cG, cH, cI, cJ, cK, cL, ba, cM, cN, bb, cO, I, J, cP, cQ int32
	var bc, K, cR, bd, cS, cT, be, aq, cU, cV, cW, cX, cY, cZ, c0, bf int32
	var c1, c2, c3, bg, c4, i, c5, c6, bh, ar, as, at, c7, c8, bi, c9 int32
	var bj, au, L, da, bk, av, t, c, db, dc, bl, dd, aw, de, bm, p int32
	var bn, df, bo, bp, ax, dg, bq, br, q, j, N, O, P, dh, ay, az int32
	var di, dj, aA, dk, dl, bs, Q, bt, dm, R, bu, bv, aB, dn, bw, S int32
	var T, aC, aD, bx, do, dp, dq, dr, ds, dt, u, du, dv, dw, dx, dy int32
	var dz, by, r, U, aE, aF, aG, dA, dB, dC, dD, dE, dF, dG, V, dH int32
	var dI, W, dJ, dK, bz, aH, dL, dM, dN, dO, dP, bA, dQ, dR, bB, bC int32
	var dS, dT, dU, dV, dW, dX, dY, bD, dZ, d0, bE, d1, X, Y, d2, d3 int32
	var bF, Z, d4, bG, d5, d6, bH, aI, d7, d8, d9, ea, eb, ec, ed, bI int32
	var ee, ef, eg, bJ, eh, k, ei, ej, bK, aJ, aK, aL, ek, el, bL, em int32
	var bM, aa, B, en, eo, ep, bN, bO, eq, ab, er, es, et, eu, ev, v int32
	var ew, ex, ey, ez, eA, eB, aM, l, aN, ac, aO, bP, eC, eD, eE, eF int32
	var eG, eH, eI, aP, eJ, bQ, ad, aQ, eK, bR, eL, aR, bS, eM, aS, aT int32
	var eN, bT, eO, eP, C, e, eQ, w, eR, eS, eT, bU, s, aU, aV, eU int32
	var bV, eV, D, eW, aW, eX, bW, bX, bY, bZ, eY, eZ, e0, e1, e2, e3 int32
	var x, e4, e5, e6, e7, aX, aY, aZ, e8, e9, fa, fb, fc, fd, y, fe int32
	var ff, fg, fh, fi, b0, E, fj, ae, af, ag, ah, ai, aj, ak, fk, fl int32
	var fm, fn, fo, fp, n, fq, fr, fs int32
	var b1, ft int64
	f = 0
	b2 = m.G1
	if b2 == 2 {
		goto y
	}
	d = l0
	h = l1
	o = l2
	al = f
	a0 = f
	F = f
	G = f
	H = f
z:
	cf = m.G1
	if cf == 2 {
		goto A
	}
	z = f
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	A = a0
D:
	cw = m.G1
	if cw|A == 0 {
		au = A
		L = d + 16
		goto l
	}
	cx = m.G1
	a6 = 0
	if base.B2i32(cx == a6)|base.B2i32(z == a6) != 0 {
		goto E
	}
	i = al
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	at = A
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(z == 1) != 0 {
		goto I
	}
	bj = i
J:
	au = at
	L = bj
l:
	da = m.G1
	if da == 0 {
		goto K
	}
	av = L
	t = au
	c = F
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	q = o
	j = av
	N = t
	O = G
	P = H
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	az = N
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(z == 2) != 0 {
		goto Q
	}
R:
	aA = az
m:
	dk = m.G1
	if dk == 0 {
		goto S
	}
	aC = q
	aD = aA
	bx = c
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(z == 3) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi != 0 {
		goto W
	}
	b0 = h
X:
	E = b0
a:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b7
	h = ce
	o = b8
	al = ca
	a0 = b9
	F = cb
	G = cc
	H = cd
	goto z
b:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ak
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aj
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 32
	m.StepsLeft = b
	return 0
A:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	z = cl
	goto B
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if b1 == 0 {
		goto Z
	}
	cs = m.G0
	ao = cs - 16
	m.G0 = ao
	a3 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a3 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a4
	ct = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	a5 = cu
ab:
	ft = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = ao + 16
	if b1 != ft {
		m.StepsLeft = b
		return 10
	}
n:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = base.B2i32(cv&64 == 0)
	goto D
Z:
	cn = *(*int32)(unsafe.Add(a, _consts[63]))
	if cn != 0 {
		goto n
	}
	co = m.G0
	am = 16
	an = co - am
	m.G0 = an
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(a2+am)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	m.G0 = an + am
	if cr == cp {
		goto n
	}
	m.StepsLeft = b
	return 10
aa:
	a5 = a3
	goto ab
E:
	ap = 0
	cy = m.G1
	if cy == 2 {
		goto ac
	}
	a8 = ap
	a9 = ap
ad:
	cF = m.G1
	if cF == 2 {
		goto ae
	}
	ba = ap
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	I = a8
	J = a9
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	K = I
aj:
	cR = m.G1
	bd = 0
	if base.B2i32(cR == bd)|base.B2i32(ba == bd) != 0 {
		goto ak
	}
	be = K
al:
	aq = be
o:
	cU = m.G1
	if cU == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c4 = m.G1
	if c4 == 1 {
		ae = o
		af = al
		ag = A
		ah = F
		ai = G
		aj = H
		ak = 0
		goto b
	}
	i = bg
	goto F
ac:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	cE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cD
	a9 = cE
	goto ad
an:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = K
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = J
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	bg = 0
	goto p
ae:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ba = cL
	goto af
ag:
	cN = m.G0
	bb = cN - 16
	m.G0 = bb
	cO = *(*int32)(unsafe.Add(a, _consts[75]))
	I = cO
	J = bb
	goto ah
ai:
	if I == 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if cQ == 0 {
		aq = I
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	K = bc
	goto aj
ao:
	aq = 18712896
	goto o
ak:
	m.StepsLeft = b - 1
	cS = Fn8755(m, K)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto an
	}
	be = cS
	goto al
am:
	m.G0 = J + 16
	bg = aq
	goto p
G:
	c6 = base.B2i32(i == 0)
	if i == 0 {
		as = c6
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if bh != 0 {
		as = bh
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if ar != 0 {
		as = ar
		goto e
	}
	au = ar
	L = d + 16
	goto l
e:
	at = as
	goto H
I:
	m.StepsLeft = b - 1
	c8 = Fn3287(m, d, i)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c9 = m.G1
	if c9 == bi {
		ae = o
		af = i
		ag = at
		ah = F
		ai = G
		aj = H
		ak = bi
		goto b
	}
	bj = c8
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	av = base.B2i32(bk == 0)
	t = 10
	c = bk
	goto L
M:
	if av != 0 {
		E = t
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = c & 3
	if bl != 0 {
		goto ap
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aw&31 == 26)&base.B2i32(aw&127002 != 53274) == 0 {
		goto aq
	}
	if aw&131072 != 0 {
		goto ar
	}
	bm = 1610612736
as:
	p = bm
q:
	if dc != p&-1945632769 {
		E = t
		goto a
	}
	bn = int32(uint32(p)>>19) & 127
	df = *(*int32)(unsafe.Add(a, _consts[77]))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(df+p&524287*20+17))))
	if uint32(bo) < uint32(bn) {
		goto at
	}
	bp = bo
au:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(bp) <= uint32(ax) {
		E = t
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = 524287
	br = dg&bq | p&2146959360
	if br == bq {
		E = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+ax<<2+12))) = h
	q = br
	j = p
	N = base.B2i32(h == 0)
	O = ax
	P = bl
	goto N
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = dd
	goto q
aq:
	de = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = de
	goto q
ar:
	bm = 1879048193
	goto as
at:
	bp = bn
	goto au
O:
	if N != 0 {
		aA = N
		goto m
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto m
	}
	az = ay
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4361(m, c, h)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ae = q
		af = j
		ag = az
		ah = c
		ai = O
		aj = P
		ak = 2
		goto b
	}
	goto R
S:
	dl = base.B2i32(q == j)
	if q == j {
		S = dl
		T = c
		goto f
	}
	bs = q & 470286335
	if d&3 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&31 != 26 {
		goto g
	}
	if Q&127002 == 53274 {
		goto g
	}
	if j&268435456 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q & -131078
r:
	if P != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&31 != 26 {
		goto h
	}
	if R&127002 == 53274 {
		goto h
	}
	if j&268435456 != 0 {
		goto aw
	}
	bv = R & -131078
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	S = bv
	T = c
f:
	aC = base.B2i32(q != j)
	aD = S
	bx = T
	goto T
g:
	bt = d + 8
	dm = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dm&1677197312 | bs
	goto r
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q | 131072
	goto r
h:
	aB = c + 8
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	bw = dn&1677197312 | bs
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw
	S = bw
	T = aB
	goto f
aw:
	bu = R | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	S = bu
	T = c
	goto f
U:
	dp = m.G1
	if dp == 2 {
		goto ax
	}
	by = 0
	r = d
	U = f
	aE = O
	aF = h
	aG = aC
ay:
	dA = m.G1
	if dA == 2 {
		goto az
	}
	V = f
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	W = by
aC:
	dJ = m.G1
	if dJ|W == 0 {
		aa = U
		B = r + 16
		goto s
	}
	dK = m.G1
	bz = 0
	if base.B2i32(dK == bz)|base.B2i32(V == bz) != 0 {
		goto aD
	}
	k = W
aE:
	ei = m.G1
	if ei == 0 {
		goto aF
	}
	aL = U
aG:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(V == 1) != 0 {
		goto aH
	}
	bM = k
aI:
	aa = aL
	B = bM
s:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto aJ
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bN = base.B2i32(ep == 0)
aK:
	if bN != 0 {
		goto aL
	}
	bO = 1
aM:
	if bO != 0 {
		goto aN
	}
t:
	fh = m.G1
	if fh == 1 {
		ae = aC
		af = j
		ag = aD
		ah = bx
		ai = O
		aj = P
		ak = 3
		goto b
	}
	goto V
ax:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = dz
	r = du
	U = dx
	aE = dy
	aF = dv
	aG = dw
	goto ay
i:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aZ
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aY
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	goto t
az:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	V = dG
	goto aA
aB:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	W = base.B2i32(dI&64 == 0)
	goto aC
aD:
	aH = 0
	dL = m.G1
	if dL == 2 {
		goto aO
	}
	bB = aH
	bC = aH
aP:
	dS = m.G1
	if dS == 2 {
		goto aQ
	}
	bD = aH
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	X = bB
	Y = bC
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	Z = X
aV:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(bD == bG) != 0 {
		goto aW
	}
	bH = Z
aX:
	aI = bH
u:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eh = m.G1
	if eh == 1 {
		aX = W
		aY = U
		aZ = 0
		goto i
	}
	k = bJ
	goto aE
aO:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	dR = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = dQ
	bC = dR
	goto aP
aZ:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = Z
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = Y
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bJ = 0
	goto v
aQ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bD = dY
	goto aR
aS:
	d0 = m.G0
	bE = d0 - 16
	m.G0 = bE
	d1 = *(*int32)(unsafe.Add(a, _consts[75]))
	X = d1
	Y = bE
	goto aT
aU:
	if X == 0 {
		goto a0
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if d3 == 0 {
		aI = X
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bF
	Z = bF
	goto aV
a0:
	aI = 18712896
	goto u
aW:
	m.StepsLeft = b - 1
	d5 = Fn8755(m, Z)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aZ
	}
	bH = d5
	goto aX
aY:
	m.G0 = Y + 16
	bJ = aI
	goto v
aF:
	ej = base.B2i32(k == 0)
	if k == 0 {
		aK = ej
		goto j
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if bK != 0 {
		aK = bK
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if aJ != 0 {
		aK = aJ
		goto j
	}
	aa = aJ
	B = r + 16
	goto s
j:
	aL = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	el = Fn3287(m, r, k)
	a = m.M
	b = m.StepsLeft
	bL = 1
	em = m.G1
	if em == bL {
		aX = k
		aY = aL
		aZ = bL
		goto i
	}
	bM = el
	goto aI
aJ:
	bN = aa
	goto aK
aL:
	bO = en
	goto aM
aN:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(V == 2) != 0 {
		goto a1
	}
a2:
	goto t
a1:
	ab = 0
	er = m.G1
	if er == 2 {
		goto a3
	}
	aM = r
	l = B
	aN = ab
	ac = aE
	aO = aF
	bP = ab
a4:
	eC = m.G1
	if eC == 2 {
		goto a5
	}
	aP = ab
a6:
	eJ = m.G1
	if eJ == 0 {
		goto a7
	}
	ad = bP
	aQ = ab
a8:
	eK = m.G1
	if eK == 0 {
		goto a9
	}
	bR = aQ
ba:
	eL = m.G1
	if eL == 0 {
		goto bb
	}
	aS = aN
	aT = aO
bc:
	eN = m.G1
	bT = 0
	if base.B2i32(eN == bT)|base.B2i32(aP == bT) != 0 {
		goto bd
	}
be:
	eP = m.G1
	if eP == 0 {
		goto c
	}
	C = aS
	e = aT
bf:
	eQ = m.G1
	if eQ == 0 {
		goto bg
	}
	aU = l
	aV = e
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	D = aU
d:
	eW = m.G1
	if eW == 0 {
		goto c
	}
	aW = D
w:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
c:
	e7 = m.G1
	if e7 == 1 {
		aX = B
		aY = aa
		aZ = 2
		goto i
	}
	goto a2
a3:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aM = ew
	l = ex
	aN = ey
	ac = ez
	aO = eA
	bP = eB
	goto a4
x:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bZ
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ad
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	goto c
a5:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aP = eI
	goto a6
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ad = bQ
	aQ = base.B2i32(bQ == 0)
	goto a8
a9:
	if aQ != 0 {
		D = l
		goto d
	}
	bR = base.B2i32(ac == 255)
	goto ba
bb:
	if aG|bR == 0 {
		C = aN
		e = aO
		goto bf
	}
	aR = l + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	eM = base.B2i32(bS == 0)
	if bS == 0 {
		D = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = eM
	aT = aR
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8364(m, aM, l)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bW = l
		bX = aS
		bY = aT
		bZ = 0
		goto x
	}
	goto be
bg:
	w = ad + ac<<2 + 12
	if e == 0 {
		s = e
		goto k
	}
	if e&3 != 0 {
		s = e
		goto k
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eR&1 != 0 {
		s = e
		goto k
	}
	if C == 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eS = Fn7843(m, C)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eT = Fn7842(m, C)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		goto bl
	}
	bU = e
bm:
	s = bU
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	if s == 0 {
		D = w
		goto d
	}
	if s&3 != 0 {
		D = w
		goto d
	}
	aU = w
	aV = s
	goto bh
bl:
	bU = 18
	goto bm
bi:
	m.StepsLeft = b - 1
	Fn4361(m, ad, aV)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eV = m.G1
	if eV == bV {
		bW = aU
		bX = C
		bY = aV
		bZ = bV
		goto x
	}
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 18
	goto c
W:
	b0 = aD
	goto X
Y:
	m.StepsLeft = b
	return E
}
func Fn8531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, db, dc, dd, de, df, P, dg, dh, di, dj, dk, i, Q, aT, ao int32
	var bH, dl, dm, dn, do, dp, dq, dr, j, ds, dt, bI, du, bJ, ap, aq int32
	var dv, bK, bL, dw, bM, R, S, dx, bN, T, A, U, bO, dy, aU, bP int32
	var V, W, bQ, dz, aV, c, X, dA, dB, bR, bS, dC, bT, Y, Z, dD int32
	var bU, dE, bV, bW, dF, dG, v, dH, dI, aW, bX, aX, bY, bZ, b0, b1 int32
	var b2, I, dJ, aY, dK, aZ, ar, dL, b3, dM, b4, dN, a0, dO, b5, B int32
	var aa, dP, b6, dQ, dR, as, dS, b7, dT, dU, w, ab, at, a1, dV, a2 int32
	var b8, a3, b9, dW, au, dX, a4, dY, dZ, ca, d0, d1, d2, cb, h, ac int32
	var d3, cc, d4, a5, d5, d6, d7, d8, d9, av, ea, eb, ec, ed, a6, aw int32
	var cd, ce, ee, ef, eg, eh, ei, ej, ek, cf, el, em, a7, a8, ax, en int32
	var cg, eo, ep, ch, eq, er, ci, es, et, eu, ev, ew, ex, ay, ey, ez int32
	var eA, cj, ck, eB, ad, eC, cl, cm, a9, az, eD, cn, eE, eF, eG, eH int32
	var eI, eJ, eK, aA, eL, eM, eN, eO, eP, eQ, eR, eS, co, cp, eT, eU int32
	var cq, eV, eW, eX, eY, eZ, e0, cr, e1, e2, e3, e4, e5, cs, e6, r int32
	var e7, e8, e9, ba, fa, fb, fc, C, fd, fe, ff, fg, fh, fi, fj, fk int32
	var J, fl, fm, fn, fo, fp, fq, fr, ct, fs, ft, fu, cu, fv, fw, fx int32
	var fy, fz, fA, cv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aB, fN, fO, fP, fQ, aC, ae, af, aD, fR, fS, fT, fU, fV, fW, fX int32
	var aE, fY, cw, fZ, f0, D, f1, f2, aF, f3, f4, cx, f5, K, f6, cy int32
	var f7, f8, E, f9, cz, bb, aG, ga, gb, gc, gd, ge, gf, bc, bd, be int32
	var bf, bg, gg, gh, gi, gj, gk, gl, aH, gm, gn, gp, cA, gq, x, gr int32
	var gs, bh, gt, bi, cB, bj, cC, gu, aI, gv, bk, gw, gx, cD, gy, gz int32
	var gA, aJ, aK, gB, gC, gD, bl, gE, y, z, q, gF, gG, gH, bm, cE int32
	var cF, gI, gJ, gK, cG, cH, gL, aL, aM, gM, cI, gN, gO, s, gP, aN int32
	var gQ, cJ, aO, gR, bn, gS, gT, bo, gU, bp, gV, bq, gW, gX, gY, gZ int32
	var g0, L, g1, g2, g3, g4, g5, g6, aP, aQ, br, aR, bs, cK, g7, ag int32
	var g8, g9, ha, hb, hc, hd, he, bt, hf, cL, bu, hg, hh, t, hi, hj int32
	var cM, ah, hk, bv, bw, cN, hl, bx, cO, hm, cP, hn, ho, cQ, cR, cS int32
	var cT, hp, hq, hr, hs, ht, hu, N, hv, hw, hx, cU, hy, cV, u, hz int32
	var cW, hA, hB, by, cX, aS, bz, bA, hC, hD, hE, hF, hG, hH, cY, hI int32
	var hJ, bB, bC, hK, hL, hM, hN, hO, hP, hQ, hR, cZ, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, c0, h0, h1, h2, h3, h4, F, c1, ai, O, h5, G int32
	var h6, aj, H, ak, c2, h7, bD, c3, al, am, c4, h8, c5, c6, c7, c8 int32
	var e, d, f, g, h9, c9, bE, bF, da, ia, ib, ic, k, l, n, o int32
	var p, id, ie, ig, ih, ii, ij, an, ik, il, im int32
	bG = 0
	db = m.G1
	if db == 2 {
		goto w
	}
	i = l0
	Q = l1
	aT = l2
	ao = l3
	bH = bG
x:
	dl = m.G1
	if dl == 2 {
		goto y
	}
	j = bG
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	ap = Q
	aq = bH
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	aV = ap
	c = aT
	X = ao
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	Y = aV
	Z = X
F:
	dD = m.G1
	if Z != 0 {
		goto G
	}
	bU = 1
H:
	if bU != 0 {
		goto I
	}
	b2 = Y
	I = Z
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	h = i
	ac = b2
L:
	d3 = m.G1
	if ac != 0 {
		goto M
	}
	cc = 1
N:
	if cc != 0 {
		goto O
	}
	a9 = ac
	az = I
P:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 2) != 0 {
		goto Q
	}
	r = a9
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	ba = az
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
	C = ba
V:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
	x = r
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aK = C
ab:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	bl = h
ad:
	gE = m.G1
	if gE == 0 {
		e = bl
		d = x
		f = c
		g = aK
		goto a
	}
	y = bl
	z = x
	q = aK
d:
	gF = m.G1
	if gF == 0 {
		goto ae
	}
	aM = y
af:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	s = aM
ah:
	gP = m.G1
	if gP != 0 {
		goto ai
	}
	aN = base.B2i32(s == 0)
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	aO = aN
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 9) != 0 {
		goto am
	}
	bo = aO
an:
	gU = m.G1
	if gU == 0 {
		u = bo
		goto ao
	}
	bp = bo
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(j == 10) != 0 {
		goto aq
	}
	cV = bp
ar:
	u = cV
ao:
	hz = m.G1
	if hz == 0 {
		goto as
	}
	bA = q
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 11) != 0 {
		goto au
	}
av:
	h4 = m.G1
	if h4 == 0 {
		goto aw
	}
	F = s
	c1 = u
	ai = c
	O = bA
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	c5 = F
	c6 = c1
	c7 = ai
	c8 = O
az:
	e = c5
	d = c6
	f = c7
	g = c8
a:
	h9 = m.G1
	if h9 == 0 {
		goto aA
	}
	c9 = e
	bE = d
	bF = f
	da = g
aB:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 12) != 0 {
		goto aC
	}
aD:
	ic = m.G1
	if ic == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = dg
	Q = dk
	aT = dh
	ao = di
	bH = dj
	goto x
b:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = p
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aq
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 20
	m.StepsLeft = b
	return 0
y:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	j = dr
	goto z
A:
	dt = m.G0
	bI = dt - 16
	m.G0 = bI
	if Q&1 != 0 {
		goto aF
	}
	du = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bJ = du
aG:
	ap = base.B2i32(bJ&2 == 0)
	aq = bI
	goto B
aF:
	bJ = int32(uint32(Q) >> 4)
	goto aG
C:
	if ap != 0 {
		F = i
		c1 = ap
		ai = aT
		O = ao
		goto ax
	}
	bK = 4
	bL = i + bK
	dw = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dw - bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(bM)))
	if S == 2 {
		e = i
		d = R
		f = S
		g = ao
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[78]))
	bN = base.B2i32(dx != S)
	if bN != 0 {
		aV = base.B2i32(S&255 == 14)
		c = S
		X = bN
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+16)))
	A = *(*int32)(unsafe.Add(a, uint32(T)))
	U = A & 2147418113
	if U == 858980353 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if U == 1145307137 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if A&2 == 0 {
		goto aH
	}
	V = T
	W = U
aI:
	if W == 858980353 {
		e = V
		d = R
		f = W
		g = A
		goto a
	}
	bQ = base.B2i32(W == 1145307137)
	if W == 1145307137 {
		e = V
		d = R
		f = bQ
		g = A
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V-4)))
	e = V
	d = dz
	f = bQ
	g = A
	goto a
aH:
	bO = T
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aU = dy & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bP&2 == 0 {
		bO = aU
		goto aJ
	}
	V = aU
	W = bP & 2147418113
	goto aI
E:
	if aV == 0 {
		goto aK
	}
aL:
	bT = *(*int32)(unsafe.Add(a, _consts[79]))
	Y = bT
	Z = base.B2i32(bT == 0)
	goto F
aK:
	dB = base.B2i32(c == 0)
	if c == 0 {
		y = i
		z = dB
		q = X
		goto d
	}
	bR = c & 3
	if bR != 0 {
		y = i
		z = bR
		q = X
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(bS&31 != 20)
	if bS&31 != 20 {
		y = i
		z = dC
		q = X
		goto d
	}
	goto aL
G:
	bU = dD
	goto H
I:
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(j == bV) != 0 {
		goto aM
	}
	v = Y
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	b0 = v
	b1 = Z
aP:
	b2 = b0
	I = b1
	goto J
aM:
	bW = 0
	m.StepsLeft = b - 1
	dF = Fn8509(m, Y, 3425, bW)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		k = i
		l = Y
		n = c
		o = Z
		p = bW
		goto b
	}
	v = dF
	goto aN
aO:
	dI = base.B2i32(v == 0)
	if v == 0 {
		y = i
		z = v
		q = dI
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aW == 0 {
		y = i
		z = v
		q = aW
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = base.B2i32(bX&15 == 7)
	if bX&15 == 7 {
		y = i
		z = v
		q = aX
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bZ = base.B2i32(bY&16 == 0)
	if bY&16 == 0 {
		y = i
		z = bZ
		q = aX
		goto d
	}
	b0 = bZ
	b1 = aX
	goto aP
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dK&2 == 0 {
		goto aQ
	}
	b5 = aY
aR:
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if aa == B {
		w = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(dP)>>12)&31 - 1 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
		w = B
	case 5:
		goto aU
	}
c:
	ab = w
f:
	if ab == 0 {
		goto aV
	}
	at = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if at == 2 {
		goto aW
	}
	a1 = 0
	dV = m.G0
	a2 = dV - 16
	m.G0 = a2
	b8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if b8 == a1 {
		goto aX
	}
	au = b8
aY:
	if au != 0 {
		goto aZ
	}
a0:
	a4 = au
m:
	m.StepsLeft = b - 1
	dY = Fn4342(m, a4)
	a = m.M
	b = m.StepsLeft
	ca = dY
a1:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if d0 != 0 {
		goto a2
	}
	cb = 0
a3:
	m.G0 = a2 + 16
	h = at
	ac = cb
	goto L
aQ:
	aZ = aY
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if ar == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(dL)>>12)&31 - 1 {
	case 0:
		w = ar
		goto c
	default:
	case 5:
		goto a5
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	a0 = dN & -4
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if dO&2 == 0 {
		aZ = a0
		goto a4
	}
	b5 = a0
	goto aR
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dM&15 != 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	if b4 != 0 {
		w = b4
		goto c
	}
	goto g
aT:
	as = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if as == 0 {
		w = B
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch int32(uint32(dS)>>12)&31 - 1 {
	case 0:
		goto a6
	default:
		w = B
		goto c
	case 5:
		goto a7
	}
aS:
	ab = aa
	goto f
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if dQ&15 != 0 {
		w = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	ab = dR
	goto f
a6:
	w = as
	goto c
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dT&15 != 0 {
		w = B
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	ab = dU
	goto f
aV:
	e = i
	d = c
	f = c
	g = I
	goto a
aW:
	e = at
	d = c
	f = c
	g = I
	goto a
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(au+328)))
	ca = dZ
	goto a1
aX:
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	if a3 == 0 {
		a4 = a1
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if b9 == 0 {
		a4 = a1
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = dW
	goto aY
aZ:
	dX = *(*int32)(unsafe.Add(a, _consts[64]))
	if dX == 0 {
		goto a8
	}
	goto a0
a2:
	d1 = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+36)))
	cb = base.B2i32(ca != d2)
	goto a3
M:
	cc = d3
	goto N
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 1) != 0 {
		goto a9
	}
	ad = ac
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
	cm = I
bc:
	a9 = ad
	az = cm
	goto P
a9:
	a5 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	a6 = h
	aw = c
	cd = a5
	ce = a5
be:
	ee = m.G1
	if ee == 2 {
		goto bf
	}
	cf = a5
bg:
	el = m.G1
	if el == 0 {
		goto bh
	}
	a8 = cd
	ax = ce
bi:
	en = m.G1
	cg = 0
	if base.B2i32(en == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ch = aw
bk:
	eq = m.G1
	if eq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = 1
	eB = m.G1
	if eB == ck {
		k = h
		l = ac
		n = c
		o = I
		p = ck
		goto b
	}
	ad = cj
	goto ba
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	eb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+12))
	a6 = ea
	aw = eb
	cd = ed
	ce = ec
	goto be
bm:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a8
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	cj = 0
	goto n
bf:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cf = ek
	goto bg
bh:
	em = m.G0
	a7 = em - 16
	m.G0 = a7
	a8 = a7 + 12
	ax = a7
	goto bi
bj:
	m.StepsLeft = b - 1
	eo = Fn4651(m, a6, aw, a8)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bm
	}
	ch = eo
	goto bk
bl:
	er = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if ch != 0 {
		goto bn
	}
	ci = 2
bo:
	cj = ci
	goto n
bn:
	ci = er
	goto bo
bb:
	cl = base.B2i32(ad != 2)
	if ad != 2 {
		e = h
		d = ad
		f = c
		g = cl
		goto a
	}
	cm = cl
	goto bc
Q:
	cn = 2
	eE = m.G1
	if eE == cn {
		goto bp
	}
	aA = cn
bq:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto br
	}
	co = 0
bs:
	if base.B2i32(eL == 0)|base.B2i32(co == 0) != 0 {
		goto bt
	}
	cq = aA
bu:
	eV = m.G1
	if eV == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		k = h
		l = a9
		n = c
		o = az
		p = 2
		goto b
	}
	r = cs
	goto R
bp:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aA = eK
	goto bq
bw:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cp
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cr
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aA
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cr
	cs = 0
	goto o
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	co = eS
	goto bs
bt:
	cp = 0
	m.StepsLeft = b - 1
	eT = Fn2958(m, cp, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bw
	}
	cq = eT
	goto bu
bv:
	cs = cq
	goto o
S:
	m.StepsLeft = b - 1
	e8 = Fn2972(m, r, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		k = h
		l = r
		n = c
		o = az
		p = 3
		goto b
	}
	ba = e8
	goto T
U:
	m.StepsLeft = b - 1
	fb = Fn2972(m, r, h)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = h
		l = r
		n = c
		o = ba
		p = 4
		goto b
	}
	C = fb
	goto V
W:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	J = r
by:
	fl = m.G1
	if fl == 2 {
		goto bz
	}
	ct = 0
bA:
	fs = m.G1
	if fs == 0 {
		goto bB
	}
bC:
	fu = m.G1
	cu = 0
	if base.B2i32(fu == cu)|base.B2i32(ct == cu) != 0 {
		goto bD
	}
e:
	fG = m.G1
	if fG == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 5
		goto b
	}
	goto X
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	J = fk
	goto by
bE:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cv
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = J
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cv
	goto e
bz:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	ct = fr
	goto bA
bB:
	if J == 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ft&8 != 0 {
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn8322(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bE
	}
	goto e
Y:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	aC = 4618
	ae = r
	af = -1
	aD = 1
bG:
	fR = m.G1
	if fR == 2 {
		goto bH
	}
	aE = 0
bI:
	fY = m.G1
	cw = 0
	if base.B2i32(fY == cw)|base.B2i32(aE == cw) != 0 {
		goto bJ
	}
	D = aD
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	aF = aC
bM:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bN
	}
	K = ae
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
	bb = aF
	aG = af
bQ:
	ga = m.G1
	if ga == 0 {
		goto bR
	}
bS:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aE == 2) != 0 {
		goto bT
	}
h:
	gd = m.G1
	if gd == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gq = m.G1
	if gq == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 6
		goto b
	}
	x = cA
	goto Z
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aB)))
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = fN
	ae = fO
	af = fQ
	aD = fP
	goto bG
i:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bg
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = be
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cA = 0
	goto p
bH:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aE = fX
	goto bI
bJ:
	m.StepsLeft = b - 1
	fZ = Fn6304(m, aC, ae, aD, af)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bc = aC
		bd = ae
		be = af
		bf = aD
		bg = 0
		goto i
	}
	D = fZ
	goto bK
bL:
	f2 = *(*int32)(unsafe.Add(a, _consts[81]))
	aF = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn4367(m, aF, 32, 18065712)
	a = m.M
	b = m.StepsLeft
	cx = 1
	f5 = m.G1
	if f5 == cx {
		bc = aF
		bd = ae
		be = af
		bf = D
		bg = cx
		goto i
	}
	K = f4
	goto bO
bP:
	cy = K + 20
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if f7&1 == 0 {
		goto bV
	}
	E = cy
bW:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(f9)
	cz = E + 24
	*(*int32)(unsafe.Add(a, uint32(E+8))) = cz
	*(*int64)(unsafe.Add(a, uint32(cz))) = 44667633799
	*(*int64)(unsafe.Add(a, uint32(E+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = D
	bb = base.B2i32(D == 0)
	aG = E
	goto bQ
bV:
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	E = f8
	goto bW
bR:
	if bb != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4361(m, K, D)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bc = bb
		bd = K
		be = aG
		bf = D
		bg = 2
		goto i
	}
	goto h
bU:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	gf = ge | 512
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(gf)
	cA = K
	goto p
aa:
	if h == 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	if h&3 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gs&8 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	bh = 0
	gt = m.G0
	bi = gt - 16
	m.G0 = bi
	cB = *(*int32)(unsafe.Add(a, _consts[63]))
	if cB == bh {
		goto bX
	}
	aI = cB
bY:
	if aI != 0 {
		goto bZ
	}
b0:
	bk = aI
q:
	m.StepsLeft = b - 1
	gw = Fn4342(m, bk)
	a = m.M
	b = m.StepsLeft
	cD = gw
b1:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if gy != 0 {
		goto b2
	}
	aJ = 0
b3:
	m.G0 = bi + 16
	if aJ != 0 {
		e = h
		d = x
		f = c
		g = aJ
		goto a
	}
	aK = aJ
	goto ab
b4:
	gx = *(*int32)(unsafe.Add(a, uint32(aI+328)))
	cD = gx
	goto b1
bX:
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj == 0 {
		bk = bh
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if cC == 0 {
		bk = bh
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aI = gu
	goto bY
bZ:
	gv = *(*int32)(unsafe.Add(a, _consts[64]))
	if gv == 0 {
		goto b4
	}
	goto b0
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+36)))
	aJ = base.B2i32(cD != gA)
	goto b3
ac:
	m.StepsLeft = b - 1
	gC = Fn4667(m, h, c, x)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = h
		l = x
		n = c
		o = aK
		p = 7
		goto b
	}
	bl = gC
	goto ad
ae:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if gG&31 != 12 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bm = gH & -2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 18065712 {
		cF = 6
		goto b6
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cE != 0 {
		bm = cE
		goto b5
	}
j:
	cF = 0
b6:
	if cF != 0 {
		goto b7
	}
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = gI
k:
	aM = aL
	goto af
b7:
	e = y
	d = c
	f = c
	g = q
	goto a
r:
	switch c {
	case 0:
		cH = 18728596
		goto b8
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	if c&1 != 0 {
		goto cb
	}
	cG = 18730076
cc:
	cH = cG
b8:
	gL = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = gL
	goto k
ca:
	gK = *(*int32)(unsafe.Add(a, _consts[82]))
	aL = gK
	goto k
b9:
	gJ = *(*int32)(unsafe.Add(a, _consts[83]))
	aL = gJ
	goto k
cb:
	cG = 18728524
	goto cc
ag:
	cI = 1
	m.StepsLeft = b - 1
	gN = Fn8527(m, aM, 3425, 0, cI)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == cI {
		k = aM
		l = z
		n = c
		o = q
		p = 8
		goto b
	}
	s = gN
	goto ah
ai:
	aN = z
	goto aj
ak:
	if aN != 0 {
		bp = aN
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cJ
	aO = cJ
	goto al
am:
	bn = 0
	m.StepsLeft = b - 1
	gS = Fn8534(m, aO, c, 3425, bn, bn, s, bn)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		k = s
		l = aO
		n = c
		o = q
		p = 9
		goto b
	}
	bo = gS
	goto an
aq:
	bq = 0
	gW = m.G1
	if gW == 2 {
		goto cd
	}
	aP = c
	aQ = 12
	br = 16905877
	aR = 3425
	bs = bq
	cK = bq
ce:
	g7 = m.G1
	if g7 != 0 {
		goto cf
	}
	ag = 2
cg:
	g8 = m.G1
	if g8 == 2 {
		goto ch
	}
	bt = bq
ci:
	hf = m.G1
	cL = 0
	if base.B2i32(hf == cL)|base.B2i32(bt == cL) != 0 {
		goto cj
	}
	t = bs
ck:
	hi = m.G1
	if hi == 0 {
		goto cl
	}
	bx = aQ
	cO = ag
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bt == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hy = m.G1
	if hy == 1 {
		k = s
		l = bp
		n = c
		o = q
		p = 10
		goto b
	}
	cV = cU
	goto ar
t:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cR
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	cU = 0
	goto s
cd:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 24
	g0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(L)))
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = g1
	aQ = g2
	br = g3
	aR = g4
	bs = g5
	cK = g6
	goto ce
cf:
	ag = cK
	goto cg
ch:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bt = he
	goto ci
cj:
	bu = 0
	m.StepsLeft = b - 1
	hg = Fn8653(m, aP, aR, bu, bu)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cQ = aQ
		cR = ag
		cS = bs
		cT = bu
		goto t
	}
	t = hg
	goto ck
cl:
	switch t - 2 {
	case 0, 8:
		cN = ag
		goto cq
	default:
	}
	if t == 0 {
		goto u
	}
	if t&3 != 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = ag
	bw = hj & 31
v:
	if bw != aQ {
		goto cr
	}
	cN = t
cq:
	cU = cN
	goto s
cr:
	m.StepsLeft = b - 1
	hl = Fn7837(m, aR)
	a = m.M
	b = m.StepsLeft
	bx = hl
	cO = bv
	goto cm
u:
	cM = 1
	ah = base.I32_rotl(t, int32(31))
	if base.B2i32(uint32(ah) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ah)%32))&cM) == 0 {
		bv = ah
		bw = t&cM | 20
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[84])))
	bv = ah
	bw = hk
	goto v
cn:
	m.StepsLeft = b - 1
	Fn3934(m, aP, br, bx, t)
	a = m.M
	b = m.StepsLeft
	cP = 1
	hn = m.G1
	if hn == cP {
		cQ = bx
		cR = cO
		cS = t
		cT = cP
		goto t
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cW = base.B2i32(u == 2)
	if cW == 0 {
		goto cs
	}
	bz = cW
ct:
	if s != 0 {
		c9 = s
		bE = u
		bF = c
		da = bz
		goto aB
	}
	bA = bz
	goto at
cs:
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if hA&31 != 12 {
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u+16)))
	by = hB & -2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 18065712 {
		aS = 6
		goto cv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(by+52)))
	if cX != 0 {
		by = cX
		goto cu
	}
l:
	aS = 0
cv:
	if aS != 0 {
		e = s
		d = u
		f = c
		g = aS
		goto a
	}
	bz = aS
	goto ct
au:
	hD = m.G1
	if hD == 2 {
		goto cw
	}
	bB = c
	bC = 16905877
cx:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cy
	}
	cZ = 0
cz:
	if base.B2i32(hK == 0)|base.B2i32(cZ == 0) != 0 {
		goto cA
	}
cB:
	hT = m.G1
	if hT == 0 {
		goto cC
	}
cD:
	h3 = m.G1
	if h3 == 1 {
		k = s
		l = u
		n = c
		o = bA
		p = 11
		goto b
	}
	goto av
cw:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 8
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cY)))
	hJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	bB = hI
	bC = hJ
	goto cx
cE:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bB
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	goto cD
cy:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cZ = hR
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn3931(m, bB, bC, 16862092)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if ai != 0 {
		goto cF
	}
	G = 0
	h6 = base.B2i32(O == G)
	if O == G {
		e = F
		d = G
		f = h6
		g = O
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = H & 2147418113
	if ak == 858980353 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if ak == 1145307137 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if H&2 == 0 {
		goto cG
	}
	al = aj
	am = ak
cH:
	if am == 858980353 {
		e = al
		d = G
		f = am
		g = H
		goto a
	}
	c4 = base.B2i32(am == 1145307137)
	if am == 1145307137 {
		e = al
		d = G
		f = c4
		g = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	c5 = al
	c6 = h8
	c7 = c4
	c8 = H
	goto az
cF:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = ai
	e = F
	d = F + 12 | 1
	f = ai
	g = O
	goto a
cG:
	c2 = aj
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c2-4)))
	bD = h7 & -4
	c3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c3&2 == 0 {
		c2 = bD
		goto cI
	}
	al = bD
	am = c3 & 2147418113
	goto cH
aA:
	m.G0 = aq + 16
	m.StepsLeft = b
	return d
aC:
	m.StepsLeft = b - 1
	Fn3934(m, bF, 16905877, 16905380, bE)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = c9
		l = bE
		n = bF
		o = da
		p = 12
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bq, br, bs, bt, bu, j, bv, bw, bx, by, bz, bA, bB, ai, y int32
	var e, aM, aN, aO, k, bC, bD, bE, bF, bG, bH, bI, l, bJ, bK, n int32
	var aP, aQ, aR, aS, aT, bL, aj, aU, p, z, c, A, bM, ak, al, bN int32
	var bO, bP, L, g, bQ, aV, am, bR, aW, bS, bT, bU, N, bV, bW, aX int32
	var bX, O, bY, q, bZ, b0, B, b1, b2, P, b3, b4, b5, C, b6, aY int32
	var b7, b8, Q, b9, ca, cb, R, cc, S, cd, ce, cf, cg, ch, ci, D int32
	var cj, ck, cl, cm, cn, r, d, an, h, s, co, cp, cq, cr, cs, ct int32
	var cu, T, cv, aZ, U, cw, cx, cy, cz, cA, ao, cB, cC, cD, f, a0 int32
	var a1, cE, cF, cG, cH, cI, cJ, cK, V, cL, cM, a2, W, E, cN, a3 int32
	var F, cO, X, a4, cP, a5, ap, cQ, a6, cR, a7, cS, G, cT, a8, cU int32
	var cV, cW, cX, aq, cY, cZ, c0, ar, as, c1, c2, c3, c4, c5, c6, at int32
	var c7, c8, c9, da, db, au, dc, dd, de, Y, df, dg, dh, di, dj, dk int32
	var av, dl, dm, dn, Z, aw, ax, do, dp, dq, dr, ds, dt, du, dv, a9 int32
	var dw, dx, ba, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG, dH, bb, bc int32
	var dI, az, dJ, aa, bd, dK, aA, be, dL, bf, t, dM, dN, dO, dP, dQ int32
	var dR, aB, dS, dT, dU, ab, aC, aD, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var bg, d3, d4, bh, d5, d6, d7, d8, d9, ea, eb, aE, ec, ed, ee, bi int32
	var ef, H, eg, aF, bj, ac, ad, eh, ei, bk, bl, bm, aG, ej, ek, el int32
	var I, bn, ae, bo, aH, aI, aJ, em, en, eo, ep, eq, er, J, es, et int32
	var eu, aK, ev, bp, K, ew, af, ag, ah, ex, ey, ez, u, v, w, x int32
	var eA, eB, eC, eD, eE, eF, o, eG, eH, eI int32
	var aL, eJ, eK, eL int64
	i = 0
	bq = m.G1
	if bq == 2 {
		goto o
	}
	ai = l0
	y = l1
	e = l2
	aM = i
	aN = i
	aO = i
	k = i
p:
	bC = m.G1
	if bC == 2 {
		goto q
	}
	l = i
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	p = ai
	z = aM
	c = aN
	A = aO
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	L = z
	g = A
v:
	bQ = m.G1
	if L != 0 {
		goto w
	}
	aV = 1
x:
	am = 0
	bR = m.G1
	if base.B2i32(bR == am)|base.B2i32(l == am) != 0 {
		goto y
	}
	aW = am
z:
	if aW != 0 {
		goto A
	}
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	N = L
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	O = N
F:
	bY = m.G1
	if bY != 0 {
		goto G
	}
	q = base.B2i32(O != 10)
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	B = O
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	P = B
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	C = P
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	aY = C
P:
	b7 = m.G1
	if b7 == 0 {
		goto Q
	}
	Q = aY
R:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 3) != 0 {
		goto S
	}
	R = Q
T:
	cc = m.G1
	if base.B2i32(cc == 0)&base.B2i32(R != 10) != 0 {
		K = R
		goto b
	}
	S = R
i:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bp = S
V:
	K = bp
b:
	ew = m.G1
	if ew == 0 {
		goto W
	}
	af = K
	ag = g
	ah = q
c:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
Y:
	ez = m.G1
	if ez == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = bv
	y = bB
	e = bw
	aM = bx
	aN = by
	aO = bz
	k = bA
	goto p
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = x
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	m.StepsLeft = b
	return 0
q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	l = bI
	goto r
s:
	bK = m.G0
	n = bK + -64
	m.G0 = n
	aP = 4
	aQ = ai + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = 8
	aT = aR - aS
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aT
	bL = *(*int32)(unsafe.Add(a, uint32(aR-aP)))
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+53)) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(n)+55)) = uint8(aj)
	aL = *(*int64)(unsafe.Add(a, uint32(y+16)))
	*(*uint8)(unsafe.Add(a, uint32(n)+52)) = uint8(aL)
	aU = 524287
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = base.I32_wrap_i64(int64(uint64(aL)>>27)) & aU
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = int32(uint32(base.I32_wrap_i64(aL))>>(uint(aS)%32)) & aU
	p = bL
	z = base.B2i32(e == aj)
	c = n
	A = aT
	goto t
u:
	if z != 0 {
		af = z
		ag = A
		ah = k
		goto c
	}
	if e&3 != 0 {
		af = z
		ag = A
		ah = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&2048 != 0 {
		af = ak
		ag = A
		ah = k
		goto c
	}
	al = 8
	bN = *(*int32)(unsafe.Add(a, uint32(y+al)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+al)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+al)))
	L = base.B2i32(ak&16415 != 16389)
	g = bP
	goto v
w:
	aV = bQ
	goto x
y:
	aW = aV
	goto z
A:
	m.StepsLeft = b - 1
	Fn7454(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		u = L
		v = g
		w = k
		x = 0
		goto a
	}
	goto B
C:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eJ
	N = c + 40
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn8502(m, e, p, N)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bX = m.G1
	if bX == aX {
		u = N
		v = g
		w = k
		x = aX
		goto a
	}
	O = bW
	goto F
G:
	q = k
	goto H
I:
	if q != 0 {
		K = O
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	B = b0&31 - 1
	goto J
K:
	switch B {
	case 0:
		S = B
		goto i
	case 1, 2:
	default:
		aY = B
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	eK = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eK
	P = c + 24
	goto L
M:
	m.StepsLeft = b - 1
	b4 = Fn8503(m, e, p, P)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = P
		v = g
		w = q
		x = 2
		goto a
	}
	C = b4
	goto N
O:
	if C == 10 {
		S = C
		goto i
	}
	K = C
	goto b
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b8
	eL = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eL
	Q = c + 8
	goto R
S:
	m.StepsLeft = b - 1
	ca = Fn8504(m, e, g, p, Q)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		u = Q
		v = g
		w = q
		x = 3
		goto a
	}
	R = ca
	goto T
U:
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	r = g
	d = e
	an = i
	h = y
	s = p
ab:
	co = m.G1
	if co == 2 {
		goto ac
	}
	T = i
ad:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(T == aZ) != 0 {
		goto ae
	}
af:
	db = m.G1
	if db != 0 {
		goto ag
	}
	au = base.B2i32(d == 0)
ah:
	dc = m.G1
	if dc == 0 {
		goto ai
	}
	Y = au
aj:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(T == 1) != 0 {
		goto ak
	}
	az = r
al:
	dJ = m.G1
	if dJ == 0 {
		ac = az
		ad = Y
		goto d
	}
	aa = az
	bd = Y
am:
	dK = m.G1
	if dK == 0 {
		goto an
	}
	t = bd
ao:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(T == 2) != 0 {
		goto ap
	}
	H = aa
aq:
	eg = m.G1
	if eg == 0 {
		goto ar
	}
	ac = H
	ad = t
d:
	eh = m.G1
	if eh != 0 {
		goto as
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bk = ei
at:
	bl = ac
	bm = ad
	aG = bk
au:
	ej = m.G1
	if ej == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ev = m.G1
	if ev == 1 {
		u = S
		v = g
		w = q
		x = 4
		goto a
	}
	bp = aK
	goto V
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = cn
	d = cj
	an = cm
	h = cl
	s = ck
	goto ab
f:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = aJ
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aI
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	aK = 0
	goto e
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	T = cu
	goto ad
ae:
	U = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	f = d
	a0 = U
	a1 = U
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	V = U
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	W = a0
	E = a1
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	X = W
	a4 = U
aD:
	cP = m.G1
	if cP == 0 {
		goto aE
	}
	ap = X
aF:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(V == a6) != 0 {
		goto aG
	}
aH:
	a7 = ap
aI:
	cS = m.G1
	if cS == 0 {
		goto aJ
	}
	G = a7
g:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(V == 1) != 0 {
		goto aK
	}
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	aq = G
aN:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(V == 2) != 0 {
		goto aO
	}
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
j:
	da = m.G1
	if da == 1 {
		aH = r
		aI = an
		aJ = 0
		goto f
	}
	goto af
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	f = cB
	a0 = cC
	a1 = cD
	goto ax
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = as
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = E
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto j
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	V = cK
	goto az
aA:
	cM = m.G0
	a2 = cM - 16
	m.G0 = a2
	W = base.B2i32(f == 0)
	E = a2
	goto aB
aC:
	if W != 0 {
		G = W
		goto g
	}
	a3 = f & 3
	if a3 != 0 {
		G = a3
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(F&31 == 26)&base.B2i32(F&127002 != 53274) == 0 {
		goto aR
	}
aS:
	X = F
	a4 = base.B2i32(F&16415 != 16389)
	goto aD
aR:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	if cO&8 != 0 {
		G = F
		goto g
	}
	goto aS
aE:
	if a4 != 0 {
		a7 = X
		goto aI
	}
	a5 = X & -16411
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	ap = a5
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3999(m, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ar = ap
		as = 0
		goto h
	}
	goto aH
aJ:
	m.G0 = E + 16
	goto j
aK:
	m.StepsLeft = b - 1
	Fn7487(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cU = m.G1
	if cU == a8 {
		ar = G
		as = a8
		goto h
	}
	goto aL
aM:
	cW = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	cX = Fn5948(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	aq = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3887(m, aq, 16992352, E)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ar = aq
		as = 2
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	au = an
	goto ah
ai:
	if au == 0 {
		goto aT
	}
aU:
	de = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = de
	goto aj
aT:
	dd = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		aa = r
		bd = dd
		goto am
	}
	goto aU
ak:
	dg = m.G1
	if dg == 2 {
		goto aV
	}
	Z = d
	aw = r
	ax = s
aW:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	a9 = 0
aY:
	if base.B2i32(do == 0)|base.B2i32(a9 == 0) != 0 {
		goto aZ
	}
	ba = Z
a0:
	dy = m.G1
	if dy == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = 1
	dI = m.G1
	if dI == bc {
		aH = r
		aI = Y
		aJ = bc
		goto f
	}
	az = bb
	goto al
aV:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	Z = dl
	aw = dm
	ax = dn
	goto aW
a2:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bb = 0
	goto k
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a9 = dv
	goto aY
aZ:
	m.StepsLeft = b - 1
	dw = Fn8392(m, Z, aw, ax)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto a2
	}
	ba = dw
	goto a0
a1:
	bb = ba
	goto k
an:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&31 != 26 {
		goto l
	}
	if aA&127002 == 53274 {
		goto l
	}
	if aA&131072 != 0 {
		goto a3
	}
	be = 1610612736
a4:
	bf = be
a5:
	t = bf
	goto ao
l:
	dL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bf = dL
	goto a5
a3:
	be = 1879048193
	goto a4
ap:
	dN = m.G1
	if dN == 2 {
		goto a6
	}
	ab = d
	aC = aa
	aD = s
a7:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto a8
	}
	bg = 0
a9:
	if base.B2i32(dV == 0)|base.B2i32(bg == 0) != 0 {
		goto ba
	}
	bh = ab
bb:
	d5 = m.G1
	if d5 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ef = m.G1
	if ef == 1 {
		aH = aa
		aI = t
		aJ = 2
		goto f
	}
	H = bi
	goto aq
a6:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	dT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ab = dS
	aC = dT
	aD = dU
	goto a7
bd:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ab
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	bi = 0
	goto m
a8:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bg = d2
	goto a9
ba:
	m.StepsLeft = b - 1
	d3 = Fn8392(m, ab, aC, aD)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bd
	}
	bh = d3
	goto bb
bc:
	bi = bh
	goto m
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 26 {
		ac = H
		ad = t
		goto d
	}
	if aF&127002 == 53274 {
		ac = H
		ad = t
		goto d
	}
	if aF&131072 != 0 {
		goto be
	}
	bj = 1610612736
bf:
	bl = H
	bm = t
	aG = bj
	goto au
be:
	bj = 1879048193
	goto bf
as:
	bk = d
	goto at
av:
	if aG&67108864 != 0 {
		goto n
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ek&64 != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(bl) | (base.I64_extend_i32_u(bm<<8&134217472) | base.I64_extend_i32_u(aG&524287)<<27)
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	I = el
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = I | 262144
	if bn == I {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == I {
		goto bi
	}
	bo = ae
bj:
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if ae != I {
		I = ae
		goto bh
	}
n:
	aK = s
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(h+16))) = -1
	aK = s
	goto e
bi:
	bo = bn
	goto bj
W:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
X:
	m.StepsLeft = b - 1
	Fn3997(m, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		u = af
		v = ag
		w = ah
		x = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, aa, ab, z, ac, e int32
	var o, p, bo, ad, bp, ae, bq, br, af, u, bs, bt, A, B, bu, C int32
	var ag, ah, ai, aj, ak, al, am, bv, an, c, d, q, D, ao, E, ap int32
	var F, aq, g, bw, ar, as, at, au, h, i, av, bx, G, by, aw, bz int32
	var ax, bA, ay, H, az, I, aA, J, K, aB, bB, aC, aD, L, aE, r int32
	var bC, bD, bE, N, O, aF, P, aG, aH, j, aI, aJ, Q, aK, aL, R int32
	var aM, aN, aO, bF, aP, aQ, bG, bH, S, aR, bI, s, aS, bJ, aT, aU int32
	var k, aV, T, bK, bL, bM, bN, U, aW, aX, l, aY, aZ, V, a0, a1 int32
	var W, a2, a3, X, a4, a5, bO, a6, a7, bP, bQ, bR, bS, bT, bU, bV int32
	var a8, bW, bX, bY, bZ, b0, b1, b2, a9, b3, b4, ba, bb, Y, b5, bc int32
	var bd, b6, b7, b8, b9, ca, cb, cc, be, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	var f, n, v, cp, w, x, y int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	Z = t
g:
	bm = m.G1
	if bm == 0 {
		goto h
	}
i:
	bO = m.G1
	a6 = 0
	if base.B2i32(bO == a6)|base.B2i32(Z == a6) != 0 {
		goto j
	}
k:
	cj = m.G1
	if cj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	m.StepsLeft = b
	return 0
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = bl
	goto g
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(bn+aa)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	ac = 16
	e = *(*int32)(unsafe.Add(a, uint32(z+ac)))
	f = *(*int64)(unsafe.Add(a, uint32(e+ac)))
	o = base.I32_wrap_i64(f)
	if o&1 == 0 {
		goto n
	}
	af = int32(uint32(o)>>1) & 127
	u = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
o:
	if u != af {
		goto p
	}
	A = t
q:
	B = l1 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ag = bu - C<<2
	if base.I32_wrap_i64(f&1) != 0 {
		goto r
	}
	ah = o
	ai = u
	aj = ag
	ak = C
	al = A
	am = B
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	c = ai
	d = aj
	q = ak
	D = al
	ao = am
	E = bv
t:
	ap = 28
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = 2
	g = d + F<<(uint(aq)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l1-ap) <= uint32(g+bw<<(uint(aq)%32)+ap) {
		goto a
	}
	ar = 2
	as = d + E<<(uint(ar)%32) - c<<(uint(ar)%32)
	if c <= 0 {
		goto u
	}
	at = c & 3
	if 4 <= uint32(c) {
		goto v
	}
	az = 0
w:
	I = 2
	aA = az << (uint(I) % 32)
	J = d + (aA + E<<(uint(I)%32) - c<<(uint(I)%32))
	K = aA + D
	aB = at
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	aC = 4
	aD = aB - 1
	if aD != 0 {
		J = J + aC
		K = K + aC
		aB = aD
		goto x
	}
	L = c
b:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(as+L<<2))) = aE
	n = *(*int64)(unsafe.Add(a, uint32(e+16)))
	r = base.I32_wrap_i64(n)
	if r&aE == 0 {
		goto y
	}
	if n&512 != 0 {
		goto z
	}
	x = n
	S = 0
c:
	aR = base.I32_wrap_i64(x)
	if aR&1 == 0 {
		goto A
	}
	s = base.I32_wrap_i64(int64(uint64(x)>>40)) & 255
B:
	aS = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(z+aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = d - aU
	k = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aV = 28
	T = k - aV
	bK = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	if uint32(T) <= uint32(g+bK<<2+aV) {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = F - s
	if U <= 0 {
		goto d
	}
	aW = U & 7
	aX = 0
	if uint32(s-F) <= 4294967288 {
		goto C
	}
	a0 = aX
D:
	a1 = 2
	W = d + (s<<(uint(a1)%32) + a0<<(uint(a1)%32))
	a2 = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	a3 = a2 - 1
	if a3 != 0 {
		W = W + 4
		a2 = a3
		goto E
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	X = 8
	a4 = g + X
	*(*int32)(unsafe.Add(a, uint32(a4))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bL
	*(*int64)(unsafe.Add(a, uint32(k-X))) = 0
	a5 = 12
	*(*int32)(unsafe.Add(a, uint32(k-a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(k-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k-24))) = g + a5
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + S<<2
	*(*int32)(unsafe.Add(a, uint32(k-16))) = bM
	*(*int32)(unsafe.Add(a, uint32(l0+X))) = T
	m.StepsLeft = b
	return 10
r:
	an = 255
	c = u
	d = ag
	q = C
	D = A
	ao = B
	E = base.I32_wrap_i64(int64(uint64(f)>>56)) + int32(uint32(o)>>24) + base.I32_wrap_i64(int64(uint64(f)>>32))&an + int32(uint32(o)>>10)&1 + base.I32_wrap_i64(int64(uint64(f)>>48))&an
	goto t
F:
	bq = *(*int32)(unsafe.Add(a, uint32(p+28)))
	br = *(*int32)(unsafe.Add(a, uint32(p+24)))
	af = bq
	u = br
	goto o
n:
	p = base.I32_wrap_i64(f)
	if p != -24 {
		goto G
	}
H:
	ad = l1 + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ah = p
	ai = t
	aj = bp - ae<<2
	ak = ae
	al = t
	am = ad
	goto s
G:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bo&48 != 0 {
		goto F
	}
	goto H
p:
	bs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = bs + bt<<2
	goto q
a:
	goto i
u:
	L = 0
	goto b
v:
	au = 0
	h = as
	i = D
	av = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	G = 4
	by = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = by
	aw = 8
	bz = *(*int32)(unsafe.Add(a, uint32(i+aw)))
	*(*int32)(unsafe.Add(a, uint32(h+aw))) = bz
	ax = 12
	bA = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	*(*int32)(unsafe.Add(a, uint32(h+ax))) = bA
	ay = 16
	H = av - G
	if au-c&2147483644 != H {
		h = h + ay
		i = i + ay
		av = H
		goto I
	}
	if at == 0 {
		L = c
		goto b
	}
	az = 0 - H
	goto w
e:
	aF = q - O
	P = N - aF
	if 0 < P {
		goto J
	}
	w = n
K:
	aO = base.I32_wrap_i64(w)
	if aO&1 == 0 {
		goto L
	}
	aP = base.I32_wrap_i64(int64(uint64(w) >> 56))
M:
	aQ = 2
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32((aP^-1)<<(uint(aQ)%32)+bG+aF<<(uint(aQ)%32))))
	x = w
	S = bH
	goto c
z:
	N = base.I32_wrap_i64(int64(uint64(n) >> 56))
	O = int32(uint32(r) >> 24)
	goto e
N:
	bD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	N = bD
	O = bE
	goto e
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bC&2 != 0 {
		goto N
	}
	x = n
	S = 0
	goto c
J:
	aG = P & 7
	aH = 0
	if uint32(q-(O+N)) <= 4294967288 {
		goto O
	}
	aK = aH
P:
	aL = 2
	R = d + (q<<(uint(aL)%32) + aK<<(uint(aL)%32))
	aM = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	aN = aM - 1
	if aN != 0 {
		R = R + 4
		aM = aN
		goto Q
	}
R:
	cp = *(*int64)(unsafe.Add(a, uint32(e+16)))
	w = cp
	goto K
O:
	j = d + q<<2
	aI = aH
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int64)(unsafe.Add(a, uint32(j+24))) = v
	*(*int64)(unsafe.Add(a, uint32(j+16))) = v
	aJ = 8
	*(*int64)(unsafe.Add(a, uint32(j+aJ))) = v
	Q = aI + aJ
	if P&2147483640 != Q {
		j = j + 32
		aI = Q
		goto S
	}
	if aG == 0 {
		goto R
	}
	aK = Q
	goto P
L:
	bF = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aP = bF
	goto M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	s = bI
	goto B
C:
	l = d + s<<2
	aY = aX
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = y
	*(*int64)(unsafe.Add(a, uint32(l+24))) = y
	*(*int64)(unsafe.Add(a, uint32(l+16))) = y
	aZ = 8
	*(*int64)(unsafe.Add(a, uint32(l+aZ))) = y
	V = aY + aZ
	if U&2147483640 != V {
		l = l + 32
		aY = V
		goto T
	}
	if aW == 0 {
		goto d
	}
	a0 = V
	goto D
j:
	a7 = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	a8 = a7
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	a9 = a7
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	Y = a8
Z:
	b5 = m.G1
	bc = 0
	if base.B2i32(b5 == bc)|base.B2i32(a9 == bc) != 0 {
		goto aa
	}
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 1 {
		goto m
	}
	goto k
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	a8 = bV
	goto V
ae:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + be
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + be
	goto ad
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a9 = b2
	goto X
Y:
	b4 = m.G0
	ba = b4 - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn8488(m, Y, bd)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == bd {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cu, cv, cw, cx, cy, f, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, c, n, k, g, e, N, bm, bn, U, an, V, cK, cL, cM int32
	var cN, cO, cP, cQ, u, cR, cS, bo, O, d, cT, W, ao, ap, aq, bp int32
	var cU, X, bq, br, bs, ar, Y, bt, as, cV, at, cW, P, au, Z, av int32
	var bu, aw, cX, bv, aa, o, h, Q, l, p, cY, bw, cZ, c0, ax, c1 int32
	var c2, ab, v, c3, R, c4, c5, c6, c7, c8, q, c9, da, db, dc, dd int32
	var de, df, dg, S, ac, ad, ay, bx, by, bz, bA, dh, di, dj, dk, dl int32
	var dm, dn, bB, do, az, bC, dp, dq, dr, ds, dt, ae, af, aA, aB, aC int32
	var aD, du, bD, dv, dw, aE, dx, aF, aG, dy, bE, dz, dA, dB, dC, dD int32
	var dE, r, dF, dG, dH, bF, dI, dJ, bG, ag, dK, aH, dL, dM, dN, aI int32
	var ah, bH, dO, aJ, s, aK, bI, bJ, ai, T, aj, bK, bL, bM, bN, aL int32
	var bO, aM, bP, bQ, bR, bS, ak, al, aN, aO, bT, bU, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, dP, aX, aY, aZ, a0, a1, a2, a3, a4, dQ, bV, dR int32
	var dS, dT, dU, dV, dW, dX, bW, dY, dZ, d0, d1, d2, d3, d4, bX, d5 int32
	var d6, w, a5, d7, bY, d8, d9, ea, eb, ec, ed, ee, ef, bZ, eg, eh int32
	var ei, ej, ek, el, em, a6, a7, a8, a9, ba, bb, bc, bd, en, b0, eo int32
	var ep, eq, er, es, et, eu, b1, ev, ew, ex, ey, ez, eA, eB, b2, eC int32
	var eD, x, be, eE, b3, eF, eG, eH, eI, eJ, eK, eL, eM, b4, eN, eO int32
	var eP, eQ, eR, eS, eT, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var eU, cg, eV, eW, eX, eY, eZ, e0, e1, ch, e2, e3, e4, e5, e6, e7 int32
	var e8, ci, e9, fa, y, bf, fb, cj, fc, fd, fe, ff, fg, fh, fi, fj int32
	var ck, fk, fl, fm, fn, fo, fp, fq, z, A, B, C, D, E, F, G int32
	var H, I, J, K, fr, fs, ft, fu, fv, fw, i, fx, fy, fz int32
	var fA, bg, cl, cm, fB, cn, co, am, bh, t, fC, fD, cp, fE, fF, cq int64
	var cr, fG, fH, cs, fI, bi, bj, bk, bl, ct, L int64
	_, _, _ = d8, eF, fc
	j = 0
	cu = m.G1
	if cu == 2 {
		goto f
	}
	c = l0
	n = l1
	k = l2
	g = l3
	e = l4
	N = j
	bm = j
	bn = j
	U = j
	an = j
	V = j
	bg = 0
g:
	cK = m.G1
	if cK == 2 {
		goto h
	}
	u = j
i:
	cR = m.G1
	if cR == 0 {
		goto j
	}
	O = bm
	d = bn
k:
	cT = m.G1
	if cT == 0 {
		goto l
	}
	aa = n
	o = N
	h = O
	Q = U
	l = an
	p = V
	t = bg
m:
	cY = m.G1
	bw = 0
	if base.B2i32(cY == bw)|base.B2i32(u == bw) != 0 {
		goto n
	}
o:
	c0 = m.G1
	if c0 == 0 {
		goto p
	}
	ab = aa
	v = Q
q:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
s:
	dJ = m.G1
	if dJ == 0 {
		goto t
	}
	aH = ab
u:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(u == 2) != 0 {
		goto v
	}
w:
	dN = m.G1
	if dN == 0 {
		goto x
	}
y:
	aP = aH
	aQ = g
	aR = e
	aS = o
	aT = h
	aU = v
	aV = l
	aW = p
	bj = t
c:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	a4 = aW
	bk = bj
A:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(u == 3) != 0 {
		goto B
	}
C:
	em = m.G1
	if em == 0 {
		goto D
	}
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	bl = bk
E:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(u == 4) != 0 {
		goto F
	}
G:
	eT = m.G1
	if eT == 0 {
		goto H
	}
	b5 = c
	b6 = a6
	b7 = k
	b8 = a7
	b9 = a8
	ca = a9
	cb = ba
	cc = d
	cd = bb
	ce = bc
	cf = bd
	ct = bl
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(u == 5) != 0 {
		goto J
	}
K:
	fq = m.G1
	if fq == 0 {
		goto L
	}
	m.StepsLeft = b
	return
f:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 52
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fA = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c = cz
	n = cA
	k = cB
	g = cC
	e = cD
	N = cJ
	bm = cE
	bn = cF
	U = cG
	an = cH
	V = cI
	bg = fA
	goto g
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = K
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 52
	m.StepsLeft = b
	return
h:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	u = cQ
	goto i
j:
	cS = m.G0
	bo = cS - 16
	m.G0 = bo
	O = base.B2i32(224 < uint32(n))
	d = bo
	goto k
l:
	if O == 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bh = base.I64_extend_i32_u(n)
	au = 63 - base.I32_wrap_i64(base.I64_clz(bh-1))
	Z = int32(1) << (uint(au) % 32)
	av = n - Z
	bu = 2
	aw = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(av)*30618)>>15)) + bu
	cX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32((cX-P)>>(uint(bu)%32)) < uint32(aw) {
		aX = av
		aY = g
		aZ = e
		a0 = N
		a1 = P
		a2 = aw
		a3 = au
		a4 = Z
		bk = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bv = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = P + aw<<(uint(bv)%32)
	aa = av
	o = Z<<(uint(bv)%32) + k
	h = P
	Q = d + 8
	l = au
	p = Z
	t = bh
	goto m
M:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if n == W {
		aP = n
		aQ = g
		aR = W
		aS = N
		aT = O
		aU = U
		aV = an
		aW = V
		bj = bg
		goto c
	}
	ao = c + 4
	ap = n
	aq = W
	bp = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(ap<<2+k-4))))
	if aq == 0 {
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	X = cU
	bq = 0
	cm = cl
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	cn = fB*1000000000 + cm
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(cn)
	br = X + 4
	co = int64(uint64(cn) >> 32)
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bq + 1
	if uint32(ar) < uint32(bs) {
		X = br
		bq = ar
		cm = co
		goto P
	}
	Y = bs
	bt = br
	as = ar
	am = co
Q:
	if am != 0 {
		goto R
	}
S:
	at = ap - 1
	if at == 0 {
		aP = at
		aQ = Y
		aR = bt
		aS = N
		aT = as
		aU = U
		aV = ao
		aW = V
		bj = am
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = at
	aq = cW
	bp = as
	goto N
O:
	Y = 0
	bt = aq
	as = bp
	am = cl
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*uint32)(unsafe.Add(a, uint32(cV+Y<<2))) = uint32(am)
	goto S
n:
	m.StepsLeft = b - 1
	Fn9238(m, Q, aa, o, g, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		z = c
		A = aa
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = Q
		I = l
		J = p
		L = t
		K = 0
		goto a
	}
	goto o
p:
	ax = g + l<<3
	c1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(t*30618)>>15))+2) < uint32(c1+c2) {
		a6 = ax
		a7 = g
		a8 = e
		a9 = o
		ba = h
		bb = Q
		bc = l
		bd = p
		bl = t
		goto E
	}
	ab = ax
	v = d + 8
	goto q
r:
	R = 0
	c4 = m.G1
	if c4 == 2 {
		goto T
	}
	S = c
	ac = v
	ad = ab
	ay = e
	bx = R
	by = R
	bz = R
	bA = R
U:
	dh = m.G1
	if dh == 2 {
		goto V
	}
	bB = R
W:
	do = m.G1
	if do == 0 {
		goto X
	}
	ae = ac
	af = ad
	aA = bx
	aB = by
	aC = bz
	aD = bA
Y:
	du = m.G1
	bD = 0
	if base.B2i32(du == bD)|base.B2i32(bB == bD) != 0 {
		goto Z
	}
aa:
	dw = m.G1
	if dw == 0 {
		goto ab
	}
b:
	bF = 1
	dI = m.G1
	if dI == bF {
		z = c
		A = ab
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = v
		I = l
		J = p
		L = t
		K = bF
		goto a
	}
	goto s
T:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 32
	c8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	de = *(*int32)(unsafe.Add(a, uint32(q)+20))
	df = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	S = c9
	ac = da
	ad = db
	ay = dc
	bx = dg
	by = dd
	bz = de
	bA = df
	goto U
ac:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = aA
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 32
	goto b
V:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bB = dn
	goto W
X:
	az = 4
	bC = S + az
	dp = *(*int32)(unsafe.Add(a, uint32(bC)))
	dq = *(*int32)(unsafe.Add(a, uint32(ac+az)))
	dr = *(*int32)(unsafe.Add(a, uint32(ad+az)))
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = dt
	af = ds
	aA = dr
	aB = bC
	aC = dp
	aD = dq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9233(m, aC, aD, ae, aA, af, ay)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ac
	}
	goto aa
ab:
	aE = ae + af
	if aE != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto b
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	aF = aE
	aG = dx + aE<<2 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dy != 0 {
		goto ag
	}
	bE = aF - 1
	if bE != 0 {
		aF = bE
		aG = aG - 4
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bG = 2
	ag = base.I32_wrap_i64(int64(uint64(int64(30618)<<(uint(base.I64_extend_i32_u(l))%64))>>15)) + bG
	dK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32((dK-h)>>(uint(bG)%32)) < uint32(ag) {
		b5 = c
		b6 = ag
		b7 = k
		b8 = g
		b9 = e
		ca = o
		cb = h
		cc = d
		cd = v
		ce = l
		cf = p
		ct = t
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + ag<<2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	aH = ag
	goto u
v:
	m.StepsLeft = b - 1
	Fn9238(m, d, p, k, g, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		z = c
		A = aH
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = v
		I = l
		J = p
		L = t
		K = 2
		goto a
	}
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ah) < uint32(aI) {
		goto ah
	}
	s = aI
	aK = ah
ai:
	if s == 0 {
		goto d
	}
	bI = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(d+bI)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	if s != 1 {
		goto aj
	}
	bP = j
	bQ = j
ak:
	bR = bQ << 2
	bS = ai + bR
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(bR+bJ))))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	cs = fG + (fH + base.I64_extend_i32_u(bP))
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(cs)
	ak = base.B2i32(4294967295 < uint64(cs))
al:
	if uint32(aK) <= uint32(s) {
		aO = ak
		goto e
	}
	if ak == 0 {
		aO = ak
		goto e
	}
	al = ai + s<<2
	aN = s + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	bi = fI + 1
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(bi)
	if bi != 4294967296 {
		goto an
	}
	if uint32(aN) < uint32(aK) {
		al = al + 4
		aN = aN + 1
		goto am
	}
an:
	aO = base.B2i32(bi == 4294967296)
e:
	if aO == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + bU
	*(*int32)(unsafe.Add(a, uint32(ai+bT<<2))) = bU
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto y
ah:
	bH = (aI - ah) << 2
	if bH != 0 {
		goto ao
	}
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	s = aJ
	aK = aJ
	goto ai
ao:
	dO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	base.MemoryFill(m, dO+ah<<2, int32(0), bH)
	goto ap
aj:
	T = ai
	aj = bJ
	bK = j
	bL = j
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	cp = fC + (fD + base.I64_extend_i32_u(bK))
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(cp)
	bM = 4
	bN = T + bM
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(aj+bM))))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	cq = 4294967295
	cr = fE + (fF + base.I64_extend_i32_u(base.B2i32(uint64(cq) < uint64(cp))))
	*(*uint32)(unsafe.Add(a, uint32(bN))) = uint32(cr)
	aL = base.B2i32(uint64(cq) < uint64(cr))
	bO = 8
	aM = bL + 2
	if s&-2 != aM {
		T = T + bO
		aj = aj + bO
		bK = aL
		bL = aM
		goto aq
	}
	if s&1 == 0 {
		ak = aL
		goto al
	}
	bP = aL
	bQ = aM
	goto ak
z:
	m.G0 = d + 16
	m.StepsLeft = b
	return
B:
	bV = 0
	dR = m.G1
	if dR == 2 {
		goto ar
	}
	bW = bV
as:
	dY = m.G1
	if dY == 2 {
		goto at
	}
	bX = bV
au:
	d5 = m.G1
	if d5 == 0 {
		goto av
	}
	a5 = bW
aw:
	d7 = m.G1
	bY = 0
	if base.B2i32(d7 == bY)|base.B2i32(bX == bY) != 0 {
		goto ax
	}
ay:
	ea = m.G1
	if ea == 0 {
		goto az
	}
aA:
	el = m.G1
	if el == 1 {
		z = c
		A = aX
		B = k
		C = aY
		D = aZ
		E = a0
		F = a1
		G = d
		H = a2
		I = a3
		J = a4
		L = bk
		K = 3
		goto a
	}
	goto C
ar:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bW = dX
	goto as
aB:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bZ
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a5
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bZ
	goto aA
at:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bX = d4
	goto au
av:
	d6 = m.G0
	w = d6 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(w))) = 16788747
	a5 = w
	goto aw
ax:
	m.StepsLeft = b - 1
	d8 = Fn9710(m, 18698112, 17008085, a5)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b0 = 0
	eo = m.G1
	if eo == 2 {
		goto aC
	}
	b1 = b0
aD:
	ev = m.G1
	if ev == 2 {
		goto aE
	}
	b2 = b0
aF:
	eC = m.G1
	if eC == 0 {
		goto aG
	}
	be = b1
aH:
	eE = m.G1
	b3 = 0
	if base.B2i32(eE == b3)|base.B2i32(b2 == b3) != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
aL:
	eS = m.G1
	if eS == 1 {
		z = c
		A = a6
		B = k
		C = a7
		D = a8
		E = a9
		F = ba
		G = d
		H = bb
		I = bc
		J = bd
		L = bl
		K = 4
		goto a
	}
	goto G
aC:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto aD
aM:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = be
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + b4
	goto aL
aE:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b2 = eB
	goto aF
aG:
	eD = m.G0
	x = eD - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 190
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16807086
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16906772
	*(*int32)(unsafe.Add(a, uint32(x))) = 16958692
	be = x
	goto aH
aI:
	m.StepsLeft = b - 1
	eF = Fn9710(m, 18698112, 17008085, be)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cg = 0
	eV = m.G1
	if eV == 2 {
		goto aN
	}
	ch = cg
aO:
	e2 = m.G1
	if e2 == 2 {
		goto aP
	}
	ci = cg
aQ:
	e9 = m.G1
	if e9 == 0 {
		goto aR
	}
	bf = ch
aS:
	fb = m.G1
	cj = 0
	if base.B2i32(fb == cj)|base.B2i32(ci == cj) != 0 {
		goto aT
	}
aU:
	fe = m.G1
	if fe == 0 {
		goto aV
	}
aW:
	fp = m.G1
	if fp == 1 {
		z = b5
		A = b6
		B = b7
		C = b8
		D = b9
		E = ca
		F = cb
		G = cc
		H = cd
		I = ce
		J = cf
		L = ct
		K = 5
		goto a
	}
	goto K
aN:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ch = e1
	goto aO
aX:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + ck
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bf
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + ck
	goto aW
aP:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ci = e8
	goto aQ
aR:
	fa = m.G0
	y = fa - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(y))) = 16788747
	bf = y
	goto aS
aT:
	m.StepsLeft = b - 1
	fc = Fn9710(m, 18698112, 17008085, bf)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, x, y, z, A, d, B, C, D, E, i, c, n, o, F int32
	var G, H, I, J, K, L, p, N, O, j, P, e, k, f, Q, q int32
	var R, S, l, T, r, s, U, V, W, X, Y, Z, g, aa, ab, ac int32
	var t, u, v, ad int64
	h = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	i = l0
	c = l1
	n = h
	o = h
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = h
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	e = i
	k = n
	f = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	l = e
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = B
	c = C
	n = E
	o = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = b
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = L
	goto d
e:
	O = m.G0
	j = O - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	e = P
	k = j + 8
	f = j
	goto f
g:
	m.StepsLeft = b - 1
	R = Fn9597(m, e, 1, k)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	l = R
	goto h
i:
	if l != 0 {
		goto k
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	t = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = 1000000000
	v = base.I64_div_u_s(t, u)
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	ad = t - v*u
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ad)
	s = r
l:
	m.G0 = f + 16
	m.StepsLeft = b
	return s
k:
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	s = -1
	goto l
}
