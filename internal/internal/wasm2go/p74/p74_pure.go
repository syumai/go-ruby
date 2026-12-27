package p74

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p64"
	"math"
	"unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var d, i, N, ar, as, D, E, O, j, bc, bd, be, bf, bg, bh, bi int32
	var k, bj, bk, at, P, f, bl, Q, bm, bn, bo, bp, R, au, F, S int32
	var bq, av, br, bs, T, bt, aw, ax, ay, U, V, W, az, bu, X, Y int32
	var Z, bv, bw, aA, aB, g, aa, ab, l, bx, by, ac, p, bz, ad, ae int32
	var bA, aC, aD, aE, G, af, ag, ah, ai, aj, bB, aF, bC, bD, ak, H int32
	var q, r, n, o, bE, I, J, bF, aG, bG, bH, bI, bJ, bK, al, bL int32
	var bM, bN, K, am, aH, bO, bP, bQ, bR, bS, bT, bU, aI, bV, bW, an int32
	var bX, aJ, aK, bY, bZ, aL, b0, b1, b2, b3, b4, b5, b6, ao, b7, b8 int32
	var b9, aM, ca, ap, cb, aN, aO, aP, cc, aQ, aR, aS, aT, cd, aU, s int32
	var t, u, ce, aV, aW, L, v, cf, cg, ch, aq, ci, cj, ck, aX, cl int32
	var w, x, y, z, A, B, C, cm, cn, co, cp, cq, cr, e, cs, ct int32
	var cu int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	d = l0
	i = l1
	N = l2
	ar = h
	as = h
	D = h
	E = h
	O = h
	j = h
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	k = h
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	P = ar
	f = as
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	F = P
	S = O
l:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(k == av) != 0 {
		goto m
	}
	T = S
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	ax = F
	ay = j
p:
	U = ax
	V = T
	W = ay
q:
	az = 0
	bu = m.G1
	if bu == az {
		g = U
		aa = V
		ab = W
		l = az
		goto r
	}
	X = U
	Y = V
	Z = W
b:
	bv = m.G1
	if bv != 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = bw
	aB = 1
t:
	g = X
	aa = Y
	ab = aA
	l = aB
r:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	aC = l
	aD = D
	aE = E
v:
	G = aC
	af = g
	ag = aD
	ah = aE
	ai = aa
	aj = ab
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	ak = G
	H = af
	q = ag
	r = ah
	n = ai
	o = aj
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	I = q
	J = r
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	ap = o
E:
	cb = m.G1
	if cb == 0 {
		s = I
		t = J
		u = ap
		goto c
	}
	aN = I
	aO = J
	aP = ap
F:
	cc = m.G1
	if cc != 0 {
		goto G
	}
	aQ = 6
H:
	aR = aN
	aS = aQ
	aT = aP
I:
	cd = m.G1
	if cd != 0 {
		goto J
	}
	aU = 4598323
K:
	s = aU
	t = aS
	u = aT
c:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	L = ak
	v = H
M:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	aq = L
O:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aX = v
Q:
	cl = m.G1
	if cl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = a3
	i = bb
	N = a4
	ar = a5
	as = a6
	D = a7
	E = a8
	O = a9
	j = ba
	goto f
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = C
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 36
	m.StepsLeft = b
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
	at = bk - 16
	m.G0 = at
	P = base.B2i32(d <= 0)
	f = at
	goto j
k:
	if P == 0 {
		goto S
	}
	R = 0
	if d < R {
		G = d
		af = R
		ag = D
		ah = E
		ai = O
		aj = j
		goto w
	}
	au = 2
	U = R
	V = au
	W = au
	goto q
T:
	F = bm
	S = Q
	goto l
S:
	Q = 2
	bm = *(*int32)(unsafe.Add(a, uint32(d<<(uint(Q)%32)+i-4)))
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	bp = Fn6141(m, bo)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto T
	}
	X = d
	Y = Q
	Z = j
	goto b
m:
	m.StepsLeft = b - 1
	br = Fn2856(m, F)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		w = d
		x = F
		y = D
		z = E
		A = S
		B = j
		C = 0
		goto a
	}
	T = br
	goto n
o:
	aw = d - 1
	if aw != 0 {
		X = aw
		Y = T
		Z = j
		goto b
	}
	ax = 0
	ay = 2
	goto p
s:
	aA = Z
	aB = d
	goto t
u:
	if uint32(g) <= uint32(l) {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(i+l<<2)))
	ac = by
	p = l + 1
V:
	if uint32(g) <= uint32(p) {
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p<<2+i)))
	ad = bz
	ae = p + 1
X:
	bA = base.B2i32(ae == g)
	if ae == g {
		ak = bA
		H = g
		q = ad
		r = ac
		n = aa
		o = ab
		goto A
	}
	aC = g
	aD = ad
	aE = ac
	goto v
U:
	ac = 2
	p = l
	goto V
W:
	ad = 2
	ae = p
	goto X
x:
	m.StepsLeft = b - 1
	Fn6149(m, G, 0, 3)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bC = m.G1
	if bC == aF {
		w = G
		x = af
		y = ag
		z = ah
		A = ai
		B = aj
		C = aF
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	switch H {
	case 0:
	case 1:
		aN = q
		aO = r
		aP = o
		goto F
	case 2:
		aR = q
		aS = r
		aT = o
		goto I
	default:
		s = q
		t = r
		u = o
		goto c
	}
	I = 4598323
	J = 6
	goto C
D:
	aG = 0
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	K = 16908839
	am = 11
	aH = aG
Z:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	aI = aG
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	an = aH
ad:
	bX = m.G1
	aJ = 0
	if base.B2i32(bX == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ae
	}
	aL = K
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		w = ak
		x = H
		y = I
		z = J
		A = n
		B = o
		C = 2
		goto a
	}
	ap = aM
	goto E
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	bM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	K = bL
	am = bM
	aH = bN
	goto Z
ah:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aK
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = K
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aM = 0
	goto d
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto ab
ac:
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	an = bW
	goto ad
ae:
	aK = 0
	m.StepsLeft = b - 1
	bY = Fn5245(m, an, K, am, aK)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	aL = bY
	goto af
ag:
	aM = aL
	goto d
G:
	aQ = aO
	goto H
J:
	aU = aR
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	aV = 2
	if n != aV {
		goto ai
	}
	aW = aV
aj:
	L = f + 4
	v = aW
	goto M
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	aW = 3
	goto aj
N:
	m.StepsLeft = b - 1
	cg = Fn192(m, v, L, f)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		w = L
		x = v
		y = s
		z = t
		A = n
		B = u
		C = 3
		goto a
	}
	aq = cg
	goto O
P:
	m.StepsLeft = b - 1
	cj = Fn311(m, N, aq, s)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		w = aq
		x = v
		y = s
		z = t
		A = n
		B = u
		C = 4
		goto a
	}
	aX = cj
	goto Q
R:
	m.G0 = f + 16
	m.StepsLeft = b
	return aX
}
func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a4, a5, a6, a7, a8, c, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var d, e, O, av, aw, E, F, P, j, bi, bj, bk, bl, bm, bn, bo int32
	var k, bp, bq, ax, Q, g, br, R, bs, bt, bu, bv, S, ay, G, T int32
	var bw, az, bx, by, U, bz, aA, aB, aC, V, W, X, aD, bA, Y, Z int32
	var aa, bB, bC, aE, aF, h, ab, ac, l, bD, bE, ad, q, aG, bF, ae int32
	var af, ag, bG, aH, aI, aJ, aK, H, ah, ai, aj, ak, al, am, bH, aL int32
	var bI, bJ, an, ao, n, r, s, o, p, bK, I, J, bL, aM, bM, bN int32
	var bO, bP, bQ, ap, bR, bS, bT, K, aq, aN, bU, bV, bW, bX, bY, bZ int32
	var b0, aO, b1, b2, ar, b3, aP, aQ, b4, b5, aR, b6, b7, b8, b9, ca int32
	var cb, cc, as, cd, ce, cf, aS, cg, at, ch, aT, aU, aV, ci, aW, aX int32
	var aY, aZ, cj, a0, t, u, v, ck, a1, a2, L, N, cl, cm, cn, au int32
	var co, cp, cq, a3, cr, w, x, y, z, A, B, C, D, cs, ct, cu int32
	var cv, cw, cx, f, cy, cz, cA int32
	i = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	d = l0
	e = l1
	O = l2
	av = i
	aw = i
	E = i
	F = i
	P = i
	j = i
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	k = i
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	Q = av
	g = aw
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	G = Q
	T = P
l:
	bw = m.G1
	az = 0
	if base.B2i32(bw == az)|base.B2i32(k == az) != 0 {
		goto m
	}
	U = T
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	aB = G
	aC = j
p:
	V = aB
	W = U
	X = aC
q:
	aD = 0
	bA = m.G1
	if bA == aD {
		h = V
		ab = W
		ac = X
		l = aD
		goto r
	}
	Y = V
	Z = W
	aa = X
b:
	bB = m.G1
	if bB != 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = bC
	aF = 1
t:
	h = Y
	ab = Z
	ac = aE
	l = aF
r:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	aH = l
	aI = e
	aJ = E
	aK = F
v:
	H = aH
	ah = aI
	ai = h
	aj = aJ
	ak = aK
	al = ab
	am = ac
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	an = H
	ao = ah
	n = ai
	r = aj
	s = ak
	o = al
	p = am
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	I = r
	J = s
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	at = p
E:
	ch = m.G1
	if ch == 0 {
		t = I
		u = J
		v = at
		goto c
	}
	aT = I
	aU = J
	aV = at
F:
	ci = m.G1
	if ci != 0 {
		goto G
	}
	aW = 6
H:
	aX = aT
	aY = aW
	aZ = aV
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	a0 = 4598323
K:
	t = a0
	u = aY
	v = aZ
c:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	L = an
	N = ao
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	au = L
O:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	a3 = n
Q:
	cr = m.G1
	if cr == 0 {
		goto R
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
	c = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = a9
	e = bh
	O = ba
	av = bb
	aw = bc
	E = bd
	F = be
	P = bf
	j = bg
	goto f
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = D
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = C
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
	m.StepsLeft = b
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	k = bo
	goto h
i:
	bq = m.G0
	ax = bq - 16
	m.G0 = ax
	Q = base.B2i32(d <= 0)
	g = ax
	goto j
k:
	if Q == 0 {
		goto S
	}
	S = 0
	if d < S {
		H = d
		ah = e
		ai = S
		aj = E
		ak = F
		al = P
		am = j
		goto w
	}
	ay = 2
	V = S
	W = ay
	X = ay
	goto q
T:
	G = bs
	T = R
	goto l
S:
	R = 2
	bs = *(*int32)(unsafe.Add(a, uint32(d<<(uint(R)%32)+e-4)))
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	m.StepsLeft = b - 1
	bv = Fn6141(m, bu)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto T
	}
	Y = d
	Z = R
	aa = j
	goto b
m:
	m.StepsLeft = b - 1
	bx = Fn2856(m, G)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		w = d
		x = e
		y = G
		z = E
		A = F
		B = T
		C = j
		D = 0
		goto a
	}
	U = bx
	goto n
o:
	aA = d - 1
	if aA != 0 {
		Y = aA
		Z = U
		aa = j
		goto b
	}
	aB = 0
	aC = 2
	goto p
s:
	aE = aa
	aF = d
	goto t
u:
	if uint32(h) <= uint32(l) {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+l<<2)))
	ad = bE
	q = l + 1
V:
	if uint32(h) <= uint32(q) {
		goto W
	}
	aG = q<<2 + e
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	ae = aG
	af = bF
	ag = q + 1
X:
	bG = base.B2i32(ag == h)
	if ag == h {
		an = bG
		ao = ae
		n = h
		r = af
		s = ad
		o = ab
		p = ac
		goto A
	}
	aH = h
	aI = ae
	aJ = af
	aK = ad
	goto v
U:
	ad = 2
	q = l
	goto V
W:
	ae = e
	af = 2
	ag = q
	goto X
x:
	m.StepsLeft = b - 1
	Fn6149(m, H, 0, 3)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bI = m.G1
	if bI == aL {
		w = H
		x = ah
		y = ai
		z = aj
		A = ak
		B = al
		C = am
		D = aL
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	switch n {
	case 0:
	case 1:
		aT = r
		aU = s
		aV = p
		goto F
	case 2:
		aX = r
		aY = s
		aZ = p
		goto I
	default:
		t = r
		u = s
		v = p
		goto c
	}
	I = 4598323
	J = 6
	goto C
D:
	aM = 0
	bM = m.G1
	if bM == 2 {
		goto Y
	}
	K = 16909229
	aq = 26
	aN = aM
Z:
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	aO = aM
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	ar = aN
ad:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(aO == aP) != 0 {
		goto ae
	}
	aR = K
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		w = an
		x = ao
		y = n
		z = I
		A = J
		B = o
		C = p
		D = 2
		goto a
	}
	at = aS
	goto E
Y:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	K = bR
	aq = bS
	aN = bT
	goto Z
ah:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aQ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(as))) = K
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aS = 0
	goto d
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aO = b0
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = b2
	goto ad
ae:
	aQ = 0
	m.StepsLeft = b - 1
	b4 = Fn5245(m, ar, K, aq, aQ)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ah
	}
	aR = b4
	goto af
ag:
	aS = aR
	goto d
G:
	aW = aU
	goto H
J:
	a0 = aX
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	a1 = 2
	if o == a1 {
		goto ai
	}
	a2 = 3
aj:
	L = a2
	N = g + 4
	goto M
ai:
	a2 = a1
	goto aj
N:
	m.StepsLeft = b - 1
	cm = Fn192(m, L, N, g)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		w = L
		x = N
		y = n
		z = t
		A = u
		B = o
		C = v
		D = 3
		goto a
	}
	au = cm
	goto O
P:
	m.StepsLeft = b - 1
	cp = Fn337(m, O, au, t)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		w = au
		x = N
		y = n
		z = t
		A = u
		B = o
		C = v
		D = 4
		goto a
	}
	a3 = cp
	goto Q
R:
	m.G0 = g + 16
	m.StepsLeft = b
	return a3
}
func Fn321(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, c, V, x, W int32
	var y, aN, aO, aP, aQ, aR, aS, aT, h, aU, aV, X, aW, z, f, aX int32
	var Y, I, aY, Z, aZ, a0, a1, d, a2, a3, aa, a4, g, a5, a6, v int32
	var a7, ab, a8, a9, ba, bb, bc, bd, be, e, J, ac, ad, A, bf, K int32
	var ae, bg, bh, af, ag, B, bi, L, ah, bj, bk, ai, aj, ak, N, al int32
	var bl, bm, am, bn, bo, O, an, bp, C, r, bq, br, P, ao, D, ap int32
	var bs, bt, E, bu, aq, bv, bw, F, bx, ar, by, w, bz, bA, bB, Q int32
	var bC, G, bD, bE, bF, bG, H, as, bH, at, au, bI, i, j, k, l int32
	var n, bJ, bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	var bS, t, bT, R, S, bU, av, o, T, aw, ax, ay, az, aA, aB, aC float64
	var U, p float64
	u = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	V = u
	x = u
	W = u
	y = u
	t = float64(0)
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	h = u
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	z = V
	f = W
j:
	aX = m.G1
	if z != 0 {
		goto k
	}
	Y = 1
l:
	I = 0
	aY = m.G1
	if base.B2i32(aY == I)|base.B2i32(h == I) != 0 {
		goto m
	}
	Z = I
n:
	if Z != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	d = z
r:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	g = y
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	v = x
v:
	a7 = m.G1
	if v != 0 {
		goto w
	}
	ab = 1
x:
	if ab != 0 {
		goto y
	}
	S = t
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	av = S
B:
	o = av
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	C = v
	r = g
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	E = C
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	F = E
I:
	bx = m.G1
	if bx == 0 {
		goto J
	}
	ar = F
K:
	by = m.G1
	if base.B2i32(by == 0)&base.B2i32(uint32(d) < 2) != 0 {
		H = c
		goto b
	}
	w = ar
c:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	Q = c
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	G = Q
	U = o
O:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	H = G
b:
	as = 1
	bH = m.G1
	if bH != 0 {
		goto S
	}
	at = r<<(uint(as)%32) | as
T:
	au = at
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bS = *(*float64)(unsafe.Add(a, uint32(q)+20))
	c = aI
	V = aJ
	x = aK
	W = aL
	y = aM
	t = bS
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(s)+20)) = p
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 28
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto h
i:
	aV = m.G0
	X = aV - 16
	m.G0 = X
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = base.B2i32(aW&128 == 0)
	f = X
	goto j
k:
	Y = aX
	goto l
m:
	Z = Y
	goto n
o:
	m.StepsLeft = b - 1
	Fn315(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = c
		j = z
		k = x
		l = y
		p = t
		n = 0
		goto a
	}
	goto p
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = a1
	goto r
s:
	m.StepsLeft = b - 1
	a3 = Fn316(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a4 = m.G1
	if a4 == aa {
		i = c
		j = d
		k = x
		l = y
		p = t
		n = aa
		goto a
	}
	g = a3
	goto t
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = a6 & 128
	goto v
w:
	ab = a7
	goto x
y:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	R = t
X:
	ba = m.G1
	if ba == 0 {
		o = R
		goto C
	}
	S = R
	goto z
W:
	m.StepsLeft = b - 1
	bT = Fn320(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = c
		j = d
		k = v
		l = g
		p = t
		n = 2
		goto a
	}
	R = bT
	goto X
A:
	m.StepsLeft = b - 1
	bU = Fn320(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		i = c
		j = d
		k = v
		l = g
		p = S
		n = 3
		goto a
	}
	av = bU
	goto B
D:
	be = m.G0
	e = be - 16
	m.G0 = e
	T = base.F64_convert_i32_s(g - 3)
	if base.F64_gt(o, T) != 0 {
		goto Y
	}
	aw = base.F64_floor(base.F64_div(base.F64_add(T, float64(-1.86721625e+06)), float64(36524.25)))
	ax = base.F64_sub(base.F64_add(aw, base.F64_convert_i32_s(g-2)), base.F64_floor(base.F64_mul(aw, float64(0.25))))
Z:
	ay = base.F64_add(ax, float64(1524))
	az = float64(365.25)
	aA = base.F64_floor(base.F64_div(base.F64_add(ay, float64(-122.1)), az))
	if base.F64_le(base.F64_floor(base.F64_div(base.F64_sub(ay, base.F64_floor(base.F64_mul(aA, az))), float64(30.6001))), float64(13)) != 0 {
		goto aa
	}
	aB = float64(-4715)
ab:
	J = base.I32_trunc_sat_f64_s(base.F64_add(aA, aB))
	ac = 1
	ad = J + ac
	A = ac
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bf = Fn342(m, ad, 1, A, o, e+12, e+8, e+4, e)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto ad
	}
ae:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = K + 3
	if K <= -4 {
		goto af
	}
	bh = base.I32_rem_u_s(ae, int32(7))
	af = bh
ag:
	ag = ae - af
	if g < ag {
		goto ah
	}
	aj = ag
	ak = ad
ai:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ak
	N = g - aj
	if N < 0 {
		goto aj
	}
	bm = base.I32_div_u_s(N, int32(7))
	am = bm
ak:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = am + 1
	if g <= -2 {
		goto al
	}
	bo = base.I32_rem_u_s(g+1, int32(7))
	O = bo
am:
	if O != 0 {
		goto an
	}
	an = 7
ao:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = an
	m.G0 = e + 16
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = base.B2i32(d == 0)
	r = bp
	goto E
Y:
	ax = T
	goto Z
aa:
	aB = float64(-4716)
	goto ab
ad:
	if A != 30 {
		A = A + 1
		goto ac
	}
	goto ae
af:
	bg = base.I32_rem_u_s(-4-K, int32(7))
	af = 6 - bg
	goto ag
ah:
	B = 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bi = Fn342(m, J, 1, B, o, e+12, e+8, e+4, e)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto aq
	}
ar:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = L + 3
	if L <= -4 {
		goto as
	}
	bk = base.I32_rem_u_s(ah, int32(7))
	ai = bk
at:
	aj = ah - ai
	ak = J
	goto ai
aq:
	if B != 30 {
		B = B + 1
		goto ap
	}
	goto ar
as:
	bj = base.I32_rem_u_s(-4-L, int32(7))
	ai = 6 - bj
	goto at
aj:
	al = -1
	bl = base.I32_div_u_s(N^al, int32(7))
	am = bl ^ al
	goto ak
al:
	bn = base.I32_rem_u_s(-2-g, int32(7))
	O = 6 - bn
	goto am
an:
	an = O
	goto ao
F:
	if C != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C
	ap = br & 31
au:
	switch ap - 10 {
	case 0:
		w = D
		goto c
	default:
	case 5:
		goto av
	case 11:
		ar = D
		goto K
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	E = bt
	goto G
av:
	bs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bs == 1 {
		H = c
		goto b
	}
	w = D
	goto c
d:
	P = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(P)%32)&43 != 0 {
		goto ax
	}
	ao = 0
ay:
	if ao != 0 {
		goto aw
	}
	D = P
	ap = d&1 | 20
	goto au
ax:
	ao = base.B2i32(uint32(P) <= 5)
	goto ay
H:
	aq = 1
	m.StepsLeft = b - 1
	bv = Fn6295(m, d, E, aq, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == aq {
		i = c
		j = d
		k = E
		l = r
		p = o
		n = 4
		goto a
	}
	F = bv
	goto I
J:
	if F == 0 {
		w = F
		goto c
	}
	H = c
	goto b
L:
	m.StepsLeft = b - 1
	bA = Fn323(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = c
		j = d
		k = w
		l = r
		p = o
		n = 5
		goto a
	}
	Q = bA
	goto M
N:
	if Q != 0 {
		goto az
	}
	aC = float64(-1)
aA:
	G = f + 12
	U = aC
	goto O
az:
	aC = float64(1)
	goto aA
P:
	m.StepsLeft = b - 1
	Fn352(m, d, r, U, G)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = G
		j = d
		k = w
		l = r
		p = U
		n = 6
		goto a
	}
	goto Q
R:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = bG
	goto U
S:
	at = H
	goto T
V:
	m.G0 = f + 16
	m.StepsLeft = b
	return au
}
func Fn522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a5, a6, a7, a8, a9, r, ba, bb, bc, bd, be, p, k, Y, Z int32
	var aa, bf, bg, bh, bi, bj, bk, bl, c, bm, bn, ab, bo, z, d, q int32
	var bp, ac, bq, br, S, bs, bt, s, ad, bu, ae, bv, bw, bx, by, bz int32
	var bA, bB, e, bC, bD, bE, bF, bG, bH, bI, af, bJ, ag, bK, bL, ah int32
	var ai, bM, aj, bN, bO, ak, A, bP, bQ, bR, bS, bT, bU, al, bV, bW int32
	var bX, bY, bZ, am, an, b0, B, b1, b2, l, b3, ao, b4, b5, C, b6 int32
	var b7, ap, b8, b9, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck int32
	var cl, aq, cm, ar, cn, co, as, at, cp, au, cq, cr, av, D, cs, ct int32
	var cu, cv, cw, cx, aw, cy, cz, cA, cB, cC, ax, cD, E, cE, cF, t int32
	var cG, ay, cH, cI, F, cJ, G, u, az, cK, cL, v, cM, aA, cN, cO int32
	var H, cP, cQ, cR, cS, cT, cU, cV, cW, cX, I, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, aB, c6, c7, aC, c8, c9, da, db, dc, dd, aD, de, df int32
	var dg, dh, di, aE, dj, w, dk, dl, aF, aG, J, K, dm, L, dn, T int32
	var do, dp, dq, dr, ds, aH, dt, du, N, aI, dv, dw, dx, dy, dz, dA int32
	var dB, aJ, dC, aK, n, aL, dD, dE, dF, aM, dG, dH, U, dI, aN, dJ int32
	var dK, dL, dM, dN, dO, dP, aO, dQ, dR, dS, aP, dT, aQ, dU, O, dV int32
	var V, dW, dX, dY, dZ, d0, aR, d1, d2, P, aS, d3, d4, d5, d6, d7 int32
	var d8, d9, aT, ea, aU, o, aV, eb, ec, ed, aW, ee, ef, W, eg, aX int32
	var eh, ei, ej, ek, el, em, en, aY, eo, ep, eq, aZ, er, a0, es, a1 int32
	var et, a2, eu, Q, X, ev, ew, ex, a3, ey, a4, R, ez, g, h, i int32
	var j, eA, eB, eC, eD, eE, eF, x, eG, eH, eI int32
	y = 0
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	p = l0
	k = l1
	Y = y
	Z = y
	aa = y
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	c = y
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	z = Y
	d = Z
	q = aa
q:
	bp = m.G1
	ac = 0
	if base.B2i32(bp == ac)|base.B2i32(c == ac) != 0 {
		goto r
	}
	S = z
s:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto t
	}
	s = base.B2i32(S != 6)
u:
	if s != 0 {
		goto v
	}
	ad = 1
w:
	if ad != 0 {
		goto x
	}
	G = p
	u = k
	az = s
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	v = az
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(c == 5) != 0 {
		goto B
	}
	H = G
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
E:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 6) != 0 {
		goto F
	}
	w = u
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	aF = H
I:
	aG = aF
	J = w
	K = v
J:
	dm = m.G1
	if dm != 0 {
		goto K
	}
	L = d + 12
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(c == 7) != 0 {
		goto M
	}
	aQ = L
N:
	dU = m.G1
	if dU != 0 {
		goto O
	}
	O = d + 8
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 8) != 0 {
		goto Q
	}
	a0 = O
R:
	es = m.G1
	if es == 0 {
		goto S
	}
	Q = a0
	X = J
T:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 9) != 0 {
		goto U
	}
	a3 = Q
V:
	ey = m.G1
	if ey == 0 {
		goto W
	}
	a4 = q
X:
	R = a4
b:
	ez = m.G1
	if ez == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	be = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = ba
	k = be
	Y = bb
	Z = bc
	aa = bd
	goto m
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = j
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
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
	c = bl
	goto o
p:
	bn = m.G0
	ab = bn - 16
	m.G0 = ab
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	z = bo
	d = ab
	q = 0
	goto q
r:
	m.StepsLeft = b - 1
	bq = Fn4051(m, k, z)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = p
		h = k
		i = z
		j = 0
		goto a
	}
	S = bq
	goto s
t:
	s = S
	goto u
v:
	ad = bs
	goto w
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(c == 1) != 0 {
		goto Z
	}
	B = p
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	l = s
ac:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(c == 2) != 0 {
		goto ad
	}
	C = B
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 3) != 0 {
		goto ah
	}
	E = C
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	t = k
ak:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 4) != 0 {
		goto al
	}
	F = E
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	G = F
	u = t
	az = l
	goto y
Z:
	ae = 0
	bv = m.G1
	if bv == 2 {
		goto ao
	}
	e = p
ap:
	bC = m.G1
	if bC == 2 {
		goto aq
	}
	af = ae
ar:
	bJ = m.G1
	if bJ != 0 {
		goto as
	}
	ag = base.B2i32(e == 0)
at:
	bK = m.G1
	if bK == 0 {
		goto au
	}
av:
	bM = m.G1
	aj = 0
	if base.B2i32(bM == aj)|base.B2i32(af == aj) != 0 {
		goto aw
	}
	ak = e
ax:
	A = ak
c:
	bP = m.G1
	if bP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b0 = m.G1
	if b0 == an {
		g = p
		h = k
		i = s
		j = an
		goto a
	}
	B = am
	goto aa
ao:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto ap
az:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + al
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + al
	am = 0
	goto e
aq:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	af = bI
	goto ar
as:
	ag = ae
	goto at
au:
	if ag != 0 {
		A = e
		goto c
	}
	if e&3 != 0 {
		A = e
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = bL & 31
	if int32(1)<<(uint(ah)%32)&1098768 != 0 {
		goto aA
	}
	ai = 0
aB:
	if ai != 0 {
		A = e
		goto c
	}
	goto av
aA:
	ai = base.B2i32(uint32(ah) <= 20)
	goto aB
aw:
	m.StepsLeft = b - 1
	bN = Fn4040(m, e, 2)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto az
	}
	ak = bN
	goto ax
ay:
	am = A
	goto e
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	l = b2
	goto ac
ad:
	ao = 0
	m.StepsLeft = b - 1
	b4 = Fn6295(m, B, l, ao, ao)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = B
		h = k
		i = l
		j = 2
		goto a
	}
	C = b4
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	goto ag
ah:
	ap = 0
	b8 = m.G1
	if b8 == 2 {
		goto aC
	}
	f = k
aD:
	cf = m.G1
	if cf == 2 {
		goto aE
	}
	aq = ap
aF:
	cm = m.G1
	if cm != 0 {
		goto aG
	}
	ar = base.B2i32(f == 0)
aH:
	cn = m.G1
	if cn == 0 {
		goto aI
	}
aJ:
	cp = m.G1
	au = 0
	if base.B2i32(cp == au)|base.B2i32(aq == au) != 0 {
		goto aK
	}
	av = f
aL:
	D = av
d:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		g = C
		h = k
		i = l
		j = 3
		goto a
	}
	E = ax
	goto ai
aC:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto aD
aN:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aw
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aw
	ax = 0
	goto f
aE:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aq = cl
	goto aF
aG:
	ar = ap
	goto aH
aI:
	if ar != 0 {
		D = f
		goto d
	}
	if f&3 != 0 {
		D = f
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	as = co & 31
	if int32(1)<<(uint(as)%32)&1098768 != 0 {
		goto aO
	}
	at = 0
aP:
	if at != 0 {
		D = f
		goto d
	}
	goto aJ
aO:
	at = base.B2i32(uint32(as) <= 20)
	goto aP
aK:
	m.StepsLeft = b - 1
	cq = Fn4040(m, f, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aN
	}
	av = cq
	goto aL
aM:
	ax = D
	goto f
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[4]))
	t = cF
	goto ak
al:
	ay = 0
	m.StepsLeft = b - 1
	cH = Fn6295(m, E, t, ay, ay)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = E
		h = t
		i = l
		j = 4
		goto a
	}
	F = cH
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	aG = F
	J = t
	K = l
	goto J
z:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	v = cL
	goto A
B:
	aA = 0
	m.StepsLeft = b - 1
	cN = Fn6295(m, G, v, aA, aA)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = G
		h = u
		i = v
		j = 5
		goto a
	}
	H = cN
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	goto E
F:
	cR = m.G1
	if cR == 2 {
		goto aQ
	}
	I = u
aR:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aS
	}
	aB = 0
aT:
	if base.B2i32(cY == 0)|base.B2i32(aB == 0) != 0 {
		goto aU
	}
	aC = I
aV:
	c8 = m.G1
	if c8 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		g = H
		h = u
		i = v
		j = 6
		goto a
	}
	w = aE
	goto G
aQ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	I = cX
	goto aR
aX:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + aD
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = I
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aD
	aE = 0
	goto g
aS:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aB = c5
	goto aT
aU:
	m.StepsLeft = b - 1
	c6 = Fn4073(m, I, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aX
	}
	aC = c6
	goto aV
aW:
	aE = aC
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	dl = base.B2i32(w == 2)
	if w == 2 {
		R = q
		goto b
	}
	aF = dl
	goto I
K:
	L = aG
	goto L
M:
	T = 0
	do = m.G1
	if do == 2 {
		goto aY
	}
	N = L
	aI = T
aZ:
	dv = m.G1
	if dv == 2 {
		goto a0
	}
	aJ = T
a1:
	dC = m.G1
	if dC == 0 {
		goto a2
	}
	n = aI
	aL = T
a3:
	dD = m.G1
	if dD == 0 {
		goto a4
	}
a5:
	dF = m.G1
	aM = 0
	if base.B2i32(dF == aM)|base.B2i32(aJ == aM) != 0 {
		goto a6
	}
	U = n
a7:
	dI = m.G1
	if dI == 0 {
		goto a8
	}
a9:
	aN = U
ba:
	dJ = m.G1
	if dJ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		g = L
		h = J
		i = K
		j = 7
		goto a
	}
	aQ = aP
	goto N
aY:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aH)))
	du = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	N = dt
	aI = du
	goto aZ
bc:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = N
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = n
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	aP = 0
	goto h
a0:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aJ = dB
	goto a1
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	n = aK
	aL = base.B2i32(aK == 0)
	goto a3
a4:
	if aL != 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)))
	if dE&31 == 5 {
		aN = n
		goto ba
	}
i:
	goto a5
a6:
	m.StepsLeft = b - 1
	dG = Fn4071(m, n, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto bc
	}
	U = dG
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(N))) = U
	goto a9
bb:
	aP = aN
	goto h
O:
	O = aQ
	goto P
Q:
	V = 0
	dW = m.G1
	if dW == 2 {
		goto bd
	}
	P = O
	aS = V
be:
	d3 = m.G1
	if d3 == 2 {
		goto bf
	}
	aT = V
bg:
	ea = m.G1
	if ea == 0 {
		goto bh
	}
	o = aS
	aV = V
bi:
	eb = m.G1
	if eb == 0 {
		goto bj
	}
bk:
	ed = m.G1
	aW = 0
	if base.B2i32(ed == aW)|base.B2i32(aT == aW) != 0 {
		goto bl
	}
	W = o
bm:
	eg = m.G1
	if eg == 0 {
		goto bn
	}
bo:
	aX = W
bp:
	eh = m.G1
	if eh == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	er = m.G1
	if er == 1 {
		g = O
		h = J
		i = K
		j = 8
		goto a
	}
	a0 = aZ
	goto R
bd:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	P = d1
	aS = d2
	goto be
br:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = o
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	aZ = 0
	goto j
bf:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aT = d9
	goto bg
bh:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	o = aU
	aV = base.B2i32(aU == 0)
	goto bi
bj:
	if aV != 0 {
		goto k
	}
	if o&3 != 0 {
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if ec&31 == 5 {
		aX = o
		goto bp
	}
k:
	goto bk
bl:
	m.StepsLeft = b - 1
	ee = Fn4071(m, o, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto br
	}
	W = ee
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(P))) = W
	goto bo
bq:
	aZ = aX
	goto j
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	et = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if et != eu {
		R = q
		goto b
	}
	Q = a2
	X = a1
	goto T
U:
	m.StepsLeft = b - 1
	ew = Fn5325(m, X, Q)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = Q
		h = X
		i = K
		j = 9
		goto a
	}
	a3 = ew
	goto V
W:
	if a3 != 0 {
		R = q
		goto b
	}
	a4 = 6
	goto X
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return R
}
func Fn528(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, i, W, X int32
	var H, n, e, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, Y, a5, x int32
	var c, a6, Z, I, a7, a8, o, a9, ba, k, bb, aa, bc, ab, bd, ac int32
	var be, y, bf, J, bg, bh, bi, bj, bk, ad, bl, bm, z, ae, bn, bo int32
	var bp, bq, br, bs, bt, af, bu, ag, f, ah, bv, bw, bx, ai, by, bz int32
	var K, bA, aj, bB, bC, bD, bE, bF, bG, bH, ak, bI, bJ, bK, al, bL int32
	var am, bM, L, an, bN, bO, ao, ap, d, A, p, bP, B, bQ, C, bR int32
	var bS, bT, bU, bV, D, bW, bX, bY, bZ, E, N, aq, ar, b0, b1, b2 int32
	var b3, b4, b5, b6, as, b7, b8, b9, O, P, ca, at, cb, cc, au, cd int32
	var ce, cf, cg, ch, ci, cj, F, ck, cl, cm, av, cn, q, co, aw, cp int32
	var cq, Q, ax, ay, R, S, G, az, aA, aB, aC, cr, T, cs, aD, ct int32
	var aE, cu, aF, aG, U, aH, aI, cv, cw, aJ, aK, cx, cy, V, cz, cA int32
	var cB, r, s, t, u, v, w, cC, cD, cE, cF, cG, cH, l, cI, cJ int32
	var cK int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	i = l0
	W = g
	X = g
	H = g
	n = g
	e = g
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	j = g
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	x = W
	c = X
k:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	o = x
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	k = H
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	ac = i
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	y = ac
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	am = y
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	d = am
	A = o
	p = n
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	B = A
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	q = e
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aJ = B
	aK = q
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	V = d
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	W = aV
	X = aR
	H = aS
	n = aT
	e = aU
	goto g
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	m.StepsLeft = b
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto i
j:
	a4 = m.G0
	Y = a4 - 16
	m.G0 = Y
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	x = a5
	c = Y
	goto k
l:
	I = 0
	m.StepsLeft = b - 1
	a7 = Fn6295(m, i, x, I, I)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = i
		s = x
		t = H
		u = n
		v = e
		w = I
		goto a
	}
	o = a7
	goto m
n:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	k = ba
	goto o
p:
	aa = 0
	m.StepsLeft = b - 1
	bc = Fn6295(m, i, k, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bd = m.G1
	if bd == ab {
		r = i
		s = o
		t = k
		u = n
		v = e
		w = ab
		goto a
	}
	ac = bc
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	y = c + 12
	goto s
t:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	z = y
	ae = J
J:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	af = J
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	f = ae
	ah = J
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
P:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(af == ai) != 0 {
		goto Q
	}
	K = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	aj = K
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = m.G1
	if bL == 1 {
		r = y
		s = o
		t = k
		u = n
		v = e
		w = 2
		goto a
	}
	am = al
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = bl
	ae = bm
	goto J
W:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	al = 0
	goto b
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	af = bt
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	f = ag
	ah = base.B2i32(ag == 0)
	goto N
O:
	if ah != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw&31 == 5 {
		aj = f
		goto U
	}
c:
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn4071(m, f, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto W
	}
	K = by
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	goto T
V:
	al = aj
	goto b
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = L + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if bN&32 != 0 {
		goto X
	}
	ao = an
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = ap
	A = base.B2i32(1073741824 <= uint32(ap))
	p = ao
	goto w
X:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bO
	goto Y
x:
	if A != 0 {
		aJ = A
		aK = e
		goto C
	}
	B = d << 1
	goto y
z:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	E = C
	N = B
	aq = C
	ar = C
aa:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	as = C
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
	O = aq
	P = ar
ae:
	ca = m.G1
	at = 0
	if base.B2i32(ca == at)|base.B2i32(as == at) != 0 {
		goto af
	}
	au = E
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		r = d
		s = B
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	q = av
	goto A
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bW
	N = bX
	aq = bZ
	ar = bY
	goto aa
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = O
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	av = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = b6
	goto ac
ad:
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = b9
	P = b8
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn5236(m, O, E, N, P)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	au = cb
	goto ag
ah:
	av = au
	goto d
B:
	aw = q + 12
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cp&32 != 0 {
		goto aj
	}
	Q = aw
ak:
	if d == 0 {
		goto e
	}
	ax = 0
	if d != 1 {
		goto al
	}
	U = ax
am:
	aH = Q + U<<1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI&15)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cw)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return q
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	Q = cq
	goto ak
al:
	ay = 1
	R = ax
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = Q + S
	az = 1
	aA = R + p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = 15
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB&aC)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(G+az))) = uint8(cr)
	T = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(T)%32)))+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+az))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aD&aC)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(G+3))) = uint8(ct)
	aE = 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(T)%32)))+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(G+aE))) = uint8(cu)
	aF = R + aE
	aG = S + T
	if d<<(uint(ay)%32)&2147483644 != aG {
		R = aF
		S = aG
		goto an
	}
	if d&ay == 0 {
		goto e
	}
	U = aF
	goto am
D:
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	V = cy
	goto E
F:
	m.StepsLeft = b - 1
	Fn2311(m, V, 16837303, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = V
		s = aJ
		t = k
		u = p
		v = aK
		w = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, b, j, f, B int32
	var v, aq, ar, as, at, au, av, aw, w, ax, ay, k, az, aA, C, l int32
	var n, aB, D, aC, E, aD, aE, x, aF, aG, F, o, aH, G, H, aI int32
	var aJ, I, J, K, L, N, aK, y, aL, p, d, O, P, aM, aN, aO int32
	var q, aP, Q, aQ, aR, R, aS, S, aT, aU, g, h, T, aV, U, V int32
	var aW, W, aX, X, z, aY, Y, aZ, Z, a0, r, s, A, t, aa, a1 int32
	var a2, a3, ab, ac, ad, ae, af, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	b = l0
	j = l1
	f = l2
	B = u
	v = u
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	w = u
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	k = B
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	l = k
	n = v
l:
	aB = m.G1
	if n != 0 {
		goto m
	}
	D = 1
n:
	if D != 0 {
		goto o
	}
	o = l
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	J = o
	K = n
r:
	L = J
	N = K
s:
	aK = m.G1
	if aK != 0 {
		goto t
	}
	y = base.B2i32(f == 0)
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	p = N
w:
	d = j
	O = f
	P = y
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = m.G1
	if aM == 0 {
		goto y
	}
	q = O
z:
	aP = m.G1
	if q != 0 {
		goto A
	}
	Q = 1
B:
	if Q == 0 {
		goto b
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	S = q
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
b:
	aU = m.G1
	if aU == 0 {
		goto F
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = al
	j = ap
	f = am
	B = an
	v = ao
	goto f
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = af
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = c
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = ay
	goto j
k:
	if k != 0 {
		L = k
		N = v
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = C
	n = base.B2i32(uint32(C+5) < uint32(aA))
	goto l
m:
	D = aB
	goto n
o:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(w == E) != 0 {
		goto H
	}
	x = l
I:
	aF = m.G1
	if aF != 0 {
		goto J
	}
	if x == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = aG
L:
	o = F
	goto p
H:
	m.StepsLeft = c - 1
	aD = Fn1194(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		ab = j
		ac = f
		ad = l
		ae = n
		af = 0
		goto d
	}
	x = aD
	goto I
J:
	F = x
	goto L
K:
	m.StepsLeft = c
	return 0
q:
	G = 1
	H = o + G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	aI = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	I = aJ + G
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	J = I
	K = H
	goto r
t:
	y = L
	goto u
v:
	if y != 0 {
		goto c
	}
	p = j + f
	goto w
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = base.B2i32(uint32(aO+5) < uint32(aN))
	goto z
A:
	Q = aP
	goto B
C:
	m.StepsLeft = c - 1
	aR = Fn1194(m, b)
	a = m.M
	c = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		ab = d
		ac = q
		ad = P
		ae = p
		af = R
		goto d
	}
	S = aR
	goto D
E:
	if S != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
F:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		r = h
		s = d + 1
		goto a
	}
	if g&224 == 192 {
		goto M
	}
	if g&240 == 224 {
		goto N
	}
	if g&248 != 240 {
		t = d
		aa = g
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + z
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(h)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + z
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	r = a0
	s = d + 4
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(r)
	t = s
	aa = A
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1 + 1
	a2 = base.B2i32(t != p)
	if t != p {
		d = t
		O = a2
		P = aa
		goto x
	}
	goto c
M:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(h)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	r = aV
	s = d + 2
	goto a
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + V
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(h)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + V
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	r = aX
	s = d + 3
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	m.StepsLeft = c
	return 1
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bk, bl, bm, bn, bo, g, bp, bq, br, bs, bt, bu, bv, bw, c int32
	var h, f, aK, aL, z, A, n, bx, by, bz, bA, bB, bC, bD, B, bE int32
	var bF, aM, Z, d, bG, aN, bH, aa, aO, bI, aP, aQ, bJ, aR, bK, bL int32
	var aS, ab, ac, ad, bM, i, C, ae, l, bN, aT, aU, bO, bP, bQ, bR int32
	var bS, D, bT, bU, bV, bW, E, af, ag, aV, bX, bY, bZ, b0, b1, b2 int32
	var b3, aW, b4, b5, ah, b6, aX, b7, b8, aY, b9, ca, cb, cc, cd, ce int32
	var cf, F, cg, ch, ci, aZ, cj, ai, ck, cl, cm, G, o, p, cn, aj int32
	var co, cp, a0, cq, cr, cs, a1, a2, H, I, J, K, L, ct, a3, e int32
	var ak, cu, cv, a4, cw, a5, cx, al, q, r, am, an, cy, cz, N, ao int32
	var O, ap, aq, ar, P, a6, Q, R, S, T, a7, a8, cA, as, cB, cC int32
	var cD, cE, cF, s, cG, cH, cI, cJ, cK, t, U, u, a9, at, cL, cM int32
	var cN, cO, cP, cQ, cR, V, cS, cT, au, v, cU, ba, cV, cW, W, cX int32
	var cY, cZ, X, Y, c0, bb, av, c1, c2, bc, c3, w, c4, aw, c5, c6 int32
	var bd, c7, c8, c9, da, db, ax, ay, az, aA, dc, dd, de, df, dg, dh int32
	var x, di, dj, dk, dl, dm, be, bf, y, bg, aB, bh, bi, aC, bj, dn int32
	var aD, aE, aF, aG, aH, aI, aJ, do, dp, dq, dr, ds, dt, j, du, dv int32
	var dw int32
	_ = c7
	k = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	c = l0
	h = l1
	f = l2
	aK = k
	aL = k
	z = k
	A = k
	n = k
m:
	bx = m.G1
	if bx == 2 {
		goto n
	}
	B = k
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	Z = aK
	d = aL
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	i = h
	C = Z
	ae = z
	l = A
s:
	bN = m.G1
	aT = 0
	if base.B2i32(bN == aT)|base.B2i32(B == aT) != 0 {
		goto t
	}
	ai = C
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	G = ai
	o = ae
	p = n
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(B == 1) != 0 {
		goto x
	}
	a0 = G
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	a2 = a0
A:
	H = i
	I = a2
	J = o
	K = l
	L = p
a:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	e = H
	ak = I
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	al = f
	q = ak
	r = J
	am = K
	an = L
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	a7 = r
	a8 = am
G:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(B == 2) != 0 {
		goto H
	}
f:
	dm = m.G1
	if dm == 0 {
		goto I
	}
g:
	dn = m.G1
	if dn == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bp
	h = bw
	f = bq
	aK = br
	aL = bs
	z = bt
	A = bu
	n = bv
	goto m
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aJ
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aI
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 32
	m.StepsLeft = b
	return
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	B = bD
	goto o
p:
	bF = m.G0
	aM = bF - 48
	m.G0 = aM
	Z = base.B2i32(h == 146)
	d = aM
	goto q
r:
	if Z == 0 {
		goto L
	}
M:
	aa = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = base.B2i32(aO == bI)
	if aP == aa {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ != aO {
		ab = aa
		ac = aQ
		ad = 0
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR + bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS + aR
	ab = bL
	ac = aS
	ad = bJ
h:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	i = ab
	C = bM
	ae = ac
	l = ad
	goto s
L:
	aN = base.B2i32(uint32(h) < 171)
	if uint32(h) < 171 {
		H = h
		I = aN
		J = z
		K = A
		L = n
		goto a
	}
	bH = base.B2i32(h&14 != 8)
	if h&14 != 8 {
		H = bH
		I = aN
		J = z
		K = A
		L = n
		goto a
	}
	goto M
N:
	ab = aa
	ac = aP
	ad = 0
	goto h
t:
	aU = 0
	bO = m.G1
	if bO == 2 {
		goto O
	}
	E = 16822480
	af = 63
	ag = C
	aV = aU
P:
	bX = m.G1
	if bX == 2 {
		goto Q
	}
	aW = aU
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	ah = aV
T:
	b6 = m.G1
	aX = 0
	if base.B2i32(b6 == aX)|base.B2i32(aW == aX) != 0 {
		goto U
	}
	aY = E
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = m.G1
	if cj == 1 {
		aD = i
		aE = f
		aF = C
		aG = ae
		aH = l
		aI = n
		aJ = 0
		goto b
	}
	ai = aZ
	goto u
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bT
	af = bU
	ag = bV
	aV = bW
	goto P
X:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aZ = 0
	goto i
Q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aW = b3
	goto R
S:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = b5
	goto T
U:
	m.StepsLeft = b - 1
	b7 = Fn5236(m, ah, E, af, ag)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto X
	}
	aY = b7
	goto V
W:
	aZ = aY
	goto i
v:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	cm = *(*int32)(unsafe.Add(a, _consts[10]))
	G = cm
	o = cl
	p = d + 32
	goto w
x:
	aj = 1
	m.StepsLeft = b - 1
	co = Fn6295(m, o, G, aj, p)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aj {
		aD = i
		aE = f
		aF = G
		aG = o
		aH = l
		aI = p
		aJ = aj
		goto b
	}
	a0 = co
	goto y
z:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+208)))
	cs = cr | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+208)) = uint16(cs)
	a1 = base.B2i32(i == 0)
	if i == 0 {
		H = i
		I = a1
		J = o
		K = l
		L = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	a2 = a1
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e = a3
	ak = base.B2i32(a3 == 0)
	goto C
D:
	if ak != 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cw
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = a4
	q = cv
	r = cx
	am = base.B2i32(a5 == a4)
	an = a5
	goto E
F:
	if am == 0 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != r {
		S = r
		T = N
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O == 0 {
		Q = ao
		R = O
		goto c
	}
	if ao != O {
		Q = ao
		R = O
		goto c
	}
	ap = N + 1
	aq = 16841640
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if P == 0 {
		Q = ar
		R = P
		goto c
	}
	a6 = 1
	if ar == P {
		ap = ap + a6
		aq = aq + a6
		goto Z
	}
	Q = ar
	R = P
c:
	if R-Q == 0 {
		goto f
	}
	S = q
	T = N
j:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = T
	*(*int32)(unsafe.Add(a, uint32(d+16))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16841639
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	a7 = S
	a8 = T
	goto G
Y:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	S = r
	T = cz
	goto j
H:
	as = 0
	cB = m.G1
	if cB == 2 {
		goto aa
	}
	t = c
	U = 16803151
	u = d
	a9 = as
	at = as
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	V = as
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	v = a9
af:
	cU = m.G1
	ba = 0
	if base.B2i32(cU == ba)|base.B2i32(V == ba) != 0 {
		goto ag
	}
	W = U
ah:
	cX = m.G1
	if cX == 0 {
		goto ai
	}
	X = u
	Y = at
aj:
	c0 = m.G1
	if X != 0 {
		goto ak
	}
	bb = 1
al:
	if bb != 0 {
		goto am
	}
	aw = X
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
ap:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(V == 2) != 0 {
		goto aq
	}
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
k:
	dl = m.G1
	if dl == 1 {
		aD = e
		aE = al
		aF = q
		aG = a7
		aH = a8
		aI = an
		aJ = 2
		goto b
	}
	goto f
aa:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = cG
	U = cK
	u = cH
	a9 = cI
	at = cJ
	goto ab
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aA
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto k
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	V = cR
	goto ad
ae:
	cT = m.G0
	au = cT - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = u
	v = au
	goto af
ag:
	m.StepsLeft = b - 1
	cV = Fn5169(m, U, u)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ax = U
		ay = u
		az = at
		aA = 0
		goto d
	}
	W = cV
	goto ah
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(t)+212))
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	X = cZ
	Y = cY
	goto aj
ak:
	bb = c0
	goto al
am:
	av = X
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 1) != 0 {
		goto au
	}
	w = av
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
ax:
	aw = w
	goto an
au:
	m.StepsLeft = b - 1
	c2 = Fn5582(m, 16810645, 13)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c3 = m.G1
	if c3 == bc {
		ax = W
		ay = av
		az = Y
		aA = bc
		goto d
	}
	w = c2
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[12])) = w
	if w == 0 {
		av = w
		goto at
	}
	goto ax
ao:
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	goto ap
aq:
	bd = 1
	m.StepsLeft = b - 1
	c7 = Fn6295(m, Y, aw, bd, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bd {
		ax = W
		ay = aw
		az = Y
		aA = 2
		goto d
	}
	goto ar
as:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(t)+208)))
	db = da | 512
	*(*uint16)(unsafe.Add(a, uint32(t)+208)) = uint16(db)
	m.G0 = v + 16
	goto k
I:
	if e == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	if be != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
e:
	goto g
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(be+552)))
	m.StepsLeft = b - 1
	y = Fn7305(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto e
	}
	bg = bf + 4
	aB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(aB) < uint32(y) {
		goto az
	}
	bh = y
aA:
	*(*int32)(unsafe.Add(a, uint32(bg))) = aB - bh
	bi = bf + 632
	aC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(aC) < uint32(y) {
		goto aB
	}
	bj = y
aC:
	*(*int32)(unsafe.Add(a, uint32(bi))) = aC - bj
	goto e
az:
	bh = aB
	goto aA
aB:
	bj = aC
	goto aC
J:
	m.G0 = d + 48
	goto K
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap, aq int32
	var g, e, h, q, k, i, z, A, B, ar, as, at, au, av, aw, ax int32
	var r, ay, L, az, aA, N, O, aB, P, s, l, t, aC, Q, aD, C int32
	var u, aE, aF, R, S, T, n, v, w, x, aG, aH, U, aI, b, aJ int32
	var V, aK, W, aL, X, aM, D, y, o, E, aN, aO, F, aP, aQ, aR int32
	var c, aS, Y, aT, Z, aU, aa, aV, G, H, I, J, K, aW, aX, aY int32
	var aZ, a0, a1, j, a2, a3, a4 int32
	var ab, a5, a6, a7, a8, a9, ac, ba, bb, bc, bd int64
	p = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	e = l1
	h = l2
	q = l3
	k = l4
	i = l5
	z = p
	A = p
	B = p
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	r = p
f:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(r == L) != 0 {
		goto g
	}
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	s = z
	l = A
	t = B
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	n = e
	v = s
	w = l
	x = t
l:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
	b = w
n:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	D = n
	y = v
	o = b
	E = x
b:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	F = D
q:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(r == 2) != 0 {
		goto r
	}
	c = y
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ai
	e = aq
	h = aj
	q = ak
	k = al
	i = am
	z = an
	A = ao
	B = ap
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = K
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = J
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 36
	m.StepsLeft = d
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto f
g:
	m.StepsLeft = d - 1
	Fn766(m, g, h)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		G = e
		H = z
		I = A
		J = B
		K = 0
		goto a
	}
	goto h
i:
	N = 22
	if e == 148 {
		goto u
	}
	O = 23
v:
	aB = base.B2i32(e == 3537)
	if e == 3537 {
		goto w
	}
	P = O
x:
	s = base.B2i32(h == 0)
	l = P
	t = aB
	goto j
u:
	O = N
	goto v
w:
	P = N
	goto x
k:
	if s != 0 {
		D = e
		y = s
		o = l
		E = t
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = base.B2i32(l != int32(uint32(Q)>>8)&127)
	if l != int32(uint32(Q)>>8)&127 {
		D = e
		y = aD
		o = l
		E = t
		goto b
	}
	C = h
y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	u = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if u == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if int32(uint32(aE)>>8)&127 == l {
		C = u
		goto y
	}
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	R = 22
	if e == 148 {
		goto A
	}
	S = 23
B:
	if e == 3537 {
		goto C
	}
	T = S
D:
	n = T
	v = u
	w = aF
	x = C
	goto l
A:
	S = R
	goto B
C:
	T = R
	goto D
m:
	m.StepsLeft = d - 1
	aH = Fn3848(m, w, n, 48)
	a = m.M
	d = m.StepsLeft
	U = 1
	aI = m.G1
	if aI == U {
		G = n
		H = v
		I = w
		J = x
		K = U
		goto a
	}
	b = aH
	goto n
o:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n << 8 & 32512
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	V = *(*int32)(unsafe.Add(a, uint32(g)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = V + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aK & 32767
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	X = 15
	*(*int32)(unsafe.Add(a, uint32(b))) = W | aL<<(uint(X)%32)
	a7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = b
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W | aM<<(uint(X)%32)
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = a9
	m.StepsLeft = d
	return h
p:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+172))
	F = aO
	goto q
r:
	m.StepsLeft = d - 1
	aQ = Fn3848(m, F, o, 48)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		G = F
		H = y
		I = o
		J = E
		K = 2
		goto a
	}
	c = aQ
	goto s
t:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o << 8 & 32512
	ba = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(g)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = Y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aT & 32767
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = Z | aU<<(uint(aa)%32)
	bc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z | aV<<(uint(aa)%32)
	m.StepsLeft = d
	return c
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, b7, b8, b9, ca, cb, d, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, h, c, e, N, O, aS, aT, aU, aV, ak, al, cn, co, cp int32
	var cq, cr, cs, ct, l, cu, cv, aW, am, j, cw, cx, aX, aY, cy, an int32
	var ao, aZ, ap, P, cz, cA, a0, Q, a1, aq, a2, a3, t, a4, a5, a6 int32
	var a7, cB, cC, a8, u, cD, cE, a9, cF, ar, as, R, at, au, v, S int32
	var cG, ba, bb, cH, cI, cJ, cK, cL, av, cM, cN, cO, T, aw, bc, cP int32
	var cQ, cR, cS, cT, cU, cV, bd, cW, cX, ax, cY, be, cZ, c0, bf, c1 int32
	var c2, c3, c4, c5, c6, c7, ay, c8, c9, da, bg, db, n, dc, dd, U int32
	var de, V, df, bh, W, dg, az, o, bi, bj, bk, bl, aA, bm, bn, bo int32
	var aB, bp, bq, dh, w, br, di, p, q, dj, bs, dk, dl, dm, dn, do int32
	var X, dp, dq, dr, ds, Y, aC, aD, bt, dt, du, dv, dw, dx, dy, dz int32
	var bu, dA, dB, aE, dC, bv, dD, dE, bw, dF, dG, dH, dI, dJ, dK, dL int32
	var Z, dM, dN, dO, bx, by, dP, x, dQ, i, dR, aa, dS, ab, dT, bz int32
	var ac, dU, aF, r, bA, bB, bC, bD, aG, bE, bF, bG, aH, bH, bI, dV int32
	var y, bJ, dW, s, z, ad, dX, bK, dY, dZ, d0, d1, d2, ae, d3, d4 int32
	var d5, d6, af, aI, aJ, bL, d7, d8, d9, ea, eb, ec, ed, bM, ee, ef int32
	var aK, eg, bN, eh, ei, bO, ej, ek, el, em, en, eo, ep, ag, eq, er int32
	var es, bP, et, ah, eu, ev, bQ, A, ai, bR, ew, bS, ex, aL, ey, ez int32
	var eA, eB, eC, aM, eD, eE, eF, B, bT, bU, eG, eH, eI, eJ, eK, eL int32
	var eM, aN, eN, eO, eP, aj, aO, eQ, bV, eR, eS, f, eT, eU, eV, bW int32
	var eW, eX, bX, bY, aP, bZ, eY, b0, b1, b2, b3, eZ, e0, e1, e2, e3 int32
	var e4, aQ, e5, e6, e7, b4, e8, b5, aR, e9, fa, b6, fb, fc, fd, C int32
	var D, E, F, G, H, I, J, K, L, fe, ff, fg, fh, fi, fj, g int32
	var fk, fl, fm int32
	_ = fb
	k = 0
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	h = l0
	c = l1
	e = l2
	N = l3
	O = l4
	aS = k
	aT = k
	aU = k
	aV = k
	ak = k
	al = k
m:
	cn = m.G1
	if cn == 2 {
		goto n
	}
	l = k
o:
	cu = m.G1
	if cu == 0 {
		goto p
	}
	am = aS
	j = aU
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	ar = N
	as = O
	R = am
	at = aT
	au = aV
	v = ak
	S = al
s:
	cG = m.G1
	ba = 0
	if base.B2i32(cG == ba)|base.B2i32(l == ba) != 0 {
		goto t
	}
	n = au
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	p = ar
	q = as
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	x = S
y:
	dQ = m.G1
	if dQ == 0 {
		goto z
	}
	s = h
	z = c
	ad = R
A:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ah = ad
C:
	eu = m.G1
	if eu != 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, _consts[14]))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bQ
	ai = ev
	bR = base.B2i32(bQ+1073741824 < 0)
E:
	ew = m.G1
	if bR|ew == 0 {
		goto F
	}
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	b5 = A
H:
	aR = b5
I:
	e9 = m.G1
	if e9 == 0 {
		goto J
	}
K:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(l == 4) != 0 {
		goto L
	}
a:
	fd = m.G1
	if fd == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 44
	cb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cc
	c = cm
	e = cd
	N = ce
	O = cf
	aS = cg
	aT = ch
	aU = ci
	aV = cj
	ak = ck
	al = cl
	goto m
b:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = L
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 44
	m.StepsLeft = b
	return
n:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	l = ct
	goto o
p:
	cv = m.G0
	aW = cv - 16
	m.G0 = aW
	am = base.B2i32(e == 0)
	j = aW
	goto q
r:
	if am != 0 {
		goto a
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+208)))
	if cx&256 == 0 {
		goto a
	}
	aX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aY <= 0 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	an = cy
	ao = aX
	aZ = aY
	ap = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if P == 9 {
		goto Q
	}
	cA = base.B2i32(P == 32)
	if P == 32 {
		goto R
	}
	a0 = 1
S:
	Q = a0
	a1 = cA
	aq = ao + 1
T:
	a2 = 1
	a3 = aZ - a2
	if a3 != 0 {
		an = an + a2
		ao = aq
		aZ = a3
		ap = Q
		goto P
	}
	t = aq
	a4 = Q
	a5 = a1
	a6 = base.B2i32(Q == 0)
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if a7 == cB {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = 0
	if a6&base.B2i32(cC == a8) == a8 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = base.B2i32(t == u)
	if t == u {
		goto a
	}
	if N == 0 {
		goto V
	}
	a9 = N
W:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+212))
	ar = a9
	as = cD
	R = u
	at = cF
	au = a7
	v = a4
	S = a5
	goto s
O:
	t = aX
	a4 = ak
	a5 = al
	a6 = 1
	goto U
Q:
	cz = base.I32_div_s(ao-1, int32(8))
	Q = ap
	a1 = P
	aq = cz<<3 + 9
	goto T
R:
	a0 = ap
	goto S
V:
	cE = base.B2i32(u < t)
	if u < t {
		goto a
	}
	a9 = cE
	goto W
t:
	bb = 0
	cH = m.G1
	if cH == 2 {
		goto X
	}
	T = 16873284
	aw = 47
	bc = bb
Y:
	cP = m.G1
	if cP == 2 {
		goto Z
	}
	bd = bb
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	ax = bc
ac:
	cY = m.G1
	be = 0
	if base.B2i32(cY == be)|base.B2i32(bd == be) != 0 {
		goto ad
	}
	bf = T
ae:
	c1 = m.G1
	if c1 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		C = h
		D = c
		E = e
		F = ar
		G = as
		H = R
		I = au
		J = v
		K = S
		L = 0
		goto b
	}
	n = bg
	goto u
X:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(av)))
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	T = cM
	aw = cN
	bc = cO
	goto Y
ag:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	bg = 0
	goto g
Z:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bd = cV
	goto aa
ab:
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = cX
	goto ac
ad:
	m.StepsLeft = b - 1
	cZ = Fn5245(m, ax, T, aw, 2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto ag
	}
	bf = cZ
	goto ae
af:
	bg = bf
	goto g
v:
	if c&3 == 0 {
		o = c
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dd == 0 {
		goto ah
	}
	U = c + 1
	if U&3 == 0 {
		o = U
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if de == 0 {
		w = U
		goto d
	}
	V = c + 2
	if V&3 == 0 {
		o = V
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if df == 0 {
		w = V
		goto d
	}
	bh = 3
	W = c + bh
	if W&bh == 0 {
		o = W
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dg == 0 {
		w = W
		goto d
	}
	az = c + 4
	if az&3 != 0 {
		w = az
		goto d
	}
	o = az
c:
	bi = o - 5
	bj = o - 4
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 4
	bl = bi + bk
	aA = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = aA
		goto ai
	}
	bo = bl
	aB = aA
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	bq = bo + bp
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dh != 0 {
		bo = bq
		aB = aB + bp
		goto aj
	}
	w = bq
d:
	br = w - c
ak:
	di = *(*int32)(unsafe.Add(a, uint32(h)+128))
	p = br
	q = di
	goto w
ah:
	br = 0
	goto ak
x:
	bs = 0
	dk = m.G1
	if dk == 2 {
		goto al
	}
	Y = c
	aC = p
	aD = q
	bt = bs
am:
	dt = m.G1
	if dt == 2 {
		goto an
	}
	bu = bs
ao:
	dA = m.G1
	if dA == 0 {
		goto ap
	}
	aE = bt
aq:
	dC = m.G1
	bv = 0
	if base.B2i32(dC == bv)|base.B2i32(bu == bv) != 0 {
		goto ar
	}
	bw = Y
as:
	dF = m.G1
	if dF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = 1
	dP = m.G1
	if dP == by {
		C = h
		D = c
		E = e
		F = p
		G = q
		H = R
		I = n
		J = v
		K = S
		L = by
		goto b
	}
	x = bx
	goto y
al:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(X)))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = dp
	aC = dq
	aD = dr
	bt = ds
	goto am
au:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	bx = 0
	goto h
an:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bu = dz
	goto ao
ap:
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = dB
	goto aq
ar:
	m.StepsLeft = b - 1
	dD = Fn5236(m, aE, Y, aC, aD)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto au
	}
	bw = dD
	goto as
at:
	bx = bw
	goto h
z:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&3 == 0 {
		r = i
		goto e
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dR == 0 {
		goto av
	}
	aa = i + 1
	if aa&3 == 0 {
		r = aa
		goto e
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dS == 0 {
		y = aa
		goto f
	}
	ab = i + 2
	if ab&3 == 0 {
		r = ab
		goto e
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dT == 0 {
		y = ab
		goto f
	}
	bz = 3
	ac = i + bz
	if ac&bz == 0 {
		r = ac
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dU == 0 {
		y = ac
		goto f
	}
	aF = i + 4
	if aF&3 != 0 {
		y = aF
		goto f
	}
	r = aF
e:
	bA = r - 5
	bB = r - 4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 4
	bD = bA + bC
	aG = bB + bC
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = aG
		goto aw
	}
	bG = bD
	aH = aG
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	bI = bG + bH
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dV != 0 {
		bG = bI
		aH = aH + bH
		goto ax
	}
	y = bI
f:
	bJ = y - i
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+128))
	s = dW
	z = bJ
	ad = i
	goto A
av:
	bJ = 0
	goto ay
B:
	bK = 0
	dY = m.G1
	if dY == 2 {
		goto az
	}
	af = ad
	aI = z
	aJ = s
	bL = bK
aA:
	d7 = m.G1
	if d7 == 2 {
		goto aB
	}
	bM = bK
aC:
	ee = m.G1
	if ee == 0 {
		goto aD
	}
	aK = bL
aE:
	eg = m.G1
	bN = 0
	if base.B2i32(eg == bN)|base.B2i32(bM == bN) != 0 {
		goto aF
	}
	bO = af
aG:
	ej = m.G1
	if ej == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		C = s
		D = z
		E = e
		F = p
		G = q
		H = ad
		I = n
		J = v
		K = x
		L = 2
		goto b
	}
	ah = bP
	goto C
az:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = d3
	aI = d4
	aJ = d5
	bL = d6
	goto aA
aI:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aK
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	bP = 0
	goto i
aB:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bM = ed
	goto aC
aD:
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = ef
	goto aE
aF:
	m.StepsLeft = b - 1
	eh = Fn5236(m, aK, af, aI, aJ)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aI
	}
	bO = eh
	goto aG
aH:
	bP = bO
	goto i
D:
	A = e
	ai = v
	bR = s
	goto E
F:
	bS = 1
	aR = A<<(uint(bS)%32) | bS
	goto I
G:
	aL = 0
	ey = m.G1
	if ey == 2 {
		goto aJ
	}
	B = A
	bT = aL
	bU = aL
aK:
	eG = m.G1
	if eG == 2 {
		goto aL
	}
	aN = aL
aM:
	eN = m.G1
	if eN == 0 {
		goto aN
	}
	aj = bT
	aO = bU
aO:
	eQ = m.G1
	bV = 0
	if base.B2i32(eQ == bV)|base.B2i32(aN == bV) != 0 {
		goto aP
	}
	f = aj
aQ:
	eT = m.G1
	if eT == 0 {
		goto aR
	}
aS:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aN == 1) != 0 {
		goto aT
	}
aU:
	eX = m.G1
	if eX == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e8 = m.G1
	if e8 == 1 {
		C = s
		D = z
		E = A
		F = p
		G = q
		H = ah
		I = n
		J = ai
		K = x
		L = 3
		goto b
	}
	b5 = b4
	goto H
aJ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aM)))
	eE = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	B = eD
	bT = eF
	bU = eE
	goto aK
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b3
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	b4 = 0
	goto j
aL:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aN = eM
	goto aM
aN:
	eO = *(*int32)(unsafe.Add(a, _consts[15]))
	eP = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = eP
	aO = eO
	goto aO
aP:
	m.StepsLeft = b - 1
	eR = Fn2662(m, aj, aO, 10, 20)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		b2 = aj
		b3 = 0
		goto k
	}
	f = eR
	goto aQ
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eU&-253953 | 57344
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6011(m, f)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eW = m.G1
	if eW == bW {
		b2 = f
		b3 = bW
		goto k
	}
	goto aU
aV:
	bX = B >> 31
	bY = bX ^ B - bX
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP&16384 != 0 {
		goto aW
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bY
	b0 = aP
	b1 = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b1
	if B < 0 {
		goto aY
	}
aZ:
	b4 = f
	goto j
aW:
	bZ = aP&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	b0 = bZ
	b1 = bY
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 & -8193
	goto aZ
J:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	goto K
L:
	b6 = 4
	m.StepsLeft = b - 1
	fb = Fn6295(m, at, ai, b6, j)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		C = s
		D = z
		E = aR
		F = p
		G = q
		H = ah
		I = n
		J = ai
		K = x
		L = b6
		goto b
	}
	goto a
M:
	m.G0 = j + 16
	goto N
}
func Fn864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, d, h int32
	var a9, Y, s, ba, t, ca, cb, cc, cd, ce, cf, cg, n, ch, ci, bb int32
	var Z, f, cj, bc, aa, bd, ab, aD, ck, be, aE, cl, cm, cn, co, cp int32
	var u, cq, cr, cs, ct, cu, v, ac, w, bf, aF, cv, cw, cx, cy, cz int32
	var cA, cB, ad, cC, cD, aG, x, cE, bg, cF, cG, ae, cH, cI, cJ, af int32
	var ag, cK, bh, aH, cL, cM, bi, cN, y, cO, aI, cP, cQ, bj, cR, cS int32
	var cT, cU, cV, aJ, aK, aL, aM, cW, cX, cY, cZ, c0, c1, z, c2, c3 int32
	var c4, c5, ah, ai, c6, c7, bk, c, A, c8, B, c9, bl, da, db, aj int32
	var dc, bm, dd, de, ak, C, al, df, bn, am, dg, aN, dh, di, dj, dk int32
	var dl, D, dm, dn, do, dp, aO, o, p, bo, dq, dr, ds, dt, du, dv int32
	var dw, E, dx, dy, bp, i, bq, dz, br, bs, dA, dB, an, dC, bt, dD int32
	var dE, F, dF, dG, dH, G, ao, dI, dJ, bu, dK, H, dL, aP, aQ, aR int32
	var dM, dN, dO, bv, bw, bx, dP, dQ, dR, ap, aq, ar, as, dS, dT, dU int32
	var dV, dW, dX, I, dY, dZ, d0, by, d1, aS, d2, d3, bz, at, aT, d4 int32
	var bA, bB, bC, bD, aU, aV, aW, d5, d6, bE, aX, e, d7, au, d8, d9 int32
	var ea, eb, ec, ed, bF, ee, ef, av, J, aY, aZ, eg, bG, aw, eh, a0 int32
	var ei, ej, ek, el, em, K, en, eo, ep, eq, a1, q, r, bH, er, es int32
	var et, eu, ev, ew, ex, L, ey, ez, bI, j, bJ, eA, bK, bL, eB, eC int32
	var ax, eD, bM, eE, eF, N, eG, eH, eI, O, ay, eJ, eK, bN, eL, P int32
	var eM, a2, a3, a4, eN, eO, eP, bO, bP, bQ, eQ, eR, eS, az, aA, aB int32
	var aC, eT, eU, eV, eW, eX, eY, Q, eZ, e0, e1, bR, e2, a5, e3, e4 int32
	var bS, a6, bT, e5, e6, R, S, T, U, V, W, X, e7, e8, e9, fa int32
	var fb, fc, k, fd, fe, ff int32
	var fg, bU, bV, a7, fh, bW, bX, a8 int64
	_ = cR
	l = 0
	bY = m.G1
	if bY == 2 {
		goto j
	}
	d = l0
	h = l1
	a9 = l
	Y = l
	s = l
	ba = l
	t = l
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	n = l
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	Z = a9
	f = ba
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	ab = Z
	aD = Y
q:
	ck = m.G1
	be = 0
	if base.B2i32(ck == be)|base.B2i32(n == be) != 0 {
		goto r
	}
s:
	ah = ab
	ai = aD
d:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	c = ah
	A = ai
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	B = h
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	db = m.G1
	if db == 0 {
		bC = B
		bD = c
		aU = A
		aV = s
		aW = t
		goto z
	}
	aj = B
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	ak = A
	C = s
	al = t
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	am = ak
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aS = C
G:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
	bz = am
I:
	at = bz
	aT = aS
J:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	bB = c
L:
	bC = aj
	bD = bB
	aU = at
	aV = aT
	aW = al
z:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	aX = bC
	e = bD
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	au = aX
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
R:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 3) != 0 {
		goto S
	}
T:
	eb = m.G1
	if eb == 0 {
		goto e
	}
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	av = d
	J = au
	aY = aU
	aZ = aV
W:
	eg = m.G1
	if eg == 0 {
		goto X
	}
	aw = av
Y:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
	a5 = J
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	bS = aw
ac:
	a6 = bS
	bT = a5
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
e:
	e6 = m.G1
	if e6 == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
j:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b3
	h = b9
	a9 = b4
	Y = b5
	s = b7
	ba = b6
	t = b8
	goto k
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = X
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = W
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 28
	m.StepsLeft = b
	return
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	n = cg
	goto m
n:
	ci = m.G0
	bb = ci - 48
	m.G0 = bb
	Z = base.B2i32(uint32(h) < 3728)
	f = bb
	goto o
p:
	if Z != 0 {
		ah = Z
		ai = Y
		goto d
	}
	bc = h & 14
	if bc != 0 {
		ah = bc
		ai = Y
		goto d
	}
	aa = int32(uint32(h)>>4) - 232
	bd = base.B2i32(9 < uint32(aa))
	if 9 < uint32(aa) {
		ah = aa
		ai = bd
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	ab = f + 32
	aD = bd
	goto q
r:
	aE = 0
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	v = d
	ac = 16813497
	w = ab
	bf = aE
	aF = aE
ai:
	cv = m.G1
	if cv == 2 {
		goto aj
	}
	ad = aE
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	x = bf
am:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(ad == bg) != 0 {
		goto an
	}
	ae = ac
ao:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	af = w
	ag = aF
aq:
	cK = m.G1
	if af != 0 {
		goto ar
	}
	bh = 1
as:
	if bh != 0 {
		goto at
	}
	aI = af
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ad == 2) != 0 {
		goto ax
	}
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
g:
	c5 = m.G1
	if c5 == 1 {
		R = d
		S = h
		T = ab
		U = aD
		V = s
		W = t
		X = 0
		goto a
	}
	goto s
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = cq
	ac = cu
	w = cr
	bf = cs
	aF = ct
	goto ai
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aM
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aL
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	goto g
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ad = cB
	goto ak
al:
	cD = m.G0
	aG = cD - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = w
	x = aG
	goto am
an:
	m.StepsLeft = b - 1
	cF = Fn5169(m, ac, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aJ = ac
		aK = w
		aL = aF
		aM = 0
		goto f
	}
	ae = cF
	goto ao
ap:
	cI = *(*int32)(unsafe.Add(a, uint32(v)+212))
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	af = cJ
	ag = cI
	goto aq
ar:
	bh = cK
	goto as
at:
	aH = af
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
	y = aH
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
aE:
	aI = y
	goto au
aB:
	m.StepsLeft = b - 1
	cM = Fn5582(m, 16810645, 13)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cN = m.G1
	if cN == bi {
		aJ = ae
		aK = aH
		aL = ag
		aM = bi
		goto f
	}
	y = cM
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[12])) = y
	if y == 0 {
		aH = y
		goto aA
	}
	goto aE
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	goto aw
ax:
	bj = 1
	m.StepsLeft = b - 1
	cR = Fn6295(m, ag, aI, bj, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bj {
		aJ = ae
		aK = aI
		aL = ag
		aM = 2
		goto f
	}
	goto ay
az:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+208)))
	cV = cU | 512
	*(*uint16)(unsafe.Add(a, uint32(v)+208)) = uint16(cV)
	m.G0 = x + 16
	goto g
t:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bk = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c = bk
	A = base.B2i32(1 < uint32(bk))
	goto u
v:
	if A != 0 {
		aj = h
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	B = f + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn4296(m, d, 16919884, B)
	a = m.M
	b = m.StepsLeft
	bl = 1
	da = m.G1
	if da == bl {
		R = d
		S = B
		T = c
		U = A
		V = s
		W = t
		X = bl
		goto a
	}
	goto y
B:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bm
	C = de
	al = base.B2i32(bm != dd)
	goto C
D:
	if al != 0 {
		at = ak
		aT = C
		goto J
	}
	bn = ak << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	am = bn
	goto E
F:
	aN = 0
	dh = m.G1
	if dh == 2 {
		goto aF
	}
	aO = C
	o = am
	p = 4
	bo = aN
	bU = 0
aG:
	dq = m.G1
	if dq == 2 {
		goto aH
	}
	E = aN
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	i = bo
	bq = aN
	a7 = bU
aK:
	dz = m.G1
	if dz == 0 {
		goto aL
	}
	an = aO
aM:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(E == bt) != 0 {
		goto aN
	}
aO:
	dE = m.G1
	if dE == 0 {
		goto aP
	}
	F = an
aQ:
	dF = m.G1
	if dF == 0 {
		goto aR
	}
	G = o
	ao = p
aS:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(E == 1) != 0 {
		goto aT
	}
	H = ao
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
	aP = F
	aQ = G
	aR = H
aW:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(E == 2) != 0 {
		goto aX
	}
aY:
	dO = m.G1
	if dO == 0 {
		goto aZ
	}
	bv = aP
	bw = aQ
	bx = aR
a0:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(E == 3) != 0 {
		goto a1
	}
a2:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		R = d
		S = aj
		T = c
		U = am
		V = C
		W = al
		X = 2
		goto a
	}
	aS = by
	goto G
aF:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fg = *(*int64)(unsafe.Add(a, uint32(D)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aO = dm
	o = dp
	p = dn
	bo = do
	bU = fg
	goto aG
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = as
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = a7
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	by = 0
	goto h
aH:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	E = dw
	goto aI
aJ:
	dy = m.G0
	bp = dy - 16
	m.G0 = bp
	bV = base.I64_extend_i32_u(o) * base.I64_extend_i32_u(p)
	i = bp
	bq = base.B2i32(int64(uint64(bV)>>32) == 0)
	a7 = bV
	goto aK
aL:
	if bq != 0 {
		F = aO
		goto aQ
	}
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	if bs != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	an = br
	goto aM
a4:
	dA = *(*int32)(unsafe.Add(a, uint32(bs+552)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+12))))
	if dB&32 != 0 {
		aP = br
		aQ = o
		aR = p
		goto aW
	}
	goto a5
aN:
	m.StepsLeft = b - 1
	Fn2655(m, an, 16782428, i)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		ap = an
		aq = o
		ar = p
		as = 0
		goto b
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dG = *(*int32)(unsafe.Add(a, _consts[13]))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+552)))
	G = dH
	ao = base.I32_wrap_i64(a7)
	goto aS
aT:
	m.StepsLeft = b - 1
	dJ = Fn2695(m, G, F, ao)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dK = m.G1
	if dK == bu {
		ap = F
		aq = G
		ar = ao
		as = bu
		goto b
	}
	H = dJ
	goto aU
aV:
	if H == 0 {
		bv = F
		bw = G
		bx = H
		goto a0
	}
	m.G0 = i + 16
	by = H
	goto h
aX:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ap = aP
		aq = aQ
		ar = aR
		as = 2
		goto b
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ap = bv
		aq = bw
		ar = bx
		as = 3
		goto b
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = d3
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 1
	bA = aT + at<<2
	*(*int32)(unsafe.Add(a, uint32(bA))) = aj
	bB = bA
	goto L
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bE = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	aX = base.B2i32(bE == 0)
	e = bE
	goto N
O:
	if aX != 0 {
		goto e
	}
	au = base.B2i32(1 < uint32(e))
	goto P
Q:
	if au != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto R
S:
	m.StepsLeft = b - 1
	Fn4296(m, d, 16919884, f)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		R = d
		S = au
		T = e
		U = aU
		V = aV
		W = aW
		X = 3
		goto a
	}
	goto T
V:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+116))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bF
	J = ef
	aY = ed
	aZ = base.B2i32(bF != ee)
	goto W
X:
	if aZ != 0 {
		a6 = av
		bT = J
		goto ad
	}
	bG = av << 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bG
	aw = bG
	goto Y
Z:
	a0 = 0
	ei = m.G1
	if ei == 2 {
		goto a6
	}
	a1 = J
	q = aw
	r = 4
	bH = a0
	bW = 0
a7:
	er = m.G1
	if er == 2 {
		goto a8
	}
	L = a0
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	j = bH
	bJ = a0
	a8 = bW
bb:
	eA = m.G1
	if eA == 0 {
		goto bc
	}
	ax = a1
bd:
	eD = m.G1
	bM = 0
	if base.B2i32(eD == bM)|base.B2i32(L == bM) != 0 {
		goto be
	}
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
	N = ax
bh:
	eG = m.G1
	if eG == 0 {
		goto bi
	}
	O = q
	ay = r
bj:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(L == 1) != 0 {
		goto bk
	}
	P = ay
bl:
	eM = m.G1
	if eM == 0 {
		goto bm
	}
	a2 = N
	a3 = O
	a4 = P
bn:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(L == 2) != 0 {
		goto bo
	}
bp:
	eP = m.G1
	if eP == 0 {
		goto bq
	}
	bO = a2
	bP = a3
	bQ = a4
br:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(L == 3) != 0 {
		goto bs
	}
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e2 = m.G1
	if e2 == 1 {
		R = aw
		S = J
		T = e
		U = aY
		V = aZ
		W = aW
		X = 4
		goto a
	}
	a5 = bR
	goto aa
a6:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(K)))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fh = *(*int64)(unsafe.Add(a, uint32(K)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a1 = en
	q = eq
	r = eo
	bH = ep
	bW = fh
	goto a7
c:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aC
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = a8
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	bR = 0
	goto i
a8:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	L = ex
	goto a9
ba:
	ez = m.G0
	bI = ez - 16
	m.G0 = bI
	bX = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(r)
	j = bI
	bJ = base.B2i32(int64(uint64(bX)>>32) == 0)
	a8 = bX
	goto bb
bc:
	if bJ != 0 {
		N = a1
		goto bh
	}
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	if bL != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	ax = bK
	goto bd
bv:
	eB = *(*int32)(unsafe.Add(a, uint32(bL+552)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+12))))
	if eC&32 != 0 {
		a2 = bK
		a3 = q
		a4 = r
		goto bn
	}
	goto bw
be:
	m.StepsLeft = b - 1
	Fn2655(m, ax, 16782428, j)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		az = ax
		aA = q
		aB = r
		aC = 0
		goto c
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	eH = *(*int32)(unsafe.Add(a, _consts[13]))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+552)))
	O = eI
	ay = base.I32_wrap_i64(a8)
	goto bj
bk:
	m.StepsLeft = b - 1
	eK = Fn2695(m, O, N, ay)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eL = m.G1
	if eL == bN {
		az = N
		aA = O
		aB = ay
		aC = bN
		goto c
	}
	P = eK
	goto bl
bm:
	if P == 0 {
		bO = N
		bP = O
		bQ = P
		goto br
	}
	m.G0 = j + 16
	bR = P
	goto i
bo:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		az = a2
		aA = a3
		aB = a4
		aC = 2
		goto c
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		az = bO
		aA = bP
		aB = bQ
		aC = 3
		goto c
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = e4
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(bT+a6<<2))) = aY
	goto e
af:
	m.G0 = f + 48
	goto ag
}
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, ah, b, ai, aj, ak, I, al, am, an, ao, ap, i, J, aq, ar int32
	var K, as, L, at, N, au, av, O, aw, p, v, w, P, ax, x, Q int32
	var y, R, z, ay, az, n, aA, aB, S, aC, aD, A, aE, o, T, j int32
	var aF, U, aG, V, W, q, X, r, aH, aI, d, Y, aJ, f, k, s int32
	var B, t, l, aK, C, Z, D, aL, aM, g, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, h, u, E, F, aa, aV, aW, aX, ab, ac, ad, aY, ae, aZ int32
	var e, a0, af int32
	var a1, a2, a3, a4, G, a5, ag, a6, a7, a8, a9, ba, bb int64
	H = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ai == H {
		goto e
	}
	I = H
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if al != 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if O == aw {
		goto i
	}
	o = O
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = o + 24
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if T == 2147483647 {
		goto k
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = T + j
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aF + j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = U + j
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aG - j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = l0 + 112
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 0 <= base.I32_extend8_s(q) {
		r = j
		goto b
	}
	if q&224 == 192 {
		r = 2
		goto b
	}
	if q&240 == 224 {
		r = 3
		goto b
	}
	if q&248 == 240 {
		goto l
	}
	X = 0
m:
	r = X
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = r + W
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
	a6 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	aI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a7
	d = l0 + 148
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Y == aJ {
		goto n
	}
	e = Y
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bb
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a0
	af = 1
p:
	m.G0 = b + 80
	m.StepsLeft = c
	return af
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	I = base.B2i32(aj == ak)
	goto f
a:
	af = 0
	goto p
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	J = i - 24
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if aq == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i-20)))
	if ar != 0 {
		K = i - 12
		as = *(*int32)(unsafe.Add(a, uint32(K)+8))
		a2 = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16779350
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = as
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16930128
		L = l0 + 112
		a3 = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
		at = *(*int32)(unsafe.Add(a, uint32(L)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*int32)(unsafe.Add(a, uint32(i-20))) = I
	N = i - 12
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(N))) = a4
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = au
	av = base.I32_div_s(ao-an, int32(40))
	*(*int32)(unsafe.Add(a, uint32(i-16))) = av + ap
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	p = l0 + 180
	v = l0 + 188
	w = l0 + 184
	P = 0
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = ax - x
	if 1073741822 < Q {
		A = P
		goto c
	}
	y = 1
	R = Q << (uint(y) % 32)
	if uint32(R) <= uint32(y) {
		goto s
	}
	z = R
t:
	if x != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	az = Fn7300(m, z)
	a = m.M
	c = m.StepsLeft
	n = az
v:
	if n == 0 {
		A = P
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n + (aA - aB)
	S = 1
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n + (aC-aD)<<(uint(S)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	A = S
c:
	if A == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	o = aE
	goto j
s:
	z = y
	goto t
u:
	m.StepsLeft = c - 1
	ay = Fn7303(m, x, z)
	a = m.M
	c = m.StepsLeft
	n = ay
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
l:
	X = 4
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	f = l0 + 136
	k = l0 + 144
	s = l0 + 140
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != aK {
		h = B
		u = l
		E = t
		goto d
	}
	if B != t {
		h = B
		u = l
		E = t
		goto d
	}
	C = 1
	Z = (t - l) << (uint(C) % 32)
	if uint32(Z) <= uint32(C) {
		goto x
	}
	D = Z
y:
	if l != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	aM = Fn7300(m, D)
	a = m.M
	c = m.StepsLeft
	g = aM
A:
	if g == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g + (aN - aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + (aP - aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g + (aR-aS)<<1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	h = aT
	u = g
	E = aU
d:
	if h == E {
		goto C
	}
D:
	ae = 1
E:
	if ae == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aZ
	goto o
x:
	D = C
	goto y
z:
	m.StepsLeft = c - 1
	aL = Fn7303(m, l, D)
	a = m.M
	c = m.StepsLeft
	g = aL
	goto A
B:
	ae = 0
	goto E
C:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == F {
		goto F
	}
	aa = h - F
	if aa != 0 {
		goto G
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aW
	ac = aV
	ad = aX
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad - ab + ac
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	goto D
F:
	ab = h
	ac = u
	ad = h
	goto I
G:
	base.MemoryCopy(m, u, F, aa)
	goto H
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, b, g, r, L, s, t, u, v, w, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, h, aO, N, aP, O, P, aQ, aR, j, aS, z int32
	var aT, Q, R, A, S, T, aU, U, V, k, W, l, n, B, C, X int32
	var aV, Y, aW, aX, aY, o, aZ, a0, Z, aa, D, ab, i, ac, E, p int32
	var F, q, a1, ad, a2, G, a3, a4, ae, a5, a6, af, H, a7, I, J int32
	var ag, K, a8, ah, a9, ba, bb, bc, ai, aj, ak, al, am, an, ao, ap int32
	var bd, be, bf, bg, bh, bi, e, bj, bk, bl int32
	var bm, bn, bo, bp int64
	f = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	b = l0
	g = l1
	r = l2
	L = f
	s = f
	t = f
	u = f
	v = f
	w = f
	x = f
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	y = f
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	h = L
i:
	aO = m.G1
	if h != 0 {
		goto j
	}
	N = 1
k:
	if N == 0 {
		z = h
		goto b
	}
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(y == O) != 0 {
		goto l
	}
	j = h
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	z = j
b:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	A = z
	S = s
	T = v
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	U = t
	V = u
	k = w
r:
	W = A
	l = S
	n = U
	B = V
	C = T
	X = x
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = m.G1
	if aV == 0 {
		goto t
	}
	E = W
	p = l
	F = B
	q = X
u:
	a1 = m.G1
	if q != 0 {
		goto v
	}
	ad = 1
w:
	if ad != 0 {
		goto x
	}
	H = p
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	ah = n
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = av
	g = aE
	r = aw
	L = ax
	s = ay
	t = az
	u = aC
	v = aA
	w = aB
	x = aD
	goto e
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ap
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
	m.StepsLeft = c
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto g
h:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = aN
	goto i
j:
	N = aO
	goto k
l:
	P = 1
	m.StepsLeft = c - 1
	aQ = Fn742(m, b, P)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == P {
		ai = h
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = x
		ap = 0
		goto c
	}
	j = aQ
	goto m
n:
	if j != 0 {
		z = j
		goto b
	}
	m.StepsLeft = c
	return 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	A = base.B2i32(uint32((R-58)&255) < 246)
	S = Q
	T = R
	goto p
q:
	if A != 0 {
		goto C
	}
	U = 0
	V = 10
	k = b + 112
	goto r
t:
	Y = B - 1
	if Y == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY + o
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ + o
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = a0 - o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= aa {
		i = o
		goto a
	}
	D = aa & 255
	if D&224 == 192 {
		i = 2
		goto a
	}
	if D&240 == 224 {
		i = 3
		goto a
	}
	if D&248 == 240 {
		goto F
	}
	ab = 0
G:
	i = ab
a:
	ac = l + i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	E = i
	p = ac
	F = Y
	q = Z
	goto u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16842993
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16815695
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	bn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	m.StepsLeft = c
	return 0
F:
	ab = 4
	goto G
v:
	ad = a1
	goto w
x:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
	ae = E
I:
	a5 = m.G1
	if a5 != 0 {
		goto J
	}
	if ae == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = a6
L:
	H = af
	goto y
H:
	G = 1
	m.StepsLeft = c - 1
	a3 = Fn742(m, b, G)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == G {
		ai = E
		aj = p
		ak = n
		al = F
		am = C
		an = k
		ao = q
		ap = G
		goto c
	}
	ae = a3
	goto I
J:
	af = p
	goto L
K:
	m.StepsLeft = c
	return 0
z:
	I = 10
	J = 48
	ag = C + n*I - J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a8 = base.B2i32(uint32((K-J)&255) < uint32(I))
	if uint32((K-J)&255) < uint32(I) {
		W = a8
		l = H
		n = ag
		B = F
		C = K
		X = q
		goto s
	}
	ah = ag
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	m.StepsLeft = c
	return 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16842993
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16815731
	bo = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	m.StepsLeft = c
	return 0
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, bo, bp, f, r int32
	var B, aw, Y, Z, aa, bq, br, bs, bt, bu, bv, bw, g, bx, by, ax int32
	var d, bz, ay, bA, bB, c, bC, az, h, i, bD, bE, aA, aB, C, bF int32
	var ab, aC, bG, bH, bI, aD, aE, D, u, bJ, bK, aF, bL, aG, bM, ac int32
	var aH, ad, ae, bN, E, bO, bP, bQ, bR, bS, F, bT, bU, bV, bW, e int32
	var aI, aJ, aK, bX, bY, bZ, b0, b1, b2, b3, v, b4, b5, aL, aM, af int32
	var G, w, b6, aN, b7, ag, b8, aO, b9, ca, ah, cb, cc, cd, H, I int32
	var ce, ai, cf, cg, aP, ch, ci, cj, ck, J, K, cl, cm, cn, aj, co int32
	var cp, cq, ak, al, cr, aQ, cs, ct, cu, L, N, O, P, cv, cw, cx int32
	var cy, cz, cA, Q, cB, cC, cD, cE, cF, cG, cH, R, x, cI, aR, cJ int32
	var cK, cL, cM, cN, am, cO, cP, cQ, S, an, aS, cR, cS, cT, cU, cV int32
	var cW, cX, aT, cY, cZ, ao, c0, aU, aV, c1, c2, aW, c3, c4, c5, c6 int32
	var c7, c8, c9, ap, da, db, dc, aX, dd, aq, de, T, df, dg, dh, U int32
	var V, di, aY, dj, dk, aZ, a0, a1, dl, a2, ar, dm, dn, W, do, dp int32
	var dq, y, X, dr, a3, ds, dt, as, a4, du, at, dv, dw, dx, dy, dz int32
	var a5, dA, dB, z, a6, dC, dD, dE, dF, dG, dH, dI, au, dJ, dK, a7 int32
	var A, a8, dL, dM, a9, dN, dO, dP, dQ, av, dR, ba, dS, dT, bb, bc int32
	var dU, dV, dW, dX, dY, dZ, bd, d0, d1, d2, d3, d4, j, k, l, n int32
	var o, p, d5, d6, d7, d8, d9, ea, s, eb, ec, ed int32
	_ = cs
	t = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	f = l0
	r = l1
	B = l2
	aw = t
	Y = t
	Z = t
	aa = t
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	g = t
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	d = aw
n:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(g == ay) != 0 {
		goto o
	}
	c = Y
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	h = Z
	i = aa
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	D = f
	u = r
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	aG = D
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	aH = aG
z:
	ad = aH
	ae = u
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	R = ad
	x = ae
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aq = R
G:
	de = m.G1
	if de != 0 {
		goto H
	}
	T = base.B2i32(aq == 0)
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	U = T
	V = x
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	aZ = U
M:
	a0 = aZ
	a1 = V
N:
	dl = m.G1
	if dl == 0 {
		goto O
	}
	a2 = a0
	ar = a1
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	W = a2
R:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	dq = m.G1
	if dq == 0 {
		goto U
	}
	y = W
	X = ar
d:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	dt = m.G1
	if dt == 0 {
		goto X
	}
	as = y
	a4 = X
Y:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	d4 = m.G1
	if d4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bj
	r = bp
	B = bk
	aw = bl
	Y = bm
	Z = bn
	aa = bo
	goto j
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = p
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 28
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	g = bw
	goto l
m:
	by = m.G0
	ax = by - 32
	m.G0 = ax
	d = ax
	goto n
o:
	m.StepsLeft = b - 1
	bA = Fn2338(m, B, 17835988)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = f
		k = r
		l = Y
		n = Z
		o = aa
		p = 0
		goto a
	}
	c = bA
	goto p
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.B2i32(az&1 == 0)
	i = az
	goto r
s:
	if h != 0 {
		a2 = f
		ar = r
		goto P
	}
	if f < 0 {
		y = f
		X = r
		goto d
	}
	goto t
u:
	if f == 0 {
		goto ac
	}
	if f != 1 {
		y = f
		X = r
		goto d
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if aB == aA {
		ab = aA
		goto e
	}
	C = aB >> 1
	bF = base.B2i32(C == 0)
	if C == 0 {
		ad = C
		ae = bF
		goto A
	}
	ab = C
e:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16957783
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	if i&16 != 0 {
		goto ad
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bI = Fn6142(m, bH)
	a = m.M
	b = m.StepsLeft
	aD = base.B2i32(base.B2i32(bI != 0) != 0)
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	aE = d + 4
	D = aE
	u = aE
	goto v
ac:
	ab = 2
	goto e
ad:
	aD = aC
	goto ae
w:
	m.StepsLeft = b - 1
	bK = Fn2457(m, 940, D, 941, u)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bL = m.G1
	if bL == aF {
		j = D
		k = u
		l = c
		n = h
		o = i
		p = aF
		goto a
	}
	aG = bK
	goto x
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ac != 0 {
		as = ac
		a4 = u
		goto Y
	}
	aH = ac
	goto z
B:
	E = 0
	bO = m.G1
	if bO == 2 {
		goto af
	}
	e = c
	aI = E
	aJ = E
	aK = E
ag:
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	v = E
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	af = aI
	G = aJ
	w = aK
ak:
	b6 = m.G1
	if b6 == 0 {
		goto al
	}
	ag = af
am:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(v == aO) != 0 {
		goto an
	}
	ah = ag
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
	H = ah
	I = G
aq:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto ar
	}
	aP = H
as:
	ch = m.G1
	if ch == 0 {
		goto at
	}
	J = aP
	K = I
au:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(v == 2) != 0 {
		goto av
	}
	aj = J
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	ak = e
	al = aj
ay:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(v == 3) != 0 {
		goto az
	}
b:
	cu = m.G1
	if cu == 0 {
		goto aA
	}
f:
	cE = m.G1
	if cE == 1 {
		j = ad
		k = ae
		l = c
		n = h
		o = i
		p = 2
		goto a
	}
	goto C
af:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = bT
	aI = bW
	aJ = bU
	aK = bV
	goto ag
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = P
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = w
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	goto f
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	v = b3
	goto ai
aj:
	b5 = m.G0
	aL = b5 - 16
	m.G0 = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = aM
	G = base.B2i32(aM == 2)
	w = aL
	goto ak
al:
	if G != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b7 = base.B2i32(aN <= 0)
	if aN <= 0 {
		goto b
	}
	ag = b7
	goto am
an:
	m.StepsLeft = b - 1
	b9 = Fn1319(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		L = e
		N = ag
		O = G
		P = 0
		goto c
	}
	ah = b9
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	cd = *(*int32)(unsafe.Add(a, _consts[18]))
	H = cd
	I = cc
	goto aq
ar:
	ai = 1
	m.StepsLeft = b - 1
	cf = Fn6295(m, I, H, ai, w)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == ai {
		L = e
		N = H
		O = I
		P = ai
		goto c
	}
	aP = cf
	goto as
at:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ci&128 == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+76))
	J = ck
	K = cj
	goto au
av:
	m.StepsLeft = b - 1
	cm = Fn6256(m, J, K)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		L = e
		N = J
		O = K
		P = 2
		goto c
	}
	aj = cm
	goto aw
ax:
	if aj == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, _consts[19]))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ak = cq
	al = cp
	goto ay
az:
	aQ = 0
	m.StepsLeft = b - 1
	cs = Fn6295(m, ak, al, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		L = ak
		N = al
		O = K
		P = 3
		goto c
	}
	goto b
aA:
	m.G0 = w + 16
	goto f
D:
	cG = *(*int32)(unsafe.Add(a, _consts[19]))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	R = cH
	x = cG
	goto E
F:
	aR = 0
	cJ = m.G1
	if cJ == 2 {
		goto aB
	}
	S = R
	an = x
	aS = aR
aC:
	cR = m.G1
	if cR == 2 {
		goto aD
	}
	aT = aR
aE:
	cY = m.G1
	if cY == 0 {
		goto aF
	}
	ao = aS
aG:
	c0 = m.G1
	aU = 0
	if base.B2i32(c0 == aU)|base.B2i32(aT == aU) != 0 {
		goto aH
	}
	aW = S
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		j = R
		k = x
		l = c
		n = h
		o = i
		p = 3
		goto a
	}
	aq = aX
	goto G
aB:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	S = cO
	an = cP
	aS = cQ
	goto aC
aK:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aV
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = S
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	aX = 0
	goto g
aD:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aT = cX
	goto aE
aF:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cZ
	goto aG
aH:
	aV = 0
	m.StepsLeft = b - 1
	c1 = Fn6172(m, ao, S, an, aV)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aK
	}
	aW = c1
	goto aI
aJ:
	aX = aW
	goto g
H:
	T = aq
	goto I
J:
	if T != 0 {
		a0 = T
		a1 = x
		goto N
	}
	dg = *(*int32)(unsafe.Add(a, _consts[19]))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+76))
	U = dh
	V = dg
	goto K
L:
	aY = 0
	m.StepsLeft = b - 1
	dj = Fn6295(m, U, V, aY, aY)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = U
		k = V
		l = c
		n = h
		o = i
		p = 4
		goto a
	}
	aZ = dj
	goto M
O:
	m.G0 = d + 32
	m.StepsLeft = b
	return B
Q:
	dn = *(*int32)(unsafe.Add(a, _consts[17]))
	W = dn
	goto R
S:
	m.StepsLeft = b - 1
	Fn2311(m, W, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = W
		k = ar
		l = c
		n = h
		o = i
		p = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a3 = 1
	m.StepsLeft = b - 1
	Fn6149(m, y, 0, a3)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a3 {
		j = y
		k = X
		l = c
		n = h
		o = i
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = 0
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	z = as
	a6 = at
aM:
	dC = m.G1
	if dC == 2 {
		goto aN
	}
	au = at
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	A = a6
	a8 = at
aQ:
	dL = m.G1
	if dL == 0 {
		goto aR
	}
aS:
	dM = m.G1
	a9 = 0
	if base.B2i32(dM == a9)|base.B2i32(au == a9) != 0 {
		goto aT
	}
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
aW:
	dP = m.G1
	if dP == 0 {
		goto aX
	}
	av = A
aY:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(au == 1) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
a2:
	d3 = m.G1
	if d3 == 1 {
		j = as
		k = a4
		l = c
		n = h
		o = i
		p = 7
		goto a
	}
	goto aa
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a5)))
	dB = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	z = dA
	a6 = dB
	goto aM
h:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bc
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = z
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bb
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	goto a2
aN:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	au = dI
	goto aO
aP:
	dK = m.G0
	a7 = dK - 16
	m.G0 = a7
	A = a7
	a8 = base.B2i32(4294967287 < uint32(z-9))
	goto aQ
aR:
	if a8 != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2330(m, 16873332, A)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bb = A
		bc = 0
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	av = dQ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2450(m, av, z)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dS = m.G1
	if dS == ba {
		bb = av
		bc = ba
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cd, ce, cf, cg, ch, y, ci, cj, ck, cl, cm, cn, co, ao, bk int32
	var N, i, O, P, j, cp, cq, cr, cs, ct, cu, cv, h, cw, cx, ap int32
	var bl, cy, bm, bn, cz, cA, cB, cC, cD, aL, cE, cF, cG, aq, aM, bo int32
	var cH, cI, cJ, cK, cL, cM, cN, bp, cO, cP, aN, cQ, bq, cR, cS, br int32
	var cT, cU, cV, cW, cX, cY, cZ, aO, c0, c1, c2, bs, c3, aP, c4, c int32
	var c5, d, c6, Q, c7, c8, c9, da, db, R, dc, dd, de, df, dg, S int32
	var bt, bu, bv, bw, dh, di, dj, dk, dl, dm, dn, ar, do, bx, dp, dq int32
	var dr, T, U, as, at, ds, by, dt, bz, du, dv, aQ, dw, V, dx, dy int32
	var bA, dz, W, dA, au, aR, dB, bB, dC, dD, aS, dE, dF, aT, aU, aV int32
	var aW, dG, dH, dI, dJ, dK, dL, X, dM, dN, dO, aX, bC, dP, av, dQ int32
	var bD, dR, dS, e, dT, bE, Y, Z, dU, dV, dW, aY, dX, aw, aa, dY int32
	var aZ, dZ, d0, d1, d2, d3, a0, d4, d5, d6, ax, ay, ab, d7, d8, d9 int32
	var ea, eb, ec, ed, v, ee, bF, a1, ef, eg, az, eh, ei, bG, ej, f int32
	var ek, el, ac, em, bH, en, eo, ep, bI, I, eq, er, a2, es, bJ, bK int32
	var aA, et, eu, ev, aB, ew, ad, a3, ex, ey, ez, ae, eA, eB, a4, eC int32
	var eD, eE, a5, eF, bL, bM, bN, eG, eH, eI, bO, aC, eJ, z, A, B int32
	var C, eK, eL, eM, eN, eO, eP, a6, eQ, eR, eS, bP, eT, J, eU, eV int32
	var eW, eX, eY, eZ, bQ, e0, e1, a7, aD, e2, e3, e4, e5, e6, e7, e8 int32
	var a8, e9, bR, fa, fb, a9, fc, fd, bS, fe, bT, bU, ff, fg, fh, fi int32
	var fj, fk, bV, fl, fm, fn, fo, fp, fq, fr, bW, fs, bX, bY, w, k int32
	var ba, u, ft, bZ, fu, fv, b0, fw, aE, fx, bb, fy, fz, fA, fB, fC int32
	var bc, fD, fE, fF, aF, aG, af, fG, fH, fI, fJ, fK, fL, fM, x, fN int32
	var b1, bd, fO, fP, aH, fQ, fR, b2, fS, g, fT, fU, ag, fV, b3, fW int32
	var fX, fY, b4, K, fZ, f0, be, f1, b5, b6, aI, f2, f3, f4, aJ, f5 int32
	var ah, bf, f6, f7, f8, ai, f9, ga, bg, gb, gc, gd, bh, ge, b7, b8 int32
	var b9, gf, gg, gh, ca, aK, gi, D, E, F, G, gj, gk, gl, gm, gn int32
	var gp, bi, gq, gr, gs, cb, gt, aj, gu, gv, gw, gx, gy, gz, bj, gA int32
	var ak, al, am, an, gB, cc, gC, gD, gE, l, n, o, p, q, r, s int32
	var t, gF, gG, gH, gI, gJ, gK, H, gL, gM, gN int32
	_, _, _ = fd, gv, gC
	L = 0
	cd = m.G1
	if cd == 2 {
		goto n
	}
	ao = l0
	bk = l1
	N = l2
	i = L
	O = L
	P = L
	j = L
o:
	cp = m.G1
	if cp == 2 {
		goto p
	}
	h = L
q:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto r
	}
	ap = base.B2i32(N == 0)
s:
	if ap != 0 {
		goto t
	}
	bl = 1
u:
	if bl != 0 {
		goto v
	}
	c = ao
w:
	c5 = m.G1
	if c5 != 0 {
		goto x
	}
	d = c + 8
y:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	av = N
A:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	e = P
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	Y = av
	Z = O
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	aw = Y
	aa = Z
G:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	J = aw
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	bW = J
M:
	fs = m.G1
	if fs == 0 {
		goto N
	}
	bX = bW
	bY = aa
	w = j
O:
	k = bX
	ba = i
	u = bY
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = m.G1
	if ft == 0 {
		goto Q
	}
	aE = ba
R:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	aj = aE
T:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
V:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 8) != 0 {
		goto W
	}
	bj = aj
X:
	gA = m.G1
	if gA == 0 {
		goto Y
	}
	ak = k
	al = bj
	am = u
	an = w
d:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 9) != 0 {
		goto Z
	}
aa:
	gE = m.G1
	if gE == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+24))
	co = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ao = ci
	bk = co
	N = cj
	i = ck
	O = cl
	P = cm
	j = cn
	goto o
a:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = t
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 28
	m.StepsLeft = b
	return 0
p:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	h = cv
	goto q
r:
	ap = bk
	goto s
t:
	bl = cw
	goto u
v:
	cy = m.G1
	bm = 0
	if base.B2i32(cy == bm)|base.B2i32(h == bm) != 0 {
		goto ac
	}
	aP = ao
ad:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
	c = aP
	goto w
ac:
	bn = 0
	cz = m.G1
	if cz == 2 {
		goto af
	}
	aq = 16879718
	aM = 5
	bo = bn
ag:
	cH = m.G1
	if cH == 2 {
		goto ah
	}
	bp = bn
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	aN = bo
ak:
	cQ = m.G1
	bq = 0
	if base.B2i32(cQ == bq)|base.B2i32(bp == bq) != 0 {
		goto al
	}
	br = aq
am:
	cT = m.G1
	if cT == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = m.G1
	if c3 == 1 {
		l = ao
		n = ap
		o = N
		p = i
		q = O
		r = P
		s = j
		t = 0
		goto a
	}
	aP = bs
	goto ad
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	cF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aq = cE
	aM = cF
	bo = cG
	goto ag
ao:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aq
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	bs = 0
	goto i
ah:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	bp = cN
	goto ai
aj:
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cP
	goto ak
al:
	m.StepsLeft = b - 1
	cR = Fn5245(m, aN, aq, aM, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ao
	}
	br = cR
	goto am
an:
	bs = br
	goto i
ae:
	m.StepsLeft = b
	return aP
x:
	d = ap
	goto y
z:
	Q = 0
	c7 = m.G1
	if c7 == 2 {
		goto ap
	}
	S = 1
	bt = Q
	bu = Q
	bv = Q
	bw = Q
aq:
	dh = m.G1
	if dh == 2 {
		goto ar
	}
	ar = Q
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	T = bt
	U = bu
	as = bv
	at = bw
au:
	ds = m.G1
	if T != 0 {
		goto av
	}
	by = 1
aw:
	if by != 0 {
		goto ax
	}
	V = S
ay:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ar == 1) != 0 {
		goto az
	}
	W = T
aA:
	dA = m.G1
	if dA == 0 {
		goto aB
	}
	au = V
	aR = U
aC:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ar == 2) != 0 {
		goto aD
	}
	aS = au
aE:
	dE = m.G1
	if dE == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = 1
	dP = m.G1
	if dP == bC {
		l = c
		n = d
		o = N
		p = i
		q = O
		r = P
		s = j
		t = bC
		goto a
	}
	av = aX
	goto A
ap:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 20
	db = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+8))
	de = *(*int32)(unsafe.Add(a, uint32(R)+12))
	df = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = dc
	bt = dg
	bu = dd
	bv = de
	bw = df
	goto aq
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aW
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = at
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	aX = 0
	goto e
ar:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	ar = dn
	goto as
at:
	bx = S + 13
	m.StepsLeft = b - 1
	dp = Fn2670(m, bx)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	T = base.B2i32(dp == 0)
	U = bx
	as = dq
	at = dr
	goto au
av:
	by = ds
	goto aw
ax:
	dt = m.G1
	bz = 0
	if base.B2i32(dt == bz)|base.B2i32(ar == bz) != 0 {
		goto aG
	}
	aQ = S
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	V = aQ
	goto ay
aG:
	m.StepsLeft = b - 1
	du = Fn2662(m, as, at, 5, U)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aT = S
		aU = T
		aV = U
		aW = 0
		goto f
	}
	aQ = du
	goto aH
aI:
	aX = aQ
	goto e
az:
	m.StepsLeft = b - 1
	dy = Fn2662(m, as, at, 8197, 20)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dz = m.G1
	if dz == bA {
		aT = V
		aU = T
		aV = U
		aW = bA
		goto f
	}
	W = dy
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(W+16))) = V
	au = V + 1
	aR = W + 12
	goto aC
aD:
	bB = 1
	m.StepsLeft = b - 1
	dC = Fn2766(m, au, bB)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == bB {
		aT = au
		aU = W
		aV = aR
		aW = 2
		goto f
	}
	aS = dC
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dF)
	aX = W
	goto e
B:
	bD = 1
	m.StepsLeft = b - 1
	dR = Fn5258(m, av, 16879744, bD)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bD {
		l = c
		n = d
		o = av
		p = i
		q = O
		r = P
		s = j
		t = 2
		goto a
	}
	e = dR
	goto C
D:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = bE
	Z = base.B2i32(bE&8192 == 0)
	goto E
F:
	if Z == 0 {
		goto aJ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if dV <= 0 {
		ak = Y
		al = i
		am = Z
		an = j
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aY = dW
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(aY)))
	aw = dX
	aa = aY
	goto G
aJ:
	if Y&4161536 != 0 {
		aY = d
		goto aK
	}
	ak = Y
	al = i
	am = Z
	an = j
	goto d
H:
	aZ = 0
	dZ = m.G1
	if dZ == 2 {
		goto aL
	}
	ax = aw
	ay = aZ
	ab = aZ
aM:
	d7 = m.G1
	if d7 == 2 {
		goto aN
	}
	v = aZ
aO:
	ee = m.G1
	bF = 0
	if base.B2i32(ee == bF)|base.B2i32(v == bF) != 0 {
		goto aP
	}
	az = ax
aQ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(v == 1) != 0 {
		goto aR
	}
	f = az
aS:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	ac = ay
aU:
	em = m.G1
	if ac != 0 {
		goto aV
	}
	bH = 1
aW:
	if bH != 0 {
		goto aX
	}
	I = ac
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	a2 = ab
a0:
	es = m.G1
	if es|a2 == 0 {
		goto a1
	}
	aA = a2
a2:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(v == 3) != 0 {
		goto a3
	}
	aB = I
a4:
	ew = m.G1
	if ew == 0 {
		goto a5
	}
	ad = aB
	a3 = aA
a6:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(v == 4) != 0 {
		goto a7
	}
	ae = a3
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	a4 = ad
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(v == 5) != 0 {
		goto bb
	}
	a5 = a4
bc:
	eF = m.G1
	if a5 != 0 {
		goto bd
	}
	bL = 1
be:
	if bL == 0 {
		aC = f
		goto g
	}
	bM = a5
	bN = ae
bf:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(v == 6) != 0 {
		goto bg
	}
	bO = f
bh:
	aC = bO
g:
	eJ = m.G1
	if eJ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eT = m.G1
	if eT == 1 {
		l = c
		n = d
		o = aw
		p = i
		q = aa
		r = e
		s = j
		t = 3
		goto a
	}
	J = bP
	goto I
aL:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ax = d4
	ay = d6
	ab = d5
	goto aM
b:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = C
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = z
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = B
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bP = 0
	goto j
aN:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	v = ed
	goto aO
aP:
	a1 = 0
	m.StepsLeft = b - 1
	ef = Fn6250(m, ax, 2801, a1, a1)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		z = ax
		A = ay
		B = ab
		C = a1
		goto b
	}
	az = ef
	goto aQ
aR:
	m.StepsLeft = b - 1
	ei = Fn5275(m, az)
	a = m.M
	b = m.StepsLeft
	bG = 1
	ej = m.G1
	if ej == bG {
		z = az
		A = ay
		B = ab
		C = bG
		goto b
	}
	f = ei
	goto aS
aT:
	m.StepsLeft = b - 1
	el = Fn1995(m)
	a = m.M
	b = m.StepsLeft
	ac = el
	goto aU
aV:
	bH = em
	goto aW
aX:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(v == 2) != 0 {
		goto bj
	}
	bI = ac
bk:
	I = bI
	goto aY
bj:
	m.StepsLeft = b - 1
	eo = Fn1991(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		z = f
		A = ac
		B = ab
		C = 2
		goto b
	}
	bI = eo
	goto bk
aZ:
	er = *(*int32)(unsafe.Add(a, uint32(I+12)))
	a2 = base.B2i32(er != 1)
	goto a0
a1:
	m.StepsLeft = b - 1
	bJ = Fn1941(m, I)
	a = m.M
	b = m.StepsLeft
	bK = base.B2i32(bJ == 0)
	if bJ == 0 {
		ad = I
		a3 = bK
		goto a6
	}
	aA = bK
	goto a2
a3:
	m.StepsLeft = b - 1
	eu = Fn5233(m, f)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		z = f
		A = I
		B = aA
		C = 3
		goto b
	}
	aB = eu
	goto a4
a5:
	if aB == 0 {
		bM = aB
		bN = aA
		goto bf
	}
	aC = f
	goto g
a7:
	m.StepsLeft = b - 1
	ey = Fn1946(m, f)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		z = f
		A = ad
		B = a3
		C = 4
		goto b
	}
	ae = ey
	goto a8
a9:
	eB = base.B2i32(ad == ae)
	if ad == ae {
		aC = f
		goto g
	}
	a4 = eB
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5233(m, f)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		z = f
		A = a4
		B = ae
		C = 5
		goto b
	}
	a5 = eD
	goto bc
bd:
	bL = eF
	goto be
bg:
	m.StepsLeft = b - 1
	eH = Fn5343(m, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		z = f
		A = bM
		B = bN
		C = 6
		goto b
	}
	bO = eH
	goto bh
bi:
	bP = aC
	goto j
J:
	eV = m.G1
	if eV == 2 {
		goto bl
	}
	a7 = e
	aD = J
bm:
	e2 = m.G1
	if e2 == 2 {
		goto bn
	}
	a8 = 0
bo:
	e9 = m.G1
	bR = 0
	if base.B2i32(e9 == bR)|base.B2i32(a8 == bR) != 0 {
		goto bp
	}
	a9 = aD
bq:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(a8 == 1) != 0 {
		goto br
	}
k:
	fo = m.G1
	if fo == 1 {
		l = c
		n = d
		o = J
		p = i
		q = aa
		r = e
		s = j
		t = 4
		goto a
	}
	goto K
bl:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 8
	eZ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	a7 = e0
	aD = e1
	goto bm
l:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bU
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = a7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 8
	goto k
bn:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a8 = e8
	goto bo
bp:
	m.StepsLeft = b - 1
	fa = Fn1944(m, aD)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bT = aD
		bU = 0
		goto l
	}
	a9 = fa
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn1971(m, a7, a9)
	a = m.M
	b = m.StepsLeft
	bS = 1
	fe = m.G1
	if fe == bS {
		bT = a9
		bU = bS
		goto l
	}
	goto k
L:
	m.StepsLeft = b - 1
	fq = Fn5318(m, e, J)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = c
		n = d
		o = J
		p = i
		q = aa
		r = e
		s = j
		t = 5
		goto a
	}
	bW = fq
	goto M
N:
	bX = 1
	bY = 4
	w = c + 16
	goto O
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&8192 == 0 {
		goto bs
	}
	if uint32(int32(uint32(bZ)>>15)&127) <= uint32(k) {
		ak = k
		al = d
		am = u
		an = w
		goto d
	}
	b0 = d
bt:
	fw = *(*int32)(unsafe.Add(a, uint32(b0+u)))
	aE = fw
	goto R
bs:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if fu <= k {
		ak = k
		al = ba
		am = u
		an = w
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)))
	b0 = fv
	goto bt
S:
	bb = 0
	fy = m.G1
	if fy == 2 {
		goto bu
	}
	aF = aE
	aG = bb
	af = bb
bv:
	fG = m.G1
	if fG == 2 {
		goto bw
	}
	x = bb
bx:
	fN = m.G1
	b1 = 0
	if base.B2i32(fN == b1)|base.B2i32(x == b1) != 0 {
		goto by
	}
	aH = aF
bz:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(x == 1) != 0 {
		goto bA
	}
	g = aH
bB:
	fT = m.G1
	if fT == 0 {
		goto bC
	}
	ag = aG
bD:
	fV = m.G1
	if ag != 0 {
		goto bE
	}
	b3 = 1
bF:
	if b3 != 0 {
		goto bG
	}
	K = ag
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	be = af
bJ:
	f1 = m.G1
	if f1|be == 0 {
		goto bK
	}
	aI = be
bL:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(x == 3) != 0 {
		goto bM
	}
	aJ = K
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
	ah = aJ
	bf = aI
bP:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(x == 4) != 0 {
		goto bQ
	}
	ai = bf
bR:
	f9 = m.G1
	if f9 == 0 {
		goto bS
	}
	bg = ah
bT:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(x == 5) != 0 {
		goto bU
	}
	bh = bg
bV:
	ge = m.G1
	if bh != 0 {
		goto bW
	}
	b7 = 1
bX:
	if b7 == 0 {
		aK = g
		goto h
	}
	b8 = bh
	b9 = ai
bY:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(x == 6) != 0 {
		goto bZ
	}
	ca = g
b0:
	aK = ca
h:
	gi = m.G1
	if gi == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gt = m.G1
	if gt == 1 {
		l = c
		n = d
		o = k
		p = aE
		q = u
		r = e
		s = w
		t = 6
		goto a
	}
	aj = cb
	goto T
bu:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aF = fD
	aG = fF
	af = fE
	goto bv
c:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = G
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = D
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = F
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	cb = 0
	goto m
bw:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	x = fM
	goto bx
by:
	bd = 0
	m.StepsLeft = b - 1
	fO = Fn6250(m, aF, 2801, bd, bd)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		D = aF
		E = aG
		F = af
		G = bd
		goto c
	}
	aH = fO
	goto bz
bA:
	m.StepsLeft = b - 1
	fR = Fn5275(m, aH)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fS = m.G1
	if fS == b2 {
		D = aH
		E = aG
		F = af
		G = b2
		goto c
	}
	g = fR
	goto bB
bC:
	m.StepsLeft = b - 1
	fU = Fn1995(m)
	a = m.M
	b = m.StepsLeft
	ag = fU
	goto bD
bE:
	b3 = fV
	goto bF
bG:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(x == 2) != 0 {
		goto b2
	}
	b4 = ag
b3:
	K = b4
	goto bH
b2:
	m.StepsLeft = b - 1
	fX = Fn1991(m)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		D = g
		E = ag
		F = af
		G = 2
		goto c
	}
	b4 = fX
	goto b3
bI:
	f0 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	be = base.B2i32(f0 != 1)
	goto bJ
bK:
	m.StepsLeft = b - 1
	b5 = Fn1941(m, K)
	a = m.M
	b = m.StepsLeft
	b6 = base.B2i32(b5 == 0)
	if b5 == 0 {
		ah = K
		bf = b6
		goto bP
	}
	aI = b6
	goto bL
bM:
	m.StepsLeft = b - 1
	f3 = Fn5233(m, g)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		D = g
		E = K
		F = aI
		G = 3
		goto c
	}
	aJ = f3
	goto bN
bO:
	if aJ == 0 {
		b8 = aJ
		b9 = aI
		goto bY
	}
	aK = g
	goto h
bQ:
	m.StepsLeft = b - 1
	f7 = Fn1946(m, g)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		D = g
		E = ah
		F = bf
		G = 4
		goto c
	}
	ai = f7
	goto bR
bS:
	ga = base.B2i32(ah == ai)
	if ah == ai {
		aK = g
		goto h
	}
	bg = ga
	goto bT
bU:
	m.StepsLeft = b - 1
	gc = Fn5233(m, g)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		D = g
		E = bg
		F = ai
		G = 5
		goto c
	}
	bh = gc
	goto bV
bW:
	b7 = ge
	goto bX
bZ:
	m.StepsLeft = b - 1
	gg = Fn5343(m, g)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		D = g
		E = b8
		F = b9
		G = 6
		goto c
	}
	ca = gg
	goto b0
b1:
	cb = aK
	goto m
U:
	m.StepsLeft = b - 1
	gv = Fn5258(m, e, 16940013, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		l = c
		n = d
		o = k
		p = aj
		q = u
		r = e
		s = w
		t = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	gy = Fn5318(m, e, aj)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		l = c
		n = d
		o = k
		p = aj
		q = u
		r = e
		s = w
		t = 8
		goto a
	}
	bj = gy
	goto X
Y:
	k = k + 1
	ba = bj
	u = u + 4
	goto P
Z:
	cc = 1
	m.StepsLeft = b - 1
	gC = Fn5258(m, e, 16879732, cc)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == cc {
		l = c
		n = d
		o = ak
		p = al
		q = am
		r = e
		s = an
		t = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return e
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, c int32
	var I, J, ac, ad, ae, af, ag, aP, aQ, aR, aS, aT, aU, aV, l, aW int32
	var aX, ah, K, ai, aY, aZ, aj, L, n, s, t, j, o, ak, a0, i int32
	var N, a1, a2, p, al, O, P, u, a3, am, a4, a5, a6, an, Q, R int32
	var S, k, a7, a8, a9, T, ao, ba, ap, U, aq, V, v, g, W, bb int32
	var X, ar, as, w, x, y, bc, bd, at, be, au, z, av, Y, Z, bf int32
	var A, bg, bh, bi, bj, aa, bk, bl, bm, d, aw, ax, ay, az, q, B int32
	var C, D, E, F, G, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, ab, bx, H, aA, aB, r float64
	h = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	c = l0
	I = l1
	J = l2
	ac = h
	ad = h
	ae = h
	af = h
	ag = h
	ab = float64(0)
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	l = h
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	n = ac
	s = ad
	t = ae
	j = af
	o = ag
	ak = h
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	O = n
	P = s
	u = t
k:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(l == am) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	an = j
o:
	Q = O
	R = P
	S = u
	k = an
c:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	v = Q
	g = R
	W = S
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	w = v
	x = W
	y = k
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	au = c
u:
	z = au
	av = w
	Y = x
	Z = y
v:
	bf = m.G1
	if bf != 0 {
		goto w
	}
	A = o + 12
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	aa = z
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	H = ab
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bw = *(*float64)(unsafe.Add(a, uint32(e)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aH
	I = aO
	J = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	ag = aN
	ab = bw
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return float64(0)
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto g
h:
	aX = m.G0
	ah = aX - 16
	m.G0 = ah
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = K & 16384
	if ai != 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aj = aY
	L = aZ
G:
	n = L
	s = aj
	t = base.B2i32(L == 0)
	j = K
	o = ah
	ak = ai
	goto i
F:
	aj = c + 8
	L = int32(uint32(K)>>15) & 7
	goto G
j:
	if t != 0 {
		Q = n
		R = s
		S = t
		k = j
		goto c
	}
	i = n
	N = n<<2 + s - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 == 0 {
		i = i - 1
		N = N - 4
		goto H
	}
I:
	if ak == 0 {
		goto J
	}
	p = int32(uint32(j)>>15) & 7
K:
	al = base.B2i32(uint32(p) <= uint32(i))
	if uint32(p) <= uint32(i) {
		Q = al
		R = p
		S = i
		k = j
		goto c
	}
	O = al
	P = p
	u = i
	goto k
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = a2
	goto K
l:
	m.StepsLeft = b - 1
	Fn1568(m, c, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = c
		C = O
		D = P
		E = u
		F = j
		G = 0
		goto a
	}
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = a6
	goto o
p:
	if k&16384 != 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = a8
	ao = a9
M:
	ba = *(*int32)(unsafe.Add(a, uint32(T<<2+ao-4)))
	ap = T<<5 - base.I32_clz(ba)
	U = ap - 128
	aq = U & (U >> 31)
	if 32 < U {
		goto N
	}
	V = aq
O:
	v = base.B2i32(V == 0)
	g = V
	W = aq
	goto q
L:
	T = int32(uint32(k)>>15) & 7
	ao = c + 8
	goto M
N:
	V = ap - 160
	goto O
r:
	if v != 0 {
		z = c
		av = v
		Y = W
		Z = k
		goto v
	}
	X = 31
	ar = g >> (uint(X) % 32)
	as = g ^ ar - ar
	w = as & X
	x = int32(uint32(g) >> (uint(X) % 32))
	y = int32(uint32(as) >> 5)
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn1634(m, c, x, y, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	be = m.G1
	if be == at {
		B = c
		C = w
		D = g
		E = x
		F = y
		G = at
		goto a
	}
	au = bd
	goto u
w:
	A = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn1629(m, z, I, A, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = z
		C = A
		D = g
		E = Y
		F = Z
		G = 2
		goto a
	}
	goto z
A:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = bj
	goto B
C:
	m.StepsLeft = b - 1
	bx = Fn1607(m, aa)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		B = aa
		C = A
		D = g
		E = Y
		F = Z
		G = 3
		goto a
	}
	H = bx
	goto D
E:
	d = g - J
	if 1024 <= d {
		goto P
	}
	if -1023 < d {
		r = H
		q = d
		goto b
	}
	aB = base.F64_mul(H, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto Q
	}
	ay = -2960
	if uint32(d) <= uint32(ay) {
		goto R
	}
	az = d
S:
	r = base.F64_mul(aB, float64(2.004168360008973e-292))
	q = az + 1938
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
P:
	aA = base.F64_mul(H, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto T
	}
	aw = 3069
	if uint32(aw) <= uint32(d) {
		goto U
	}
	ax = d
V:
	r = base.F64_mul(aA, float64(8.98846567431158e+307))
	q = ax - 2046
	goto b
T:
	r = aA
	q = d - 1023
	goto b
U:
	ax = aw
	goto V
Q:
	r = aB
	q = d + 969
	goto b
R:
	az = ay
	goto S
}
func Fn1664(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, a2, a3, a4, a5, a6, t, a7, a8, a9, ba, bb, d, an, i, f int32
	var e, bc, bd, be, bf, bg, bh, bi, g, bj, u, bk, D, ao, O, bl int32
	var E, F, bm, ap, aq, ar, bn, bo, bp, bq, br, v, bs, bt, bu, bv int32
	var bw, P, Q, R, S, as, bx, by, bz, bA, bB, bC, bD, at, bE, T int32
	var au, bF, av, aw, U, V, bG, ax, G, ay, bH, bI, az, bJ, bK, bL int32
	var bM, bN, bO, bP, w, bQ, bR, bS, aA, bT, b, bU, aB, aC, H, I int32
	var bV, W, X, bW, aD, bX, Y, bY, aE, Z, bZ, b0, b1, x, b2, J int32
	var b3, K, b4, b5, b6, b7, b8, aa, b9, ca, cb, j, ab, ac, cc, cd int32
	var ce, cf, cg, ch, ci, ad, cj, aF, ck, cl, k, cm, ae, cn, af, aG int32
	var aH, aI, aJ, aK, aL, aM, L, aN, co, cp, aO, cq, aP, cr, cs, aQ int32
	var aR, aS, aT, ct, cu, cv, cw, cx, cy, ag, cz, cA, cB, aU, cC, ah int32
	var cD, cE, cF, aV, cG, y, z, A, B, cH, cI, cJ, ai, aj, ak, al int32
	var cK, cL, N, cM, cN, cO, aW, aX, aY, aZ, a0, cP, cQ, am, cR, cS int32
	var cT, l, n, o, p, q, r, cU, cV, cW, cX, cY, cZ, C, c0, c1 int32
	var c2 int32
	var h, a1 int64
	s = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	d = l0
	an = s
	i = s
	f = s
	e = s
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	g = s
l:
	bj = m.G1
	if bj != 0 {
		goto m
	}
	u = base.B2i32(d == 0)
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	E = u
	F = i
p:
	bm = m.G1
	ap = 0
	if base.B2i32(bm == ap)|base.B2i32(g == ap) != 0 {
		goto q
	}
	b = E
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	H = F
	I = f
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	X = H
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	Y = X
c:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	Z = Y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	x = Z
B:
	b2 = m.G1
	if b2 != 0 {
		goto C
	}
	J = b + 12
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	ah = e
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	y = b
	z = x
	A = J
	B = ah
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	ai = y
	aj = z
	ak = A
	al = B
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	N = d
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	cO = m.G1
	if cO == 0 {
		goto P
	}
	aW = N
	aX = ai
	aY = aj
	aZ = ak
	a0 = al
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	am = aW
S:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
U:
	cT = m.G1
	if cT == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = a7
	an = bb
	i = a8
	f = a9
	e = ba
	goto j
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = r
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	m.StepsLeft = c
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto l
m:
	u = an
	goto n
o:
	if u != 0 {
		y = u
		z = i
		A = f
		B = e
		goto b
	}
	if d&3 != 0 {
		y = u
		z = i
		A = f
		B = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 2 {
		y = D
		z = i
		A = f
		B = e
		goto b
	}
	ao = 8194
	if D&ao == ao {
		ai = D
		aj = i
		ak = f
		al = e
		goto K
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if O == d {
		aW = d
		aX = O
		aY = i
		aZ = f
		a0 = e
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	E = O
	F = bl
	goto p
q:
	aq = 2
	ar = 0
	bn = m.G1
	if bn == aq {
		goto W
	}
	P = F
	Q = E
	R = aq
	S = 80
	as = ar
X:
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	at = ar
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
	U = P
	V = as
ab:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(at == ax) != 0 {
		goto ac
	}
	az = U
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		l = d
		n = E
		o = F
		p = f
		q = e
		r = 0
		goto a
	}
	b = aA
	goto r
W:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = bs
	Q = bt
	R = bu
	S = bv
	as = bw
	goto X
af:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	aA = 0
	goto d
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	at = bD
	goto Z
aa:
	T = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if T != 0 {
		goto ag
	}
	av = T
	aw = 0
ah:
	U = av
	V = aw
	goto ab
ag:
	au = T + 12
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	aw = bF
	goto ah
ac:
	G = 0
	ay = 1
	m.StepsLeft = c - 1
	bH = Fn2660(m, V, Q, R, G, G, G, ay, S)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == ay {
		goto af
	}
	az = bH
	goto ad
ae:
	aA = az
	goto d
s:
	aB = b + 56
	h = 0
	*(*int64)(unsafe.Add(a, uint32(aB))) = h
	*(*int64)(unsafe.Add(a, uint32(b+72))) = h
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = h
	*(*int64)(unsafe.Add(a, uint32(b+48))) = h
	*(*int64)(unsafe.Add(a, uint32(b+40))) = h
	*(*int64)(unsafe.Add(a, uint32(b+32))) = h
	*(*int64)(unsafe.Add(a, uint32(b+24))) = h
	aC = b + 16
	*(*int64)(unsafe.Add(a, uint32(aC))) = h
	*(*int32)(unsafe.Add(a, uint32(aB))) = b
	H = base.B2i32(b == 0)
	I = aC
	goto t
u:
	if H != 0 {
		Y = H
		goto c
	}
	W = b & 3
	if W != 0 {
		Y = W
		goto c
	}
	X = W
	goto v
w:
	m.StepsLeft = c - 1
	Fn2721(m, b, b)
	a = m.M
	c = m.StepsLeft
	aD = 1
	bX = m.G1
	if bX == aD {
		l = d
		n = b
		o = X
		p = I
		q = e
		r = aD
		goto a
	}
	goto x
y:
	aE = b + 60
	*(*int64)(unsafe.Add(a, uint32(aE))) = 2
	Z = aE
	goto z
A:
	m.StepsLeft = c - 1
	b0 = Fn1662(m, b, d)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = d
		n = b
		o = Z
		p = I
		q = e
		r = 2
		goto a
	}
	x = b0
	goto B
C:
	J = I
	goto D
E:
	K = 0
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	j = K
	ab = K
	ac = K
aj:
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	ad = K
al:
	cj = m.G1
	aF = 0
	if base.B2i32(cj == aF)|base.B2i32(ad == aF) != 0 {
		goto am
	}
	k = ac
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	ae = ab
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	L = j
	aN = ae
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(ad == 1) != 0 {
		goto as
	}
	aP = L
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
e:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cC = m.G1
	if cC == 1 {
		l = d
		n = b
		o = x
		p = J
		q = e
		r = 3
		goto a
	}
	ah = aU
	goto F
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	j = b9
	ab = ca
	ac = cb
	goto aj
g:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aT
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aS
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aU = 0
	goto f
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ad = ci
	goto al
am:
	m.StepsLeft = c - 1
	ck = Fn2731(m, 16)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aQ = j
		aR = ab
		aS = ac
		aT = 0
		goto g
	}
	k = ck
	goto an
ao:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(k))) = a1
	ae = base.B2i32(j <= 0)
	goto ap
aq:
	if ae != 0 {
		goto e
	}
	af = 2
	aG = int32(uint32(j) >> 3)
	aH = aG | int32(uint32(int32(uint32(j)>>(uint(af)%32))|j|aG)>>(uint(af)%32))
	aI = 4
	aJ = aH | int32(uint32(aH)>>(uint(aI)%32))
	aK = aJ | int32(uint32(aJ)>>8)
	aL = int32(uint32(aK) >> 16)
	aM = (aK|aL)<<(uint(af)%32) + aI
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	L = aM
	aN = aL
	goto ar
as:
	m.StepsLeft = c - 1
	cp = Fn2663(m, L, 8)
	a = m.M
	c = m.StepsLeft
	aO = 1
	cq = m.G1
	if cq == aO {
		aQ = L
		aR = aN
		aS = k
		aT = aO
		goto g
	}
	aP = cp
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aP
	goto e
av:
	aU = k
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	cE = *(*int32)(unsafe.Add(a, _consts[22]))
	if cE == x {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, _consts[23]))
	if cF == x {
		goto h
	}
	aV = 72
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+aV))))
	*(*uint16)(unsafe.Add(a, uint32(b+aV))) = uint16(cG)
h:
	m.StepsLeft = c
	return b
H:
	m.StepsLeft = c - 1
	Fn2314(m, d, 2)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		l = d
		n = y
		o = z
		p = A
		q = B
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cL = *(*int32)(unsafe.Add(a, _consts[20]))
	N = cL
	goto M
N:
	m.StepsLeft = c - 1
	Fn2311(m, N, 16796734, 0)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		l = N
		n = ai
		o = aj
		p = ak
		q = al
		r = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cQ = *(*int32)(unsafe.Add(a, _consts[20]))
	am = cQ
	goto S
T:
	m.StepsLeft = c - 1
	Fn2311(m, am, 16797109, 0)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		l = am
		n = aX
		o = aY
		p = aZ
		q = a0
		r = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1826(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, g int32
	var b, D, E, F, G, H, I, au, av, aw, ax, ay, az, aA, p, aB int32
	var aC, q, J, aD, r, aE, K, aF, aG, L, aH, aI, N, O, aJ, k int32
	var aK, s, l, n, aL, P, aM, Q, R, aN, aO, S, aP, t, aQ, T int32
	var U, aR, i, u, j, v, w, h, x, aS, V, aT, aU, aV, aW, aX int32
	var aY, W, aZ, a0, a1, a2, a3, a4, a5, y, a6, a7, a8, a9, X, ba int32
	var bb, z, bc, bd, be, bf, bg, bh, Y, bi, bj, o, A, bk, bl, bm int32
	var bn, bo, bp, bq, B, br, Z, bs, bt, C, bu, aa, bv, bw, ab, ac int32
	var bx, by, bz, bA, bB, bC, ad, bD, bE, bF, ae, bG, bH, af, ag, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_ = aL
	f = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	g = l0
	b = l1
	D = f
	E = f
	F = f
	G = f
	H = f
	I = f
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	p = f
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	i = g
	u = D
	j = E
	v = F
	w = G
	h = H
	x = I
j:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(p == V) != 0 {
		goto k
	}
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	z = i
n:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	m.StepsLeft = c
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(d)+28))
	g = am
	b = an
	D = at
	E = ao
	F = ap
	G = aq
	H = ar
	I = as
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ag
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 32
	m.StepsLeft = c
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto h
i:
	aC = m.G0
	q = aC - 16
	m.G0 = q
	J = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	K = 3
	if aE&K == K {
		goto r
	}
	L = r + 24
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = m.G0
	*(*int32)(unsafe.Add(a, uint32(aH+80))) = aI - 4
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	if N == 0 {
		goto s
	}
	l = N
t:
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = base.B2i32(0 < l)
	if 0 < l {
		goto u
	}
	P = 76
v:
	aM = *(*int32)(unsafe.Add(a, uint32(n+P)))
	if 0 < l {
		goto w
	}
	Q = 80
x:
	R = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = R
	*(*int32)(unsafe.Add(a, uint32(b+40))) = (aM - R) >> 2
	aN = *(*int32)(unsafe.Add(a, uint32(n+76)))
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	S = 3
	if aO&S == S {
		t = J
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+80)))
	t = aP
b:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	T = 49352
	U = b + T
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = U
	aR = m.G0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aR
	i = g + T
	u = q
	j = U
	v = g + 114916
	w = aQ
	h = r
	x = b + 114920
	goto j
r:
	aF = *(*int32)(unsafe.Add(a, uint32(r+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+76)))
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aG
	t = J
	goto b
s:
	O = 12
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	m.StepsLeft = c - 1
	Fn5658(m, k+O)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(q+O) < uint32(aK) {
		goto y
	}
	s = -1
z:
	*(*int32)(unsafe.Add(a, _consts[25])) = s
	m.G0 = k + 16
	l = s
	goto t
y:
	s = 1
	goto z
u:
	P = 80
	goto v
w:
	Q = 76
	goto x
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))))
	if aT == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = i
	W = j + 12
	*(*int32)(unsafe.Add(a, _consts[32])) = W
	m.G1 = 1
	m.G2 = W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if uint32(a2) < uint32(a0) {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 1 {
		af = i
		ag = 0
		goto a
	}
	goto l
A:
	m.G1 = 0
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if !(uint32(aX) < uint32(aV)) {
		aY = 0
		*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = uint8(aY)
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if i == 0 {
		bb = *(*int32)(unsafe.Add(a, _consts[30]))
		z = bb
		goto n
	}
	y = b + 44
	*(*int32)(unsafe.Add(a, uint32(h+24))) = y
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, _consts[0])) = y
	*(*int32)(unsafe.Add(a, uint32(a6+140))) = y
	a7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	if h != a8 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a9 <= 0 {
		goto c
	}
	X = b + 60
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ba | 8
c:
	m.G0 = u + 16
	m.StepsLeft = c
	return
o:
	bd = m.G1
	if bd == 2 {
		goto D
	}
	o = z
	A = 16815167
E:
	bk = m.G1
	if bk == 2 {
		goto F
	}
	B = 0
G:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(B == Z) != 0 {
		goto H
	}
	C = o
I:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(B == 1) != 0 {
		goto J
	}
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
M:
	ae = 1
	bG = m.G1
	if bG == ae {
		af = z
		ag = ae
		goto a
	}
	goto p
D:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(Y)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = bi
	A = bj
	goto E
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ac
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = A
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto M
F:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	B = bq
	goto G
H:
	m.StepsLeft = c - 1
	bs = Fn2404(m, o, A)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ab = o
		ac = 0
		goto d
	}
	C = bs
	goto I
J:
	m.StepsLeft = c - 1
	Fn2434(m, C)
	a = m.M
	c = m.StepsLeft
	aa = 1
	bv = m.G1
	if bv == aa {
		ab = C
		ac = aa
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, ce, cf, c, aC int32
	var O, C, d, aD, e, cg, ch, ci, cj, ck, cl, cm, i, cn, a6, ac int32
	var co, cp, cq, cr, cs, aE, ct, cu, cv, a7, a8, a9, cw, cx, cy, cz int32
	var cA, cB, cC, ad, cD, cE, cF, cG, P, Q, ae, cH, ba, cI, bb, cJ int32
	var cK, aF, cL, af, cM, cN, bc, cO, D, cP, bd, aG, cQ, cR, cS, be int32
	var cT, aH, aI, aJ, cU, cV, cW, cX, cY, cZ, aK, c0, c1, c2, aL, c3 int32
	var g, c4, R, c5, S, ag, aM, T, u, ah, c6, bf, aN, c7, U, c8 int32
	var c9, da, db, dc, V, dd, de, df, dg, dh, f, bg, bh, aO, aP, di int32
	var dj, dk, dl, dm, dn, do, ai, dp, bi, aj, ak, dq, bj, dr, bk, ds int32
	var dt, j, du, al, aQ, am, an, dv, bl, bm, ao, ap, dw, bn, dx, dy int32
	var bo, dz, bp, aR, dA, dB, bq, dC, br, bs, aS, aT, dD, dE, dF, dG int32
	var bt, y, dH, aU, aV, aW, aX, aY, dI, dJ, dK, dL, dM, dN, W, dO int32
	var dP, dQ, bu, dR, aq, dS, dT, dU, h, dV, z, bv, bw, dW, ar, aZ int32
	var dX, dY, dZ, as, d0, at, d1, E, bx, k, by, bz, d2, F, d3, au int32
	var d4, av, d5, aw, d6, a0, G, bA, bB, bC, bD, a1, bE, bF, bG, a2 int32
	var bH, bI, d7, X, bJ, d8, H, v, ax, d9, Y, bK, ea, a3, eb, Z int32
	var ay, ec, ed, ee, az, ef, eg, eh, bL, a4, aA, aa, ei, ej, ab, ek int32
	var el, em, aB, en, bM, bN, bO, bP, bQ, bR, eo, A, I, J, K, L int32
	var N, ep, eq, er, bS, bT, bU, bV, bW, bX, es, bY, et, eu, ev, ew int32
	var ex, ey, ez, bZ, eA, eB, eC, eD, eE, eF, eG, b0, eH, eI, a5, eJ int32
	var b1, b2, eK, eL, eM, eN, eO, eP, eQ, b3, eR, eS, eT, eU, eV, eW int32
	var eX, l, n, o, p, q, r, s, t, eY, eZ, e0, e1, e2, e3, B int32
	var e4, e5, e6 int32
	w = 0
	b4 = m.G1
	if b4 == 2 {
		goto m
	}
	c = l0
	aC = w
	O = w
	C = w
	d = w
	aD = w
	e = w
n:
	cg = m.G1
	if cg == 2 {
		goto o
	}
	i = w
p:
	cn = m.G1
	a6 = 0
	if base.B2i32(cn == a6)|base.B2i32(i == a6) != 0 {
		goto q
	}
	g = aD
r:
	c4 = m.G1
	if c4 != 0 {
		goto s
	}
	R = base.B2i32(c == 0)
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	T = R
	u = O
	ah = C
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	aN = T
x:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	aq = aN
i:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	h = ah
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	ar = c
	aZ = aq
D:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	as = aZ
F:
	d0 = m.G1
	if d0 != 0 {
		goto G
	}
	at = base.B2i32(as == 0)
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	E = e
J:
	bx = at
	k = as
	by = u
	bz = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	H = bx
	v = by
	ax = bz
M:
	d9 = m.G1
	if d9 == 0 {
		goto N
	}
	Z = k
	ay = ax
O:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	az = H
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	bL = az
S:
	a4 = bL
	aA = Z
	aa = ay
j:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	ab = a4
U:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	aB = aA
W:
	en = m.G1
	if aB != 0 {
		goto X
	}
	bM = 1
Y:
	if bM == 0 {
		bx = ab
		k = aB
		by = v
		bz = aa
		goto K
	}
	bN = ab
	bO = aB
	bP = v
	bQ = aa
	bR = E
Z:
	eo = m.G1
	if eo == 0 {
		goto aa
	}
	A = bN
	I = bO
	J = bP
	K = h
	L = bQ
	N = bR
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
ac:
	er = m.G1
	if er == 0 {
		goto ad
	}
	bS = A
	bT = I
	bU = J
	bV = K
	bW = L
	bX = N
ae:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 8) != 0 {
		goto af
	}
ag:
	eX = m.G1
	if eX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = b9
	aC = cf
	O = ca
	C = cb
	d = cc
	aD = cd
	e = ce
	goto n
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = t
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = s
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 28
	m.StepsLeft = b
	return 0
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	i = cm
	goto p
q:
	ac = 0
	co = m.G1
	if co == 2 {
		goto ai
	}
	a7 = ac
	a8 = ac
	a9 = ac
aj:
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	ad = ac
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
	P = a7
	Q = a8
	ae = a9
an:
	cH = m.G1
	if Q != 0 {
		goto ao
	}
	ba = 1
ap:
	if ba != 0 {
		goto aq
	}
	af = P
ar:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ad == 1) != 0 {
		goto as
	}
	D = af
at:
	cP = m.G1
	if cP == 0 {
		goto au
	}
	aG = Q
av:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ad == 2) != 0 {
		goto aw
	}
	be = aG
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		l = c
		n = aC
		o = O
		p = C
		q = d
		r = aD
		s = e
		t = 0
		goto a
	}
	g = aL
	goto r
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aE)))
	cu = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	a7 = ct
	a8 = cv
	a9 = cu
	goto aj
g:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aJ
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ae
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aL = 0
	goto f
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ad = cC
	goto al
am:
	cE = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	cF = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cE
	Q = base.B2i32(cF == 0)
	ae = cG
	goto an
ao:
	ba = cH
	goto ap
aq:
	cI = m.G1
	bb = 0
	if base.B2i32(cI == bb)|base.B2i32(ad == bb) != 0 {
		goto az
	}
	aF = P
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
	af = aF
	goto ar
az:
	m.StepsLeft = b - 1
	cJ = Fn2662(m, ae, P, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aH = P
		aI = Q
		aJ = 0
		goto g
	}
	aF = cJ
	goto aA
aB:
	aL = aF
	goto f
as:
	m.StepsLeft = b - 1
	cN = Fn2662(m, ae, af, 7, 20)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cO = m.G1
	if cO == bc {
		aH = af
		aI = Q
		aJ = bc
		goto g
	}
	D = cN
	goto at
au:
	bd = D + 12
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	aG = bd
	goto av
aw:
	m.StepsLeft = b - 1
	cR = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aH = D
		aI = aG
		aJ = 2
		goto g
	}
	be = cR
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+16))) = be
	aL = D
	goto f
s:
	R = aC
	goto t
u:
	if R != 0 {
		A = c
		I = R
		J = O
		K = C
		L = d
		N = e
		goto c
	}
	if c&3 != 0 {
		A = c
		I = R
		J = O
		K = C
		L = d
		N = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = S & 31
	if ag == 27 {
		A = c
		I = S
		J = ag
		K = C
		L = d
		N = e
		goto c
	}
	aM = S & 2048
	if aM != 0 {
		A = c
		I = S
		J = ag
		K = aM
		L = d
		N = e
		goto c
	}
	T = S
	u = base.B2i32(ag != 5)
	ah = aM
	goto v
w:
	if u != 0 {
		aq = T
		goto i
	}
	bf = base.B2i32(T&49152 == 0)
	if T&49152 == 0 {
		aq = bf
		goto i
	}
	aN = bf
	goto x
y:
	U = 0
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	f = c
	bg = U
	bh = U
	aO = U
	aP = U
aD:
	di = m.G1
	if di == 2 {
		goto aE
	}
	ai = U
aF:
	dp = m.G1
	if dp == 0 {
		goto aG
	}
	aj = bg
	ak = bh
aH:
	dq = m.G1
	if ak != 0 {
		goto aI
	}
	bj = 1
aJ:
	if bj == 0 {
		y = aj
		goto b
	}
	dr = m.G1
	bk = 0
	if base.B2i32(dr == bk)|base.B2i32(ai == bk) != 0 {
		goto aK
	}
aL:
	dt = m.G1
	if dt == 0 {
		goto aM
	}
	al = aj
	aQ = ak
	am = aO
	an = aP
aN:
	dv = m.G1
	if dv == 0 {
		goto aO
	}
	ao = al
	ap = aQ
aP:
	dw = m.G1
	if ap != 0 {
		goto aQ
	}
	bn = 1
aR:
	if bn != 0 {
		goto aS
	}
	aR = ao
aT:
	dA = m.G1
	if dA == 0 {
		goto aU
	}
	br = aR
	bs = ap
aV:
	aS = br
	aT = bs
aW:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ai == 2) != 0 {
		goto aX
	}
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	bt = aS
a0:
	y = bt
b:
	dH = m.G1
	if dH == 0 {
		goto a1
	}
k:
	bu = 1
	dR = m.G1
	if dR == bu {
		l = c
		n = aN
		o = u
		p = ah
		q = d
		r = g
		s = e
		t = bu
		goto a
	}
	goto z
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+8))
	df = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f = dd
	bg = dh
	bh = de
	aO = dg
	aP = df
	goto aD
h:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aY
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aW
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	goto k
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ai = do
	goto aF
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = bi
	ak = base.B2i32(bi&1074321408 == 0)
	goto aH
aI:
	bj = dq
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		aU = aj
		aV = ak
		aW = aO
		aX = aP
		aY = 0
		goto h
	}
	goto aL
aM:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j&8192 == 0 {
		y = j
		goto b
	}
	if j&1073745920 == 0 {
		y = j
		goto b
	}
	if f == 0 {
		y = j
		goto b
	}
	if f&3 != 0 {
		y = j
		goto b
	}
	if j&31 == 27 {
		y = j
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(f+8)))
	al = j
	aQ = 1
	am = base.B2i32(uint32(j&532676608) < 12582912)
	an = du
	goto aN
aO:
	if am != 0 {
		aS = al
		aT = aQ
		goto aW
	}
	bl = 127
	bm = int32(uint32(al)>>22) & bl
	ao = bm
	ap = base.B2i32(bm != bl)
	goto aP
aQ:
	bn = dw
	goto aR
aS:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ai == 1) != 0 {
		goto a2
	}
	bp = ao
a3:
	aR = bp
	goto aT
a2:
	m.StepsLeft = b - 1
	dy = Fn1944(m, f)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dz = m.G1
	if dz == bo {
		aU = ao
		aV = ap
		aW = am
		aX = an
		aY = bo
		goto h
	}
	bp = dy
	goto a3
aU:
	m.StepsLeft = b - 1
	dB = Fn1951(m, aR)
	a = m.M
	b = m.StepsLeft
	bq = dB + 12
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bq
	bs = dC
	goto aV
aX:
	m.StepsLeft = b - 1
	Fn5213(m, f, an, 0, aT)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aU = aS
		aV = aT
		aW = am
		aX = an
		aY = 2
		goto h
	}
	goto aY
aZ:
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = dG
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(f))) = y & -3145729
	goto k
A:
	m.StepsLeft = b - 1
	dT = Fn2338(m, c, 17837120)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		l = c
		n = aq
		o = u
		p = ah
		q = d
		r = g
		s = e
		t = 2
		goto a
	}
	h = dT
	goto B
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = base.B2i32(z == 0)
	if z == 0 {
		bS = z
		bT = bv
		bU = u
		bV = h
		bW = d
		bX = e
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bw
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = dW
	aZ = bv
	goto D
E:
	m.StepsLeft = b - 1
	dY = Fn5659(m, 1239, ar, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		l = ar
		n = aZ
		o = u
		p = h
		q = d
		r = g
		s = e
		t = 3
		goto a
	}
	as = dY
	goto F
G:
	at = ar
	goto H
I:
	if at != 0 {
		bN = at
		bO = as
		bP = u
		bQ = d
		bR = e
		goto Z
	}
	E = h + 8
	goto J
L:
	F = k + 9
	if F&3 == 0 {
		G = F
		goto d
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if d3 == 0 {
		goto a4
	}
	au = k + 10
	if au&3 == 0 {
		G = au
		goto d
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d4 == 0 {
		X = au
		goto e
	}
	av = k + 11
	if av&3 == 0 {
		G = av
		goto d
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if d5 == 0 {
		X = av
		goto e
	}
	aw = k + 12
	if aw&3 == 0 {
		G = aw
		goto d
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if d6 == 0 {
		X = aw
		goto e
	}
	a0 = k + 13
	if a0&3 != 0 {
		X = a0
		goto e
	}
	G = a0
d:
	bA = G - 5
	bB = G - 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 4
	bD = bA + bC
	a1 = bB + bC
	bE = *(*int32)(unsafe.Add(a, uint32(a1)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = a1
		goto a5
	}
	bG = bD
	a2 = a1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	bI = bG + bH
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if d7 != 0 {
		bG = bI
		a2 = a2 + bH
		goto a6
	}
	X = bI
e:
	bJ = X - F
a7:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = F
	v = bJ
	ax = base.B2i32(d8 != 46)
	goto M
a4:
	bJ = 0
	goto a7
N:
	if ax != 0 {
		a3 = ax
		goto l
	}
	Y = v - 1
	switch Y {
	case 0:
		a4 = H
		aA = k
		aa = Y
		goto j
	case 1:
		goto a8
	default:
		a3 = Y
	}
l:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = eb
	ay = a3
	goto O
a8:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+10))))
	ea = base.B2i32(bK == 46)
	if bK == 46 {
		a4 = H
		aA = ea
		aa = Y
		goto j
	}
	a3 = Y
	goto l
P:
	m.StepsLeft = b - 1
	ed = Fn5260(m, H, v, Z)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = H
		n = Z
		o = v
		p = h
		q = ay
		r = g
		s = E
		t = 4
		goto a
	}
	az = ed
	goto Q
R:
	m.StepsLeft = b - 1
	eg = Fn1400(m, g, az)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = az
		n = Z
		o = v
		p = h
		q = ay
		r = g
		s = E
		t = 5
		goto a
	}
	bL = eg
	goto S
T:
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = ej
	goto U
V:
	m.StepsLeft = b - 1
	el = Fn5659(m, 1239, ab, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		l = ab
		n = aA
		o = v
		p = h
		q = aa
		r = g
		s = E
		t = 6
		goto a
	}
	aB = el
	goto W
X:
	bM = en
	goto Y
aa:
	m.StepsLeft = b
	return g
ab:
	m.StepsLeft = b - 1
	Fn2415(m, A)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		l = A
		n = I
		o = J
		p = K
		q = L
		r = g
		s = N
		t = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bY = 0
	et = m.G1
	if et == 2 {
		goto a9
	}
	bZ = bY
ba:
	eA = m.G1
	if eA == 2 {
		goto bb
	}
	b0 = bY
bc:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	a5 = bZ
be:
	eJ = m.G1
	b1 = 0
	if base.B2i32(eJ == b1)|base.B2i32(b0 == b1) != 0 {
		goto bf
	}
bg:
	eL = m.G1
	if eL == 0 {
		goto bh
	}
bi:
	eW = m.G1
	if eW == 1 {
		l = bS
		n = bT
		o = bU
		p = bV
		q = bW
		r = g
		s = bX
		t = 8
		goto a
	}
	goto ag
a9:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bZ = ez
	goto ba
bj:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = b2
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + b3
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = a5
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + b3
	goto bi
bb:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b0 = eG
	goto bc
bd:
	eI = *(*int32)(unsafe.Add(a, _consts[34]))
	a5 = eI
	goto be
bf:
	b2 = 0
	m.StepsLeft = b - 1
	Fn2311(m, a5, 16778129, b2)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, d, e, am int32
	var O, an, P, bd, be, bf, bg, bh, bi, bj, f, bk, bl, ao, bm, A int32
	var c, bn, B, bo, ap, h, bp, bq, br, bs, bt, i, bu, bv, bw, bx int32
	var by, bz, Q, aq, ar, as, at, au, bA, bB, bC, bD, bE, bF, bG, av int32
	var bH, aw, ax, bI, bJ, v, ay, w, x, bK, bL, az, aA, bM, bN, R int32
	var aB, bO, S, T, U, bP, bQ, aC, bR, aD, V, W, bS, aE, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, aF, b1, aG, b2, b3, b4, b5, b6, b7, j int32
	var b8, b9, ca, cb, aH, cc, aI, aJ, X, C, y, cd, Y, D, E, ce int32
	var cf, aK, cg, Z, ch, aL, aM, aN, aO, k, aa, ci, aP, F, cj, ab int32
	var G, H, ck, cl, cm, ac, cn, aQ, aR, aS, aT, ad, l, co, I, cp int32
	var ae, J, K, af, cq, cr, cs, aU, z, ag, ct, aV, L, cu, cv, ah int32
	var ai, N, aj, cw, cx, cy, aW, cz, cA, aX, ak, cB, aY, cC, aZ, a0 int32
	var a1, cD, cE, al, cF, cG, cH, n, o, p, q, r, s, cI, cJ, cK int32
	var cL, cM, cN, t, cO, cP, cQ int32
	_ = bT
	u = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	d = l0
	e = l1
	am = u
	O = u
	an = u
	P = u
j:
	bd = m.G1
	if bd == 2 {
		goto k
	}
	f = u
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	A = am
	c = an
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	B = A
p:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(f == ap) != 0 {
		goto q
	}
r:
	aH = B
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
	X = aH
	C = O
	y = P
u:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	D = X
	E = C
w:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	Z = D
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	aN = Z
	aO = E
A:
	k = aN
	aa = aO
d:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	F = aa
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	G = F
	H = y
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	ac = H
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	aS = G
	aT = ac
I:
	ad = aS
	l = aT
e:
	co = m.G1
	if co != 0 {
		goto J
	}
	I = base.B2i32(0 <= k)
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	K = k
	af = I
M:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	aU = K
O:
	z = aU
	ag = af
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	N = e
	aj = z
R:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	aW = aj
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	aZ = N
	a0 = aW
	a1 = ag
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	al = d
X:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	cH = m.G1
	if cH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a7
	e = bc
	am = a8
	O = a9
	an = ba
	P = bb
	goto j
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = s
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	m.StepsLeft = b
	return
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto l
m:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	A = bm
	c = ao
	goto n
o:
	if A != 0 {
		aH = A
		goto s
	}
	B = c + 8
	goto p
q:
	h = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	Q = B
	aq = h
	ar = h
	as = h
	at = h
	au = h
ac:
	bA = m.G1
	if bA == 2 {
		goto ad
	}
	av = h
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	v = aq
	ay = ar
	w = at
	x = au
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	S = v
	T = ay
	U = x
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	V = T
	W = as
ak:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)|base.B2i32(av == aE) != 0 {
		goto al
	}
am:
	bV = m.G1
	if bV == 0 {
		goto an
	}
f:
	bZ = m.G1
	if bZ == 0 {
		goto ao
	}
b:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
g:
	cb = m.G1
	if cb == 1 {
		n = d
		o = e
		p = B
		q = O
		r = P
		s = 0
		goto a
	}
	goto r
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Q = bu
	aq = bv
	ar = bw
	as = bz
	at = bx
	au = by
	goto ac
aq:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	goto g
ad:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	av = bG
	goto ae
af:
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = aw + 32
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	bJ = *(*int32)(unsafe.Add(a, _consts[35]))
	v = bJ
	ay = ax
	w = aw
	x = bI
	goto ag
ah:
	if v == 0 {
		goto ar
	}
	if v != x {
		R = v
		goto c
	}
	goto b
c:
	aB = w + 45
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	S = R
	T = base.B2i32(bO != 1)
	U = aB
	goto ai
as:
	aA = az + 12
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if x == bM {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	R = bN
	goto c
ar:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	if az != 0 {
		goto as
	}
	if x != 0 {
		R = 0
		goto c
	}
	goto b
aj:
	if T != 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bQ + 28
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(bR+24)))
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[39]))) = 0
	V = aD + 88
	W = aC
	goto ak
al:
	m.StepsLeft = b - 1
	bT = Fn7107(m, V)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aq
	}
	goto am
an:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	m.StepsLeft = b - 1
	Fn5658(m, bX+80)
	a = m.M
	b = m.StepsLeft
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bY != 0 {
		goto at
	}
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(w+32))) = S
	goto b
ap:
	aF = w + 36
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	goto g
t:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	aJ = -1
	X = aJ
	C = base.B2i32(e == aI)
	y = aJ
	goto u
v:
	if C != 0 {
		k = X
		aa = C
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	if Y == 0 {
		k = -1
		aa = Y
		goto d
	}
	D = c + 12
	E = Y
	goto w
x:
	m.StepsLeft = b - 1
	cf = Fn5182(m, E, e, D)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cg = m.G1
	if cg == aK {
		n = d
		o = e
		p = D
		q = E
		r = y
		s = aK
		goto a
	}
	Z = cf
	goto y
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto au
	}
	aM = -1
av:
	aN = aM
	aO = aL
	goto A
au:
	aM = aL
	goto av
B:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	F = base.B2i32(d == aP)
	goto C
D:
	if F != 0 {
		ad = F
		l = y
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[40]))
	if ab == 0 {
		ad = ab
		l = y
		goto e
	}
	G = ab
	H = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	cl = Fn5182(m, G, d, H)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = d
		o = e
		p = k
		q = G
		r = H
		s = 2
		goto a
	}
	ac = cl
	goto G
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac != 0 {
		goto aw
	}
	aR = -1
ax:
	aS = aQ
	aT = aR
	goto I
aw:
	aR = aQ
	goto ax
J:
	I = ad
	goto K
L:
	if I != 0 {
		z = k
		ag = I
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, _consts[36]))
	J = ae + 1
	if 257 <= J {
		aZ = e
		a0 = ae
		a1 = J
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = J
	K = ae
	af = J
	goto M
N:
	m.StepsLeft = b - 1
	cr = Fn1953(m, K, e, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		n = d
		o = e
		p = K
		q = af
		r = l
		s = 3
		goto a
	}
	aU = cr
	goto O
Q:
	aV = 0
	if z < aV {
		ah = z
		ai = aV
		goto h
	}
	L = z & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[36]))
	if cu <= L {
		ah = L
		ai = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(L*12)+uint32(_consts[37])))
	ah = L
	ai = cv
h:
	N = ai
	aj = ah
	goto R
S:
	m.StepsLeft = b - 1
	cx = Fn1958(m, d, N, l)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = d
		o = N
		p = aj
		q = ag
		r = l
		s = 4
		goto a
	}
	aW = cx
	goto T
U:
	cA = *(*int32)(unsafe.Add(a, _consts[35]))
	if cA == 0 {
		goto ay
	}
az:
	m.G0 = c + 16
	m.StepsLeft = b
	return
ay:
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = aX + 36
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	aY = cB - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aY
	cC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cC == 0 {
		goto aA
	}
aB:
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(aX+32))) = 0
	goto aB
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	cE = *(*int32)(unsafe.Add(a, _consts[38]))
	al = cE
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2311(m, al, 16924790, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = al
		o = aZ
		p = a0
		q = a1
		r = l
		s = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var K, aR, aS, aT, aU, aV, l, aW, aX, aY, aZ, a0, L, N, f, ao int32
	var ap, a1, a2, a3, a4, a5, a6, a7, j, a8, a9, O, aq, ar, c, b int32
	var P, g, ba, as, bb, at, bc, au, z, bd, av, be, n, bf, h, bg int32
	var bh, aw, bi, bj, Q, R, bk, ax, bl, bm, S, bn, ay, bo, bp, az int32
	var aA, bq, br, T, U, bs, V, bt, bu, bv, bw, bx, A, by, bz, bA int32
	var bB, o, B, W, X, bC, bD, bE, bF, bG, bH, bI, C, bJ, aB, bK int32
	var bL, i, bM, D, bN, aC, aD, Y, bO, bP, aE, bQ, Z, bR, aa, bS int32
	var bT, bU, ab, ac, ad, ae, bV, bW, bX, bY, bZ, b0, E, b1, b2, b3 int32
	var af, aF, b4, ag, b5, e, b6, F, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, cf, cg, H, ah, ai, aj, ch, ci, cj, ck, cl, cm, cn, co, aG int32
	var aH, cp, cq, aI, cr, cs, ct, cu, cv, cw, cx, I, cy, cz, cA, aJ int32
	var cB, p, cC, cD, ak, cE, J, al, cF, cG, cH, aK, q, r, s, k int32
	var cI, aL, aM, am, aN, cJ, aO, aP, aQ, cK, an, cL, cM, cN, t, u int32
	var v, w, x, cO, cP, cQ, cR, cS, cT, y, cU, cV, cW int32
	K = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	L = l0
	N = l1
	f = l2
	ao = K
	ap = K
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	j = K
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	c = L
	b = N
	P = ao
	g = ap
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	z = P
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	n = z
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	R = n
s:
	bk = m.G1
	ax = 0
	if base.B2i32(bk == ax)|base.B2i32(j == ax) != 0 {
		goto t
	}
	S = R
u:
	bn = m.G1
	if bn == 0 {
		q = c
		r = b
		s = f
		k = S
		goto c
	}
	ay = S
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	U = ay
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	ag = U
z:
	b5 = m.G1
	if b5 == 0 {
		q = c
		r = b
		s = f
		k = ag
		goto c
	}
	e = ag
a:
	b6 = m.G1
	if b6 != 0 {
		goto A
	}
	F = g + 12
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	p = F
D:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	J = f
	al = e
F:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
	aK = al
H:
	q = c
	r = p
	s = J
	k = aK
c:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	aL = q
	aM = r
	am = s
	aN = k
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	an = aL
L:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	cN = m.G1
	if cN == 0 {
		goto O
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
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = aW
	N = a0
	f = aX
	ao = aY
	ap = aZ
	goto i
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = x
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	m.StepsLeft = d
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	j = a7
	goto k
l:
	a9 = m.G0
	O = a9 - 16
	m.G0 = O
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ar
	c = aq
	b = ar
	P = base.B2i32(aq&1 == 0)
	g = O
	goto m
n:
	if P != 0 {
		goto d
	}
	if b&1 == 0 {
		goto d
	}
	as = 1
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bb&as != 0 {
		goto d
	}
	at = base.B2i32(b < c)
	if b < c {
		q = c
		r = b
		s = at
		k = as
		goto c
	}
	bc = base.B2i32(c < b)
	if c < b {
		goto P
	}
	au = 0
Q:
	q = bc
	r = b
	s = at
	k = au
	goto c
d:
	z = base.B2i32(c == 0)
	goto o
P:
	au = -1
	goto Q
p:
	if z != 0 {
		e = z
		goto a
	}
	av = c & 3
	if av != 0 {
		e = av
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	n = be&31 - 4
	goto q
r:
	switch n {
	case 0:
		ay = n
		goto v
	case 1:
	default:
		e = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != bg {
		e = h
		goto a
	}
	if b == 0 {
		e = h
		goto a
	}
	if b&3 != 0 {
		e = h
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh&31 != 5 {
		e = h
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = base.B2i32(aw != h)
	if aw != h {
		e = bi
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	Q = bj & 4
	if Q != 0 {
		e = Q
		goto a
	}
	R = Q
	goto s
t:
	m.StepsLeft = d - 1
	bl = Fn5325(m, c, b)
	a = m.M
	d = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = c
		u = b
		v = f
		w = R
		x = 0
		goto b
	}
	S = bl
	goto u
w:
	bp = base.B2i32(b == 0)
	if b == 0 {
		e = bp
		goto a
	}
	az = b & 3
	if az != 0 {
		e = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = base.B2i32(aA&31 != 4)
	if aA&31 != 4 {
		e = bq
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	T = br & 2
	if T != 0 {
		e = T
		goto a
	}
	U = T
	goto x
y:
	V = 0
	bt = m.G1
	if bt == 2 {
		goto R
	}
	o = c
	B = b
	W = V
	X = V
S:
	bC = m.G1
	if bC == 2 {
		goto T
	}
	C = V
U:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(C == aB) != 0 {
		goto V
	}
	i = W
W:
	bM = m.G1
	if bM != 0 {
		goto X
	}
	D = base.B2i32(i == 2)
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
	Y = o
aa:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(C == 1) != 0 {
		goto ab
	}
	Z = Y
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	aa = Z
ae:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(C == 2) != 0 {
		goto af
	}
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	b4 = m.G1
	if b4 == aF {
		t = c
		u = b
		v = f
		w = U
		x = aF
		goto b
	}
	ag = af
	goto z
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = by
	B = bB
	W = bz
	X = bA
	goto S
f:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ae
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ad
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	af = 0
	goto e
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	C = bI
	goto U
V:
	m.StepsLeft = d - 1
	bK = Fn3880(m, o, B)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ab = o
		ac = W
		ad = X
		ae = 0
		goto f
	}
	i = bK
	goto W
X:
	D = X
	goto Y
Z:
	if D != 0 {
		aa = o
		goto ae
	}
	aC = 0
	aD = base.B2i32(i&1 == aC)
	if aD != aC {
		Y = aD
		goto aa
	}
	af = i >> 1
	goto e
ab:
	m.StepsLeft = d - 1
	bP = Fn3881(m, i)
	a = m.M
	d = m.StepsLeft
	aE = 1
	bQ = m.G1
	if bQ == aE {
		ab = Y
		ac = i
		ad = D
		ae = aE
		goto f
	}
	Z = bP
	goto ac
ad:
	af = Z
	goto e
af:
	m.StepsLeft = d - 1
	Fn1734(m, aa, B)
	a = m.M
	d = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ab = aa
		ac = i
		ad = D
		ae = 2
		goto f
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	F = b
	goto B
C:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	H = c
	ah = 135
	ai = 1
	aj = F
aj:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	aG = 0
al:
	if base.B2i32(ch == 0)|base.B2i32(aG == 0) != 0 {
		goto am
	}
	aI = H
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		t = c
		u = F
		v = f
		w = e
		x = 2
		goto b
	}
	p = aJ
	goto D
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cd
	ah = ce
	ai = cf
	aj = cg
	goto aj
ap:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aJ = 0
	goto g
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aG = co
	goto al
am:
	aH = 1
	m.StepsLeft = d - 1
	cp = Fn6194(m, H, ah, ai, aj, aH)
	a = m.M
	d = m.StepsLeft
	cq = m.G1
	if cq == aH {
		goto ap
	}
	aI = cp
	goto an
ao:
	aJ = aI
	goto g
E:
	cD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if ak != 0 {
		aL = c
		aM = p
		am = f
		aN = ak
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = cE
	al = ak
	goto F
G:
	m.StepsLeft = d - 1
	cG = Fn1571(m, p, c, J)
	a = m.M
	d = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		t = c
		u = p
		v = J
		w = al
		x = 3
		goto b
	}
	aK = cG
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = d
	return k
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(am+24))))
	if aO&1 != 0 {
		goto aq
	}
	aP = 16825803
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aO&2 != 0 {
		goto as
	}
	aQ = 16957783
at:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	an = cK
	goto L
aq:
	aP = 16781466
	goto ar
as:
	aQ = 16779874
	goto at
M:
	m.StepsLeft = d - 1
	Fn2311(m, an, 16869369, g)
	a = m.M
	d = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		t = an
		u = aM
		v = am
		w = aN
		x = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ao, ap, aq, ar, as, o, at, au, av, aw, ax, ay, T, p, s int32
	var t, U, H, az, aA, aB, aC, aD, aE, aF, g, aG, aH, V, aI, aJ int32
	var aK, aL, W, c, y, e, aM, aN, aO, X, Y, aP, aQ, aR, aS, aT int32
	var I, aU, aV, aW, z, J, Z, aX, aY, aZ, a0, a1, a2, a3, aa, a4 int32
	var a5, K, a6, ab, a7, a8, ac, a9, ba, bb, bc, bd, be, bf, L, bg int32
	var bh, bi, ad, bj, ae, d, bk, af, ag, f, A, u, bl, B, bm, bn int32
	var ah, bo, C, bp, bq, br, v, bs, ai, N, D, aj, ak, q, E, O int32
	var h, bt, bu, bv, F, bw, bx, w, by, bz, bA, P, bB, al, am, x int32
	var Q, bC, bD, bE, G, bF, bG, R, bH, bI, bJ, an, bK, bL, i, j int32
	var k, l, n, bM, bN, bO, bP, bQ, bR, r, bS, bT, bU int32
	S = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	T = l0
	p = l1
	s = l2
	t = l3
	U = l4
	H = S
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	g = S
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	c = T
	y = p
	e = U
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
l:
	aO = m.G1
	X = 0
	if base.B2i32(aO == X)|base.B2i32(g == X) != 0 {
		goto m
	}
	ae = y
n:
	d = ae
c:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	f = s
	A = t
	u = H
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	B = A
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	C = B
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	v = C
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	q = d
	E = f
	O = v
	h = u
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	F = E
z:
	bw = m.G1
	if bw == 0 {
		goto A
	}
	w = O
B:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	P = F
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	x = q
	Q = P
F:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	G = Q
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
	R = w
J:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	an = G
L:
	bK = m.G1
	if bK == 0 {
		goto M
	}
b:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = at
	p = ay
	s = au
	t = av
	U = aw
	H = ax
	goto f
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = n
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto h
i:
	aH = m.G0
	V = aH - 48
	m.G0 = V
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+552)))
	m.StepsLeft = b - 1
	Fn2723(m, aJ, p)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aK&32 != 0 {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p+16)))
	W = aL
P:
	c = V
	y = 2
	e = W
	goto j
O:
	W = p + 8
	goto P
k:
	switch s {
	case 0:
		d = y
		goto c
	case 1:
		goto Q
	default:
	}
	goto l
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	d = aN
	goto c
m:
	Y = 0
	aP = m.G1
	if aP == 2 {
		goto R
	}
	z = s
	J = t
	Z = Y
S:
	aX = m.G1
	if aX == 2 {
		goto T
	}
	aa = Y
U:
	a4 = m.G1
	if a4 == 0 {
		goto V
	}
	K = Z
W:
	a6 = m.G1
	ab = 0
	if base.B2i32(a6 == ab)|base.B2i32(aa == ab) != 0 {
		goto X
	}
	ac = z
Y:
	a9 = m.G1
	if a9 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bj = m.G1
	if bj == 1 {
		i = y
		j = s
		k = t
		l = H
		n = 0
		goto a
	}
	ae = ad
	goto n
R:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	aV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	z = aU
	J = aV
	Z = aW
	goto S
aa:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ad = 0
	goto d
T:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aa = a3
	goto U
V:
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	K = a5
	goto W
X:
	m.StepsLeft = b - 1
	a7 = Fn1389(m, K, z, J)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto aa
	}
	ac = a7
	goto Y
Z:
	ad = ac
	goto d
o:
	af = e + 8
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	A = af
	u = base.B2i32(ag != 10)
	goto p
q:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(A))) = 10
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
		B = c + 32
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	goto b
s:
	m.StepsLeft = b - 1
	bn = Fn6303(m, 2, B)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bo = m.G1
	if bo == ah {
		i = d
		j = f
		k = B
		l = u
		n = ah
		goto a
	}
	C = bn
	goto t
u:
	m.StepsLeft = b - 1
	bq = Fn1571(m, C, f, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = d
		j = f
		k = C
		l = u
		n = 2
		goto a
	}
	v = bq
	goto v
w:
	if v < 0 {
		goto ab
	}
	ai = f
ac:
	if v != 0 {
		goto ad
	}
	N = f
ae:
	if v <= 0 {
		goto af
	}
	D = d
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = base.B2i32(aj != 10)
	if ak == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	q = D
	E = c + 16
	O = ak
	h = N
	goto x
ab:
	ai = d
	goto ac
ad:
	N = ai
	goto ae
af:
	D = f
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e+4))) = N
	goto b
y:
	m.StepsLeft = b - 1
	bu = Fn6303(m, 2, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = q
		j = E
		k = O
		l = h
		n = 3
		goto a
	}
	F = bu
	goto z
A:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bx
	goto B
C:
	m.StepsLeft = b - 1
	bz = Fn1571(m, F, q, w)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = q
		j = F
		k = w
		l = h
		n = 4
		goto a
	}
	P = bz
	goto D
E:
	if P < 0 {
		goto ai
	}
aj:
	al = e + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	x = al
	Q = am
	goto F
ai:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	goto aj
G:
	m.StepsLeft = b - 1
	bD = Fn6303(m, 2, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = x
		j = Q
		k = w
		l = h
		n = 5
		goto a
	}
	G = bD
	goto H
I:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bG
	goto J
K:
	m.StepsLeft = b - 1
	bI = Fn1571(m, G, h, R)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		i = x
		j = G
		k = R
		l = h
		n = 6
		goto a
	}
	an = bI
	goto L
M:
	if an <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	goto b
N:
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, a7, a8, a9, ba, bb, w, bc, bd, be, bf, bg, g, t, au, u int32
	var i, bh, bi, bj, bk, bl, bm, bn, h, bo, bp, bq, br, F, bs, av int32
	var aw, bt, ax, ay, bu, G, e, ab, bv, az, ac, bw, bx, by, bz, bA int32
	var H, bB, bC, bD, bE, s, d, r, aA, bF, bG, bH, bI, bJ, bK, bL int32
	var x, bM, aB, aC, y, bN, ad, z, bO, aD, aE, bP, bQ, A, bR, bS int32
	var B, C, bT, aF, bU, aG, bV, I, bW, J, bX, aH, bY, bZ, ae, b0 int32
	var aI, aJ, af, aK, b1, aL, aM, aN, aO, b2, b3, ag, b4, b5, b6, K int32
	var L, N, O, P, b7, b8, b9, ca, cb, cc, Q, cd, ce, cf, ah, cg int32
	var c, ch, aP, ci, aQ, cj, ai, aj, R, ck, aR, cl, cm, cn, co, cp int32
	var cq, cr, aS, cs, ct, cu, cv, cw, cx, cy, aT, cz, cA, S, cB, aU int32
	var aV, cC, cD, aW, cE, cF, cG, cH, cI, cJ, aX, cK, cL, cM, cN, cO int32
	var aY, aZ, cP, f, cQ, cR, cS, j, cT, v, cU, cV, cW, cX, T, cY int32
	var ak, al, cZ, c0, am, c1, c2, U, c3, an, c4, c5, ao, c6, a0, ap int32
	var aq, ar, as, c7, c8, V, c9, da, db, D, W, X, Y, Z, dc, a1 int32
	var dd, de, a2, a3, a4, a5, a6, df, dg, at, dh, di, dj, k, l, n int32
	var o, p, q, dk, dl, dm, dn, do, dp, E, dq, dr, ds int32
	aa = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	g = l0
	t = l1
	au = l2
	u = aa
	i = aa
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	h = aa
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	F = au
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	G = g
	e = t
	ab = F
p:
	bv = m.G1
	az = 0
	if base.B2i32(bv == az)|base.B2i32(h == az) != 0 {
		goto q
	}
	c = G
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	aj = ab
	R = u
t:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	f = aj
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	j = R
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	v = i
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
c:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	T = e
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	al = T
G:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	am = al
e:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	U = am
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	ao = c
M:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	a0 = ao
	ap = U
	aq = f
	ar = j
	as = v
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	V = a0
Q:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
S:
	db = m.G1
	if db == 0 {
		goto T
	}
	D = V
	W = ap
	X = aq
	Y = ar
	Z = as
f:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
V:
	de = m.G1
	if de == 0 {
		goto W
	}
	a2 = D
	a3 = W
	a4 = X
	a5 = Y
	a6 = Z
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	at = a2
Z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 8) != 0 {
		goto aa
	}
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = bc
	t = bg
	au = bd
	u = be
	i = bf
	goto j
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = q
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = bn
	goto l
m:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	br = Fn6142(m, bq)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(base.B2i32(br != 0) == 0)
	goto n
o:
	if F != 0 {
		a0 = g
		ap = t
		aq = F
		ar = u
		as = i
		goto O
	}
	av = base.B2i32(g < 0)
	if g < 0 {
		D = g
		W = t
		X = av
		Y = u
		Z = i
		goto f
	}
	if g != 0 {
		goto ad
	}
	ax = av
	ay = 10
ae:
	bu = *(*int32)(unsafe.Add(a, _consts[42]))
	G = bu
	e = ay
	ab = ax
	goto p
ad:
	aw = base.B2i32(g != 1)
	if g != 1 {
		D = g
		W = t
		X = aw
		Y = u
		Z = i
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = aw
	ay = bt
	goto ae
q:
	ac = 0
	bw = m.G1
	if bw == 2 {
		goto af
	}
	s = G
	d = 8
	r = 17837628
	aA = ac
ag:
	bF = m.G1
	if bF == 2 {
		goto ah
	}
	x = ac
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
	aC = ac
	y = aA
ak:
	bN = m.G1
	if bN == 0 {
		goto al
	}
	z = y
am:
	bO = m.G1
	aD = 0
	if base.B2i32(bO == aD)|base.B2i32(x == aD) != 0 {
		goto an
	}
	A = r
ao:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
	B = A
	C = z
g:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(x == 1) != 0 {
		goto aq
	}
	I = B
ar:
	bW = m.G1
	if bW != 0 {
		goto as
	}
	J = I + 16
at:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(x == 2) != 0 {
		goto au
	}
	ae = d
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
ax:
	aI = J
	aJ = ae
	af = I
	aK = C
ay:
	b1 = m.G1
	if b1 == 0 {
		goto az
	}
	aL = aI
	aM = aJ
	aN = af
	aO = aK
aA:
	b2 = m.G1
	if b2 == 0 {
		goto aB
	}
	ag = aL
aC:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(x == 3) != 0 {
		goto aD
	}
aE:
	b6 = m.G1
	if b6 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		k = G
		l = e
		n = ab
		o = u
		p = i
		q = 0
		goto a
	}
	c = ah
	goto r
af:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = bB
	d = bC
	r = bD
	aA = bE
	goto ag
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = P
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	ah = 0
	goto d
ah:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	x = bL
	goto ai
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aC = base.B2i32(aB&2 == 0)
	y = aB
	goto ak
al:
	if aC != 0 {
		B = r
		C = y
		goto g
	}
	if y&1 == 0 {
		aL = s
		aM = d
		aN = r
		aO = y
		goto aA
	}
	ad = d + 16
	if 320 < uint32(ad) {
		B = r
		C = ad
		goto g
	}
	z = ad
	goto am
an:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn2668(m, s, 2, aE, r, z)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		K = s
		L = d
		N = r
		O = z
		P = aE
		goto b
	}
	A = bP
	goto ao
ap:
	bS = base.B2i32(d == 0)
	if d == 0 {
		aI = bS
		aJ = d
		af = A
		aK = z
		goto ay
	}
	base.MemoryFill(m, A+16, int32(0), d)
	ah = A
	goto d
aq:
	aF = 0
	m.StepsLeft = b - 1
	bU = Fn2668(m, s, aF, aF, B, 20)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bV = m.G1
	if bV == aG {
		K = s
		L = d
		N = B
		O = C
		P = aG
		goto b
	}
	I = bU
	goto ar
as:
	J = s
	goto at
au:
	aH = 1
	m.StepsLeft = b - 1
	bY = Fn2663(m, aH, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aH {
		K = J
		L = d
		N = I
		O = C
		P = 2
		goto b
	}
	ae = bY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	goto ax
az:
	ah = af
	goto d
aB:
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	ag = b3
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2311(m, ag, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		K = ag
		L = aM
		N = aN
		O = aO
		P = 3
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aP = c + 16
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aQ = ci & 2
	if aQ == 0 {
		goto aG
	}
	ai = aP
aH:
	*(*int64)(unsafe.Add(a, uint32(ai))) = 42949672970
	aj = ai
	R = aQ
	goto t
aG:
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	ai = cj
	goto aH
u:
	aR = 0
	cl = m.G1
	if cl == 2 {
		goto aI
	}
	aS = aR
aJ:
	cs = m.G1
	if cs == 2 {
		goto aK
	}
	aT = aR
aL:
	cz = m.G1
	if cz == 0 {
		goto aM
	}
	S = aS
aN:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aT == aU) != 0 {
		goto aO
	}
	aW = S
aP:
	cE = m.G1
	if cE == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		k = c
		l = e
		n = aj
		o = R
		p = i
		q = aZ
		goto a
	}
	f = aY
	goto v
aI:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aS = cr
	goto aJ
aR:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aV
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + aX
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = S
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aX
	aY = 0
	goto h
aK:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aT = cy
	goto aL
aM:
	cA = *(*int32)(unsafe.Add(a, _consts[43]))
	S = cA
	goto aN
aO:
	aV = 0
	m.StepsLeft = b - 1
	cC = Fn4359(m, S, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aR
	}
	aW = cC
	goto aP
aQ:
	aY = aW
	goto h
w:
	m.StepsLeft = b - 1
	cR = Fn2338(m, c, 17837628)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = c
		l = e
		n = f
		o = R
		p = i
		q = 2
		goto a
	}
	j = cR
	goto x
y:
	if j == 0 {
		a2 = c
		a3 = e
		a4 = f
		a5 = j
		a6 = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	v = base.B2i32(e == 0)
	goto z
A:
	if v != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn2721(m, c, e)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = c
		l = e
		n = f
		o = j
		p = v
		q = 3
		goto a
	}
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	T = base.B2i32(f == 0)
	goto E
F:
	if T != 0 {
		am = T
		goto e
	}
	ak = f & 3
	if ak != 0 {
		am = ak
		goto e
	}
	al = ak
	goto G
H:
	m.StepsLeft = b - 1
	Fn2721(m, c, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = c
		l = al
		n = f
		o = j
		p = v
		q = 4
		goto a
	}
	goto I
J:
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	U = c2
	goto K
L:
	an = 0
	m.StepsLeft = b - 1
	c4 = Fn2166(m, c, U, an, an, 1540, an)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = c
		l = U
		n = f
		o = j
		p = v
		q = 5
		goto a
	}
	ao = c4
	goto M
N:
	m.StepsLeft = b
	return ao
P:
	c8 = *(*int32)(unsafe.Add(a, _consts[16]))
	V = c8
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2311(m, V, 16826544, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = V
		l = ap
		n = aq
		o = ar
		p = as
		q = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a1 = 1
	m.StepsLeft = b - 1
	Fn6149(m, D, 0, a1)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a1 {
		k = D
		l = W
		n = X
		o = Y
		p = Z
		q = 7
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dg = *(*int32)(unsafe.Add(a, _consts[16]))
	at = dg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2311(m, at, 16815483, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		k = at
		l = a3
		n = a4
		o = a5
		p = a6
		q = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, e, l, n int32
	var R, S, T, aA, aB, aC, aD, aE, aF, aG, o, aH, aI, U, V, W int32
	var aJ, X, aK, x, aL, f, y, aM, aN, p, Y, z, aO, aP, Z, aa int32
	var i, aQ, aR, ab, ac, aS, aT, A, ad, aU, aV, q, ae, aW, B, C int32
	var aX, af, ag, aY, aZ, r, a0, a1, a2, a3, a4, a5, s, a6, a7, a8 int32
	var a9, j, ah, ai, aj, ba, bb, bc, bd, be, bf, bg, t, bh, bi, D int32
	var bj, u, g, E, bk, ak, bl, bm, F, bn, v, bo, bp, k, bq, br int32
	var bs, al, bt, am, G, bu, H, bv, bw, I, bx, by, bz, J, K, L int32
	var bA, bB, bC, bD, bE, bF, w, bG, bH, bI, an, ao, bJ, N, bK, bL int32
	var bM, O, P, Q, bN, bO, bP, bQ, bR, bS, h, bT, bU, bV int32
	c = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	e = l0
	l = l1
	n = l2
	R = c
	S = c
	T = c
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	o = c
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	f = R
	y = S
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	B = y
	C = T
n:
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(o == af) != 0 {
		goto o
	}
	r = l
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	N = e
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
b:
	bM = m.G1
	if bM == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = au
	l = az
	n = av
	R = aw
	S = ax
	T = ay
	goto h
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = Q
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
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
	o = aG
	goto j
k:
	aI = m.G0
	U = aI - 16
	m.G0 = U
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	if V != 0 {
		x = V
		goto e
	}
	W = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if X == W {
		x = W
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(X+12)))
	x = aK
e:
	aL = *(*int32)(unsafe.Add(a, uint32(x+196)))
	f = U
	y = base.B2i32(aL == 2)
	goto l
m:
	if y != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[45]))
	if int32(uint32(aN)>>(uint(e)%32))&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	p = f + 12
	Y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = *(*int32)(unsafe.Add(a, uint32(z+4)))
	Z = aO + aP<<2
	aa = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if uint32(aa) < uint32(Z) {
		goto v
	}
w:
	if p == 0 {
		q = Y
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	ae = ac
x:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = ae
	C = aW
	goto n
a:
	ae = q
	goto x
y:
	if p != 0 {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	A = Fn3669(m, aT)
	a = m.M
	b = m.StepsLeft
	if A == 2 {
		q = Y
		goto a
	}
	ad = A + 12
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if aU&32 == 0 {
		q = ad
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	q = aV
	goto a
v:
	i = aa
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR&128 == 0 {
		goto y
	}
	ab = i + 28
	if uint32(ab) < uint32(Z) {
		i = ab
		goto B
	}
	goto w
z:
	m.StepsLeft = b - 1
	aS = Fn6551(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	goto A
o:
	ag = 0
	m.StepsLeft = b - 1
	aY = Fn2318(m, ag, B, C, l, n)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		O = e
		P = l
		Q = ag
		goto c
	}
	r = aY
	goto p
q:
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	j = e
	ah = c
	ai = c
	aj = c
D:
	ba = m.G1
	if ba == 2 {
		goto E
	}
	t = c
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	u = ah
	g = ai
	E = aj
H:
	bk = m.G1
	ak = 0
	if base.B2i32(bk == ak)|base.B2i32(t == ak) != 0 {
		goto I
	}
	F = u
J:
	bn = m.G1
	if bn != 0 {
		goto K
	}
	v = base.B2i32(F == 0)
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	k = j
N:
	bq = m.G1
	if bq|k != 0 {
		goto O
	}
	G = 2
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	H = G
R:
	bv = m.G1
	if bv == 0 {
		goto S
	}
	I = H
T:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(t == 2) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = 1
	bJ = m.G1
	if bJ == ao {
		O = e
		P = r
		Q = ao
		goto c
	}
	N = an
	goto r
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = a6
	ah = a9
	ai = a7
	aj = a8
	goto D
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = L
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	an = 0
	goto f
E:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	t = bg
	goto F
G:
	bi = m.G0
	D = bi - 16
	m.G0 = D
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	u = bj
	g = D
	E = D + 12
	goto H
I:
	m.StepsLeft = b - 1
	bl = Fn5182(m, u, j, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		J = j
		K = u
		L = 0
		goto d
	}
	F = bl
	goto J
K:
	v = F
	goto L
M:
	if v != 0 {
		H = j
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = bp
	goto N
O:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(t == 1) != 0 {
		goto X
	}
	am = k
Y:
	G = am
	goto P
X:
	m.StepsLeft = b - 1
	bs = Fn5587(m, k)
	a = m.M
	b = m.StepsLeft
	al = 1
	bt = m.G1
	if bt == al {
		J = k
		K = v
		L = al
		goto d
	}
	am = bs
	goto Y
Q:
	m.G0 = g + 16
	an = G
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
	I = bw
	goto T
U:
	m.StepsLeft = b - 1
	Fn2311(m, I, 16873850, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		J = I
		K = v
		L = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn2320(m, r, N)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		O = N
		P = r
		Q = 2
		goto c
	}
	goto b
t:
	m.G0 = f + 16
	goto u
}
func Fn2363(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b5, b6, b7, b8, b9, D, ca, cb, cc, cd, j, aV, aW, aX, ce int32
	var cf, cg, ch, ci, cj, ck, e, cl, cm, aY, aZ, p, cn, k, ae, r int32
	var co, a0, af, cp, cq, cr, cs, ct, ag, cu, cv, cw, l, a1, ah, cx int32
	var cy, cz, cA, cB, cC, cD, ai, cE, cF, a2, a3, cG, aj, ak, cH, a4 int32
	var al, cI, cJ, o, cK, am, cL, cM, cN, cO, a5, cP, a6, a7, cQ, a8 int32
	var a9, ba, cR, cS, cT, cU, cV, cW, an, cX, cY, cZ, ao, c0, d, c1 int32
	var c2, s, c3, bb, c4, E, c5, c6, c7, c8, c9, F, da, db, dc, dd int32
	var ap, bc, bd, be, de, df, dg, dh, di, dj, dk, aq, dl, dm, ar, dn int32
	var G, H, as, I, do, bf, dp, dq, J, dr, ds, bg, bh, dt, du, bi int32
	var dv, bj, bk, dw, bl, bm, dx, dy, dz, dA, dB, dC, K, dD, dE, dF int32
	var bn, bo, dG, at, dH, au, dI, bp, t, dJ, dK, dL, dM, dN, u, dO int32
	var dP, dQ, dR, dS, v, bq, br, bs, bt, dT, dU, dV, dW, dX, dY, dZ int32
	var L, d0, bu, d1, d2, d3, w, x, N, O, d4, bv, d5, bw, d6, d7 int32
	var av, d8, y, d9, ea, bx, eb, z, ec, P, aw, ed, by, ee, ef, ax int32
	var eg, eh, ay, az, aA, aB, ei, ej, ek, el, em, en, A, eo, ep, eq int32
	var aC, er, Q, es, et, eu, c, ev, R, ew, ex, ey, ez, eA, S, eB int32
	var eC, eD, eE, aD, bz, bA, bB, eF, eG, eH, eI, eJ, eK, eL, aE, eM int32
	var eN, aF, eO, T, U, aG, V, eP, bC, eQ, eR, W, eS, eT, bD, bE int32
	var eU, eV, bF, eW, bG, bH, eX, bI, bJ, eY, eZ, e0, e1, e2, e3, X int32
	var e4, e5, e6, bK, e7, Y, e8, e9, fa, aH, fb, bL, fc, fd, fe, ff int32
	var fg, aI, fh, fi, fj, Z, aJ, bM, fk, fl, fm, fn, fo, fp, fq, bN int32
	var fr, fs, aK, ft, bO, bP, fu, fv, bQ, fw, fx, fy, fz, fA, fB, fC int32
	var aL, fD, fE, fF, bR, fG, aa, fH, aM, fI, fJ, fK, fL, fM, aN, fN int32
	var fO, fP, aO, n, bS, fQ, fR, fS, fT, fU, fV, fW, aP, fX, fY, aQ int32
	var bT, ab, fZ, f0, f1, bU, f2, f3, aR, f4, ac, f5, bV, f6, bW, f7 int32
	var bX, f8, bY, bZ, b0, f9, ga, gb, gc, gd, ge, aS, gf, gg, gh, b1 int32
	var gi, aT, gj, q, gk, gl, gm, gn, aU, gp, B, gq, gr, gs, gt, gu int32
	var gv, b2, gw, b3, gx, gy, b4, gz, f, g, h, i, gA, gB, gC, gD int32
	var gE, gF, ad, gG, gH, gI int32
	_, _, _ = gr, gu, gx
	C = 0
	b5 = m.G1
	if b5 == 2 {
		goto r
	}
	j = l0
	aV = C
	aW = C
	aX = C
s:
	ce = m.G1
	if ce == 2 {
		goto t
	}
	e = C
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	k = aV
	ae = aW
	r = aX
w:
	co = m.G1
	a0 = 0
	if base.B2i32(co == a0)|base.B2i32(e == a0) != 0 {
		goto x
	}
	d = ae
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
	s = j
A:
	c3 = m.G1
	if s != 0 {
		goto B
	}
	bb = 1
C:
	if bb != 0 {
		goto D
	}
	au = s
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	Q = au
G:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	c = Q
I:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	Y = k
K:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aH = Y
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	aa = aH
O:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 7) != 0 {
		goto P
	}
	aT = aa
Q:
	gj = m.G1
	if gj != 0 {
		goto R
	}
	q = base.B2i32(aT&-3 == 0)
S:
	gk = m.G1
	if gk == 0 {
		goto T
	}
U:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	aU = d
W:
	gp = m.G1
	if gp == 0 {
		b2 = aU
		goto X
	}
	B = aU
Y:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 10) != 0 {
		goto ab
	}
ac:
	b2 = B
X:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 11) != 0 {
		goto ad
	}
ae:
	b4 = c
af:
	gz = m.G1
	if gz == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = ca
	aV = cd
	aW = cb
	aX = cc
	goto s
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = i
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = r
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 16
	m.StepsLeft = b
	return 0
t:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	e = ck
	goto u
v:
	cm = m.G0
	aY = cm - 16
	m.G0 = aY
	if j == 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	p = j + 4
b:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	k = cn
	ae = p
	r = aY
	goto w
g:
	switch j {
	case 0:
		p = 18598476
		goto b
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if j&1 != 0 {
		goto aj
	}
	aZ = 18599684
ak:
	p = aZ
	goto b
ai:
	p = 18598472
	goto b
ah:
	p = 18598468
	goto b
aj:
	aZ = 18598396
	goto ak
x:
	af = 0
	cp = m.G1
	if cp == 2 {
		goto al
	}
	l = j
	a1 = af
	ah = af
am:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	ai = af
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	ak = a1
aq:
	cH = m.G1
	a4 = 0
	if base.B2i32(cH == a4)|base.B2i32(ai == a4) != 0 {
		goto ar
	}
	o = ak
as:
	cK = m.G1
	if cK != 0 {
		goto at
	}
	am = base.B2i32(o == 0)
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
aw:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ai == 1) != 0 {
		goto ax
	}
	a6 = o
ay:
	a7 = a6
az:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c0 = m.G1
	if c0 == 1 {
		f = j
		g = k
		h = ae
		i = 0
		goto a
	}
	d = ao
	goto y
al:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	l = cu
	a1 = cw
	ah = cv
	goto am
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = ba
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = l
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a9
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	ao = 0
	goto c
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ai = cD
	goto ao
ap:
	cF = base.B2i32(l == 0)
	if l == 0 {
		aj = cF
		goto d
	}
	a2 = l & 3
	if a2 != 0 {
		aj = a2
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = base.B2i32(a3&31 != 5)
	if a3&31 != 5 {
		aj = cG
		goto d
	}
	ao = l
	goto c
d:
	ak = aj
	goto aq
ar:
	al = 0
	m.StepsLeft = b - 1
	cI = Fn6295(m, l, 3361, al, al)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a8 = ak
		a9 = ah
		ba = al
		goto h
	}
	o = cI
	goto as
at:
	am = ah
	goto au
av:
	if am != 0 {
		goto i
	}
	if o&3 != 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if cM&31 == 5 {
		a7 = o
		goto az
	}
i:
	goto aw
ax:
	m.StepsLeft = b - 1
	cO = Fn4048(m, l)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cP = m.G1
	if cP == a5 {
		a8 = o
		a9 = am
		ba = a5
		goto h
	}
	a6 = cO
	goto ay
aA:
	ao = a7
	goto c
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	s = c2
	goto A
B:
	bb = c3
	goto C
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 1) != 0 {
		goto aB
	}
	at = s
aC:
	dH = m.G1
	if dH == 0 {
		b4 = at
		goto af
	}
	au = at
	goto E
aB:
	E = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	ap = k
	bc = E
	bd = E
	be = E
aE:
	de = m.G1
	if de == 2 {
		goto aF
	}
	aq = E
aG:
	dl = m.G1
	if dl == 0 {
		goto aH
	}
	G = ap
	H = bc
	as = bd
	I = be
aI:
	do = m.G1
	bf = 0
	if base.B2i32(do == bf)|base.B2i32(aq == bf) != 0 {
		goto aJ
	}
	J = G
aK:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto aL
	}
	bg = base.B2i32(J == 2)
aM:
	if bg != 0 {
		goto aN
	}
	bh = 1
aO:
	if bh != 0 {
		goto aP
	}
	bk = H
aQ:
	dw = m.G1
	if dw == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bo = 1
	dG = m.G1
	if dG == bo {
		f = s
		g = k
		h = d
		i = bo
		goto a
	}
	at = bn
	goto aC
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(F)))
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ap = da
	bc = dd
	bd = db
	be = dc
	goto aE
k:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bm
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bn = 0
	goto j
aF:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aq = dk
	goto aG
aH:
	dm = m.G0
	ar = dm - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	dn = Fn4031(m, ap)
	a = m.M
	b = m.StepsLeft
	G = dn
	H = 2
	as = ar
	I = ar + 15
	goto aI
aJ:
	m.StepsLeft = b - 1
	dp = Fn6010(m, G, I, 3644)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bl = G
		bm = 0
		goto k
	}
	J = dp
	goto aK
aL:
	bg = I
	goto aM
aN:
	bh = dr
	goto aO
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(aq == 1) != 0 {
		goto aS
	}
	bj = H
aT:
	bk = bj
	goto aQ
aS:
	m.StepsLeft = b - 1
	du = Fn5252(m, J)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dv = m.G1
	if dv == bi {
		bl = J
		bm = bi
		goto k
	}
	bj = du
	goto aT
aR:
	m.G0 = as + 16
	bn = bk
	goto j
F:
	bp = 2
	t = 0
	dJ = m.G1
	if dJ == bp {
		goto aU
	}
	v = bp
	bq = t
	br = t
	bs = t
	bt = t
aV:
	dT = m.G1
	if dT == 2 {
		goto aW
	}
	L = t
aX:
	d0 = m.G1
	if d0 == 0 {
		goto aY
	}
	w = bq
	x = br
	N = bs
	O = bt
aZ:
	d4 = m.G1
	if w != 0 {
		goto a0
	}
	bv = 1
a1:
	if bv != 0 {
		goto a2
	}
	y = v
a3:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(L == 1) != 0 {
		goto a4
	}
	z = w
a5:
	ec = m.G1
	if ec == 0 {
		goto a6
	}
	P = y
	aw = x
a7:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(L == 2) != 0 {
		goto a8
	}
	ax = P
a9:
	eg = m.G1
	if eg == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	er = m.G1
	if er == 1 {
		f = au
		g = k
		h = d
		i = 2
		goto a
	}
	Q = aC
	goto G
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 20
	dN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = dO
	bq = dS
	br = dP
	bs = dQ
	bt = dR
	goto aV
f:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aB
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = O
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	aC = 0
	goto e
aW:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	L = dZ
	goto aX
aY:
	bu = v + 13
	m.StepsLeft = b - 1
	d1 = Fn2670(m, bu)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	w = base.B2i32(d1 == 0)
	x = bu
	N = d2
	O = d3
	goto aZ
a0:
	bv = d4
	goto a1
a2:
	d5 = m.G1
	bw = 0
	if base.B2i32(d5 == bw)|base.B2i32(L == bw) != 0 {
		goto bb
	}
	av = v
bc:
	d8 = m.G1
	if d8 == 0 {
		goto bd
	}
	y = av
	goto a3
bb:
	m.StepsLeft = b - 1
	d6 = Fn2662(m, N, O, 5, x)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		ay = v
		az = w
		aA = x
		aB = 0
		goto f
	}
	av = d6
	goto bc
bd:
	aC = av
	goto e
a4:
	m.StepsLeft = b - 1
	ea = Fn2662(m, N, O, 8197, 20)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eb = m.G1
	if eb == bx {
		ay = y
		az = w
		aA = x
		aB = bx
		goto f
	}
	z = ea
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(z+16))) = y
	P = y + 1
	aw = z + 12
	goto a7
a8:
	by = 1
	m.StepsLeft = b - 1
	ee = Fn2766(m, P, by)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == by {
		ay = P
		az = z
		aA = aw
		aB = 2
		goto f
	}
	ax = ee
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(eh)
	aC = z
	goto e
H:
	m.StepsLeft = b - 1
	et = Fn5258(m, Q, 16904473, 2)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = Q
		g = k
		h = d
		i = 3
		goto a
	}
	c = et
	goto I
J:
	R = 0
	ew = m.G1
	if ew == 2 {
		goto be
	}
	aD = k
	bz = R
	bA = R
	bB = R
bf:
	eF = m.G1
	if eF == 2 {
		goto bg
	}
	aE = R
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	T = aD
	U = bz
	aG = bA
	V = bB
bj:
	eP = m.G1
	bC = 0
	if base.B2i32(eP == bC)|base.B2i32(aE == bC) != 0 {
		goto bk
	}
	W = T
bl:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bm
	}
	bD = base.B2i32(W == 2)
bn:
	if bD != 0 {
		goto bo
	}
	bE = 1
bp:
	if bE != 0 {
		goto bq
	}
	bH = U
br:
	eX = m.G1
	if eX == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e7 = m.G1
	if e7 == 1 {
		f = c
		g = k
		h = d
		i = 4
		goto a
	}
	Y = bK
	goto K
be:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aD = eB
	bz = eE
	bA = eC
	bB = eD
	goto bf
m:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bJ
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	bK = 0
	goto l
bg:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aE = eL
	goto bh
bi:
	eN = m.G0
	aF = eN - 16
	m.G0 = aF
	m.StepsLeft = b - 1
	eO = Fn4031(m, aD)
	a = m.M
	b = m.StepsLeft
	T = eO
	U = 2
	aG = aF
	V = aF + 15
	goto bj
bk:
	m.StepsLeft = b - 1
	eQ = Fn6010(m, T, V, 3644)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		bI = T
		bJ = 0
		goto m
	}
	W = eQ
	goto bl
bm:
	bD = V
	goto bn
bo:
	bE = eS
	goto bp
bq:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aE == 1) != 0 {
		goto bt
	}
	bG = U
bu:
	bH = bG
	goto br
bt:
	m.StepsLeft = b - 1
	eV = Fn5252(m, W)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eW = m.G1
	if eW == bF {
		bI = W
		bJ = bF
		goto m
	}
	bG = eV
	goto bu
bs:
	m.G0 = aG + 16
	bK = bH
	goto l
L:
	m.StepsLeft = b - 1
	e9 = Fn5318(m, c, Y)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = c
		g = Y
		h = d
		i = 5
		goto a
	}
	aH = e9
	goto M
N:
	bL = 0
	fc = m.G1
	if fc == 2 {
		goto bv
	}
	Z = 16957778
	aJ = 1
	bM = bL
bw:
	fk = m.G1
	if fk == 2 {
		goto bx
	}
	bN = bL
by:
	fr = m.G1
	if fr == 0 {
		goto bz
	}
	aK = bM
bA:
	ft = m.G1
	bO = 0
	if base.B2i32(ft == bO)|base.B2i32(bN == bO) != 0 {
		goto bB
	}
	bQ = Z
bC:
	fw = m.G1
	if fw == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fG = m.G1
	if fG == 1 {
		f = c
		g = aH
		h = d
		i = 6
		goto a
	}
	aa = bR
	goto O
bv:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aI)))
	fi = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	Z = fh
	aJ = fi
	bM = fj
	goto bw
bE:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bP
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	bR = 0
	goto n
bx:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bN = fq
	goto by
bz:
	fs = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = fs
	goto bA
bB:
	bP = 0
	m.StepsLeft = b - 1
	fu = Fn5245(m, aK, Z, aJ, bP)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bE
	}
	bQ = fu
	goto bC
bD:
	bR = bQ
	goto n
P:
	aM = 0
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	aO = d
	n = aa
	bS = aM
bG:
	fQ = m.G1
	if fQ == 2 {
		goto bH
	}
	aP = aM
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	bT = aM
	ab = bS
bK:
	fZ = m.G1
	if fZ == 0 {
		goto bL
	}
bM:
	f1 = m.G1
	bU = 0
	if base.B2i32(f1 == bU)|base.B2i32(aP == bU) != 0 {
		goto bN
	}
	aR = n
bO:
	f4 = m.G1
	if f4 == 0 {
		goto bP
	}
bQ:
	ac = aR
bR:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aP == 1) != 0 {
		goto bS
	}
	bX = ac
bT:
	f8 = m.G1
	if f8 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gi = m.G1
	if gi == 1 {
		f = c
		g = aa
		h = d
		i = 7
		goto a
	}
	aT = b1
	goto Q
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aN)))
	fO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aO = fN
	n = fO
	bS = fP
	goto bG
p:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = b0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ab
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 12
	b1 = 0
	goto o
bH:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aP = fW
	goto bI
bJ:
	fY = m.G0
	aQ = fY - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = n
	bT = base.B2i32(n == 0)
	ab = aQ
	goto bK
bL:
	if bT != 0 {
		goto q
	}
	if n&3 != 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if f0&31 == 5 {
		ac = n
		goto bR
	}
q:
	goto bM
bN:
	m.StepsLeft = b - 1
	f2 = Fn4071(m, n, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bZ = n
		b0 = 0
		goto p
	}
	aR = f2
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aR
	goto bQ
bS:
	bV = 0
	m.StepsLeft = b - 1
	f6 = Fn5342(m, aO, ac, bV, bV)
	a = m.M
	b = m.StepsLeft
	bW = 1
	f7 = m.G1
	if f7 == bW {
		bZ = ac
		b0 = bW
		goto p
	}
	bX = f6
	goto bT
bU:
	m.G0 = ab + 16
	if bX != -1 {
		goto bV
	}
	bY = 0
bW:
	b1 = bY
	goto o
bV:
	bY = 6
	goto bW
R:
	q = aT
	goto S
T:
	if q != 0 {
		B = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto U
V:
	m.StepsLeft = b - 1
	gm = Fn5159(m, c, 16940147, r)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = c
		g = q
		h = d
		i = 8
		goto a
	}
	aU = gm
	goto W
Z:
	m.StepsLeft = b - 1
	gr = Fn5258(m, c, 16939940, 2)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = c
		g = q
		h = B
		i = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	gu = Fn5318(m, c, B)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = c
		g = q
		h = B
		i = 10
		goto a
	}
	goto ac
ad:
	b3 = 1
	m.StepsLeft = b - 1
	gx = Fn5258(m, c, 16903754, b3)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == b3 {
		f = c
		g = q
		h = b2
		i = 11
		goto a
	}
	goto ae
ag:
	m.G0 = r + 16
	m.StepsLeft = b
	return b4
}
func Fn2443(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, A, ar, as, at, c, N, O, au, av, aw int32
	var ax, ay, az, aA, p, aB, aC, P, j, g, aD, Q, aE, R, B, S int32
	var k, T, U, aF, C, aG, q, f, aH, V, D, aI, W, X, aJ, aK int32
	var aL, aM, aN, Y, aO, aP, h, r, aQ, aR, aS, aT, aU, aV, aW, Z int32
	var aX, aY, aZ, aa, a0, a1, a2, a3, a4, a5, a6, a7, ab, a8, a9, ba int32
	var bb, bc, ac, ad, bd, ae, d, e, be, bf, bg, bh, bi, bj, bk, E int32
	var bl, bm, bn, F, s, l, bo, bp, bq, br, bs, bt, bu, n, bv, bw int32
	var af, bx, ag, by, bz, t, bA, bB, u, bC, bD, ah, bE, o, bF, bG int32
	var v, bH, bI, bJ, bK, bL, bM, w, x, y, bN, bO, bP, bQ, bR, bS int32
	var G, bT, bU, bV, ai, bW, bX, aj, ak, bY, z, H, bZ, al, b0, b1 int32
	var I, J, K, b2, b3, b4, b5, b6, b7, L, b8, b9, ca int32
	_ = bI
	i = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	c = l0
	N = i
	O = i
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	p = i
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	j = N
	g = O
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	k = j
	T = i
	U = i
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	C = k
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	D = C
r:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(p == W) != 0 {
		goto s
	}
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	ac = c
	ad = D
v:
	bd = m.G1
	if bd != 0 {
		goto w
	}
	ae = 16853071
x:
	d = ac
	e = ae
a:
	be = m.G1
	if be == 0 {
		goto y
	}
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	aj = d
	ak = e
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	z = aj
	H = ak
d:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	m.StepsLeft = b
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	as = *(*int32)(unsafe.Add(a, uint32(A)+4))
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = ar
	N = as
	O = at
	goto h
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = K
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	m.StepsLeft = b
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto j
k:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	j = base.B2i32(c == 0)
	g = P
	goto l
m:
	if j != 0 {
		z = c
		H = j
		goto d
	}
	if c&3 != 0 {
		z = c
		H = j
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 == 3 {
		goto I
	}
	B = Q
J:
	S = B & 31
	k = B
	T = base.B2i32(S == 27)
	U = S
	goto n
I:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aE & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	B = R
	goto J
o:
	if T|k&2048 == 0 {
		aj = c
		ak = k
		goto D
	}
	C = base.B2i32(k&8223 != 8194)
	goto p
q:
	if C == 0 {
		goto K
	}
	V = 16853064
	switch U - 2 {
	case 0:
		goto L
	case 1, 26:
		d = c
		e = V
		goto a
	default:
	}
	D = V
	goto r
K:
	q = 16793275
	f = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if f == 0 {
		d = f
		e = q
		goto a
	}
	if f&3 != 0 {
		d = f
		e = q
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aH&31 - 2 {
	case 0:
	case 1, 26:
		ac = f
		ad = q
		goto v
	default:
		d = f
		e = q
		goto a
	}
	d = f
	e = 16797132
	goto a
L:
	d = c
	e = 16797073
	goto a
s:
	X = 2
	aJ = m.G1
	if aJ == X {
		goto M
	}
	h = c
	r = X
N:
	aQ = m.G1
	if aQ == 2 {
		goto O
	}
	Z = 0
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
R:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(Z == aa) != 0 {
		goto S
	}
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
e:
	bb = m.G1
	if bb == 1 {
		I = c
		J = D
		K = 0
		goto c
	}
	goto t
M:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = aO
	r = aP
	goto N
V:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	goto e
O:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = aW
	goto P
Q:
	if h == 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY&31 == r {
		goto e
	}
f:
	goto R
S:
	m.StepsLeft = b - 1
	Fn2314(m, h, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto V
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ae = ad
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto z
A:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	F = d
	s = 16941854
	l = g
X:
	bo = m.G1
	if bo == 2 {
		goto Y
	}
	n = 0
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
ab:
	bx = m.G1
	ag = 0
	if base.B2i32(bx == ag)|base.B2i32(n == ag) != 0 {
		goto ac
	}
	t = l
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	u = s
af:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(n == 1) != 0 {
		goto ag
	}
	o = t
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	v = u
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
al:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 3) != 0 {
		goto am
	}
an:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
ap:
	ai = 1
	bW = m.G1
	if bW == ai {
		I = d
		J = e
		K = ai
		goto c
	}
	goto B
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = bl
	s = bm
	l = bn
	goto X
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	goto ap
Y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	n = bu
	goto Z
aa:
	bw = m.G0
	af = bw - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	goto ab
ac:
	m.StepsLeft = b - 1
	by = Fn5169(m, s, l)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		w = s
		x = l
		y = 0
		goto b
	}
	t = by
	goto ad
ae:
	bB = *(*int32)(unsafe.Add(a, _consts[47]))
	u = bB
	goto af
ag:
	m.StepsLeft = b - 1
	bD = Fn2315(m, u, t)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bE = m.G1
	if bE == ah {
		w = u
		x = t
		y = ah
		goto b
	}
	o = bD
	goto ah
ai:
	bG = *(*int32)(unsafe.Add(a, _consts[48]))
	v = bG
	goto aj
ak:
	m.StepsLeft = b - 1
	bI = Fn6062(m, o, v, F)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		w = v
		x = o
		y = 2
		goto b
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn2434(m, o)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		w = v
		x = o
		y = 3
		goto b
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
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return
F:
	al = 2
	m.StepsLeft = b - 1
	Fn2314(m, z, al)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		I = z
		J = H
		K = al
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a8, a9, ba, bb, bc, r, bd, be, bf, bg, bh, c, d, au, av int32
	var aw, bi, bj, bk, bl, bm, bn, bo, e, bp, bq, ax, ay, az, aA, C int32
	var aB, p, q, aC, br, bs, bt, Q, bu, R, S, bv, bw, T, bx, aD int32
	var D, E, by, U, bz, aE, s, t, aF, F, bA, bB, bC, V, bD, bE int32
	var W, bF, aG, bG, X, bH, aH, bI, u, k, bJ, aI, aJ, aK, Y, bK int32
	var aL, Z, bL, bM, bN, bO, bP, aa, bQ, bR, bS, G, aM, aN, bT, bU int32
	var bV, bW, bX, bY, bZ, aO, b0, b1, ab, ac, ad, b2, aP, b3, b4, aQ int32
	var b5, b6, b7, b8, b9, ca, cb, ae, cc, cd, ce, aR, cf, af, cg, ag int32
	var ah, ch, H, ci, cj, ck, cl, cm, v, cn, co, cp, cq, cr, I, w int32
	var aS, aT, aU, cs, ct, cu, cv, cw, cx, cy, ai, cz, cA, aV, cB, cC int32
	var l, aj, cD, cE, cF, J, ak, cG, aW, aX, cH, cI, al, cJ, cK, cL int32
	var am, an, ao, cM, ap, cN, cO, cP, aY, aZ, a0, a1, cQ, cR, cS, cT int32
	var cU, cV, x, cW, cX, cY, a2, cZ, c0, a3, f, c1, c2, c3, n, c4 int32
	var c5, c6, c7, c8, a4, c9, da, db, dc, dd, de, df, dg, a5, a6, dh int32
	var di, dj, dk, dl, dm, dn, do, aq, ar, dp, dq, K, dr, ds, dt, a7 int32
	var as, at, du, dv, L, dw, dx, dy, y, z, A, dz, dA, dB, N, O int32
	var P, dC, dD, dE, g, h, i, j, dF, dG, dH, dI, dJ, dK, B, dL int32
	var dM, dN int32
	_ = cN
	o = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	d = l1
	au = o
	av = o
	aw = o
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	e = o
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	C = au
	aB = o
	p = av
	q = aw
	aC = o
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	u = C
	k = q
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	Y = u
t:
	bK = m.G1
	aL = 0
	if base.B2i32(bK == aL)|base.B2i32(e == aL) != 0 {
		goto u
	}
	af = Y
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	ah = af
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	c0 = m.G1
	if c0 != 0 {
		goto A
	}
	a3 = 0
B:
	f = a3
C:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	n = k
E:
	c4 = m.G1
	if c4 == 0 {
		goto F
	}
G:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	aq = f
	ar = n
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	K = c
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	a7 = K
	as = aq
	at = ar
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	L = a7
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dy = m.G1
	if dy == 0 {
		goto X
	}
	y = L
	z = as
	A = at
c:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	dB = m.G1
	if dB == 0 {
		goto aa
	}
	N = y
	O = z
	P = A
d:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	dE = m.G1
	if dE == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c = bd
	d = be
	au = bf
	av = bh
	aw = bg
	goto l
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = j
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	m.StepsLeft = b
	return 0
m:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	e = bo
	goto n
o:
	bq = m.G0
	ax = bq - 16
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	aA = az + 28
	C = ay
	aB = base.B2i32(aA == 0)
	p = ax
	q = aA
	aC = az
	goto p
q:
	if aB != 0 {
		V = q
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if q == bs+bt<<2 {
		V = q
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bu&2 == 0 {
		goto ae
	}
	aD = Q
af:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	if E == D {
		s = D
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	switch int32(uint32(by)>>12)&15 - 2 {
	case 0:
		goto ag
	default:
		s = D
	case 4:
		goto ah
	}
b:
	t = s
ai:
	aF = 0
	F = base.B2i32(t == aF)
	if F == aF {
		goto aj
	}
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(aC+40)))
	if bC != c {
		a7 = c
		as = t
		at = F
		goto S
	}
	V = F
e:
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	W = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bF&2 == 0 {
		goto al
	}
	aH = W
am:
	bI = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	u = bI
	k = V
	goto r
ae:
	R = Q
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if S != 0 {
		goto ao
	}
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(R-4)))
	T = bw & -4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bx&2 == 0 {
		R = T
		goto an
	}
	aD = T
	goto af
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if bv&61440 == 24576 {
		s = S
		goto b
	}
	goto ap
ag:
	U = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if U == 0 {
		s = D
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz&61440 == 24576 {
		goto aq
	}
	aE = 0
ar:
	s = aE
	goto b
ah:
	t = E
	goto ai
aq:
	aE = U
	goto ar
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	if bB != 0 {
		aq = t
		ar = F
		goto M
	}
	goto ak
al:
	aG = W
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	X = bG & -4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bH&2 == 0 {
		aG = X
		goto as
	}
	aH = X
	goto am
s:
	aI = 0
	if u == aI {
		f = base.B2i32(d&3 != aI)
		goto C
	}
	if d == 0 {
		y = c
		z = u
		A = k
		goto c
	}
	if d&3 != 0 {
		y = c
		z = u
		A = k
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = base.B2i32(aJ&31 != 3)
	if aJ&31 != 3 {
		y = c
		z = aK
		A = k
		goto c
	}
	Y = aK
	goto t
u:
	Z = 0
	bL = m.G1
	if bL == 2 {
		goto at
	}
	G = d
	aM = Z
	aN = Z
au:
	bT = m.G1
	if bT == 2 {
		goto av
	}
	aO = Z
aw:
	b0 = m.G1
	if b0 == 0 {
		goto ax
	}
	ac = aM
	ad = aN
ay:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(aO == aP) != 0 {
		goto az
	}
	aQ = G
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		g = c
		h = Y
		i = k
		j = 0
		goto a
	}
	af = aR
	goto v
at:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	G = bQ
	aM = bS
	aN = bR
	goto au
aC:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aR = 0
	goto f
av:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aO = bZ
	goto aw
ax:
	b1 = m.G0
	ab = b1 - 16
	m.G0 = ab
	ac = ab + 15
	ad = ab
	goto ay
az:
	m.StepsLeft = b - 1
	b3 = Fn6010(m, G, ac, 3646)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aC
	}
	aQ = b3
	goto aA
aB:
	m.G0 = ad + 16
	aR = aQ
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = 16930786
	if af&-3 != 0 {
		goto aD
	}
	ag = 16782121
aE:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	ah = ag
	goto x
aD:
	ag = 16957783
	goto aE
y:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto aF
	}
	I = 16911362
	w = p
	aS = H
	aT = H
	aU = H
aG:
	cs = m.G1
	if cs == 2 {
		goto aH
	}
	ai = H
aI:
	cz = m.G1
	if cz == 0 {
		goto aJ
	}
	l = aS
	aj = aT
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
	J = aj
	ak = aU
aM:
	cG = m.G1
	aW = 0
	if base.B2i32(cG == aW)|base.B2i32(ai == aW) != 0 {
		goto aN
	}
	al = w
aO:
	cJ = m.G1
	if cJ == 0 {
		goto aP
	}
	am = I
	an = al
	ao = J
aQ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ai == 1) != 0 {
		goto aR
	}
g:
	cP = m.G1
	if cP == 0 {
		goto aS
	}
h:
	a2 = 1
	cZ = m.G1
	if cZ == a2 {
		g = c
		h = ah
		i = k
		j = a2
		goto a
	}
	goto z
aF:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I = cn
	w = cr
	aS = co
	aT = cp
	aU = cq
	goto aG
i:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a1
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ak
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	goto h
aH:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	ai = cy
	goto aI
aJ:
	cA = m.G0
	aV = cA - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	cB = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	l = aV
	aj = base.B2i32(cC == 2)
	goto aK
aL:
	if aj != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	m.StepsLeft = b - 1
	cE = Fn6351(m, l+8)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = cE
	ak = cF
	goto aM
aN:
	aX = 0
	m.StepsLeft = b - 1
	cH = Fn2318(m, aX, J, ak, I, w)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aY = I
		aZ = w
		a0 = J
		a1 = aX
		goto i
	}
	al = cH
	goto aO
aP:
	cK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	cL = *(*int32)(unsafe.Add(a, _consts[50]))
	am = cK
	an = cL
	ao = l + 12
	goto aQ
aR:
	ap = 1
	m.StepsLeft = b - 1
	cN = Fn6250(m, am, an, ap, ao)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == ap {
		aY = am
		aZ = an
		a0 = ao
		a1 = ap
		goto i
	}
	goto g
aS:
	m.G0 = l + 16
	goto h
A:
	a3 = ah
	goto B
D:
	m.StepsLeft = b - 1
	c2 = Fn6373(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = f
		i = k
		j = 2
		goto a
	}
	n = c2
	goto E
F:
	if d == 0 {
		N = c
		O = f
		P = n
		goto d
	}
	if f != 0 {
		N = c
		O = f
		P = n
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5&31 != 3 {
		N = c
		O = f
		P = n
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2493(m, n, d)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		g = c
		h = f
		i = n
		j = 3
		goto a
	}
	goto I
J:
	a4 = 0
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto aT
	}
	a5 = a4
aU:
	if base.B2i32(c9 == a4)|base.B2i32(a5 == 0) != 0 {
		goto aV
	}
j:
	dn = m.G1
	if dn == 1 {
		g = c
		h = f
		i = n
		j = 4
		goto a
	}
	goto K
aW:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a6
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	goto j
aT:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	a5 = dg
	goto aU
aV:
	a6 = 0
	m.StepsLeft = b - 1
	Fn2732(m, 3713, a6)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aW
	}
	goto j
L:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
N:
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	K = dq
	goto O
P:
	m.StepsLeft = b - 1
	Fn2311(m, K, 16802118, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = K
		h = aq
		i = ar
		j = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dv = *(*int32)(unsafe.Add(a, _consts[9]))
	L = dv
	goto U
V:
	m.StepsLeft = b - 1
	Fn2311(m, L, 16841202, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = L
		h = as
		i = at
		j = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn2314(m, d, 3)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = y
		h = z
		i = A
		j = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn2314(m, d, 3)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = N
		h = O
		i = P
		j = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2500(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bB, bC, bD, bE, bF, v, bG, bH, bI, bJ, bK, c, aC, aD, aE int32
	var q, bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, aF, bU, aG, aH, T int32
	var F, r, bV, aI, U, bW, aJ, bX, bY, e, bZ, b0, w, aK, b1, x int32
	var b2, b3, b4, b5, b6, V, b7, b8, b9, aL, aM, aN, ca, cb, cc, cd int32
	var ce, cf, cg, aO, ch, ci, W, X, aP, Y, Z, y, aQ, cj, G, ck int32
	var aR, cl, cm, aa, cn, aS, aT, aU, aV, aW, aX, co, cp, cq, cr, cs int32
	var ct, cu, ab, cv, cw, cx, aY, aZ, cy, n, cz, ac, a0, a1, cA, cB int32
	var ad, H, a2, ae, cC, cD, cE, z, cF, af, a3, cG, cH, ag, ah, a4 int32
	var cI, cJ, ai, I, J, cK, cL, cM, cN, cO, cP, aj, cQ, cR, cS, K int32
	var ak, al, cT, cU, cV, cW, cX, cY, cZ, c0, a5, a6, c1, c2, a7, c3 int32
	var c4, c5, c6, c7, c8, c9, am, da, db, dc, a8, dd, a9, d, s, t int32
	var g, de, ba, df, dg, dh, di, dj, bb, dk, dl, L, bc, dm, N, dn int32
	var do, dp, dq, dr, ds, dt, du, bd, dv, dw, an, dx, be, dy, dz, ao int32
	var dA, dB, dC, dD, dE, dF, bf, dG, dH, dI, bg, dJ, o, dK, dL, O int32
	var dM, dN, ap, A, dO, aq, dP, dQ, dR, dS, dT, ar, dU, dV, dW, P int32
	var bh, bi, dX, dY, dZ, d0, d1, d2, d3, bj, d4, d5, as, at, au, d6 int32
	var bk, d7, d8, bl, d9, ea, eb, ec, ed, ee, ef, av, eg, eh, ei, bm int32
	var ej, Q, ek, bn, aw, el, bo, em, en, eo, ep, eq, bp, er, es, p int32
	var bq, et, eu, ev, ew, ex, ey, ez, br, eA, eB, ax, eC, eD, ay, eE int32
	var bs, bt, eF, eG, bu, bv, eH, eI, eJ, eK, eL, eM, eN, bw, eO, eP int32
	var eQ, bx, eR, az, eS, B, R, aA, eT, eU, eV, C, D, eW, eX, eY int32
	var S, eZ, e0, e1, e2, by, bz, bA, e3, e4, aB, e5, e6, e7, h, i int32
	var j, k, l, e8, e9, fa, fb, fc, fd, E, fe, ff, fg int32
	u = 0
	bB = m.G1
	if bB == 2 {
		goto m
	}
	c = l0
	aC = u
	aD = u
	aE = u
	q = u
n:
	bL = m.G1
	if bL == 2 {
		goto o
	}
	f = u
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	T = aC
	F = aD
	r = aE
r:
	bV = m.G1
	if F != 0 {
		goto s
	}
	aI = 1
t:
	U = 0
	bW = m.G1
	if base.B2i32(bW == U)|base.B2i32(f == U) != 0 {
		goto u
	}
	aJ = U
v:
	if aJ != 0 {
		goto w
	}
	e = T
x:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto y
	}
	w = base.B2i32(e&-3 == 0)
z:
	if w != 0 {
		goto A
	}
	aK = 1
B:
	if aK == 0 {
		d = c
		s = e
		t = w
		g = q
		goto b
	}
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	n = w
D:
	cz = m.G1
	if cz == 0 {
		goto E
	}
	ae = q
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	z = ae
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	I = e
	J = n
J:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	a9 = c
L:
	d = a9
	s = I
	t = J
	g = z
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	o = s
N:
	dK = m.G1
	if dK == 0 {
		goto O
	}
	O = t
P:
	dM = m.G1
	if dM == 0 {
		goto Q
	}
	A = O
R:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	Q = o
T:
	ek = m.G1
	if ek == 0 {
		goto U
	}
	aw = Q
V:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	az = d
X:
	eS = m.G1
	if eS == 0 {
		goto Y
	}
	B = az
	R = aw
	aA = A
c:
	eT = m.G1
	if eT == 0 {
		goto Z
	}
	C = R
	D = aA
aa:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
	S = B
ac:
	eZ = m.G1
	if eZ == 0 {
		goto ad
	}
ae:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	e2 = m.G1
	if e2 == 0 {
		goto ah
	}
	by = S
	bz = C
	bA = D
ai:
	e3 = m.G1
	if e3 == 0 {
		goto aj
	}
	aB = by
ak:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	e7 = m.G1
	if e7 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bG
	aC = bK
	aD = bH
	aE = bI
	q = bJ
	goto n
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = l
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	m.StepsLeft = b
	return 0
o:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto p
q:
	bT = m.G0
	aF = bT - 16
	m.G0 = aF
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = 127
	aH = int32(uint32(bU)>>22) & aG
	T = aH
	F = base.B2i32(aH != aG)
	r = aF
	goto r
s:
	aI = bV
	goto t
u:
	aJ = aI
	goto v
w:
	m.StepsLeft = b - 1
	bX = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = c
		i = T
		j = F
		k = q
		l = 0
		goto a
	}
	e = bX
	goto x
y:
	w = F
	goto z
A:
	aK = bZ
	goto B
C:
	x = 0
	b2 = m.G1
	if b2 == 2 {
		goto ao
	}
	aL = x
	aM = x
	aN = x
ap:
	ca = m.G1
	if ca == 2 {
		goto aq
	}
	aO = x
ar:
	ch = m.G1
	if ch == 0 {
		goto as
	}
	Y = aL
	Z = aM
	y = aN
	aQ = x
at:
	cj = m.G1
	if cj == 0 {
		goto au
	}
	G = Y
av:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(aO == aR) != 0 {
		goto aw
	}
	aa = G
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	aW = aa
az:
	aX = aW
aA:
	co = m.G1
	if co == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cy = m.G1
	if cy == aZ {
		h = c
		i = e
		j = w
		k = q
		l = aZ
		goto a
	}
	n = aY
	goto D
ao:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aL = b7
	aM = b9
	aN = b8
	goto ap
aC:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aY = 0
	goto d
aq:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aO = cg
	goto ar
as:
	ci = m.G0
	W = ci - 16
	m.G0 = W
	X = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	Y = X
	Z = aP
	y = W
	aQ = base.B2i32(aP == X)
	goto at
au:
	if aQ != 0 {
		aX = Y
		goto aA
	}
	G = y + 12
	goto av
aw:
	m.StepsLeft = b - 1
	cl = Fn5182(m, Z, 16828772, G)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aC
	}
	aa = cl
	goto ax
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aT = 0
	if aT < aS {
		goto aD
	}
	aU = aT
aE:
	if aa != 0 {
		goto aF
	}
	aV = 0
aG:
	aW = aV
	goto az
aD:
	aU = aS
	goto aE
aF:
	aV = aU
	goto aG
aB:
	m.G0 = y + 16
	aY = aX
	goto d
E:
	if e == n {
		d = c
		s = e
		t = n
		g = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	if ac != 0 {
		H = ac
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a0 < 0 {
		H = ac
		goto e
	}
	a1 = a0 & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[36]))
	if a1 < cA {
		goto aH
	}
	ad = 0
aI:
	*(*int32)(unsafe.Add(a, _consts[51])) = ad
	H = ad
e:
	a2 = base.B2i32(H == 0)
	if H == 0 {
		d = c
		s = e
		t = n
		g = a2
		goto b
	}
	ae = a2
	goto F
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(a1*12)+uint32(_consts[37])))
	ad = cB
	goto aI
G:
	m.StepsLeft = b - 1
	cD = Fn5233(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = c
		i = e
		j = n
		k = ae
		l = 2
		goto a
	}
	z = cD
	goto H
I:
	if z != 0 {
		d = c
		s = e
		t = n
		g = z
		goto b
	}
	af = 0
	if e < af {
		ag = af
		goto f
	}
	a3 = e & 16777215
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
	if cG <= a3 {
		ag = af
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a3*12)+uint32(_consts[37])))
	ag = cH
f:
	ah = 0
	if n < ah {
		ai = ah
		goto g
	}
	a4 = n & 16777215
	cI = *(*int32)(unsafe.Add(a, _consts[36]))
	if cI <= a4 {
		ai = ah
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a4*12)+uint32(_consts[37])))
	ai = cJ
g:
	I = ag
	J = ai
	goto J
K:
	cL = m.G1
	if cL == 2 {
		goto aJ
	}
	K = c
	ak = I
	al = J
aK:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aL
	}
	a5 = 0
aM:
	if base.B2i32(cT == 0)|base.B2i32(a5 == 0) != 0 {
		goto aN
	}
	a7 = K
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		h = c
		i = I
		j = J
		k = z
		l = 3
		goto a
	}
	a9 = a8
	goto L
aJ:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	K = cQ
	ak = cR
	al = cS
	goto aK
aQ:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a6
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = K
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	a8 = 0
	goto h
aL:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a5 = c0
	goto aM
aN:
	a6 = 0
	m.StepsLeft = b - 1
	c1 = Fn5249(m, K, ak, al, a6, 2)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aQ
	}
	a7 = c1
	goto aO
aP:
	a8 = a7
	goto h
M:
	ba = 0
	df = m.G1
	if df == 2 {
		goto aR
	}
	L = d
	bc = ba
aS:
	dm = m.G1
	if dm != 0 {
		goto aT
	}
	N = 0
aU:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aV
	}
	bd = ba
aW:
	if base.B2i32(dn == 0)|base.B2i32(bd == 0) != 0 {
		goto aX
	}
	an = L
aY:
	dx = m.G1
	if dx == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dJ = m.G1
	if dJ == 1 {
		h = d
		i = s
		j = t
		k = g
		l = 4
		goto a
	}
	o = bg
	goto N
a0:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = N
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	bg = 0
	goto i
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)))
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	L = dk
	bc = dl
	goto aS
aT:
	N = bc
	goto aU
aV:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = du
	goto aW
aX:
	m.StepsLeft = b - 1
	dv = Fn1944(m, L)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a0
	}
	an = dv
	goto aY
aZ:
	if an < 0 {
		ao = N
		goto j
	}
	be = an & 16777215
	dy = *(*int32)(unsafe.Add(a, _consts[36]))
	if dy <= be {
		ao = N
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(be*12)+uint32(_consts[37])))
	ao = dz
j:
	bg = ao
	goto i
O:
	dL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	O = base.B2i32(dL != 1)
	goto P
Q:
	if O != 0 {
		B = d
		R = o
		aA = O
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	ap = dN & 1
	if ap != 0 {
		B = d
		R = o
		aA = ap
		goto c
	}
	A = ap
	goto R
S:
	aq = 0
	dP = m.G1
	if dP == 2 {
		goto a1
	}
	P = d
	bh = aq
	bi = aq
a2:
	dX = m.G1
	if dX == 2 {
		goto a3
	}
	bj = aq
a4:
	d4 = m.G1
	if d4 == 0 {
		goto a5
	}
	at = bh
	au = bi
a6:
	d6 = m.G1
	bk = 0
	if base.B2i32(d6 == bk)|base.B2i32(bj == bk) != 0 {
		goto a7
	}
	bl = P
a8:
	d9 = m.G1
	if d9 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ej = m.G1
	if ej == 1 {
		h = d
		i = o
		j = A
		k = g
		l = 5
		goto a
	}
	Q = bm
	goto T
a1:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(ar)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	P = dU
	bh = dW
	bi = dV
	goto a2
ba:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	bm = 0
	goto k
a3:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bj = d3
	goto a4
a5:
	d5 = m.G0
	as = d5 - 16
	m.G0 = as
	at = as + 12
	au = as
	goto a6
a7:
	m.StepsLeft = b - 1
	d7 = Fn5298(m, P, at)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto ba
	}
	bl = d7
	goto a8
a9:
	m.G0 = au + 16
	bm = bl
	goto k
U:
	bn = base.B2i32(Q == 0)
	if Q == 0 {
		by = d
		bz = bn
		bA = A
		goto ai
	}
	aw = bn
	goto V
W:
	bo = 0
	em = m.G1
	if em == 2 {
		goto bb
	}
	p = d
	bq = bo
bc:
	et = m.G1
	if et == 2 {
		goto bd
	}
	br = bo
be:
	eA = m.G1
	if eA == 0 {
		goto bf
	}
	ax = bq
bg:
	eC = m.G1
	if eC == 0 {
		goto bh
	}
	ay = ax
bi:
	eE = m.G1
	bs = 0
	if base.B2i32(eE == bs)|base.B2i32(br == bs) != 0 {
		goto bj
	}
	bu = p
bk:
	bv = bu
bl:
	eH = m.G1
	if eH == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		h = d
		i = aw
		j = A
		k = g
		l = 6
		goto a
	}
	az = bx
	goto X
bb:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bp)))
	es = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	p = er
	bq = es
	goto bc
bn:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = p
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ay
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	bx = 0
	goto l
bd:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	br = ez
	goto be
bf:
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = base.B2i32(eB&51200 == 2048)
	goto bg
bh:
	if ax != 0 {
		bv = p
		goto bl
	}
	m.StepsLeft = b - 1
	eD = Fn4032(m, p)
	a = m.M
	b = m.StepsLeft
	ay = eD
	goto bi
bj:
	bt = 1
	m.StepsLeft = b - 1
	eF = Fn5223(m, ay, p, bt)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bt {
		goto bn
	}
	bu = eF
	goto bk
bm:
	bx = bv
	goto l
Y:
	m.G0 = r + 16
	m.StepsLeft = b
	return az
Z:
	eU = *(*int32)(unsafe.Add(a, _consts[53]))
	eV = *(*int32)(unsafe.Add(a, uint32(R+4)))
	C = eV
	D = eU
	goto aa
ab:
	m.StepsLeft = b - 1
	eX = Fn5344(m, B)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		h = B
		i = C
		j = D
		k = g
		l = 7
		goto a
	}
	S = eX
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16942377, r)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = S
		i = C
		j = D
		k = g
		l = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	e4 = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = e4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2311(m, aB, 16844581, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = aB
		i = bz
		j = bA
		k = g
		l = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, bH, bI, bJ, bK, bL, ag, bM, bN, bO, aR, e, aS, bP, bQ, bR int32
	var bS, bT, bU, bV, f, bW, bX, ah, c, ai, bY, aT, bZ, b0, F, b1 int32
	var aU, aj, b2, aV, b3, b4, q, b5, r, b6, ak, b7, b8, b9, ca, cb int32
	var s, cc, cd, ce, cf, cg, G, al, am, an, ao, ch, ci, cj, ck, cl int32
	var cm, cn, co, aW, aX, cp, cq, aY, cr, cs, ct, cu, cv, cw, cx, t int32
	var cy, cz, cA, aZ, a0, cB, H, cC, cD, ap, cE, cF, cG, cH, cI, a1 int32
	var cJ, cK, I, a2, cL, cM, cN, cO, cP, cQ, cR, a3, cS, a4, l, a5 int32
	var cT, cU, cV, a6, cW, cX, aq, cY, a7, cZ, c0, c1, c2, c3, c4, c5 int32
	var a8, c6, c7, c8, a9, c9, ba, da, db, bb, J, ar, dc, dd, de, p int32
	var df, as, K, dg, L, dh, di, dj, dk, dl, at, dm, dn, do, u, bc int32
	var bd, dp, dq, dr, ds, dt, du, dv, v, dw, dx, be, bf, n, bg, w int32
	var dy, dz, dA, bh, dB, dC, au, dD, N, dE, x, dF, dG, bi, dH, O int32
	var dI, bj, dJ, P, dK, dL, dM, av, dN, aw, dO, dP, dQ, Q, R, S int32
	var dR, dS, dT, dU, dV, dW, ax, dX, dY, dZ, bk, d0, ay, d1, T, d2 int32
	var d3, d4, az, d5, U, d6, d7, V, d8, aA, d9, ea, eb, ec, ed, W int32
	var ee, ef, eg, eh, o, d, g, bl, ei, ej, ek, el, em, en, eo, y int32
	var ep, bm, bn, z, eq, aB, A, er, bo, bp, es, et, B, eu, ev, C int32
	var D, ew, bq, ex, br, ey, X, ez, Y, eA, bs, eB, eC, aC, eD, bt int32
	var bu, aD, bv, eE, bw, bx, by, bz, eF, eG, aE, eH, eI, eJ, Z, aa int32
	var ab, ac, ad, eK, eL, eM, eN, eO, eP, ae, eQ, eR, eS, aF, eT, E int32
	var eU, bA, eV, eW, aG, bB, eX, bC, eY, eZ, e0, aH, aI, e1, e2, e3 int32
	var e4, e5, e6, aJ, e7, e8, e9, af, aK, aL, fa, fb, fc, fd, fe, ff int32
	var fg, aM, fh, bD, fi, fj, aN, fk, bE, fl, fm, bF, bG, fn, fo, fp int32
	var fq, fr, fs, aO, ft, fu, fv, fw, fx, h, i, j, k, fy, fz, fA int32
	var fB, fC, fD, aP, fE, fF, fG int32
	aQ = 0
	bH = m.G1
	if bH == 2 {
		goto m
	}
	aR = l0
	e = l1
	aS = aQ
n:
	bP = m.G1
	if bP == 2 {
		goto o
	}
	f = aQ
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	c = aR
	ai = aS
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	F = ai
t:
	b1 = m.G1
	if F != 0 {
		goto u
	}
	aU = 1
v:
	if aU != 0 {
		goto w
	}
	r = F
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	H = e
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
B:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	ba = H
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	bb = ba
F:
	J = bb
	ar = r
G:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	p = ar
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	K = J
K:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ay = K
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	T = ay
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	az = T
Q:
	d5 = m.G1
	if d5 != 0 {
		goto R
	}
	U = base.B2i32(az == -1)
S:
	d6 = m.G1
	if d6 == 0 {
		goto T
	}
	V = U
U:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	E = V
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	bC = E
Y:
	eY = m.G1
	if eY == 0 {
		goto Z
	}
	aH = c
	aI = bC
aa:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	fx = m.G1
	if fx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aR = bM
	e = bO
	aS = bN
	goto n
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = k
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = h
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = j
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	m.StepsLeft = b
	return 0
o:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	f = bV
	goto p
q:
	bX = m.G0
	ah = bX - 160
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+148)) = e
	c = ah
	ai = base.B2i32(e == 0)
	goto r
s:
	if ai != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = base.B2i32(aT&31 == 5)
	if aT&31 == 5 {
		J = e
		ar = bZ
		goto G
	}
e:
	b0 = *(*int32)(unsafe.Add(a, _consts[54]))
	F = b0
	goto t
u:
	aU = b1
	goto v
w:
	aj = F
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	aV = 0
	if base.B2i32(b2 == aV)|base.B2i32(f == aV) != 0 {
		goto af
	}
	q = aj
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
ai:
	r = q
	goto x
af:
	m.StepsLeft = b - 1
	b3 = Fn5582(m, 16835736, 7)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = e
		j = aj
		k = 0
		goto a
	}
	q = b3
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[54])) = q
	if q == 0 {
		aj = q
		goto ae
	}
	goto ai
y:
	ak = 0
	b7 = m.G1
	if b7 == 2 {
		goto aj
	}
	G = e
	al = r
	am = ak
	an = ak
	ao = e
ak:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto al
	}
	aW = ak
am:
	if base.B2i32(ch == 0)|base.B2i32(aW == 0) != 0 {
		goto an
	}
	aY = G
ao:
	cr = m.G1
	if cr == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cB = m.G1
	if cB == a0 {
		h = c
		i = e
		j = r
		k = a0
		goto a
	}
	H = aZ
	goto z
aj:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = cc
	al = cd
	am = ce
	an = cf
	ao = cg
	goto ak
aq:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ao
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	aZ = 0
	goto f
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aW = co
	goto am
an:
	aX = 0
	m.StepsLeft = b - 1
	cp = Fn6174(m, G, al, am, an, ao, aX)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aq
	}
	aY = cp
	goto ao
ap:
	aZ = aY
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	goto B
C:
	ap = 0
	cE = m.G1
	if cE == 2 {
		goto ar
	}
	I = c
	a2 = ap
as:
	cL = m.G1
	if cL == 2 {
		goto at
	}
	a3 = ap
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
	l = a2
	a5 = ap
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
ay:
	cV = m.G1
	a6 = 0
	if base.B2i32(cV == a6)|base.B2i32(a3 == a6) != 0 {
		goto az
	}
	aq = l
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
aC:
	a7 = aq
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		h = c
		i = H
		j = r
		k = 2
		goto a
	}
	ba = a9
	goto D
ar:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	I = cJ
	a2 = cK
	goto as
aF:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = I
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = l
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a9 = 0
	goto g
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a3 = cR
	goto au
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	l = a4
	a5 = base.B2i32(a4 == 0)
	goto aw
ax:
	if a5 != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if cU&31 == 5 {
		a7 = l
		goto aD
	}
h:
	goto ay
az:
	m.StepsLeft = b - 1
	cW = Fn4071(m, l, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aF
	}
	aq = cW
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	goto aC
aE:
	a9 = a7
	goto g
E:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = db
	goto F
H:
	m.StepsLeft = b - 1
	dd = Fn2500(m, J)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = c
		i = J
		j = ar
		k = 3
		goto a
	}
	p = dd
	goto I
J:
	as = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = p
	K = as
	goto K
L:
	L = 0
	dh = m.G1
	if dh == 2 {
		goto aG
	}
	u = K
	bc = L
	bd = L
aH:
	dp = m.G1
	if dp == 2 {
		goto aI
	}
	v = L
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	n = bc
	bg = L
	w = bd
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
aN:
	dA = m.G1
	bh = 0
	if base.B2i32(dA == bh)|base.B2i32(v == bh) != 0 {
		goto aO
	}
	au = n
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
aR:
	N = au
aS:
	dE = m.G1
	if dE != 0 {
		goto aT
	}
	x = w + 12
aU:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(v == 1) != 0 {
		goto aV
	}
	O = N
aW:
	dI = m.G1
	if dI == 0 {
		goto aX
	}
	P = O
aY:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(v == 2) != 0 {
		goto aZ
	}
a0:
	dM = m.G1
	if dM == 0 {
		goto a1
	}
	av = P
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
	aw = av
a4:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(v == 3) != 0 {
		goto a5
	}
a6:
	dQ = m.G1
	if dQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		h = c
		i = K
		j = p
		k = 4
		goto a
	}
	ay = bk
	goto M
aG:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(at)))
	dn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	do = *(*int32)(unsafe.Add(a, uint32(at)+8))
	u = dm
	bc = dn
	bd = do
	goto aH
b:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = S
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = Q
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = w
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bk = 0
	goto i
aI:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	v = dv
	goto aJ
aK:
	dx = m.G0
	be = dx - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	n = bf
	bg = base.B2i32(bf == 0)
	w = be
	goto aL
aM:
	if bg != 0 {
		goto j
	}
	if n&3 != 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	if dz&31 == 5 {
		N = n
		goto aS
	}
j:
	goto aN
aO:
	m.StepsLeft = b - 1
	dB = Fn4071(m, n, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		Q = u
		R = n
		S = 0
		goto b
	}
	au = dB
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	goto aR
aT:
	x = u
	goto aU
aV:
	m.StepsLeft = b - 1
	dG = Fn5298(m, N, x)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dH = m.G1
	if dH == bi {
		Q = x
		R = N
		S = bi
		goto b
	}
	O = dG
	goto aW
aX:
	if O != 0 {
		av = O
		goto a2
	}
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dJ != 0 {
		aw = bj
		goto a4
	}
	P = bj
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2311(m, P, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Q = x
		R = P
		S = 2
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.G0 = w + 16
	bk = av
	goto i
a5:
	m.StepsLeft = b - 1
	Fn2311(m, aw, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		Q = x
		R = aw
		S = 3
		goto b
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	T = c + 152
	goto O
P:
	m.StepsLeft = b - 1
	d3 = Fn5659(m, 1799, T, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		h = c
		i = T
		j = p
		k = 5
		goto a
	}
	az = d3
	goto Q
R:
	U = az
	goto S
T:
	if U != 0 {
		bC = U
		goto Y
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[55]))
	V = d7
	goto U
V:
	aA = 0
	d9 = m.G1
	if d9 == 2 {
		goto a8
	}
	o = V
	d = 152
	g = 17838448
	bl = aA
a9:
	ei = m.G1
	if ei == 2 {
		goto ba
	}
	y = aA
bb:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	bn = aA
	z = bl
bd:
	eq = m.G1
	if eq == 0 {
		goto be
	}
	A = z
bf:
	er = m.G1
	bo = 0
	if base.B2i32(er == bo)|base.B2i32(y == bo) != 0 {
		goto bg
	}
	B = g
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
	C = B
	D = A
k:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(y == 1) != 0 {
		goto bj
	}
	X = C
bk:
	ez = m.G1
	if ez != 0 {
		goto bl
	}
	Y = X + 16
bm:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(y == 2) != 0 {
		goto bn
	}
	aC = d
bo:
	eD = m.G1
	if eD == 0 {
		goto bp
	}
bq:
	bt = Y
	bu = aC
	aD = X
	bv = D
br:
	eE = m.G1
	if eE == 0 {
		goto bs
	}
	bw = bt
	bx = bu
	by = aD
	bz = bv
bt:
	eF = m.G1
	if eF == 0 {
		goto bu
	}
	aE = bw
bv:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(y == 3) != 0 {
		goto bw
	}
bx:
	eJ = m.G1
	if eJ == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eT = m.G1
	if eT == 1 {
		h = c
		i = V
		j = p
		k = 6
		goto a
	}
	E = aF
	goto W
a8:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(W)))
	ef = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = ee
	d = ef
	g = eg
	bl = eh
	goto a9
c:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ad
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = Z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	aF = 0
	goto d
ba:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	y = eo
	goto bb
bc:
	bm = *(*int32)(unsafe.Add(a, uint32(g+32)))
	bn = base.B2i32(bm&2 == 0)
	z = bm
	goto bd
be:
	if bn != 0 {
		C = g
		D = z
		goto k
	}
	if z&1 == 0 {
		bw = o
		bx = d
		by = g
		bz = z
		goto bt
	}
	aB = d + 16
	if 320 < uint32(aB) {
		C = g
		D = aB
		goto k
	}
	A = aB
	goto bf
bg:
	bp = 0
	m.StepsLeft = b - 1
	es = Fn2668(m, o, 2, bp, g, A)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		Z = o
		aa = d
		ab = g
		ac = A
		ad = bp
		goto c
	}
	B = es
	goto bh
bi:
	ev = base.B2i32(d == 0)
	if d == 0 {
		bt = ev
		bu = d
		aD = B
		bv = A
		goto br
	}
	base.MemoryFill(m, B+16, int32(0), d)
	aF = B
	goto d
bj:
	bq = 0
	m.StepsLeft = b - 1
	ex = Fn2668(m, o, bq, bq, C, 20)
	a = m.M
	b = m.StepsLeft
	br = 1
	ey = m.G1
	if ey == br {
		Z = o
		aa = d
		ab = C
		ac = D
		ad = br
		goto c
	}
	X = ex
	goto bk
bl:
	Y = o
	goto bm
bn:
	bs = 1
	m.StepsLeft = b - 1
	eB = Fn2663(m, bs, d)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bs {
		Z = Y
		aa = d
		ab = X
		ac = D
		ad = 2
		goto c
	}
	aC = eB
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	goto bq
bs:
	aF = aD
	goto d
bu:
	eG = *(*int32)(unsafe.Add(a, _consts[20]))
	aE = eG
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2311(m, aE, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		Z = aE
		aa = bx
		ab = by
		ac = bz
		ad = 3
		goto c
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bA = E + 16
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(E+12))))
	if eV&2 == 0 {
		goto bz
	}
	aG = bA
bA:
	bB = 144
	base.MemoryCopy(m, aG, c, bB)
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(aG+bB))) = uint8(eX)
	m.G0 = c + 160
	m.StepsLeft = b
	return E
bz:
	eW = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = eW
	goto bA
Z:
	eZ = *(*int32)(unsafe.Add(a, _consts[30]))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aH = e0
	aI = eZ
	goto aa
ab:
	e2 = m.G1
	if e2 == 2 {
		goto bB
	}
	af = 16793404
	aK = aI
	aL = aH
bC:
	fa = m.G1
	if fa == 2 {
		goto bD
	}
	aM = 0
bE:
	fh = m.G1
	bD = 0
	if base.B2i32(fh == bD)|base.B2i32(aM == bD) != 0 {
		goto bF
	}
	aN = af
bG:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aM == 1) != 0 {
		goto bH
	}
bI:
	fm = m.G1
	if fm == 0 {
		goto bJ
	}
bK:
	fw = m.G1
	if fw == 1 {
		h = aH
		i = aI
		j = p
		k = 7
		goto a
	}
	goto ac
bB:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	af = e7
	aK = e8
	aL = e9
	goto bC
l:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bG
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bF
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	goto bK
bD:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	aM = fg
	goto bE
bF:
	m.StepsLeft = b - 1
	fi = Fn2411(m, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		bF = af
		bG = 0
		goto l
	}
	aN = fi
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2434(m, aN)
	a = m.M
	b = m.StepsLeft
	bE = 1
	fl = m.G1
	if fl == bE {
		bF = aN
		bG = bE
		goto l
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2656(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, as, at, au, av, aw, v, ax, ay, az, aA, R, h, i, F, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, G, S, aJ, H, w, aK, aL, f int32
	var aM, c, T, U, x, aN, V, W, I, X, aO, aP, Y, aQ, aR, Z int32
	var j, J, k, l, aS, aa, ab, aT, aU, aV, aW, aX, ac, aY, aZ, y int32
	var ad, a0, a1, a2, a3, a4, a5, a6, K, a7, a8, a9, z, ba, ae, bb int32
	var bc, A, bd, af, be, bf, ag, ah, bg, bh, bi, bj, bk, bl, ai, bm int32
	var bn, bo, aj, bp, B, bq, br, bs, bt, bu, bv, bw, bx, by, L, bz int32
	var bA, bB, bC, bD, bE, bF, ak, bG, al, bH, d, bI, am, bJ, an, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, ao, bS, bT, bU, bV, bW, ap, bX, bY int32
	var N, O, P, Q, bZ, b0, b1, C, n, o, p, b2, b3, D, b4, aq int32
	var b5, b6, b7, ar, b8, b9, q, r, s, t, u, ca, cb, cc, cd, ce int32
	var cf, E, cg, ch, ci int32
	_ = b5
	g = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	R = g
	h = g
	i = g
	F = g
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = g
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	w = R
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	j = w
	J = h
	k = i
	l = F
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
	B = J
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	N = j
	O = B
	P = k
	Q = l
u:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	C = N
	n = O
	o = P
	p = Q
b:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	D = C
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	b9 = m.G1
	if b9 == 0 {
		goto E
	}
	m.StepsLeft = b
	return
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	R = ax
	h = aA
	i = ay
	F = az
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = u
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = b
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	G = 0
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	if S == G {
		H = G
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S+60)))
	if aJ != 0 {
		H = G
		goto c
	}
	H = 1
c:
	w = base.B2i32(H == 0)
	goto k
l:
	if w != 0 {
		N = w
		O = h
		P = i
		Q = F
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(aL+188)))
	aM = base.B2i32(f == 0)
	if f == 0 {
		C = aM
		n = h
		o = i
		p = f
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+68))))
	if T&4 != 0 {
		C = c
		n = h
		o = i
		p = f
		goto b
	}
	U = 0
	x = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if x != 0 {
		goto F
	}
	W = U
	I = U
	X = 32
G:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if aO == W {
		goto H
	}
	Y = 0
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	if Y != aR {
		C = c
		n = x
		o = I
		p = f
		goto b
	}
	Z = T | 4
	*(*uint8)(unsafe.Add(a, uint32(c+68))) = uint8(Z)
	j = c
	J = Z
	k = c + 60
	l = f
	goto m
F:
	aN = *(*int32)(unsafe.Add(a, uint32(x+12)))
	V = *(*int32)(unsafe.Add(a, uint32(x+16)))
	W = aN
	I = V
	X = V + 32
	goto G
H:
	aP = *(*int32)(unsafe.Add(a, uint32(I+36)))
	Y = aP
	goto I
n:
	ab = 0
	aT = m.G1
	if aT == 2 {
		goto J
	}
	y = l
	ad = ab
K:
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	K = ab
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	z = ad
O:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(K == ae) != 0 {
		goto P
	}
	A = z
Q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(K == 1) != 0 {
		goto R
	}
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		q = j
		r = J
		s = k
		t = l
		u = 0
		goto a
	}
	B = aj
	goto o
J:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	y = aY
	ad = aZ
	goto K
e:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	aj = 0
	goto d
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	K = a6
	goto M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	m.StepsLeft = b - 1
	a9 = Fn4031(m, a8)
	a = m.M
	b = m.StepsLeft
	z = a9
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn4044(m, z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ag = z
		ah = 0
		goto e
	}
	A = bb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4033(m, A, y)
	a = m.M
	b = m.StepsLeft
	af = 1
	be = m.G1
	if be == af {
		ag = A
		ah = af
		goto e
	}
	goto S
T:
	aj = A
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	goto q
r:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	L = j
V:
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ak = 0
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
	d = L
Z:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(ak == am) != 0 {
		goto aa
	}
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
ad:
	ap = 1
	bX = m.G1
	if bX == ap {
		q = j
		r = B
		s = k
		t = l
		u = ap
		goto a
	}
	goto s
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	L = by
	goto V
ae:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ao
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = d
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ao
	goto ad
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = bF
	goto X
Y:
	al = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*int32)(unsafe.Add(a, uint32(al+16))) = 6
	bH = *(*int32)(unsafe.Add(a, uint32(al+8)))
	d = bH
	goto Z
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if bJ == 2 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn7188(m, 16899276, 16875697, 117, 16818326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	goto ab
af:
	an = 18735184
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = an
	*(*int32)(unsafe.Add(a, _consts[32])) = an
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	*(*int32)(unsafe.Add(a, _consts[61])) = 18759768
	*(*int32)(unsafe.Add(a, _consts[62])) = 18735192
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 3
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	Fn7319(m, bK)
	a = m.M
	b = m.StepsLeft
	goto ag
ac:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn2333(m, 16875943, 4506, 16810503, 16926761)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		q = N
		r = O
		s = P
		t = Q
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = *(*int32)(unsafe.Add(a, _consts[57]))
	D = b3
	goto z
A:
	aq = 1
	m.StepsLeft = b - 1
	b5 = Fn7264(m, 16943362, 34, aq, D)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == aq {
		q = D
		r = n
		s = o
		t = p
		u = 3
		goto a
	}
	goto B
C:
	ar = 1
	m.StepsLeft = b - 1
	Fn7189(m, ar)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ar {
		q = D
		r = n
		s = o
		t = p
		u = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aR, aS, aT, aU, aV, f, aW, aX, aY, aZ, a0, a1, a2, j, c int32
	var ah, ai, F, T, G, a3, a4, a5, a6, a7, a8, a9, k, ba, bb, aj int32
	var bc, H, e, bd, I, be, ak, o, bf, bg, bh, bi, bj, p, bk, bl int32
	var bm, bn, bo, bp, U, al, am, an, ao, ap, bq, br, bs, bt, bu, bv int32
	var bw, aq, bx, ar, as, by, bz, z, at, A, B, bA, bB, au, av, bC int32
	var bD, V, aw, bE, W, X, Y, bF, bG, ax, bH, ay, Z, aa, bI, az int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aA, bR, aB, bS, bT, bU, bV, bW int32
	var bX, q, bY, bZ, b0, b1, b2, b3, aC, aD, l, b4, aE, aF, ab, g int32
	var b5, C, ac, b6, b7, J, D, K, b8, b9, aG, ca, ad, cb, aH, aI int32
	var cc, ae, cd, ce, cf, d, L, N, cg, aJ, O, P, ch, aK, ci, cj int32
	var ck, aL, cl, h, cm, cn, Q, co, cp, cq, cr, cs, af, ct, cu, cv int32
	var cw, aM, R, cx, cy, aN, ag, cz, aO, cA, r, s, t, u, v, w int32
	var cB, cC, cD, cE, cF, cG, i, cH, cI, cJ int32
	var cK, E, aP, x, cL, aQ, S, y int64
	_, _, _ = bJ, cp, cu
	n = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	j = l0
	c = l1
	ah = n
	ai = n
	F = n
	T = n
	G = n
	E = 0
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	k = n
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	H = ah
	e = ai
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	I = H
o:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(k == ak) != 0 {
		goto p
	}
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	aC = G
s:
	aD = I
	l = aC
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	ab = aD
	g = T
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	J = j
	D = ab
	K = F
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	ad = J
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	ae = ad
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	d = ae
	L = D
	N = K
c:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	O = L
	P = N
	x = E
G:
	ch = m.G1
	if ch|O == 0 {
		goto H
	}
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	aL = O
J:
	cl = m.G1
	if cl == 0 {
		goto K
	}
	aQ = x
L:
	h = aL
	S = aQ
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	Q = P
O:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
Q:
	cr = m.G1
	if cr == 0 {
		goto R
	}
	af = d
S:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 5) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
W:
	R = h
d:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 36
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int64)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aW
	c = a2
	ah = aX
	ai = aY
	F = aZ
	T = a0
	G = a1
	E = cK
	goto i
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = w
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 36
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
	k = a9
	goto k
l:
	bb = m.G0
	aj = bb - 16
	m.G0 = aj
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	H = bc
	e = aj
	goto m
n:
	if H != 0 {
		aD = H
		l = G
		goto t
	}
	I = e + 8
	goto o
p:
	o = 0
	bf = m.G1
	if bf == 2 {
		goto Y
	}
	U = I
	al = o
	am = o
	an = o
	ao = o
	ap = o
Z:
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	aq = o
ab:
	bx = m.G1
	if bx == 0 {
		goto ac
	}
	z = al
	at = am
	A = ao
	B = ap
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	W = z
	X = at
	Y = B
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	Z = X
	aa = an
ah:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(aq == az) != 0 {
		goto ai
	}
aj:
	bL = m.G1
	if bL == 0 {
		goto ak
	}
f:
	bP = m.G1
	if bP == 0 {
		goto al
	}
b:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
g:
	b1 = m.G1
	if b1 == 1 {
		r = j
		s = I
		t = F
		u = T
		v = G
		y = E
		w = 0
		goto a
	}
	goto q
Y:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	U = bk
	al = bl
	am = bm
	an = bp
	ao = bn
	ap = bo
	goto Z
an:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aa
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	goto g
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aq = bw
	goto ab
ac:
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	as = ar + 32
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	z = bz
	at = as
	A = ar
	B = by
	goto ad
ae:
	if z == 0 {
		goto ao
	}
	if z != B {
		V = z
		goto e
	}
	goto b
e:
	aw = A + 45
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	W = V
	X = base.B2i32(bE != 1)
	Y = aw
	goto af
ap:
	av = au + 12
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if B == bC {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)))
	V = bD
	goto e
ao:
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if au != 0 {
		goto ap
	}
	if B != 0 {
		V = 0
		goto e
	}
	goto b
ag:
	if X != 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bG + 28
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[39]))) = 0
	Z = ay + 88
	aa = ax
	goto ah
ai:
	m.StepsLeft = b - 1
	bJ = Fn7107(m, Z)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto an
	}
	goto aj
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+24)))
	m.StepsLeft = b - 1
	Fn5658(m, bN+80)
	a = m.M
	b = m.StepsLeft
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bO != 0 {
		goto aq
	}
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(A+32))) = W
	goto b
am:
	aA = A + 36
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bR + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(U))) = aB
	goto g
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = b3
	goto s
u:
	aE = 0
	aF = base.B2i32(c == aE)
	ab = aF
	g = aF | base.B2i32(c&3 != aE)
	goto v
w:
	if g != 0 {
		d = j
		L = ab
		N = F
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = base.B2i32(C&31 == 27)
	if C&31 == 27 {
		d = j
		L = C
		N = ac
		goto c
	}
	b6 = base.B2i32(C&512 == 0)
	if C&512 == 0 {
		d = j
		L = b6
		N = ac
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j+1156)))
	J = b7
	D = e + 4
	K = ac
	goto x
y:
	m.StepsLeft = b - 1
	b9 = Fn5182(m, J, c, D)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ca = m.G1
	if ca == aG {
		r = J
		s = D
		t = K
		u = g
		v = l
		y = E
		w = aG
		goto a
	}
	ad = b9
	goto z
A:
	aH = 0
	aI = base.B2i32(ad == aH)
	if aI != aH {
		ae = aI
		goto B
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = cc
	goto d
C:
	m.StepsLeft = b - 1
	Fn2330(m, 16854276, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = ae
		s = D
		t = K
		u = g
		v = l
		y = E
		w = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aJ = d + 24
	aP = *(*int64)(unsafe.Add(a, uint32(aJ)))
	O = base.B2i32(1073741823 < uint64(aP))
	P = aJ
	x = aP
	goto G
H:
	aK = 1
	h = base.I32_wrap_i64(x)<<(uint(aK)%32) | aK
	S = x
	goto M
I:
	m.StepsLeft = b - 1
	cj = Fn1596(m, x)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		r = d
		s = O
		t = P
		u = g
		v = l
		y = x
		w = 3
		goto a
	}
	aL = cj
	goto J
K:
	cL = *(*int64)(unsafe.Add(a, uint32(P)))
	aQ = cL
	goto L
N:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = S + 4
	cn = *(*int32)(unsafe.Add(a, uint32(d+1156)))
	Q = cn
	goto O
P:
	m.StepsLeft = b - 1
	cp = Fn5185(m, Q, c, h)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = d
		s = h
		t = Q
		u = g
		v = l
		y = S
		w = 4
		goto a
	}
	goto Q
R:
	cs = *(*int32)(unsafe.Add(a, uint32(d+1152)))
	af = cs
	goto S
T:
	m.StepsLeft = b - 1
	cu = Fn5185(m, af, h, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		r = af
		s = h
		t = Q
		u = g
		v = l
		y = S
		w = 5
		goto a
	}
	goto U
V:
	if g != 0 {
		R = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 == 27 {
		R = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM | 512
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	cy = *(*int32)(unsafe.Add(a, _consts[35]))
	if cy == 0 {
		goto ar
	}
as:
	m.G0 = e + 16
	m.StepsLeft = b
	return R
ar:
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = aN + 36
	cz = *(*int32)(unsafe.Add(a, uint32(ag)))
	aO = cz - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aO
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cA == 0 {
		goto at
	}
au:
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(aN+32))) = 0
	goto au
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cg, ch, ci, cj, ck, h, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var p, f, a5, a6, aj, L, i, j, k, cu, cv, cw, cx, cy, cz, cA int32
	var n, cB, cC, a7, c, N, cD, cE, a8, cF, d, D, cG, ak, a9, cH int32
	var cI, O, e, g, cJ, ba, P, cK, cL, cM, cN, cO, E, cP, cQ, cR int32
	var cS, cT, al, Q, bb, am, bc, cU, cV, cW, cX, cY, cZ, c0, an, c1 int32
	var bd, ao, ap, aq, c2, be, c3, c4, A, c5, bf, c6, c7, bg, ar, c8 int32
	var bh, c9, da, bi, bj, bk, db, dc, dd, de, df, dg, F, dh, di, dj int32
	var bl, dk, R, dl, as, dm, dn, do, dp, dq, S, dr, ds, dt, du, at int32
	var au, bm, bn, dv, dw, dx, dy, dz, dA, dB, bo, dC, dD, T, dE, U int32
	var av, aw, dF, bp, bq, dG, dH, br, dI, dJ, dK, dL, dM, dN, dO, V int32
	var dP, dQ, dR, bs, bt, dS, ax, dT, bu, dU, dV, dW, dX, dY, ay, dZ int32
	var d0, d1, W, az, bv, d2, d3, d4, d5, d6, d7, d8, bw, d9, ea, aA int32
	var eb, bx, by, ec, ed, bz, ee, ef, eg, eh, ei, ej, ek, aB, el, em int32
	var en, bA, eo, X, ep, aC, eq, er, es, et, eu, Y, ev, ew, ex, ey int32
	var aD, aE, bB, bC, ez, eA, eB, eC, eD, eE, eF, bD, eG, eH, Z, eI int32
	var aa, aF, aG, eJ, bE, bF, eK, eL, bG, eM, eN, eO, eP, eQ, eR, eS int32
	var ab, eT, eU, eV, bH, eW, bI, eX, bJ, bK, G, H, I, aH, B, bL int32
	var eY, eZ, ac, e0, bM, bN, q, aI, e1, ad, e2, e3, e4, e5, e6, J int32
	var e7, e8, e9, fa, fb, aJ, ae, bO, aK, bP, fc, fd, fe, ff, fg, fh int32
	var fi, aL, fj, bQ, aM, aN, aO, fk, bR, fl, fm, C, fn, bS, fo, fp int32
	var bT, aP, fq, bU, fr, fs, bV, bW, bX, ft, fu, fv, fw, fx, fy, K int32
	var fz, fA, fB, bY, fC, af, fD, aQ, fE, fF, fG, fH, fI, ag, fJ, fK int32
	var fL, fM, aR, aS, bZ, b0, fN, fO, fP, fQ, fR, fS, fT, b1, fU, fV int32
	var ah, fW, aT, aU, aV, fX, b2, b3, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, ai, f7, f8, f9, ga, gb, b4, b5, b6, b7, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, gc, a4, b8, b9, ca, cb, cc, cd, ce, gd, cf, ge, gf int32
	var r, s, t, u, v, w, x, y, z, gg, gh, gi, gj, gk, gl, l int32
	var gm, gn, gp int32
	var gq, gr float64
	var gs int64
	_ = fY
	o = 0
	cg = m.G1
	if cg == 2 {
		goto k
	}
	p = l0
	f = l1
	a5 = l2
	a6 = o
	aj = o
	L = o
	i = o
	j = o
	k = o
l:
	cu = m.G1
	if cu == 2 {
		goto m
	}
	n = o
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	c = a5
	N = a6
p:
	cD = m.G1
	if cD == 0 {
		goto q
	}
	d = N
	D = aj
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	O = p
	e = D
	g = L
t:
	cJ = m.G1
	ba = 0
	if base.B2i32(cJ == ba)|base.B2i32(n == ba) != 0 {
		goto u
	}
	R = O
v:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	ax = R
x:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	X = ax
z:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	bI = X
B:
	eX = m.G1
	if eX == 0 {
		goto C
	}
	bJ = bI
	bK = f
	G = i
	H = j
	I = k
D:
	aH = bJ
	B = bK
	bL = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = m.G1
	if eY == 0 {
		goto F
	}
	q = aH
	aI = bL
G:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 4) != 0 {
		goto H
	}
	af = aI
I:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(n == 5) != 0 {
		goto J
	}
K:
	gb = m.G1
	if gb == 0 {
		goto L
	}
	b6 = B
	b7 = af
M:
	aW = q
	aX = b6
	aY = b7
	aZ = e
	a0 = g
	a1 = G
	a2 = H
	a3 = I
b:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	a4 = aW
	b8 = aX
	b9 = aY
	ca = aZ
	cb = a0
	cc = a1
	cd = a2
	ce = a3
O:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(n == 6) != 0 {
		goto P
	}
Q:
	gf = m.G1
	if gf == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = cl
	f = ct
	a5 = cm
	a6 = cn
	aj = co
	L = cp
	i = cq
	j = cr
	k = cs
	goto l
a:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = z
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = y
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 36
	m.StepsLeft = b
	return 0
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	n = cA
	goto n
o:
	cC = m.G0
	a7 = cC + -64
	m.G0 = a7
	c = a7
	N = base.B2i32(2 <= uint32(p))
	goto p
q:
	if N != 0 {
		a4 = p
		b8 = f
		b9 = N
		ca = aj
		cb = L
		cc = i
		cd = j
		ce = k
		goto O
	}
	cE = *(*int32)(unsafe.Add(a, _consts[13]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cE+552)))
	cF = *(*int32)(unsafe.Add(a, uint32(a8+472)))
	d = a8
	D = base.B2i32(cF == 0)
	goto r
s:
	if D != 0 {
		aW = p
		aX = f
		aY = d
		aZ = D
		a0 = L
		a1 = i
		a2 = j
		a3 = k
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+488)))
	if ak == 0 {
		aW = p
		aX = f
		aY = d
		aZ = D
		a0 = ak
		a1 = i
		a2 = j
		a3 = k
		goto b
	}
	if p != 0 {
		goto S
	}
	a9 = 18595076
T:
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+536)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cI
	O = c + 48
	e = cH
	g = ak
	goto t
S:
	a9 = f
	goto T
u:
	P = 0
	cK = m.G1
	if cK == 2 {
		goto U
	}
	al = 16953630
	Q = O
	bb = P
	am = P
	bc = P
V:
	cU = m.G1
	if cU == 2 {
		goto W
	}
	an = P
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
	ap = bb
	aq = bc
Z:
	c2 = m.G1
	be = 0
	if base.B2i32(c2 == be)|base.B2i32(an == be) != 0 {
		goto aa
	}
	A = ap
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	ar = am
ad:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(an == 1) != 0 {
		goto ae
	}
af:
	da = m.G1
	if da == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dk = m.G1
	if dk == 1 {
		r = O
		s = f
		t = d
		u = e
		v = g
		w = i
		x = j
		y = k
		z = 0
		goto a
	}
	R = bl
	goto v
U:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	al = cP
	Q = cT
	bb = cQ
	am = cR
	bc = cS
	goto V
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bk
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aq
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bl = 0
	goto c
W:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	an = c0
	goto X
Y:
	bd = m.G0
	ao = bd - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Q
	ap = bd
	aq = ao
	goto Z
aa:
	m.StepsLeft = b - 1
	c3 = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bi = ap
		bj = am
		bk = 0
		goto d
	}
	A = c3
	goto ab
ac:
	bf = A + 12
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if c6&32 != 0 {
		goto ah
	}
	bg = bf
ai:
	ar = bg
	goto ad
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = c7
	goto ai
ae:
	m.StepsLeft = b - 1
	Fn5161(m, A, ar, al, Q)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c9 = m.G1
	if c9 == bh {
		bi = A
		bj = ar
		bk = bh
		goto d
	}
	goto af
ag:
	m.G0 = aq + 16
	bl = A
	goto c
w:
	as = 0
	dm = m.G1
	if dm == 2 {
		goto aj
	}
	at = e
	au = R
	bm = as
	bn = as
ak:
	dv = m.G1
	if dv == 2 {
		goto al
	}
	bo = as
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	U = au
	av = bm
	aw = bn
ao:
	dF = m.G1
	bp = 0
	if base.B2i32(dF == bp)|base.B2i32(bo == bp) != 0 {
		goto ap
	}
	br = U
aq:
	dI = m.G1
	if dI == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = 1
	dS = m.G1
	if dS == bt {
		r = R
		s = f
		t = d
		u = e
		v = g
		w = i
		x = j
		y = k
		z = bt
		goto a
	}
	ax = bs
	goto x
aj:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	ds = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(S)+8))
	du = *(*int32)(unsafe.Add(a, uint32(S)+12))
	at = dr
	au = ds
	bm = du
	bn = dt
	goto ak
as:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = at
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = av
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	bs = 0
	goto e
al:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bo = dB
	goto am
an:
	dD = m.G0
	T = dD - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = au
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	U = dE
	av = T + 12
	aw = T
	goto ao
ap:
	bq = 1
	m.StepsLeft = b - 1
	dG = Fn6250(m, at, U, bq, av)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bq {
		goto as
	}
	br = dG
	goto aq
ar:
	m.G0 = aw + 16
	bs = br
	goto e
y:
	bu = 0
	dU = m.G1
	if dU == 2 {
		goto at
	}
	W = 16954980
	az = 120
	bv = bu
au:
	d2 = m.G1
	if d2 == 2 {
		goto av
	}
	bw = bu
aw:
	d9 = m.G1
	if d9 == 0 {
		goto ax
	}
	aA = bv
ay:
	eb = m.G1
	bx = 0
	if base.B2i32(eb == bx)|base.B2i32(bw == bx) != 0 {
		goto az
	}
	bz = W
aA:
	ee = m.G1
	if ee == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		r = ax
		s = f
		t = d
		u = e
		v = g
		w = i
		x = j
		y = k
		z = 2
		goto a
	}
	X = bA
	goto z
at:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	W = dZ
	az = d0
	bv = d1
	goto au
aC:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = by
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bA = 0
	goto f
av:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bw = d8
	goto aw
ax:
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = ea
	goto ay
az:
	by = 0
	m.StepsLeft = b - 1
	ec = Fn5245(m, aA, W, az, by)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aC
	}
	bz = ec
	goto aA
aB:
	bA = bz
	goto f
A:
	aC = 0
	eq = m.G1
	if eq == 2 {
		goto aD
	}
	aD = e
	aE = X
	bB = aC
	bC = aC
aE:
	ez = m.G1
	if ez == 2 {
		goto aF
	}
	bD = aC
aG:
	eG = m.G1
	if eG == 0 {
		goto aH
	}
	aa = aE
	aF = bB
	aG = bC
aI:
	eJ = m.G1
	bE = 0
	if base.B2i32(eJ == bE)|base.B2i32(bD == bE) != 0 {
		goto aJ
	}
	bG = aa
aK:
	eM = m.G1
	if eM == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eW = m.G1
	if eW == 1 {
		r = X
		s = f
		t = d
		u = e
		v = g
		w = i
		x = j
		y = k
		z = 3
		goto a
	}
	bI = bH
	goto B
aD:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	ew = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aD = ev
	aE = ew
	bB = ey
	bC = ex
	goto aE
aM:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aF
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bH = 0
	goto g
aF:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bD = eF
	goto aG
aH:
	eH = m.G0
	Z = eH - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	eI = *(*int32)(unsafe.Add(a, _consts[64]))
	aa = eI
	aF = Z + 12
	aG = Z
	goto aI
aJ:
	bF = 1
	m.StepsLeft = b - 1
	eK = Fn6250(m, aD, aa, bF, aF)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bF {
		goto aM
	}
	bG = eK
	goto aK
aL:
	m.G0 = aG + 16
	bH = bG
	goto g
C:
	bJ = 0
	bK = 32
	G = d + 480
	H = c + 24
	I = c + 16
	goto D
F:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = eZ + B
	gq = *(*float64)(unsafe.Add(a, uint32(ac-16)))
	gr = *(*float64)(unsafe.Add(a, uint32(ac-24)))
	gs = *(*int64)(unsafe.Add(a, uint32(ac-4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e0
	*(*int64)(unsafe.Add(a, uint32(I))) = gs
	bM = c + 32
	*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_mul(gr, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = gq
	bN = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	q = bN
	aI = bM
	goto G
H:
	ad = 0
	e2 = m.G1
	if e2 == 2 {
		goto aN
	}
	aJ = 16947926
	ae = c
	bO = ad
	aK = ad
	bP = ad
aO:
	fc = m.G1
	if fc == 2 {
		goto aP
	}
	aL = ad
aQ:
	fj = m.G1
	if fj == 0 {
		goto aR
	}
	aN = bO
	aO = bP
aS:
	fk = m.G1
	bR = 0
	if base.B2i32(fk == bR)|base.B2i32(aL == bR) != 0 {
		goto aT
	}
	C = aN
aU:
	fn = m.G1
	if fn == 0 {
		goto aV
	}
	aP = aK
aW:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aL == 1) != 0 {
		goto aX
	}
aY:
	fs = m.G1
	if fs == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fC = m.G1
	if fC == 1 {
		r = q
		s = B
		t = aI
		u = e
		v = g
		w = G
		x = H
		y = I
		z = 4
		goto a
	}
	af = bY
	goto I
aN:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	e8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aJ = e7
	ae = fb
	bO = e8
	aK = e9
	bP = fa
	goto aO
i:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bX
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aO
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	bY = 0
	goto h
aP:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aL = fi
	goto aQ
aR:
	bQ = m.G0
	aM = bQ - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ae
	aN = bQ
	aO = aM
	goto aS
aT:
	m.StepsLeft = b - 1
	fl = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bV = aN
		bW = aK
		bX = 0
		goto i
	}
	C = fl
	goto aU
aV:
	bS = C + 12
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if fo&32 != 0 {
		goto a0
	}
	bT = bS
a1:
	aP = bT
	goto aW
a0:
	fp = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = fp
	goto a1
aX:
	m.StepsLeft = b - 1
	Fn5161(m, C, aP, aJ, ae)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fr = m.G1
	if fr == bU {
		bV = C
		bW = aP
		bX = bU
		goto i
	}
	goto aY
aZ:
	m.G0 = aO + 16
	bY = C
	goto h
J:
	aQ = 0
	fE = m.G1
	if fE == 2 {
		goto a2
	}
	aR = e
	aS = af
	bZ = aQ
	b0 = aQ
a3:
	fN = m.G1
	if fN == 2 {
		goto a4
	}
	b1 = aQ
a5:
	fU = m.G1
	if fU == 0 {
		goto a6
	}
	aT = aS
	aU = bZ
	aV = b0
a7:
	fX = m.G1
	b2 = 0
	if base.B2i32(fX == b2)|base.B2i32(b1 == b2) != 0 {
		goto a8
	}
a9:
	f0 = m.G1
	if f0 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ga = m.G1
	if ga == 1 {
		r = q
		s = B
		t = af
		u = e
		v = g
		w = G
		x = H
		y = I
		z = 5
		goto a
	}
	goto K
a2:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aR = fJ
	aS = fK
	bZ = fM
	b0 = fL
	goto a3
bb:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aU
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 16
	goto j
a4:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b1 = fT
	goto a5
a6:
	fV = m.G0
	ah = fV - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aS
	fW = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = fW
	aU = ah + 12
	aV = ah
	goto a7
a8:
	b3 = 1
	m.StepsLeft = b - 1
	fY = Fn6250(m, aR, aT, b3, aU)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == b3 {
		goto bb
	}
	goto a9
ba:
	m.G0 = aV + 16
	goto j
L:
	b4 = B + 40
	b5 = base.B2i32(q != g)
	if q != g {
		aH = q
		B = b4
		bL = b5
		goto E
	}
	b6 = b4
	b7 = b5
	goto M
N:
	m.G0 = c - -64
	m.StepsLeft = b
	return 2
P:
	cf = 1
	m.StepsLeft = b - 1
	Fn6149(m, a4, 0, cf)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cf {
		r = a4
		s = b8
		t = b9
		u = ca
		v = cb
		w = cc
		x = cd
		y = ce
		z = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a5, a6, a7, a8, a9, c, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, g, e, h, as, j, w, x, k, l, n, bk, bl, bm, bn, bo int32
	var bp, bq, t, br, bs, y, bt, bu, z, bv, at, bw, bx, u, by, au int32
	var A, B, bz, C, bA, bB, av, bC, Z, bD, i, bE, aw, D, v, bF int32
	var bG, ax, ay, o, p, q, r, s, az, aA, bH, aB, bI, E, F, bJ int32
	var bK, G, bL, bM, bN, bO, bP, bQ, aC, bR, bS, H, aa, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, aD, b1, b2, aE, b3, b4, b5, b6, b7, b8, b9 int32
	var aF, ca, cb, cc, aG, cd, I, ce, aH, J, cf, aI, K, aJ, ab, ac int32
	var ad, cg, L, ae, af, ag, ch, aK, aL, ah, ai, aj, ak, al, am, an int32
	var ci, aM, aN, aO, N, aP, aQ, ao, aR, aS, cj, ck, cl, ap, aT, aU int32
	var aV, aq, O, aW, aX, aY, aZ, a0, a1, a2, cm, ar, cn, co, cp, a3 int32
	var a4, cq, P, Q, R, S, T, U, V, W, X, Y, cr, cs, ct, cu int32
	var cv, cw, d, cx, cy, cz int32
	f = 0
	a5 = m.G1
	if a5 == 2 {
		goto d
	}
	g = l0
	e = l1
	h = l2
	as = f
	j = f
	w = f
	x = f
	k = f
	l = f
	n = f
e:
	bk = m.G1
	if bk == 2 {
		goto f
	}
	t = f
g:
	br = m.G1
	if br == 0 {
		goto h
	}
	y = as
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	z = y
k:
	bv = m.G1
	at = 0
	if base.B2i32(bv == at)|base.B2i32(t == at) != 0 {
		goto l
	}
	u = x
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	A = z
	B = w
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	C = g
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	Z = C
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	i = Z
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	D = A
	v = B
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	ax = e
	ay = D
	o = u
	p = l
	q = n
y:
	r = ax
	s = ay
	az = j
	aA = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto A
	}
	E = az
	F = aA
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	G = E
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(t == 2) != 0 {
		goto E
	}
	I = G
F:
	ce = m.G1
	if I != 0 {
		goto G
	}
	aH = 1
H:
	if aH == 0 {
		L = r
		ae = s
		af = I
		ag = F
		goto I
	}
	J = I
J:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	ab = r
	ac = s
	ad = F
L:
	cg = m.G1
	if cg == 0 {
		ah = ab
		ai = ac
		aj = J
		ak = o
		al = ad
		am = p
		an = q
		goto b
	}
	L = ab
	ae = ac
	af = J
	ag = ad
I:
	ch = m.G1
	if ch == 0 {
		goto M
	}
	aL = L
N:
	ah = aL
	ai = ae
	aj = af
	ak = o
	al = ag
	am = p
	an = q
b:
	ci = m.G1
	if ci == 0 {
		goto O
	}
	aO = ah
	N = ai
	aP = aj
	aQ = ak
	ao = al
	aR = am
	aS = an
P:
	cj = m.G1
	if cj == 0 {
		goto Q
	}
	aq = i
	O = aO
	aW = N
	aX = aP
	aY = v
	aZ = aQ
	a0 = ao
	a1 = aR
	a2 = aS
R:
	cm = m.G1
	if cm != 0 {
		goto S
	}
	ar = aq + 12
T:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(t == 3) != 0 {
		goto U
	}
	a3 = O
V:
	a4 = a3
W:
	cq = m.G1
	if cq == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ba
	e = bj
	h = bb
	as = bc
	j = bd
	w = be
	x = bf
	k = bg
	l = bh
	n = bi
	goto e
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Y
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 40
	m.StepsLeft = b
	return 0
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	t = bq
	goto g
h:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	y = bs & 128
	goto i
j:
	if y != 0 {
		aq = g
		O = e
		aW = y
		aX = j
		aY = w
		aZ = x
		a0 = k
		a1 = l
		a2 = n
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	z = bu
	goto k
l:
	m.StepsLeft = b - 1
	bw = Fn2838(m, z, 1888)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		P = g
		Q = e
		R = z
		S = j
		T = w
		U = x
		V = k
		W = l
		X = n
		Y = 0
		goto a
	}
	u = bw
	goto m
n:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	A = au
	B = base.B2i32(au&32768 == 0)
	goto o
p:
	if B != 0 {
		i = g
		goto u
	}
	C = g + 12
	goto q
r:
	m.StepsLeft = b - 1
	bB = Fn5192(m, C, e, h)
	a = m.M
	b = m.StepsLeft
	av = 1
	bC = m.G1
	if bC == av {
		P = C
		Q = e
		R = A
		S = j
		T = B
		U = u
		V = k
		W = l
		X = n
		Y = av
		goto a
	}
	Z = bB
	goto s
t:
	m.StepsLeft = b
	return Z
v:
	aw = int32(uint32(A)>>20) & 15
	D = base.B2i32(aw == 0)
	v = aw
	goto w
x:
	if D != 0 {
		ah = e
		ai = D
		aj = j
		ak = u
		al = k
		am = l
		an = n
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = 0
	ay = i + 20
	o = u & 255
	p = bG
	q = i + 12
	goto y
A:
	aB = r + q
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	E = base.B2i32(o != bI)
	F = aB
	goto B
C:
	if E != 0 {
		J = E
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s-4)))
	G = bK
	goto D
E:
	bM = m.G1
	if bM == 2 {
		goto Y
	}
	H = p
	aa = G
Z:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	aD = 0
ab:
	if base.B2i32(bT == 0)|base.B2i32(aD == 0) != 0 {
		goto ac
	}
	aE = H
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		P = i
		Q = r
		R = s
		S = G
		T = v
		U = o
		V = F
		W = p
		X = q
		Y = 2
		goto a
	}
	I = aG
	goto F
Y:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aC)))
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	H = bR
	aa = bS
	goto Z
af:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aG = 0
	goto c
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aD = b0
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn2834(m, H, aa)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto af
	}
	aE = b1
	goto ad
ae:
	aG = base.B2i32(aE == 0)
	goto c
G:
	aH = ce
	goto H
K:
	aI = s + 8
	K = r + 1
	aJ = base.B2i32(v != K)
	if v != K {
		r = K
		s = aI
		az = J
		aA = aJ
		goto z
	}
	ab = K
	ac = aI
	ad = aJ
	goto L
M:
	aK = base.B2i32(L != 4)
	if L != 4 {
		aO = aK
		N = ae
		aP = af
		aQ = o
		ao = ag
		aR = p
		aS = q
		goto P
	}
	aL = aK
	goto N
O:
	aM = 0
	if h == aM {
		a4 = aM
		goto W
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	m.StepsLeft = b
	return aN
Q:
	if h != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(N-4))) = 10
	cl = 255
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cl)
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = 16
	aU = int32(uint32(ap)>>(uint(aT)%32))&15 - 1
	if aU != 0 {
		goto ai
	}
	aV = ap & -16711681
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	m.StepsLeft = b
	return 1
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	goto ah
ai:
	aV = aU<<(uint(aT)%32) | ap&-983041
	goto aj
S:
	ar = aq
	goto T
U:
	m.StepsLeft = b - 1
	co = Fn5192(m, ar, O, h)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		P = ar
		Q = O
		R = aW
		S = aX
		T = aY
		U = aZ
		V = a0
		W = a1
		X = a2
		Y = 3
		goto a
	}
	a3 = co
	goto V
X:
	m.StepsLeft = b
	return a4
}
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bi, bj, bk, bl, bm, y, bn, bo, bp, bq, br, c, d, az, N int32
	var z, bs, bt, bu, bv, bw, bx, by, g, bz, A, bA, B, O, ac, C int32
	var h, k, bB, aA, ad, bC, aB, D, bD, bE, bF, bG, bH, E, bI, bJ int32
	var bK, bL, bM, e, aC, aD, ae, af, bN, bO, bP, bQ, bR, bS, bT, P int32
	var bU, aE, Q, R, bV, aF, bW, aG, bX, bY, f, bZ, S, ag, T, U int32
	var b0, aH, aI, V, W, b1, aJ, b2, b3, aK, b4, aL, ah, b5, b6, aM int32
	var b7, aN, aO, ai, aj, b8, b9, ca, cb, aP, i, cc, ak, al, am, an int32
	var ao, cd, ce, cf, cg, ch, ci, F, cj, ck, cl, cm, ap, cn, X, co int32
	var aQ, aR, aq, cp, cq, aS, cr, j, cs, ct, aT, cu, aU, ar, aV, l int32
	var G, H, cv, cw, cx, cy, cz, aW, n, cA, as, Y, aX, aY, I, aZ int32
	var at, a0, a1, au, a2, Z, a3, a4, J, a5, av, a6, a7, aw, a8, a9 int32
	var ax, cB, cC, cD, ba, bb, bc, bd, cE, o, p, q, r, cF, cG, cH int32
	var be, bf, bg, bh, cI, cJ, ay, cK, cL, cM, s, t, u, v, w, x int32
	var cN, cO, cP, cQ, cR, cS, K, cT, cU, cV int32
	var aa, ab int64
	_ = cC
	L = 0
	bi = m.G1
	if bi == 2 {
		goto j
	}
	c = l0
	d = l1
	az = L
	N = L
	z = L
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	g = L
m:
	bz = m.G1
	if bz != 0 {
		goto n
	}
	A = base.B2i32(c == 0)
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	C = A
	h = N
	k = z
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	ad = C
s:
	bC = m.G1
	aB = 0
	if base.B2i32(bC == aB)|base.B2i32(g == aB) != 0 {
		goto t
	}
u:
	ap = ad
g:
	cn = m.G1
	if cn != 0 {
		goto v
	}
	X = base.B2i32(c == d)
w:
	co = m.G1
	if co == 0 {
		goto x
	}
	aq = X
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	j = d
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	l = aq
	G = h
	H = k
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	aW = G
I:
	n = aW
h:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	ax = l
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	ba = j
	bb = ax
	bc = n
	bd = H
N:
	cE = m.G1
	if cE == 0 {
		goto O
	}
	o = ba
	p = bb
	q = bc
	r = bd
c:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	cH = m.G1
	if cH == 0 {
		goto R
	}
	be = o
	bf = p
	bg = q
	bh = r
S:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	ay = c
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	cM = m.G1
	if cM == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bn
	d = br
	az = bo
	N = bp
	z = bq
	goto k
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = w
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	A = az
	goto o
p:
	if A != 0 {
		o = d
		p = A
		q = N
		r = z
		goto c
	}
	if c&3 != 0 {
		o = d
		p = A
		q = N
		r = z
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	O = B & 31
	if O == 27 {
		o = d
		p = B
		q = O
		r = z
		goto c
	}
	ac = B & 2048
	if ac != 0 {
		o = d
		p = B
		q = O
		r = ac
		goto c
	}
	C = B
	h = base.B2i32(O != 5)
	k = ac
	goto q
r:
	if h != 0 {
		ap = C
		goto g
	}
	aA = base.B2i32(C&49152 == 0)
	if C&49152 == 0 {
		ap = aA
		goto g
	}
	ad = aA
	goto s
t:
	D = 0
	bD = m.G1
	if bD == 2 {
		goto Y
	}
	e = c
	aC = D
	aD = D
	ae = D
	af = D
Z:
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	P = D
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	Q = aC
	R = aD
ad:
	bV = m.G1
	if R != 0 {
		goto ae
	}
	aF = 1
af:
	if aF == 0 {
		i = Q
		goto b
	}
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(P == aG) != 0 {
		goto ag
	}
ah:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	S = Q
	ag = R
	T = ae
	U = af
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
	V = S
	W = ag
al:
	b1 = m.G1
	if W != 0 {
		goto am
	}
	aJ = 1
an:
	if aJ != 0 {
		goto ao
	}
	ah = V
ap:
	b5 = m.G1
	if b5 == 0 {
		goto aq
	}
	aN = ah
	aO = W
ar:
	ai = aN
	aj = aO
as:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(P == 2) != 0 {
		goto at
	}
au:
	ca = m.G1
	if ca == 0 {
		goto av
	}
	aP = ai
aw:
	i = aP
b:
	cc = m.G1
	if cc == 0 {
		goto ax
	}
i:
	cm = m.G1
	if cm == 1 {
		s = c
		t = d
		u = ad
		v = h
		w = k
		x = 0
		goto a
	}
	goto u
Y:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = bI
	aC = bM
	aD = bJ
	ae = bL
	af = bK
	goto Z
d:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ao
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = am
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	goto i
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	P = bT
	goto ab
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aE
	R = base.B2i32(aE&1074321408 == 0)
	goto ad
ae:
	aF = bV
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ak = Q
		al = R
		am = ae
		an = af
		ao = 0
		goto d
	}
	goto ah
ai:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&8192 == 0 {
		i = f
		goto b
	}
	if f&1073745920 == 0 {
		i = f
		goto b
	}
	if e == 0 {
		i = f
		goto b
	}
	if e&3 != 0 {
		i = f
		goto b
	}
	if f&31 == 27 {
		i = f
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	S = f
	ag = 1
	T = base.B2i32(uint32(f&532676608) < 12582912)
	U = bZ
	goto aj
ak:
	if T != 0 {
		ai = S
		aj = ag
		goto as
	}
	aH = 127
	aI = int32(uint32(S)>>22) & aH
	V = aI
	W = base.B2i32(aI != aH)
	goto al
am:
	aJ = b1
	goto an
ao:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(P == 1) != 0 {
		goto ay
	}
	aL = V
az:
	ah = aL
	goto ap
ay:
	m.StepsLeft = b - 1
	b3 = Fn1944(m, e)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b4 = m.G1
	if b4 == aK {
		ak = V
		al = W
		am = T
		an = U
		ao = aK
		goto d
	}
	aL = b3
	goto az
aq:
	m.StepsLeft = b - 1
	b6 = Fn1951(m, ah)
	a = m.M
	b = m.StepsLeft
	aM = b6 + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = b7
	goto ar
at:
	m.StepsLeft = b - 1
	Fn5213(m, e, U, 0, aj)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		ak = ai
		al = aj
		am = T
		an = U
		ao = 2
		goto d
	}
	goto au
av:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = cb
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -3145729
	goto i
v:
	X = ap
	goto w
x:
	if X != 0 {
		ba = d
		bb = X
		bc = h
		bd = k
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(33554432 <= uint32(aQ))
	if 33554432 <= uint32(aQ) {
		be = d
		bf = aR
		bg = h
		bh = k
		goto S
	}
	aq = aR
	goto y
z:
	m.StepsLeft = b - 1
	cq = Fn4071(m, d, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cr = m.G1
	if cr == aS {
		s = c
		t = d
		u = aq
		v = h
		w = k
		x = aS
		goto a
	}
	j = cq
	goto A
B:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = ct & -16385
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+aU)))
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = ar
	aV = cu&16384 | aT
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	l = ar
	G = aV
	H = base.B2i32(ar == 0)
	goto C
D:
	if H != 0 {
		n = G
		goto h
	}
	if l&3 != 0 {
		n = G
		goto h
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn2721(m, c, l)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		s = c
		t = j
		u = l
		v = G
		w = H
		x = 2
		goto a
	}
	goto G
H:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = cz
	goto I
J:
	if n&32768 == 0 {
		goto aA
	}
	as = c + 28
	Y = *(*int32)(unsafe.Add(a, uint32(as)))
	if Y == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if aX != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn7301(m, Y)
	a = m.M
	b = m.StepsLeft
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if Z == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a3 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn7301(m, Z)
	a = m.M
	b = m.StepsLeft
f:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c+36))) = ab
	*(*int64)(unsafe.Add(a, uint32(as))) = ab
	*(*int64)(unsafe.Add(a, uint32(c+20))) = ab
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ab
	a9 = as
aD:
	ax = a9
	goto K
aA:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = n & -16744449
	*(*int64)(unsafe.Add(a, uint32(c+20))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+28))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+36))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	a9 = l
	goto aD
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+552)))
	m.StepsLeft = b - 1
	I = Fn7305(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, Y)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto e
	}
	aZ = aY + 4
	at = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(at) < uint32(I) {
		goto aE
	}
	a0 = I
aF:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = at - a0
	a1 = aY + 632
	au = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(au) < uint32(I) {
		goto aG
	}
	a2 = I
aH:
	*(*int32)(unsafe.Add(a, uint32(a1))) = au - a2
	goto e
aE:
	a0 = at
	goto aF
aG:
	a2 = au
	goto aH
aC:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+552)))
	m.StepsLeft = b - 1
	J = Fn7305(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, Z)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto f
	}
	a5 = a4 + 4
	av = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(av) < uint32(J) {
		goto aI
	}
	a6 = J
aJ:
	*(*int32)(unsafe.Add(a, uint32(a5))) = av - a6
	a7 = a4 + 632
	aw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(aw) < uint32(J) {
		goto aK
	}
	a8 = J
aL:
	*(*int32)(unsafe.Add(a, uint32(a7))) = aw - a8
	goto f
aI:
	a6 = av
	goto aJ
aK:
	a8 = aw
	goto aL
L:
	m.StepsLeft = b - 1
	cC = Fn2857(m, c, j)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		s = c
		t = j
		u = ax
		v = n
		w = H
		x = 3
		goto a
	}
	goto M
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		s = c
		t = o
		u = p
		v = q
		w = r
		x = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = cJ
	goto U
V:
	m.StepsLeft = b - 1
	Fn2311(m, ay, 16823706, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		s = ay
		t = be
		u = bf
		v = bg
		w = bh
		x = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var X, y, E, aL, av, aM, F, G, H, bI, bJ, bK, bL, bM, bN, bO int32
	var k, bP, aN, aO, f, aw, bQ, aP, aQ, bR, bS, c, bT, I, bU, aR int32
	var bV, bW, aS, bX, Y, bY, bZ, b0, aT, z, aU, aV, A, aW, aX, g int32
	var n, b1, Z, b2, b3, b4, aY, aZ, b5, aa, ab, b6, ax, b7, b8, b9 int32
	var ca, cb, a0, cc, cd, ac, a1, ce, cf, cg, ch, ci, cj, ck, a2, cl int32
	var a3, o, a4, cm, cn, co, a5, cp, cq, ay, cr, a6, cs, ct, cu, cv int32
	var cw, cx, cy, a7, cz, cA, cB, a8, cC, a9, cD, cE, ad, cF, ae, cG int32
	var cH, cI, cJ, cK, J, cL, cM, cN, cO, cP, d, B, az, ba, aA, cQ int32
	var cR, cS, cT, cU, cV, cW, K, cX, cY, bb, l, cZ, bc, c0, c1, C int32
	var c2, c3, L, c4, c5, bd, c6, c7, be, c8, aB, aC, c9, da, bf, db int32
	var aD, dc, aE, N, dd, de, df, af, ag, dg, dh, di, bg, aF, bh, dj int32
	var dk, aG, dl, dm, dn, ah, ai, aj, ak, al, do, dp, dq, dr, ds, dt int32
	var O, du, dv, dw, bi, dx, h, dy, bj, dz, bk, dA, aH, bl, am, aI int32
	var dB, an, dC, dD, dE, dF, dG, ao, dH, dI, dJ, dK, P, bm, bn, Q int32
	var dL, dM, dN, dO, dP, dQ, dR, D, dS, dT, bo, dU, ap, R, dV, aq int32
	var dW, bp, dX, aJ, dY, dZ, bq, d0, p, d1, d2, S, d3, d4, d5, ar int32
	var d6, d7, d8, as, d9, ea, eb, br, ec, ed, T, U, V, W, ee, ef int32
	var eg, eh, ei, ej, at, ek, el, em, bs, en, aK, eo, ep, au, bt, eq int32
	var er, es, et, q, r, s, t, u, v, w, x, eu, ev, ew, ex, ey int32
	var ez, i, eA, eB, eC int32
	_ = ea
	j = 0
	bu = m.G1
	if bu == 2 {
		goto l
	}
	X = l0
	y = l1
	E = j
	aL = j
	av = j
	aM = j
	F = j
	G = j
	H = j
m:
	bI = m.G1
	if bI == 2 {
		goto n
	}
	k = j
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	f = aL
	aw = aM
q:
	bQ = m.G1
	aP = 0
	if base.B2i32(bQ == aP)|base.B2i32(k == aP) != 0 {
		goto r
	}
	c = av
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	I = aw
u:
	bU = m.G1
	if I != 0 {
		goto v
	}
	aR = 1
w:
	if aR == 0 {
		goto e
	}
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	Y = y
y:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	z = I
	aU = F
	aV = G
	A = H
C:
	aW = Y
	aX = E
	g = aU
	n = aV
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	aa = aW
	ab = aX
F:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	a9 = aa
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	ad = a9
J:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	h = ad
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	aI = ab
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(k == 5) != 0 {
		goto O
	}
	aK = aI
P:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto Q
	}
	au = base.B2i32(aK == 2)
R:
	if au != 0 {
		goto S
	}
	bt = 1
T:
	if bt != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
e:
	et = m.G1
	if et == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = bz
	y = bH
	E = bA
	aL = bB
	av = bC
	aM = bD
	F = bE
	G = bF
	H = bG
	goto m
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = x
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 36
	m.StepsLeft = b
	return 0
n:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bO
	goto o
p:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	f = aO
	aw = aN
	goto q
r:
	aQ = 1
	m.StepsLeft = b - 1
	bR = Fn2911(m, aQ)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aQ {
		q = y
		r = E
		s = av
		t = aw
		u = F
		v = G
		w = H
		x = 0
		goto a
	}
	c = bR
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	I = base.B2i32(X == y)
	goto u
v:
	aR = bU
	goto w
x:
	m.StepsLeft = b - 1
	bW = Fn4071(m, y, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		q = y
		r = E
		s = c
		t = I
		u = F
		v = G
		w = H
		x = aS
		goto a
	}
	Y = bW
	goto y
z:
	m.StepsLeft = b - 1
	Fn2848(m, Y, 2045, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		q = Y
		r = E
		s = c
		t = I
		u = F
		v = G
		w = H
		x = 2
		goto a
	}
	goto A
B:
	aT = 0
	z = c + 8
	aU = aT
	aV = aT
	A = c + 16
	goto C
E:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		goto Y
	}
	b4 = base.B2i32(uint32(g) < uint32(int32(uint32(Z)>>15)&127))
	if uint32(g) < uint32(int32(uint32(Z)>>15)&127) {
		aY = z
		aZ = b4
		goto f
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 8
	goto e
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(aY+n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b5
	aa = f + 12
	ab = aZ
	goto F
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b2 <= g {
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = b3
	aZ = Z
	goto f
G:
	ax = 0
	b7 = m.G1
	if b7 == 2 {
		goto aa
	}
	ac = aa
	a1 = ax
ab:
	ce = m.G1
	if ce == 2 {
		goto ac
	}
	a2 = ax
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	o = a1
	a4 = ax
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
ah:
	co = m.G1
	a5 = 0
	if base.B2i32(co == a5)|base.B2i32(a2 == a5) != 0 {
		goto ai
	}
	ay = o
aj:
	cr = m.G1
	if cr == 0 {
		goto ak
	}
al:
	a6 = ay
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cC = m.G1
	if cC == 1 {
		q = aa
		r = ab
		s = c
		t = z
		u = g
		v = n
		w = A
		x = 3
		goto a
	}
	a9 = a8
	goto H
aa:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ac = cc
	a1 = cd
	goto ab
ao:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ac
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = o
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	a8 = 0
	goto g
ac:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a2 = ck
	goto ad
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = a3
	a4 = base.B2i32(a3 == 0)
	goto af
ag:
	if a4 != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if cn&31 == 5 {
		a6 = o
		goto am
	}
h:
	goto ah
ai:
	m.StepsLeft = b - 1
	cp = Fn4071(m, o, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	ay = cp
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay
	goto al
an:
	a8 = a6
	goto g
I:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = cE
	goto J
K:
	ae = 0
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	d = ad
	B = 16852755
	az = ae
	ba = ae
	aA = ae
aq:
	cQ = m.G1
	if cQ == 2 {
		goto ar
	}
	K = ae
as:
	cX = m.G1
	if cX == 0 {
		goto at
	}
	l = ba
au:
	cZ = m.G1
	bc = 0
	if base.B2i32(cZ == bc)|base.B2i32(K == bc) != 0 {
		goto av
	}
	C = az
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	L = aA
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	aC = C
aA:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(K == 1) != 0 {
		goto aB
	}
	aD = d
aC:
	dc = m.G1
	if dc == 0 {
		goto aD
	}
	aE = aD
	N = aC
i:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	af = aE
	ag = B
aF:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(K == 2) != 0 {
		goto aG
	}
aH:
	di = m.G1
	if di == 0 {
		goto aI
	}
	bg = af
	aF = ag
	bh = N
aJ:
	dj = m.G1
	if dj == 0 {
		goto aK
	}
	aG = bg
aL:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(K == 3) != 0 {
		goto aM
	}
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dx = m.G1
	if dx == 1 {
		q = ad
		r = ab
		s = c
		t = z
		u = g
		v = n
		w = A
		x = 4
		goto a
	}
	h = bi
	goto L
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = cL
	B = cP
	az = cM
	ba = cN
	aA = cO
	goto aq
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = al
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ah
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ak
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
	bi = 0
	goto j
ar:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	K = cW
	goto as
at:
	cY = m.G0
	bb = cY - 32
	m.G0 = bb
	l = bb
	goto au
av:
	m.StepsLeft = b - 1
	c0 = Fn1946(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ah = d
		ai = B
		aj = az
		ak = aA
		al = 0
		goto c
	}
	C = c0
	goto aw
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	L = base.B2i32(c3 != 1)
	goto ay
az:
	if L != 0 {
		aE = d
		N = C
		goto i
	}
	m.StepsLeft = b - 1
	c5 = Fn1941(m, C)
	a = m.M
	b = m.StepsLeft
	if c5 != 0 {
		aE = d
		N = C
		goto i
	}
	bd = d + 12
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c6&32 != 0 {
		goto aP
	}
	be = bd
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	aB = Fn7283(m, be, 0, c8)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		bg = d
		aF = B
		bh = aB
		goto aJ
	}
	aC = aB
	goto aA
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = c7
	goto aQ
aB:
	m.StepsLeft = b - 1
	da = Fn5300(m, d)
	a = m.M
	b = m.StepsLeft
	bf = 1
	db = m.G1
	if db == bf {
		ah = d
		ai = B
		aj = aC
		ak = L
		al = bf
		goto c
	}
	aD = da
	goto aC
aD:
	m.G0 = l + 32
	bi = aD
	goto j
aE:
	de = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = de
	df = *(*int32)(unsafe.Add(a, _consts[16]))
	af = df
	ag = l + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2311(m, af, 16805654, ag)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		ah = af
		ai = ag
		aj = N
		ak = L
		al = 2
		goto c
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	dk = *(*int32)(unsafe.Add(a, _consts[16]))
	aG = dk
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2311(m, aG, 16844610, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ah = aG
		ai = aF
		aj = bh
		ak = L
		al = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dz = base.B2i32(bj != 84)
	if bj != 84 {
		am = dz
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	dA = base.B2i32(bk != 90)
	if bk != 90 {
		am = dA
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if aH != 0 {
		am = aH
		goto d
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bl
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(bl)
	am = aH
d:
	aI = am
	goto N
O:
	an = 0
	dC = m.G1
	if dC == 2 {
		goto aR
	}
	P = h
	bm = an
	bn = an
	Q = an
aS:
	dL = m.G1
	if dL == 2 {
		goto aT
	}
	D = an
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
	ap = bm
	R = bn
aW:
	dV = m.G1
	if dV == 0 {
		goto aX
	}
	aq = ap
aY:
	dW = m.G1
	bp = 0
	if base.B2i32(dW == bp)|base.B2i32(D == bp) != 0 {
		goto aZ
	}
a0:
	aJ = aq
a1:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(D == 1) != 0 {
		goto a2
	}
	p = P
a3:
	d1 = m.G1
	if d1 == 0 {
		goto a4
	}
	S = aJ
a5:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(D == 2) != 0 {
		goto a6
	}
	ar = Q
a7:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(D == 3) != 0 {
		goto a8
	}
	as = p
a9:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(D == 4) != 0 {
		goto ba
	}
bb:
	br = as
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	en = m.G1
	if en == 1 {
		q = h
		r = aI
		s = c
		t = z
		u = g
		v = n
		w = A
		x = 5
		goto a
	}
	aK = bs
	goto P
aR:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	dI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = dH
	bm = dI
	bn = dJ
	Q = dK
	goto aS
b:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = W
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(at))) = T
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = V
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bs = 0
	goto k
aT:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	D = dR
	goto aU
aV:
	dT = m.G0
	bo = dT - 16
	m.G0 = bo
	dU = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = dU
	R = bo
	goto aW
aX:
	if ap != 0 {
		aJ = ap
		goto a1
	}
	aq = R + 12
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6585(m, aq)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		T = P
		U = aq
		V = Q
		W = 0
		goto b
	}
	goto a0
a2:
	m.StepsLeft = b - 1
	dZ = Fn7185(m, P)
	a = m.M
	b = m.StepsLeft
	bq = 1
	d0 = m.G1
	if d0 == bq {
		T = P
		U = aJ
		V = Q
		W = bq
		goto b
	}
	p = dZ
	goto a3
a4:
	if p != 0 {
		m.StepsLeft = b - 1
		d2 = Fn7293(m, p)
		a = m.M
		b = m.StepsLeft
		S = d2
		goto a5
	}
	br = 2
	goto bc
a6:
	m.StepsLeft = b - 1
	d4 = Fn1988(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		T = p
		U = S
		V = Q
		W = 2
		goto b
	}
	ar = d4
	goto a7
a8:
	m.StepsLeft = b - 1
	d7 = Fn5260(m, p, S, ar)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		T = p
		U = S
		V = ar
		W = 3
		goto b
	}
	as = d7
	goto a9
ba:
	m.StepsLeft = b - 1
	ea = Fn4038(m, as)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		T = as
		U = S
		V = ar
		W = 4
		goto b
	}
	goto bb
bd:
	ed = *(*int32)(unsafe.Add(a, _consts[35]))
	if ed == 0 {
		goto be
	}
bf:
	m.G0 = R + 16
	bs = br
	goto k
be:
	m.StepsLeft = b - 1
	Fn6588(m, R+12)
	a = m.M
	b = m.StepsLeft
	goto bf
Q:
	au = aK
	goto R
S:
	bt = eo
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(k == 6) != 0 {
		goto bg
	}
bh:
	goto V
bg:
	m.StepsLeft = b - 1
	Fn2909(m, h, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		q = h
		r = au
		s = c
		t = z
		u = g
		v = n
		w = A
		x = 6
		goto a
	}
	goto bh
W:
	aW = h
	aX = au
	g = g + 1
	n = n + 4
	goto D
X:
	m.G0 = f + 16
	m.StepsLeft = b
	return X
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bk, bl, bm, bn, bo, c, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, g, P, p, ay, az, q, aA, aB, r, s, bz, bA, bB, bC, bD int32
	var bE, bF, j, bG, bH, aC, aD, aE, d, t, u, k, bI, bJ, ah, bK int32
	var aF, bL, bM, Q, bN, ai, aG, aH, aI, v, l, w, n, o, aJ, bO int32
	var bP, R, bQ, bR, S, bS, bT, bU, bV, bW, bX, aK, bY, bZ, T, aj int32
	var b0, b1, b2, b3, b4, b5, b6, b7, aL, b8, b9, aM, ca, cb, cc, cd int32
	var ce, cf, cg, aN, ch, ci, cj, aO, aP, ck, U, cl, aQ, aR, cm, aS int32
	var V, aT, ak, aU, aV, cn, x, W, al, co, aW, X, am, Y, Z, aa int32
	var ab, cp, aX, y, ac, cq, cr, cs, ad, ct, cu, aY, aZ, a0, an, ao int32
	var ap, aq, ar, cv, cw, cx, z, h, cy, a1, cz, cA, cB, as, cC, at int32
	var cD, ae, cE, cF, cG, cH, cI, A, cJ, cK, cL, cM, cN, B, C, a2 int32
	var a3, a4, cO, cP, cQ, cR, cS, cT, cU, au, cV, cW, a5, af, ag, D int32
	var cX, a6, cY, a7, cZ, c0, E, c1, av, c2, c3, aw, c4, c5, a8, ax int32
	var c6, a9, ba, bb, c7, bc, bd, be, c8, c9, da, db, dc, dd, F, de int32
	var df, dg, bf, dh, bg, di, bh, dj, i, dk, bi, bj, dl, G, H, I int32
	var J, K, L, N, O, dm, dn, do, dp, dq, dr, e, ds, dt, du int32
	f = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	g = l0
	P = l1
	p = l2
	ay = f
	az = f
	q = f
	aA = f
	aB = f
	r = f
	s = f
h:
	bz = m.G1
	if bz == 2 {
		goto i
	}
	j = f
j:
	bG = m.G1
	if bG == 0 {
		goto k
	}
	d = ay
	t = az
	u = aA
	k = aB
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	ah = t
n:
	bK = m.G1
	aF = 0
	if base.B2i32(bK == aF)|base.B2i32(j == aF) != 0 {
		goto o
	}
	Q = u
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	aH = d
	aI = ah
	v = Q
	l = r
	w = s
r:
	n = aH
	o = aI
	aJ = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto t
	}
	R = aJ
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	S = R
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	U = S
y:
	cl = m.G1
	if U != 0 {
		goto z
	}
	aQ = 1
A:
	if aQ == 0 {
		x = n
		W = o
		al = U
		goto B
	}
	aR = U
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	ak = n
	aU = o
	aV = aR
E:
	cn = m.G1
	if cn == 0 {
		i = ak
		goto a
	}
	x = ak
	W = aU
	al = aV
B:
	co = m.G1
	if co == 0 {
		goto F
	}
	X = x
	am = W
	Y = al
	Z = v
	aa = l
	ab = w
c:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	y = X
	ac = am
H:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	ad = g
J:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	aY = ad
L:
	aZ = aY
	a0 = y
	an = ac
	ao = Y
	ap = Z
	aq = aa
	ar = ab
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	z = aZ
	h = a0
O:
	cy = m.G1
	if z != 0 {
		goto P
	}
	a1 = 1
Q:
	if a1 != 0 {
		goto R
	}
	at = z
S:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	bg = at
U:
	di = m.G1
	if bg|di == 0 {
		i = h
		goto a
	}
V:
	bh = 0
	dj = m.G1
	if dj == bh {
		bj = bh
		goto W
	}
	i = h
a:
	dk = m.G1
	if dk != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	bi = 1
Y:
	bj = bi
W:
	dl = m.G1
	if dl == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 40
	bo = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = bp
	P = by
	p = bq
	ay = br
	az = bs
	q = bt
	aA = bu
	aB = bv
	r = bw
	s = bx
	goto h
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = O
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = N
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 40
	m.StepsLeft = b
	return 0
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	j = bF
	goto j
k:
	bH = m.G0
	aC = bH - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = aD
	t = aE
	u = aE & 32768
	k = aC
	goto l
m:
	if u != 0 {
		X = d
		am = t
		Y = q
		Z = u
		aa = r
		ab = s
		goto c
	}
	bJ = base.B2i32(t&983040 == 0)
	if t&983040 == 0 {
		i = d
		goto a
	}
	ah = bJ
	goto n
o:
	m.StepsLeft = b - 1
	bL = Fn2838(m, g, 1888)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		G = g
		H = d
		I = ah
		J = q
		K = u
		L = r
		N = s
		O = 0
		goto b
	}
	Q = bL
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&32768 != 0 {
		X = d
		am = ai
		Y = q
		Z = Q
		aa = r
		ab = s
		goto c
	}
	aG = int32(uint32(ai)>>20) & 15
	if aG == 0 {
		i = d
		goto a
	}
	aH = 0
	aI = d + 20
	v = Q & 255
	l = aG
	w = d + 12
	goto r
t:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
	R = base.B2i32(v != bP)
	goto u
v:
	if R != 0 {
		aR = R
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o-4)))
	S = bR
	goto w
x:
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	T = g
	aj = S
ab:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto ac
	}
	aL = 0
ad:
	if base.B2i32(b0 == 0)|base.B2i32(aL == 0) != 0 {
		goto ae
	}
	aM = T
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	ck = m.G1
	if ck == aP {
		G = g
		H = n
		I = o
		J = S
		K = v
		L = l
		N = w
		O = aP
		goto b
	}
	U = aO
	goto y
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	T = bY
	aj = bZ
	goto ab
ah:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = T
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aj
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aO = 0
	goto d
ac:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aL = b7
	goto ad
ae:
	m.StepsLeft = b - 1
	b8 = Fn2834(m, T, aj)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ah
	}
	aM = b8
	goto af
ag:
	aO = base.B2i32(aM == 0)
	goto d
z:
	aQ = cl
	goto A
D:
	aS = o + 8
	V = n + 1
	aT = base.B2i32(l != V)
	if l != V {
		n = V
		o = aS
		aJ = aT
		goto s
	}
	ak = V
	aU = aS
	aV = aT
	goto E
F:
	if x == 4 {
		i = x
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aW
	aZ = aW
	a0 = x
	an = W
	ao = al
	ap = v
	aq = l
	ar = w
	goto M
G:
	aX = 12
	y = X + aX
	ac = k + aX
	goto H
I:
	m.StepsLeft = b - 1
	cr = Fn5182(m, y, g, ac)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		G = g
		H = y
		I = ac
		J = Y
		K = Z
		L = aa
		N = ab
		O = 2
		goto b
	}
	ad = cr
	goto J
K:
	cu = base.B2i32(ad == 0)
	if ad == 0 {
		i = y
		goto a
	}
	aY = cu
	goto L
N:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(p+8)))
	z = base.B2i32(cx == 0)
	h = cw
	goto O
P:
	a1 = cy
	goto Q
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 3) != 0 {
		goto ai
	}
	as = z
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	at = as
	goto S
ai:
	m.StepsLeft = b - 1
	cA = Fn4027(m, P, h)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		G = z
		H = h
		I = an
		J = ao
		K = ap
		L = aq
		N = ar
		O = 3
		goto b
	}
	as = cA
	goto aj
ak:
	if as == 0 {
		i = h
		goto a
	}
	goto V
T:
	ae = 0
	cE = m.G1
	if cE == 2 {
		goto al
	}
	B = P
	C = h
	a2 = ae
	a3 = ae
	a4 = ae
am:
	cO = m.G1
	if cO == 2 {
		goto an
	}
	au = ae
ao:
	cV = m.G1
	if cV == 0 {
		goto ap
	}
	af = a2
	ag = a3
	D = a4
aq:
	cX = m.G1
	if ag != 0 {
		goto ar
	}
	a6 = 1
as:
	if a6 != 0 {
		goto at
	}
	bb = af
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		G = at
		H = h
		I = an
		J = ao
		K = ap
		L = aq
		N = ar
		O = 4
		goto b
	}
	bg = bf
	goto U
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = cJ
	C = cN
	a2 = cK
	a3 = cL
	a4 = cM
	goto am
f:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = be
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = D
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	bf = 0
	goto e
an:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	au = cU
	goto ao
ap:
	cW = m.G0
	a5 = cW - 16
	m.G0 = a5
	af = 6
	ag = base.B2i32(B == C)
	D = a5
	goto aq
ar:
	a6 = cX
	goto as
at:
	cY = m.G1
	a7 = 0
	if base.B2i32(cY == a7)|base.B2i32(au == a7) != 0 {
		goto aw
	}
	E = af
ax:
	c1 = m.G1
	if c1 != 0 {
		goto ay
	}
	av = base.B2i32(E != 10)
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
aB:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 1) != 0 {
		goto aC
	}
	a8 = E
aD:
	ax = a8
aE:
	c6 = m.G1
	if c6 != 0 {
		goto aF
	}
	if ax&-3 != 0 {
		goto aG
	}
	a9 = 0
aH:
	ba = a9
aI:
	bb = ba
	goto au
aw:
	m.StepsLeft = b - 1
	cZ = Fn6163(m, B, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		bc = af
		bd = ag
		be = 0
		goto f
	}
	E = cZ
	goto ax
ay:
	av = ag
	goto az
aA:
	if av != 0 {
		ax = E
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	goto aB
aC:
	aw = 1
	m.StepsLeft = b - 1
	c4 = Fn6295(m, B, 140, aw, D)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aw {
		bc = E
		bd = av
		be = aw
		goto f
	}
	a8 = c4
	goto aD
aF:
	ba = ax
	goto aI
aG:
	a9 = 6
	goto aH
av:
	m.G0 = D + 16
	bf = bb
	goto e
X:
	bi = i
	goto Y
Z:
	m.G0 = k + 16
	m.StepsLeft = b
	return bj
}
func Fn3076(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, p, aK, aL, aM, aN, aO, aP, aQ, H int32
	var aR, aS, i, aT, I, q, aU, aV, aW, aX, aY, J, aZ, a0, j, K int32
	var a1, a2, a3, a4, a5, a6, a7, L, a8, r, N, a9, k, ba, bb, bc int32
	var O, bd, be, bf, bg, bh, bi, bj, P, bk, bl, bm, Q, bn, s, bo int32
	var R, t, g, S, T, u, U, bp, V, W, v, w, X, Y, x, bq int32
	var Z, aa, y, z, l, ab, ac, ad, ae, af, d, ag, br, c, bs, bt int32
	var bu, bv, bw, ah, bx, by, bz, bA, bB, bC, A, B, ai, aj, ak, C int32
	var al, bD, am, bE, bF, an, ao, e, D, n, ap, aq, ar, as, at, f int32
	var au, bG, h, bH, bI, bJ, av, bK, bL, bM, bN, E, F, aw, ax, ay int32
	var G, az, bO, bP, aA, aB, o, bQ, bR, bS, bT, bU, aC, bV, bW, bX int32
	var bY, bZ int32
	aD = m.G1
	if aD == 2 {
		goto d
	}
	p = l0
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	H = 0
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	i = p
i:
	aT = m.G1
	I = 0
	if base.B2i32(aT == I)|base.B2i32(H == I) != 0 {
		goto j
	}
	s = i
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
	goto e
m:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + aC
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = i
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aC
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	H = aQ
	goto g
h:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	i = aS
	goto i
j:
	q = 0
	aU = m.G1
	if aU == 2 {
		goto n
	}
	j = i
	K = q
o:
	a1 = m.G1
	if a1 == 2 {
		goto p
	}
	L = q
q:
	a8 = m.G1
	if a8 != 0 {
		goto r
	}
	r = 0
	N = base.B2i32(j == 2)
s:
	a9 = m.G1
	k = 0
	ba = m.G1
	if base.B2i32(N&base.B2i32(a9 == k) == k)&(base.B2i32(ba == k)|base.B2i32(L == k)) != 0 {
		goto t
	}
	O = r
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		goto m
	}
	s = Q
	goto k
n:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = aZ
	K = a0
	goto o
w:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	Q = 0
	goto c
p:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	L = a7
	goto q
r:
	r = K
	N = q
	goto s
t:
	m.StepsLeft = b - 1
	bb = Fn2338(m, j, 17934208)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto w
	}
	O = bb
	goto u
v:
	Q = O
	goto c
l:
	R = 0
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == R {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if S == T {
		goto y
	}
	u = S
	U = R
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u+12)))
	V = U + bp
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W != T {
		u = W
		U = V + 20
		goto z
	}
	v = V + 56
A:
	w = *(*int32)(unsafe.Add(a, uint32(g+12)))
	X = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if X != 0 {
		goto B
	}
	y = v
C:
	if w == 0 {
		e = y
		goto a
	}
	z = y + 16
	l = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if l <= 0 {
		e = z
		goto a
	}
	ab = l & 3
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(w+ac)))
	ae = 0
	if uint32(ac) <= uint32(l) {
		goto D
	}
	ai = z
	aj = ae
E:
	ak = ai
	C = ad + aj<<2
	al = ab
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	am = 8
	bE = *(*int32)(unsafe.Add(a, uint32(bD+am)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+am)))
	an = ak + bF + 45
	ao = al - 1
	if ao != 0 {
		ak = an
		C = C + 4
		al = ao
		goto F
	}
	e = an
a:
	if t == 0 {
		o = e
		goto b
	}
	D = e + 16
	n = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if n <= 0 {
		o = D
		goto b
	}
	ap = n & 3
	aq = 4
	ar = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	as = 0
	if uint32(aq) <= uint32(n) {
		goto G
	}
	aw = D
	ax = as
H:
	ay = aw
	G = ar + ax<<2
	az = ap
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	aA = ay + bP + 17
	aB = az - 1
	if aB != 0 {
		ay = aA
		G = G + 4
		az = aB
		goto I
	}
	o = aA
b:
	m.StepsLeft = b
	return o + 8
x:
	e = 20
	goto a
y:
	v = 36
	goto A
B:
	Y = v
	x = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Z = Y + bq<<2 + 8
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if aa != 0 {
		Y = Z
		x = aa
		goto J
	}
	y = Z
	goto C
D:
	af = z
	d = ad
	ag = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = 8
	bs = *(*int32)(unsafe.Add(a, uint32(br+c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+c)))
	bu = *(*int32)(unsafe.Add(a, uint32(d+c)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+c)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+c)))
	ah = 4
	bx = *(*int32)(unsafe.Add(a, uint32(d+ah)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+c)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+c)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+c)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+c)))
	A = bt + (bw + (bz + (af + bC))) + 180
	B = ag + ah
	if l&2147483644 != B {
		af = A
		d = d + 16
		ag = B
		goto K
	}
	if ab == 0 {
		e = A
		goto a
	}
	ai = A
	aj = B
	goto E
G:
	at = D
	f = ar
	au = as
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	h = 8
	bH = *(*int32)(unsafe.Add(a, uint32(bG+h)))
	bI = *(*int32)(unsafe.Add(a, uint32(f+h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+h)))
	av = 4
	bK = *(*int32)(unsafe.Add(a, uint32(f+av)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+h)))
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+h)))
	E = bH + (bJ + (bL + (at + bN))) + 68
	F = au + av
	if n&2147483644 != F {
		at = E
		f = f + 16
		au = F
		goto L
	}
	if ap == 0 {
		o = E
		goto b
	}
	aw = E
	ax = F
	goto H
}
func Fn3229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bz, bA, bB, bC, bD, aK, bE, bF, q, aL, bG, bH, bI, bJ, bK int32
	var bL, bM, d, bN, aM, z, aa, bO, aN, e, bP, aO, r, aP, s, t int32
	var aQ, bQ, aR, ab, bR, aS, u, bS, bT, bU, bV, bW, v, bX, bY, bZ int32
	var b0, b1, c, aT, aU, ac, ad, b2, b3, b4, b5, b6, b7, b8, A, b9 int32
	var aV, B, C, ca, aW, cb, aX, cc, cd, f, ce, D, ae, E, F, cf int32
	var aY, aZ, G, H, cg, a0, ch, ci, a1, cj, a2, af, ck, cl, a3, cm int32
	var a4, a5, ag, ah, cn, co, cp, cq, a6, k, cr, ai, aj, ak, al, am int32
	var cs, ct, cu, cv, cw, cx, w, cy, cz, cA, cB, an, cC, o, cD, a7 int32
	var a8, j, ao, cE, cF, a9, cG, I, cH, cI, cJ, J, cK, cL, cM, K int32
	var cN, ba, ap, cO, cP, L, cQ, cR, cS, l, p, cT, cU, cV, bb, aq int32
	var cW, cX, N, cY, cZ, c0, ar, O, c1, P, c2, c3, c4, c5, c6, c7 int32
	var c8, bc, c9, da, db, dc, dd, de, df, bd, dg, be, bf, bg, bh, dh int32
	var bi, bj, Q, R, di, dj, dk, bk, dl, dm, bl, dn, do, bm, bn, dp int32
	var dq, dr, ds, dt, du, dv, bo, dw, dx, dy, dz, dA, dB, dC, dD, S int32
	var dE, dF, dG, T, as, dH, at, dI, dJ, dK, dL, dM, au, dN, dO, dP int32
	var n, bp, bq, dQ, dR, dS, dT, dU, dV, dW, U, dX, dY, dZ, V, x int32
	var d0, br, d1, d2, y, d3, W, d4, d5, d6, X, d7, d8, bs, d9, av int32
	var ea, eb, ec, aw, ax, ay, az, ed, ee, ef, eg, eh, ei, aA, ej, ek int32
	var el, em, en, aB, bt, eo, ep, eq, aC, aD, er, es, et, eu, ev, ew int32
	var aE, ex, ey, ez, Y, aF, aG, eA, eB, eC, eD, eE, eF, eG, aH, eH int32
	var bu, eI, eJ, aI, eK, bv, eL, eM, bw, bx, eN, eO, eP, eQ, eR, eS int32
	var aJ, eT, eU, eV, eW, eX, g, h, i, eY, eZ, e0, e1, e2, e3, by int32
	var e4, e5, e6 int32
	_, _ = dp, d8
	Z = 0
	bz = m.G1
	if bz == 2 {
		goto k
	}
	q = l0
	aL = Z
l:
	bG = m.G1
	if bG == 2 {
		goto m
	}
	d = Z
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	z = aL
	aa = Z
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	s = q
	t = z
	aQ = aa
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	ab = t
t:
	bR = m.G1
	aS = 0
	if base.B2i32(bR == aS)|base.B2i32(d == aS) != 0 {
		goto u
	}
v:
	an = ab
g:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	j = s
	ao = an
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	I = ao
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	J = I
B:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	K = J
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	ba = j
	ap = K
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	L = ba
H:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	l = L
	p = ap
c:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	bb = l
	aq = p
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	N = bb
Q:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	ar = N
	O = aq
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	dC = m.G1
	if dC == 0 {
		goto X
	}
	S = ar
Y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
aa:
	dG = m.G1
	if dG == 0 {
		goto ab
	}
	T = S
	as = O
ac:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
ae:
	en = m.G1
	if en == 0 {
		goto af
	}
	aB = T
	bt = as
ag:
	eo = m.G1
	if eo == 0 {
		goto ah
	}
	aC = aB
	aD = bt
ai:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	eX = m.G1
	if eX == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aK)))
	bF = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	q = bE
	aL = bF
	goto l
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = i
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(by))) = g
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = h
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	m.StepsLeft = b
	return 0
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto n
o:
	aM = *(*int32)(unsafe.Add(a, uint32(q+8)))
	z = aM
	aa = base.B2i32(aM == 0)
	goto p
q:
	if aa != 0 {
		ba = q
		ap = z
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	if aN != 0 {
		goto am
	}
	e = q
an:
	bP = base.B2i32(e == 0)
	if e == 0 {
		l = e
		p = bP
		goto c
	}
	aO = e & 3
	if aO != 0 {
		l = e
		p = aO
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = r & 31
	if aP == 27 {
		l = e
		p = r
		goto c
	}
	if r&2048 != 0 {
		l = e
		p = r
		goto c
	}
	s = e
	t = r
	aQ = base.B2i32(aP != 5)
	goto r
am:
	e = aN
	goto an
s:
	if aQ != 0 {
		an = t
		goto g
	}
	aR = base.B2i32(t&49152 == 0)
	if t&49152 == 0 {
		an = aR
		goto g
	}
	ab = aR
	goto t
u:
	u = 0
	bS = m.G1
	if bS == 2 {
		goto ao
	}
	c = s
	aT = u
	aU = u
	ac = u
	ad = u
ap:
	b2 = m.G1
	if b2 == 2 {
		goto aq
	}
	A = u
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	B = aT
	C = aU
at:
	ca = m.G1
	if C != 0 {
		goto au
	}
	aW = 1
av:
	if aW == 0 {
		k = B
		goto b
	}
	cb = m.G1
	aX = 0
	if base.B2i32(cb == aX)|base.B2i32(A == aX) != 0 {
		goto aw
	}
ax:
	cd = m.G1
	if cd == 0 {
		goto ay
	}
	D = B
	ae = C
	E = ac
	F = ad
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	G = D
	H = ae
aB:
	cg = m.G1
	if H != 0 {
		goto aC
	}
	a0 = 1
aD:
	if a0 != 0 {
		goto aE
	}
	af = G
aF:
	ck = m.G1
	if ck == 0 {
		goto aG
	}
	a4 = af
	a5 = H
aH:
	ag = a4
	ah = a5
aI:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(A == 2) != 0 {
		goto aJ
	}
aK:
	cp = m.G1
	if cp == 0 {
		goto aL
	}
	a6 = ag
aM:
	k = a6
b:
	cr = m.G1
	if cr == 0 {
		goto aN
	}
h:
	cB = m.G1
	if cB == 1 {
		g = s
		h = ab
		i = 0
		goto a
	}
	goto v
ao:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bX
	aT = b1
	aU = bY
	ac = b0
	ad = bZ
	goto ap
d:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = am
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ak
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	goto h
aq:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	A = b8
	goto ar
as:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aV
	C = base.B2i32(aV&1074321408 == 0)
	goto at
au:
	aW = ca
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ai = B
		aj = C
		ak = ac
		al = ad
		am = 0
		goto d
	}
	goto ax
ay:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&8192 == 0 {
		k = f
		goto b
	}
	if f&1073745920 == 0 {
		k = f
		goto b
	}
	if c == 0 {
		k = f
		goto b
	}
	if c&3 != 0 {
		k = f
		goto b
	}
	if f&31 == 27 {
		k = f
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = f
	ae = 1
	E = base.B2i32(uint32(f&532676608) < 12582912)
	F = ce
	goto az
aA:
	if E != 0 {
		ag = D
		ah = ae
		goto aI
	}
	aY = 127
	aZ = int32(uint32(D)>>22) & aY
	G = aZ
	H = base.B2i32(aZ != aY)
	goto aB
aC:
	a0 = cg
	goto aD
aE:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(A == 1) != 0 {
		goto aO
	}
	a2 = G
aP:
	af = a2
	goto aF
aO:
	m.StepsLeft = b - 1
	ci = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cj = m.G1
	if cj == a1 {
		ai = G
		aj = H
		ak = E
		al = F
		am = a1
		goto d
	}
	a2 = ci
	goto aP
aG:
	m.StepsLeft = b - 1
	cl = Fn1951(m, af)
	a = m.M
	b = m.StepsLeft
	a3 = cl + 12
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = a3
	a5 = cm
	goto aH
aJ:
	m.StepsLeft = b - 1
	Fn5213(m, c, F, 0, ah)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ai = ag
		aj = ah
		ak = E
		al = F
		am = 2
		goto d
	}
	goto aK
aL:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = cq
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = k & -3145729
	goto h
w:
	o = *(*int32)(unsafe.Add(a, uint32(s+8)))
	cD = base.B2i32(o == 0)
	if o == 0 {
		bb = o
		aq = cD
		goto O
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	a8 = base.B2i32(a7 < 0)
	if a7 < 0 {
		ar = o
		O = a8
		goto U
	}
	j = o
	ao = a8
	goto x
y:
	m.StepsLeft = b - 1
	cF = Fn3108(m, j)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cG = m.G1
	if cG == a9 {
		g = j
		h = ao
		i = a9
		goto a
	}
	I = cF
	goto z
A:
	cI = base.B2i32(I < 0)
	if I < 0 {
		T = j
		as = cI
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	J = cJ
	goto B
C:
	m.StepsLeft = b - 1
	cL = Fn5663(m, 2273, j, J, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		g = j
		h = J
		i = 2
		goto a
	}
	K = cL
	goto D
E:
	if K != 0 {
		aB = j
		bt = K
		goto ag
	}
	m.StepsLeft = b
	return 1
G:
	cP = *(*int32)(unsafe.Add(a, _consts[34]))
	L = cP
	goto H
I:
	m.StepsLeft = b - 1
	Fn2311(m, L, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = L
		h = ap
		i = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn2415(m, l)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = l
		h = p
		i = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cX = *(*int32)(unsafe.Add(a, _consts[34]))
	N = cX
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2311(m, N, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = N
		h = aq
		i = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	P = 0
	c2 = m.G1
	if c2 == 2 {
		goto aQ
	}
	bc = P
aR:
	c9 = m.G1
	if c9 == 2 {
		goto aS
	}
	bd = P
aT:
	dg = m.G1
	if dg == 0 {
		goto aU
	}
	bj = P
	Q = bc
	R = P
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
aX:
	do = m.G1
	bm = 0
	if base.B2i32(do == bm)|base.B2i32(bd == bm) != 0 {
		goto aY
	}
e:
	dB = m.G1
	if dB == 1 {
		g = ar
		h = O
		i = 6
		goto a
	}
	goto W
aQ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bc = c8
	goto aR
aZ:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bo
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Q
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bo
	goto e
aS:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bd = df
	goto aT
aU:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+72)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh&8192 != 0 {
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	bi = dh
a1:
	bj = bi
	Q = bf
	R = be
	goto aV
a0:
	bi = int32(uint32(bh)>>15) & 127
	goto a1
aW:
	if bj == 0 {
		goto a2
	}
	bk = Q + 52
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dm = dl & 191
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dm)
	bl = R + 16
	dn = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dn | 2
a3:
	goto aX
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(R+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if dj&(dk^-1) != 0 {
		goto a3
	}
	goto e
aY:
	bn = 1
	m.StepsLeft = b - 1
	dp = Fn5620(m, Q, bn)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bn {
		goto aZ
	}
	goto e
X:
	dD = *(*int32)(unsafe.Add(a, _consts[34]))
	S = dD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2311(m, S, 17839664, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = S
		h = O
		i = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	at = 0
	dI = m.G1
	if dI == 2 {
		goto a4
	}
	n = T
	bp = at
	bq = at
a5:
	dQ = m.G1
	if dQ == 2 {
		goto a6
	}
	U = at
a7:
	dX = m.G1
	if dX == 0 {
		goto a8
	}
	V = bp
	x = bq
a9:
	d0 = m.G1
	br = 0
	if base.B2i32(d0 == br)|base.B2i32(U == br) != 0 {
		goto ba
	}
	y = V
bb:
	d3 = m.G1
	if d3 != 0 {
		goto bc
	}
	W = base.B2i32(x != 64)
bd:
	d4 = m.G1
	if d4 == 0 {
		goto be
	}
	X = n
bf:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(U == 1) != 0 {
		goto bg
	}
bh:
	av = X
i:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(U == 2) != 0 {
		goto bi
	}
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
bl:
	em = m.G1
	if em == 1 {
		g = T
		h = as
		i = 8
		goto a
	}
	goto ae
a4:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	n = dN
	bp = dP
	bq = dO
	goto a5
f:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = az
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto bl
a6:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	U = dW
	goto a7
a8:
	dY = *(*int32)(unsafe.Add(a, _consts[30]))
	dZ = *(*int32)(unsafe.Add(a, uint32(n+24)))
	V = dZ
	x = dY
	goto a9
ba:
	m.StepsLeft = b - 1
	d1 = Fn2411(m, 16844769, x, V)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aw = n
		ax = V
		ay = x
		az = 0
		goto f
	}
	y = d1
	goto bb
bc:
	W = x
	goto bd
be:
	if W != 0 {
		av = n
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if d5&131072 == 0 {
		av = n
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[67]))
	X = d6
	goto bf
bg:
	m.StepsLeft = b - 1
	d8 = Fn6062(m, y, X, 27)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d9 = m.G1
	if d9 == bs {
		aw = X
		ax = y
		ay = W
		az = bs
		goto f
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2434(m, y)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aw = av
		ax = y
		ay = W
		az = 2
		goto f
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
	eq = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	aC = eq
	aD = ep
	goto ai
aj:
	es = m.G1
	if es == 2 {
		goto bm
	}
	Y = 16874981
	aF = aD
	aG = aC
bn:
	eA = m.G1
	if eA == 2 {
		goto bo
	}
	aH = 0
bp:
	eH = m.G1
	bu = 0
	if base.B2i32(eH == bu)|base.B2i32(aH == bu) != 0 {
		goto bq
	}
	aI = Y
br:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aH == 1) != 0 {
		goto bs
	}
bt:
	eM = m.G1
	if eM == 0 {
		goto bu
	}
bv:
	eW = m.G1
	if eW == 1 {
		g = aC
		h = aD
		i = 9
		goto a
	}
	goto ak
bm:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(aE)))
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Y = ex
	aF = ey
	aG = ez
	goto bn
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bx
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bw
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aG
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 12
	goto bv
bo:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	aH = eG
	goto bp
bq:
	m.StepsLeft = b - 1
	eI = Fn2411(m, Y, aF, aG)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		bw = Y
		bx = 0
		goto j
	}
	aI = eI
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2434(m, aI)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eL = m.G1
	if eL == bv {
		bw = aI
		bx = bv
		goto j
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bq, br, bs, bt, bu, g, bv, bw, bx, by, bz, bA, bB, bC, h int32
	var i, O, ai, aj, aB, P, z, bD, bE, bF, bG, bH, bI, bJ, c, bK int32
	var bL, aC, v, bM, aD, bN, bO, d, bP, aE, Q, E, bQ, bR, bS, F int32
	var G, bT, R, bU, bV, bW, bX, bY, A, bZ, b0, b1, b2, b3, b4, e int32
	var S, ak, aF, T, al, b5, b6, b7, b8, b9, ca, cb, am, cc, U, cd int32
	var aG, V, ce, aH, cf, aI, an, ao, ap, aq, cg, aJ, ch, ci, w, cj int32
	var aK, H, W, ck, cl, cm, I, ar, cn, co, aL, cp, X, cq, as, at int32
	var cr, aM, aN, aO, Y, aP, cs, au, ct, av, aQ, aR, aS, aT, aU, cu int32
	var cv, cw, cx, cy, cz, B, cA, cB, cC, Z, aV, cD, aa, cE, aW, aX int32
	var ab, aY, aZ, cF, a0, cG, a1, ac, f, j, cH, cI, J, cJ, cK, cL int32
	var aw, cM, a2, a3, cN, cO, a4, a5, k, cP, K, L, ad, x, cQ, cR int32
	var cS, cT, C, cU, a6, cV, cW, cX, cY, cZ, a7, c0, c1, ae, a8, c2 int32
	var c3, c4, c5, c6, c7, c8, a9, c9, da, ax, db, ba, dc, dd, bb, de int32
	var df, dg, dh, di, dj, dk, bc, dl, dm, dn, bd, do, D, dp, dq, af int32
	var be, bf, N, dr, ag, ds, dt, du, ah, dv, dw, dx, ay, dy, az, bg int32
	var bh, bi, dz, bj, bk, bl, bm, bn, bo, bp, dA, dB, aA, dC, dD, dE int32
	var l, n, o, p, q, r, s, t, dF, dG, dH, dI, dJ, dK, u, dL int32
	var dM, dN int32
	y = 0
	bq = m.G1
	if bq == 2 {
		goto h
	}
	h = l0
	i = l1
	O = l2
	ai = y
	aj = y
	aB = y
	P = y
	z = y
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	c = y
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	v = aB
m:
	bM = m.G1
	aD = 0
	if base.B2i32(bM == aD)|base.B2i32(c == aD) != 0 {
		goto n
	}
	d = O
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	Q = ai
	E = aj
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	F = Q
	G = P
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	aa = E
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	aX = aa
w:
	ab = F
	aY = aX
	aZ = G
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	ac = d
	f = aY
	j = aZ
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	J = ac
B:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
	aw = ab
D:
	cM = m.G1
	if cM == 0 {
		a5 = J
		k = aw
		goto E
	}
	a2 = J
	a3 = aw
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	a4 = a3
H:
	a5 = a2
	k = a4
E:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	K = h
	L = i
	ad = a5
	x = z
J:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 3) != 0 {
		goto K
	}
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	C = ad
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
	D = K
P:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto Q
	}
	af = base.B2i32(C == 0)
R:
	if af != 0 {
		goto S
	}
	be = 1
T:
	if be != 0 {
		goto U
	}
	bh = af
	bi = C
V:
	dz = m.G1
	if dz == 0 {
		goto W
	}
	bj = D
	bk = bh
	bl = bi
	bm = k
	bn = f
	bo = j
	bp = x
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	aA = bj
Z:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 7) != 0 {
		goto aa
	}
ab:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 32
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bv
	i = bC
	O = bw
	ai = bx
	aj = by
	aB = bz
	P = bA
	z = bB
	goto i
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = t
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 32
	m.StepsLeft = b
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c = bJ
	goto k
l:
	bL = m.G0
	aC = bL - 16
	m.G0 = aC
	v = aC
	goto m
n:
	m.StepsLeft = b - 1
	bN = Fn2338(m, O, 17839784)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		l = h
		n = i
		o = O
		p = ai
		q = aj
		r = P
		s = z
		t = 0
		goto a
	}
	d = bN
	goto o
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Q = base.B2i32(aE == 2)
	E = aE
	goto q
r:
	if Q != 0 {
		ab = Q
		aY = E
		aZ = P
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	F = bS
	G = bR
	goto s
t:
	R = 0
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	e = E
	S = F
	ak = G
	aF = R
	T = R
	al = R
ae:
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	am = R
ag:
	cc = m.G1
	if cc != 0 {
		goto ah
	}
	U = base.B2i32(e == 0)
ai:
	cd = m.G1
	if cd == 0 {
		goto aj
	}
	ap = U
	aq = T
ak:
	cg = m.G1
	aJ = 0
	if base.B2i32(cg == aJ)|base.B2i32(am == aJ) != 0 {
		goto al
	}
	w = e
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	H = ap
	W = aq
ao:
	ck = m.G1
	if ck == 0 {
		goto ap
	}
	I = W
	ar = al
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(am == 1) != 0 {
		goto ar
	}
	X = H
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
	as = X
	at = I
d:
	cr = m.G1
	if cr != 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM == 0 {
		goto av
	}
	aN = aM
	aO = w + 4
aw:
	Y = aN
	aP = aO
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = 1
	cD = m.G1
	if cD == aV {
		l = h
		n = i
		o = d
		p = F
		q = E
		r = G
		s = z
		t = aV
		goto a
	}
	aa = Z
	goto u
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = bZ
	S = b4
	ak = b0
	aF = b1
	T = b2
	al = b3
	goto ae
e:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aU
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aT
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	Z = 0
	goto b
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	am = cb
	goto ag
ah:
	U = aF
	goto ai
aj:
	if U != 0 {
		an = U
		ao = T
		goto c
	}
	aG = e & 3
	if aG != 0 {
		an = aG
		ao = T
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = base.B2i32(V&31 != 5)
	if V&31 != 5 {
		an = ce
		ao = V
		goto c
	}
	aH = e + 12
	if V&8192 != 0 {
		goto az
	}
	aI = aH
aA:
	Y = aI
	aP = e + 8
	goto ax
c:
	ap = an
	aq = ao
	goto ak
az:
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cf
	goto aA
al:
	m.StepsLeft = b - 1
	ch = Fn2338(m, e, 17839784)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aQ = e
		aR = ap
		aS = aq
		aT = al
		aU = 0
		goto e
	}
	w = ch
	goto am
an:
	aK = *(*int32)(unsafe.Add(a, uint32(w+12)))
	H = aK
	W = base.B2i32(aK == 2)
	goto ao
ap:
	if W != 0 {
		as = H
		at = W
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	I = cm
	ar = cl
	goto aq
ar:
	m.StepsLeft = b - 1
	co = Fn3402(m, H, I, ar)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cp = m.G1
	if cp == aL {
		aQ = w
		aR = H
		aS = I
		aT = ar
		aU = aL
		goto e
	}
	X = co
	goto as
at:
	if X != 0 {
		as = X
		at = I
		goto d
	}
	Z = 0
	goto b
au:
	aN = as
	aO = at
	goto aw
av:
	Z = 0
	goto b
ay:
	au = 0
	if Y == au {
		av = au
		goto f
	}
	if uint32(S) < uint32(Y) {
		av = au
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	av = base.B2i32(uint32(S+ak) <= uint32(Y+ct))
f:
	Z = av
	goto b
v:
	aW = base.B2i32(aa == 0)
	if aa == 0 {
		bj = h
		bk = i
		bl = d
		bm = F
		bn = aW
		bo = G
		bp = z
		goto X
	}
	aX = aW
	goto w
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 0 {
		goto aB
	}
	a1 = 0
aC:
	ac = base.B2i32(h <= 0)
	f = a1
	j = a0
	goto z
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a1 = cG
	goto aC
A:
	if ac != 0 {
		a2 = ac
		a3 = ab
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	J = cI
	goto B
C:
	m.StepsLeft = b - 1
	cK = Fn5575(m, J)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		l = h
		n = i
		o = J
		p = ab
		q = f
		r = j
		s = z
		t = 2
		goto a
	}
	aw = cK
	goto D
G:
	cO = *(*int32)(unsafe.Add(a, _consts[68]))
	a4 = cO
	goto H
I:
	K = h - 1
	L = i + 4
	ad = v + 12
	x = v + 8
	goto J
K:
	m.StepsLeft = b - 1
	Fn3461(m, k, f, K, L, ad, x)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		l = K
		n = L
		o = ad
		p = k
		q = f
		r = j
		s = x
		t = 3
		goto a
	}
	goto L
M:
	cT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	C = cT
	goto N
O:
	a6 = 0
	cV = m.G1
	if cV == 2 {
		goto aD
	}
	ae = C
	a8 = a6
aE:
	c2 = m.G1
	if c2 == 2 {
		goto aF
	}
	a9 = a6
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	ax = a8
aI:
	db = m.G1
	ba = 0
	if base.B2i32(db == ba)|base.B2i32(a9 == ba) != 0 {
		goto aJ
	}
	bb = ae
aK:
	de = m.G1
	if de == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		l = K
		n = L
		o = C
		p = k
		q = f
		r = j
		s = x
		t = 4
		goto a
	}
	D = bd
	goto P
aD:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ae = c0
	a8 = c1
	goto aE
aM:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ax
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	bd = 0
	goto g
aF:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a9 = c8
	goto aG
aH:
	da = *(*int32)(unsafe.Add(a, _consts[33]))
	ax = da
	goto aI
aJ:
	m.StepsLeft = b - 1
	dc = Fn1386(m, ax, ae)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aM
	}
	bb = dc
	goto aK
aL:
	bd = bb
	goto g
Q:
	af = L
	goto R
S:
	be = dp
	goto T
U:
	bf = af
	N = C
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr != 0 {
		goto aO
	}
	ag = v + 12
aP:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 5) != 0 {
		goto aQ
	}
	ah = ag
aR:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(c == 6) != 0 {
		goto aS
	}
	ay = ah
aT:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
	bg = N
aV:
	bh = ay
	bi = bg
	goto V
aO:
	ag = bf
	goto aP
aQ:
	m.StepsLeft = b - 1
	dt = Fn3460(m, j, f, k, ag)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = D
		n = ag
		o = N
		p = k
		q = f
		r = j
		s = x
		t = 5
		goto a
	}
	ah = dt
	goto aR
aS:
	m.StepsLeft = b - 1
	dw = Fn1400(m, D, ah)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = D
		n = ah
		o = N
		p = k
		q = f
		r = j
		s = x
		t = 6
		goto a
	}
	ay = dw
	goto aT
aU:
	az = N - 1
	if az != 0 {
		bf = ay
		N = az
		goto aN
	}
	bg = az
	goto aV
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return D
Y:
	dB = *(*int32)(unsafe.Add(a, _consts[69]))
	aA = dB
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2311(m, aA, 16934189, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		l = aA
		n = bk
		o = bl
		p = bm
		q = bn
		r = bo
		s = bp
		t = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bw, bx, by, bz, bA, e, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var c, d, z, aI, A, B, aJ, n, j, bK, bL, bM, bN, bO, bP, bQ int32
	var k, bR, bS, aK, bT, bU, bV, R, o, bW, bX, bY, aL, bZ, b0, aM int32
	var S, b1, aN, b2, b3, I, b4, aO, b5, aP, b6, ak, b7, f, al, b8 int32
	var b9, ca, g, cb, aQ, J, T, cc, cd, ce, K, L, cf, U, cg, ch int32
	var ci, cj, ck, C, cl, cm, cn, co, cp, cq, h, V, am, aR, W, an int32
	var cr, cs, ct, cu, cv, cw, cx, ao, cy, X, cz, aS, Y, cA, aT, cB int32
	var aU, ap, aq, ar, as, cC, aV, cD, cE, p, cF, aW, N, Z, cG, cH int32
	var cI, O, at, cJ, cK, aX, cL, aa, cM, au, av, cN, aY, aZ, a0, ab int32
	var a1, cO, aw, cP, ax, a2, a3, a4, a5, a6, cQ, cR, cS, cT, cU, cV int32
	var D, cW, cX, cY, ac, cZ, ad, c0, a7, a8, a9, ba, bb, c1, bc, c2 int32
	var bd, c3, ae, af, P, E, F, G, H, c4, c5, c6, ag, c7, be, bf int32
	var bg, bh, bi, ah, Q, c8, c9, bj, ai, da, db, dc, ay, dd, bk, bl int32
	var az, bm, bn, aA, aB, aj, aC, aD, aE, aF, aG, de, bo, bp, bq, br int32
	var bs, bt, bu, bv, df, dg, aH, dh, di, dj, q, r, s, t, u, v int32
	var w, x, y, dk, dl, dm, dn, do, dp, i, dq, dr, ds int32
	l = 0
	bw = m.G1
	if bw == 2 {
		goto h
	}
	c = l0
	d = l1
	z = l2
	aI = l
	A = l
	B = l
	aJ = l
	n = l
	j = l
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	k = l
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	R = aI
	o = aJ
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	S = R
o:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(k == aN) != 0 {
		goto p
	}
	I = S
q:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ak = z
s:
	b7 = m.G1
	if b7 == 0 {
		aA = c
		aB = d
		aj = ak
		aC = I
		aD = A
		aE = B
		aF = n
		aG = j
		goto d
	}
	f = ak
	al = I
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
	g = al
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	J = A
	T = B
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	K = T
	L = n
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
	ad = J
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	a8 = ad
D:
	a9 = a8
	ba = K
	bb = L
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	ae = c
	af = d
	P = g
	E = a9
	F = ba
	G = bb
	H = j
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	bf = ae
	bg = af
	bh = P
K:
	bi = bf
	ah = bg
	Q = bh
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	ai = bi
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(k == 5) != 0 {
		goto O
	}
	ay = ai
P:
	dd = m.G1
	if dd == 0 {
		goto Q
	}
	bm = ah
	bn = Q
R:
	aA = ay
	aB = bm
	aj = f
	aC = bn
	aD = E
	aE = F
	aF = G
	aG = H
d:
	de = m.G1
	if de == 0 {
		goto S
	}
	bo = aA
	bp = aB
	bq = aj
	br = aC
	bs = aD
	bt = aE
	bu = aF
	bv = aG
T:
	df = m.G1
	if df == 0 {
		goto U
	}
	aH = bo
V:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
X:
	dj = m.G1
	if dj == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 36
	bA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bB
	d = bJ
	z = bC
	aI = bD
	A = bE
	B = bF
	aJ = bG
	n = bH
	j = bI
	goto i
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = y
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 36
	m.StepsLeft = b
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	k = bQ
	goto k
l:
	bS = m.G0
	aK = bS - 16
	m.G0 = aK
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	bV = Fn6142(m, bU)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(bV != 0)
	o = aK
	goto m
n:
	if R != 0 {
		f = z
		al = R
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	aL = Fn6153(m, bY)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto Z
	}
	aM = 0
aa:
	S = aM
	goto o
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+20)))
	aM = b0
	goto aa
p:
	m.StepsLeft = b - 1
	b2 = Fn5587(m, S)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		q = c
		r = d
		s = z
		t = S
		u = A
		v = B
		w = n
		x = j
		y = 0
		goto a
	}
	I = b2
	goto q
r:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn2166(m, z, I, c, d, aO, aO)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b6 = m.G1
	if b6 == aP {
		q = c
		r = d
		s = z
		t = I
		u = A
		v = B
		w = n
		x = j
		y = aP
		goto a
	}
	ak = b5
	goto s
u:
	m.StepsLeft = b - 1
	b9 = Fn2338(m, f, 17839784)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = c
		r = d
		s = f
		t = al
		u = A
		v = B
		w = n
		x = j
		y = 2
		goto a
	}
	g = b9
	goto v
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	J = aQ
	T = base.B2i32(aQ == 2)
	goto x
y:
	if T != 0 {
		a9 = J
		ba = T
		bb = n
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	K = ce
	L = cd
	goto z
A:
	U = 0
	cg = m.G1
	if cg == 2 {
		goto ab
	}
	h = J
	V = K
	am = L
	aR = U
	W = U
	an = U
ac:
	cr = m.G1
	if cr == 2 {
		goto ad
	}
	ao = U
ae:
	cy = m.G1
	if cy != 0 {
		goto af
	}
	X = base.B2i32(h == 0)
ag:
	cz = m.G1
	if cz == 0 {
		goto ah
	}
	ar = X
	as = W
ai:
	cC = m.G1
	aV = 0
	if base.B2i32(cC == aV)|base.B2i32(ao == aV) != 0 {
		goto aj
	}
	p = h
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	N = ar
	Z = as
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	O = Z
	at = an
ao:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ao == 1) != 0 {
		goto ap
	}
	aa = N
aq:
	cM = m.G1
	if cM == 0 {
		goto ar
	}
	au = aa
	av = O
e:
	cN = m.G1
	if cN != 0 {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY == 0 {
		goto at
	}
	aZ = aY
	a0 = p + 4
au:
	ab = aZ
	a1 = a0
av:
	cO = m.G1
	if cO == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cZ = m.G1
	if cZ == 1 {
		q = c
		r = d
		s = f
		t = g
		u = J
		v = K
		w = L
		x = j
		y = 3
		goto a
	}
	ad = ac
	goto B
ab:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	co = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = cl
	V = cq
	am = cm
	aR = cn
	W = co
	an = cp
	goto ac
f:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a6
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = a5
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	ac = 0
	goto b
ad:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ao = cx
	goto ae
af:
	X = aR
	goto ag
ah:
	if X != 0 {
		ap = X
		aq = W
		goto c
	}
	aS = h & 3
	if aS != 0 {
		ap = aS
		aq = W
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = base.B2i32(Y&31 != 5)
	if Y&31 != 5 {
		ap = cA
		aq = Y
		goto c
	}
	aT = h + 12
	if Y&8192 != 0 {
		goto ax
	}
	aU = aT
ay:
	ab = aU
	a1 = h + 8
	goto av
c:
	ar = ap
	as = aq
	goto ai
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cB
	goto ay
aj:
	m.StepsLeft = b - 1
	cD = Fn2338(m, h, 17839784)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		a2 = h
		a3 = ar
		a4 = as
		a5 = an
		a6 = 0
		goto f
	}
	p = cD
	goto ak
al:
	aW = *(*int32)(unsafe.Add(a, uint32(p+12)))
	N = aW
	Z = base.B2i32(aW == 2)
	goto am
an:
	if Z != 0 {
		au = N
		av = Z
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	O = cI
	at = cH
	goto ao
ap:
	m.StepsLeft = b - 1
	cK = Fn3402(m, N, O, at)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cL = m.G1
	if cL == aX {
		a2 = p
		a3 = N
		a4 = O
		a5 = at
		a6 = aX
		goto f
	}
	aa = cK
	goto aq
ar:
	if aa != 0 {
		au = aa
		av = O
		goto e
	}
	ac = 0
	goto b
as:
	aZ = au
	a0 = av
	goto au
at:
	ac = 0
	goto b
aw:
	aw = 0
	if ab == aw {
		ax = aw
		goto g
	}
	if uint32(V) < uint32(ab) {
		ax = aw
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a1)))
	ax = base.B2i32(uint32(V+am) <= uint32(ab+cP))
g:
	ac = ax
	goto b
C:
	a7 = base.B2i32(ad == 0)
	if ad == 0 {
		bo = c
		bp = d
		bq = f
		br = g
		bs = a7
		bt = K
		bu = L
		bv = j
		goto T
	}
	a8 = a7
	goto D
F:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc != 0 {
		goto az
	}
	bd = 0
aA:
	c3 = *(*int32)(unsafe.Add(a, _consts[68]))
	ae = c - 1
	af = d + 4
	P = c3
	E = bd
	F = bc
	G = o + 12
	H = o + 8
	goto G
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bd = c2
	goto aA
H:
	m.StepsLeft = b - 1
	Fn3461(m, P, E, ae, af, G, H)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		q = ae
		r = af
		s = f
		t = P
		u = E
		v = F
		w = G
		x = H
		y = 4
		goto a
	}
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c7 = base.B2i32(ag == 0)
	if ag == 0 {
		aA = c7
		aB = ag
		aj = f
		aC = P
		aD = E
		aE = F
		aF = G
		aG = H
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bf = be
	bg = ag
	bh = F + be
	goto K
M:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bj = 1
	ai = c9<<(uint(bj)%32) | bj
	goto N
O:
	m.StepsLeft = b - 1
	db = Fn6302(m, ai)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		q = ai
		r = ah
		s = f
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = 5
		goto a
	}
	ay = db
	goto P
Q:
	bk = 1
	bl = Q + bk
	az = ah - bk
	if az != 0 {
		bi = ay
		ah = az
		Q = bl
		goto L
	}
	bm = az
	bn = bl
	goto R
S:
	m.G0 = o + 16
	m.StepsLeft = b
	return aj
U:
	dg = *(*int32)(unsafe.Add(a, _consts[69]))
	aH = dg
	goto V
W:
	m.StepsLeft = b - 1
	Fn2311(m, aH, 16934189, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		q = aH
		r = bp
		s = bq
		t = br
		u = bs
		v = bt
		w = bu
		x = bv
		y = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, z, t, A int32
	var I, u, Y, a1, a2, a3, a4, a5, a6, a7, g, a8, an, a9, ba, e int32
	var bb, bc, ao, bd, f, be, bf, J, bg, bh, bi, bj, h, K, L, bk int32
	var Z, bl, bm, bn, bo, bp, N, bq, br, bs, bt, j, c, i, ap, bu int32
	var bv, bw, bx, by, bz, bA, B, bB, aq, ar, C, bC, aa, D, bD, as int32
	var at, bE, bF, E, bG, bH, F, G, bI, au, bJ, av, bK, O, bL, P int32
	var bM, aw, bN, bO, ab, bP, ax, ay, ac, az, bQ, aA, aB, aC, aD, bR int32
	var bS, ad, bT, bU, bV, Q, R, S, T, U, bW, bX, bY, bZ, b0, b1 int32
	var V, b2, b3, b4, ae, b5, d, b6, aE, aF, b7, b8, af, aG, ag, v int32
	var b9, ca, cb, H, cc, cd, ce, cf, cg, ah, ch, W, ai, aH, aj, aI int32
	var aJ, w, aK, ci, cj, aL, ck, cl, ak, cm, cn, co, cp, al, X, cq int32
	var cr, cs, ct, aM, aN, aO, aP, cu, cv, am, cw, cx, cy, k, l, n int32
	var o, p, q, r, cz, cA, cB, cC, cD, cE, x, cF, cG, cH int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = l0
	t = l1
	A = y
	I = y
	u = y
	Y = y
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	g = y
i:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(g == an) != 0 {
		goto j
	}
	e = Y
k:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	f = I
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	J = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	h = J
	K = t
	L = A
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	d = u
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	ag = K
	v = L
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	H = ag
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 5) != 0 {
		goto z
	}
	ah = H
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	aM = h
	aN = ah
	aO = v
	aP = d
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	am = aM
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 6) != 0 {
		goto F
	}
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	z = aV
	t = a0
	A = aW
	I = aX
	u = aY
	Y = aZ
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = r
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto i
j:
	m.StepsLeft = b - 1
	a9 = Fn2338(m, z, 17839784)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = Y
		r = 0
		goto a
	}
	e = a9
	goto k
l:
	m.StepsLeft = b - 1
	bc = Fn2338(m, t, 17839784)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = e
		r = ao
		goto a
	}
	f = bc
	goto m
n:
	bf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = base.B2i32(bf == 0)
	goto o
p:
	if J != 0 {
		aM = J
		aN = t
		aO = A
		aP = u
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = *(*int32)(unsafe.Add(a, _consts[71]))
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = bj
	K = bi
	L = bh
	goto q
r:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	j = K
	c = 16
	i = 17839784
	ap = Z
J:
	bu = m.G1
	if bu == 2 {
		goto K
	}
	B = Z
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	ar = Z
	C = ap
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	D = C
P:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(B == as) != 0 {
		goto Q
	}
	E = i
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	F = E
	G = D
d:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
	O = F
U:
	bL = m.G1
	if bL != 0 {
		goto V
	}
	P = O + 16
W:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	ab = c
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
aa:
	ax = P
	ay = ab
	ac = O
	az = G
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	aA = ax
	aB = ay
	aC = ac
	aD = az
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	ad = aA
af:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 3) != 0 {
		goto ag
	}
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		k = h
		l = K
		n = L
		o = f
		p = u
		q = e
		r = 2
		goto a
	}
	d = ae
	goto s
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = bq
	c = br
	i = bs
	ap = bt
	goto J
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ae = 0
	goto c
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto L
M:
	aq = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ar = base.B2i32(aq&2 == 0)
	C = aq
	goto N
O:
	if ar != 0 {
		F = i
		G = C
		goto d
	}
	if C&1 == 0 {
		aA = j
		aB = c
		aC = i
		aD = C
		goto ad
	}
	aa = c + 16
	if 320 < uint32(aa) {
		F = i
		G = aa
		goto d
	}
	D = aa
	goto P
Q:
	at = 0
	m.StepsLeft = b - 1
	bE = Fn2668(m, j, 2, at, i, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Q = j
		R = c
		S = i
		T = D
		U = at
		goto b
	}
	E = bE
	goto R
S:
	bH = base.B2i32(c == 0)
	if c == 0 {
		ax = bH
		ay = c
		ac = E
		az = D
		goto ab
	}
	base.MemoryFill(m, E+16, int32(0), c)
	ae = E
	goto c
T:
	au = 0
	m.StepsLeft = b - 1
	bJ = Fn2668(m, j, au, au, F, 20)
	a = m.M
	b = m.StepsLeft
	av = 1
	bK = m.G1
	if bK == av {
		Q = j
		R = c
		S = F
		T = G
		U = av
		goto b
	}
	O = bJ
	goto U
V:
	P = j
	goto W
X:
	aw = 1
	m.StepsLeft = b - 1
	bN = Fn2663(m, aw, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aw {
		Q = P
		R = c
		S = O
		T = G
		U = 2
		goto b
	}
	ab = bN
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = ab
	goto aa
ac:
	ae = ac
	goto c
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[20]))
	ad = bS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2311(m, ad, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		Q = ad
		R = aB
		S = aC
		T = aD
		U = 3
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = d + 16
	if uint32(h) < uint32(L) {
		goto aj
	}
	aF = 4
ak:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if b7&2 == 0 {
		goto al
	}
	af = aE
am:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	aG = af + 12
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	ag = aG
	v = aF
	goto u
aj:
	aF = 2
	goto ak
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = b8
	goto am
v:
	m.StepsLeft = b - 1
	ca = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = h
		l = ag
		n = v
		o = f
		p = d
		q = e
		r = 3
		goto a
	}
	H = ca
	goto w
x:
	m.StepsLeft = b - 1
	Fn3398(m, d, H, 0, h, v, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 4
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	cf = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 5
		goto a
	}
	ah = cf
	goto A
B:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = 0
	if W != 1 {
		goto an
	}
	X = aJ
ao:
	cq = base.I32_rem_u_s(X, ai)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cq))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X+aI))))
	ct = cr & cs
	*(*uint8)(unsafe.Add(a, uint32(X+aH))) = uint8(ct)
e:
	m.StepsLeft = b
	return d
an:
	w = aJ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = w + aH
	ci = base.I32_rem_u_s(w, ai)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ci))))
	aL = w + aI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cl = cj & ck
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cl)
	ak = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ak))))
	cn = base.I32_rem_u_s(w+ak, ai)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cn))))
	cp = cm & co
	*(*uint8)(unsafe.Add(a, uint32(aK+ak))) = uint8(cp)
	al = w + 2
	if W&-2 != al {
		w = al
		goto ap
	}
	if W&1 == 0 {
		goto e
	}
	X = al
	goto ao
D:
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	am = cv
	goto E
F:
	m.StepsLeft = b - 1
	Fn2311(m, am, 16933264, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = am
		l = aN
		n = aO
		o = f
		p = aP
		q = e
		r = 6
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, z, t, A int32
	var I, u, Y, a1, a2, a3, a4, a5, a6, a7, g, a8, an, a9, ba, e int32
	var bb, bc, ao, bd, f, be, bf, J, bg, bh, bi, bj, h, K, L, bk int32
	var Z, bl, bm, bn, bo, bp, N, bq, br, bs, bt, j, c, i, ap, bu int32
	var bv, bw, bx, by, bz, bA, B, bB, aq, ar, C, bC, aa, D, bD, as int32
	var at, bE, bF, E, bG, bH, F, G, bI, au, bJ, av, bK, O, bL, P int32
	var bM, aw, bN, bO, ab, bP, ax, ay, ac, az, bQ, aA, aB, aC, aD, bR int32
	var bS, ad, bT, bU, bV, Q, R, S, T, U, bW, bX, bY, bZ, b0, b1 int32
	var V, b2, b3, b4, ae, b5, d, b6, aE, aF, b7, b8, af, aG, ag, v int32
	var b9, ca, cb, H, cc, cd, ce, cf, cg, ah, ch, W, ai, aH, aj, aI int32
	var aJ, w, aK, ci, cj, aL, ck, cl, ak, cm, cn, co, cp, al, X, cq int32
	var cr, cs, ct, aM, aN, aO, aP, cu, cv, am, cw, cx, cy, k, l, n int32
	var o, p, q, r, cz, cA, cB, cC, cD, cE, x, cF, cG, cH int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = l0
	t = l1
	A = y
	I = y
	u = y
	Y = y
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	g = y
i:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(g == an) != 0 {
		goto j
	}
	e = Y
k:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	f = I
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	J = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	h = J
	K = t
	L = A
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	d = u
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	ag = K
	v = L
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	H = ag
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 5) != 0 {
		goto z
	}
	ah = H
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	aM = h
	aN = ah
	aO = v
	aP = d
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	am = aM
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 6) != 0 {
		goto F
	}
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	z = aV
	t = a0
	A = aW
	I = aX
	u = aY
	Y = aZ
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = r
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto i
j:
	m.StepsLeft = b - 1
	a9 = Fn2338(m, z, 17839784)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = Y
		r = 0
		goto a
	}
	e = a9
	goto k
l:
	m.StepsLeft = b - 1
	bc = Fn2338(m, t, 17839784)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = e
		r = ao
		goto a
	}
	f = bc
	goto m
n:
	bf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = base.B2i32(bf == 0)
	goto o
p:
	if J != 0 {
		aM = J
		aN = t
		aO = A
		aP = u
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = *(*int32)(unsafe.Add(a, _consts[71]))
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = bj
	K = bi
	L = bh
	goto q
r:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	j = K
	c = 16
	i = 17839784
	ap = Z
J:
	bu = m.G1
	if bu == 2 {
		goto K
	}
	B = Z
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	ar = Z
	C = ap
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	D = C
P:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(B == as) != 0 {
		goto Q
	}
	E = i
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	F = E
	G = D
d:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
	O = F
U:
	bL = m.G1
	if bL != 0 {
		goto V
	}
	P = O + 16
W:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	ab = c
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
aa:
	ax = P
	ay = ab
	ac = O
	az = G
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	aA = ax
	aB = ay
	aC = ac
	aD = az
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	ad = aA
af:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 3) != 0 {
		goto ag
	}
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		k = h
		l = K
		n = L
		o = f
		p = u
		q = e
		r = 2
		goto a
	}
	d = ae
	goto s
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = bq
	c = br
	i = bs
	ap = bt
	goto J
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ae = 0
	goto c
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto L
M:
	aq = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ar = base.B2i32(aq&2 == 0)
	C = aq
	goto N
O:
	if ar != 0 {
		F = i
		G = C
		goto d
	}
	if C&1 == 0 {
		aA = j
		aB = c
		aC = i
		aD = C
		goto ad
	}
	aa = c + 16
	if 320 < uint32(aa) {
		F = i
		G = aa
		goto d
	}
	D = aa
	goto P
Q:
	at = 0
	m.StepsLeft = b - 1
	bE = Fn2668(m, j, 2, at, i, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Q = j
		R = c
		S = i
		T = D
		U = at
		goto b
	}
	E = bE
	goto R
S:
	bH = base.B2i32(c == 0)
	if c == 0 {
		ax = bH
		ay = c
		ac = E
		az = D
		goto ab
	}
	base.MemoryFill(m, E+16, int32(0), c)
	ae = E
	goto c
T:
	au = 0
	m.StepsLeft = b - 1
	bJ = Fn2668(m, j, au, au, F, 20)
	a = m.M
	b = m.StepsLeft
	av = 1
	bK = m.G1
	if bK == av {
		Q = j
		R = c
		S = F
		T = G
		U = av
		goto b
	}
	O = bJ
	goto U
V:
	P = j
	goto W
X:
	aw = 1
	m.StepsLeft = b - 1
	bN = Fn2663(m, aw, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aw {
		Q = P
		R = c
		S = O
		T = G
		U = 2
		goto b
	}
	ab = bN
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = ab
	goto aa
ac:
	ae = ac
	goto c
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[20]))
	ad = bS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2311(m, ad, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		Q = ad
		R = aB
		S = aC
		T = aD
		U = 3
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = d + 16
	if uint32(h) < uint32(L) {
		goto aj
	}
	aF = 4
ak:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if b7&2 == 0 {
		goto al
	}
	af = aE
am:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	aG = af + 12
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	ag = aG
	v = aF
	goto u
aj:
	aF = 2
	goto ak
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = b8
	goto am
v:
	m.StepsLeft = b - 1
	ca = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = h
		l = ag
		n = v
		o = f
		p = d
		q = e
		r = 3
		goto a
	}
	H = ca
	goto w
x:
	m.StepsLeft = b - 1
	Fn3398(m, d, H, 0, h, v, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 4
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	cf = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 5
		goto a
	}
	ah = cf
	goto A
B:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = 0
	if W != 1 {
		goto an
	}
	X = aJ
ao:
	cq = base.I32_rem_u_s(X, ai)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cq))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X+aI))))
	ct = cr | cs
	*(*uint8)(unsafe.Add(a, uint32(X+aH))) = uint8(ct)
e:
	m.StepsLeft = b
	return d
an:
	w = aJ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = w + aH
	ci = base.I32_rem_u_s(w, ai)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ci))))
	aL = w + aI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cl = cj | ck
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cl)
	ak = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ak))))
	cn = base.I32_rem_u_s(w+ak, ai)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cn))))
	cp = cm | co
	*(*uint8)(unsafe.Add(a, uint32(aK+ak))) = uint8(cp)
	al = w + 2
	if W&-2 != al {
		w = al
		goto ap
	}
	if W&1 == 0 {
		goto e
	}
	X = al
	goto ao
D:
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	am = cv
	goto E
F:
	m.StepsLeft = b - 1
	Fn2311(m, am, 16933264, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = am
		l = aN
		n = aO
		o = f
		p = aP
		q = e
		r = 6
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, z, t, A int32
	var I, u, Y, a1, a2, a3, a4, a5, a6, a7, g, a8, an, a9, ba, e int32
	var bb, bc, ao, bd, f, be, bf, J, bg, bh, bi, bj, h, K, L, bk int32
	var Z, bl, bm, bn, bo, bp, N, bq, br, bs, bt, j, c, i, ap, bu int32
	var bv, bw, bx, by, bz, bA, B, bB, aq, ar, C, bC, aa, D, bD, as int32
	var at, bE, bF, E, bG, bH, F, G, bI, au, bJ, av, bK, O, bL, P int32
	var bM, aw, bN, bO, ab, bP, ax, ay, ac, az, bQ, aA, aB, aC, aD, bR int32
	var bS, ad, bT, bU, bV, Q, R, S, T, U, bW, bX, bY, bZ, b0, b1 int32
	var V, b2, b3, b4, ae, b5, d, b6, aE, aF, b7, b8, af, aG, ag, v int32
	var b9, ca, cb, H, cc, cd, ce, cf, cg, ah, ch, W, ai, aH, aj, aI int32
	var aJ, w, aK, ci, cj, aL, ck, cl, ak, cm, cn, co, cp, al, X, cq int32
	var cr, cs, ct, aM, aN, aO, aP, cu, cv, am, cw, cx, cy, k, l, n int32
	var o, p, q, r, cz, cA, cB, cC, cD, cE, x, cF, cG, cH int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = l0
	t = l1
	A = y
	I = y
	u = y
	Y = y
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	g = y
i:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(g == an) != 0 {
		goto j
	}
	e = Y
k:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	f = I
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	J = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	h = J
	K = t
	L = A
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	d = u
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	ag = K
	v = L
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	H = ag
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto x
	}
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 5) != 0 {
		goto z
	}
	ah = H
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	aM = h
	aN = ah
	aO = v
	aP = d
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	am = aM
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 6) != 0 {
		goto F
	}
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	z = aV
	t = a0
	A = aW
	I = aX
	u = aY
	Y = aZ
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = r
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto i
j:
	m.StepsLeft = b - 1
	a9 = Fn2338(m, z, 17839784)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = Y
		r = 0
		goto a
	}
	e = a9
	goto k
l:
	m.StepsLeft = b - 1
	bc = Fn2338(m, t, 17839784)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		k = z
		l = t
		n = A
		o = I
		p = u
		q = e
		r = ao
		goto a
	}
	f = bc
	goto m
n:
	bf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = base.B2i32(bf == 0)
	goto o
p:
	if J != 0 {
		aM = J
		aN = t
		aO = A
		aP = u
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = *(*int32)(unsafe.Add(a, _consts[71]))
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = bj
	K = bi
	L = bh
	goto q
r:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	j = K
	c = 16
	i = 17839784
	ap = Z
J:
	bu = m.G1
	if bu == 2 {
		goto K
	}
	B = Z
L:
	bB = m.G1
	if bB == 0 {
		goto M
	}
	ar = Z
	C = ap
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	D = C
P:
	bD = m.G1
	as = 0
	if base.B2i32(bD == as)|base.B2i32(B == as) != 0 {
		goto Q
	}
	E = i
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	F = E
	G = D
d:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
	O = F
U:
	bL = m.G1
	if bL != 0 {
		goto V
	}
	P = O + 16
W:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	ab = c
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
aa:
	ax = P
	ay = ab
	ac = O
	az = G
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	aA = ax
	aB = ay
	aC = ac
	aD = az
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	ad = aA
af:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 3) != 0 {
		goto ag
	}
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		k = h
		l = K
		n = L
		o = f
		p = u
		q = e
		r = 2
		goto a
	}
	d = ae
	goto s
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = bq
	c = br
	i = bs
	ap = bt
	goto J
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ae = 0
	goto c
K:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto L
M:
	aq = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ar = base.B2i32(aq&2 == 0)
	C = aq
	goto N
O:
	if ar != 0 {
		F = i
		G = C
		goto d
	}
	if C&1 == 0 {
		aA = j
		aB = c
		aC = i
		aD = C
		goto ad
	}
	aa = c + 16
	if 320 < uint32(aa) {
		F = i
		G = aa
		goto d
	}
	D = aa
	goto P
Q:
	at = 0
	m.StepsLeft = b - 1
	bE = Fn2668(m, j, 2, at, i, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Q = j
		R = c
		S = i
		T = D
		U = at
		goto b
	}
	E = bE
	goto R
S:
	bH = base.B2i32(c == 0)
	if c == 0 {
		ax = bH
		ay = c
		ac = E
		az = D
		goto ab
	}
	base.MemoryFill(m, E+16, int32(0), c)
	ae = E
	goto c
T:
	au = 0
	m.StepsLeft = b - 1
	bJ = Fn2668(m, j, au, au, F, 20)
	a = m.M
	b = m.StepsLeft
	av = 1
	bK = m.G1
	if bK == av {
		Q = j
		R = c
		S = F
		T = G
		U = av
		goto b
	}
	O = bJ
	goto U
V:
	P = j
	goto W
X:
	aw = 1
	m.StepsLeft = b - 1
	bN = Fn2663(m, aw, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aw {
		Q = P
		R = c
		S = O
		T = G
		U = 2
		goto b
	}
	ab = bN
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = ab
	goto aa
ac:
	ae = ac
	goto c
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[20]))
	ad = bS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2311(m, ad, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		Q = ad
		R = aB
		S = aC
		T = aD
		U = 3
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = d + 16
	if uint32(h) < uint32(L) {
		goto aj
	}
	aF = 4
ak:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if b7&2 == 0 {
		goto al
	}
	af = aE
am:
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
	aG = af + 12
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	ag = aG
	v = aF
	goto u
aj:
	aF = 2
	goto ak
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = b8
	goto am
v:
	m.StepsLeft = b - 1
	ca = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = h
		l = ag
		n = v
		o = f
		p = d
		q = e
		r = 3
		goto a
	}
	H = ca
	goto w
x:
	m.StepsLeft = b - 1
	Fn3398(m, d, H, 0, h, v, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 4
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	cf = Fn2338(m, d, 17839784)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = h
		l = H
		n = v
		o = f
		p = d
		q = e
		r = 5
		goto a
	}
	ah = cf
	goto A
B:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if W == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = 0
	if W != 1 {
		goto an
	}
	X = aJ
ao:
	cq = base.I32_rem_u_s(X, ai)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cq))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X+aI))))
	ct = cr ^ cs
	*(*uint8)(unsafe.Add(a, uint32(X+aH))) = uint8(ct)
e:
	m.StepsLeft = b
	return d
an:
	w = aJ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = w + aH
	ci = base.I32_rem_u_s(w, ai)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ci))))
	aL = w + aI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cl)
	ak = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ak))))
	cn = base.I32_rem_u_s(w+ak, ai)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cn))))
	cp = cm ^ co
	*(*uint8)(unsafe.Add(a, uint32(aK+ak))) = uint8(cp)
	al = w + 2
	if W&-2 != al {
		w = al
		goto ap
	}
	if W&1 == 0 {
		goto e
	}
	X = al
	goto ao
D:
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	am = cv
	goto E
F:
	m.StepsLeft = b - 1
	Fn2311(m, am, 16933264, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = am
		l = aN
		n = aO
		o = f
		p = aP
		q = e
		r = 6
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, k, p, J, q, K, L, V, W, X, r, Y, Z, a0 int32
	var a1, a2, a3, a4, a5, a6, N, a7, a8, a9, O, aa, P, ab, ac, Q int32
	var h, s, t, u, ba, v, ad, R, ae, w, x, S, bb, af, ag, bc int32
	var bd, g, be, ah, ai, T, aj, ak, al, y, am, an, z, bf, ao, e int32
	var A, ap, aq, ar, as, at, au, av, B, aw, ax, C, D, ay, bg, az int32
	var aA, E, i, F, bh, bi, bj, j, bk, U, G, l, bl, aB, bm, bn int32
	var H, I, bo, n, o, bp, aC, aD, aE, aF, aG, aH, aI, bq, br, bs int32
	var bt, bu, bv, d, bw, bx, by int32
	f = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	k = l0
	p = l1
	J = l2
	q = l3
	K = l4
	L = l5
	V = f
	W = f
	X = f
	r = f
	Y = f
	Z = f
e:
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	N = f
g:
	a7 = m.G1
	if a7 == 0 {
		goto h
	}
	Q = V
	h = W
	s = X
	t = Y
	u = Z
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	w = Q
	x = h
	S = r
k:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(N == af) != 0 {
		goto l
	}
	g = w
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	aj = x
	ak = S
	al = u
o:
	y = g
	am = aj
	an = ak
	z = al
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	as = p
	at = y
	au = am
	av = an
	B = t
r:
	aw = as
	ax = at
	C = au
	D = av
	ay = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto t
	}
	E = aw
	i = ax
	F = ay
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	G = E
	l = i
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(N == 1) != 0 {
		goto x
	}
y:
	bn = m.G1
	if bn == 0 {
		n = G
		o = l
		goto a
	}
	H = G
	I = l
b:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	n = H
	o = I
a:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 48
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = aO
	p = aP
	J = aQ
	q = aR
	K = aS
	L = aT
	V = aU
	W = aV
	X = aZ
	r = aY
	Y = aW
	Z = aX
	goto e
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aI
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 48
	m.StepsLeft = b
	return 0
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	N = a6
	goto g
h:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if a8&4 != 0 {
		goto B
	}
	O = 0
C:
	aa = 40
	P = *(*int32)(unsafe.Add(a, uint32(O+aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(P+8)))
	Q = base.B2i32(uint32(ac) < uint32(ab+aa))
	h = ac
	s = P
	t = O
	u = ab
	goto i
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	O = a9
	goto C
j:
	if Q == 0 {
		goto D
	}
	if uint32(h) <= 39 {
		goto E
	}
	R = h
	ae = r
F:
	w = R + 12
	x = R
	S = ae
	goto k
D:
	y = s
	am = h
	an = r
	z = u
	goto p
E:
	v = h
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = v << 1
	if uint32(v) < 20 {
		v = ad
		goto G
	}
	R = ad
	ae = v
	goto F
l:
	ag = 1
	m.StepsLeft = b - 1
	bc = Fn2766(m, w, ag)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == ag {
		aC = p
		aD = w
		aE = x
		aF = S
		aG = t
		aH = u
		aI = 0
		goto c
	}
	g = bc
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(t+40))) = g
	ah = g + 8
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = g + 4
	T = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = T
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	aj = ai
	ak = ah
	al = T
	goto o
q:
	ao = 40
	*(*int32)(unsafe.Add(a, uint32(y+4))) = z + ao
	e = y + z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e+48))) = A
	ap = e + 44
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(e+ao))) = p
	*(*int32)(unsafe.Add(a, uint32(e+24))) = q
	*(*int32)(unsafe.Add(a, uint32(e+16))) = A
	aq = e + 12
	*(*int32)(unsafe.Add(a, uint32(aq))) = 2
	*(*int32)(unsafe.Add(a, uint32(e+36))) = L
	*(*int32)(unsafe.Add(a, uint32(e+32))) = A
	*(*int32)(unsafe.Add(a, uint32(e+28))) = K
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[73]))))
	as = ar
	at = ap
	au = ar + 17844480
	av = A
	B = aq
	goto r
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aA = az - 67
	E = base.B2i32(19 < uint32(aA))
	i = aA
	F = az
	goto u
v:
	if E != 0 {
		H = E
		I = i
		goto b
	}
	bi = base.B2i32(int32(1)<<(uint(i)%32)&590113 == 0)
	if int32(1)<<(uint(i)%32)&590113 == 0 {
		H = bi
		I = i
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B+24)))
	j = *(*int32)(unsafe.Add(a, uint32(D+bj)))
	bk = base.B2i32(j == 0)
	if j == 0 {
		n = bk
		o = j
		goto a
	}
	U = j & 3
	if U != 0 {
		n = U
		o = j
		goto a
	}
	G = U
	l = j
	goto w
x:
	m.StepsLeft = b - 1
	Fn2721(m, k, l)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bm = m.G1
	if bm == aB {
		aC = G
		aD = l
		aE = C
		aF = D
		aG = B
		aH = F
		aI = aB
		goto c
	}
	goto y
z:
	if F != 0 {
		n = H
		o = I
		goto a
	}
	m.StepsLeft = b
	return B
A:
	aw = n
	ax = o
	C = C + 1
	D = D + 4
	ay = F
	goto s
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, n, O, P, Q, g, u, o, v, w, as, at, R, bd int32
	var be, bf, bg, bh, bi, bj, p, bk, au, av, q, j, bl, bm, r, x int32
	var bn, aw, ax, S, bo, bp, bq, br, bs, T, bt, bu, U, ay, bv, bw int32
	var bx, by, bz, bA, bB, V, bC, bD, az, h, aA, bE, aB, bF, bG, bH int32
	var aC, bI, bJ, bK, bL, aD, bM, bN, aE, bO, bP, bQ, bR, bS, bT, W int32
	var bU, bV, bW, aF, bX, e, bY, bZ, b0, y, X, aG, aH, k, s, z int32
	var l, t, b1, A, Y, Z, B, C, b2, aa, b3, b4, i, b5, aI, ab int32
	var aJ, aK, aL, D, E, b6, aM, ac, aN, ad, aO, b7, aP, ae, aQ, aR int32
	var aS, aT, af, ag, F, ah, ai, aj, b8, b9, ca, ak, cb, al, am, an int32
	var ao, ap, aq, cc, cd, ce, G, H, I, J, K, L, N, cf, cg, ch int32
	var ci, cj, ck, d, cl, cm, cn int32
	var co, aU, aV, ar int64
	f = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	n = l0
	O = l1
	P = l2
	Q = l3
	g = l4
	u = l5
	o = f
	v = f
	w = f
	as = f
	at = f
	R = f
f:
	bd = m.G1
	if bd == 2 {
		goto g
	}
	p = f
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	q = as
	j = at
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	r = u
	x = R
l:
	bn = m.G1
	aw = 0
	if base.B2i32(bn == aw)|base.B2i32(p == aw) != 0 {
		goto m
	}
	e = w
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	k = r
	s = o
	z = v
	l = q
	t = x
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	B = k
	C = z
r:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	i = s
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aJ = B
	aK = C
v:
	aL = aJ
	D = i
	E = aK
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	aQ = aL
	aR = D
	aS = E
	aT = e
y:
	af = aQ
	ag = aR
	F = aS
	ah = aT
	ai = l
	aj = t
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ak = af
B:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	al = ak
	am = ag
	an = F
	ao = ah
	ap = ai
	aq = aj
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 48
	a0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = a1
	O = bc
	P = a2
	Q = a3
	g = a4
	u = a5
	o = a6
	v = a7
	w = a8
	as = a9
	at = ba
	R = bb
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = N
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = L
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 48
	m.StepsLeft = b
	return 0
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = bj
	goto h
i:
	au = m.G0
	av = au - 16
	m.G0 = av
	q = au
	j = av
	goto j
k:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
		bm = *(*int32)(unsafe.Add(a, _consts[9]))
		r = bm
		x = 0
		goto l
	}
	af = u
	ag = o
	F = 0
	ah = w
	ai = q
	aj = R
	goto z
m:
	ax = 4
	S = 0
	bo = m.G1
	if bo == 2 {
		goto G
	}
	U = r
	ay = S
	aU = 0
H:
	bv = m.G1
	if bv == 2 {
		goto I
	}
	V = S
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	h = ay
	aA = S
	ar = aU
L:
	bE = m.G1
	if bE == 0 {
		goto M
	}
N:
	bH = m.G1
	aC = 0
	if base.B2i32(bH == aC)|base.B2i32(V == aC) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
R:
	bK = m.G1
	if bK == 0 {
		goto S
	}
T:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(V == 1) != 0 {
		goto U
	}
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		G = r
		H = o
		I = v
		J = w
		K = q
		L = x
		N = 0
		goto a
	}
	e = aF
	goto n
G:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	co = *(*int64)(unsafe.Add(a, uint32(T)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = bt
	ay = bu
	aU = co
	goto H
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aE
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ar
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	aF = 0
	goto c
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = bB
	goto J
K:
	bD = m.G0
	az = bD - 16
	m.G0 = az
	aV = base.I64_extend_i32_u(ax) * base.I64_extend_i32_u(g)
	h = az
	aA = base.B2i32(int64(uint64(aV)>>32) == 0)
	ar = aV
	goto L
M:
	if aA != 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	if aB != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	goto N
X:
	bF = *(*int32)(unsafe.Add(a, uint32(aB+552)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+12))))
	if bG&32 != 0 {
		goto T
	}
	goto Y
O:
	m.StepsLeft = b - 1
	Fn2655(m, U, 16782428, h)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aE = 0
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = h + 16
	aF = base.I32_wrap_i64(ar)
	goto c
U:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bM = m.G1
	if bM == aD {
		aE = aD
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if bZ&4 != 0 {
		goto Z
	}
	y = x
aa:
	if 2147483647 <= uint32(e) {
		al = r
		am = o
		an = v
		ao = e
		ap = q
		aq = y
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(X+8)))
	k = aH
	s = base.B2i32(uint32(aH) < uint32(e+aG))
	z = aG
	l = X
	t = y
	goto p
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	y = b0
	goto aa
q:
	if s == 0 {
		goto ab
	}
	if uint32(k) < uint32(e) {
		goto ac
	}
	Z = k
ad:
	B = Z
	C = Z + 12
	goto r
ab:
	aL = k
	D = l
	E = z
	goto w
ac:
	A = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1073741823 <= uint32(A) {
		al = A
		am = s
		an = z
		ao = e
		ap = l
		aq = t
		goto b
	}
	Y = A << 1
	if uint32(Y) < uint32(e) {
		A = Y
		goto ae
	}
	Z = Y
	goto ad
s:
	aa = 1
	m.StepsLeft = b - 1
	b3 = Fn2766(m, C, aa)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aa {
		G = B
		H = s
		I = C
		J = e
		K = l
		L = t
		N = aa
		goto a
	}
	i = b3
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(t+32))) = i
	*(*int32)(unsafe.Add(a, uint32(i+8))) = B
	aI = i + 4
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = ab
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	aJ = aI
	aK = ab
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = E + e
	aM = D + E + 12
	ac = aM
	aN = g
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad + aO
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	aP = ac + aO
	ae = aN - 1
	if ae != 0 {
		ac = aP
		aN = ae
		goto af
	}
	aQ = aP
	aR = ad
	aS = aM
	aT = ae
	goto y
A:
	m.StepsLeft = b - 1
	b9 = Fn3465(m, n, O, P, Q, g, F)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		G = af
		H = ag
		I = F
		J = ah
		K = ai
		L = aj
		N = 2
		goto a
	}
	ak = b9
	goto B
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return ak
D:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		G = al
		H = am
		I = an
		J = ao
		K = ap
		L = aq
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cs, ct, cu, cv, cw, h, cx, cy, cz, cA, cB, cC, cD, cE, c int32
	var i, j, H, a7, a8, I, a9, cF, cG, cH, cI, cJ, cK, cL, p, cM int32
	var cN, ba, cO, bb, v, Q, q, cP, bc, cQ, R, ap, cR, bd, aq, ar int32
	var cS, be, cT, cU, w, cV, bf, bg, r, bh, cW, cX, cY, k, x, cZ int32
	var bi, c0, s, c1, c2, c3, c4, c5, d, c6, c7, c8, c9, da, db, dc int32
	var dd, de, J, S, as, K, bj, bk, bl, bm, bn, df, dg, dh, di, dj int32
	var dk, dl, T, dm, dn, at, bo, do, au, dp, bp, av, aw, U, ax, ay int32
	var dq, bq, br, dr, ds, l, dt, du, V, dv, dw, bs, dx, dy, dz, dA int32
	var dB, dC, dD, az, aA, aB, dE, dF, dG, dH, dI, dJ, e, dK, dL, dM int32
	var bt, dN, dO, dP, bu, dQ, dR, dS, dT, dU, bv, dV, dW, L, bw, dX int32
	var dY, dZ, d0, d1, d2, d3, bx, d4, by, W, aC, d5, bz, bA, d6, d7 int32
	var X, d8, bB, d9, ea, aD, eb, ec, ed, ee, ef, eg, bC, eh, ei, ej int32
	var bD, ek, Y, el, em, y, en, eo, ep, eq, er, f, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, N, Z, aE, O, bE, bF, bG, bH, bI, eB, eC int32
	var eD, eE, eF, eG, eH, aa, eI, eJ, aF, bJ, eK, aG, eL, bK, aH, aI int32
	var ab, aJ, aK, eM, bL, bM, eN, eO, n, eP, eQ, ac, eR, eS, bN, eT int32
	var eU, eV, eW, eX, eY, eZ, aL, aM, aN, e0, e1, e2, e3, e4, e5, g int32
	var e6, e7, e8, e9, ad, ae, af, bO, fa, ag, aO, ah, bP, bQ, fb, bR int32
	var fc, bS, fd, z, P, ai, fe, bT, ff, aP, fg, fh, fi, fj, fk, aQ int32
	var fl, fm, fn, t, aR, aS, fo, fp, fq, fr, fs, ft, fu, aT, fv, bU int32
	var fw, fx, u, fy, aU, fz, aV, bV, bW, bX, bY, bZ, b0, b1, aj, b2 int32
	var fA, fB, b3, fC, b4, fD, fE, b5, b6, b7, b8, fF, fG, fH, fI, fJ int32
	var fK, aW, fL, fM, fN, b9, fO, aX, fP, fQ, ca, cb, ak, cc, fR, aY int32
	var cd, al, aZ, ce, cf, a0, cg, ch, a1, ci, cj, a2, ck, cl, fS, a3 int32
	var am, a4, fT, fU, cm, cn, co, fV, fW, an, ao, fX, fY, fZ, cp, a5 int32
	var a6, f0, f1, f2, cq, f3, A, B, C, D, E, F, f4, f5, f6, f7 int32
	var f8, f9, o, ga, gb, gc int32
	var cr int64
	G = 0
	cs = m.G1
	if cs == 2 {
		goto r
	}
	c = l0
	i = l1
	j = l2
	H = l3
	a7 = G
	a8 = G
	I = G
	a9 = G
s:
	cF = m.G1
	if cF == 2 {
		goto t
	}
	p = G
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	v = a7
	Q = a8
	q = a9
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	R = v
	ap = Q
y:
	cR = m.G1
	if R != 0 {
		goto z
	}
	bd = 1
A:
	if bd != 0 {
		goto B
	}
	r = R
	bh = ap
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	k = bh
	x = I
E:
	cZ = m.G1
	if x != 0 {
		goto F
	}
	bi = 1
G:
	if bi != 0 {
		goto H
	}
I:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(p == 2) != 0 {
		goto J
	}
	Y = x
K:
	el = m.G1
	if el == 0 {
		goto L
	}
M:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(p == 3) != 0 {
		goto N
	}
O:
	ad = r
	ae = k
	af = Y
b:
	if H != 0 {
		goto P
	}
	bO = 0
Q:
	fa = m.G1
	if fa != 0 {
		goto R
	}
	ag = bO
S:
	aO = c
	ah = i
	bP = ad
	bQ = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = m.G1
	if fb == 0 {
		goto U
	}
	z = aO
	P = bP
	ai = bQ
V:
	fe = m.G1
	if P != 0 {
		goto W
	}
	bT = 1
X:
	if bT != 0 {
		goto Y
	}
	ak = P
	cc = ai
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	am = ak
	a4 = cc
ab:
	fT = m.G1
	if fT == 0 {
		goto ac
	}
	an = am
	ao = a4
ad:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(p == 5) != 0 {
		goto ae
	}
	cp = ao
af:
	a5 = an
	a6 = cp
i:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
ah:
	f3 = m.G1
	if f3 == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cx
	i = cE
	j = cy
	H = cz
	a7 = cA
	a8 = cB
	I = cC
	a9 = cD
	goto s
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = F
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = q
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 32
	m.StepsLeft = b
	return
t:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	p = cL
	goto u
v:
	cN = m.G0
	ba = cN - 16
	m.G0 = ba
	cO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(cO - -64)))
	v = bb
	Q = base.B2i32(bb == 0)
	q = ba
	goto w
x:
	if Q != 0 {
		ad = v
		ae = Q
		af = I
		goto b
	}
	bc = base.B2i32(i < v)
	if i < v {
		ad = v
		ae = bc
		af = I
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[74]))
	R = cQ
	ap = bc
	goto y
z:
	bd = cR
	goto A
B:
	aq = R
	ar = ap
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	be = 0
	if base.B2i32(cS == be)|base.B2i32(p == be) != 0 {
		goto al
	}
	w = aq
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	bg = ar
ao:
	r = w
	bh = bg
	goto C
al:
	m.StepsLeft = b - 1
	cT = Fn5582(m, 16864794, 5)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		A = c
		B = i
		C = aq
		D = ar
		E = I
		F = 0
		goto a
	}
	w = cT
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	bf = base.B2i32(w == 0)
	if w == 0 {
		aq = w
		ar = bf
		goto ak
	}
	bg = bf
	goto ao
D:
	cX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+52)))
	k = cY
	x = base.B2i32(j != r)
	goto E
F:
	bi = cZ
	goto G
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
aq:
	dO = m.G1
	if dO == 0 {
		ad = r
		ae = k
		af = x
		goto b
	}
	goto I
ap:
	s = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	J = c
	S = k
	as = 16874808
	K = s
	bj = s
	bk = s
	bl = s
	bm = s
	bn = s
as:
	df = m.G1
	if df == 2 {
		goto at
	}
	T = s
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	av = bj
	aw = bk
	U = bl
	ax = bm
	ay = bn
aw:
	dq = m.G1
	bq = 0
	if base.B2i32(dq == bq)|base.B2i32(T == bq) != 0 {
		goto ax
	}
	l = K
ay:
	dt = m.G1
	if dt == 0 {
		goto az
	}
	V = S
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
aC:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(T == 1) != 0 {
		goto aD
	}
c:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(T == 2) != 0 {
		goto aE
	}
aF:
	dA = m.G1
	if dA == 0 {
		goto d
	}
aG:
	dB = m.G1
	if dB == 0 {
		goto aH
	}
d:
	dD = m.G1
	if dD == 0 {
		goto aI
	}
j:
	bt = 1
	dN = m.G1
	if dN == bt {
		A = c
		B = i
		C = r
		D = k
		E = x
		F = bt
		goto a
	}
	goto aq
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	da = *(*int32)(unsafe.Add(a, uint32(d)+20))
	db = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = c6
	S = de
	as = c7
	K = c8
	bj = c9
	bk = da
	bl = db
	bm = dc
	bn = dd
	goto as
e:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aB
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 36
	goto j
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	T = dl
	goto au
av:
	dn = m.G0
	at = dn - 16
	m.G0 = at
	bo = J + 12
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	au = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	dp = Fn3669(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = K
	if au != 6 {
		goto aJ
	}
	bp = 0
aK:
	av = au
	aw = at
	U = bo
	ax = bp
	ay = dp
	goto aw
aJ:
	bp = au
	goto aK
ax:
	br = 0
	m.StepsLeft = b - 1
	dr = Fn2310(m, ax, ay, S, -1, br, as, K)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		az = S
		aA = K
		aB = br
		goto e
	}
	l = dr
	goto ay
az:
	switch av {
	case 0:
		goto aG
	default:
		goto d
	case 2:
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(du))) = l
	V = base.B2i32(l == 0)
	goto aA
aB:
	if V != 0 {
		goto c
	}
	if l&3 != 0 {
		goto c
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2721(m, J, l)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dx = m.G1
	if dx == bs {
		az = V
		aA = l
		aB = bs
		goto e
	}
	goto c
aE:
	m.StepsLeft = b - 1
	Fn2466(m, l)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		az = V
		aA = l
		aB = 2
		goto e
	}
	goto aF
aH:
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 6
	goto d
aI:
	m.G0 = aw + 16
	goto j
J:
	bu = 0
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	L = j
	bw = bu
aM:
	dX = m.G1
	if dX == 2 {
		goto aN
	}
	bx = bu
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	W = L
	aC = bw
aQ:
	d5 = m.G1
	bz = 0
	if base.B2i32(d5 == bz)|base.B2i32(bx == bz) != 0 {
		goto aR
	}
	X = W
aS:
	d8 = m.G1
	if d8 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ek = m.G1
	if ek == 1 {
		A = c
		B = i
		C = r
		D = k
		E = x
		F = 2
		goto a
	}
	Y = bD
	goto K
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bv)))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	L = dV
	bw = dW
	goto aM
aU:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = W
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aC
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bD = 0
	goto k
aN:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bx = d3
	goto aO
aP:
	if 170 < uint32(L) {
		goto aV
	}
	by = L
aW:
	W = by
	aC = 0
	goto aQ
aV:
	by = int32(uint32(L) >> 4)
	goto aW
aR:
	bA = 0
	m.StepsLeft = b - 1
	d6 = Fn5573(m, W, bA)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aU
	}
	X = d6
	goto aS
aT:
	if X == 0 {
		aD = aC
		goto l
	}
	bB = X + 12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if d9&32 == 0 {
		aD = bB
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bB)))
	aD = ea
l:
	bD = aD
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	goto M
N:
	y = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	N = c
	Z = k
	aE = 16874841
	O = q
	bE = y
	bF = y
	bG = y
	bH = y
	bI = y
aY:
	eB = m.G1
	if eB == 2 {
		goto aZ
	}
	aa = y
a0:
	eI = m.G1
	if eI == 0 {
		goto a1
	}
	aH = bE
	aI = bF
	ab = bG
	aJ = bH
	aK = bI
a2:
	eM = m.G1
	bL = 0
	if base.B2i32(eM == bL)|base.B2i32(aa == bL) != 0 {
		goto a3
	}
	n = O
a4:
	eP = m.G1
	if eP == 0 {
		goto a5
	}
	ac = Z
a6:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
a8:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aa == 1) != 0 {
		goto a9
	}
f:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aa == 2) != 0 {
		goto ba
	}
bb:
	eW = m.G1
	if eW == 0 {
		goto g
	}
bc:
	eX = m.G1
	if eX == 0 {
		goto bd
	}
g:
	eZ = m.G1
	if eZ == 0 {
		goto be
	}
m:
	e9 = m.G1
	if e9 == 1 {
		A = c
		B = i
		C = r
		D = k
		E = Y
		F = 3
		goto a
	}
	goto O
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 36
	er = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	et = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = es
	Z = eA
	aE = et
	O = eu
	bE = ev
	bF = ew
	bG = ex
	bH = ey
	bI = ez
	goto aY
h:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = aN
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 36
	goto m
aZ:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aa = eH
	goto a0
a1:
	eJ = m.G0
	aF = eJ - 16
	m.G0 = aF
	bJ = N + 12
	eK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aG = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.StepsLeft = b - 1
	eL = Fn3669(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = O
	if aG != 6 {
		goto bf
	}
	bK = 0
bg:
	aH = aG
	aI = aF
	ab = bJ
	aJ = bK
	aK = eL
	goto a2
bf:
	bK = aG
	goto bg
a3:
	bM = 0
	m.StepsLeft = b - 1
	eN = Fn2310(m, aJ, aK, Z, -1, bM, aE, O)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aL = Z
		aM = O
		aN = bM
		goto h
	}
	n = eN
	goto a4
a5:
	switch aH {
	case 0:
		goto bc
	default:
		goto g
	case 2:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = n
	ac = base.B2i32(n == 0)
	goto a6
a7:
	if ac != 0 {
		goto f
	}
	if n&3 != 0 {
		goto f
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2721(m, N, n)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eT = m.G1
	if eT == bN {
		aL = ac
		aM = n
		aN = bN
		goto h
	}
	goto f
ba:
	m.StepsLeft = b - 1
	Fn2466(m, n)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aL = ac
		aM = n
		aN = 2
		goto h
	}
	goto bb
bd:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 6
	goto g
be:
	m.G0 = aI + 16
	goto m
P:
	bO = 6
	goto Q
R:
	ag = af
	goto S
U:
	bR = aO + 8
	fc = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = fc + 188
	fd = *(*int32)(unsafe.Add(a, uint32(bS)))
	z = bR
	P = fd
	ai = bS
	goto V
W:
	bT = fe
	goto X
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(p == 4) != 0 {
		goto bh
	}
	aX = P
bi:
	fP = m.G1
	if fP == 0 {
		goto bj
	}
	cb = ai
bk:
	ak = aX
	cc = cb
	goto Z
bh:
	aP = 0
	fg = m.G1
	if fg == 2 {
		goto bl
	}
	t = 8
	aR = aP
	aS = aP
bm:
	fo = m.G1
	if fo == 2 {
		goto bn
	}
	aT = aP
bo:
	fv = m.G1
	bU = 0
	if base.B2i32(fv == bU)|base.B2i32(aT == bU) != 0 {
		goto bp
	}
	u = aS
bq:
	fy = m.G1
	if fy == 0 {
		goto br
	}
	aU = aR
bs:
	fz = m.G1
	if fz == 0 {
		goto bt
	}
	aj = t
	b2 = aU
bu:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aT == 1) != 0 {
		goto bv
	}
	b4 = aj
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
n:
	fE = m.G1
	if fE == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fO = m.G1
	if fO == 1 {
		A = z
		B = ah
		C = P
		D = ai
		E = ag
		F = 4
		goto a
	}
	aX = b9
	goto bi
bl:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	t = fl
	aR = fm
	aS = fn
	goto bm
p:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = b8
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = b5
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b7
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	b9 = 0
	goto o
bn:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	aT = fu
	goto bo
bp:
	m.StepsLeft = b - 1
	fw = Fn2731(m, 16)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		b5 = t
		b6 = aR
		b7 = aS
		b8 = 0
		goto p
	}
	u = fw
	goto bq
br:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(u))) = cr
	aU = base.B2i32(t <= 0)
	goto bs
bt:
	if aU != 0 {
		goto n
	}
	aV = 2
	bV = int32(uint32(t) >> 3)
	bW = bV | int32(uint32(int32(uint32(t)>>(uint(aV)%32))|t|bV)>>(uint(aV)%32))
	bX = 4
	bY = bW | int32(uint32(bW)>>(uint(bX)%32))
	bZ = bY | int32(uint32(bY)>>8)
	b0 = int32(uint32(bZ) >> 16)
	b1 = (bZ|b0)<<(uint(aV)%32) + bX
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	aj = b1
	b2 = b0
	goto bu
bv:
	m.StepsLeft = b - 1
	fB = Fn2663(m, aj, 8)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	fC = m.G1
	if fC == b3 {
		b5 = aj
		b6 = b2
		b7 = u
		b8 = b3
		goto p
	}
	b4 = fB
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b4
	goto n
by:
	b9 = u
	goto o
bj:
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	ca = fQ + 188
	*(*int32)(unsafe.Add(a, uint32(ca))) = aX
	cb = ca
	goto bk
aa:
	aY = 0
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cd <= aY {
		a3 = aY
		goto q
	}
	if 170 < uint32(j) {
		goto bz
	}
	al = j
bA:
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	ce = 1
	cf = cd - ce
	a0 = al & cf
	cg = *(*int32)(unsafe.Add(a, uint32(aZ+a0<<3)))
	if al != int32(uint32(cg)>>(uint(ce)%32)) {
		goto bB
	}
	cl = a0
bC:
	fS = *(*int32)(unsafe.Add(a, uint32(aZ+cl<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = fS
	a3 = 1
q:
	am = base.B2i32(a3 == 0)
	a4 = ag
	goto ab
bz:
	al = int32(uint32(j) >> 4)
	goto bA
bB:
	ch = a0
	a1 = 1
	ci = cg
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci&1 == 0 {
		a3 = aY
		goto q
	}
	cj = 1
	a2 = (ch + a1) & cf
	ck = *(*int32)(unsafe.Add(a, uint32(aZ+a2<<3)))
	if al != int32(uint32(ck)>>(uint(cj)%32)) {
		ch = a2
		a1 = a1 + cj
		ci = ck
		goto bD
	}
	cl = a2
	goto bC
ac:
	if am == 0 {
		goto bE
	}
	co = a4
bF:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+188)))
	an = fW
	ao = co
	goto ad
bE:
	fU = base.B2i32(H == 0)
	if H == 0 {
		a5 = am
		a6 = fU
		goto i
	}
	cm = 6
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cn != 0 {
		a5 = cn
		a6 = cm
		goto i
	}
	co = cm
	goto bF
ae:
	m.StepsLeft = b - 1
	fY = Fn5613(m, an, j, ao)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		A = z
		B = ah
		C = an
		D = ao
		E = ag
		F = 5
		goto a
	}
	cp = fY
	goto af
ag:
	f1 = *(*int32)(unsafe.Add(a, uint32(z)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+112)))
	cq = ah - 1
	if cq != 0 {
		aO = f2
		ah = cq
		bP = a5
		bQ = a6
		goto T
	}
	goto ah
ai:
	m.G0 = q + 16
	goto aj
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bd, be, bf, bg, bh, w, bi, bj, bk, bl, bm, d, c, aA, aB int32
	var aC, bn, bo, bp, bq, br, bs, bt, f, bu, Z, aa, bv, aD, ab, bw int32
	var ac, ad, aE, bx, g, h, p, by, bz, aF, s, bA, bB, bC, bD, bE int32
	var t, bF, bG, bH, bI, bJ, bK, q, u, aG, aH, aI, aJ, bL, bM, bN int32
	var bO, bP, bQ, bR, aK, bS, aL, bT, bU, aM, aN, aO, bV, bW, aP, bX int32
	var ae, af, ag, x, aQ, bY, bZ, aR, b0, b1, aS, b2, b3, aT, ah, b4 int32
	var b5, b6, b7, b8, b9, ca, v, cb, cc, cd, aU, ce, ai, cf, I, cg int32
	var ch, aV, ci, aj, cj, J, ck, ak, cl, cm, cn, co, cp, K, cq, cr int32
	var cs, ct, y, L, al, am, cu, cv, cw, cx, cy, cz, cA, N, cB, aW int32
	var cC, cD, r, cE, O, cF, aX, aY, an, cG, cH, aZ, cI, ao, cJ, ap int32
	var cK, cL, cM, aq, ar, as, at, cN, cO, cP, cQ, cR, cS, P, cT, cU int32
	var cV, au, cW, av, cX, z, cY, a0, cZ, c0, Q, A, B, c1, c2, c3 int32
	var R, c4, a1, c5, c6, S, T, c7, c8, c9, aw, da, C, D, a2, a3 int32
	var a4, db, a5, dc, dd, U, E, F, de, df, dg, V, dh, a6, di, dj int32
	var W, X, dk, dl, dm, ax, dn, Y, ay, a7, az, a8, a9, do, dp, dq int32
	var ba, bb, dr, bc, e, ds, i, j, k, l, n, o, dt, du, dv, dw int32
	var dx, dy, G, dz, dA, dB int32
	H = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	d = l0
	c = l1
	aA = H
	aB = H
	aC = H
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	f = H
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	Z = aA
	aa = aB
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	g = Z
	h = aa
	p = aC
n:
	by = m.G1
	if by == 0 {
		goto o
	}
p:
	bz = m.G1
	aF = 0
	if base.B2i32(bz == aF)|base.B2i32(f == aF) != 0 {
		goto q
	}
	ai = d
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	I = ai
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	aj = I
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	J = aj
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	av = J
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	z = av
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	Q = g
	A = h
	B = p
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	R = Q
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	S = z
	T = c
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	aw = S
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	C = aw
	D = T
	a2 = R
	a3 = A
	a4 = B
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	U = a2
	E = a3
	F = a4
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	V = U
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	W = C
	X = D
R:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	ax = W
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	Y = ax
	ay = X
	a7 = V
	az = E
	a8 = F
V:
	a9 = 0
	do = m.G1
	if base.B2i32(do == a9)|base.B2i32(f == 7) != 0 {
		goto W
	}
	ba = Y
X:
	if ba != 0 {
		goto Y
	}
	bb = -1
Z:
	dr = m.G1
	if dr != 0 {
		goto aa
	}
	bc = bb
ab:
	e = bc
a:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bi
	c = bm
	aA = bj
	aB = bk
	aC = bl
	goto h
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = o
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	m.StepsLeft = b
	return 0
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto j
k:
	Z = base.B2i32(d == c)
	aa = 0
	goto l
m:
	if Z != 0 {
		e = aa
		goto a
	}
	aD = 1
	if c == 0 {
		e = aD
		goto a
	}
	if c&3 != 0 {
		e = aD
		goto a
	}
	ab = -1
	if d == 0 {
		e = ab
		goto a
	}
	if d&3 != 0 {
		e = ab
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = 31
	ad = bw & ac
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = base.B2i32(ad != aE&ac)
	if ad != aE&ac {
		e = ab
		goto a
	}
	g = ad - 4
	h = 1
	p = bx
	goto n
o:
	switch g {
	case 0:
		J = d
		goto x
	case 1:
	default:
		Y = d
		ay = c
		a7 = g
		az = h
		a8 = p
		goto V
	case 6:
		I = d
		goto t
	case 10:
		C = d
		D = c
		a2 = g
		a3 = h
		a4 = p
		goto L
	case 11:
		z = d
		goto B
	case 16:
		e = h
		goto a
	}
	goto p
q:
	s = 0
	bA = m.G1
	if bA == 2 {
		goto ad
	}
	q = c
	u = d
	aG = s
	aH = s
	aI = s
	aJ = s
ae:
	bL = m.G1
	if bL == 2 {
		goto af
	}
	aK = s
ag:
	bS = m.G1
	if bS != 0 {
		goto ah
	}
	aL = q + 12
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bT&32 != 0 {
		goto ai
	}
	aM = aL
aj:
	aN = u + 12
	aO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bV&32 != 0 {
		goto ak
	}
	aP = aN
al:
	bX = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ae = aO
	af = aM
	ag = aP
	x = 1
	aQ = base.B2i32(aO != bX)
am:
	bY = m.G1
	if aQ&base.B2i32(bY == 0) != 0 {
		ah = x
		goto e
	}
	bZ = m.G1
	aR = 0
	if base.B2i32(bZ == aR)|base.B2i32(aK == aR) != 0 {
		goto an
	}
	aS = q
ao:
	b2 = m.G1
	if b2 == 0 {
		goto ap
	}
	aT = x
aq:
	ah = aT
e:
	b4 = m.G1
	if b4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		i = d
		j = c
		k = g
		l = h
		n = p
		o = 0
		goto b
	}
	ai = aU
	goto r
ad:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	q = bF
	u = bG
	aG = bK
	aH = bH
	aI = bI
	aJ = bJ
	goto ae
as:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aU = 0
	goto f
af:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aK = bR
	goto ag
ah:
	ae = aG
	af = aH
	ag = aI
	x = aJ
	aQ = s
	goto am
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bU
	goto aj
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = bW
	goto al
an:
	m.StepsLeft = b - 1
	b0 = Fn5324(m, q, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto as
	}
	aS = b0
	goto ao
ap:
	if aS == 0 {
		ah = x
		goto e
	}
	m.StepsLeft = b - 1
	b3 = Fn7101(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(b3 != 0)
	goto aq
ar:
	aU = ah
	goto f
s:
	m.StepsLeft = b
	return ai
u:
	m.StepsLeft = b - 1
	ch = Fn1609(m, c, I)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ci = m.G1
	if ci == aV {
		i = I
		j = c
		k = g
		l = h
		n = p
		o = aV
		goto b
	}
	aj = ch
	goto v
w:
	m.StepsLeft = b
	return aj >> 1
y:
	ak = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	y = c
	L = J
	al = ak
	am = ak
au:
	cu = m.G1
	if cu == 2 {
		goto av
	}
	N = ak
aw:
	cB = m.G1
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(N == aW) != 0 {
		goto ax
	}
	r = al
ay:
	cE = m.G1
	if cE != 0 {
		goto az
	}
	O = base.B2i32(r == 2)
aA:
	cF = m.G1
	if cF == 0 {
		goto aB
	}
	an = y
aC:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(N == 1) != 0 {
		goto aD
	}
	ao = an
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	ap = ao
aG:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
aI:
	cM = m.G1
	if cM == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cW = m.G1
	if cW == 1 {
		i = J
		j = c
		k = g
		l = h
		n = p
		o = 2
		goto b
	}
	av = au
	goto z
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	y = cq
	L = ct
	al = cr
	am = cs
	goto au
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = at
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	au = 0
	goto c
av:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	N = cA
	goto aw
ax:
	m.StepsLeft = b - 1
	cC = Fn3880(m, y, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aq = y
		ar = al
		as = am
		at = 0
		goto d
	}
	r = cC
	goto ay
az:
	O = am
	goto aA
aB:
	if O != 0 {
		ap = y
		goto aG
	}
	aX = 0
	aY = base.B2i32(r&1 == aX)
	if aY != aX {
		an = aY
		goto aC
	}
	au = r >> 1
	goto c
aD:
	m.StepsLeft = b - 1
	cH = Fn3881(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		aq = an
		ar = r
		as = O
		at = aZ
		goto d
	}
	ao = cH
	goto aE
aF:
	au = ao
	goto c
aH:
	m.StepsLeft = b - 1
	Fn1734(m, ap, L)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = ap
		ar = r
		as = O
		at = 2
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return av
C:
	a0 = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z+a0)))
	Q = c0
	A = 1
	B = cZ
	goto D
E:
	m.StepsLeft = b - 1
	c2 = Fn3481(m, Q, B)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = z
		j = c
		k = Q
		l = A
		n = B
		o = 3
		goto b
	}
	R = c2
	goto F
G:
	if R != 0 {
		e = A
		goto a
	}
	a1 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z+a1)))
	S = c6
	T = c5
	goto H
I:
	m.StepsLeft = b - 1
	c8 = Fn3481(m, S, T)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = S
		j = T
		k = R
		l = A
		n = B
		o = 4
		goto b
	}
	aw = c8
	goto J
K:
	m.StepsLeft = b
	return base.B2i32(aw != 0)
M:
	a5 = 8
	dc = *(*int32)(unsafe.Add(a, uint32(D+a5)))
	dd = *(*int32)(unsafe.Add(a, uint32(C+a5)))
	U = dd
	E = 1
	F = dc
	goto N
O:
	m.StepsLeft = b - 1
	df = Fn3481(m, U, F)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = C
		j = D
		k = U
		l = E
		n = F
		o = 5
		goto b
	}
	V = df
	goto P
Q:
	if V != 0 {
		e = E
		goto a
	}
	a6 = 12
	di = *(*int32)(unsafe.Add(a, uint32(D+a6)))
	dj = *(*int32)(unsafe.Add(a, uint32(C+a6)))
	W = dj
	X = di
	goto R
S:
	m.StepsLeft = b - 1
	dl = Fn3481(m, W, X)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = W
		j = X
		k = V
		l = E
		n = F
		o = 6
		goto b
	}
	ax = dl
	goto T
U:
	m.StepsLeft = b
	return base.B2i32(ax != 0)
W:
	m.StepsLeft = b - 1
	dp = Fn4828(m, Y, ay)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = Y
		j = ay
		k = a7
		l = az
		n = a8
		o = 7
		goto b
	}
	ba = dp
	goto X
Y:
	bb = a9
	goto Z
aa:
	bc = az
	goto ab
ac:
	m.StepsLeft = b
	return e
}
func Fn3687(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bZ, b0, b1, b2, b3, s, b4, b5, b6, b7, b8, b9, c, aJ, aK int32
	var ab, ac, t, ca, cb, cc, cd, ce, cf, cg, g, ch, aL, aM, ad, e int32
	var ci, aN, cj, ck, ae, cl, aO, aP, cm, z, J, f, cn, aQ, co, aR int32
	var cp, cq, cr, aS, af, cs, aT, ct, h, A, cu, aU, B, aV, C, aW int32
	var aX, aY, u, cv, K, cw, cx, cy, cz, cA, L, cB, cC, cD, cE, ag int32
	var aZ, a0, a1, cF, cG, cH, cI, cJ, cK, cL, ah, cM, cN, ai, cO, N int32
	var O, aj, P, cP, a2, cQ, cR, Q, cS, cT, a3, a4, cU, cV, a5, cW int32
	var a6, a7, cX, a8, a9, cY, cZ, c0, c1, c2, c3, R, c4, c5, c6, ba int32
	var c7, i, c8, c9, j, da, db, S, dc, dd, de, df, dg, D, dh, di int32
	var dj, dk, dl, ak, T, bb, al, bc, dm, dn, do, dp, dq, dr, ds, am int32
	var dt, bd, an, ao, ap, du, be, dv, dw, v, dx, bf, dy, dz, bg, aq int32
	var dA, bh, dB, dC, bi, bj, bk, dD, dE, dF, dG, dH, dI, E, dJ, dK int32
	var dL, bl, dM, ar, dN, bm, dO, dP, as, w, bn, dQ, bo, dR, bp, bq int32
	var U, F, V, br, bs, dS, at, dT, dU, dV, dW, dX, au, dY, dZ, d0 int32
	var G, bt, bu, d1, d2, d3, d4, d5, d6, d7, av, d8, d9, ea, W, aw int32
	var eb, bv, ec, ed, d, ee, ef, eg, bw, eh, ei, bx, by, ax, bz, ej int32
	var bA, bB, bC, bD, ek, el, em, en, eo, ep, ay, eq, er, es, bE, et int32
	var az, eu, bF, X, ev, Y, ew, Z, ex, ey, ez, eA, eB, H, eC, eD int32
	var eE, eF, eG, aA, aa, bG, aB, bH, eH, eI, eJ, eK, eL, eM, eN, aC int32
	var eO, bI, aD, aE, aF, eP, bJ, eQ, eR, x, eS, bK, eT, eU, bL, aG int32
	var eV, bM, eW, eX, bN, bO, bP, eY, eZ, e0, e1, e2, e3, I, e4, e5 int32
	var e6, bQ, e7, bR, aH, bS, bT, e8, bU, bV, bW, bX, bY, e9, fa, aI int32
	var fb, fc, fd, k, l, n, o, p, q, fe, ff, fg, fh, fi, fj, y int32
	var fk, fl, fm int32
	r = 0
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	c = l0
	aJ = r
	aK = r
	ab = r
	ac = r
	t = r
n:
	ca = m.G1
	if ca == 2 {
		goto o
	}
	g = r
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	ad = aJ
	e = aK
r:
	ci = m.G1
	aN = 0
	if base.B2i32(ci == aN)|base.B2i32(g == aN) != 0 {
		goto s
	}
	ae = ad
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	z = ae
	J = ab
	f = ac
v:
	cn = m.G1
	if z != 0 {
		goto w
	}
	aQ = 1
x:
	if aQ != 0 {
		goto y
	}
	af = z
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	h = af
	A = J
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	u = c
D:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	i = A
F:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	j = t
H:
	da = m.G1
	if da == 0 {
		goto I
	}
J:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ar = u
L:
	dN = m.G1
	if dN == 0 {
		aH = ar
		bS = h
		bT = f
		goto M
	}
	bm = ar
N:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	w = *(*int32)(unsafe.Add(a, uint32(as+52)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if w == 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	if bn&31 == 5 {
		bp = w
		goto P
	}
c:
	if bn&8192 != 0 {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bo = dQ
R:
	dR = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = dR
P:
	bq = *(*int32)(unsafe.Add(a, uint32(as - -64)))
	U = bp
	F = bq
	V = as
	br = base.B2i32(0 <= bq+1073741824)
S:
	if br != 0 {
		goto T
	}
	bs = 1
U:
	if bs != 0 {
		goto V
	}
	X = F
W:
	ev = m.G1
	if ev == 0 {
		goto X
	}
	Y = U
Y:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	bR = Y
aa:
	aH = bR
	bS = X
	bT = V
M:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	bU = aH
	bV = bS
	bW = i
	bX = bT
	bY = j
ac:
	e9 = m.G1
	if e9 == 0 {
		goto ad
	}
	aI = bU
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	fd = m.G1
	if fd == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	c = b4
	aJ = b9
	aK = b5
	ab = b6
	ac = b7
	t = b8
	goto n
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = q
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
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
	g = cg
	goto p
q:
	aL = m.G0
	aM = aL - 32
	m.G0 = aM
	ad = aL
	e = aM
	goto r
s:
	m.StepsLeft = b - 1
	cj = Fn2338(m, c, 17845684)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = c
		l = ad
		n = ab
		o = ac
		p = t
		q = 0
		goto a
	}
	ae = cj
	goto t
u:
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	aP = aO + 8
	cm = *(*int32)(unsafe.Add(a, uint32(aP)))
	z = cm
	J = aP
	f = aO
	goto v
w:
	aQ = cn
	goto x
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
aj:
	cq = m.G1
	if cq != 0 {
		goto ak
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = cr
al:
	af = aS
	goto z
ai:
	m.StepsLeft = b - 1
	Fn3486(m, f)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cp = m.G1
	if cp == aR {
		k = c
		l = z
		n = J
		o = f
		p = t
		q = aR
		goto a
	}
	goto aj
ak:
	aS = z
	goto al
A:
	aT = af + 60
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	h = aT
	A = base.B2i32(ct == 0)
	goto B
C:
	if A != 0 {
		bU = c
		bV = h
		bW = A
		bX = f
		bY = t
		goto ac
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	B = c + 4
b:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if aV != 0 {
		goto am
	}
an:
	aY = 0
ao:
	u = aY
	goto D
d:
	switch c {
	case 0:
		B = 18598476
		goto b
	default:
	case 2:
		goto ap
	case 6:
		goto aq
	}
	if c&1 != 0 {
		goto ar
	}
	aU = 18599684
as:
	B = aU
	goto b
aq:
	B = 18598472
	goto b
ap:
	B = 18598468
	goto b
ar:
	aU = 18598396
	goto as
am:
	C = aV
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(C&3 == 0)&base.B2i32(aW&8223 == 8194) != 0 {
		goto au
	}
	if aW&31 != 28 {
		aY = C
		goto ao
	}
au:
	aX = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aX != 0 {
		C = aX
		goto at
	}
	goto an
E:
	K = 0
	cw = m.G1
	if cw == 2 {
		goto av
	}
	ag = u
	aZ = K
	a0 = K
	a1 = K
aw:
	cF = m.G1
	if cF == 2 {
		goto ax
	}
	ah = K
ay:
	cM = m.G1
	if cM == 0 {
		goto az
	}
	N = ag
	O = aZ
	aj = a0
	P = a1
aA:
	cP = m.G1
	a2 = 0
	if base.B2i32(cP == a2)|base.B2i32(ah == a2) != 0 {
		goto aB
	}
	Q = N
aC:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto aD
	}
	a3 = base.B2i32(Q == 2)
aE:
	if a3 != 0 {
		goto aF
	}
	a4 = 1
aG:
	if a4 != 0 {
		goto aH
	}
	a7 = O
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		k = u
		l = h
		n = A
		o = f
		p = t
		q = 2
		goto a
	}
	i = ba
	goto F
av:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	cC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ag = cB
	aZ = cE
	a0 = cC
	a1 = cD
	goto aw
f:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a9
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	ba = 0
	goto e
ax:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ah = cL
	goto ay
az:
	cN = m.G0
	ai = cN - 16
	m.G0 = ai
	m.StepsLeft = b - 1
	cO = Fn4031(m, ag)
	a = m.M
	b = m.StepsLeft
	N = cO
	O = 2
	aj = ai
	P = ai + 15
	goto aA
aB:
	m.StepsLeft = b - 1
	cQ = Fn6010(m, N, P, 3644)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a8 = N
		a9 = 0
		goto f
	}
	Q = cQ
	goto aC
aD:
	a3 = P
	goto aE
aF:
	a4 = cS
	goto aG
aH:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ah == 1) != 0 {
		goto aK
	}
	a6 = O
aL:
	a7 = a6
	goto aI
aK:
	m.StepsLeft = b - 1
	cV = Fn5252(m, Q)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cW = m.G1
	if cW == a5 {
		a8 = Q
		a9 = a5
		goto f
	}
	a6 = cV
	goto aL
aJ:
	m.G0 = aj + 16
	ba = a7
	goto e
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	j = c9
	goto H
I:
	if j != 0 {
		bm = u
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto J
K:
	S = 0
	dc = m.G1
	if dc == 2 {
		goto aM
	}
	ak = 16903081
	T = e
	bb = S
	al = S
	bc = S
aN:
	dm = m.G1
	if dm == 2 {
		goto aO
	}
	am = S
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	ao = bb
	ap = bc
aR:
	du = m.G1
	be = 0
	if base.B2i32(du == be)|base.B2i32(am == be) != 0 {
		goto aS
	}
	v = ao
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	aq = al
aV:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(am == 1) != 0 {
		goto aW
	}
aX:
	dC = m.G1
	if dC == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		k = u
		l = h
		n = i
		o = f
		p = j
		q = 3
		goto a
	}
	ar = bl
	goto L
aM:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	di = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ak = dh
	T = dl
	bb = di
	al = dj
	bc = dk
	goto aN
h:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bk
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ap
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bl = 0
	goto g
aO:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	am = ds
	goto aP
aQ:
	bd = m.G0
	an = bd - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	ao = bd
	ap = an
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bi = ao
		bj = al
		bk = 0
		goto h
	}
	v = dv
	goto aT
aU:
	bf = v + 12
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if dy&32 != 0 {
		goto aZ
	}
	bg = bf
a0:
	aq = bg
	goto aV
aZ:
	dz = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dz
	goto a0
aW:
	m.StepsLeft = b - 1
	Fn5161(m, v, aq, ak, T)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dB = m.G1
	if dB == bh {
		bi = v
		bj = aq
		bk = bh
		goto h
	}
	goto aX
aY:
	m.G0 = ap + 16
	bl = v
	goto g
O:
	U = bm
	F = h
	V = f
	br = f
	goto S
Q:
	bo = w + 8
	goto R
T:
	bs = dO
	goto U
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 4) != 0 {
		goto a1
	}
	az = F
a2:
	eu = m.G1
	if eu != 0 {
		goto a3
	}
	bF = az >> 1
a4:
	X = bF
	goto W
a1:
	at = 0
	dT = m.G1
	if dT == 2 {
		goto a5
	}
	G = F
	bt = at
	bu = at
a6:
	d1 = m.G1
	if d1 == 2 {
		goto a7
	}
	av = at
a8:
	d8 = m.G1
	if d8 == 0 {
		goto a9
	}
	W = bt
	aw = bu
ba:
	eb = m.G1
	bv = 0
	if base.B2i32(eb == bv)|base.B2i32(av == bv) != 0 {
		goto bb
	}
	d = W
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
be:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(av == 1) != 0 {
		goto bf
	}
bg:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		k = U
		l = F
		n = i
		o = V
		p = j
		q = 4
		goto a
	}
	az = bE
	goto a2
a5:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(au)))
	dZ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	G = dY
	bt = d0
	bu = dZ
	goto a6
j:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bD
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = G
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bE = 0
	goto i
a7:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	av = d7
	goto a8
a9:
	d9 = *(*int32)(unsafe.Add(a, _consts[15]))
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	W = ea
	aw = d9
	goto ba
bb:
	m.StepsLeft = b - 1
	ec = Fn2662(m, W, aw, 10, 20)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bC = W
		bD = 0
		goto j
	}
	d = ec
	goto bc
bd:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ef&-253953 | 57344
	goto be
bf:
	m.StepsLeft = b - 1
	Fn6011(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eh = m.G1
	if eh == bw {
		bC = d
		bD = bw
		goto j
	}
	goto bg
bh:
	bx = G >> 31
	by = bx ^ G - bx
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax&16384 != 0 {
		goto bi
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = by
	bA = ax
	bB = 1
bj:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bB
	if G < 0 {
		goto bk
	}
bl:
	bE = d
	goto i
bi:
	bz = ax&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	bA = bz
	bB = by
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(d))) = bA & -8193
	goto bl
a3:
	bF = az
	goto a4
X:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	Y = e + 16
	goto Y
Z:
	Z = 0
	ex = m.G1
	if ex == 2 {
		goto bm
	}
	aA = 16903200
	aa = Y
	bG = Z
	aB = Z
	bH = Z
bn:
	eH = m.G1
	if eH == 2 {
		goto bo
	}
	aC = Z
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	aE = bG
	aF = bH
br:
	eP = m.G1
	bJ = 0
	if base.B2i32(eP == bJ)|base.B2i32(aC == bJ) != 0 {
		goto bs
	}
	x = aE
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	aG = aB
bv:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aC == 1) != 0 {
		goto bw
	}
bx:
	eX = m.G1
	if eX == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e7 = m.G1
	if e7 == 1 {
		k = Y
		l = X
		n = i
		o = V
		p = j
		q = 5
		goto a
	}
	bR = bQ
	goto aa
bm:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = eC
	aa = eG
	bG = eD
	aB = eE
	bH = eF
	goto bn
l:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bP
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aF
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	bQ = 0
	goto k
bo:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aC = eN
	goto bp
bq:
	bI = m.G0
	aD = bI - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aa
	aE = bI
	aF = aD
	goto br
bs:
	m.StepsLeft = b - 1
	eQ = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		bN = aE
		bO = aB
		bP = 0
		goto l
	}
	x = eQ
	goto bt
bu:
	bK = x + 12
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if eT&32 != 0 {
		goto bz
	}
	bL = bK
bA:
	aG = bL
	goto bv
bz:
	eU = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = eU
	goto bA
bw:
	m.StepsLeft = b - 1
	Fn5161(m, x, aG, aA, aa)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eW = m.G1
	if eW == bM {
		bN = x
		bO = aG
		bP = bM
		goto l
	}
	goto bx
by:
	m.G0 = aF + 16
	bQ = x
	goto k
ab:
	m.G0 = e + 32
	m.StepsLeft = b
	return aH
ad:
	fa = *(*int32)(unsafe.Add(a, _consts[20]))
	aI = fa
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2311(m, aI, 16861121, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = aI
		l = bV
		n = bW
		o = bX
		p = bY
		q = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bv, bw, bx, by, bz, i, bA, bB, bC, bD, G, H, aF, aG, bE int32
	var bF, bG, bH, bI, bJ, bK, e, bL, bM, aH, v, w, bN, bO, bP, I int32
	var J, bQ, aI, aJ, bR, bS, bT, bU, bV, x, bW, bX, bY, bZ, b0, Z int32
	var aa, ab, ac, aK, b1, b2, b3, b4, b5, b6, b7, aL, b8, ad, aM, b9 int32
	var aN, aO, ae, af, ca, aP, K, aQ, cb, cc, aR, cd, ce, cf, cg, ch int32
	var ci, cj, y, ck, cl, cm, aS, cn, j, co, aT, ag, cp, aU, cq, cr int32
	var L, f, cs, N, ct, z, aV, ah, cu, g, cv, aW, cw, aX, cx, cy int32
	var O, P, Q, cz, aY, cA, cB, cC, cD, cE, A, cF, cG, cH, cI, cJ int32
	var ai, aj, ak, al, aZ, cK, cL, cM, cN, cO, cP, cQ, a0, cR, am, a1 int32
	var cS, a2, a3, an, ao, cT, a4, R, a5, cU, cV, a6, cW, cX, cY, cZ int32
	var c0, c1, c2, B, c3, c4, c5, a7, c6, k, c7, a8, ap, c8, c9, da int32
	var a9, C, aq, db, S, dc, dd, ba, bb, ar, de, as, df, dg, dh, di int32
	var dj, at, dk, dl, au, av, dm, dn, do, dp, dq, dr, ds, aw, dt, bc int32
	var du, dv, d, dw, ax, dx, T, dy, dz, ay, U, V, az, dA, bd, W int32
	var be, bf, aA, dB, bg, dC, dD, bh, bi, bj, dE, dF, dG, dH, dI, dJ int32
	var aB, dK, dL, dM, l, dN, bk, D, dO, bl, dP, dQ, dR, bm, n, dS int32
	var o, p, q, r, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	var bn, d2, d3, bo, E, bp, c, d4, bq, br, bs, bt, X, F, aC, aD float64
	var bu, h, d5, aE, t, u float64
	_ = d4
	Y = 0
	bn = float64(0)
	bv = m.G1
	if bv == 2 {
		goto k
	}
	G = l0
	H = l1
	aF = Y
	aG = Y
	bo = bn
	E = bn
l:
	bE = m.G1
	if bE == 2 {
		goto m
	}
	e = Y
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	v = aF
	w = aG
	c = bo
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	I = G
	J = H
r:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(e == aI) != 0 {
		goto s
	}
	j = I
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	ag = J
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cr = m.G1
	if cr == 0 {
		n = j
		goto c
	}
	L = j
	f = ag
y:
	cs = m.G1
	if cs != 0 {
		goto z
	}
	N = base.B2i32(f <= 0)
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	O = L
	P = f
	Q = N
	X = c
	F = E
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	k = O
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	ap = P
G:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	da = m.G1
	if da == 0 {
		n = k
		goto c
	}
	a9 = k
	C = ap
	aq = Q
	aC = X
	aD = F
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	S = a9
	h = aC
L:
	dc = m.G1
	if dc == 0 {
		goto M
	}
	ar = S
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	bk = ar
P:
	D = bk
Q:
	dO = m.G1
	bl = 0
	if base.B2i32(dO == bl)&base.B2i32(bl <= C) != 0 {
		n = D
		goto c
	}
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	bm = D
S:
	n = bm
c:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 32
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d2 = *(*float64)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d3 = *(*float64)(unsafe.Add(a, uint32(i)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bA
	H = bD
	aF = bB
	aG = bC
	bo = d2
	E = d3
	goto l
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = r
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(s)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = u
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 32
	m.StepsLeft = b
	return 0
m:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto n
o:
	bM = m.G0
	aH = bM - 16
	m.G0 = aH
	bp = *(*float64)(unsafe.Add(a, uint32(G+8)))
	v = base.F64_ne(bp, float64(0))
	w = aH
	c = bp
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
	bO = *(*int32)(unsafe.Add(a, _consts[75]))
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	I = bP
	J = bO
	goto r
s:
	aJ = 0
	bR = m.G1
	if bR == 2 {
		goto U
	}
	Z = I
	aa = J
	ab = 4
	ac = 16
	aK = aJ
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	aL = aJ
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	ae = Z
	af = aK
Z:
	ca = m.G1
	aP = 0
	if base.B2i32(ca == aP)|base.B2i32(aL == aP) != 0 {
		goto aa
	}
	aR = ae
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		o = I
		p = J
		q = v
		t = c
		u = E
		r = 0
		goto a
	}
	j = aS
	goto t
U:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Z = bW
	aa = bX
	ab = bY
	ac = bZ
	aK = b0
	goto V
ad:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	aS = 0
	goto f
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aL = b7
	goto X
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if ad != 0 {
		goto ae
	}
	aN = ad
	aO = 0
af:
	ae = aN
	af = aO
	goto Z
ae:
	aM = ad + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = b9
	goto af
aa:
	K = 0
	aQ = 1
	m.StepsLeft = b - 1
	cb = Fn2660(m, af, aa, ab, K, K, K, aQ, ac)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aQ {
		goto ad
	}
	aR = cb
	goto ab
ac:
	aS = aR
	goto f
u:
	aT = j + 8
	*(*float64)(unsafe.Add(a, uint32(aT))) = c
	ag = aT
	goto v
w:
	m.StepsLeft = b - 1
	Fn6011(m, j)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cq = m.G1
	if cq == aU {
		o = j
		p = ag
		q = v
		t = c
		u = E
		r = aU
		goto a
	}
	goto x
z:
	N = v
	goto A
B:
	if N != 0 {
		a9 = L
		C = f
		aq = N
		aC = c
		aD = E
		goto J
	}
	z = w + 12
	aV = 2047
	ah = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>52)) & aV
	if ah != aV {
		goto ag
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 0 < g {
		goto ah
	}
	cv = base.I32_div_u_s(0-g, int32(3))
	aW = cv ^ -1
ai:
	if 17-aW <= f {
		n = L
		goto c
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	bq = Fn7239(m, float64(10), base.F64_convert_i32_u(f))
	a = m.M
	b = m.StepsLeft
	br = base.F64_ceil(base.F64_mul(bq, c))
	bs = br
	bt = base.F64_div(br, bq)
al:
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	O = cy
	P = cx
	Q = g
	X = bs
	F = bt
	goto C
ag:
	if ah != 0 {
		*(*int32)(unsafe.Add(a, uint32(z))) = ah - 1022
		goto e
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		d4 = Fn7229(m, base.F64_mul(c, float64(1.8446744073709552e+19)), z)
		a = m.M
		b = m.StepsLeft
		cu = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = cu + -64
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto e
ah:
	aW = int32(uint32(g) >> 2)
	goto ai
aj:
	if 0 < g {
		goto am
	}
	aX = int32(uint32(0-g) >> 2)
an:
	if f < aX {
		bs = c
		bt = float64(0)
		goto al
	}
	goto ak
am:
	cw = base.I32_div_u_s(g, int32(3))
	aX = cw ^ -1
	goto an
D:
	aY = 0
	cA = m.G1
	if cA == 2 {
		goto ao
	}
	ai = O
	aj = P
	ak = 4
	al = 16
	aZ = aY
ap:
	cK = m.G1
	if cK == 2 {
		goto aq
	}
	a0 = aY
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	an = ai
	ao = aZ
at:
	cT = m.G1
	a4 = 0
	if base.B2i32(cT == a4)|base.B2i32(a0 == a4) != 0 {
		goto au
	}
	a6 = an
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		o = O
		p = P
		q = Q
		t = X
		u = F
		r = 2
		goto a
	}
	k = a7
	goto E
ao:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ai = cF
	aj = cG
	ak = cH
	al = cI
	aZ = cJ
	goto ap
ax:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = R
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	a7 = 0
	goto g
aq:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a0 = cQ
	goto ar
as:
	am = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if am != 0 {
		goto ay
	}
	a2 = am
	a3 = 0
az:
	an = a2
	ao = a3
	goto at
ay:
	a1 = am + 12
	cS = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	a3 = cS
	goto az
au:
	R = 0
	a5 = 1
	m.StepsLeft = b - 1
	cU = Fn2660(m, ao, aj, ak, R, R, R, a5, al)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == a5 {
		goto ax
	}
	a6 = cU
	goto av
aw:
	a7 = a6
	goto g
F:
	a8 = k + 8
	*(*float64)(unsafe.Add(a, uint32(a8))) = F
	ap = a8
	goto G
H:
	m.StepsLeft = b - 1
	Fn6011(m, k)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		o = k
		p = ap
		q = Q
		t = X
		u = F
		r = 3
		goto a
	}
	goto I
K:
	bu = base.F64_ceil(aC)
	S = base.B2i32(base.F64_lt(bu, float64(1.073741824e+09)) == 0)
	h = bu
	goto L
M:
	if S != 0 {
		bb = S
		goto h
	}
	dd = base.B2i32(base.F64_ge(h, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(h, float64(-1.073741824e+09)) == 0 {
		bb = dd
		goto h
	}
	ba = 1
	D = base.I32_trunc_sat_f64_s(h)<<(uint(ba)%32) | ba
	goto Q
h:
	ar = bb
	goto N
O:
	as = 0
	df = m.G1
	if df == 2 {
		goto aA
	}
	aE = h
	au = as
	av = as
aB:
	dm = m.G1
	if dm == 2 {
		goto aC
	}
	aw = as
aD:
	dt = m.G1
	bc = 0
	if base.B2i32(dt == bc)|base.B2i32(aw == bc) != 0 {
		goto aE
	}
	d = au
aF:
	dw = m.G1
	if dw != 0 {
		goto aG
	}
	ax = base.B2i32(d == 0)
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	aA = ax
aJ:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aw == 1) != 0 {
		goto aK
	}
d:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dN = m.G1
	if dN == 1 {
		o = ar
		p = C
		q = aq
		t = h
		u = aD
		r = 4
		goto a
	}
	bk = l
	goto P
aA:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dj)))
	d5 = *(*float64)(unsafe.Add(a, uint32(at)))
	dk = *(*int32)(unsafe.Add(a, uint32(at)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	aE = d5
	au = dl
	av = dk
	goto aB
i:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bj
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*float64)(unsafe.Add(a, uint32(aB))) = aE
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bi
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	l = 0
	goto b
aC:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aw = ds
	goto aD
aE:
	m.StepsLeft = b - 1
	du = Fn1605(m, aE)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bh = au
		bi = av
		bj = 0
		goto i
	}
	d = du
	goto aF
aG:
	ax = av
	goto aH
aI:
	if ax != 0 {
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
		goto aM
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ay = dy
	U = dz
aN:
	if U == 0 {
		goto aO
	}
	V = U
	az = ay + U<<2 - 4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if dA != 0 {
		goto aQ
	}
	bd = V - 1
	if bd != 0 {
		V = bd
		az = az - 4
		goto aP
	}
	l = 1
	goto b
aM:
	ay = d + 8
	U = int32(uint32(T)>>15) & 7
	goto aN
aO:
	l = 1
	goto b
aQ:
	if V != 1 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(ay)))
	if T&8192 != 0 {
		goto aR
	}
	if !(1073741824 < uint32(W)) {
		bf = 1
		l = bf - W<<(uint(bf)%32)
		goto b
	}
j:
	aA = V
	goto aJ
aR:
	if 1073741823 < uint32(W) {
		goto j
	}
	be = 1
	l = W<<(uint(be)%32) | be
	goto b
aK:
	m.StepsLeft = b - 1
	Fn1568(m, d, aA)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dC = m.G1
	if dC == bg {
		bh = d
		bi = aA
		bj = bg
		goto i
	}
	goto d
aL:
	l = d
	goto b
R:
	m.StepsLeft = b - 1
	dQ = Fn3895(m, D, C)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		o = D
		p = C
		q = aq
		t = h
		u = aD
		r = 5
		goto a
	}
	bm = dQ
	goto S
T:
	m.G0 = w + 16
	m.StepsLeft = b
	return n
}
func Fn3911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, aL, aM, l int32
	var n, ag, ah, o, p, T, q, aN, aO, aP, aQ, aR, aS, aT, h, aU int32
	var ai, aj, U, d, aV, ak, aW, aX, c, aY, A, aZ, a0, a1, D, E int32
	var a2, al, a3, a4, i, e, a5, am, V, a6, W, a7, a8, a9, ba, bb int32
	var F, bc, bd, be, bf, G, X, Y, an, bg, bh, bi, bj, bk, bl, bm int32
	var ao, bn, bo, Z, bp, ap, bq, br, aq, bs, bt, bu, bv, bw, bx, by int32
	var H, bz, bA, bB, ar, bC, f, bD, aa, bE, bF, bG, as, B, I, z int32
	var bH, bI, bJ, at, bK, bL, bM, ab, bN, J, C, bO, bP, bQ, K, bR int32
	var L, ac, N, O, P, Q, bS, bT, R, S, bU, bV, bW, ad, ae, au int32
	var av, aw, ax, bX, ay, bY, af, az, bZ, b0, b1, r, s, t, u, v int32
	var w, x, y, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	k = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	l = l0
	n = l1
	ag = k
	ah = k
	o = k
	p = k
	T = k
	q = k
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	h = k
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	U = ag
	d = ah
i:
	aV = m.G1
	ak = 0
	if base.B2i32(aV == ak)|base.B2i32(h == ak) != 0 {
		goto j
	}
	c = T
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	A = c + 401
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	D = l
	E = n
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	i = D
	e = E
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	V = A
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	f = p
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	B = V
	I = o
	z = q
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	at = I
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	J = B
	C = at
C:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
	K = J
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	L = i
	ac = e
	N = K
	O = C
	P = f
	Q = z
b:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	R = L
	S = ac
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	ad = R
	ae = S
	au = N
	av = O
	aw = P
	ax = Q
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	af = ad
	az = ae
N:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 32
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = aF
	n = aM
	ag = aG
	ah = aH
	o = aI
	p = aJ
	T = aK
	q = aL
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = y
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 32
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto g
h:
	ai = m.G0
	aj = ai - 48
	m.G0 = aj
	U = ai
	d = aj
	goto i
j:
	m.StepsLeft = b - 1
	aW = Fn1985(m, l, n)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = n
		t = U
		u = o
		v = p
		w = T
		x = q
		y = 0
		goto a
	}
	c = aW
	goto k
l:
	A = U
	goto m
n:
	switch A {
	case 0:
		L = l
		ac = n
		N = A
		O = o
		P = p
		Q = q
		goto b
	case 1:
	default:
		i = l
		e = n
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	D = a1
	E = d + 16
	goto o
p:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16804351, E)
	a = m.M
	b = m.StepsLeft
	al = 1
	a3 = m.G1
	if a3 == al {
		r = D
		s = E
		t = A
		u = o
		v = p
		w = c
		x = q
		y = al
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	am = base.B2i32(c == 0)
	if c == 0 {
		L = i
		ac = e
		N = am
		O = o
		P = p
		Q = q
		goto b
	}
	V = am
	goto u
v:
	W = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	G = W
	X = c
	Y = e
	an = W
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	ao = W
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	Z = an
W:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ao == ap) != 0 {
		goto X
	}
	aq = G
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		r = i
		s = e
		t = V
		u = o
		v = p
		w = c
		x = q
		y = 2
		goto a
	}
	f = ar
	goto w
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bc
	X = bd
	Y = be
	an = bf
	goto S
aa:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Z
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	ar = 0
	goto c
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ao = bm
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bo
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn5236(m, Z, G, X, Y)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto aa
	}
	aq = bq
	goto Y
Z:
	ar = aq
	goto c
x:
	aa = f + 12
	bE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bF&32 != 0 {
		goto ab
	}
	as = aa
ac:
	B = aa
	I = as
	z = bE
	goto y
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = bG
	goto ac
z:
	m.StepsLeft = b - 1
	bI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, i, I, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		r = i
		s = e
		t = B
		u = I
		v = f
		w = c
		x = z
		y = 3
		goto a
	}
	at = bI
	goto A
B:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bL&32 != 0 {
		goto ad
	}
	ab = B
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	J = ab
	C = bN + ab
	goto C
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = bM
	goto ae
D:
	m.StepsLeft = b - 1
	bP = Fn1982(m, J, C, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		r = i
		s = e
		t = J
		u = C
		v = f
		w = c
		x = z
		y = 4
		goto a
	}
	K = bP
	goto E
F:
	if K != c {
		ad = i
		ae = e
		au = K
		av = C
		aw = f
		ax = z
		goto L
	}
	m.G0 = d + 48
	m.StepsLeft = b
	return f
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	bT = *(*int32)(unsafe.Add(a, _consts[76]))
	R = bT
	S = d + 32
	goto H
I:
	m.StepsLeft = b - 1
	Fn2311(m, R, 16856382, S)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		r = R
		s = S
		t = N
		u = O
		v = P
		w = c
		x = Q
		y = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ay = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	bY = *(*int32)(unsafe.Add(a, _consts[76]))
	af = bY
	az = ay
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, af, 16804351, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		r = af
		s = az
		t = au
		u = av
		v = aw
		w = c
		x = ax
		y = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3917(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, A, a8, a9, ba, bb, k, c, ah, ai, bc int32
	var bd, be, bf, bg, bh, bi, f, bj, bk, aj, o, l, bl, ak, bm, al int32
	var bn, bo, Q, bp, d, bq, B, br, am, an, ao, C, bs, bt, bu, bv int32
	var bw, bx, ap, by, bz, D, R, bA, bB, bC, bD, bE, bF, bG, bH, aq int32
	var bI, bJ, ar, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT, at, au int32
	var bU, S, bV, e, p, bW, E, bX, bY, bZ, b0, b1, q, b2, b3, b4 int32
	var b5, b6, r, s, av, aw, ax, b7, b8, b9, ca, cb, cc, cd, T, ce int32
	var cf, ay, F, G, t, cg, az, ch, aA, ci, cj, u, ck, U, cl, cm int32
	var V, cn, co, aB, W, cp, aC, aD, aE, cq, aF, aG, aH, cr, cs, ct int32
	var cu, cv, cw, v, cx, cy, cz, aI, cA, H, cB, n, cC, aJ, cD, cE int32
	var cF, cG, cH, w, cI, cJ, cK, cL, cM, I, X, J, Y, Z, cN, cO int32
	var cP, cQ, cR, cS, cT, aa, cU, aK, cV, cW, ab, cX, cY, ac, cZ, c0 int32
	var aL, c1, aM, c2, aN, aO, aP, c3, c4, c5, c6, c7, c8, x, c9, da int32
	var db, aQ, dc, y, dd, de, K, df, aR, ad, dg, dh, di, z, dj, L int32
	var dk, aS, dl, dm, aT, N, ae, af, dn, aU, aV, aW, do, aX, dp, dq int32
	var dr, ds, dt, du, dv, aY, dw, dx, dy, dz, dA, dB, dC, aZ, dD, dE int32
	var ag, dF, a0, a1, dG, dH, dI, dJ, dK, dL, dM, a2, dN, dO, dP, dQ int32
	var dR, dS, dT, g, h, i, j, dU, dV, dW, dX, dY, dZ, O, d0, d1 int32
	var d2 int32
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	k = l0
	c = l1
	ah = P
	ai = P
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	f = P
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	o = ah
	l = ai
n:
	bl = m.G1
	if o != 0 {
		goto o
	}
	ak = 1
p:
	if ak != 0 {
		goto q
	}
	d = k
r:
	bq = m.G1
	if bq != 0 {
		goto s
	}
	B = base.B2i32(d == 0)
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	C = B
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	S = d
x:
	bV = m.G1
	if bV == 0 {
		N = S
		ae = c
		af = C
		goto c
	}
	e = S
	p = C
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	H = p
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	n = H
B:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	y = c
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	K = e
F:
	df = m.G1
	if K != 0 {
		goto G
	}
	aR = 1
H:
	if aR != 0 {
		goto I
	}
	L = K
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	aT = L
L:
	N = aT
	ae = y
	af = n
c:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	aU = N
	aV = ae
	aW = af
N:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = a8
	c = bb
	ah = a9
	ai = ba
	goto j
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = j
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	m.StepsLeft = b
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto l
m:
	bk = m.G0
	aj = bk - 16
	m.G0 = aj
	o = base.B2i32(k&1 == 0)
	l = aj
	goto n
o:
	ak = bl
	goto p
q:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(f == al) != 0 {
		goto R
	}
	Q = k
S:
	bp = m.G1
	if bp == 0 {
		N = Q
		ae = c
		af = o
		goto c
	}
	d = Q
	goto r
R:
	m.StepsLeft = b - 1
	bn = Fn3892(m, k, c, 3569)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = k
		h = c
		i = o
		j = 0
		goto a
	}
	Q = bn
	goto S
s:
	B = o
	goto t
u:
	if B != 0 {
		e = d
		p = B
		goto b
	}
	am = d & 2
	if am != 0 {
		e = d
		p = am
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(an&31 != 10)
	if an&31 != 10 {
		e = d
		p = ao
		goto b
	}
	C = ao
	goto v
w:
	bt = m.G1
	if bt == 2 {
		goto T
	}
	D = d
	R = c
U:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto V
	}
	aq = 0
W:
	if base.B2i32(bA == 0)|base.B2i32(aq == 0) != 0 {
		goto X
	}
	ar = D
Y:
	bK = m.G1
	if bK == 0 {
		at = ar
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	bU = m.G1
	if bU == au {
		g = d
		h = c
		i = C
		j = au
		goto a
	}
	S = at
	goto x
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	D = by
	R = bz
	goto U
Z:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = D
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = R
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	at = 0
	goto d
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aq = bH
	goto W
X:
	m.StepsLeft = b - 1
	bI = Fn1626(m, D, R, 3569)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto Z
	}
	ar = bI
	goto Y
y:
	E = 0
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	r = 1
	s = c
	av = E
	aw = E
	ax = E
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	T = E
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	F = av
	G = aw
	t = ax
af:
	cg = m.G1
	if G != 0 {
		goto ag
	}
	az = 1
ah:
	if az != 0 {
		goto ai
	}
	aE = F
aj:
	cq = m.G1
	if cq == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		g = e
		h = c
		i = p
		j = 2
		goto a
	}
	H = aI
	goto z
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = b2
	s = b6
	av = b3
	aw = b4
	ax = b5
	goto ab
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aH
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	aI = 0
	goto e
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	T = cd
	goto ad
ae:
	cf = m.G0
	ay = cf - 16
	m.G0 = ay
	F = 6
	G = base.B2i32(r == s)
	t = ay
	goto af
ag:
	az = cg
	goto ah
ai:
	ch = m.G1
	aA = 0
	if base.B2i32(ch == aA)|base.B2i32(T == aA) != 0 {
		goto al
	}
	u = F
am:
	ck = m.G1
	if ck != 0 {
		goto an
	}
	U = base.B2i32(u != 10)
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
aq:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(T == 1) != 0 {
		goto ar
	}
	aB = u
as:
	W = aB
at:
	cp = m.G1
	if cp != 0 {
		goto au
	}
	if W&-3 != 0 {
		goto av
	}
	aC = 0
aw:
	aD = aC
ax:
	aE = aD
	goto aj
al:
	m.StepsLeft = b - 1
	ci = Fn6163(m, r, s)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aF = F
		aG = G
		aH = 0
		goto f
	}
	u = ci
	goto am
an:
	U = G
	goto ao
ap:
	if U != 0 {
		W = u
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	goto aq
ar:
	V = 1
	m.StepsLeft = b - 1
	cn = Fn6295(m, r, 140, V, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == V {
		aF = u
		aG = U
		aH = V
		goto f
	}
	aB = cn
	goto as
au:
	aD = W
	goto ax
av:
	aC = 6
	goto aw
ak:
	m.G0 = t + 16
	aI = aE
	goto e
A:
	if H != 0 {
		aU = e
		aV = c
		aW = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 47
	n = l + 8
	goto B
C:
	aJ = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	I = 2511
	X = c
	J = e
	Y = n
	Z = aJ
az:
	cN = m.G1
	if cN == 2 {
		goto aA
	}
	aa = aJ
aB:
	cU = m.G1
	aK = 0
	if base.B2i32(cU == aK)|base.B2i32(aa == aK) != 0 {
		goto aC
	}
	ab = J
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	ac = Z
aF:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(aa == 1) != 0 {
		goto aG
	}
	aM = I
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dc = m.G1
	if dc == 1 {
		g = e
		h = c
		i = n
		j = 3
		goto a
	}
	y = aQ
	goto D
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	I = cI
	X = cM
	J = cJ
	Y = cK
	Z = cL
	goto az
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aP
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aO
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	aQ = 0
	goto g
aA:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aa = cT
	goto aB
aC:
	m.StepsLeft = b - 1
	cV = Fn2681(m, J)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aN = J
		aO = Z
		aP = 0
		goto h
	}
	ab = cV
	goto aD
aE:
	m.StepsLeft = b - 1
	cY = Fn2460(m)
	a = m.M
	b = m.StepsLeft
	ac = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	c0 = Fn5687(m, I, X, ab, Y, 0, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	c1 = m.G1
	if c1 == aL {
		aN = ab
		aO = ac
		aP = aL
		goto h
	}
	aM = c0
	goto aH
aI:
	aQ = aM
	goto g
E:
	de = *(*int32)(unsafe.Add(a, _consts[77]))
	K = de
	goto F
G:
	aR = df
	goto H
I:
	ad = K
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 4) != 0 {
		goto aK
	}
	z = ad
aL:
	dj = m.G1
	if dj == 0 {
		goto aM
	}
aN:
	L = z
	goto J
aK:
	m.StepsLeft = b - 1
	dh = Fn5582(m, 16811758, 5)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = ad
		h = y
		i = n
		j = 4
		goto a
	}
	z = dh
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[77])) = z
	if z == 0 {
		ad = z
		goto aJ
	}
	goto aN
K:
	aS = 0
	m.StepsLeft = b - 1
	dl = Fn6295(m, y, L, aS, aS)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = L
		h = y
		i = n
		j = 5
		goto a
	}
	aT = dl
	goto L
M:
	m.G0 = l + 16
	m.StepsLeft = b
	return N
O:
	aX = 0
	dp = m.G1
	if dp == 2 {
		goto aO
	}
	aY = aX
aP:
	dw = m.G1
	if dw == 2 {
		goto aQ
	}
	aZ = aX
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
	ag = aY
aT:
	dF = m.G1
	a0 = 0
	if base.B2i32(dF == a0)|base.B2i32(aZ == a0) != 0 {
		goto aU
	}
aV:
	dH = m.G1
	if dH == 0 {
		goto aW
	}
aX:
	dS = m.G1
	if dS == 1 {
		g = aU
		h = aV
		i = aW
		j = 6
		goto a
	}
	goto P
aO:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aY = dv
	goto aP
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a1
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ag
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a2
	goto aX
aQ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aZ = dC
	goto aR
aS:
	dE = *(*int32)(unsafe.Add(a, _consts[78]))
	ag = dE
	goto aT
aU:
	a1 = 0
	m.StepsLeft = b - 1
	Fn2311(m, ag, 16909440, a1)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bM, bN, bO, bP, bQ, B, bR, bS, bT, i, e, aw, bU, bV, bW int32
	var bX, bY, bZ, b0, h, b1, b2, ax, d, Q, b3, ay, az, b4, b5, aA int32
	var C, t, b6, aB, b7, b8, b9, ca, u, cb, R, cc, cd, S, ce, T int32
	var D, cf, cg, ch, ci, cj, ck, aC, cl, E, cm, cn, co, cp, cq, cr int32
	var cs, U, ct, aD, cu, cv, cw, aE, aF, cx, aG, cy, cz, cA, aH, cB int32
	var cC, cD, cE, cF, cG, aI, cH, cI, cJ, cK, V, aJ, cL, W, aK, F int32
	var aL, cM, G, aM, X, aN, aO, aP, aQ, Y, H, aR, aS, aT, Z, I int32
	var aU, aV, aa, aW, aX, J, aY, aZ, a0, a1, ab, ac, cN, cO, cP, v int32
	var K, cQ, a2, cR, cS, cT, cU, cV, w, cW, cX, cY, cZ, c0, ad, ae int32
	var af, ag, a3, c1, c2, c3, c4, c5, c6, c7, a4, c8, ah, a5, c9, a6 int32
	var a7, ai, aj, da, a8, L, a9, db, dc, ba, dd, de, df, dg, dh, di int32
	var dj, x, dk, dl, dm, bb, dn, y, do, dp, dq, bc, ak, dr, bd, be int32
	var ds, bf, dt, du, dv, dw, dx, dy, dz, bg, dA, dB, dC, dD, dE, dF int32
	var dG, bh, dH, dI, al, dJ, bi, bj, dK, dL, dM, dN, dO, dP, dQ, bk int32
	var dR, dS, dT, dU, dV, dW, dX, j, k, l, dY, dZ, d0, d1, d2, d3 int32
	var N, d4, d5, d6 int32
	var d7, n, d8, d9, am, ea, o, bl, bm, bn, bo, bp, bq, z, c, f float64
	var br, bs, bt, bu, bv, g, p, bw, bx, by, q, bz, bA, r float64
	var A, an, s, bB, bC, bD, bE, ao, bF, bG, bH, ap, aq, ar, bI, bJ int64
	var as, at, O, au, bK, av, bL int64
	P = 0
	bM = m.G1
	if bM == 2 {
		goto l
	}
	i = l0
	e = l1
	n = float64(0)
	aw = P
m:
	bU = m.G1
	if bU == 2 {
		goto n
	}
	h = P
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	d = aw
	Q = P
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	az = Q
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	C = i
	t = e
u:
	b6 = m.G1
	aB = 0
	if base.B2i32(b6 == aB)|base.B2i32(h == aB) != 0 {
		goto v
	}
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	u = C
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	S = t
A:
	ce = m.G1
	if ce == 0 {
		bc = u
		ak = S
		bz = n
		goto B
	}
	T = u
	D = S
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	bq = n
E:
	V = T
	aJ = D
	z = bq
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	aK = aJ
H:
	F = V
	aL = aK
	c = z
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	a0 = F
	a1 = aL
	by = c
K:
	ab = a0
	ac = a1
	q = by
d:
	cN = m.G1
	if cN == 0 {
		goto L
	}
	v = ab
	K = ac
M:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	y = K
O:
	do = m.G1
	if do == 0 {
		goto P
	}
Q:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	bc = v
	ak = y
	bz = q
B:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	bd = bc
	be = ak
	bA = bz
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
W:
	dX = m.G1
	if dX == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d7 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i = bR
	e = bS
	n = d7
	aw = bT
	goto m
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = k
	*(*float64)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = b
	return 0
n:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	h = b0
	goto o
p:
	b2 = m.G0
	ax = b2 - 16
	m.G0 = ax
	d = ax
	Q = base.B2i32(e&1 == 0)
	goto q
r:
	if Q != 0 {
		az = base.B2i32(e == 0)
		goto s
	}
	ay = e >> 1
	F = i
	aL = ay
	c = base.F64_convert_i32_s(ay)
	goto I
t:
	if az != 0 {
		goto e
	}
	if e&2 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch b5&31 - 4 {
	case 0:
		goto Y
	default:
	case 6:
		T = i
		D = e
		goto C
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	C = d + 12
	t = d + 8
	goto u
Y:
	aA = e + 8
	d8 = *(*float64)(unsafe.Add(a, uint32(aA)))
	V = i
	aJ = aA
	z = d8
	goto F
v:
	m.StepsLeft = b - 1
	Fn3863(m, C, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = C
		k = t
		r = n
		l = 0
		goto a
	}
	goto w
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = ca
	goto y
z:
	R = 1
	m.StepsLeft = b - 1
	cc = Fn6295(m, u, 37, R, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == R {
		j = u
		k = t
		r = n
		l = R
		goto a
	}
	S = cc
	goto A
D:
	cg = m.G1
	if cg == 2 {
		goto Z
	}
	E = D
	am = float64(0)
aa:
	cm = m.G1
	if cm == 2 {
		goto ab
	}
	U = 0
ac:
	ct = m.G1
	aD = 0
	if base.B2i32(ct == aD)|base.B2i32(U == aD) != 0 {
		goto ad
	}
	o = am
ae:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto af
	}
	aE = base.F64_ne(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000)))
ag:
	if aE != 0 {
		goto ah
	}
	aF = 1
ai:
	if aF != 0 {
		goto aj
	}
	bn = o
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		j = T
		k = D
		r = n
		l = 2
		goto a
	}
	bq = bp
	goto E
Z:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	d9 = *(*float64)(unsafe.Add(a, uint32(aC)+4))
	E = cl
	am = d9
	goto aa
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aH
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = E
	*(*float64)(unsafe.Add(a, uint32(aI)+4)) = bo
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	bp = float64(0)
	goto f
ab:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	U = cs
	goto ac
ad:
	m.StepsLeft = b - 1
	ea = Fn1607(m, E)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		bo = am
		aH = 0
		goto g
	}
	o = ea
	goto ae
af:
	aE = E
	goto ag
ah:
	aF = cv
	goto ai
aj:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto am
	}
an:
	cz = m.G1
	if cz != 0 {
		goto ao
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto ap
	}
	bl = math.Float64frombits(uint64(0x7ff0000000000000))
aq:
	bm = bl
ar:
	bn = bm
	goto ak
am:
	m.StepsLeft = b - 1
	Fn2324(m, 16856033, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cy = m.G1
	if cy == aG {
		bo = o
		aH = aG
		goto g
	}
	goto an
ao:
	bm = o
	goto ar
ap:
	bl = math.Float64frombits(uint64(0xfff0000000000000))
	goto aq
al:
	bp = bn
	goto f
G:
	W = base.F64_ne(z, z)
	if W != 0 {
		ab = V
		ac = W
		q = z
		goto d
	}
	aK = W
	goto H
J:
	G = base.F64_eq(c, float64(0))
	if G != 0 {
		bd = F
		be = G
		bA = c
		goto U
	}
	f = *(*float64)(unsafe.Add(a, uint32(F+8)))
	if base.F64_eq(f, float64(0)) != 0 {
		p = f
		goto c
	}
	br = base.F64_abs(c)
	bs = math.Float64frombits(uint64(0x7ff0000000000000))
	bt = base.F64_abs(f)
	if base.F64_eq(br, bs)&base.F64_ne(bt, bs) != 0 {
		p = f
		goto c
	}
	A = base.I64_reinterpret_f64(c)
	an = A << 1
	if an == 0 {
		goto h
	}
	if base.F64_ne(c, c) != 0 {
		goto h
	}
	s = base.I64_reinterpret_f64(f)
	aM = 2047
	X = base.I32_wrap_i64(int64(uint64(s)>>52)) & aM
	if X != aM {
		goto as
	}
h:
	bu = base.F64_mul(f, c)
	g = base.F64_div(bu, bu)
b:
	if base.F64_eq(br, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = g
		goto c
	}
	if base.F64_eq(bt, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	p = g
c:
	aY = base.F64_lt(base.F64_mul(c, p), float64(0))
	if aY != 0 {
		goto au
	}
	bw = p
av:
	ab = aY
	ac = G
	q = bw
	goto d
at:
	aZ = base.F64_lt(base.F64_mul(c, g), float64(0))
	if aZ != 0 {
		goto aw
	}
	bx = g
ax:
	a0 = aZ
	a1 = G
	by = bx
	goto K
as:
	bB = s << 1
	if uint64(bB) <= uint64(an) {
		goto ay
	}
	aN = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if X == 0 {
		goto az
	}
	H = X
	ao = s&4503599627370495 | 4503599627370496
aA:
	if aN == 0 {
		goto aB
	}
	I = aN
	ap = A&4503599627370495 | 4503599627370496
aC:
	if I < H {
		goto aD
	}
	as = ao
	aa = H
aE:
	at = as - ap
	if at < 0 {
		O = as
		goto i
	}
	if at != 0 {
		O = at
		goto i
	}
	g = base.F64_mul(f, float64(0))
	goto b
ay:
	if an == bB {
		goto aF
	}
	bv = f
aG:
	g = bv
	goto b
aF:
	bv = base.F64_mul(f, float64(0))
	goto aG
az:
	aO = 0
	bC = s << 12
	if 0 <= bC {
		goto aH
	}
	Y = aO
aI:
	H = Y
	ao = s << (uint(base.I64_extend_i32_u(1-Y)) % 64)
	goto aA
aH:
	bD = bC
	aP = aO
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
	bE = bD << 1
	if 0 <= bE {
		bD = bE
		aP = aQ
		goto aJ
	}
	Y = aQ
	goto aI
aB:
	aR = 0
	bF = A << 12
	if 0 <= bF {
		goto aK
	}
	Z = aR
aL:
	I = Z
	ap = A << (uint(base.I64_extend_i32_u(1-Z)) % 64)
	goto aC
aK:
	bG = bF
	aS = aR
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS - 1
	bH = bG << 1
	if 0 <= bH {
		bG = bH
		aS = aT
		goto aM
	}
	Z = aT
	goto aL
aD:
	aq = ao
	aU = H
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - ap
	if ar < 0 {
		bI = aq
		goto j
	}
	if ar != 0 {
		bI = ar
		goto j
	}
	g = base.F64_mul(f, float64(0))
	goto b
aO:
	as = bJ
	aa = I
	goto aE
j:
	bJ = bI << 1
	aV = aU - 1
	if I < aV {
		aq = bJ
		aU = aV
		goto aN
	}
	goto aO
i:
	if uint64(O) <= 4503599627370495 {
		goto aP
	}
	av = O
	J = aa
aQ:
	if 0 < J {
		goto aR
	}
	bL = int64(uint64(av) >> (uint(base.I64_extend_i32_u(1-J)) % 64))
aS:
	g = base.F64_reinterpret_i64(bL | s&int64(-9223372036854775807-1))
	goto b
aP:
	au = O
	aW = aa
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW - 1
	bK = au << 1
	if uint64(au) < 2251799813685248 {
		au = bK
		aW = aX
		goto aT
	}
	av = bK
	J = aX
	goto aQ
aR:
	bL = av - 4503599627370496 | base.I64_extend_i32_u(J)<<52
	goto aS
au:
	bw = base.F64_add(c, p)
	goto av
aw:
	bx = base.F64_add(c, g)
	goto ax
L:
	cO = *(*int32)(unsafe.Add(a, _consts[75]))
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cP
	K = cO
	goto M
N:
	a2 = 0
	cR = m.G1
	if cR == 2 {
		goto aU
	}
	ad = v
	ae = K
	af = 4
	ag = 16
	a3 = a2
aV:
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	a4 = a2
aX:
	c8 = m.G1
	if c8 == 0 {
		goto aY
	}
	ai = ad
	aj = a3
aZ:
	da = m.G1
	a8 = 0
	if base.B2i32(da == a8)|base.B2i32(a4 == a8) != 0 {
		goto a0
	}
	ba = ai
a1:
	dd = m.G1
	if dd == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dn = m.G1
	if dn == 1 {
		j = v
		k = K
		r = q
		l = 3
		goto a
	}
	y = bb
	goto O
aU:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ad = cW
	ae = cX
	af = cY
	ag = cZ
	a3 = c0
	goto aV
a3:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = L
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bb = 0
	goto k
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a4 = c7
	goto aX
aY:
	ah = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if ah != 0 {
		goto a4
	}
	a6 = ah
	a7 = 0
a5:
	ai = a6
	aj = a7
	goto aZ
a4:
	a5 = ah + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = a5
	a7 = c9
	goto a5
a0:
	L = 0
	a9 = 1
	m.StepsLeft = b - 1
	db = Fn2660(m, aj, ae, af, L, L, L, a9, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == a9 {
		goto a3
	}
	ba = db
	goto a1
a2:
	bb = ba
	goto k
P:
	*(*float64)(unsafe.Add(a, uint32(y+8))) = q
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6011(m, y)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = v
		k = y
		r = q
		l = 4
		goto a
	}
	goto S
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ak
V:
	bf = 0
	dt = m.G1
	if dt == 2 {
		goto a6
	}
	bg = bf
a7:
	dA = m.G1
	if dA == 2 {
		goto a8
	}
	bh = bf
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
	al = bg
bb:
	dJ = m.G1
	bi = 0
	if base.B2i32(dJ == bi)|base.B2i32(bh == bi) != 0 {
		goto bc
	}
bd:
	dL = m.G1
	if dL == 0 {
		goto be
	}
bf:
	dW = m.G1
	if dW == 1 {
		j = bd
		k = be
		r = bA
		l = 5
		goto a
	}
	goto W
a6:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bg = dz
	goto a7
bg:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bk
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = al
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bk
	goto bf
a8:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bh = dG
	goto a9
ba:
	dI = *(*int32)(unsafe.Add(a, _consts[78]))
	al = dI
	goto bb
bc:
	bj = 0
	m.StepsLeft = b - 1
	Fn2311(m, al, 16909440, bj)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq, ar, as int32
	var i, j, Q, q, R, r, l, n, o, at, au, av, aw, ax, ay, az int32
	var p, aA, aB, S, aC, J, k, aD, T, U, aE, aF, f, aG, s, aH int32
	var aI, t, aJ, K, V, aK, u, v, aL, aM, aN, b, aO, W, X, Y int32
	var Z, L, N, aa, aP, ab, aQ, aR, w, x, y, O, z, P, aS, aT int32
	var aU, c, aV, ac, aW, aX, A, B, C, D, E, F, G, H, I, aY int32
	var aZ, a0, a1, a2, a3, g, a4, a5, a6 int32
	var ad, a7, a8, ae, a9, ba, bb int64
	h = 0
	af = m.G1
	if af == 2 {
		goto b
	}
	i = l0
	j = l1
	Q = h
	q = h
	R = h
	r = h
	l = h
	n = h
	o = h
c:
	at = m.G1
	if at == 2 {
		goto d
	}
	p = h
e:
	aA = m.G1
	if aA == 0 {
		goto f
	}
	J = Q
	k = R
g:
	aD = m.G1
	T = 0
	if base.B2i32(aD == T)|base.B2i32(p == T) != 0 {
		goto h
	}
	f = J
i:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto j
	}
	t = q
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	u = t
	v = r
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 2) != 0 {
		goto n
	}
	b = u
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	w = i
	x = f
	y = k
	O = l
	z = n
	P = o
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 3) != 0 {
		goto r
	}
	c = x
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 36
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ak
	j = as
	Q = al
	q = am
	R = an
	r = ao
	l = ap
	n = aq
	o = ar
	goto c
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 36
	m.StepsLeft = d
	return 0
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	p = az
	goto e
f:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB&32512 == 17152 {
		S = i + 128
		aC = *(*int32)(unsafe.Add(a, uint32(S)))
		J = S
		k = aC
		goto g
	}
	m.StepsLeft = d
	return j
h:
	U = 1
	m.StepsLeft = d - 1
	aE = Fn2663(m, U, 16)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == U {
		A = i
		B = J
		C = q
		D = k
		E = r
		F = l
		G = n
		H = o
		I = 0
		goto a
	}
	f = aE
	goto i
j:
	s = 1
	m.StepsLeft = d - 1
	aH = Fn2663(m, s, s)
	a = m.M
	d = m.StepsLeft
	aI = m.G1
	if aI == s {
		A = i
		B = f
		C = q
		D = k
		E = r
		F = l
		G = n
		H = o
		I = s
		goto a
	}
	t = aH
	goto k
l:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	V = i + 172
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	u = aK
	v = V
	goto m
n:
	m.StepsLeft = d - 1
	aM = Fn3848(m, u, 64, 36)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = i
		B = f
		C = u
		D = k
		E = v
		F = l
		G = n
		H = o
		I = 2
		goto a
	}
	b = aM
	goto o
p:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	W = 12
	X = b + W
	Y = j + W
	a7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X))) = a7
	Z = 4
	L = j + Z
	a8 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = a8
	N = i + 176
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 2
	ab = b + 32
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aa
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&32767 | aP<<15
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N
	x = aR
	y = L
	O = ab
	z = Y
	P = X
	goto q
r:
	m.StepsLeft = d - 1
	aT = Fn3848(m, x, 43, 36)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		A = w
		B = x
		C = b
		D = y
		E = v
		F = O
		G = z
		H = P
		I = 3
		goto a
	}
	c = aT
	goto s
t:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	a9 = *(*int64)(unsafe.Add(a, uint32(y)))
	ba = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ba
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW&32767 | aX<<15
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	bb = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bb
	m.StepsLeft = d
	return b
}
func Fn4287(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bD, bE, bF, bG, bH, i, bI, bJ, bK, bL, bM, bN, bO, h, f int32
	var an, ao, I, ap, J, bP, bQ, bR, bS, bT, bU, bV, z, bW, bX, aq int32
	var ar, A, K, c, bY, B, as, d, at, bZ, b0, b1, j, C, b2, D int32
	var b3, au, b4, av, b5, o, aw, L, ax, ay, p, az, N, aA, aB, O int32
	var aC, aD, aE, q, aF, P, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO int32
	var R, S, b6, aP, E, T, b7, F, aQ, e, aR, b8, b9, ca, k, G int32
	var cb, H, cc, aS, cd, aT, ce, r, aU, U, aV, aW, s, aX, V, aY int32
	var aZ, W, a0, a1, a2, t, a3, X, a4, a5, Y, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, cf, bf, Z, bg, cg, aa, bh, g, bi, ch, ci, cj int32
	var u, ab, ck, cl, cm, cn, v, bj, bk, bl, bm, w, bn, ac, bo, bp int32
	var ad, bq, br, bs, x, bt, ae, bu, bv, af, bw, co, cp, bx, by, y int32
	var bz, ag, bA, bB, ah, bC, ai, aj, ak, al, am, cq, cr, cs, ct, cu int32
	var cv, l, cw, cx, cy int32
	n = 0
	bD = m.G1
	if bD == 2 {
		goto k
	}
	h = l0
	f = l1
	an = n
	ao = n
	I = n
	ap = n
	J = n
l:
	bP = m.G1
	if bP == 2 {
		goto m
	}
	z = n
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	A = an
	K = ao
	c = ap
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	B = J
r:
	as = A
	d = K
	at = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	j = as
	C = at
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	D = C
w:
	b3 = m.G1
	au = 0
	if base.B2i32(b3 == au)|base.B2i32(z == au) != 0 {
		goto x
	}
y:
	av = D
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aK = j
	aL = d
	aM = av
B:
	aN = aK
	aO = aL
	R = aM
	S = B
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	E = aN
	T = aO
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	F = S
G:
	aQ = E
	e = T
	aR = R
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	k = aQ
	G = aR
J:
	cb = m.G1
	if cb == 0 {
		goto K
	}
	H = G
L:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(z == 1) != 0 {
		goto M
	}
N:
	aT = H
O:
	ce = m.G1
	if ce == 0 {
		goto P
	}
	a8 = k
	a9 = e
	ba = aT
Q:
	bb = a8
	bc = a9
	bd = ba
	be = F
R:
	cf = m.G1
	if cf == 0 {
		goto S
	}
	Z = bb
	bg = bc
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	aa = be
V:
	bh = Z
	g = bg
	bi = bd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto X
	}
	u = bh
	ab = bi
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
aa:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(z == 2) != 0 {
		goto ab
	}
i:
	cn = m.G1
	if cn == 0 {
		goto ac
	}
j:
	cp = m.G1
	if cp == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 28
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = bI
	f = bO
	an = bJ
	ao = bK
	I = bL
	ap = bM
	J = bN
	goto l
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = am
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 28
	m.StepsLeft = b
	return
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	z = bV
	goto n
o:
	bX = m.G0
	aq = bX - 48
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	A = base.B2i32(uint32(ar) < 2)
	K = ar
	c = aq
	goto p
q:
	if A != 0 {
		aN = A
		aO = K
		R = I
		S = J
		goto C
	}
	B = h + 208
	goto r
t:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	b1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = b1
	C = base.B2i32(b0&32 == 0)
	goto u
v:
	if C != 0 {
		av = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16854198
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 14953
	D = c + 32
	goto w
x:
	m.StepsLeft = b - 1
	Fn4162(m, h, 16955316, D)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ai = j
		aj = d
		ak = D
		al = B
		am = 0
		goto a
	}
	goto y
A:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = 0
	L = base.B2i32(o == aw)
	if L == aw {
		goto af
	}
ag:
	if d == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	if aD != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn7301(m, d)
	a = m.M
	b = m.StepsLeft
b:
	aJ = base.B2i32(1 < uint32(j))
	if 1 < uint32(j) {
		as = aJ
		d = j
		at = L
		goto s
	}
	aK = aJ
	aL = j
	aM = L
	goto B
af:
	if o == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	if ax != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn7301(m, o)
	a = m.M
	b = m.StepsLeft
c:
	goto ag
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+552)))
	m.StepsLeft = b - 1
	p = Fn7305(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, o)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	az = ay + 4
	N = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(N) < uint32(p) {
		goto aj
	}
	aA = p
ak:
	*(*int32)(unsafe.Add(a, uint32(az))) = N - aA
	aB = ay + 632
	O = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(O) < uint32(p) {
		goto al
	}
	aC = p
am:
	*(*int32)(unsafe.Add(a, uint32(aB))) = O - aC
	goto c
aj:
	aA = N
	goto ak
al:
	aC = O
	goto am
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+552)))
	m.StepsLeft = b - 1
	q = Fn7305(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, d)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto b
	}
	aF = aE + 4
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(P) < uint32(q) {
		goto an
	}
	aG = q
ao:
	*(*int32)(unsafe.Add(a, uint32(aF))) = P - aG
	aH = aE + 632
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(Q) < uint32(q) {
		goto ap
	}
	aI = q
aq:
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q - aI
	goto b
an:
	aG = P
	goto ao
ap:
	aI = Q
	goto aq
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	E = base.B2i32(uint32(aP) < 2)
	T = aP
	goto E
F:
	if E != 0 {
		bb = E
		bc = T
		bd = R
		be = S
		goto R
	}
	F = h + 208
	goto G
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ca = *(*int32)(unsafe.Add(a, uint32(e+12)))
	k = ca
	G = base.B2i32(b9&32 == 0)
	goto J
K:
	if G != 0 {
		aT = G
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16854198
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 14953
	H = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn4162(m, h, 16955316, H)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cd = m.G1
	if cd == aS {
		ai = k
		aj = e
		ak = H
		al = F
		am = aS
		goto a
	}
	goto N
P:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = 0
	U = base.B2i32(r == aU)
	if U == aU {
		goto ar
	}
as:
	if e == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a1 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
d:
	a7 = base.B2i32(1 < uint32(k))
	if 1 < uint32(k) {
		aQ = a7
		e = k
		aR = U
		goto H
	}
	a8 = a7
	a9 = k
	ba = U
	goto Q
ar:
	if r == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	if aV != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn7301(m, r)
	a = m.M
	b = m.StepsLeft
e:
	goto as
au:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+552)))
	m.StepsLeft = b - 1
	s = Fn7305(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, r)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto e
	}
	aX = aW + 4
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(V) < uint32(s) {
		goto av
	}
	aY = s
aw:
	*(*int32)(unsafe.Add(a, uint32(aX))) = V - aY
	aZ = aW + 632
	W = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(W) < uint32(s) {
		goto ax
	}
	a0 = s
ay:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W - a0
	goto e
av:
	aY = V
	goto aw
ax:
	a0 = W
	goto ay
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+552)))
	m.StepsLeft = b - 1
	t = Fn7305(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto d
	}
	a3 = a2 + 4
	X = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(X) < uint32(t) {
		goto az
	}
	a4 = t
aA:
	*(*int32)(unsafe.Add(a, uint32(a3))) = X - a4
	a5 = a2 + 632
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(Y) < uint32(t) {
		goto aB
	}
	a6 = t
aC:
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y - a6
	goto d
az:
	a4 = X
	goto aA
aB:
	a6 = Y
	goto aC
S:
	bf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Z = base.B2i32(uint32(bf) < 2)
	bg = bf
	goto T
U:
	if Z != 0 {
		goto j
	}
	aa = h + 208
	goto V
X:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	u = cj
	ab = base.B2i32(ci&32 == 0)
	goto Y
Z:
	if ab != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16854198
	*(*int32)(unsafe.Add(a, uint32(c))) = 14953
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4162(m, h, 16955316, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ai = u
		aj = g
		ak = ab
		al = aa
		am = 2
		goto a
	}
	goto i
ac:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = 0
	bk = base.B2i32(v == bj)
	if bk == bj {
		goto aD
	}
aE:
	if g == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	if br != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn7301(m, g)
	a = m.M
	b = m.StepsLeft
f:
	co = base.B2i32(1 < uint32(u))
	if 1 < uint32(u) {
		bh = co
		g = u
		bi = bk
		goto W
	}
	goto j
aD:
	if v == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, _consts[13]))
	if bl != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn7301(m, v)
	a = m.M
	b = m.StepsLeft
g:
	goto aE
aG:
	bm = *(*int32)(unsafe.Add(a, uint32(bl+552)))
	m.StepsLeft = b - 1
	w = Fn7305(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, v)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto g
	}
	bn = bm + 4
	ac = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(ac) < uint32(w) {
		goto aH
	}
	bo = w
aI:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ac - bo
	bp = bm + 632
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(ad) < uint32(w) {
		goto aJ
	}
	bq = w
aK:
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad - bq
	goto g
aH:
	bo = ac
	goto aI
aJ:
	bq = ad
	goto aK
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(br+552)))
	m.StepsLeft = b - 1
	x = Fn7305(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, g)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto f
	}
	bt = bs + 4
	ae = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(ae) < uint32(x) {
		goto aL
	}
	bu = x
aM:
	*(*int32)(unsafe.Add(a, uint32(bt))) = ae - bu
	bv = bs + 632
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(af) < uint32(x) {
		goto aN
	}
	bw = x
aO:
	*(*int32)(unsafe.Add(a, uint32(bv))) = af - bw
	goto f
aL:
	bu = ae
	goto aM
aN:
	bw = af
	goto aO
ad:
	if f == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, _consts[13]))
	if bx != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn7301(m, f)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = c + 48
	goto ae
aP:
	by = *(*int32)(unsafe.Add(a, uint32(bx+552)))
	m.StepsLeft = b - 1
	y = Fn7305(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, f)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto h
	}
	bz = by + 4
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(ag) < uint32(y) {
		goto aQ
	}
	bA = y
aR:
	*(*int32)(unsafe.Add(a, uint32(bz))) = ag - bA
	bB = by + 632
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(ah) < uint32(y) {
		goto aS
	}
	bC = y
aT:
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah - bC
	goto h
aQ:
	bA = ag
	goto aR
aS:
	bC = ah
	goto aT
}
func Fn4289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bw, bx, by, bz, bA, r, bB, bC, bD, bE, bF, bG, bH, c, s int32
	var aI, h, aJ, aK, aL, bI, bJ, bK, bL, bM, bN, bO, C, bP, bQ, aM int32
	var ai, t, bR, aN, aj, I, ak, bS, aO, D, bT, bU, al, J, z, aP int32
	var E, bV, bW, K, aQ, aR, bX, bY, L, N, bZ, b0, aS, b1, b2, u int32
	var d, b3, aT, b4, aU, i, O, P, F, b5, aV, A, b6, b7, b8, b9 int32
	var ca, j, cb, cc, cd, ce, cf, cg, ch, ci, cj, e, G, am, Q, an int32
	var aW, aX, aY, ao, ck, cl, cm, cn, co, cp, cq, ap, cr, cs, aZ, ct int32
	var cu, cv, a0, a1, cw, cx, R, S, aq, ar, cy, a2, cz, cA, a3, cB int32
	var a4, cC, a5, cD, cE, cF, T, as, at, au, cG, cH, a6, cI, a7, cJ int32
	var a8, a9, ba, bb, bc, cK, cL, cM, cN, cO, cP, k, cQ, cR, cS, cT int32
	var cU, av, cV, cW, cX, U, V, W, cY, bd, cZ, v, o, p, q, g int32
	var c0, w, c1, B, c2, c3, c4, c5, c6, l, c7, c8, c9, da, db, dc int32
	var dd, de, df, f, H, aw, X, ax, be, bf, bg, ay, dg, dh, di, dj int32
	var dk, dl, dm, az, dn, do, bh, dp, dq, dr, bi, bj, ds, dt, Y, Z int32
	var aA, aB, du, bk, dv, dw, bl, dx, bm, dy, bn, dz, dA, dB, aa, aC int32
	var aD, aE, dC, dD, bo, dE, bp, dF, bq, br, bs, bt, bu, dG, dH, dI int32
	var dJ, dK, dL, n, dM, dN, dO, dP, dQ, bv, dR, dS, dT, aF, aG, aH int32
	var dU, dV, dW, ab, ac, ad, ae, af, ag, ah, dX, dY, dZ, d0, d1, d2 int32
	var x, d3, d4, d5 int32
	y = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	c = l0
	s = l1
	aI = y
	h = y
	aJ = y
	aK = y
	aL = y
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	C = y
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	ai = aI
	t = aK
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	aj = ai
	I = aJ
	ak = aL
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	i = s
	O = aj
	P = I
	F = ak
r:
	b5 = m.G1
	aV = 0
	if base.B2i32(b5 == aV)|base.B2i32(C == aV) != 0 {
		goto s
	}
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	U = O
	V = h
	W = P
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(C == 1) != 0 {
		goto w
	}
x:
	v = i
	o = U
	p = V
	q = W
	g = F
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	w = v
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(C == 2) != 0 {
		goto A
	}
B:
	dQ = m.G1
	if dQ == 0 {
		goto C
	}
	aF = c
	aG = o
	aH = g
D:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(C == 3) != 0 {
		goto E
	}
b:
	dW = m.G1
	if dW == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	c = bB
	s = bC
	aI = bD
	h = bH
	aJ = bE
	aK = bF
	aL = bG
	goto j
c:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = ah
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ae
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	m.StepsLeft = b
	return
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	C = bO
	goto l
m:
	bQ = m.G0
	aM = bQ - 32
	m.G0 = aM
	ai = base.B2i32(s == 0)
	t = aM
	goto n
o:
	if ai != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = aN
	I = base.B2i32(aN&32512 == 20224)
	ak = 0
	goto p
q:
	if I != 0 {
		goto H
	}
	al = s
	J = aj
	z = ak
I:
	aP = base.B2i32(J&32512 != 19456)
	if J&32512 != 19456 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bV = base.B2i32(E == 0)
	if E == 0 {
		v = E
		o = bV
		p = h
		q = aP
		g = z
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	K = E
	aQ = bW
K:
	if aQ&32512 != 19712 {
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K+28)))
	u = aP
	d = bY
d:
	b3 = base.B2i32(d == 0)
	if d == 0 {
		v = b3
		o = d
		p = h
		q = u
		g = z
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = base.B2i32(aT&32512 != 11520)
	if aT&32512 != 11520 {
		v = b4
		o = d
		p = h
		q = u
		g = z
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aU != 0 {
		v = aU
		o = d
		p = h
		q = u
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16787396
	i = d + 4
	O = t + 16
	P = u
	F = z
	goto r
H:
	aO = *(*int32)(unsafe.Add(a, uint32(s+28)))
	D = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bT = base.B2i32(D == 0)
	if D == 0 {
		v = D
		o = bT
		p = h
		q = I
		g = aO
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	al = D
	J = bU
	z = aO
	goto I
M:
	L = K
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L+32)))
	bZ = base.B2i32(N == 0)
	if N == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = base.B2i32(b0&32512 != 11008)
	if aS == 0 {
		L = N
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L+24)))
	u = aS
	d = b2
	goto d
J:
	K = al
	aQ = J
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	bX = base.B2i32(aR&32512 != 11008)
	if aR&32512 != 11008 {
		u = bX
		d = 0
		goto d
	}
	goto M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(L+24)))
	u = bZ
	d = b1
	goto d
s:
	A = 0
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	e = c
	G = i
	am = 16807276
	Q = O
	an = A
	aW = A
	aX = A
	aY = A
	ao = A
Q:
	ck = m.G1
	if ck == 2 {
		goto R
	}
	ap = A
S:
	cr = m.G1
	if cr == 0 {
		goto T
	}
	R = G
	S = aW
	aq = aX
	ar = aY
U:
	cy = m.G1
	a2 = 0
	if base.B2i32(cy == a2)|base.B2i32(ap == a2) != 0 {
		goto V
	}
	a3 = R
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	T = e
	as = a3
	at = an
	au = ao
Y:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(ap == 1) != 0 {
		goto Z
	}
	a7 = T
aa:
	cJ = m.G1
	if cJ == 0 {
		goto ab
	}
e:
	cT = m.G1
	if cT == 1 {
		ab = c
		ac = i
		ad = O
		ae = h
		af = P
		ag = F
		ah = 0
		goto c
	}
	goto t
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cb
	G = cj
	am = cc
	Q = cd
	an = ce
	aW = cf
	aX = cg
	aY = ch
	ao = ci
	goto Q
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bc
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bb
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	goto e
R:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ap = cq
	goto S
T:
	cs = m.G0
	aZ = cs - 16
	m.G0 = aZ
	if G != 0 {
		goto ac
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cv = *(*int32)(unsafe.Add(a, uint32(e+36)))
	a0 = cu - cv
	a1 = e + 116
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(a1)))
	cx = *(*int32)(unsafe.Add(a, uint32(e+148)))
	R = cx
	S = aZ
	aq = a0
	ar = cw
	goto U
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(G+12)))
	a0 = ct
	a1 = G + 8
	goto ad
V:
	m.StepsLeft = b - 1
	cz = Fn3124(m, R)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		a8 = e
		a9 = R
		ba = an
		bb = ao
		bc = 0
		goto f
	}
	a3 = cz
	goto W
X:
	a4 = e + 208
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC | 512
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	a5 = e + 212
	cD = *(*int32)(unsafe.Add(a, uint32(a5)))
	cE = *(*int32)(unsafe.Add(a, uint32(e+124)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+128)))
	T = cF
	as = a5
	at = cD
	au = cE
	goto Y
Z:
	m.StepsLeft = b - 1
	cH = Fn2310(m, at, au, ar, aq, T, am, Q)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cI = m.G1
	if cI == a6 {
		a8 = T
		a9 = as
		ba = at
		bb = au
		bc = a6
		goto f
	}
	a7 = cH
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(as))) = a7
	m.G0 = S + 16
	goto e
u:
	av = *(*int32)(unsafe.Add(a, uint32(c+116)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if av != cV {
		v = i
		o = av
		p = h
		q = P
		g = F
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+212)))
	cX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	U = av
	V = cX
	W = cW
	goto v
w:
	m.StepsLeft = b - 1
	Fn4284(m, i, W, i, U, V)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cZ = m.G1
	if cZ == bd {
		ab = c
		ac = i
		ad = U
		ae = V
		af = W
		ag = F
		ah = bd
		goto c
	}
	goto x
y:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16787360
	w = g + 4
	goto z
A:
	B = 0
	c2 = m.G1
	if c2 == 2 {
		goto ae
	}
	f = c
	H = w
	aw = 16807276
	X = t
	ax = B
	be = B
	bf = B
	bg = B
	ay = B
af:
	dg = m.G1
	if dg == 2 {
		goto ag
	}
	az = B
ah:
	dn = m.G1
	if dn == 0 {
		goto ai
	}
	Y = H
	Z = be
	aA = bf
	aB = bg
aj:
	du = m.G1
	bk = 0
	if base.B2i32(du == bk)|base.B2i32(az == bk) != 0 {
		goto ak
	}
	bl = Y
al:
	dx = m.G1
	if dx == 0 {
		goto am
	}
	aa = f
	aC = bl
	aD = ax
	aE = ay
an:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(az == 1) != 0 {
		goto ao
	}
	bp = aa
ap:
	dF = m.G1
	if dF == 0 {
		goto aq
	}
g:
	dP = m.G1
	if dP == 1 {
		ab = c
		ac = w
		ad = o
		ae = p
		af = q
		ag = g
		ah = 2
		goto c
	}
	goto B
ae:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	da = *(*int32)(unsafe.Add(a, uint32(l)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	de = *(*int32)(unsafe.Add(a, uint32(l)+32))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = c7
	H = df
	aw = c8
	X = c9
	ax = da
	be = db
	bf = dc
	bg = dd
	ay = de
	goto af
h:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bu
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bt
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 36
	goto g
ag:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	az = dm
	goto ah
ai:
	do = m.G0
	bh = do - 16
	m.G0 = bh
	if H != 0 {
		goto ar
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dr = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bi = dq - dr
	bj = f + 116
as:
	ds = *(*int32)(unsafe.Add(a, uint32(bj)))
	dt = *(*int32)(unsafe.Add(a, uint32(f+148)))
	Y = dt
	Z = bh
	aA = bi
	aB = ds
	goto aj
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bi = dp
	bj = H + 8
	goto as
ak:
	m.StepsLeft = b - 1
	dv = Fn3124(m, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bq = f
		br = Y
		bs = ax
		bt = ay
		bu = 0
		goto h
	}
	bl = dv
	goto al
am:
	bm = f + 208
	dy = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy | 512
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	bn = f + 212
	dz = *(*int32)(unsafe.Add(a, uint32(bn)))
	dA = *(*int32)(unsafe.Add(a, uint32(f+124)))
	dB = *(*int32)(unsafe.Add(a, uint32(f+128)))
	aa = dB
	aC = bn
	aD = dz
	aE = dA
	goto an
ao:
	m.StepsLeft = b - 1
	dD = Fn2310(m, aD, aE, aB, aA, aa, aw, X)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dE = m.G1
	if dE == bo {
		bq = aa
		br = aC
		bs = aD
		bt = aE
		bu = bo
		goto h
	}
	bp = dD
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bp
	m.G0 = Z + 16
	goto g
C:
	bv = *(*int32)(unsafe.Add(a, uint32(c+116)))
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if bv != dR {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+212)))
	dT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = dT
	aG = dS
	aH = bv
	goto D
E:
	m.StepsLeft = b - 1
	Fn4284(m, w, aG, w, aH, aF)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ab = aF
		ac = w
		ad = aG
		ae = p
		af = q
		ag = aH
		ah = 3
		goto c
	}
	goto b
F:
	m.G0 = t + 32
	goto G
}
func Fn4373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ay, az, aA, aB, aC, q, aD, aE, aF, aG, aH, aI, aJ, c, S int32
	var T, U, V, W, w, aK, aL, aM, aN, aO, aP, aQ, e, aR, aS, X int32
	var Y, Z, aa, ab, x, n, r, G, H, aT, ac, ad, aU, aV, aW, aX int32
	var aY, ae, aZ, a0, y, af, a1, a2, a3, a4, a5, a6, a7, ag, a8, a9 int32
	var I, ba, ah, bb, bc, ai, bd, be, bf, bg, bh, bi, bj, aj, bk, bl int32
	var bm, ak, bn, d, bo, bp, z, bq, al, J, K, br, bs, am, bt, t int32
	var bu, an, ao, A, f, bv, bw, bx, L, by, B, bz, ap, bA, bB, o int32
	var bC, bD, bE, bF, aq, ar, C, bG, bH, bI, bJ, N, as, at, bK, D int32
	var bL, bM, E, bN, au, O, P, bO, bP, bQ, u, bR, av, aw, Q, v int32
	var bS, bT, bU, F, bV, bW, ax, bX, bY, R, bZ, b0, b1, g, h, i int32
	var j, k, l, b2, b3, b4, b5, b6, b7, s, b8, b9, ca int32
	_ = bH
	p = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	c = l0
	S = p
	T = p
	U = p
	V = p
	W = p
	w = p
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	e = p
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	x = S
	n = T
	r = U
	G = V
	H = W
i:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(e == ac) != 0 {
		goto j
	}
	d = G
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	z = x
m:
	bq = m.G1
	if z != 0 {
		goto n
	}
	al = 1
o:
	if al != 0 {
		goto p
	}
	A = z
	f = w
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	L = A
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	B = L
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	o = B
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
y:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto z
	}
	aq = base.B2i32(n == 0)
A:
	if aq != 0 {
		goto B
	}
	ar = 1
C:
	if ar != 0 {
		goto D
	}
	at = n
E:
	bK = m.G1
	if bK != 0 {
		goto F
	}
	D = base.B2i32(0 <= c)
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	E = at
I:
	bN = m.G1
	if E != 0 {
		goto J
	}
	au = 1
K:
	if au != 0 {
		goto L
	}
	Q = D
	v = E
M:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 7) != 0 {
		goto N
	}
	F = Q
O:
	bV = m.G1
	if bV == 0 {
		goto P
	}
Q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 8) != 0 {
		goto R
	}
	R = F
S:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 9) != 0 {
		goto T
	}
b:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aD
	S = aJ
	T = aE
	U = aF
	V = aG
	W = aH
	w = aI
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = l
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 28
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aQ
	goto g
h:
	aS = m.G0
	X = aS - 32
	m.G0 = X
	Y = c ^ -1
	if c < 0 {
		goto V
	}
	Z = c
W:
	aa = c >> 31
	ab = aa ^ c
	x = ab - aa
	n = Z
	r = X
	G = ab
	H = Y
	goto i
V:
	Z = Y
	goto W
j:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto X
	}
	y = x
	af = ad
Y:
	a1 = m.G1
	if a1 == 2 {
		goto Z
	}
	ag = ad
aa:
	a8 = m.G1
	if a8 == 0 {
		goto ab
	}
	I = af
ac:
	ba = m.G1
	ah = 0
	if base.B2i32(ba == ah)|base.B2i32(ag == ah) != 0 {
		goto ad
	}
	ai = y
ae:
	bd = m.G1
	if bd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		g = c
		h = x
		i = n
		j = G
		k = w
		l = 0
		goto a
	}
	d = ak
	goto k
X:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = aZ
	af = a0
	goto Y
ag:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = I
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	ak = 0
	goto c
Z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ag = a7
	goto aa
ab:
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	I = a9
	goto ac
ad:
	m.StepsLeft = b - 1
	bb = Fn1386(m, I, y)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto ag
	}
	ai = bb
	goto ae
af:
	ak = ai
	goto c
l:
	bp = *(*int32)(unsafe.Add(a, _consts[79]))
	z = bp
	goto m
n:
	al = bq
	goto o
p:
	J = z
	K = w
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto ai
	}
	t = J
aj:
	bu = m.G1
	if bu == 0 {
		goto ak
	}
	ao = K
al:
	A = t
	f = ao
	goto q
ai:
	m.StepsLeft = b - 1
	bs = Fn5582(m, 16817174, 3)
	a = m.M
	b = m.StepsLeft
	am = 1
	bt = m.G1
	if bt == am {
		g = c
		h = J
		i = n
		j = d
		k = K
		l = am
		goto a
	}
	t = bs
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[79])) = t
	an = base.B2i32(t == 0)
	if t == 0 {
		J = t
		K = an
		goto ah
	}
	ao = an
	goto al
r:
	m.StepsLeft = b - 1
	bw = Fn5587(m, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = c
		h = A
		i = n
		j = d
		k = f
		l = 2
		goto a
	}
	L = bw
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	B = r + 16
	goto u
v:
	ap = 1
	m.StepsLeft = b - 1
	bA = Fn1388(m, ap, B)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ap {
		g = c
		h = B
		i = n
		j = d
		k = f
		l = 3
		goto a
	}
	o = bA
	goto w
x:
	m.StepsLeft = b - 1
	Fn6011(m, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = c
		h = o
		i = n
		j = d
		k = f
		l = 4
		goto a
	}
	goto y
z:
	aq = f
	goto A
B:
	ar = bE
	goto C
D:
	C = n
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	as = C
aq:
	at = as
	goto E
an:
	m.StepsLeft = b - 1
	bH = Fn1400(m, d, o)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = c
		h = o
		i = C
		j = d
		k = f
		l = 5
		goto a
	}
	goto ao
ap:
	N = C - 1
	if N != 0 {
		C = N
		goto am
	}
	as = N
	goto aq
F:
	D = c
	goto G
H:
	if D != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[80]))
	E = bM
	goto I
J:
	au = bN
	goto K
L:
	O = D
	P = E
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	u = P
at:
	bR = m.G1
	if bR == 0 {
		goto au
	}
	aw = O
av:
	Q = aw
	v = u
	goto M
as:
	m.StepsLeft = b - 1
	bP = Fn5582(m, 16784895, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = O
		h = o
		i = P
		j = d
		k = f
		l = 6
		goto a
	}
	u = bP
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[80])) = u
	av = base.B2i32(u == 0)
	if u == 0 {
		O = av
		P = u
		goto ar
	}
	aw = av
	goto av
N:
	m.StepsLeft = b - 1
	bT = Fn5587(m, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = Q
		h = o
		i = v
		j = d
		k = f
		l = 7
		goto a
	}
	F = bT
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	goto Q
R:
	ax = 1
	m.StepsLeft = b - 1
	bX = Fn1388(m, ax, r)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ax {
		g = F
		h = o
		i = v
		j = d
		k = f
		l = 8
		goto a
	}
	R = bX
	goto S
T:
	m.StepsLeft = b - 1
	Fn1398(m, d, H, R)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = R
		h = o
		i = v
		j = d
		k = f
		l = 9
		goto a
	}
	goto b
U:
	m.G0 = r + 32
	m.StepsLeft = b
	return d
}
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, G, e, Y int32
	var Z, ax, aa, a1, a2, a3, a4, a5, a6, a7, h, a8, a9, ay, f, ba int32
	var az, bb, bc, H, bd, v, w, i, be, ab, bf, bg, bh, I, bi, ac int32
	var bj, bk, bl, bm, bn, J, bo, bp, bq, br, r, d, j, aA, bs, bt int32
	var bu, bv, bw, bx, by, x, bz, aB, aC, y, bA, ad, z, bB, aD, aE int32
	var bC, bD, A, bE, bF, B, C, bG, aF, bH, aG, bI, K, bJ, L, bK int32
	var aH, bL, bM, ae, bN, aI, aJ, af, aK, bO, aL, aM, aN, aO, bP, bQ int32
	var ag, bR, bS, bT, N, O, P, Q, R, bU, bV, bW, bX, bY, bZ, S int32
	var b0, b1, b2, ah, b3, c, b4, aP, b5, b6, ai, g, T, b7, aj, ak int32
	var b8, b9, al, ca, am, D, U, cb, an, ao, cc, cd, ap, ce, aq, E int32
	var V, cf, ar, as, cg, ch, at, ci, au, F, W, cj, ck, cl, cm, av int32
	var X, aw, cn, co, cp, cq, k, l, n, o, p, q, cr, cs, ct, cu int32
	var cv, cw, t, cx, cy, cz int32
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	G = l0
	e = l1
	Y = u
	Z = u
	ax = u
	aa = u
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	h = u
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	f = ax
o:
	ba = m.G1
	az = 0
	if base.B2i32(ba == az)|base.B2i32(h == az) != 0 {
		goto p
	}
	H = G
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	v = Y
	w = Z
	i = aa
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	I = H
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	c = w
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	g = I
	T = v
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	ak = T
C:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	al = ak
f:
	ca = m.G1
	if ca == 0 {
		goto F
	}
	D = e
	U = al
G:
	cb = m.G1
	if cb == 0 {
		goto H
	}
	ao = U
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	ap = ao
g:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	E = D
	V = ap
M:
	cf = m.G1
	if cf == 0 {
		goto N
	}
	as = V
O:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	at = as
h:
	ci = m.G1
	if ci == 0 {
		goto R
	}
	F = E
	W = at
S:
	cj = m.G1
	if cj == 0 {
		goto T
	}
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
c:
	cm = m.G1
	if cm == 0 {
		goto W
	}
	X = g
	aw = F
X:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
Z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
d:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	G = aV
	e = a0
	Y = aW
	Z = aX
	ax = aY
	aa = aZ
	goto k
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = q
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto m
n:
	a9 = m.G0
	ay = a9 - 16
	m.G0 = ay
	f = ay
	goto o
p:
	m.StepsLeft = b - 1
	bb = Fn2338(m, G, 17928904)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = G
		l = e
		n = Y
		o = Z
		p = aa
		q = 0
		goto a
	}
	H = bb
	goto q
r:
	v = f + 8
	w = f + 12
	i = f + 4
	goto s
t:
	ab = 1
	m.StepsLeft = b - 1
	Fn4436(m, H, e, w, v, i, f, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ab {
		k = H
		l = e
		n = v
		o = w
		p = i
		q = ab
		goto a
	}
	goto u
v:
	bh = *(*int32)(unsafe.Add(a, _consts[81]))
	I = bh
	goto w
x:
	ac = 0
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	r = I
	d = 20
	j = 17928904
	aA = ac
ad:
	bs = m.G1
	if bs == 2 {
		goto ae
	}
	x = ac
af:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	aC = ac
	y = aA
ah:
	bA = m.G1
	if bA == 0 {
		goto ai
	}
	z = y
aj:
	bB = m.G1
	aD = 0
	if base.B2i32(bB == aD)|base.B2i32(x == aD) != 0 {
		goto ak
	}
	A = j
al:
	bE = m.G1
	if bE == 0 {
		goto am
	}
	B = A
	C = z
i:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(x == 1) != 0 {
		goto an
	}
	K = B
ao:
	bJ = m.G1
	if bJ != 0 {
		goto ap
	}
	L = K + 16
aq:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 2) != 0 {
		goto ar
	}
	ae = d
as:
	bN = m.G1
	if bN == 0 {
		goto at
	}
au:
	aI = L
	aJ = ae
	af = K
	aK = C
av:
	bO = m.G1
	if bO == 0 {
		goto aw
	}
	aL = aI
	aM = aJ
	aN = af
	aO = aK
ax:
	bP = m.G1
	if bP == 0 {
		goto ay
	}
	ag = aL
az:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(x == 3) != 0 {
		goto aA
	}
aB:
	bT = m.G1
	if bT == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		k = I
		l = e
		n = v
		o = w
		p = i
		q = 2
		goto a
	}
	c = ah
	goto y
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	br = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = bo
	d = bp
	j = bq
	aA = br
	goto ad
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = R
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	ah = 0
	goto e
ae:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	x = by
	goto af
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(j+32)))
	aC = base.B2i32(aB&2 == 0)
	y = aB
	goto ah
ai:
	if aC != 0 {
		B = j
		C = y
		goto i
	}
	if y&1 == 0 {
		aL = r
		aM = d
		aN = j
		aO = y
		goto ax
	}
	ad = d + 16
	if 320 < uint32(ad) {
		B = j
		C = ad
		goto i
	}
	z = ad
	goto aj
ak:
	aE = 0
	m.StepsLeft = b - 1
	bC = Fn2668(m, r, 2, aE, j, z)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		N = r
		O = d
		P = j
		Q = z
		R = aE
		goto b
	}
	A = bC
	goto al
am:
	bF = base.B2i32(d == 0)
	if d == 0 {
		aI = bF
		aJ = d
		af = A
		aK = z
		goto av
	}
	base.MemoryFill(m, A+16, int32(0), d)
	ah = A
	goto e
an:
	aF = 0
	m.StepsLeft = b - 1
	bH = Fn2668(m, r, aF, aF, B, 20)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bI = m.G1
	if bI == aG {
		N = r
		O = d
		P = B
		Q = C
		R = aG
		goto b
	}
	K = bH
	goto ao
ap:
	L = r
	goto aq
ar:
	aH = 1
	m.StepsLeft = b - 1
	bL = Fn2663(m, aH, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aH {
		N = L
		O = d
		P = K
		Q = C
		R = 2
		goto b
	}
	ae = bL
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(L))) = ae
	goto au
aw:
	ah = af
	goto e
ay:
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	ag = bQ
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2311(m, ag, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = ag
		O = aM
		P = aN
		Q = aO
		R = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = c + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if b5&2 == 0 {
		goto aD
	}
	ai = aP
aE:
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	g = ai
	T = base.B2i32(e == 0)
	goto A
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ai = b6
	goto aE
B:
	if T != 0 {
		al = T
		goto f
	}
	aj = e & 3
	if aj != 0 {
		al = aj
		goto f
	}
	ak = aj
	goto C
D:
	m.StepsLeft = b - 1
	Fn2721(m, c, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = g
		l = e
		n = ak
		o = c
		p = i
		q = 3
		goto a
	}
	goto E
F:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = am
	D = am
	U = base.B2i32(am == 0)
	goto G
H:
	if U != 0 {
		ap = U
		goto g
	}
	an = D & 3
	if an != 0 {
		ap = an
		goto g
	}
	ao = an
	goto I
J:
	m.StepsLeft = b - 1
	Fn2721(m, c, D)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = g
		l = D
		n = ao
		o = c
		p = i
		q = 4
		goto a
	}
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aq
	E = aq
	V = base.B2i32(aq == 0)
	goto M
N:
	if V != 0 {
		at = V
		goto h
	}
	ar = E & 3
	if ar != 0 {
		at = ar
		goto h
	}
	as = ar
	goto O
P:
	m.StepsLeft = b - 1
	Fn2721(m, c, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = g
		l = E
		n = as
		o = c
		p = i
		q = 5
		goto a
	}
	goto Q
R:
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = au
	F = au
	W = base.B2i32(au == 0)
	goto S
T:
	if W != 0 {
		goto c
	}
	if F&3 != 0 {
		goto c
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2721(m, c, F)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = g
		l = F
		n = W
		o = c
		p = i
		q = 6
		goto a
	}
	goto c
W:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = av
	X = av
	aw = base.B2i32(av == 0)
	goto X
Y:
	if aw != 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2721(m, c, X)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = X
		l = aw
		n = W
		o = c
		p = i
		q = 7
		goto a
	}
	goto d
ab:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
}
func Fn4435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bS, bT, bU, bV, bW, e, bX, bY, bZ, b0, b1, b2, b3, b4, aT int32
	var v, p, f, w, aU, aV, aW, b5, b6, b7, b8, b9, ca, cb, q, cc int32
	var cd, aX, aY, ce, cf, as, cg, r, ch, ci, aZ, at, a0, a1, cj, ck int32
	var cl, a2, x, d, c, N, O, cm, cn, a3, co, P, y, z, cp, a4 int32
	var au, cq, cr, cs, ct, cu, h, cv, cw, cx, cy, cz, cA, cB, A, s int32
	var Q, R, S, T, a5, cC, cD, cE, cF, cG, cH, cI, av, cJ, cK, U int32
	var a6, cL, cM, cN, a7, cO, V, a8, a9, cP, ba, bb, cQ, cR, aw, cS int32
	var W, cT, cU, bc, cV, bd, cW, be, bf, cX, cY, cZ, c0, c1, c2, i int32
	var c3, c4, c5, ax, c6, ay, c7, bg, c8, X, Y, az, c9, bh, da, db int32
	var dc, dd, de, j, df, dg, dh, di, dj, dk, dl, Z, aA, aB, aC, aa int32
	var aD, bi, dm, dn, do, dp, dq, dr, ds, bj, dt, aE, bk, du, dv, aF int32
	var aG, aH, dw, bl, dx, dy, bm, dz, dA, dB, dC, dD, dE, dF, k, dG int32
	var dH, dI, bn, bo, dJ, bp, t, bq, ab, ac, dK, dL, dM, br, aI, bs int32
	var bt, B, dN, dO, bu, dP, dQ, l, dR, dS, dT, aJ, dU, dV, bv, bw int32
	var ad, ae, af, aK, ag, dW, C, dX, dY, dZ, d0, d1, n, d2, d3, d4 int32
	var d5, d6, d7, d8, D, u, ah, ai, aj, ak, bx, d9, ea, eb, ec, ed int32
	var ee, ef, aL, eg, eh, al, by, ei, ej, ek, bz, el, am, bA, bB, em int32
	var bC, bD, en, eo, aM, ep, an, eq, er, bE, es, bF, et, bG, bH, eu int32
	var ev, ew, ex, ey, ez, o, eA, eB, eC, aN, eD, aO, eE, bI, ao, bJ int32
	var bK, bL, eF, aP, eG, eH, eI, eJ, eK, eL, ap, eM, eN, eO, eP, aq int32
	var aQ, aR, aS, eQ, eR, eS, eT, eU, eV, eW, eX, bM, bN, eY, eZ, bO int32
	var e0, e1, e2, e3, e4, e5, e6, ar, e7, e8, e9, bP, fa, bQ, bR, fb int32
	var E, F, G, H, I, J, K, fc, fd, fe, ff, fg, fh, g, fi, fj int32
	var fk int32
	L = 0
	bS = m.G1
	if bS == 2 {
		goto l
	}
	aT = l0
	v = l1
	p = l2
	f = l3
	w = l4
	aU = L
	aV = L
	aW = L
m:
	b5 = m.G1
	if b5 == 2 {
		goto n
	}
	q = L
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	x = aT
	d = v
	c = aU
	N = aV
	O = aW
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	P = x
	y = w
	z = N
s:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(q == a4) != 0 {
		goto t
	}
	ay = P
u:
	c7 = m.G1
	if c7 == 0 {
		goto v
	}
	X = ay
	Y = y
	az = z
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	bp = X
y:
	t = bp
	bq = p
	ab = Y
	ac = az
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	B = bq
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
D:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	l = t
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	ad = l
	ae = d
	af = B
	aK = f
	ag = ab
H:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	aO = ae
J:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	bI = ad
	ao = aO
	bJ = af
	bK = aK
	bL = ag
L:
	eF = m.G1
	if eF != 0 {
		goto M
	}
	aP = c + 16
N:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(q == 4) != 0 {
		goto O
	}
	bQ = ao
P:
	bR = bQ
Q:
	fb = m.G1
	if fb == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = bX
	v = b4
	p = bY
	f = bZ
	w = b0
	aU = b1
	aV = b2
	aW = b3
	goto m
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = K
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = O
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 32
	m.StepsLeft = b
	return 0
n:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	q = cb
	goto o
p:
	cd = m.G0
	aX = 32
	aY = cd - aX
	m.G0 = aY
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ce&aX != 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v+16)))
	as = cf
T:
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	r = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if r == 0 {
		goto b
	}
	if r&3 != 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if ch&31 != 12 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if 2 < uint32(ci-1) {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aZ == 0 {
		goto b
	}
	at = aZ
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17928832 {
		goto V
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(at+24)))
	if a0 != 0 {
		at = a0
		goto U
	}
b:
	a1 = 0
W:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	cl = Fn6141(m, ck)
	a = m.M
	b = m.StepsLeft
	a2 = 0
	x = r
	d = cg
	c = aY
	N = base.B2i32(a1 == a2)
	O = base.B2i32(cl != a2)
	goto q
S:
	as = v + 8
	goto T
V:
	a1 = 1
	goto W
r:
	if N != 0 {
		X = x
		Y = w
		az = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 2 {
		goto X
	}
	a3 = 0
Y:
	co = *(*int32)(unsafe.Add(a, uint32(x+16)))
	P = co
	y = a3
	z = cn
	goto s
X:
	a3 = w
	goto Y
t:
	au = 0
	cq = m.G1
	if cq == 2 {
		goto Z
	}
	A = z
	s = P
	Q = p
	R = f
	S = O
	T = y
	a5 = au
aa:
	cC = m.G1
	if cC == 2 {
		goto ab
	}
	av = au
ac:
	cJ = m.G1
	cK = m.G1
	if cK != 0 {
		goto ad
	}
	U = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if a6 != 3 {
		goto af
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+16)))
	U = cN
	goto ae
d:
	c6 = m.G1
	if c6 == 1 {
		E = P
		F = d
		G = p
		H = f
		I = y
		J = z
		K = 0
		goto a
	}
	ay = ax
	goto u
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	A = cv
	s = cw
	Q = cx
	R = cy
	S = cz
	T = cA
	a5 = cB
	goto aa
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bf
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	ax = 0
	goto d
ab:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	av = cI
	goto ac
ad:
	V = a5
	a8 = au
ag:
	if a8 != 0 {
		goto ah
	}
	a9 = 1
ai:
	if a9 != 0 {
		goto aj
	}
	W = A
ak:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(av == 1) != 0 {
		goto al
	}
	bd = W
am:
	cW = m.G1
	if cW == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	V = a7
	a8 = base.B2i32(cO&1 == 0)
	goto ag
ao:
	a7 = 10
	goto g
af:
	if a6 == 2 {
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = cL
	goto g
ah:
	a9 = cJ
	goto ai
aj:
	cP = m.G1
	ba = 0
	if base.B2i32(cP == ba)|base.B2i32(av == ba) != 0 {
		goto ap
	}
	aw = A
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	W = aw
	goto ak
ap:
	bb = 0
	m.StepsLeft = b - 1
	cQ = Fn6362(m, A, s, V, Q, R, S, T, bb)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		be = A
		bf = bb
		goto f
	}
	aw = cQ
	goto aq
ar:
	ax = aw
	goto d
al:
	m.StepsLeft = b - 1
	cU = Fn6363(m, W, s, V, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cV = m.G1
	if cV == bc {
		be = W
		bf = bc
		goto f
	}
	bd = cU
	goto am
an:
	ax = bd
	goto d
v:
	bg = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg
	c8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	t = ay
	bq = c8
	ab = y
	ac = z
	goto z
x:
	bh = 0
	da = m.G1
	if da == 2 {
		goto as
	}
	Z = X
	aA = 3457
	aB = p
	aC = f
	aa = Y
	aD = O
	bi = bh
at:
	dm = m.G1
	if dm == 2 {
		goto au
	}
	bj = bh
av:
	dt = m.G1
	if dt == 0 {
		goto aw
	}
	aF = aa
	aG = aD
	aH = bi
ax:
	dw = m.G1
	bl = 0
	if base.B2i32(dw == bl)|base.B2i32(bj == bl) != 0 {
		goto ay
	}
	bm = Z
az:
	dz = m.G1
	if dz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bo = 1
	dJ = m.G1
	if dJ == bo {
		E = X
		F = d
		G = p
		H = f
		I = Y
		J = az
		K = bo
		goto a
	}
	bp = bn
	goto y
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 28
	de = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	Z = df
	aA = dg
	aB = dh
	aC = di
	aa = dj
	aD = dk
	bi = dl
	goto at
aB:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aH
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	bn = 0
	goto h
au:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bj = ds
	goto av
aw:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 2 {
		goto aC
	}
aD:
	if aD != 0 {
		goto aE
	}
	bk = 0
aF:
	du = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+12)))
	aF = bk
	aG = dv
	aH = aE
	goto ax
aC:
	*(*int32)(unsafe.Add(a, uint32(aE - -64))) = aa
	goto aD
aE:
	bk = 3
	goto aF
ay:
	m.StepsLeft = b - 1
	dx = Fn6293(m, aH, Z, aA, aB, aC, aF, aG)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aB
	}
	bm = dx
	goto az
aA:
	bn = bm
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if dL&31 != 12 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 < uint32(dM-1) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if br == 0 {
		goto c
	}
	aI = br
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 17928832 {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	if bs != 0 {
		aI = bs
		goto aG
	}
c:
	bt = 0
aI:
	B = base.B2i32(bt == 0)
	goto B
aH:
	bt = 1
	goto aI
C:
	if B != 0 {
		bI = t
		ao = d
		bJ = B
		bK = f
		bL = ab
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto D
E:
	bu = 1
	m.StepsLeft = b - 1
	dP = Fn1388(m, bu, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bu {
		E = t
		F = d
		G = B
		H = f
		I = ab
		J = ac
		K = 2
		goto a
	}
	l = dP
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aJ&8192 != 0 {
		goto aJ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l+16)))
	dV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bv = dU
	bw = dV
aK:
	ad = bw
	ae = dT
	af = dS
	aK = aJ
	ag = bv
	goto H
aJ:
	bv = l + 8
	bw = int32(uint32(aJ)>>15) & 127
	goto aK
I:
	C = 0
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	D = af
	u = ae
	ah = ad
	ai = ag
	aj = C
	ak = C
	bx = C
aM:
	d9 = m.G1
	if d9 == 2 {
		goto aN
	}
	aL = C
aO:
	eg = m.G1
	eh = m.G1
	if eh != 0 {
		goto aP
	}
	al = u
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if by != 3 {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(al)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+16)))
	al = ek
	goto aQ
e:
	eD = m.G1
	if eD == 1 {
		E = ad
		F = ae
		G = af
		H = aK
		I = ag
		J = ac
		K = 3
		goto a
	}
	aO = aN
	goto J
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 28
	d1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	D = d2
	u = d3
	ah = d4
	ai = d5
	aj = d6
	ak = d7
	bx = d8
	goto aM
i:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bH
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = am
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 28
	aN = 0
	goto e
aN:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aL = ef
	goto aO
aP:
	am = bx
	bA = C
aS:
	if bA != 0 {
		goto aT
	}
	bB = 1
aU:
	if bB != 0 {
		goto aV
	}
	an = D
aW:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aL == 1) != 0 {
		goto aX
	}
	bF = an
aY:
	et = m.G1
	if et == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	am = bz
	bA = base.B2i32(el&1 == 0)
	goto aS
a0:
	bz = 10
	goto j
aR:
	if by == 2 {
		goto a0
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	bz = ei
	goto j
aT:
	bB = eg
	goto aU
aV:
	em = m.G1
	bC = 0
	if base.B2i32(em == bC)|base.B2i32(aL == bC) != 0 {
		goto a1
	}
	aM = D
a2:
	ep = m.G1
	if ep == 0 {
		goto a3
	}
	an = aM
	goto aW
a1:
	bD = 0
	m.StepsLeft = b - 1
	en = Fn6362(m, D, u, am, ah, ai, aj, ak, bD)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bG = D
		bH = bD
		goto i
	}
	aM = en
	goto a2
a3:
	aN = aM
	goto e
aX:
	m.StepsLeft = b - 1
	er = Fn6363(m, an, u, am, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	bE = 1
	es = m.G1
	if es == bE {
		bG = an
		bH = bE
		goto i
	}
	bF = er
	goto aY
aZ:
	aN = bF
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	bR = aO
	goto Q
M:
	aP = bI
	goto N
O:
	eH = m.G1
	if eH == 2 {
		goto a4
	}
	aq = ao
	aQ = 3457
	aR = 1
	aS = aP
a5:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto a6
	}
	bM = 0
a7:
	if base.B2i32(eQ == 0)|base.B2i32(bM == 0) != 0 {
		goto a8
	}
	bO = aq
a9:
	e0 = m.G1
	if e0 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		E = aP
		F = ao
		G = bJ
		H = bK
		I = bL
		J = ac
		K = 4
		goto a
	}
	bQ = bP
	goto P
a4:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ap)))
	eN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = eM
	aQ = eN
	aR = eO
	aS = eP
	goto a5
bb:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aS
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	bP = 0
	goto k
a6:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bM = eX
	goto a7
a8:
	bN = 1
	m.StepsLeft = b - 1
	eY = Fn6194(m, aq, aQ, aR, aS, bN)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bN {
		goto bb
	}
	bO = eY
	goto a9
ba:
	bP = bO
	goto k
R:
	m.G0 = c + 32
	m.StepsLeft = b
	return bR
}
func Fn4546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, at, au, av, aw, ax, j, ay, az, aA, aB, aC, aD, aE, d, f int32
	var J, K, ad, ae, af, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, ag int32
	var b, p, A, aO, L, aP, B, e, aQ, ah, aR, aS, C, aT, N, w int32
	var aU, ai, aV, aW, aX, aY, aZ, D, a0, a1, a2, a3, O, P, Q, aj int32
	var a4, a5, a6, a7, a8, a9, ba, ak, bb, bc, x, R, S, bd, al, T int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, E, bn, bo, bp, am, bq, br int32
	var bs, g, bt, F, bu, y, bv, bw, bx, U, by, V, an, ao, bz, G int32
	var W, bA, bB, bC, H, ap, bD, aq, bE, q, bF, bG, bH, I, bI, X int32
	var ar, as, h, l, n, i, bJ, Y, Z, aa, ab, bK, bL, ac, bM, bN int32
	var bO, r, s, t, u, v, bP, bQ, bR, bS, bT, bU, o, bV, bW, bX int32
	_ = be
	z = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	f = l1
	J = l2
	K = l3
	ad = z
	ae = z
	af = z
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	k = z
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	b = ad
	p = ae
	A = af
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	B = p
	e = A
m:
	aQ = m.G1
	ah = 0
	if base.B2i32(aQ == ah)|base.B2i32(k == ah) != 0 {
		goto n
	}
	C = B
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	w = C
q:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
u:
	g = w
v:
	bt = m.G1
	if bt != 0 {
		goto w
	}
	F = f & -3
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	y = F
z:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	U = d
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	G = U
	W = y
D:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	H = G
	ap = W
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	q = ap
J:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	I = H
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	ar = I
	as = e
N:
	h = ar
	l = q
	n = g
	i = as
a:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	Y = h
	Z = l
	aa = n
	ab = i
c:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	ac = Y
Q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	m.StepsLeft = c
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = ay
	f = aE
	J = az
	K = aA
	ad = aB
	ae = aC
	af = aD
	goto g
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = v
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = u
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = c
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto i
j:
	aN = m.G0
	ag = aN - 32
	m.G0 = ag
	b = ag
	p = base.B2i32(d == 0)
	A = 1
	goto k
l:
	if p != 0 {
		h = d
		l = f
		n = p
		i = A
		goto a
	}
	if d&3 != 0 {
		h = d
		l = f
		n = p
		i = A
		goto a
	}
	L = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aP&L != 0 {
		h = d
		l = f
		n = p
		i = L
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2894
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2895
	B = b + 8
	e = L
	goto m
n:
	m.StepsLeft = c - 1
	aR = Fn4564(m, d, B)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = d
		s = f
		t = B
		u = e
		v = 0
		goto b
	}
	C = aR
	goto o
p:
	if C != 0 {
		g = C
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N == 0 {
		h = d
		l = f
		n = N
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 2896
	w = N
	goto q
r:
	ai = 0
	aV = m.G1
	if aV == 2 {
		goto U
	}
	O = w
	P = 2897
	Q = b
	aj = ai
V:
	a4 = m.G1
	if a4 == 2 {
		goto W
	}
	ak = ai
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
	R = P
	S = aj
Z:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(ak == al) != 0 {
		goto aa
	}
ab:
	bg = m.G1
	if bg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bq = m.G1
	if bq == am {
		r = d
		s = f
		t = w
		u = e
		v = am
		goto b
	}
	goto s
U:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	O = a0
	P = a1
	Q = a2
	aj = a3
	goto V
ad:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = T
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = O
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	goto d
W:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ak = ba
	goto X
Y:
	bc = m.G0
	x = bc - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	R = x + 8
	S = x
	goto Z
aa:
	T = 0
	m.StepsLeft = c - 1
	be = Fn5196(m, O, 3216, T, R, T)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = S + 16
	goto d
t:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bs == 0 {
		h = d
		l = f
		n = w
		i = e
		goto a
	}
	goto u
w:
	F = f
	goto x
y:
	if F != 0 {
		H = d
		ap = F
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2898
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2899
	y = b + 8
	goto z
A:
	m.StepsLeft = c - 1
	bw = Fn4570(m, d, y)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = d
		s = y
		t = g
		u = e
		v = 2
		goto b
	}
	U = bw
	goto B
C:
	if U != 0 {
		ao = y
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = base.B2i32(V == 10)
	if V == 10 {
		ao = an
		goto e
	}
	h = V
	l = an
	n = g
	i = 2
	goto a
e:
	bz = *(*int32)(unsafe.Add(a, _consts[82]))
	G = bz
	W = ao
	goto D
E:
	m.StepsLeft = c - 1
	Fn2311(m, G, 16793016, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		r = G
		s = W
		t = g
		u = e
		v = 3
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aq)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2900
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2901
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aq)
	q = b + 8
	goto J
K:
	m.StepsLeft = c - 1
	bG = Fn4570(m, H, q)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = H
		s = q
		t = g
		u = e
		v = 4
		goto b
	}
	I = bG
	goto L
M:
	if I != 0 {
		Y = I
		Z = q
		aa = g
		ab = e
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == 10 {
		Y = X
		Z = q
		aa = g
		ab = e
		goto c
	}
	ar = X
	as = 3
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	m.G0 = b + 32
	m.StepsLeft = c
	return
P:
	bL = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = bL
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2311(m, ac, 16793040, 0)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		r = ac
		s = Z
		t = aa
		u = ab
		v = 5
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bs, bt, bu, bv, bw, e, bx, by, bz, bA, bB, bC, bD, bE, am int32
	var an, ao, ap, aq, ar, as, at, bF, bG, bH, bI, bJ, bK, bL, f, bM int32
	var bN, au, J, av, K, bO, L, c, aw, j, p, q, x, N, r, ax int32
	var bP, O, bQ, bR, ay, P, Q, az, aA, bS, aB, bT, aC, aD, R, S int32
	var bU, aE, aF, bV, bW, bX, bY, bZ, aG, b0, b1, k, aH, b2, b3, b4 int32
	var b5, b6, b7, b8, y, b9, z, ca, cb, cc, s, cd, aI, ce, cf, t int32
	var cg, T, U, ch, aJ, ci, cj, aK, aL, ck, cl, cm, V, W, X, cn int32
	var co, cp, cq, cr, cs, aM, ct, cu, cv, aN, cw, l, cx, cy, cz, cA int32
	var cB, cC, cD, aO, cE, cF, d, aP, cG, cH, Y, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, aQ, cQ, aR, cR, Z, cS, aS, cT, cU, cV, cW, cX, cY int32
	var cZ, aT, c0, c1, c2, aU, aV, c3, A, c4, aW, aa, c5, c6, c7, B int32
	var c8, c9, aX, aY, C, da, db, dc, dd, de, D, df, E, dg, dh, di int32
	var dj, aZ, F, a0, a1, u, a2, ab, a3, a4, ac, a5, dk, a6, dl, dm int32
	var ad, dn, n, do, dp, dq, dr, ds, G, dt, du, dv, dw, v, a7, a8 int32
	var a9, dx, dy, dz, dA, dB, dC, dD, ba, dE, dF, bb, bc, dG, ae, af int32
	var dH, bd, be, bf, bg, dI, dJ, ag, bh, ah, bi, ai, bj, bk, aj, dK int32
	var bl, dL, dM, dN, dO, dP, dQ, dR, dS, H, dT, dU, dV, dW, dX, dY int32
	var dZ, I, bm, bn, w, bo, ak, bp, bq, al, br, h, i, d0, d1, d2 int32
	var d3, d4, d5, g, d6, d7, d8 int32
	o = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	am = l0
	an = l1
	ao = l2
	ap = l3
	aq = l4
	ar = o
	as = o
	at = o
j:
	bF = m.G1
	if bF == 2 {
		goto k
	}
	f = o
l:
	bM = m.G1
	if bM == 0 {
		goto m
	}
	c = am
	aw = an
	j = ao
	p = ap
	q = aq
	x = as
	N = at
n:
	r = aw
	ax = ar
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if bP == 0 {
		goto p
	}
	R = r
	S = ax
q:
	bU = m.G1
	aE = 0
	if base.B2i32(bU == aE)|base.B2i32(f == aE) != 0 {
		goto r
	}
	l = R
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
u:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	A = l
w:
	c4 = m.G1
	if c4 == 0 {
		goto x
	}
	aa = A
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	B = aa
A:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto B
	}
	aX = base.B2i32(B != 10)
C:
	if aX != 0 {
		goto D
	}
	aY = 1
E:
	if aY != 0 {
		goto F
	}
	E = B
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	a6 = E
K:
	dl = m.G1
	if dl == 0 {
		goto L
	}
	ad = a6
M:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = bx
	an = bE
	ao = by
	ap = bz
	aq = bA
	ar = bB
	as = bC
	at = bD
	goto j
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = i
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 32
	m.StepsLeft = b
	return 0
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto l
m:
	bN = m.G0
	au = bN - 32
	m.G0 = au
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	av = J + 28
	K = *(*int32)(unsafe.Add(a, uint32(av)))
	if K != 0 {
		goto Q
	}
	L = 0
R:
	c = au
	aw = K
	j = L
	p = J
	q = L + 32
	x = J + 12
	N = av
	goto n
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = bO
	goto R
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bQ
	if r != 0 {
		goto S
	}
	P = O
	Q = O
	az = 32
T:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = base.B2i32(aA != P)
	if aA != P {
		goto U
	}
	aB = Q + 36
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = bT
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	R = aC
	S = Q
	goto q
S:
	bR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(r+16)))
	P = bR
	Q = ay
	az = ay + 32
	goto T
U:
	aC = bS
	aD = o
	goto V
r:
	aF = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	k = 24600
	aH = aF
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	y = aF
Z:
	b9 = m.G1
	if b9 != 0 {
		goto aa
	}
	z = base.B2i32(k < 0)
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	s = z
ad:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(y == aI) != 0 {
		goto ae
	}
	t = k
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	T = t
	U = s
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 1) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	aK = T
	aL = U
al:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(y == 2) != 0 {
		goto am
	}
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		h = R
		i = 0
		goto a
	}
	l = aN
	goto s
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	k = b0
	aH = b1
	goto X
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = V
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = W
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	aN = 0
	goto f
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	y = b8
	goto Z
aa:
	z = aH
	goto ab
ac:
	if z != 0 {
		T = k
		U = z
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+552)))
	s = cc
	goto ad
ae:
	m.StepsLeft = b - 1
	ce = Fn2652(m, s, k)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		V = k
		W = s
		X = 0
		goto b
	}
	t = ce
	goto af
ag:
	if t == 0 {
		aK = t
		aL = s
		goto al
	}
	aN = t
	goto f
ai:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ci = m.G1
	if ci == aJ {
		V = T
		W = U
		X = aJ
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		V = aK
		W = aL
		X = 2
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	goto u
v:
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	d = l
	aP = 0
aq:
	cG = m.G0
	cH = m.G1
	if cH != 0 {
		goto ar
	}
	Y = cG
as:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	aQ = 0
au:
	if base.B2i32(cI == 0)|base.B2i32(aQ == 0) != 0 {
		goto av
	}
	aS = d
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = 1
	c3 = m.G1
	if c3 == aV {
		h = l
		i = aV
		goto a
	}
	A = aU
	goto w
ay:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = d
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aU = 0
	goto g
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d = cE
	aP = cF
	goto aq
ar:
	Y = aP
	goto as
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aQ = cP
	goto au
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	switch cQ {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	case 3:
		goto aB
	}
	m.StepsLeft = b - 1
	Fn7188(m, 16931617, 16875697, 108, 16831790)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G1
	if cS == 1 {
		goto ay
	}
	aS = Z
	goto aw
az:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	m.StepsLeft = b - 1
	Fn7319(m, d)
	a = m.M
	b = m.StepsLeft
	Z = -1
	goto c
aB:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 2
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	Z = cR
	goto c
aA:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 2
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = aR
	Z = aR
	goto c
ax:
	m.G0 = Y
	aU = aS
	goto g
x:
	if A != 0 {
		a6 = A
		goto K
	}
	aW = c + 4
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	aa = aW
	goto y
z:
	m.StepsLeft = b - 1
	c6 = Fn4543(m, j, q)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = aa
		i = 2
		goto a
	}
	B = c6
	goto A
B:
	aX = S
	goto C
D:
	aY = c8
	goto E
F:
	C = B
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 3) != 0 {
		goto aD
	}
aE:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 4) != 0 {
		goto aF
	}
	D = C
aG:
	df = m.G1
	if base.B2i32(df == 0)&base.B2i32(D == 10) != 0 {
		C = D
		goto aC
	}
	E = D
	goto G
aD:
	m.StepsLeft = b - 1
	Fn4544(m, p, j, q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = C
		i = 3
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	dd = Fn4543(m, j, q)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = C
		i = 4
		goto a
	}
	D = dd
	goto aG
H:
	m.StepsLeft = b - 1
	Fn4595(m, p, j, E, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = E
		i = 5
		goto a
	}
	goto I
J:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dj+12))) = aZ
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a0 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn7301(m, F)
	a = m.M
	b = m.StepsLeft
d:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	r = dk
	ax = aZ
	goto o
aH:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+552)))
	m.StepsLeft = b - 1
	u = Fn7305(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, F)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto d
	}
	a2 = a1 + 4
	ab = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(ab) < uint32(u) {
		goto aI
	}
	a3 = u
aJ:
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab - a3
	a4 = a1 + 632
	ac = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(ac) < uint32(u) {
		goto aK
	}
	a5 = u
aL:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ac - a5
	goto d
aI:
	a3 = ab
	goto aJ
aK:
	a5 = ac
	goto aL
L:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = dm
	goto M
N:
	n = 0
	do = m.G1
	if do == 2 {
		goto aM
	}
	v = ad
	a7 = n
	a8 = n
	a9 = n
aN:
	dx = m.G1
	if dx == 2 {
		goto aO
	}
	ba = n
aP:
	dE = m.G1
	dF = m.G1
	if dF != 0 {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bc = bb + 16
	dG = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if af == ae {
		goto aR
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(af+16)))
	be = bd
	bf = dH
	bg = bd + 32
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dI == bf {
		goto aT
	}
	ag = ae
aU:
	bh = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	ah = bh
	bi = dG
	ai = ag
	bj = base.B2i32(ag == bh)
aV:
	if bj != 0 {
		goto aW
	}
	bk = 1
aX:
	aj = 0
	dK = m.G1
	if base.B2i32(dK == aj)|base.B2i32(ba == aj) != 0 {
		goto aY
	}
	bl = aj
aZ:
	if bl != 0 {
		goto a0
	}
a1:
	dM = m.G1
	if dM == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dW = m.G1
	if dW == 1 {
		h = ad
		i = 6
		goto a
	}
	goto O
aM:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	du = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	v = dt
	a7 = du
	a8 = dw
	a9 = dv
	goto aN
a2:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bi
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	goto h
aO:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ba = dD
	goto aP
aQ:
	ah = a7
	bi = a8
	ai = a9
	bj = n
	goto aV
aR:
	be = 0
	bf = n
	bg = 32
	goto aS
aT:
	dJ = *(*int32)(unsafe.Add(a, uint32(be+36)))
	ag = dJ
	goto aU
aW:
	bk = dE
	goto aX
aY:
	bl = bk
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn6592(m, v, ah, ai)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto a2
	}
	goto a1
P:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dY+12))) = dZ
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	if bm != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn7301(m, I)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
a3:
	bn = *(*int32)(unsafe.Add(a, uint32(bm+552)))
	m.StepsLeft = b - 1
	w = Fn7305(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, I)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto e
	}
	bo = bn + 4
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(ak) < uint32(w) {
		goto a4
	}
	bp = w
a5:
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak - bp
	bq = bn + 632
	al = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(al) < uint32(w) {
		goto a6
	}
	br = w
a7:
	*(*int32)(unsafe.Add(a, uint32(bq))) = al - br
	goto e
a4:
	bp = ak
	goto a5
a6:
	br = al
	goto a7
}
func Fn4821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, x, c, v, A, af, ag, ah, G, ai, aj, H, bS, bT, bU int32
	var bV, bW, bX, bY, h, bZ, aF, aG, b0, b1, b2, b3, b4, aH, b5, b6 int32
	var I, aI, b7, J, b8, b9, ca, cb, cc, cd, ce, cf, aJ, cg, ch, ak int32
	var ci, aK, cj, ck, al, cl, cm, cn, co, cp, cq, aL, cr, cs, ct, aM int32
	var cu, d, cv, K, am, cw, L, cx, aN, N, B, an, cy, aO, cz, O int32
	var cA, cB, cC, cD, cE, P, cF, cG, cH, cI, i, aP, aQ, ao, cJ, cK int32
	var cL, cM, cN, cO, cP, ap, cQ, aR, Q, aq, cR, aS, aT, R, ar, cS int32
	var aU, as, cT, aV, cU, cV, at, cW, aW, cX, cY, cZ, c0, aX, S, au int32
	var av, c1, c2, aY, c3, aw, c4, c5, aZ, c6, a0, a1, a2, a3, c7, c8 int32
	var c9, da, db, dc, T, dd, de, df, a4, a5, dg, a6, C, dh, di, U int32
	var V, g, dj, a7, dk, dl, dm, a8, j, k, l, dn, do, dp, W, dq int32
	var a9, dr, ba, ds, dt, du, dv, dw, bb, dx, dy, X, bc, dz, Y, dA int32
	var dB, dC, dD, dE, dF, dG, dH, bd, dI, dJ, ax, dK, be, dL, dM, ay int32
	var dN, dO, dP, dQ, dR, dS, bf, dT, dU, dV, bg, dW, y, dX, dY, bh int32
	var bi, dZ, bj, d0, d1, d2, d3, d4, bk, d5, d6, D, bl, d7, d8, d9 int32
	var ea, eb, ec, ed, bm, ee, ef, az, eg, bn, eh, ei, bo, ej, ek, el int32
	var em, en, eo, ep, bp, eq, er, es, bq, et, Z, eu, ev, ew, ex, ey int32
	var ez, br, eA, eB, E, F, eC, eD, eE, eF, eG, eH, eI, aA, eJ, bs int32
	var eK, bt, bu, eL, eM, aB, eN, aa, eO, eP, aC, eQ, eR, bv, eS, bw int32
	var eT, bx, by, bz, eU, eV, eW, eX, eY, eZ, bA, e0, e1, e2, aD, e3 int32
	var bB, ab, e4, ac, e5, e6, e7, z, e8, ad, aE, e9, fa, ae, fb, n int32
	var o, p, q, r, s, t, u, fc, fd, fe, ff, fg, fh, f, fi, fj int32
	var fk int32
	w = 0
	bC = m.G1
	if bC == 2 {
		goto m
	}
	x = l0
	c = l1
	v = l2
	A = l3
	af = l4
	ag = l5
	ah = w
	G = w
	ai = w
	aj = w
	H = w
n:
	bS = m.G1
	if bS == 2 {
		goto o
	}
	h = w
p:
	bZ = m.G1
	aF = 0
	if base.B2i32(bZ == aF)|base.B2i32(h == aF) != 0 {
		goto q
	}
	d = aj
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	K = ah
	am = ai
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	N = K
	B = G
	an = am
v:
	cy = m.G1
	if B != 0 {
		goto w
	}
	aO = 1
x:
	if aO != 0 {
		goto y
	}
	C = B
z:
	dh = m.G1
	if dh == 0 {
		goto A
	}
	U = N
	V = C
	g = an
b:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	j = U
	k = V
	l = H
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	W = v
E:
	dq = m.G1
	if W != 0 {
		goto F
	}
	a9 = 1
G:
	if a9 == 0 {
		ae = k
		goto c
	}
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	y = W
I:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto J
	}
	bh = base.B2i32(y == d)
K:
	if bh != 0 {
		goto L
	}
	bi = 1
M:
	if bi != 0 {
		goto N
	}
	ab = c
O:
	e4 = m.G1
	if e4 != 0 {
		goto P
	}
	ac = x + 12
Q:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	z = ab
S:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	aE = k
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
W:
	ae = aE
c:
	fb = m.G1
	if fb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 44
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = bH
	c = bR
	v = bI
	A = bJ
	af = bK
	ag = bL
	ah = bM
	G = bN
	ai = bO
	aj = bP
	H = bQ
	goto n
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = u
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 44
	m.StepsLeft = b
	return 0
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto p
q:
	aG = 0
	b0 = m.G1
	if b0 == 2 {
		goto Y
	}
	I = c
	aI = aG
Z:
	b7 = m.G1
	if b7 != 0 {
		goto aa
	}
	J = 0
ab:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ac
	}
	aJ = aG
ad:
	if base.B2i32(b8 == 0)|base.B2i32(aJ == 0) != 0 {
		goto ae
	}
	ak = I
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		n = c
		o = v
		p = ah
		q = G
		r = ai
		s = aj
		t = H
		u = 0
		goto a
	}
	d = aM
	goto r
ah:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = J
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aM = 0
	goto e
Y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	I = b5
	aI = b6
	goto Z
aa:
	J = aI
	goto ab
ac:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aJ = cf
	goto ad
ae:
	m.StepsLeft = b - 1
	cg = Fn1944(m, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ah
	}
	ak = cg
	goto af
ag:
	if ak < 0 {
		al = J
		goto f
	}
	aK = ak & 16777215
	cj = *(*int32)(unsafe.Add(a, _consts[36]))
	if cj <= aK {
		al = J
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aK*12)+uint32(_consts[37])))
	al = ck
f:
	aM = al
	goto e
s:
	K = base.B2i32(v&32 == 0)
	am = d
	goto t
u:
	if K != 0 {
		U = K
		V = G
		g = am
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	cx = base.B2i32(d == L)
	if d == L {
		U = L
		V = cx
		g = d
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L
	B = aN & 3145728
	an = aN
	goto v
w:
	aO = cy
	goto x
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	a6 = B
aj:
	C = a6
	goto z
ai:
	O = 0
	cA = m.G1
	if cA == 2 {
		goto ak
	}
	i = c
	aP = O
	aQ = O
	ao = O
al:
	cJ = m.G1
	if cJ == 2 {
		goto am
	}
	ap = O
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	Q = aP
	aq = aQ
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	R = Q
	ar = aq
ar:
	cS = m.G1
	if R != 0 {
		goto as
	}
	aU = 1
at:
	as = 0
	cT = m.G1
	if base.B2i32(cT == as)|base.B2i32(ap == as) != 0 {
		goto au
	}
	aV = as
av:
	if aV != 0 {
		goto aw
	}
	at = ar
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	S = R
	au = at
	av = ao
az:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ap == 1) != 0 {
		goto aA
	}
	aw = S
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
aD:
	aZ = aw
aE:
	c6 = m.G1
	if c6 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	dg = m.G1
	if dg == a5 {
		n = c
		o = v
		p = N
		q = B
		r = an
		s = d
		t = H
		u = a5
		goto a
	}
	a6 = a4
	goto aj
ak:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(P)))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = cF
	aP = cI
	aQ = cG
	ao = cH
	goto al
h:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a3
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a2
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	a4 = 0
	goto g
am:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ap = cP
	goto an
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = aR & 3145728
	aq = aR
	goto ap
aq:
	if Q != 0 {
		aZ = Q
		goto aE
	}
	aS = 127
	aT = int32(uint32(aq)>>22) & aS
	R = base.B2i32(aT != aS)
	ar = aT
	goto ar
as:
	aU = cS
	goto at
au:
	aV = aU
	goto av
aw:
	m.StepsLeft = b - 1
	cU = Fn1944(m, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a0 = R
		a1 = ar
		a2 = ao
		a3 = 0
		goto h
	}
	at = cU
	goto ax
ay:
	aW = i + 12
	m.StepsLeft = b - 1
	cX = Fn1951(m, at)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cZ&32 != 0 {
		goto aG
	}
	aX = aW
aH:
	S = aX
	au = cX
	av = cY
	goto az
aG:
	c0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = c0
	goto aH
aA:
	m.StepsLeft = b - 1
	c2 = Fn5230(m, S, av, au)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c3 = m.G1
	if c3 == aY {
		a0 = S
		a1 = au
		a2 = av
		a3 = aY
		goto h
	}
	aw = c2
	goto aB
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw | c5&-3145729
	goto aD
aF:
	a4 = aZ
	goto g
A:
	di = base.B2i32(C == 1048576)
	if C == 1048576 {
		U = di
		V = C
		g = N
		goto b
	}
	base.MemoryCopy(m, A, int32(16785578), int32(70))
	m.StepsLeft = b
	return -1
B:
	a7 = c + 12
	dk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dl&32 != 0 {
		goto aI
	}
	a8 = a7
aJ:
	j = a8
	k = -1
	l = dk
	goto C
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dm
	goto aJ
D:
	m.StepsLeft = b - 1
	do = Fn4823(m, x, j, l, g, v, A, af, ag)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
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
	W = do
	goto E
F:
	a9 = dq
	goto G
H:
	ba = 0
	ds = m.G1
	if ds == 2 {
		goto aK
	}
	X = x
	bc = ba
aL:
	dz = m.G1
	if dz != 0 {
		goto aM
	}
	Y = 0
aN:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto aO
	}
	bd = ba
aP:
	if base.B2i32(dA == 0)|base.B2i32(bd == 0) != 0 {
		goto aQ
	}
	ax = X
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dW = m.G1
	if dW == 1 {
		n = c
		o = W
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 3
		goto a
	}
	y = bg
	goto I
aT:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = Y
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	bg = 0
	goto i
aK:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bb)))
	dy = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = dx
	bc = dy
	goto aL
aM:
	Y = bc
	goto aN
aO:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bd = dH
	goto aP
aQ:
	m.StepsLeft = b - 1
	dI = Fn1944(m, X)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aT
	}
	ax = dI
	goto aR
aS:
	if ax < 0 {
		ay = Y
		goto j
	}
	be = ax & 16777215
	dL = *(*int32)(unsafe.Add(a, _consts[36]))
	if dL <= be {
		ay = Y
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(be*12)+uint32(_consts[37])))
	ay = dM
j:
	bg = ay
	goto i
J:
	bh = A
	goto K
L:
	bi = dX
	goto M
N:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 4) != 0 {
		goto aU
	}
	Z = c
aV:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto aW
	}
	bB = Z
aX:
	ab = bB
	goto O
aU:
	bj = 0
	d0 = m.G1
	if d0 == 2 {
		goto aY
	}
	D = c
	bl = bj
aZ:
	d7 = m.G1
	if d7 == 2 {
		goto a0
	}
	bm = bj
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	az = bl
a3:
	eg = m.G1
	bn = 0
	if base.B2i32(eg == bn)|base.B2i32(bm == bn) != 0 {
		goto a4
	}
	bo = D
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	et = m.G1
	if et == 1 {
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
	Z = bq
	goto aV
aY:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	D = d5
	bl = d6
	goto aZ
a7:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = D
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = az
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	bq = 0
	goto k
a0:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bm = ed
	goto a1
a2:
	m.StepsLeft = b - 1
	ef = Fn4032(m, D)
	a = m.M
	b = m.StepsLeft
	az = ef
	goto a3
a4:
	m.StepsLeft = b - 1
	eh = Fn5250(m, az, D)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto a7
	}
	bo = eh
	goto a5
a6:
	bq = bo
	goto k
aW:
	ev = m.G1
	if ev == 2 {
		goto a8
	}
	E = Z
	F = y
a9:
	eC = m.G1
	if eC == 2 {
		goto ba
	}
	aA = 0
bb:
	eJ = m.G1
	if F != 0 {
		goto bc
	}
	bs = 1
bd:
	if bs != 0 {
		goto be
	}
	aa = E
bf:
	eO = m.G1
	if eO == 0 {
		goto bg
	}
	aC = F
bh:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aA == 1) != 0 {
		goto bi
	}
	bw = aa
bj:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e3 = m.G1
	if e3 == 1 {
		n = Z
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 5
		goto a
	}
	bB = aD
	goto aX
a8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(br)))
	eB = *(*int32)(unsafe.Add(a, uint32(br)+4))
	E = eA
	F = eB
	goto a9
l:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bz
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 8
	aD = 0
	goto d
ba:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aA = eI
	goto bb
bc:
	bs = eJ
	goto bd
be:
	eK = m.G1
	bt = 0
	if base.B2i32(eK == bt)|base.B2i32(aA == bt) != 0 {
		goto bl
	}
	aB = E
bm:
	eN = m.G1
	if eN == 0 {
		goto bn
	}
	aa = aB
	goto bf
bl:
	bu = 0
	m.StepsLeft = b - 1
	eL = Fn1971(m, E, bu)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bx = E
		by = F
		bz = bu
		goto l
	}
	aB = eL
	goto bm
bn:
	aD = aB
	goto d
bg:
	eP = *(*int32)(unsafe.Add(a, uint32(F+68)))
	aC = eP & 16777215
	goto bh
bi:
	m.StepsLeft = b - 1
	eR = Fn1971(m, aa, aC)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eS = m.G1
	if eS == bv {
		bx = aa
		by = aC
		bz = bv
		goto l
	}
	bw = eR
	goto bj
bk:
	aD = bw
	goto d
P:
	ac = y
	goto Q
R:
	m.StepsLeft = b - 1
	e6 = Fn5217(m, ab)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		n = ab
		o = ac
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 6
		goto a
	}
	z = e6
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	ad = 0
	if z == ad {
		ae = ad
		goto c
	}
	if z&3 != 0 {
		ae = ad
		goto c
	}
	aE = ad
	goto U
V:
	m.StepsLeft = b - 1
	Fn2721(m, x, z)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		n = z
		o = ac
		p = j
		q = aE
		r = g
		s = d
		t = l
		u = 7
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return ae
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aW, aX, aY, aZ, a0, q, a1, a2, a3, a4, a5, A, c, e, ab int32
	var ac, a6, a7, a8, a9, ba, bb, bc, g, bd, be, L, N, ad, d, bf int32
	var O, bg, bh, ae, af, ag, B, bi, ah, bj, bk, bl, bm, bn, bo, bp int32
	var f, bq, br, bs, bt, bu, bv, bw, ai, bx, by, bz, aj, C, bA, ak int32
	var al, bB, bC, am, bD, bE, bF, bG, bH, bI, an, bJ, bK, bL, bM, bN int32
	var P, bO, Q, bP, D, r, bQ, E, bR, R, bS, bT, bU, bV, bW, ao int32
	var bX, bY, F, ap, bZ, b0, b1, b2, b3, b4, b5, aq, b6, ar, h, as int32
	var b7, b8, b9, at, ca, cb, S, cc, au, cd, ce, cf, cg, ch, ci, cj int32
	var av, ck, cl, cm, aw, ax, cn, ay, i, az, co, cp, aA, s, cq, aB int32
	var cr, cs, ct, cu, cv, cw, cx, cy, G, cz, cA, cB, cC, cD, cE, cF int32
	var T, cG, aC, aD, cH, cI, j, cJ, aE, aF, cK, cL, aG, cM, aH, cN int32
	var aI, aJ, cO, cP, cQ, cR, cS, aK, cT, cU, cV, cW, cX, U, cY, k int32
	var aL, cZ, H, c0, c1, c2, c3, aM, V, c4, W, I, aN, t, u, X int32
	var c5, v, c6, c7, c8, J, c9, Y, aO, da, db, aP, aQ, aR, w, Z int32
	var x, dc, dd, aa, de, df, dg, aS, dh, aT, aU, di, aV, K, dj, l int32
	var n, o, p, dk, dl, dm, dn, do, dp, y, dq, dr, ds int32
	z = 0
	aW = m.G1
	if aW == 2 {
		goto l
	}
	A = l0
	c = l1
	e = l2
	ab = z
	ac = z
m:
	a6 = m.G1
	if a6 == 2 {
		goto n
	}
	g = z
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	N = ab
	ad = z
	d = ac
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	O = N
s:
	bg = m.G1
	if bg|O == 0 {
		goto t
	}
	B = O
u:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(g == ah) != 0 {
		goto v
	}
	Q = c
w:
	bP = m.G1
	if bP == 0 {
		i = Q
		az = B
		goto x
	}
	D = Q
	r = B
b:
	bQ = m.G1
	if bQ != 0 {
		goto y
	}
	E = d + 12
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ay = E
B:
	i = ay
	az = r
x:
	co = m.G1
	if co == 0 {
		goto C
	}
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	s = az
F:
	cq = m.G1
	if s != 0 {
		goto G
	}
	aB = 1
H:
	if aB == 0 {
		t = i
		u = e
		X = s
		goto f
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	k = i
J:
	aL = 1
	cZ = m.G1
	if cZ != 0 {
		goto K
	}
	H = base.B2i32(k&aL == 0)
L:
	c0 = m.G1
	if H|c0 == 0 {
		V = k >> (uint(aL) % 32)
		goto M
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	aM = k
O:
	V = aM
M:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
	t = V
	u = e
	X = H
f:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	v = X
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	J = u
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	if J == 0 {
		aU = v
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = Y + 12
	da = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if da&32 != 0 {
		goto W
	}
	aP = aO
X:
	aQ = Y
	aR = J - aP
Y:
	w = aQ
	Z = J
	x = aR
g:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	aa = Z
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	aS = A
ac:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	aU = x
V:
	di = m.G1
	if di != 0 {
		goto ae
	}
	aV = 0
af:
	K = aV
c:
	dj = m.G1
	if dj == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	A = a1
	c = a2
	e = a3
	ab = a4
	ac = a5
	goto m
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = p
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	m.StepsLeft = b
	return 0
n:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto o
p:
	be = m.G0
	L = be - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	N = 0
	ad = base.B2i32(c == 2)
	d = L
	goto q
r:
	if ad != 0 {
		K = N
		goto c
	}
	O = base.B2i32(c&255 == 14)
	goto s
t:
	bh = base.B2i32(c == 0)
	if c == 0 {
		D = c
		r = bh
		goto b
	}
	ae = c & 3
	if ae != 0 {
		D = c
		r = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(af&31 != 20)
	if af&31 != 20 {
		D = c
		r = ag
		goto b
	}
	B = ag
	goto u
v:
	bj = m.G1
	if bj == 2 {
		goto ah
	}
	f = c
ai:
	bq = m.G1
	if bq == 2 {
		goto aj
	}
	ai = 0
ak:
	bx = m.G1
	if bx == 0 {
		goto al
	}
	C = f
am:
	bA = m.G1
	ak = 0
	if base.B2i32(bA == ak)|base.B2i32(ai == ak) != 0 {
		goto an
	}
	am = C
ao:
	bD = m.G1
	if bD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		l = c
		n = e
		o = B
		p = 0
		goto a
	}
	Q = P
	goto w
ah:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto ai
aq:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = al
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + an
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + an
	P = 0
	goto d
aj:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ai = bw
	goto ak
al:
	if f == 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&31 == 20 {
		bz = *(*int32)(unsafe.Add(a, uint32(f+12)))
		P = bz
		goto d
	}
h:
	if 43775 < uint32(f) {
		goto ar
	}
	aj = 8
as:
	C = int32(uint32(f) >> (uint(aj) % 32))
	goto am
ar:
	aj = 12
	goto as
an:
	al = 0
	m.StepsLeft = b - 1
	bB = Fn5573(m, C, al)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto aq
	}
	am = bB
	goto ao
ap:
	P = am
	goto d
y:
	E = D
	goto z
A:
	R = 0
	bS = m.G1
	if bS == 2 {
		goto at
	}
	F = E
	ap = R
au:
	bZ = m.G1
	if bZ == 2 {
		goto av
	}
	aq = R
aw:
	b6 = m.G1
	if b6 == 0 {
		goto ax
	}
	h = ap
	as = R
ay:
	b7 = m.G1
	if b7 == 0 {
		goto az
	}
aA:
	b9 = m.G1
	at = 0
	if base.B2i32(b9 == at)|base.B2i32(aq == at) != 0 {
		goto aB
	}
	S = h
aC:
	cc = m.G1
	if cc == 0 {
		goto aD
	}
aE:
	au = S
aF:
	cd = m.G1
	if cd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = 1
	cn = m.G1
	if cn == ax {
		l = E
		n = e
		o = r
		p = ax
		goto a
	}
	ay = aw
	goto B
at:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	bY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	F = bX
	ap = bY
	goto au
aH:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = h
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aw = 0
	goto i
av:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aq = b5
	goto aw
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	h = ar
	as = base.B2i32(ar == 0)
	goto ay
az:
	if as != 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b8&31 == 5 {
		au = h
		goto aF
	}
j:
	goto aA
aB:
	m.StepsLeft = b - 1
	ca = Fn4071(m, h, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aH
	}
	S = ca
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	goto aE
aG:
	aw = au
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	goto D
E:
	aA = 0
	if e == aA {
		w = i
		Z = e
		x = aA
		goto g
	}
	s = base.B2i32(0 <= e)
	goto F
G:
	aB = cq
	goto H
I:
	cs = m.G1
	if cs == 2 {
		goto aI
	}
	G = i
aJ:
	cz = m.G1
	if cz == 2 {
		goto aK
	}
	T = 0
aL:
	cG = m.G1
	aC = 0
	if base.B2i32(cG == aC)|base.B2i32(T == aC) != 0 {
		goto aM
	}
	j = G
aN:
	cJ = m.G1
	aE = 0
	if base.B2i32(cJ == aE)&base.B2i32(aE <= j+1073741824) != 0 {
		goto aO
	}
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(T == 1) != 0 {
		goto aP
	}
	aH = j
aQ:
	cN = m.G1
	if cN == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		l = i
		n = e
		o = s
		p = 2
		goto a
	}
	k = U
	goto J
aI:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	G = cy
	goto aJ
k:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aJ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aK
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aI
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aK
	U = 0
	goto e
aK:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	T = cF
	goto aL
aM:
	aD = 0
	m.StepsLeft = b - 1
	cH = Fn5284(m, G, aD)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aI = G
		aJ = aD
		goto k
	}
	j = cH
	goto aN
aO:
	aF = 1
	U = j<<(uint(aF)%32) | aF
	goto e
aP:
	m.StepsLeft = b - 1
	cL = Fn1576(m, j)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cM = m.G1
	if cM == aG {
		aI = j
		aJ = aG
		goto k
	}
	aH = cL
	goto aQ
aR:
	U = aH
	goto e
K:
	H = s
	goto L
N:
	m.StepsLeft = b - 1
	c2 = Fn3881(m, k)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = k
		n = e
		o = H
		p = 3
		goto a
	}
	aM = c2
	goto O
P:
	W = 0
	I = V + e
	if I < W {
		K = W
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 0 {
		t = aN
		u = I
		X = W
		goto f
	}
	w = aN
	Z = I
	x = 0
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	v = d + 4
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn5306(m, t, u, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	J = c7
	goto T
U:
	aQ = t
	aR = v
	goto Y
W:
	db = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = db
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	dd = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dd
	aa = d + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn4810(m, A, w, 3093, aa, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = w
		n = aa
		o = x
		p = 5
		goto a
	}
	aS = df
	goto ac
ad:
	if aS != -1 {
		goto aS
	}
	aT = 0
aT:
	K = aT
	goto c
aS:
	aT = 6
	goto aT
ae:
	aV = aU
	goto af
ag:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
}
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, a5, a6, a7, a8, w, a9, ba, bb, bc, Q, x, ak, R, bd int32
	var y, be, bf, bg, bh, bi, bj, bk, S, bl, al, bm, bn, bo, bp, bq int32
	var am, br, bs, c, an, bt, bu, bv, bw, bx, by, bz, f, bA, o, bB int32
	var p, ao, q, ap, bC, aq, T, bD, ar, r, bE, bF, bG, bH, bI, s int32
	var bJ, bK, bL, bM, bN, d, as, at, U, V, bO, bP, bQ, bR, bS, bT int32
	var bU, z, bV, au, A, B, bW, av, bX, aw, bY, bZ, e, b0, C, W int32
	var D, E, b1, ax, ay, F, G, b2, az, b3, b4, aA, b5, aB, X, b6 int32
	var b7, aC, b8, aD, aE, Y, Z, b9, ca, cb, cc, aF, g, cd, aa, ab int32
	var ac, ad, ae, ce, cf, cg, ch, ci, cj, t, ck, cl, cm, cn, u, co int32
	var v, cp, cq, H, I, cr, cs, aG, ct, af, cu, h, i, cv, cw, cx int32
	var aH, ag, cy, cz, J, cA, cB, cC, ah, ai, cD, K, cE, cF, cG, cH int32
	var cI, cJ, cK, aI, cL, cM, cN, cO, cP, cQ, cR, aJ, cS, aK, aL, aM int32
	var aN, cT, aO, aP, L, N, cU, cV, cW, aQ, cX, cY, aR, cZ, c0, aS int32
	var aT, c1, c2, c3, c4, c5, c6, c7, aU, c8, c9, da, db, dc, dd, de int32
	var df, aj, dg, dh, di, j, k, l, dj, dk, dl, dm, dn, do, aV, dp int32
	var dq, dr, aW, ds, O, dt, du, aX, aY, dv, dw, aZ, dx, a0, a1, dy int32
	var a2, a3, dz, dA, dB, dC, dD, dE, P, dF, dG, dH int32
	_ = c1
	n = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	Q = l0
	x = l1
	ak = l2
	R = n
k:
	bd = m.G1
	if bd != 0 {
		goto l
	}
	y = 0
m:
	be = m.G1
	if be == 2 {
		goto n
	}
	S = n
o:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(S == al) != 0 {
		goto p
	}
	O = x
q:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto r
	}
	aX = base.B2i32(O == 2)
s:
	if aX != 0 {
		goto t
	}
	aY = 1
u:
	if aY != 0 {
		goto v
	}
	a1 = y
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = a9
	x = bc
	ak = ba
	R = bb
	goto k
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = a3
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = R
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	m.StepsLeft = b
	return 0
l:
	y = ak
	goto m
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	S = bk
	goto o
p:
	bm = m.G1
	if bm == 2 {
		goto y
	}
	c = x
	an = n
z:
	bt = m.G1
	if bt == 2 {
		goto A
	}
	f = n
B:
	bA = m.G1
	if bA != 0 {
		goto C
	}
	o = base.B2i32(c == 0)
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	q = o
	ap = n
F:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	T = q
H:
	bD = m.G1
	ar = 0
	if base.B2i32(bD == ar)|base.B2i32(f == ar) != 0 {
		goto I
	}
J:
	u = T
g:
	co = m.G1
	if co == 0 {
		goto K
	}
	H = c
	I = u
L:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 1) != 0 {
		goto M
	}
	af = H
N:
	cu = m.G1
	if cu == 0 {
		aW = af
		goto h
	}
	h = af
	i = I
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
	aH = h
	ag = i
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	J = aH
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
V:
	cC = m.G1
	if cC == 0 {
		goto W
	}
	ah = J
	ai = ag
X:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	de = m.G1
	if de == 0 {
		goto aa
	}
	aj = ah
ab:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	di = m.G1
	if di == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ds = m.G1
	if ds == 1 {
		a2 = x
		a3 = 0
		goto f
	}
	O = aW
	goto q
y:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	bs = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = br
	an = bs
	goto z
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = j
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = k
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	aW = 0
	goto h
A:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto B
C:
	o = an
	goto D
E:
	if o != 0 {
		h = c
		i = o
		goto c
	}
	if c&3 != 0 {
		h = c
		i = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = p & 31
	if ao == 27 {
		h = c
		i = p
		goto c
	}
	if p&2048 != 0 {
		h = c
		i = p
		goto c
	}
	q = p
	ap = base.B2i32(ao != 5)
	goto F
G:
	if ap != 0 {
		u = q
		goto g
	}
	aq = base.B2i32(q&49152 == 0)
	if q&49152 == 0 {
		u = aq
		goto g
	}
	T = aq
	goto H
I:
	r = 0
	bE = m.G1
	if bE == 2 {
		goto af
	}
	d = c
	as = r
	at = r
	U = r
	V = r
ag:
	bO = m.G1
	if bO == 2 {
		goto ah
	}
	z = r
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
	A = as
	B = at
ak:
	bW = m.G1
	if B != 0 {
		goto al
	}
	av = 1
am:
	if av == 0 {
		g = A
		goto b
	}
	bX = m.G1
	aw = 0
	if base.B2i32(bX == aw)|base.B2i32(z == aw) != 0 {
		goto an
	}
ao:
	bZ = m.G1
	if bZ == 0 {
		goto ap
	}
	C = A
	W = B
	D = U
	E = V
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	F = C
	G = W
as:
	b2 = m.G1
	if G != 0 {
		goto at
	}
	az = 1
au:
	if az != 0 {
		goto av
	}
	X = F
aw:
	b6 = m.G1
	if b6 == 0 {
		goto ax
	}
	aD = X
	aE = G
ay:
	Y = aD
	Z = aE
az:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(z == 2) != 0 {
		goto aA
	}
aB:
	cb = m.G1
	if cb == 0 {
		goto aC
	}
	aF = Y
aD:
	g = aF
b:
	cd = m.G1
	if cd == 0 {
		goto aE
	}
i:
	cn = m.G1
	if cn == 1 {
		j = c
		k = T
		l = 0
		goto a
	}
	goto J
af:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bJ
	as = bN
	at = bK
	U = bM
	V = bL
	goto ag
d:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ae
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ac
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	goto i
ah:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	z = bU
	goto ai
aj:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	A = au
	B = base.B2i32(au&1074321408 == 0)
	goto ak
al:
	av = bW
	goto am
an:
	m.StepsLeft = b - 1
	Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aa = A
		ab = B
		ac = U
		ad = V
		ae = 0
		goto d
	}
	goto ao
ap:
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
	b0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = e
	W = 1
	D = base.B2i32(uint32(e&532676608) < 12582912)
	E = b0
	goto aq
ar:
	if D != 0 {
		Y = C
		Z = W
		goto az
	}
	ax = 127
	ay = int32(uint32(C)>>22) & ax
	F = ay
	G = base.B2i32(ay != ax)
	goto as
at:
	az = b2
	goto au
av:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(z == 1) != 0 {
		goto aF
	}
	aB = F
aG:
	X = aB
	goto aw
aF:
	m.StepsLeft = b - 1
	b4 = Fn1944(m, d)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b5 = m.G1
	if b5 == aA {
		aa = F
		ab = G
		ac = D
		ad = E
		ae = aA
		goto d
	}
	aB = b4
	goto aG
ax:
	m.StepsLeft = b - 1
	b7 = Fn1951(m, X)
	a = m.M
	b = m.StepsLeft
	aC = b7 + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = b8
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn5213(m, d, E, 0, Z)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aa = Y
		ab = Z
		ac = D
		ad = E
		ae = 2
		goto d
	}
	goto aB
aC:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = cc
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -3145729
	goto i
K:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v == 0 {
		aH = v
		ag = u
		goto R
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cp < 0 {
		ah = v
		ai = u
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, _consts[84]))
	H = v
	I = cq
	goto L
M:
	m.StepsLeft = b - 1
	cs = Fn3132(m, I, -1, 0, H)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		j = H
		k = I
		l = aG
		goto a
	}
	af = cs
	goto N
O:
	m.StepsLeft = b - 1
	Fn2415(m, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		j = h
		k = i
		l = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cz = *(*int32)(unsafe.Add(a, _consts[34]))
	J = cz
	goto T
U:
	m.StepsLeft = b - 1
	Fn2311(m, J, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = J
		k = ag
		l = 3
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	K = 0
	cE = m.G1
	if cE == 2 {
		goto aH
	}
	aI = K
aI:
	cL = m.G1
	if cL == 2 {
		goto aJ
	}
	aJ = K
aK:
	cS = m.G1
	if cS == 0 {
		goto aL
	}
	aP = K
	L = aI
	N = K
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
aO:
	c0 = m.G1
	aS = 0
	if base.B2i32(c0 == aS)|base.B2i32(aJ == aS) != 0 {
		goto aP
	}
e:
	dd = m.G1
	if dd == 1 {
		j = ah
		k = ai
		l = 4
		goto a
	}
	goto Z
aH:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aI = cK
	goto aI
aQ:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aU
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = L
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + aU
	goto e
aJ:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aJ = cR
	goto aK
aL:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+72)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN&8192 != 0 {
		goto aR
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	aO = cT
aS:
	aP = aO
	L = aL
	N = aK
	goto aM
aR:
	aO = int32(uint32(aN)>>15) & 127
	goto aS
aN:
	if aP == 0 {
		goto aT
	}
	aQ = L + 52
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cY = cX & 191
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cY)
	aR = N + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ | 2
aU:
	goto aO
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(N+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(N+20)))
	if cV&(cW^-1) != 0 {
		goto aU
	}
	goto e
aP:
	aT = 1
	m.StepsLeft = b - 1
	c1 = Fn5620(m, L, aT)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aT {
		goto aQ
	}
	goto e
aa:
	df = *(*int32)(unsafe.Add(a, _consts[34]))
	aj = df
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2311(m, aj, 17839664, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = aj
		k = ai
		l = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aX = R
	goto s
t:
	aY = dt
	goto u
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(S == 1) != 0 {
		goto aV
	}
	a0 = y
aW:
	a1 = a0
	goto w
aV:
	m.StepsLeft = b - 1
	dw = Fn4160(m, Q, O)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dx = m.G1
	if dx == aZ {
		a2 = O
		a3 = aZ
		goto f
	}
	a0 = dw
	goto aW
x:
	m.StepsLeft = b
	return a1
}
func Fn5168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, c int32
	var z, Z, aa, ab, ac, ad, I, aO, aP, aQ, aR, aS, aT, aU, i, aV int32
	var ae, A, J, aW, af, aX, ag, j, k, l, B, h, aY, ah, p, d int32
	var aZ, a0, a1, K, q, n, a2, C, L, a3, D, N, a4, ai, aj, a5 int32
	var a6, r, s, a7, a8, ak, a9, ba, al, bb, am, bc, O, E, an, o int32
	var bd, ao, F, P, be, bf, ap, G, Q, R, S, T, bg, bh, aq, ar int32
	var as, at, au, bi, av, U, V, W, X, bj, bk, H, bl, bm, bn, aw int32
	var ax, ay, az, aA, bo, bp, Y, bq, br, bs, t, u, v, w, x, y int32
	var bt, bu, bv, bw, bx, by, f, bz, bA, bB int32
	_ = a8
	g = 0
	aB = m.G1
	if aB == 2 {
		goto c
	}
	c = l0
	z = l1
	Z = g
	aa = g
	ab = g
	ac = g
	ad = g
	I = g
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	i = g
f:
	aV = m.G1
	if aV == 0 {
		goto g
	}
	j = Z
	k = aa
	l = ab
	B = ac
	h = ad
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	p = B
	d = I
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	K = j
	q = k
	n = p
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	D = c
	N = K
n:
	a4 = m.G1
	ai = 0
	if base.B2i32(a4 == ai)|base.B2i32(i == ai) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	r = D
	s = N
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	G = r
	Q = s
	R = q
	S = n
	T = d
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	aq = G
	ar = Q
	as = R
	at = S
	au = T
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	av = aq
	U = ar
	V = as
	W = at
	X = au
A:
	bj = m.G1
	if bj == 0 {
		goto B
	}
	H = av
C:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	aw = H
	ax = U
	ay = V
	az = W
	aA = X
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	Y = aw
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 32
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aG
	z = aH
	Z = aI
	aa = aJ
	ab = aN
	ac = aK
	ad = aL
	I = aM
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
	m.StepsLeft = b
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto f
g:
	ae = 12
	A = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	J = A + ae
	aW = *(*int32)(unsafe.Add(a, uint32(A+4)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af&8192 != 0 {
		goto M
	}
	ag = J
N:
	j = ag
	k = af
	l = J
	B = aW
	h = A
	goto h
M:
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	ag = aX
	goto N
i:
	if B != 0 {
		av = c
		U = j
		V = k
		W = B
		X = I
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	p = base.B2i32(ah == 0)
	d = ah
	goto j
k:
	if p != 0 {
		aq = c
		ar = j
		as = k
		at = p
		au = d
		goto y
	}
	if 2147483647 <= uint32(d) {
		aw = c
		ax = j
		ay = k
		az = p
		aA = d
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = a1
	q = k & 3145728
	n = a0 - j
	goto l
m:
	C = K
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= C-n {
		r = c
		s = C
		goto r
	}
	L = C << 1
	if 0 <= L {
		C = L
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	D = a3
	N = L
	goto n
o:
	aj = 0
	m.StepsLeft = b - 1
	Fn2311(m, D, 16814679, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		t = D
		u = N
		v = q
		w = n
		x = d
		y = aj
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	a8 = Fn5218(m, h, s)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		t = r
		u = s
		v = q
		w = n
		x = d
		y = ak
		goto a
	}
	goto t
u:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al&-3145729 | q
	if al&8192 != 0 {
		goto P
	}
	am = l
Q:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = s
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	O = am + n
	E = bc
	an = d
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if o == 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, O, bd, o)
b:
	ao = E + 8
	F = o + O
	P = an - o
	if 0 < P {
		O = F
		E = ao
		an = P
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be&8192 != 0 {
		goto S
	}
	ap = l
T:
	G = F - ap
	Q = o
	R = F
	S = ao
	T = P
	goto v
P:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	am = bb
	goto Q
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = bf
	goto T
w:
	m.StepsLeft = b - 1
	Fn5253(m, h, G)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		t = G
		u = Q
		v = R
		w = S
		x = T
		y = 2
		goto a
	}
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	H = bk
	goto C
D:
	m.StepsLeft = b - 1
	Fn2311(m, H, 16869453, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = H
		u = U
		v = V
		w = W
		x = X
		y = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bp = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = bp
	goto I
J:
	m.StepsLeft = b - 1
	Fn2311(m, Y, 16838263, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		t = Y
		u = ax
		v = ay
		w = az
		x = aA
		y = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, e, g, c int32
	var w, Z, x, aJ, aK, aL, aM, aN, aO, aP, h, aQ, u, aR, aa, ab int32
	var f, d, y, aS, aT, ac, aU, z, G, aV, ad, ae, aW, aX, A, i int32
	var aY, aZ, j, a0, a1, a2, B, a3, af, a4, a5, C, a6, a7, a8, ag int32
	var a9, ah, ai, aj, ak, al, H, am, an, ao, ba, ap, I, J, K, L int32
	var N, bb, bc, D, bd, be, bf, aq, O, P, Q, R, S, bg, bh, E int32
	var bi, bj, bk, ar, T, U, V, W, X, bl, bm, F, bn, bo, bp, as int32
	var at, au, av, aw, ax, bq, br, Y, bs, bt, bu, l, n, o, p, q int32
	var r, s, bv, bw, bx, by, bz, bA, t, bB, bC, bD int32
	v = 0
	ay = m.G1
	if ay == 2 {
		goto b
	}
	e = l0
	g = l1
	c = l2
	w = v
	Z = v
	x = v
c:
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	h = v
e:
	aQ = m.G1
	if aQ != 0 {
		goto f
	}
	u = base.B2i32(e == 0)
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	f = w
	d = u
	y = x
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	z = e
	G = g
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(h == ad) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	A = z
	i = G
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	j = y
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	B = A
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	C = B
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	ai = C
	aj = c
y:
	ak = ai
	al = i
	H = aj
	am = f
	an = d
	ao = j
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	ap = ak
	I = al
	J = H
	K = am
	L = an
	N = ao
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	D = ap
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	aq = D
	O = I
	P = J
	Q = K
	R = L
	S = N
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = aq
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	ar = E
	T = O
	U = P
	V = Q
	W = R
	X = S
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	F = ar
P:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
R:
	bp = m.G1
	if bp == 0 {
		goto S
	}
	as = F
	at = T
	au = U
	av = V
	aw = W
	ax = X
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	Y = as
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e = aD
	g = aE
	c = aF
	w = aI
	Z = aG
	x = aH
	goto c
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = s
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = b
	return 0
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	h = aP
	goto e
f:
	u = Z
	goto g
h:
	if u != 0 {
		ak = e
		al = g
		H = c
		am = w
		an = u
		ao = x
		goto z
	}
	if 3 <= e {
		ar = e
		T = g
		U = c
		V = w
		W = u
		X = x
		goto N
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	f = ab
	d = aa
	y = base.B2i32(aa != ab)
	goto i
j:
	if y != 0 {
		A = e
		i = g
		goto o
	}
	if e != 2 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	if aT == ac {
		goto aa
	}
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	z = aU
	G = ac
	goto k
Z:
	m.StepsLeft = b
	return c | 1048576
aa:
	m.StepsLeft = b
	return c | 3145728
l:
	ae = 0
	m.StepsLeft = b - 1
	Fn2311(m, z, 16821948, ae)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = z
		n = G
		o = c
		p = f
		q = d
		r = y
		s = ae
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aZ = *(*int32)(unsafe.Add(a, _consts[86]))
	j = base.B2i32(aZ != d)
	goto q
r:
	if j != 0 {
		C = A
		goto w
	}
	if A != 2 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 == f {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[16]))
	B = a2
	goto s
ab:
	m.StepsLeft = b
	return c | 2097152
ac:
	m.StepsLeft = b
	return c | 3145728
t:
	m.StepsLeft = b - 1
	Fn2311(m, B, 16821948, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	a4 = m.G1
	if a4 == af {
		l = B
		n = i
		o = c
		p = f
		q = d
		r = j
		s = af
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a7 = base.B2i32(C == 2)
	if C == 2 {
		as = a7
		at = i
		au = c
		av = f
		aw = d
		ax = j
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a8 == d {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, _consts[88]))
	a9 = base.B2i32(d != ag)
	if d != ag {
		aq = a9
		O = i
		P = c
		Q = f
		R = d
		S = j
		goto H
	}
	ah = base.B2i32(c&24576 != 16384)
	if c&24576 != 16384 {
		ap = ah
		I = i
		J = c
		K = f
		L = d
		N = j
		goto B
	}
	ai = ah
	aj = c ^ 540672
	goto y
ad:
	m.StepsLeft = b
	return c | 4194304
A:
	m.StepsLeft = b
	return H
C:
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bc
	goto D
E:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16837721, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = D
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, E, 16821970, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = E
		n = O
		o = P
		p = Q
		q = R
		r = S
		s = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bm
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2311(m, F, 16798632, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = F
		n = T
		o = U
		p = V
		q = W
		r = X
		s = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = br
	goto V
W:
	m.StepsLeft = b - 1
	Fn2311(m, Y, 16798632, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = Y
		n = at
		o = au
		p = av
		q = aw
		r = ax
		s = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aZ, a0, a1, a2, a3, u, a4, a5, a6, a7, a8, o, f, B, C int32
	var X, a9, ba, bb, bc, bd, be, bf, d, bg, at, bh, bi, c, bj, bk int32
	var D, bl, bm, bn, bo, au, p, e, bp, av, bq, br, E, bs, F, bt int32
	var bu, bv, bw, bx, G, by, bz, bA, bB, Y, H, I, aw, bC, bD, bE int32
	var bF, bG, bH, bI, Z, bJ, bK, ax, v, bL, ay, bM, bN, aa, bO, ab int32
	var bP, ac, bQ, bR, az, bS, aA, aB, bT, bU, bV, bW, bX, bY, J, bZ int32
	var b0, b1, aC, aD, b2, ad, b3, K, b4, b5, b6, aE, q, b7, ae, b8 int32
	var aF, b9, r, L, ca, cb, cc, cd, ce, cf, af, cg, ch, ci, s, N int32
	var O, cj, ck, cl, cm, cn, co, cp, aG, cq, aH, cr, cs, aI, P, ag int32
	var ct, aJ, cu, cv, cw, ah, Q, cx, aK, w, aL, cy, ai, aj, g, cz int32
	var cA, aM, ak, cB, al, am, cC, aN, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var an, cL, cM, cN, cO, cP, cQ, t, cR, cS, cT, aO, cU, cV, cW, cX int32
	var aP, cY, aQ, ao, cZ, R, S, c0, c1, T, x, y, c2, U, c3, z int32
	var aR, aS, c4, c5, V, ap, c6, c7, c8, aT, aq, ar, c9, aU, aV, aW int32
	var aX, aY, da, db, as, dc, dd, de, h, i, j, k, l, n, df, dg int32
	var dh, di, dj, dk, A, dl, dm, dn int32
	_ = cD
	W = 0
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	o = l0
	f = l1
	B = l2
	C = W
	X = W
l:
	a9 = m.G1
	if a9 == 2 {
		goto m
	}
	d = W
n:
	bg = m.G1
	at = 0
	if base.B2i32(bg == at)|base.B2i32(d == at) != 0 {
		goto o
	}
	c = B
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	D = X
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	p = C
	e = D
t:
	bp = m.G1
	if p != 0 {
		goto u
	}
	av = 1
v:
	if av == 0 {
		T = o
		x = f
		y = p
		goto b
	}
	bq = m.G1
	if bq == 0 {
		goto w
	}
	E = o
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ad = E
z:
	b3 = m.G1
	if b3 == 0 {
		q = ad
		goto A
	}
	K = ad
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aE = K
D:
	q = aE
A:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	r = f
	L = p
F:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	t = L
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aO = q
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	R = aO
	S = r
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	T = R
	x = S
	y = t
b:
	c2 = m.G1
	if c2 != 0 {
		goto Q
	}
	U = base.B2i32(c != e)
R:
	c3 = m.G1
	if c3 == 0 {
		goto S
	}
	V = U
	ap = c
T:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
	aT = V
V:
	aq = aT
	ar = ap
f:
	c9 = m.G1
	if c9 == 0 {
		goto W
	}
	aU = aq
	aV = x
	aW = ar
	aX = y
	aY = e
X:
	da = m.G1
	if da == 0 {
		goto Y
	}
	as = aU
Z:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
ab:
	de = m.G1
	if de == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = a4
	f = a8
	B = a5
	C = a6
	X = a7
	goto l
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = n
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = b
	return 0
m:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	d = bf
	goto n
o:
	m.StepsLeft = b - 1
	bh = Fn2338(m, B, 17940296)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = o
		i = f
		j = B
		k = C
		l = X
		n = 0
		goto a
	}
	c = bh
	goto p
q:
	bk = *(*int32)(unsafe.Add(a, uint32(c+72)))
	D = base.B2i32(bk == 0)
	goto r
s:
	if D != 0 {
		aU = o
		aV = f
		aW = c
		aX = C
		aY = D
		goto X
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+52))))
	au = 3
	p = base.B2i32(bo&au == au)
	e = bn
	goto t
u:
	av = bp
	goto v
w:
	if o != 0 {
		K = o
		goto B
	}
	br = *(*int32)(unsafe.Add(a, _consts[9]))
	E = br
	goto x
y:
	F = 0
	bt = m.G1
	if bt == 2 {
		goto ad
	}
	Y = E
	H = F
	I = F
	aw = F
ae:
	bC = m.G1
	if bC == 2 {
		goto af
	}
	Z = F
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	v = aw
ai:
	bL = m.G1
	ay = 0
	if base.B2i32(bL == ay)|base.B2i32(Z == ay) != 0 {
		goto aj
	}
	aa = H
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	ab = aa
am:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(Z == 1) != 0 {
		goto an
	}
	az = I
ao:
	bS = m.G1
	if bS == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = 1
	b2 = m.G1
	if b2 == aD {
		h = E
		i = f
		j = c
		k = p
		l = e
		n = aD
		goto a
	}
	ad = aC
	goto z
ad:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Y = by
	H = bB
	I = bz
	aw = bA
	goto ae
h:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = Y
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aC = 0
	goto g
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Z = bI
	goto ag
ah:
	bK = m.G0
	ax = bK - 16
	m.G0 = ax
	v = ax
	goto ai
aj:
	m.StepsLeft = b - 1
	bM = Fn5235(m, H, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aA = H
		aB = 0
		goto h
	}
	aa = bM
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	ab = v + 12
	goto am
an:
	ac = 1
	m.StepsLeft = b - 1
	bQ = Fn4062(m, ac, ab, Y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == ac {
		aA = ab
		aB = ac
		goto h
	}
	az = bQ
	goto ao
ap:
	m.G0 = v + 16
	aC = az
	goto g
C:
	m.StepsLeft = b - 1
	b5 = Fn2447(m, K, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = K
		i = f
		j = c
		k = p
		l = e
		n = 2
		goto a
	}
	aE = b5
	goto D
E:
	ae = c + 52
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aF = 3
	if b8&aF == aF {
		T = q
		x = ae
		y = p
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ae
	L = b9
	goto F
G:
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	s = L
	N = q
	O = 10
ar:
	cj = m.G1
	if cj == 2 {
		goto as
	}
	aG = 0
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	aj = s
	g = O
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	al = aj
	am = g
ax:
	cC = m.G1
	aN = 0
	if base.B2i32(cC == aN)|base.B2i32(aG == aN) != 0 {
		goto ay
	}
c:
	cO = m.G1
	if cO == 1 {
		h = q
		i = r
		j = c
		k = L
		l = e
		n = 3
		goto a
	}
	goto H
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	ch = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(af)+8))
	s = cg
	N = ch
	O = ci
	goto ar
az:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	goto c
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto at
au:
	if O == 10 {
		goto aA
	}
	ai = O
aB:
	aj = base.B2i32(N == ai)
	g = ai
	goto av
aA:
	aH = *(*int32)(unsafe.Add(a, uint32(s+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aI = cr + cs<<2
	if uint32(aH) < uint32(aI) {
		goto aC
	}
aD:
	w = 0
d:
	if w != 0 {
		goto aE
	}
	aL = s + 60
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = cy
	goto aB
aC:
	P = aH
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(P+16)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ct&128 != 0 {
		goto e
	}
	aJ = 8
	cu = *(*int32)(unsafe.Add(a, uint32(P+aJ)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aJ)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	switch cw - 4 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
e:
	aK = P + 28
	if uint32(aK) < uint32(aI) {
		P = aK
		goto aG
	}
	goto aD
aI:
	ah = ag - 12
	Q = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Q == 0 {
		goto i
	}
	if Q&3 != 0 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cx&31 == 26 {
		goto e
	}
	w = ah
	goto d
aH:
	w = ag - 12
	goto d
i:
	if Q&1 == 0 {
		w = ah
		goto d
	}
	goto e
aE:
	aL = w
	goto aF
aw:
	if aj != 0 {
		goto c
	}
	if g == 0 {
		ak = g
		goto j
	}
	if g&3 != 0 {
		ak = g
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA&31 == 26 {
		goto aJ
	}
	aM = g
aK:
	ak = aM
j:
	cB = *(*int32)(unsafe.Add(a, _consts[89]))
	al = cB
	am = ak
	goto ax
aJ:
	aM = 2
	goto aK
ay:
	m.StepsLeft = b - 1
	cD = Fn6062(m, N, al, am)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto az
	}
	goto c
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+72)))
	t = cQ
	goto J
K:
	m.StepsLeft = b - 1
	cS = Fn1400(m, t, q)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		h = q
		i = r
		j = c
		k = t
		l = e
		n = 4
		goto a
	}
	aO = cS
	goto L
M:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cW = cV & 191
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aP = cX + 16
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cY | 2
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	ao = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if ao == 0 {
		T = ao
		x = aQ
		y = t
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+88)))
	R = ao
	S = cZ
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = R
		i = S
		j = c
		k = t
		l = e
		n = 5
		goto a
	}
	goto P
Q:
	U = T
	goto R
S:
	if U != 0 {
		aq = U
		ar = c
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(z+20)))
	c4 = base.B2i32(aR&(aS^-1) == 0)
	if aR&(aS^-1) == 0 {
		aq = c4
		ar = z
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	V = c5
	ap = z
	goto T
U:
	m.StepsLeft = b - 1
	c7 = Fn5620(m, V, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = V
		i = x
		j = ap
		k = y
		l = e
		n = 6
		goto a
	}
	aT = c7
	goto V
W:
	m.StepsLeft = b
	return 2
Y:
	db = *(*int32)(unsafe.Add(a, _consts[90]))
	as = db
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2311(m, as, 16872432, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		h = as
		i = aV
		j = aW
		k = aX
		l = aY
		n = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bR, bS, bT, bU, bV, D, bW, bX, bY, bZ, b0, w, U, V, W int32
	var aA, b1, H, b2, b3, b4, b5, b6, b7, b8, e, b9, aB, aC, ca, cb int32
	var cc, cd, ce, aD, cf, cg, h, X, ch, ci, cj, ck, cl, cm, cn, co int32
	var aE, aF, cp, cq, r, cr, aG, cs, Y, aH, Z, aI, aJ, aK, aL, aM int32
	var aN, y, aO, aP, ct, aa, cu, cv, cw, cx, cy, cz, aQ, cA, cB, cC int32
	var ab, cD, c, cE, cF, aR, s, f, cG, E, cH, aS, cI, aT, cJ, cK int32
	var cL, cM, cN, aU, cO, cP, i, ac, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var aV, aW, cY, cZ, t, c0, aX, c1, ad, aY, ae, aZ, a0, a1, a2, a3 int32
	var a4, z, a5, a6, c2, af, c3, c4, c5, c6, c7, c8, a7, c9, da, db int32
	var ag, a8, dc, ah, dd, ai, de, a9, df, dg, dh, di, dj, dk, dl, I int32
	var dm, dn, do, dp, dq, dr, ds, dt, ba, bb, du, dv, bc, dw, dx, dy int32
	var dz, dA, dB, bd, dC, dD, dE, dF, dG, be, dH, bf, v, dI, dJ, dK int32
	var bg, J, dL, aj, ak, dM, dN, al, dO, bh, A, K, dP, bi, dQ, bj int32
	var bk, dR, dS, dT, dU, dV, bl, dW, dX, j, am, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, bm, bn, d6, d7, u, d8, bo, d9, an, bp, ao, bq, br int32
	var bs, bt, bu, bv, B, bw, bx, ea, ap, eb, ec, ed, ee, ef, eg, by int32
	var eh, ei, ej, aq, ek, d, el, ar, em, en, eo, ep, eq, bz, er, es int32
	var bA, bB, et, eu, ev, ew, ex, ey, ez, bC, eA, eB, eC, L, as, eD int32
	var bD, eE, eF, at, eG, eH, eI, eJ, eK, eL, eM, bE, eN, eO, eP, bF int32
	var eQ, g, eR, eS, eT, bG, N, eU, au, av, eV, eW, O, eX, bH, eY int32
	var eZ, e0, e1, e2, e3, e4, P, e5, e6, e7, e8, e9, fa, fb, fc, bI int32
	var bJ, fd, fe, bK, ff, fg, fh, fi, fj, fk, bL, fl, fm, fn, fo, fp int32
	var bM, fq, x, fr, fs, ft, bN, Q, fu, aw, ax, fv, fw, ay, bO, C int32
	var bP, fx, fy, fz, bQ, az, fA, fB, fC, fD, k, l, n, o, p, q int32
	var fE, fF, fG, fH, fI, fJ, F, fK, fL, fM int32
	var R, S, T int64
	G = 0
	bR = m.G1
	if bR == 2 {
		goto n
	}
	w = l0
	U = G
	V = G
	W = G
	aA = 0
o:
	b1 = m.G1
	if b1 != 0 {
		goto p
	}
	H = 0
q:
	b2 = m.G1
	if b2 == 2 {
		goto r
	}
	e = G
s:
	b9 = m.G1
	aB = 0
	if base.B2i32(b9 == aB)|base.B2i32(e == aB) != 0 {
		goto t
	}
	c = V
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	s = U
	f = W
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	E = H
y:
	cH = m.G1
	if E != 0 {
		goto z
	}
	aS = 1
A:
	if aS != 0 {
		goto B
	}
	ai = E
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	bf = ai
E:
	v = bf
f:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	J = w
G:
	dL = m.G1
	if dL == 0 {
		goto H
	}
	ak = J
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	al = ak
g:
	dO = m.G1
	if dO == 0 {
		goto L
	}
	A = al
	K = v
M:
	dP = m.G1
	if A != 0 {
		goto N
	}
	bi = 1
O:
	if bi != 0 {
		goto P
	}
	bO = A
	C = K
	bP = s
Q:
	fx = m.G1
	if fx == 0 {
		goto R
	}
	az = bO
S:
	fA = m.G1
	if fA == 0 {
		goto T
	}
U:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 9) != 0 {
		goto V
	}
b:
	fD = m.G1
	if fD == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = q
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = p
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	w = bW
	U = bX
	V = bY
	W = bZ
	aA = b0
	goto o
p:
	H = aA
	goto q
r:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	e = b8
	goto s
t:
	aC = 0
	ca = m.G1
	if ca == 2 {
		goto X
	}
	h = 3
	X = aC
Y:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto Z
	}
	aE = aC
aa:
	if base.B2i32(ch == 0)|base.B2i32(aE == 0) != 0 {
		goto ab
	}
	r = X
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		k = w
		l = H
		n = U
		o = V
		p = W
		q = 0
		goto a
	}
	c = ab
	goto u
X:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	h = cf
	X = cg
	goto Y
ae:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aF
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = X
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	ab = 0
	goto c
Z:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aE = co
	goto aa
ab:
	aF = 0
	m.StepsLeft = b - 1
	cp = Fn1386(m, aF, h)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ae
	}
	r = cp
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG&8192 != 0 {
		goto af
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r+16)))
	Y = cs
ag:
	if h != 0 {
		goto ah
	}
	aa = aG
ai:
	if aa&8192 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r+8))) = h
	ab = r
	goto c
af:
	Y = r + 8
	goto ag
ah:
	aH = h & 7
	if aH == 0 {
		goto ak
	}
	Z = Y
	aI = aH
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aJ = Z + 4
	aK = aI - 1
	if aK != 0 {
		Z = aJ
		aI = aK
		goto al
	}
	aL = h & -8
	aM = aJ
am:
	if 8 <= uint32(h) {
		goto an
	}
ao:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = ct
	goto ai
ak:
	aL = h
	aM = Y
	goto am
an:
	aN = aL
	y = aM
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 8589934594
	*(*int64)(unsafe.Add(a, uint32(y))) = R
	*(*int64)(unsafe.Add(a, uint32(y+24))) = R
	*(*int64)(unsafe.Add(a, uint32(y+16))) = R
	aO = 8
	*(*int64)(unsafe.Add(a, uint32(y+aO))) = R
	aP = aN - aO
	if aP != 0 {
		aN = aP
		y = y + 32
		goto ap
	}
	goto ao
aj:
	*(*int32)(unsafe.Add(a, uint32(r))) = aa&-4161537 | h<<15
	ab = r
	goto c
v:
	cF = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = *(*int32)(unsafe.Add(a, uint32(cF+548)))
	s = aR
	f = base.B2i32(aR&1 == 0)
	goto w
x:
	if f != 0 {
		v = H
		goto f
	}
	E = base.B2i32(w <= 0)
	goto y
z:
	aS = cH
	goto A
B:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 1) != 0 {
		goto aq
	}
	ah = E
ar:
	dd = m.G1
	if dd == 0 {
		v = ah
		goto f
	}
	ai = ah
	goto C
aq:
	aT = 0
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	i = w
	ac = aT
at:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto au
	}
	aV = aT
av:
	if base.B2i32(cQ == 0)|base.B2i32(aV == 0) != 0 {
		goto aw
	}
	t = ac
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = 1
	dc = m.G1
	if dc == a8 {
		k = w
		l = E
		n = s
		o = c
		p = f
		q = a8
		goto a
	}
	ah = ag
	goto ar
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	cP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	i = cO
	ac = cP
	goto at
az:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aW
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = i
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ac
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ag = 0
	goto d
au:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aV = cX
	goto av
aw:
	aW = 0
	m.StepsLeft = b - 1
	cY = Fn1386(m, aW, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto az
	}
	t = cY
	goto ax
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX&8192 != 0 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ad = c1
aB:
	if i != 0 {
		goto aC
	}
	af = aX
aD:
	if af&8192 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(t+8))) = i
	ag = t
	goto d
aA:
	ad = t + 8
	goto aB
aC:
	aY = i & 7
	if aY == 0 {
		goto aF
	}
	ae = ad
	aZ = aY
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	a0 = ae + 4
	a1 = aZ - 1
	if a1 != 0 {
		ae = a0
		aZ = a1
		goto aG
	}
	a2 = i & -8
	a3 = a0
aH:
	if 8 <= uint32(i) {
		goto aI
	}
aJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	af = c2
	goto aD
aF:
	a2 = i
	a3 = ad
	goto aH
aI:
	a4 = a2
	z = a3
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(z))) = S
	*(*int64)(unsafe.Add(a, uint32(z+24))) = S
	*(*int64)(unsafe.Add(a, uint32(z+16))) = S
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(z+a5))) = S
	a6 = a4 - a5
	if a6 != 0 {
		a4 = a6
		z = z + 32
		goto aK
	}
	goto aJ
aE:
	*(*int32)(unsafe.Add(a, uint32(t))) = af&-4161537 | i<<15
	ag = t
	goto d
D:
	a9 = 0
	df = m.G1
	if df == 2 {
		goto aL
	}
	I = a9
aM:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aN
	}
	ba = a9
aO:
	if base.B2i32(dm == 0)|base.B2i32(ba == 0) != 0 {
		goto aP
	}
	bc = I
aQ:
	dw = m.G1
	if dw == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		k = w
		l = ai
		n = s
		o = c
		p = f
		q = 2
		goto a
	}
	bf = be
	goto E
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	I = dl
	goto aM
aS:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bd
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = I
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bd
	be = 0
	goto h
aN:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ba = dt
	goto aO
aP:
	bb = 0
	m.StepsLeft = b - 1
	du = Fn1386(m, bb, I)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aS
	}
	bc = du
	goto aQ
aR:
	be = bc
	goto h
F:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dJ&32 != 0 {
		goto aT
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = dK
aU:
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	J = base.B2i32(v == 0)
	goto G
aT:
	bg = c + 8
	goto aU
H:
	if J != 0 {
		al = J
		goto g
	}
	aj = v & 3
	if aj != 0 {
		al = aj
		goto g
	}
	ak = aj
	goto I
J:
	m.StepsLeft = b - 1
	Fn2721(m, c, v)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ak
		l = v
		n = s
		o = c
		p = f
		q = 3
		goto a
	}
	goto K
L:
	bh = 0
	A = base.B2i32(s&2 == bh)
	K = bh
	goto M
N:
	bi = dP
	goto O
P:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 4) != 0 {
		goto aV
	}
	d = K
aW:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 5) != 0 {
		goto aX
	}
	g = s
aY:
	eR = m.G1
	if eR == 0 {
		goto aZ
	}
	N = A
a0:
	eU = m.G1
	if eU == 0 {
		goto a1
	}
	av = N
a2:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 6) != 0 {
		goto a3
	}
a4:
	O = av
i:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 7) != 0 {
		goto a5
	}
	x = g
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	Q = O
a8:
	fu = m.G1
	if fu == 0 {
		goto a9
	}
	ax = Q
ba:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 8) != 0 {
		goto bb
	}
bc:
	ay = ax
j:
	bO = ay
	C = d
	bP = x
	goto Q
aV:
	bj = 2
	bk = 0
	dR = m.G1
	if dR == bj {
		goto bd
	}
	j = bj
	am = bk
be:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto bf
	}
	bm = bk
bg:
	if base.B2i32(dY == 0)|base.B2i32(bm == 0) != 0 {
		goto bh
	}
	u = am
bi:
	d8 = m.G1
	if d8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ek = m.G1
	if ek == 1 {
		k = A
		l = K
		n = s
		o = c
		p = f
		q = 4
		goto a
	}
	d = aq
	goto aW
bd:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bl)))
	dX = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	j = dW
	am = dX
	goto be
bk:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(by))) = j
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = am
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	aq = 0
	goto e
bf:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bm = d5
	goto bg
bh:
	bn = 0
	m.StepsLeft = b - 1
	d6 = Fn1386(m, bn, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto bk
	}
	u = d6
	goto bi
bj:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if bo&8192 != 0 {
		goto bl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	an = d9
bm:
	if j != 0 {
		goto bn
	}
	ap = bo
bo:
	if ap&8192 != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(u+8))) = j
	aq = u
	goto e
bl:
	an = u + 8
	goto bm
bn:
	bp = j & 7
	if bp == 0 {
		goto bq
	}
	ao = an
	bq = bp
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 2
	br = ao + 4
	bs = bq - 1
	if bs != 0 {
		ao = br
		bq = bs
		goto br
	}
	bt = j & -8
	bu = br
bs:
	if 8 <= uint32(j) {
		goto bt
	}
bu:
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = ea
	goto bo
bq:
	bt = j
	bu = an
	goto bs
bt:
	bv = bt
	B = bu
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 8589934594
	*(*int64)(unsafe.Add(a, uint32(B))) = T
	*(*int64)(unsafe.Add(a, uint32(B+24))) = T
	*(*int64)(unsafe.Add(a, uint32(B+16))) = T
	bw = 8
	*(*int64)(unsafe.Add(a, uint32(B+bw))) = T
	bx = bv - bw
	if bx != 0 {
		bv = bx
		B = B + 32
		goto bv
	}
	goto bu
bp:
	*(*int32)(unsafe.Add(a, uint32(u))) = ap&-4161537 | j<<15
	aq = u
	goto e
aX:
	ar = 0
	em = m.G1
	if em == 2 {
		goto bw
	}
	bA = ar
	bB = ar
bx:
	et = m.G1
	if et == 2 {
		goto by
	}
	bC = ar
bz:
	eA = m.G1
	if eA == 0 {
		goto bA
	}
	L = bA
	as = bB
bB:
	eD = m.G1
	bD = 0
	if base.B2i32(eD == bD)|base.B2i32(bC == bD) != 0 {
		goto bC
	}
	at = L
bD:
	eG = m.G1
	if eG == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		k = A
		l = d
		n = s
		o = c
		p = f
		q = 5
		goto a
	}
	g = bF
	goto aY
bw:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bz)))
	es = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = er
	bB = es
	goto bx
bF:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = L
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = as
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	bF = 0
	goto k
by:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bC = ez
	goto bz
bA:
	eB = *(*int32)(unsafe.Add(a, _consts[91]))
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	L = eC
	as = eB
	goto bB
bC:
	m.StepsLeft = b - 1
	eE = Fn2662(m, L, as, 8, 48)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bF
	}
	at = eE
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(at+8))) = 2
	bF = at
	goto k
aZ:
	if g == 0 {
		goto l
	}
	if g&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
l:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eS&32 != 0 {
		goto bG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bG = eT
bH:
	*(*int32)(unsafe.Add(a, uint32(bG))) = g
	N = base.B2i32(g == 0)
	goto a0
bG:
	bG = d + 8
	goto bH
a1:
	if N != 0 {
		O = N
		goto i
	}
	au = g & 3
	if au != 0 {
		O = au
		goto i
	}
	av = au
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2721(m, d, g)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = av
		l = d
		n = g
		o = c
		p = f
		q = 6
		goto a
	}
	goto a4
a5:
	bH = 0
	eY = m.G1
	if eY == 2 {
		goto bI
	}
	P = bH
bJ:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bK
	}
	bI = bH
bL:
	if base.B2i32(e5 == 0)|base.B2i32(bI == 0) != 0 {
		goto bM
	}
	bK = P
bN:
	ff = m.G1
	if ff == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fq = m.G1
	if fq == 1 {
		k = O
		l = d
		n = g
		o = c
		p = f
		q = 7
		goto a
	}
	x = bM
	goto a6
bI:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	P = e4
	goto bJ
bP:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bJ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + bL
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = P
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + bL
	bM = 0
	goto m
bK:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bI = fc
	goto bL
bM:
	bJ = 0
	m.StepsLeft = b - 1
	fd = Fn1386(m, bJ, P)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bP
	}
	bK = fd
	goto bN
bO:
	bM = bK
	goto m
a7:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fs&32 != 0 {
		goto bQ
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bN = ft
bR:
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = x
	Q = base.B2i32(x == 0)
	goto a8
bQ:
	bN = d + 8
	goto bR
a9:
	if Q != 0 {
		ay = Q
		goto j
	}
	aw = x & 3
	if aw != 0 {
		ay = aw
		goto j
	}
	ax = aw
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2721(m, d, x)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		k = ax
		l = d
		n = x
		o = c
		p = f
		q = 8
		goto a
	}
	goto bc
R:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fy&32 != 0 {
		goto bS
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bQ = fz
bT:
	*(*int32)(unsafe.Add(a, uint32(bQ+4))) = C
	az = base.B2i32(C == 0)
	goto S
bS:
	bQ = c + 8
	goto bT
T:
	if az != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2721(m, c, C)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		k = az
		l = C
		n = bP
		o = c
		p = f
		q = 9
		goto a
	}
	goto b
W:
	m.StepsLeft = b
	return c
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bW, bX, bY, bZ, b0, k, b1, b2, b3, b4, b5, b6, b7, B, g int32
	var C, ab, aL, aM, aN, b8, b9, ca, cb, cc, cd, ce, n, cf, cg, i int32
	var aO, ch, ci, aP, cj, ac, f, D, aQ, c, ck, cl, aR, E, d, cm int32
	var aS, ad, F, ae, cn, af, aT, G, co, aU, ag, aV, e, cp, H, cq int32
	var I, cr, aW, J, cs, ah, o, aX, aY, aZ, a0, ai, a1, a2, a3, aj int32
	var a4, a5, ct, s, a6, a7, t, K, ak, cu, a8, al, cv, cw, cx, cy int32
	var cz, L, cA, cB, cC, cD, N, am, a9, ba, cE, cF, cG, cH, cI, cJ int32
	var cK, bb, cL, cM, cN, an, ao, cO, bc, cP, cQ, bd, cR, cS, cT, cU int32
	var cV, cW, cX, O, cY, cZ, c0, be, c1, ap, c2, bf, bg, p, c3, j int32
	var c4, P, c5, Q, c6, bh, R, c7, aq, q, bi, bj, bk, bl, ar, bm int32
	var bn, bo, as, bp, bq, c8, u, at, au, v, c9, av, da, db, dc, dd int32
	var de, br, df, dg, aw, bs, dh, S, di, dj, dk, dl, dm, dn, do, dp int32
	var bt, dq, dr, ax, ds, bu, dt, du, ay, dv, dw, dx, dy, dz, dA, bv int32
	var dB, dC, dD, bw, bx, dE, T, dF, by, dG, dH, dI, dJ, dK, U, dL int32
	var dM, dN, dO, V, az, aA, bz, dP, dQ, dR, dS, dT, dU, dV, bA, dW int32
	var dX, aB, dY, bB, dZ, d0, bC, d1, d2, d3, d4, d5, d6, d7, W, d8 int32
	var d9, ea, bD, eb, bE, aC, aD, X, ec, ed, ee, aE, ef, bF, bG, aF int32
	var eg, bH, eh, ei, ej, ek, el, aG, em, en, eo, Y, w, bI, ep, eq int32
	var er, es, et, eu, ev, aH, ew, ex, bJ, h, ey, bK, aI, ez, bL, eA int32
	var eB, Z, eC, eD, aa, eE, bM, eF, bN, eG, bO, eH, bP, bQ, eI, eJ int32
	var eK, eL, eM, eN, aJ, eO, eP, eQ, bR, eR, bS, bT, eS, bU, aK, eT int32
	var x, y, z, A, eU, eV, eW, eX, eY, eZ, l, e0, e1, e2 int32
	var bV, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj int64
	r = 0
	bW = m.G1
	if bW == 2 {
		goto n
	}
	B = l0
	g = l1
	C = l2
	ab = l3
	aL = r
	aM = r
	aN = r
o:
	b8 = m.G1
	if b8 == 2 {
		goto p
	}
	n = r
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	f = aL
	D = aM
	aQ = r
	c = aN
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	E = B
	d = D
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	ad = E
	F = C
	ae = f
w:
	cn = m.G1
	if cn == 0 {
		goto x
	}
	t = ad
	K = F
	ak = ae
y:
	cu = m.G1
	a8 = 0
	if base.B2i32(cu == a8)|base.B2i32(n == a8) != 0 {
		goto z
	}
	ap = ak
A:
	c2 = m.G1
	if c2 == 0 {
		aC = t
		aD = K
		X = ap
		goto B
	}
	bf = t
	bg = K
	p = ap
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	au = bf
	v = bg
E:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	T = au
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	bE = p
I:
	aC = T
	aD = v
	X = bE
B:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	aE = X
K:
	ef = m.G1
	if ef == 0 {
		bT = aE
		goto L
	}
	bF = aC
	bG = aD
	aF = aE
M:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	bS = aF
O:
	bT = bS
L:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	bU = d
Q:
	aK = bU
f:
	eT = m.G1
	if eT == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	B = b1
	g = b2
	C = b3
	ab = b4
	aL = b5
	aM = b7
	aN = b6
	goto o
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = A
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = d
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 28
	m.StepsLeft = b
	return 0
p:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	n = ce
	goto q
r:
	cg = m.G0
	i = cg - 96
	m.G0 = i
	aO = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ch == aO {
		goto S
	}
T:
	bV = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18310926899920143615 <= uint64(bV-67908586878892801) {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[30])) = 61
	ac = 0
W:
	f = ac
	D = aO
	aQ = base.B2i32(ac == 0)
	c = i
	goto s
S:
	ci = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(ci)
	goto T
U:
	aP = 0
	m.StepsLeft = b - 1
	Fn7193(m, i+32, i+36, aP, i+40)
	a = m.M
	b = m.StepsLeft
	e3 = int64(*(*int32)(unsafe.Add(a, uint32(i)+36)))
	m.StepsLeft = b - 1
	cj = Fn7192(m, bV+e3, i)
	a = m.M
	b = m.StepsLeft
	if aP <= cj {
		ac = i
		goto W
	}
	goto V
t:
	if aQ != 0 {
		aK = D
		goto f
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e9
	m.StepsLeft = b - 1
	fa = Fn7195(m, c+48)
	a = m.M
	b = m.StepsLeft
	fb = int64(*(*int32)(unsafe.Add(a, uint32(c)+84)))
	fc = int64(*(*int32)(unsafe.Add(a, uint32(f+36))))
	fd = *(*int64)(unsafe.Add(a, uint32(B)))
	if fa+fb != fc+fd {
		aK = D
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	E = base.B2i32(aR == 0)
	d = aR
	goto u
v:
	if E != 0 {
		bF = E
		bG = C
		aF = f
		goto M
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = aS
	F = base.B2i32(aS == 0)
	ae = d
	goto w
x:
	if F == 0 {
		goto X
	}
	e = ae
Y:
	if e&3 == 0 {
		o = e
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cp == 0 {
		goto Z
	}
	H = e + 1
	if H&3 == 0 {
		o = H
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cq == 0 {
		s = H
		goto c
	}
	I = e + 2
	if I&3 == 0 {
		o = I
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cr == 0 {
		s = I
		goto c
	}
	aW = 3
	J = e + aW
	if J&aW == 0 {
		o = J
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cs == 0 {
		s = J
		goto c
	}
	ah = e + 4
	if ah&3 != 0 {
		s = ah
		goto c
	}
	o = ah
b:
	aX = o - 5
	aY = o - 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	a0 = aX + aZ
	ai = aY + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = ai
		goto aa
	}
	a3 = a0
	aj = ai
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ct != 0 {
		a3 = a5
		aj = aj + a4
		goto ab
	}
	s = a5
c:
	a6 = s - e
ac:
	a7 = e - d
	t = a6 + a7
	K = a7
	ak = e
	goto y
X:
	af = ad
	aT = F
	G = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = base.B2i32(base.I32_extend8_s(af) < 0)
	if base.I32_extend8_s(af) < 0 {
		bf = co
		bg = aT
		p = G
		goto C
	}
	aU = 1
	ag = G + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G+d+aU))))
	if aV != 0 {
		af = aV
		aT = ag
		G = ag
		goto ad
	}
	e = ag + d
	goto Y
Z:
	a6 = 0
	goto ac
z:
	al = 0
	cv = m.G1
	if cv == 2 {
		goto ae
	}
	N = d
	am = t
	a9 = al
	ba = al
af:
	cE = m.G1
	if cE == 2 {
		goto ag
	}
	bb = al
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	an = a9
	ao = ba
aj:
	cO = m.G1
	bc = 0
	if base.B2i32(cO == bc)|base.B2i32(bb == bc) != 0 {
		goto ak
	}
	bd = N
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		x = t
		y = K
		z = ak
		A = 0
		goto a
	}
	ap = be
	goto A
ae:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cA
	am = cB
	a9 = cD
	ba = cC
	goto af
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = an
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	be = 0
	goto g
ag:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bb = cK
	goto ah
ai:
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	an = cN
	ao = cM
	goto aj
ak:
	m.StepsLeft = b - 1
	cP = Fn5236(m, an, N, am, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto an
	}
	bd = cP
	goto al
am:
	be = bd
	goto g
D:
	j = p + d
	if j&3 == 0 {
		q = j
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c4 == 0 {
		goto ao
	}
	P = j + 1
	if P&3 == 0 {
		q = P
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c5 == 0 {
		u = P
		goto e
	}
	Q = j + 2
	if Q&3 == 0 {
		q = Q
		goto d
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c6 == 0 {
		u = Q
		goto e
	}
	bh = 3
	R = j + bh
	if R&bh == 0 {
		q = R
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c7 == 0 {
		u = R
		goto e
	}
	aq = j + 4
	if aq&3 != 0 {
		u = aq
		goto e
	}
	q = aq
d:
	bi = q - 5
	bj = q - 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 4
	bl = bi + bk
	ar = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = ar
		goto ap
	}
	bo = bl
	as = ar
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	bq = bo + bp
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if c8 != 0 {
		bo = bq
		as = as + bp
		goto aq
	}
	u = bq
e:
	at = u - j
ar:
	au = at
	v = p + at
	goto E
ao:
	at = 0
	goto ar
F:
	av = 0
	da = m.G1
	if da == 2 {
		goto as
	}
	aw = av
	bs = av
at:
	dh = m.G1
	if dh != 0 {
		goto au
	}
	S = 0
av:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aw
	}
	bt = av
ax:
	if base.B2i32(di == 0)|base.B2i32(bt == 0) != 0 {
		goto ay
	}
	ax = aw
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = 1
	dE = m.G1
	if dE == bx {
		x = au
		y = v
		z = p
		A = bx
		goto a
	}
	T = bw
	goto G
aB:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = S
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bw = 0
	goto h
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	dg = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aw = df
	bs = dg
	goto at
au:
	S = bs
	goto av
aw:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bt = dp
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn1987(m)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	ax = dq
	goto az
aA:
	if ax < 0 {
		ay = S
		goto i
	}
	bu = ax & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	if dt <= bu {
		ay = S
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu*12)+uint32(_consts[37])))
	ay = du
i:
	bw = ay
	goto h
H:
	by = 0
	dG = m.G1
	if dG == 2 {
		goto aC
	}
	V = d
	az = v
	aA = T
	bz = by
aD:
	dP = m.G1
	if dP == 2 {
		goto aE
	}
	bA = by
aF:
	dW = m.G1
	if dW == 0 {
		goto aG
	}
	aB = bz
aH:
	dY = m.G1
	bB = 0
	if base.B2i32(dY == bB)|base.B2i32(bA == bB) != 0 {
		goto aI
	}
	bC = V
aJ:
	d1 = m.G1
	if d1 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eb = m.G1
	if eb == 1 {
		x = T
		y = v
		z = p
		A = 2
		goto a
	}
	bE = bD
	goto I
aC:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dL
	az = dM
	aA = dN
	bz = dO
	goto aD
aL:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	bD = 0
	goto j
aE:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bA = dV
	goto aF
aG:
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dX
	goto aH
aI:
	m.StepsLeft = b - 1
	dZ = Fn5236(m, aB, V, az, aA)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aL
	}
	bC = dZ
	goto aJ
aK:
	bD = bC
	goto j
J:
	m.StepsLeft = b - 1
	ed = Fn5217(m, X)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		x = aC
		y = aD
		z = X
		A = 3
		goto a
	}
	aE = ed
	goto K
N:
	bH = 0
	eh = m.G1
	if eh == 2 {
		goto aM
	}
	Y = 16925469
	w = 26
	bI = bH
aN:
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	aH = bH
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	h = bI
aR:
	ey = m.G1
	if ey == 0 {
		goto aS
	}
	aI = Y
aT:
	ez = m.G1
	bL = 0
	if base.B2i32(ez == bL)|base.B2i32(aH == bL) != 0 {
		goto aU
	}
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	Z = aI
k:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	aa = Z
aY:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aH == 1) != 0 {
		goto aZ
	}
	bO = aa
a0:
	eH = m.G1
	if eH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		x = bF
		y = bG
		z = aF
		A = 4
		goto a
	}
	bS = bR
	goto O
aM:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aG)))
	en = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Y = em
	w = en
	bI = eo
	goto aN
m:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bQ
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = h
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bR = 0
	goto l
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aH = ev
	goto aP
aQ:
	ex = m.G0
	bJ = ex - 32
	m.G0 = bJ
	h = bJ
	goto aR
aS:
	if Y != 0 {
		Z = Y
		goto k
	}
	bK = 16957783
	if w == 0 {
		Z = bK
		goto k
	}
	aI = bK
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bP = aI
		bQ = 0
		goto m
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eD
	aa = h + 12
	goto aY
aZ:
	bM = 0
	m.StepsLeft = b - 1
	eF = Fn5219(m, aa, bM, bM)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eG = m.G1
	if eG == bN {
		bP = aa
		bQ = bN
		goto m
	}
	bO = eF
	goto a0
a1:
	m.G0 = h + 32
	bR = bO
	goto l
P:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bT
	fe = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = fj
	bU = g
	goto Q
R:
	m.G0 = c + 96
	m.StepsLeft = b
	return aK
}
func Fn5946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, ah, ai, aj, ak, E, al, am, an, F, G, Q, ao, ap, aq int32
	var ar, as, at, au, R, av, aw, v, w, H, ax, S, ay, az, aA, aB int32
	var aC, e, aD, aE, aF, aG, aH, aI, aJ, k, T, c, I, x, y, J int32
	var aK, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, K, aV, aW, z int32
	var aX, U, V, aY, aZ, W, i, a0, a1, f, a2, a3, X, a4, j, a5 int32
	var Y, l, n, a6, Z, A, a7, a8, B, C, a9, ba, bb, L, bc, N int32
	var O, aa, bd, be, D, bf, bg, bh, ab, ac, ad, bi, bj, bk, o, p int32
	var q, r, s, t, u, bl, bm, bn, bo, bp, bq, g, br, bs, bt, ae int32
	var bu, af, bv, bw, bx, by, bz, bA, bB, P, bC, bD, bE int32
	d = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	F = l0
	G = l1
	Q = d
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	R = d
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	w = G
	H = Q
h:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(R == S) != 0 {
		goto i
	}
	af = w
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = al
	G = am
	Q = an
	goto d
l:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	R = au
	goto f
g:
	aw = m.G0
	v = aw - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	w = v + 12
	H = v
	goto h
i:
	ay = m.G1
	if ay == 2 {
		goto m
	}
	k = F
	T = d
	c = 1
	I = d
	x = d
	y = d
	J = w
n:
	aK = m.G1
	if aK == 2 {
		goto o
	}
	h = d
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	K = T
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	z = K
t:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(h == U) != 0 {
		goto u
	}
	W = z
v:
	i = W
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	f = I
y:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	j = k
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	l = x
	n = y
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	B = j
	C = i
E:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	L = c
G:
	bc = m.G1
	if bc == 0 {
		ae = L
		goto b
	}
	N = B
	O = C
	aa = L
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	D = aa
J:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	ab = N
	ac = O
	ad = D
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		goto l
	}
	af = ae
	goto j
m:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = aJ
	T = aE
	c = aD
	I = aF
	x = aG
	y = aH
	J = aI
	goto n
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = u
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 28
	ae = 0
	goto b
o:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = aQ
	goto p
q:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aU = Fn6142(m, aT)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(aU != 0)
	goto r
s:
	if K == 0 {
		i = 2
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, _consts[43]))
	z = aW
	goto t
u:
	V = 0
	m.StepsLeft = b - 1
	aY = Fn4359(m, z, V)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = k
		p = z
		q = c
		r = I
		s = x
		t = y
		u = V
		goto a
	}
	W = aY
	goto v
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	f = a1
	goto y
z:
	m.StepsLeft = b - 1
	a3 = Fn2338(m, k, 17928904)
	a = m.M
	b = m.StepsLeft
	X = 1
	a4 = m.G1
	if a4 == X {
		o = k
		p = i
		q = c
		r = f
		s = x
		t = y
		u = X
		goto a
	}
	j = a3
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	l = base.B2i32(Y == 10)
	n = Y
	goto C
D:
	if l != 0 {
		N = j
		O = i
		aa = c
		goto H
	}
	if i != 2 {
		goto R
	}
	Z = 0
S:
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = Z
	A = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if a7 == 0 {
		ab = j
		ac = A
		ad = c
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = a8
	C = A
	goto E
R:
	Z = i
	goto S
F:
	m.StepsLeft = b - 1
	ba = Fn6191(m, f, n, B, c, J, C, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		o = B
		p = C
		q = c
		r = f
		s = l
		t = n
		u = 2
		goto a
	}
	L = ba
	goto G
I:
	be = *(*int32)(unsafe.Add(a, _consts[20]))
	D = be
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, D, 16783868, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		o = N
		p = O
		q = D
		r = f
		s = l
		t = n
		u = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn2330(m, 16912647, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = ab
		p = ac
		q = ad
		r = f
		s = l
		t = n
		u = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = H + 16
	m.StepsLeft = b
	return af
}
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm, l, I, J, ah int32
	var ai, bn, bo, bp, bq, br, bs, bt, d, bu, bv, aj, bw, bx, c, p int32
	var K, n, by, bz, bA, ak, al, bB, am, an, L, bC, ao, bD, bE, bF int32
	var bG, bH, bI, bJ, v, bK, bL, bM, bN, bO, bP, bQ, ap, bR, aq, B int32
	var bS, ar, as, bT, bU, at, bV, bW, bX, bY, bZ, b0, au, b1, b2, b3 int32
	var b4, b5, av, b6, o, b7, aw, b8, b9, ca, cb, cc, ax, cd, ce, w int32
	var ay, cf, cg, ch, ci, cj, ck, cl, az, cm, cn, N, co, aA, cp, cq int32
	var aB, cr, cs, ct, cu, cv, cw, cx, aC, cy, cz, cA, aD, aE, cB, g int32
	var cC, aF, cD, cE, O, cF, P, cG, cH, cI, cJ, cK, Q, cL, cM, cN int32
	var R, e, aG, cO, cP, cQ, cR, cS, cT, cU, S, cV, cW, T, aH, C int32
	var cX, cY, cZ, aI, c0, c1, U, c2, D, c3, c4, aJ, c5, aK, c6, aL int32
	var aM, c7, c8, c9, da, db, dc, V, dd, de, df, aN, dg, W, dh, di int32
	var dj, f, dk, dl, dm, q, E, dn, F, do, r, dp, dq, dr, ds, dt int32
	var s, du, dv, dw, dx, dy, dz, X, aO, aP, aQ, aR, aS, dA, dB, dC int32
	var dD, dE, dF, dG, aT, dH, aU, aV, dI, dJ, x, aW, y, z, dK, dL int32
	var aX, aY, dM, dN, Y, aZ, dO, Z, aa, ab, dP, dQ, a0, dR, a1, ac int32
	var ad, dS, a2, dT, dU, dV, dW, dX, dY, dZ, d0, a3, d1, a4, d2, d3 int32
	var d4, d5, d6, d7, t, d8, d9, ea, eb, a5, ec, G, ed, ee, ef, eg int32
	var a6, eh, a7, ae, a8, ei, af, ej, ek, el, em, a9, ag, en, ba, eo int32
	var bb, bc, ep, h, i, j, k, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey int32
	_ = dT
	H = 0
	bd = m.G1
	if bd == 2 {
		goto n
	}
	l = l0
	I = l1
	J = l2
	ah = H
	ai = H
o:
	bn = m.G1
	if bn == 2 {
		goto p
	}
	d = H
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	c = I
	p = J
	K = ah
	n = ai
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	L = K
u:
	bC = m.G1
	ao = 0
	if base.B2i32(bC == ao)|base.B2i32(d == ao) != 0 {
		goto v
	}
	o = L
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	g = l
y:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	O = p
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	W = O
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
	f = g
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	q = W
	E = o
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	F = E
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	a5 = F
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	G = a5
N:
	ed = m.G1
	if ed == 0 {
		goto O
	}
P:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
d:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	ae = f
	a8 = G
S:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	af = ae
U:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
f:
	el = m.G1
	if el == 0 {
		goto W
	}
b:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
	l = bi
	I = bm
	J = bj
	ah = bk
	ai = bl
	goto o
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = k
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	m.StepsLeft = b
	return 0
p:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	d = bt
	goto q
r:
	bv = m.G0
	aj = bv - 16
	m.G0 = aj
	bw = *(*int32)(unsafe.Add(a, uint32(I+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	c = bw
	p = bx
	K = base.B2i32(base.B2i32(l&14 == 10)&base.B2i32(170 < uint32(l)) == 0)
	n = aj
	goto s
t:
	if K != 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&30 != 2 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+76)))
	ak = 0
	al = base.B2i32(bA == ak)
	if al == ak {
		goto Y
	}
	an = al
Z:
	L = an
	goto u
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+75))))
	am = bB & 1
	if am != 0 {
		goto b
	}
	an = am
	goto Z
v:
	bD = m.G1
	if bD == 2 {
		goto aa
	}
	v = l
ab:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	ap = 0
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	B = v
af:
	bS = m.G1
	ar = 0
	if base.B2i32(bS == ar)|base.B2i32(ap == ar) != 0 {
		goto ag
	}
	at = B
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G1
	if b6 == 1 {
		h = l
		i = p
		j = L
		k = 0
		goto a
	}
	o = av
	goto w
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	v = bJ
	goto ab
aj:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = as
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + au
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = B
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	av = 0
	goto g
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ap = bQ
	goto ad
ae:
	if 170 < uint32(v) {
		goto ak
	}
	aq = v
al:
	B = aq
	goto af
ak:
	aq = int32(uint32(v) >> 4)
	goto al
ag:
	as = 0
	m.StepsLeft = b - 1
	bT = Fn5573(m, B, as)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aj
	}
	at = bT
	goto ah
ai:
	av = at
	goto g
x:
	aw = 0
	b8 = m.G1
	if b8 == 2 {
		goto am
	}
	w = p
	ay = aw
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	az = aw
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	N = ay
ar:
	co = m.G1
	aA = 0
	if base.B2i32(co == aA)|base.B2i32(az == aA) != 0 {
		goto as
	}
	aB = w
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = 1
	cB = m.G1
	if cB == aE {
		h = l
		i = p
		j = o
		k = aE
		goto a
	}
	g = aD
	goto y
am:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w = cd
	ay = ce
	goto an
av:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aD = 0
	goto h
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	az = cl
	goto ap
aq:
	m.StepsLeft = b - 1
	cn = Fn4032(m, w)
	a = m.M
	b = m.StepsLeft
	N = cn
	goto ar
as:
	m.StepsLeft = b - 1
	cp = Fn5250(m, N, w)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto av
	}
	aB = cp
	goto at
au:
	aD = aB
	goto h
z:
	aF = 2
	m.StepsLeft = b - 1
	cD = Fn5258(m, g, 16906261, aF)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = g
		i = p
		j = o
		k = aF
		goto a
	}
	O = cD
	goto A
B:
	P = 0
	cG = m.G1
	if cG == 2 {
		goto aw
	}
	R = g
	e = o
	aG = P
ax:
	cO = m.G1
	if cO == 2 {
		goto ay
	}
	S = P
az:
	cV = m.G1
	if cV == 0 {
		goto aA
	}
	aH = P
	C = aG
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
aD:
	cZ = m.G1
	aI = 0
	if base.B2i32(cZ == aI)|base.B2i32(S == aI) != 0 {
		goto aE
	}
	U = e
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
aH:
	D = U
aI:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(S == 1) != 0 {
		goto aJ
	}
	aK = D
aK:
	c6 = m.G1
	if c6 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		h = g
		i = O
		j = o
		k = 3
		goto a
	}
	W = aN
	goto C
aw:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = cL
	e = cM
	aG = cN
	goto ax
j:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aM
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = C
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	aN = 0
	goto i
ay:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	S = cU
	goto az
aA:
	cW = m.G0
	T = cW - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = e
	aH = base.B2i32(e == 0)
	C = T
	goto aB
aC:
	if aH != 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY&31 == 5 {
		D = e
		goto aI
	}
k:
	goto aD
aE:
	m.StepsLeft = b - 1
	c0 = Fn4071(m, e, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aL = e
		aM = 0
		goto j
	}
	U = c0
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = U
	goto aH
aJ:
	m.StepsLeft = b - 1
	c4 = Fn5318(m, R, D)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	c5 = m.G1
	if c5 == aJ {
		aL = D
		aM = aJ
		goto j
	}
	aK = c4
	goto aK
aL:
	m.G0 = C + 16
	aN = aK
	goto i
D:
	m.StepsLeft = b - 1
	di = Fn5217(m, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		h = g
		i = W
		j = o
		k = 4
		goto a
	}
	f = di
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dl = *(*int32)(unsafe.Add(a, _consts[35]))
	dm = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = dm
	E = dl
	goto G
H:
	if E != 0 {
		a5 = E
		goto L
	}
	F = n + 8
	goto I
J:
	r = 0
	dp = m.G1
	if dp == 2 {
		goto aM
	}
	X = F
	aO = r
	aP = r
	aQ = r
	aR = r
	aS = r
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	aT = r
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	x = aO
	aW = aP
	y = aR
	z = aS
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	Z = x
	aa = aW
	ab = z
aT:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	ac = aa
	ad = aQ
aV:
	dS = m.G1
	a2 = 0
	if base.B2i32(dS == a2)|base.B2i32(aT == a2) != 0 {
		goto aW
	}
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
l:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
c:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
m:
	eb = m.G1
	if eb == 1 {
		h = f
		i = q
		j = F
		k = 5
		goto a
	}
	goto K
aM:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+20))
	X = du
	aO = dv
	aP = dw
	aQ = dz
	aR = dx
	aS = dy
	goto aN
a1:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ad
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 24
	goto m
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aT = dG
	goto aP
aQ:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	aV = aU + 32
	dI = *(*int32)(unsafe.Add(a, uint32(aV)))
	dJ = *(*int32)(unsafe.Add(a, _consts[35]))
	x = dJ
	aW = aV
	y = aU
	z = dI
	goto aR
aS:
	if x == 0 {
		goto a2
	}
	if x != z {
		Y = x
		goto e
	}
	goto c
e:
	aZ = y + 45
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	Z = Y
	aa = base.B2i32(dO != 1)
	ab = aZ
	goto aT
a3:
	aY = aX + 12
	dM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if z == dM {
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aY)))
	Y = dN
	goto e
a2:
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(dL+28)))
	if aX != 0 {
		goto a3
	}
	if z != 0 {
		Y = 0
		goto e
	}
	goto c
aU:
	if aa != 0 {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = dQ + 28
	dR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dR+24)))
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39]))) = 0
	ac = a1 + 88
	ad = a0
	goto aV
aW:
	m.StepsLeft = b - 1
	dT = Fn7107(m, ac)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto a1
	}
	goto aX
aY:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+24)))
	m.StepsLeft = b - 1
	Fn5658(m, dX+80)
	a = m.M
	b = m.StepsLeft
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dY != 0 {
		goto a4
	}
	goto l
aZ:
	*(*int32)(unsafe.Add(a, uint32(y+32))) = Z
	goto c
a0:
	a3 = y + 36
	d1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	goto m
M:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = f
	G = base.B2i32(f == 0)
	goto N
O:
	if G != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2721(m, c, f)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = f
		i = q
		j = G
		k = 6
		goto a
	}
	goto d
R:
	a6 = c + 75
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = eh | 1
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	ae = base.B2i32(q == 0)
	a8 = a7
	goto S
T:
	if ae != 0 {
		goto f
	}
	af = n + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn5615(m, q, 3668, af)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		h = af
		i = q
		j = a8
		k = 7
		goto a
	}
	goto f
W:
	em = *(*int32)(unsafe.Add(a, _consts[35]))
	if em == 0 {
		goto a5
	}
a6:
	bb = c + 75
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc&1 != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 0
	goto b
a5:
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = a9 + 36
	en = *(*int32)(unsafe.Add(a, uint32(ag)))
	ba = en - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ba
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eo == 0 {
		goto a7
	}
a8:
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(a9+32))) = 0
	goto a8
X:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
}
func Fn6124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cf, cg, ch, ci, cj, r, ck, cl, cm, cn, co, c, as, bl, at int32
	var bm, cp, cq, cr, cs, ct, cu, cv, d, cw, bn, E, F, au, s, cx int32
	var bo, cy, cz, f, cA, cB, G, H, cC, av, cD, bp, t, I, J, K int32
	var aw, ax, cE, bq, cF, cG, u, L, cH, N, cI, cJ, cK, cL, cM, O int32
	var cN, cO, cP, cQ, ay, br, az, aA, cR, cS, cT, cU, cV, cW, cX, P int32
	var cY, cZ, Q, R, q, c0, bs, c1, c2, S, c3, bt, c4, T, U, c5 int32
	var c6, bu, c7, V, c8, c9, da, bv, db, bw, aB, aC, aD, aE, dc, dd int32
	var de, df, dg, dh, W, di, dj, dk, bx, dl, X, dm, by, aF, v, Y int32
	var dn, bz, do, dp, dq, dr, ds, aG, dt, du, dv, Z, w, bA, dw, dx int32
	var dy, dz, dA, dB, dC, aH, dD, dE, bB, l, dF, bC, aI, dG, bD, dH int32
	var dI, aa, dJ, dK, ab, dL, bE, dM, bF, dN, bG, dO, bH, bI, dP, dQ int32
	var dR, dS, dT, dU, aJ, dV, dW, dX, bJ, dY, ac, dZ, d0, d1, d2, d3 int32
	var d4, aK, d5, d6, d7, ad, aL, aM, d8, d9, ea, eb, ec, ed, ee, aN int32
	var ef, bK, eg, eh, aO, ei, bL, ej, ek, bM, bN, el, em, en, eo, ep int32
	var eq, aP, er, es, et, eu, ev, n, x, aQ, ew, o, ex, bO, aR, ey int32
	var y, ez, eA, eB, eC, eD, z, eE, eF, eG, eH, eI, e, bP, bQ, aS int32
	var aT, eJ, eK, eL, eM, eN, eO, eP, ae, eQ, bR, af, ag, eR, bS, eS int32
	var bT, eT, eU, k, eV, ah, aU, ai, aj, eW, bU, bV, ak, al, eX, bW int32
	var eY, eZ, bX, e0, bY, aV, e1, e2, bZ, e3, b0, b1, aW, aX, e4, e5 int32
	var e6, e7, b2, p, e8, aY, aZ, a0, a1, a2, e9, fa, fb, fc, fd, fe int32
	var A, ff, fg, fh, fi, am, fj, fk, fl, B, fm, fn, fo, fp, an, fq int32
	var b3, b4, a3, a4, fr, fs, ao, ft, fu, fv, fw, fx, fy, a5, fz, fA int32
	var fB, ap, a6, a7, fC, fD, fE, fF, fG, fH, fI, a8, fJ, b5, fK, fL int32
	var a9, fM, b6, fN, fO, b7, b8, fP, fQ, fR, fS, fT, fU, ba, fV, fW int32
	var fX, fY, fZ, b9, bb, ca, f0, aq, bc, bd, f1, f2, f3, be, f4, f5 int32
	var f6, f7, f8, f9, bf, ga, gb, gc, ar, bg, bh, gd, ge, gf, gg, gh int32
	var gi, gj, bi, gk, cb, gl, gm, bj, gn, cc, gp, gq, cd, ce, gr, gs int32
	var gt, gu, gv, gw, bk, gx, gy, gz, gA, gB, g, h, i, j, gC, gD int32
	var gE, gF, gG, gH, C, gI, gJ, gK int32
	D = 0
	cf = m.G1
	if cf == 2 {
		goto o
	}
	c = l0
	as = l1
	bl = D
	at = D
	bm = D
p:
	cp = m.G1
	if cp == 2 {
		goto q
	}
	d = D
r:
	cw = m.G1
	if cw == 0 {
		goto s
	}
	F = as
	au = bl
	s = bm
t:
	cx = m.G1
	bo = 0
	if base.B2i32(cx == bo)|base.B2i32(d == bo) != 0 {
		goto u
	}
	f = F
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	G = au
	H = at
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	aw = G
	ax = H
z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	u = aw
	L = ax
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	X = f
F:
	dm = m.G1
	if X != 0 {
		goto G
	}
	by = 1
H:
	if by == 0 {
		b4 = X
		a3 = u
		a4 = L
		goto I
	}
	aF = X
	v = u
	Y = L
J:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	ac = aF
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	n = ac
	x = v
	aQ = Y
P:
	ew = m.G1
	if ew != 0 {
		goto Q
	}
	o = base.B2i32(aQ != 5)
R:
	ex = m.G1
	if ex == 0 {
		goto S
	}
	aR = x
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
V:
	am = aR
f:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	B = am
X:
	fm = m.G1
	if base.B2i32(fm == 0)&base.B2i32(B != 10) != 0 {
		b9 = n
		bb = B
		ca = o
		goto Y
	}
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	an = B
aa:
	fq = m.G1
	if an != 0 {
		goto ab
	}
	b3 = 1
ac:
	if b3 == 0 {
		aq = n
		bc = an
		bd = o
		goto ad
	}
	b4 = n
	a3 = an
	a4 = o
I:
	fr = m.G1
	if fr == 0 {
		goto ae
	}
	ao = b4
af:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
ah:
	fZ = m.G1
	if fZ == 0 {
		goto ai
	}
	b9 = ao
	bb = a3
	ca = a4
Y:
	f0 = m.G1
	if f0 == 0 {
		goto aj
	}
	aq = b9
	bc = bb
	bd = ca
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
	be = aq
al:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
an:
	gB = m.G1
	if gB == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	co = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ck
	as = co
	bl = cl
	at = cm
	bm = cn
	goto p
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = j
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = s
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 20
	m.StepsLeft = b
	return 0
q:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	d = cv
	goto r
s:
	bn = m.G0
	E = bn - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = as
	F = E + 12
	au = bn
	s = E
	goto t
u:
	m.StepsLeft = b - 1
	cy = Fn5599(m, F)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = F
		h = au
		i = at
		j = 0
		goto a
	}
	f = cy
	goto v
w:
	cB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = cB
	H = base.B2i32(f == 0)
	goto x
y:
	if H != 0 {
		u = G
		L = H
		goto D
	}
	av = base.B2i32(base.B2i32(f&14 == 12)&base.B2i32(170 < uint32(f)) == 0)
	if base.B2i32(f&14 == 12)&base.B2i32(170 < uint32(f)) == 0 {
		aF = f
		v = G
		Y = av
		goto J
	}
	cD = base.B2i32(c == 0)
	if c == 0 {
		J = cD
		K = av
		goto c
	}
	bp = c & 3
	if bp != 0 {
		J = bp
		K = av
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	I = t & 31
	if I == 27 {
		J = t
		K = I
		goto c
	}
	if t&2048 == 0 {
		n = f
		x = t
		aQ = I
		goto P
	}
	J = t
	K = I
c:
	aw = J
	ax = K
	goto z
A:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cF = m.G1
	if cF == bq {
		g = f
		h = aw
		i = ax
		j = bq
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	N = 0
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	ay = u
	br = N
	az = N
	aA = N
aq:
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	P = N
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	R = ay
	q = br
au:
	c0 = m.G1
	bs = 0
	if base.B2i32(c0 == bs)|base.B2i32(P == bs) != 0 {
		goto av
	}
	S = az
aw:
	c3 = m.G1
	if c3 == 0 {
		goto ax
	}
	T = R
	U = aA
ay:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto az
	}
	V = T
aA:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto aB
	}
	bv = V
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		g = f
		h = u
		i = L
		j = 2
		goto a
	}
	X = bx
	goto F
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ay = cN
	br = cO
	az = cQ
	aA = cP
	goto aq
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aE
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aC
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bx = 0
	goto g
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	P = cX
	goto as
at:
	cZ = m.G0
	Q = cZ - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	R = Q + 12
	q = Q
	goto au
av:
	m.StepsLeft = b - 1
	c1 = Fn5294(m, R)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aB = R
		aC = az
		aD = aA
		aE = 0
		goto d
	}
	S = c1
	goto aw
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	T = bt
	U = c4
	goto ay
az:
	m.StepsLeft = b - 1
	c6 = Fn1946(m, T)
	a = m.M
	b = m.StepsLeft
	bu = 1
	c7 = m.G1
	if c7 == bu {
		aB = T
		aC = S
		aD = U
		aE = bu
		goto d
	}
	V = c6
	goto aA
aB:
	m.StepsLeft = b - 1
	c9 = Fn5580(m, S, U, V, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aB = V
		aC = S
		aD = U
		aE = 2
		goto d
	}
	bv = c9
	goto aC
aD:
	bw = 12
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + bw
	m.G0 = q + 16
	bx = base.B2i32(bv == bw)
	goto g
G:
	by = dm
	goto H
K:
	bz = 0
	do = m.G1
	if do == 2 {
		goto aE
	}
	Z = 16807825
	w = 30
	bA = bz
aF:
	dw = m.G1
	if dw == 2 {
		goto aG
	}
	aH = bz
aH:
	dD = m.G1
	if dD == 0 {
		goto aI
	}
	l = bA
aJ:
	dF = m.G1
	if dF == 0 {
		goto aK
	}
	aI = Z
aL:
	dG = m.G1
	bD = 0
	if base.B2i32(dG == bD)|base.B2i32(aH == bD) != 0 {
		goto aM
	}
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	aa = aI
h:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	ab = aa
aQ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
	bG = ab
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		g = aF
		h = v
		i = Y
		j = 3
		goto a
	}
	ac = bJ
	goto L
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aG)))
	du = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Z = dt
	w = du
	bA = dv
	goto aF
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bI
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	bJ = 0
	goto i
aG:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aH = dC
	goto aH
aI:
	dE = m.G0
	bB = dE - 32
	m.G0 = bB
	l = bB
	goto aJ
aK:
	if Z != 0 {
		aa = Z
		goto h
	}
	bC = 16957783
	if w == 0 {
		aa = bC
		goto h
	}
	aI = bC
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bH = aI
		bI = 0
		goto j
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dK
	ab = l + 12
	goto aQ
aR:
	bE = 0
	m.StepsLeft = b - 1
	dM = Fn5219(m, ab, bE, bE)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dN = m.G1
	if dN == bF {
		bH = ab
		bI = bF
		goto j
	}
	bG = dM
	goto aS
aT:
	m.G0 = l + 32
	bJ = bG
	goto i
M:
	d0 = m.G1
	if d0 == 2 {
		goto aU
	}
	ad = ac
	aL = c
	aM = v
aV:
	d8 = m.G1
	if d8 == 2 {
		goto aW
	}
	aN = 0
aX:
	ef = m.G1
	bK = 0
	if base.B2i32(ef == bK)|base.B2i32(aN == bK) != 0 {
		goto aY
	}
	aO = ad
aZ:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aN == 1) != 0 {
		goto a0
	}
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
a3:
	eu = m.G1
	if eu == 1 {
		g = ac
		h = v
		i = Y
		j = 4
		goto a
	}
	goto N
aU:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ad = d5
	aL = d6
	aM = d7
	goto aV
k:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bN
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aM
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto a3
aW:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aN = ee
	goto aX
aY:
	m.StepsLeft = b - 1
	eg = Fn2348(m, ad, aL, aM)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bM = ad
		bN = 0
		goto k
	}
	aO = eg
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2434(m, aO)
	a = m.M
	b = m.StepsLeft
	bL = 1
	ej = m.G1
	if ej == bL {
		bM = aO
		bN = bL
		goto k
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	o = aQ
	goto R
S:
	if o != 0 {
		am = x
		goto f
	}
	bO = base.B2i32(x&49152 == 0)
	if x&49152 == 0 {
		am = bO
		goto f
	}
	aR = bO
	goto T
U:
	y = 0
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	e = c
	bP = y
	bQ = y
	aS = y
	aT = y
a5:
	eJ = m.G1
	if eJ == 2 {
		goto a6
	}
	ae = y
a7:
	eQ = m.G1
	if eQ == 0 {
		goto a8
	}
	af = bP
	ag = bQ
a9:
	eR = m.G1
	if ag != 0 {
		goto ba
	}
	bS = 1
bb:
	if bS == 0 {
		p = af
		goto b
	}
	eS = m.G1
	bT = 0
	if base.B2i32(eS == bT)|base.B2i32(ae == bT) != 0 {
		goto bc
	}
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	ah = af
	aU = ag
	ai = aS
	aj = aT
bf:
	eW = m.G1
	if eW == 0 {
		goto bg
	}
	ak = ah
	al = aU
bh:
	eX = m.G1
	if al != 0 {
		goto bi
	}
	bW = 1
bj:
	if bW != 0 {
		goto bk
	}
	aV = ak
bl:
	e1 = m.G1
	if e1 == 0 {
		goto bm
	}
	b0 = aV
	b1 = al
bn:
	aW = b0
	aX = b1
bo:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(ae == 2) != 0 {
		goto bp
	}
bq:
	e6 = m.G1
	if e6 == 0 {
		goto br
	}
	b2 = aW
bs:
	p = b2
b:
	e8 = m.G1
	if e8 == 0 {
		goto bt
	}
l:
	fi = m.G1
	if fi == 1 {
		g = n
		h = aR
		i = o
		j = 5
		goto a
	}
	goto V
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 20
	eD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	eF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = eE
	bP = eI
	bQ = eF
	aS = eH
	aT = eG
	goto a5
e:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = a2
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
	goto l
a6:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	ae = eP
	goto a7
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bR
	ag = base.B2i32(bR&1074321408 == 0)
	goto a9
ba:
	bS = eR
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aY = af
		aZ = ag
		a0 = aS
		a1 = aT
		a2 = 0
		goto e
	}
	goto bd
be:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&8192 == 0 {
		p = k
		goto b
	}
	if k&1073745920 == 0 {
		p = k
		goto b
	}
	if e == 0 {
		p = k
		goto b
	}
	if e&3 != 0 {
		p = k
		goto b
	}
	if k&31 == 27 {
		p = k
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = k
	aU = 1
	ai = base.B2i32(uint32(k&532676608) < 12582912)
	aj = eV
	goto bf
bg:
	if ai != 0 {
		aW = ah
		aX = aU
		goto bo
	}
	bU = 127
	bV = int32(uint32(ah)>>22) & bU
	ak = bV
	al = base.B2i32(bV != bU)
	goto bh
bi:
	bW = eX
	goto bj
bk:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ae == 1) != 0 {
		goto bu
	}
	bY = ak
bv:
	aV = bY
	goto bl
bu:
	m.StepsLeft = b - 1
	eZ = Fn1944(m, e)
	a = m.M
	b = m.StepsLeft
	bX = 1
	e0 = m.G1
	if e0 == bX {
		aY = ak
		aZ = al
		a0 = ai
		a1 = aj
		a2 = bX
		goto e
	}
	bY = eZ
	goto bv
bm:
	m.StepsLeft = b - 1
	e2 = Fn1951(m, aV)
	a = m.M
	b = m.StepsLeft
	bZ = e2 + 12
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ
	b1 = e3
	goto bn
bp:
	m.StepsLeft = b - 1
	Fn5213(m, e, aj, 0, aX)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		aY = aW
		aZ = aX
		a0 = ai
		a1 = aj
		a2 = 2
		goto e
	}
	goto bq
br:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = e7
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(e))) = p & -3145729
	goto l
W:
	m.StepsLeft = b - 1
	fk = Fn6056(m, c, n, 10)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = n
		h = am
		i = o
		j = 6
		goto a
	}
	B = fk
	goto X
Z:
	m.StepsLeft = b - 1
	fo = Fn6121(m, c, n)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		g = n
		h = B
		i = o
		j = 7
		goto a
	}
	an = fo
	goto aa
ab:
	b3 = fq
	goto ac
ae:
	fs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = fs
	goto af
ag:
	fu = m.G1
	if fu == 2 {
		goto bw
	}
	ap = 16807579
	a6 = c
	a7 = ao
bx:
	fC = m.G1
	if fC == 2 {
		goto by
	}
	a8 = 0
bz:
	fJ = m.G1
	b5 = 0
	if base.B2i32(fJ == b5)|base.B2i32(a8 == b5) != 0 {
		goto bA
	}
	a9 = ap
bB:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(a8 == 1) != 0 {
		goto bC
	}
bD:
	fO = m.G1
	if fO == 0 {
		goto bE
	}
bF:
	fY = m.G1
	if fY == 1 {
		g = ao
		h = a3
		i = a4
		j = 8
		goto a
	}
	goto ah
bw:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	fA = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ap = fz
	a6 = fA
	a7 = fB
	goto bx
m:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b8
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	goto bF
by:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	a8 = fI
	goto bz
bA:
	m.StepsLeft = b - 1
	fK = Fn5227(m, ap)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		b7 = ap
		b8 = 0
		goto m
	}
	a9 = fK
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2433(m, a9, a6, a7)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fN = m.G1
	if fN == b6 {
		b7 = a9
		b8 = b6
		goto m
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.G0 = s + 16
	m.StepsLeft = b
	return bb
ak:
	m.StepsLeft = b - 1
	f2 = Fn5587(m, aq)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		g = aq
		h = bc
		i = bd
		j = 9
		goto a
	}
	be = f2
	goto al
am:
	f5 = m.G1
	if f5 == 2 {
		goto bG
	}
	ar = 16807505
	bg = c
	bh = be
bH:
	gd = m.G1
	if gd == 2 {
		goto bI
	}
	bi = 0
bJ:
	gk = m.G1
	cb = 0
	if base.B2i32(gk == cb)|base.B2i32(bi == cb) != 0 {
		goto bK
	}
	bj = ar
bL:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bi == 1) != 0 {
		goto bM
	}
bN:
	gq = m.G1
	if gq == 0 {
		goto bO
	}
bP:
	gA = m.G1
	if gA == 1 {
		g = be
		h = bc
		i = bd
		j = 10
		goto a
	}
	goto an
bG:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	gb = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ar = ga
	bg = gb
	bh = gc
	goto bH
n:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ce
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cd
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto bP
bI:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bi = gj
	goto bJ
bK:
	m.StepsLeft = b - 1
	gl = Fn5227(m, ar)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cd = ar
		ce = 0
		goto n
	}
	bj = gl
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2433(m, bj, bg, bh)
	a = m.M
	b = m.StepsLeft
	cc = 1
	gp = m.G1
	if gp == cc {
		cd = bj
		ce = cc
		goto n
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, l, n, w int32
	var x, y, z, aF, aG, aH, aI, aJ, aK, aL, A, aM, R, aN, aO, aP int32
	var aQ, aR, B, aS, aT, aU, C, d, o, aV, aW, aX, aY, aZ, a0, a1 int32
	var j, a2, S, D, a3, a4, a5, a6, a7, E, a8, a9, ba, F, G, T int32
	var bb, bc, bd, be, bf, bg, bh, U, bi, bj, p, H, bk, V, bl, bm int32
	var W, bn, bo, bp, bq, br, bs, bt, I, bu, bv, bw, X, bx, c, by int32
	var J, bz, bA, g, bB, q, bC, bD, bE, bF, bG, bH, bI, r, s, t int32
	var bJ, bK, bL, bM, bN, bO, K, bP, bQ, bR, L, bS, u, bT, bU, Y int32
	var N, Z, aa, ab, f, k, v, O, ac, ad, bV, ae, bW, bX, bY, bZ int32
	var b0, b1, b2, af, b3, b4, b5, b6, b7, b8, b9, ag, ca, cb, P, cc int32
	var ah, ai, cd, ce, cf, cg, ch, ci, cj, aj, ck, cl, cm, cn, co, ak int32
	var cp, cq, cr, al, Q, cs, am, an, ao, ap, aq, ar, as, ct, cu, cv int32
	var cw, cx, cy, i, cz, cA, cB int32
	var at int64
	e = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	l = l0
	n = l1
	w = e
	x = e
	y = e
	z = e
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	A = e
h:
	aM = m.G1
	R = 0
	if base.B2i32(aM == R)|base.B2i32(A == R) != 0 {
		goto i
	}
	u = x
j:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto k
	}
	Y = l + 8
	N = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 28
	aa = N - Z
	ab = *(*int32)(unsafe.Add(a, uint32(N+4)))
	f = N
	k = ab
	v = aa
	O = Y
	ac = base.B2i32(uint32(ab+Z) < uint32(aa))
l:
	if ac != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
p:
	cr = m.G1
	if cr == 0 {
		goto q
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
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = az
	n = aE
	w = aA
	x = aB
	y = aC
	z = aD
	goto f
c:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = as
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ar
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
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
	A = aL
	goto h
i:
	aN = m.G1
	if aN == 2 {
		goto r
	}
	C = e
	d = n
	o = e
s:
	aV = m.G1
	if aV == 2 {
		goto t
	}
	j = e
u:
	a2 = m.G1
	S = 0
	if base.B2i32(a2 == S)|base.B2i32(j == S) != 0 {
		goto v
	}
	c = C
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	g = o
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	bI = m.G1
	if bI == 0 {
		L = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bS = m.G1
	if bS == 1 {
		an = l
		ao = n
		ap = w
		aq = x
		ar = z
		as = 0
		goto c
	}
	u = L
	goto j
r:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = aU
	d = aS
	o = aT
	goto s
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = t
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = s
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	L = 0
	goto b
t:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = a1
	goto u
v:
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	F = 7
	G = D
	T = D
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	U = D
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	p = F
	H = T
M:
	bk = m.G1
	V = 0
	if base.B2i32(bk == V)|base.B2i32(U == V) != 0 {
		goto N
	}
	W = p
O:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		r = C
		s = o
		t = 0
		goto a
	}
	c = X
	goto w
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = a8
	G = a9
	T = ba
	goto I
Q:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	X = 0
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	U = bh
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	p = F<<12 | 26
	H = bj
	goto M
N:
	m.StepsLeft = b - 1
	bl = Fn2662(m, H, G, p, 20)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto Q
	}
	W = bl
	goto O
P:
	X = W
	goto d
x:
	J = 1
	m.StepsLeft = b - 1
	bz = Fn2663(m, J, 196)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == J {
		r = c
		s = o
		t = J
		goto a
	}
	g = bz
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = d
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	if base.B2i32(d&3 == q)&base.B2i32(d != q) != q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = d
	L = c
	goto b
B:
	m.StepsLeft = b - 1
	Fn2721(m, c, d)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = c
		s = g
		t = 2
		goto a
	}
	goto C
D:
	bF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(bF+60))) = d
	goto E
F:
	m.StepsLeft = b - 1
	Fn2721(m, c, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = c
		s = g
		t = 3
		goto a
	}
	goto G
k:
	f = l
	k = n
	v = w
	O = z
	ac = y
	goto l
m:
	ad = bT
	goto n
o:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	goto p
R:
	ae = 0
	bW = m.G1
	if bW == 2 {
		goto U
	}
	af = ae
V:
	b3 = m.G1
	if b3 == 2 {
		goto W
	}
	ag = ae
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	P = af
Z:
	cc = m.G1
	ah = 0
	if base.B2i32(cc == ah)|base.B2i32(ag == ah) != 0 {
		goto aa
	}
ab:
	ce = m.G1
	if ce == 0 {
		goto ac
	}
ad:
	ak = 1
	cp = m.G1
	if cp == ak {
		an = f
		ao = k
		ap = v
		aq = u
		ar = O
		as = ak
		goto c
	}
	goto S
U:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	af = b2
	goto V
ae:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aj
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = P
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aj
	goto ad
W:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ag = b9
	goto X
Y:
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cb
	goto Z
aa:
	ai = 1
	m.StepsLeft = b - 1
	Fn6145(m, P, ai)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == ai {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	al = 8
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f-al))) = at
	Q = 12
	cs = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	am = k + al
	*(*int32)(unsafe.Add(a, uint32(am))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(k))) = at
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-Q))) = am
	*(*int32)(unsafe.Add(a, uint32(f-20))) = u
	*(*int32)(unsafe.Add(a, uint32(f-24))) = k + Q
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(f-16))) = cs
	m.StepsLeft = b
	return u
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aE, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, c, A int32
	var d, X, Y, j, B, aQ, aR, aS, aT, aU, aV, aW, k, aX, aY, aZ int32
	var C, f, a0, Z, a1, D, aa, I, o, a2, ab, a3, a4, l, a5, E int32
	var a6, J, K, a7, ac, a8, L, a9, ba, ad, F, ae, bb, af, ag, N int32
	var O, P, bc, ah, bd, ai, aj, ak, al, am, be, Q, an, ao, ap, aq int32
	var ar, as, at, bf, au, p, q, r, s, bg, av, bh, bi, bj, bk, bl int32
	var R, bm, bn, bo, S, T, aw, bp, bq, br, bs, bt, bu, bv, ax, bw int32
	var bx, G, U, by, ay, bz, bA, az, bB, bC, bD, bE, bF, bG, bH, V int32
	var bI, bJ, bK, aA, bL, e, bM, bN, bO, H, bP, aB, bQ, aC, bR, bS int32
	var h, bT, bU, W, bV, bW, aD, bX, bY, bZ, t, u, v, w, x, y int32
	var z, b0, b1, b2, b3, b4, b5, i, b6, b7, b8 int32
	_ = bU
	n = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	c = l0
	A = l1
	d = l2
	X = n
	Y = n
	j = n
	B = n
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	k = n
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	C = X
	f = Y
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	I = C
	o = B
l:
	a2 = m.G1
	ab = 0
	if base.B2i32(a2 == ab)|base.B2i32(k == ab) != 0 {
		goto m
	}
	l = j
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	E = I
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	K = E
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	L = K
b:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	ad = L
	F = l
	ae = o
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	N = ad
	O = F
	P = ae
c:
	bc = m.G1
	if bc != 0 {
		goto x
	}
	ah = c + 16
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ah
	aj = bd
y:
	ak = ai
	al = O
	am = aj
z:
	be = m.G1
	if be != 0 {
		goto A
	}
	Q = f + 4
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = (an+1)&268435455 | an&-268435456
	ao = Q
	ap = 0
B:
	aq = f
	ar = ao
	as = am
	at = ap
C:
	bf = m.G1
	if bf != 0 {
		goto D
	}
	au = 0
E:
	p = at
	q = aq
	r = au
	s = as
F:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	e = d
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	H = c
J:
	bP = m.G1
	if H != 0 {
		goto K
	}
	aB = 1
L:
	if aB != 0 {
		goto M
	}
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aJ
	A = aP
	d = aK
	X = aL
	Y = aM
	j = aN
	B = aO
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = z
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 28
	m.StepsLeft = b
	return 0
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto h
i:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = aZ
	f = aY
	goto j
k:
	if C != 0 {
		ad = C
		F = j
		ae = B
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a1 = base.B2i32(Z&15 != 11)
	if Z&15 != 11 {
		N = a1
		O = j
		P = B
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aa = base.B2i32(D == 0)
	if D == 0 {
		N = aa
		O = j
		P = D
		goto c
	}
	I = aa
	o = D
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn6212(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		t = c
		u = d
		v = I
		w = f
		x = j
		y = o
		z = 0
		goto a
	}
	l = a3
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = d
	E = base.B2i32(d == 0)
	goto p
q:
	if E != 0 {
		L = E
		goto b
	}
	J = d & 3
	if J != 0 {
		L = J
		goto b
	}
	K = J
	goto r
s:
	m.StepsLeft = b - 1
	Fn2721(m, l, d)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		t = c
		u = d
		v = K
		w = f
		x = l
		y = o
		z = ac
		goto a
	}
	goto t
u:
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	p = 1
	q = 0
	r = l
	s = ba
	goto F
w:
	af = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if f != 0 {
		ak = af
		al = F
		am = ag
		goto z
	}
	aq = 0
	ar = F
	as = ag
	at = 1
	goto C
x:
	ai = N
	aj = P
	goto y
A:
	ao = al
	ap = ak
	goto B
D:
	au = ar
	goto E
G:
	av = 0
	bh = m.G1
	if bh == 2 {
		goto P
	}
	S = 6
	T = d
	aw = av
Q:
	bp = m.G1
	if bp == 2 {
		goto R
	}
	ax = av
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	G = S
	U = aw
U:
	by = m.G1
	ay = 0
	if base.B2i32(by == ay)|base.B2i32(ax == ay) != 0 {
		goto V
	}
	az = G
W:
	bB = m.G1
	if bB == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		t = c
		u = d
		v = p
		w = q
		x = r
		y = s
		z = 2
		goto a
	}
	e = aA
	goto H
P:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bm
	T = bn
	aw = bo
	goto Q
Y:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(V))) = G
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	aA = 0
	goto d
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ax = bv
	goto S
T:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	G = S<<12 | 26
	U = bx
	goto U
V:
	m.StepsLeft = b - 1
	bz = Fn2662(m, U, T, G, 20)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto Y
	}
	az = bz
	goto W
X:
	aA = az
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = s
	*(*int32)(unsafe.Add(a, uint32(e+12))) = A
	*(*int32)(unsafe.Add(a, uint32(e+8))) = q
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bN&458752 | bO&-983041 | 524288
	H = base.B2i32(p == 0)
	goto J
K:
	aB = bP
	goto L
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	h = H
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	aD = q
ac:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 4) != 0 {
		goto ad
	}
ae:
	goto N
Z:
	aC = 1
	m.StepsLeft = b - 1
	bR = Fn2663(m, aC, 28)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aC {
		t = H
		u = e
		v = p
		w = q
		x = r
		y = s
		z = 3
		goto a
	}
	h = bR
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	bU = 18570088
	W = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, _consts[92])) = W + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bW = bV&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bW)
	aD = W
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6168(m, e, h, r)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		t = h
		u = e
		v = p
		w = aD
		x = r
		y = s
		z = 4
		goto a
	}
	goto ae
O:
	m.StepsLeft = b
	return e
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, j, x, k, n, o, y, z, I, J, K, L, N, aR int32
	var aS, aT, aU, aV, aW, aX, A, aY, O, P, Q, R, aZ, S, a0, T int32
	var a1, a2, g, l, p, q, B, r, s, a3, U, a4, a5, C, a6, f int32
	var V, t, u, v, W, a7, a8, a9, ba, D, E, X, h, Y, Z, F int32
	var aa, ab, G, ac, ad, ae, i, af, ag, ah, ai, aj, ak, al, am, bb int32
	var an, bc, bd, be, bf, bg, bh, bi, ao, bj, bk, bl, bm, bn, bo, bp int32
	var ap, bq, br, H, bs, aq, ar, bt, bu, bv, bw, bx, by, bz, as, bA int32
	var bB, bC, bD, bE, at, bF, bG, au, av, aw, ax, ay, az, bH, bI, bJ int32
	var bK, bL, bM, d, bN, bO, bP int32
	var w int64
	e = 0
	aA = m.G1
	if aA == 2 {
		goto c
	}
	j = l0
	x = l1
	k = l2
	n = l3
	o = l4
	y = l5
	z = e
	I = e
	J = e
	K = e
	L = e
	N = e
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	A = e
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	g = x
	l = y
	p = I
	q = J
	B = K
	r = L
	s = N
h:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(A == U) != 0 {
		goto i
	}
	C = z
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	aj = k
	ak = n
	al = q
	am = r
l:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(A == 1) != 0 {
		goto m
	}
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 48
	aE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = aF
	x = aG
	k = aH
	n = aI
	o = aJ
	y = aK
	z = aQ
	I = aL
	J = aM
	K = aN
	L = aO
	N = aP
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = az
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aw
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 48
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	A = aX
	goto f
g:
	O = y & -4
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(O+P)))
	R = Q + P
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+S)))
	T = x + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k+S)))
	g = a1 - a2<<2
	l = a0
	p = O
	q = R
	B = o ^ 1
	r = T
	s = Q
	goto h
i:
	m.StepsLeft = b - 1
	a4 = Fn6364(m, j, k, n, s, g, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		au = k
		av = n
		aw = z
		ax = q
		ay = r
		az = 0
		goto a
	}
	C = a4
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	f = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = 28
	t = f - V
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	v = *(*int32)(unsafe.Add(a, uint32(u+148)))
	W = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if !(uint32(v<<(uint(W)%32)+g+a7<<(uint(W)%32)+V) < uint32(t)) {
		aj = u
		ak = f
		al = v
		am = t
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = *(*int32)(unsafe.Add(a, uint32(u+8)))
	D = l<<2 + g
	E = v - l
	if E <= 0 {
		i = D
		goto b
	}
	X = E & 7
	if uint32(l-v) <= 4294967288 {
		goto p
	}
	ab = D
q:
	G = ab
	ac = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	ad = G + 4
	ae = ac - 1
	if ae != 0 {
		G = ad
		ac = ae
		goto r
	}
	i = ad
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	af = i + 8
	if o != 0 {
		goto s
	}
	ag = 572653569
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	*(*int32)(unsafe.Add(a, uint32(i+4))) = a8 | 1
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(f-ah))) = 0
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(f-ai))) = af
	*(*int32)(unsafe.Add(a, uint32(f-20))) = s
	*(*int32)(unsafe.Add(a, uint32(f-24))) = i + ai
	*(*int32)(unsafe.Add(a, uint32(t))) = ba + C<<2
	*(*int32)(unsafe.Add(a, uint32(f-16))) = a9
	*(*int32)(unsafe.Add(a, uint32(j+ah))) = t
	m.StepsLeft = b
	return 10
p:
	h = D
	Y = E & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 8589934594
	*(*int64)(unsafe.Add(a, uint32(h))) = w
	*(*int64)(unsafe.Add(a, uint32(h+24))) = w
	*(*int64)(unsafe.Add(a, uint32(h+16))) = w
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(h+Z))) = w
	F = h + 32
	aa = Y - Z
	if aa != 0 {
		h = F
		Y = aa
		goto u
	}
	if X == 0 {
		i = F
		goto b
	}
	ab = F
	goto q
s:
	ag = 572653825
	goto t
m:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto v
	}
	ao = an
w:
	bj = m.G1
	if bj == 2 {
		goto x
	}
	ap = an
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	H = ao
A:
	bs = m.G1
	aq = 0
	if base.B2i32(bs == aq)|base.B2i32(ap == aq) != 0 {
		goto B
	}
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
E:
	at = 1
	bF = m.G1
	if bF == at {
		au = aj
		av = ak
		aw = C
		ax = al
		ay = am
		az = at
		goto a
	}
	goto n
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ao = bi
	goto w
F:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + as
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + as
	goto E
x:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ap = bp
	goto y
z:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	H = br
	goto A
B:
	ar = 1
	m.StepsLeft = b - 1
	Fn6145(m, H, ar)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ar {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, am, an, ao, ap, aq, n, ar, as, at, au, av, aw, c, f, o int32
	var q, t, U, ax, ay, az, aA, aB, aC, aD, g, aE, aF, V, H, e int32
	var aG, W, aH, u, aI, X, Y, Z, aJ, aK, aa, aL, aM, ab, ac, I int32
	var aN, aO, ad, aP, J, aQ, K, aR, aS, v, w, x, r, s, aT, L int32
	var aU, aV, N, aW, d, h, O, aX, ae, aY, aZ, af, a0, a1, ag, ah int32
	var P, a2, a3, a4, Q, a5, R, a6, a7, y, z, A, B, C, a8, S int32
	var a9, ba, ai, D, E, F, bb, aj, ak, al, bc, bd, T, be, bf, bg int32
	var i, j, k, l, bh, bi, bj, bk, bl, bm, p, bn, bo, bp int32
	G = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	c = l0
	f = l1
	o = l2
	q = l3
	t = l4
	U = G
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	g = G
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	H = G
	e = U
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	W = H
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	u = o
n:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(g == X) != 0 {
		goto o
	}
	aa = u
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	I = aa
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	J = f
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	x = c
	r = J
	s = I
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	N = x
x:
	aW = m.G1
	if aW == 0 {
		D = N
		E = r
		F = s
		goto b
	}
	d = N
	h = r
	O = s
y:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	af = O
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	P = af
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	Q = h
E:
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
	A = d
	B = Q
	C = P
G:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
	ai = A
I:
	D = ai
	E = B
	F = C
b:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	aj = D
	ak = E
	al = F
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	T = aj
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c = ar
	f = as
	o = at
	q = au
	t = av
	U = aw
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = l
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto h
i:
	aF = m.G0
	V = aF - 32
	m.G0 = V
	H = base.B2i32(uint32(q-16) <= 4294967277)
	e = V
	goto j
k:
	if H != 0 {
		aj = c
		ak = f
		al = o
		goto K
	}
	W = base.B2i32(o == 392)
	goto l
m:
	if W != 0 {
		d = c
		h = f
		O = o
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	u = e + 16
	goto n
o:
	Y = 1
	Z = 0
	m.StepsLeft = b - 1
	aJ = Fn6219(m, c, f, c, t, Y, Z, f, u)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == Y {
		i = c
		j = f
		k = u
		l = Z
		goto a
	}
	aa = aJ
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aM+172))))
	ac = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		D = c
		E = f
		F = ac
		goto b
	}
	I = ac
	goto r
s:
	m.StepsLeft = b - 1
	aO = Fn5587(m, f)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aP = m.G1
	if aP == ad {
		i = c
		j = f
		k = I
		l = ad
		goto a
	}
	J = aO
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	K = 2913
	if c == 0 {
		v = c
		w = K
		goto c
	}
	if c&3 != 0 {
		v = c
		w = K
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&8223 != 8194 {
		v = c
		w = K
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	v = aS
	w = 2929
c:
	x = v
	r = w
	s = e + 28
	goto v
w:
	L = 1
	m.StepsLeft = b - 1
	aU = Fn6194(m, x, r, L, s, L)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == L {
		i = x
		j = r
		k = s
		l = 2
		goto a
	}
	N = aU
	goto x
z:
	ae = 1
	m.StepsLeft = b - 1
	aY = Fn6219(m, d, h, d, t, 8, 0, h, ae)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == ae {
		i = d
		j = h
		k = O
		l = 3
		goto a
	}
	af = aY
	goto A
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a1+172))))
	ah = base.B2i32(ag&1 == 0)
	if ag&1 == 0 {
		D = d
		E = h
		F = ah
		goto b
	}
	P = ah
	goto C
D:
	m.StepsLeft = b - 1
	a3 = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = d
		j = h
		k = P
		l = 4
		goto a
	}
	Q = a3
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	R = 2913
	if d == 0 {
		y = d
		z = R
		goto d
	}
	if d&3 != 0 {
		y = d
		z = R
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6&8223 != 8194 {
		y = d
		z = R
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	y = a7
	z = 2929
d:
	A = y
	B = z
	C = e + 16
	goto G
H:
	S = 1
	m.StepsLeft = b - 1
	a9 = Fn6194(m, A, B, S, C, S)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == S {
		i = A
		j = B
		k = C
		l = 5
		goto a
	}
	ai = a9
	goto I
J:
	m.G0 = e + 32
	m.StepsLeft = b
	return
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	T = bd
	goto M
N:
	m.StepsLeft = b - 1
	Fn2311(m, T, 16907194, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = T
		j = ak
		k = al
		l = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, aH, f, d, T int32
	var U, V, W, aI, aJ, aK, aL, aM, aN, aO, l, aP, aQ, X, aR, q int32
	var aS, Y, i, Z, aa, aT, c, n, g, F, ab, aU, aV, aW, aX, G int32
	var H, aY, ac, aZ, a0, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, e, bd, r, o, be, s, bf, bg, bh, bi, bj, t, bk, bl int32
	var bm, bn, J, ad, ae, af, bo, bp, bq, br, bs, bt, bu, ag, bv, bw int32
	var K, bx, u, L, N, O, by, ah, bz, bA, v, bB, ai, bC, bD, P int32
	var bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, aj, ak, bN, x, bO, bP int32
	var y, bQ, al, bR, bS, bT, bU, bV, am, bW, bX, p, an, bY, bZ, b0 int32
	var b1, b2, b3, b4, ao, b5, ap, z, Q, b6, aq, ar, b7, b8, A, b9 int32
	var as, ca, cb, R, cc, cd, ce, cf, cg, ch, at, ci, cj, ck, au, cl int32
	var S, cm, cn, av, co, cp, cq, aw, cr, cs, ct, B, C, D, E, cu int32
	var cv, cw, cx, cy, cz, j, cA, cB, cC int32
	k = 0
	ax = m.G1
	if ax == 2 {
		goto i
	}
	f = l0
	d = l1
	T = k
	U = k
	V = k
	W = k
j:
	aI = m.G1
	if aI == 2 {
		goto k
	}
	l = k
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	c = d
	n = T
	g = U
	F = V
	ab = W
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	G = F
	H = ab
p:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(l == ac) != 0 {
		goto q
	}
	I = n
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	r = c
	o = I
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	x = r
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	y = f
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	S = y
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
b:
	ct = m.G1
	if ct == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aC
	d = aH
	T = aD
	U = aE
	V = aF
	W = aG
	goto j
d:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = E
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	m.StepsLeft = b
	return
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = aO
	goto l
m:
	aQ = m.G0
	X = aQ - 16
	m.G0 = X
	if d == 0 {
		i = d
		goto c
	}
	if d&3 != 0 {
		i = d
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&4127 != 4124 {
		i = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if q == 0 {
		i = d
		goto c
	}
	if q&3 != 0 {
		i = d
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if aS&31 == 2 {
		goto H
	}
	Y = d
I:
	i = Y
c:
	Z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = i
	n = Z
	g = X
	F = base.B2i32(aa != aT)
	ab = aa
	goto n
H:
	Y = q
	goto I
o:
	if F != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aV&4 == 0 {
		goto J
	}
K:
	aX = *(*int32)(unsafe.Add(a, _consts[93]))
	G = aX
	H = g + 12
	goto p
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if (aW&15-1)&-9 != 0 {
		goto b
	}
	goto K
q:
	m.StepsLeft = b - 1
	aZ = Fn5182(m, G, n, H)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		B = f
		C = c
		D = n
		E = 0
		goto d
	}
	I = aZ
	goto r
s:
	if I == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[15]))
	if a2 == c {
		e = 1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if c == a3 {
		e = 2
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == a4 {
		e = 4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	if c == a5 {
		e = 8
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[91]))
	if c == a6 {
		e = 16
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[94]))
	if c == a7 {
		e = 64
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[95]))
	if c == a8 {
		e = 256
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[96]))
	if c == a9 {
		e = 512
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[97]))
	if c == ba {
		e = 1024
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[98]))
	if c == bb {
		e = 2048
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[43]))
	if bc != c {
		goto b
	}
	e = 4096
a:
	bd = *(*int32)(unsafe.Add(a, uint32(f+16)))
	r = bd
	o = e
	goto t
u:
	s = 0
	bf = m.G1
	if bf == 2 {
		goto L
	}
	J = r
	ad = s
	ae = s
	af = s
M:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	ag = s
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	u = J
	L = ad
	N = ae
	O = af
Q:
	by = m.G1
	ah = 0
	if base.B2i32(by == ah)|base.B2i32(ag == ah) != 0 {
		goto R
	}
	v = u
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = 1
	bN = m.G1
	if bN == ak {
		B = f
		C = r
		D = o
		E = ak
		goto d
	}
	x = aj
	goto v
L:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = bk
	ad = bn
	ae = bl
	af = bm
	goto M
U:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	aj = 0
	goto e
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ag = bu
	goto O
P:
	bw = m.G0
	K = bw - 16
	m.G0 = K
	m.StepsLeft = b - 1
	bx = Fn4031(m, J)
	a = m.M
	b = m.StepsLeft
	u = bx
	L = K + 15
	N = 0
	O = K
	goto Q
R:
	m.StepsLeft = b - 1
	bz = Fn6010(m, u, L, 3644)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto U
	}
	v = bz
	goto S
T:
	if v == 2 {
		P = N
		goto f
	}
	ai = v + 12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bC&32 == 0 {
		P = ai
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ai)))
	P = bD
f:
	m.G0 = O + 16
	aj = P
	goto e
w:
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	y = bP
	goto x
y:
	al = 0
	bR = m.G1
	if bR == 2 {
		goto V
	}
	p = y
	an = al
W:
	bY = m.G1
	if bY == 2 {
		goto X
	}
	ao = al
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	z = p
	Q = an
aa:
	b6 = m.G1
	aq = 0
	if base.B2i32(b6 == aq)|base.B2i32(ao == aq) != 0 {
		goto ab
	}
	A = z
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		B = y
		C = x
		D = o
		E = 2
		goto d
	}
	S = au
	goto z
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(am)))
	bX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = bW
	an = bX
	goto W
ae:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(at))) = z
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	au = 0
	goto g
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ao = b4
	goto Y
Z:
	if 170 < uint32(p) {
		goto af
	}
	ap = p
ag:
	z = ap
	Q = 0
	goto aa
af:
	ap = int32(uint32(p) >> 4)
	goto ag
ab:
	ar = 0
	m.StepsLeft = b - 1
	b7 = Fn5573(m, z, ar)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ae
	}
	A = b7
	goto ac
ad:
	if A == 0 {
		R = Q
		goto h
	}
	as = A + 12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if ca&32 == 0 {
		R = as
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	R = cb
h:
	au = R
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	goto B
C:
	av = 3
	m.StepsLeft = b - 1
	Fn2322(m, av, 16798768, g)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		B = S
		C = x
		D = o
		E = av
		goto d
	}
	goto D
E:
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = cq << 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+uint32(_consts[99]))))
	cs = o | cr
	*(*uint16)(unsafe.Add(a, uint32(aw)+uint32(_consts[99]))) = uint16(cs)
	goto b
F:
	m.G0 = g + 16
	goto G
}
func Fn6228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aI, aJ, aK, aL, aM, i, aN, aO, aP, aQ, aR, u, v, P, Q int32
	var R, aS, aT, aU, aV, aW, aX, aY, E, aZ, a0, S, T, g, a1, U int32
	var a2, V, W, j, h, a3, X, a4, Y, Z, w, f, d, e, F, k int32
	var a5, a6, aa, ab, a7, x, a8, ac, a9, ba, ad, bb, bc, ae, bd, be int32
	var af, bf, bg, y, z, bh, ag, A, bi, bj, bk, bl, bm, l, bn, bo int32
	var bp, bq, br, n, o, ah, ai, aj, bs, bt, bu, bv, bw, bx, by, G int32
	var bz, bA, ak, B, C, p, bB, al, bC, am, bD, bE, q, bF, H, bG int32
	var bH, I, bI, bJ, an, J, bK, ao, ap, aq, bL, ar, as, at, bM, bN int32
	var bO, bP, bQ, bR, r, bS, bT, bU, au, bV, K, bW, av, L, bX, aw int32
	var bY, bZ, ax, D, b0, ay, b1, b2, az, b3, b4, N, O, b5, b6, aA int32
	var b7, b8, aB, aC, b9, aD, ca, cb, aE, c, cc, aF, aG, aH, cd, ce int32
	var cf, cg, ch, ci, s, cj, ck, cl int32
	t = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	u = l0
	v = l1
	P = t
	Q = t
	R = t
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	E = t
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	f = u
	d = v
	e = P
	F = Q
	k = R
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	x = F
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	y = f
	z = d
r:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(E == ag) != 0 {
		goto s
	}
	K = y
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	av = K
	L = z
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	ax = av
	D = L
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	N = ax
	O = D
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(E == 1) != 0 {
		goto C
	}
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aB = N
	aC = O
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	aE = aB
H:
	c = aE
a:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = aN
	v = aR
	P = aO
	Q = aP
	R = aQ
	goto j
c:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return 0
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	E = aY
	goto l
m:
	a0 = m.G0
	S = a0 - 16
	m.G0 = S
	T = 0
	if u == T {
		j = T
		goto b
	}
	g = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch a1&15 - 6 {
	case 0:
		goto K
	default:
		j = g
	case 5:
		goto L
	}
b:
	if v != 0 {
		goto M
	}
N:
	w = 0
d:
	f = 1
	d = w
	e = j
	F = base.B2i32(w == j)
	k = S
	goto n
O:
	j = 0
	goto b
e:
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if W != 0 {
		g = W
		goto J
	}
	goto O
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	V = a2
	goto e
L:
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if U == 0 {
		j = g
		goto b
	}
	V = U
	goto e
M:
	h = v
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch a3&15 - 6 {
	case 0:
		goto Q
	default:
		w = h
		goto d
	case 5:
		goto R
	}
S:
	goto N
f:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if Z != 0 {
		h = Z
		goto P
	}
	goto S
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Y = a4
	goto f
R:
	X = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if X == 0 {
		w = h
		goto d
	}
	Y = X
	goto f
o:
	if F != 0 {
		c = f
		goto a
	}
	if e == 0 {
		goto T
	}
	if d == 0 {
		goto U
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aa = 15
	ab = a6 & aa
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ab != a7&aa {
		goto V
	}
	x = ab
	goto p
T:
	c = 0
	goto a
U:
	c = 0
	goto a
V:
	c = 0
	goto a
q:
	switch x {
	case 0:
		aB = f
		aC = d
		goto F
	case 1:
		goto W
	case 2, 3:
		goto X
	case 4:
	case 5, 7, 8:
		c = f
		goto a
	default:
		N = f
		O = d
		goto z
	case 9:
		ax = f
		D = d
		goto x
	case 10:
		av = f
		L = d
		goto v
	}
	af = 8
	bf = *(*int32)(unsafe.Add(a, uint32(d+af)))
	bg = *(*int32)(unsafe.Add(a, uint32(e+af)))
	y = bg
	z = bf
	goto r
X:
	ae = 8
	bd = *(*int32)(unsafe.Add(a, uint32(e+ae)))
	be = *(*int32)(unsafe.Add(a, uint32(d+ae)))
	c = base.B2i32(bd == be)
	goto a
W:
	ac = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(e+ac)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+ac)))
	if a9 != ba {
		c = 0
		goto a
	}
	ad = 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	bc = *(*int32)(unsafe.Add(a, uint32(d+ad)))
	c = base.B2i32(bb == bc)
	goto a
s:
	A = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	n = y
	o = z
	ah = A
	ai = A
	aj = A
Z:
	bs = m.G1
	if bs == 2 {
		goto aa
	}
	G = A
ab:
	bz = m.G1
	if bz == 0 {
		goto ac
	}
	B = ah
	C = ai
	p = aj
ad:
	bB = m.G1
	if C != 0 {
		goto ae
	}
	al = 1
af:
	if al != 0 {
		goto ag
	}
	aq = B
ah:
	bL = m.G1
	if bL == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		aF = y
		aG = z
		aH = 0
		goto c
	}
	K = au
	goto t
Y:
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
	n = bn
	o = br
	ah = bo
	ai = bp
	aj = bq
	goto Z
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = at
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	au = 0
	goto g
aa:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	G = by
	goto ab
ac:
	bA = m.G0
	ak = bA - 16
	m.G0 = ak
	B = 6
	C = base.B2i32(n == o)
	p = ak
	goto ad
ae:
	al = bB
	goto af
ag:
	bC = m.G1
	am = 0
	if base.B2i32(bC == am)|base.B2i32(G == am) != 0 {
		goto aj
	}
	q = B
ak:
	bF = m.G1
	if bF != 0 {
		goto al
	}
	H = base.B2i32(q != 10)
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
ao:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(G == 1) != 0 {
		goto ap
	}
	an = q
aq:
	J = an
ar:
	bK = m.G1
	if bK != 0 {
		goto as
	}
	if J&-3 != 0 {
		goto at
	}
	ao = 0
au:
	ap = ao
av:
	aq = ap
	goto ah
aj:
	m.StepsLeft = b - 1
	bD = Fn6163(m, n, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ar = B
		as = C
		at = 0
		goto h
	}
	q = bD
	goto ak
al:
	H = C
	goto am
an:
	if H != 0 {
		J = q
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	goto ao
ap:
	I = 1
	m.StepsLeft = b - 1
	bI = Fn6295(m, n, 140, I, p)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == I {
		ar = q
		as = H
		at = I
		goto h
	}
	an = bI
	goto aq
as:
	ap = J
	goto av
at:
	ao = 6
	goto au
ai:
	m.G0 = p + 16
	au = aq
	goto g
u:
	c = base.B2i32(K&-3 != 0)
	goto a
w:
	aw = 20
	bY = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	bZ = *(*int32)(unsafe.Add(a, uint32(L+aw)))
	c = base.B2i32(bY == bZ)
	goto a
y:
	ay = 8
	b1 = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	b2 = *(*int32)(unsafe.Add(a, uint32(D+ay)))
	if b1 != b2 {
		c = 0
		goto a
	}
	az = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(e+az)))
	b4 = *(*int32)(unsafe.Add(a, uint32(D+az)))
	c = base.B2i32(b3 == b4)
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto B
C:
	m.StepsLeft = b - 1
	Fn2330(m, 16874345, k)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b7 = m.G1
	if b7 == aA {
		aF = N
		aG = O
		aH = aA
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = 8
	ca = *(*int32)(unsafe.Add(a, uint32(e+aD)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	aE = base.B2i32(ca == cb)
	goto H
I:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, g int32
	var s, t, R, S, T, U, V, aB, aC, aD, aE, aF, aG, aH, n, aI int32
	var H, W, h, aJ, X, aK, I, aL, Y, aM, u, J, K, Z, aN, aO int32
	var L, aP, aa, o, p, aQ, aR, N, v, ab, aS, ac, k, l, w, q int32
	var O, x, y, ad, aT, aU, aV, ae, aW, aX, aY, aZ, i, d, z, a0 int32
	var af, ag, a1, a2, j, a3, r, a4, ah, a5, a6, a7, ai, a8, P, a9 int32
	var A, ba, bb, bc, Q, bd, aj, ak, al, am, an, be, bf, bg, B, C int32
	var D, E, F, G, bh, bi, bj, bk, bl, bm, e, bn, bo, bp int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	g = l0
	s = l1
	t = l2
	R = f
	S = f
	T = f
	U = f
	V = f
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	n = f
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	w = R
	q = S
	O = T
	x = U
	y = V
	ad = f
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	i = w
	d = q
	z = O
k:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(n == af) != 0 {
		goto l
	}
	j = x
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	r = base.B2i32(j == 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	P = g
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	A = P
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	Q = A
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	aj = Q
	ak = i
	al = d
	am = r
	an = j
y:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 32
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = at
	s = aA
	t = au
	R = av
	S = aw
	T = ax
	U = ay
	V = az
	goto e
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = b
	return 0
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = aH
	goto g
h:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(H+8)))
	h = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aJ&2 == 0 {
		goto C
	}
	Y = h
D:
	aM = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	*(*int32)(unsafe.Add(a, uint32(H - -64))) = aM
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u | 2048
	if u&2 == 0 {
		goto E
	}
	aa = h
F:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	aQ = base.B2i32(p == o)
	if p == o {
		k = o
		l = aQ
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(uint32(aR)>>12)&15 - 2
	switch N {
	case 0:
		goto G
	default:
		k = o
		l = N
	case 4:
		goto H
	}
a:
	w = base.B2i32(u&128 == 0)
	q = k
	O = l
	x = u
	y = H
	ad = W
	goto i
C:
	X = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(X-4)))
	I = aK & -4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aL&2 == 0 {
		X = I
		goto I
	}
	Y = I
	goto D
E:
	J = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if K != 0 {
		goto K
	}
L:
	aO = *(*int32)(unsafe.Add(a, uint32(J-4)))
	L = aO & -4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aP&2 == 0 {
		J = L
		goto J
	}
	aa = L
	goto F
K:
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = base.B2i32(Z&61440 == 24576)
	if Z&61440 == 24576 {
		k = K
		l = aN
		goto a
	}
	goto L
G:
	v = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ab = base.B2i32(v == 0)
	if v == 0 {
		k = o
		l = ab
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if aS&61440 == 24576 {
		goto M
	}
	ac = 0
N:
	k = ac
	l = ab
	goto a
H:
	k = p
	l = N
	goto a
M:
	ac = v
	goto N
j:
	if w != 0 {
		aj = g
		ak = w
		al = q
		am = O
		an = x
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	ae = 8
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ae)))
	aX = *(*int32)(unsafe.Add(a, uint32(q+ae)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	i = aZ
	d = aY
	z = aW
	goto k
l:
	ag = 0
	m.StepsLeft = b - 1
	a1 = Fn6161(m, z, d, ag)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = g
		C = i
		D = d
		E = z
		F = x
		G = ag
		goto b
	}
	j = a1
	goto m
n:
	r = z
	goto o
p:
	if r != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ah == 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a5&15 != 7 {
		A = g
		goto u
	}
c:
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn6282(m, y, i, d, g, s, 16, t)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a8 = m.G1
	if a8 == ai {
		B = g
		C = i
		D = d
		E = r
		F = j
		G = ai
		goto b
	}
	P = a7
	goto s
t:
	m.StepsLeft = b
	return P
v:
	m.StepsLeft = b - 1
	bb = Fn6191(m, y, i, d, A, s, j, t)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = A
		C = i
		D = d
		E = r
		F = j
		G = 2
		goto b
	}
	Q = bb
	goto w
x:
	m.StepsLeft = b
	return Q
z:
	m.StepsLeft = b - 1
	Fn2330(m, 16871218, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		B = aj
		C = ak
		D = al
		E = am
		F = an
		G = 3
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var g, h, b, ah, K, p, ai, j, aj, aU, aV, aW, aX, aY, aZ, a0 int32
	var k, a1, ak, a2, a3, q, l, L, a4, al, a5, a6, am, i, n, a7 int32
	var a8, a9, ba, bb, an, ao, bc, o, r, N, O, ap, aq, P, bd, Q int32
	var R, S, T, be, bf, bg, bh, bi, bj, bk, U, ar, bl, bm, V, bn int32
	var bo, s, t, u, v, w, x, y, bp, bq, as, br, W, bs, X, Y int32
	var z, Z, aa, ab, ac, bt, at, bu, bv, bw, bx, by, au, bz, bA, ad int32
	var av, bB, bC, bD, bE, bF, bG, bH, aw, bI, bJ, A, bK, ae, af, bL int32
	var ax, bM, bN, bO, bP, bQ, bR, bS, bT, ay, bU, bV, bW, bX, bY, az int32
	var aA, aB, aC, aD, aE, aF, bZ, b0, ag, b1, b2, b3, B, C, D, E int32
	var F, G, H, I, J, b4, b5, b6, b7, b8, b9, e, ca, cb, cc int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	g = l0
	h = l1
	b = l2
	ah = f
	K = f
	p = f
	ai = f
	j = f
	aj = f
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	k = f
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	q = ah
	l = ai
	L = aj
i:
	a4 = m.G1
	al = 0
	if base.B2i32(a4 == al)|base.B2i32(k == al) != 0 {
		goto j
	}
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	i = q
	n = K
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	s = h
	t = b
	u = i
	v = n
	w = p
	x = l
	y = j
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	W = t
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	X = s
	Y = W
	z = u
	Z = v
	aa = w
	ab = x
	ac = y
s:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	az = X
	aA = Y
	aB = z
	aC = Z
	aD = aa
	aE = ab
	aF = ac
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	ag = g
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 36
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aL
	h = aT
	b = aM
	ah = aN
	K = aO
	p = aP
	ai = aQ
	j = aR
	aj = aS
	goto e
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = J
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
	m.StepsLeft = c
	return 0
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	k = a0
	goto g
h:
	ak = m.G0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	q = a3
	l = ak
	L = ak
	goto i
j:
	m.StepsLeft = c - 1
	Fn6421(m, h, b, q, -2)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = g
		C = h
		D = b
		E = q
		F = K
		G = p
		H = l
		I = j
		J = 0
		goto a
	}
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = am
	n = base.B2i32(am == 0)
	goto m
n:
	if n == 0 {
		goto C
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if 1073741824 <= uint32(o) {
		X = h
		Y = b
		z = o
		Z = n
		aa = p
		ab = l
		ac = j
		goto s
	}
	r = o << 2
	N = l - (r+15)&-16
	m.G0 = N
	O = h + 4
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if o == 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	base.MemoryCopy(m, N, ap-r, r)
b:
	*(*int32)(unsafe.Add(a, uint32(O))) = (o^-1)<<2 + ap
	aq = O
	P = N
D:
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(bd+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R+Q)))
	T = *(*int32)(unsafe.Add(a, uint32(S+Q)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if be&1 == 0 {
		goto E
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(T+16)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if U != 0 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	V = bm
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	bo = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = bk
	t = bo
	u = R
	v = V
	w = bj
	x = P
	y = bn
	goto o
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+552)))
	m.StepsLeft = c - 1
	Fn2723(m, a9, i)
	a = m.M
	c = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ba&32 != 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = bb
I:
	ao = h + 4
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc - 8
	aq = n
	P = an
	goto D
H:
	an = i + 8
	goto I
E:
	bf = *(*int32)(unsafe.Add(a, uint32(S+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bf != bi {
		az = T
		aA = b
		aB = R
		aC = aq
		aD = S
		aE = P
		aF = j
		goto w
	}
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if ar&8192 == 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(U+8)))
		V = bl
		goto c
	}
	V = int32(uint32(ar)>>15) & 127
	goto c
p:
	m.StepsLeft = c - 1
	bq = Fn6362(m, g, s, w, v, x, y, t, u)
	a = m.M
	c = m.StepsLeft
	as = 1
	br = m.G1
	if br == as {
		B = g
		C = s
		D = t
		E = u
		F = v
		G = w
		H = x
		I = y
		J = as
		goto a
	}
	W = bq
	goto q
r:
	m.G0 = L
	m.StepsLeft = c
	return W
t:
	at = 0
	bu = m.G1
	if bu == 2 {
		goto J
	}
	ad = 4
	av = at
K:
	bB = m.G1
	if bB == 2 {
		goto L
	}
	aw = at
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	ae = ad
	af = av
O:
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(aw == ax) != 0 {
		goto P
	}
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
S:
	bX = m.G1
	if bX == 1 {
		B = g
		C = X
		D = Y
		E = z
		F = Z
		G = aa
		H = ab
		I = ac
		J = 2
		goto a
	}
	goto u
J:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ad = bz
	av = bA
	goto K
T:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ae
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = af
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto S
L:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aw = bH
	goto M
N:
	bJ = m.G0
	A = bJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	ae = bK
	af = A
	goto O
P:
	m.StepsLeft = c - 1
	Fn2311(m, ae, 16916280, af)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto T
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b0 = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = b0
	goto y
z:
	m.StepsLeft = c - 1
	Fn2311(m, ag, 16808196, 0)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		B = ag
		C = az
		D = aA
		E = aB
		F = aC
		G = aD
		H = aE
		I = aF
		J = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var q, C, S, D, E, T, aj, ak, al, ba, bb, bc, bd, be, bf, bg int32
	var f, bh, bi, U, c, u, V, bj, am, bk, bl, d, bm, F, bn, bo int32
	var i, bp, an, bq, G, br, bs, bt, bu, bv, W, bw, bx, by, ao, ap int32
	var aq, bz, bA, bB, bC, bD, bE, bF, H, bG, bH, bI, bJ, y, z, I int32
	var bK, ar, bL, as, bM, bN, X, bO, J, bP, bQ, at, bR, v, bS, au int32
	var Y, bT, bU, bV, av, bW, Z, aa, ab, bX, bY, bZ, b0, b1, b2, ac int32
	var b3, b4, b5, ad, aw, b6, ae, b7, r, b8, K, b9, ax, ca, cb, s int32
	var cc, cd, t, ce, cf, cg, ch, g, ci, cj, L, ck, ay, cl, cm, cn int32
	var co, cp, az, cq, cr, N, aA, cs, ct, cu, cv, cw, cx, cy, aB, cz int32
	var cA, af, cB, aC, cC, cD, aD, cE, cF, cG, cH, cI, cJ, cK, aE, cL int32
	var cM, cN, aF, cO, w, cP, cQ, O, cR, aG, aH, x, ag, A, cS, cT int32
	var cU, P, cV, cW, cX, cY, aI, Q, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var cZ, ah, aR, aS, aT, ai, c0, c1, c2, aU, aV, c3, R, c4, j, k int32
	var l, n, o, p, c5, c6, c7, c8, c9, da, h, db, dc, dd int32
	_ = cW
	B = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	q = l0
	C = l1
	S = l2
	D = l3
	E = l4
	T = l5
	aj = B
	ak = B
	al = B
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	f = B
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	c = aj
	u = ak
	V = al
k:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(f == am) != 0 {
		goto l
	}
	d = E
m:
	bm = m.G1
	if bm != 0 {
		goto n
	}
	F = base.B2i32(d < 0)
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	i = D
q:
	bp = m.G1
	if i != 0 {
		goto r
	}
	an = 1
s:
	if an != 0 {
		goto t
	}
	r = u
u:
	b8 = m.G1
	if b8 != 0 {
		goto v
	}
	K = c + 12
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	s = q
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	t = K
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	g = i
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	L = s
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	w = r
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	O = L
K:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	aG = O
	aH = d
M:
	x = aG
	ag = t
	A = aH
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	P = ag
P:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	aL = x
	aM = P
	aN = A
T:
	aO = aL
	aP = aM
	aQ = aN
U:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	ah = aO
	aR = aP
	aS = g
	aT = aQ
	ai = w
W:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	aU = ai
Y:
	aV = aU
Z:
	c3 = m.G1
	if c3 == 0 {
		goto aa
	}
ab:
	R = aV
b:
	c4 = m.G1
	if c4 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = a1
	C = a9
	S = a2
	D = a3
	E = a4
	T = a5
	aj = a6
	ak = a7
	al = a8
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = p
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = V
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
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
	f = bg
	goto i
j:
	bi = m.G0
	U = bi - 32
	m.G0 = U
	c = U
	u = 2
	V = U + 20
	goto k
l:
	m.StepsLeft = b - 1
	bk = Fn6564(m, q, C, S, D, E, V)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = q
		k = C
		l = D
		n = E
		o = u
		p = 0
		goto a
	}
	d = bk
	goto m
n:
	F = C
	goto o
p:
	if F != 0 {
		R = u
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = bo
	goto q
r:
	an = bp
	goto s
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto ad
	}
	ae = u
ae:
	b7 = m.G1
	if b7 == 0 {
		R = ae
		goto b
	}
	r = ae
	goto u
ad:
	G = 0
	br = m.G1
	if br == 2 {
		goto af
	}
	ao = G
	ap = G
	aq = G
ag:
	bz = m.G1
	if bz == 2 {
		goto ah
	}
	H = G
ai:
	bG = m.G1
	if bG == 0 {
		goto aj
	}
	y = ao
	z = ap
	I = aq
ak:
	bK = m.G1
	if z != 0 {
		goto al
	}
	ar = 1
am:
	if ar != 0 {
		goto an
	}
	J = y
ao:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(H == 1) != 0 {
		goto ap
	}
	v = J
aq:
	bS = m.G1
	if bS == 0 {
		goto ar
	}
	Y = z
as:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(H == 2) != 0 {
		goto at
	}
	av = Y
au:
	bW = m.G1
	if bW == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	b6 = m.G1
	if b6 == aw {
		j = q
		k = F
		l = i
		n = d
		o = u
		p = aw
		goto a
	}
	ae = ad
	goto ae
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ao = bw
	ap = by
	aq = bx
	goto ag
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ab
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	ad = 0
	goto c
ah:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	H = bF
	goto ai
aj:
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bI = Fn2670(m, 8)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bH
	z = base.B2i32(bI == 0)
	I = bJ
	goto ak
al:
	ar = bK
	goto am
an:
	bL = m.G1
	as = 0
	if base.B2i32(bL == as)|base.B2i32(H == as) != 0 {
		goto aw
	}
	X = y
ax:
	bO = m.G1
	if bO == 0 {
		goto ay
	}
	J = X
	goto ao
aw:
	m.StepsLeft = b - 1
	bM = Fn2662(m, I, y, 8199, 8)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Z = y
		aa = z
		ab = 0
		goto d
	}
	X = bM
	goto ax
ay:
	ad = X
	goto c
ap:
	m.StepsLeft = b - 1
	bQ = Fn2662(m, I, J, 7, 20)
	a = m.M
	b = m.StepsLeft
	at = 1
	bR = m.G1
	if bR == at {
		Z = J
		aa = z
		ab = at
		goto d
	}
	v = bQ
	goto aq
ar:
	au = v + 12
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	Y = au
	goto as
at:
	m.StepsLeft = b - 1
	bU = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Z = v
		aa = Y
		ab = 2
		goto d
	}
	av = bU
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = av
	ad = v
	goto c
v:
	K = F
	goto w
x:
	ax = 0
	m.StepsLeft = b - 1
	ca = Fn6558(m, q, d, i, K, ax, ax)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		j = q
		k = K
		l = i
		n = d
		o = r
		p = 2
		goto a
	}
	s = ca
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cd != 0 {
		R = r
		goto b
	}
	t = base.B2i32(T == 0)
	goto A
B:
	if t != 0 {
		ah = s
		aR = t
		aS = i
		aT = d
		ai = r
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn2338(m, s, 17942008)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = s
		k = t
		l = i
		n = d
		o = r
		p = 3
		goto a
	}
	g = cg
	goto E
F:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	L = cj
	goto G
H:
	ay = 0
	cl = m.G1
	if cl == 2 {
		goto az
	}
	N = L
	aA = ay
aA:
	cs = m.G1
	if cs == 2 {
		goto aB
	}
	aB = ay
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	af = aA
aE:
	cB = m.G1
	aC = 0
	if base.B2i32(cB == aC)|base.B2i32(aB == aC) != 0 {
		goto aF
	}
	aD = N
aG:
	cE = m.G1
	if cE == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		j = L
		k = t
		l = g
		n = d
		o = r
		p = 4
		goto a
	}
	w = aF
	goto I
az:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	N = cq
	aA = cr
	goto aA
aI:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = N
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aF = 0
	goto e
aB:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aB = cy
	goto aC
aD:
	cA = *(*int32)(unsafe.Add(a, _consts[33]))
	af = cA
	goto aE
aF:
	m.StepsLeft = b - 1
	cC = Fn1386(m, af, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aI
	}
	aD = cC
	goto aG
aH:
	aF = aD
	goto e
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	O = base.B2i32(cQ <= 0)
	goto K
L:
	if O != 0 {
		aO = O
		aP = t
		aQ = d
		goto U
	}
	aG = g + 12
	aH = 0
	goto M
O:
	m.StepsLeft = b - 1
	cT = Fn6560(m, x)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = x
		k = ag
		l = g
		n = A
		o = w
		p = 5
		goto a
	}
	P = cT
	goto P
Q:
	m.StepsLeft = b - 1
	cW = Fn1400(m, w, P)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = x
		k = P
		l = g
		n = A
		o = w
		p = 6
		goto a
	}
	goto R
S:
	aI = x + 12
	Q = A + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = base.B2i32(Q < aJ)
	if Q < aJ {
		x = aI
		ag = aK
		A = Q
		goto N
	}
	aL = aI
	aM = aK
	aN = Q
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	aV = w
	goto Z
X:
	m.StepsLeft = b - 1
	c1 = Fn6561(m, ah)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = ah
		k = aR
		l = aS
		n = aT
		o = ai
		p = 7
		goto a
	}
	aU = c1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	goto ab
ac:
	m.G0 = c + 32
	m.StepsLeft = b
	return R
}
func Fn6579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bZ, b0, b1, b2, b3, k, b4, b5, b6, b7, b8, b9, ca, aY, aZ int32
	var a0, a1, a2, a3, a4, cb, cc, cd, ce, cf, cg, ch, l, ci, a5, a6 int32
	var a7, j, f, n, a8, a9, ba, Q, cj, bb, bc, g, D, h, ck, bd int32
	var R, i, cl, o, cm, cn, co, S, cp, be, ai, cq, cr, cs, ct, cu int32
	var aj, cv, cw, cx, p, c, bf, cy, cz, cA, cB, cC, cD, cE, ak, cF int32
	var cG, bg, d, al, cH, bh, bi, cI, T, cJ, am, cK, an, cL, bj, cM int32
	var cN, ao, cO, ap, t, cP, bk, cQ, aq, cR, cS, bl, cT, bm, e, cU int32
	var bn, bo, bp, cV, cW, cX, cY, cZ, c0, ar, c1, c2, c3, bq, c4, as int32
	var c5, q, c6, br, c7, E, c8, bs, bt, bu, c9, F, G, bv, bw, at int32
	var au, av, aw, H, U, V, W, da, db, bx, dc, X, dd, de, Y, df int32
	var dg, dh, di, dj, I, dk, dl, dm, dn, do, ax, Z, by, ay, bz, dp int32
	var dq, dr, ds, dt, du, dv, az, dw, bA, aA, aB, aC, dx, bB, dy, dz int32
	var u, dA, bC, dB, dC, bD, aD, dD, bE, dE, dF, bF, bG, bH, dG, dH int32
	var dI, dJ, dK, dL, J, dM, dN, dO, bI, dP, aE, dQ, bJ, bK, aF, bL int32
	var bM, dR, dS, aa, K, L, ab, ac, dT, dU, dV, aG, dW, ad, dX, ae int32
	var dY, dZ, d0, d1, d2, N, d3, d4, d5, d6, d7, aH, af, bN, aI, bO int32
	var d8, d9, ea, eb, ec, ed, ee, aJ, ef, bP, aK, aL, aM, eg, bQ, eh int32
	var ei, v, ej, bR, ek, el, bS, aN, em, bT, en, eo, bU, bV, bW, ep int32
	var eq, er, es, et, eu, O, ev, ew, ex, bX, ey, aO, ez, aP, bY, ag int32
	var aQ, aR, aS, eA, eB, aT, ah, aU, aV, aW, aX, eC, eD, eE, P, eF int32
	var w, x, y, z, A, B, C, eG, eH, eI, eJ, eK, eL, r, eM, eN int32
	var eO int32
	s = 0
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	aY = l0
	aZ = l1
	a0 = s
	a1 = s
	a2 = s
	a3 = s
	a4 = s
m:
	cb = m.G1
	if cb == 2 {
		goto n
	}
	l = s
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	a7 = a0
	j = a3
q:
	f = aY
	n = aZ
	a8 = a7
	a9 = a1
	ba = a2
	Q = a4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto s
	}
	g = a8
	D = a9
	h = ba
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	R = D
	i = Q
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	o = R
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	S = n
z:
	cp = m.G1
	be = 0
	if base.B2i32(cp == be)|base.B2i32(l == be) != 0 {
		goto A
	}
	as = S
B:
	c5 = m.G1
	if c5 == 0 {
		P = as
		goto c
	}
	q = as
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	H = q
	U = g
	V = o
	W = h
E:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	X = f
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
I:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
	aE = H
K:
	dQ = m.G1
	if dQ == 0 {
		P = aE
		goto c
	}
	bJ = X
	bK = aE
	aF = U
	bL = V
	bM = W
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	aa = bJ
	K = bK
	L = aF
	ab = bL
	ac = bM
N:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	aG = aa
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	ad = aG
R:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
	aO = K
T:
	ez = m.G1
	if ez == 0 {
		P = aO
		goto c
	}
	aP = ad
	bY = aO
	ag = L
	aQ = ab
	aR = ac
	aS = i
U:
	eA = m.G1
	if eA == 0 {
		goto V
	}
	aT = aP
	ah = bY
	aU = ag
	aV = aQ
	aW = aR
	aX = aS
d:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	eE = m.G1
	if eE == 0 {
		goto Y
	}
	P = ah
c:
	eF = m.G1
	if eF == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = b4
	aZ = ca
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	goto m
b:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = C
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = B
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 28
	m.StepsLeft = b
	return 0
n:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	l = ch
	goto o
p:
	a5 = m.G0
	a6 = a5 - 32
	m.G0 = a6
	a7 = a5
	j = a6
	goto q
s:
	bb = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bb
	D = base.B2i32(uint32(bc-4) < 3)
	h = bc
	goto t
u:
	if D != 0 {
		aP = f
		bY = n
		ag = g
		aQ = D
		aR = h
		aS = Q
		goto U
	}
	if 8 < uint32(h) {
		aT = f
		ah = n
		aU = g
		aV = D
		aW = h
		aX = Q
		goto d
	}
	bd = int32(1) << (uint(h) % 32)
	R = bd
	i = bd & 137
	goto v
w:
	if i != 0 {
		bJ = f
		bK = n
		aF = g
		bL = R
		bM = h
		goto L
	}
	o = R & 260
	goto x
y:
	if o != 0 {
		q = n
		goto C
	}
	cn = base.B2i32(h != 1)
	if h != 1 {
		aT = f
		ah = cn
		aU = g
		aV = o
		aW = h
		aX = i
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(g+60)))
	S = co
	goto z
A:
	ai = 0
	cq = m.G1
	if cq == 2 {
		goto aa
	}
	p = f
	c = S
	bf = ai
ab:
	cy = m.G1
	if cy == 2 {
		goto ac
	}
	ak = ai
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	d = bf
	al = ai
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	bi = al
ah:
	cI = m.G1
	if cI == 0 {
		goto ai
	}
	an = p
aj:
	cL = m.G1
	bj = 0
	if base.B2i32(cL == bj)|base.B2i32(ak == bj) != 0 {
		goto ak
	}
	ao = c
al:
	cO = m.G1
	if cO == 0 {
		e = ao
		goto a
	}
	ap = an
	t = ao
am:
	cP = m.G1
	if cP == 0 {
		goto an
	}
	aq = ap
ao:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(ak == 1) != 0 {
		goto ap
	}
	bm = t
aq:
	e = bm
a:
	cU = m.G1
	if cU == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		w = f
		x = S
		y = g
		z = o
		A = h
		B = i
		C = 0
		goto b
	}
	as = bq
	goto B
aa:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	p = cv
	c = cw
	bf = cx
	goto ab
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bp
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	bq = 0
	goto e
ac:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ak = cE
	goto ad
ae:
	cG = m.G0
	bg = cG - 32
	m.G0 = bg
	d = bg
	al = base.B2i32(p == 0)
	goto af
ag:
	if al != 0 {
		e = c
		goto a
	}
	if p&3 != 0 {
		e = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if bh&30 != 2 {
		e = c
		goto a
	}
	bi = base.B2i32(bh&8195 != 8194)
	goto ah
ai:
	if bi != 0 {
		ap = p
		t = c
		goto am
	}
	T = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if T == 0 {
		e = c
		goto a
	}
	if T&3 != 0 {
		e = c
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if cJ&30 != 2 {
		e = c
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn6004(m, T, d+31)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if cK != 1 {
		e = c
		goto a
	}
	if am == 2 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = am
	goto aj
ak:
	m.StepsLeft = b - 1
	cM = Fn5170(m, 16940671, d)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		bn = an
		bo = c
		bp = 0
		goto f
	}
	ao = cM
	goto al
an:
	m.StepsLeft = b - 1
	bk = Fn6004(m, ap, d+31)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	if cQ != 1 {
		e = t
		goto a
	}
	if bk == 2 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	aq = d + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	cS = Fn5170(m, 16940751, aq)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cT = m.G1
	if cT == bl {
		bn = aq
		bo = t
		bp = bl
		goto f
	}
	bm = cS
	goto aq
ar:
	m.G0 = d + 32
	bq = e
	goto e
D:
	br = *(*int32)(unsafe.Add(a, uint32(g+112)))
	c7 = base.B2i32(br == 0)
	if br == 0 {
		at = q
		au = g
		av = o
		aw = c7
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+116)))
	c8 = base.B2i32(E == q)
	if E == q {
		at = q
		au = c8
		av = o
		aw = E
		goto g
	}
	bs = q
	bt = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	F = base.B2i32(c9 == 2) + bt
	G = *(*int32)(unsafe.Add(a, uint32(bu+112)))
	bv = base.B2i32(E != G)
	if E != G {
		bs = G
		bt = F
		goto as
	}
	bw = base.B2i32(2 <= F)
	if 2 <= F {
		aa = f
		K = G
		L = F
		ab = bv
		ac = bw
		goto N
	}
	at = G
	au = F
	av = bv
	aw = bw
g:
	H = at
	U = au
	V = av
	W = aw
	goto E
F:
	m.StepsLeft = b - 1
	db = Fn6579(m, f, H)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		w = f
		x = H
		y = U
		z = V
		A = W
		B = i
		C = bx
		goto b
	}
	X = db
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	goto I
J:
	Y = 0
	df = m.G1
	if df == 2 {
		goto at
	}
	ax = 16941433
	Z = j
	by = Y
	ay = Y
	bz = Y
au:
	dp = m.G1
	if dp == 2 {
		goto av
	}
	az = Y
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	aB = by
	aC = bz
ay:
	dx = m.G1
	bB = 0
	if base.B2i32(dx == bB)|base.B2i32(az == bB) != 0 {
		goto az
	}
	u = aB
aA:
	dA = m.G1
	if dA == 0 {
		goto aB
	}
	aD = ay
aC:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(az == 1) != 0 {
		goto aD
	}
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		w = X
		x = H
		y = U
		z = V
		A = W
		B = i
		C = 2
		goto b
	}
	aE = bI
	goto K
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(I)+16))
	do = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ax = dk
	Z = do
	by = dl
	ay = dm
	bz = dn
	goto au
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bH
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	bI = 0
	goto h
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	az = dv
	goto aw
ax:
	bA = m.G0
	aA = bA - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = Z
	aB = bA
	aC = aA
	goto ay
az:
	m.StepsLeft = b - 1
	dy = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bF = aB
		bG = ay
		bH = 0
		goto i
	}
	u = dy
	goto aA
aB:
	bC = u + 12
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dB&32 != 0 {
		goto aG
	}
	bD = bC
aH:
	aD = bD
	goto aC
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dC
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn5161(m, u, aD, ax, Z)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dE = m.G1
	if dE == bE {
		bF = u
		bG = aD
		bH = bE
		goto i
	}
	goto aE
aF:
	m.G0 = aC + 16
	bI = u
	goto h
M:
	dS = *(*int32)(unsafe.Add(a, uint32(aF+60)))
	P = dS
	goto c
O:
	m.StepsLeft = b - 1
	dU = Fn6579(m, aa, K)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		w = aa
		x = K
		y = L
		z = ab
		A = ac
		B = i
		C = 3
		goto b
	}
	aG = dU
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	ad = j + 16
	goto R
S:
	ae = 0
	dY = m.G1
	if dY == 2 {
		goto aI
	}
	aH = 16941447
	af = ad
	bN = ae
	aI = ae
	bO = ae
aJ:
	d8 = m.G1
	if d8 == 2 {
		goto aK
	}
	aJ = ae
aL:
	ef = m.G1
	if ef == 0 {
		goto aM
	}
	aL = bN
	aM = bO
aN:
	eg = m.G1
	bQ = 0
	if base.B2i32(eg == bQ)|base.B2i32(aJ == bQ) != 0 {
		goto aO
	}
	v = aL
aP:
	ej = m.G1
	if ej == 0 {
		goto aQ
	}
	aN = aI
aR:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aJ == 1) != 0 {
		goto aS
	}
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		w = ad
		x = K
		y = L
		z = ab
		A = ac
		B = i
		C = 4
		goto b
	}
	aO = bX
	goto T
aI:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aH = d3
	af = d7
	bN = d4
	aI = d5
	bO = d6
	goto aJ
k:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bW
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aM
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	bX = 0
	goto j
aK:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aJ = ee
	goto aL
aM:
	bP = m.G0
	aK = bP - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = af
	aL = bP
	aM = aK
	goto aN
aO:
	m.StepsLeft = b - 1
	eh = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bU = aL
		bV = aI
		bW = 0
		goto k
	}
	v = eh
	goto aP
aQ:
	bR = v + 12
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ek&32 != 0 {
		goto aV
	}
	bS = bR
aW:
	aN = bS
	goto aR
aV:
	el = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = el
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn5161(m, v, aN, aH, af)
	a = m.M
	b = m.StepsLeft
	bT = 1
	en = m.G1
	if en == bT {
		bU = v
		bV = aN
		bW = bT
		goto k
	}
	goto aT
aU:
	m.G0 = aM + 16
	bX = v
	goto j
V:
	eB = *(*int32)(unsafe.Add(a, uint32(ag+112)))
	f = aP
	n = eB
	a8 = ag
	a9 = aQ
	ba = aR
	Q = aS
	goto r
W:
	m.StepsLeft = b - 1
	Fn2330(m, 16855445, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		w = aT
		x = ah
		y = aU
		z = aV
		A = aW
		B = aX
		C = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = j + 32
	m.StepsLeft = b
	return P
}
func Fn6595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aR, aS, aT, aU, aV, z, aW, aX, aY, A, c, Y, aZ, a0, a1 int32
	var a2, a3, a4, a5, o, a6, Z, aa, a7, ab, ac, ad, p, a8, q, a9 int32
	var ae, ba, bb, bc, bd, be, af, bf, bg, ag, B, bh, bi, bj, bk, bl int32
	var bm, bn, ah, bo, bp, r, C, D, bq, ai, E, br, bs, bt, bu, bv int32
	var s, bw, bx, by, bz, F, G, aj, ak, bA, bB, bC, bD, bE, bF, bG int32
	var H, bH, bI, f, bJ, I, al, bK, t, j, d, J, bL, am, bM, bN int32
	var bO, an, bP, ao, K, L, bQ, bR, ap, bS, bT, aq, ar, as, bU, bV int32
	var bW, bX, bY, bZ, u, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var at, cb, cc, cd, ce, cf, g, cg, au, av, ch, aw, ax, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, ay, v, cr, cs, ct, cu, cv, w, cw, cx int32
	var cy, cz, N, O, az, aA, cA, cB, cC, cD, cE, cF, cG, P, cH, cI int32
	var h, cJ, Q, aB, cK, x, k, e, R, cL, aC, cM, cN, cO, aD, cP int32
	var aE, S, T, cQ, cR, aF, cS, cT, aG, aH, aI, cU, cV, cW, cX, cY int32
	var cZ, y, c0, c1, c2, c3, c4, c5, c6, c7, c8, aJ, c9, da, db, aK int32
	var U, aL, dc, aM, dd, de, df, dg, dh, di, dj, dk, aN, aO, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, aP, aQ, dw, dx, V, W, dy int32
	var dz, dA, dB, dC, dD, X, dE, dF, dG int32
	var l, n int64
	_, _, _ = bR, cR, dt
	i = 0
	aR = m.G1
	if aR == 2 {
		goto j
	}
	A = l0
	c = l1
	Y = i
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	o = i
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	ac = i
	ad = i
	p = Y
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	q = A
q:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(o == ae) != 0 {
		goto r
	}
s:
	cf = m.G1
	if cf == 0 {
		goto a
	}
	g = q
t:
	cg = m.G1
	if cg != 0 {
		goto u
	}
	au = 32
	av = base.B2i32(g&au == 0) & int32(uint32(c&au)>>5)
v:
	ch = m.G1
	if av|ch == 0 {
		goto w
	}
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
z:
	da = m.G1
	if da == 0 {
		goto a
	}
A:
	db = m.G1
	if db == 0 {
		goto B
	}
C:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
a:
	ds = m.G1
	if ds == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = aW
	c = aX
	Y = aY
	goto k
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = W
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	m.StepsLeft = b
	return
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	o = a5
	goto m
n:
	Z = 213887
	aa = c & Z
	a7 = *(*int32)(unsafe.Add(a, _consts[100]))
	ab = a7 & Z
	ac = base.B2i32(aa&(ab^-1) == 0)
	ad = ab
	p = aa
	goto o
p:
	if ac != 0 {
		g = A
		goto t
	}
	q = ad | p
	goto q
r:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	ag = 0
	B = q
H:
	bh = m.G1
	if bh == 2 {
		goto I
	}
	ah = i
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
	C = ag
	D = B
L:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(ah == ai) != 0 {
		goto M
	}
N:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
c:
	ce = m.G1
	if ce == 1 {
		V = q
		W = 0
		goto b
	}
	goto s
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	bg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = bg
	B = bf
	goto H
P:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = C
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto c
I:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ah = bn
	goto J
K:
	bp = m.G0
	r = bp - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	C = r
	D = r + 12
	goto L
M:
	E = 0
	br = m.G1
	if br == 2 {
		goto Q
	}
	F = 2407
	G = D
	aj = E
	ak = E
R:
	bA = m.G1
	if bA == 2 {
		goto S
	}
	H = E
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	t = F
	j = G
	d = aj
	J = ak
V:
	bL = m.G1
	am = 0
	if base.B2i32(bL == am)|base.B2i32(H == am) != 0 {
		goto W
	}
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	K = t
	L = j
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(H == 1) != 0 {
		goto aa
	}
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
d:
	b3 = m.G1
	if b3 == 1 {
		goto P
	}
	goto N
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	by = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = bw
	G = bx
	aj = by
	ak = bz
	goto R
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = as
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	goto d
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	H = bG
	goto T
U:
	bI = m.G0
	f = bI + -64
	m.G0 = f
	bJ = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int32)(unsafe.Add(a, uint32(bJ+552)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	al = I + 12
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	t = bK
	j = al
	d = f
	J = I
	goto V
W:
	m.StepsLeft = b - 1
	Fn2733(m, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aq = t
		ar = j
		as = 0
		goto e
	}
	goto X
Y:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	an = 16
	bP = bO | an
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bP)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(base.B2i32(t&an == 0))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = l
	ao = d + 4
	K = ao
	L = ao
	goto Z
aa:
	m.StepsLeft = b - 1
	bR = Fn2457(m, 1836, K, 1837, L)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bS = m.G1
	if bS == ap {
		aq = K
		ar = L
		as = ap
		goto e
	}
	goto ab
ac:
	m.G0 = d - -64
	goto d
O:
	m.G0 = C + 16
	goto c
u:
	av = p
	goto v
w:
	aw = 64
	ax = 0
	if base.B2i32(g&aw == ax)&int32(uint32(c&aw)>>6) == ax {
		goto A
	}
	goto x
y:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	ay = 0
ae:
	if base.B2i32(cj == 0)|base.B2i32(ay == 0) != 0 {
		goto af
	}
f:
	aJ = 1
	c9 = m.G1
	if c9 == aJ {
		V = g
		W = aJ
		goto b
	}
	goto z
ag:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ay = cq
	goto ae
af:
	v = 0
	cr = m.G1
	if cr == 2 {
		goto ah
	}
	N = 2405
	O = v
	az = v
	aA = v
ai:
	cA = m.G1
	if cA == 2 {
		goto aj
	}
	P = v
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	x = N
	k = O
	e = az
	R = aA
am:
	cL = m.G1
	aC = 0
	if base.B2i32(cL == aC)|base.B2i32(P == aC) != 0 {
		goto an
	}
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	S = x
	T = k
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(P == 1) != 0 {
		goto ar
	}
as:
	cT = m.G1
	if cT == 0 {
		goto at
	}
g:
	c3 = m.G1
	if c3 == 1 {
		goto ag
	}
	goto f
ah:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	N = cw
	O = cx
	az = cy
	aA = cz
	goto ai
h:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aI
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	goto g
aj:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	P = cG
	goto ak
al:
	cI = m.G0
	h = cI + -64
	m.G0 = h
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = *(*int32)(unsafe.Add(a, uint32(cJ+552)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	aB = Q + 12
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	x = cK
	k = aB
	e = h
	R = Q
	goto am
an:
	m.StepsLeft = b - 1
	Fn2733(m, R)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aG = x
		aH = k
		aI = 0
		goto h
	}
	goto ao
ap:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aD = 16
	cP = cO | aD
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cP)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(base.B2i32(x&aD == 0))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = n
	aE = e + 4
	S = aE
	T = aE
	goto aq
ar:
	m.StepsLeft = b - 1
	cR = Fn2457(m, 1836, S, 1837, T)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cS = m.G1
	if cS == aF {
		aG = S
		aH = T
		aI = aF
		goto h
	}
	goto as
at:
	m.G0 = e - -64
	goto g
B:
	aK = 16
	U = 0
	aL = 8
	if base.B2i32(g&aK == U)&int32(uint32(c&aK)>>4)|base.B2i32(g&aL == U)&int32(uint32(c&aL)>>3) == U {
		goto a
	}
	goto C
D:
	aM = 0
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto au
	}
	aN = aM
av:
	if base.B2i32(dd == aM)|base.B2i32(aN == 0) != 0 {
		goto aw
	}
i:
	dr = m.G1
	if dr == 1 {
		V = g
		W = 2
		goto b
	}
	goto a
ax:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aO
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	goto i
au:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aN = dk
	goto av
aw:
	aO = 0
	m.StepsLeft = b - 1
	Fn2732(m, 2406, aO)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto ax
	}
	goto i
E:
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	dt = 18602760
	du = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = c | du
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = *(*int32)(unsafe.Add(a, uint32(dv+552)))
	*(*int32)(unsafe.Add(a, uint32(aP+16))) = c & 133169152
	aQ = aP + 12
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	dx = dw&65023 | int32(uint32(c)>>11)&512
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(dx)
	goto F
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aV, aW, aX, aY, aZ, g, a0, a1, a2, a3, a4, a5, a6, a7, d int32
	var f, c, ar, as, F, G, q, a8, a9, ba, bb, bc, bd, be, o, bf int32
	var bg, H, bh, I, bi, at, J, bj, ad, p, au, av, aw, ax, ae, ay int32
	var az, aA, af, aB, aC, bk, r, aD, aE, aF, j, ag, k, bl, bm, K int32
	var bn, aG, bo, bp, L, bq, s, aH, br, N, ah, ai, bs, bt, aI, bu int32
	var O, bv, bw, aJ, t, P, u, bx, by, Q, bz, bA, bB, R, bC, aK int32
	var aL, l, aj, ak, bD, S, aM, e, aN, T, bE, bF, U, h, bG, bH int32
	var bI, V, bJ, v, bK, W, X, bL, bM, bN, Y, bO, bP, aO, al, am int32
	var Z, bQ, aa, bR, aP, ab, an, bS, bT, aQ, w, aR, bU, ao, aS, ap int32
	var aq, aT, aU, ac, bV, x, y, z, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, i, b2, b3, b4 int32
	n = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	d = l0
	f = l1
	c = l2
	ar = n
	as = n
	F = n
	G = n
	q = n
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	o = n
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	j = c
	ag = ar
	k = as
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	K = ag
p:
	bn = m.G1
	aG = 0
	if base.B2i32(bn == aG)|base.B2i32(o == aG) != 0 {
		goto q
	}
	L = K
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	N = L
	ah = F
	ai = G
t:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	O = N
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	aJ = ah
x:
	t = O
	P = aJ
	u = ai
e:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	Q = j
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	R = q
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	l = d
	aj = f
	ak = Q
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	S = P
F:
	aM = aj
	e = ak
	aN = t
	T = u
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto H
	}
	U = aM
	h = aN
I:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	V = U
K:
	bJ = m.G1
	if bJ == 0 {
		goto L
	}
	W = V
	X = T
M:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 4) != 0 {
		goto N
	}
	Y = W
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	aO = h
Q:
	al = Y
	am = aO
	Z = X
f:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
	aP = e
S:
	ab = aP
	an = Z
g:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	aQ = an
U:
	w = ab
	aR = aQ
V:
	bU = m.G1
	if bU == 0 {
		goto W
	}
	aU = w
X:
	ac = aU
d:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a0
	f = a7
	c = a1
	ar = a2
	as = a3
	F = a4
	G = a5
	q = a6
	goto j
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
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
	o = be
	goto l
m:
	if c&3 == 0 {
		p = c
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 0 {
		goto Z
	}
	H = c + 1
	if H&3 == 0 {
		p = H
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bh == 0 {
		r = H
		goto c
	}
	I = c + 2
	if I&3 == 0 {
		p = I
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bi == 0 {
		r = I
		goto c
	}
	at = 3
	J = c + at
	if J&at == 0 {
		p = J
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bj == 0 {
		r = J
		goto c
	}
	ad = c + 4
	if ad&3 != 0 {
		r = ad
		goto c
	}
	p = ad
b:
	au = p - 5
	av = p - 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	ax = au + aw
	ae = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = ae
		goto aa
	}
	aA = ax
	af = ae
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bk != 0 {
		aA = aC
		af = af + aB
		goto ab
	}
	r = aC
c:
	aD = r - c
ac:
	m.StepsLeft = b - 1
	aE = Fn6768(m, c, aD+c)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto ad
	}
	aF = 0
	j = aF
	ag = base.B2i32(f == aF)
	k = aE
	goto n
Z:
	aD = 0
	goto ac
ad:
	m.StepsLeft = b
	return -1
o:
	if ag != 0 {
		ac = j
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	K = bm
	goto p
q:
	m.StepsLeft = b - 1
	bo = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = d
		y = f
		z = j
		A = K
		B = F
		C = G
		D = q
		E = 0
		goto a
	}
	L = bo
	goto r
s:
	if L != 0 {
		t = L
		P = F
		u = G
		goto e
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aH = base.B2i32(s == 95)
	if s == 95 {
		t = 1
		P = s
		u = aH
		goto e
	}
	if 0 <= s {
		ac = j
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	N = br
	ah = s
	ai = aH
	goto t
u:
	m.StepsLeft = b - 1
	bt = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bu = m.G1
	if bu == aI {
		x = d
		y = f
		z = j
		A = N
		B = ah
		C = ai
		D = q
		E = aI
		goto a
	}
	O = bt
	goto v
w:
	bw = base.B2i32(O == 0)
	if O == 0 {
		ac = j
		goto d
	}
	aJ = bw
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Q = by
	goto z
A:
	m.StepsLeft = b - 1
	bA = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		x = d
		y = f
		z = Q
		A = t
		B = P
		C = u
		D = q
		E = 2
		goto a
	}
	R = bA
	goto B
C:
	aK = d + t
	aL = d + f
	l = aL
	aj = base.B2i32(uint32(aL) <= uint32(aK))
	ak = aK
	goto D
E:
	if aj != 0 {
		ab = ak
		an = u
		goto g
	}
	S = k + 8
	goto F
H:
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	U = bF
	h = l - e
	goto I
J:
	m.StepsLeft = b - 1
	bH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		x = l
		y = U
		z = e
		A = h
		B = S
		C = T
		D = R
		E = 3
		goto a
	}
	V = bH
	goto K
L:
	if V != 0 {
		al = V
		am = h
		Z = T
		goto f
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if v == 95 {
		al = 1
		am = h
		Z = v
		goto f
	}
	if 0 <= v {
		w = e
		aR = v
		goto V
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	W = bK
	X = v
	goto M
N:
	m.StepsLeft = b - 1
	bM = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		x = l
		y = W
		z = e
		A = h
		B = S
		C = X
		D = R
		E = 4
		goto a
	}
	Y = bM
	goto O
P:
	bP = base.B2i32(Y == 0)
	if Y == 0 {
		ab = e
		an = X
		goto g
	}
	aO = bP
	goto Q
R:
	aa = al + e
	bR = base.B2i32(uint32(aa) < uint32(l))
	if uint32(aa) < uint32(l) {
		aM = bR
		e = aa
		aN = am
		T = Z
		goto G
	}
	aP = aa
	goto S
T:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aQ = bT
	goto U
W:
	if R != 0 {
		goto ae
	}
	ao = 1
af:
	aS = aR & 255
	switch aS - 61 {
	case 0, 2:
		goto ag
	case 1:
		ap = ao
		aq = w
		goto h
	default:
	}
	if aS != 33 {
		ap = ao
		aq = w
		goto h
	}
ag:
	ap = 3
	aq = w + 1
h:
	if l == aq {
		goto ah
	}
	aT = 0
ai:
	aU = aT
	goto X
ae:
	ao = 2
	goto af
ah:
	aT = ap
	goto ai
Y:
	m.StepsLeft = b
	return ac
}
func Fn7228(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, t, Q, R, S, T, U, V, W, aQ, aR, u, d, e, v, X int64
	var w, Y, x, Z, y, aa, ab, aS, aT, ac, aU, ad, z, ae, aV, i int64
	var af, ag, ah, ai, aj, j, A, B, C, ak, aW, aX, al, D, am, o int64
	var E, F, an, ao, aY, aZ, G, p, H, ap, aq, ar, I, J, K, a0 int64
	var a1, g, h int64
	var a2, b, as, at, au, av, k, aw, ax, ay, az, L, aA, aB, aC, aD int32
	var aE, N, l, aF, aG, aH, aI, aJ, O, n, aK, q, r, aL, aM, P int32
	var aN, aO, s, aP int32
	f = 0
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	t = l4 & 9223372036854775807
	Q = 9223090561878065152
	if t == Q {
		goto i
	}
	as = base.B2i32(uint64(Q) < uint64(t))
j:
	if as != 0 {
		av = 1
		goto k
	}
	if l3|f|(t|0) == 0 {
		goto l
	}
	if 0 <= l4&f {
		goto m
	}
	if l4 == f {
		goto n
	}
	au = base.B2i32(f < l4)
o:
	if au != 0 {
		goto p
	}
	av = base.B2i32(l3^f|(l4^f) != 0)
k:
	k = av
b:
	if k == 0 {
		goto e
	}
	R = l4 & 9223372036854775807
	S = 9223090561878065152
	if R == S {
		goto q
	}
	aw = base.B2i32(uint64(S) < uint64(R))
r:
	T = l4 & 9223372036854775807
	U = 9223090561878065152
	if T == U {
		goto s
	}
	ax = base.B2i32(uint64(U) < uint64(T))
t:
	if aw|ax != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	az = 32767
	L = ay & az
	if L != az {
		goto u
	}
e:
	m.StepsLeft = a - 1
	Fn7314(m, b+16, l1, l2, l3, l4)
	c = m.M
	a = m.StepsLeft
	V = *(*int64)(unsafe.Add(c, uint32(b)+16))
	W = *(*int64)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn7310(m, b, V, W, V, W)
	c = m.M
	a = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(c, uint32(b)+8))
	aR = *(*int64)(unsafe.Add(c, uint32(b)))
	g = aQ
	h = aR
a:
	*(*int64)(unsafe.Add(c, uint32(l0))) = h
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = g
	m.G0 = b + 128
	m.StepsLeft = a
	return
u:
	u = 9223372036854775807
	d = l2 & u
	e = l4 & u
	aA = 1
	v = d & u
	X = 9223090561878065152
	if v == X {
		goto v
	}
	aB = base.B2i32(uint64(X) < uint64(v))
w:
	if aB != 0 {
		N = aA
		goto f
	}
	w = e & 9223372036854775807
	Y = 9223090561878065152
	if w == Y {
		goto x
	}
	aC = base.B2i32(uint64(Y) < uint64(w))
y:
	if aC != 0 {
		N = aA
		goto f
	}
	if l1|l3|(v|w) == 0 {
		goto z
	}
	if 0 <= d&e {
		goto A
	}
	if d == e {
		goto B
	}
	aE = base.B2i32(e < d)
C:
	if aE != 0 {
		goto D
	}
	N = base.B2i32(l1^l3|(d^e) != 0)
f:
	l = N
c:
	if l <= 0 {
		goto E
	}
	aK = base.I32_wrap_i64(int64(uint64(l4)>>48)) & 32767
	if L != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn7314(m, b+96, l1, d, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ac = *(*int64)(unsafe.Add(c, uint32(b)+104))
	aU = *(*int64)(unsafe.Add(c, uint32(b)+96))
	q = base.I32_wrap_i64(int64(uint64(ac)>>48)) - 120
	ad = ac
	z = aU
G:
	if aK == 0 {
		goto H
	}
	i = l3
	r = aK
	af = e
I:
	ag = 281474976710655
	ah = 281474976710656
	ai = af&ag | ah
	aj = ad&ag | ah
	if r < q {
		goto J
	}
	o = z
	P = q
	E = aj
K:
	F = E - ai - base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(i)))
	if F < 0 {
		goto L
	}
	an = o - i
	if F|an != 0 {
		G = an
		p = F
		goto g
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn7314(m, b+48, l1, l2, ao, ao)
	c = m.M
	a = m.StepsLeft
	aY = *(*int64)(unsafe.Add(c, uint32(b)+56))
	aZ = *(*int64)(unsafe.Add(c, uint32(b)+48))
	g = aY
	h = aZ
	goto a
i:
	as = base.B2i32(l3 != f)
	goto j
l:
	k = 0
	goto b
m:
	if l4 == f {
		goto M
	}
	at = base.B2i32(l4 < f)
N:
	if at != 0 {
		goto O
	}
	k = base.B2i32(l3^f|(l4^f) != 0)
	goto b
M:
	at = base.B2i32(uint64(l3) < uint64(f))
	goto N
O:
	k = -1
	goto b
n:
	au = base.B2i32(uint64(f) < uint64(l3))
	goto o
p:
	k = -1
	goto b
q:
	aw = base.B2i32(l3 != 0)
	goto r
s:
	ax = base.B2i32(l3 != 0)
	goto t
v:
	aB = base.B2i32(l1 != 0)
	goto w
x:
	aC = base.B2i32(l3 != 0)
	goto y
z:
	l = 0
	goto c
A:
	if d == e {
		goto P
	}
	aD = base.B2i32(d < e)
Q:
	if aD != 0 {
		goto R
	}
	l = base.B2i32(l1^l3|(d^e) != 0)
	goto c
P:
	aD = base.B2i32(uint64(l1) < uint64(l3))
	goto Q
R:
	l = -1
	goto c
B:
	aE = base.B2i32(uint64(l3) < uint64(l1))
	goto C
D:
	l = -1
	goto c
E:
	aF = 1
	x = d & 9223372036854775807
	Z = 9223090561878065152
	if x == Z {
		goto S
	}
	aG = base.B2i32(uint64(Z) < uint64(x))
T:
	if aG != 0 {
		O = aF
		goto h
	}
	y = e & 9223372036854775807
	aa = 9223090561878065152
	if y == aa {
		goto U
	}
	aH = base.B2i32(uint64(aa) < uint64(y))
V:
	if aH != 0 {
		O = aF
		goto h
	}
	if l1|l3|(x|y) == 0 {
		goto W
	}
	if 0 <= d&e {
		goto X
	}
	if d == e {
		goto Y
	}
	aJ = base.B2i32(e < d)
Z:
	if aJ != 0 {
		goto aa
	}
	O = base.B2i32(l1^l3|(d^e) != 0)
h:
	n = O
d:
	if n != 0 {
		goto ab
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn7314(m, b+112, l1, l2, ab, ab)
	c = m.M
	a = m.StepsLeft
	aS = *(*int64)(unsafe.Add(c, uint32(b)+120))
	aT = *(*int64)(unsafe.Add(c, uint32(b)+112))
	g = aS
	h = aT
	goto a
S:
	aG = base.B2i32(l1 != 0)
	goto T
U:
	aH = base.B2i32(l3 != 0)
	goto V
W:
	n = 0
	goto d
X:
	if d == e {
		goto ac
	}
	aI = base.B2i32(d < e)
ad:
	if aI != 0 {
		goto ae
	}
	n = base.B2i32(l1^l3|(d^e) != 0)
	goto d
ac:
	aI = base.B2i32(uint64(l1) < uint64(l3))
	goto ad
ae:
	n = -1
	goto d
Y:
	aJ = base.B2i32(uint64(l3) < uint64(l1))
	goto Z
aa:
	n = -1
	goto d
ab:
	g = l2
	h = l1
	goto a
F:
	q = L
	ad = d
	z = l1
	goto G
H:
	m.StepsLeft = a - 1
	Fn7314(m, b+80, l3, e, 0, 4645181540655955968)
	c = m.M
	a = m.StepsLeft
	ae = *(*int64)(unsafe.Add(c, uint32(b)+88))
	aV = *(*int64)(unsafe.Add(c, uint32(b)+80))
	i = aV
	r = base.I32_wrap_i64(int64(uint64(ae)>>48)) - 120
	af = ae
	goto I
J:
	j = z
	aL = q
	A = aj
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A - ai - base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i)))
	if 0 <= B {
		goto ag
	}
	al = j
	D = A<<1 | int64(uint64(j)>>63)
ah:
	am = al << 1
	aM = aL - 1
	if r < aM {
		j = am
		aL = aM
		A = D
		goto af
	}
	o = am
	P = r
	E = D
	goto K
ag:
	C = j - i
	if B|C != 0 {
		al = C
		D = B<<1 | int64(uint64(C)>>63)
		goto ah
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn7314(m, b+32, l1, l2, ak, ak)
	c = m.M
	a = m.StepsLeft
	aW = *(*int64)(unsafe.Add(c, uint32(b)+40))
	aX = *(*int64)(unsafe.Add(c, uint32(b)+32))
	g = aW
	h = aX
	goto a
g:
	if uint64(p) <= 281474976710655 {
		goto ai
	}
	J = G
	s = P
	K = p
aj:
	aP = ay & 32768
	if s <= 0 {
		goto ak
	}
	g = K&281474976710655 | base.I64_extend_i32_u(s|aP)<<48
	h = J
	goto a
L:
	G = o
	p = E
	goto g
ai:
	H = G
	aN = P
	ap = p
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = aN - 1
	aq = 1
	ar = H << (uint(aq) % 64)
	I = int64(uint64(H)>>63) | ap<<(uint(aq)%64)
	if uint64(I) < 281474976710656 {
		H = ar
		aN = aO
		ap = I
		goto al
	}
	J = ar
	s = aO
	K = I
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn7314(m, b - -64, J, K&281474976710655|base.I64_extend_i32_u(s+120|aP)<<48, 0, 4577627546245398528)
	c = m.M
	a = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(c, uint32(b)+72))
	a1 = *(*int64)(unsafe.Add(c, uint32(b)+64))
	g = a0
	h = a1
	goto a
}
