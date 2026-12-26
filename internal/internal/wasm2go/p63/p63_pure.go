package p63

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p53"
	"math"
	"unsafe"
)

func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ae, af, ag, ah, ai, p, aj, ak, al, am, an, d, q, x, V int32
	var W, ao, ap, aq, ar, as, at, au, e, av, aw, X, ax, y, r, ay int32
	var Y, O, az, aA, c, aB, z, aC, aD, P, n, s, aE, aF, f, g int32
	var Q, aG, aH, Z, aI, A, aJ, aK, B, aL, aM, aN, R, aO, o, aP int32
	var aQ, C, aR, aa, aS, aT, S, aU, T, aV, aW, D, aX, ab, aY, aZ int32
	var ac, E, t, F, a0, a1, a2, U, a3, u, G, H, I, a4, ad, a5 int32
	var a6, J, K, v, L, a7, a8, a9, h, i, j, k, l, ba, bb, bc int32
	var bd, be, bf, w, bg, bh, bi int32
	N = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	d = l0
	q = l1
	x = l2
	V = N
	W = N
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	e = N
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	y = V
	r = W
j:
	ay = m.G1
	Y = 0
	if base.B2i32(ay == Y)|base.B2i32(e == Y) != 0 {
		goto k
	}
	c = x
l:
	aB = m.G1
	if aB != 0 {
		goto m
	}
	z = base.B2i32(d < 0)
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	f = d
	g = q
	Q = z
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	A = Q
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	B = A
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	R = B
v:
	aO = m.G1
	if aO != 0 {
		goto w
	}
	o = base.B2i32(R == 0)
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	C = g
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	S = C
B:
	aU = m.G1
	if aU == 0 {
		E = f
		t = S
		F = o
		goto c
	}
	T = S
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	D = f
E:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	ac = T
G:
	E = D
	t = ac
	F = o
c:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
	U = c
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	u = E
	G = t
	H = U
	I = F
d:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 6) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
	J = u
	K = G
	v = H
	L = I
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 7) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aj
	q = an
	x = ak
	V = al
	W = am
	goto f
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	m.StepsLeft = b
	return 0
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	e = au
	goto h
i:
	aw = m.G0
	X = aw - 16
	m.G0 = X
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ax
	r = X
	goto j
k:
	O = 0
	m.StepsLeft = b - 1
	az = Fn5050(m, x, y, O, O)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = d
		i = q
		j = x
		k = y
		l = O
		goto a
	}
	c = az
	goto l
m:
	z = y
	goto n
o:
	if z != 0 {
		u = d
		G = q
		H = c
		I = z
		goto d
	}
	if d == 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	P = base.B2i32(d == 1)
	n = aD
R:
	s = base.B2i32(P == 0)
	if P == 0 {
		u = d
		G = n
		H = c
		I = s
		goto d
	}
	if c == 0 {
		J = d
		K = n
		v = c
		L = s
		goto b
	}
	if c&3 != 0 {
		J = d
		K = n
		v = c
		L = s
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 5 {
		J = d
		K = n
		v = c
		L = s
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aF
	g = n
	Q = s
	goto p
Q:
	P = 1
	n = 2
	goto R
q:
	m.StepsLeft = b - 1
	aH = Fn2825(m, g, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aI = m.G1
	if aI == Z {
		h = f
		i = g
		j = c
		k = Q
		l = Z
		goto a
	}
	A = aH
	goto r
s:
	if A != 0 {
		E = f
		t = g
		F = A
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aK
	goto t
u:
	m.StepsLeft = b - 1
	aM = Fn2825(m, g, B)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = f
		i = g
		j = c
		k = B
		l = 2
		goto a
	}
	R = aM
	goto v
w:
	o = R
	goto x
y:
	if o != 0 {
		T = g
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	C = aQ
	goto z
A:
	aa = 1
	m.StepsLeft = b - 1
	aS = Fn5050(m, f, C, aa, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == aa {
		h = f
		i = C
		j = c
		k = o
		l = 3
		goto a
	}
	S = aS
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aW
	goto E
F:
	ab = 0
	m.StepsLeft = b - 1
	aY = Fn2836(m, ab, ab, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = D
		i = T
		j = c
		k = o
		l = 4
		goto a
	}
	ac = aY
	goto G
H:
	m.StepsLeft = b - 1
	a1 = Fn141(m, t, c, 86, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = E
		i = t
		j = c
		k = F
		l = 5
		goto a
	}
	U = a1
	goto I
J:
	m.G0 = r + 16
	m.StepsLeft = b
	return U
K:
	ad = 1
	m.StepsLeft = b - 1
	Fn4903(m, u, 0, ad)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == ad {
		h = u
		i = G
		j = H
		k = I
		l = 6
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn1019(m, v, 5)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = J
		i = K
		j = v
		k = L
		l = 7
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aB, aC, aD, aE, aF, g, aG, aH, aI, aJ, aK, aL, c, V, I int32
	var h, W, J, aM, aN, aO, aP, aQ, aR, aS, k, aT, aU, X, o, d int32
	var aV, Y, Z, K, p, aa, ab, aW, q, aX, r, ac, aY, ad, s, t int32
	var e, u, aZ, ae, a0, af, a1, a2, a3, ag, L, a4, a5, a6, ah, v int32
	var l, n, a7, a8, w, a9, ai, ba, aj, bb, x, bc, bd, N, be, bf int32
	var bg, bh, bi, O, bj, bk, bl, y, ak, al, bm, bn, bo, bp, bq, br int32
	var bs, am, bt, an, z, f, bu, ao, P, Q, R, bv, ap, bw, bx, A int32
	var by, bz, aq, ar, as, bA, at, bB, au, bC, bD, bE, bF, bG, bH, S int32
	var bI, bJ, bK, av, bL, T, bM, bN, bO, U, bP, aw, B, i, ax, ay int32
	var bQ, bR, bS, bT, az, aA, bU, bV, bW, bX, C, D, E, F, G, bY int32
	var bZ, b0, b1, b2, b3, j, b4, b5, b6 int32
	H = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	c = l0
	V = l1
	I = l2
	h = l3
	W = H
	J = H
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	k = H
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	o = V
	d = W
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	s = o
	t = I
	e = h
	u = J
l:
	aZ = m.G1
	if u != 0 {
		goto m
	}
	ae = 1
n:
	if ae != 0 {
		goto o
	}
	L = s
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	ah = L
	v = t
	l = e
	n = u
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	w = ah
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	x = w
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	T = x
z:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d
	if U == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aw
	i = U
	ax = base.B2i32(uint32(U) <= uint32(bP-aw))
B:
	if ax != 0 {
		goto C
	}
	ay = 1
D:
	if ay != 0 {
		goto E
	}
	aA = B
F:
	bU = m.G1
	if bU == 0 {
		goto G
	}
a:
	bX = m.G1
	if bX == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aG
	V = aL
	I = aH
	h = aI
	W = aJ
	J = aK
	goto f
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = G
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = aS
	goto h
i:
	aU = m.G0
	X = aU - 32
	m.G0 = X
	o = base.B2i32(h&1 == 0)
	d = X
	goto j
k:
	if o != 0 {
		ah = o
		v = I
		l = h
		n = J
		goto r
	}
	Y = h >> 1
	Z = h >> 31
	K = 19
	p = Y ^ Z - Z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 10
	ab = base.I32_div_u_s(p, aa)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p-ab*aa)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(K+d))) = uint8(aW)
	q = K - 1
	if 9 < uint32(p) {
		K = q
		p = ab
		goto J
	}
	if Y < 0 {
		goto K
	}
	r = q
L:
	if r == 19 {
		goto a
	}
	ac = 19 - r
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ad
	t = r
	e = ac
	u = base.B2i32(uint32(ac) <= uint32(aY-ad))
	goto l
K:
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(aX)
	r = q - 1
	goto L
m:
	ae = aZ
	goto n
o:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(k == af) != 0 {
		goto M
	}
N:
	a2 = m.G1
	if a2 != 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = a3
P:
	L = ag
	goto p
M:
	m.StepsLeft = b - 1
	Fn85(m, c, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = s
		D = t
		E = e
		F = u
		G = 0
		goto b
	}
	goto N
O:
	ag = s
	goto P
q:
	if e != 0 {
		goto Q
	}
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + a6
	goto a
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, a5+L, t+d+1, e)
	goto R
s:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = a8
	goto t
u:
	ai = 0
	m.StepsLeft = b - 1
	ba = Fn5050(m, l, w, ai, ai)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bb = m.G1
	if bb == aj {
		C = w
		D = v
		E = l
		F = n
		G = aj
		goto b
	}
	x = ba
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	goto x
y:
	N = 0
	be = m.G1
	if be == 2 {
		goto S
	}
	y = d
	ak = N
	al = N
T:
	bm = m.G1
	if bm == 2 {
		goto U
	}
	am = N
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	z = ak
	f = al
X:
	bu = m.G1
	if bu == 0 {
		goto Y
	}
	R = z
Z:
	bv = m.G1
	ap = 0
	if base.B2i32(bv == ap)|base.B2i32(am == ap) != 0 {
		goto aa
	}
	A = f
ab:
	by = m.G1
	if by == 0 {
		goto ac
	}
	aq = R
ad:
	ar = aq
	as = A
ae:
	bA = m.G1
	if bA == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		C = x
		D = v
		E = l
		F = n
		G = 2
		goto b
	}
	T = av
	goto z
S:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	y = bj
	ak = bl
	al = bk
	goto T
ag:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	av = 0
	goto c
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	am = bs
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	z = base.B2i32(an == 0)
	f = an
	goto X
Y:
	if z != 0 {
		Q = z
		goto d
	}
	ao = f & 3
	if ao != 0 {
		Q = ao
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&31 == 5 {
		ar = P
		as = f
		goto ae
	}
	Q = P
d:
	R = Q
	goto Z
aa:
	m.StepsLeft = b - 1
	bw = Fn2845(m, f, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ag
	}
	A = bw
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = bz
	goto ad
af:
	at = as + 12
	if ar&8192 != 0 {
		goto ah
	}
	au = at
ai:
	av = au
	goto c
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bB
	goto ai
A:
	B = v
	i = l
	ax = n
	goto B
C:
	ay = bM
	goto D
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 3) != 0 {
		goto aj
	}
ak:
	bS = m.G1
	if bS != 0 {
		goto al
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = bT
am:
	aA = az
	goto F
aj:
	m.StepsLeft = b - 1
	Fn85(m, c, i)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		C = T
		D = B
		E = i
		F = n
		G = 3
		goto b
	}
	goto ak
al:
	az = B
	goto am
G:
	if i != 0 {
		goto an
	}
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + bW
	goto a
an:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, bV+aA, T, i)
	goto ao
H:
	m.G0 = d + 32
	goto I
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var c, f, d, O, aa, ab, l, ac, h, bc, bd, be, bf, bg, bh, bi int32
	var p, bj, P, ad, ae, bk, af, ag, u, Q, q, bl, ah, bm, bn, n int32
	var bo, bp, i, ai, bq, R, br, bs, bt, bu, bv, aj, bw, bx, j, ak int32
	var by, bz, bA, bB, bC, bD, bE, al, bF, bG, am, bH, an, S, bI, bJ int32
	var ao, bK, ap, bL, bM, aq, bN, bO, ar, bP, bQ, bR, bS, as, at, bT int32
	var au, av, bU, aw, ax, bV, bW, bX, bY, bZ, b0, b1, b2, ay, b3, b4 int32
	var b5, az, b6, b7, b8, b9, r, v, ca, cb, cc, w, aA, aB, aC, s int32
	var aD, x, t, aE, cd, T, o, y, ce, U, V, cf, cg, z, ch, aF int32
	var aG, aH, W, aI, aJ, aK, A, B, C, D, E, ci, aL, aM, aN, aO int32
	var aP, aQ, aR, cj, aS, ck, cl, cm, cn, co, aT, cp, cq, X, aU, cr int32
	var cs, ct, cu, cv, cw, cx, aV, cy, cz, F, cA, Y, Z, cB, aW, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, aX, cK, cL, cM, cN, cO, G, H, I int32
	var J, K, L, N, cP, cQ, cR, cS, cT, cU, g, cV, cW, cX int32
	k = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	c = l0
	f = l1
	d = l2
	O = k
	aa = k
	ab = k
	l = k
	ac = k
	h = k
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	p = k
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	u = aa
	Q = ab
	q = ac
j:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(p == ah) != 0 {
		goto k
	}
	n = O
l:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto m
	}
	i = base.B2i32(d < 33)
n:
	if i != 0 {
		goto o
	}
	ai = 1
p:
	if ai != 0 {
		goto q
	}
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	aA = u
	aB = i
	aC = l
t:
	s = f
	aD = aA
	x = aB
	t = aC
	aE = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto v
	}
	o = aD
	y = aE
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	V = y
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
A:
	z = V
d:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	aI = s
	aJ = x
	aK = t
C:
	A = aI
	B = o
	C = aJ
	D = aK
	E = z
c:
	ci = m.G1
	if ci == 0 {
		goto D
	}
	aN = A
	aO = B
	aP = C
	aQ = D
	aR = E
E:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 3) != 0 {
		goto F
	}
G:
	cO = m.G1
	if cO == 0 {
		goto H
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
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = a3
	f = a4
	d = a5
	O = bb
	aa = a6
	ab = a7
	l = a8
	ac = a9
	h = ba
	goto f
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = N
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 36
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
	p = bi
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&8192 != 0 {
		goto I
	}
	ae = c + 8
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = bk
J:
	u = P
	Q = af
	q = ag
	goto j
I:
	ad = int32(uint32(P) >> 15)
	af = ad
	ag = ad & 127
	goto J
k:
	m.StepsLeft = b - 1
	bm = Fn184(m, c, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = f
		H = O
		I = u
		J = Q
		K = l
		L = h
		N = 0
		goto b
	}
	n = bm
	goto l
m:
	i = Q
	goto n
o:
	ai = bo
	goto p
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto K
	}
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	goto r
K:
	R = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	j = n
	ak = R
O:
	by = m.G1
	if by == 2 {
		goto P
	}
	al = R
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	an = R
	S = ak
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
U:
	bO = m.G1
	ar = 0
	if base.B2i32(bO == ar)|base.B2i32(al == ar) != 0 {
		goto V
	}
W:
	bQ = m.G1
	if bQ == 0 {
		goto a
	}
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
a:
	az = 1
	b6 = m.G1
	if b6 == az {
		G = f
		H = n
		I = u
		J = i
		K = l
		L = h
		N = az
		goto b
	}
	goto L
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	j = bw
	ak = bx
	goto O
Z:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = j
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	goto a
P:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	al = bE
	goto Q
R:
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, uint32(bG+552)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(am+13))))
	an = base.B2i32(bH&8 == 0)
	S = am
	goto S
T:
	if an != 0 {
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	ao = j & 65535
	bK = base.I32_div_u_s(ao, int32(640))
	ap = bJ + bK<<2
	bL = *(*int32)(unsafe.Add(a, uint32(ap+456)))
	bM = base.I32_div_u_s(ao, int32(20))
	aq = int32(1) << (uint(bM) % 32)
	if bL&aq == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ap+1280)))
	if bN&aq != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn1503(m, S, j)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Z
	}
	goto W
Y:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bS&32 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	at = j & 65535
	bT = base.I32_div_u_s(at, int32(640))
	au = as + bT<<2 + 1692
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bU = base.I32_div_u_s(at, int32(20))
	aw = int32(1) << (uint(bU) % 32)
	if av&aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(aw) | int64(av))
	ax = as + 12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bW = bV | 2
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bW)
	goto a
M:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto aa
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = b9
ab:
	if 1073741824 <= uint32(d) {
		aN = f
		aO = r
		aP = i
		aQ = l
		aR = h
		goto E
	}
	v = d << 2
	if v == 0 {
		A = f
		B = r
		C = i
		D = v
		E = h
		goto c
	}
	base.MemoryCopy(m, r+q<<2, f, v)
	A = f
	B = r
	C = i
	D = v
	E = h
	goto c
aa:
	r = c + 8
	goto ab
s:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cb&32 != 0 {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = cc
ad:
	if d <= 0 {
		A = f
		B = w
		C = i
		D = l
		E = h
		goto c
	}
	aA = w
	aB = d
	aC = w + q<<2
	goto t
ac:
	w = c + 8
	goto ad
v:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	o = T
	y = base.B2i32(T == 0)
	goto w
x:
	if y != 0 {
		z = y
		goto d
	}
	U = o & 3
	if U != 0 {
		z = U
		goto d
	}
	V = U
	goto y
z:
	m.StepsLeft = b - 1
	Fn1499(m, n, o)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		G = s
		H = n
		I = o
		J = x
		K = t
		L = V
		N = 2
		goto b
	}
	goto A
B:
	aF = 4
	aG = t + aF
	aH = s + aF
	W = x - 1
	if W != 0 {
		s = aH
		aD = o
		x = W
		t = aG
		aE = z
		goto u
	}
	aI = aH
	aJ = W
	aK = aG
	goto C
D:
	aL = d + q
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+8))) = aL
		m.StepsLeft = b
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM&-4161537 | aL<<15
	m.StepsLeft = b
	return c
F:
	aS = 0
	ck = m.G1
	if ck == 2 {
		goto ae
	}
	X = 4
	aU = aS
af:
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	aV = aS
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	Y = X
	Z = aU
aj:
	cB = m.G1
	aW = 0
	if base.B2i32(cB == aW)|base.B2i32(aV == aW) != 0 {
		goto ak
	}
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
an:
	cN = m.G1
	if cN == 1 {
		G = aN
		H = n
		I = aO
		J = aP
		K = aQ
		L = aR
		N = 3
		goto b
	}
	goto G
ae:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	cq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	X = cp
	aU = cq
	goto af
ao:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Z
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	goto an
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aV = cx
	goto ah
ai:
	cz = m.G0
	F = cz - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	cA = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = cA
	Z = F
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16898163, Z)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, at, au, av, aw, ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, f, g, w, F, G, H, I, J, K, L, N, aJ, aK, aL int32
	var aM, aN, aO, aP, O, aQ, P, Q, x, R, h, aR, S, aS, l, T int32
	var aT, n, aU, y, U, V, W, X, Y, o, p, q, z, i, Z, aa int32
	var j, aV, ab, ac, aW, ad, aX, ae, aY, af, ag, ah, aZ, ai, a0, aj int32
	var a1, ak, r, A, a2, al, a3, a4, a5, a6, a7, s, a8, a9, ba, bb int32
	var t, B, C, D, bc, bd, be, bf, bg, bh, bi, bj, am, an, bk, bl int32
	var ao, bm, bn, bo, bp, bq, br, bs, u, bt, bu, bv, ap, bw, k, bx int32
	var by, E, aq, ar, bz, as, v, bA, bB, bC, bD, bE, bF, bG, c, bH int32
	var bI, bJ int32
	e = 0
	at = m.G1
	if at == 2 {
		goto c
	}
	f = l0
	g = l1
	w = l2
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	O = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	x = w
	R = F
	h = I
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	W = x
	X = R
	Y = H
	o = J
	p = K
	q = L
	z = N
j:
	i = W
	Z = X
	aa = G
	j = Y
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = Z
	A = aa
m:
	a2 = m.G1
	al = 0
	if base.B2i32(a2 == al)|base.B2i32(O == al) != 0 {
		goto n
	}
	k = r
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	ar = k
q:
	bz = m.G1
	if bz != 0 {
		goto r
	}
	as = 10
s:
	v = as
a:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 44
	ax = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ay
	g = aI
	w = az
	F = aA
	G = aB
	H = aC
	I = aD
	J = aE
	K = aF
	L = aG
	N = aH
	goto d
u:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 44
	m.StepsLeft = d
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto f
g:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	x = base.B2i32(w == 0)
	R = P
	h = Q
	goto h
i:
	if x == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&8192 != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	l = aS
x:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T&8192 != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	n = aT
z:
	aU = base.B2i32(l < n)
	if l < n {
		goto A
	}
	y = n
B:
	if y <= 0 {
		goto C
	}
	U = 8
	V = 0
	W = V
	X = aU
	Y = V
	o = g + U
	p = f + U
	q = y
	z = f + 16
	goto j
v:
	v = 10
	goto a
w:
	l = int32(uint32(S)>>15) & 127
	goto x
y:
	n = int32(uint32(T)>>15) & 127
	goto z
A:
	y = l
	goto B
C:
	v = 10
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = ab & 8192
	if ac != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = aW
E:
	if i < ad {
		goto F
	}
	af = 2
G:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag & 8192
	if ah != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = aZ
I:
	if i < ai {
		goto J
	}
	ak = 2
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	r = af
	A = h + 12
	goto m
D:
	ad = int32(uint32(ab)>>15) & 127
	goto E
F:
	if ac != 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = aX
M:
	aY = *(*int32)(unsafe.Add(a, uint32(ae+j)))
	af = aY
	goto G
L:
	ae = p
	goto M
H:
	ai = int32(uint32(ag)>>15) & 127
	goto I
J:
	if ah != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aj = a0
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(aj+j)))
	ak = a1
	goto K
N:
	aj = o
	goto O
n:
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	t = r
	B = 135
	C = 1
	D = A
Q:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto R
	}
	am = 0
S:
	if base.B2i32(bc == 0)|base.B2i32(am == 0) != 0 {
		goto T
	}
	ao = t
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		goto u
	}
	k = ap
	goto o
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a8
	B = a9
	C = ba
	D = bb
	goto Q
W:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ap = 0
	goto b
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	am = bj
	goto S
T:
	an = 1
	m.StepsLeft = d - 1
	bk = Fn4948(m, t, B, C, D, an)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == an {
		goto W
	}
	ao = bk
	goto U
V:
	ap = ao
	goto b
p:
	by = base.B2i32(k != 1)
	if k != 1 {
		v = k
		goto a
	}
	E = i + 1
	aq = base.B2i32(q != E)
	if q != E {
		i = E
		Z = aq
		aa = by
		j = j + 4
		goto k
	}
	ar = aq
	goto q
r:
	as = ar
	goto s
t:
	m.G0 = h + 16
	m.StepsLeft = d
	return v
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, a2, a3, a4, a5, a6, b, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, f, g, v, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, bk, bl, bm, bn, bo, bp, bq, ae, br, af, ag, bs, F, bt, bu int32
	var ah, bv, G, ai, aj, ak, al, am, an, ao, w, x, H, y, h, z int32
	var i, ap, j, aq, ar, bw, as, at, I, k, l, bx, n, by, au, A int32
	var bz, bA, bB, bC, bD, o, bE, bF, bG, bH, bI, p, q, av, aw, ax int32
	var bJ, bK, bL, bM, bN, bO, bP, J, bQ, bR, ay, B, C, r, bS, az int32
	var bT, aA, bU, bV, s, bW, K, bX, bY, L, bZ, b0, aB, N, b1, aC int32
	var aD, aE, b2, aF, aG, aH, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	var aI, cc, O, cd, aJ, aK, ce, u, aL, P, aM, aN, cf, aO, cg, ch int32
	var aP, ci, aQ, aR, aS, aT, aU, aV, Q, aW, D, aX, aY, cj, R, aZ int32
	var S, ck, a0, E, cl, a1, T, cm, cn, co, cp, cq, cr, cs, c, ct int32
	var cu, cv int32
	e = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	f = l0
	g = l1
	v = l2
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	ae = e
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	ak = v
	al = U
	am = V
	an = W
	ao = Y
	w = Z
	x = ac
	H = ad
j:
	y = ak
	h = al
	z = am
	i = an
	ap = X
	j = ao
	aq = aa
	ar = ab
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bw = m.G1
	if bw == 0 {
		goto l
	}
	I = ap
	k = aq
	l = ar
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	n = y
o:
	by = m.G1
	au = 0
	if base.B2i32(by == au)|base.B2i32(ae == au) != 0 {
		goto p
	}
	O = h
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	aR = n
	aS = O
	aT = z
	aU = k
	aV = l
s:
	Q = aR
	aW = aS
	D = aT
	aX = aU
	aY = aV
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	a0 = Q
v:
	E = a0
a:
	cl = m.G1
	if cl != 0 {
		goto w
	}
	a1 = 6
x:
	T = a1
b:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 52
	a6 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a7
	g = bj
	v = a8
	U = a9
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = bi
	goto f
z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 52
	m.StepsLeft = d
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = bq
	goto h
i:
	if v != 0 {
		E = v
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = af & 8192
	if ag != 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+16)))
	F = bs
B:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bt&32 != 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ah = bu
D:
	if ag != 0 {
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = bv
F:
	if G <= 0 {
		E = F
		goto a
	}
	ai = 8
	aj = 0
	ak = F
	al = ah
	am = G
	an = aj
	ao = aj
	w = g + ai
	x = f + ai
	H = f + 16
	goto j
A:
	F = f + 8
	goto B
C:
	ah = g + 8
	goto D
E:
	G = int32(uint32(af)>>15) & 127
	goto F
l:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	I = as
	k = at
	l = base.B2i32(as == at)
	goto m
n:
	if l != 0 {
		Q = y
		aW = h
		D = z
		aX = k
		aY = l
		goto t
	}
	n = 0
	goto o
p:
	A = 0
	bz = m.G1
	if bz == 2 {
		goto G
	}
	p = I
	q = k
	av = A
	aw = A
	ax = A
H:
	bJ = m.G1
	if bJ == 2 {
		goto I
	}
	J = A
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	B = av
	C = aw
	r = ax
L:
	bS = m.G1
	if C != 0 {
		goto M
	}
	az = 1
N:
	if az != 0 {
		goto O
	}
	aE = B
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		goto z
	}
	O = aI
	goto q
G:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = bE
	q = bI
	av = bF
	aw = bG
	ax = bH
	goto H
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aH
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	aI = 0
	goto c
I:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	J = bP
	goto J
K:
	bR = m.G0
	ay = bR - 16
	m.G0 = ay
	B = 6
	C = base.B2i32(p == q)
	r = ay
	goto L
M:
	az = bS
	goto N
O:
	bT = m.G1
	aA = 0
	if base.B2i32(bT == aA)|base.B2i32(J == aA) != 0 {
		goto R
	}
	s = B
S:
	bW = m.G1
	if bW != 0 {
		goto T
	}
	K = base.B2i32(s != 10)
U:
	bX = m.G1
	if bX == 0 {
		goto V
	}
W:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(J == 1) != 0 {
		goto X
	}
	aB = s
Y:
	N = aB
Z:
	b1 = m.G1
	if b1 != 0 {
		goto aa
	}
	if N&-3 != 0 {
		goto ab
	}
	aC = 0
ac:
	aD = aC
ad:
	aE = aD
	goto P
R:
	m.StepsLeft = d - 1
	bU = Fn4917(m, p, q)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aF = B
		aG = C
		aH = 0
		goto d
	}
	s = bU
	goto S
T:
	K = C
	goto U
V:
	if K != 0 {
		N = s
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto W
X:
	L = 1
	m.StepsLeft = d - 1
	bZ = Fn5050(m, p, 140, L, r)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == L {
		aF = s
		aG = K
		aH = L
		goto d
	}
	aB = bZ
	goto Y
aa:
	aD = N
	goto ad
ab:
	aC = 6
	goto ac
Q:
	m.G0 = r + 16
	aI = aE
	goto c
r:
	if O == 0 {
		T = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = aJ & 8192
	if aK != 0 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	u = ce
af:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aL & 8192
	aM = 0
	aN = base.B2i32(P == aM)
	if aN == aM {
		goto ag
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = cf
ah:
	if aO != u {
		T = n
		goto b
	}
	cg = base.B2i32(u < j)
	if u < j {
		E = cg
		goto a
	}
	if aK == 0 {
		goto ai
	}
	aP = x
aj:
	if P != 0 {
		goto ak
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aQ = ci
al:
	aR = aP + i
	aS = aQ + i
	aT = u
	aU = P
	aV = aN
	goto s
ae:
	u = int32(uint32(aJ)>>15) & 127
	goto af
ag:
	aO = int32(uint32(aL)>>15) & 127
	goto ah
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	aP = ch
	goto aj
ak:
	aQ = w
	goto al
u:
	R = 4
	aZ = Q + R
	S = j + 1
	ck = base.B2i32(S < D)
	if S < D {
		y = aZ
		h = aW + R
		z = D
		i = i + R
		ap = ck
		j = S
		aq = aX
		ar = aY
		goto k
	}
	a0 = aZ
	goto v
w:
	a1 = E
	goto x
y:
	m.StepsLeft = d
	return T
}
func Fn383(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aF, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, b, i, S, T int32
	var U, aP, aQ, aR, aS, aT, aU, aV, w, aW, aX, V, W, p, k, f int32
	var aY, X, Y, x, y, z, aZ, A, Z, aa, B, C, a0, ab, D, a1 int32
	var a2, a3, a4, a5, E, a6, a7, a8, d, ac, ad, a9, ba, bb, bc, bd int32
	var be, bf, F, bg, bh, bi, ae, bj, G, H, bk, af, bl, bm, g, bn int32
	var bo, bp, bq, ag, br, bs, ah, ai, bt, bu, bv, bw, bx, by, I, bz int32
	var bA, bB, q, bC, e, bD, aj, ak, bE, bF, J, al, r, K, h, L int32
	var am, an, bG, bH, s, t, bI, ao, u, l, bJ, ap, bK, aq, bL, ar int32
	var as, bM, at, au, av, N, O, P, v, bN, aw, Q, ax, ay, bO, bP int32
	var R, bQ, az, bR, bS, aA, aB, aC, aD, aE, bT, bU, bV, bW, bX, bY int32
	var n, bZ, b0, b1 int32
	o = 0
	aF = m.G1
	if aF == 2 {
		goto j
	}
	b = l0
	i = l1
	S = o
	T = o
	U = o
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	w = o
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	p = S
	k = T
	f = U
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	B = p
	C = k
q:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(w == ab) != 0 {
		goto r
	}
	e = B
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	s = e
	t = C
d:
	bI = m.G1
	if bI != 0 {
		goto u
	}
	ao = s - int32(uint32(base.I32_clz(t))>>3)
v:
	u = t
	l = ao
e:
	bJ = m.G1
	if bJ != 0 {
		goto w
	}
	if 5 <= uint32(l) {
		aw = b
		Q = i
		ax = l
		ay = u
		goto x
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bK = base.B2i32(ap&64 == 0)
	if ap&64 == 0 {
		goto y
	}
	ar = b
	as = b + 8
z:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	at = ar
	au = bK
	av = bM
A:
	N = at
	O = au
	P = u
	v = av
f:
	bN = m.G1
	if bN == 0 {
		goto B
	}
	aw = N
	Q = O
	ax = v
	ay = P
x:
	bO = m.G1
	if bO == 0 {
		goto C
	}
	R = aw
D:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 1) != 0 {
		goto E
	}
F:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = aK
	i = aO
	S = aL
	T = aM
	U = aN
	goto k
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aE
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = c
	return 0
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = aV
	goto m
n:
	aX = m.G0
	V = aX - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	p = W
	k = W & 16384
	f = V
	goto o
p:
	if k == 0 {
		goto H
	}
	Y = 0
	if p&229376 == Y {
		N = b
		O = i
		P = k
		v = Y
		goto f
	}
	x = int32(uint32(p)>>13) & 28
	y = *(*int32)(unsafe.Add(a, uint32(x+b+4)))
	if y == 0 {
		Z = x
		aa = y
		goto h
	}
	s = x
	t = y
	goto d
h:
	B = Z
	C = aa
	goto q
I:
	z = X << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = *(*int32)(unsafe.Add(a, uint32(z+aZ-4)))
	if A != 0 {
		s = z
		t = A
		goto d
	}
	Z = z
	aa = A
	goto h
H:
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if X != 0 {
		goto I
	}
	N = b
	O = i
	P = k
	v = 0
	goto f
r:
	D = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	d = b
	ac = D
	ad = D
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	F = D
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	G = ac
	H = ad
O:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(F == af) != 0 {
		goto P
	}
	g = G
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
S:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bC = m.G1
	if bC == 1 {
		aA = b
		aB = i
		aC = B
		aD = C
		aE = 0
		goto g
	}
	e = q
	goto s
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = a6
	ac = a8
	ad = a7
	goto K
i:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ai
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	q = 0
	goto a
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	F = bf
	goto M
N:
	if d&1 != 0 {
		goto W
	}
	if d == 0 {
		goto b
	}
	if d&2 != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&31 != 10 {
		goto b
	}
	q = d
	goto a
W:
	q = d
	goto a
b:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = bi + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	G = ae
	H = bj
	goto O
P:
	m.StepsLeft = c - 1
	bl = Fn2843(m, d, 16811085, 3233, -1)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ah = G
		ai = 0
		goto i
	}
	g = bl
	goto Q
R:
	if g&1 == 0 {
		goto X
	}
Y:
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bp+8))) = H
	q = g
	goto a
c:
	goto S
X:
	if g == 0 {
		goto c
	}
	if g&2 != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo&31 != 10 {
		goto c
	}
	goto Y
T:
	m.StepsLeft = c - 1
	Fn2844(m, d, 16811085, 16784433, g)
	a = m.M
	c = m.StepsLeft
	ag = 1
	br = m.G1
	if br == ag {
		ah = g
		ai = ag
		goto i
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if e&1 != 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&16384 == 0 {
		goto aa
	}
	J = e + 8
	al = int32(uint32(ak)>>15) & 7
ab:
	r = J
	K = al<<2 + J
ac:
	h = K
	L = r - K
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h) <= uint32(r) {
		goto ae
	}
	am = 4
	an = h - am
	bG = *(*int32)(unsafe.Add(a, uint32(an)))
	if bG == 0 {
		h = an
		L = L + am
		goto ad
	}
ae:
	if h == r {
		u = h
		l = 0
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h-4)))
	u = h
	l = 0 - (L + int32(uint32(base.I32_clz(bH))>>3))
	goto e
Z:
	aj = e >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e>>1 ^ aj - aj
	r = f + 12
	K = f + 16
	goto ac
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	J = bE
	al = bF
	goto ab
u:
	ao = s
	goto v
w:
	at = b
	au = i
	av = l
	goto A
y:
	aq = b + 12
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = aq
	as = bL
	goto z
B:
	m.G0 = f + 16
	m.StepsLeft = c
	return v
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	R = bP
	goto D
E:
	m.StepsLeft = c - 1
	Fn1016(m, R, 16909671, f)
	a = m.M
	c = m.StepsLeft
	az = 1
	bR = m.G1
	if bR == az {
		aA = R
		aB = Q
		aC = ax
		aD = ay
		aE = az
		goto g
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn596(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bt, bu, bv, bw, bx, N, by, bz, g, aw, bA, bB, bC, bD, bE int32
	var bF, bG, j, bH, ax, ay, bI, az, u, bJ, aA, bK, aB, bL, bM, bN int32
	var bO, bP, O, bQ, bR, bS, c, v, aC, bT, bU, bV, bW, bX, bY, bZ int32
	var P, b0, b1, w, b2, x, b3, aD, y, b4, Q, h, aE, aF, aG, aH int32
	var R, aI, aJ, aK, S, aL, aM, b5, k, aN, T, b6, aO, aP, b7, b8 int32
	var e, b9, U, ca, cb, cc, z, cd, aQ, ce, cf, l, cg, aR, aS, aT int32
	var ch, ci, cj, ck, cl, cm, V, cn, co, cp, aU, cq, W, cr, d, cs int32
	var ct, cu, f, X, cv, cw, Y, Z, aV, cx, aW, aX, aY, aa, ab, cy int32
	var ac, aZ, A, a0, cz, a1, n, cA, a2, cB, a3, cC, cD, cE, cF, cG int32
	var ad, cH, cI, ae, af, cJ, cK, cL, cM, cN, cO, cP, cQ, a4, ag, a5 int32
	var cR, cS, cT, cU, cV, cW, cX, cY, ah, cZ, c0, c1, a6, c2, c3, ai int32
	var c4, c5, c6, c7, c8, aj, c9, da, a7, a8, db, dc, dd, de, df, dg int32
	var dh, ak, di, dj, dk, B, al, dl, a9, dm, dn, o, do, dp, ba, dq int32
	var dr, bb, bc, ds, dt, du, dv, dw, dx, am, dy, dz, dA, bd, dB, an int32
	var dC, C, dD, D, dE, dF, dG, dH, dI, p, dJ, dK, dL, dM, dN, E int32
	var F, q, be, bf, dO, dP, dQ, dR, dS, dT, dU, ao, dV, dW, ap, bg int32
	var aq, ar, dX, bh, bi, dY, dZ, r, d0, as, d1, d2, bj, d3, d4, d5 int32
	var bk, bl, bm, bn, d6, d7, d8, d9, ea, eb, s, ec, ed, ee, bo, ef int32
	var bp, eg, G, H, I, eh, ei, ej, ek, el, em, at, en, eo, ep int32
	var eq, t, er, es, au, et, bq, br, J, eu, av, bs, K float64
	var L int64
	_ = ct
	i = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	g = l0
	aw = i
	t = float64(0)
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	j = i
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	u = aw
s:
	bJ = m.G1
	aA = 0
	if u&base.B2i32(bJ == aA) == aA {
		goto t
	}
	d = g
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	n = u
w:
	cA = m.G1
	a2 = 0
	if n&base.B2i32(cA == a2) == a2 {
		goto x
	}
	C = d
	bs = t
y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	bp = C
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eq = *(*float64)(unsafe.Add(a, uint32(N)+8))
	g = by
	aw = bz
	t = eq
	goto o
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = I
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(at))) = G
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = H
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = K
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	m.StepsLeft = b
	return 0
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto q
r:
	ax = 47
	m.StepsLeft = b - 1
	ay = Fn6040(m, g, ax)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bI == ax {
		goto C
	}
	az = 0
D:
	u = base.B2i32(az == 0)
	goto s
C:
	az = ay
	goto D
t:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)|base.B2i32(j == aB) != 0 {
		goto E
	}
	W = g
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	d = W
	goto u
E:
	bL = m.G1
	if bL == 2 {
		goto H
	}
	c = g
	v = i
	aC = i
I:
	bT = m.G1
	if bT == 2 {
		goto J
	}
	P = i
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	T = aC
M:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(P == aO) != 0 {
		goto N
	}
	e = c
O:
	b9 = m.G1
	if b9 != 0 {
		goto P
	}
	U = base.B2i32(e == 0)
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	z = e
S:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(P == 1) != 0 {
		goto T
	}
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	l = z
b:
	cg = m.G1
	if cg == 0 {
		aU = l
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cq = m.G1
	if cq == 1 {
		G = g
		H = u
		K = t
		I = 0
		goto a
	}
	W = aU
	goto F
H:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = bQ
	v = bS
	aC = bR
	goto I
g:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aT
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aR
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aU = 0
	goto f
J:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	P = bZ
	goto K
L:
	if c&3 == 0 {
		h = c
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b1 == 0 {
		goto W
	}
	w = c + 1
	if w&3 == 0 {
		h = w
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b2 == 0 {
		k = w
		goto d
	}
	x = c + 2
	if x&3 == 0 {
		h = x
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b3 == 0 {
		k = x
		goto d
	}
	aD = 3
	y = c + aD
	if y&aD == 0 {
		h = y
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b4 == 0 {
		k = y
		goto d
	}
	Q = c + 4
	if Q&3 != 0 {
		k = Q
		goto d
	}
	h = Q
c:
	aE = h - 5
	aF = h - 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 4
	aH = aE + aG
	R = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = R
		goto X
	}
	aK = aH
	S = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	aM = aK + aL
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b5 != 0 {
		aK = aM
		S = S + aL
		goto Y
	}
	k = aM
d:
	aN = k - c
Z:
	T = aN + c
	goto M
W:
	aN = 0
	goto Z
N:
	aP = 1
	m.StepsLeft = b - 1
	b7 = Fn3354(m, c, T, v, aP)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aP {
		aR = c
		aS = v
		aT = 0
		goto g
	}
	e = b7
	goto O
P:
	U = v
	goto Q
R:
	if U != 0 {
		l = e
		goto b
	}
	if e&3 != 0 {
		l = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if cb&31 != 4 {
		l = e
		goto b
	}
	er = *(*float64)(unsafe.Add(a, uint32(e+8)))
	if base.F64_eq(er, float64(0)) != 0 {
		l = e
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, _consts[9]))
	z = cc
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16777625, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ce = m.G1
	if ce == aQ {
		aR = z
		aS = U
		aT = aQ
		goto g
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b
	return W
v:
	ct = 16876771
	cu = m.G0
	f = cu - 32
	m.G0 = f
	X = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if X != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	cw = Fn6040(m, d, base.I32_extend8_s(X))
	a = m.M
	b = m.StepsLeft
	A = cw
e:
	m.G0 = f + 32
	a0 = A - d + d
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cz != 0 {
		goto ac
	}
	a1 = 0
ad:
	n = base.B2i32(a1 == 0)
	goto w
ae:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	Y = 16876772
	Z = X
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = f + int32(uint32(Z)>>3)&28
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = int32(int64(cx) | int64(aW<<(uint(Z)%32)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aX != 0 {
		Y = Y + aW
		Z = aX
		goto af
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aY == 0 {
		A = d
		goto e
	}
	aa = d
	ab = aY
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ab)>>3)&28)))
	if int32(uint32(cy)>>(uint(ab)%32))&1 != 0 {
		A = aa
		goto e
	}
	ac = aa + 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aZ != 0 {
		aa = ac
		ab = aZ
		goto ag
	}
	A = ac
	goto e
aa:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if cv != 0 {
		goto ae
	}
	goto ab
ac:
	a1 = a0
	goto ad
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 1) != 0 {
		goto ah
	}
	J = t
ai:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 2) != 0 {
		goto aj
	}
	an = d
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	C = an
	bs = J
	goto y
ah:
	a3 = 0
	cC = m.G1
	if cC == 2 {
		goto am
	}
	ae = d
	af = a3
	au = float64(0)
an:
	cJ = m.G1
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	a4 = a3
ap:
	if base.B2i32(cJ == 0)|base.B2i32(a4 == 0) != 0 {
		goto aq
	}
	bq = au
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a6 = 1
	c2 = m.G1
	if c2 == a6 {
		G = d
		H = n
		K = t
		I = a6
		goto a
	}
	J = br
	goto ai
am:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	es = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = cH
	af = cI
	au = es
	goto an
at:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ag
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = au
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	br = float64(0)
	goto h
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a4 = cQ
	goto ap
aq:
	ag = 0
	a5 = 1
	m.StepsLeft = b - 1
	et = Fn2857(m, ae, ag, af, a5, ag)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a5 {
		goto at
	}
	bq = et
	goto ar
as:
	br = bq
	goto h
aj:
	ai = 0
	c4 = m.G1
	if c4 == 2 {
		goto au
	}
	av = J
	a7 = ai
	a8 = ai
av:
	db = m.G1
	if db == 2 {
		goto aw
	}
	ak = ai
ax:
	di = m.G1
	if di == 0 {
		goto ay
	}
	B = a7
	al = a8
az:
	dl = m.G1
	a9 = 0
	if base.B2i32(dl == a9)|base.B2i32(ak == a9) != 0 {
		goto aA
	}
	o = B
aB:
	do = m.G1
	if do == 0 {
		goto aC
	}
aD:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ak == 1) != 0 {
		goto aE
	}
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dB = m.G1
	if dB == 1 {
		G = d
		H = n
		K = J
		I = 2
		goto a
	}
	an = bd
	goto ak
au:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c8)))
	eu = *(*float64)(unsafe.Add(a, uint32(aj)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	da = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	av = eu
	a7 = da
	a8 = c9
	goto av
j:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*float64)(unsafe.Add(a, uint32(am))) = av
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bd = 0
	goto i
aw:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ak = dh
	goto ax
ay:
	dj = *(*int32)(unsafe.Add(a, _consts[12]))
	dk = *(*int32)(unsafe.Add(a, _consts[7]))
	B = dk
	al = dj
	goto az
aA:
	m.StepsLeft = b - 1
	dm = Fn1440(m, B, al, 4, 16)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bb = B
		bc = 0
		goto j
	}
	o = dm
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(o+8))) = av
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4765(m, o)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dq = m.G1
	if dq == ba {
		bb = o
		bc = ba
		goto j
	}
	goto aF
aG:
	bd = o
	goto i
al:
	m.StepsLeft = b
	return an
z:
	D = 0
	dE = m.G1
	if dE == 2 {
		goto aH
	}
	E = C
	F = 10
	q = D
	be = D
	bf = D
aI:
	dO = m.G1
	if dO == 2 {
		goto aJ
	}
	ao = D
aK:
	dV = m.G1
	if dV == 0 {
		goto aL
	}
	aq = be
	ar = bf
aM:
	dX = m.G1
	bh = 0
	if base.B2i32(dX == bh)|base.B2i32(ao == bh) != 0 {
		goto aN
	}
	r = F
aO:
	d0 = m.G1
	if d0 != 0 {
		goto aP
	}
	as = base.B2i32(q == 0)
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
aS:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ao == 1) != 0 {
		goto aT
	}
aU:
	d4 = m.G1
	if d4 == 0 {
		goto aV
	}
k:
	d5 = m.G1
	if d5 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ef = m.G1
	if ef == 1 {
		G = C
		H = n
		K = bs
		I = 3
		goto a
	}
	bp = bo
	goto A
aH:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 20
	dI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = dJ
	F = dN
	q = dK
	be = dL
	bf = dM
	goto aI
m:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bn
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ar
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bo = 0
	goto l
aJ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ao = dU
	goto aK
aL:
	dW = m.G0
	ap = dW - 16
	m.G0 = ap
	if q != 0 {
		goto aX
	}
	bg = ap + 12
aY:
	aq = ap
	ar = bg
	goto aM
aX:
	bg = 0
	goto aY
aN:
	bi = 0
	m.StepsLeft = b - 1
	dY = Fn371(m, E, -1, ar, bi, F, 7)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bl = F
		bm = q
		bn = bi
		goto m
	}
	r = dY
	goto aO
aP:
	as = q
	goto aQ
aR:
	if as != 0 {
		goto k
	}
	if r != 2 {
		goto k
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1056(m, E)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d3 = m.G1
	if d3 == bj {
		bl = r
		bm = as
		bn = bj
		goto m
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.G0 = aq + 16
	if r == 2 {
		goto aZ
	}
	bk = r
a0:
	bo = bk
	goto l
aZ:
	bk = 1
	goto a0
B:
	m.StepsLeft = b
	return bp
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, v, w, x, y, c, z, A, B, C, D, d, e, h, p int32
	var q, E, F, G, H, I, J, K, r, L, l, n, N, O, i, j int32
	var P, s, Q, R, f, S, t, o, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac int32
	k = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	e = l1
	h = l2
	p = k
	q = k
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	r = k
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	l = p
	n = q
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	i = l
	j = n
i:
	P = m.G1
	s = 0
	if base.B2i32(P == s)|base.B2i32(r == s) != 0 {
		goto j
	}
	f = i
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	t = f
m:
	o = t
a:
	T = m.G1
	if T == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 20
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = z
	e = A
	h = B
	p = C
	q = D
	goto c
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 20
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto e
f:
	l = -2
	n = base.B2i32(uint32(e) <= uint32(d))
	goto g
h:
	if n != 0 {
		o = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	i = O
	j = e - d
	goto i
j:
	m.StepsLeft = b - 1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, e, h)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto o
	}
	f = Q
	goto k
l:
	if f <= j {
		o = f
		goto a
	}
	t = j + (f ^ -1)
	goto m
n:
	m.StepsLeft = b
	return o
}
func Fn857(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bV, bW, bX, bY, bZ, A, b0, b1, b2, b3, b4, d, aT, al, aU int32
	var J, b5, b6, b7, b8, b9, ca, cb, h, cc, aV, aW, am, e, cd, aX int32
	var ce, cf, f, cg, K, ch, ci, cj, ck, aY, L, i, cl, an, cm, cn int32
	var co, cp, cq, u, cr, cs, ct, cu, cv, cw, k, N, ao, O, aZ, a0 int32
	var cx, cy, cz, cA, cB, cC, cD, a1, cE, cF, a2, P, c, cG, a3, a4 int32
	var cH, a5, ap, aq, ar, cI, a6, cJ, cK, as, cL, cM, cN, at, cO, cP int32
	var cQ, cR, cS, cT, cU, v, cV, cW, cX, a7, a8, cY, a9, cZ, c0, c1 int32
	var ba, Q, l, c2, bb, c3, au, c4, c5, c6, c7, c8, av, c9, da, db int32
	var g, bc, bd, dc, dd, de, df, dg, dh, di, aw, dj, dk, be, bf, B int32
	var dl, R, w, dm, bg, dn, do, ax, dp, dq, dr, bh, ds, bi, dt, bj int32
	var bk, du, dv, dw, dx, dy, dz, ay, dA, dB, dC, bl, dD, j, dE, az int32
	var bm, bn, S, dF, dG, bo, aA, bp, bq, aB, dH, n, C, T, D, br int32
	var aC, U, bs, bt, bu, x, o, y, aD, dI, V, W, aE, aF, bv, aG int32
	var bw, bx, aH, E, F, G, X, Y, Z, aa, ab, by, bz, aI, bA, bB int32
	var bC, ac, ad, dJ, bD, dK, dL, ae, dM, dN, dO, af, dP, bE, dQ, dR int32
	var dS, dT, dU, aJ, dV, dW, dX, aK, H, aL, dY, dZ, d0, d1, d2, d3 int32
	var d4, aM, d5, d6, ag, d7, bF, bG, d8, d9, ah, ea, eb, aN, ec, ed int32
	var bH, ee, bI, ef, bJ, bK, bL, eg, eh, ei, ej, ek, el, aO, em, en int32
	var eo, bM, ep, aP, eq, ai, aQ, er, bN, es, et, aj, ak, eu, ev, ew int32
	var bO, bP, aR, bQ, ex, bR, bS, bT, bU, ey, ez, aS, eA, eB, eC, p int32
	var q, r, s, t, eD, eE, eF, eG, eH, eI, I, eJ, eK, eL int32
	_ = dK
	z = 0
	bV = m.G1
	if bV == 2 {
		goto o
	}
	d = l0
	aT = z
	al = z
	aU = z
	J = z
p:
	b5 = m.G1
	if b5 == 2 {
		goto q
	}
	h = z
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
	am = aT
	e = aU
t:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(h == aX) != 0 {
		goto u
	}
	f = am
v:
	cg = m.G1
	if cg != 0 {
		goto w
	}
	K = base.B2i32(f == 0)
x:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	L = K
	i = J
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	a9 = L
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	Q = f
	l = a9
D:
	c2 = m.G1
	if l != 0 {
		goto E
	}
	bb = 1
F:
	if bb != 0 {
		goto G
	}
	ai = d
	aQ = Q
H:
	er = m.G1
	if er == 0 {
		goto I
	}
	aj = aQ
	ak = l
J:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	bO = aj
L:
	bP = ai
	aR = bO
	bQ = ak
M:
	ex = m.G1
	if ex == 0 {
		goto N
	}
	bR = bP
	bS = aR
	bT = bQ
	bU = i
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	aS = bR
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = b0
	aT = b4
	al = b1
	aU = b2
	J = b3
	goto p
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = t
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	m.StepsLeft = b
	return 0
q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	h = cb
	goto r
s:
	aV = m.G0
	aW = aV - 48
	m.G0 = aW
	am = aV
	e = aW
	goto t
u:
	m.StepsLeft = b - 1
	ce = Fn1043(m, d, 17109224)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		p = d
		q = am
		r = al
		s = J
		t = 0
		goto a
	}
	f = ce
	goto v
w:
	K = al
	goto x
y:
	if K != 0 {
		bR = d
		bS = f
		bT = K
		bU = J
		goto O
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	ck = *(*int32)(unsafe.Add(a, uint32(cj&3<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ci != 0 {
		goto U
	}
	aY = 16900662
V:
	L = aY
	i = e + 16
	goto z
U:
	aY = 16903281
	goto V
A:
	an = 0
	cm = m.G1
	if cm == 2 {
		goto W
	}
	k = i
	N = 32
	ao = L
	O = e
	aZ = an
	a0 = an
X:
	cx = m.G1
	if cx == 2 {
		goto Y
	}
	a1 = an
Z:
	cE = m.G1
	if cE == 0 {
		goto aa
	}
	P = aZ
	c = a0
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	aq = N
	ar = P
ad:
	cI = m.G1
	a6 = 0
	if base.B2i32(cI == a6)|base.B2i32(a1 == a6) != 0 {
		goto ae
	}
	as = ar
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
ah:
	at = as
f:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = 1
	cY = m.G1
	if cY == a8 {
		p = d
		q = f
		r = L
		s = i
		t = a8
		goto a
	}
	a9 = a7
	goto B
W:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+20))
	k = cr
	N = cs
	ao = ct
	O = cu
	aZ = cw
	a0 = cv
	goto X
aj:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ar
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	a7 = 0
	goto g
Y:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a1 = cD
	goto Z
aa:
	cF = m.G0
	a2 = cF - 32
	m.G0 = a2
	P = base.B2i32(k == 0)
	c = a2
	goto ab
ac:
	if P == 0 {
		goto ak
	}
	a4 = P
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cH = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2337
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	if k != 0 {
		goto am
	}
	ap = a5
an:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = c + 4
	ar = a4
	goto ad
ak:
	a3 = -1
	if N <= 0 {
		at = a3
		goto f
	}
	a4 = a3
	goto al
am:
	ap = N - 1
	goto an
ae:
	m.StepsLeft = b - 1
	cJ = Fn3926(m, aq, ao, O)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aj
	}
	as = cJ
	goto af
ag:
	if k == 0 {
		at = as
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(cN)
	goto ah
ai:
	m.G0 = c + 32
	a7 = at
	goto g
C:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	c1 = Fn1042(m, c0, 17120188)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		goto ao
	}
	ba = 0
ap:
	Q = f + 12472
	l = ba
	goto D
ao:
	ba = 6
	goto ap
E:
	bb = c2
	goto F
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto aq
	}
	j = Q
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	ae = d
at:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 3) != 0 {
		goto au
	}
av:
	dO = m.G1
	if dO != 0 {
		goto aw
	}
	af = e + 16
ax:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 4) != 0 {
		goto ay
	}
	aP = af
az:
	eq = m.G1
	if eq == 0 {
		bP = aP
		aR = j
		bQ = l
		goto M
	}
	ai = aP
	aQ = j
	goto H
aq:
	au = 0
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	g = d
	bc = au
	bd = au
aB:
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	aw = au
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
	R = bc
	w = bd
aF:
	dm = m.G1
	bg = 0
	if base.B2i32(dm == bg)|base.B2i32(aw == bg) != 0 {
		goto aG
	}
	ax = R
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
aJ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aw == 1) != 0 {
		goto aK
	}
	bi = g
aL:
	dt = m.G1
	if dt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dD = m.G1
	if dD == 1 {
		p = d
		q = Q
		r = l
		s = i
		t = 2
		goto a
	}
	j = bl
	goto ar
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	da = *(*int32)(unsafe.Add(a, uint32(av)+8))
	db = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g = c9
	bc = db
	bd = da
	goto aB
i:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = g
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = w
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bl = 0
	goto h
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aw = di
	goto aD
aE:
	dk = m.G0
	be = dk - 16
	m.G0 = be
	if g == 0 {
		goto j
	}
	if g&3 != 0 {
		goto j
	}
	B = g + 4
b:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	R = dl
	w = be
	goto aF
j:
	switch g {
	case 0:
		B = 17863916
		goto b
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if g&1 != 0 {
		goto aP
	}
	bf = 17865128
aQ:
	B = bf
	goto b
aO:
	B = 17863912
	goto b
aN:
	B = 17863908
	goto b
aP:
	bf = 17863836
	goto aQ
aG:
	m.StepsLeft = b - 1
	dn = Fn4776(m, R)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bj = R
		bk = 0
		goto i
	}
	ax = dn
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	goto aJ
aK:
	m.StepsLeft = b - 1
	dr = Fn3932(m, 16886116, w)
	a = m.M
	b = m.StepsLeft
	bh = 1
	ds = m.G1
	if ds == bh {
		bj = ax
		bk = bh
		goto i
	}
	bi = dr
	goto aL
aM:
	m.G0 = w + 16
	bl = bi
	goto h
as:
	az = e + 16
	bm = 32
	m.StepsLeft = b - 1
	bn = Fn6036(m, az, 0, bm)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto aR
	}
	S = bm
aS:
	if S == 32 {
		goto aT
	}
	n = S + az
	C = 16886834
	T = 32 - S
	if T == 0 {
		goto aU
	}
	D = T - 1
	if (n^C)&3 != 0 {
		goto aV
	}
	if D == 0 {
		goto aW
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(br)
	if br == 0 {
		goto aX
	}
	aC = n + 1
	U = T - 2
	bs = 16886835
	if U == 0 {
		x = aC
		o = bs
		y = U
		aD = base.B2i32(U != 0)
		goto k
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bt)
	if bt == 0 {
		X = aC
		Y = bs
		Z = U
		goto c
	}
	bu = T - 3
	x = n + 2
	o = 16886836
	y = bu
	aD = base.B2i32(bu != 0)
k:
	if aD == 0 {
		ac = x
		ad = o
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dI == 0 {
		E = x
		F = o
		G = y
		goto e
	}
	if uint32(y) < 4 {
		E = x
		F = o
		G = y
		goto e
	}
	V = x
	W = o
	aE = y
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = -2139062144
	if (16843008-aF|aF)&bv != bv {
		X = V
		Y = W
		Z = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	aG = 4
	bw = V + aG
	bx = W + aG
	aH = aE - aG
	if 3 < uint32(aH) {
		V = bw
		W = bx
		aE = aH
		goto aY
	}
	E = bw
	F = bx
	G = aH
e:
	if G == 0 {
		ac = E
		ad = F
		goto d
	}
	X = E
	Y = F
	Z = G
c:
	aa = X
	ab = Y
	by = Z
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bz)
	if bz == 0 {
		ac = aa
		ad = ab
		goto d
	}
	aI = 1
	bA = aa + aI
	bB = ab + aI
	bC = by - aI
	if bC != 0 {
		aa = bA
		ab = bB
		by = bC
		goto aZ
	}
	ac = bA
	ad = bB
d:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(dJ)
	bD = ad
a0:
	m.StepsLeft = b - 1
	dK = Fn6046(m, bD)
	a = m.M
	b = m.StepsLeft
a1:
	dL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ae = dL - 1
	goto at
aR:
	S = bn - az
	goto aS
aT:
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if dF == 0 {
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if dG == 0 {
		goto l
	}
	bo = 16886832
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = bo + 4
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	bq = -2139062144
	if (16843008-bp|bp)&bq == bq {
		bo = aA
		goto a2
	}
	aB = aA
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dH != 0 {
		aB = aB + 1
		goto a3
	}
l:
	goto a1
aU:
	bD = C
	goto a0
aV:
	E = n
	F = C
	G = D
	goto e
aW:
	x = n
	o = C
	y = D
	aD = base.B2i32(D != 0)
	goto k
aX:
	X = n
	Y = C
	Z = D
	goto c
au:
	m.StepsLeft = b - 1
	Fn4015(m, j, ae)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = ae
		q = j
		r = l
		s = i
		t = 3
		goto a
	}
	goto av
aw:
	af = ae
	goto ax
ay:
	bE = 0
	dQ = m.G1
	if dQ == 2 {
		goto a4
	}
	aK = j
	H = af
	aL = bE
a5:
	dY = m.G1
	if dY == 2 {
		goto a6
	}
	aM = bE
a7:
	d5 = m.G1
	if d5 == 0 {
		goto a8
	}
	ag = aK
a9:
	d7 = m.G1
	bF = 0
	if base.B2i32(d7 == bF)|base.B2i32(aM == bF) != 0 {
		goto ba
	}
bb:
	d9 = m.G1
	if d9 == 0 {
		goto bc
	}
	ah = ag
bd:
	ea = m.G1
	if ea == 0 {
		goto be
	}
	aN = aL
bf:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aM == 1) != 0 {
		goto bg
	}
	bI = ah
bh:
	ef = m.G1
	if ef == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ep = m.G1
	if ep == 1 {
		p = af
		q = j
		r = l
		s = i
		t = 4
		goto a
	}
	aP = bM
	goto az
a4:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = dV
	H = dW
	aL = dX
	goto a5
n:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bL
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bK
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	bM = 0
	goto m
a6:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aM = d4
	goto a7
a8:
	if H != 0 {
		ah = aK
		goto bd
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = d6
	goto a9
ba:
	bG = 0
	m.StepsLeft = b - 1
	Fn1016(m, ag, 16820794, bG)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bJ = ag
		bK = aL
		bL = bG
		goto n
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	eb = Fn6046(m, H)
	a = m.M
	b = m.StepsLeft
	aN = eb
	goto bf
bg:
	m.StepsLeft = b - 1
	ed = Fn4020(m, ah, H, aN)
	a = m.M
	b = m.StepsLeft
	bH = 1
	ee = m.G1
	if ee == bH {
		bJ = ah
		bK = aN
		bL = bH
		goto n
	}
	bI = ed
	goto bh
bi:
	bM = bI
	goto m
I:
	bN = 16
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	et = *(*int32)(unsafe.Add(a, uint32(es+bN)))
	aj = et
	ak = e + bN
	goto J
K:
	m.StepsLeft = b - 1
	ev = Fn2959(m, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ai
		q = aj
		r = ak
		s = i
		t = 5
		goto a
	}
	bO = ev
	goto L
N:
	m.G0 = e + 48
	m.StepsLeft = b
	return aR
P:
	ez = *(*int32)(unsafe.Add(a, _consts[19]))
	aS = ez
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, aS, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		p = aS
		q = bS
		r = bT
		s = bU
		t = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, O, P, Q, R, l, S, T, U, V, n, s, t, B, W int32
	var X, Y, Z, aa, ab, ac, C, ad, ae, af, ag, u, ah, D, ai, aj int32
	var ak, al, am, f, an, ao, ap, aq, ar, o, v, w, x, y, as, at int32
	var au, av, aw, ax, ay, d, az, E, aA, aB, c, aC, e, aD, aE, aF int32
	var aG, F, aH, G, aI, z, aJ, H, aK, aL, p, aM, aN, aO, I, aP int32
	var aQ, q, aR, aS, aT, J, aU, aV, A, aW, aX, aY, g, h, i, aZ int32
	var a0, a1, a2, a3, a4, j, a5, a6, a7, K, a8, L, a9, ba, bb, bc int32
	var bd, be, bf, r, bg, bh, bi int32
	k = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	n = l0
	s = l1
	t = l2
	B = k
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	C = k
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = B
h:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(C == D) != 0 {
		goto i
	}
	L = n
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = S
	s = T
	t = U
	B = V
	goto d
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = ac
	goto f
g:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	ag = Fn4895(m, af)
	a = m.M
	b = m.StepsLeft
	u = ag
	goto h
i:
	ai = m.G1
	if ai == 2 {
		goto m
	}
	o = t
	v = k
	w = n
	x = s
	y = u
n:
	as = m.G1
	if as == 2 {
		goto o
	}
	d = k
p:
	az = m.G1
	E = 0
	if base.B2i32(az == E)|base.B2i32(d == E) != 0 {
		goto q
	}
	c = o
r:
	aC = m.G1
	if aC != 0 {
		goto s
	}
	e = base.B2i32(c == 0)
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
v:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	z = c
x:
	aJ = m.G1
	if aJ == 0 {
		K = z
		goto b
	}
	H = z
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
	p = H
A:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	I = p
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	q = I
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	J = q
K:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	A = J
M:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		goto l
	}
	L = K
	goto j
m:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = an
	v = aq
	w = ar
	x = ao
	y = ap
	goto n
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = i
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	K = 0
	goto b
o:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = ay
	goto p
q:
	m.StepsLeft = b - 1
	aA = Fn1043(m, o, 17109224)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = o
		h = v
		i = 0
		goto a
	}
	c = aA
	goto r
s:
	e = v
	goto t
u:
	if e != 0 {
		H = c
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if aE != 0 {
		I = c
		goto E
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	if aF&4 != 0 {
		J = c
		goto K
	}
	goto v
w:
	F = 0
	m.StepsLeft = b - 1
	aH = Fn828(m, c, w, x, y, F, F)
	a = m.M
	b = m.StepsLeft
	G = 1
	aI = m.G1
	if aI == G {
		g = c
		h = e
		i = G
		goto a
	}
	z = aH
	goto x
z:
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	p = aL
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, p, 16811953, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = p
		h = e
		i = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aQ = *(*int32)(unsafe.Add(a, _consts[19]))
	q = aQ
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, q, 16811838, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = q
		h = e
		i = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	A = aV
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16811913, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = A
		h = e
		i = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b
	return L
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aY, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8, a9, ba, p int32
	var B, d, aq, ar, as, ae, af, bb, bc, bd, be, bf, bg, bh, h, bi int32
	var bj, bk, at, bl, D, N, O, bm, au, bn, bo, E, bp, av, bq, br int32
	var bs, bt, P, i, j, bu, ag, bv, bw, bx, by, bz, Q, bA, bB, bC int32
	var bD, q, c, k, aw, bE, bF, bG, bH, bI, bJ, bK, F, bL, ax, ay int32
	var G, bM, ah, H, bN, az, aA, bO, bP, I, bQ, bR, J, K, bS, aB int32
	var bT, aC, bU, R, bV, S, bW, aD, bX, bY, ai, bZ, aE, aF, aj, aG int32
	var b0, aH, aI, aJ, aK, b1, b2, ak, b3, b4, b5, T, U, V, W, X int32
	var b6, b7, b8, b9, ca, cb, Y, cc, cd, ce, al, aL, cf, e, cg, am int32
	var aM, ch, ci, aN, Z, aa, C, cj, aO, ck, cl, l, cm, cn, co, cp int32
	var L, cq, aP, cr, cs, ct, n, cu, cv, r, cw, aQ, cx, cy, cz, cA int32
	var cB, cC, cD, aR, cE, cF, cG, cH, cI, cJ, cK, aS, cL, cM, ab, cN int32
	var aT, aU, cO, cP, aV, cQ, cR, cS, cT, cU, cV, aW, cW, cX, cY, cZ int32
	var c0, aX, c1, f, c2, c3, c4, ac, ad, c5, an, ao, c6, c7, ap, c8 int32
	var c9, da, s, t, u, v, w, x, y, z, db, dc, dd, de, df, dg int32
	var o, dh, di, dj int32
	A = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	p = l0
	B = l1
	d = l2
	aq = A
	ar = A
	as = A
	ae = A
	af = A
i:
	bb = m.G1
	if bb == 2 {
		goto j
	}
	h = A
k:
	bi = m.G1
	if bi == 0 {
		goto l
	}
	D = aq
	N = ar
	O = as
m:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(h == au) != 0 {
		goto n
	}
	E = N
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	P = D
	i = ae
	j = af
q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	e = P
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	Z = p
	aa = B
	C = E
u:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	l = Z
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	L = aa
y:
	cq = m.G1
	if L != 0 {
		goto z
	}
	aP = 1
A:
	if aP == 0 {
		ac = L
		ad = d
		goto c
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	n = L
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	r = d
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	f = n
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	ac = f
	ad = r
c:
	c5 = m.G1
	if c5 == 0 {
		goto L
	}
	an = ac
	ao = ad
e:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	ap = l
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = a3
	B = ba
	d = a4
	aq = a5
	ar = a6
	as = a7
	ae = a8
	af = a9
	goto i
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = z
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = y
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 32
	m.StepsLeft = b
	return 0
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	h = bh
	goto k
l:
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	bk = base.B2i32(0 < p)
	if 0 < p {
		goto R
	}
	at = 17857320
S:
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	D = bl
	N = bj
	O = bk
	goto m
R:
	at = B
	goto S
n:
	m.StepsLeft = b - 1
	bn = Fn1647(m, N, D)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		s = p
		t = B
		u = d
		v = D
		w = N
		x = ae
		y = af
		z = 0
		goto a
	}
	E = bn
	goto o
p:
	if E&-3 != 0 {
		goto T
	}
	av = D
U:
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	bs = Fn4895(m, br)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, _consts[21]))
	P = bt
	i = av
	j = bs
	goto q
T:
	av = E
	goto U
r:
	ag = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	q = P
	c = 48
	k = 17109288
	aw = ag
W:
	bE = m.G1
	if bE == 2 {
		goto X
	}
	F = ag
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	ay = ag
	G = aw
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
	H = G
ac:
	bN = m.G1
	az = 0
	if base.B2i32(bN == az)|base.B2i32(F == az) != 0 {
		goto ad
	}
	I = k
ae:
	bQ = m.G1
	if bQ == 0 {
		goto af
	}
	J = I
	K = H
f:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	R = J
ah:
	bV = m.G1
	if bV != 0 {
		goto ai
	}
	S = R + 16
aj:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 2) != 0 {
		goto ak
	}
	ai = c
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
an:
	aE = S
	aF = ai
	aj = R
	aG = K
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	aH = aE
	aI = aF
	aJ = aj
	aK = aG
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	ak = aH
as:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(F == 3) != 0 {
		goto at
	}
au:
	b5 = m.G1
	if b5 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	cf = m.G1
	if cf == aL {
		s = p
		t = B
		u = d
		v = P
		w = E
		x = i
		y = j
		z = aL
		goto a
	}
	e = al
	goto s
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = bA
	c = bB
	k = bC
	aw = bD
	goto W
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = X
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	al = 0
	goto d
X:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	F = bK
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ay = base.B2i32(ax&2 == 0)
	G = ax
	goto aa
ab:
	if ay != 0 {
		J = k
		K = G
		goto f
	}
	if G&1 == 0 {
		aH = q
		aI = c
		aJ = k
		aK = G
		goto aq
	}
	ah = c + 16
	if 320 < uint32(ah) {
		J = k
		K = ah
		goto f
	}
	H = ah
	goto ac
ad:
	aA = 0
	m.StepsLeft = b - 1
	bO = Fn1446(m, q, 2, aA, k, H)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		T = q
		U = c
		V = k
		W = H
		X = aA
		goto b
	}
	I = bO
	goto ae
af:
	bR = base.B2i32(c == 0)
	if c == 0 {
		aE = bR
		aF = c
		aj = I
		aG = H
		goto ao
	}
	base.MemoryFill(m, I+16, int32(0), c)
	al = I
	goto d
ag:
	aB = 0
	m.StepsLeft = b - 1
	bT = Fn1446(m, q, aB, aB, J, 20)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bU = m.G1
	if bU == aC {
		T = q
		U = c
		V = J
		W = K
		X = aC
		goto b
	}
	R = bT
	goto ah
ai:
	S = q
	goto aj
ak:
	aD = 1
	m.StepsLeft = b - 1
	bX = Fn1441(m, aD, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == aD {
		T = S
		U = c
		V = R
		W = K
		X = 2
		goto b
	}
	ai = bX
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	goto an
ap:
	al = aj
	goto d
ar:
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = b2
	goto as
at:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		T = ak
		U = aI
		V = aJ
		W = aK
		X = 3
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	am = e + 16
	if O != 0 {
		goto aw
	}
	aM = 0
ax:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if ch&2 != 0 {
		goto ay
	}
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	aN = ci
az:
	*(*int32)(unsafe.Add(a, uint32(aN))) = 10
	Z = p - O
	aa = aM + B
	C = am
	goto u
aw:
	aM = 4
	goto ax
ay:
	aN = am
	goto az
v:
	aO = 2
	m.StepsLeft = b - 1
	ck = Fn871(m, e, d, i, Z, aa, 0, aO, j)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		s = Z
		t = aa
		u = d
		v = e
		w = C
		x = i
		y = j
		z = aO
		goto a
	}
	l = ck
	goto w
x:
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	m.StepsLeft = b - 1
	cp = Fn4896(m, co)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(base.B2i32(cp != 0) == 0)
	goto y
z:
	aP = cq
	goto A
B:
	m.StepsLeft = b - 1
	cs = Fn1043(m, l, 17109288)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		s = l
		t = L
		u = d
		v = e
		w = C
		x = i
		y = j
		z = 3
		goto a
	}
	n = cs
	goto C
D:
	if n == 0 {
		an = n
		ao = d
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if cv == 10 {
		an = n
		ao = d
		goto e
	}
	r = n + 32
	goto E
F:
	aQ = 0
	cx = m.G1
	if cx == 2 {
		goto aA
	}
	aR = aQ
aB:
	cE = m.G1
	if cE == 2 {
		goto aC
	}
	aS = aQ
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	ab = aR
aF:
	cN = m.G1
	aT = 0
	if base.B2i32(cN == aT)|base.B2i32(aS == aT) != 0 {
		goto aG
	}
	aV = ab
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c1 = m.G1
	if c1 == 1 {
		s = l
		t = n
		u = r
		v = e
		w = C
		x = i
		y = j
		z = 4
		goto a
	}
	f = aX
	goto G
aA:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aB
aJ:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aU
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + aW
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + aW
	aX = 0
	goto g
aC:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aS = cK
	goto aD
aE:
	cM = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = cM
	goto aF
aG:
	aU = 0
	m.StepsLeft = b - 1
	cO = Fn2943(m, ab, aU)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aJ
	}
	aV = cO
	goto aH
aI:
	aX = aV
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	if f == 0 {
		ac = f
		ad = r
		goto c
	}
	if f&3 != 0 {
		ac = f
		ad = r
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1499(m, l, f)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		s = l
		t = f
		u = r
		v = e
		w = C
		x = i
		y = j
		z = 5
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return l
M:
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = c7
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 16807157, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		s = ap
		t = an
		u = ao
		v = e
		w = C
		x = i
		y = j
		z = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, bk, d, c, s int32
	var aw, ax, T, bl, bm, bn, bo, bp, bq, br, h, bs, bt, ay, e, y int32
	var bu, U, az, bv, bw, bx, t, V, by, aA, bz, bA, z, bB, W, aB int32
	var u, bC, aC, A, bD, bE, bF, bG, bH, bI, aD, bJ, bK, B, X, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, aE, aF, bT, bU, aG, bV, bW, bX, bY int32
	var bZ, b0, b1, aH, b2, b3, b4, aI, aJ, b5, Y, b6, v, Z, C, b7 int32
	var aa, aK, ab, g, f, b8, b9, ca, cb, cc, cd, aL, ce, cf, D, ac int32
	var cg, ch, ci, cj, ck, cl, cm, cn, aM, aN, co, cp, aO, cq, cr, cs int32
	var ct, cu, cv, cw, aP, cx, cy, cz, aQ, cA, aR, cB, cC, cD, cE, E int32
	var cF, cG, cH, aS, cI, aT, w, F, cJ, cK, G, cL, ad, cM, cN, cO int32
	var cP, cQ, ae, cR, cS, cT, i, af, H, cU, cV, cW, cX, cY, cZ, c0 int32
	var I, c1, ag, c2, ah, aU, aV, aW, c3, c4, aX, c5, c6, aY, c7, c8 int32
	var c9, da, db, ai, dc, dd, de, df, dg, dh, aj, di, dj, dk, aZ, dl int32
	var a0, a1, ak, dm, al, dn, J, K, do, am, dp, dq, dr, ds, dt, an int32
	var du, dv, dw, j, ao, L, dx, dy, dz, dA, dB, dC, dD, N, dE, ap int32
	var dF, aq, a2, a3, a4, dG, dH, a5, dI, dJ, a6, dK, dL, dM, dN, dO int32
	var ar, dP, dQ, dR, dS, dT, dU, as, dV, dW, dX, a7, dY, a8, O, P int32
	var Q, R, dZ, S, at, au, av, d0, a9, d1, d2, k, l, n, o, p int32
	var d3, d4, d5, d6, d7, d8, r, d9, ea, eb int32
	x = 0
	ba = m.G1
	if ba == 2 {
		goto o
	}
	d = l0
	c = l1
	s = l2
	aw = x
	ax = x
	T = x
p:
	bl = m.G1
	if bl == 2 {
		goto q
	}
	h = x
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	e = aw
	y = ax
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	t = y
	V = T
v:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(h == aA) != 0 {
		goto w
	}
	z = V
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	aB = t
	u = z
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	A = aB
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	Y = d
D:
	b6 = m.G1
	if b6 == 0 {
		O = Y
		P = c
		Q = A
		R = u
		goto d
	}
	v = Y
	Z = A
	C = u
i:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	aK = Z
F:
	ab = v
	g = aK
	f = C
G:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	aR = ab
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	E = aR
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aS = E
M:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	w = aS
	F = c
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	G = F
Q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	a0 = w
S:
	a1 = a0
	ak = G
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	J = a1
	K = ak
V:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	a8 = J
X:
	O = a8
	P = K
	Q = g
	R = f
d:
	dZ = m.G1
	if dZ == 0 {
		goto Y
	}
	S = O
	at = P
	au = Q
	av = R
j:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	d2 = m.G1
	if d2 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bf
	c = bk
	s = bg
	aw = bh
	ax = bi
	T = bj
	goto p
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return 0
q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto r
s:
	bt = m.G0
	ay = bt - 16
	m.G0 = ay
	e = ay
	y = base.B2i32(d <= 0)
	goto t
u:
	if y != 0 {
		aB = y
		u = T
		goto z
	}
	U = 2
	az = *(*int32)(unsafe.Add(a, uint32(d<<(uint(U)%32)+c-4)))
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	bx = Fn4895(m, bw)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		v = d
		Z = az
		C = U
		goto i
	}
	t = az
	V = U
	goto v
w:
	m.StepsLeft = b - 1
	bz = Fn1634(m, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = d
		l = c
		n = t
		o = V
		p = 0
		goto a
	}
	z = bz
	goto x
y:
	W = d - 1
	if W != 0 {
		v = W
		Z = t
		C = z
		goto i
	}
	ab = W
	g = 0
	f = z
	goto G
A:
	aC = base.B2i32(d < 0)
	if d < 0 {
		S = d
		at = c
		au = aC
		av = u
		goto j
	}
	A = aC
	goto B
C:
	bE = m.G1
	if bE == 2 {
		goto ac
	}
	B = d
	X = c
ad:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	aE = 0
af:
	if base.B2i32(bL == 0)|base.B2i32(aE == 0) != 0 {
		goto ag
	}
	aG = B
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = 1
	b5 = m.G1
	if b5 == aJ {
		k = d
		l = c
		n = A
		o = u
		p = aJ
		goto a
	}
	Y = aI
	goto D
ac:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = bJ
	X = bK
	goto ad
aj:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aF
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = X
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	aI = 0
	goto k
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto af
ag:
	aF = 0
	m.StepsLeft = b - 1
	bT = Fn5036(m, B, X, aF)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aj
	}
	aG = bT
	goto ah
ai:
	aI = aG
	goto k
E:
	aa = 1
	if v != aa {
		S = v
		at = c
		au = aa
		av = C
		goto j
	}
	aK = aa
	goto F
H:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	D = g
	ac = c
al:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto am
	}
	aM = 0
an:
	if base.B2i32(cg == 0)|base.B2i32(aM == 0) != 0 {
		goto ao
	}
	aO = D
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cA = m.G1
	if cA == 1 {
		k = ab
		l = c
		n = g
		o = f
		p = 2
		goto a
	}
	aR = aQ
	goto I
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	D = ce
	ac = cf
	goto al
ar:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ac
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aQ = 0
	goto l
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aM = cn
	goto an
ao:
	aN = 0
	m.StepsLeft = b - 1
	co = Fn5036(m, D, ac, aN)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ar
	}
	aO = co
	goto ap
aq:
	aQ = aO
	goto l
J:
	cC = base.B2i32(f == 2)
	if f == 2 {
		O = cC
		P = c
		Q = g
		R = f
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	E = e + 8
	goto K
L:
	m.StepsLeft = b - 1
	cG = Fn513(m, f, E, 2, e)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = E
		l = c
		n = g
		o = f
		p = 3
		goto a
	}
	aS = cG
	goto M
N:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aT
	F = base.B2i32(aT == 10)
	goto O
P:
	if F != 0 {
		a1 = w
		ak = F
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = cK
	goto Q
R:
	ad = 0
	cM = m.G1
	if cM == 2 {
		goto as
	}
	i = s
	af = G
	H = w
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	I = ad
av:
	c1 = m.G1
	if c1 != 0 {
		goto aw
	}
	ag = base.B2i32(i == 0)
ax:
	c2 = m.G1
	if c2 == 0 {
		goto ay
	}
	aV = ag
	aW = ad
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
aB:
	c4 = m.G1
	aX = 0
	if base.B2i32(c4 == aX)|base.B2i32(I == aX) != 0 {
		goto aC
	}
e:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(I == 1) != 0 {
		goto aD
	}
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(I == 2) != 0 {
		goto aG
	}
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dl = m.G1
	if dl == 1 {
		k = w
		l = G
		n = g
		o = f
		p = 4
		goto a
	}
	a0 = aZ
	goto S
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	i = cR
	af = cS
	H = cT
	goto at
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ai
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = H
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aZ = 0
	goto m
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	I = c0
	goto av
aw:
	ag = ad
	goto ax
ay:
	if ag != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = ah & 31
	if aU == 27 {
		goto b
	}
	if ah&2048 != 0 {
		goto b
	}
	aV = ah
	aW = base.B2i32(aU != 5)
	goto az
aA:
	if aW != 0 {
		goto e
	}
	if aV&49152 == 0 {
		goto e
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4019(m, i)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ai = 0
		goto f
	}
	goto e
aD:
	m.StepsLeft = b - 1
	Fn4817(m, i, af, H)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c7 = m.G1
	if c7 == aY {
		ai = aY
		goto f
	}
	goto aE
aF:
	aZ = H
	goto m
aG:
	m.StepsLeft = b - 1
	Fn1119(m, i)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ai = 2
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al == 10 {
		O = al
		P = ak
		Q = g
		R = f
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = al
	K = dn
	goto V
W:
	am = 0
	dp = m.G1
	if dp == 2 {
		goto aJ
	}
	j = s
	ao = K
	L = J
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	N = am
aM:
	dE = m.G1
	if dE != 0 {
		goto aN
	}
	ap = base.B2i32(j == 0)
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	a3 = ap
	a4 = am
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
aS:
	dH = m.G1
	a5 = 0
	if base.B2i32(dH == a5)|base.B2i32(N == a5) != 0 {
		goto aT
	}
g:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(N == 1) != 0 {
		goto aU
	}
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
c:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(N == 2) != 0 {
		goto aX
	}
aY:
	dO = m.G1
	if dO == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dY = m.G1
	if dY == 1 {
		k = J
		l = K
		n = g
		o = f
		p = 5
		goto a
	}
	a8 = a7
	goto X
aJ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	dv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(an)+8))
	j = du
	ao = dv
	L = dw
	goto aK
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ar
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = L
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	a7 = 0
	goto n
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	N = dD
	goto aM
aN:
	ap = am
	goto aO
aP:
	if ap != 0 {
		goto c
	}
	if j&3 != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = aq & 31
	if a2 == 27 {
		goto c
	}
	if aq&2048 != 0 {
		goto c
	}
	a3 = aq
	a4 = base.B2i32(a2 != 5)
	goto aQ
aR:
	if a4 != 0 {
		goto g
	}
	if a3&49152 == 0 {
		goto g
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		ar = 0
		goto h
	}
	goto g
aU:
	m.StepsLeft = b - 1
	Fn4817(m, j, ao, L)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dK = m.G1
	if dK == a6 {
		ar = a6
		goto h
	}
	goto aV
aW:
	a7 = L
	goto n
aX:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ar = 2
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = e + 16
	m.StepsLeft = b
	return s
Z:
	a9 = 1
	m.StepsLeft = b - 1
	Fn4903(m, S, 0, a9)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == a9 {
		k = S
		l = at
		n = au
		o = av
		p = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, bk, d, c, s int32
	var aw, ax, T, bl, bm, bn, bo, bp, bq, br, h, bs, bt, ay, e, y int32
	var bu, U, az, bv, bw, bx, t, V, by, aA, bz, bA, z, bB, W, aB int32
	var u, bC, aC, A, bD, bE, bF, bG, bH, bI, aD, bJ, bK, B, X, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, aE, aF, bT, bU, aG, bV, bW, bX, bY int32
	var bZ, b0, b1, aH, b2, b3, b4, aI, aJ, b5, Y, b6, v, Z, C, b7 int32
	var aa, aK, ab, g, f, b8, b9, ca, cb, cc, cd, aL, ce, cf, D, ac int32
	var cg, ch, ci, cj, ck, cl, cm, cn, aM, aN, co, cp, aO, cq, cr, cs int32
	var ct, cu, cv, cw, aP, cx, cy, cz, aQ, cA, aR, cB, cC, cD, cE, E int32
	var cF, cG, cH, aS, cI, aT, w, F, cJ, cK, G, cL, ad, cM, cN, cO int32
	var cP, cQ, ae, cR, cS, cT, i, af, H, cU, cV, cW, cX, cY, cZ, c0 int32
	var I, c1, ag, c2, ah, aU, aV, aW, c3, c4, aX, c5, c6, aY, c7, c8 int32
	var c9, da, db, ai, dc, dd, de, df, dg, dh, aj, di, dj, dk, aZ, dl int32
	var a0, a1, ak, dm, al, dn, J, K, do, am, dp, dq, dr, ds, dt, an int32
	var du, dv, dw, j, ao, L, dx, dy, dz, dA, dB, dC, dD, N, dE, ap int32
	var dF, aq, a2, a3, a4, dG, dH, a5, dI, dJ, a6, dK, dL, dM, dN, dO int32
	var ar, dP, dQ, dR, dS, dT, dU, as, dV, dW, dX, a7, dY, a8, O, P int32
	var Q, R, dZ, S, at, au, av, d0, a9, d1, d2, k, l, n, o, p int32
	var d3, d4, d5, d6, d7, d8, r, d9, ea, eb int32
	x = 0
	ba = m.G1
	if ba == 2 {
		goto o
	}
	d = l0
	c = l1
	s = l2
	aw = x
	ax = x
	T = x
p:
	bl = m.G1
	if bl == 2 {
		goto q
	}
	h = x
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	e = aw
	y = ax
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	t = y
	V = T
v:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(h == aA) != 0 {
		goto w
	}
	z = V
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	aB = t
	u = z
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	A = aB
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	Y = d
D:
	b6 = m.G1
	if b6 == 0 {
		O = Y
		P = c
		Q = A
		R = u
		goto d
	}
	v = Y
	Z = A
	C = u
i:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	aK = Z
F:
	ab = v
	g = aK
	f = C
G:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	aR = ab
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	E = aR
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aS = E
M:
	cI = m.G1
	if cI == 0 {
		goto N
	}
	w = aS
	F = c
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	G = F
Q:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	a0 = w
S:
	a1 = a0
	ak = G
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	J = a1
	K = ak
V:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	a8 = J
X:
	O = a8
	P = K
	Q = g
	R = f
d:
	dZ = m.G1
	if dZ == 0 {
		goto Y
	}
	S = O
	at = P
	au = Q
	av = R
j:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	d2 = m.G1
	if d2 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bf
	c = bk
	s = bg
	aw = bh
	ax = bi
	T = bj
	goto p
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return 0
q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto r
s:
	bt = m.G0
	ay = bt - 16
	m.G0 = ay
	e = ay
	y = base.B2i32(d <= 0)
	goto t
u:
	if y != 0 {
		aB = y
		u = T
		goto z
	}
	U = 2
	az = *(*int32)(unsafe.Add(a, uint32(d<<(uint(U)%32)+c-4)))
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	bx = Fn4895(m, bw)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		v = d
		Z = az
		C = U
		goto i
	}
	t = az
	V = U
	goto v
w:
	m.StepsLeft = b - 1
	bz = Fn1634(m, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = d
		l = c
		n = t
		o = V
		p = 0
		goto a
	}
	z = bz
	goto x
y:
	W = d - 1
	if W != 0 {
		v = W
		Z = t
		C = z
		goto i
	}
	ab = W
	g = 0
	f = z
	goto G
A:
	aC = base.B2i32(d < 0)
	if d < 0 {
		S = d
		at = c
		au = aC
		av = u
		goto j
	}
	A = aC
	goto B
C:
	bE = m.G1
	if bE == 2 {
		goto ac
	}
	B = d
	X = c
ad:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	aE = 0
af:
	if base.B2i32(bL == 0)|base.B2i32(aE == 0) != 0 {
		goto ag
	}
	aG = B
ah:
	bV = m.G1
	if bV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = 1
	b5 = m.G1
	if b5 == aJ {
		k = d
		l = c
		n = A
		o = u
		p = aJ
		goto a
	}
	Y = aI
	goto D
ac:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = bJ
	X = bK
	goto ad
aj:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aF
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = X
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	aI = 0
	goto k
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto af
ag:
	aF = 0
	m.StepsLeft = b - 1
	bT = Fn5036(m, B, X, aF)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aj
	}
	aG = bT
	goto ah
ai:
	aI = aG
	goto k
E:
	aa = 1
	if v != aa {
		S = v
		at = c
		au = aa
		av = C
		goto j
	}
	aK = aa
	goto F
H:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	D = g
	ac = c
al:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto am
	}
	aM = 0
an:
	if base.B2i32(cg == 0)|base.B2i32(aM == 0) != 0 {
		goto ao
	}
	aO = D
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cA = m.G1
	if cA == 1 {
		k = ab
		l = c
		n = g
		o = f
		p = 2
		goto a
	}
	aR = aQ
	goto I
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	D = ce
	ac = cf
	goto al
ar:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aN
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ac
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aQ = 0
	goto l
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aM = cn
	goto an
ao:
	aN = 0
	m.StepsLeft = b - 1
	co = Fn5036(m, D, ac, aN)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ar
	}
	aO = co
	goto ap
aq:
	aQ = aO
	goto l
J:
	cC = base.B2i32(f == 2)
	if f == 2 {
		O = cC
		P = c
		Q = g
		R = f
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cE
	E = e + 8
	goto K
L:
	m.StepsLeft = b - 1
	cG = Fn513(m, f, E, 2, e)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = E
		l = c
		n = g
		o = f
		p = 3
		goto a
	}
	aS = cG
	goto M
N:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aT
	F = base.B2i32(aT == 10)
	goto O
P:
	if F != 0 {
		a1 = w
		ak = F
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = cK
	goto Q
R:
	ad = 0
	cM = m.G1
	if cM == 2 {
		goto as
	}
	i = s
	af = G
	H = w
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	I = ad
av:
	c1 = m.G1
	if c1 != 0 {
		goto aw
	}
	ag = base.B2i32(i == 0)
ax:
	c2 = m.G1
	if c2 == 0 {
		goto ay
	}
	aV = ag
	aW = ad
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
aB:
	c4 = m.G1
	aX = 0
	if base.B2i32(c4 == aX)|base.B2i32(I == aX) != 0 {
		goto aC
	}
e:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(I == 1) != 0 {
		goto aD
	}
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(I == 2) != 0 {
		goto aG
	}
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dl = m.G1
	if dl == 1 {
		k = w
		l = G
		n = g
		o = f
		p = 4
		goto a
	}
	a0 = aZ
	goto S
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	i = cR
	af = cS
	H = cT
	goto at
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ai
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = H
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aZ = 0
	goto m
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	I = c0
	goto av
aw:
	ag = ad
	goto ax
ay:
	if ag != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = ah & 31
	if aU == 27 {
		goto b
	}
	if ah&2048 != 0 {
		goto b
	}
	aV = ah
	aW = base.B2i32(aU != 5)
	goto az
aA:
	if aW != 0 {
		goto e
	}
	if aV&49152 == 0 {
		goto e
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4019(m, i)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ai = 0
		goto f
	}
	goto e
aD:
	m.StepsLeft = b - 1
	Fn4817(m, i, af, H)
	a = m.M
	b = m.StepsLeft
	aY = 1
	c7 = m.G1
	if c7 == aY {
		ai = aY
		goto f
	}
	goto aE
aF:
	aZ = H
	goto m
aG:
	m.StepsLeft = b - 1
	Fn1119(m, i)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ai = 2
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al == 10 {
		O = al
		P = ak
		Q = g
		R = f
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = al
	K = dn
	goto V
W:
	am = 0
	dp = m.G1
	if dp == 2 {
		goto aJ
	}
	j = s
	ao = K
	L = J
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	N = am
aM:
	dE = m.G1
	if dE != 0 {
		goto aN
	}
	ap = base.B2i32(j == 0)
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
	a3 = ap
	a4 = am
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
aS:
	dH = m.G1
	a5 = 0
	if base.B2i32(dH == a5)|base.B2i32(N == a5) != 0 {
		goto aT
	}
g:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(N == 1) != 0 {
		goto aU
	}
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
c:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(N == 2) != 0 {
		goto aX
	}
aY:
	dO = m.G1
	if dO == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dY = m.G1
	if dY == 1 {
		k = J
		l = K
		n = g
		o = f
		p = 5
		goto a
	}
	a8 = a7
	goto X
aJ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	dv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(an)+8))
	j = du
	ao = dv
	L = dw
	goto aK
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ar
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = L
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	a7 = 0
	goto n
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	N = dD
	goto aM
aN:
	ap = am
	goto aO
aP:
	if ap != 0 {
		goto c
	}
	if j&3 != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = aq & 31
	if a2 == 27 {
		goto c
	}
	if aq&2048 != 0 {
		goto c
	}
	a3 = aq
	a4 = base.B2i32(a2 != 5)
	goto aQ
aR:
	if a4 != 0 {
		goto g
	}
	if a3&49152 == 0 {
		goto g
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		ar = 0
		goto h
	}
	goto g
aU:
	m.StepsLeft = b - 1
	Fn4817(m, j, ao, L)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dK = m.G1
	if dK == a6 {
		ar = a6
		goto h
	}
	goto aV
aW:
	a7 = L
	goto n
aX:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ar = 2
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = e + 16
	m.StepsLeft = b
	return s
Z:
	a9 = 1
	m.StepsLeft = b - 1
	Fn4903(m, S, 0, a9)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == a9 {
		k = S
		l = at
		n = au
		o = av
		p = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, a6, a7, a8, a9, ba, an, bb, bc, B, N, bd, be, bf, bg, bh int32
	var bi, bj, bk, ao, bl, bm, bn, bo, bp, s, bq, br, bs, bt, bu, c int32
	var e, ap, O, P, bv, bw, bx, by, bz, bA, bB, f, bC, C, bD, Q int32
	var bE, bF, bG, aq, ar, R, S, bH, as, at, bI, bJ, T, U, bK, au int32
	var bL, bM, bN, bO, bP, bQ, bR, av, bS, bT, bU, bV, bW, bX, bY, aw int32
	var bZ, b0, D, b1, ax, ay, b2, b3, az, b4, b5, b6, b7, b8, b9, aA int32
	var ca, cb, cc, cd, ce, aB, aC, cf, aD, i, g, cg, ch, aE, aF, ci int32
	var cj, ck, V, cl, W, cm, X, cn, co, cp, cq, cr, Y, cs, ct, cu int32
	var d, aG, aH, cv, cw, cx, cy, cz, cA, cB, t, cC, cD, aI, Z, u int32
	var cE, cF, aJ, aK, aL, E, cG, aM, cH, cI, aa, cJ, j, aN, cK, aO int32
	var cL, h, v, cM, cN, aP, cO, F, cP, ab, G, cQ, cR, cS, aQ, ac int32
	var aR, cT, ad, aS, cU, cV, ae, cW, cX, cY, H, I, J, cZ, c0, c1 int32
	var c2, c3, c4, af, c5, c6, c7, aT, c8, w, c9, da, db, ag, dc, aU int32
	var dd, de, df, dg, dh, aV, di, dj, k, aW, dk, dl, dm, dn, do, dp int32
	var dq, K, dr, L, ds, dt, du, x, dv, aX, dw, dx, y, dy, ah, ai int32
	var dz, aY, dA, dB, aZ, a0, dC, dD, dE, aj, ak, al, dF, dG, dH, dI int32
	var dJ, dK, a1, dL, dM, dN, a2, dO, l, dP, dQ, a3, dR, n, o, p int32
	var q, r, dS, dT, dU, dV, dW, dX, z, dY, dZ, d0, am, d1, a4, d2 int32
	var d3, d4, d5, d6, d7, d8, a5, d9, ea, eb int32
	A = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	B = l0
	N = l1
k:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto l
	}
	ao = 0
m:
	if base.B2i32(bd == 0)|base.B2i32(ao == 0) != 0 {
		goto n
	}
	a4 = B
o:
	d2 = m.G1
	if d2 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	B = bb
	N = bc
	goto k
q:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = B
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = N
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	m.StepsLeft = b
	return 0
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = bk
	goto m
n:
	bl = m.G1
	if bl == 2 {
		goto r
	}
	c = B
	e = N
	ap = A
	O = A
	P = A
s:
	bv = m.G1
	if bv == 2 {
		goto t
	}
	f = A
u:
	bC = m.G1
	if bC != 0 {
		goto v
	}
	C = base.B2i32(c <= 0)
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	R = C
	S = O
y:
	bH = m.G1
	as = 0
	if base.B2i32(bH == as)|base.B2i32(f == as) != 0 {
		goto z
	}
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	T = R
	U = S
C:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aD = T
E:
	i = U
	g = aD
F:
	cg = m.G1
	ch = m.G1
	if ch != 0 {
		goto G
	}
	aE = base.B2i32(g != 2)
H:
	if aE != 0 {
		goto I
	}
	aF = 1
J:
	if aF != 0 {
		goto K
	}
	W = c
L:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	w = W
N:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	ag = e
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	l = w
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = m.G1
	if d1 == 1 {
		goto q
	}
	a4 = am
	goto o
r:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	br = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bq
	e = bu
	ap = br
	O = bs
	P = bt
	goto s
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = r
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = P
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	am = 0
	goto c
t:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto u
v:
	C = ap
	goto w
x:
	if C != 0 {
		aq = C
		ar = O
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = base.B2i32(c == 1)
	if c == 1 {
		T = bE
		U = Q
		goto C
	}
	bF = base.B2i32(c != 2)
	if c != 2 {
		aq = bF
		ar = Q
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = Q
	g = bG
	goto F
f:
	R = aq
	S = ar
	goto y
z:
	at = 1
	m.StepsLeft = b - 1
	Fn4903(m, c, at, 2)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == at {
		n = c
		o = e
		p = R
		q = S
		r = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	au = 0
	bL = m.G1
	if bL == 2 {
		goto T
	}
	av = au
U:
	bS = m.G1
	if bS == 2 {
		goto V
	}
	aw = au
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	D = av
Y:
	b1 = m.G1
	ax = 0
	if base.B2i32(b1 == ax)|base.B2i32(aw == ax) != 0 {
		goto Z
	}
	az = D
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 1
	cf = m.G1
	if cf == aC {
		n = c
		o = e
		p = T
		q = U
		r = aC
		goto a
	}
	aD = aB
	goto E
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	av = bR
	goto U
ac:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ay
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aA
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = D
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aA
	aB = 0
	goto g
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = bY
	goto W
X:
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	D = b0
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	b2 = Fn2943(m, D, ay)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ac
	}
	az = b2
	goto aa
ab:
	aB = az
	goto g
G:
	aE = P
	goto H
I:
	aF = cg
	goto J
K:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	V = c
ae:
	cl = m.G1
	if cl == 0 {
		am = V
		goto c
	}
	W = V
	goto L
ad:
	m.StepsLeft = b - 1
	cj = Fn4798(m, c, e)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = c
		o = e
		p = g
		q = i
		r = 2
		goto a
	}
	V = cj
	goto ae
M:
	X = 0
	cn = m.G1
	if cn == 2 {
		goto af
	}
	d = i
	aG = X
	aH = X
ag:
	cv = m.G1
	if cv == 2 {
		goto ah
	}
	t = X
ai:
	cC = m.G1
	if cC == 0 {
		goto aj
	}
	Z = aG
	u = aH
ak:
	cE = m.G1
	if cE|Z == 0 {
		goto al
	}
	E = Z
am:
	cG = m.G1
	aM = 0
	if base.B2i32(cG == aM)|base.B2i32(t == aM) != 0 {
		goto an
	}
	aa = d
ao:
	cJ = m.G1
	if cJ == 0 {
		ac = aa
		aR = E
		goto ap
	}
	j = aa
	aN = E
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
	h = j
	v = aN
d:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 1) != 0 {
		goto as
	}
	F = v
at:
	cP = m.G1
	if base.B2i32(cP == 0)&base.B2i32(F == 2) != 0 {
		ad = h
		aS = F
		goto au
	}
	ab = h
	G = F
av:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(t == 2) != 0 {
		goto aw
	}
	aQ = ab
ax:
	ac = aQ
	aR = G
ap:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	ad = ac
	aS = aR
au:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	ae = ad
aA:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 3) != 0 {
		goto aB
	}
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c8 = m.G1
	if c8 == 1 {
		n = W
		o = e
		p = g
		q = i
		r = 3
		goto a
	}
	w = aT
	goto N
af:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = cs
	aG = cu
	aH = ct
	goto ag
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = J
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = H
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = u
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	aT = 0
	goto h
ah:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	t = cB
	goto ai
aj:
	cD = m.G0
	aI = cD - 16
	m.G0 = aI
	Z = base.B2i32(d&255 == 14)
	u = aI
	goto ak
al:
	cF = base.B2i32(d == 0)
	if d == 0 {
		h = d
		v = cF
		goto d
	}
	aJ = d & 3
	if aJ != 0 {
		h = d
		v = aJ
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = base.B2i32(aK&31 != 20)
	if aK&31 != 20 {
		j = d
		aN = aL
		goto aq
	}
	E = aL
	goto am
an:
	m.StepsLeft = b - 1
	cH = Fn4335(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		H = d
		I = E
		J = 0
		goto b
	}
	aa = cH
	goto ao
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = base.B2i32(aO&31 != 5)
	if aO&31 != 5 {
		h = j
		v = cL
		goto d
	}
	ab = j
	G = j
	goto av
as:
	m.StepsLeft = b - 1
	cN = Fn2847(m, h, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cO = m.G1
	if cO == aP {
		H = h
		I = v
		J = aP
		goto b
	}
	F = cN
	goto at
aw:
	m.StepsLeft = b - 1
	cR = Fn4344(m, G)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		H = ab
		I = G
		J = 2
		goto b
	}
	aQ = cR
	goto ax
ay:
	m.G0 = u + 16
	aT = ac
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	cV = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = cV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16831385, u)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		H = ae
		I = aS
		J = 3
		goto b
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	da = Fn4784(m, w)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		n = w
		o = e
		p = g
		q = i
		r = 4
		goto a
	}
	ag = da
	goto P
Q:
	aU = 0
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	k = 16
	aW = aU
aF:
	dk = m.G1
	if dk == 2 {
		goto aG
	}
	K = aU
aH:
	dr = m.G1
	if dr != 0 {
		goto aI
	}
	L = base.B2i32(k < 0)
aJ:
	ds = m.G1
	if ds == 0 {
		goto aK
	}
	x = L
aL:
	dv = m.G1
	aX = 0
	if base.B2i32(dv == aX)|base.B2i32(K == aX) != 0 {
		goto aM
	}
	y = k
aN:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
	ah = y
	ai = x
aP:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(K == 1) != 0 {
		goto aQ
	}
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	aZ = ah
	a0 = ai
aT:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(K == 2) != 0 {
		goto aU
	}
aV:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dO = m.G1
	if dO == 1 {
		n = w
		o = ag
		p = g
		q = i
		r = 5
		goto a
	}
	l = a2
	goto R
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aV)))
	dj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	k = di
	aW = dj
	goto aF
e:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = al
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aj
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ak
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	a2 = 0
	goto i
aG:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	K = dq
	goto aH
aI:
	L = aW
	goto aJ
aK:
	if L != 0 {
		ah = k
		ai = L
		goto aP
	}
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	du = *(*int32)(unsafe.Add(a, uint32(dt+552)))
	x = du
	goto aL
aM:
	m.StepsLeft = b - 1
	dw = Fn1430(m, x, k)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aj = k
		ak = x
		al = 0
		goto e
	}
	y = dw
	goto aN
aO:
	if y == 0 {
		aZ = y
		a0 = x
		goto aT
	}
	a2 = y
	goto i
aQ:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dA = m.G1
	if dA == aY {
		aj = ah
		ak = ai
		al = aY
		goto e
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aj = aZ
		ak = a0
		al = 2
		goto e
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 2784
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	a3 = dQ + 28
	dR = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(a3))) = l
	am = 2
	goto c
p:
	m.StepsLeft = b
	return a4
}
func Fn1236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bQ, bR, bS, bT, bU, z, bV, bW, bX, bY, bZ, b0, c, au, J int32
	var av, A, d, b1, b2, b3, b4, b5, b6, b7, h, b8, aW, W, b9, ca int32
	var cb, cc, cd, aw, ce, cf, cg, aX, aY, aZ, ch, ci, cj, ck, cl, cm int32
	var cn, X, co, cp, cq, cr, K, L, Y, cs, a0, ct, a1, cu, cv, ax int32
	var cw, Z, cx, cy, a2, cz, B, cA, a3, ay, cB, cC, cD, a4, cE, az int32
	var aA, aB, cF, cG, cH, cI, cJ, cK, aC, cL, cM, cN, aD, cO, f, cP int32
	var N, cQ, O, aa, aE, P, Q, r, cR, a5, aF, cS, R, cT, cU, cV int32
	var cW, cX, S, cY, cZ, c0, c1, c2, e, a6, a7, aG, aH, c3, c4, c5 int32
	var c6, c7, c8, c9, ab, da, a8, ac, ad, db, a9, dc, ba, dd, de, i int32
	var df, ae, aI, af, ag, dg, bb, bc, ah, ai, dh, bd, di, dj, be, dk int32
	var bf, aJ, dl, dm, bg, dn, bh, bi, aK, aL, do, dp, dq, dr, bj, s int32
	var ds, aM, aN, aO, aP, aQ, dt, du, dv, dw, dx, dy, T, dz, dA, dB int32
	var bk, dC, aj, dD, dE, dF, g, dG, t, bl, bm, dH, ak, aR, dI, dJ int32
	var dK, al, dL, am, dM, C, u, bn, bo, dN, U, dO, an, dP, ao, dQ int32
	var ap, dR, aS, D, bp, bq, br, bs, aT, bt, bu, bv, aU, bw, bx, dS int32
	var V, by, dT, aq, v, w, dU, dV, dW, ar, dX, dY, dZ, bz, d0, d1 int32
	var as, d2, d3, d4, at, d5, bA, bB, bC, bD, bE, d6, x, E, F, G int32
	var H, d7, d8, d9, bF, bG, bH, bI, bJ, ea, bK, eb, ec, ed, ee, ef int32
	var eg, eh, bL, ei, ej, ek, el, em, en, eo, bM, ep, eq, aV, er, bN int32
	var bO, es, et, eu, ev, ew, ex, ey, bP, ez, eA, eB, eC, eD, eE, eF int32
	var j, k, l, n, o, p, q, eG, eH, eI, eJ, eK, eL, I, eM, eN int32
	var eO int32
	y = 0
	bQ = m.G1
	if bQ == 2 {
		goto k
	}
	c = l0
	au = y
	J = y
	av = y
	A = y
	d = y
l:
	b1 = m.G1
	if b1 == 2 {
		goto m
	}
	h = y
n:
	b8 = m.G1
	aW = 0
	if base.B2i32(b8 == aW)|base.B2i32(h == aW) != 0 {
		goto o
	}
	f = av
p:
	cP = m.G1
	if cP != 0 {
		goto q
	}
	N = base.B2i32(c == 0)
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	P = N
	Q = J
	r = A
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	aF = P
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aj = aF
i:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	g = aj
z:
	dG = m.G1
	if dG == 0 {
		goto A
	}
	ak = c
	aR = Q
B:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	al = ak
D:
	dL = m.G1
	if dL != 0 {
		goto E
	}
	am = base.B2i32(al == 0)
F:
	dM = m.G1
	if dM == 0 {
		goto G
	}
	C = am
H:
	u = al
	bn = r
	bo = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto J
	}
	aq = u
	v = bn
	w = bo
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	ar = aq
M:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	bz = ar
O:
	d0 = m.G1
	if d0 == 0 {
		goto P
	}
	as = bz
Q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	at = as
S:
	d5 = m.G1
	if at != 0 {
		goto T
	}
	bA = 1
U:
	if bA == 0 {
		u = at
		bn = v
		bo = w
		goto I
	}
	bB = at
	bC = C
	bD = v
	bE = w
V:
	d6 = m.G1
	if d6 == 0 {
		goto W
	}
	x = bB
	E = g
	F = bC
	G = bD
	H = bE
c:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	bF = x
	bG = E
	bH = F
	bI = G
	bJ = H
aa:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 8) != 0 {
		goto ab
	}
ac:
	eF = m.G1
	if eF == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bV
	au = b0
	J = bW
	av = bX
	A = bY
	d = bZ
	goto l
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = q
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	m.StepsLeft = b
	return 0
m:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	h = b7
	goto n
o:
	W = 0
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	aX = W
	aY = W
	aZ = W
af:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	X = W
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	K = aX
	L = aY
	Y = aZ
aj:
	cs = m.G1
	if L != 0 {
		goto ak
	}
	a0 = 1
al:
	if a0 != 0 {
		goto am
	}
	Z = K
an:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(X == 1) != 0 {
		goto ao
	}
	B = Z
ap:
	cA = m.G1
	if cA == 0 {
		goto aq
	}
	ay = L
ar:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(X == 2) != 0 {
		goto as
	}
	a4 = ay
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		j = c
		k = au
		l = J
		n = av
		o = A
		p = d
		q = 0
		goto a
	}
	f = aD
	goto p
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	aX = ce
	aY = cg
	aZ = cf
	goto af
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aB
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = Y
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aD = 0
	goto f
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	X = cn
	goto ah
ai:
	cp = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	cq = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	K = cp
	L = base.B2i32(cq == 0)
	Y = cr
	goto aj
ak:
	a0 = cs
	goto al
am:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(X == a1) != 0 {
		goto av
	}
	ax = K
aw:
	cw = m.G1
	if cw == 0 {
		goto ax
	}
	Z = ax
	goto an
av:
	m.StepsLeft = b - 1
	cu = Fn1440(m, Y, K, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		az = K
		aA = L
		aB = 0
		goto g
	}
	ax = cu
	goto aw
ax:
	aD = ax
	goto f
ao:
	m.StepsLeft = b - 1
	cy = Fn1440(m, Y, Z, 7, 20)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cz = m.G1
	if cz == a2 {
		az = Z
		aA = L
		aB = a2
		goto g
	}
	B = cy
	goto ap
aq:
	a3 = B + 12
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	ay = a3
	goto ar
as:
	m.StepsLeft = b - 1
	cC = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		az = B
		aA = ay
		aB = 2
		goto g
	}
	a4 = cC
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+16))) = a4
	aD = B
	goto f
q:
	N = au
	goto r
s:
	if N != 0 {
		x = c
		E = N
		F = J
		G = A
		H = d
		goto c
	}
	if c&3 != 0 {
		x = c
		E = N
		F = J
		G = A
		H = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = O & 31
	if aa == 27 {
		x = c
		E = O
		F = aa
		G = A
		H = d
		goto c
	}
	aE = O & 2048
	if aE != 0 {
		x = c
		E = O
		F = aa
		G = aE
		H = d
		goto c
	}
	P = O
	Q = base.B2i32(aa != 5)
	r = aE
	goto t
u:
	if Q != 0 {
		aj = P
		goto i
	}
	a5 = base.B2i32(P&49152 == 0)
	if P&49152 == 0 {
		aj = a5
		goto i
	}
	aF = a5
	goto v
w:
	R = 0
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	e = c
	a6 = R
	a7 = R
	aG = R
	aH = R
az:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	ab = R
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	ac = a6
	ad = a7
aD:
	db = m.G1
	if ad != 0 {
		goto aE
	}
	a9 = 1
aF:
	if a9 == 0 {
		s = ac
		goto b
	}
	dc = m.G1
	ba = 0
	if base.B2i32(dc == ba)|base.B2i32(ab == ba) != 0 {
		goto aG
	}
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
	ae = ac
	aI = ad
	af = aG
	ag = aH
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	ah = ae
	ai = aI
aL:
	dh = m.G1
	if ai != 0 {
		goto aM
	}
	bd = 1
aN:
	if bd != 0 {
		goto aO
	}
	aJ = ah
aP:
	dl = m.G1
	if dl == 0 {
		goto aQ
	}
	bh = aJ
	bi = ai
aR:
	aK = bh
	aL = bi
aS:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ab == 2) != 0 {
		goto aT
	}
aU:
	dq = m.G1
	if dq == 0 {
		goto aV
	}
	bj = aK
aW:
	s = bj
b:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
j:
	bk = 1
	dC = m.G1
	if dC == bk {
		j = c
		k = aF
		l = Q
		n = f
		o = r
		p = d
		q = bk
		goto a
	}
	goto x
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = cY
	a6 = c2
	a7 = cZ
	aG = c1
	aH = c0
	goto az
h:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aQ
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aO
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	goto j
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ab = c9
	goto aB
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = a8
	ad = base.B2i32(a8&1074321408 == 0)
	goto aD
aE:
	a9 = db
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aM = ac
		aN = ad
		aO = aG
		aP = aH
		aQ = 0
		goto h
	}
	goto aH
aI:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&8192 == 0 {
		s = i
		goto b
	}
	if i&1073745920 == 0 {
		s = i
		goto b
	}
	if e == 0 {
		s = i
		goto b
	}
	if e&3 != 0 {
		s = i
		goto b
	}
	if i&31 == 27 {
		s = i
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = i
	aI = 1
	af = base.B2i32(uint32(i&532676608) < 12582912)
	ag = df
	goto aJ
aK:
	if af != 0 {
		aK = ae
		aL = aI
		goto aS
	}
	bb = 127
	bc = int32(uint32(ae)>>22) & bb
	ah = bc
	ai = base.B2i32(bc != bb)
	goto aL
aM:
	bd = dh
	goto aN
aO:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(ab == 1) != 0 {
		goto aY
	}
	bf = ah
aZ:
	aJ = bf
	goto aP
aY:
	m.StepsLeft = b - 1
	dj = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	dk = m.G1
	if dk == be {
		aM = ah
		aN = ai
		aO = af
		aP = ag
		aQ = be
		goto h
	}
	bf = dj
	goto aZ
aQ:
	m.StepsLeft = b - 1
	dm = Fn611(m, aJ)
	a = m.M
	b = m.StepsLeft
	bg = dm + 12
	dn = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bg
	bi = dn
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn3975(m, e, ag, 0, aL)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aM = aK
		aN = aL
		aO = af
		aP = ag
		aQ = 2
		goto h
	}
	goto aU
aV:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = dr
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = s & -3145729
	goto j
y:
	m.StepsLeft = b - 1
	dE = Fn1043(m, c, 17110624)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = c
		k = aj
		l = Q
		n = f
		o = r
		p = d
		q = 2
		goto a
	}
	g = dE
	goto z
A:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = base.B2i32(t == 0)
	if t == 0 {
		bF = t
		bG = g
		bH = bl
		bI = r
		bJ = d
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bm
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = dH
	aR = bl
	goto B
C:
	m.StepsLeft = b - 1
	dJ = Fn4419(m, 747, ak, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = ak
		k = g
		l = aR
		n = f
		o = r
		p = d
		q = 3
		goto a
	}
	al = dJ
	goto D
E:
	am = aR
	goto F
G:
	if am != 0 {
		bB = al
		bC = am
		bD = r
		bE = d
		goto V
	}
	C = g + 8
	goto H
J:
	U = u + 9
	if U&3 == 0 {
		D = U
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dO == 0 {
		goto a0
	}
	an = u + 10
	if an&3 == 0 {
		D = an
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dP == 0 {
		V = an
		goto e
	}
	ao = u + 11
	if ao&3 == 0 {
		D = ao
		goto d
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dQ == 0 {
		V = ao
		goto e
	}
	ap = u + 12
	if ap&3 == 0 {
		D = ap
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dR == 0 {
		V = ap
		goto e
	}
	aS = u + 13
	if aS&3 != 0 {
		V = aS
		goto e
	}
	D = aS
d:
	bp = D - 5
	bq = D - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	aT = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = aT
		goto a1
	}
	bv = bs
	aU = aT
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dS != 0 {
		bv = bx
		aU = aU + bw
		goto a2
	}
	V = bx
e:
	by = V - U
a3:
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = U
	v = by
	w = dT
	goto K
a0:
	by = 0
	goto a3
L:
	m.StepsLeft = b - 1
	dV = Fn4022(m, aq, v, w)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = aq
		k = g
		l = C
		n = f
		o = v
		p = w
		q = 4
		goto a
	}
	ar = dV
	goto M
N:
	m.StepsLeft = b - 1
	dY = Fn183(m, f, ar)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = ar
		k = g
		l = C
		n = f
		o = v
		p = w
		q = 5
		goto a
	}
	bz = dY
	goto O
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	as = d1
	goto Q
R:
	m.StepsLeft = b - 1
	d3 = Fn4419(m, 747, as, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = as
		k = g
		l = C
		n = f
		o = v
		p = w
		q = 6
		goto a
	}
	at = d3
	goto S
T:
	bA = d5
	goto U
W:
	m.StepsLeft = b
	return f
X:
	m.StepsLeft = b - 1
	Fn1119(m, x)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = x
		k = E
		l = F
		n = f
		o = G
		p = H
		q = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bK = 0
	eb = m.G1
	if eb == 2 {
		goto a4
	}
	bL = bK
a5:
	ei = m.G1
	if ei == 2 {
		goto a6
	}
	bM = bK
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	aV = bL
a9:
	er = m.G1
	bN = 0
	if base.B2i32(er == bN)|base.B2i32(bM == bN) != 0 {
		goto ba
	}
bb:
	et = m.G1
	if et == 0 {
		goto bc
	}
bd:
	eE = m.G1
	if eE == 1 {
		j = bF
		k = bG
		l = bH
		n = f
		o = bI
		p = bJ
		q = 8
		goto a
	}
	goto ac
a4:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bL = eh
	goto a5
be:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bO
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bP
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aV
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bP
	goto bd
a6:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bM = eo
	goto a7
a8:
	eq = *(*int32)(unsafe.Add(a, _consts[28]))
	aV = eq
	goto a9
ba:
	bO = 0
	m.StepsLeft = b - 1
	Fn1016(m, aV, 16777912, bO)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto be
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bW, bX, bY, bZ, b0, f, b1, b2, b3, b4, b5, b6, b7, b8, aW int32
	var aj, Q, i, c, v, ak, F, b9, ca, cb, cc, cd, ce, cf, g, cg int32
	var ch, aX, j, ci, aY, cj, ck, cl, cm, cn, co, cp, R, cq, cr, cs int32
	var ct, cu, cv, cw, cx, aZ, cy, cz, a0, cA, cB, cC, cD, cE, cF, a1 int32
	var cG, cH, cI, cJ, cK, a2, cL, e, cM, G, cN, cO, cP, a3, cQ, a4 int32
	var S, cR, al, cS, cT, cU, cV, cW, T, cX, cY, cZ, c0, w, U, a5 int32
	var a6, c1, c2, c3, c4, c5, c6, c7, am, c8, c9, a7, H, k, da, db int32
	var a8, dc, dd, a9, V, de, ba, df, dg, an, ao, dh, bb, di, dj, bc int32
	var bd, be, bf, dk, dl, dm, dn, do, dp, W, dq, dr, ds, bg, dt, ap int32
	var du, bh, bi, bj, aq, l, x, y, dv, dw, dx, bk, ar, bl, bm, bn int32
	var bo, as, dy, at, dz, dA, dB, dC, dD, au, dE, dF, dG, d, bp, bq int32
	var dH, dI, dJ, dK, dL, dM, dN, I, dO, dP, br, av, z, dQ, bs, dR int32
	var dS, X, dT, bt, aw, dU, bu, dV, dW, J, dX, K, dY, bv, dZ, bw int32
	var d0, ax, d1, Y, d2, d3, d4, bx, d5, d6, by, ay, az, d7, d8, d9 int32
	var bz, ea, Z, aa, ab, eb, ec, ed, ee, ef, eg, aA, eh, ei, ej, bA int32
	var ek, aB, el, bB, aC, em, bC, bD, bE, n, aD, en, eo, L, bF, bG int32
	var ep, eq, er, aE, es, ac, et, eu, ev, bH, N, ew, ex, ey, ez, aF int32
	var eA, bI, eB, A, eC, eD, eE, eF, eG, B, eH, eI, eJ, eK, eL, eM int32
	var C, bJ, aG, aH, aI, aJ, eN, eO, eP, eQ, eR, eS, eT, ad, eU, eV int32
	var ae, eW, bK, O, bL, bM, af, bN, D, P, eX, bO, eY, eZ, bP, e0 int32
	var ag, e1, bQ, e2, e3, aK, e4, bR, aL, aM, aN, aO, e5, e6, ah, e7 int32
	var e8, bS, e9, aP, fa, bT, fb, fc, fd, aQ, aR, aS, aT, aU, aV, fe int32
	var ff, fg, fh, fi, fj, E, fk, fl, fm, fn, fo, bU, bV, fp, o, p int32
	var q, r, s, t, u, fq, fr, fs, ft, fu, fv, h, fw, fx, fy int32
	_ = fb
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto n
	}
	aW = l0
	aj = l1
	Q = l2
	i = l3
	c = l4
	v = l5
	ak = ai
	F = ai
o:
	b9 = m.G1
	if b9 == 2 {
		goto p
	}
	g = ai
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	j = aW
s:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	e = aj
u:
	cM = m.G1
	if cM != 0 {
		goto v
	}
	G = base.B2i32(i&1 == 0)
w:
	cN = m.G1
	if G|cN != 0 {
		goto x
	}
	S = i >> 1
y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ap = v
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	aq = S
	l = ap
	x = G
	y = F
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	as = aq
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aB = c
G:
	el = m.G1
	if el == 0 {
		goto H
	}
	bD = as
	bE = aB
I:
	n = bD
	aD = bE
f:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto J
	}
	L = l | x
	bF = base.B2i32(e != 2)
K:
	if bF != 0 {
		goto L
	}
	bG = 1
M:
	if bG != 0 {
		goto N
	}
	ac = L
O:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	bH = ac
Q:
	N = bH
R:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	aF = e
T:
	eA = m.G1
	if aF != 0 {
		goto U
	}
	bI = 1
V:
	if bI != 0 {
		goto W
	}
	bV = N
X:
	fp = m.G1
	if fp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 32
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = b1
	aj = b8
	Q = b2
	i = b3
	c = b4
	v = b5
	ak = b6
	F = b7
	goto o
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = u
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = t
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 32
	m.StepsLeft = b
	return 0
p:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto q
r:
	ch = m.G0
	aX = ch - 16
	m.G0 = aX
	j = aX
	goto s
t:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	R = Q
aa:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	aZ = 0
ac:
	if base.B2i32(cq == 0)|base.B2i32(aZ == 0) != 0 {
		goto ad
	}
	a0 = R
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		o = aj
		p = i
		q = c
		r = v
		s = ak
		t = F
		u = 0
		goto a
	}
	e = a2
	goto u
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	R = cp
	goto aa
ag:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + a1
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = R
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a1
	a2 = 0
	goto g
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = cx
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn2847(m, R, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ag
	}
	a0 = cy
	goto ae
af:
	a2 = a0
	goto g
v:
	G = ak
	goto w
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 1) != 0 {
		goto ah
	}
	a4 = i
ai:
	S = a4
	goto y
ah:
	m.StepsLeft = b - 1
	cP = Fn2657(m, i)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cQ = m.G1
	if cQ == a3 {
		o = e
		p = i
		q = c
		r = v
		s = G
		t = F
		u = a3
		goto a
	}
	a4 = cP
	goto ai
z:
	al = 0
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	w = v
	U = 16783461
	a5 = al
	a6 = al
ak:
	c1 = m.G1
	if c1 == 2 {
		goto al
	}
	am = al
am:
	c8 = m.G1
	if c8 == 0 {
		goto an
	}
	H = a5
	k = a6
ao:
	da = m.G1
	if da == 0 {
		goto ap
	}
	db = m.G1
	a8 = 0
	if base.B2i32(db == a8)|base.B2i32(am == a8) != 0 {
		goto aq
	}
ar:
	dd = m.G1
	if dd != 0 {
		goto as
	}
	a9 = base.B2i32(w != 2)
at:
	V = a9
h:
	de = m.G1
	if de == 0 {
		goto au
	}
	ba = V
av:
	df = m.G1
	if df == 0 {
		goto aw
	}
	an = w
	ao = U
ax:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(am == 1) != 0 {
		goto ay
	}
az:
	dj = m.G1
	if dj == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		o = e
		p = S
		q = c
		r = v
		s = G
		t = F
		u = 2
		goto a
	}
	ap = bg
	goto A
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	cY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = cX
	U = cY
	a5 = c0
	a6 = cZ
	goto ak
j:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bf
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	bg = 0
	goto i
al:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	am = c7
	goto am
an:
	c9 = m.G0
	a7 = c9 - 32
	m.G0 = a7
	H = 1
	k = a7
	goto ao
ap:
	switch w {
	case 0:
		goto aB
	default:
	case 6:
		V = H
		goto h
	}
	ba = H
	goto av
aB:
	V = 0
	goto h
aq:
	m.StepsLeft = b - 1
	Fn1029(m, 17119344, k)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bc = w
		bd = U
		be = H
		bf = 0
		goto j
	}
	goto ar
as:
	a9 = H
	goto at
au:
	m.G0 = k + 32
	bg = V
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	dg = *(*int32)(unsafe.Add(a, _consts[6]))
	an = dg
	ao = k + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1016(m, an, 17119344, ao)
	a = m.M
	b = m.StepsLeft
	bb = 1
	di = m.G1
	if di == bb {
		bc = an
		bd = ao
		be = ba
		bf = bb
		goto j
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if ap != 0 {
		goto aC
	}
	bh = 64
aD:
	bi = -9
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	bj = 2
	aq = bj
	l = bh
	x = S & bi
	y = base.B2i32(c&bi == bj)
	goto C
aC:
	bh = 0
	goto aD
D:
	if y != 0 {
		n = aq
		aD = c
		goto f
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if dw&31 != 12 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 < uint32(dx-1) {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bk == 0 {
		goto b
	}
	ar = bk
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 17110624 {
		goto aF
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	if bl != 0 {
		ar = bl
		goto aE
	}
b:
	bm = 0
aG:
	bn = 0
	bo = base.B2i32(bm == bn)
	if bo == bn {
		goto aH
	}
	as = bo
	goto E
aF:
	bm = 1
	goto aG
aH:
	n = c
	aD = c
	goto f
F:
	at = 0
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	d = c
	bp = at
	bq = at
aJ:
	dH = m.G1
	if dH == 2 {
		goto aK
	}
	I = at
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	av = bp
	z = bq
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	X = av
aP:
	dT = m.G1
	if X != 0 {
		goto aQ
	}
	bt = 1
aR:
	if bt != 0 {
		goto aS
	}
	K = X
aT:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(I == 1) != 0 {
		goto aU
	}
	ax = d
aV:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	Y = ax
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(I == 2) != 0 {
		goto aY
	}
	bx = Y
aZ:
	d5 = m.G1
	if d5 == 0 {
		goto a0
	}
	by = bx
a1:
	ay = by
	az = K
a2:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(I == 3) != 0 {
		goto a3
	}
	bz = az
a4:
	ea = m.G1
	if ea == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ek = m.G1
	if ek == 1 {
		o = e
		p = as
		q = c
		r = l
		s = x
		t = y
		u = 3
		goto a
	}
	aB = bA
	goto G
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	dF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = dE
	bp = dG
	bq = dF
	goto aJ
c:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ab
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = z
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	bA = 0
	goto k
aK:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	I = dN
	goto aL
aM:
	dP = m.G0
	br = dP - 16
	m.G0 = br
	av = base.B2i32(d == 0)
	z = br
	goto aN
aO:
	if av != 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = base.B2i32(bs&31 == 5)
	if bs&31 == 5 {
		ay = d
		az = dR
		goto a2
	}
l:
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	X = dS
	goto aP
aQ:
	bt = dT
	goto aR
aS:
	aw = X
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	bu = 0
	if base.B2i32(dU == bu)|base.B2i32(I == bu) != 0 {
		goto a7
	}
	J = aw
a8:
	dX = m.G1
	if dX == 0 {
		goto a9
	}
ba:
	K = J
	goto aT
a7:
	m.StepsLeft = b - 1
	dV = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		Z = d
		aa = aw
		ab = 0
		goto c
	}
	J = dV
	goto a8
a9:
	*(*int32)(unsafe.Add(a, _consts[29])) = J
	if J == 0 {
		aw = J
		goto a6
	}
	goto ba
aU:
	bv = 0
	m.StepsLeft = b - 1
	dZ = Fn5043(m, d, K, bv, bv, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d0 = m.G1
	if d0 == bw {
		Z = d
		aa = K
		ab = bw
		goto c
	}
	ax = dZ
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	Y = z + 12
	goto aX
aY:
	m.StepsLeft = b - 1
	d3 = Fn4050(m, Y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		Z = Y
		aa = K
		ab = 2
		goto c
	}
	bx = d3
	goto aZ
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	by = d6
	goto a1
a3:
	m.StepsLeft = b - 1
	d8 = Fn1278(m, ay)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		Z = ay
		aa = az
		ab = 3
		goto c
	}
	bz = d8
	goto a4
a5:
	m.G0 = z + 16
	bA = bz
	goto k
H:
	bB = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	em = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if em != 0 {
		goto bb
	}
	bC = 2
bc:
	bD = bC
	bE = aC
	goto I
bb:
	bC = aC
	goto bc
J:
	L = aD
	bF = l
	goto K
L:
	bG = en
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 4) != 0 {
		goto bd
	}
	aE = L
be:
	es = m.G1
	if es == 0 {
		N = aE
		goto R
	}
	ac = aE
	goto O
bd:
	m.StepsLeft = b - 1
	eq = Fn1254(m, Q, n, L)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		o = e
		p = n
		q = L
		r = l
		s = x
		t = y
		u = 4
		goto a
	}
	aE = eq
	goto be
P:
	m.StepsLeft = b - 1
	eu = Fn1255(m, e, n, ac)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		o = e
		p = n
		q = ac
		r = l
		s = x
		t = y
		u = 5
		goto a
	}
	bH = eu
	goto Q
S:
	ex = *(*int32)(unsafe.Add(a, _consts[7]))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	m.StepsLeft = b - 1
	ez = Fn4896(m, ey)
	a = m.M
	b = m.StepsLeft
	aF = base.B2i32(base.B2i32(ez != 0) == 0)
	goto T
U:
	bI = eA
	goto V
W:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 6) != 0 {
		goto bf
	}
bg:
	fo = m.G1
	if fo != 0 {
		goto bh
	}
	bU = 2
bi:
	bV = bU
	goto X
bf:
	A = 0
	eC = m.G1
	if eC == 2 {
		goto bj
	}
	C = N
	bJ = A
	aG = A
	aH = A
	aI = A
	aJ = A
bk:
	eN = m.G1
	if eN == 2 {
		goto bl
	}
	ad = A
bm:
	eU = m.G1
	if eU == 0 {
		goto bn
	}
	ae = bJ
bo:
	eW = m.G1
	if eW == 0 {
		goto bp
	}
	O = ae
	bL = aH
	bM = aI
	af = aJ
bq:
	bN = aG
	D = bL
	P = bM
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto bs
	}
	ag = bN
bt:
	e1 = m.G1
	bQ = 0
	if base.B2i32(e1 == bQ)|base.B2i32(ad == bQ) != 0 {
		goto bu
	}
	aK = ag
bv:
	e4 = m.G1
	if e4 == 0 {
		goto bw
	}
	bR = O
	aL = aK
	aM = D
	aN = P
	aO = af
bx:
	e5 = m.G1
	if e5 == 0 {
		goto by
	}
	ah = bR
bz:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ad == 1) != 0 {
		goto bA
	}
	aP = ah
bB:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(ad == 2) != 0 {
		goto bC
	}
d:
	fd = m.G1
	if fd == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fn = m.G1
	if fn == 1 {
		o = aF
		p = n
		q = N
		r = l
		s = x
		t = y
		u = 6
		goto a
	}
	goto bg
bj:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	eI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = eH
	bJ = eL
	aG = eM
	aH = eI
	aI = eJ
	aJ = eK
	goto bk
e:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aV
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aU
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	goto m
bl:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	ad = eT
	goto bm
bn:
	m.StepsLeft = b - 1
	eV = Fn1155(m)
	a = m.M
	b = m.StepsLeft
	ae = base.B2i32(eV == 0)
	goto bo
bp:
	if ae != 0 {
		bR = ae
		aL = aG
		aM = aH
		aN = aI
		aO = aJ
		goto bx
	}
	bK = 0
	O = C + 8
	bL = bK
	bM = bK
	af = C + 16
	goto bq
bs:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if bO&8192 == 0 {
		goto bD
	}
	if uint32(int32(uint32(bO)>>15)&127) <= uint32(D) {
		goto d
	}
	bP = O
bE:
	e0 = *(*int32)(unsafe.Add(a, uint32(bP+P)))
	ag = e0
	goto bt
bD:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY <= D {
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	bP = eZ
	goto bE
bu:
	m.StepsLeft = b - 1
	e2 = Fn5057(m, ag)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		aQ = O
		aR = ag
		aS = D
		aT = P
		aU = af
		aV = 0
		goto e
	}
	aK = e2
	goto bv
bw:
	bN = aK
	D = D + 1
	P = P + 4
	goto br
by:
	m.StepsLeft = b - 1
	e6 = Fn1162(m)
	a = m.M
	b = m.StepsLeft
	ah = e6
	goto bz
bA:
	m.StepsLeft = b - 1
	e8 = Fn4347(m, ah)
	a = m.M
	b = m.StepsLeft
	bS = 1
	e9 = m.G1
	if e9 == bS {
		aQ = ah
		aR = aL
		aS = aM
		aT = aN
		aU = aO
		aV = bS
		goto e
	}
	aP = e8
	goto bB
bC:
	bT = 0
	m.StepsLeft = b - 1
	fb = Fn870(m, C, aP, bT, bT, 98)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		aQ = aP
		aR = aL
		aS = aM
		aT = aN
		aU = aO
		aV = 2
		goto e
	}
	goto d
bh:
	bU = N
	goto bi
Y:
	m.G0 = j + 16
	m.StepsLeft = b
	return bV
}
func Fn1260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bL, bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, c, aG, aH, D int32
	var aI, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aJ, b4, b5, E, F int32
	var r, b6, aK, b7, b8, b9, ca, cb, ai, cc, cd, ce, s, t, G, cf int32
	var cg, ch, ci, cj, ck, cl, aj, cm, cn, aL, co, cp, aM, aN, cq, cr int32
	var ak, cs, H, ct, cu, aO, cv, aP, cw, aQ, aR, cx, cy, cz, cA, cB int32
	var cC, al, cD, cE, cF, am, cG, f, cH, cI, u, aS, cJ, I, cK, cL int32
	var cM, cN, cO, J, cP, cQ, cR, cS, K, aT, aU, aV, cT, cU, cV, cW int32
	var cX, cY, cZ, aW, c0, aX, aY, an, d, ao, c1, ap, L, aq, c2, aZ int32
	var c3, c4, N, c5, c6, a0, a1, c7, c8, c9, da, db, dc, dd, O, de int32
	var df, dg, P, a2, dh, Q, di, a3, a4, dj, a5, dk, v, g, dl, a6 int32
	var dm, ar, dn, do, dp, dq, dr, ds, dt, a7, du, dv, dw, dx, dy, dz int32
	var dA, a8, dB, a9, ba, w, bb, dC, dD, bc, dE, dF, bd, as, dG, dH int32
	var dI, dJ, dK, dL, be, dM, dN, dO, dP, dQ, bf, dR, x, dS, bg, dT int32
	var R, dU, dV, dW, S, dX, bh, bi, bj, dY, o, dZ, d0, d1, T, U int32
	var d2, d3, d4, d5, d6, d7, at, d8, d9, ea, y, z, V, eb, ec, ed int32
	var ee, ef, eg, eh, au, ei, ej, bk, ek, el, bl, bm, em, en, av, eo int32
	var W, ep, eq, bn, er, bo, es, bp, bq, et, eu, ev, ew, ex, ey, aw int32
	var ez, eA, eB, ax, eC, A, eD, br, bs, ay, X, eE, Y, eF, eG, eH int32
	var eI, eJ, Z, eK, eL, eM, eN, aa, bt, bu, bv, eO, eP, eQ, eR, eS int32
	var eT, eU, bw, eV, bx, by, az, e, aA, eW, aB, ab, aC, eX, bz, eY int32
	var eZ, ac, e0, e1, bA, bB, e2, e3, e4, e5, e6, e7, e8, ad, e9, fa int32
	var fb, ae, fc, af, fd, bC, bD, bE, bF, fe, ff, fg, bG, bH, ag, aD int32
	var B, ah, fh, fi, bI, aE, bJ, bK, fj, fk, fl, fm, aF, fn, i, j int32
	var k, l, n, fo, fp, fq, fr, fs, ft, C, fu, fv, fw int32
	_ = fk
	p = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	c = l0
	aG = p
	aH = p
	D = p
	aI = p
m:
	bV = m.G1
	if bV == 2 {
		goto n
	}
	h = p
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	E = aG
	F = aH
	r = aI
q:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(h == aK) != 0 {
		goto r
	}
	f = F
s:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto t
	}
	u = base.B2i32(f < 0)
u:
	if u != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	a4 = u
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	v = a4
	g = D
A:
	dl = m.G1
	if v != 0 {
		goto B
	}
	a6 = 1
C:
	if a6 != 0 {
		goto D
	}
	bg = v
E:
	dT = m.G1
	if dT != 0 {
		goto F
	}
	R = r + 12
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	S = R
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	bi = S
K:
	bj = bi
L:
	dY = m.G1
	if dY != 0 {
		goto M
	}
	o = base.B2i32(0 <= f)
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
	}
	T = c
	U = f
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	A = U
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
	bs = T
T:
	ay = bs
	X = A
U:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	af = o
W:
	fd = m.G1
	if af != 0 {
		goto X
	}
	bC = 1
Y:
	if bC == 0 {
		aF = af
		goto f
	}
	bD = ay
	bE = af
	bF = X
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	bG = bD
	bH = g
ab:
	ag = bG
	aD = bE
	B = bF
	ah = bH
g:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto ac
	}
	bI = 0
	aE = bI
	bJ = base.B2i32(B < bI)
ad:
	if bJ != 0 {
		goto ae
	}
	bK = 1
af:
	if bK != 0 {
		goto ag
	}
ah:
	fm = m.G1
	if fm == 0 {
		goto ai
	}
aj:
	aF = aE
f:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bQ
	aG = bU
	aH = bR
	D = bS
	aI = bT
	goto m
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = n
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
n:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto o
p:
	b3 = m.G0
	aJ = b3 - 16
	m.G0 = aJ
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = b5
	F = b4
	r = aJ
	goto q
r:
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	s = F
	t = E
	G = 67117056
am:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	aj = 0
ao:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto ap
	}
	aL = base.B2i32(s == -2)
aq:
	if cm|aL == 0 {
		goto ar
	}
as:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(aj == aM) != 0 {
		goto at
	}
	ak = s
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	H = ak
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(aj == 1) != 0 {
		goto ax
	}
	aP = H
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cG = m.G1
	if cG == 1 {
		i = c
		j = E
		k = F
		l = D
		n = 0
		goto a
	}
	f = am
	goto s
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	s = cc
	t = cd
	G = ce
	goto am
h:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aR
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	am = 0
	goto d
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aj = cl
	goto ao
ap:
	aL = 0
	goto aq
ar:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if co != 47 {
		H = s
		goto aw
	}
	goto as
at:
	aN = 0
	m.StepsLeft = b - 1
	cq = Fn5926(m, t, G, aN)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aQ = s
		aR = aN
		goto h
	}
	ak = cq
	goto au
av:
	am = ak
	goto d
ax:
	m.StepsLeft = b - 1
	cu = Fn5915(m, H, t, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		aQ = H
		aR = aO
		goto h
	}
	aP = cu
	goto ay
az:
	am = aP
	goto d
t:
	u = E
	goto u
v:
	aS = cH
	goto w
x:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto aA
	}
	Q = u
aB:
	di = m.G1
	if Q != 0 {
		goto aC
	}
	a3 = 1
aD:
	if a3 == 0 {
		aF = Q
		goto f
	}
	a4 = Q
	goto y
aA:
	I = 0
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	K = f
	aT = I
	aU = I
	aV = I
aF:
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	aW = I
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
	an = aT
	d = aU
	ao = aV
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	L = an
	aq = ao
aL:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aM
	}
	N = L
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
	a0 = N
aP:
	a1 = a0
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		i = c
		j = u
		k = f
		l = D
		n = a2
		goto a
	}
	Q = P
	goto aB
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cP
	aT = cR
	aU = cQ
	aV = cS
	goto aF
aS:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	P = 0
	goto b
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aW = cZ
	goto aH
aI:
	m.StepsLeft = b - 1
	aX = Fn6052(m, 40)
	a = m.M
	b = m.StepsLeft
	aY = 0
	an = aY
	d = aX
	ao = base.B2i32(aX == aY)
	goto aJ
aK:
	if ao != 0 {
		a1 = an
		goto aQ
	}
	m.StepsLeft = b - 1
	ap = Fn6052(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if ap != 0 {
		L = ap
		aq = d + 28
		goto aL
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto b
aM:
	m.StepsLeft = b - 1
	c3 = Fn5910(m, K, L, 4096, 0, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aS
	}
	N = c3
	goto aN
aO:
	if N == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = K
		a0 = d
		goto aP
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn6053(m, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = N
	P = 0
	goto b
aR:
	P = a1
	goto b
aC:
	a3 = di
	goto aD
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5
	dk = *(*int32)(unsafe.Add(a, _consts[31]))
	v = dk
	g = a5
	goto A
B:
	a6 = dl
	goto C
D:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 2) != 0 {
		goto aT
	}
	x = v
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
	bg = x
	goto E
aT:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aW
	}
	a7 = ar
aX:
	du = m.G1
	if du == 2 {
		goto aY
	}
	a8 = ar
aZ:
	dB = m.G1
	if dB == 0 {
		goto a0
	}
	ba = g
	w = a7
	bb = ar
a1:
	dC = m.G1
	if dC == 0 {
		goto a2
	}
a3:
	dD = m.G1
	bc = 0
	if base.B2i32(dD == bc)|base.B2i32(a8 == bc) != 0 {
		goto a4
	}
a5:
	dF = m.G1
	if dF != 0 {
		goto a6
	}
	bd = 1
a7:
	as = bd
i:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dR = m.G1
	if dR == 1 {
		i = c
		j = v
		k = f
		l = g
		n = 2
		goto a
	}
	x = bf
	goto aU
aW:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a7 = dt
	goto aX
a9:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + be
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = w
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + be
	bf = 0
	goto j
aY:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a8 = dA
	goto aZ
a0:
	a9 = g - 33
	ba = a9
	w = 0
	bb = base.B2i32(15 < uint32(a9))
	goto a1
a2:
	if bb != 0 {
		as = w
		goto i
	}
	if int32(1)<<(uint(ba)%32)&33025 == 0 {
		as = w
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1529(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a9
	}
	goto a5
a6:
	bd = w
	goto a7
a8:
	bf = as
	goto j
aV:
	if x != 0 {
		bj = x
		goto L
	}
	ag = c
	aD = x
	B = f
	ah = g
	goto g
F:
	R = bg
	goto G
H:
	m.StepsLeft = b - 1
	dV = Fn4425(m, 790, R)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = c
		j = R
		k = f
		l = g
		n = 3
		goto a
	}
	S = dV
	goto I
J:
	bh = base.B2i32(S == 0)
	if S == 0 {
		ag = c
		aD = bh
		B = f
		ah = g
		goto g
	}
	bi = bh
	goto K
M:
	o = bj
	goto N
O:
	if o != 0 {
		ay = c
		X = f
		goto U
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = d1
	U = d0
	goto P
Q:
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	y = U
	z = T
	V = 67117056
bb:
	eb = m.G1
	if eb == 2 {
		goto bc
	}
	au = 0
bd:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto be
	}
	bk = base.B2i32(y == -2)
bf:
	if ei|bk == 0 {
		goto bg
	}
bh:
	el = m.G1
	bl = 0
	if base.B2i32(el == bl)|base.B2i32(au == bl) != 0 {
		goto bi
	}
	av = y
bj:
	eo = m.G1
	if eo == 0 {
		goto bk
	}
	W = av
bl:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(au == 1) != 0 {
		goto bm
	}
	bo = W
bn:
	es = m.G1
	if es == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eC = m.G1
	if eC == 1 {
		i = T
		j = o
		k = U
		l = g
		n = 4
		goto a
	}
	A = ax
	goto R
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+8))
	y = d8
	z = d9
	V = ea
	goto bb
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bq
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = V
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	ax = 0
	goto e
bc:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	au = eh
	goto bd
be:
	bk = 0
	goto bf
bg:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ek != 47 {
		W = y
		goto bl
	}
	goto bh
bi:
	bm = 0
	m.StepsLeft = b - 1
	em = Fn5926(m, z, V, bm)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bp = y
		bq = bm
		goto k
	}
	av = em
	goto bj
bk:
	ax = av
	goto e
bm:
	m.StepsLeft = b - 1
	eq = Fn5915(m, W, z, V)
	a = m.M
	b = m.StepsLeft
	bn = 1
	er = m.G1
	if er == bn {
		bp = W
		bq = bn
		goto k
	}
	bo = eq
	goto bn
bo:
	ax = bo
	goto e
S:
	br = base.B2i32(A < 0)
	if A < 0 {
		bD = br
		bE = o
		bF = A
		goto Z
	}
	bs = br
	goto T
V:
	Y = 0
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	aa = X
	bt = Y
	bu = Y
	bv = Y
bq:
	eO = m.G1
	if eO == 2 {
		goto br
	}
	bw = Y
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	az = bt
	e = bu
	aA = bv
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
	ab = az
	aC = aA
bw:
	eX = m.G1
	bz = 0
	if base.B2i32(eX == bz)|base.B2i32(bw == bz) != 0 {
		goto bx
	}
	ac = ab
by:
	e0 = m.G1
	if e0 == 0 {
		goto bz
	}
	bA = ac
bA:
	bB = bA
bB:
	e2 = m.G1
	if e2 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fc = m.G1
	if fc == 1 {
		i = ay
		j = o
		k = X
		l = g
		n = 5
		goto a
	}
	af = ae
	goto W
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = eK
	bt = eM
	bu = eL
	bv = eN
	goto bq
bD:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aC
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ae = 0
	goto c
br:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bw = eU
	goto bs
bt:
	m.StepsLeft = b - 1
	bx = Fn6052(m, 40)
	a = m.M
	b = m.StepsLeft
	by = 0
	az = by
	e = bx
	aA = base.B2i32(bx == by)
	goto bu
bv:
	if aA != 0 {
		bB = az
		goto bB
	}
	m.StepsLeft = b - 1
	aB = Fn6052(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	if aB != 0 {
		ab = aB
		aC = e + 28
		goto bw
	}
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
	ae = 0
	goto c
bx:
	m.StepsLeft = b - 1
	eY = Fn5910(m, aa, ab, 4096, 0, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bD
	}
	ac = eY
	goto by
bz:
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = aa
		bA = e
		goto bA
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn6053(m, e1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = ac
	ae = 0
	goto c
bC:
	ae = bB
	goto c
X:
	bC = fd
	goto Y
aa:
	ff = 17882132
	fg = *(*int32)(unsafe.Add(a, _consts[30]))
	bG = ff
	bH = fg
	goto ab
ac:
	aE = aD
	bJ = ag
	goto ad
ae:
	bK = fh
	goto af
ag:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(h == 6) != 0 {
		goto bE
	}
bF:
	goto ah
bE:
	m.StepsLeft = b - 1
	fk = Fn5905(m, B)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = ag
		j = aE
		k = B
		l = ah
		n = 6
		goto a
	}
	goto bF
ai:
	*(*int32)(unsafe.Add(a, _consts[30])) = ah
	goto aj
ak:
	m.G0 = r + 16
	m.StepsLeft = b
	return aF
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, be, bf, bg, bh, bi, o, bj, bk, bl, bm, bn, r, s, l, t int32
	var av, bo, bp, bq, br, bs, bt, bu, d, bv, bw, n, aw, bx, ax, by int32
	var bz, u, bA, bB, bC, bD, bE, bF, F, bG, bH, bI, v, G, H, bJ int32
	var bK, bL, bM, bN, bO, bP, I, bQ, ay, bR, bS, J, bT, az, bU, bV int32
	var aA, aB, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aC, b5, b6, e int32
	var b7, b8, b9, ca, cb, cc, cd, ce, L, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aD, aE, cn, co, cp, cq, cr, N, cs, ct, cu, w, O, aF, cv int32
	var cw, cx, cy, cz, cA, cB, aG, cC, cD, P, cE, aH, aI, cF, cG, aJ int32
	var cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, aK, cR, aL, cS, cT int32
	var cU, cV, cW, cX, aM, cY, cZ, c0, c1, c2, aN, c3, c, c4, c5, c6 int32
	var x, c7, R, c8, c9, da, db, dc, S, dd, de, df, T, j, aO, dg int32
	var dh, di, dj, dk, dl, dm, U, dn, do, V, aP, y, dp, dq, dr, aQ int32
	var ds, dt, W, du, z, dv, dw, aR, dx, aS, dy, aT, aU, dz, dA, dB int32
	var dC, dD, dE, X, dF, dG, dH, aV, dI, A, dJ, aW, dK, dL, dM, dN int32
	var dO, Y, dP, dQ, dR, Z, B, aX, dS, dT, dU, dV, dW, dX, dY, aY int32
	var dZ, d0, aa, d1, aZ, d2, d3, d4, d5, d6, d7, d8, d9, ab, ea, eb int32
	var ec, ed, ee, ef, eg, p, eh, ac, ei, ej, ek, el, em, ad, en, eo int32
	var ep, ae, k, a0, eq, er, es, et, eu, ev, ew, af, ex, ey, ag, a1 int32
	var C, ez, eA, eB, a2, eC, eD, ah, eE, ai, eF, eG, a3, eH, eI, a4 int32
	var a5, eJ, eK, eL, eM, eN, eO, aj, eP, eQ, eR, eS, eT, a6, eU, eV int32
	var eW, eX, eY, ak, eZ, e0, e1, al, D, a7, e2, e3, e4, e5, e6, e7 int32
	var e8, a8, e9, fa, am, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, an int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ao, fu, fv, fw, E, ap int32
	var aq, fx, fy, fz, fA, fB, fC, fD, ar, fE, ba, fF, fG, as, fH, bb int32
	var fI, fJ, bc, bd, fK, fL, fM, fN, fO, fP, at, fQ, fR, fS, fT, fU int32
	var f, g, h, i, fV, fW, fX, fY, fZ, f0, q, f1, f2, f3 int32
	_, _, _ = d2, eG, fc
	au = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	r = l0
	s = l1
	l = l2
	t = l3
	av = au
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	d = au
q:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto r
	}
	n = base.B2i32(s != 20)
s:
	if n != 0 {
		goto t
	}
	aw = 1
u:
	if aw != 0 {
		goto v
	}
	e = r
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	c = n
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	x = l
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
	A = x
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto F
	}
	p = A
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto H
	}
I:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 8) != 0 {
		goto J
	}
K:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 9) != 0 {
		goto L
	}
M:
	fU = m.G1
	if fU == 0 {
		goto N
	}
	m.StepsLeft = b
	return
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = bj
	s = bn
	l = bk
	t = bl
	av = bm
	goto o
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = i
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	d = bu
	goto q
r:
	n = av
	goto s
t:
	aw = bv
	goto u
v:
	bx = m.G1
	ax = 0
	if base.B2i32(bx == ax)|base.B2i32(d == ax) != 0 {
		goto O
	}
	u = r
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	e = u
	goto w
O:
	m.StepsLeft = b - 1
	by = Fn4113(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		f = r
		g = l
		h = n
		i = 0
		goto a
	}
	u = by
	goto P
Q:
	bB = m.G1
	if bB == 2 {
		goto T
	}
	v = 16820509
	G = 20
	H = u
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	I = 0
W:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(I == ay) != 0 {
		goto X
	}
	J = v
Y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
ac:
	aC = 1
	b5 = m.G1
	if b5 == aC {
		f = u
		g = l
		h = n
		i = aC
		goto a
	}
	goto R
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	v = bG
	G = bH
	H = bI
	goto U
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto ac
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	I = bP
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn1115(m, v, G, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = v
		aB = 0
		goto b
	}
	J = bR
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1138(m, J)
	a = m.M
	b = m.StepsLeft
	az = 1
	bU = m.G1
	if bU == az {
		aA = J
		aB = az
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	L = 0
ae:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aD = 0
ag:
	if base.B2i32(cf == 0)|base.B2i32(aD == 0) != 0 {
		goto ah
	}
	aL = L
ai:
	cS = m.G1
	if cS == 0 {
		aN = aL
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c3 = m.G1
	if c3 == 1 {
		f = e
		g = l
		h = n
		i = 2
		goto a
	}
	c = aN
	goto y
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	L = ce
	goto ae
aj:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aM
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = L
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aM
	aN = 0
	goto c
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto ag
ah:
	aE = 0
	cn = m.G1
	if cn == 2 {
		goto ak
	}
	w = 16909121
	O = 1
	aF = aE
al:
	cv = m.G1
	if cv == 2 {
		goto am
	}
	aG = aE
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	P = aF
ap:
	cE = m.G1
	aH = 0
	if base.B2i32(cE == aH)|base.B2i32(aG == aH) != 0 {
		goto aq
	}
	aJ = w
ar:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		goto aj
	}
	aL = aK
	goto ai
ak:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	w = cs
	O = ct
	aF = cu
	goto al
at:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aK = 0
	goto d
am:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aG = cB
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, _consts[32]))
	P = cD
	goto ap
aq:
	aI = 0
	m.StepsLeft = b - 1
	cF = Fn4007(m, P, w, O, aI)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto at
	}
	aJ = cF
	goto ar
as:
	aK = aJ
	goto d
z:
	m.StepsLeft = b - 1
	c5 = Fn4113(m, l, 4096)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = e
		g = l
		h = c
		i = 3
		goto a
	}
	x = c5
	goto A
B:
	R = 0
	c8 = m.G1
	if c8 == 2 {
		goto au
	}
	T = c
	j = x
	aO = R
av:
	dg = m.G1
	if dg == 2 {
		goto aw
	}
	U = R
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	aP = R
	y = aO
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	dr = m.G1
	aQ = 0
	if base.B2i32(dr == aQ)|base.B2i32(U == aQ) != 0 {
		goto aC
	}
	W = j
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
aF:
	z = W
aG:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(U == 1) != 0 {
		goto aH
	}
	aS = z
aI:
	dy = m.G1
	if dy == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = m.G1
	if dI == 1 {
		f = e
		g = x
		h = c
		i = 4
		goto a
	}
	A = aV
	goto C
au:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	de = *(*int32)(unsafe.Add(a, uint32(S)+4))
	df = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = dd
	j = de
	aO = df
	goto av
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aU
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = y
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	aV = 0
	goto e
aw:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	U = dm
	goto ax
ay:
	do = m.G0
	V = do - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	aP = base.B2i32(j == 0)
	y = V
	goto az
aA:
	if aP != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if dq&31 == 5 {
		z = j
		goto aG
	}
g:
	goto aB
aC:
	m.StepsLeft = b - 1
	ds = Fn2845(m, j, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aT = j
		aU = 0
		goto f
	}
	W = ds
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	goto aF
aH:
	m.StepsLeft = b - 1
	dw = Fn4079(m, T, z)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dx = m.G1
	if dx == aR {
		aT = z
		aU = aR
		goto f
	}
	aS = dw
	goto aI
aJ:
	m.G0 = y + 16
	aV = aS
	goto e
D:
	aW = 0
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	Z = c
	B = 16920913
	aX = aW
aL:
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	aY = aW
aN:
	dZ = m.G1
	if dZ == 0 {
		goto aO
	}
	aa = aX
aP:
	d1 = m.G1
	aZ = 0
	if base.B2i32(d1 == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aQ
	}
h:
	ed = m.G1
	if ed == 1 {
		f = e
		g = A
		h = c
		i = 5
		goto a
	}
	goto E
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = dP
	B = dQ
	aX = dR
	goto aL
aR:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto h
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aY = dY
	goto aN
aO:
	m.StepsLeft = b - 1
	d0 = Fn6046(m, B)
	a = m.M
	b = m.StepsLeft
	aa = d0
	goto aP
aQ:
	m.StepsLeft = b - 1
	d2 = Fn4020(m, Z, B, aa)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aR
	}
	goto h
F:
	m.StepsLeft = b - 1
	ef = Fn4113(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = e
		g = A
		h = c
		i = 6
		goto a
	}
	p = ef
	goto G
H:
	ac = 0
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	ae = c
	k = p
	a0 = ac
aT:
	eq = m.G1
	if eq == 2 {
		goto aU
	}
	af = ac
aV:
	ex = m.G1
	if ex == 0 {
		goto aW
	}
	a1 = ac
	C = a0
aX:
	ez = m.G1
	if ez == 0 {
		goto aY
	}
aZ:
	eB = m.G1
	a2 = 0
	if base.B2i32(eB == a2)|base.B2i32(af == a2) != 0 {
		goto a0
	}
	ah = k
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
a3:
	ai = ah
a4:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(af == 1) != 0 {
		goto a5
	}
a6:
	eI = m.G1
	if eI == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		f = e
		g = p
		h = c
		i = 7
		goto a
	}
	goto I
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = en
	k = eo
	a0 = ep
	goto aT
j:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a5
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ae
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = C
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	goto i
aU:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	af = ew
	goto aV
aW:
	ey = m.G0
	ag = ey - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = k
	a1 = base.B2i32(k == 0)
	C = ag
	goto aX
aY:
	if a1 != 0 {
		goto k
	}
	if k&3 != 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA&31 == 5 {
		ai = k
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn2845(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = k
		a5 = 0
		goto j
	}
	ah = eC
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	goto a3
a5:
	m.StepsLeft = b - 1
	eG = Fn4079(m, ae, ai)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eH = m.G1
	if eH == a3 {
		a4 = ai
		a5 = a3
		goto j
	}
	goto a6
a7:
	m.G0 = C + 16
	goto i
J:
	a6 = 0
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	al = c
	D = 16909086
	a7 = a6
a9:
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	a8 = a6
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	am = a7
bd:
	fb = m.G1
	a9 = 0
	if base.B2i32(fb == a9)|base.B2i32(a8 == a9) != 0 {
		goto be
	}
l:
	fn = m.G1
	if fn == 1 {
		f = e
		g = p
		h = c
		i = 8
		goto a
	}
	goto K
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = eZ
	D = e0
	a7 = e1
	goto a9
bf:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto l
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a8 = e8
	goto bb
bc:
	m.StepsLeft = b - 1
	fa = Fn6046(m, D)
	a = m.M
	b = m.StepsLeft
	am = fa
	goto bd
be:
	m.StepsLeft = b - 1
	fc = Fn4020(m, al, D, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bf
	}
	goto l
L:
	fp = m.G1
	if fp == 2 {
		goto bg
	}
	E = e
	ap = s
	aq = c
bh:
	fx = m.G1
	if fx == 2 {
		goto bi
	}
	ar = 0
bj:
	fE = m.G1
	ba = 0
	if base.B2i32(fE == ba)|base.B2i32(ar == ba) != 0 {
		goto bk
	}
	as = E
bl:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
bn:
	fJ = m.G1
	if fJ == 0 {
		goto bo
	}
bp:
	fT = m.G1
	if fT == 1 {
		f = e
		g = p
		h = c
		i = 9
		goto a
	}
	goto M
bg:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	fv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	E = fu
	ap = fv
	aq = fw
	goto bh
m:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bd
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto bp
bi:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ar = fD
	goto bj
bk:
	m.StepsLeft = b - 1
	fF = Fn1115(m, E, ap, aq)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bc = E
		bd = 0
		goto m
	}
	as = fF
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1138(m, as)
	a = m.M
	b = m.StepsLeft
	bb = 1
	fI = m.G1
	if fI == bb {
		bc = as
		bd = bb
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, p, v, e, ac, aS int32
	var aT, aU, aV, aW, aX, aY, f, aZ, a0, ad, c, ae, a1, a2, H, a3 int32
	var a4, a5, I, q, a6, a7, a8, af, a9, ba, ag, w, bb, ah, bc, bd int32
	var x, be, r, bf, J, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp int32
	var bq, y, K, L, N, O, ai, br, bs, bt, bu, bv, bw, bx, aj, by int32
	var bz, P, bA, ak, bB, bC, al, bD, bE, bF, bG, bH, bI, bJ, i, bK int32
	var bL, bM, am, an, bN, Q, bO, R, ao, bP, ap, bQ, S, aq, ar, bR int32
	var z, s, g, bS, bT, bU, bV, as, bW, at, A, j, bX, bY, bZ, au int32
	var b0, T, av, B, b1, U, b2, b3, b4, b5, b6, V, b7, b8, b9, C int32
	var aw, ax, ca, cb, cc, cd, ce, cf, cg, W, ch, ci, cj, D, X, ck int32
	var ay, cl, cm, d, cn, co, cp, az, cq, cr, aA, cs, aB, aC, aD, ct int32
	var cu, cv, cw, cx, cy, Y, cz, cA, cB, aE, cC, aF, E, Z, aa, cD int32
	var ab, aG, aH, cE, aI, cF, cG, k, l, n, o, cH, cI, cJ, cK, cL int32
	var cM, F, cN, cO, cP int32
	var t int64
	G = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	p = l0
	v = l1
	e = l2
	ac = G
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	f = G
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	c = ac
	ae = G
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	I = p
	q = v
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	w = I
o:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(f == ah) != 0 {
		goto p
	}
	x = w
q:
	be = m.G1
	if be != 0 {
		goto r
	}
	r = c + 8
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	Q = x
u:
	bO = m.G1
	if bO == 0 {
		E = Q
		Z = r
		aa = e
		goto b
	}
	R = Q
	ao = r
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	z = R
	s = ao
	g = e
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	A = z
	j = s
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	au = A
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	B = au
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	aF = B
H:
	E = aF
	Z = j
	aa = g
b:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	ab = E
	aG = Z
	aH = aa
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	cG = m.G1
	if cG == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	p = aO
	v = aP
	e = aQ
	ac = aR
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = o
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto i
j:
	a0 = m.G0
	ad = a0 - 80
	m.G0 = ad
	c = ad
	ae = base.B2i32(2 <= uint32(p))
	goto k
l:
	if ae != 0 {
		ab = p
		aG = v
		aH = e
		goto J
	}
	if p != 0 {
		goto N
	}
	H = 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	a5 = Fn4896(m, a4)
	a = m.M
	b = m.StepsLeft
	I = H
	q = base.B2i32(a5 != 0)
	goto m
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	H = a2
	goto O
n:
	if q != 0 {
		R = I
		ao = q
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	af = Fn4907(m, a8)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto P
	}
	ag = 0
Q:
	w = ag
	goto o
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	ag = ba
	goto Q
p:
	m.StepsLeft = b - 1
	bc = Fn4347(m, w)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = w
		l = q
		n = e
		o = 0
		goto a
	}
	x = bc
	goto q
r:
	r = q
	goto s
t:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto R
	}
	y = e
	K = x
	L = 1
	N = r
	O = J
	ai = J
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	aj = J
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	P = ai
W:
	bA = m.G1
	ak = 0
	if base.B2i32(bA == ak)|base.B2i32(aj == ak) != 0 {
		goto X
	}
	al = y
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 1
	bN = m.G1
	if bN == an {
		k = x
		l = r
		n = e
		o = an
		goto a
	}
	Q = am
	goto u
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = bl
	K = bm
	L = bn
	N = bo
	O = bp
	ai = bq
	goto S
aa:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	am = 0
	goto c
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aj = bx
	goto U
V:
	m.StepsLeft = b - 1
	bz = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	P = bz
	goto W
X:
	m.StepsLeft = b - 1
	bB = Fn869(m, y, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto aa
	}
	al = bB
	goto Y
Z:
	am = al
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, uint32(bQ+552)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 982
	aq = 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + aq
	ar = S + aq
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	z = S
	s = ar
	g = bR
	goto x
y:
	m.StepsLeft = b - 1
	Fn1511(m, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = z
		l = s
		n = g
		o = 2
		goto a
	}
	goto z
A:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	as = 16
	bW = bV | as
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bW)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(base.B2i32(g&as == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = t
	at = c + 20
	A = at
	j = at
	goto B
C:
	m.StepsLeft = b - 1
	bY = Fn1161(m, 953, A, 954, j)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = A
		l = j
		n = g
		o = 3
		goto a
	}
	au = bY
	goto D
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint32(T) <= 1073741823) {
		B = T
		goto F
	}
	av = 1
	E = T<<(uint(av)%32) | av
	Z = j
	aa = g
	goto b
G:
	U = 0
	b2 = m.G1
	if b2 == 2 {
		goto ab
	}
	C = B
	aw = U
	ax = U
ac:
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	W = U
ae:
	ch = m.G1
	if ch == 0 {
		goto af
	}
	D = aw
	X = ax
ag:
	ck = m.G1
	ay = 0
	if base.B2i32(ck == ay)|base.B2i32(W == ay) != 0 {
		goto ah
	}
	d = D
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
ak:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(W == 1) != 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		k = B
		l = j
		n = g
		o = 4
		goto a
	}
	aF = aE
	goto H
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	C = b7
	aw = b9
	ax = b8
	goto ac
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aD
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = C
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aE = 0
	goto d
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	W = cg
	goto ae
af:
	ci = *(*int32)(unsafe.Add(a, _consts[33]))
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	D = cj
	X = ci
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn1440(m, D, X, 10, 20)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aC = D
		aD = 0
		goto e
	}
	d = cl
	goto ai
aj:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = co&-253953 | 57344
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	az = 1
	cq = m.G1
	if cq == az {
		aC = d
		aD = az
		goto e
	}
	goto am
an:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&16384 != 0 {
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = C
	aB = 1
ap:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aB
	aE = d
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA&-229377 | 32768
	aB = C
	goto ap
I:
	m.G0 = c + 80
	m.StepsLeft = b
	return E
K:
	aI = 1
	m.StepsLeft = b - 1
	Fn4903(m, ab, 0, aI)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aI {
		k = ab
		l = aG
		n = aH
		o = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1673(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aY, aZ, a0, a1, a2, r, a3, a4, a5, a6, c, R, G, S, a7 int32
	var a8, a9, ba, bb, bc, bd, k, be, T, U, V, bf, W, X, H, e int32
	var bg, Y, Z, bh, bi, bj, bk, bl, aa, bm, bn, s, ab, bo, bp, bq int32
	var br, bs, bt, bu, ac, bv, bw, I, bx, ad, by, bz, ae, bA, bB, bC int32
	var bD, bE, bF, bG, af, bH, bI, bJ, ag, bK, d, bL, h, bM, bN, bO int32
	var ah, ai, bP, J, bQ, bR, bS, bT, bU, aj, bV, bW, f, ak, bX, bY int32
	var bZ, b0, b1, b2, b3, al, b4, b5, am, b6, an, K, b7, b8, ao, b9 int32
	var ap, ca, cb, aq, cc, cd, ar, ce, cf, cg, ch, as, at, ci, au, av int32
	var cj, aw, ax, ck, cl, cm, cn, co, cp, cq, cr, ay, cs, ct, cu, az int32
	var cv, cw, cx, cy, i, t, cz, aA, u, v, l, cA, cB, aB, cC, n int32
	var aC, o, w, cD, L, cE, cF, cG, cH, cI, aD, cJ, cK, g, aE, cL int32
	var cM, cN, cO, cP, cQ, cR, aF, cS, cT, aG, cU, aH, N, cV, cW, aI int32
	var cX, aJ, cY, cZ, aK, c0, c1, aL, c2, c3, c4, c5, aM, aN, c6, aO int32
	var aP, c7, aQ, aR, c8, c9, da, db, dc, dd, de, df, aS, dg, dh, di int32
	var dj, dk, dl, dm, j, aT, O, aU, dn, P, x, y, do, dp, p, z int32
	var aV, aW, aX, Q, dq, dr, ds, A, B, C, D, E, dt, du, dv, dw int32
	var dx, dy, F, dz, dA, dB int32
	q = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	c = l0
	R = q
	G = q
	S = q
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	k = q
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	H = R
	e = S
m:
	bg = m.G1
	Y = 0
	if base.B2i32(bg == Y)|base.B2i32(k == Y) != 0 {
		goto n
	}
	d = G
o:
	bL = m.G1
	if bL != 0 {
		goto p
	}
	h = base.B2i32(e == 0)
q:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto r
	}
	if h != 0 {
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ah = bO & 128
s:
	if ah != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	dk = m.G1
	if dk != 0 {
		goto z
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dl&32 != 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = dm
B:
	aT = e << 2
	if aT == 0 {
		z = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(aU) <= uint32(O) {
		z = j
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	P = O + 1
	x = dn + O*12
	y = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if do != -1 {
		goto D
	}
	p = y
E:
	if uint32(aU) <= uint32(P) {
		z = p
		goto d
	}
	if p != aT+j {
		P = P + 1
		x = x + 12
		y = p
		goto C
	}
	z = p
d:
	aV = (z - j) >> 2
F:
	aW = h
	aX = e
	Q = aV
G:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
f:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = a3
	R = a4
	G = a6
	S = a5
	goto i
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = E
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	k = bd
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&32768 == 0 {
		goto J
	}
	V = c + 24
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	W = V
	X = bf
K:
	H = W
	e = X
	goto m
J:
	U = int32(uint32(T) >> 16)
	W = U
	X = U & 15
	goto K
n:
	Z = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	s = e
	ab = Z
M:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	ac = Z
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	I = ab
Q:
	bx = m.G1
	ad = 0
	if base.B2i32(bx == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
	ae = s
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bK = m.G1
	if bK == 1 {
		A = c
		B = H
		C = G
		D = e
		E = 0
		goto c
	}
	d = ag
	goto o
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = bm
	ab = bn
	goto M
U:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	ag = 0
	goto g
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ac = bu
	goto O
P:
	bw = *(*int32)(unsafe.Add(a, _consts[27]))
	I = bw
	goto Q
R:
	m.StepsLeft = b - 1
	by = Fn169(m, I, s)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto U
	}
	ae = by
	goto S
T:
	ag = ae
	goto g
p:
	h = H
	goto q
r:
	ah = h
	goto s
t:
	ai = bM
	goto u
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	goto w
V:
	J = 0
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	f = d
	ak = J
Z:
	bX = m.G1
	if bX == 2 {
		goto aa
	}
	al = J
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	an = J
	K = ak
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
af:
	cd = m.G1
	ar = 0
	if base.B2i32(cd == ar)|base.B2i32(al == ar) != 0 {
		goto ag
	}
ah:
	cf = m.G1
	if cf == 0 {
		goto a
	}
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
a:
	az = 1
	cv = m.G1
	if cv == az {
		A = c
		B = h
		C = d
		D = e
		E = az
		goto c
	}
	goto W
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aj)))
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	f = bV
	ak = bW
	goto Z
ak:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = f
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	goto a
aa:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	al = b3
	goto ab
ac:
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, uint32(b5+552)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(am+13))))
	an = base.B2i32(b6&8 == 0)
	K = am
	goto ad
ae:
	if an != 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ao = f & 65535
	b9 = base.I32_div_u_s(ao, int32(640))
	ap = b8 + b9<<2
	ca = *(*int32)(unsafe.Add(a, uint32(ap+456)))
	cb = base.I32_div_u_s(ao, int32(20))
	aq = int32(1) << (uint(cb) % 32)
	if ca&aq == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ap+1280)))
	if cc&aq != 0 {
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1503(m, K, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ak
	}
	goto ah
aj:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ch&32 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	at = f & 65535
	ci = base.I32_div_u_s(at, int32(640))
	au = as + ci<<2 + 1692
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	cj = base.I32_div_u_s(at, int32(20))
	aw = int32(1) << (uint(cj) % 32)
	if av&aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(int64(aw) | int64(av))
	ax = as + 12
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cl = ck | 2
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cl)
	goto a
X:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cx&32 != 0 {
		goto al
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d+16)))
	i = cy
am:
	t = e << 2
	if t == 0 {
		o = i
		w = t
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = int32(uint32(cz)>>20) & 15
	if aA == 0 {
		o = i
		w = t
		goto e
	}
	u = 1
	v = i
	l = c + 16
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(u+(c+12)-1))))
	if cA == 255 {
		goto ao
	}
ap:
	aB = 4
	cC = *(*int32)(unsafe.Add(a, uint32(l+aB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	n = v + aB
aq:
	if uint32(aA) <= uint32(u) {
		o = n
		w = l
		goto e
	}
	aC = l + 8
	if n != i+t {
		u = u + 1
		v = n
		l = aC
		goto an
	}
	o = n
	w = aC
e:
	aW = o
	aX = w
	Q = (o - i) >> 2
	goto G
al:
	i = d + 8
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if cB == 10 {
		n = v
		goto aq
	}
	goto ap
x:
	L = 0
	cE = m.G1
	if cE == 2 {
		goto ar
	}
	g = d
	aE = L
as:
	cL = m.G1
	if cL == 2 {
		goto at
	}
	aF = L
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
	aH = L
	N = aE
aw:
	cV = m.G1
	if cV == 0 {
		goto ax
	}
ay:
	c1 = m.G1
	aL = 0
	if base.B2i32(c1 == aL)|base.B2i32(aF == aL) != 0 {
		goto az
	}
aA:
	c3 = m.G1
	if c3 == 0 {
		goto b
	}
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
b:
	dj = m.G1
	if dj == 1 {
		A = c
		B = h
		C = d
		D = e
		E = 2
		goto c
	}
	goto y
ar:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	g = cJ
	aE = cK
	goto as
aD:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = g
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = N
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto b
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aF = cR
	goto au
av:
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = *(*int32)(unsafe.Add(a, uint32(cT+552)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aG+13))))
	aH = base.B2i32(cU&8 == 0)
	N = aG
	goto aw
ax:
	if aH != 0 {
		goto aB
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aI = g & 65535
	cX = base.I32_div_u_s(aI, int32(640))
	aJ = cW + cX<<2
	cY = *(*int32)(unsafe.Add(a, uint32(aJ+456)))
	cZ = base.I32_div_u_s(aI, int32(20))
	aK = int32(1) << (uint(cZ) % 32)
	if cY&aK == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aJ+1280)))
	if c0&aK != 0 {
		goto b
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1503(m, N, g)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aD
	}
	goto aA
aC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c5&32 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aN = g & 65535
	c6 = base.I32_div_u_s(aN, int32(640))
	aO = aM + c6<<2 + 1692
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	c7 = base.I32_div_u_s(aN, int32(20))
	aQ = int32(1) << (uint(c7) % 32)
	if aP&aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = int32(int64(aQ) | int64(aP))
	aR = aM + 12
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c9 = c8 | 2
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c9)
	goto b
z:
	aV = c
	goto F
A:
	j = d + 8
	goto B
D:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	p = y + 4
	goto E
H:
	m.StepsLeft = b - 1
	Fn201(m, d, Q)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		A = Q
		B = aW
		C = d
		D = aX
		E = 3
		goto c
	}
	goto f
I:
	m.StepsLeft = b
	return d
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aE, aF, aG, aH, aI, p, aJ, aK, aL, aM, aN, q, d, f, ad int32
	var ae, aO, aP, aQ, aR, aS, aT, aU, e, aV, aW, w, g, r, aX, x int32
	var aY, aZ, y, a0, af, a1, a2, s, a3, a4, a5, a6, ag, ah, a7, ai int32
	var a8, a9, aj, ba, bb, bc, ak, bd, be, al, z, A, bf, bg, am, bh int32
	var B, bi, C, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, bt, D int32
	var K, L, N, O, an, bu, bv, bw, bx, by, bz, bA, ao, bB, bC, P int32
	var bD, ap, bE, bF, aq, bG, bH, bI, bJ, bK, bL, bM, n, bN, bO, bP int32
	var ar, bQ, Q, bR, E, R, bS, as, bT, bU, S, T, o, bV, bW, bX int32
	var F, G, bY, at, bZ, b0, b1, b2, b3, t, b4, b5, b6, b7, b8, U int32
	var V, W, X, au, b9, ca, cb, cc, cd, ce, cf, av, cg, Y, aw, ch int32
	var ax, ay, Z, aa, ci, az, H, aA, cj, ck, aB, cl, cm, cn, co, cp int32
	var cq, cr, u, cs, ct, cu, aC, cv, c, cw, ab, cx, aD, ac, cy, cz int32
	var cA, cB, cC, cD, I, cE, h, i, j, k, cF, cG, cH, cI, cJ, cK int32
	var v, cL, cM, cN int32
	J = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	q = l0
	d = l1
	f = l2
	ad = J
	ae = J
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	e = J
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	g = ad
	r = ae
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	x = q
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	y = x
o:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(e == af) != 0 {
		goto p
	}
	s = y
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	ah = s
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	z = ah
	A = r
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	B = z
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	Q = B
y:
	bR = m.G1
	if bR == 0 {
		I = Q
		goto b
	}
	E = Q
	R = A
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	S = E
	T = d
	o = R
c:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	F = S
	G = T
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	c = F
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	ac = G
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	cB = m.G1
	if cB == 0 {
		I = c
		goto b
	}
N:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	I = c
b:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aJ
	d = aN
	f = aK
	ad = aL
	ae = aM
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = k
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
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
	e = aU
	goto i
j:
	aW = m.G0
	w = aW - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	g = w
	r = base.B2i32(2 <= uint32(q))
	goto k
l:
	if r != 0 {
		E = q
		R = r
		goto z
	}
	x = base.B2i32(q == 0)
	goto m
n:
	if x != 0 {
		ah = x
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aZ
	goto o
p:
	m.StepsLeft = b - 1
	a1 = Fn2845(m, y, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = y
		i = d
		j = r
		k = 0
		goto a
	}
	s = a1
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a6 = Fn4896(m, a5)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(a6 != 0)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	S = s
	T = ag
	o = base.B2i32(s == 0)
	goto c
t:
	ai = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	aj = Fn4896(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = base.B2i32(aj != 0)
	if aj != 0 {
		S = ba
		T = d
		o = ai
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	ak = Fn4907(m, bc)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto R
	}
	al = 0
S:
	z = al
	A = ai
	goto u
R:
	bd = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	al = be
	goto S
v:
	m.StepsLeft = b - 1
	bg = Fn4347(m, z)
	a = m.M
	b = m.StepsLeft
	am = 1
	bh = m.G1
	if bh == am {
		h = z
		i = d
		j = A
		k = am
		goto a
	}
	B = bg
	goto w
x:
	C = 0
	bj = m.G1
	if bj == 2 {
		goto T
	}
	D = f
	K = B
	L = C
	N = C
	O = 1014
	an = C
U:
	bu = m.G1
	if bu == 2 {
		goto V
	}
	ao = C
W:
	bB = m.G1
	if bB == 0 {
		goto X
	}
	P = an
Y:
	bD = m.G1
	ap = 0
	if base.B2i32(bD == ap)|base.B2i32(ao == ap) != 0 {
		goto Z
	}
	aq = D
aa:
	bG = m.G1
	if bG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		h = B
		i = d
		j = A
		k = 2
		goto a
	}
	Q = ar
	goto y
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	D = bo
	K = bp
	L = bq
	N = br
	O = bs
	an = bt
	goto U
ac:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	ar = 0
	goto d
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ao = bA
	goto W
X:
	m.StepsLeft = b - 1
	bC = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	P = bC
	goto Y
Z:
	m.StepsLeft = b - 1
	bE = Fn869(m, D, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ac
	}
	aq = bE
	goto aa
ab:
	ar = aq
	goto d
A:
	as = 1
	m.StepsLeft = b - 1
	Fn4903(m, E, 0, as)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == as {
		h = E
		i = d
		j = R
		k = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bX
	G = bW
	goto E
F:
	at = 0
	bZ = m.G1
	if bZ == 2 {
		goto ad
	}
	U = F
	V = G
	W = 8
	X = 48
	au = at
ae:
	b9 = m.G1
	if b9 == 2 {
		goto af
	}
	av = at
ag:
	cg = m.G1
	if cg == 0 {
		goto ah
	}
	Z = U
	aa = au
ai:
	ci = m.G1
	az = 0
	if base.B2i32(ci == az)|base.B2i32(av == az) != 0 {
		goto aj
	}
	aB = Z
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		h = F
		i = G
		j = o
		k = 4
		goto a
	}
	c = aC
	goto G
ad:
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
	U = b4
	V = b5
	W = b6
	X = b7
	au = b8
	goto ae
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = H
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aa
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aC = 0
	goto e
af:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	av = cf
	goto ag
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if Y != 0 {
		goto an
	}
	ax = Y
	ay = 0
ao:
	Z = ax
	aa = ay
	goto ai
an:
	aw = Y + 12
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = aw
	ay = ch
	goto ao
aj:
	H = 0
	aA = 1
	m.StepsLeft = b - 1
	cj = Fn1438(m, aa, V, W, H, H, H, aA, X)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aA {
		goto am
	}
	aB = cj
	goto ak
al:
	aC = aB
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab&32768 == 0 {
		goto ap
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aD = cx
aq:
	if aD == 0 {
		I = c
		goto b
	}
	ac = ab
	goto I
ap:
	aD = int32(uint32(ab)>>16) & 15
	goto aq
J:
	if o != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	goto K
L:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1143, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = ac
		j = o
		k = 5
		goto a
	}
	goto M
O:
	m.StepsLeft = b - 1
	Fn1626(m, f, 1144, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ac
		j = o
		k = 6
		goto a
	}
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return I
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cf, cg, ch, ci, cj, v, ck, cl, cm, cn, co, cp, e, f, bi int32
	var bj, aC, s, cq, cr, cs, ct, cu, cv, cw, h, cx, cy, bk, c, Z int32
	var cz, cA, cB, cC, cD, aa, g, cE, bl, aD, cF, bm, B, cG, cH, cI int32
	var cJ, cK, C, cL, cM, cN, cO, cP, ab, D, bn, bo, bp, cQ, cR, cS int32
	var cT, cU, cV, cW, aE, cX, cY, bq, cZ, c0, i, aF, c1, c2, c3, ac int32
	var aG, c4, br, bs, c5, c6, aH, c7, c8, c9, aI, aJ, aK, da, aL, db int32
	var dc, dd, bt, bu, bv, bw, de, df, dg, dh, di, dj, E, dk, dl, dm int32
	var dn, aM, do, ad, dp, aN, dq, dr, ds, dt, du, bx, dv, dw, ae, by int32
	var dx, dy, dz, dA, dB, dC, dD, bz, dE, bA, t, bB, dF, dG, dH, bC int32
	var dI, dJ, aO, dK, bD, dL, dM, dN, dO, dP, dQ, dR, bE, dS, dT, dU int32
	var bF, bG, dV, bH, dW, dX, af, dY, ag, dZ, d0, d1, d2, d3, F, d4 int32
	var d5, d6, d7, d8, d, w, aP, bI, aQ, d9, ea, eb, ec, ed, ee, ef int32
	var G, eg, eh, bJ, j, ei, bK, ej, ek, x, el, em, H, en, eo, bL int32
	var ep, eq, bM, er, aR, aS, es, et, bN, eu, aT, ev, aU, I, ew, ex int32
	var ey, ah, ai, ez, eA, eB, bO, aV, bP, eC, eD, aW, eE, eF, eG, aj int32
	var ak, al, am, an, eH, eI, eJ, eK, eL, eM, J, eN, eO, eP, bQ, eQ int32
	var ao, eR, ap, eS, eT, eU, eV, eW, aq, eX, eY, eZ, e0, K, bR, bS int32
	var L, e1, e2, e3, e4, e5, e6, e7, y, e8, e9, bT, fa, ar, N, fb int32
	var as, fc, bU, fd, aX, fe, ff, bV, fg, u, fh, fi, O, fj, fk, fl int32
	var at, fm, fn, fo, au, fp, fq, fr, bW, fs, ft, P, Q, R, S, fu int32
	var fv, fw, fx, fy, fz, av, fA, fB, fC, bX, fD, aw, fE, T, fF, U int32
	var fG, fH, V, fI, fJ, fK, aY, fL, ax, aZ, fM, fN, bY, fO, bZ, b0 int32
	var a0, ay, fP, az, a1, a2, a3, fQ, b1, fR, fS, b2, a4, a5, a6, fT int32
	var b3, a7, fU, aA, fV, fW, fX, fY, fZ, W, f0, f1, f2, f3, f4, a8 int32
	var aB, b4, a9, b5, f5, f6, f7, f8, f9, ga, gb, ba, gc, b6, bb, bc int32
	var bd, gd, b7, ge, gf, z, gg, b8, gh, gi, b9, be, gj, ca, gk, gl int32
	var cb, cc, cd, gm, gn, gp, gq, gr, gs, X, gt, gu, gv, ce, gw, bf int32
	var gx, gy, gz, bg, bh, gA, gB, gC, k, l, n, o, p, q, r, gD int32
	var gE, gF, gG, gH, gI, A, gJ, gK, gL int32
	_, _ = db, fq
	Y = 0
	cf = m.G1
	if cf == 2 {
		goto p
	}
	e = l0
	f = l1
	bi = l2
	bj = Y
	aC = Y
	s = Y
q:
	cq = m.G1
	if cq == 2 {
		goto r
	}
	h = Y
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
	c = bi
	Z = bj
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	aa = Z
	g = aC
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	aD = aa
y:
	cF = m.G1
	bm = 0
	if base.B2i32(cF == bm)|base.B2i32(h == bm) != 0 {
		goto z
	}
A:
	aM = aD
d:
	do = m.G1
	if do != 0 {
		goto B
	}
	ad = c + 12
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	bH = ad
E:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	af = bH
G:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ao = af
I:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aw = ao
K:
	fE = m.G1
	if fE != 0 {
		goto L
	}
	T = base.B2i32(aw != 2)
M:
	fF = m.G1
	if fF == 0 {
		goto N
	}
	U = aw
O:
	fG = m.G1
	if fG == 0 {
		goto P
	}
	V = e
Q:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	aY = U
S:
	fL = m.G1
	if fL == 0 {
		a0 = V
		ay = aY
		goto e
	}
	ax = V
	aZ = aY
T:
	fM = m.G1
	if fM == 0 {
		goto U
	}
	bZ = ax
	b0 = aZ
V:
	a0 = bZ
	ay = b0
e:
	fP = m.G1
	if fP == 0 {
		goto W
	}
	az = a0
	a1 = ay
	a2 = g
	a3 = T
X:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	fS = m.G1
	if fS == 0 {
		goto aa
	}
	b2 = az
	a4 = a1
	a5 = a2
	a6 = a3
ab:
	fT = m.G1
	if fT == 0 {
		goto ac
	}
	a7 = b2
ad:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
	bf = a7
af:
	gx = m.G1
	if gx == 0 {
		goto ag
	}
	bg = f
	bh = c
ah:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	gC = m.G1
	if gC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	co = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = ck
	f = cp
	bi = cl
	bj = cm
	aC = cn
	s = co
	goto q
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = r
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 24
	m.StepsLeft = b
	return 0
r:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = cw
	goto s
t:
	cy = m.G0
	bk = cy - 16
	m.G0 = bk
	c = bk
	Z = base.B2i32(uint32(e-3) <= 4294967293)
	goto u
v:
	if Z != 0 {
		az = e
		a1 = Z
		a2 = aC
		a3 = s
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	m.StepsLeft = b - 1
	cD = Fn4896(m, cC)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(e != 2)
	g = base.B2i32(cD != 0)
	goto w
x:
	if aa != 0 {
		aM = aa
		goto d
	}
	bl = base.B2i32(g == 0)
	if g == 0 {
		aM = bl
		goto d
	}
	aD = bl
	goto y
z:
	B = 0
	cG = m.G1
	if cG == 2 {
		goto al
	}
	ab = 16785279
	D = B
	bn = B
	bo = B
	bp = B
am:
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	aE = B
ao:
	cX = m.G1
	if cX == 0 {
		goto ap
	}
	i = bn
	aF = bo
aq:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	ac = aF
	aG = bp
as:
	c4 = m.G1
	br = 0
	if base.B2i32(c4 == br)|base.B2i32(aE == br) != 0 {
		goto at
	}
	aH = D
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	aI = ab
	aJ = aH
	aK = ac
aw:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aE == 1) != 0 {
		goto ax
	}
f:
	dd = m.G1
	if dd == 0 {
		goto ay
	}
g:
	dn = m.G1
	if dn == 1 {
		k = e
		l = f
		n = c
		o = aD
		p = g
		q = s
		r = 0
		goto a
	}
	goto A
al:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = cL
	D = cP
	bn = cM
	bo = cN
	bp = cO
	goto am
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bw
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aG
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto g
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aE = cW
	goto ao
ap:
	cY = m.G0
	bq = cY - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	cZ = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	i = bq
	aF = base.B2i32(c0 == 2)
	goto aq
ar:
	if aF != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	m.StepsLeft = b - 1
	c2 = Fn5106(m, i+8)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = c2
	aG = c3
	goto as
at:
	bs = 0
	m.StepsLeft = b - 1
	c5 = Fn1023(m, bs, ac, aG, ab, D)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bt = ab
		bu = D
		bv = ac
		bw = bs
		goto h
	}
	aH = c5
	goto au
av:
	c8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aH
	c9 = *(*int32)(unsafe.Add(a, _consts[35]))
	aI = c8
	aJ = c9
	aK = i + 12
	goto aw
ax:
	aL = 1
	m.StepsLeft = b - 1
	db = Fn5004(m, aI, aJ, aL, aK)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == aL {
		bt = aI
		bu = aJ
		bv = aK
		bw = aL
		goto h
	}
	goto f
ay:
	m.G0 = i + 16
	goto g
B:
	ad = aM
	goto C
D:
	aN = 0
	dq = m.G1
	if dq == 2 {
		goto az
	}
	ae = ad
	by = aN
aA:
	dx = m.G1
	if dx == 2 {
		goto aB
	}
	bz = aN
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	t = by
	bB = aN
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
aG:
	dH = m.G1
	bC = 0
	if base.B2i32(dH == bC)|base.B2i32(bz == bC) != 0 {
		goto aH
	}
	aO = t
aI:
	dK = m.G1
	if dK == 0 {
		goto aJ
	}
aK:
	bD = aO
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = 1
	dV = m.G1
	if dV == bG {
		k = e
		l = f
		n = c
		o = ad
		p = g
		q = s
		r = bG
		goto a
	}
	bH = bF
	goto E
az:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	dw = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ae = dv
	by = dw
	goto aA
aN:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ae
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = t
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bF = 0
	goto i
aB:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bz = dD
	goto aC
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = bA
	bB = base.B2i32(bA == 0)
	goto aE
aF:
	if bB != 0 {
		goto j
	}
	if t&3 != 0 {
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)))
	if dG&31 == 5 {
		bD = t
		goto aL
	}
j:
	goto aG
aH:
	m.StepsLeft = b - 1
	dI = Fn2845(m, t, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aN
	}
	aO = dI
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO
	goto aK
aM:
	bF = bD
	goto i
F:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = dX
	goto G
H:
	ag = 0
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	d = af
	w = 16843524
	aP = ag
	bI = ag
	aQ = ag
aP:
	d9 = m.G1
	if d9 == 2 {
		goto aQ
	}
	G = ag
aR:
	eg = m.G1
	if eg == 0 {
		goto aS
	}
	j = bI
aT:
	ei = m.G1
	bK = 0
	if base.B2i32(ei == bK)|base.B2i32(G == bK) != 0 {
		goto aU
	}
	x = aP
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	H = aQ
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	aS = x
aZ:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(G == 1) != 0 {
		goto a0
	}
	aT = d
a1:
	ev = m.G1
	if ev == 0 {
		goto a2
	}
	aU = aT
	I = aS
k:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	ah = aU
	ai = w
a4:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(G == 2) != 0 {
		goto a5
	}
a6:
	eB = m.G1
	if eB == 0 {
		goto a7
	}
	bO = ah
	aV = ai
	bP = I
a8:
	eC = m.G1
	if eC == 0 {
		goto a9
	}
	aW = bO
ba:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(G == 3) != 0 {
		goto bb
	}
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		k = e
		l = f
		n = c
		o = af
		p = g
		q = s
		r = 2
		goto a
	}
	ao = bQ
	goto I
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 20
	d3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)))
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = d4
	w = d8
	aP = d5
	bI = d6
	aQ = d7
	goto aP
c:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = an
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = am
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	bQ = 0
	goto l
aQ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	G = ef
	goto aR
aS:
	eh = m.G0
	bJ = eh - 32
	m.G0 = bJ
	j = bJ
	goto aT
aU:
	m.StepsLeft = b - 1
	ej = Fn606(m, d)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		aj = d
		ak = w
		al = aP
		am = aQ
		an = 0
		goto c
	}
	x = ej
	goto aV
aW:
	em = *(*int32)(unsafe.Add(a, uint32(x+12)))
	H = base.B2i32(em != 1)
	goto aX
aY:
	if H != 0 {
		aU = d
		I = x
		goto k
	}
	m.StepsLeft = b - 1
	eo = Fn601(m, x)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		aU = d
		I = x
		goto k
	}
	bL = d + 12
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ep&32 != 0 {
		goto be
	}
	bM = bL
bf:
	er = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	aR = Fn6036(m, bM, 0, er)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		bO = d
		aV = w
		bP = aR
		goto a8
	}
	aS = aR
	goto aZ
be:
	eq = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = eq
	goto bf
a0:
	m.StepsLeft = b - 1
	et = Fn4061(m, d)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eu = m.G1
	if eu == bN {
		aj = d
		ak = w
		al = aS
		am = H
		an = bN
		goto c
	}
	aT = et
	goto a1
a2:
	m.G0 = j + 32
	bQ = aT
	goto l
a3:
	ex = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ex
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = ey
	ai = j + 16
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1016(m, ah, 16802718, ai)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aj = ah
		ak = ai
		al = I
		am = H
		an = 2
		goto c
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	eD = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = eD
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1016(m, aW, 16835888, j)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aj = aW
		ak = aV
		al = bP
		am = H
		an = 3
		goto c
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ap = 0
	eS = m.G1
	if eS == 2 {
		goto bg
	}
	K = ao
	bR = ap
	bS = ap
	L = ap
bh:
	e1 = m.G1
	if e1 == 2 {
		goto bi
	}
	y = ap
bj:
	e8 = m.G1
	if e8 == 0 {
		goto bk
	}
	ar = bR
	N = bS
bl:
	fb = m.G1
	if fb == 0 {
		goto bm
	}
	as = ar
bn:
	fc = m.G1
	bU = 0
	if base.B2i32(fc == bU)|base.B2i32(y == bU) != 0 {
		goto bo
	}
bp:
	aX = as
bq:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(y == 1) != 0 {
		goto br
	}
	u = K
bs:
	fh = m.G1
	if fh == 0 {
		goto bt
	}
	O = aX
bu:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(y == 2) != 0 {
		goto bv
	}
	at = L
bw:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(y == 3) != 0 {
		goto bx
	}
	au = u
by:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(y == 4) != 0 {
		goto bz
	}
bA:
	bW = au
bB:
	fs = m.G1
	if fs == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		k = e
		l = f
		n = c
		o = ao
		p = g
		q = s
		r = 3
		goto a
	}
	aw = bX
	goto K
bg:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)))
	eY = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	K = eX
	bR = eY
	bS = eZ
	L = e0
	goto bh
b:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = S
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = R
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	bX = 0
	goto m
bi:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	y = e7
	goto bj
bk:
	e9 = m.G0
	bT = e9 - 16
	m.G0 = bT
	fa = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = fa
	N = bT
	goto bl
bm:
	if ar != 0 {
		aX = ar
		goto bq
	}
	as = N + 12
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5339(m, as)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		P = K
		Q = as
		R = L
		S = 0
		goto b
	}
	goto bp
br:
	m.StepsLeft = b - 1
	ff = Fn5938(m, K)
	a = m.M
	b = m.StepsLeft
	bV = 1
	fg = m.G1
	if fg == bV {
		P = K
		Q = aX
		R = L
		S = bV
		goto b
	}
	u = ff
	goto bs
bt:
	if u != 0 {
		m.StepsLeft = b - 1
		fi = Fn6046(m, u)
		a = m.M
		b = m.StepsLeft
		O = fi
		goto bu
	}
	bW = 2
	goto bB
bv:
	m.StepsLeft = b - 1
	fk = Fn643(m)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		P = u
		Q = O
		R = L
		S = 2
		goto b
	}
	at = fk
	goto bw
bx:
	m.StepsLeft = b - 1
	fn = Fn4022(m, u, O, at)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		P = u
		Q = O
		R = at
		S = 3
		goto b
	}
	au = fn
	goto by
bz:
	m.StepsLeft = b - 1
	fq = Fn2812(m, au)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		P = au
		Q = O
		R = at
		S = 4
		goto b
	}
	goto bA
bC:
	ft = *(*int32)(unsafe.Add(a, _consts[36]))
	if ft == 0 {
		goto bD
	}
bE:
	m.G0 = N + 16
	bX = bW
	goto m
bD:
	m.StepsLeft = b - 1
	Fn5342(m, N+12)
	a = m.M
	b = m.StepsLeft
	goto bE
L:
	T = s
	goto M
N:
	if T != 0 {
		a0 = e
		ay = aw
		goto e
	}
	U = base.B2i32(g == 0)
	goto O
P:
	if U != 0 {
		ax = e
		aZ = U
		goto T
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = fH
	goto Q
R:
	m.StepsLeft = b - 1
	fJ = Fn5057(m, V)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		k = V
		l = f
		n = c
		o = U
		p = g
		q = T
		r = 4
		goto a
	}
	aY = fJ
	goto S
U:
	fN = base.B2i32(ax == 1)
	if ax == 1 {
		b2 = fN
		a4 = aZ
		a5 = g
		a6 = T
		goto ab
	}
	bY = f + 4
	fO = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = bY
	b0 = fO
	goto V
W:
	m.G0 = c + 16
	m.StepsLeft = b
	return ay
Y:
	b1 = 1
	m.StepsLeft = b - 1
	Fn4903(m, az, b1, 2)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == b1 {
		k = az
		l = f
		n = c
		o = a1
		p = a2
		q = a3
		r = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	a7 = b3
	goto ad
ae:
	aA = 0
	fV = m.G1
	if fV == 2 {
		goto bF
	}
	a8 = 16913501
	aB = c
	b4 = aA
	a9 = aA
	b5 = aA
bG:
	f5 = m.G1
	if f5 == 2 {
		goto bH
	}
	ba = aA
bI:
	gc = m.G1
	if gc == 0 {
		goto bJ
	}
	bc = b4
	bd = b5
bK:
	gd = m.G1
	b7 = 0
	if base.B2i32(gd == b7)|base.B2i32(ba == b7) != 0 {
		goto bL
	}
	z = bc
bM:
	gg = m.G1
	if gg == 0 {
		goto bN
	}
	be = a9
bO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ba == 1) != 0 {
		goto bP
	}
bQ:
	gl = m.G1
	if gl == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
		k = a7
		l = f
		n = c
		o = a4
		p = a5
		q = a6
		r = 6
		goto a
	}
	bf = ce
	goto af
bF:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 20
	fZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a8 = f0
	aB = f4
	b4 = f1
	a9 = f2
	b5 = f3
	goto bG
o:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = cd
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a8
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bd
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	ce = 0
	goto n
bH:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	ba = gb
	goto bI
bJ:
	b6 = m.G0
	bb = b6 - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = aB
	bc = b6
	bd = bb
	goto bK
bL:
	m.StepsLeft = b - 1
	ge = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cb = bc
		cc = a9
		cd = 0
		goto o
	}
	z = ge
	goto bM
bN:
	b8 = z + 12
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if gh&32 != 0 {
		goto bS
	}
	b9 = b8
bT:
	be = b9
	goto bO
bS:
	gi = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = gi
	goto bT
bP:
	m.StepsLeft = b - 1
	Fn3923(m, z, be, a8, aB)
	a = m.M
	b = m.StepsLeft
	ca = 1
	gk = m.G1
	if gk == ca {
		cb = z
		cc = be
		cd = ca
		goto o
	}
	goto bQ
bR:
	m.G0 = bd + 16
	ce = z
	goto n
ag:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gz = *(*int32)(unsafe.Add(a, _consts[37]))
	bg = gz
	bh = gy
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1651(m, bf, bg, bh)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = bf
		l = bg
		n = bh
		o = a4
		p = a5
		q = a6
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, e, c, k int32
	var ap, aq, ar, bl, bm, bn, bo, bp, bq, br, l, bs, bt, as, O, f int32
	var i, bu, z, bv, at, P, Q, R, bw, au, av, bx, by, bz, bA, bB int32
	var S, bC, bD, bE, A, T, aw, bF, bG, bH, bI, bJ, bK, bL, ax, bM int32
	var bN, U, bO, ay, az, bP, bQ, aA, bR, bS, bT, bU, bV, bW, bX, V int32
	var bY, bZ, b0, aB, b1, n, b2, o, b3, aC, b4, b5, aD, b6, W, b7 int32
	var aE, B, b8, C, b9, ca, cb, cc, cd, p, ce, cf, cg, ch, ci, q int32
	var r, aF, aG, aH, cj, ck, cl, cm, cn, co, cp, X, cq, cr, aI, D int32
	var E, s, cs, aJ, ct, aK, cu, cv, t, cw, Y, cx, cy, Z, cz, cA int32
	var aL, aa, cB, aM, aN, aO, cC, aP, aQ, aR, cD, cE, cF, cG, cH, cI int32
	var u, cJ, cK, cL, aS, cM, ab, cN, g, ac, v, F, cO, ad, ae, cP int32
	var aT, af, cQ, aU, cR, aV, cS, aW, ag, cT, aX, aY, cU, aZ, ah, a0 int32
	var ai, cV, a1, cW, cX, cY, cZ, c0, w, c1, c2, c3, c4, c5, G, aj int32
	var H, ak, al, c6, c7, c8, c9, da, db, dc, am, dd, a2, de, df, an int32
	var dg, dh, ao, di, dj, a3, dk, a4, dl, a5, a6, a7, dm, dn, do, dp int32
	var dq, dr, x, ds, dt, du, a8, dv, a9, d, dw, I, J, K, L, N int32
	var dx, dy, dz, dA, dB, dC, j, dD, dE, dF int32
	y = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	e = l0
	c = l1
	k = l2
	ap = y
	aq = y
	ar = y
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	l = y
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	O = ap
	f = aq
	i = ar
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	z = O
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	R = z
r:
	bw = m.G1
	au = 0
	if base.B2i32(bw == au)|base.B2i32(l == au) != 0 {
		goto s
	}
	n = R
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	o = k
v:
	b3 = m.G1
	if o != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
	B = e
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ab = f
B:
	cN = m.G1
	if cN == 0 {
		d = ab
		goto a
	}
	g = B
	ac = o
	v = n
	F = ab
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	ah = ac
	a0 = v
	ai = F
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	a9 = ai
G:
	d = a9
a:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bf
	c = bk
	k = bg
	ap = bh
	aq = bi
	ar = bj
	goto j
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = N
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	m.StepsLeft = b
	return 0
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	l = br
	goto l
m:
	bt = m.G0
	as = bt - 16
	m.G0 = as
	O = base.B2i32(e == c)
	f = 6
	i = as
	goto n
o:
	if O != 0 {
		d = f
		goto a
	}
	z = base.B2i32(c == 0)
	goto p
q:
	if z != 0 {
		Q = z
		goto c
	}
	at = c & 3
	if at != 0 {
		Q = at
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&31 == 8 {
		g = e
		ac = k
		v = P
		F = f
		goto C
	}
	Q = P
c:
	R = Q
	goto r
s:
	av = 0
	bx = m.G1
	if bx == 2 {
		goto I
	}
	A = c
	T = 3297
	aw = av
J:
	bF = m.G1
	if bF == 2 {
		goto K
	}
	ax = av
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	U = aw
N:
	bO = m.G1
	ay = 0
	if base.B2i32(bO == ay)|base.B2i32(ax == ay) != 0 {
		goto O
	}
	aA = A
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = m.G1
	if b1 == 1 {
		I = e
		J = k
		K = R
		L = f
		N = 0
		goto b
	}
	n = aB
	goto t
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	bD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	A = bC
	T = bD
	aw = bE
	goto J
R:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = az
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	aB = 0
	goto d
K:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ax = bL
	goto L
M:
	bN = *(*int32)(unsafe.Add(a, _consts[7]))
	U = bN
	goto N
O:
	az = 0
	m.StepsLeft = b - 1
	bP = Fn4926(m, U, A, T, az)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto R
	}
	aA = bP
	goto P
Q:
	aB = aA
	goto d
u:
	if n != 0 {
		o = base.B2i32(k == 0)
		goto v
	}
	d = 0
	goto a
w:
	aC = b3
	goto x
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
	W = e
T:
	b7 = m.G1
	if b7 == 0 {
		goto U
	}
	B = W
	goto z
S:
	m.StepsLeft = b - 1
	b5 = Fn2801(m, c, e)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		I = e
		J = o
		K = n
		L = f
		N = aD
		goto b
	}
	W = b5
	goto T
U:
	if W != 0 {
		goto V
	}
	aE = 0
W:
	d = aE
	goto a
V:
	aE = 6
	goto W
A:
	C = 0
	b9 = m.G1
	if b9 == 2 {
		goto X
	}
	q = c
	r = B
	aF = C
	aG = C
	aH = C
Y:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	X = C
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	D = aF
	E = aG
	s = aH
ac:
	cs = m.G1
	if E != 0 {
		goto ad
	}
	aJ = 1
ae:
	if aJ != 0 {
		goto af
	}
	aO = D
ag:
	cC = m.G1
	if cC == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		I = B
		J = o
		K = n
		L = f
		N = 2
		goto b
	}
	ab = aS
	goto B
X:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = ce
	r = ci
	aF = cf
	aG = cg
	aH = ch
	goto Y
f:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aR
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	aS = 0
	goto e
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto aa
ab:
	cr = m.G0
	aI = cr - 16
	m.G0 = aI
	D = 6
	E = base.B2i32(q == r)
	s = aI
	goto ac
ad:
	aJ = cs
	goto ae
af:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)|base.B2i32(X == aK) != 0 {
		goto ai
	}
	t = D
aj:
	cw = m.G1
	if cw != 0 {
		goto ak
	}
	Y = base.B2i32(t != 10)
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
an:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(X == 1) != 0 {
		goto ao
	}
	aL = t
ap:
	aa = aL
aq:
	cB = m.G1
	if cB != 0 {
		goto ar
	}
	if aa&-3 != 0 {
		goto as
	}
	aM = 0
at:
	aN = aM
au:
	aO = aN
	goto ag
ai:
	m.StepsLeft = b - 1
	cu = Fn4917(m, q, r)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aP = D
		aQ = E
		aR = 0
		goto f
	}
	t = cu
	goto aj
ak:
	Y = E
	goto al
am:
	if Y != 0 {
		aa = t
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto an
ao:
	Z = 1
	m.StepsLeft = b - 1
	cz = Fn5050(m, q, 140, Z, s)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == Z {
		aP = t
		aQ = Y
		aR = Z
		goto f
	}
	aL = cz
	goto ap
ar:
	aN = aa
	goto au
as:
	aM = 6
	goto at
ah:
	m.G0 = s + 16
	aS = aO
	goto e
D:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = ad & 32768
	if ae == 0 {
		goto av
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aT = cP
aw:
	af = v & 32768
	if af != 0 {
		goto ax
	}
	aU = int32(uint32(v)>>16) & 15
ay:
	if aT != aU {
		goto az
	}
	if ae != 0 {
		goto aA
	}
	aV = int32(uint32(ad)>>16) & 15
aB:
	if aV == 0 {
		d = F
		goto a
	}
	if af != 0 {
		goto aC
	}
	aW = int32(uint32(v)>>16) & 15
aD:
	if aW == 0 {
		d = F
		goto a
	}
	ag = 17111240
	if ae != 0 {
		goto aE
	}
	aX = ag
aF:
	aY = 0
	if af != 0 {
		goto aG
	}
	aZ = ag
aH:
	if aZ != aX {
		d = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	ah = i + 4
	a0 = ag
	ai = aY
	goto E
av:
	aT = int32(uint32(ad)>>16) & 15
	goto aw
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aU = cQ
	goto ay
az:
	d = 0
	goto a
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aV = cR
	goto aB
aC:
	cS = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aW = cS
	goto aD
aE:
	cT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aX = cT
	goto aF
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aZ = cU
	goto aH
F:
	a1 = 0
	cW = m.G1
	if cW == 2 {
		goto aI
	}
	G = 1166
	aj = g
	H = c
	ak = ah
	al = a1
aJ:
	c6 = m.G1
	if c6 == 2 {
		goto aK
	}
	am = a1
aL:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(am == a2) != 0 {
		goto aM
	}
	an = H
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	ao = al
aP:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(am == 1) != 0 {
		goto aQ
	}
	a4 = G
aR:
	dl = m.G1
	if dl == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dv = m.G1
	if dv == 1 {
		I = g
		J = ah
		K = a0
		L = ai
		N = 3
		goto b
	}
	a9 = a8
	goto G
aI:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 20
	c0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = c1
	aj = c5
	H = c2
	ak = c3
	al = c4
	goto aJ
h:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a7
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a6
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	a8 = 0
	goto g
aK:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	am = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	de = Fn1459(m, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		a5 = H
		a6 = al
		a7 = 0
		goto h
	}
	an = de
	goto aN
aO:
	m.StepsLeft = b - 1
	dh = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	ao = dh
	goto aP
aQ:
	m.StepsLeft = b - 1
	dj = Fn4446(m, G, aj, an, ak, 0, ao)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dk = m.G1
	if dk == a3 {
		a5 = an
		a6 = ao
		a7 = a3
		goto h
	}
	a4 = dj
	goto aR
aS:
	a8 = a4
	goto g
H:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
}
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, cG, cH, cI, cJ, cK, ag, cL, cM, cN, cO, G, ah, bx, v, cP int32
	var cQ, cR, cS, cT, cU, cV, g, cW, cX, ai, w, f, cY, aj, cZ, by int32
	var a0, c0, c1, c2, c3, c4, bz, c5, c6, ak, bA, c7, c8, c9, da, db int32
	var dc, dd, bB, de, bC, r, bD, df, dg, dh, bE, di, dj, a1, dk, bF int32
	var dl, dm, dn, do, dp, dq, dr, bG, ds, dt, du, bH, dv, bI, dw, dx int32
	var al, dy, am, dz, dA, dB, dC, dD, H, dE, dF, dG, dH, dI, c, x int32
	var a2, bJ, a3, dJ, dK, dL, dM, dN, dO, dP, I, dQ, dR, bK, n, dS int32
	var bL, dT, dU, y, dV, dW, J, dX, dY, bM, dZ, d0, bN, d1, a4, a5 int32
	var d2, d3, bO, d4, a6, d5, a7, K, d6, d7, d8, an, ao, d9, ea, eb int32
	var bP, a8, bQ, ec, ed, a9, ee, ef, eg, ap, aq, ar, as, at, eh, ei int32
	var ej, ek, el, em, L, en, eo, ep, bR, bS, eq, h, er, es, et, eu int32
	var bT, z, ev, au, ew, ex, ey, ez, eA, av, eB, eC, eD, eE, N, bU int32
	var bV, O, eF, eG, eH, eI, eJ, eK, eL, A, eM, eN, bW, eO, aw, P int32
	var eP, ax, eQ, bX, eR, ba, eS, eT, bY, eU, s, eV, eW, Q, eX, eY int32
	var eZ, ay, e0, e1, e2, az, e3, e4, e5, bZ, e6, e7, R, S, T, U int32
	var e8, e9, fa, fb, fc, fd, aA, fe, ff, fg, b0, fh, aB, fi, fj, fk int32
	var fl, b1, V, B, fm, aC, fn, bb, fo, fp, fq, fr, fs, b2, ft, fu int32
	var aD, b3, fv, fw, fx, fy, fz, fA, fB, b4, fC, b5, t, b6, fD, fE int32
	var fF, b7, fG, fH, bc, fI, b8, fJ, fK, fL, fM, fN, fO, fP, b9, fQ int32
	var fR, fS, ca, fT, cb, fU, aE, fV, bd, fW, fX, fY, fZ, f0, cc, f1 int32
	var f2, aF, cd, f3, f4, f5, f6, f7, f8, f9, ce, ga, cf, u, cg, gb int32
	var gc, gd, ch, ge, gf, be, gg, ci, gh, gi, gj, gk, gl, gm, gn, cj int32
	var gp, gq, gr, ck, gs, cl, gt, gu, aG, gv, aH, gw, gx, gy, gz, gA int32
	var W, gB, gC, gD, gE, gF, d, C, bf, cm, bg, gG, gH, gI, gJ, gK int32
	var gL, gM, X, gN, gO, cn, o, gP, co, gQ, gR, D, gS, gT, Y, gU int32
	var gV, cp, gW, gX, cq, gY, bh, bi, gZ, g0, cr, g1, bj, g2, bk, Z int32
	var g3, g4, g5, aI, aJ, g6, g7, g8, cs, bl, ct, g9, ha, bm, hb, hc int32
	var hd, aK, aL, aM, aN, aO, he, hf, hg, hh, hi, hj, aa, hk, hl, hm int32
	var cu, hn, p, ho, hp, aP, hq, aQ, hr, hs, ht, hu, hv, ab, hw, hx int32
	var hy, hz, hA, e, E, bn, cv, bo, hB, hC, hD, hE, hF, hG, hH, ac int32
	var hI, hJ, cw, q, hK, cx, hL, hM, F, hN, hO, ad, hP, hQ, cy, hR int32
	var hS, cz, hT, bp, bq, hU, hV, cA, hW, br, hX, bs, ae, hY, hZ, h0 int32
	var aR, aS, h1, h2, h3, cB, bt, cC, h4, h5, bu, h6, h7, h8, aT, aU int32
	var aV, aW, aX, h9, ia, ib, ic, id, ie, af, ig, ih, ii, cD, ij, bv int32
	var ik, il, im, in, io, ip, cE, iq, cF, bw, ir, i, j, k, l, is int32
	var it, iu, iv, iw, ix, aY, iy, iz, iA int32
	_ = e4
	aZ = 0
	cG = m.G1
	if cG == 2 {
		goto v
	}
	G = l0
	ah = l1
	bx = aZ
	v = aZ
w:
	cP = m.G1
	if cP == 2 {
		goto x
	}
	g = aZ
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	w = ah
	f = bx
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	aj = G
C:
	cZ = m.G1
	by = 0
	if base.B2i32(cZ == by)|base.B2i32(g == by) != 0 {
		goto D
	}
	bI = aj
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	al = bI
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	h = al
I:
	er = m.G1
	if er == 0 {
		goto J
	}
	z = w
K:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	aB = v
M:
	fi = m.G1
	if base.B2i32(fi == 0)&base.B2i32(aB == 2) != 0 {
		bw = z
		goto f
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	fl = m.G1
	if fl == 0 {
		bw = z
		goto f
	}
	b1 = h
	V = z
	B = aB
P:
	fm = m.G1
	if fm != 0 {
		goto Q
	}
	aC = f + 8
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	cb = aC
T:
	fU = m.G1
	if fU != 0 {
		goto U
	}
	aE = f + 4
V:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	cl = aE
X:
	gt = m.G1
	if gt == 0 {
		goto Y
	}
	aG = cl
Z:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	p = V
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	aP = aG
ad:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	bv = aP
af:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
ah:
	im = m.G1
	if im == 0 {
		goto ai
	}
	cF = p
aj:
	bw = cF
f:
	ir = m.G1
	if ir == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = cL
	ah = cO
	bx = cM
	v = cN
	goto w
a:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = l
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = i
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = k
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	m.StepsLeft = b
	return 0
x:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	g = cV
	goto y
z:
	cX = m.G0
	ai = cX - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	w = base.B2i32(ah != 2)
	f = ai
	goto A
B:
	if w != 0 {
		b1 = G
		V = w
		B = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	aj = f + 12
	goto C
D:
	a0 = 0
	c0 = m.G1
	if c0 == 2 {
		goto al
	}
	ak = aj
	bA = a0
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	bB = a0
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	r = bA
	bD = a0
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
as:
	dh = m.G1
	bE = 0
	if base.B2i32(dh == bE)|base.B2i32(bB == bE) != 0 {
		goto at
	}
	a1 = r
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	bF = a1
ax:
	dl = m.G1
	if dl == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dv = m.G1
	if dv == 1 {
		i = aj
		j = w
		k = v
		l = 0
		goto a
	}
	bI = bH
	goto E
al:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ak = c5
	bA = c6
	goto am
az:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ak
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	bH = 0
	goto g
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bB = dd
	goto ao
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = bC
	bD = base.B2i32(bC == 0)
	goto aq
ar:
	if bD != 0 {
		goto h
	}
	if r&3 != 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(r)))
	if dg&31 == 5 {
		bF = r
		goto ax
	}
h:
	goto as
at:
	m.StepsLeft = b - 1
	di = Fn2845(m, r, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto az
	}
	a1 = di
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	goto aw
ay:
	bH = bF
	goto g
F:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = dx
	goto G
H:
	am = 0
	dz = m.G1
	if dz == 2 {
		goto aA
	}
	c = al
	x = 16843524
	a2 = am
	bJ = am
	a3 = am
aB:
	dJ = m.G1
	if dJ == 2 {
		goto aC
	}
	I = am
aD:
	dQ = m.G1
	if dQ == 0 {
		goto aE
	}
	n = bJ
aF:
	dS = m.G1
	bL = 0
	if base.B2i32(dS == bL)|base.B2i32(I == bL) != 0 {
		goto aG
	}
	y = a2
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
	J = a3
aJ:
	dX = m.G1
	if dX == 0 {
		goto aK
	}
	a5 = y
aL:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(I == 1) != 0 {
		goto aM
	}
	a6 = c
aN:
	d5 = m.G1
	if d5 == 0 {
		goto aO
	}
	a7 = a6
	K = a5
i:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	an = a7
	ao = x
aQ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(I == 2) != 0 {
		goto aR
	}
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	bP = an
	a8 = ao
	bQ = K
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	a9 = bP
aW:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(I == 3) != 0 {
		goto aX
	}
aY:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = 1
	eq = m.G1
	if eq == bS {
		i = al
		j = w
		k = v
		l = bS
		goto a
	}
	h = bR
	goto I
aA:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = dE
	x = dI
	a2 = dF
	bJ = dG
	a3 = dH
	goto aB
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = at
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = as
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bR = 0
	goto j
aC:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	I = dP
	goto aD
aE:
	dR = m.G0
	bK = dR - 32
	m.G0 = bK
	n = bK
	goto aF
aG:
	m.StepsLeft = b - 1
	dT = Fn606(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ap = c
		aq = x
		ar = a2
		as = a3
		at = 0
		goto c
	}
	y = dT
	goto aH
aI:
	dW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	J = base.B2i32(dW != 1)
	goto aJ
aK:
	if J != 0 {
		a7 = c
		K = y
		goto i
	}
	m.StepsLeft = b - 1
	dY = Fn601(m, y)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		a7 = c
		K = y
		goto i
	}
	bM = c + 12
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dZ&32 != 0 {
		goto a0
	}
	bN = bM
a1:
	d1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	a4 = Fn6036(m, bN, 0, d1)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		bP = c
		a8 = x
		bQ = a4
		goto aU
	}
	a5 = a4
	goto aL
a0:
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = d0
	goto a1
aM:
	m.StepsLeft = b - 1
	d3 = Fn4061(m, c)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d4 = m.G1
	if d4 == bO {
		ap = c
		aq = x
		ar = a5
		as = J
		at = bO
		goto c
	}
	a6 = d3
	goto aN
aO:
	m.G0 = n + 32
	bR = a6
	goto j
aP:
	d7 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d7
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	an = d8
	ao = n + 16
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1016(m, an, 16802718, ao)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		ap = an
		aq = ao
		ar = K
		as = J
		at = 2
		goto c
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	ed = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = ed
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1016(m, a9, 16835888, n)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		ap = a9
		aq = a8
		ar = bQ
		as = J
		at = 3
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if es != 84 {
		goto k
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if et != 90 {
		goto k
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if eu == 0 {
		bT = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = bT
		*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(bT)
	}
k:
	z = 2
	goto K
L:
	au = 0
	ew = m.G1
	if ew == 2 {
		goto a2
	}
	N = h
	bU = au
	bV = au
	O = au
a3:
	eF = m.G1
	if eF == 2 {
		goto a4
	}
	A = au
a5:
	eM = m.G1
	if eM == 0 {
		goto a6
	}
	aw = bU
	P = bV
a7:
	eP = m.G1
	if eP == 0 {
		goto a8
	}
	ax = aw
a9:
	eQ = m.G1
	bX = 0
	if base.B2i32(eQ == bX)|base.B2i32(A == bX) != 0 {
		goto ba
	}
bb:
	ba = ax
bc:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(A == 1) != 0 {
		goto bd
	}
	s = N
be:
	eV = m.G1
	if eV == 0 {
		goto bf
	}
	Q = ba
bg:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(A == 2) != 0 {
		goto bh
	}
	ay = O
bi:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(A == 3) != 0 {
		goto bj
	}
	az = s
bk:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(A == 4) != 0 {
		goto bl
	}
bm:
	bZ = az
bn:
	e6 = m.G1
	if e6 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		i = h
		j = z
		k = v
		l = 2
		goto a
	}
	aB = b0
	goto M
a2:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	eC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = eB
	bU = eC
	bV = eD
	O = eE
	goto a3
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = U
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = T
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	b0 = 0
	goto l
a4:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	A = eL
	goto a5
a6:
	eN = m.G0
	bW = eN - 16
	m.G0 = bW
	eO = *(*int32)(unsafe.Add(a, _consts[36]))
	aw = eO
	P = bW
	goto a7
a8:
	if aw != 0 {
		ba = aw
		goto bc
	}
	ax = P + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5339(m, ax)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		R = N
		S = ax
		T = O
		U = 0
		goto b
	}
	goto bb
bd:
	m.StepsLeft = b - 1
	eT = Fn5938(m, N)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eU = m.G1
	if eU == bY {
		R = N
		S = ba
		T = O
		U = bY
		goto b
	}
	s = eT
	goto be
bf:
	if s != 0 {
		m.StepsLeft = b - 1
		eW = Fn6046(m, s)
		a = m.M
		b = m.StepsLeft
		Q = eW
		goto bg
	}
	bZ = 2
	goto bn
bh:
	m.StepsLeft = b - 1
	eY = Fn643(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		R = s
		S = Q
		T = O
		U = 2
		goto b
	}
	ay = eY
	goto bi
bj:
	m.StepsLeft = b - 1
	e1 = Fn4022(m, s, Q, ay)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		R = s
		S = Q
		T = ay
		U = 3
		goto b
	}
	az = e1
	goto bk
bl:
	m.StepsLeft = b - 1
	e4 = Fn2812(m, az)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		R = az
		S = Q
		T = ay
		U = 4
		goto b
	}
	goto bm
bo:
	e7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e7 == 0 {
		goto bp
	}
bq:
	m.G0 = P + 16
	b0 = bZ
	goto l
bp:
	m.StepsLeft = b - 1
	Fn5342(m, P+12)
	a = m.M
	b = m.StepsLeft
	goto bq
N:
	m.StepsLeft = b - 1
	Fn1687(m, h, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		i = h
		j = z
		k = aB
		l = 3
		goto a
	}
	goto O
Q:
	aC = b1
	goto R
S:
	bb = 0
	fo = m.G1
	if fo == 2 {
		goto br
	}
	aD = aC
	b3 = bb
bs:
	fv = m.G1
	if fv == 2 {
		goto bt
	}
	b4 = bb
bu:
	fC = m.G1
	if fC == 0 {
		goto bv
	}
	t = b3
	b6 = bb
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
by:
	fF = m.G1
	b7 = 0
	if base.B2i32(fF == b7)|base.B2i32(b4 == b7) != 0 {
		goto bz
	}
	bc = t
bA:
	fI = m.G1
	if fI == 0 {
		goto bB
	}
bC:
	b8 = bc
bD:
	fJ = m.G1
	if fJ == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fT = m.G1
	if fT == 1 {
		i = aC
		j = V
		k = B
		l = 4
		goto a
	}
	cb = ca
	goto T
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(b2)))
	fu = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aD = ft
	b3 = fu
	goto bs
bF:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aD
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = t
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	ca = 0
	goto m
bt:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b4 = fB
	goto bu
bv:
	b5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	t = b5
	b6 = base.B2i32(b5 == 0)
	goto bw
bx:
	if b6 != 0 {
		goto n
	}
	if t&3 != 0 {
		goto n
	}
	fE = *(*int32)(unsafe.Add(a, uint32(t)))
	if fE&31 == 5 {
		b8 = t
		goto bD
	}
n:
	goto by
bz:
	m.StepsLeft = b - 1
	fG = Fn2845(m, t, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bF
	}
	bc = fG
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc
	goto bC
bE:
	ca = b8
	goto m
U:
	aE = cb
	goto V
W:
	bd = 0
	fW = m.G1
	if fW == 2 {
		goto bG
	}
	aF = aE
	cd = bd
bH:
	f3 = m.G1
	if f3 == 2 {
		goto bI
	}
	ce = bd
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
	u = cd
	cg = bd
bL:
	gb = m.G1
	if gb == 0 {
		goto bM
	}
bN:
	gd = m.G1
	ch = 0
	if base.B2i32(gd == ch)|base.B2i32(ce == ch) != 0 {
		goto bO
	}
	be = u
bP:
	gg = m.G1
	if gg == 0 {
		goto bQ
	}
bR:
	ci = be
bS:
	gh = m.G1
	if gh == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gs = m.G1
	if gs == 1 {
		i = aE
		j = V
		k = B
		l = 5
		goto a
	}
	cl = ck
	goto X
bG:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aF = f1
	cd = f2
	goto bH
bU:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = u
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	ck = 0
	goto o
bI:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ce = f9
	goto bJ
bK:
	cf = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = cf
	cg = base.B2i32(cf == 0)
	goto bL
bM:
	if cg != 0 {
		goto p
	}
	if u&3 != 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if gc&31 == 5 {
		ci = u
		goto bS
	}
p:
	goto bN
bO:
	m.StepsLeft = b - 1
	ge = Fn2845(m, u, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bU
	}
	be = ge
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(aF))) = be
	goto bR
bT:
	ck = ci
	goto o
Y:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = gu
	goto Z
aa:
	aH = 0
	gw = m.G1
	if gw == 2 {
		goto bV
	}
	d = aG
	C = 16843524
	bf = aH
	cm = aH
	bg = aH
bW:
	gG = m.G1
	if gG == 2 {
		goto bX
	}
	X = aH
bY:
	gN = m.G1
	if gN == 0 {
		goto bZ
	}
	o = cm
b0:
	gP = m.G1
	co = 0
	if base.B2i32(gP == co)|base.B2i32(X == co) != 0 {
		goto b1
	}
	D = bf
b2:
	gS = m.G1
	if gS == 0 {
		goto b3
	}
	Y = bg
b4:
	gU = m.G1
	if gU == 0 {
		goto b5
	}
	bi = D
b6:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(X == 1) != 0 {
		goto b7
	}
	bj = d
b8:
	g2 = m.G1
	if g2 == 0 {
		goto b9
	}
	bk = bj
	Z = bi
q:
	g3 = m.G1
	if g3 == 0 {
		goto ca
	}
	aI = bk
	aJ = C
cb:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(X == 2) != 0 {
		goto cc
	}
cd:
	g8 = m.G1
	if g8 == 0 {
		goto ce
	}
	cs = aI
	bl = aJ
	ct = Z
cf:
	g9 = m.G1
	if g9 == 0 {
		goto cg
	}
	bm = cs
ch:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(X == 3) != 0 {
		goto ci
	}
cj:
	hd = m.G1
	if hd == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hn = m.G1
	if hn == 1 {
		i = aG
		j = V
		k = B
		l = 6
		goto a
	}
	p = cu
	goto ab
bV:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 20
	gA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	gC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = gB
	C = gF
	bf = gC
	cm = gD
	bg = gE
	goto bW
d:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = aO
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aN
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	cu = 0
	goto r
bX:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	X = gM
	goto bY
bZ:
	gO = m.G0
	cn = gO - 32
	m.G0 = cn
	o = cn
	goto b0
b1:
	m.StepsLeft = b - 1
	gQ = Fn606(m, d)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		aK = d
		aL = C
		aM = bf
		aN = bg
		aO = 0
		goto d
	}
	D = gQ
	goto b2
b3:
	gT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	Y = base.B2i32(gT != 1)
	goto b4
b5:
	if Y != 0 {
		bk = d
		Z = D
		goto q
	}
	m.StepsLeft = b - 1
	gV = Fn601(m, D)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		bk = d
		Z = D
		goto q
	}
	cp = d + 12
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gW&32 != 0 {
		goto cl
	}
	cq = cp
cm:
	gY = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	bh = Fn6036(m, cq, 0, gY)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		cs = d
		bl = C
		ct = bh
		goto cf
	}
	bi = bh
	goto b6
cl:
	gX = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = gX
	goto cm
b7:
	m.StepsLeft = b - 1
	g0 = Fn4061(m, d)
	a = m.M
	b = m.StepsLeft
	cr = 1
	g1 = m.G1
	if g1 == cr {
		aK = d
		aL = C
		aM = bi
		aN = Y
		aO = cr
		goto d
	}
	bj = g0
	goto b8
b9:
	m.G0 = o + 32
	cu = bj
	goto r
ca:
	g4 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g4
	g5 = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = g5
	aJ = o + 16
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1016(m, aI, 16802718, aJ)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		aK = aI
		aL = aJ
		aM = Z
		aN = Y
		aO = 2
		goto d
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	ha = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = ha
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1016(m, bm, 16835888, o)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		aK = bm
		aL = bl
		aM = ct
		aN = Y
		aO = 3
		goto d
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	hp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = hp
	goto ad
ae:
	aQ = 0
	hr = m.G1
	if hr == 2 {
		goto cn
	}
	e = aP
	E = 16835609
	bn = aQ
	cv = aQ
	bo = aQ
co:
	hB = m.G1
	if hB == 2 {
		goto cp
	}
	ac = aQ
cq:
	hI = m.G1
	if hI == 0 {
		goto cr
	}
	q = cv
cs:
	hK = m.G1
	cx = 0
	if base.B2i32(hK == cx)|base.B2i32(ac == cx) != 0 {
		goto ct
	}
	F = bn
cu:
	hN = m.G1
	if hN == 0 {
		goto cv
	}
	ad = bo
cw:
	hP = m.G1
	if hP == 0 {
		goto cx
	}
	bq = F
cy:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ac == 1) != 0 {
		goto cz
	}
	br = e
cA:
	hX = m.G1
	if hX == 0 {
		goto cB
	}
	bs = br
	ae = bq
s:
	hY = m.G1
	if hY == 0 {
		goto cC
	}
	aR = bs
	aS = E
cD:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(ac == 2) != 0 {
		goto cE
	}
cF:
	h3 = m.G1
	if h3 == 0 {
		goto cG
	}
	cB = aR
	bt = aS
	cC = ae
cH:
	h4 = m.G1
	if h4 == 0 {
		goto cI
	}
	bu = cB
cJ:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(ac == 3) != 0 {
		goto cK
	}
cL:
	h8 = m.G1
	if h8 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ij = m.G1
	if ij == 1 {
		i = aP
		j = p
		k = B
		l = 7
		goto a
	}
	bv = cD
	goto af
cn:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 20
	hv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(ab)))
	hx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e = hw
	E = hA
	bn = hx
	cv = hy
	bo = hz
	goto co
e:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = aX
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aW
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 20
	cD = 0
	goto t
cp:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	ac = hH
	goto cq
cr:
	hJ = m.G0
	cw = hJ - 32
	m.G0 = cw
	q = cw
	goto cs
ct:
	m.StepsLeft = b - 1
	hL = Fn606(m, e)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		aT = e
		aU = E
		aV = bn
		aW = bo
		aX = 0
		goto e
	}
	F = hL
	goto cu
cv:
	hO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ad = base.B2i32(hO != 1)
	goto cw
cx:
	if ad != 0 {
		bs = e
		ae = F
		goto s
	}
	m.StepsLeft = b - 1
	hQ = Fn601(m, F)
	a = m.M
	b = m.StepsLeft
	if hQ != 0 {
		bs = e
		ae = F
		goto s
	}
	cy = e + 12
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hR&32 != 0 {
		goto cN
	}
	cz = cy
cO:
	hT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	bp = Fn6036(m, cz, 0, hT)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		cB = e
		bt = E
		cC = bp
		goto cH
	}
	bq = bp
	goto cy
cN:
	hS = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = hS
	goto cO
cz:
	m.StepsLeft = b - 1
	hV = Fn4061(m, e)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hW = m.G1
	if hW == cA {
		aT = e
		aU = E
		aV = bq
		aW = ad
		aX = cA
		goto e
	}
	br = hV
	goto cA
cB:
	m.G0 = q + 32
	cD = br
	goto t
cC:
	hZ = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = hZ
	h0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = h0
	aS = q + 16
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1016(m, aR, 16802718, aS)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		aT = aR
		aU = aS
		aV = ae
		aW = ad
		aX = 2
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	h5 = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = h5
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1016(m, bu, 16835888, q)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		aT = bu
		aU = bt
		aV = cC
		aW = ad
		aX = 3
		goto e
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn1687(m, p, bv)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		i = bv
		j = p
		k = B
		l = 8
		goto a
	}
	goto ah
ai:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if in != 84 {
		goto u
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if io != 90 {
		goto u
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ip == 0 {
		cE = 0
		*(*int32)(unsafe.Add(a, _consts[38])) = cE
		*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(cE)
	}
u:
	iq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = iq
	goto aj
ak:
	m.G0 = f + 16
	m.StepsLeft = b
	return bw
}
func Fn1904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bn, bo, bp, bq, br, Y, bs, bt, bu, c, ax, z, bv, bw, bx int32
	var by, bz, bA, bB, f, bC, r, bD, s, A, t, l, bE, ay, Z, bF int32
	var az, u, bG, bH, bI, bJ, bK, v, bL, bM, bN, bO, bP, d, aA, aB int32
	var aa, ab, bQ, bR, bS, bT, bU, bV, bW, B, bX, aC, C, D, bY, aD int32
	var bZ, aE, b0, b1, g, b2, E, ac, F, G, b3, aF, aG, H, I, b4 int32
	var aH, b5, b6, aI, b7, aJ, ad, b8, b9, aK, ca, aL, aM, ae, af, cb int32
	var cc, cd, ce, aN, n, cf, ag, ah, ai, aj, ak, cg, ch, ci, cj, ck int32
	var cl, w, cm, cn, co, cp, J, cq, x, aO, aP, e, al, cr, aQ, cs int32
	var ct, cu, K, y, cv, cw, aR, aS, am, cx, cy, cz, an, cA, aT, aU int32
	var aV, ao, L, cB, o, p, q, cC, cD, cE, aW, ap, aq, cF, cG, N int32
	var cH, cI, cJ, ar, O, P, cK, Q, cL, cM, cN, cO, cP, cQ, cR, aX int32
	var cS, cT, cU, cV, cW, cX, cY, aY, cZ, aZ, a0, a1, a2, c0, a3, a4 int32
	var R, S, c1, c2, c3, a5, c4, c5, a6, c6, c7, a7, a8, c8, c9, da int32
	var db, dc, dd, de, a9, df, dg, dh, di, dj, dk, dl, dm, T, dn, do int32
	var dp, as, at, au, dq, U, dr, ds, dt, du, dv, dw, dx, ba, dy, dz int32
	var dA, dB, dC, dD, dE, bb, dF, bc, bd, be, bf, dG, bg, bh, V, W int32
	var dH, dI, dJ, bi, dK, dL, bj, dM, dN, bk, bl, dO, dP, dQ, dR, dS int32
	var dT, dU, bm, dV, dW, dX, dY, dZ, d0, d1, d2, av, d3, d4, d5, h int32
	var i, j, k, d6, d7, d8, d9, ea, eb, aw, ec, ed, ee int32
	_, _ = c8, dO
	X = 0
	bn = m.G1
	if bn == 2 {
		goto j
	}
	c = l0
	ax = X
	z = X
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	f = X
m:
	bC = m.G1
	if bC != 0 {
		goto n
	}
	r = base.B2i32(c == 0)
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	t = r
	l = z
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	Z = t
s:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(f == az) != 0 {
		goto t
	}
u:
	J = Z
g:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	e = c
	al = J
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	K = al
	y = l
A:
	cv = m.G1
	if cv == 0 {
		goto B
	}
	am = K
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = e
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	aU = an
	aV = am
G:
	ao = aU
	L = aV
h:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	o = ao
	p = L
	q = y
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	cE = m.G1
	if cE == 0 {
		goto K
	}
	aW = o
	ap = p
	aq = q
L:
	cF = m.G1
	if cF == 0 {
		goto M
	}
	N = aW
N:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	cJ = m.G1
	if cJ == 0 {
		goto Q
	}
	ar = N
	O = ap
	P = aq
R:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	dl = m.G1
	if dl == 0 {
		goto U
	}
	T = ar
V:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	as = T
	at = O
	au = P
Z:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	av = as
ad:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	d5 = m.G1
	if d5 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c = bs
	ax = bu
	z = bt
	goto k
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = k
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto m
n:
	r = ax
	goto o
p:
	if r != 0 {
		o = c
		p = r
		q = z
		goto c
	}
	if c&3 != 0 {
		o = c
		p = r
		q = z
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	A = s & 31
	if A == 27 {
		o = c
		p = s
		q = A
		goto c
	}
	if s&2048 != 0 {
		o = c
		p = s
		q = A
		goto c
	}
	t = s
	l = base.B2i32(A != 5)
	goto q
r:
	if l != 0 {
		J = t
		goto g
	}
	ay = base.B2i32(t&49152 == 0)
	if t&49152 == 0 {
		J = ay
		goto g
	}
	Z = ay
	goto s
t:
	u = 0
	bG = m.G1
	if bG == 2 {
		goto ah
	}
	d = c
	aA = u
	aB = u
	aa = u
	ab = u
ai:
	bQ = m.G1
	if bQ == 2 {
		goto aj
	}
	B = u
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
	C = aA
	D = aB
am:
	bY = m.G1
	if D != 0 {
		goto an
	}
	aD = 1
ao:
	if aD == 0 {
		n = C
		goto b
	}
	bZ = m.G1
	aE = 0
	if base.B2i32(bZ == aE)|base.B2i32(B == aE) != 0 {
		goto ap
	}
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	E = C
	ac = D
	F = aa
	G = ab
as:
	b3 = m.G1
	if b3 == 0 {
		goto at
	}
	H = E
	I = ac
au:
	b4 = m.G1
	if I != 0 {
		goto av
	}
	aH = 1
aw:
	if aH != 0 {
		goto ax
	}
	ad = H
ay:
	b8 = m.G1
	if b8 == 0 {
		goto az
	}
	aL = ad
	aM = I
aA:
	ae = aL
	af = aM
aB:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(B == 2) != 0 {
		goto aC
	}
aD:
	cd = m.G1
	if cd == 0 {
		goto aE
	}
	aN = ae
aF:
	n = aN
b:
	cf = m.G1
	if cf == 0 {
		goto aG
	}
i:
	cp = m.G1
	if cp == 1 {
		h = c
		i = Z
		j = l
		k = 0
		goto a
	}
	goto u
ah:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bL
	aA = bP
	aB = bM
	aa = bO
	ab = bN
	goto ai
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ak
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ai
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto i
aj:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	B = bW
	goto ak
al:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aC
	D = base.B2i32(aC&1074321408 == 0)
	goto am
an:
	aD = bY
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ag = C
		ah = D
		ai = aa
		aj = ab
		ak = 0
		goto d
	}
	goto aq
ar:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&8192 == 0 {
		n = g
		goto b
	}
	if g&1073745920 == 0 {
		n = g
		goto b
	}
	if d == 0 {
		n = g
		goto b
	}
	if d&3 != 0 {
		n = g
		goto b
	}
	if g&31 == 27 {
		n = g
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	E = g
	ac = 1
	F = base.B2i32(uint32(g&532676608) < 12582912)
	G = b2
	goto as
at:
	if F != 0 {
		ae = E
		af = ac
		goto aB
	}
	aF = 127
	aG = int32(uint32(E)>>22) & aF
	H = aG
	I = base.B2i32(aG != aF)
	goto au
av:
	aH = b4
	goto aw
ax:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(B == 1) != 0 {
		goto aH
	}
	aJ = H
aI:
	ad = aJ
	goto ay
aH:
	m.StepsLeft = b - 1
	b6 = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b7 = m.G1
	if b7 == aI {
		ag = H
		ah = I
		ai = F
		aj = G
		ak = aI
		goto d
	}
	aJ = b6
	goto aI
az:
	m.StepsLeft = b - 1
	b9 = Fn611(m, ad)
	a = m.M
	b = m.StepsLeft
	aK = b9 + 12
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ca
	goto aA
aC:
	m.StepsLeft = b - 1
	Fn3975(m, d, G, 0, af)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ag = ae
		ah = af
		ai = F
		aj = G
		ak = 2
		goto d
	}
	goto aD
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = ce
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = n & -3145729
	goto i
v:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x == 0 {
		aW = x
		ap = J
		aq = l
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aP = base.B2i32(aO < 0)
	if aO < 0 {
		ar = x
		O = aP
		P = l
		goto R
	}
	e = x
	al = aP
	goto w
x:
	m.StepsLeft = b - 1
	Fn1886(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cs = m.G1
	if cs == aQ {
		h = e
		i = al
		j = l
		k = aQ
		goto a
	}
	goto y
z:
	cu = *(*int32)(unsafe.Add(a, uint32(e+96)))
	K = 0
	y = cu
	goto A
B:
	if y != 0 {
		ao = e
		L = K
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if cw != 0 {
		ao = e
		L = K
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aS = base.B2i32(aR < 0)
	if aR < 0 {
		as = e
		at = aS
		au = y
		goto Z
	}
	am = aS
	goto C
D:
	m.StepsLeft = b - 1
	cy = Fn1905(m, e)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = e
		i = am
		j = y
		k = 2
		goto a
	}
	an = cy
	goto E
F:
	aT = an >> 31
	aU = aT
	aV = aT & 6
	goto G
H:
	m.StepsLeft = b
	return L
I:
	m.StepsLeft = b - 1
	Fn1119(m, o)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = o
		i = p
		j = q
		k = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cG
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		h = N
		i = ap
		j = aq
		k = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Q = 0
	cL = m.G1
	if cL == 2 {
		goto aJ
	}
	aX = Q
aK:
	cS = m.G1
	if cS == 2 {
		goto aL
	}
	aY = Q
aM:
	cZ = m.G1
	if cZ == 0 {
		goto aN
	}
	a4 = Q
	R = aX
	S = Q
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
aQ:
	c7 = m.G1
	a7 = 0
	if base.B2i32(c7 == a7)|base.B2i32(aY == a7) != 0 {
		goto aR
	}
e:
	dk = m.G1
	if dk == 1 {
		h = ar
		i = O
		j = P
		k = 5
		goto a
	}
	goto T
aJ:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aX = cR
	goto aK
aS:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a9
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = R
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a9
	goto e
aL:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aY = cY
	goto aM
aN:
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+72)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2&8192 != 0 {
		goto aT
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	a3 = c0
aU:
	a4 = a3
	R = a0
	S = aZ
	goto aO
aT:
	a3 = int32(uint32(a2)>>15) & 127
	goto aU
aP:
	if a4 == 0 {
		goto aV
	}
	a5 = R + 52
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	c5 = c4 & 191
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(c5)
	a6 = S + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6 | 2
aW:
	goto aQ
aV:
	c2 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	if c2&(c3^-1) != 0 {
		goto aW
	}
	goto e
aR:
	a8 = 1
	m.StepsLeft = b - 1
	c8 = Fn4380(m, R, a8)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a8 {
		goto aS
	}
	goto e
U:
	dm = *(*int32)(unsafe.Add(a, _consts[28]))
	T = dm
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, T, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		h = T
		i = O
		j = P
		k = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	U = 0
	dr = m.G1
	if dr == 2 {
		goto aX
	}
	ba = U
aY:
	dy = m.G1
	if dy == 2 {
		goto aZ
	}
	bb = U
a0:
	dF = m.G1
	if dF == 0 {
		goto a1
	}
	bh = U
	V = ba
	W = U
a2:
	dH = m.G1
	if dH == 0 {
		goto a3
	}
a4:
	dN = m.G1
	bk = 0
	if base.B2i32(dN == bk)|base.B2i32(bb == bk) != 0 {
		goto a5
	}
f:
	d0 = m.G1
	if d0 == 1 {
		h = as
		i = at
		j = au
		k = 7
		goto a
	}
	goto ab
aX:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ba = dx
	goto aY
a6:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bm
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bm
	goto f
aZ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bb = dE
	goto a0
a1:
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+72)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf&8192 != 0 {
		goto a7
	}
	dG = *(*int32)(unsafe.Add(a, uint32(be+8)))
	bg = dG
a8:
	bh = bg
	V = bd
	W = bc
	goto a2
a7:
	bg = int32(uint32(bf)>>15) & 127
	goto a8
a3:
	if bh == 0 {
		goto a9
	}
	bi = V + 52
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dL = dK & 191
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dL)
	bj = W + 16
	dM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dM | 2
ba:
	goto a4
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(W+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if dI&(dJ^-1) != 0 {
		goto ba
	}
	goto f
a5:
	bl = 1
	m.StepsLeft = b - 1
	dO = Fn4380(m, V, bl)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bl {
		goto a6
	}
	goto f
ac:
	d2 = *(*int32)(unsafe.Add(a, _consts[28]))
	av = d2
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, av, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		h = av
		i = at
		j = au
		k = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, g, X int32
	var Y, e, ax, F, v, bk, bl, bm, bn, bo, bp, bq, h, br, w, bs int32
	var x, G, Z, y, k, z, bt, ay, aa, bu, az, A, bv, bw, bx, by int32
	var bz, B, bA, bB, bC, bD, bE, c, aA, aB, ab, ac, bF, bG, bH, bI int32
	var bJ, bK, bL, H, bM, aC, I, J, bN, aD, bO, aE, bP, bQ, d, bR int32
	var K, ad, L, N, bS, aF, aG, O, P, bT, aH, bU, bV, aI, bW, aJ int32
	var ae, bX, bY, aK, bZ, aL, aM, af, ag, b0, b1, b2, b3, aN, i, b4 int32
	var ah, ai, aj, ak, al, b5, b6, b7, b8, b9, ca, C, cb, cc, cd, ce int32
	var am, cf, l, cg, aO, ch, Q, D, R, ci, cj, aP, ck, S, cl, an int32
	var cm, ao, cn, aQ, aR, co, cp, aS, cq, aT, aU, n, o, p, cr, cs int32
	var ct, ap, aq, ar, cu, cv, T, cw, cx, cy, as, at, au, av, cz, U int32
	var cA, cB, cC, cD, cE, cF, cG, aV, cH, cI, cJ, cK, cL, cM, cN, aW int32
	var cO, aX, aY, aZ, a0, cP, a1, a2, V, W, cQ, cR, cS, a3, cT, cU int32
	var a4, cV, cW, a5, a6, cX, cY, cZ, c0, c1, c2, c3, a7, c4, c5, c6 int32
	var c7, c8, c9, da, db, aw, dc, dd, de, q, r, s, t, u, df, dg int32
	var dh, di, dj, dk, j, dl, dm, dn int32
	_ = cX
	E = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	g = l0
	X = l1
	Y = l2
	e = l3
	ax = E
	F = E
	v = E
j:
	bk = m.G1
	if bk == 2 {
		goto k
	}
	h = E
l:
	br = m.G1
	if br != 0 {
		goto m
	}
	w = base.B2i32(e == 0)
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	y = w
	k = F
	z = v
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	aa = y
r:
	bu = m.G1
	az = 0
	if base.B2i32(bu == az)|base.B2i32(h == az) != 0 {
		goto s
	}
t:
	am = aa
f:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	Q = am
	D = k
	R = z
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	S = Q
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	n = S
	o = D
	p = R
c:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	ap = n
	aq = o
	ar = p
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	T = g
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	as = T
	at = ap
	au = aq
	av = ar
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	aw = as
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bd
	X = bj
	Y = be
	e = bf
	ax = bg
	F = bh
	v = bi
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = u
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	m.StepsLeft = b
	return 0
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	h = bq
	goto l
m:
	w = ax
	goto n
o:
	if w != 0 {
		n = w
		o = F
		p = v
		goto c
	}
	if e&3 != 0 {
		n = w
		o = F
		p = v
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	G = x & 31
	if G == 27 {
		n = x
		o = G
		p = v
		goto c
	}
	Z = x & 2048
	if Z != 0 {
		n = x
		o = G
		p = Z
		goto c
	}
	y = x
	k = base.B2i32(G != 5)
	z = Z
	goto p
q:
	if k != 0 {
		am = y
		goto f
	}
	ay = base.B2i32(y&49152 == 0)
	if y&49152 == 0 {
		am = ay
		goto f
	}
	aa = ay
	goto r
s:
	A = 0
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	c = e
	aA = A
	aB = A
	ab = A
	ac = A
R:
	bF = m.G1
	if bF == 2 {
		goto S
	}
	H = A
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	I = aA
	J = aB
V:
	bN = m.G1
	if J != 0 {
		goto W
	}
	aD = 1
X:
	if aD == 0 {
		i = I
		goto b
	}
	bO = m.G1
	aE = 0
	if base.B2i32(bO == aE)|base.B2i32(H == aE) != 0 {
		goto Y
	}
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	K = I
	ad = J
	L = ab
	N = ac
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	O = K
	P = ad
ad:
	bT = m.G1
	if P != 0 {
		goto ae
	}
	aH = 1
af:
	if aH != 0 {
		goto ag
	}
	ae = O
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	aL = ae
	aM = P
aj:
	af = aL
	ag = aM
ak:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(H == 2) != 0 {
		goto al
	}
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	aN = af
ao:
	i = aN
b:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
g:
	ce = m.G1
	if ce == 1 {
		q = g
		r = aa
		s = k
		t = z
		u = 0
		goto a
	}
	goto t
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bA
	aA = bE
	aB = bB
	ab = bD
	ac = bC
	goto R
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = al
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	goto g
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	H = bL
	goto T
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aC
	J = base.B2i32(aC&1074321408 == 0)
	goto V
W:
	aD = bN
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ah = I
		ai = J
		aj = ab
		ak = ac
		al = 0
		goto d
	}
	goto Z
aa:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&8192 == 0 {
		i = d
		goto b
	}
	if d&1073745920 == 0 {
		i = d
		goto b
	}
	if c == 0 {
		i = d
		goto b
	}
	if c&3 != 0 {
		i = d
		goto b
	}
	if d&31 == 27 {
		i = d
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = d
	ad = 1
	L = base.B2i32(uint32(d&532676608) < 12582912)
	N = bR
	goto ab
ac:
	if L != 0 {
		af = K
		ag = ad
		goto ak
	}
	aF = 127
	aG = int32(uint32(K)>>22) & aF
	O = aG
	P = base.B2i32(aG != aF)
	goto ad
ae:
	aH = bT
	goto af
ag:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(H == 1) != 0 {
		goto aq
	}
	aJ = O
ar:
	ae = aJ
	goto ah
aq:
	m.StepsLeft = b - 1
	bV = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		ah = O
		ai = P
		aj = L
		ak = N
		al = aI
		goto d
	}
	aJ = bV
	goto ar
ai:
	m.StepsLeft = b - 1
	bY = Fn611(m, ae)
	a = m.M
	b = m.StepsLeft
	aK = bY + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = bZ
	goto aj
al:
	m.StepsLeft = b - 1
	Fn3975(m, c, N, 0, ag)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ah = af
		ai = ag
		aj = L
		ak = N
		al = 2
		goto d
	}
	goto am
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = b3
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = i & -3145729
	goto g
u:
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l == 0 {
		ap = l
		aq = k
		ar = z
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cg < 0 {
		as = g
		at = l
		au = k
		av = z
		goto I
	}
	aO = l + 20
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = l
	D = ch
	R = aO
	goto v
w:
	m.StepsLeft = b - 1
	cj = Fn1911(m, g, X, Y, Q)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ck = m.G1
	if ck == aP {
		q = g
		r = Q
		s = D
		t = R
		u = aP
		goto a
	}
	S = cj
	goto x
y:
	if S == 2 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if D == an {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, _consts[40]))
	ao = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if cn == e {
		goto as
	}
	aT = ao
	aU = an
at:
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = aU
h:
	m.StepsLeft = b
	return S
as:
	aQ = 12
	aR = ao + aQ
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = co + (an - D)
	cp = *(*int32)(unsafe.Add(a, _consts[40]))
	aS = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS+aQ)))
	aT = aS
	aU = cq
	goto at
z:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		q = g
		r = n
		s = o
		t = p
		u = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	T = cv
	goto E
F:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		q = T
		r = ap
		s = aq
		t = ar
		u = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	U = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	aV = U
av:
	cH = m.G1
	if cH == 2 {
		goto aw
	}
	aW = U
ax:
	cO = m.G1
	if cO == 0 {
		goto ay
	}
	a2 = U
	V = aV
	W = U
az:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
aB:
	cW = m.G1
	a5 = 0
	if base.B2i32(cW == a5)|base.B2i32(aW == a5) != 0 {
		goto aC
	}
e:
	c9 = m.G1
	if c9 == 1 {
		q = as
		r = at
		s = au
		t = av
		u = 4
		goto a
	}
	goto K
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aV = cG
	goto av
aD:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + a7
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = V
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + a7
	goto e
aw:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aW = cN
	goto ax
ay:
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+72)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0&8192 != 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	a1 = cP
aF:
	a2 = a1
	V = aY
	W = aX
	goto az
aE:
	a1 = int32(uint32(a0)>>15) & 127
	goto aF
aA:
	if a2 == 0 {
		goto aG
	}
	a3 = V + 52
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cU = cT & 191
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cU)
	a4 = W + 16
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cV | 2
aH:
	goto aB
aG:
	cR = *(*int32)(unsafe.Add(a, uint32(W+16)))
	cS = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if cR&(cS^-1) != 0 {
		goto aH
	}
	goto e
aC:
	a6 = 1
	m.StepsLeft = b - 1
	cX = Fn4380(m, V, a6)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a6 {
		goto aD
	}
	goto e
L:
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	aw = db
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, aw, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		q = aw
		r = at
		s = au
		t = av
		u = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1933(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, U, V, W, X, v, Y, Z, aa, c, j, E, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, l, aj, ak, n, al, F, am, an, k, ao int32
	var w, ap, o, aq, ar, G, as, e, at, f, H, p, q, I, J, K int32
	var L, au, N, x, av, aw, r, ax, ay, az, O, y, aA, aB, s, aC int32
	var aD, aE, P, z, aF, aG, t, aH, aI, aJ, Q, A, aK, aL, u, aM int32
	var aN, aO, R, S, aP, aQ, B, aR, aS, aT, g, h, i, aU, aV, aW int32
	var aX, aY, aZ, C, a0, a1, a2 int32
	D = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	j = l1
	E = D
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = D
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	l = base.B2i32(c == 2)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	n = l
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(d == F) != 0 {
		goto l
	}
	k = n
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = k
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	e = o
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	J = c
s:
	K = J
	L = e
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	N = K
	x = L
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	r = N
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	O = r
	y = x
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	s = O
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	P = s
	z = y
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	t = P
J:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	aJ = m.G1
	if aJ == 0 {
		goto M
	}
	Q = t
	A = z
N:
	aK = m.G1
	if aK == 0 {
		goto O
	}
	u = Q
P:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	aO = m.G1
	if aO == 0 {
		goto S
	}
	R = u
	S = A
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	B = R
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	aT = m.G1
	if aT == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	j = aa
	E = Z
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto g
h:
	l = E
	goto i
j:
	if l != 0 {
		K = c
		L = l
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	n = ak
	goto k
l:
	m.StepsLeft = b - 1
	am = Fn1647(m, c, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = n
		i = 0
		goto a
	}
	k = am
	goto m
n:
	if k == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w&4096 != 0 {
		N = c
		x = k
		goto v
	}
	if w&4 != 0 {
		O = c
		y = k
		goto B
	}
	if k&-3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w | 4096
b:
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	o = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn1647(m, c, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		g = c
		h = o
		i = G
		goto a
	}
	e = ar
	goto q
r:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 2 {
		p = f
		goto c
	}
	if f&4 != 0 {
		P = f
		z = e
		goto H
	}
	if f&4096 != 0 {
		Q = f
		A = e
		goto N
	}
	if e&-3 == 0 {
		p = f
		goto c
	}
	H = f | 4
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	p = H
c:
	q = 4100
	I = base.B2i32(p&q == q)
	if p&q == q {
		R = I
		S = e
		goto T
	}
	J = I
	goto s
u:
	m.StepsLeft = b
	return
w:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn1016(m, r, 16852010, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		g = r
		h = x
		i = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn1016(m, s, 16860189, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = s
		h = y
		i = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	t = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, t, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = t
		h = z
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	u = aL
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16860189, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = u
		h = A
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	B = aQ
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16860189, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = B
		h = S
		i = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bB, bC, bD, bE, bF, l, bG, bH, bI, bJ, bK, bL, e, aH, i int32
	var aI, g, r, bM, bN, bO, bP, bQ, bR, bS, n, bT, bU, aJ, o, E int32
	var bV, bW, aK, bX, s, j, bY, aL, bZ, aM, b0, b1, t, b2, F, b3 int32
	var G, aN, b4, b5, b6, b7, H, I, J, b8, ai, b9, ca, cb, cc, cd int32
	var K, ce, cf, cg, ch, L, N, O, aO, ci, P, cj, ck, cl, cm, cn int32
	var co, cp, aj, cq, aP, cr, cs, u, ct, cu, Q, aQ, cv, cw, aR, cx int32
	var R, cy, aS, cz, cA, cB, cC, aT, aU, cD, aV, aW, aX, cE, cF, cG int32
	var cH, cI, cJ, S, cK, cL, cM, ak, aY, cN, aZ, cO, al, am, v, cP int32
	var cQ, a0, a1, h, T, a2, a3, cR, U, cS, cT, cU, cV, cW, V, cX int32
	var cY, cZ, c0, d, a4, an, ao, c1, c2, c3, c4, c5, c6, c7, W, c8 int32
	var c9, X, da, a5, ap, db, a6, a7, dc, dd, a8, a9, ba, bb, bc, bd int32
	var Y, Z, aa, de, be, df, bf, dg, dh, di, bg, bh, bi, bj, aq, ar int32
	var as, dj, bk, dk, dl, dm, dn, at, au, av, aw, do, dp, dq, dr, ds int32
	var dt, ab, du, dv, dw, dx, dy, bl, bm, w, bn, ax, bo, bp, ay, bq int32
	var dz, az, aA, aB, dA, br, dB, dC, dD, dE, dF, bs, dG, dH, p, bt int32
	var dI, dJ, dK, dL, dM, dN, dO, ac, dP, ad, dQ, dR, dS, x, dT, bu int32
	var dU, dV, y, dW, aC, aD, dX, bv, dY, dZ, bw, bx, d0, d1, d2, aE int32
	var aF, aG, d3, d4, d5, d6, d7, d8, by, d9, ea, eb, bz, ec, c, ed int32
	var ae, af, ag, ah, ee, ef, eg, z, A, B, C, D, eh, ei, ej, ek int32
	var el, em, q, en, eo, ep int32
	var f, bA int64
	k = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = l0
	aH = k
	i = k
	aI = k
	g = k
	r = k
l:
	bM = m.G1
	if bM == 2 {
		goto m
	}
	n = k
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	o = aH
	E = aI
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	s = o
	j = r
r:
	bY = m.G1
	if s != 0 {
		goto s
	}
	aL = 1
t:
	if aL != 0 {
		goto u
	}
	az = s
	aA = i
	aB = g
v:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	c = az
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	ae = c
	af = aA
	ag = aB
	ah = j
b:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(n == 4) != 0 {
		goto z
	}
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 24
	bF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bG
	aH = bL
	i = bH
	aI = bI
	g = bJ
	r = bK
	goto l
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = D
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = C
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return 0
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	n = bS
	goto n
o:
	bU = m.G0
	aJ = bU - 16
	m.G0 = aJ
	o = base.B2i32(e == 0)
	E = aJ
	goto p
q:
	if o != 0 {
		ae = o
		af = i
		ag = g
		ah = r
		goto b
	}
	if e&3 != 0 {
		ae = o
		af = i
		ag = g
		ah = r
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW&31 != 11 {
		ae = o
		af = i
		ag = g
		ah = r
		goto b
	}
	aK = e + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	s = base.B2i32(bX == 0)
	j = aK
	goto r
s:
	aL = bY
	goto t
u:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(n == aM) != 0 {
		goto C
	}
	t = s
D:
	b2 = m.G1
	if b2 != 0 {
		goto E
	}
	F = base.B2i32(t == 0)
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	H = t
	I = F
	J = g
H:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	aZ = I
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
L:
	al = H
	am = aZ
	v = J
g:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto M
	}
	a0 = e + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	T = a0
	a2 = base.B2i32(a1 == 0)
N:
	if a2 != 0 {
		goto O
	}
	a3 = 1
P:
	if a3 != 0 {
		goto Q
	}
R:
	dz = m.G1
	if dz == 0 {
		goto S
	}
T:
	az = h
	aA = T
	aB = v
	goto v
C:
	m.StepsLeft = b - 1
	b0 = Fn1924(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		z = s
		A = i
		B = g
		C = j
		D = 0
		goto a
	}
	t = b0
	goto D
E:
	F = i
	goto F
G:
	if F != 0 {
		al = t
		am = F
		v = g
		goto g
	}
	G = t + 16
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	b4 = base.B2i32(aN == 0)
	if aN == 0 {
		al = G
		am = b4
		v = g
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	*(*int32)(unsafe.Add(a, uint32(b6+36))) = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = G
	I = b7
	J = E + 12
	goto H
I:
	ai = 0
	b9 = m.G1
	if b9 == 2 {
		goto U
	}
	L = I
	N = J
	O = ai
	aO = ai
V:
	ci = m.G1
	if ci != 0 {
		goto W
	}
	P = 0
X:
	cj = m.G1
	if cj == 2 {
		goto Y
	}
	aj = ai
Z:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aj == aP) != 0 {
		goto aa
	}
	u = O
ab:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto ac
	}
	Q = base.B2i32(u == 2)
ad:
	if Q != 0 {
		goto ae
	}
	aQ = 1
af:
	if aQ != 0 {
		goto ag
	}
	aU = P
ah:
	cD = m.G1
	if cD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = 1
	cN = m.G1
	if cN == aY {
		z = H
		A = I
		B = J
		C = j
		D = aY
		goto a
	}
	aZ = ak
	goto J
U:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	cf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = ce
	N = ch
	O = cf
	aO = cg
	goto V
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aX
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = P
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	ak = 0
	goto c
W:
	P = aO
	goto X
Y:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aj = cp
	goto Z
aa:
	m.StepsLeft = b - 1
	cr = Fn3041(m, L, O)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aV = L
		aW = O
		aX = 0
		goto h
	}
	u = cr
	goto ab
ac:
	Q = L
	goto ad
ae:
	aQ = ct
	goto af
ag:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(aj == 1) != 0 {
		goto aj
	}
	R = Q
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	aT = P
am:
	aU = aT
	goto ah
aj:
	m.StepsLeft = b - 1
	cw = Fn1043(m, u, 17120428)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cx = m.G1
	if cx == aR {
		aV = Q
		aW = u
		aX = aR
		goto h
	}
	R = cw
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if N != 0 {
		goto an
	}
ao:
	if aS == -1 {
		goto ap
	}
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	*(*int32)(unsafe.Add(a, uint32(cC+36))) = u
	aT = aS
	goto am
an:
	cz = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	goto ao
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(R+8)))
	*(*int32)(unsafe.Add(a, _consts[30])) = cA
	ak = -1
	goto c
ai:
	ak = aU
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto L
M:
	h = al
	T = am
	a2 = v
	goto N
O:
	a3 = cP
	goto P
Q:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 2) != 0 {
		goto aq
	}
ar:
	dy = m.G1
	if dy == 0 {
		goto as
	}
at:
	goto R
aq:
	U = 0
	cS = m.G1
	if cS == 2 {
		goto au
	}
	d = h
	a4 = U
	an = U
	ao = U
av:
	c1 = m.G1
	if c1 == 2 {
		goto aw
	}
	W = U
ax:
	c8 = m.G1
	if c8 == 0 {
		goto ay
	}
	X = a4
az:
	da = m.G1
	if X != 0 {
		goto aA
	}
	a5 = 1
aB:
	ap = 0
	db = m.G1
	if base.B2i32(db == ap)|base.B2i32(W == ap) != 0 {
		goto aC
	}
	a6 = ap
aD:
	if a6 != 0 {
		goto aE
	}
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	Y = X
	Z = an
	aa = ao
aH:
	de = m.G1
	be = 0
	if Z&base.B2i32(de == be) == be {
		goto aI
	}
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	aq = Y
	ar = Z
	as = aa
aL:
	dj = m.G1
	bk = 0
	if ar&base.B2i32(dj == bk) == bk {
		goto aM
	}
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
i:
	dx = m.G1
	if dx == 1 {
		z = h
		A = T
		B = v
		C = j
		D = 2
		goto a
	}
	goto ar
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	cY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d = cX
	a4 = cY
	an = c0
	ao = cZ
	goto av
d:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aw
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = au
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto i
aw:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	W = c7
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = base.B2i32(c9 < 0)
	goto az
aA:
	a5 = da
	goto aB
aC:
	a6 = a5
	goto aD
aE:
	a7 = 1
	m.StepsLeft = b - 1
	Fn1922(m, d, a7)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == a7 {
		at = X
		au = an
		av = ao
		aw = 0
		goto d
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(d+124))) = 2
	a8 = d + 48
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != 0 {
		goto aP
	}
aQ:
	ba = d + 32
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		goto aR
	}
aS:
	bc = d + 84
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Y = bc
	Z = base.B2i32(bd == 0)
	aa = bd
	goto aH
aP:
	m.StepsLeft = b - 1
	Fn1451(m, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1451(m, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	goto aS
aI:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(W == 1) != 0 {
		goto aT
	}
aU:
	dh = m.G1
	if dh == 0 {
		goto aV
	}
aW:
	goto aJ
aT:
	m.StepsLeft = b - 1
	Fn4682(m, aa)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dg = m.G1
	if dg == bf {
		at = Y
		au = Z
		av = aa
		aw = bf
		goto d
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto aW
aK:
	bg = d + 88
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		goto aX
	}
aY:
	bi = d + 104
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aq = bi
	ar = base.B2i32(bj == 0)
	as = bj
	goto aL
aX:
	m.StepsLeft = b - 1
	Fn1451(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	goto aY
aM:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(W == 2) != 0 {
		goto aZ
	}
a0:
	dm = m.G1
	if dm == 0 {
		goto a1
	}
a2:
	goto aN
aZ:
	m.StepsLeft = b - 1
	Fn4682(m, as)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		at = aq
		au = ar
		av = as
		aw = 2
		goto d
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto a2
aO:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = 0
	goto i
as:
	if h == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if bl != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn6053(m, h)
	a = m.M
	b = m.StepsLeft
e:
	goto at
a3:
	bm = *(*int32)(unsafe.Add(a, uint32(bl+552)))
	m.StepsLeft = b - 1
	w = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, h)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto e
	}
	bn = bm + 4
	ax = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(ax) < uint32(w) {
		goto a4
	}
	bo = w
a5:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ax - bo
	bp = bm + 632
	ay = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(ay) < uint32(w) {
		goto a6
	}
	bq = w
a7:
	*(*int32)(unsafe.Add(a, uint32(bp))) = ay - bq
	goto e
a4:
	bo = ax
	goto a5
a6:
	bq = ay
	goto a7
S:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto T
w:
	br = 0
	dB = m.G1
	if dB == 2 {
		goto a8
	}
	p = 132
	bt = br
a9:
	dI = m.G1
	if dI == 2 {
		goto ba
	}
	ac = br
bb:
	dP = m.G1
	if dP != 0 {
		goto bc
	}
	ad = base.B2i32(p < 0)
bd:
	dQ = m.G1
	if dQ == 0 {
		goto be
	}
	x = ad
bf:
	dT = m.G1
	bu = 0
	if base.B2i32(dT == bu)|base.B2i32(ac == bu) != 0 {
		goto bg
	}
	y = p
bh:
	dW = m.G1
	if dW == 0 {
		goto bi
	}
	aC = y
	aD = x
bj:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ac == 1) != 0 {
		goto bk
	}
bl:
	dZ = m.G1
	if dZ == 0 {
		goto bm
	}
	bw = aC
	bx = aD
bn:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ac == 2) != 0 {
		goto bo
	}
bp:
	d2 = m.G1
	if d2 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ec = m.G1
	if ec == 1 {
		z = az
		A = aA
		B = aB
		C = j
		D = 3
		goto a
	}
	c = bz
	goto x
a8:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	dH = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	p = dG
	bt = dH
	goto a9
f:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aG
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aE
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aF
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bz = 0
	goto j
ba:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ac = dO
	goto bb
bc:
	ad = bt
	goto bd
be:
	if ad != 0 {
		aC = p
		aD = ad
		goto bj
	}
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+552)))
	x = dS
	goto bf
bg:
	m.StepsLeft = b - 1
	dU = Fn1430(m, x, p)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aE = p
		aF = x
		aG = 0
		goto f
	}
	y = dU
	goto bh
bi:
	if y == 0 {
		bw = y
		bx = x
		goto bn
	}
	bz = y
	goto j
bk:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dY = m.G1
	if dY == bv {
		aE = aC
		aF = aD
		aG = bv
		goto f
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aE = bw
		aF = bx
		aG = 2
		goto f
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
	bA = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.G0 = E + 16
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn1019(m, e, 11)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		z = ae
		A = af
		B = ag
		C = ah
		D = 4
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aL, aM, aN, aO, aP, j, aQ, aR, aS, aT, g, ad, ae, K, aU int32
	var aV, aW, aX, aY, aZ, a0, k, a1, a2, L, af, ag, d, z, a3, N int32
	var a4, o, A, a5, O, ah, a6, a7, B, f, e, a8, ai, aj, ak, P int32
	var a9, al, ba, Q, bb, C, bc, am, an, ao, R, bd, ap, be, D, bf int32
	var bg, bh, bi, aq, bj, E, ar, bk, bl, S, bm, bn, bo, bp, bq, T int32
	var br, bs, as, at, bt, bu, bv, bw, bx, by, bz, U, bA, au, bB, bC int32
	var F, V, bD, av, bE, bF, c, bG, bH, bI, aw, bJ, bK, ax, ay, az int32
	var bL, aA, bM, aB, aC, bN, bO, bP, bQ, bR, bS, W, bT, bU, bV, X int32
	var bW, aD, Y, bX, G, Z, aa, bY, aE, bZ, b0, p, q, r, s, b1 int32
	var b2, b3, b4, b5, b6, l, b7, b8, b9 int32
	var aF, ca, cb, H, I, aG, t, J, cc, aH, h, cd, aI, u, aJ, v int64
	var ce, i, aK, n, ab, ac, w, x int64
	y = 0
	aF = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	g = l0
	ad = y
	ae = y
	K = y
	H = aF
	I = aF
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	k = y
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	ag = l2
	d = ad
	z = ae
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	B = g
	f = z
	e = K
	t = H
	J = I
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	P = B
p:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(k == al) != 0 {
		goto q
	}
	aH = J
r:
	Q = P
	h = aH
c:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	C = Q
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	R = C
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	aI = t
x:
	D = R
	u = aI
d:
	bf = m.G1
	if bf == 0 {
		goto y
	}
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aq = D
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	E = aq
	v = u
D:
	ar = 1
	bk = m.G1
	if bk|E == 0 {
		Y = base.I32_wrap_i64(v)<<(uint(ar)%32) | ar
		goto E
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aD = E
G:
	Y = aD
E:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	G = Y
	Z = f
	aa = e
	ab = v
	ac = h
e:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = *(*int64)(unsafe.Add(a, uint32(j)+24))
	cb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	g = aQ
	ad = aR
	ae = aS
	K = aT
	H = cb
	I = ca
	goto h
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = s
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	k = a0
	goto j
k:
	a2 = m.G0
	L = a2 - 352
	m.G0 = L
	base.MemoryFill(m, L+8, int32(0), int32(344))
	af = 2
	ag = base.B2i32(g < af)
	d = L
	z = af
	goto l
m:
	if ag != 0 {
		G = g
		Z = z
		aa = K
		ab = H
		ac = I
		goto e
	}
	N = 2
	if g != N {
		goto L
	}
	o = N
	A = z
M:
	if uint32(g) <= uint32(o) {
		O = N
		ah = o
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	O = a5
	ah = o + 1
N:
	if ah != g {
		G = g
		Z = A
		aa = O
		ab = H
		ac = I
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	aG = -1
	B = base.B2i32(A == 2)
	f = A
	e = O
	t = aG
	J = aG
	goto n
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o = 3
	A = a4
	goto M
o:
	if B != 0 {
		Q = B
		h = J
		goto c
	}
	ai = 0
	aj = base.B2i32(f&1 == ai)
	if aj != ai {
		P = aj
		goto p
	}
	ak = f >> 1
	Q = ak
	h = base.I64_extend_i32_s(ak)
	goto c
q:
	m.StepsLeft = b - 1
	cc = Fn2681(m, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = P
		q = f
		r = e
		w = t
		x = J
		s = 0
		goto a
	}
	aH = cc
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	C = base.B2i32(e == 2)
	goto t
u:
	if C != 0 {
		D = C
		u = t
		goto d
	}
	am = 0
	an = base.B2i32(e&1 == am)
	if an != am {
		R = an
		goto v
	}
	ao = e >> 1
	D = ao
	u = base.I64_extend_i32_s(ao)
	goto d
w:
	m.StepsLeft = b - 1
	cd = Fn2681(m, e)
	a = m.M
	b = m.StepsLeft
	ap = 1
	be = m.G1
	if be == ap {
		p = R
		q = f
		r = e
		w = t
		x = h
		s = ap
		goto a
	}
	aI = cd
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn1161(m, 1389, d, 1390, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = D
		q = f
		r = e
		w = u
		x = h
		s = 2
		goto a
	}
	aq = bh
	goto B
C:
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	E = base.B2i32(2147483647 < uint64(aJ+1073741824))
	v = aJ
	goto D
F:
	S = 0
	bm = m.G1
	if bm == 2 {
		goto O
	}
	i = v
	as = S
	at = S
P:
	bt = m.G1
	if bt == 2 {
		goto Q
	}
	U = S
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	F = as
	V = at
T:
	bD = m.G1
	av = 0
	if base.B2i32(bD == av)|base.B2i32(U == av) != 0 {
		goto U
	}
	c = F
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(U == 1) != 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = m.G1
	if bW == 1 {
		p = E
		q = f
		r = e
		w = v
		x = h
		s = 3
		goto a
	}
	aD = X
	goto G
O:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bq)))
	ce = *(*int64)(unsafe.Add(a, uint32(T)))
	br = *(*int32)(unsafe.Add(a, uint32(T)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	i = ce
	as = bs
	at = br
	goto P
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	X = 0
	goto b
Q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	U = bz
	goto R
S:
	if !(uint64(i+1073741824) <= 2147483647) {
		bB = *(*int32)(unsafe.Add(a, _consts[33]))
		bC = *(*int32)(unsafe.Add(a, _consts[7]))
		F = bC
		V = bB
		goto T
	}
	au = 1
	X = base.I32_wrap_i64(i)<<(uint(au)%32) | au
	goto b
U:
	m.StepsLeft = b - 1
	bE = Fn1440(m, F, V, 10, 20)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aB = F
		aC = 0
		goto f
	}
	c = bE
	goto V
W:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bH&-253953 | 90112
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bJ = m.G1
	if bJ == aw {
		aB = c
		aC = aw
		goto f
	}
	goto Z
aa:
	aK = i >> 63
	n = aK ^ i - aK
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&16384 != 0 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = n
	if 4294967296 <= uint64(n) {
		goto ac
	}
	aA = base.B2i32(base.I32_wrap_i64(n) != 0)
ad:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aA
ae:
	if i < 0 {
		goto af
	}
ag:
	X = c
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = n
	if base.I32_wrap_i64(n) != 0 {
		goto ah
	}
	ay = 0
ai:
	if 4294967296 <= uint64(n) {
		goto aj
	}
	az = ay
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax&-229377 | az
	goto ae
ah:
	ay = 32768
	goto ai
aj:
	az = 65536
	goto ak
ac:
	aA = 2
	goto ad
af:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bM & -8193
	goto ag
H:
	m.G0 = d + 352
	m.StepsLeft = b
	return Y
I:
	aE = 4
	m.StepsLeft = b - 1
	Fn4903(m, G, 2, aE)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		p = G
		q = Z
		r = aa
		w = ab
		x = ac
		s = aE
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2019(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bu, bv, bw, bx, by, av, bz, bA, c, aw, bB, bC, bD, bE, bF int32
	var bG, bH, f, bI, p, bJ, q, ax, r, ay, bK, az, U, bL, aA, s int32
	var bM, bN, bO, bP, bQ, t, bR, bS, bT, bU, bV, d, aB, aC, V, W int32
	var bW, bX, bY, bZ, b0, b1, b2, x, b3, aD, y, z, b4, aE, b5, aF int32
	var b6, b7, g, b8, A, X, B, C, b9, aG, aH, D, E, ca, aI, cb int32
	var cc, aJ, cd, aK, Y, ce, cf, aL, cg, aM, aN, Z, aa, ch, ci, cj int32
	var ck, aO, k, cl, ab, ac, ad, ae, af, cm, cn, co, cp, cq, cr, u int32
	var cs, ct, cu, cv, F, cw, v, aP, aQ, e, ag, cx, aR, cy, cz, cA int32
	var G, cB, ah, ai, cC, aj, cD, cE, cF, cG, cH, aS, cI, cJ, aT, aU int32
	var cK, cL, cM, cN, cO, cP, cQ, aV, cR, cS, H, cT, ak, aW, cU, cV int32
	var al, am, w, cW, aX, cX, cY, an, cZ, aY, c0, c1, aZ, I, c2, c3 int32
	var c4, c5, c6, c7, c8, a0, c9, da, db, ao, dc, a1, n, dd, de, df int32
	var dg, dh, di, ap, dj, l, o, dk, dl, dm, a2, aq, dn, do, J, dp int32
	var dq, dr, ar, K, ds, L, dt, du, dv, dw, dx, dy, dz, a3, dA, dB int32
	var dC, dD, dE, dF, dG, a4, dH, a5, a6, a7, a8, dI, a9, ba, N, O int32
	var dJ, dK, dL, bb, dM, dN, bc, dO, dP, bd, be, dQ, dR, dS, dT, dU int32
	var dV, dW, bf, dX, dY, dZ, d0, d1, d2, d3, d4, P, d5, d6, d7, as int32
	var at, d8, Q, d9, ea, eb, ec, ed, ee, ef, bg, eg, eh, ei, ej, ek int32
	var el, em, bh, en, bi, bj, bk, bl, eo, bm, bn, R, S, ep, eq, er int32
	var bo, es, et, bp, eu, ev, bq, br, ew, ex, ey, ez, eA, eB, eC, bs int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, au, eL, eM, eN, h, i, j, eO int32
	var eP, eQ, eR, eS, eT, bt, eU, eV, eW int32
	_, _ = dQ, ew
	T = 0
	bu = m.G1
	if bu == 2 {
		goto l
	}
	c = l0
	aw = T
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	f = T
o:
	bI = m.G1
	if bI != 0 {
		goto p
	}
	p = base.B2i32(c == 0)
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	r = p
	ay = T
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	U = r
u:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(f == aA) != 0 {
		goto v
	}
w:
	F = U
i:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	e = c
	ag = F
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	G = ag
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	ai = G
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	a1 = ai
G:
	n = a1
j:
	dd = m.G1
	if dd == 0 {
		goto H
	}
I:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ap = e
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	l = ap
	o = n
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	a2 = l
	aq = o
P:
	dn = m.G1
	if dn == 0 {
		goto Q
	}
	J = a2
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	ar = J
	K = aq
V:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
	P = ar
Z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	as = P
	at = K
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	eJ = m.G1
	if eJ == 0 {
		goto ag
	}
	au = as
ah:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 9) != 0 {
		goto ai
	}
aj:
	eN = m.G1
	if eN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+4))
	c = bz
	aw = bA
	goto m
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = j
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = h
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = i
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	f = bH
	goto o
p:
	p = aw
	goto q
r:
	if p != 0 {
		l = c
		o = p
		goto c
	}
	if c&3 != 0 {
		l = c
		o = p
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = q & 31
	if ax == 27 {
		l = c
		o = q
		goto c
	}
	if q&2048 != 0 {
		l = c
		o = q
		goto c
	}
	r = q
	ay = base.B2i32(ax != 5)
	goto s
t:
	if ay != 0 {
		F = r
		goto i
	}
	az = base.B2i32(r&49152 == 0)
	if r&49152 == 0 {
		F = az
		goto i
	}
	U = az
	goto u
v:
	s = 0
	bM = m.G1
	if bM == 2 {
		goto al
	}
	d = c
	aB = s
	aC = s
	V = s
	W = s
am:
	bW = m.G1
	if bW == 2 {
		goto an
	}
	x = s
ao:
	b3 = m.G1
	if b3 == 0 {
		goto ap
	}
	y = aB
	z = aC
aq:
	b4 = m.G1
	if z != 0 {
		goto ar
	}
	aE = 1
as:
	if aE == 0 {
		k = y
		goto b
	}
	b5 = m.G1
	aF = 0
	if base.B2i32(b5 == aF)|base.B2i32(x == aF) != 0 {
		goto at
	}
au:
	b7 = m.G1
	if b7 == 0 {
		goto av
	}
	A = y
	X = z
	B = V
	C = W
aw:
	b9 = m.G1
	if b9 == 0 {
		goto ax
	}
	D = A
	E = X
ay:
	ca = m.G1
	if E != 0 {
		goto az
	}
	aI = 1
aA:
	if aI != 0 {
		goto aB
	}
	Y = D
aC:
	ce = m.G1
	if ce == 0 {
		goto aD
	}
	aM = Y
	aN = E
aE:
	Z = aM
	aa = aN
aF:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 2) != 0 {
		goto aG
	}
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	aO = Z
aJ:
	k = aO
b:
	cl = m.G1
	if cl == 0 {
		goto aK
	}
k:
	cv = m.G1
	if cv == 1 {
		h = c
		i = U
		j = 0
		goto a
	}
	goto w
al:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bR
	aB = bV
	aC = bS
	V = bU
	W = bT
	goto am
d:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = af
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ad
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto k
an:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	x = b2
	goto ao
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aD
	z = base.B2i32(aD&1074321408 == 0)
	goto aq
ar:
	aE = b4
	goto as
at:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ab = y
		ac = z
		ad = V
		ae = W
		af = 0
		goto d
	}
	goto au
av:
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
	b8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = g
	X = 1
	B = base.B2i32(uint32(g&532676608) < 12582912)
	C = b8
	goto aw
ax:
	if B != 0 {
		Z = A
		aa = X
		goto aF
	}
	aG = 127
	aH = int32(uint32(A)>>22) & aG
	D = aH
	E = base.B2i32(aH != aG)
	goto ay
az:
	aI = ca
	goto aA
aB:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 1) != 0 {
		goto aL
	}
	aK = D
aM:
	Y = aK
	goto aC
aL:
	m.StepsLeft = b - 1
	cc = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cd = m.G1
	if cd == aJ {
		ab = D
		ac = E
		ad = B
		ae = C
		af = aJ
		goto d
	}
	aK = cc
	goto aM
aD:
	m.StepsLeft = b - 1
	cf = Fn611(m, Y)
	a = m.M
	b = m.StepsLeft
	aL = cf + 12
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = aL
	aN = cg
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn3975(m, d, C, 0, aa)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		ab = Z
		ac = aa
		ad = B
		ae = C
		af = 2
		goto d
	}
	goto aH
aI:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = ck
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = k & -3145729
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v == 0 {
		a2 = v
		aq = F
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aQ = base.B2i32(aP < 0)
	if aP < 0 {
		ar = v
		K = aQ
		goto V
	}
	e = v
	ag = aQ
	goto y
z:
	m.StepsLeft = b - 1
	Fn1886(m, e)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cy = m.G1
	if cy == aR {
		h = e
		i = ag
		j = aR
		goto a
	}
	goto A
B:
	cA = *(*int32)(unsafe.Add(a, uint32(e+72)))
	G = cA
	goto C
D:
	if G != 0 {
		n = G
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if ah != 0 {
		n = ah
		goto j
	}
	ai = ah
	goto E
F:
	aj = 0
	cD = m.G1
	if cD == 2 {
		goto aN
	}
	aT = aj
	aU = aj
aO:
	cK = m.G1
	if cK == 2 {
		goto aP
	}
	aV = aj
aQ:
	cR = m.G1
	if cR == 0 {
		goto aR
	}
	H = aU
aS:
	cT = m.G1
	if cT == 0 {
		goto aT
	}
	am = aT
	w = H
aU:
	cW = m.G1
	aX = 0
	if base.B2i32(cW == aX)|base.B2i32(aV == aX) != 0 {
		goto aV
	}
	an = am
aW:
	cZ = m.G1
	if cZ == 0 {
		goto aX
	}
	aZ = w
aY:
	I = aZ
e:
	c2 = m.G1
	if c2 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dc = m.G1
	if dc == 1 {
		h = e
		i = ai
		j = 2
		goto a
	}
	a1 = ao
	goto G
aN:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aS)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = cJ
	aU = cI
	goto aO
a0:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = w
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	ao = 0
	goto f
aP:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aV = cQ
	goto aQ
aR:
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
	H = cS
	goto aS
aT:
	if H != 0 {
		I = H
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	if !(0 <= ak) {
		am = ak
		w = 0
		goto aU
	}
	aW = ak & 16777215
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	if aW < cU {
		goto a1
	}
	al = 0
a2:
	*(*int32)(unsafe.Add(a, _consts[43])) = al
	ao = al
	goto f
a1:
	cV = *(*int32)(unsafe.Add(a, uint32(aW*12)+uint32(_consts[46])))
	al = cV
	goto a2
aV:
	m.StepsLeft = b - 1
	cX = Fn642(m)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto a0
	}
	an = cX
	goto aW
aX:
	if an < 0 {
		I = w
		goto e
	}
	aY = an & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c0 <= aY {
		I = w
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aY*12)+uint32(_consts[46])))
	aZ = c1
	goto aY
aZ:
	ao = I
	goto f
H:
	de = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if de == 0 {
		goto a3
	}
a4:
	goto I
a3:
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if df < 0 {
		as = e
		at = n
		goto ad
	}
	goto a4
J:
	m.StepsLeft = b - 1
	dh = Fn2123(m, e, n)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = e
		i = n
		j = 3
		goto a
	}
	ap = dh
	goto K
L:
	m.StepsLeft = b
	return ap
M:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = l
		i = o
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	do = *(*int32)(unsafe.Add(a, _consts[28]))
	J = do
	goto R
S:
	m.StepsLeft = b - 1
	Fn1016(m, J, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = J
		i = aq
		j = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	L = 0
	dt = m.G1
	if dt == 2 {
		goto a5
	}
	a3 = L
a6:
	dA = m.G1
	if dA == 2 {
		goto a7
	}
	a4 = L
a8:
	dH = m.G1
	if dH == 0 {
		goto a9
	}
	ba = L
	N = a3
	O = L
ba:
	dJ = m.G1
	if dJ == 0 {
		goto bb
	}
bc:
	dP = m.G1
	bd = 0
	if base.B2i32(dP == bd)|base.B2i32(a4 == bd) != 0 {
		goto bd
	}
g:
	d2 = m.G1
	if d2 == 1 {
		h = ar
		i = K
		j = 6
		goto a
	}
	goto X
a5:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a3 = dz
	goto a6
be:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bf
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = N
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bf
	goto g
a7:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	a4 = dG
	goto a8
a9:
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+72)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8&8192 != 0 {
		goto bf
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	a9 = dI
bg:
	ba = a9
	N = a6
	O = a5
	goto ba
bf:
	a9 = int32(uint32(a8)>>15) & 127
	goto bg
bb:
	if ba == 0 {
		goto bh
	}
	bb = N + 52
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dN = dM & 191
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(dN)
	bc = O + 16
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO | 2
bi:
	goto bc
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(O+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(O+20)))
	if dK&(dL^-1) != 0 {
		goto bi
	}
	goto g
bd:
	be = 1
	m.StepsLeft = b - 1
	dQ = Fn4380(m, N, be)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == be {
		goto be
	}
	goto g
Y:
	d4 = *(*int32)(unsafe.Add(a, _consts[28]))
	P = d4
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1016(m, P, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		h = P
		i = K
		j = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Q = 0
	d9 = m.G1
	if d9 == 2 {
		goto bj
	}
	bg = Q
bk:
	eg = m.G1
	if eg == 2 {
		goto bl
	}
	bh = Q
bm:
	en = m.G1
	if en == 0 {
		goto bn
	}
	bn = Q
	R = bg
	S = Q
bo:
	ep = m.G1
	if ep == 0 {
		goto bp
	}
bq:
	ev = m.G1
	bq = 0
	if base.B2i32(ev == bq)|base.B2i32(bh == bq) != 0 {
		goto br
	}
h:
	eI = m.G1
	if eI == 1 {
		h = as
		i = at
		j = 8
		goto a
	}
	goto af
bj:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bg = ef
	goto bk
bs:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bs
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = R
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bs
	goto h
bl:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bh = em
	goto bm
bn:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+72)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl&8192 != 0 {
		goto bt
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	bm = eo
bu:
	bn = bm
	R = bj
	S = bi
	goto bo
bt:
	bm = int32(uint32(bl)>>15) & 127
	goto bu
bp:
	if bn == 0 {
		goto bv
	}
	bo = R + 52
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	et = es & 191
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(et)
	bp = S + 16
	eu = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = eu | 2
bw:
	goto bq
bv:
	eq = *(*int32)(unsafe.Add(a, uint32(S+16)))
	er = *(*int32)(unsafe.Add(a, uint32(S+20)))
	if eq&(er^-1) != 0 {
		goto bw
	}
	goto h
br:
	br = 1
	m.StepsLeft = b - 1
	ew = Fn4380(m, R, br)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == br {
		goto bs
	}
	goto h
ag:
	eK = *(*int32)(unsafe.Add(a, _consts[28]))
	au = eK
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, au, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = au
		i = at
		j = 9
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bf, bg, bh, bi, bj, B, bk, bl, bm, bn, c, C, e, au, bo int32
	var bp, bq, br, bs, bt, bu, f, bv, r, bw, s, av, t, aw, bx, ax int32
	var X, by, ay, u, bz, bA, bB, bC, bD, v, bE, bF, bG, bH, bI, d int32
	var az, aA, Y, Z, bJ, bK, bL, bM, bN, bO, bP, D, bQ, aB, E, F int32
	var bR, aC, bS, aD, bT, bU, g, bV, G, aa, H, I, bW, aE, aF, J int32
	var K, bX, aG, bY, bZ, aH, b0, aI, ab, b1, b2, aJ, b3, aK, aL, ac int32
	var ad, b4, b5, b6, b7, aM, l, b8, ae, af, ag, ah, ai, b9, ca, cb int32
	var cc, cd, ce, w, cf, cg, ch, ci, aj, cj, x, ck, L, cl, aN, cm int32
	var cn, co, cp, cq, cr, cs, h, ct, cu, cv, cw, cx, cy, cz, o, cA int32
	var ak, cB, cC, cD, cE, cF, aO, aP, al, cG, aQ, aR, cH, cI, cJ, cK int32
	var N, cL, aS, cM, cN, am, cO, cP, cQ, cR, O, cS, cT, cU, aT, cV int32
	var cW, an, cX, cY, cZ, y, z, c0, c1, c2, c3, c4, aU, c5, c6, c7 int32
	var c8, c9, aV, da, db, ao, dc, dd, aW, ap, A, de, df, dg, n, dh int32
	var aX, di, dj, dk, dl, aY, aq, dm, p, q, dn, do, dp, aZ, ar, dq int32
	var dr, P, ds, dt, du, as, Q, dv, R, dw, dx, dy, dz, dA, dB, dC int32
	var a0, dD, dE, dF, dG, dH, dI, dJ, a1, dK, a2, a3, a4, a5, dL, a6 int32
	var a7, S, T, dM, dN, dO, a8, dP, dQ, a9, dR, dS, ba, bb, dT, dU int32
	var dV, dW, dX, dY, dZ, bc, d0, d1, d2, d3, d4, d5, d6, d7, U, d8 int32
	var d9, ea, at, bd, eb, be, ec, ed, i, j, k, ee, ef, eg, eh, ei int32
	var ej, V, ek, el, em int32
	_ = dT
	W = 0
	bf = m.G1
	if bf == 2 {
		goto j
	}
	c = l0
	C = l1
	e = l2
	au = W
k:
	bo = m.G1
	if bo == 2 {
		goto l
	}
	f = W
m:
	bv = m.G1
	if bv != 0 {
		goto n
	}
	r = base.B2i32(e == 0)
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	t = r
	aw = W
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	X = t
s:
	by = m.G1
	ay = 0
	if base.B2i32(by == ay)|base.B2i32(f == ay) != 0 {
		goto t
	}
u:
	aj = X
g:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	L = aj
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	ap = c
	A = L
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	n = ap
C:
	dh = m.G1
	if dh != 0 {
		goto D
	}
	if n&-3 == 0 {
		goto E
	}
	aX = base.B2i32(n&1 == 0)
F:
	di = m.G1
	if aX|di != 0 {
		goto G
	}
	aq = n >> 1
H:
	dm = m.G1
	if dm == 0 {
		goto I
	}
	p = aq
	q = A
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	aZ = p
	ar = q
M:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	P = aZ
O:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	as = P
	Q = ar
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
	U = as
W:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	at = U
	bd = Q
aa:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = bk
	C = bl
	e = bm
	au = bn
	goto k
a:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = k
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(V))) = i
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	m.StepsLeft = b
	return 0
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	f = bu
	goto m
n:
	r = au
	goto o
p:
	if r != 0 {
		p = c
		q = r
		goto d
	}
	if e&3 != 0 {
		p = c
		q = r
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	av = s & 31
	if av == 27 {
		p = c
		q = s
		goto d
	}
	if s&2048 != 0 {
		p = c
		q = s
		goto d
	}
	t = s
	aw = base.B2i32(av != 5)
	goto q
r:
	if aw != 0 {
		aj = t
		goto g
	}
	ax = base.B2i32(t&49152 == 0)
	if t&49152 == 0 {
		aj = ax
		goto g
	}
	X = ax
	goto s
t:
	u = 0
	bz = m.G1
	if bz == 2 {
		goto ae
	}
	d = e
	az = u
	aA = u
	Y = u
	Z = u
af:
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	D = u
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	E = az
	F = aA
aj:
	bR = m.G1
	if F != 0 {
		goto ak
	}
	aC = 1
al:
	if aC == 0 {
		l = E
		goto b
	}
	bS = m.G1
	aD = 0
	if base.B2i32(bS == aD)|base.B2i32(D == aD) != 0 {
		goto am
	}
an:
	bU = m.G1
	if bU == 0 {
		goto ao
	}
	G = E
	aa = F
	H = Y
	I = Z
ap:
	bW = m.G1
	if bW == 0 {
		goto aq
	}
	J = G
	K = aa
ar:
	bX = m.G1
	if K != 0 {
		goto as
	}
	aG = 1
at:
	if aG != 0 {
		goto au
	}
	ab = J
av:
	b1 = m.G1
	if b1 == 0 {
		goto aw
	}
	aK = ab
	aL = K
ax:
	ac = aK
	ad = aL
ay:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(D == 2) != 0 {
		goto az
	}
aA:
	b6 = m.G1
	if b6 == 0 {
		goto aB
	}
	aM = ac
aC:
	l = aM
b:
	b8 = m.G1
	if b8 == 0 {
		goto aD
	}
h:
	ci = m.G1
	if ci == 1 {
		i = c
		j = X
		k = 0
		goto a
	}
	goto u
ae:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bE
	az = bI
	aA = bF
	Y = bH
	Z = bG
	goto af
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ai
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ag
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	goto h
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	D = bP
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aB
	F = base.B2i32(aB&1074321408 == 0)
	goto aj
ak:
	aC = bR
	goto al
am:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ae = E
		af = F
		ag = Y
		ah = Z
		ai = 0
		goto e
	}
	goto an
ao:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&8192 == 0 {
		l = g
		goto b
	}
	if g&1073745920 == 0 {
		l = g
		goto b
	}
	if d == 0 {
		l = g
		goto b
	}
	if d&3 != 0 {
		l = g
		goto b
	}
	if g&31 == 27 {
		l = g
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	G = g
	aa = 1
	H = base.B2i32(uint32(g&532676608) < 12582912)
	I = bV
	goto ap
aq:
	if H != 0 {
		ac = G
		ad = aa
		goto ay
	}
	aE = 127
	aF = int32(uint32(G)>>22) & aE
	J = aF
	K = base.B2i32(aF != aE)
	goto ar
as:
	aG = bX
	goto at
au:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(D == 1) != 0 {
		goto aE
	}
	aI = J
aF:
	ab = aI
	goto av
aE:
	m.StepsLeft = b - 1
	bZ = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b0 = m.G1
	if b0 == aH {
		ae = J
		af = K
		ag = H
		ah = I
		ai = aH
		goto e
	}
	aI = bZ
	goto aF
aw:
	m.StepsLeft = b - 1
	b2 = Fn611(m, ab)
	a = m.M
	b = m.StepsLeft
	aJ = b2 + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = aJ
	aL = b3
	goto ax
az:
	m.StepsLeft = b - 1
	Fn3975(m, d, I, 0, ad)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ae = ac
		af = ad
		ag = H
		ah = I
		ai = 2
		goto e
	}
	goto aA
aB:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = b7
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = l & -3145729
	goto h
v:
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if x == 0 {
		aZ = c
		ar = x
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ck < 0 {
		as = c
		Q = x
		goto S
	}
	L = x
	goto w
x:
	aN = 0
	cm = m.G1
	if cm == 2 {
		goto aG
	}
	h = L
aH:
	ct = m.G1
	if ct == 2 {
		goto aI
	}
	o = aN
aJ:
	cA = m.G1
	if cA != 0 {
		goto aK
	}
	ak = base.B2i32(h == 0)
aL:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto aM
	}
	if ak != 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cD < 0 {
		am = h
		goto aO
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if cE&2 == 0 {
		aT = h
		goto aP
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+56)))
	aO = base.B2i32(cF == 0)
aQ:
	if aO != 0 {
		goto aR
	}
	aP = 1
aS:
	al = 0
	cG = m.G1
	if base.B2i32(cG == al)|base.B2i32(o == al) != 0 {
		goto aT
	}
	aQ = al
aU:
	if aQ != 0 {
		goto aV
	}
aW:
	cI = m.G1
	if cI == 0 {
		goto i
	}
aN:
	cJ = m.G1
	if cJ == 0 {
		goto aX
	}
	N = h
aY:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 1) != 0 {
		goto aZ
	}
a0:
	cN = m.G1
	if cN == 0 {
		goto a1
	}
	am = N
aO:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(o == 2) != 0 {
		goto a2
	}
a3:
	cQ = m.G1
	if cQ == 0 {
		goto a4
	}
	O = am
a5:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 3) != 0 {
		goto a6
	}
a7:
	cU = m.G1
	if cU == 0 {
		goto a8
	}
	aT = O
aP:
	cV = m.G1
	if cV == 0 {
		goto a9
	}
	an = aT
ba:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 4) != 0 {
		goto bb
	}
bc:
	cZ = m.G1
	if cZ == 0 {
		goto bd
	}
i:
	aV = 1
	da = m.G1
	if da == aV {
		i = c
		j = L
		k = aV
		goto a
	}
	goto y
aG:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto aH
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + aU
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + aU
	goto i
aI:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	o = cz
	goto aJ
aK:
	ak = aN
	goto aL
aM:
	aO = ak
	goto aQ
aR:
	aP = cB
	goto aS
aT:
	aQ = aP
	goto aU
aV:
	aR = 1
	m.StepsLeft = b - 1
	Fn1893(m, h, aR)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aR {
		y = h
		z = 0
		goto c
	}
	goto aW
aX:
	cK = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cK
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cM = m.G1
	if cM == aS {
		y = N
		z = aS
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		y = am
		z = 2
		goto c
	}
	goto a3
a4:
	cR = *(*int32)(unsafe.Add(a, _consts[28]))
	O = cR
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1016(m, O, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		y = O
		z = 3
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cW = *(*int32)(unsafe.Add(a, _consts[28]))
	an = cW
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1016(m, an, 16830356, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		y = an
		z = 4
		goto c
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ao = 2
	if uint32(ao) <= uint32(c) {
		at = c
		bd = ao
		goto aa
	}
	dc = base.B2i32(c != 1)
	if c != 1 {
		goto be
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = dd
bf:
	ap = dc
	A = aW
	goto A
be:
	aW = ao
	goto bf
B:
	m.StepsLeft = b - 1
	df = Fn1894(m, e, 5, A)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = ap
		j = A
		k = 2
		goto a
	}
	n = df
	goto C
D:
	aX = C
	goto F
E:
	m.StepsLeft = b
	return 2
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 3) != 0 {
		goto bg
	}
	aY = n
bh:
	aq = aY
	goto H
bg:
	m.StepsLeft = b - 1
	dk = Fn2657(m, n)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = n
		j = A
		k = 3
		goto a
	}
	aY = dk
	goto bh
I:
	m.StepsLeft = b
	return e & (aq << 30 >> 31)
J:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = p
		j = q
		k = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dr = *(*int32)(unsafe.Add(a, _consts[28]))
	P = dr
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = P
		j = ar
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	R = 0
	dw = m.G1
	if dw == 2 {
		goto bi
	}
	a0 = R
bj:
	dD = m.G1
	if dD == 2 {
		goto bk
	}
	a1 = R
bl:
	dK = m.G1
	if dK == 0 {
		goto bm
	}
	a7 = R
	S = a0
	T = R
bn:
	dM = m.G1
	if dM == 0 {
		goto bo
	}
bp:
	dS = m.G1
	ba = 0
	if base.B2i32(dS == ba)|base.B2i32(a1 == ba) != 0 {
		goto bq
	}
f:
	d5 = m.G1
	if d5 == 1 {
		i = as
		j = Q
		k = 6
		goto a
	}
	goto U
bi:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a0 = dC
	goto bj
br:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bc
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = S
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bc
	goto f
bk:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a1 = dJ
	goto bl
bm:
	a2 = *(*int32)(unsafe.Add(a, _consts[7]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+72)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5&8192 != 0 {
		goto bs
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	a6 = dL
bt:
	a7 = a6
	S = a3
	T = a2
	goto bn
bs:
	a6 = int32(uint32(a5)>>15) & 127
	goto bt
bo:
	if a7 == 0 {
		goto bu
	}
	a8 = S + 52
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dQ = dP & 191
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(dQ)
	a9 = T + 16
	dR = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = dR | 2
bv:
	goto bp
bu:
	dN = *(*int32)(unsafe.Add(a, uint32(T+16)))
	dO = *(*int32)(unsafe.Add(a, uint32(T+20)))
	if dN&(dO^-1) != 0 {
		goto bv
	}
	goto f
bq:
	bb = 1
	m.StepsLeft = b - 1
	dT = Fn4380(m, S, bb)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bb {
		goto br
	}
	goto f
V:
	d7 = *(*int32)(unsafe.Add(a, _consts[28]))
	U = d7
	goto W
X:
	m.StepsLeft = b - 1
	Fn1016(m, U, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = U
		j = Q
		k = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	be = 1
	m.StepsLeft = b - 1
	Fn4903(m, at, 0, be)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == be {
		i = at
		j = bd
		k = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK, aL, c, g, O, P int32
	var C, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU, Q, aV, e, d, aW int32
	var R, S, aX, aY, aZ, a0, a1, D, a2, a3, a4, x, E, T, a5, a6 int32
	var a7, a8, a9, ba, bb, U, bc, bd, F, be, V, W, bf, bg, X, bh int32
	var bi, bj, bk, bl, bm, bn, G, bo, bp, bq, Y, br, y, bs, bt, i int32
	var bu, bv, bw, bx, by, bz, bA, bB, l, bC, bD, bE, bF, bG, bH, bI int32
	var Z, bJ, aa, z, bK, ab, ac, bL, bM, ad, bN, bO, bP, bQ, bR, bS int32
	var ae, bT, bU, bV, bW, bX, af, ag, bY, n, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, o, b7, b8, b9, ca, cb, cc, cd, ah, ce, ai, A, cf, aj int32
	var ak, cg, ch, al, ci, cj, ck, cl, cm, cn, am, co, cp, cq, cr, cs int32
	var an, ct, B, cu, ao, p, ap, q, aq, ar, H, I, cv, cw, cx, J int32
	var as, at, au, cy, cz, cA, cB, cC, cD, av, cE, cF, f, aw, cG, cH int32
	var cI, cJ, cK, cL, cM, ax, cN, cO, cP, ay, K, cQ, cR, L, az, cS int32
	var cT, N, cU, aA, cV, cW, cX, cY, cZ, c0, c1, aB, c2, c3, c4, c5 int32
	var c6, r, s, t, u, v, c7, c8, c9, da, db, dc, w, dd, de, df int32
	j = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	c = l0
	g = l1
	O = l2
	P = j
	C = j
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	h = j
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = O
	d = P
m:
	aW = m.G1
	R = 0
	if base.B2i32(aW == R)|base.B2i32(h == R) != 0 {
		goto n
	}
	y = C
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	i = y
q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	n = g
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	B = d
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	I = c
w:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	J = I
	as = n
	at = B
	au = i
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aH
	g = aL
	O = aI
	P = aJ
	C = aK
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = v
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	m.StepsLeft = b
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto k
l:
	aU = m.G0
	Q = aU - 16
	m.G0 = Q
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	e = Q
	d = aV
	goto m
n:
	S = 0
	aX = m.G1
	if aX == 2 {
		goto F
	}
	x = c
	E = d
	T = S
G:
	a5 = m.G1
	if a5 == 2 {
		goto H
	}
	U = S
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	F = T
K:
	be = m.G1
	V = 0
	if base.B2i32(be == V)|base.B2i32(U == V) != 0 {
		goto L
	}
	X = x
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		r = c
		s = g
		t = d
		u = C
		v = 0
		goto a
	}
	y = Y
	goto o
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	x = a2
	E = a3
	T = a4
	goto G
O:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = W
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	Y = 0
	goto d
H:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	U = bb
	goto I
J:
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bd
	goto K
L:
	W = 0
	m.StepsLeft = b - 1
	bf = Fn4926(m, F, x, E, W)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto O
	}
	X = bf
	goto M
N:
	Y = X
	goto d
p:
	if y != 0 {
		J = c
		as = g
		at = d
		au = y
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	i = bt
	goto q
r:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	l = g
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	Z = 0
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	z = l
U:
	bK = m.G1
	ab = 0
	if base.B2i32(bK == ab)|base.B2i32(Z == ab) != 0 {
		goto V
	}
	ad = z
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = 1
	bY = m.G1
	if bY == ag {
		r = c
		s = g
		t = d
		u = i
		v = ag
		goto a
	}
	n = af
	goto s
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	l = bB
	goto Q
Y:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ac
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ae
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ae
	af = 0
	goto e
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Z = bI
	goto S
T:
	if 170 < uint32(l) {
		goto Z
	}
	aa = l
aa:
	z = aa
	goto U
Z:
	aa = int32(uint32(l) >> 4)
	goto aa
V:
	ac = 0
	m.StepsLeft = b - 1
	bL = Fn4333(m, z, ac)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Y
	}
	ad = bL
	goto W
X:
	af = ad
	goto e
t:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	o = d
ac:
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	ah = 0
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	A = o
ag:
	cf = m.G1
	aj = 0
	if base.B2i32(cf == aj)|base.B2i32(ah == aj) != 0 {
		goto ah
	}
	al = A
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G1
	if ct == 1 {
		r = c
		s = n
		t = d
		u = i
		v = 2
		goto a
	}
	B = an
	goto u
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	o = b6
	goto ac
ak:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ak
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + am
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + am
	an = 0
	goto f
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ah = cd
	goto ae
af:
	if 170 < uint32(o) {
		goto al
	}
	ai = o
am:
	A = ai
	goto ag
al:
	ai = int32(uint32(o) >> 4)
	goto am
ah:
	ak = 0
	m.StepsLeft = b - 1
	cg = Fn4333(m, A, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ak
	}
	al = cg
	goto ai
aj:
	an = al
	goto f
v:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
c:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if ap != 0 {
		goto an
	}
ao:
	H = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	I = H
	goto w
g:
	switch c {
	case 0:
		p = 17863916
		goto c
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if c&1 != 0 {
		goto as
	}
	ao = 17865128
at:
	p = ao
	goto c
ar:
	p = 17863912
	goto c
aq:
	p = 17863908
	goto c
as:
	ao = 17863836
	goto at
an:
	q = ap
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(q&3 == 0)&base.B2i32(aq&8223 == 8194) != 0 {
		goto av
	}
	if aq&31 != 28 {
		H = q
		goto ap
	}
av:
	ar = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ar != 0 {
		q = ar
		goto au
	}
	goto ao
x:
	m.StepsLeft = b - 1
	Fn1016(m, i, 16821331, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = I
		s = n
		t = B
		u = i
		v = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cz = m.G1
	if cz == 2 {
		goto aw
	}
	f = J
	aw = 0
ax:
	cG = m.G1
	if cG == 2 {
		goto ay
	}
	ax = j
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	L = aw
	az = j
aB:
	cS = m.G1
	if cS == 0 {
		goto aC
	}
	N = L
aD:
	cU = m.G1
	aA = 0
	if base.B2i32(cU == aA)|base.B2i32(ax == aA) != 0 {
		goto aE
	}
b:
	c5 = m.G1
	if c5 == 1 {
		r = J
		s = as
		t = at
		u = au
		v = 4
		goto a
	}
	goto C
aw:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	cF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f = cE
	aw = cF
	goto ax
aF:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = N
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto b
ay:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ax = cM
	goto az
aA:
	cO = *(*int32)(unsafe.Add(a, _consts[36]))
	if cO == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[48])) = f
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(K+192))) = f
	L = K
	az = base.B2i32(f == 0)
	goto aB
aG:
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	K = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+20)))
	if K != cR {
		goto aI
	}
	goto aH
aC:
	if az != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	N = cT
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1499(m, N, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aF
	}
	goto b
D:
	m.G0 = e + 16
	goto E
}
func Fn2135(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, O, P, Q, R, d, S, T, c, z, U, V, W, X, Y int32
	var Z, aa, A, ab, ac, ad, e, p, ae, B, af, ag, ah, ai, aj, f int32
	var ak, al, g, q, am, an, ao, ap, aq, ar, as, C, at, r, au, D int32
	var av, aw, ax, ay, az, h, aA, aB, i, s, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, E, aK, aL, F, aM, aN, aO, aP, aQ, aR, aS, j, aT, aU int32
	var aV, G, aW, H, aX, aY, aZ, a0, a1, a2, a3, k, a4, a5, a6, t int32
	var a7, I, a8, a9, ba, bb, bc, bd, be, l, bf, bg, bh int32
	var J, bi, bj, K, L, bk, bl, u, v, bm, bn, n, o, bo, bp, w int64
	var x int64
	y = 0
	J = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	z = y
	K = J
	L = J
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	A = y
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	e = c
	p = z
	u = K
	v = L
h:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(A == B) != 0 {
		goto i
	}
	I = e
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	c = S
	z = T
	K = bj
	L = bi
	goto d
l:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	m.StepsLeft = b
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	A = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int64)(unsafe.Add(a, uint32(c+8)))
	bl = *(*int64)(unsafe.Add(a, uint32(c+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ad
	p = ac
	u = bl
	v = bk
	goto h
i:
	af = m.G1
	if af == 2 {
		goto m
	}
	g = p
	q = e
	n = v
	o = u
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	C = 0
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	r = q
r:
	au = m.G1
	D = 0
	if base.B2i32(au == D)|base.B2i32(C == D) != 0 {
		goto s
	}
	H = g
t:
	aX = m.G1
	if aX == 0 {
		t = H
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a7 = m.G1
	if a7 == 1 {
		goto l
	}
	I = t
	goto j
m:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int64)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = ak
	q = al
	n = bm
	o = bn
	goto n
u:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	t = 0
	goto a
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = as
	goto p
q:
	if n|o < 0 {
		t = 28
		goto a
	}
	r = q & 255
	goto r
s:
	av = m.G1
	if av == 2 {
		goto v
	}
	i = g
	s = r
	w = n
	x = o
w:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto x
	}
	E = 0
y:
	if base.B2i32(aC == 0)|base.B2i32(E == 0) != 0 {
		goto z
	}
	F = i
A:
	aM = m.G1
	if aM == 0 {
		G = F & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		goto u
	}
	H = G
	goto t
v:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int64)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int64)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = aA
	s = aB
	w = bo
	x = bp
	goto w
B:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	G = 0
	goto b
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto y
z:
	m.StepsLeft = b - 1
	aK = m.Wasi_snapshot_preview1.Fd_advise(m, i, w, x, s)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto B
	}
	F = aK
	goto A
k:
	m.StepsLeft = b
	return I
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, h, d, B, i, p, C, O, P, Q, R, aw, ax, ay, az, aA int32
	var aB, aC, k, aD, aE, D, S, E, aF, F, f, T, l, aG, U, V int32
	var W, q, n, r, X, Y, aH, G, s, aI, Z, aJ, aK, aa, ab, g int32
	var H, aL, t, aM, I, J, o, u, aN, aO, ac, aP, aQ, K, L, aR int32
	var aS, aT, ad, v, aU, w, ae, af, ag, aV, aW, aX, aY, aZ, N, a0 int32
	var a1, x, y, z, A, a2, a3, a4, a5, a6, a7, e, a8, a9, ba int32
	_, _, _ = aO, aS, aX
	j = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	h = l0
	d = l1
	B = l2
	i = l3
	p = l4
	C = l5
	O = j
	P = j
	Q = j
	R = j
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	k = j
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	F = O
	f = P
	T = Q
	l = R
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	V = B
	W = C
j:
	q = V
	n = p
	r = W
	X = F
	Y = T
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = m.G1
	if aH == 0 {
		goto l
	}
	G = X
	s = Y
m:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(k == Z) != 0 {
		goto n
	}
	aa = r
o:
	ab = aa
	g = G
	H = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL != 0 {
		goto q
	}
	t = base.B2i32(uint32(i) <= uint32(n+g))
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	o = t
	u = H
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		ad = o
		v = u
		goto w
	}
	K = o
	L = u
x:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	ad = K
	v = L
w:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	af = ad
	ag = g
B:
	aV = m.G1
	if aV == 0 {
		goto C
	}
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 40
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = am
	d = av
	B = an
	i = ao
	p = ap
	C = aq
	O = ar
	P = as
	Q = at
	R = au
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 40
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto f
g:
	aE = m.G0
	D = aE - 48
	m.G0 = D
	S = (d + 16) & -16
	E = D - S
	m.G0 = E
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d+E))) = uint8(aF)
	F = base.B2i32(uint32(i) <= uint32(p))
	f = D
	T = S
	l = E
	goto h
i:
	if F != 0 {
		goto b
	}
	if C != 0 {
		goto I
	}
	U = 16915317
J:
	V = B + p
	W = U
	goto j
I:
	U = 16915318
	goto J
l:
	if d != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	G = 0
	s = f + 32
	goto m
K:
	base.MemoryFill(m, l, int32(0), d)
	goto L
n:
	m.StepsLeft = b - 1
	aJ = Fn3921(m, h, r, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		x = r
		y = G
		z = s
		A = 0
		goto a
	}
	aa = aJ
	goto o
q:
	t = ab
	goto r
s:
	if t != 0 {
		K = t
		L = H
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q+g))))
	if uint32((I-32)&255) < 95 {
		goto M
	}
	J = 46
N:
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	o = f + 16
	u = J
	goto t
M:
	J = I
	goto N
u:
	m.StepsLeft = b - 1
	aO = Fn3921(m, h, 16780547, o)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aP = m.G1
	if aP == ac {
		x = o
		y = g
		z = u
		A = ac
		goto a
	}
	goto v
y:
	m.StepsLeft = b - 1
	aS = Fn4020(m, h, 16920933, 3)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		x = K
		y = g
		z = L
		A = 2
		goto a
	}
	goto z
A:
	w = g + 1
	ae = base.B2i32(w != d)
	if w != d {
		ab = ae
		g = w
		H = v
		goto p
	}
	af = ae
	ag = w
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto D
E:
	m.StepsLeft = b - 1
	aX = Fn3921(m, h, 16804313, f)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		x = af
		y = ag
		z = v
		A = 3
		goto a
	}
	goto F
G:
	N = d + n
	a0 = base.B2i32(uint32(N) < uint32(i))
	if uint32(N) < uint32(i) {
		q = d + q
		n = N
		r = 16915317
		X = a0
		Y = v
		goto k
	}
	goto b
H:
	m.G0 = f + 48
	m.StepsLeft = b
	return h
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a6, a7, a8, a9, ba, s, bb, bc, bd, be, bf, bg, o, c, d int32
	var Y, au, p, bh, bi, bj, bk, bl, bm, bn, e, bo, bp, av, w, bq int32
	var aw, br, bs, bt, bu, bv, bw, bx, q, by, bz, bA, bB, bC, bD, bE int32
	var ax, bF, ay, bG, Z, bH, az, aA, bI, bJ, bK, bL, bM, bN, bO, aB int32
	var bP, bQ, bR, bS, bT, aa, bU, G, bV, x, bW, bX, bY, aC, bZ, aD int32
	var H, b0, b1, b2, b3, f, b4, aE, y, I, b5, b6, b7, z, A, b8 int32
	var J, b9, ca, cb, cc, cd, t, ce, cf, cg, ch, ci, cj, g, K, ab int32
	var aF, L, ac, ck, cl, cm, cn, co, cp, cq, ad, cr, N, cs, aG, O int32
	var ct, aH, cu, aI, ae, af, ag, ah, cv, aJ, cw, cx, r, cy, aK, B int32
	var P, cz, cA, cB, C, ai, cC, cD, aL, cE, Q, cF, aj, ak, cG, aM int32
	var aN, aO, R, aP, cH, al, cI, am, aQ, aR, aS, aT, aU, cJ, cK, cL int32
	var cM, cN, cO, u, cP, cQ, cR, S, cS, T, cT, aV, aW, aX, an, U int32
	var cU, aY, cV, aZ, D, E, cW, cX, cY, V, cZ, W, c0, c1, c2, ao int32
	var c3, a0, ap, aq, ar, as, c4, c5, X, c6, c7, c8, a1, a2, a3, a4 int32
	var a5, c9, da, at, db, dc, dd, h, i, j, k, l, n, de, df, dg int32
	var dh, di, dj, v, dk, dl, dm int32
	F = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	o = l0
	c = l1
	d = l2
	Y = F
	au = F
	p = F
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	e = F
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	w = au
n:
	bq = m.G1
	aw = 0
	if base.B2i32(bq == aw)|base.B2i32(e == aw) != 0 {
		goto o
	}
	G = Y
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	x = G
r:
	bW = m.G1
	if bW|x != 0 {
		goto s
	}
	H = d >> 1
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	f = H
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	y = o
	I = x
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	z = I
	A = p
B:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	T = y
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	aW = T
F:
	aX = aW
	an = z
	U = A
G:
	cU = m.G1
	if cU == 0 {
		goto H
	}
	D = aX
	E = f
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	V = c
K:
	cZ = m.G1
	if cZ != 0 {
		goto L
	}
	W = w + 12
M:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	ao = E
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	a0 = D
	ap = V
	aq = ao
	ar = W
	as = U
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	X = a0
S:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	c8 = m.G1
	if c8 == 0 {
		goto V
	}
	a1 = X
	a2 = ap
	a3 = aq
	a4 = ar
	a5 = as
W:
	c9 = m.G1
	if c9 == 0 {
		goto X
	}
	at = a1
Y:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	dd = m.G1
	if dd == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 24
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	be = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bb
	c = bg
	d = bc
	Y = bd
	au = be
	p = bf
	goto j
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = n
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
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
	e = bn
	goto l
m:
	bp = m.G0
	av = bp - 16
	m.G0 = av
	w = av
	goto n
o:
	br = m.G1
	if br == 2 {
		goto ac
	}
	q = d
ad:
	by = m.G1
	if by == 2 {
		goto ae
	}
	ax = 0
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	Z = q
ah:
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(ax == az) != 0 {
		goto ai
	}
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
		h = o
		i = c
		j = d
		k = Y
		l = p
		n = 0
		goto a
	}
	G = aa
	goto p
ac:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	q = bx
	goto ad
al:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aA
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aB
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aB
	aa = 0
	goto c
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ax = bE
	goto af
ag:
	if q&1 != 0 {
		goto am
	}
	if q == 0 {
		goto d
	}
	if q&2 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay&31 != 10 {
		goto d
	}
	aa = base.B2i32(ay&8192 == 0)
	goto c
am:
	aa = int32(uint32(q) >> 31)
	goto c
d:
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = bG
	goto ah
ai:
	aA = 0
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16811042, aA)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto al
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if G != 0 {
		a0 = o
		ap = c
		aq = d
		ar = G
		as = p
		goto Q
	}
	x = base.B2i32(d&1 == 0)
	goto r
s:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 1) != 0 {
		goto an
	}
	aD = d
ao:
	H = aD
	goto t
an:
	m.StepsLeft = b - 1
	bY = Fn2680(m, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bZ = m.G1
	if bZ == aC {
		h = o
		i = c
		j = d
		k = x
		l = p
		n = aC
		goto a
	}
	aD = bY
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = H
	goto v
w:
	m.StepsLeft = b - 1
	b2 = Fn1043(m, o, 17112008)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = o
		i = c
		j = H
		k = x
		l = p
		n = 2
		goto a
	}
	f = b2
	goto x
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	y = aE
	I = base.B2i32(aE == 2)
	goto z
A:
	if I != 0 {
		aX = y
		an = I
		U = p
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	z = b7
	A = b6
	goto B
C:
	J = 0
	b9 = m.G1
	if b9 == 2 {
		goto ap
	}
	g = y
	K = z
	ab = A
	aF = J
	L = J
	ac = J
aq:
	ck = m.G1
	if ck == 2 {
		goto ar
	}
	ad = J
as:
	cr = m.G1
	if cr != 0 {
		goto at
	}
	N = base.B2i32(g == 0)
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	ag = N
	ah = L
aw:
	cv = m.G1
	aJ = 0
	if base.B2i32(cv == aJ)|base.B2i32(ad == aJ) != 0 {
		goto ax
	}
	r = g
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	B = ag
	P = ah
aA:
	cz = m.G1
	if cz == 0 {
		goto aB
	}
	C = P
	ai = ac
aC:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ad == 1) != 0 {
		goto aD
	}
	Q = B
aE:
	cF = m.G1
	if cF == 0 {
		goto aF
	}
	aj = Q
	ak = C
f:
	cG = m.G1
	if cG != 0 {
		goto aG
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if aM == 0 {
		goto aH
	}
	aN = aM
	aO = r + 4
aI:
	R = aN
	aP = aO
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cS = m.G1
	if cS == 1 {
		h = y
		i = c
		j = f
		k = z
		l = A
		n = 3
		goto a
	}
	T = S
	goto D
ap:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = ce
	K = cj
	ab = cf
	aF = cg
	L = ch
	ac = ci
	goto aq
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aU
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	S = 0
	goto b
ar:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ad = cq
	goto as
at:
	N = aF
	goto au
av:
	if N != 0 {
		ae = N
		af = L
		goto e
	}
	aG = g & 3
	if aG != 0 {
		ae = aG
		af = L
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = base.B2i32(O&31 != 5)
	if O&31 != 5 {
		ae = ct
		af = O
		goto e
	}
	aH = g + 12
	if O&8192 != 0 {
		goto aL
	}
	aI = aH
aM:
	R = aI
	aP = g + 8
	goto aJ
e:
	ag = ae
	ah = af
	goto aw
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cu
	goto aM
ax:
	m.StepsLeft = b - 1
	cw = Fn1043(m, g, 17112008)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aQ = g
		aR = ag
		aS = ah
		aT = ac
		aU = 0
		goto g
	}
	r = cw
	goto ay
az:
	aK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	B = aK
	P = base.B2i32(aK == 2)
	goto aA
aB:
	if P != 0 {
		aj = B
		ak = P
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	C = cB
	ai = cA
	goto aC
aD:
	m.StepsLeft = b - 1
	cD = Fn2181(m, B, C, ai)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cE = m.G1
	if cE == aL {
		aQ = r
		aR = B
		aS = C
		aT = ai
		aU = aL
		goto g
	}
	Q = cD
	goto aE
aF:
	if Q != 0 {
		aj = Q
		ak = C
		goto f
	}
	S = 0
	goto b
aG:
	aN = aj
	aO = ak
	goto aI
aH:
	S = 0
	goto b
aK:
	al = 0
	if R == al {
		am = al
		goto h
	}
	if uint32(K) < uint32(R) {
		am = al
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aP)))
	am = base.B2i32(uint32(K+ab) <= uint32(R+cI))
h:
	S = am
	goto b
E:
	aV = base.B2i32(T == 0)
	if T == 0 {
		a1 = aV
		a2 = c
		a3 = f
		a4 = z
		a5 = A
		goto W
	}
	aW = aV
	goto F
H:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY != 0 {
		goto aN
	}
	aZ = 0
aO:
	D = aY
	E = aZ
	goto I
aN:
	cV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aZ = cV
	goto aO
J:
	m.StepsLeft = b - 1
	cX = Fn4335(m, c)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		h = D
		i = c
		j = E
		k = an
		l = U
		n = 4
		goto a
	}
	V = cX
	goto K
L:
	W = an
	goto M
N:
	m.StepsLeft = b - 1
	c1 = Fn2239(m, D, E, V, W)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = D
		i = V
		j = E
		k = W
		l = U
		n = 5
		goto a
	}
	ao = c1
	goto O
P:
	m.G0 = w + 16
	m.StepsLeft = b
	return ao
R:
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	X = c5
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, X, 16914520, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = X
		i = ap
		j = aq
		k = ar
		l = as
		n = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	da = *(*int32)(unsafe.Add(a, _consts[49]))
	at = da
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, at, 16915089, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		h = at
		i = a2
		j = a3
		k = a4
		l = a5
		n = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, a2, C, W, X int32
	var D, Y, Z, a3, a4, a5, a6, a7, a8, a9, k, ba, an, bb, bc, g int32
	var bd, ao, be, bf, bg, E, e, F, l, bh, aa, bi, bj, bk, bl, bm int32
	var G, bn, bo, bp, bq, h, c, f, ap, br, bs, bt, bu, bv, bw, bx int32
	var o, by, aq, ar, p, bz, ab, q, bA, as, at, bB, bC, r, bD, bE int32
	var s, t, bF, au, bG, av, bH, H, bI, I, bJ, aw, bK, bL, ac, bM int32
	var ax, ay, ad, az, bN, aA, aB, aC, aD, bO, bP, ae, bQ, bR, bS, J int32
	var K, L, N, O, bT, bU, bV, bW, bX, bY, P, bZ, b0, b1, af, aE int32
	var b2, d, b3, aF, aG, b4, b5, ag, aH, ah, u, b6, b7, b8, Q, b9 int32
	var ca, cb, cc, cd, aI, ce, R, aJ, aK, aL, aM, S, T, U, cf, V int32
	var cg, aN, ch, ci, aO, cj, ck, aP, cl, cm, ai, aj, ak, al, aQ, cn int32
	var co, am, aR, v, w, x, y, z, A, B, cp, cq, cr, cs, ct, cu int32
	var n, cv, cw, cx int32
	i = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	C = l0
	W = i
	X = i
	D = i
	Y = i
	Z = i
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	k = i
i:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(k == an) != 0 {
		goto j
	}
	g = Y
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	E = C
	e = W
	F = X
	l = Z
m:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	d = D
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	ah = E
	u = F
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	Q = ah
s:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 3) != 0 {
		goto t
	}
u:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 4) != 0 {
		goto v
	}
	aI = e
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	C = aX
	W = a2
	X = aY
	D = aZ
	Y = a0
	Z = a1
	goto g
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = B
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	k = a9
	goto i
j:
	m.StepsLeft = b - 1
	bb = Fn1043(m, C, 17112008)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		v = C
		w = W
		x = X
		y = D
		z = Y
		A = Z
		B = 0
		goto a
	}
	g = bb
	goto k
l:
	ao = g + 4
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	E = bg
	e = be
	F = bf
	l = ao
	goto m
n:
	aa = 0
	bi = m.G1
	if bi == 2 {
		goto y
	}
	h = E
	c = 16
	f = 17112008
	ap = aa
z:
	br = m.G1
	if br == 2 {
		goto A
	}
	o = aa
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	ar = aa
	p = ap
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	q = p
F:
	bA = m.G1
	as = 0
	if base.B2i32(bA == as)|base.B2i32(o == as) != 0 {
		goto G
	}
	r = f
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	s = r
	t = q
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 1) != 0 {
		goto J
	}
	H = s
K:
	bI = m.G1
	if bI != 0 {
		goto L
	}
	I = H + 16
M:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 2) != 0 {
		goto N
	}
	ac = c
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
Q:
	ax = I
	ay = ac
	ad = H
	az = t
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	aA = ax
	aB = ay
	aC = ad
	aD = az
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ae = aA
V:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b2 = m.G1
	if b2 == aE {
		v = E
		w = e
		x = F
		y = D
		z = g
		A = l
		B = aE
		goto a
	}
	d = af
	goto o
y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	h = bn
	c = bo
	f = bp
	ap = bq
	goto z
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = O
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = J
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	af = 0
	goto c
A:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	o = bx
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(f+32)))
	ar = base.B2i32(aq&2 == 0)
	p = aq
	goto D
E:
	if ar != 0 {
		s = f
		t = p
		goto d
	}
	if p&1 == 0 {
		aA = h
		aB = c
		aC = f
		aD = p
		goto T
	}
	ab = c + 16
	if 320 < uint32(ab) {
		s = f
		t = ab
		goto d
	}
	q = ab
	goto F
G:
	at = 0
	m.StepsLeft = b - 1
	bB = Fn1446(m, h, 2, at, f, q)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = h
		K = c
		L = f
		N = q
		O = at
		goto b
	}
	r = bB
	goto H
I:
	bE = base.B2i32(c == 0)
	if c == 0 {
		ax = bE
		ay = c
		ad = r
		az = q
		goto R
	}
	base.MemoryFill(m, r+16, int32(0), c)
	af = r
	goto c
J:
	au = 0
	m.StepsLeft = b - 1
	bG = Fn1446(m, h, au, au, s, 20)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		J = h
		K = c
		L = s
		N = t
		O = av
		goto b
	}
	H = bG
	goto K
L:
	I = h
	goto M
N:
	aw = 1
	m.StepsLeft = b - 1
	bK = Fn1441(m, aw, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aw {
		J = I
		K = c
		L = H
		N = t
		O = 2
		goto b
	}
	ac = bK
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	goto Q
S:
	af = ad
	goto c
U:
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = bP
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		J = ae
		K = aB
		L = aC
		N = aD
		O = 3
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = d + 16
	if uint32(e) < uint32(F) {
		goto Z
	}
	aG = 4
aa:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if b4&2 == 0 {
		goto ab
	}
	ag = aF
ac:
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	aH = ag + 12
	*(*int32)(unsafe.Add(a, uint32(aH))) = 2
	ah = aH
	u = aG
	goto q
Z:
	aG = 2
	goto aa
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ag = b5
	goto ac
r:
	m.StepsLeft = b - 1
	b7 = Fn1043(m, d, 17112008)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		v = ah
		w = e
		x = u
		y = d
		z = g
		A = l
		B = 2
		goto a
	}
	Q = b7
	goto s
t:
	m.StepsLeft = b - 1
	Fn2177(m, d, Q, 0, e, u, 2)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		v = Q
		w = e
		x = u
		y = d
		z = g
		A = l
		B = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	cc = Fn1043(m, d, 17112008)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		v = Q
		w = e
		x = u
		y = d
		z = g
		A = l
		B = 4
		goto a
	}
	aI = cc
	goto w
x:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = R & 3
	aM = 0
	if 4 <= uint32(R) {
		goto ad
	}
	aj = aM
ae:
	ak = aj + aK
	al = aJ + aj
	aQ = aL
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	co = cn ^ -1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(co)
	am = 1
	aR = aQ - am
	if aR != 0 {
		ak = ak + am
		al = al + am
		aQ = aR
		goto af
	}
e:
	m.StepsLeft = b
	return d
ad:
	S = aM
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aJ + S
	U = S + aK
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = -1
	cg = cf ^ V
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cg)
	aN = 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(U+aN))))
	ci = ch ^ V
	*(*uint8)(unsafe.Add(a, uint32(T+aN))) = uint8(ci)
	aO = 2
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(U+aO))))
	ck = cj ^ V
	*(*uint8)(unsafe.Add(a, uint32(T+aO))) = uint8(ck)
	aP = 3
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(U+aP))))
	cm = cl ^ V
	*(*uint8)(unsafe.Add(a, uint32(T+aP))) = uint8(cm)
	ai = S + 4
	if R&-4 != ai {
		S = ai
		goto ag
	}
	if aL == 0 {
		goto e
	}
	aj = ai
	goto ae
}
func Fn2232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aX, aY, aZ, a0, a1, q, a2, a3, a4, a5, a6, g, W, X, y int32
	var e, a7, a8, a9, ba, bb, bc, bd, r, be, ao, bf, bg, d, bh, bi int32
	var z, bj, ap, c, l, bk, A, bl, bm, s, t, bn, B, bo, bp, bq int32
	var br, bs, n, bt, bu, bv, bw, bx, by, f, C, Y, aq, D, Z, bz int32
	var bA, bB, bC, bD, bE, bF, aa, bG, E, bH, ar, F, bI, as, bJ, at int32
	var ab, ac, ad, ae, bK, au, bL, bM, h, bN, av, u, G, bO, bP, bQ int32
	var v, af, bR, bS, aw, bT, H, bU, ag, ah, bV, ax, ay, az, I, aA int32
	var bW, ai, bX, aj, aB, aC, aD, aE, aF, bY, bZ, b0, b1, b2, b3, o int32
	var b4, b5, b6, J, aG, b7, K, b8, aH, aI, aJ, b9, ak, L, aK, aL int32
	var al, w, ca, N, cb, aM, cc, cd, aN, ce, cf, aO, cg, ch, am, aP int32
	var O, aQ, ci, cj, aR, aS, i, j, k, ck, cl, P, cm, cn, co, aT int32
	var aU, aV, aW, cp, cq, an, cr, cs, ct, Q, R, S, T, U, V, cu int32
	var cv, cw, cx, cy, cz, x, cA, cB, cC int32
	p = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	g = l0
	W = p
	X = p
	y = p
	e = p
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	r = p
l:
	be = m.G1
	ao = 0
	if base.B2i32(be == ao)|base.B2i32(r == ao) != 0 {
		goto m
	}
	d = W
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	z = X
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	c = z
	l = y
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	s = l
	t = e
t:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	K = c
v:
	b8 = m.G1
	if b8|K == 0 {
		aT = g
		aU = K
		aV = s
		aW = t
		goto w
	}
	aH = K
	aI = s
	aJ = t
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	i = aH
	j = aI
	k = aJ
a:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	P = g
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	co = m.G1
	if co == 0 {
		goto D
	}
	aT = P
	aU = i
	aV = j
	aW = k
w:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	an = aT
F:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
H:
	ct = m.G1
	if ct == 0 {
		goto I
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
	q = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = a2
	W = a6
	X = a3
	y = a4
	e = a5
	goto j
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = V
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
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
	r = bd
	goto l
m:
	m.StepsLeft = b - 1
	bf = Fn1043(m, g, 17112008)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		Q = g
		R = W
		S = X
		T = y
		U = e
		V = 0
		goto b
	}
	d = bf
	goto n
o:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	z = bi & 128
	goto p
q:
	if z != 0 {
		i = z
		j = y
		k = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c = ap
	l = base.B2i32(ap == 2)
	goto r
s:
	if l != 0 {
		aH = c
		aI = l
		aJ = e
		goto x
	}
	if c == 0 {
		i = c
		j = l
		k = e
		goto a
	}
	if c&3 != 0 {
		i = c
		j = l
		k = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 == 27 {
		i = c
		j = A
		k = e
		goto a
	}
	if A&2048 != 0 {
		i = c
		j = A
		k = e
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	s = bm
	t = bl
	goto t
u:
	B = 0
	bo = m.G1
	if bo == 2 {
		goto J
	}
	f = c
	C = s
	Y = t
	aq = B
	D = B
	Z = B
K:
	bz = m.G1
	if bz == 2 {
		goto L
	}
	aa = B
M:
	bG = m.G1
	if bG != 0 {
		goto N
	}
	E = base.B2i32(f == 0)
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	ad = E
	ae = D
Q:
	bK = m.G1
	au = 0
	if base.B2i32(bK == au)|base.B2i32(aa == au) != 0 {
		goto R
	}
	h = f
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	u = ad
	G = ae
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	v = G
	af = Z
W:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(aa == 1) != 0 {
		goto X
	}
	H = u
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	ag = H
	ah = v
f:
	bV = m.G1
	if bV != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		goto ab
	}
	ay = ax
	az = h + 4
ac:
	I = ay
	aA = az
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = 1
	b7 = m.G1
	if b7 == aG {
		Q = g
		R = d
		S = c
		T = s
		U = t
		V = aG
		goto b
	}
	K = J
	goto v
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bt
	C = by
	Y = bu
	aq = bv
	D = bw
	Z = bx
	goto K
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aE
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	J = 0
	goto c
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aa = bF
	goto M
N:
	E = aq
	goto O
P:
	if E != 0 {
		ab = E
		ac = D
		goto d
	}
	ar = f & 3
	if ar != 0 {
		ab = ar
		ac = D
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = base.B2i32(F&31 != 5)
	if F&31 != 5 {
		ab = bI
		ac = F
		goto d
	}
	as = f + 12
	if F&8192 != 0 {
		goto af
	}
	at = as
ag:
	I = at
	aA = f + 8
	goto ad
d:
	ad = ab
	ae = ac
	goto Q
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bJ
	goto ag
R:
	m.StepsLeft = b - 1
	bL = Fn1043(m, f, 17112008)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aB = f
		aC = ad
		aD = ae
		aE = Z
		aF = 0
		goto g
	}
	h = bL
	goto S
T:
	av = *(*int32)(unsafe.Add(a, uint32(h+12)))
	u = av
	G = base.B2i32(av == 2)
	goto U
V:
	if G != 0 {
		ag = u
		ah = G
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	v = bQ
	af = bP
	goto W
X:
	m.StepsLeft = b - 1
	bS = Fn2181(m, u, v, af)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bT = m.G1
	if bT == aw {
		aB = h
		aC = u
		aD = v
		aE = af
		aF = aw
		goto g
	}
	H = bS
	goto Y
Z:
	if H != 0 {
		ag = H
		ah = v
		goto f
	}
	J = 0
	goto c
aa:
	ay = ag
	az = ah
	goto ac
ab:
	J = 0
	goto c
ae:
	ai = 0
	if I == ai {
		aj = ai
		goto h
	}
	if uint32(C) < uint32(I) {
		aj = ai
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aA)))
	aj = base.B2i32(uint32(C+Y) <= uint32(I+bX))
h:
	J = aj
	goto c
y:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if L == 0 {
		goto e
	}
	aK = L & 3
	aL = 0
	if 4 <= uint32(L) {
		goto ah
	}
	aP = aL
ai:
	O = aP + ak
	aQ = aK
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cj = ci ^ -1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cj)
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		O = O + aR
		aQ = aS
		goto aj
	}
e:
	m.StepsLeft = b
	return g
ah:
	al = aL
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = al + ak
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	N = -1
	cb = ca ^ N
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cb)
	aM = w + 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cd = cc ^ N
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cd)
	aN = w + 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cf = ce ^ N
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cf)
	aO = w + 3
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	ch = cg ^ N
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(ch)
	am = al + 4
	if L&-4 != am {
		al = am
		goto ak
	}
	if aK == 0 {
		goto e
	}
	aP = am
	goto ai
z:
	cl = *(*int32)(unsafe.Add(a, _consts[52]))
	P = cl
	goto A
B:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16914870, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		Q = P
		R = d
		S = i
		T = j
		U = k
		V = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cq = *(*int32)(unsafe.Add(a, _consts[49]))
	an = cq
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, an, 16915070, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		Q = an
		R = d
		S = aU
		T = aV
		U = aW
		V = 3
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar, as, at int32
	var q, r, j, f, s, N, O, P, Q, au, av, aw, ax, ay, az, aA int32
	var k, aB, aC, F, R, aD, aE, t, u, v, G, aF, S, T, aG, aH int32
	var e, aI, w, U, V, W, X, aJ, aK, aL, aM, l, n, o, x, aN int32
	var H, Y, I, aO, aP, Z, aQ, g, aR, aS, aa, aT, J, ab, K, aU int32
	var aV, aW, p, aX, h, aY, L, aZ, ac, ad, a0, a1, y, a2, ae, af int32
	var z, A, B, C, D, E, a3, a4, a5, a6, a7, a8, d, a9, ba, bb int32
	i = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	q = l0
	r = l1
	j = l2
	f = l3
	s = l4
	N = i
	O = i
	P = i
	Q = i
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	k = i
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	t = N
	u = O
	v = P
	G = Q
h:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(k == S) != 0 {
		goto i
	}
	e = t
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	l = j
	n = f
	o = s
	x = u
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	Y = e
n:
	I = Y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	g = I
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		h = g
		goto b
	}
	aa = g
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	ab = aa
v:
	K = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	p = K
y:
	aX = m.G1
	if aX == 0 {
		goto z
	}
A:
	h = p
b:
	aY = m.G1
	if aY != 0 {
		goto B
	}
	L = n >> 15
C:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	y = h
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 36
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = al
	r = at
	j = am
	f = an
	s = ao
	N = ap
	O = aq
	P = ar
	Q = as
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = E
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 36
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	k = aA
	goto f
g:
	aC = m.G0
	F = aC - 16
	m.G0 = F
	R = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 3
	t = aD
	u = aE >> 15
	v = F
	G = R
	goto h
i:
	T = 1
	m.StepsLeft = b - 1
	aG = Fn2247(m, q, u, t, 20, T, v)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == T {
		z = j
		A = f
		B = s
		C = t
		D = u
		E = 0
		goto a
	}
	e = aG
	goto j
k:
	w = r + 12
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(U+V))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	W = j + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto H
	}
I:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	l = aM
	n = aL
	o = base.B2i32(s == 0)
	x = w
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = X
	aJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = e
	goto I
m:
	if o != 0 {
		aa = e
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	if H != 0 {
		h = H
		goto b
	}
	Y = H
	goto n
p:
	m.StepsLeft = b - 1
	aP = Fn4342(m, 16778308, 19)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aQ = m.G1
	if aQ == Z {
		z = l
		A = n
		B = o
		C = I
		D = x
		E = Z
		goto a
	}
	g = aP
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[53])) = g
	if g == 0 {
		I = g
		goto o
	}
	goto s
u:
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	if J != 0 {
		h = J
		goto b
	}
	ab = J
	goto v
x:
	m.StepsLeft = b - 1
	aV = Fn4342(m, 16846257, 14)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		z = l
		A = n
		B = o
		C = K
		D = x
		E = 2
		goto a
	}
	p = aV
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[54])) = p
	if p == 0 {
		K = p
		goto w
	}
	goto A
B:
	L = n
	goto C
D:
	ac = 3
	ad = 0
	m.StepsLeft = b - 1
	a0 = Fn2281(m, q, L, l, h, ac, ad, 33, ad)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		z = l
		A = L
		B = o
		C = h
		D = x
		E = ac
		goto a
	}
	y = a0
	goto E
F:
	ae = r + 12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(af+4))) = y
	m.G0 = v + 16
	goto G
}
func Fn2382(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, at, au, av, aw, ax, i, ay, az, aA, aB, aC, aD, h, n, P int32
	var Q, R, D, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, S, T, aN int32
	var E, c, e, aO, U, F, aP, aQ, aR, aS, aT, V, aU, aV, o, W int32
	var aW, aX, aY, aZ, a0, a1, a2, X, a3, Y, Z, G, a4, H, aa, a5 int32
	var a6, ab, a7, x, a8, ac, ad, a9, ba, ae, bb, af, bc, bd, be, bf int32
	var bg, bh, bi, ag, bj, bk, bl, ah, bm, p, bn, bo, ai, bp, y, f int32
	var bq, br, aj, bs, I, bt, J, bu, ak, bv, z, bw, bx, by, al, d int32
	var am, bz, an, bA, bB, A, B, C, bC, ao, bD, bE, ap, bF, aq, ar int32
	var as, q, g, K, bG, bH, bI, L, N, O, bJ, bK, bL, bM, r, s int32
	var t, u, v, w, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	_ = bK
	l = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	h = l0
	n = l1
	P = l
	Q = l
	R = l
	D = l
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	j = l
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	E = P
	c = Q
	e = R
j:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(j == U) != 0 {
		goto k
	}
	p = E
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	y = n
	f = D
n:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	I = y
p:
	bt = m.G1
	if bt != 0 {
		goto q
	}
	J = base.B2i32(I == 0)
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	z = J
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	al = e
v:
	d = z
	am = al
w:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	A = h
	B = p
	C = am
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	ap = A
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	L = ap
	N = d
	O = B
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = ay
	n = aD
	P = az
	Q = aA
	R = aB
	D = aC
	goto f
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = w
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto h
i:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	T = n + 12
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	E = T
	c = S
	e = aN
	goto j
k:
	F = 0
	aP = m.G1
	if aP == 2 {
		goto H
	}
	o = n
	W = F
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	X = F
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	Z = F
	G = W
M:
	a4 = m.G1
	if a4 == 0 {
		goto N
	}
	x = o
O:
	a8 = m.G1
	ac = 0
	if base.B2i32(a8 == ac)|base.B2i32(X == ac) != 0 {
		goto P
	}
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	ae = x
S:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		r = h
		s = n
		t = E
		u = e
		v = D
		w = 0
		goto a
	}
	p = ah
	goto l
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	aV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aU
	W = aV
	goto I
U:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ad
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = G
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	ah = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	X = a2
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(o+8)))
	Z = base.B2i32(Y == 0)
	G = Y
	goto M
N:
	if Z != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if H == 0 {
		goto d
	}
	aa = H + 12
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a5&32 != 0 {
		goto V
	}
	ab = aa
W:
	if ab != 0 {
		ae = o
		goto S
	}
d:
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	x = a7
	goto O
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a6
	goto W
P:
	ad = 0
	m.StepsLeft = b - 1
	Fn1016(m, x, 16812938, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	bc = *(*int32)(unsafe.Add(a, uint32(G+52)))
	ah = int32(uint32(af)>>12)&16 | bc&7 | int32(uint32(af)>>13)&32
	goto c
m:
	bo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ai = 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ai)))
	y = c + ai
	f = bp
	goto n
o:
	m.StepsLeft = b - 1
	br = Fn3944(m, f, e, y)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bs = m.G1
	if bs == aj {
		r = h
		s = y
		t = p
		u = e
		v = f
		w = aj
		goto a
	}
	I = br
	goto p
q:
	J = I
	goto r
s:
	if J == 0 {
		goto X
	}
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = bv
	goto t
X:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= ak {
		d = ak
		am = e
		goto w
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bx = Fn3947(m, f, e, z)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = h
		s = z
		t = p
		u = e
		v = f
		w = 2
		goto a
	}
	al = bx
	goto v
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	an = h + 12
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	A = bB
	B = c + 10
	C = an
	goto y
z:
	ao = 1
	m.StepsLeft = b - 1
	bD = Fn4020(m, A, B, ao)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == ao {
		r = A
		s = d
		t = B
		u = C
		v = f
		w = 3
		goto a
	}
	ap = bD
	goto A
B:
	if uint32(d) < 128 {
		q = d
		g = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	aq = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aq)
	ar = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ar)
	as = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(as)
	q = 0
	g = 4
b:
	K = 1
	bG = (q<<(uint(K)%32) | K) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-g+15))) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	L = g + K
	N = bI
	O = c + (g ^ -1) + 16
	goto C
Z:
	q = aq
	g = 1
	goto b
aa:
	q = ar
	g = 2
	goto b
ab:
	q = as
	g = 3
	goto b
D:
	m.StepsLeft = b - 1
	bK = Fn4020(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = L
		s = N
		t = O
		u = C
		v = f
		w = 4
		goto a
	}
	goto E
F:
	m.G0 = c + 16
	goto G
}
func Fn2389(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ag, ah, ai, aj, ak, h, al, am, an, ao, ap, aq, c, i, N int32
	var O, P, Q, ar, as, at, au, av, aw, ax, g, ay, az, C, aA, R int32
	var aB, aC, t, e, d, u, aD, S, aE, aF, D, aG, E, aH, T, aI int32
	var v, aJ, aK, U, aL, V, F, W, aM, G, aN, aO, aP, w, f, j int32
	var aQ, aR, aS, H, aT, I, aU, X, aV, x, aW, aX, aY, Y, J, Z int32
	var aZ, aa, a0, ab, a1, ac, s, y, z, A, a2, B, a3, a4, a5, ad int32
	var a6, a7, a8, ae, K, af, a9, L, ba, bb, bc, bd, k, l, n, o int32
	var p, be, bf, bg, bh, bi, bj, q, bk, bl, bm int32
	_ = bb
	r = 0
	ag = m.G1
	if ag == 2 {
		goto b
	}
	c = l0
	i = l1
	N = r
	O = r
	P = r
	Q = r
c:
	ar = m.G1
	if ar == 2 {
		goto d
	}
	g = r
e:
	ay = m.G1
	if ay == 0 {
		goto f
	}
	t = N
	e = O
	d = P
	u = Q
g:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(g == S) != 0 {
		goto h
	}
	D = t
i:
	aG = m.G1
	if aG != 0 {
		goto j
	}
	E = base.B2i32(D == 0)
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	v = E
m:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	V = e
o:
	F = v
	W = V
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	w = i
	f = F
	j = W
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	H = w
t:
	aT = m.G1
	if aT != 0 {
		goto u
	}
	I = base.B2i32(H == 0)
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	x = I
x:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Y = f
z:
	J = x
	Z = Y
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	s = c
	y = J
	z = Z
	A = j
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	B = z
E:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ad = s
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	ae = ad
I:
	K = ae
	af = B
J:
	a9 = m.G1
	if a9 != 0 {
		goto K
	}
	L = d + 4
L:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = al
	i = aq
	N = am
	O = an
	P = ao
	Q = ap
	goto c
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto e
f:
	az = m.G0
	C = az - 16
	m.G0 = C
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA+R)))
	aC = *(*int32)(unsafe.Add(a, uint32(i+8)))
	t = C + R
	e = aB
	d = C
	u = aC
	goto g
h:
	m.StepsLeft = b - 1
	aE = Fn3944(m, e, u, t)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		k = c
		l = i
		n = t
		o = e
		p = 0
		goto a
	}
	D = aE
	goto i
j:
	E = D
	goto k
l:
	if E == 0 {
		goto Q
	}
R:
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = aI
	goto m
Q:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= T {
		F = T
		W = e
		goto p
	}
	goto R
n:
	m.StepsLeft = b - 1
	aK = Fn3947(m, e, u, v)
	a = m.M
	b = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		k = c
		l = i
		n = v
		o = e
		p = U
		goto a
	}
	V = aK
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	G = 12
	aN = *(*int32)(unsafe.Add(a, uint32(c+G)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+G)))
	w = d + G
	f = aO
	j = aP
	goto r
s:
	m.StepsLeft = b - 1
	aR = Fn3944(m, f, j, w)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = c
		l = w
		n = f
		o = j
		p = 2
		goto a
	}
	H = aR
	goto t
u:
	I = H
	goto v
w:
	if I == 0 {
		goto S
	}
T:
	aV = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = aV
	goto x
S:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= X {
		J = X
		Z = f
		goto A
	}
	goto T
y:
	m.StepsLeft = b - 1
	aX = Fn3947(m, f, j, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = c
		l = x
		n = f
		o = j
		p = 3
		goto a
	}
	Y = aX
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	aa = c + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	ac = a1 & 3
	s = ab
	y = aa
	z = ac
	A = base.B2i32(ac == 0)
	goto C
D:
	if A != 0 {
		K = s
		af = z
		goto J
	}
	B = 4 - z
	goto E
F:
	m.StepsLeft = b - 1
	a4 = Fn4020(m, s, 17112367, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		k = s
		l = y
		n = B
		o = A
		p = 4
		goto a
	}
	ad = a4
	goto G
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ae = a8
	goto I
K:
	L = y
	goto L
M:
	m.StepsLeft = b - 1
	bb = Fn4020(m, K, L, 8)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = K
		l = L
		n = af
		o = A
		p = 5
		goto a
	}
	goto N
O:
	m.G0 = d + 16
	goto P
}
func Fn2560(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, aV, d, ae int32
	var R, af, S, T, B, aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, ag int32
	var e, y, a5, ah, C, a6, a7, a8, a9, ba, D, bb, bc, bd, be, E int32
	var ai, aj, ak, bf, bg, bh, bi, bj, bk, bl, U, bm, bn, V, F, G int32
	var W, bo, al, bp, bq, H, br, bs, am, an, bt, bu, ao, bv, ap, aq int32
	var bw, ar, as, bx, by, bz, bA, bB, bC, I, bD, bE, bF, at, bG, c int32
	var bH, bI, au, X, av, aw, bJ, bK, ax, i, j, Y, bL, ay, bM, bN int32
	var bO, bP, bQ, az, bR, bS, J, aA, bT, K, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, aB, b2, b3, Z, b4, aC, b5, b6, aa, b7, b8, b9, ca, cb int32
	var cc, aD, cd, ce, cf, aE, aF, cg, k, ch, ci, n, cj, ck, cl, cm int32
	var cn, co, z, cp, o, cq, cr, aG, ab, cs, A, ct, cu, L, N, cv int32
	var cw, cx, aH, p, O, cy, cz, P, cA, cB, cC, aI, Q, aJ, cD, cE int32
	var ac, ad, cF, cG, cH, q, r, s, t, u, v, w, x, cI, cJ, cK int32
	var cL, cM, cN, l, cO, cP, cQ int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	d = l0
	ae = f
	R = f
	af = f
	S = f
	T = f
	B = f
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	h = f
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	e = ae
	y = af
m:
	a5 = m.G1
	ah = 0
	if base.B2i32(a5 == ah)|base.B2i32(h == ah) != 0 {
		goto n
	}
	c = R
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	i = y
	j = S
	Y = T
q:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	k = Y
s:
	ch = m.G1
	if ch == 0 {
		goto t
	}
	n = B
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	z = i
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	A = z
b:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	L = d
	N = e
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	aH = L
	p = N
	O = A
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	P = aH
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	aI = P
	Q = p
	aJ = O
L:
	cD = m.G1
	if cD == 0 {
		goto M
	}
	ac = aI
	ad = Q
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 28
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aP
	ae = aQ
	R = aV
	af = aR
	S = aS
	T = aT
	B = aU
	goto i
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = x
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 28
	m.StepsLeft = b
	return 0
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = a2
	goto k
l:
	a4 = m.G0
	ag = a4 - 48
	m.G0 = ag
	e = ag
	y = 16843823
	goto m
n:
	C = 0
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	E = d
	ai = C
	aj = C
	ak = C
S:
	bf = m.G1
	if bf == 2 {
		goto T
	}
	U = C
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	F = ai
	G = aj
	W = ak
W:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(U == al) != 0 {
		goto X
	}
	H = E
Y:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto Z
	}
	am = base.B2i32(H == 2)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	aq = F
ae:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		q = d
		r = e
		s = R
		t = y
		u = S
		v = T
		w = B
		x = 0
		goto a
	}
	c = at
	goto o
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bb
	ai = be
	aj = bc
	ak = bd
	goto S
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = as
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	at = 0
	goto c
T:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	U = bl
	goto U
V:
	bn = m.G0
	V = bn - 16
	m.G0 = V
	F = 2
	G = V + 15
	W = V
	goto W
X:
	m.StepsLeft = b - 1
	bp = Fn4764(m, E, G, 2766)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		ar = E
		as = 0
		goto d
	}
	H = bp
	goto Y
Z:
	am = G
	goto aa
ab:
	an = br
	goto ac
ad:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(U == 1) != 0 {
		goto ag
	}
	ap = F
ah:
	aq = ap
	goto ae
ag:
	m.StepsLeft = b - 1
	bu = Fn4014(m, H)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		ar = H
		as = ao
		goto d
	}
	ap = bu
	goto ah
af:
	m.G0 = W + 16
	at = aq
	goto c
p:
	if d == 0 {
		X = y
		goto e
	}
	if d&3 != 0 {
		X = y
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI&31 == 2 {
		goto ai
	}
	au = 16843823
aj:
	X = au
e:
	av = c + 12
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bJ = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bK
al:
	i = X
	j = ax
	Y = bJ
	goto q
ai:
	au = 16794440
	goto aj
ak:
	ax = av
	goto al
r:
	ay = 0
	bM = m.G1
	if bM == 2 {
		goto am
	}
	J = c
	aA = ay
an:
	bT = m.G1
	if bT != 0 {
		goto ao
	}
	K = 0
ap:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto aq
	}
	aB = ay
ar:
	if base.B2i32(bU == 0)|base.B2i32(aB == 0) != 0 {
		goto as
	}
	Z = J
at:
	b4 = m.G1
	if b4 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	cg = m.G1
	if cg == aF {
		q = d
		r = e
		s = c
		t = i
		u = j
		v = Y
		w = B
		x = aF
		goto a
	}
	k = aE
	goto s
av:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = K
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	aE = 0
	goto f
am:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	J = bR
	aA = bS
	goto an
ao:
	K = aA
	goto ap
aq:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aB = b1
	goto ar
as:
	m.StepsLeft = b - 1
	b2 = Fn604(m, J)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto av
	}
	Z = b2
	goto at
au:
	if Z < 0 {
		aa = K
		goto g
	}
	aC = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b5 <= aC {
		aa = K
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[46])))
	aa = b6
g:
	aE = aa
	goto f
t:
	ci = *(*int32)(unsafe.Add(a, uint32(k+12)))
	n = base.B2i32(ci != 1)
	goto u
v:
	if n != 0 {
		A = i
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if ck&1 != 0 {
		A = i
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cl == 35 {
		aH = d
		p = e
		O = i
		goto F
	}
	goto w
x:
	m.StepsLeft = b - 1
	cn = Fn4773(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		q = d
		r = e
		s = c
		t = i
		u = j
		v = k
		w = n
		x = 2
		goto a
	}
	z = cn
	goto y
z:
	if d != 0 {
		goto aw
	}
ax:
	ab = 0
ay:
	cs = base.B2i32(ab != z)
	if ab != z {
		aI = cs
		Q = e
		aJ = z
		goto L
	}
	m.G0 = e + 48
	m.StepsLeft = b
	return c
aw:
	o = d
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o&3 == 0 {
		goto aA
	}
aB:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if cr&31 != 28 {
		ab = o
		goto ay
	}
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aG != 0 {
		o = aG
		goto az
	}
	goto ax
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if cq&8223 == 8194 {
		goto aC
	}
	goto aB
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	L = cu
	N = e + 32
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16923587, N)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = L
		r = N
		s = c
		t = A
		u = j
		v = k
		w = n
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	cz = *(*int32)(unsafe.Add(a, _consts[22]))
	P = cz
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16923472, p)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = P
		r = p
		s = c
		t = O
		u = j
		v = k
		w = n
		x = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c
	cE = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = cE
	ad = Q + 16
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, ac, 16814800, ad)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = ac
		r = ad
		s = c
		t = aJ
		u = j
		v = k
		w = n
		x = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aZ, a0, a1, a2, a3, n, a4, a5, a6, a7, h, c, ag, o, a8 int32
	var a9, ba, bb, bc, bd, be, i, bf, P, bg, bh, ah, ai, aj, Q, bi int32
	var ak, al, bj, bk, bl, bm, bn, p, bo, bp, bq, q, R, am, br, bs int32
	var bt, bu, bv, bw, bx, S, by, bz, an, T, r, bA, ao, ap, aq, ar int32
	var as, at, U, bB, au, bC, bD, D, bE, bF, av, bG, s, bH, aw, ax int32
	var j, bI, ay, az, bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR, aA, bS int32
	var u, bT, v, aB, bU, aC, bV, aD, d, E, bW, F, bX, bY, G, bZ int32
	var aE, V, W, b0, b1, aF, b2, k, b3, aG, aH, H, l, b4, X, b5 int32
	var b6, b7, b8, b9, I, ca, cb, cc, cd, J, Y, Z, aa, ce, cf, cg int32
	var ch, ci, cj, ck, cl, aI, aJ, cm, cn, aK, co, cp, cq, cr, cs, ct int32
	var cu, K, cv, cw, cx, aL, cy, f, cz, cA, aM, aN, cB, cC, cD, L int32
	var cE, aO, aP, aQ, cF, aR, w, ab, ac, cG, cH, cI, aS, aT, cJ, x int32
	var y, z, A, cK, cL, cM, cN, cO, cP, B, cQ, cR, cS int32
	var cT, aU, ad, e, aV, cU, cV, aW, aX, ae, g, cW, aY, cX, af, N float64
	var C float64
	O = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	h = l0
	c = l1
	ag = O
	o = O
	aU = float64(0)
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	i = O
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	P = ag
	e = aU
m:
	bg = m.G1
	if bg|P == 0 {
		goto n
	}
	Q = P
o:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(i == ak) != 0 {
		goto p
	}
	u = c
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	v = u
	aB = Q
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	d = v
	E = aB
c:
	bW = m.G1
	if bW != 0 {
		goto u
	}
	F = base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000)))
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	G = F
x:
	bZ = m.G1
	if G != 0 {
		goto y
	}
	aE = 1
z:
	if aE != 0 {
		goto A
	}
	H = G
	l = o
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	f = H
D:
	cz = m.G1
	cA = m.G1
	if cA != 0 {
		goto E
	}
	if f == 10 {
		w = d
		ab = f
		ac = l
		goto d
	}
	aM = base.B2i32(f&-3 == 0)
F:
	if aM != 0 {
		goto G
	}
	aN = 1
H:
	if aN != 0 {
		goto I
	}
	aQ = d
J:
	cF = m.G1
	if cF == 0 {
		goto K
	}
	w = aQ
	ab = f
	ac = l
d:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	aS = w
M:
	aT = aS
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*float64)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = a4
	c = a7
	ag = a5
	o = a6
	aU = cT
	goto i
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = A
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	m.StepsLeft = b
	return 0
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto k
l:
	ad = *(*float64)(unsafe.Add(a, uint32(h+8)))
	if base.F64_ne(ad, ad) == 0 {
		P = c & 1
		e = ad
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	bh = base.B2i32(c == 0)
	if c == 0 {
		d = c
		E = bh
		goto c
	}
	ah = c & 2
	if ah != 0 {
		d = c
		E = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = base.B2i32(ai&31 != 10)
	if ai&31 != 10 {
		v = c
		aB = aj
		goto s
	}
	Q = aj
	goto o
p:
	al = 0
	aV = float64(0)
	bj = m.G1
	if bj == 2 {
		goto P
	}
	q = c
	R = h
	am = al
	aW = aV
	aX = aV
Q:
	br = m.G1
	if br == 2 {
		goto R
	}
	S = al
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	T = R
	r = am
	g = aW
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	U = T
	af = g
	N = aX
W:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(S == au) != 0 {
		goto X
	}
	D = U
Y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(S == 1) != 0 {
		goto Z
	}
	s = D
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	ax = s
ac:
	j = ax
b:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		x = c
		y = Q
		z = o
		A = 0
		goto a
	}
	u = aA
	goto q
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	cU = *(*float64)(unsafe.Add(a, uint32(p)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bo
	R = bq
	am = bp
	aW = cU
	aX = cV
	goto Q
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = az
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ay
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 28
	aA = 0
	goto e
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto S
T:
	bz = m.G0
	an = bz - 16
	m.G0 = an
	ae = *(*float64)(unsafe.Add(a, uint32(R+8)))
	T = base.F64_eq(ae, ae)
	r = an
	g = ae
	goto U
V:
	if T == 0 {
		goto ae
	}
	if base.F64_eq(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cW = Fn5990(m, g, r+8)
	a = m.M
	b = m.StepsLeft
	ap = 0
	aq = base.B2i32(q&1 == ap)
	if aq == ap {
		goto ag
	}
	cX = *(*float64)(unsafe.Add(a, uint32(r)+8))
	U = aq
	af = cX
	N = cW
	goto W
ae:
	j = 2
	goto b
af:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ah
	}
	ao = 3
ai:
	j = ao
	goto b
ah:
	ao = -1
	goto ai
ag:
	ar = 1
	aY = base.F64_convert_i32_s(q >> (uint(ar) % 32))
	if base.F64_gt(aY, g) != 0 {
		goto aj
	}
	as = ar
ak:
	if base.F64_gt(g, aY) != 0 {
		goto al
	}
	at = as
am:
	j = at
	goto b
aj:
	as = 3
	goto ak
al:
	at = -1
	goto am
X:
	m.StepsLeft = b - 1
	bC = Fn385(m, af)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ay = U
		az = 0
		goto f
	}
	D = bC
	goto Y
Z:
	m.StepsLeft = b - 1
	bF = Fn390(m, q, D)
	a = m.M
	b = m.StepsLeft
	av = 1
	bG = m.G1
	if bG == av {
		ay = D
		az = av
		goto f
	}
	s = bF
	goto aa
ab:
	if base.F64_eq(N, float64(0)) != 0 {
		j = s
		goto b
	}
	if s != 1 {
		j = s
		goto b
	}
	if base.F64_lt(N, float64(0)) != 0 {
		goto an
	}
	aw = -1
ao:
	ax = aw
	goto ac
an:
	aw = 3
	goto ao
ad:
	m.G0 = r + 16
	aA = j
	goto e
r:
	if u&1 == 0 {
		aT = u
		goto N
	}
	m.StepsLeft = b
	return 1 - u&-2
t:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = base.B2i32(aC&31 != 4)
	if aC&31 != 4 {
		d = v
		E = bV
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(v+8)))
	if base.F64_ne(C, C) != 0 {
		goto ap
	}
	if base.F64_eq(e, C) != 0 {
		goto aq
	}
	if base.F64_gt(e, C) != 0 {
		goto ar
	}
	if base.F64_lt(e, C) != 0 {
		goto as
	}
	aD = 2
at:
	m.StepsLeft = b
	return aD
ap:
	m.StepsLeft = b
	return 2
aq:
	m.StepsLeft = b
	return 1
ar:
	m.StepsLeft = b
	return 3
as:
	aD = -1
	goto at
u:
	F = E
	goto v
w:
	if F != 0 {
		w = d
		ab = F
		ac = o
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, _consts[55]))
	G = bY
	goto x
y:
	aE = bZ
	goto z
A:
	V = G
	W = o
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 1) != 0 {
		goto av
	}
	k = V
aw:
	b3 = m.G1
	if b3 == 0 {
		goto ax
	}
	aH = W
ay:
	H = k
	l = aH
	goto B
av:
	m.StepsLeft = b - 1
	b1 = Fn4342(m, 16885275, 9)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b2 = m.G1
	if b2 == aF {
		x = d
		y = V
		z = W
		A = aF
		goto a
	}
	k = b1
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[55])) = k
	aG = base.B2i32(k == 0)
	if k == 0 {
		V = k
		W = aG
		goto au
	}
	aH = aG
	goto ay
C:
	X = 0
	b5 = m.G1
	if b5 == 2 {
		goto az
	}
	J = d
	Y = H
	Z = X
	aa = X
aA:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aB
	}
	aI = X
aC:
	if base.B2i32(ce == 0)|base.B2i32(aI == 0) != 0 {
		goto aD
	}
	aK = J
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
		x = d
		y = H
		z = l
		A = 2
		goto a
	}
	f = aL
	goto D
az:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	cb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ca
	Y = cb
	Z = cc
	aa = cd
	goto aA
aG:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aJ
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aa
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aL = 0
	goto g
aB:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto aC
aD:
	aJ = 0
	m.StepsLeft = b - 1
	cm = Fn4928(m, J, Y, Z, aa, 10, aJ)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aG
	}
	aK = cm
	goto aE
aF:
	aL = aK
	goto g
E:
	aM = l
	goto F
G:
	aN = cz
	goto H
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto aH
	}
	L = d
aI:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
	aQ = L
	goto J
aH:
	m.StepsLeft = b - 1
	cC = Fn355(m, f, h, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		x = d
		y = f
		z = l
		A = 3
		goto a
	}
	L = cC
	goto aI
aJ:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aK
	}
	aO = (L ^ -1) >> 31
aL:
	aP = 1
	m.StepsLeft = b
	return aO<<(uint(aP)%32) | aP
aK:
	aO = base.B2i32(L <= 0)
	goto aL
K:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aM
	}
	aR = -1
aN:
	m.StepsLeft = b
	return aR
aM:
	aR = 3
	goto aN
L:
	m.StepsLeft = b - 1
	cH = Fn2641(m, h, w)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = w
		y = ab
		z = ac
		A = 4
		goto a
	}
	aS = cH
	goto M
O:
	m.StepsLeft = b
	return aT
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, be, bf, bg, bh, bi, r, bj, bk, bl, bm, s, t, av, aw, bn int32
	var bo, bp, bq, br, bs, bt, g, bu, bv, ax, I, d, bw, ay, az, J int32
	var K, V, W, bx, aA, X, by, bz, bA, bB, bC, Y, bD, bE, bF, u int32
	var aB, aC, bG, bH, bI, bJ, bK, bL, bM, Z, bN, bO, bP, L, aa, bQ int32
	var aD, bR, bS, e, bT, bU, bV, aE, bW, bX, aF, aG, ab, aH, bY, aI int32
	var aJ, aK, aL, bZ, b0, b1, b2, b3, b4, ac, b5, b6, b7, aM, b8, ad int32
	var b9, i, c, aN, ca, v, cb, cc, p, cd, N, ce, ae, cf, cg, ch int32
	var ci, cj, af, ck, cl, cm, w, aO, aP, cn, co, cp, cq, cr, cs, ct int32
	var ag, cu, cv, cw, O, ah, cx, aQ, cy, cz, f, cA, cB, cC, aR, cD int32
	var cE, aS, aT, ai, aU, cF, aV, aW, aX, aY, cG, cH, cI, cJ, cK, cL int32
	var aj, cM, cN, cO, aZ, a0, cP, P, cQ, cR, cS, ak, cT, Q, al, cU int32
	var cV, cW, R, x, cX, a1, cY, cZ, c0, c1, c2, y, c3, c4, c5, c6 int32
	var c7, am, an, ao, ap, a2, c8, c9, da, db, dc, dd, de, a3, df, aq int32
	var a4, dg, a5, a6, ar, as, dh, a7, S, a8, di, dj, a9, dk, dl, dm int32
	var dn, do, dp, dq, z, dr, ds, dt, ba, du, q, dv, bb, at, dw, dx int32
	var dy, A, B, C, dz, T, D, dA, dB, dC, dD, dE, au, dF, bc, dG int32
	var dH, bd, E, dI, j, k, l, n, dJ, dK, dL, dM, dN, dO, F, dP int32
	var dQ, dR int32
	var dS, h, dT, G, H, o float64
	U = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	s = l0
	t = l1
	av = U
	aw = U
	h = float64(0)
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	g = U
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	I = av
	d = aw
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	K = s
	V = t
	W = I
p:
	bx = m.G1
	aA = 0
	if base.B2i32(bx == aA)|base.B2i32(g == aA) != 0 {
		goto q
	}
	ad = V
r:
	b9 = m.G1
	if b9 == 0 {
		E = ad
		goto b
	}
	i = K
	c = ad
	aN = W
s:
	ca = m.G1
	if ca != 0 {
		goto t
	}
	v = base.B2i32(c == 0)
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	p = v
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	N = i
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	P = N
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	ak = c
C:
	cT = m.G1
	if cT == 0 {
		E = ak
		goto b
	}
	Q = P
	al = ak
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	R = al
	x = p
	G = h
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	q = R
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	at = Q
J:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	dy = m.G1
	if dy == 0 {
		E = q
		goto b
	}
	A = at
	B = q
	C = x
	H = G
c:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	T = A
	D = B
N:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	au = T
R:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	bd = D
T:
	E = bd
b:
	dI = m.G1
	if dI == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = *(*float64)(unsafe.Add(a, uint32(r)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bj
	t = bm
	av = bk
	aw = bl
	h = dS
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = n
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = o
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	m.StepsLeft = b
	return 0
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	g = bt
	goto l
m:
	bv = m.G0
	ax = bv - 16
	m.G0 = ax
	I = base.B2i32(t&1 == 0)
	d = ax
	goto n
o:
	if I != 0 {
		i = s
		c = t
		aN = I
		goto s
	}
	ay = t - 1
	az = base.B2i32(0 < ay)
	J = s - ay
	if az == base.B2i32(J < s) {
		E = J
		goto b
	}
	K = J>>1 ^ -2147483648
	V = J
	W = az
	goto p
q:
	X = 0
	by = m.G1
	if by == 2 {
		goto V
	}
	u = K
	aB = X
	aC = X
W:
	bG = m.G1
	if bG == 2 {
		goto X
	}
	Z = X
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
	L = aB
	aa = aC
aa:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(Z == aD) != 0 {
		goto ab
	}
	e = L
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
ae:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(Z == 1) != 0 {
		goto af
	}
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		j = K
		k = V
		l = W
		o = h
		n = 0
		goto a
	}
	ad = aM
	goto r
V:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	u = bD
	aB = bF
	aC = bE
	goto W
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aL
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aM = 0
	goto d
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Z = bM
	goto Y
Z:
	bO = *(*int32)(unsafe.Add(a, _consts[33]))
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	L = bP
	aa = bO
	goto aa
ab:
	m.StepsLeft = b - 1
	bR = Fn1440(m, L, aa, 10, 20)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aK = L
		aL = 0
		goto e
	}
	e = bR
	goto ac
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&-253953 | 57344
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bW = m.G1
	if bW == aE {
		aK = e
		aL = aE
		goto e
	}
	goto ag
ah:
	aF = u >> 31
	aG = aF ^ u - aF
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab&16384 != 0 {
		goto ai
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aG
	aI = ab
	aJ = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aJ
	if u < 0 {
		goto ak
	}
al:
	aM = e
	goto d
ai:
	aH = ab&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	aI = aH
	aJ = aG
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI & -8193
	goto al
t:
	v = aN
	goto u
v:
	if v != 0 {
		A = i
		B = c
		C = v
		H = h
		goto c
	}
	if c&2 != 0 {
		A = i
		B = c
		C = v
		H = h
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	p = cc&31 - 4
	goto w
x:
	switch p {
	case 0:
		Q = i
		al = c
		goto D
	default:
		A = i
		B = c
		C = p
		H = h
		goto c
	case 6:
	}
	N = i >> 1
	goto y
z:
	ae = 0
	cf = m.G1
	if cf == 2 {
		goto am
	}
	w = N
	aO = ae
	aP = ae
an:
	cn = m.G1
	if cn == 2 {
		goto ao
	}
	ag = ae
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	O = aO
	ah = aP
ar:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(ag == aQ) != 0 {
		goto as
	}
	f = O
at:
	cA = m.G1
	if cA == 0 {
		goto au
	}
av:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ag == 1) != 0 {
		goto aw
	}
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		j = N
		k = c
		l = p
		o = h
		n = a0
		goto a
	}
	P = aZ
	goto A
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = ck
	aO = cm
	aP = cl
	goto an
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aY
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aZ = 0
	goto f
ao:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ag = ct
	goto ap
aq:
	cv = *(*int32)(unsafe.Add(a, _consts[33]))
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	O = cw
	ah = cv
	goto ar
as:
	m.StepsLeft = b - 1
	cy = Fn1440(m, O, ah, 10, 20)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aX = O
		aY = 0
		goto g
	}
	f = cy
	goto at
au:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cB&-253953 | 57344
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cD = m.G1
	if cD == aR {
		aX = f
		aY = aR
		goto g
	}
	goto ax
ay:
	aS = w >> 31
	aT = aS ^ w - aS
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai&16384 != 0 {
		goto az
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aT
	aV = ai
	aW = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aW
	if w < 0 {
		goto aB
	}
aC:
	aZ = f
	goto f
az:
	aU = ai&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = aU
	aW = aT
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(f))) = aV & -8193
	goto aC
B:
	m.StepsLeft = b - 1
	cR = Fn402(m, P, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = P
		k = c
		l = p
		o = h
		n = 2
		goto a
	}
	ak = cR
	goto C
E:
	dT = *(*float64)(unsafe.Add(a, uint32(al+8)))
	cV = *(*int32)(unsafe.Add(a, _consts[12]))
	cW = *(*int32)(unsafe.Add(a, _consts[7]))
	R = cW
	x = cV
	G = dT
	goto F
G:
	a1 = 0
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	am = R
	an = x
	ao = 4
	ap = 16
	a2 = a1
aE:
	c8 = m.G1
	if c8 == 2 {
		goto aF
	}
	a3 = a1
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	ar = am
	as = a2
aI:
	dh = m.G1
	a7 = 0
	if base.B2i32(dh == a7)|base.B2i32(a3 == a7) != 0 {
		goto aJ
	}
	a9 = ar
aK:
	dk = m.G1
	if dk == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		j = Q
		k = R
		l = x
		o = G
		n = 3
		goto a
	}
	q = ba
	goto H
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	am = c3
	an = c4
	ao = c5
	ap = c6
	a2 = c7
	goto aE
aM:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = S
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = as
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	ba = 0
	goto h
aF:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a3 = de
	goto aG
aH:
	aq = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if aq != 0 {
		goto aN
	}
	a5 = aq
	a6 = 0
aO:
	ar = a5
	as = a6
	goto aI
aN:
	a4 = aq + 12
	dg = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = a4
	a6 = dg
	goto aO
aJ:
	S = 0
	a8 = 1
	m.StepsLeft = b - 1
	di = Fn1438(m, as, an, ao, S, S, S, a8, ap)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == a8 {
		goto aM
	}
	a9 = di
	goto aK
aL:
	ba = a9
	goto h
I:
	bb = Q >> 1
	*(*float64)(unsafe.Add(a, uint32(q+8))) = base.F64_sub(base.F64_convert_i32_s(bb), G)
	at = bb
	goto J
K:
	m.StepsLeft = b - 1
	Fn4765(m, q)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = at
		k = q
		l = x
		o = G
		n = 4
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	T = d + 12
	D = d + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn2639(m, T, D)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = T
		k = D
		l = C
		o = H
		n = 5
		goto a
	}
	goto P
Q:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = dE
	goto R
S:
	bc = 1
	m.StepsLeft = b - 1
	dG = Fn5050(m, au, 45, bc, d)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bc {
		j = au
		k = D
		l = C
		o = H
		n = 6
		goto a
	}
	bd = dG
	goto T
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return E
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, c, d, T, k, aM int32
	var aN, aO, aP, aQ, aR, aS, l, aT, u, aU, U, V, v, aV, W, aW int32
	var f, aX, aY, X, aZ, a0, H, a1, Y, w, a2, Z, a3, a4, a5, a6 int32
	var a7, n, a8, a9, ba, o, I, aa, bb, bc, bd, be, bf, bg, bh, J int32
	var bi, bj, ab, K, p, bk, ac, ad, ae, af, ag, ah, L, bl, ai, bm int32
	var bn, x, bo, bp, aj, bq, q, br, ak, al, g, bs, am, an, bt, bu int32
	var bv, bw, bx, by, r, bz, bA, bB, ao, ap, bC, N, bD, aq, h, s int32
	var bE, bF, bG, O, bH, i, ar, bI, j, P, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, as, bR, bS, y, Q, bT, bU, bV, bW, bX, bY, bZ, b0, at int32
	var au, b1, b2, av, b3, b4, b5, b6, b7, b8, b9, aw, ca, cb, cc, ax int32
	var cd, ay, z, ce, A, B, C, D, cf, cg, ch, ci, cj, ck, E, cl int32
	var cm, cn int32
	var az, co, cp, aA, aB, R, e, cq, aC, cr, S, F float64
	G = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	d = l1
	T = G
	k = G
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	l = G
k:
	aT = m.G1
	if aT != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	v = u
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	f = v
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
s:
	aY = m.G1
	X = 0
	if base.B2i32(aY == X)|base.B2i32(l == X) != 0 {
		goto t
	}
	H = c
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	w = H
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	N = w
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	h = N
	s = f
c:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	O = h
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	i = O
	ar = s
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	j = ar
	P = k
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	ay = j
J:
	z = ay
d:
	ce = m.G1
	if ce == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aI
	d = aL
	T = aJ
	k = aK
	goto i
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = D
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto k
l:
	u = T
	goto m
n:
	if u != 0 {
		i = c
		ar = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	U = 1
	if d>>(uint(U)%32) <= c>>(uint(U)%32) {
		goto L
	}
	V = 0
M:
	m.StepsLeft = b
	return V
L:
	V = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	W = d & 2
	if W != 0 {
		h = c
		s = W
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aW&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	aZ = Fn390(m, d, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		A = c
		B = f
		C = k
		D = 0
		goto b
	}
	H = aZ
	goto u
v:
	if H != 3 {
		goto N
	}
	Y = 0
O:
	m.StepsLeft = b
	return Y
N:
	Y = 6
	goto O
x:
	Z = 0
	az = float64(0)
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	o = w
	I = d
	aa = Z
	aA = az
	aB = az
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	J = Z
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	K = I
	p = aa
	e = aA
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	L = K
	S = e
	F = aB
W:
	bl = m.G1
	ai = 0
	if base.B2i32(bl == ai)|base.B2i32(J == ai) != 0 {
		goto X
	}
	x = L
Y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(J == 1) != 0 {
		goto Z
	}
	q = x
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	al = q
ac:
	g = al
a:
	bs = m.G1
	if bs == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 1
	bC = m.G1
	if bC == ap {
		A = w
		B = f
		C = k
		D = ap
		goto b
	}
	N = ao
	goto y
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	co = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cp = *(*float64)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a8
	I = ba
	aa = a9
	aA = co
	aB = cp
	goto Q
f:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
	ao = 0
	goto e
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	J = bh
	goto S
T:
	bj = m.G0
	ab = bj - 16
	m.G0 = ab
	R = *(*float64)(unsafe.Add(a, uint32(I+8)))
	K = base.F64_eq(R, R)
	p = ab
	e = R
	goto U
V:
	if K == 0 {
		goto ae
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cq = Fn5990(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = base.B2i32(o&1 == ad)
	if ae == ad {
		goto ag
	}
	cr = *(*float64)(unsafe.Add(a, uint32(p)+8))
	L = ae
	S = cr
	F = cq
	goto W
ae:
	g = 2
	goto a
af:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	ac = 3
ai:
	g = ac
	goto a
ah:
	ac = -1
	goto ai
ag:
	af = 1
	aC = base.F64_convert_i32_s(o >> (uint(af) % 32))
	if base.F64_gt(aC, e) != 0 {
		goto aj
	}
	ag = af
ak:
	if base.F64_gt(e, aC) != 0 {
		goto al
	}
	ah = ag
am:
	g = ah
	goto a
aj:
	ag = 3
	goto ak
al:
	ah = -1
	goto am
X:
	m.StepsLeft = b - 1
	bm = Fn385(m, S)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		am = L
		an = 0
		goto f
	}
	x = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	bp = Fn390(m, o, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bq = m.G1
	if bq == aj {
		am = x
		an = aj
		goto f
	}
	q = bp
	goto aa
ab:
	if base.F64_eq(F, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto an
	}
	ak = -1
ao:
	al = ak
	goto ac
an:
	ak = 3
	goto ao
ad:
	m.G0 = p + 16
	ao = g
	goto e
z:
	if N&-3 == 1 {
		goto ap
	}
	aq = 0
aq:
	m.StepsLeft = b
	return aq
ap:
	aq = 6
	goto aq
A:
	m.StepsLeft = b - 1
	bF = Fn2642(m, h, d, 139)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		A = h
		B = s
		C = k
		D = 2
		goto b
	}
	O = bF
	goto B
C:
	m.StepsLeft = b
	return O
E:
	j = 2
	P = base.B2i32(i == 0)
	goto F
G:
	if P != 0 {
		z = j
		goto d
	}
	if i&2 != 0 {
		z = j
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if bK&31 != 10 {
		z = j
		goto d
	}
	goto H
I:
	bM = m.G1
	if bM == 2 {
		goto ar
	}
	y = i
	Q = d
as:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto at
	}
	at = 0
au:
	if base.B2i32(bT == 0)|base.B2i32(at == 0) != 0 {
		goto av
	}
	av = y
aw:
	b3 = m.G1
	if b3 == 0 {
		ax = av
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		A = i
		B = j
		C = P
		D = 3
		goto b
	}
	ay = ax
	goto J
ar:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	bS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	y = bR
	Q = bS
	goto as
ax:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = Q
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	ax = 0
	goto g
at:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto au
av:
	au = 1
	m.StepsLeft = b - 1
	b1 = Fn393(m, y, Q, au)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == au {
		goto ax
	}
	av = b1
	goto aw
K:
	m.StepsLeft = b
	return z
}
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, T, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, U, V, v, aW, W, aX int32
	var f, aY, aZ, X, a0, a1, I, a2, Y, w, a3, Z, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, J, aa, bc, bd, be, bf, bg, bh, bi, K int32
	var bj, bk, ab, L, p, bl, ac, ad, ae, af, ag, ah, N, bm, ai, bn int32
	var bo, x, bp, bq, aj, br, q, bs, ak, al, g, bt, am, an, bu, bv int32
	var bw, bx, by, bz, r, bA, bB, bC, ao, ap, bD, y, bE, aq, ar, as int32
	var h, s, bF, bG, bH, O, bI, i, at, bJ, j, P, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, au, bS, bT, z, Q, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, av, b2, b3, aw, b4, b5, b6, b7, b8, b9, ca, ax, cb, cc, cd int32
	var ay, ce, az, A, cf, B, C, D, E, cg, ch, ci, cj, ck, cl, F int32
	var cm, cn, co int32
	var aA, cp, cq, aB, aC, R, e, cr, aD, cs, S, G float64
	H = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	T = H
	k = H
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = H
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(l == X) != 0 {
		goto t
	}
	I = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = I
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	y = w
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	h = y
	s = f
c:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	O = h
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	i = O
	at = s
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	j = at
	P = k
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	A = az
d:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	T = aK
	k = aL
	goto i
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = E
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto k
l:
	u = T
	goto m
n:
	if u != 0 {
		i = c
		at = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	U = 1
	if c>>(uint(U)%32) <= d>>(uint(U)%32) {
		goto L
	}
	V = 0
M:
	m.StepsLeft = b
	return V
L:
	V = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	W = d & 2
	if W != 0 {
		h = c
		s = W
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn390(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		B = c
		C = f
		D = k
		E = 0
		goto b
	}
	I = a0
	goto u
v:
	if I != -1 {
		goto N
	}
	Y = 0
O:
	m.StepsLeft = b
	return Y
N:
	Y = 6
	goto O
x:
	Z = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	J = d
	aa = Z
	aB = aA
	aC = aA
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	K = Z
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = J
	p = aa
	e = aB
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	S = e
	G = aC
W:
	bm = m.G1
	ai = 0
	if base.B2i32(bm == ai)|base.B2i32(K == ai) != 0 {
		goto X
	}
	x = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
	q = x
aa:
	bs = m.G1
	if bs == 0 {
		goto ab
	}
	al = q
ac:
	g = al
a:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 1
	bD = m.G1
	if bD == ap {
		B = w
		C = f
		D = k
		E = ap
		goto b
	}
	y = ao
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cp = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cq = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	J = bb
	aa = ba
	aB = cp
	aC = cq
	goto Q
f:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	ao = 0
	goto e
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	K = bi
	goto S
T:
	bk = m.G0
	ab = bk - 16
	m.G0 = ab
	R = *(*float64)(unsafe.Add(a, uint32(J+8)))
	L = base.F64_eq(R, R)
	p = ab
	e = R
	goto U
V:
	if L == 0 {
		goto ae
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cr = Fn5990(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = base.B2i32(o&1 == ad)
	if ae == ad {
		goto ag
	}
	cs = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ae
	S = cs
	G = cr
	goto W
ae:
	g = 2
	goto a
af:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ah
	}
	ac = 3
ai:
	g = ac
	goto a
ah:
	ac = -1
	goto ai
ag:
	af = 1
	aD = base.F64_convert_i32_s(o >> (uint(af) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto aj
	}
	ag = af
ak:
	if base.F64_gt(e, aD) != 0 {
		goto al
	}
	ah = ag
am:
	g = ah
	goto a
aj:
	ag = 3
	goto ak
al:
	ah = -1
	goto am
X:
	m.StepsLeft = b - 1
	bn = Fn385(m, S)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		am = N
		an = 0
		goto f
	}
	x = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn390(m, o, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		am = x
		an = aj
		goto f
	}
	q = bq
	goto aa
ab:
	if base.F64_eq(G, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto an
	}
	ak = -1
ao:
	al = ak
	goto ac
an:
	ak = 3
	goto ao
ad:
	m.G0 = p + 16
	ao = g
	goto e
z:
	aq = 6
	if y == 1 {
		goto ap
	}
	ar = 0
aq:
	if y == -1 {
		goto ar
	}
	as = ar
as:
	m.StepsLeft = b
	return as
ap:
	ar = aq
	goto aq
ar:
	as = aq
	goto as
A:
	m.StepsLeft = b - 1
	bG = Fn2642(m, h, d, 138)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		B = h
		C = s
		D = k
		E = 2
		goto b
	}
	O = bG
	goto B
C:
	m.StepsLeft = b
	return O
E:
	j = 2
	P = base.B2i32(i == 0)
	goto F
G:
	if P != 0 {
		A = j
		goto d
	}
	if i&2 != 0 {
		A = j
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if bL&31 != 10 {
		A = j
		goto d
	}
	goto H
I:
	bN = m.G1
	if bN == 2 {
		goto at
	}
	z = i
	Q = d
au:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto av
	}
	av = 0
aw:
	if base.B2i32(bU == 0)|base.B2i32(av == 0) != 0 {
		goto ax
	}
	aw = z
ay:
	b4 = m.G1
	if b4 == 0 {
		ay = aw
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = m.G1
	if ce == 1 {
		B = i
		C = j
		D = P
		E = 3
		goto b
	}
	az = ay
	goto J
at:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = bS
	Q = bT
	goto au
az:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = z
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	ay = 0
	goto g
av:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	av = b1
	goto aw
ax:
	m.StepsLeft = b - 1
	b2 = Fn393(m, z, Q, 3)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto az
	}
	aw = b2
	goto ay
K:
	m.StepsLeft = b
	return A
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, W, X, Y, Z, aa, x, ab, ac, ad, h, j, g, ae, af, ag int32
	var ah, ai, aj, ak, c, al, I, am, an, J, ao, K, L, ap, aq, y int32
	var ar, N, as, O, o, k, at, p, au, av, P, aw, z, ax, q, ay int32
	var az, aA, r, aB, aC, aD, A, aE, i, n, aF, aG, Q, aH, aI, aJ int32
	var B, aK, R, aL, S, s, l, aM, t, aN, aO, aP, C, aQ, u, aR int32
	var aS, aT, v, aU, aV, aW, D, aX, w, E, aY, T, aZ, a0, F, U int32
	var a1, V, a2, a3, d, e, f, a4, a5, a6, a7, a8, a9, G, ba, bb int32
	var bc int32
	var bd int64
	H = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	h = l0
	j = l1
	g = l2
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = H
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	I = H
g:
	am = m.G1
	if am == 0 {
		goto h
	}
i:
	an = m.G1
	if h != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	N = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	o = N
	k = j
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	p = o
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	z = p
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	q = z
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	r = q
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	A = r
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	i = A
	n = k
A:
	aF = m.G1
	if base.B2i32(aF == 0)&base.B2i32(2 <= uint32(i)) != 0 {
		F = i
		U = n
		goto B
	}
	aG = m.G1
	if i != 0 {
		goto C
	}
	Q = 1
D:
	if Q != 0 {
		goto E
	}
	R = i
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	s = R
	l = n
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(c == 5) != 0 {
		goto K
	}
	C = t
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	u = C
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(c == 6) != 0 {
		goto O
	}
	v = u
P:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 7) != 0 {
		goto Q
	}
	D = v
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = D
	E = l
T:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(c == 8) != 0 {
		goto U
	}
V:
	a0 = m.G1
	if a0 == 0 {
		goto W
	}
	F = w
	U = E
B:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(c == 9) != 0 {
		goto X
	}
Y:
	a3 = m.G1
	if a3 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h = ab
	j = ac
	g = ad
	goto c
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return 0
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = ak
	goto e
f:
	bd = *(*int64)(unsafe.Add(a, uint32(g+8)))
	I = base.B2i32(0 <= bd)
	goto g
h:
	if I != 0 {
		i = h
		n = j
		goto A
	}
	if 2 <= uint32(h) {
		w = h
		E = j
		goto T
	}
	goto i
j:
	J = an
	goto k
l:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(c == K) != 0 {
		goto aa
	}
	y = h
ab:
	ar = m.G1
	if ar == 0 {
		goto ac
	}
	N = y
	goto m
aa:
	L = 0
	m.StepsLeft = b - 1
	ap = Fn2670(m, g, L)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		d = h
		e = j
		f = L
		goto a
	}
	y = ap
	goto ab
ac:
	m.StepsLeft = b
	return y
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	o = O
	k = base.B2i32(O&1 == 0)
	goto o
p:
	if k != 0 {
		q = o
		goto u
	}
	p = o >> 1
	goto q
r:
	m.StepsLeft = b - 1
	av = Fn2670(m, g, p)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		d = p
		e = k
		f = P
		goto a
	}
	z = av
	goto s
t:
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	az = Fn2657(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		d = q
		e = k
		f = 2
		goto a
	}
	r = az
	goto w
x:
	m.StepsLeft = b - 1
	aC = Fn2670(m, g, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		d = r
		e = k
		f = 3
		goto a
	}
	A = aC
	goto y
z:
	m.StepsLeft = b
	return A
C:
	Q = aG
	goto D
E:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	B = i
ae:
	aK = m.G1
	if aK == 0 {
		goto af
	}
	R = B
	goto F
ad:
	m.StepsLeft = b - 1
	aI = Fn2663(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		d = i
		e = n
		f = 4
		goto a
	}
	B = aI
	goto ae
af:
	m.StepsLeft = b
	return B
G:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	s = S
	l = base.B2i32(S&1 == 0)
	goto H
I:
	if l != 0 {
		u = s
		goto N
	}
	t = s >> 1
	goto J
K:
	m.StepsLeft = b - 1
	aO = Fn2663(m, g, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		d = t
		e = l
		f = 5
		goto a
	}
	C = aO
	goto L
M:
	m.StepsLeft = b
	return C
O:
	m.StepsLeft = b - 1
	aS = Fn2657(m, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		d = u
		e = l
		f = 6
		goto a
	}
	v = aS
	goto P
Q:
	m.StepsLeft = b - 1
	aV = Fn2663(m, g, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = v
		e = l
		f = 7
		goto a
	}
	D = aV
	goto R
S:
	m.StepsLeft = b
	return D
U:
	T = 1
	m.StepsLeft = b - 1
	Fn4903(m, w, 0, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == T {
		d = w
		e = E
		f = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 1
	m.StepsLeft = b - 1
	Fn4903(m, F, 0, V)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == V {
		d = F
		e = U
		f = 9
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aP, aQ, aR, aS, aT, G, aU, aV, aW, d, c, ak, aX, aY, aZ int32
	var a0, a1, a2, a3, w, a4, h, a5, H, l, n, al, am, a6, a7, an int32
	var o, a8, a9, ba, bb, bc, p, bd, be, bf, bg, bh, e, ao, ap, I int32
	var J, bi, bj, bk, bl, bm, bn, bo, x, bp, aq, y, z, bq, ar, br int32
	var as, bs, bt, f, bu, A, K, B, C, bv, at, au, D, E, bw, av int32
	var bx, by, aw, bz, ax, L, bA, bB, ay, bC, az, aA, N, O, bD, bE int32
	var bF, bG, aB, g, bH, P, Q, R, S, T, bI, bJ, bK, bL, bM, bN int32
	var q, bO, bP, bQ, bR, bS, bT, aC, r, bU, U, aD, bV, aE, V, bW int32
	var W, X, aF, s, aG, aH, Y, aI, t, Z, aa, i, aJ, ab, u, F int32
	var aK, aL, aM, aN, bX, j, k, bY, aO, bZ, b0, ac, ad, b1, b2, ae int32
	var b3, b4, b5, af, ag, ah, ai, b6, b7, b8, b9, ca, cb, aj, cc, cd int32
	var ce int32
	v = 0
	aP = m.G1
	if aP == 2 {
		goto n
	}
	d = l0
	c = l1
	ak = v
o:
	aX = m.G1
	if aX == 2 {
		goto p
	}
	w = v
q:
	a4 = m.G1
	if a4 != 0 {
		goto r
	}
	h = base.B2i32(d == c)
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	n = h
	al = v
	am = v
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
w:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(w == an) != 0 {
		goto x
	}
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	aC = n
A:
	r = aC
f:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	aK = c
	aL = r
C:
	aM = aK
	aN = aL
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	j = aM
	k = aN
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
G:
	b0 = m.G1
	if b0 == 0 {
		goto H
	}
	ac = j
	ad = k
g:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ae = d
J:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 2) != 0 {
		goto K
	}
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d = aU
	c = aV
	ak = aW
	goto o
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	m.StepsLeft = b
	return 0
p:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto q
r:
	h = ak
	goto s
t:
	if h != 0 {
		aM = c
		aN = h
		goto D
	}
	if d == 0 {
		j = c
		k = h
		goto b
	}
	if d&3 != 0 {
		j = c
		k = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	l = H & 31
	if l == 27 {
		j = c
		k = l
		goto b
	}
	if H&2048 != 0 {
		j = c
		k = l
		goto b
	}
	n = l
	al = base.B2i32(l != 5)
	am = H
	goto u
v:
	if al != 0 {
		r = n
		goto f
	}
	if am&49152 == 0 {
		r = n
		goto f
	}
	goto w
x:
	o = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	e = d
	ao = o
	ap = o
	I = o
	J = o
O:
	bi = m.G1
	if bi == 2 {
		goto P
	}
	x = o
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	y = ao
	z = ap
S:
	bq = m.G1
	if z != 0 {
		goto T
	}
	ar = 1
U:
	if ar == 0 {
		g = y
		goto a
	}
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(x == as) != 0 {
		goto V
	}
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	A = y
	K = z
	B = I
	C = J
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	D = A
	E = K
aa:
	bw = m.G1
	if E != 0 {
		goto ab
	}
	av = 1
ac:
	if av != 0 {
		goto ad
	}
	L = D
ae:
	bA = m.G1
	if bA == 0 {
		goto af
	}
	az = L
	aA = E
ag:
	N = az
	O = aA
ah:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(x == 2) != 0 {
		goto ai
	}
aj:
	bF = m.G1
	if bF == 0 {
		goto ak
	}
	aB = N
al:
	g = aB
a:
	bH = m.G1
	if bH == 0 {
		goto am
	}
h:
	bR = m.G1
	if bR == 1 {
		af = d
		ag = c
		ah = n
		ai = 0
		goto d
	}
	goto y
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = bd
	ao = bh
	ap = be
	I = bg
	J = bf
	goto O
e:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = T
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = R
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	goto h
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	x = bo
	goto Q
R:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aq
	z = base.B2i32(aq&1074321408 == 0)
	goto S
T:
	ar = bq
	goto U
V:
	m.StepsLeft = b - 1
	Fn3983(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		P = y
		Q = z
		R = I
		S = J
		T = 0
		goto e
	}
	goto W
X:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&8192 == 0 {
		g = f
		goto a
	}
	if f&1073745920 == 0 {
		g = f
		goto a
	}
	if e == 0 {
		g = f
		goto a
	}
	if e&3 != 0 {
		g = f
		goto a
	}
	if f&31 == 27 {
		g = f
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = f
	K = 1
	B = base.B2i32(uint32(f&532676608) < 12582912)
	C = bu
	goto Y
Z:
	if B != 0 {
		N = A
		O = K
		goto ah
	}
	at = 127
	au = int32(uint32(A)>>22) & at
	D = au
	E = base.B2i32(au != at)
	goto aa
ab:
	av = bw
	goto ac
ad:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(x == 1) != 0 {
		goto an
	}
	ax = D
ao:
	L = ax
	goto ae
an:
	m.StepsLeft = b - 1
	by = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bz = m.G1
	if bz == aw {
		P = D
		Q = E
		R = B
		S = C
		T = aw
		goto e
	}
	ax = by
	goto ao
af:
	m.StepsLeft = b - 1
	bB = Fn611(m, L)
	a = m.M
	b = m.StepsLeft
	ay = bB + 12
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ay
	aA = bC
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn3975(m, e, C, 0, O)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		P = N
		Q = O
		R = B
		S = C
		T = 2
		goto e
	}
	goto aj
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = bG
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = g & -3145729
	goto h
z:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = bT & 31
	goto A
B:
	U = 0
	aD = base.B2i32(c == U) | base.B2i32(c&3 != U)
	if aD == U {
		goto ap
	}
	aE = 1
	V = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(V) <= 5)&(int32(base.Ui32(int32(43))>>(uint(V)%32))&aE) == 0 {
		W = c&aE | 20
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[56])))
	W = bW
i:
	if W != r {
		ac = c
		ad = r
		goto g
	}
	X = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aF == X {
		Y = X
		goto j
	}
	s = aF
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(s&3 == 0)&base.B2i32(aG&8223 == 8194) != 0 {
		goto k
	}
	if aG&31 == 28 {
		goto k
	}
	Y = s
j:
	if aD == 0 {
		goto ar
	}
	switch c {
	case 0:
		t = 17863916
		goto c
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if c&1 != 0 {
		goto au
	}
	aI = 17865128
av:
	t = aI
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == Z {
		u = Z
		F = aa
		goto l
	}
	i = aa
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(i&3 == 0)&base.B2i32(aJ&8223 == 8194) != 0 {
		goto m
	}
	if aJ&31 == 28 {
		goto m
	}
	u = i
	F = i
l:
	if u != Y {
		ac = u
		ad = F
		goto g
	}
	aK = u
	aL = F
	goto C
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	W = bV & 31
	goto i
ax:
	Y = X
	goto j
k:
	aH = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aH != 0 {
		s = aH
		goto aq
	}
	goto ax
ar:
	t = c + 4
	goto c
at:
	t = 17863912
	goto c
as:
	t = 17863908
	goto c
au:
	aI = 17863836
	goto av
ay:
	u = Z
	F = ab
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ab != 0 {
		i = ab
		goto aw
	}
	goto ay
E:
	m.StepsLeft = b
	return d
F:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bZ = m.G1
	if bZ == aO {
		af = d
		ag = j
		ah = k
		ai = aO
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	ae = b2
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16790390, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		af = ae
		ag = ac
		ah = ad
		ai = 2
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, a2, a3, a4, a5, a6, q, a7, a8, a9, ba, T, e, au, o, bb int32
	var bc, bd, be, bf, bg, bh, d, bi, bj, C, D, c, bk, av, bl, bm int32
	var p, bn, bo, bp, bq, r, E, s, br, U, bs, bt, aw, V, bu, W int32
	var bv, bw, bx, by, bz, X, bA, bB, ax, ay, bC, bD, bE, bF, bG, bH int32
	var bI, Y, bJ, bK, bL, F, Z, bM, az, bN, bO, t, bP, bQ, aA, bR int32
	var bS, aB, aC, bT, bU, bV, bW, bX, bY, aa, bZ, b0, b1, aD, b2, ab int32
	var b3, aE, G, H, b4, b5, u, b6, ac, b7, b8, ad, b9, ca, cb, cc int32
	var cd, ae, ce, cf, aF, aG, cg, ch, ci, cj, ck, cl, cm, af, cn, co int32
	var cp, I, ag, cq, aH, cr, cs, v, ct, cu, aI, cv, cw, aJ, aK, cx int32
	var cy, cz, cA, cB, cC, ah, cD, cE, cF, aL, cG, ai, cH, aj, J, ak int32
	var cI, aM, al, aN, aO, K, w, x, cJ, cK, L, y, cL, cM, cN, z int32
	var cO, cP, cQ, aP, aQ, cR, cS, cT, cU, cV, aR, cW, cX, l, aS, cY int32
	var cZ, c0, c1, c2, c3, c4, am, c5, an, c6, c7, N, c8, aT, c9, da int32
	var ao, db, dc, O, dd, aU, de, df, ap, dg, dh, aV, aW, aX, di, dj int32
	var dk, dl, dm, dn, aY, do, dp, dq, dr, ds, aZ, a0, dt, du, P, dv int32
	var dw, dx, a1, f, dy, g, h, i, j, dz, dA, dB, dC, dD, dE, A int32
	var dF, dG, dH int32
	var dI, n, dJ, Q, dK, aq, ar, dL, R, dM, as, at, B, k float64
	S = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	T = l0
	e = l1
	au = S
	o = S
	n = float64(0)
l:
	bb = m.G1
	if bb == 2 {
		goto m
	}
	d = S
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	D = T
	c = au
p:
	bk = m.G1
	av = 0
	if base.B2i32(bk == av)|base.B2i32(d == av) != 0 {
		goto q
	}
	p = D
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	r = p
	E = e
	s = o
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	Q = n
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	V = E
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	ab = r
B:
	b3 = m.G1
	if b3 == 0 {
		f = ab
		goto b
	}
	aE = ab
	G = V
	H = s
	ar = Q
C:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	u = aE
E:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	R = ar
G:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ai = u
I:
	cH = m.G1
	if cH == 0 {
		f = ai
		goto b
	}
	aj = ai
	J = G
	ak = H
	at = R
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	aN = aj
	aO = ak
L:
	K = aN
	w = J
	x = aO
	B = at
c:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	L = K
	y = w
N:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	z = L
P:
	cO = m.G1
	if cO == 0 {
		goto Q
	}
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		f = z
		goto b
	}
	aZ = z
	a0 = y
U:
	dt = m.G1
	if dt == 0 {
		goto V
	}
	P = aZ
W:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
	a1 = P
Y:
	f = a1
b:
	dy = m.G1
	if dy == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dI = *(*float64)(unsafe.Add(a, uint32(q)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = a7
	e = ba
	au = a8
	o = a9
	n = dI
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = k
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	d = bh
	goto n
o:
	bj = m.G0
	C = bj - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = T
	D = C + 12
	c = C
	goto p
q:
	m.StepsLeft = b - 1
	bl = Fn2862(m, D, e)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = D
		h = e
		i = o
		k = n
		j = 0
		goto a
	}
	p = bl
	goto r
s:
	switch p {
	case 0:
		aj = p
		J = e
		ak = o
		at = n
		goto J
	default:
		K = p
		w = e
		x = o
		B = n
		goto c
	case 4:
		goto aa
	case 5:
	}
	goto t
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = bo
	goto b
u:
	if e != 0 {
		aE = p
		G = e
		H = o
		ar = n
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	E = bq
	s = c + 8
	goto v
w:
	U = 1
	m.StepsLeft = b - 1
	dJ = Fn2859(m, E, U, 0, s)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == U {
		g = r
		h = E
		i = s
		k = n
		j = U
		goto a
	}
	Q = dJ
	goto x
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		f = r
		goto b
	}
	V = aw
	goto z
A:
	W = 0
	bv = m.G1
	if bv == 2 {
		goto ab
	}
	aq = Q
	ax = W
	ay = W
ac:
	bC = m.G1
	if bC == 2 {
		goto ad
	}
	Y = W
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
	F = ax
	Z = ay
ag:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(Y == az) != 0 {
		goto ah
	}
	t = F
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
ak:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Y == 1) != 0 {
		goto al
	}
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b2 = m.G1
	if b2 == 1 {
		g = r
		h = V
		i = s
		k = Q
		j = 2
		goto a
	}
	ab = aD
	goto B
ab:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bz)))
	dK = *(*float64)(unsafe.Add(a, uint32(X)))
	bA = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aq = dK
	ax = bB
	ay = bA
	goto ac
e:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aC
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aq
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aD = 0
	goto d
ad:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto ae
af:
	bK = *(*int32)(unsafe.Add(a, _consts[12]))
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bL
	Z = bK
	goto ag
ah:
	m.StepsLeft = b - 1
	bN = Fn1440(m, F, Z, 4, 16)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aB = F
		aC = 0
		goto e
	}
	t = bN
	goto ai
aj:
	*(*float64)(unsafe.Add(a, uint32(t+8))) = aq
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4765(m, t)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bR = m.G1
	if bR == aA {
		aB = t
		aC = aA
		goto e
	}
	goto am
an:
	aD = t
	goto d
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = b5
	goto E
F:
	ac = 1
	m.StepsLeft = b - 1
	dL = Fn2859(m, u, ac, ac, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ac {
		g = u
		h = G
		i = H
		k = ar
		j = 3
		goto a
	}
	R = dL
	goto G
H:
	ad = 0
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	as = R
	aF = ad
	aG = ad
ap:
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	af = ad
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	I = aF
	ag = aG
at:
	cq = m.G1
	aH = 0
	if base.B2i32(cq == aH)|base.B2i32(af == aH) != 0 {
		goto au
	}
	v = I
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
ax:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(af == 1) != 0 {
		goto ay
	}
az:
	cw = m.G1
	if cw == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		g = u
		h = G
		i = H
		k = R
		j = 4
		goto a
	}
	ai = aL
	goto I
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cd)))
	dM = *(*float64)(unsafe.Add(a, uint32(ae)))
	ce = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	as = dM
	aF = cf
	aG = ce
	goto ap
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aK
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = as
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aL = 0
	goto f
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	af = cm
	goto ar
as:
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	I = cp
	ag = co
	goto at
au:
	m.StepsLeft = b - 1
	cr = Fn1440(m, I, ag, 4, 16)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aJ = I
		aK = 0
		goto g
	}
	v = cr
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(v+8))) = as
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4765(m, v)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cv = m.G1
	if cv == aI {
		aJ = v
		aK = aI
		goto g
	}
	goto az
aA:
	aL = v
	goto f
K:
	if J != 0 {
		K = aj
		w = J
		x = ak
		B = at
		goto c
	}
	aM = 2
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(al == 0)|al&3 != 0 {
		f = aM
		goto b
	}
	aN = aM
	aO = al
	goto L
M:
	if w != 0 {
		aZ = K
		a0 = w
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = cK
	y = c + 4
	goto N
O:
	m.StepsLeft = b - 1
	cM = Fn1160(m, 1749, L, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = L
		h = y
		i = x
		k = B
		j = 5
		goto a
	}
	z = cM
	goto P
Q:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cP == 0 {
		f = z
		goto b
	}
	goto R
S:
	aP = 2
	aQ = 0
	cR = m.G1
	if cR == aP {
		goto aB
	}
	l = aP
	aS = aQ
aC:
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	am = aQ
aE:
	c5 = m.G1
	if c5 != 0 {
		goto aF
	}
	an = base.B2i32(l == 2)
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	N = an
aI:
	c8 = m.G1
	aT = 0
	if base.B2i32(c8 == aT)|base.B2i32(am == aT) != 0 {
		goto aJ
	}
	ao = N
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	O = l
aM:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(am == 1) != 0 {
		goto aN
	}
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	ap = O
h:
	dg = m.G1
	if dg == 0 {
		goto aQ
	}
i:
	dr = m.G1
	if dr == 1 {
		g = z
		h = y
		i = x
		k = B
		j = 6
		goto a
	}
	goto T
aB:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	cX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	l = cW
	aS = cX
	goto aC
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aX
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto i
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	am = c4
	goto aE
aF:
	an = aS
	goto aG
aH:
	if an != 0 {
		ap = l
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[57]))
	N = c7
	goto aI
aJ:
	m.StepsLeft = b - 1
	c9 = Fn2825(m, l, N)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aV = l
		aW = N
		aX = 0
		goto j
	}
	ao = c9
	goto aK
aL:
	if ao != 0 {
		ap = l
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	O = dc
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16915236, 0)
	a = m.M
	b = m.StepsLeft
	aU = 1
	de = m.G1
	if de == aU {
		aV = O
		aW = ao
		aX = aU
		goto j
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dh+60))) = ap
	goto i
V:
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = du
	goto W
X:
	m.StepsLeft = b - 1
	dw = Fn2845(m, P, 4, 16791325, 3393)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = P
		h = a0
		i = x
		k = B
		j = 7
		goto a
	}
	a1 = dw
	goto Y
Z:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
}
func Fn2908(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aM, aN, aO, aP, aQ, q, aR, aS, aT, aU, c, ad, ae, k, aV int32
	var aW, aX, aY, aZ, a0, a1, d, a2, a3, af, a4, r, l, a5, a6, a7 int32
	var ag, ah, ai, G, s, a8, aj, ak, a9, ba, bb, bc, bd, al, be, bf int32
	var j, am, bg, bh, bi, bj, bk, bl, bm, an, bn, t, bo, ao, ap, bp int32
	var n, H, bq, br, u, aq, I, J, bs, ar, bt, bu, v, bv, bw, bx int32
	var by, bz, bA, bB, as, bC, bD, bE, at, bF, e, bG, bH, w, bI, au int32
	var K, bJ, bK, av, bL, o, bM, x, bN, aw, bO, bP, bQ, bR, bS, y int32
	var bT, bU, bV, bW, z, L, N, ax, bX, bY, bZ, b0, b1, b2, b3, ay int32
	var b4, b5, O, b6, az, b7, b8, aA, b9, ca, cb, cc, cd, ce, cf, A int32
	var cg, ch, ci, aB, cj, B, ck, aC, P, cl, cm, cn, Q, co, R, S int32
	var cp, cq, C, cr, cs, ct, aD, T, U, cu, cv, D, cw, cx, cy, E int32
	var V, W, cz, aE, cA, cB, cC, cD, cE, aF, cF, cG, X, aG, cH, cI int32
	var cJ, cK, cL, cM, cN, aH, cO, cP, Y, cQ, Z, aa, cR, aI, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, aJ, c0, c1, c2, c3, c4, ab, aK, aL, c5 int32
	var c6, ac, c7, c8, c9, f, g, h, i, da, db, dc, dd, de, df, F int32
	var dg, dh, di int32
	p = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	c = l0
	ad = p
	ae = p
	k = p
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	d = p
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	r = ad
	l = ae
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	s = r
n:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(d == aj) != 0 {
		goto o
	}
	e = k
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	w = s
r:
	bI = m.G1
	if w != 0 {
		goto s
	}
	au = 1
t:
	if au != 0 {
		goto u
	}
	x = w
v:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	B = x
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	P = B
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	Q = P
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	R = Q
	S = e
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	C = c
F:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	aD = C
	T = R
	U = S
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	D = aD
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	cy = m.G1
	if cy == 0 {
		goto O
	}
	E = D
	V = T
	W = U
P:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	c4 = m.G1
	if c4 == 0 {
		goto S
	}
	ab = E
	aK = V
	aL = W
T:
	c5 = m.G1
	if c5 == 0 {
		goto U
	}
	ac = ab
V:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
X:
	c9 = m.G1
	if c9 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aR
	ad = aU
	ae = aS
	k = aT
	goto h
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = i
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	m.StepsLeft = b
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d = a1
	goto j
k:
	a3 = m.G0
	af = a3 - 16
	m.G0 = af
	a4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = a4
	l = af
	goto l
m:
	if r == 0 {
		goto Z
	}
aa:
	a7 = base.B2i32(c == 0)
	if c == 0 {
		G = a7
		goto d
	}
	ag = c & 3
	if ag != 0 {
		G = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = base.B2i32(ah&8223 == 8194)
	if ah&8223 == 8194 {
		aD = c
		T = ai
		U = k
		goto J
	}
	G = ai
d:
	s = G
	goto n
Z:
	a6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a6 != c {
		R = r
		S = k
		goto D
	}
	goto aa
o:
	ak = 0
	a9 = m.G1
	if a9 == 2 {
		goto ab
	}
	j = c
	am = ak
ac:
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	an = ak
ae:
	bn = m.G1
	if bn != 0 {
		goto af
	}
	t = base.B2i32(j == 0)
ag:
	bo = m.G1
	if bo == 0 {
		goto ah
	}
	J = t
ai:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(an == ar) != 0 {
		goto aj
	}
ak:
	bu = m.G1
	if bu == 0 {
		goto al
	}
	v = J
b:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		f = c
		g = s
		h = k
		i = 0
		goto a
	}
	e = at
	goto p
ab:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	bf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	j = be
	am = bf
	goto ac
an:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = J
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	at = 0
	goto e
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	an = bm
	goto ae
af:
	t = am
	goto ag
ah:
	if t != 0 {
		I = t
		goto c
	}
	ao = j & 3
	if ao != 0 {
		I = ao
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = base.B2i32(ap&31 != 2)
	if ap&31 != 2 {
		I = bp
		goto c
	}
	n = j
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	if n&3 == H {
		goto ap
	}
aq:
	br = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	u = br
ar:
	if u != 0 {
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aq != 0 {
		n = aq
		goto ao
	}
	v = H
	goto b
c:
	J = I
	goto ai
ap:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if bq&8223 == 8194 {
		u = 0
		goto ar
	}
	goto aq
as:
	if u == -1 {
		v = H
		goto b
	}
	v = u
	goto b
aj:
	m.StepsLeft = b - 1
	Fn1019(m, j, 2)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	at = v
	goto e
q:
	if e == 0 {
		E = c
		V = s
		W = e
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, _consts[59]))
	w = bH
	goto r
s:
	au = bI
	goto t
u:
	K = w
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 1) != 0 {
		goto au
	}
	o = K
av:
	bM = m.G1
	if bM == 0 {
		goto aw
	}
ax:
	x = o
	goto v
au:
	m.StepsLeft = b - 1
	bK = Fn4342(m, 16838438, 8)
	a = m.M
	b = m.StepsLeft
	av = 1
	bL = m.G1
	if bL == av {
		f = c
		g = K
		h = e
		i = av
		goto a
	}
	o = bK
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[59])) = o
	if o == 0 {
		K = o
		goto at
	}
	goto ax
w:
	aw = 0
	bO = m.G1
	if bO == 2 {
		goto ay
	}
	z = c
	L = x
	N = 1
	ax = aw
az:
	bX = m.G1
	if bX == 2 {
		goto aA
	}
	ay = aw
aB:
	b4 = m.G1
	if b4 == 0 {
		goto aC
	}
	O = ax
aD:
	b6 = m.G1
	az = 0
	if base.B2i32(b6 == az)|base.B2i32(ay == az) != 0 {
		goto aE
	}
	aA = z
aF:
	b9 = m.G1
	if b9 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		f = c
		g = x
		h = e
		i = 2
		goto a
	}
	B = aB
	goto x
ay:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bT
	L = bU
	N = bV
	ax = bW
	goto az
aH:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = O
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aB = 0
	goto f
aA:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ay = b3
	goto aB
aC:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	O = b5
	goto aD
aE:
	m.StepsLeft = b - 1
	b7 = Fn4926(m, O, z, L, N)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aH
	}
	aA = b7
	goto aF
aG:
	aB = aA
	goto f
y:
	aC = base.B2i32(B == 0)
	if B == 0 {
		ab = c
		aK = aC
		aL = e
		goto T
	}
	P = aC
	goto z
A:
	m.StepsLeft = b - 1
	cm = Fn2833(m, e, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = c
		g = P
		h = e
		i = 3
		goto a
	}
	Q = cm
	goto B
C:
	m.G0 = l + 16
	m.StepsLeft = b
	return Q
E:
	cq = *(*int32)(unsafe.Add(a, _consts[22]))
	C = cq
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16794364, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = C
		g = R
		h = S
		i = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cv = *(*int32)(unsafe.Add(a, _consts[22]))
	D = cv
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, D, 16794140, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		f = D
		g = T
		h = U
		i = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aE = 0
	cA = m.G1
	if cA == 2 {
		goto aI
	}
	X = E
	aG = aE
aJ:
	cH = m.G1
	if cH == 2 {
		goto aK
	}
	aH = aE
aL:
	cO = m.G1
	if cO == 0 {
		goto aM
	}
	Z = X
	aa = aG
aN:
	cR = m.G1
	aI = 0
	if base.B2i32(cR == aI)|base.B2i32(aH == aI) != 0 {
		goto aO
	}
aP:
	cT = m.G1
	if cT == 0 {
		goto aQ
	}
aR:
	c3 = m.G1
	if c3 == 1 {
		f = E
		g = V
		h = W
		i = 6
		goto a
	}
	goto R
aI:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	X = cF
	aG = cG
	goto aJ
aS:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	goto aR
aK:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aH = cN
	goto aL
aM:
	cP = m.G0
	Y = cP - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = cQ
	aa = Y
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16922110, aa)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = c6
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, ac, 16856700, l)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = ac
		g = aK
		h = aL
		i = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var J, c, P, v, w, K, Q, x, y, bi, bj, bk, bl, bm, bn, bo int32
	var h, bp, as, bq, at, R, br, bs, bt, bu, bv, ag, bw, bx, by, au int32
	var av, aw, bz, bA, bB, bC, bD, bE, bF, S, bG, bH, bI, bJ, L, N int32
	var T, bK, ax, bL, ay, bM, bN, ah, bO, U, bP, bQ, az, bR, z, bS int32
	var aA, ai, bT, bU, bV, aB, bW, aj, ak, al, bX, bY, bZ, b0, b1, b2 int32
	var am, b3, b4, b5, an, b6, ao, b7, aC, aD, d, aE, b8, A, b9, ap int32
	var aF, aG, aH, j, aI, B, aJ, f, C, k, ca, cb, cc, cd, aK, aL int32
	var ce, V, W, cf, cg, aM, ch, X, ci, aN, cj, ck, cl, cm, cn, aO int32
	var co, cp, Y, aP, cq, cr, cs, ct, cu, cv, cw, aQ, cx, cy, Z, aa int32
	var cz, aR, cA, cB, aS, cC, cD, cE, cF, cG, cH, cI, aT, cJ, cK, cL int32
	var aU, cM, O, cN, aV, aq, cO, cP, cQ, ar, cR, cS, D, E, F, G int32
	var H, I, cT, cU, cV, ab, cW, aW, cX, cY, cZ, c0, c1, aX, c2, c3 int32
	var ac, aY, c4, c5, c6, c7, c8, c9, da, aZ, db, dc, ad, ae, dd, a0 int32
	var de, df, a1, dg, dh, di, dj, dk, dl, dm, a2, dn, do, dp, a3, dq int32
	var af, dr, ds, dt, du, dv, l, n, o, p, q, r, s, t, u, dw int32
	var dx, dy, dz, dA, dB, g, dC, dD, dE int32
	_ = dt
	i = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	J = l0
	c = l1
	P = l2
	v = i
	w = i
	K = i
	Q = i
	x = i
	y = i
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	h = i
k:
	bp = m.G1
	if J != 0 {
		goto l
	}
	as = 1
m:
	if as != 0 {
		goto n
	}
	d = J
	aE = Q
o:
	b8 = m.G1
	if b8 != 0 {
		goto p
	}
	A = base.B2i32(c == 0)
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	aG = w
	aH = K
	j = A
	aI = x
	B = y
s:
	aJ = v
	f = aG
	C = aH
	k = aI
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto u
	}
	V = aJ
	W = C
v:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	X = V
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	O = W
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	aq = X
B:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	ar = aq
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	D = ar
	E = f
	F = O
	G = j
	H = k
	I = B
b:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	ab = c
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
	af = E
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 6) != 0 {
		goto L
	}
c:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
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
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = a9
	c = bh
	P = ba
	v = bb
	w = be
	K = bd
	Q = bc
	x = bf
	y = bg
	goto i
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = u
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 36
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto k
l:
	as = bp
	goto m
n:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(h == at) != 0 {
		goto N
	}
	ao = J
O:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	aD = Q
Q:
	d = ao
	aE = aD
	goto o
N:
	R = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	au = R
	av = R
	aw = R
S:
	bz = m.G1
	if bz == 2 {
		goto T
	}
	S = R
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	L = au
	N = av
	T = aw
W:
	bK = m.G1
	if N != 0 {
		goto X
	}
	ax = 1
Y:
	if ax != 0 {
		goto Z
	}
	U = L
aa:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(S == 1) != 0 {
		goto ab
	}
	z = U
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	ai = N
ae:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(S == 2) != 0 {
		goto af
	}
	aB = ai
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		l = J
		n = c
		o = v
		p = w
		q = K
		r = Q
		s = x
		t = y
		u = 0
		goto a
	}
	ao = an
	goto O
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	au = bw
	av = by
	aw = bx
	goto S
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = al
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = T
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	an = 0
	goto d
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	S = bF
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	bI = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	L = bH
	N = base.B2i32(bI == 0)
	T = bJ
	goto W
X:
	ax = bK
	goto Y
Z:
	bL = m.G1
	ay = 0
	if base.B2i32(bL == ay)|base.B2i32(S == ay) != 0 {
		goto ai
	}
	ah = L
aj:
	bO = m.G1
	if bO == 0 {
		goto ak
	}
	U = ah
	goto aa
ai:
	m.StepsLeft = b - 1
	bM = Fn1440(m, T, L, 8199, 8)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aj = L
		ak = N
		al = 0
		goto e
	}
	ah = bM
	goto aj
ak:
	an = ah
	goto d
ab:
	m.StepsLeft = b - 1
	bQ = Fn1440(m, T, U, 7, 20)
	a = m.M
	b = m.StepsLeft
	az = 1
	bR = m.G1
	if bR == az {
		aj = U
		ak = N
		al = az
		goto e
	}
	z = bQ
	goto ac
ad:
	aA = z + 12
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	ai = aA
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aj = z
		ak = ai
		al = 2
		goto e
	}
	aB = bU
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(z+16))) = aB
	an = z
	goto d
P:
	aC = ao + 4
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = aC
	goto Q
p:
	A = aE
	goto q
r:
	if A != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	if c&3 != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 7 {
		D = v
		E = w
		F = ap
		G = A
		H = x
		I = y
		goto b
	}
	aF = 0
	aG = aF
	aH = ap
	j = c + 8
	aI = aF
	B = c + 16
	goto s
u:
	if C&8192 == 0 {
		goto al
	}
	cd = base.B2i32(uint32(int32(uint32(C)>>15)&127) <= uint32(f))
	if uint32(int32(uint32(C)>>15)&127) <= uint32(f) {
		goto c
	}
	aK = j
	aL = cd
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aK+k)))
	V = ce
	W = aL
	goto v
al:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if cb <= f {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = cc
	aL = C
	goto am
w:
	m.StepsLeft = b - 1
	cg = Fn3049(m, V)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		l = d
		n = c
		o = V
		p = f
		q = W
		r = j
		s = k
		t = B
		u = aM
		goto a
	}
	X = cg
	goto x
y:
	aN = 0
	cj = m.G1
	if cj == 2 {
		goto an
	}
	Y = P
	aP = aN
ao:
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	aQ = aN
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
	aa = aP
as:
	cz = m.G1
	aR = 0
	if base.B2i32(cz == aR)|base.B2i32(aQ == aR) != 0 {
		goto at
	}
	aS = Y
au:
	cC = m.G1
	if cC == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		l = d
		n = c
		o = X
		p = f
		q = W
		r = j
		s = k
		t = B
		u = 2
		goto a
	}
	O = aU
	goto z
an:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aO)))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Y = co
	aP = cp
	goto ao
aw:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aa
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aU = 0
	goto f
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aQ = cw
	goto aq
ar:
	cy = m.G0
	Z = cy - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = X
	aa = Z
	goto as
at:
	m.StepsLeft = b - 1
	cA = Fn171(m, 2, aa)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aw
	}
	aS = cA
	goto au
av:
	m.G0 = aa + 16
	aU = aS
	goto f
A:
	aV = O + 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aq = aV
	goto B
C:
	m.StepsLeft = b - 1
	cP = Fn183(m, d, O)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		l = d
		n = c
		o = aq
		p = f
		q = O
		r = j
		s = k
		t = B
		u = 3
		goto a
	}
	ar = cP
	goto D
E:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = ar
	f = f + 1
	C = cS
	k = k + 4
	goto t
F:
	m.StepsLeft = b - 1
	cU = Fn3049(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = d
		n = c
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 4
		goto a
	}
	ab = cU
	goto G
H:
	aW = 0
	cX = m.G1
	if cX == 2 {
		goto ax
	}
	ac = P
	aY = aW
ay:
	c4 = m.G1
	if c4 == 2 {
		goto az
	}
	aZ = aW
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	ae = aY
aC:
	dd = m.G1
	a0 = 0
	if base.B2i32(dd == a0)|base.B2i32(aZ == a0) != 0 {
		goto aD
	}
	a1 = ac
aE:
	dg = m.G1
	if dg == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		l = d
		n = ab
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 5
		goto a
	}
	af = a3
	goto I
ax:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ac = c2
	aY = c3
	goto ay
aG:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ae
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a3 = 0
	goto g
az:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aZ = da
	goto aA
aB:
	dc = m.G0
	ad = dc - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ae = ad
	goto aC
aD:
	m.StepsLeft = b - 1
	de = Fn171(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aG
	}
	a1 = de
	goto aE
aF:
	m.G0 = ae + 16
	a3 = a1
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	dt = Fn183(m, d, af)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = d
		n = ab
		o = D
		p = af
		q = F
		r = G
		s = H
		t = I
		u = 6
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return d
}
func Fn3049(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, az, aA, aB, aC, aD, E, aE, aF, aG, c, V, W, aH, aI, aJ int32
	var aK, aL, aM, aN, f, aO, aP, F, q, r, aQ, l, aR, aS, s, t int32
	var aT, X, aU, aV, d, aW, aX, aY, Y, aZ, n, e, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ba, bb, bc, bd, be, bf, Z, bg, bh int32
	var aa, bi, bj, bk, bl, bm, bn, ab, bo, bp, bq, br, bs, ac, ad, bt int32
	var o, bu, bv, G, bw, bx, by, bz, bA, bB, bC, g, bD, bE, bF, bG int32
	var bH, bI, bJ, H, bK, I, bL, J, ae, af, ag, bM, bN, ah, bO, bP int32
	var bQ, ai, bR, bS, aj, bT, bU, bV, bW, bX, ak, bY, bZ, b0, b1, b2 int32
	var al, b3, K, b4, b5, h, b6, am, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, ch, ci, cj, ck, w, cl, an, cm, ao, cn, co, x, cp int32
	var ap, aq, cq, cr, L, cs, ar, ct, cu, cv, N, cw, cx, cy, O, P int32
	var cz, cA, cB, cC, cD, as, cE, cF, cG, cH, cI, cJ, cK, cL, cM, at int32
	var Q, y, cN, au, p, z, cO, av, R, A, cP, cQ, B, cR, cS, cT int32
	var aw, S, cU, cV, C, cW, cX, cY, ax, ay, cZ, c0, T, c1, c2, c3 int32
	var i, j, k, c4, c5, c6, c7, c8, c9, U, da, db, dc int32
	D = 0
	az = m.G1
	if az == 2 {
		goto l
	}
	c = l0
	V = D
	W = D
m:
	aH = m.G1
	if aH == 2 {
		goto n
	}
	f = D
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	q = V
	r = W
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	l = q
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	s = c
	t = l
u:
	aT = m.G1
	X = 0
	if base.B2i32(aT == X)|base.B2i32(f == X) != 0 {
		goto v
	}
	d = t
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	n = s
	e = d
c:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	o = n
z:
	bu = m.G1
	if base.B2i32(bu == 0)&base.B2i32(o == 2) != 0 {
		R = o
		A = e
		goto g
	}
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	K = o
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	h = K
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	cK = m.G1
	if cK != 0 {
		goto G
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if cL != 0 {
		aw = h
		S = e
		goto H
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	at = cM
I:
	Q = e
	y = at
J:
	cN = m.G1
	au = 0
	if base.B2i32(cN == au)&base.B2i32(y < au) != 0 {
		ax = y
		ay = Q
		goto K
	}
	p = y
	z = Q
d:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	R = p
	A = z
g:
	cP = m.G1
	if cP == 0 {
		goto M
	}
	B = R
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	aw = B
	S = A
H:
	cU = m.G1
	if cU == 0 {
		goto R
	}
	C = aw
S:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	ax = C
	ay = S
K:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	T = ax
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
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
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = aE
	V = aG
	W = aF
	goto m
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = k
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = r
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	m.StepsLeft = b
	return 0
n:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto o
p:
	aP = m.G0
	F = aP - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	q = base.B2i32(c&1 == 0)
	r = F
	goto q
r:
	if q == 0 {
		Q = q
		y = c >> 1
		goto J
	}
	l = base.B2i32(c&254 == 14)
	goto s
t:
	if l == 0 {
		goto ab
	}
ac:
	s = 0
	t = r + 12
	goto u
ab:
	if c == 0 {
		n = c
		e = l
		goto c
	}
	if c&2 != 0 {
		n = c
		e = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&31 != 20 {
		n = c
		e = l
		goto c
	}
	goto ac
v:
	m.StepsLeft = b - 1
	aU = Fn4359(m, t)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = s
		j = t
		k = 0
		goto a
	}
	d = aU
	goto w
x:
	aX = *(*int32)(unsafe.Add(a, _consts[60]))
	if aX == d {
		p = s
		z = d
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	if aY == d {
		goto ad
	}
	Y = *(*int32)(unsafe.Add(a, _consts[62]))
	aZ = base.B2i32(d != Y)
	if d != Y {
		R = aZ
		A = d
		goto g
	}
	p = 2
	z = d
	goto d
ad:
	p = 1
	z = d
	goto d
y:
	a1 = m.G1
	if a1 == 2 {
		goto ae
	}
	u = n
af:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto ag
	}
	Z = 0
ah:
	if base.B2i32(a8 == 0)|base.B2i32(Z == 0) != 0 {
		goto ai
	}
	aa = u
aj:
	bi = m.G1
	if bi == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = 1
	bt = m.G1
	if bt == ad {
		i = n
		j = e
		k = ad
		goto a
	}
	o = ac
	goto z
ae:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto af
al:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ab
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ab
	ac = 0
	goto h
ag:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Z = bf
	goto ah
ai:
	m.StepsLeft = b - 1
	bg = Fn2847(m, u, 11, 16873065, 3329)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto al
	}
	aa = bg
	goto aj
ak:
	ac = aa
	goto h
A:
	G = 0
	bw = m.G1
	if bw == 2 {
		goto am
	}
	g = o
an:
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	H = G
ap:
	bK = m.G1
	if bK != 0 {
		goto aq
	}
	I = base.B2i32(g == 0)
ar:
	bL = m.G1
	if bL == 0 {
		goto as
	}
	af = I
	ag = G
at:
	bM = m.G1
	if bM == 0 {
		goto au
	}
av:
	bN = m.G1
	ah = 0
	if base.B2i32(bN == ah)|base.B2i32(H == ah) != 0 {
		goto aw
	}
e:
	bP = m.G1
	if bP == 0 {
		goto ax
	}
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
az:
	bS = m.G1
	if bS == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = m.G1
	if b3 == 1 {
		i = o
		j = e
		k = 2
		goto a
	}
	K = al
	goto B
am:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	g = bC
	goto an
j:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aj
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ak
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ak
	al = 0
	goto i
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	H = bJ
	goto ap
aq:
	I = G
	goto ar
as:
	if I != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = J & 31
	if ae == 27 {
		goto b
	}
	if J&2048 != 0 {
		goto b
	}
	af = J
	ag = base.B2i32(ae != 5)
	goto at
au:
	if ag != 0 {
		goto e
	}
	if af&49152 == 0 {
		goto e
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4019(m, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aj = 0
		goto j
	}
	goto e
ax:
	al = g
	goto i
ay:
	m.StepsLeft = b - 1
	Fn1119(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bR = m.G1
	if bR == ai {
		aj = ai
		goto j
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	h = b5
	goto D
E:
	am = 0
	b7 = m.G1
	if b7 == 2 {
		goto aB
	}
	v = h
aC:
	ce = m.G1
	if ce == 2 {
		goto aD
	}
	w = am
aE:
	cl = m.G1
	if cl != 0 {
		goto aF
	}
	an = base.B2i32(v == 0)
aG:
	cm = m.G1
	if cm == 0 {
		goto aH
	}
	x = v
aI:
	cp = m.G1
	ap = 0
	if base.B2i32(cp == ap)|base.B2i32(w == ap) != 0 {
		goto aJ
	}
aK:
	cr = m.G1
	if cr == 0 {
		goto aL
	}
	L = x
aM:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(w == 1) != 0 {
		goto aN
	}
aO:
	cu = m.G1
	if cu == 0 {
		goto aP
	}
	N = L
aQ:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(w == 2) != 0 {
		goto aR
	}
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
k:
	cJ = m.G1
	if cJ == 1 {
		i = h
		j = e
		k = 3
		goto a
	}
	goto F
aB:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	v = cd
	goto aC
f:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = P
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + as
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = O
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + as
	goto k
aD:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	w = ck
	goto aE
aF:
	an = am
	goto aG
aH:
	if an != 0 {
		co = *(*int32)(unsafe.Add(a, _consts[28]))
		x = co
		goto aI
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cn = base.B2i32(ao < 0)
	if ao < 0 {
		L = cn
		goto aM
	}
	goto k
aJ:
	aq = 0
	m.StepsLeft = b - 1
	Fn1016(m, x, 16822976, aq)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		O = x
		P = aq
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	ar = 1
	ct = m.G1
	if ct == ar {
		O = L
		P = ar
		goto f
	}
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cv
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1016(m, N, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		O = N
		P = 2
		goto f
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	at = h
	goto I
L:
	m.G0 = r + 16
	av = 1
	m.StepsLeft = b
	return p<<(uint(av)%32) | av
M:
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	B = cQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16790097, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = B
		j = A
		k = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	C = cV
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16817802, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = C
		j = S
		k = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	T = c0
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16804983, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = T
		j = ay
		k = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a0, a1, a2, a3, a4, c, a5, a6, a7, a8, a9, ba, bb, bc, d int32
	var u, v, am, w, i, x, y, bd, be, bf, bg, bh, bi, bj, P, bk int32
	var j, bl, bm, an, bn, ao, Q, R, S, T, ap, aq, bo, ar, bp, bq int32
	var as, br, k, l, z, A, n, B, bs, at, U, bt, bu, bv, bw, bx int32
	var C, by, bz, bA, bB, D, V, au, av, bC, bD, bE, bF, bG, bH, bI int32
	var aw, bJ, bK, bL, W, X, bM, ax, bN, bO, ay, bP, bQ, bR, bS, bT int32
	var bU, bV, E, bW, bX, bY, az, bZ, o, b0, aA, b1, b2, Y, p, aB int32
	var Z, h, b3, F, b4, aC, b5, b6, aD, aE, aF, aa, b7, b8, aG, G int32
	var ab, ac, ad, ae, af, ag, b9, H, ca, cb, cc, cd, ce, ah, cf, cg int32
	var ch, q, aH, aI, ci, cj, ck, cl, cm, cn, co, r, cp, cq, aJ, aK int32
	var g, aL, s, cr, cs, ct, aM, cu, cv, ai, cw, I, cx, t, cy, cz int32
	var aN, cA, J, cB, aO, cC, K, cD, cE, cF, aj, cG, ak, cH, cI, cJ int32
	var L, N, O, cK, cL, cM, cN, cO, cP, al, cQ, cR, cS, aP, aQ, cT int32
	var aR, cU, aS, aT, aU, aV, aW, aX, aY, aZ, cV, cW, cX, cY, cZ, c0 int32
	var e, c1, c2, c3 int32
	f = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	d = l0
	u = l1
	v = f
	am = f
	w = f
	i = f
	x = f
	y = f
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	P = f
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	j = base.B2i32(d == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	k = d
	l = v
	z = j
	A = w
	n = x
	B = y
o:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(P == at) != 0 {
		goto p
	}
	o = i
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	G = k
	ab = l
	ac = z
	ad = A
	ae = o
	af = n
	ag = B
b:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(P == 1) != 0 {
		goto s
	}
	aR = G
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = a5
	u = bc
	v = a6
	am = a7
	w = a8
	i = a9
	x = ba
	y = bb
	goto i
c:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aZ
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aY
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 32
	m.StepsLeft = b
	return 0
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	P = bj
	goto k
l:
	j = am
	goto m
n:
	if j != 0 {
		G = d
		ab = v
		ac = j
		ad = w
		ae = i
		af = x
		ag = y
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if bm&1 != 0 {
		G = d
		ab = v
		ac = j
		ad = w
		ae = i
		af = x
		ag = y
		goto b
	}
	an = 8
	bn = *(*int32)(unsafe.Add(a, uint32(d+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bn+an)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = -3
	S = ao + 4
	T = 3
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = R + ap
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if bo != 0 {
		R = aq
		S = S + 4
		T = T + ap
		goto v
	}
	ar = Q + 12
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if bp&32 != 0 {
		goto w
	}
	as = ar
x:
	br = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	k = aq
	l = as
	z = R + 3
	A = br
	n = ao
	B = T
	goto o
w:
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bq
	goto x
p:
	U = 0
	bt = m.G1
	if bt == 2 {
		goto y
	}
	D = l
	V = A
	au = U
	av = U
z:
	bC = m.G1
	if bC == 2 {
		goto A
	}
	aw = U
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	W = au
	X = av
D:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(aw == ax) != 0 {
		goto E
	}
	ay = D
F:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bZ = m.G1
	if bZ == 1 {
		aS = k
		aT = l
		aU = z
		aV = A
		aW = i
		aX = n
		aY = B
		aZ = 0
		goto c
	}
	o = az
	goto q
y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = by
	V = bz
	au = bB
	av = bA
	goto z
H:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	az = 0
	goto d
A:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aw = bI
	goto B
C:
	bK = *(*int32)(unsafe.Add(a, _consts[63]))
	bL = *(*int32)(unsafe.Add(a, _consts[32]))
	W = bL
	X = bK
	goto D
E:
	m.StepsLeft = b - 1
	bN = Fn3998(m, W, D, V, X)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto H
	}
	ay = bN
	goto F
G:
	az = ay
	goto d
r:
	aA = o + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if b1&32 != 0 {
		goto I
	}
	Y = aA
J:
	if z < 2 {
		goto e
	}
	p = Y + (l ^ -1)
	if 3 <= uint32(k) {
		goto K
	}
	aE = 1
L:
	aF = B & 3
	aa = n + aE<<2 + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b8 = 32
	*(*uint8)(unsafe.Add(a, uint32(b7+p))) = uint8(b8)
	aG = aF - 1
	if aG != 0 {
		aF = aG
		aa = aa + 4
		goto M
	}
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	m.StepsLeft = b
	return Y
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	Y = b2
	goto J
K:
	aB = k + 1
	Z = 0
	h = n + 20
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h-12)))
	F = 32
	*(*uint8)(unsafe.Add(a, uint32(b3+p))) = uint8(F)
	b4 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*uint8)(unsafe.Add(a, uint32(b4+p))) = uint8(F)
	aC = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(h-aC)))
	*(*uint8)(unsafe.Add(a, uint32(b5+p))) = uint8(F)
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(b6+p))) = uint8(F)
	aD = Z + aC
	if aB&-4 != aD {
		Z = aD
		h = h + 16
		goto N
	}
	if aB&3 == 0 {
		goto e
	}
	aE = Z + 5
	goto L
s:
	H = 0
	ca = m.G1
	if ca == 2 {
		goto O
	}
	q = u
	aH = H
	aI = H
P:
	ci = m.G1
	if ci == 2 {
		goto Q
	}
	r = H
R:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	g = aH
	aL = H
	s = aI
T:
	cr = m.G1
	if cr == 0 {
		goto U
	}
V:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(r == aM) != 0 {
		goto W
	}
	ai = g
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
Z:
	I = ai
aa:
	cx = m.G1
	if cx != 0 {
		goto ab
	}
	t = s + 12
ac:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(r == 1) != 0 {
		goto ad
	}
	J = I
ae:
	cB = m.G1
	if cB == 0 {
		goto af
	}
	K = J
ag:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 2) != 0 {
		goto ah
	}
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	aj = K
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	ak = aj
am:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(r == 3) != 0 {
		goto an
	}
ao:
	cJ = m.G1
	if cJ == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = 1
	cT = m.G1
	if cT == aQ {
		aS = G
		aT = ab
		aU = ac
		aV = ad
		aW = ae
		aX = af
		aY = ag
		aZ = aQ
		goto c
	}
	aR = aP
	goto t
O:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = cf
	aH = cg
	aI = ch
	goto P
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = O
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = L
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aP = 0
	goto f
Q:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = co
	goto R
S:
	cq = m.G0
	aJ = cq - 16
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	g = aK
	aL = base.B2i32(aK == 0)
	s = aJ
	goto T
U:
	if aL != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs&31 == 5 {
		I = g
		goto aa
	}
g:
	goto V
W:
	m.StepsLeft = b - 1
	cu = Fn2845(m, g, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		L = q
		N = g
		O = 0
		goto a
	}
	ai = cu
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	goto Z
ab:
	t = q
	goto ac
ad:
	m.StepsLeft = b - 1
	cz = Fn4059(m, I, t)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cA = m.G1
	if cA == aN {
		L = t
		N = I
		O = aN
		goto a
	}
	J = cz
	goto ae
af:
	if J != 0 {
		aj = J
		goto ak
	}
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cC != 0 {
		ak = aO
		goto am
	}
	K = aO
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		L = t
		N = K
		O = 2
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.G0 = s + 16
	aP = aj
	goto f
an:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		L = t
		N = ak
		O = 3
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return aR
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, l, b int32
	var n, o, w, x, y, ar, as, at, au, av, aw, ax, p, ay, az, h int32
	var z, aA, A, i, q, r, f, aB, B, aC, aD, aE, aF, aG, aH, C int32
	var D, E, s, t, F, G, H, I, aI, J, K, j, L, N, O, P int32
	var aJ, Q, R, S, aK, aL, T, U, V, W, X, Y, u, Z, aM, aN int32
	var k, aa, aO, ab, aP, aQ, aR, v, aS, ac, aT, aU, ad, ae, aV, aW int32
	var aX, aY, aZ, a0, e, a1, a2, a3 int32
	var a4, a5 int64
	g = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	l = l0
	b = l1
	n = l2
	o = l3
	w = g
	x = g
	y = g
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	p = g
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	i = l
	q = w
	r = x
	f = y
h:
	aB = m.G1
	B = 0
	if base.B2i32(aB == B)|base.B2i32(p == B) != 0 {
		goto i
	}
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	v = i
l:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = ak
	b = al
	n = am
	o = an
	w = aq
	x = ao
	y = ap
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ae
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = c
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = ax
	goto f
g:
	az = m.G0
	h = az - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if z != 0 {
		goto p
	}
	A = 0
q:
	i = A
	q = h + 8
	r = h + 12
	f = h
	goto h
p:
	aA = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = aA
	goto q
i:
	m.StepsLeft = c - 1
	Fn3130(m, n, o, r, q)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		ad = i
		ae = 0
		goto a
	}
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+28))))
	if aH != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[64]))
		v = aR
		goto l
	}
	C = b + 32
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 44
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	t = b + 40
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if s <= F {
		goto r
	}
	X = s
	Y = D
	u = F
s:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u + Z
	aM = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aN = base.I32_rem_s(aM+u, X)
	k = Y + aN<<4
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+96))))
	if aO&Z == aa {
		goto b
	}
	ab = b + 100
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	m.G0 = f + 16
	m.StepsLeft = c
	return aQ
r:
	m.StepsLeft = c - 1
	G = Fn6055(m, D, s<<5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C))) = G
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	I = b + 36
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	J = H - aI
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if J < K {
		goto t
	}
	T = G
	U = K
	V = H
u:
	W = V << 1
	*(*int32)(unsafe.Add(a, uint32(b+44))) = W
	X = W
	Y = T
	u = U
	goto s
t:
	j = J
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+32)))
	N = *(*int32)(unsafe.Add(a, uint32(I)))
	O = 4
	P = L + (N+j)<<(uint(O)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Q = L + (N-aJ+j)<<(uint(O)%32)
	a4 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = a5
	R = j + 1
	S = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if R < S {
		j = R
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+32)))
	T = aL
	U = S
	V = aK
	goto u
m:
	m.StepsLeft = c - 1
	Fn1016(m, v, 16857821, 0)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		ad = v
		ae = ac
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a1, a2, a3, a4, a5, n, a6, a7, a8, a9, ba, d, c, aj, o int32
	var ak, bb, bc, bd, be, bf, bg, bh, f, bi, bj, al, bk, w, l, bl int32
	var am, x, bm, bn, bo, bp, bq, y, br, bs, bt, bu, p, an, ao, ap int32
	var bv, bw, bx, by, bz, bA, bB, aq, bC, bD, ar, bE, q, L, bF, bG int32
	var as, at, bH, bI, au, av, aw, ax, N, O, bJ, ay, bK, bL, P, bM int32
	var bN, az, aA, Q, bO, bP, bQ, bR, bS, bT, bU, z, bV, bW, bX, aB int32
	var bY, r, bZ, aC, b0, R, b1, b2, A, b3, b4, B, b5, S, b6, b7 int32
	var b8, b9, ca, C, cb, cc, cd, ce, D, E, aD, aE, cf, cg, ch, ci int32
	var cj, ck, cl, T, cm, aF, cn, co, cp, aG, aH, cq, s, U, cr, aI int32
	var cs, aJ, ct, cu, V, cv, W, cw, cx, aK, cy, cz, cA, cB, aL, cC int32
	var cD, cE, aM, aN, cF, cG, cH, cI, cJ, cK, F, cL, cM, cN, cO, e int32
	var aO, cP, cQ, t, cR, aP, cS, cT, cU, aQ, cV, cW, aR, G, cX, aS int32
	var cY, cZ, H, c0, c1, c2, c3, X, c4, I, c5, c6, c7, u, c8, Y int32
	var Z, aa, J, c9, da, db, aT, ab, ac, dc, aU, ad, dd, de, ae, df int32
	var aV, dg, dh, di, dj, dk, aW, dl, dm, af, aX, dn, do, dp, dq, dr int32
	var ds, dt, aY, du, dv, ag, dw, ah, ai, dx, aZ, dy, dz, dA, dB, dC int32
	var dD, dE, dF, a0, dG, dH, dI, dJ, dK, g, h, i, j, k, dL, dM int32
	var dN, dO, dP, dQ, v, dR, dS, dT int32
	_ = cx
	K = 0
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	d = l0
	c = l1
	aj = l2
	o = K
	ak = K
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	f = K
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	w = aj
	l = ak
l:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(f == am) != 0 {
		goto m
	}
	r = w
n:
	bZ = m.G1
	if r != 0 {
		goto o
	}
	aC = 1
p:
	if aC != 0 {
		goto q
	}
	e = r
	aO = o
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	t = aO
t:
	cR = m.G1
	if t != 0 {
		goto u
	}
	aP = 1
v:
	if aP != 0 {
		goto w
	}
	I = t
x:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto y
	}
	u = e
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	aa = d
	J = c
B:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 7) != 0 {
		goto C
	}
	aT = aa
D:
	ab = aT
	ac = J
b:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	aU = ab
	ad = ac
F:
	dd = m.G1
	if dd == 0 {
		goto G
	}
	ae = aU
H:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 8) != 0 {
		goto I
	}
J:
	dK = m.G1
	if dK == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a6
	c = ba
	aj = a7
	o = a8
	ak = a9
	goto h
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = k
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	f = bh
	goto j
k:
	bj = m.G0
	al = bj - 32
	m.G0 = al
	bk = *(*int32)(unsafe.Add(a, _consts[65]))
	w = bk
	l = al
	goto l
m:
	x = 0
	bm = m.G1
	if bm == 2 {
		goto L
	}
	p = w
	an = x
	ao = x
	ap = x
M:
	bv = m.G1
	if bv == 2 {
		goto N
	}
	aq = x
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	q = an
	L = ao
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	N = L
	O = ap
S:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(aq == ay) != 0 {
		goto T
	}
	P = p
U:
	bM = m.G1
	if bM != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if P != 0 {
		goto W
	}
	az = 0
X:
	aA = az
Y:
	Q = aA
c:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		g = d
		h = c
		i = w
		j = o
		k = 0
		goto a
	}
	r = aB
	goto n
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = br
	an = bu
	ao = bs
	ap = bt
	goto M
aa:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	aB = 0
	goto d
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aq = bB
	goto O
P:
	bD = m.G0
	ar = bD - 16
	m.G0 = ar
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	q = ar
	L = bE
	goto Q
R:
	if L == 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if au == 10 {
		goto ad
	}
	av = au
ae:
	Q = av
	goto c
af:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(at+172)))
	if ax == aw {
		Q = aw
		goto c
	}
	N = ax
	O = q + 12
	goto S
ab:
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	at = *(*int32)(unsafe.Add(a, uint32(as+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+20)))
	if at != bI {
		goto af
	}
	goto ac
ad:
	av = 0
	goto ae
T:
	m.StepsLeft = b - 1
	bK = Fn3944(m, N, p, O)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto aa
	}
	P = bK
	goto U
V:
	aA = P
	goto Y
W:
	az = bN
	goto X
Z:
	m.G0 = q + 16
	aB = Q
	goto d
o:
	aC = bZ
	goto p
q:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	A = r
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	B = o
aj:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
al:
	e = A
	aO = B
	goto r
ag:
	R = 1
	m.StepsLeft = b - 1
	b1 = Fn1441(m, R, 2508)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == R {
		g = d
		h = c
		i = r
		j = o
		k = R
		goto a
	}
	A = b1
	goto ah
ai:
	b4 = *(*int32)(unsafe.Add(a, _consts[65]))
	B = b4
	goto aj
ak:
	S = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	D = B
	E = A
	aD = S
	aE = S
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	T = S
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	s = aD
	U = aE
ar:
	cr = m.G1
	if s != 0 {
		goto as
	}
	aI = 1
at:
	if aI != 0 {
		goto au
	}
	W = s
av:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(T == 1) != 0 {
		goto aw
	}
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
e:
	cO = m.G1
	if cO == 1 {
		g = d
		h = c
		i = A
		j = B
		k = 2
		goto a
	}
	goto al
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = cb
	E = ce
	aD = cc
	aE = cd
	goto an
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aN
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto e
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	T = cl
	goto ap
aq:
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF != 0 {
		goto az
	}
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	aG = cp
aA:
	aH = aG + 172
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	s = cq
	U = aH
	goto ar
az:
	aG = aF
	goto aA
as:
	aI = cr
	goto at
au:
	cs = m.G1
	aJ = 0
	if base.B2i32(cs == aJ)|base.B2i32(T == aJ) != 0 {
		goto aB
	}
	V = s
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
aE:
	W = V
	goto av
aB:
	m.StepsLeft = b - 1
	ct = Fn3937(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aM = s
		aN = 0
		goto f
	}
	V = ct
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	goto aE
aw:
	m.StepsLeft = b - 1
	cx = Fn3947(m, W, D, E)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cy = m.G1
	if cy == aK {
		aM = W
		aN = aK
		goto f
	}
	goto ax
ay:
	cA = *(*int32)(unsafe.Add(a, _consts[36]))
	if cA == 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = E
aH:
	goto e
aF:
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	cC = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	if cC != cE {
		goto aH
	}
	goto aG
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(e+2500)))
	t = cQ
	goto t
u:
	aP = cR
	goto v
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto aI
	}
	aQ = t
aJ:
	cV = m.G1
	if cV == 0 {
		goto aK
	}
	G = aQ
aL:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 4) != 0 {
		goto aM
	}
	H = G
aN:
	c0 = m.G1
	if c0 == 0 {
		goto aO
	}
aP:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	X = H
aR:
	c4 = m.G1
	if c4 == 0 {
		goto aS
	}
aT:
	I = X
	goto x
aI:
	m.StepsLeft = b - 1
	cT = Fn3221(m, l, 16, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = d
		h = c
		i = e
		j = t
		k = 3
		goto a
	}
	aQ = cT
	goto aJ
aK:
	cW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(cW) <= 1 {
		goto aU
	}
	aR = 4
aV:
	G = aR
	goto aL
aU:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	aR = 5
	goto aV
aM:
	aS = 4
	m.StepsLeft = b - 1
	cY = Fn364(m, l, G, aS, 0, 66)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = d
		h = c
		i = e
		j = G
		k = aS
		goto a
	}
	H = cY
	goto aN
aO:
	base.MemoryFill(m, l, int32(0), int32(16))
	goto aP
aQ:
	m.StepsLeft = b - 1
	c2 = Fn3222(m, 17121368, e, H)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = d
		h = c
		i = e
		j = H
		k = 5
		goto a
	}
	X = c2
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	goto aT
y:
	m.StepsLeft = b - 1
	c6 = Fn3253(m, d, c, 2, e)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		g = d
		h = c
		i = e
		j = I
		k = 6
		goto a
	}
	u = c6
	goto z
A:
	switch u {
	case 0:
	default:
		ab = d
		ac = c
		goto b
	case 2:
		aU = d
		ad = c
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Y & 1
	if Z != 0 {
		ab = Z
		ac = Y
		goto b
	}
	aa = Z
	J = Y
	goto B
C:
	m.StepsLeft = b - 1
	da = Fn2657(m, J)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = aa
		h = J
		i = u
		j = I
		k = 7
		goto a
	}
	aT = da
	goto D
E:
	m.G0 = l + 32
	m.StepsLeft = b
	return u
G:
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = de
	goto H
I:
	aV = 0
	dg = m.G1
	if dg == 2 {
		goto aW
	}
	af = ae
	aX = aV
aX:
	dn = m.G1
	if dn == 2 {
		goto aY
	}
	aY = aV
aZ:
	du = m.G1
	if du == 0 {
		goto a0
	}
	ah = af
	ai = aX
a1:
	dx = m.G1
	aZ = 0
	if base.B2i32(dx == aZ)|base.B2i32(aY == aZ) != 0 {
		goto a2
	}
a3:
	dz = m.G1
	if dz == 0 {
		goto a4
	}
a5:
	dJ = m.G1
	if dJ == 1 {
		g = ae
		h = ad
		i = u
		j = I
		k = 8
		goto a
	}
	goto J
aW:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aW)))
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	af = dl
	aX = dm
	goto aX
a6:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ah
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ai
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto a5
aY:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aY = dt
	goto aZ
a0:
	dv = m.G0
	ag = dv - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	dw = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = dw
	ai = ag
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1016(m, ah, 16923340, ai)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, h, k, i, ac int32
	var F, ba, bb, bc, bd, be, bf, bg, d, bh, bi, l, ad, bj, ae, bk int32
	var bl, bm, bn, bo, af, bp, bq, t, G, br, bs, bt, bu, bv, bw, bx int32
	var by, ag, ah, bz, bA, ai, bB, bC, bD, bE, bF, bG, bH, aj, bI, bJ int32
	var bK, ak, bL, H, bM, al, bN, bO, bP, bQ, n, bR, am, bS, an, bT int32
	var bU, bV, bW, bX, ao, bY, bZ, u, I, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ap, aq, b8, b9, ar, ca, cb, cc, cd, ce, cf, cg, as, ch, ci int32
	var cj, at, au, ck, J, cl, av, cm, aw, ax, cn, co, ay, K, c, az int32
	var cp, aA, aB, L, cq, N, cr, cs, ct, cu, cv, O, cw, cx, aC, aD int32
	var cy, cz, cA, cB, cC, cD, cE, P, cF, cG, cH, v, Q, cI, aE, cJ int32
	var cK, o, cL, cM, aF, cN, cO, aG, aH, cP, cQ, cR, cS, cT, cU, R int32
	var cV, cW, cX, aI, cY, S, cZ, aJ, c0, w, c1, aK, c2, c3, x, c4 int32
	var aL, T, c5, c6, c7, p, c8, y, c9, U, da, db, dc, dd, de, z int32
	var df, dg, dh, di, A, V, W, X, dj, dk, dl, dm, dn, do, dp, dq int32
	var aM, aN, dr, ds, aO, dt, du, dv, dw, dx, dy, dz, B, dA, dB, dC int32
	var aP, dD, q, dE, Y, aQ, r, dF, dG, dH, C, dI, Z, dJ, aR, dK int32
	var dL, dM, dN, dO, aS, dP, dQ, D, aa, dR, dS, dT, dU, dV, dW, dX int32
	var dY, aT, aU, dZ, d0, aV, d1, d2, d3, d4, d5, d6, d7, aW, d8, d9 int32
	var ea, aX, eb, aY, aZ, ec, e, f, g, ed, ee, ef, eg, eh, ei, s int32
	var ej, ek, el int32
	var em, ab float64
	E = 0
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	h = l0
	k = l1
	i = l2
	ac = E
	F = E
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	d = E
m:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto n
	}
	l = base.B2i32(h == 0)
o:
	if l != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	al = h
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	n = al
u:
	bR = m.G1
	if n != 0 {
		goto v
	}
	am = 1
w:
	if am != 0 {
		goto x
	}
	av = n
y:
	cm = m.G1
	if cm != 0 {
		goto z
	}
	aw = i + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+1)))
	if cn&4064 == 0 {
		goto A
	}
	ay = aw
B:
	K = ay
	c = ax
	az = base.B2i32(ax == 2)
C:
	cp = m.G1
	if az|cp == 0 {
		goto D
	}
	L = K
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	S = L
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	aJ = S
I:
	c0 = m.G1
	if c0 != 0 {
		goto J
	}
	w = c & 1
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	x = w
M:
	c4 = m.G1
	if x != 0 {
		goto N
	}
	aL = 1
O:
	if aL != 0 {
		goto P
	}
	y = x
Q:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	q = y
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	aQ = q
U:
	r = aQ
b:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	C = r
W:
	dI = m.G1
	if base.B2i32(dI == 0)&base.B2i32(C != 2) != 0 {
		aZ = C
		goto X
	}
	Z = C
Y:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	aY = Z
aa:
	aZ = aY
X:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = a5
	k = a9
	i = a6
	ac = a7
	F = a8
	goto k
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = g
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = F
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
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
	l = ac
	goto o
p:
	ad = bh
	goto q
r:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(d == ae) != 0 {
		goto ac
	}
	H = h
ad:
	bM = m.G1
	if bM == 0 {
		goto ae
	}
	al = H
	goto s
ac:
	bk = m.G1
	if bk == 2 {
		goto af
	}
	t = h
	G = k
ag:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto ah
	}
	ag = 0
ai:
	if base.B2i32(br == 0)|base.B2i32(ag == 0) != 0 {
		goto aj
	}
	ai = t
ak:
	bB = m.G1
	if bB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		e = h
		f = l
		g = 0
		goto a
	}
	H = ak
	goto ad
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	bq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = bp
	G = bq
	goto ag
am:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = G
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	ak = 0
	goto c
ah:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ag = by
	goto ai
aj:
	ah = 0
	m.StepsLeft = b - 1
	bz = Fn5036(m, t, G, ah)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto am
	}
	ai = bz
	goto ak
al:
	ak = ai
	goto c
ae:
	m.StepsLeft = b
	return H
t:
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.StepsLeft = b - 1
	bQ = Fn4896(m, bP)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(base.B2i32(bQ != 0) == 0)
	goto u
v:
	am = bR
	goto w
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 1) != 0 {
		goto an
	}
	J = n
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	av = J
	goto y
an:
	an = 0
	bT = m.G1
	if bT == 2 {
		goto aq
	}
	u = an
	I = k
ar:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto as
	}
	ap = an
at:
	if base.B2i32(b0 == 0)|base.B2i32(ap == 0) != 0 {
		goto au
	}
	ar = u
av:
	ca = m.G1
	if ca == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	ck = m.G1
	if ck == au {
		e = n
		f = l
		g = au
		goto a
	}
	J = at
	goto ao
aq:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ao)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	u = bY
	I = bZ
	goto ar
ax:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aq
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = I
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	at = 0
	goto d
as:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ap = b7
	goto at
au:
	aq = 0
	m.StepsLeft = b - 1
	b8 = Fn5036(m, u, I, aq)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ax
	}
	ar = b8
	goto av
aw:
	at = ar
	goto d
ap:
	m.StepsLeft = b
	return J
z:
	K = av
	c = l
	az = F
	goto C
A:
	co = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ay = co
	goto B
D:
	aA = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aB = base.B2i32(aA != 2)
	if aA != 2 {
		aJ = aB
		goto I
	}
	L = aB
	goto E
F:
	N = 0
	cr = m.G1
	if cr == 2 {
		goto ay
	}
	ab = math.Float64frombits(uint64(0x7ff0000000000000))
	aC = N
	aD = N
az:
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	P = N
aB:
	cF = m.G1
	if cF == 0 {
		goto aC
	}
	v = aC
	Q = aD
aD:
	cI = m.G1
	aE = 0
	if base.B2i32(cI == aE)|base.B2i32(P == aE) != 0 {
		goto aE
	}
	o = v
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
aH:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(P == 1) != 0 {
		goto aI
	}
aJ:
	cO = m.G1
	if cO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		e = L
		f = c
		g = 2
		goto a
	}
	S = aI
	goto G
ay:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cv)))
	em = *(*float64)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ab = em
	aC = cx
	aD = cw
	goto az
f:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aH
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*float64)(unsafe.Add(a, uint32(R))) = ab
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aI = 0
	goto e
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	P = cE
	goto aB
aC:
	cG = *(*int32)(unsafe.Add(a, _consts[12]))
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	v = cH
	Q = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	cJ = Fn1440(m, v, Q, 4, 16)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aG = v
		aH = 0
		goto f
	}
	o = cJ
	goto aF
aG:
	*(*float64)(unsafe.Add(a, uint32(o+8))) = ab
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4765(m, o)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cN = m.G1
	if cN == aF {
		aG = o
		aH = aF
		goto f
	}
	goto aJ
aK:
	aI = o
	goto e
H:
	m.StepsLeft = b
	return S
J:
	w = aJ
	goto K
L:
	if w != 0 {
		r = w
		goto b
	}
	if c == 0 {
		goto g
	}
	if c&2 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = base.B2i32(aK&31 == 10)
	if aK&31 == 10 {
		r = c2
		goto b
	}
g:
	c3 = *(*int32)(unsafe.Add(a, _consts[66]))
	x = c3
	goto M
N:
	aL = c4
	goto O
P:
	T = x
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 3) != 0 {
		goto aM
	}
	p = T
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
aP:
	y = p
	goto Q
aM:
	m.StepsLeft = b - 1
	c6 = Fn4342(m, 16884629, 8)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		e = T
		f = c
		g = 3
		goto a
	}
	p = c6
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[66])) = p
	if p == 0 {
		T = p
		goto aL
	}
	goto aP
R:
	U = 0
	da = m.G1
	if da == 2 {
		goto aQ
	}
	A = c
	V = y
	W = U
	X = U
aR:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aS
	}
	aM = U
aT:
	if base.B2i32(dj == 0)|base.B2i32(aM == 0) != 0 {
		goto aU
	}
	aO = A
aV:
	dt = m.G1
	if dt == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dD = m.G1
	if dD == 1 {
		e = y
		f = c
		g = 4
		goto a
	}
	q = aP
	goto S
aQ:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	di = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = df
	V = dg
	W = dh
	X = di
	goto aR
aX:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aN
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = X
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	aP = 0
	goto h
aS:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aM = dq
	goto aT
aU:
	aN = 0
	m.StepsLeft = b - 1
	dr = Fn4928(m, A, V, W, X, 10, aN)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aX
	}
	aO = dr
	goto aV
aW:
	aP = aO
	goto h
T:
	if 10 < uint32(q) {
		r = q
		goto b
	}
	Y = int32(1) << (uint(q) % 32) & 1029
	if Y != 0 {
		Z = Y
		goto Y
	}
	aQ = Y
	goto U
V:
	m.StepsLeft = b - 1
	dG = Fn3288(m, i)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		e = r
		f = c
		g = 5
		goto a
	}
	C = dG
	goto W
Z:
	aR = 0
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	D = aR
	aa = k
aZ:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	aT = aR
a1:
	if base.B2i32(dR == 0)|base.B2i32(aT == 0) != 0 {
		goto a2
	}
	aV = D
a3:
	d1 = m.G1
	if d1 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		e = Z
		f = c
		g = 6
		goto a
	}
	aY = aX
	goto aa
aY:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aS)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	D = dP
	aa = dQ
	goto aZ
a5:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aU
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = D
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aa
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	aX = 0
	goto i
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aT = dY
	goto a1
a2:
	aU = 0
	m.StepsLeft = b - 1
	dZ = Fn5036(m, D, aa, aU)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto a5
	}
	aV = dZ
	goto a3
a4:
	aX = aV
	goto i
ab:
	m.StepsLeft = b
	return aZ
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bM, bN, bO, bP, bQ, A, bR, bS, bT, bU, e, c, aE, u, bV int32
	var bW, bX, bY, bZ, b0, b1, j, b2, B, b3, b4, aF, aG, aH, V, W int32
	var b5, aI, X, b6, b7, b8, b9, ca, Y, cb, cc, cd, f, aJ, aK, ce int32
	var cf, cg, ch, ci, cj, ck, Z, cl, cm, cn, aL, co, aa, ab, cp, aM int32
	var cq, cr, l, cs, ct, cu, cv, aN, cw, cx, aO, aP, cy, cz, cA, cB int32
	var cC, cD, ac, cE, cF, cG, C, cH, aQ, n, ad, cI, D, cJ, cK, aR int32
	var aS, aT, ae, af, cL, ag, cM, cN, cO, cP, cQ, ah, cR, cS, cT, g int32
	var aU, aV, cU, cV, cW, cX, cY, cZ, c0, ai, c1, c2, c3, aW, c4, aj int32
	var ak, c5, aX, c6, c7, o, c8, c9, da, db, aY, dc, dd, aZ, a0, de int32
	var df, dg, dh, di, dj, al, dk, dl, dm, E, a1, dn, a2, d, am, do int32
	var an, dp, a3, dq, ao, a4, F, dr, a5, ds, dt, du, dv, dw, a6, dx int32
	var dy, v, a7, dz, dA, dB, dC, dD, dE, dF, ap, dG, G, dH, a8, a9 int32
	var ba, bb, bc, aq, H, dI, bd, dJ, dK, ar, dL, I, be, dM, dN, bf int32
	var dO, bg, dP, bh, bi, bj, dQ, dR, dS, dT, dU, dV, bk, dW, dX, dY int32
	var J, dZ, as, d0, bl, d1, d2, d3, d4, d5, bm, d6, d7, w, bn, d8 int32
	var d9, ea, eb, ec, ed, ee, at, ef, K, eg, bo, bp, bq, br, bs, au int32
	var L, eh, bt, ei, ej, av, ek, N, bu, el, em, bv, en, bw, eo, bx int32
	var by, bz, ep, eq, er, es, et, eu, bA, ev, ew, ex, O, ey, bB, k int32
	var h, aw, ez, eA, eB, P, Q, eC, bC, eD, eE, eF, eG, eH, x, eI int32
	var eJ, eK, eL, eM, ax, ay, az, aA, bD, eN, eO, eP, eQ, eR, eS, eT int32
	var bE, eU, aB, bF, eV, bG, bH, aC, aD, eW, bI, R, bJ, eX, eY, bK int32
	var eZ, e0, e1, e2, e3, e4, e5, y, e6, e7, e8, bL, e9, i, fa, z int32
	var fb, fc, fd, fe, S, ff, fg, fh, fi, fj, fk, p, q, r, s, t int32
	var fl, fm, fn, fo, fp, fq, T, fr, fs, ft int32
	U = 0
	bM = m.G1
	if bM == 2 {
		goto v
	}
	e = l0
	c = l1
	aE = U
	u = U
w:
	bV = m.G1
	if bV == 2 {
		goto x
	}
	j = U
y:
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	B = e & 1
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	W = B
C:
	b5 = m.G1
	aI = 0
	if base.B2i32(b5 == aI)|base.B2i32(j == aI) != 0 {
		goto D
	}
	aQ = e
E:
	n = aQ
	ad = W
l:
	cI = m.G1
	if cI != 0 {
		goto F
	}
	D = c & 1
G:
	cJ = m.G1
	if cJ == 0 {
		goto H
	}
	af = D
I:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
	a2 = c
K:
	d = a2
	am = af
m:
	do = m.G1
	if do != 0 {
		goto L
	}
	an = base.B2i32(d&1 == 0)
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	F = an
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	as = n
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
	bB = d
S:
	k = as
	h = bB
	aw = F
n:
	ez = m.G1
	if ez == 0 {
		goto T
	}
	P = aw
	Q = u
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	i = P
W:
	fa = m.G1
	if fa == 0 {
		goto X
	}
	z = Q
Y:
	fb = m.G1
	if fb == 0 {
		goto Z
	}
aa:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
f:
	fe = m.G1
	if fe == 0 {
		goto ac
	}
	S = k
ad:
	ff = m.G1
	if ff == 0 {
		goto ae
	}
af:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
g:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
ai:
	fk = m.G1
	if fk == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = bR
	c = bU
	aE = bS
	u = bT
	goto w
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = t
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = s
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	m.StepsLeft = b
	return 0
x:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	j = b1
	goto y
z:
	B = aE
	goto A
B:
	if B != 0 {
		n = e
		ad = B
		goto l
	}
	b4 = base.B2i32(e == 0)
	if e == 0 {
		V = b4
		goto o
	}
	aF = e & 2
	if aF != 0 {
		V = aF
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = base.B2i32(aG&31 == 10)
	if aG&31 == 10 {
		n = e
		ad = aH
		goto l
	}
	V = aH
o:
	W = V
	goto C
D:
	X = 0
	b6 = m.G1
	if b6 == 2 {
		goto ak
	}
	f = e
	aJ = X
	aK = X
al:
	ce = m.G1
	if ce == 2 {
		goto am
	}
	Z = X
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	aa = aJ
	ab = aK
ap:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(Z == aM) != 0 {
		goto aq
	}
	l = aa
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
at:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Z == 1) != 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		p = e
		q = c
		r = W
		s = u
		t = 0
		goto a
	}
	aQ = C
	goto E
ak:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = cb
	aJ = cd
	aK = cc
	goto al
p:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aP
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	C = 0
	goto b
am:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	Z = ck
	goto an
ao:
	if f&1 != 0 {
		goto ax
	}
	if f == 0 {
		goto h
	}
	if f&2 != 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if cm&31 != 10 {
		goto h
	}
	C = f
	goto b
ax:
	C = f
	goto b
h:
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = cn + 8
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	aa = aL
	ab = co
	goto ap
aq:
	m.StepsLeft = b - 1
	cq = Fn2843(m, f, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aO = aa
		aP = 0
		goto p
	}
	l = cq
	goto ar
as:
	if l&1 == 0 {
		goto ay
	}
az:
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = ab
	C = l
	goto b
i:
	goto at
ay:
	if l == 0 {
		goto i
	}
	if l&2 != 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if ct&31 != 10 {
		goto i
	}
	goto az
au:
	m.StepsLeft = b - 1
	Fn2844(m, f, 16811085, 16784433, l)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cw = m.G1
	if cw == aN {
		aO = l
		aP = aN
		goto p
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = ad
	goto G
H:
	if D != 0 {
		d = c
		am = D
		goto m
	}
	cK = base.B2i32(c == 0)
	if c == 0 {
		ae = cK
		goto q
	}
	aR = c & 2
	if aR != 0 {
		ae = aR
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = base.B2i32(aS&31 == 10)
	if aS&31 == 10 {
		d = c
		am = aT
		goto m
	}
	ae = aT
q:
	af = ae
	goto I
J:
	ag = 0
	cM = m.G1
	if cM == 2 {
		goto aA
	}
	g = c
	aU = ag
	aV = ag
aB:
	cU = m.G1
	if cU == 2 {
		goto aC
	}
	ai = ag
aD:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
	aj = aU
	ak = aV
aF:
	c5 = m.G1
	aX = 0
	if base.B2i32(c5 == aX)|base.B2i32(ai == aX) != 0 {
		goto aG
	}
	o = aj
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
aJ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(ai == 1) != 0 {
		goto aK
	}
aL:
	dd = m.G1
	if dd == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = 1
	dn = m.G1
	if dn == a1 {
		p = n
		q = c
		r = af
		s = u
		t = a1
		goto a
	}
	a2 = E
	goto K
aA:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = cR
	aU = cT
	aV = cS
	goto aB
r:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(al))) = g
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	E = 0
	goto c
aC:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ai = c0
	goto aD
aE:
	if g&1 != 0 {
		goto aN
	}
	if g == 0 {
		goto j
	}
	if g&2 != 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c2&31 != 10 {
		goto j
	}
	E = g
	goto c
aN:
	E = g
	goto c
j:
	c3 = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = c3 + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aj = aW
	ak = c4
	goto aF
aG:
	m.StepsLeft = b - 1
	c6 = Fn2843(m, g, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aZ = aj
		a0 = 0
		goto r
	}
	o = c6
	goto aH
aI:
	if o&1 == 0 {
		goto aO
	}
aP:
	da = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(da+8))) = ak
	E = o
	goto c
k:
	goto aJ
aO:
	if o == 0 {
		goto k
	}
	if o&2 != 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c9&31 != 10 {
		goto k
	}
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn2844(m, g, 16811085, 16784433, o)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dc = m.G1
	if dc == aY {
		aZ = o
		a0 = aY
		goto r
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	an = am
	goto M
N:
	if an == 0 {
		goto aQ
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ao = dq & 32
	if ao != 0 {
		k = n
		h = d
		aw = ao
		goto n
	}
	a4 = ao
aR:
	F = a4
	goto O
aQ:
	a3 = base.B2i32(d < 0)
	if d < 0 {
		a4 = a3
		goto aR
	}
	k = n
	h = d
	aw = a3
	goto n
P:
	a5 = 0
	ds = m.G1
	if ds == 2 {
		goto aS
	}
	v = n
	a7 = a5
aT:
	dz = m.G1
	if dz == 2 {
		goto aU
	}
	ap = a5
aV:
	dG = m.G1
	if dG != 0 {
		goto aW
	}
	G = base.B2i32(v&1 == 0)
aX:
	dH = m.G1
	if dH == 0 {
		goto aY
	}
	aq = v
	H = G
aZ:
	dI = m.G1
	bd = 0
	if base.B2i32(dI == bd)|base.B2i32(ap == bd) != 0 {
		goto a0
	}
	ar = aq
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	I = ar
	be = H
a3:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	bg = I
a5:
	dP = m.G1
	if dP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dZ = m.G1
	if dZ == 1 {
		p = n
		q = d
		r = F
		s = u
		t = 2
		goto a
	}
	as = J
	goto Q
aS:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	dy = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	v = dx
	a7 = dy
	goto aT
s:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bj
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	J = 0
	goto d
aU:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ap = dF
	goto aV
aW:
	G = a7
	goto aX
aY:
	if G != 0 {
		I = v
		be = G
		goto a3
	}
	a8 = 0
	a9 = v >> 1
	ba = a8 - a9
	bb = base.B2i32(a9 == -1073741824)
	if bb != a8 {
		aq = bb
		H = ba
		goto aZ
	}
	bc = 1
	J = ba<<(uint(bc)%32) | bc
	goto d
a0:
	m.StepsLeft = b - 1
	dJ = Fn360(m, H)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bh = aq
		bi = H
		bj = 0
		goto s
	}
	ar = dJ
	goto a1
a2:
	J = ar
	goto d
a4:
	m.StepsLeft = b - 1
	dN = Fn396(m, I)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dO = m.G1
	if dO == bf {
		bh = I
		bi = be
		bj = bf
		goto s
	}
	bg = dN
	goto a5
a6:
	J = bg
	goto d
R:
	bl = 0
	d1 = m.G1
	if d1 == 2 {
		goto a7
	}
	w = d
	bn = bl
a8:
	d8 = m.G1
	if d8 == 2 {
		goto a9
	}
	at = bl
ba:
	ef = m.G1
	if ef != 0 {
		goto bb
	}
	K = base.B2i32(w&1 == 0)
bc:
	eg = m.G1
	if eg == 0 {
		goto bd
	}
	au = w
	L = K
be:
	eh = m.G1
	bt = 0
	if base.B2i32(eh == bt)|base.B2i32(at == bt) != 0 {
		goto bf
	}
	av = au
bg:
	ek = m.G1
	if ek == 0 {
		goto bh
	}
	N = av
	bu = L
bi:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto bj
	}
	bw = N
bk:
	eo = m.G1
	if eo == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		p = as
		q = d
		r = F
		s = u
		t = 3
		goto a
	}
	bB = O
	goto S
a7:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	w = d6
	bn = d7
	goto a8
t:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bz
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = by
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	O = 0
	goto e
a9:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	at = ee
	goto ba
bb:
	K = bn
	goto bc
bd:
	if K != 0 {
		N = w
		bu = K
		goto bi
	}
	bo = 0
	bp = w >> 1
	bq = bo - bp
	br = base.B2i32(bp == -1073741824)
	if br != bo {
		au = br
		L = bq
		goto be
	}
	bs = 1
	O = bq<<(uint(bs)%32) | bs
	goto e
bf:
	m.StepsLeft = b - 1
	ei = Fn360(m, L)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bx = au
		by = L
		bz = 0
		goto t
	}
	av = ei
	goto bg
bh:
	O = av
	goto e
bj:
	m.StepsLeft = b - 1
	em = Fn396(m, N)
	a = m.M
	b = m.StepsLeft
	bv = 1
	en = m.G1
	if en == bv {
		bx = N
		by = bu
		bz = bv
		goto t
	}
	bw = em
	goto bk
bl:
	O = bw
	goto e
T:
	eA = *(*int32)(unsafe.Add(a, _consts[67]))
	eB = *(*int32)(unsafe.Add(a, _consts[7]))
	P = eB
	Q = eA
	goto U
V:
	bC = 0
	eD = m.G1
	if eD == 2 {
		goto bm
	}
	ax = P
	ay = Q
	az = 15
	aA = 16
	bD = bC
bn:
	eN = m.G1
	if eN == 2 {
		goto bo
	}
	bE = bC
bp:
	eU = m.G1
	if eU == 0 {
		goto bq
	}
	aC = ax
	aD = bD
br:
	eW = m.G1
	bI = 0
	if base.B2i32(eW == bI)|base.B2i32(bE == bI) != 0 {
		goto bs
	}
	bK = aC
bt:
	eZ = m.G1
	if eZ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e9 = m.G1
	if e9 == 1 {
		p = k
		q = h
		r = P
		s = Q
		t = 4
		goto a
	}
	i = bL
	goto W
bm:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 20
	eH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ax = eI
	ay = eJ
	az = eK
	aA = eL
	bD = eM
	goto bn
bv:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = R
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aD
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 20
	bL = 0
	goto u
bo:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bE = eT
	goto bp
bq:
	aB = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if aB != 0 {
		goto bw
	}
	bG = aB
	bH = 0
bx:
	aC = bG
	aD = bH
	goto br
bw:
	bF = aB + 12
	eV = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = eV
	goto bx
bs:
	R = 0
	bJ = 1
	m.StepsLeft = b - 1
	eX = Fn1438(m, aD, ay, az, R, R, R, bJ, aA)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bJ {
		goto bv
	}
	bK = eX
	goto bt
bu:
	bL = bK
	goto u
X:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = k
	z = base.B2i32(k == 0)
	goto Y
Z:
	if z != 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1499(m, i, k)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		p = k
		q = h
		r = i
		s = z
		t = 5
		goto a
	}
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = h
	S = base.B2i32(h == 0)
	goto ad
ae:
	if S != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1499(m, i, h)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		p = S
		q = h
		r = i
		s = z
		t = 6
		goto a
	}
	goto g
ah:
	m.StepsLeft = b - 1
	Fn4765(m, i)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		p = S
		q = h
		r = i
		s = z
		t = 7
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b
	return i
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bv, bw, bx, by, bz, v, bA, bB, bC, bD, bE, g, c, aE, aF int32
	var aG, bF, bG, bH, bI, bJ, bK, bL, h, bM, bN, ae, aH, G, i, d int32
	var bO, af, bP, bQ, aI, aJ, aK, H, bR, aL, bS, bT, bU, bV, bW, bX int32
	var bY, e, bZ, b0, b1, b2, b3, b4, b5, aM, b6, b7, b8, aN, I, b9 int32
	var aO, aP, ca, cb, aQ, cc, cd, ce, cf, cg, ch, aR, ci, cj, ck, cl int32
	var cm, ag, cn, J, co, K, aS, cp, aT, aU, aV, j, L, cq, aW, aX int32
	var ah, cr, cs, aY, ct, ai, cu, aZ, aj, ak, cv, cw, N, cx, cy, cz int32
	var n, al, O, cA, P, cB, Q, cC, cD, cE, cF, cG, am, cH, cI, cJ int32
	var w, a0, a1, cK, cL, cM, cN, cO, cP, cQ, x, cR, cS, a2, a3, k int32
	var a4, y, cT, cU, cV, a5, cW, cX, an, cY, R, cZ, z, c0, c1, a6 int32
	var c2, S, c3, a7, c4, T, c5, c6, c7, ao, c8, ap, c9, da, db, U int32
	var V, W, dc, dd, de, df, dg, dh, aq, di, dj, dk, a8, dl, o, dm int32
	var X, dn, a9, do, dp, dq, Y, Z, aa, dr, ba, ds, dt, du, dv, dw int32
	var A, dx, dy, dz, dA, dB, ar, as, at, ab, bb, dC, dD, dE, dF, dG int32
	var dH, dI, bc, dJ, dK, au, dL, B, f, dM, av, aw, dN, bd, dO, dP int32
	var be, dQ, ac, p, dR, bf, bg, ax, bh, bi, dS, dT, dU, bj, l, dV int32
	var dW, dX, dY, dZ, d0, d1, C, d2, d3, d4, bk, d5, D, d6, d7, bl int32
	var bm, ay, bn, bo, d8, d9, az, ea, bp, eb, ec, ed, ee, ef, bq, eg int32
	var eh, aA, br, ei, ej, ek, el, em, en, eo, bs, ep, eq, aB, er, aC int32
	var aD, es, bt, et, eu, ev, ew, ex, ey, ez, eA, bu, eB, eC, eD, eE int32
	var eF, ad, eG, q, r, s, t, u, eH, eI, eJ, eK, eL, eM, E, eN int32
	var eO, eP int32
	F = 0
	bv = m.G1
	if bv == 2 {
		goto m
	}
	g = l0
	c = l1
	aE = F
	aF = F
	aG = F
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	h = F
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	G = aE
	i = aF
	d = aG
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	af = G
t:
	bP = m.G1
	if bP|af == 0 {
		goto u
	}
	H = af
v:
	bR = m.G1
	aL = 0
	if base.B2i32(bR == aL)|base.B2i32(h == aL) != 0 {
		goto w
	}
	J = c
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	K = J
	aS = H
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	aV = aS
B:
	j = K
	L = aV
f:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	ah = g
D:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	ai = j
F:
	cu = m.G1
	if cu == 0 {
		ad = ai
		goto d
	}
	aZ = ah
	aj = ai
	ak = L
G:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	N = aZ
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
K:
	cz = m.G1
	if cz == 0 {
		goto L
	}
	n = N
	al = aj
	O = ak
g:
	cA = m.G1
	if cA != 0 {
		goto M
	}
	P = i + 12
N:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	o = P
P:
	dm = m.G1
	if dm != 0 {
		goto Q
	}
	X = base.B2i32(d == 2)
R:
	dn = m.G1
	if dn == 0 {
		goto S
	}
	Y = n
	Z = X
	aa = d
T:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	D = o
V:
	d6 = m.G1
	if d6 == 0 {
		goto W
	}
	bl = Y
X:
	bm = bl
	ay = D
	bn = Z
	bo = aa
Y:
	d8 = m.G1
	if d8 == 0 {
		goto Z
	}
	az = bm
aa:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	eF = m.G1
	if eF == 0 {
		goto ad
	}
	ad = ay
d:
	eG = m.G1
	if eG == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = bA
	c = bE
	aE = bB
	aF = bC
	aG = bD
	goto n
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = u
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = t
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	m.StepsLeft = b
	return 0
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto p
q:
	bN = m.G0
	ae = bN - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = base.B2i32(aH == 0)
	i = ae
	d = aH
	goto r
s:
	if G != 0 {
		aZ = g
		aj = c
		ak = G
		goto G
	}
	af = base.B2i32(c&255 == 14)
	goto t
u:
	bQ = base.B2i32(c == 0)
	if c == 0 {
		j = c
		L = bQ
		goto f
	}
	aI = c & 3
	if aI != 0 {
		j = c
		L = aI
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = base.B2i32(aJ&31 != 20)
	if aJ&31 != 20 {
		K = c
		aS = aK
		goto z
	}
	H = aK
	goto v
w:
	bS = m.G1
	if bS == 2 {
		goto af
	}
	e = c
ag:
	bZ = m.G1
	if bZ == 2 {
		goto ah
	}
	aM = 0
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	I = e
ak:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(aM == aO) != 0 {
		goto al
	}
	aQ = I
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		q = g
		r = c
		s = H
		t = d
		u = 0
		goto a
	}
	J = ag
	goto x
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	e = bY
	goto ag
ao:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aP
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aR
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = I
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aR
	ag = 0
	goto e
ah:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aM = b5
	goto ai
aj:
	if e == 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b7&31 == 20 {
		b8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
		ag = b8
		goto e
	}
h:
	if 43775 < uint32(e) {
		goto ap
	}
	aN = 8
aq:
	I = int32(uint32(e) >> (uint(aN) % 32))
	goto ak
ap:
	aN = 12
	goto aq
al:
	aP = 0
	m.StepsLeft = b - 1
	ca = Fn4333(m, I, aP)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ao
	}
	aQ = ca
	goto am
an:
	ag = aQ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	n = g
	al = J
	O = H
	goto g
A:
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	aU = base.B2i32(aT&31 == 5)
	if aT&31 == 5 {
		n = g
		al = K
		O = aU
		goto g
	}
	aV = aU
	goto B
C:
	aW = 0
	aX = base.B2i32(j&1 == aW)
	if aX != aW {
		ah = aX
		goto D
	}
	ad = j >> 1
	goto d
E:
	m.StepsLeft = b - 1
	cs = Fn2657(m, j)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ct = m.G1
	if ct == aY {
		q = ah
		r = j
		s = L
		t = d
		u = aY
		goto a
	}
	ai = cs
	goto F
H:
	cw = *(*int32)(unsafe.Add(a, _consts[22]))
	N = cw
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = N
		r = aj
		s = ak
		t = d
		u = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	P = al
	goto N
O:
	Q = 0
	cC = m.G1
	if cC == 2 {
		goto ar
	}
	w = P
	a0 = Q
	a1 = Q
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	x = Q
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	k = a0
	a4 = Q
	y = a1
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
ay:
	cV = m.G1
	a5 = 0
	if base.B2i32(cV == a5)|base.B2i32(x == a5) != 0 {
		goto az
	}
	an = k
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
aC:
	R = an
aD:
	cZ = m.G1
	if cZ != 0 {
		goto aE
	}
	z = y + 12
aF:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(x == 1) != 0 {
		goto aG
	}
	S = R
aH:
	c3 = m.G1
	if c3 == 0 {
		goto aI
	}
	T = S
aJ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(x == 2) != 0 {
		goto aK
	}
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
	ao = T
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	ap = ao
aP:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(x == 3) != 0 {
		goto aQ
	}
aR:
	db = m.G1
	if db == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G1
	if dl == 1 {
		q = n
		r = P
		s = O
		t = d
		u = 3
		goto a
	}
	o = a8
	goto P
ar:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	w = cH
	a0 = cI
	a1 = cJ
	goto as
c:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = W
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = y
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	a8 = 0
	goto i
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	x = cQ
	goto au
av:
	cS = m.G0
	a2 = cS - 16
	m.G0 = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	k = a3
	a4 = base.B2i32(a3 == 0)
	y = a2
	goto aw
ax:
	if a4 != 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if cU&31 == 5 {
		R = k
		goto aD
	}
j:
	goto ay
az:
	m.StepsLeft = b - 1
	cW = Fn2845(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		U = w
		V = k
		W = 0
		goto c
	}
	an = cW
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	goto aC
aE:
	z = w
	goto aF
aG:
	m.StepsLeft = b - 1
	c1 = Fn4059(m, R, z)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c2 = m.G1
	if c2 == a6 {
		U = z
		V = R
		W = a6
		goto c
	}
	S = c1
	goto aH
aI:
	if S != 0 {
		ao = S
		goto aN
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c4 != 0 {
		ap = a7
		goto aP
	}
	T = a7
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		U = z
		V = T
		W = 2
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = y + 16
	a8 = ao
	goto i
aQ:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		U = z
		V = ap
		W = 3
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	X = O
	goto R
S:
	if X != 0 {
		bm = n
		ay = o
		bn = X
		bo = d
		goto Y
	}
	a9 = 8
	do = *(*int32)(unsafe.Add(a, uint32(d+a9)))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+a9)))
	Y = n + 16
	Z = dq + o
	aa = do
	goto T
U:
	ba = 0
	ds = m.G1
	if ds == 2 {
		goto aT
	}
	ar = aa
	as = o
	at = Z
	ab = Y
	bb = ba
aU:
	dC = m.G1
	if dC == 2 {
		goto aV
	}
	bc = ba
aW:
	dJ = m.G1
	if dJ == 0 {
		goto aX
	}
	B = ar
	f = bb
aY:
	dM = m.G1
	if dM == 0 {
		goto aZ
	}
	av = as
	aw = at
a0:
	dN = m.G1
	bd = 0
	if base.B2i32(dN == bd)|base.B2i32(bc == bd) != 0 {
		goto a1
	}
	be = B
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	bj = be
a4:
	l = bj
b:
	dV = m.G1
	if dV == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d5 = m.G1
	if d5 == 1 {
		q = Y
		r = o
		s = Z
		t = aa
		u = 4
		goto a
	}
	D = bk
	goto V
aT:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ar = dx
	as = dB
	at = dy
	ab = dz
	bb = dA
	goto aU
a6:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = f
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	bk = 0
	goto k
aV:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bc = dI
	goto aW
aX:
	dK = m.G0
	au = dK - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	B = dL
	f = au
	goto aY
aZ:
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
		av = f + 8
		aw = f + 4
		goto a0
	}
	l = -217
	goto b
a1:
	m.StepsLeft = b - 1
	dO = Fn3944(m, B, av, aw)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a6
	}
	be = dO
	goto a2
a3:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ac == 0 {
		goto a7
	}
	p = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	switch p {
	case 0:
		l = -11
		goto b
	case 1:
		goto a8
	default:
	}
	if p < 0 {
		goto a9
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if ab == 0 {
		goto l
	}
	bg = p + 1
	ax = bf + p<<2 - 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	if bh <= 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax)))
	dS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+bi<<2)))
	if dT == -1 {
		bg = bh
		ax = ax - 4
		goto ba
	}
	l = bi
	goto b
a7:
	l = -217
	goto b
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	l = dR
	goto b
a9:
	l = p
	goto b
l:
	dU = *(*int32)(unsafe.Add(a, uint32(bf+p<<2-4)))
	bj = dU
	goto a4
a5:
	m.G0 = f + 16
	bk = l
	goto k
W:
	d7 = base.B2i32(0 < D)
	if 0 < D {
		ad = D
		goto d
	}
	bl = d7
	goto X
Z:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = d9
	goto aa
ab:
	bp = 0
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	aA = az
	br = bp
bc:
	ei = m.G1
	if ei == 2 {
		goto bd
	}
	bs = bp
be:
	ep = m.G1
	if ep == 0 {
		goto bf
	}
	aC = aA
	aD = br
bg:
	es = m.G1
	bt = 0
	if base.B2i32(es == bt)|base.B2i32(bs == bt) != 0 {
		goto bh
	}
bi:
	eu = m.G1
	if eu == 0 {
		goto bj
	}
bk:
	eE = m.G1
	if eE == 1 {
		q = az
		r = ay
		s = bn
		t = bo
		u = 5
		goto a
	}
	goto ac
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	eh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aA = eg
	br = eh
	goto bc
bl:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aC
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aD
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	goto bk
bd:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bs = eo
	goto be
bf:
	eq = m.G0
	aB = eq - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	er = *(*int32)(unsafe.Add(a, _consts[68]))
	aC = er
	aD = aB
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1016(m, aC, 16923740, aD)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bl
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = i + 16
	m.StepsLeft = b
	return ad
}
func Fn3408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, l, aY, aZ, a0, a1, a2, c, X, Y, u int32
	var Z, a3, a4, a5, a6, a7, a8, a9, h, ba, bb, aa, ab, d, v, i int32
	var bc, bd, ac, ad, ae, be, bf, af, ag, F, f, bg, ah, G, bh, ai int32
	var bi, bj, j, bk, bl, bm, aj, ak, w, al, am, bn, bo, an, bp, ao int32
	var x, bq, br, H, ap, aq, ar, bs, bt, as, y, bu, bv, at, au, I int32
	var J, av, bw, bx, aw, K, ax, L, ay, az, aA, aB, z, A, g, by int32
	var bz, bA, B, C, bB, aC, bC, bD, bE, bF, bG, n, bH, bI, bJ, bK int32
	var bL, N, O, P, Q, aD, bM, bN, bO, bP, bQ, bR, bS, aE, bT, R int32
	var aF, bU, aG, aH, S, T, bV, aI, D, aJ, bW, bX, aK, bY, bZ, b0 int32
	var b1, b2, b3, b4, o, b5, b6, b7, aL, b8, e, b9, aM, aN, U, ca int32
	var V, cb, cc, E, cd, W, aO, aP, ce, aQ, aR, aS, cf, cg, ch, p int32
	var q, r, s, ci, cj, ck, cl, cm, cn, t, co, cp, cq int32
	k = 0
	aT = m.G1
	if aT == 2 {
		goto d
	}
	c = l0
	X = k
	Y = k
	u = k
	Z = k
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	h = k
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	d = X
	v = Y
	i = Z
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	F = v
	f = u
k:
	bg = m.G1
	if f != 0 {
		goto l
	}
	ah = 1
m:
	G = 0
	bh = m.G1
	if base.B2i32(bh == G)|base.B2i32(h == G) != 0 {
		goto n
	}
	ai = G
o:
	if ai != 0 {
		goto p
	}
	j = F
q:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = 127
	ak = int32(uint32(bm)>>22) & aj
	w = ak
	al = base.B2i32(ak != aj)
s:
	if al != 0 {
		goto t
	}
	am = 1
u:
	if am != 0 {
		goto v
	}
	x = w
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	az = x
	aA = j
	aB = f
y:
	z = az
	A = aA
	g = aB
b:
	by = m.G1
	if by == 0 {
		goto z
	}
	B = z
	C = A
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	e = B
C:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	U = C
E:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	E = U
G:
	cd = m.G1
	if cd == 0 {
		goto H
	}
I:
	W = e
	aO = E
	aP = g
J:
	ce = m.G1
	if ce == 0 {
		goto K
	}
	aQ = W
	aR = aO
	aS = aP
L:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	ch = m.G1
	if ch == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = aY
	X = a2
	Y = aZ
	u = a0
	Z = a1
	goto e
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	h = a9
	goto g
h:
	bb = m.G0
	aa = bb - 96
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[69]))
	d = ab
	v = base.B2i32(ab == 0)
	i = aa
	goto i
j:
	if v != 0 {
		z = d
		A = v
		g = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(bd+ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	be = base.B2i32(ad != ae)
	if ad != ae {
		z = d
		A = be
		g = u
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 127
	ag = int32(uint32(bf)>>22) & af
	F = ag
	f = base.B2i32(ag != af)
	goto k
l:
	ah = bg
	goto m
n:
	ai = ah
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		p = d
		q = F
		r = f
		s = 0
		goto a
	}
	j = bi
	goto q
r:
	w = d
	al = f
	goto s
t:
	am = bk
	goto u
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	ao = w
Q:
	x = ao
	goto w
P:
	m.StepsLeft = b - 1
	bo = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bp = m.G1
	if bp == an {
		p = w
		q = j
		r = f
		s = an
		goto a
	}
	ao = bo
	goto Q
x:
	br = base.B2i32(x != j)
	if x != j {
		z = br
		A = j
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = 12
	aq = *(*int32)(unsafe.Add(a, uint32(H+ap)))
	ar = aq + ap
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if bs&32 != 0 {
		goto R
	}
	as = ar
S:
	y = c + 12
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bu&32 != 0 {
		goto T
	}
	at = y
U:
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if au != 0 {
		goto V
	}
W:
	L = 0
X:
	ay = base.B2i32(L == 0)
	if L == 0 {
		W = H
		aO = ay
		aP = y
		goto J
	}
	az = H
	aA = ay
	aB = y
	goto y
R:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bt
	goto S
T:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	at = bv
	goto U
V:
	I = as
	J = at
	av = au
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = bw - bx
	if aw != 0 {
		L = aw
		goto X
	}
	K = 1
	ax = av - K
	if ax != 0 {
		I = I + K
		J = J + K
		av = ax
		goto Y
	}
	goto W
z:
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	B = bA
	C = bz
	goto A
B:
	aC = 0
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	N = B
	O = C
	P = 6
	Q = 20
	aD = aC
aa:
	bM = m.G1
	if bM == 2 {
		goto ab
	}
	aE = aC
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	S = N
	T = aD
ae:
	bV = m.G1
	aI = 0
	if base.B2i32(bV == aI)|base.B2i32(aE == aI) != 0 {
		goto af
	}
	aK = S
ag:
	bY = m.G1
	if bY == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		p = B
		q = C
		r = g
		s = 2
		goto a
	}
	e = aL
	goto C
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	N = bH
	O = bI
	P = bJ
	Q = bK
	aD = bL
	goto aa
ai:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = D
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aL = 0
	goto c
ab:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aE = bS
	goto ac
ad:
	R = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if R != 0 {
		goto aj
	}
	aG = R
	aH = 0
ak:
	S = aG
	T = aH
	goto ae
aj:
	aF = R + 12
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aF
	aH = bU
	goto ak
af:
	D = 0
	aJ = 1
	m.StepsLeft = b - 1
	bW = Fn1438(m, T, O, P, D, D, D, aJ, Q)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aJ {
		goto ai
	}
	aK = bW
	goto ag
ah:
	aL = aK
	goto c
D:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aM
	aN = e + 8
	*(*int64)(unsafe.Add(a, uint32(aN))) = 0
	base.MemoryFill(m, i, aM, int32(90))
	U = aN
	goto E
F:
	V = 0
	m.StepsLeft = b - 1
	cb = Fn3404(m, e, c, V, i, V, V)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = e
		q = U
		r = g
		s = 3
		goto a
	}
	E = cb
	goto G
H:
	if E != 0 {
		aQ = e
		aR = E
		aS = g
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	goto I
K:
	m.G0 = i + 96
	m.StepsLeft = b
	return W
M:
	m.StepsLeft = b - 1
	Fn3405(m, c, 0, i)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = aQ
		q = aR
		r = aS
		s = 4
		goto a
	}
	goto N
O:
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
	var e, O, P, Q, R, S, f, T, U, V, x, c, o, W, X, Y int32
	var Z, aa, ab, ac, l, ad, ae, y, g, af, z, ag, ah, ai, aj, ak int32
	var A, al, am, B, p, an, ao, ap, aq, ar, as, at, C, au, av, D int32
	var aw, h, E, ax, ay, F, az, aA, aB, aC, q, aD, G, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, H, aN, aO, aP, aQ, aR, aS, I, aT, J int32
	var aU, aV, aW, aX, aY, r, aZ, a0, a1, s, t, a2, a3, a4, a5, a6 int32
	var a7, i, a8, a9, ba int32
	var bb, j, bc, d, u, K, v float64
	var bd, k, L, n, N, w int64
	e = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	x = l0
	c = l1
	o = e
	j = float64(0)
	k = 0
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	l = e
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	g = x
j:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(l == z) != 0 {
		goto k
	}
l:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto m
	}
	I = base.B2i32(c != 2)
n:
	if aR|I == 0 {
		u = j
		n = 0
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	d = j
p:
	aV = m.G1
	if aV != 0 {
		goto q
	}
	if base.F64_le(d, float64(0)) != 0 {
		K = d
		N = k
		goto r
	}
	if base.F64_ge(d, float64(9.223372036854776e+18)) != 0 {
		u = d
		n = -1
		goto b
	}
	L = base.I64_trunc_sat_f64_u(base.F64_mul(d, float64(1e+09)))
s:
	u = d
	n = L
b:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	K = u
	N = n
r:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	r = c
v:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 28
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	x = T
	c = U
	o = V
	j = bb
	k = bd
	goto f
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = t
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 28
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto h
i:
	ae = m.G0
	y = ae - 16
	m.G0 = y
	g = y
	goto j
k:
	ag = m.G1
	if ag == 2 {
		goto z
	}
	B = e
	p = 16794672
A:
	an = m.G1
	if an == 2 {
		goto B
	}
	C = e
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	h = B
	E = e
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	q = p
G:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(C == G) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
c:
	aG = m.G1
	if aG == 0 {
		goto K
	}
d:
	aQ = m.G1
	if aQ == 1 {
		s = c
		v = j
		w = k
		t = 0
		goto a
	}
	goto l
z:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	am = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = am
	p = al
	goto A
L:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	goto d
B:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = at
	goto C
D:
	av = m.G0
	D = av - 16
	m.G0 = D
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	h = D
	E = aw
	goto E
F:
	if E != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	az = *(*int32)(unsafe.Add(a, uint32(F+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	if az == aB {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	aC = *(*int32)(unsafe.Add(a, _consts[72]))
	q = aC
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, q, 16804314, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = h + 16
	goto d
m:
	I = o
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn2869(m, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	aU = m.G1
	if aU == J {
		s = c
		v = j
		w = k
		t = J
		goto a
	}
	d = bc
	goto p
q:
	L = k
	goto s
t:
	*(*int64)(unsafe.Add(a, _consts[71])) = n
	m.G0 = g + 16
	m.StepsLeft = b
	return c
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aY
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, r, 16922555, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		s = r
		v = K
		w = N
		t = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, i, l, n, o, p, b, u, T, U, V, a5, a6, a7, a8, a9 int32
	var ba, bb, F, bc, bd, W, X, G, v, q, be, H, Y, Z, j, bf int32
	var aa, k, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, c, r, I, w, J, ab, ac, ad, K, bu, bv, bw, bx, by, bz int32
	var bA, L, bB, bC, ae, bD, bE, bF, af, ag, bG, bH, x, y, N, O int32
	var bI, ah, bJ, bK, ai, bL, aj, bM, ak, bN, bO, bP, z, P, Q, R int32
	var bQ, bR, al, bS, am, bT, an, ao, ap, aq, ar, bU, bV, bW, bX, bY int32
	var bZ, h, b0, b1, b2, b3, b4, as, at, b5, b6, b7, A, B, S, C int32
	var b8, au, b9, ca, av, D, aw, ax, ay, az, cb, cc, cd, aA, aB, aC int32
	var aD, aE, s, E, aF, aG, ce, aH, cf, cg, ch, aI, aJ, aK, ci, cj int32
	var ck, cl, aL, aM, aN, aO, aP, cm, cn, co, cp, cq, cr, f, cs, ct int32
	var cu int32
	var cv, cw int64
	t = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	i = l0
	l = l1
	n = l2
	o = l3
	p = l4
	b = l5
	u = l6
	T = t
	U = t
	V = t
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	F = t
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	G = T
	v = U
	q = V
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	j = u
l:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(F == aa) != 0 {
		goto m
	}
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	A = i
	B = l
	S = n
	C = p
p:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
r:
	ca = m.G1
	if ca == 0 {
		goto a
	}
	av = A
	D = B
	aw = S
	ax = o
	ay = C
	az = j
s:
	cb = m.G1
	if cb != 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(D+32)))
	cd = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aA = cc
	aB = cd
u:
	aC = av
	aD = aw
	aE = ax
	s = ay
	E = az
	aF = aA
	aG = aB
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
a:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 40
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	i = aV
	l = aW
	n = aX
	o = aY
	p = aZ
	b = a0
	u = a1
	T = a4
	U = a2
	V = a3
	goto f
b:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 40
	m.StepsLeft = d
	return 0
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	F = bb
	goto h
i:
	bd = m.G0
	W = bd - 16
	m.G0 = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b - -64))))
	G = X
	v = base.B2i32(X&4 == 0)
	q = W
	goto j
k:
	if v == 0 {
		goto y
	}
	H = o
z:
	Y = 0
	if l != 0 {
		av = Y
		D = l
		aw = n
		ax = H
		ay = p
		az = u
		goto s
	}
	Z = 0
	aC = Y
	aD = n
	aE = H
	s = p
	E = u
	aF = Z
	aG = Z
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(q))) = 16784821
	j = b + 4
	goto l
y:
	if o != 0 {
		goto A
	}
	H = 42
	goto z
m:
	k = 0
	bg = m.G1
	if bg == 2 {
		goto B
	}
	c = i
	r = j
	I = 16804314
	w = q
	J = k
	ab = k
	ac = k
	ad = k
	K = k
C:
	bu = m.G1
	if bu == 2 {
		goto D
	}
	L = k
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	x = r
	y = ab
	N = ac
	O = ad
G:
	bI = m.G1
	ah = 0
	if base.B2i32(bI == ah)|base.B2i32(L == ah) != 0 {
		goto H
	}
	ai = x
I:
	bL = m.G1
	if bL == 0 {
		goto J
	}
	z = c
	P = ai
	Q = J
	R = K
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(L == 1) != 0 {
		goto L
	}
	am = z
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
c:
	b3 = m.G1
	if b3 == 1 {
		aL = i
		aM = l
		aN = n
		aO = p
		aP = 0
		goto b
	}
	goto n
B:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 36
	bk = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bl
	r = bt
	I = bm
	w = bn
	J = bo
	ab = bp
	ac = bq
	ad = br
	K = bs
	goto C
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ar
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aq
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 36
	goto c
D:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	L = bA
	goto E
F:
	bC = m.G0
	ae = bC - 16
	m.G0 = ae
	if r != 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bF = *(*int32)(unsafe.Add(a, uint32(c+36)))
	af = bE - bF
	ag = c + 116
P:
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	bH = *(*int32)(unsafe.Add(a, uint32(c+148)))
	x = bH
	y = ae
	N = af
	O = bG
	goto G
O:
	bD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	af = bD
	ag = r + 8
	goto P
H:
	m.StepsLeft = d - 1
	bJ = Fn1903(m, x)
	a = m.M
	d = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		an = c
		ao = x
		ap = J
		aq = K
		ar = 0
		goto d
	}
	ai = bJ
	goto I
J:
	aj = c + 208
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM | 512
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	ak = c + 212
	bN = *(*int32)(unsafe.Add(a, uint32(ak)))
	bO = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+128)))
	z = bP
	P = ak
	Q = bN
	R = bO
	goto K
L:
	m.StepsLeft = d - 1
	bR = Fn1015(m, Q, R, O, N, z, I, w)
	a = m.M
	d = m.StepsLeft
	al = 1
	bS = m.G1
	if bS == al {
		an = z
		ao = P
		ap = Q
		aq = R
		ar = al
		goto d
	}
	am = bR
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	m.G0 = y + 16
	goto c
o:
	as = i + 116
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if at != b5 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i+212)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	A = b7
	B = b6
	S = as
	C = at
	goto p
q:
	m.StepsLeft = d - 1
	Fn3778(m, b, B, j, C, A)
	a = m.M
	d = m.StepsLeft
	au = 1
	b9 = m.G1
	if b9 == au {
		aL = A
		aM = B
		aN = S
		aO = C
		aP = au
		goto b
	}
	goto r
t:
	aA = v
	aB = D
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aG
	if s == 0 {
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s+24)))
	cg = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(s+32)))
	aI = cg
	aJ = cf
	aK = ch
R:
	ci = G & 253
	*(*uint8)(unsafe.Add(a, uint32(b - -64))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aK
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aI
	cv = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = cw
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj&32767 | ck<<15
	goto a
Q:
	aH = 0
	aI = aC
	aJ = aH
	aK = aH
	goto R
x:
	m.G0 = q + 16
	m.StepsLeft = d
	return b
}
func Fn3780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, bw, n int32
	var g, ap, aq, ar, as, at, au, bx, by, bz, bA, bB, bC, bD, o, bE int32
	var bF, av, aw, ac, p, q, bG, ad, ax, ay, az, bH, D, E, F, G int32
	var bI, aA, bJ, aB, aC, bK, bL, aD, bM, bN, aE, aF, aG, aH, ae, af int32
	var bO, bP, bQ, aI, aJ, r, aK, h, aL, i, j, s, bR, aM, c, H int32
	var bS, bT, aN, bU, I, bV, ag, ah, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var t, b4, b5, b6, b7, b8, b9, ca, aO, cb, aP, J, cc, aQ, aR, cd int32
	var ce, aS, cf, cg, ch, ci, cj, ck, aT, cl, cm, cn, co, cp, aU, aV int32
	var cq, k, cr, cs, aW, ct, cu, K, aX, aY, aZ, a0, L, N, cv, cw int32
	var cx, cy, u, v, O, cz, cA, cB, cC, cD, cE, cF, cG, w, cH, cI int32
	var cJ, cK, cL, cM, cN, a1, cO, a2, P, cP, a3, a4, cQ, cR, a5, cS int32
	var cT, cU, cV, cW, cX, a6, cY, cZ, c0, c1, c2, a7, c3, Q, c4, c5 int32
	var ai, c6, c7, c8, c9, da, x, db, dc, dd, de, df, R, S, T, y int32
	var a8, dg, dh, di, dj, dk, dl, dm, aj, dn, do, a9, dp, dq, l, ba int32
	var dr, ds, bb, bc, dt, du, ak, dv, dw, dx, al, am, an, dy, ao, dz int32
	var dA, dB, bd, be, bf, bg, bh, dC, dD, dE, dF, dG, dH, z, dI, dJ int32
	var dK, dL, A, B, C, dM, bi, bj, dN, U, V, W, X, Y, Z, aa int32
	var ab, dO, dP, dQ, dR, dS, dT, e, dU, dV, dW int32
	_ = dz
	f = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	n = l0
	g = l1
	ap = f
	aq = f
	ar = f
	as = f
	at = f
	au = f
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	o = f
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	ac = ap
	p = aq
	q = as
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	D = ac
	E = ar
	F = at
	G = au
q:
	bI = m.G1
	if E != 0 {
		goto r
	}
	aA = 1
s:
	if aA != 0 {
		goto t
	}
	aH = g
	ae = D
	af = p
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	aI = aH
	aJ = af
	r = F
w:
	aK = n
	h = aI
	aL = ae
	i = aJ
	j = E
	s = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = m.G1
	if bR == 0 {
		goto y
	}
	c = aK
	H = aL
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	I = H
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	ah = I
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
	k = c
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	aZ = k
	a0 = ah
H:
	L = aZ
	N = a0
c:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	u = L
	v = N
	O = j
J:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	Q = O
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
N:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
P:
	A = u
	B = v
	C = Q
a:
	dM = m.G1
	if dM == 0 {
		goto Q
	}
d:
	dN = m.G1
	if dN == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = bp
	g = bw
	ap = bq
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	goto k
b:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ab
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 32
	m.StepsLeft = b
	return
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	o = bD
	goto m
n:
	bF = m.G0
	av = bF - 16
	m.G0 = av
	aw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ac = base.B2i32(aw == 0)
	p = aw
	q = av
	goto o
p:
	if ac != 0 {
		goto d
	}
	ad = 4
	ax = *(*int32)(unsafe.Add(a, uint32(p+ad)))
	ay = g + ad
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bH = *(*int32)(unsafe.Add(a, uint32(az+ad)))
	D = az
	E = base.B2i32(ax == bH)
	F = ay
	G = ax
	goto q
r:
	aA = bI
	goto s
t:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(o == aB) != 0 {
		goto T
	}
U:
	bL = m.G1
	if bL != 0 {
		goto V
	}
	aD = g + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = aD
	aF = bM
	aG = bN
W:
	aH = aE
	ae = aG
	af = aF
	goto u
T:
	aC = 0
	m.StepsLeft = b - 1
	Fn3791(m, n, 16795822, aC)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		U = n
		V = g
		W = D
		X = p
		Y = E
		Z = F
		aa = G
		ab = aC
		goto b
	}
	goto U
V:
	aE = g
	aF = p
	aG = D
	goto W
v:
	if G <= 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	aI = bQ
	aJ = bP
	r = n + 120
	goto w
y:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	c = aM
	H = base.B2i32(aM == 0)
	goto z
A:
	if H != 0 {
		A = c
		B = H
		C = j
		goto a
	}
	bT = base.B2i32(c == 3713)
	if c == 3713 {
		A = c
		B = bT
		C = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = base.B2i32(aN < 0)
	if aN < 0 {
		A = c
		B = bU
		C = j
		goto a
	}
	I = base.B2i32(uint32(c) < 171)
	goto B
C:
	if I != 0 {
		L = c
		N = I
		goto c
	}
	ag = c & 14
	if ag != 0 {
		L = c
		N = ag
		goto c
	}
	ah = ag
	goto D
E:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	t = c
Y:
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	aO = 0
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = t
ac:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ad
	}
	aS = J
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aV = 1
	cq = m.G1
	if cq == aV {
		U = c
		V = h
		W = ah
		X = i
		Y = j
		Z = r
		aa = s
		ab = aV
		goto b
	}
	k = aU
	goto F
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	t = b3
	goto Y
ag:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aR
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aT
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = J
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aT
	aU = 0
	goto e
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aO = ca
	goto aa
ab:
	if 170 < uint32(t) {
		goto ah
	}
	aP = t
ai:
	J = aP
	goto ac
ah:
	aP = int32(uint32(t) >> 4)
	goto ai
ad:
	aR = 0
	m.StepsLeft = b - 1
	cd = Fn4333(m, J, aR)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ag
	}
	aS = cd
	goto ae
af:
	aU = aS
	goto e
G:
	cs = base.B2i32(k == 0)
	if k == 0 {
		L = k
		N = cs
		goto c
	}
	aW = k + 12
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ct&32 != 0 {
		goto aj
	}
	K = aW
ak:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aY = base.B2i32(aX == 95)
	if aX == 95 {
		A = aY
		B = K
		C = j
		goto a
	}
	aZ = aY
	a0 = K
	goto H
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	K = cu
	goto ak
I:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	u = cy
	v = cw
	O = cx
	goto J
K:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	w = O
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	a1 = 0
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	P = w
aq:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(a1 == a3) != 0 {
		goto ar
	}
	a5 = P
as:
	cS = m.G1
	if cS == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		U = u
		V = h
		W = v
		X = i
		Y = O
		Z = r
		aa = s
		ab = 2
		goto b
	}
	Q = a7
	goto L
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	w = cG
	goto am
au:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = a4
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + a6
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = P
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + a6
	a7 = 0
	goto f
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = cN
	goto ao
ap:
	if 170 < uint32(w) {
		goto av
	}
	a2 = w
aw:
	P = a2
	goto aq
av:
	a2 = int32(uint32(w) >> 4)
	goto aw
ar:
	a4 = 0
	m.StepsLeft = b - 1
	cQ = Fn4333(m, P, a4)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto au
	}
	a5 = cQ
	goto as
at:
	a7 = a5
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	goto N
O:
	ai = 0
	c6 = m.G1
	if c6 == 2 {
		goto ax
	}
	R = u
	S = v
	T = 16923423
	y = q
	a8 = ai
ay:
	dg = m.G1
	if dg == 2 {
		goto az
	}
	aj = ai
aA:
	dn = m.G1
	if dn == 0 {
		goto aB
	}
	l = a8
	ba = ai
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
aE:
	ds = m.G1
	bb = 0
	if base.B2i32(ds == bb)|base.B2i32(aj == bb) != 0 {
		goto aF
	}
	ak = y
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	al = R
	am = S
	an = T
aI:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aj == 1) != 0 {
		goto aJ
	}
g:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
h:
	dL = m.G1
	if dL == 1 {
		U = u
		V = h
		W = v
		X = i
		Y = Q
		Z = r
		aa = s
		ab = 3
		goto b
	}
	goto P
ax:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	de = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = db
	S = dc
	T = dd
	y = de
	a8 = df
	goto ay
i:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bh
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	goto h
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aj = dm
	goto aA
aB:
	do = m.G0
	a9 = do - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	dp = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	l = a9
	ba = base.B2i32(dq == 2)
	goto aC
aD:
	if ba != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	goto aE
aF:
	bc = 0
	m.StepsLeft = b - 1
	dt = Fn1023(m, bc, R, S, T, y)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bd = R
		be = S
		bf = T
		bg = y
		bh = bc
		goto i
	}
	ak = dt
	goto aG
aH:
	dw = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	dx = *(*int32)(unsafe.Add(a, _consts[35]))
	al = dx
	am = l + 12
	an = dw
	goto aI
aJ:
	ao = 1
	m.StepsLeft = b - 1
	dz = Fn5004(m, an, al, ao, am)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == ao {
		bd = al
		be = am
		bf = an
		bg = ak
		bh = ao
		goto i
	}
	goto g
aK:
	m.G0 = l + 16
	goto h
Q:
	bi = 4
	bj = s - 1
	if bj != 0 {
		aK = A
		h = h + bi
		aL = B
		i = i + bi
		j = C
		s = bj
		goto x
	}
	goto d
R:
	m.G0 = q + 16
	goto S
}
func Fn3792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, c, J, aj int32
	var x, K, ak, a2, a3, a4, a5, a6, a7, a8, f, a9, ba, al, am, bb int32
	var y, e, bc, z, bd, an, A, be, bf, bg, bh, bi, t, bj, bk, bl int32
	var bm, bn, L, B, ao, N, ap, bo, bp, bq, br, bs, bt, bu, O, bv int32
	var aq, P, Q, R, bw, ar, bx, by, h, bz, as, bA, bB, at, S, bC int32
	var au, bD, bE, av, aw, ax, bF, bG, bH, bI, bJ, bK, u, bL, bM, bN int32
	var ay, bO, d, bP, az, T, C, bQ, aA, i, aB, j, bR, bS, v, aC int32
	var bT, bU, aD, bV, aE, aF, bW, aG, U, bX, bY, bZ, V, b0, aH, W int32
	var aI, aJ, X, Y, Z, b1, b2, b3, aK, b4, b5, aa, w, D, E, b6 int32
	var b7, F, b8, aL, b9, ca, ab, cb, cc, cd, ac, ce, ad, cf, cg, ch int32
	var ci, cj, G, ck, cl, cm, cn, ae, af, aM, aN, co, cp, cq, cr, cs int32
	var ct, cu, aO, cv, cw, H, cx, ag, ah, ai, cy, aP, aQ, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, I, cI, cJ, cK, cL, cM, k, l, n, o int32
	var p, q, cN, cO, cP, cQ, cR, cS, r, cT, cU, cV int32
	var cW int64
	_, _ = b9, cz
	s = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	c = l0
	J = l1
	aj = s
	x = s
	K = s
	ak = s
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	f = s
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	y = aj
	e = ak
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	z = J
n:
	bd = m.G1
	an = 0
	if base.B2i32(bd == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	d = y
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	T = z
	C = K
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	aA = C
t:
	i = T
	aB = x
	j = aA
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto v
	}
	v = base.B2i32(j <= 0)
w:
	if v != 0 {
		goto x
	}
	aC = 1
y:
	if aC != 0 {
		goto z
	}
	aF = v
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	U = aF
C:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	V = U
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	aI = i
	aJ = j
G:
	X = aI
	Y = V
	Z = aJ
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	aK = X
J:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	w = aK
	D = Y
	E = Z
L:
	b6 = m.G1
	if b6 == 0 {
		goto M
	}
	F = w
N:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	ab = F
c:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	ac = c
R:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
b:
	cM = m.G1
	if cM == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aW
	J = a1
	aj = aX
	x = a0
	K = aY
	ak = aZ
	goto h
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = q
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = a8
	goto j
k:
	ba = m.G0
	al = 32
	am = ba - al
	m.G0 = am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+208))))
	y = base.B2i32(bb&al == 0)
	e = am
	goto l
m:
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	z = e + 16
	goto n
o:
	A = 0
	be = m.G1
	if be == 2 {
		goto V
	}
	L = 16868145
	B = z
	ao = A
	N = A
	ap = A
W:
	bo = m.G1
	if bo == 2 {
		goto X
	}
	O = A
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	Q = ao
	R = ap
aa:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(O == ar) != 0 {
		goto ab
	}
	h = Q
ac:
	bz = m.G1
	if bz == 0 {
		goto ad
	}
	S = N
ae:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if bE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		k = c
		l = z
		n = y
		o = x
		p = K
		q = 0
		goto a
	}
	d = ay
	goto p
V:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = bj
	B = bn
	ao = bk
	N = bl
	ap = bm
	goto W
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ax
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = R
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	ay = 0
	goto d
X:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	O = bu
	goto Y
Z:
	aq = m.G0
	P = aq - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = B
	Q = aq
	R = P
	goto aa
ab:
	m.StepsLeft = b - 1
	bx = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		av = Q
		aw = N
		ax = 0
		goto e
	}
	h = bx
	goto ac
ad:
	as = h + 12
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bA&32 != 0 {
		goto ai
	}
	at = as
aj:
	S = at
	goto ae
ai:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bB
	goto aj
af:
	m.StepsLeft = b - 1
	Fn3923(m, h, S, L, B)
	a = m.M
	b = m.StepsLeft
	au = 1
	bD = m.G1
	if bD == au {
		av = h
		aw = S
		ax = au
		goto e
	}
	goto ag
ah:
	m.G0 = R + 16
	ay = h
	goto d
q:
	az = *(*int32)(unsafe.Add(a, uint32(c+220)))
	T = az
	C = base.B2i32(az == 0)
	goto r
s:
	if C != 0 {
		X = T
		Y = x
		Z = C
		goto H
	}
	aA = 0
	goto t
v:
	v = aB
	goto w
x:
	aC = bR
	goto y
z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto ak
	}
	aE = v
al:
	aF = aE
	goto A
ak:
	m.StepsLeft = b - 1
	bU = Fn4020(m, d, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bV = m.G1
	if bV == aD {
		k = c
		l = i
		n = d
		o = v
		p = j
		q = aD
		goto a
	}
	aE = bU
	goto al
B:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cW
	U = aG
	goto C
D:
	m.StepsLeft = b - 1
	bY = Fn3921(m, d, 16867997, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = c
		l = i
		n = d
		o = U
		p = j
		q = 2
		goto a
	}
	V = bY
	goto E
F:
	aH = j + 1
	W = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if W != 0 {
		i = W
		aB = V
		j = aH
		goto u
	}
	aI = W
	aJ = aH
	goto G
I:
	m.StepsLeft = b - 1
	b2 = Fn4020(m, d, 16933678, 2)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = c
		l = X
		n = d
		o = Y
		p = Z
		q = 3
		goto a
	}
	aK = b2
	goto J
K:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+144)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa
	w = aa
	D = base.B2i32(aa == 2)
	E = b5
	goto L
M:
	if D != 0 {
		ab = w
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if b7 == 0 {
		ab = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+144))) = 2
	F = e + 28
	goto N
O:
	aL = 1
	m.StepsLeft = b - 1
	b9 = Fn1945(m, aL, F, E)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aL {
		k = c
		l = F
		n = d
		o = D
		p = E
		q = 4
		goto a
	}
	goto P
Q:
	if d == 2 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cc == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+148)))
	ac = cd
	goto R
S:
	ad = 0
	cf = m.G1
	if cf == 2 {
		goto am
	}
	ae = ac
	af = d
	aM = ad
	aN = ad
an:
	co = m.G1
	if co == 2 {
		goto ao
	}
	aO = ad
ap:
	cv = m.G1
	if cv == 0 {
		goto aq
	}
	ag = af
	ah = aM
	ai = aN
ar:
	cy = m.G1
	aP = 0
	if base.B2i32(cy == aP)|base.B2i32(aO == aP) != 0 {
		goto as
	}
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		k = ac
		l = ab
		n = d
		o = D
		p = E
		q = 5
		goto a
	}
	goto b
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ae = ck
	af = cl
	aM = cn
	aN = cm
	goto an
av:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ah
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto f
ao:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aO = cu
	goto ap
aq:
	cw = m.G0
	H = cw - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = af
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	ag = cx
	ah = H + 12
	ai = H
	goto ar
as:
	aQ = 1
	m.StepsLeft = b - 1
	cz = Fn5004(m, ae, ag, aQ, ah)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aQ {
		goto av
	}
	goto at
au:
	m.G0 = ai + 16
	goto f
T:
	m.G0 = e + 32
	goto U
}
func Fn3824(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, aV, aW, aX, b, ab int32
	var ac, ad, ae, af, ag, aY, aZ, a0, a1, a2, a3, a4, t, a5, a6, g int32
	var ah, O, ai, aj, a7, ak, x, r, u, v, y, P, a8, al, s, a9 int32
	var ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, bm, d, w int32
	var Q, z, R, am, an, ao, S, bn, bo, bp, bq, br, bs, bt, T, bu int32
	var bv, ap, bw, bx, by, aq, ar, bz, bA, A, B, U, V, bB, as, bC int32
	var bD, at, bE, au, bF, av, bG, bH, bI, C, W, X, Y, bJ, bK, aw int32
	var bL, ax, bM, ay, az, aA, aB, aC, bN, bO, bP, bQ, bR, bS, f, bT int32
	var bU, bV, bW, bX, bY, D, bZ, b0, b1, E, F, G, b2, aD, b3, aE int32
	var Z, aa, b4, aF, b5, h, l, b6, b7, b8, aG, b9, ca, cb, aH, cc int32
	var cd, H, ce, cf, aI, i, cg, n, ch, ci, cj, aJ, o, p, ck, aK int32
	var cl, cm, aL, cn, I, J, K, L, N, co, cp, cq, cr, cs, ct, q int32
	var cu, cv, cw int32
	j = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	b = l0
	ab = j
	ac = j
	ad = j
	ae = j
	af = j
	ag = j
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	t = j
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	x = ab
	r = ac
	u = ad
	v = ae
	y = af
	P = ag
j:
	a8 = m.G1
	al = 0
	if base.B2i32(a8 == al)|base.B2i32(t == al) != 0 {
		goto k
	}
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	D = x
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	E = D
	F = v
	G = y
p:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
r:
	aE = E
	Z = F
	aa = G
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	h = aE
	l = r
u:
	b6 = m.G1
	if b6 != 0 {
		goto v
	}
	if h != 0 {
		o = h
		p = l
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if b7 != 95 {
		o = h
		p = l
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+208))))
	aG = b8 & 8
w:
	b9 = m.G1
	if aG|b9 == 0 {
		goto x
	}
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
	H = l
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	aI = H
C:
	i = aI
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	aJ = h
F:
	o = aJ
	p = i
a:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(t == 3) != 0 {
		goto G
	}
	aL = b
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = aR
	ab = aS
	ac = aX
	ad = aT
	ae = aU
	af = aV
	ag = aW
	goto f
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = N
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = P
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	m.StepsLeft = c
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	t = a4
	goto h
i:
	a6 = m.G0
	g = a6 - 32
	m.G0 = g
	ah = b + 116
	O = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	ai = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aj = b + 40
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 16792991
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a7 - ak
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ai - ak
	x = g + 16
	r = O
	u = g
	v = ah
	y = ai
	P = aj
	goto j
k:
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto J
	}
	d = b
	w = x
	Q = 16804314
	z = u
	R = s
	am = s
	an = s
	ao = s
	S = s
K:
	bn = m.G1
	if bn == 2 {
		goto L
	}
	T = s
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	A = w
	B = am
	U = an
	V = ao
O:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(T == as) != 0 {
		goto P
	}
	at = A
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	C = d
	W = at
	X = R
	Y = S
S:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(T == 1) != 0 {
		goto T
	}
	ax = C
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
c:
	bW = m.G1
	if bW == 1 {
		I = x
		J = r
		K = v
		L = y
		N = 0
		goto b
	}
	goto l
J:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = be
	w = bm
	Q = bf
	z = bg
	R = bh
	am = bi
	an = bj
	ao = bk
	S = bl
	goto K
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aB
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 36
	goto c
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	T = bt
	goto M
N:
	bv = m.G0
	ap = bv - 16
	m.G0 = ap
	if w != 0 {
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+40)))
	by = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aq = bx - by
	ar = d + 116
X:
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = *(*int32)(unsafe.Add(a, uint32(d+148)))
	A = bA
	B = ap
	U = aq
	V = bz
	goto O
W:
	bw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aq = bw
	ar = w + 8
	goto X
P:
	m.StepsLeft = c - 1
	bC = Fn1903(m, A)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ay = d
		az = A
		aA = R
		aB = S
		aC = 0
		goto d
	}
	at = bC
	goto Q
R:
	au = d + 208
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bF | 512
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	av = d + 212
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	bH = *(*int32)(unsafe.Add(a, uint32(d+124)))
	bI = *(*int32)(unsafe.Add(a, uint32(d+128)))
	C = bI
	W = av
	X = bG
	Y = bH
	goto S
T:
	m.StepsLeft = c - 1
	bK = Fn1015(m, X, Y, V, U, C, Q, z)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		ay = C
		az = W
		aA = X
		aB = Y
		aC = aw
		goto d
	}
	ax = bK
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(W))) = ax
	m.G0 = B + 16
	goto c
m:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	D = base.B2i32(r != bY)
	goto n
o:
	if D != 0 {
		aE = D
		Z = v
		aa = y
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	E = b1
	F = u + 16
	G = b0
	goto p
q:
	m.StepsLeft = c - 1
	Fn3778(m, b, E, F, r, G)
	a = m.M
	c = m.StepsLeft
	aD = 1
	b3 = m.G1
	if b3 == aD {
		I = E
		J = r
		K = F
		L = G
		N = aD
		goto b
	}
	goto r
t:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	h = base.B2i32(uint32(b5) <= uint32(aF))
	l = aF
	goto u
v:
	aG = h
	goto w
x:
	ca = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if uint32(ca) < 2 {
		i = l
		goto D
	}
	goto y
z:
	aH = 1
	m.StepsLeft = c - 1
	cc = Fn3806(m, b, aH)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == aH {
		I = h
		J = l
		K = Z
		L = aa
		N = 2
		goto b
	}
	H = cc
	goto A
B:
	if H != 0 {
		o = h
		p = H
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aI = cf
	goto C
E:
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = n
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ch != 13 {
		o = n
		p = i
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(ci) <= uint32(n) {
		o = n
		p = i
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cj != 10 {
		o = n
		p = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = i + 2
	aJ = n
	goto F
G:
	aK = 0
	m.StepsLeft = c - 1
	cl = Fn3826(m, b, 314, aK, 10, aK)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		I = o
		J = p
		K = Z
		L = aa
		N = 3
		goto b
	}
	aL = cl
	goto H
I:
	m.G0 = u + 32
	m.StepsLeft = c
	return aL
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var d, p, q, r, ag, ah, ai, aj, ak, a3, a4, a5, a6, a7, a8, a9 int32
	var l, ba, bb, C, al, bc, D, am, bd, be, an, ao, ap, bf, c, n int32
	var f, P, Q, bg, aq, E, bh, bi, bj, bk, bl, R, bm, bn, bo, h int32
	var ar, as, bp, bq, br, bs, bt, bu, bv, at, bw, au, F, S, av, bx int32
	var aw, ax, T, G, by, ay, U, bz, az, bA, bB, V, bC, bD, bE, bF int32
	var aA, aB, W, aC, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, X, bQ int32
	var bR, bS, H, bT, o, bU, aD, I, bV, bW, aE, bX, aF, bY, aG, aH int32
	var bZ, Y, Z, b0, i, s, J, j, b1, t, u, b2, aI, b3, b4, b5 int32
	var b6, b7, aJ, b8, b9, K, aK, ca, L, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aL, cj, ck, aa, cl, aM, cm, cn, ab, co, cp, cq, cr, cs, ct int32
	var aN, cu, cv, cw, aO, cx, N, cy, O, cz, cA, cB, cC, cD, cE, ac int32
	var ad, ae, af, cF, cG, cH, cI, v, w, x, y, z, A, B, cJ, cK int32
	var cL, cM, cN, cO, g, cP, cQ, cR int32
	_, _ = cA, cG
	k = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = l0
	p = l1
	q = l2
	r = l3
	ag = k
	ah = k
	ai = k
	aj = k
	ak = k
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	l = k
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	c = ag
	n = ah
	f = ai
	P = aj
	Q = ak
k:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(l == aq) != 0 {
		goto l
	}
	o = P
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	I = p
o:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	aF = I
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	i = aF
	s = q
	J = r
	j = n
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	t = s
	u = J
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	N = j
w:
	cy = m.G1
	if cy != 0 {
		goto x
	}
	O = c + 12
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	cC = m.G1
	if cC == 0 {
		goto B
	}
C:
	ac = t
	ad = u
	ae = N
	af = O
c:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(l == 4) != 0 {
		goto D
	}
E:
	cI = m.G1
	if cI == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aU
	p = a2
	q = aV
	r = aW
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	goto g
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = B
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Q
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 36
	m.StepsLeft = b
	return
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	l = a9
	goto i
j:
	bb = m.G0
	C = bb - 48
	m.G0 = C
	al = d + 4
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&3145728 != 0 {
		goto H
	}
	ao = 0
	ap = D
I:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = 0
	bf = 520
	*(*uint16)(unsafe.Add(a, uint32(C)+24)) = uint16(bf)
	c = C
	n = al
	f = ao
	P = ap
	Q = bc
	goto k
H:
	am = d + 12
	bd = base.B2i32(D&8192 == 0)
	if D&8192 == 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	an = be
K:
	ao = p - an
	ap = bd
	goto I
J:
	an = am
	goto K
l:
	E = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	h = d
	ar = E
	as = E
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	at = E
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	F = ar
	S = as
	av = E
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	T = F
	G = S
S:
	by = m.G1
	if G != 0 {
		goto T
	}
	ay = 1
U:
	U = 0
	bz = m.G1
	if base.B2i32(bz == U)|base.B2i32(at == U) != 0 {
		goto V
	}
	az = U
W:
	if az != 0 {
		goto X
	}
	V = T
Y:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	aA = V
	aB = G
aa:
	W = aA
	aC = aB
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bT = m.G1
	if bT == 1 {
		v = p
		w = q
		x = r
		y = n
		z = f
		A = P
		B = 0
		goto a
	}
	o = H
	goto m
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h = bm
	ar = bn
	as = bo
	goto M
ad:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	H = 0
	goto b
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	at = bv
	goto O
P:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	F = au
	S = -13
	av = base.B2i32(uint32(au&532676608) < 12582912)
	goto Q
R:
	if av != 0 {
		W = F
		aC = S
		goto ab
	}
	aw = 127
	ax = int32(uint32(F)>>22) & aw
	T = ax
	G = base.B2i32(ax != aw)
	goto S
T:
	ay = by
	goto U
V:
	az = ay
	goto W
X:
	m.StepsLeft = b - 1
	bA = Fn604(m, h)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	V = bA
	goto Y
Z:
	m.StepsLeft = b - 1
	bD = Fn611(m, V)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = bF
	aB = -12 - bE
	goto aa
ac:
	if W&8192 == 0 {
		goto ae
	}
	if W&1073745920 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	H = bJ
	goto b
ae:
	m.StepsLeft = b - 1
	bH = Fn1436(m, h)
	a = m.M
	b = m.StepsLeft
	H = bH + aC
	goto b
af:
	bI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	H = bI
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2335
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2336
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aD
	I = c + 16
	goto o
p:
	m.StepsLeft = b - 1
	bW = Fn3926(m, I, q, r)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bX = m.G1
	if bX == aE {
		v = I
		w = q
		x = r
		y = n
		z = f
		A = o
		B = aE
		goto a
	}
	aF = bW
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	aG = d + 12
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&8192 != 0 {
		goto ag
	}
	Y = aG
ah:
	Z = aH & 3145728
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = b0 - Y
	s = base.B2i32(Z == 0)
	J = Z
	j = Y
	goto s
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	Y = bZ
	goto ah
t:
	if s != 0 {
		ac = s
		ad = J
		ae = j
		af = f
		goto c
	}
	if i <= f {
		ac = s
		ad = J
		ae = j
		af = f
		goto c
	}
	t = j + f
	u = i + j
	goto u
v:
	aI = 0
	b3 = m.G1
	if b3 == 2 {
		goto ai
	}
	K = d
	aK = aI
aj:
	ca = m.G1
	if ca != 0 {
		goto ak
	}
	L = 0
al:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto am
	}
	aL = aI
an:
	if base.B2i32(cb == 0)|base.B2i32(aL == 0) != 0 {
		goto ao
	}
	aa = K
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		v = i
		w = t
		x = u
		y = j
		z = f
		A = o
		B = 2
		goto a
	}
	N = aO
	goto w
ar:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aO = 0
	goto d
ai:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	K = b8
	aK = b9
	goto aj
ak:
	L = aK
	goto al
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aL = ci
	goto an
ao:
	m.StepsLeft = b - 1
	cj = Fn604(m, K)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ar
	}
	aa = cj
	goto ap
aq:
	if aa < 0 {
		ab = L
		goto e
	}
	aM = aa & 16777215
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	if cm <= aM {
		ab = L
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aM*12)+uint32(_consts[46])))
	ab = cn
e:
	aO = ab
	goto d
x:
	O = f
	goto y
z:
	m.StepsLeft = b - 1
	cA = Fn3990(m, t, u, N, O)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		v = i
		w = t
		x = u
		y = N
		z = O
		A = o
		B = 3
		goto a
	}
	goto A
B:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cD | cE&-3145729
	goto C
D:
	m.StepsLeft = b - 1
	cG = Fn3980(m, d, i)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		v = i
		w = ac
		x = ad
		y = ae
		z = af
		A = o
		B = 4
		goto a
	}
	goto E
F:
	m.G0 = c + 48
	goto G
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, aD, aE, aF, aG, aH, b, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, g, j, k, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, aW, aX, aY, aZ, a0, a1, a2, af, a3, ag, ah, ai, a4 int32
	var aj, ak, al, o, z, A, B, C, D, am, E, f, an, F, G, a5 int32
	var p, a6, a7, a8, a9, ba, l, q, r, bb, ao, bc, ap, s, H, t int32
	var h, bd, I, be, bf, bg, bh, u, v, w, bi, aq, bj, bk, J, bl int32
	var bm, ar, as, at, n, i, bn, bo, au, K, L, N, bp, x, O, P int32
	var av, bq, aw, ax, Q, ay, az, br, y, R, S, T, bs, aA, aB, aC int32
	var bt, bu, bv, bw, bx, by, c, bz, bA, bB int32
	d = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	g = l0
	j = l1
	k = l2
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	ab = d
	ac = d
	ad = d
	ae = d
e:
	aW = m.G1
	if aW == 2 {
		goto f
	}
	af = d
g:
	a3 = m.G1
	if a3 == 0 {
		goto h
	}
	aj = U
	ak = V
	al = X
	o = Y
	z = Z
	A = aa
	B = ab
	C = ac
	D = ad
i:
	am = g
	E = aj
	f = ak
	an = W
	F = al
	G = ae
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	q = am
	r = an
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	s = q
	H = E
	t = r
	h = G
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	u = s
	v = H
	w = t
p:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(af == aq) != 0 {
		goto q
	}
	J = u
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	ar = v
	as = w
t:
	at = J
	n = ar
	i = as
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	au = at
	K = n
	L = i
	N = h
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	x = K
	O = L
	P = N
b:
	if x != 0 {
		goto y
	}
	av = f
z:
	bq = m.G1
	if bq != 0 {
		goto A
	}
	aw = av
B:
	ax = x
	Q = aw
	ay = O
	az = P
C:
	br = m.G1
	if br == 0 {
		goto D
	}
	y = ax
	R = Q
	S = ay
	T = az
c:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 56
	aH = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = aI
	j = aV
	k = aJ
	U = aM
	V = aK
	W = aL
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto e
F:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 56
	m.StepsLeft = e
	return 0
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	af = a2
	goto g
h:
	ag = -1
	ah = g + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aj = ai
	ak = int32(int64(ag<<(uint(ai)%32))^int64(ag)) & j
	al = j
	o = g + 4
	z = ah
	A = a4
	B = g + 2
	C = g + 16
	D = g + 8
	goto i
k:
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch a6 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f<<2+p)))
	l = ba
a:
	q = l
	r = base.B2i32(uint32(l) < 2)
	goto l
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(f<<2+p)))
	l = a9
	goto a
H:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+p))))
	l = a8
	goto a
G:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	l = a7
	goto a
m:
	if r != 0 {
		au = q
		K = E
		L = r
		N = G
		goto w
	}
	ao = A + q*12
	bc = *(*int32)(unsafe.Add(a, uint32(ao-24)))
	ap = 0
	s = ao
	H = ap
	t = ap
	h = base.B2i32(bc != j)
	goto n
o:
	if h != 0 {
		at = s
		n = H
		i = t
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(s-20)))
	be = base.B2i32(k == I)
	if k == I {
		ax = be
		Q = f
		ay = t
		az = h
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	u = I
	v = bh
	w = bg
	goto p
q:
	m.StepsLeft = e - 1
	bj = m.T0[w].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	e = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto F
	}
	J = bj
	goto r
s:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = base.B2i32(v != bm)
	as = base.B2i32(J == 0)
	goto t
v:
	if n != 0 {
		x = n
		O = i
		P = h
		goto b
	}
	if i != 0 {
		x = n
		O = i
		P = h
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	y = bo
	R = f
	S = i
	T = h
	goto c
x:
	if au != 0 {
		y = K
		R = f
		S = L
		T = N
		goto c
	}
	m.StepsLeft = e
	return -1
y:
	av = -2
	goto z
A:
	aw = f
	goto B
D:
	m.StepsLeft = e
	return Q
E:
	aA = int32(uint32(F) >> 11)
	aB = aA + R*5 + 1
	aC = -1
	am = aB
	E = y
	f = aB & int32(int64(aC<<(uint(y)%32))^int64(aC))
	an = S
	F = aA
	G = T
	goto j
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aR, aS, aT, aU, aV, r, aW, aX, aY, aZ, a0, a1, t, u, c int32
	var ak, v, U, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, al, f, bb int32
	var am, bc, bd, g, be, bf, w, bg, bh, bi, bj, bk, x, bl, bm, bn int32
	var bo, bp, d, an, ao, V, W, bq, br, bs, bt, bu, bv, bw, C, bx int32
	var ap, D, E, by, aq, bz, ar, bA, bB, e, bC, F, X, G, H, bD int32
	var as, at, I, J, bE, au, bF, bG, av, bH, aw, Y, bI, bJ, ax, bK int32
	var ay, az, Z, aa, bL, bM, bN, bO, aA, i, bP, aB, ab, ac, ad, ae int32
	var af, bQ, bR, bS, bT, bU, bV, y, bW, bX, bY, aC, bZ, b0, b1, aD int32
	var aE, K, L, b2, aF, b3, b4, b5, aG, z, b6, ag, aH, b7, b8, N int32
	var b9, O, j, ca, cb, P, k, cc, aI, cd, ce, ah, cf, Q, cg, A int32
	var ch, ci, cj, aJ, ck, R, cl, cm, cn, S, co, cp, aK, cq, cr, aL int32
	var aM, aN, aO, ai, T, cs, aP, aQ, ct, cu, cv, aj, cw, cx, cy, l int32
	var n, o, p, q, cz, cA, cB, cC, cD, cE, s, cF, cG, cH int32
	B = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	t = l0
	u = l1
	c = l2
	ak = B
	v = B
	U = B
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	h = B
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	f = ak
l:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(h == am) != 0 {
		goto m
	}
	g = U
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	K = t
	L = u
t:
	b2 = m.G1
	if K != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	z = L
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	O = K
	j = v
z:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	P = O
	k = z
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	Q = P
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	A = Q
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		aK = A
		goto I
	}
	aJ = A
J:
	ck = m.G1
	if ck != 0 {
		goto K
	}
	R = f + 12
L:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	S = R
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	aK = S
I:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
	aN = aK
	aO = k
R:
	ai = aN
	T = aO
d:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	aP = ai
	aQ = T
T:
	ct = m.G1
	if ct == 0 {
		goto U
	}
	aj = aP
V:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
X:
	cy = m.G1
	if cy == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = aW
	u = a1
	c = aX
	ak = aY
	v = aZ
	U = a0
	goto h
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = q
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = p
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = a8
	goto j
k:
	ba = m.G0
	al = ba - 16
	m.G0 = al
	f = al
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn4259(m, t, u, 40960)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = t
		n = u
		o = v
		p = U
		q = 0
		goto a
	}
	g = bc
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	goto p
q:
	w = 0
	bg = m.G1
	if bg == 2 {
		goto Z
	}
	d = c
	an = w
	ao = w
	V = w
	W = w
aa:
	bq = m.G1
	if bq == 2 {
		goto ab
	}
	C = w
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	D = an
	E = ao
ae:
	by = m.G1
	if E != 0 {
		goto af
	}
	aq = 1
ag:
	if aq == 0 {
		i = D
		goto b
	}
	bz = m.G1
	ar = 0
	if base.B2i32(bz == ar)|base.B2i32(C == ar) != 0 {
		goto ah
	}
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	F = D
	X = E
	G = V
	H = W
ak:
	bD = m.G1
	if bD == 0 {
		goto al
	}
	I = F
	J = X
am:
	bE = m.G1
	if J != 0 {
		goto an
	}
	au = 1
ao:
	if au != 0 {
		goto ap
	}
	Y = I
aq:
	bI = m.G1
	if bI == 0 {
		goto ar
	}
	ay = Y
	az = J
as:
	Z = ay
	aa = az
at:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	bN = m.G1
	if bN == 0 {
		goto aw
	}
	aA = Z
ax:
	i = aA
b:
	bP = m.G1
	aB = 3145728
	if base.B2i32(bP == 0)&base.B2i32(i&aB == aB) != 0 {
		goto ay
	}
e:
	aC = 1
	bZ = m.G1
	if bZ == aC {
		l = t
		n = u
		o = v
		p = g
		q = aC
		goto a
	}
	goto r
Z:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = bl
	an = bp
	ao = bm
	V = bo
	W = bn
	goto aa
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = af
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ad
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	goto e
ab:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	C = bw
	goto ac
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ap
	E = base.B2i32(ap&1074321408 == 0)
	goto ae
af:
	aq = by
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ab = D
		ac = E
		ad = V
		ae = W
		af = 0
		goto c
	}
	goto ai
aj:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&8192 == 0 {
		i = e
		goto b
	}
	if e&1073745920 == 0 {
		i = e
		goto b
	}
	if d == 0 {
		i = e
		goto b
	}
	if d&3 != 0 {
		i = e
		goto b
	}
	if e&31 == 27 {
		i = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	F = e
	X = 1
	G = base.B2i32(uint32(e&532676608) < 12582912)
	H = bC
	goto ak
al:
	if G != 0 {
		Z = F
		aa = X
		goto at
	}
	as = 127
	at = int32(uint32(F)>>22) & as
	I = at
	J = base.B2i32(at != as)
	goto am
an:
	au = bE
	goto ao
ap:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(C == 1) != 0 {
		goto az
	}
	aw = I
aA:
	Y = aw
	goto aq
az:
	m.StepsLeft = b - 1
	bG = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		ab = I
		ac = J
		ad = G
		ae = H
		af = av
		goto c
	}
	aw = bG
	goto aA
ar:
	m.StepsLeft = b - 1
	bJ = Fn611(m, Y)
	a = m.M
	b = m.StepsLeft
	ax = bJ + 12
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = ax
	az = bK
	goto as
au:
	m.StepsLeft = b - 1
	Fn3975(m, d, H, 0, aa)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ab = Z
		ac = aa
		ad = G
		ae = H
		af = 2
		goto c
	}
	goto av
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bO
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -3145729
	goto e
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 127
	aE = int32(uint32(b1)>>22) & aD
	K = base.B2i32(aE != aD)
	L = aE
	goto t
u:
	aF = b2
	goto v
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto aB
	}
	aG = L
aC:
	z = aG
	goto x
aB:
	m.StepsLeft = b - 1
	b4 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		l = K
		n = L
		o = v
		p = g
		q = 2
		goto a
	}
	aG = b4
	goto aC
y:
	ag = 0
	if z < ag {
		N = ag
		goto f
	}
	aH = z & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b7 <= aH {
		N = ag
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aH*12)+uint32(_consts[46])))
	N = b8
f:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(N+71))))
	O = b9 & 1
	j = N
	goto z
A:
	if O != 0 {
		aP = O
		aQ = z
		goto T
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	P = base.B2i32(cb == 0)
	k = 2
	goto B
C:
	if P != 0 {
		ai = P
		T = k
		goto d
	}
	aI = c + 12
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cd&32 != 0 {
		goto aD
	}
	ah = aI
aE:
	cf = base.B2i32(ah == 0)
	if ah == 0 {
		ai = cf
		T = k
		goto d
	}
	Q = base.B2i32(uint32(g) < 4194304)
	goto D
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	ah = ce
	goto aE
E:
	if Q != 0 {
		aJ = Q
		goto J
	}
	A = f + 12
	goto F
G:
	m.StepsLeft = b - 1
	Fn4260(m, c, c, A, j)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = A
		n = k
		o = j
		p = g
		q = 3
		goto a
	}
	goto H
K:
	R = aJ
	goto L
M:
	m.StepsLeft = b - 1
	cm = Fn4261(m, c, R, j)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		l = R
		n = k
		o = j
		p = g
		q = 4
		goto a
	}
	S = cm
	goto N
O:
	m.StepsLeft = b - 1
	Fn4034(m, c, S)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		l = S
		n = k
		o = j
		p = g
		q = 5
		goto a
	}
	goto P
Q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aL = cr & 4
	if aL != 0 {
		goto aF
	}
	aM = 2
aG:
	aN = aL
	aO = aM
	goto R
aF:
	aM = c
	goto aG
S:
	m.G0 = f + 16
	m.StepsLeft = b
	return T
U:
	cu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	cv = *(*int32)(unsafe.Add(a, _consts[73]))
	aj = cv
	goto V
W:
	m.StepsLeft = b - 1
	Fn1016(m, aj, 16802348, f)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		l = aj
		n = aQ
		o = j
		p = g
		q = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, G, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, a1 int32
	var a2, a3, a4, a5, a6, a7, p, a8, a9, al, am, H, n, q, ba, r int32
	var I, s, an, ao, o, t, u, k, bb, J, v, i, bc, ap, aq, ar int32
	var K, L, bd, as, be, bf, N, bg, O, e, bh, bi, at, bj, w, bk int32
	var au, x, h, bl, y, bm, bn, bo, P, av, z, g, l, bp, bq, br int32
	var A, bs, bt, aw, ax, ay, bu, az, Q, R, aA, bv, bw, aB, S, aC int32
	var B, aD, aE, aF, aG, aH, aI, bx, C, D, E, F, by, aJ, T, bz int32
	var U, V, W, X, Y, Z, aa, bA, bB, bC, bD, bE, bF, d, bG, bH int32
	var bI int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	G = l0
	ab = l1
	j = l2
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	p = f
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	H = ac
	n = af
	q = ah
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	r = ai
l:
	I = G
	s = ab
	an = H
	ao = ad
	o = ae
	t = ag
	u = aj
	k = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto n
	}
	v = an
	i = ao
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = v
q:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(p == as) != 0 {
		goto r
	}
	N = i
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
u:
	O = L
	e = N
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	w = u
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	x = O
	h = t
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	z = x
	g = o
	l = k
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	A = z
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = A
	aE = e
F:
	aF = aD
	aG = aE
	aH = g
	aI = l
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	C = aF
	D = aG
	E = aH
	F = aI
a:
	by = m.G1
	if by == 0 {
		goto I
	}
J:
	T = q
c:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
	aO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aP
	ab = a0
	j = aQ
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aW
	ai = aX
	aj = aY
	ak = aZ
	goto f
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 48
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	p = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	am = 0
	H = base.B2i32(G <= am)
	n = al
	q = am
	goto j
k:
	if H != 0 {
		T = q
		goto c
	}
	r = j + 12
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	v = base.B2i32(J == 0)
	i = J
	goto o
p:
	if v != 0 {
		K = v
		goto d
	}
	ap = i & 3
	if ap != 0 {
		K = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		O = ar
		e = i
		goto v
	}
	K = ar
d:
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	be = Fn2845(m, i, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		U = L
		V = i
		W = o
		X = t
		Y = u
		Z = k
		aa = 0
		goto b
	}
	N = be
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	goto u
w:
	m.StepsLeft = b - 1
	bi = Fn631(m, j, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bj = m.G1
	if bj == at {
		U = O
		V = e
		W = o
		X = t
		Y = u
		Z = k
		aa = at
		goto b
	}
	w = bi
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = base.B2i32(au == 0)
	h = au
	goto z
A:
	if x != 0 {
		aF = x
		aG = e
		aH = o
		aI = k
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bm = base.B2i32(y < h)
	if y < h {
		C = bm
		D = e
		E = y
		F = k
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bn&32 != 0 {
		goto L
	}
	P = r
M:
	av = P + y
	z = P
	g = av - h
	l = av
	goto B
L:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	P = bo
	goto M
C:
	m.StepsLeft = b - 1
	bq = Fn3536(m, w, z, g, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		U = z
		V = e
		W = g
		X = h
		Y = w
		Z = l
		aa = 2
		goto b
	}
	A = bq
	goto D
E:
	bt = base.B2i32(A != g)
	if A != g {
		C = bt
		D = e
		E = g
		F = l
		goto a
	}
	aw = e + 12
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ay = base.B2i32(ax&32 == 0)
	if ax&32 == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = bu
O:
	if h != 0 {
		goto P
	}
Q:
	B = 0
R:
	if B != 0 {
		C = B
		D = ay
		E = g
		F = l
		goto a
	}
	aD = B
	aE = ay
	goto F
N:
	az = aw
	goto O
P:
	Q = g
	R = az
	aA = h
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = bv - bw
	if aB != 0 {
		B = aB
		goto R
	}
	S = 1
	aC = aA - S
	if aC != 0 {
		Q = Q + S
		R = R + S
		aA = aC
		goto S
	}
	goto Q
H:
	T = 6
	goto c
I:
	aJ = I - 1
	if aJ != 0 {
		I = aJ
		s = s + 4
		an = C
		ao = D
		o = E
		t = h
		u = w
		k = F
		goto m
	}
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return T
}
func Fn4235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, aH, C, n int32
	var X, o, Y, g, h, aI, aJ, aK, aL, aM, aN, aO, i, aP, Z, aa int32
	var D, p, aQ, ab, aR, aS, aT, aU, aV, aW, aX, d, aY, aZ, a0, a1 int32
	var a2, a3, a4, ac, a5, a6, a7, ad, E, a8, ae, af, a9, ba, ag, bb int32
	var bc, bd, be, bf, bg, ah, bh, bi, bj, bk, bl, O, bm, j, bn, bo int32
	var ai, bp, x, bq, aj, br, bs, bt, k, bu, ak, y, F, z, bv, bw int32
	var bx, G, by, bz, bA, A, c, al, am, P, bB, bC, an, ao, H, I int32
	var bD, ap, bE, bF, bG, aq, J, bH, Q, ar, bI, bJ, R, as, bK, K int32
	var B, L, S, T, bL, bM, bN, N, bO, bP, bQ, at, au, bR, bS, U int32
	var av, V, W, bT, bU, q, r, s, t, u, v, w, bV, bW, bX, bY int32
	var bZ, b0, l, b1, b2, b3 int32
	e = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	C = l0
	n = e
	X = e
	o = e
	Y = e
	g = e
	h = e
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	i = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	D = X
	p = Y
l:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(i == ab) != 0 {
		goto m
	}
	j = C
n:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	x = D
p:
	bq = m.G1
	if x != 0 {
		goto q
	}
	aj = 1
r:
	if aj != 0 {
		goto s
	}
	c = j
	al = n
	am = x
	P = o
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	H = al
	I = am
v:
	bD = m.G1
	if I != 0 {
		goto w
	}
	ap = 1
x:
	if ap != 0 {
		goto y
	}
	J = H
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	K = J
	B = I
	L = P
	S = g
	T = h
B:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 5) != 0 {
		goto C
	}
	N = K
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	av = c
F:
	V = av
	W = N
c:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = aB
	n = aH
	X = aC
	o = aD
	Y = aE
	g = aF
	h = aG
	goto h
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = w
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto j
k:
	Z = m.G0
	aa = Z - 16
	m.G0 = aa
	D = Z
	p = aa
	goto l
m:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	d = C
I:
	aY = m.G1
	if aY == 2 {
		goto J
	}
	ac = 0
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	E = d
M:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(ac == ae) != 0 {
		goto N
	}
	ag = E
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		q = C
		r = n
		s = D
		t = o
		u = g
		v = h
		w = 0
		goto a
	}
	j = O
	goto n
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	d = aX
	goto I
Q:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = af
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + ah
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ah
	O = 0
	goto b
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ac = a4
	goto K
L:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6&31 == 20 {
		a7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
		O = a7
		goto b
	}
d:
	if 43775 < uint32(d) {
		goto R
	}
	ad = 8
S:
	E = int32(uint32(d) >> (uint(ad) % 32))
	goto M
R:
	ad = 12
	goto S
N:
	af = 0
	m.StepsLeft = b - 1
	a9 = Fn4333(m, E, af)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto Q
	}
	ag = a9
	goto O
P:
	O = ag
	goto b
o:
	m.StepsLeft = b - 1
	bo = Fn4117(m, j)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		q = j
		r = n
		s = D
		t = o
		u = g
		v = h
		w = ai
		goto a
	}
	x = bo
	goto p
q:
	aj = bq
	goto r
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto T
	}
	k = x
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	y = j
	F = n
	z = o
W:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 3) != 0 {
		goto X
	}
	G = F
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	c = y
	al = G
	am = k
	P = z
	goto t
T:
	m.StepsLeft = b - 1
	bs = Fn4105(m, j)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = j
		r = n
		s = x
		t = o
		u = g
		v = h
		w = 2
		goto a
	}
	k = bs
	goto U
V:
	ak = *(*int32)(unsafe.Add(a, uint32(k+8)))
	y = k + 12
	F = ak + 1
	z = ak
	goto W
X:
	m.StepsLeft = b - 1
	bw = Fn3980(m, k, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = y
		r = F
		s = k
		t = z
		u = g
		v = h
		w = 3
		goto a
	}
	G = bw
	goto Y
Z:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bz&32 != 0 {
		goto aa
	}
	A = y
ab:
	if z == 0 {
		V = A
		W = G
		goto c
	}
	base.MemoryCopy(m, A+1, A, z)
	V = A
	W = G
	goto c
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	A = bA
	goto ab
u:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 127
	ao = int32(uint32(bC)>>22) & an
	H = ao
	I = base.B2i32(ao != an)
	goto v
w:
	ap = bD
	goto x
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	aq = H
ad:
	J = aq
	goto z
ac:
	m.StepsLeft = b - 1
	bF = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		q = c
		r = H
		s = I
		t = P
		u = g
		v = h
		w = 4
		goto a
	}
	aq = bF
	goto ad
A:
	Q = 0
	if J < Q {
		R = Q
		goto e
	}
	ar = J & 16777215
	bI = *(*int32)(unsafe.Add(a, _consts[45]))
	if bI <= ar {
		R = Q
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[46])))
	R = bJ
e:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bK = *(*int32)(unsafe.Add(a, _consts[32]))
	K = R
	B = as
	L = c + 12
	S = bK
	T = as + 1
	goto B
C:
	m.StepsLeft = b - 1
	bM = Fn3998(m, S, 0, T, K)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = c
		r = K
		s = B
		t = L
		u = S
		v = T
		w = 5
		goto a
	}
	N = bM
	goto D
E:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bP&32 != 0 {
		goto ae
	}
	at = L
af:
	au = N + 12
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bR&32 != 0 {
		goto ag
	}
	U = au
ah:
	if B == 0 {
		goto f
	}
	if B == 0 {
		goto f
	}
	base.MemoryCopy(m, U+1, at, B)
f:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	av = U
	goto F
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	at = bQ
	goto af
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	U = bS
	goto ah
G:
	bU = 58
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bU)
	m.G0 = p + 16
	m.StepsLeft = b
	return W
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP, c, e int32
	var A, X, Y, ai, g, aQ, j, aR, aS, aT, aU, aV, aW, aX, k, aY int32
	var aj, aZ, a0, d, a1, ak, l, B, a2, n, a3, al, Z, am, a4, a5 int32
	var a6, C, D, E, F, p, h, a7, a8, an, a9, G, ba, ao, ap, aq int32
	var H, I, ar, q, as, bb, J, aa, bc, bd, at, be, K, L, N, O int32
	var bf, bg, bh, P, bi, au, av, Q, R, S, T, U, r, V, bj, W int32
	var ab, ac, ad, ae, af, ag, bk, aw, bl, bm, ax, ay, az, aA, aB, aC int32
	var aD, bn, bo, ah, bp, bq, br, s, t, u, v, w, x, y, z, bs int32
	var bt, bu, bv, bw, bx, i, by, bz, bA int32
	o = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	c = l0
	e = l1
	A = l2
	X = o
	Y = o
	ai = o
	g = o
d:
	aQ = m.G1
	if aQ != 0 {
		goto e
	}
	j = 0
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	k = o
h:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(k == aj) != 0 {
		goto i
	}
	d = Y
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	l = A
	B = X
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	C = c
	D = e
	E = l
	F = B
	p = j
	h = g
n:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	G = D
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	ap = G
	aq = E
	H = F
r:
	I = C
	ar = ap
	q = aq
	as = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto t
	}
	K = I
	L = ar
	N = q
	O = as
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	P = L
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	av = P
y:
	Q = K
	R = av
	S = N
	T = H
	U = O
	r = p
	V = h
b:
	bj = m.G1
	if bj == 0 {
		goto z
	}
	W = Q
	ab = R
	ac = S
	ad = T
	ae = U
	af = r
	ag = V
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	ax = W
	ay = ab
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	ah = ax
G:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aJ
	e = aP
	A = aK
	X = aL
	Y = aM
	ai = aN
	g = aO
	goto d
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = b
	return 0
e:
	j = ai
	goto f
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto h
i:
	m.StepsLeft = b - 1
	aZ = Fn1043(m, A, 17212264)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		s = c
		t = e
		u = A
		v = X
		w = Y
		x = j
		y = g
		z = 0
		goto a
	}
	d = aZ
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d+72)))
	l = ak
	B = base.B2i32(ak == 0)
	goto l
m:
	if B != 0 {
		Q = c
		R = e
		S = l
		T = B
		U = d
		r = j
		V = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n&8192 != 0 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	al = a3
L:
	if al == 0 {
		Q = c
		R = e
		S = l
		T = n
		U = d
		r = j
		V = g
		goto b
	}
	Z = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		W = c
		ab = e
		ac = Z
		ad = n
		ae = d
		af = j
		ag = g
		goto A
	}
	am = 6
	a4 = base.B2i32(c == 0)
	if c == 0 {
		Q = a4
		R = e
		S = Z
		T = n
		U = d
		r = am
		V = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, _consts[74]))
	C = 0
	D = a6
	E = Z
	F = n
	p = am
	h = a5
	goto n
K:
	al = int32(uint32(n)>>15) & 127
	goto L
o:
	m.StepsLeft = b - 1
	a8 = Fn2825(m, h, D)
	a = m.M
	b = m.StepsLeft
	an = 1
	a9 = m.G1
	if a9 == an {
		s = C
		t = D
		u = E
		v = F
		w = d
		x = p
		y = h
		z = an
		goto a
	}
	G = a8
	goto p
q:
	ao = base.B2i32(G == 0)
	if G == 0 {
		ax = C
		ay = ao
		az = E
		aA = F
		aB = d
		aC = p
		aD = h
		goto E
	}
	ap = ao
	aq = 0
	H = d + 72
	goto r
t:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa&8192 == 0 {
		goto M
	}
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(q) {
		goto N
	}
	at = J + 8
O:
	be = *(*int32)(unsafe.Add(a, uint32(I+at)))
	K = I + 4
	L = be
	N = q + 1
	O = aa
	goto u
P:
	bd = *(*int32)(unsafe.Add(a, uint32(J+16)))
	at = bd
	goto O
M:
	bc = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if q < bc {
		goto P
	}
	m.StepsLeft = b
	return 0
N:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	bg = Fn2825(m, L, h)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = K
		t = L
		u = N
		v = H
		w = O
		x = p
		y = h
		z = 2
		goto a
	}
	P = bg
	goto w
x:
	au = base.B2i32(P == 0)
	if P == 0 {
		I = K
		ar = au
		q = N
		as = O
		goto s
	}
	av = au
	goto y
z:
	m.StepsLeft = b
	return r
B:
	aw = 1
	m.StepsLeft = b - 1
	Fn4903(m, W, 0, aw)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == aw {
		s = W
		t = ab
		u = ac
		v = ad
		w = ae
		x = af
		y = ag
		z = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
	ah = bo
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, ah, 16838799, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		s = ah
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aD
		z = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4564(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, ah, b, H, p, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, k, f, ar, K, d, C int32
	var as, at, u, au, L, N, av, aw, v, ax, ay, O, az, l, aA, P int32
	var w, aB, aC, aD, x, aE, Q, R, S, q, aF, T, U, D, aG, aH int32
	var aI, E, aJ, y, r, aK, aL, V, aM, aN, z, aO, aP, aQ, W, X int32
	var F, aR, Y, n, o, aS, aT, A, aU, aV, aW, G, aX, g, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6 int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	b = l0
	H = s
	p = s
	I = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = H
	f = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	d = k
	C = p
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	u = C
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(e == L) != 0 {
		goto o
	}
	v = u
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	w = l
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	x = d
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	R = x
x:
	S = R
	q = w
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	D = S
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	E = D
C:
	aJ = m.G1
	if aJ == 0 {
		X = q
		F = E >> 1
		goto D
	}
	y = E
	r = q
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	z = y
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	W = z
J:
	X = r
	F = W
D:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)&base.B2i32(F < Y) != 0 {
		G = b
		goto d
	}
	n = F
	o = X
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	A = b
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	G = A
d:
	aX = m.G1
	if aX == 0 {
		goto P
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
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = ae
	H = ah
	p = af
	I = ag
	goto f
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 32
	m.G0 = J
	k = base.B2i32(b&1 == 0)
	f = J
	goto j
k:
	if k != 0 {
		K = int32(uint32(b&2) >> 1)
		d = K | base.B2i32(b == 0)
		C = K
		goto l
	}
	if b < -172799 {
		n = k
		o = p
		goto b
	}
	if b == -172799 {
		n = k
		o = p
		goto b
	}
	if 172801 <= b {
		n = k
		o = p
		goto b
	}
	G = b
	goto d
m:
	if d == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -172799
	u = f + 16
	goto n
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&31 == 10 {
		w = C
		goto t
	}
	goto R
o:
	N = 1
	m.StepsLeft = c - 1
	av = Fn5050(m, b, 135, N, u)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		g = b
		h = d
		i = u
		j = 0
		goto a
	}
	v = av
	goto p
q:
	m.StepsLeft = c - 1
	ay = Fn355(m, v, b, -172799)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		g = b
		h = d
		i = v
		j = O
		goto a
	}
	l = ay
	goto r
s:
	if l <= 0 {
		n = d
		o = l
		goto b
	}
	P = base.B2i32(d == 0)
	if d == 0 {
		S = P
		q = l
		goto y
	}
	y = P
	r = l
	goto c
u:
	m.StepsLeft = c - 1
	aC = Fn390(m, b, -172799)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = b
		h = d
		i = w
		j = 2
		goto a
	}
	x = aC
	goto v
w:
	Q = base.B2i32(x < 2)
	if x < 2 {
		n = Q
		o = w
		goto b
	}
	R = Q
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		y = U
		r = q
		goto c
	}
	D = U
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn390(m, b, 172801)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = b
		h = D
		i = q
		j = 3
		goto a
	}
	E = aH
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 172801
	goto F
G:
	V = 1
	m.StepsLeft = c - 1
	aM = Fn5050(m, b, 135, V, f)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == V {
		g = b
		h = y
		i = r
		j = 4
		goto a
	}
	z = aM
	goto H
I:
	m.StepsLeft = c - 1
	aP = Fn355(m, z, b, 172801)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = b
		h = z
		i = r
		j = 5
		goto a
	}
	W = aP
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	A = aT
	goto L
M:
	m.StepsLeft = c - 1
	Fn1016(m, A, 16847135, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = c
	return G
}
func Fn4613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, aN, e, V, H, I int32
	var W, aO, aP, aQ, aR, aS, aT, aU, f, aV, X, Y, J, v, aW, Z int32
	var aX, aY, d, aZ, aa, q, B, a0, g, a1, h, a2, a3, a4, ab, a5 int32
	var K, a6, C, a7, a8, a9, L, ba, D, bb, bc, bd, ac, E, r, be int32
	var bf, w, bg, ad, bh, ae, bi, bj, bk, bl, bm, N, bn, bo, bp, F int32
	var O, af, bq, br, bs, bt, bu, bv, bw, ag, bx, by, P, bz, ah, bA int32
	var bB, ai, bC, bD, bE, bF, bG, bH, bI, Q, bJ, bK, bL, aj, bM, R int32
	var bN, ak, bO, al, c, bP, am, S, G, bQ, an, bR, bS, bT, bU, bV int32
	var ao, bW, bX, x, ap, bY, bZ, b0, b1, b2, b3, b4, aq, b5, b6, T int32
	var b7, ar, b8, b9, as, ca, cb, cc, cd, ce, cf, cg, at, ch, ci, cj int32
	var au, ck, av, i, s, cl, j, aw, ax, ay, cm, cn, az, y, aA, z int32
	var aB, aC, aD, U, co, cp, cq, k, l, n, o, p, cr, cs, ct, cu int32
	var cv, cw, A, cx, cy, cz int32
	t = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	e = l0
	V = t
	H = t
	I = t
	W = t
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	f = t
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	J = V
	v = W
m:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(f == Z) != 0 {
		goto n
	}
	d = J
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	q = H
	B = I
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	g = B
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	h = q
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	K = e
y:
	a6 = m.G1
	if a6 == 0 {
		E = K
		r = h
		goto d
	}
	C = K
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	L = C
B:
	ba = m.G1
	if ba == 0 {
		E = L
		r = h
		goto d
	}
	D = L
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	ac = D
E:
	E = ac
	r = h
d:
	be = m.G1
	if be == 0 {
		goto F
	}
	w = E
G:
	bg = m.G1
	if w != 0 {
		goto H
	}
	ad = 1
I:
	if ad != 0 {
		goto J
	}
	ak = w
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	S = ak
	G = d
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	av = S
O:
	i = av
	s = G
b:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	j = i
	aw = s
	ax = r
	ay = g
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	U = aw
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = aJ
	V = aN
	H = aK
	I = aL
	W = aM
	goto i
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = p
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = v
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	f = aU
	goto k
l:
	X = m.G0
	Y = X - 16
	m.G0 = Y
	J = X
	v = Y
	goto m
n:
	m.StepsLeft = b - 1
	aX = Fn1043(m, e, 17209152)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = e
		l = J
		n = H
		o = I
		p = 0
		goto a
	}
	d = aX
	goto o
p:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	q = aa
	B = base.B2i32(aa&14336 == 6144)
	goto q
r:
	if B != 0 {
		j = e
		aw = d
		ax = q
		ay = B
		goto Q
	}
	g = q & 16384
	goto s
t:
	if g != 0 {
		E = e
		r = q
		goto d
	}
	h = int32(uint32(q)>>11)&7 - 1
	goto u
v:
	switch h {
	case 0:
	case 1:
		C = e
		goto z
	default:
		D = e
		goto C
	}
	goto w
x:
	m.StepsLeft = b - 1
	a4 = Fn4560(m, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a5 = m.G1
	if a5 == ab {
		k = e
		l = d
		n = h
		o = g
		p = ab
		goto a
	}
	K = a4
	goto y
A:
	m.StepsLeft = b - 1
	a8 = Fn4578(m, C)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		k = C
		l = d
		n = h
		o = g
		p = 2
		goto a
	}
	L = a8
	goto B
D:
	m.StepsLeft = b - 1
	bc = Fn4579(m, D)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = D
		l = d
		n = h
		o = g
		p = 3
		goto a
	}
	ac = bc
	goto E
F:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	w = base.B2i32(bf&14336 != 2048)
	goto G
H:
	ad = bg
	goto I
J:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	R = w
X:
	bN = m.G1
	if bN == 0 {
		i = R
		s = d
		goto b
	}
	ak = R
	goto K
W:
	ae = 0
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	F = 16883466
	O = 3
	af = ae
Z:
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	ag = ae
ab:
	bx = m.G1
	if bx == 0 {
		goto ac
	}
	P = af
ad:
	bz = m.G1
	ah = 0
	if base.B2i32(bz == ah)|base.B2i32(ag == ah) != 0 {
		goto ae
	}
	ai = F
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		k = w
		l = d
		n = r
		o = g
		p = 4
		goto a
	}
	R = aj
	goto X
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	F = bn
	O = bo
	af = bp
	goto Z
ah:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = F
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	aj = 0
	goto e
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ag = bw
	goto ab
ac:
	by = *(*int32)(unsafe.Add(a, _consts[32]))
	P = by
	goto ad
ae:
	m.StepsLeft = b - 1
	bA = Fn4007(m, P, F, O, 2)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ah
	}
	ai = bA
	goto af
ag:
	aj = ai
	goto e
L:
	al = 2
	c = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if c == al {
		i = al
		s = c
		goto b
	}
	if c == 0 {
		goto ai
	}
	if c&3 != 0 {
		goto aj
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(bP&31 == 5)
	if am == 0 {
		goto ak
	}
	S = am
	G = c
	goto M
ai:
	i = c
	s = c
	goto b
aj:
	i = c
	s = c
	goto b
ak:
	i = c
	s = c
	goto b
N:
	an = 0
	bR = m.G1
	if bR == 2 {
		goto al
	}
	x = G
	ap = an
am:
	bY = m.G1
	if bY == 2 {
		goto an
	}
	aq = an
ao:
	b5 = m.G1
	if b5 == 0 {
		goto ap
	}
	T = ap
aq:
	b7 = m.G1
	ar = 0
	if base.B2i32(b7 == ar)|base.B2i32(aq == ar) != 0 {
		goto ar
	}
	as = x
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		k = S
		l = G
		n = r
		o = g
		p = 5
		goto a
	}
	av = au
	goto O
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	bX = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	x = bW
	ap = bX
	goto am
au:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = T
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	au = 0
	goto f
an:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = b4
	goto ao
ap:
	m.StepsLeft = b - 1
	b6 = Fn2806(m, x)
	a = m.M
	b = m.StepsLeft
	T = b6
	goto aq
ar:
	m.StepsLeft = b - 1
	b8 = Fn4012(m, T, x)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto au
	}
	as = b8
	goto as
at:
	au = as
	goto f
P:
	m.G0 = v + 16
	m.StepsLeft = b
	return i
R:
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	y = j + 4
c:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA != 0 {
		goto av
	}
aw:
	aD = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	U = cn
	goto S
g:
	switch j {
	case 0:
		y = 17863916
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if j&1 != 0 {
		goto aA
	}
	az = 17865128
aB:
	y = az
	goto c
az:
	y = 17863912
	goto c
ay:
	y = 17863908
	goto c
aA:
	az = 17863836
	goto aB
av:
	z = aA
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(z&3 == 0)&base.B2i32(aB&8223 == 8194) != 0 {
		goto aD
	}
	if aB&31 != 28 {
		aD = z
		goto ax
	}
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aC != 0 {
		z = aC
		goto aC
	}
	goto aw
T:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16922462, v)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = j
		l = U
		n = ax
		o = ay
		p = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a7, a8, a9, ba, bb, h, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var d, C, i, D, an, ao, Y, bk, bl, bm, bn, bo, bp, bq, f, br int32
	var bs, ap, bt, aq, j, E, bu, ar, bv, bw, v, bx, g, by, as, bz int32
	var bA, F, bB, bC, at, bD, au, e, bE, bF, bG, av, aw, bH, ax, bI int32
	var Z, bJ, aa, bK, bL, bM, bN, bO, ay, bP, bQ, s, az, bR, bS, bT int32
	var bU, bV, bW, bX, aA, bY, G, aB, bZ, ab, b0, ac, b1, aC, b2, b3 int32
	var aD, H, b4, b5, b6, b7, b8, b9, ca, aE, cb, cc, cd, aF, ce, t int32
	var cf, cg, u, ch, I, ci, cj, ck, cl, cm, J, cn, co, cp, cq, K int32
	var aG, aH, aI, cr, cs, ct, cu, cv, cw, cx, ad, cy, cz, ae, L, N int32
	var af, cA, aJ, cB, cC, O, cD, cE, aK, aL, cF, cG, aM, cH, aN, aO int32
	var cI, aP, aQ, cJ, cK, cL, cM, cN, cO, P, cP, cQ, cR, aR, cS, w int32
	var cT, aS, cU, cV, cW, cX, cY, aT, cZ, c0, x, aU, c1, c2, c3, c4 int32
	var c5, c6, c7, aV, c8, aW, Q, ag, c9, aX, aY, da, db, R, dc, aZ int32
	var dd, de, ah, df, dg, dh, di, dj, dk, a0, dl, dm, dn, a1, do, S int32
	var dp, dq, dr, ds, y, z, A, T, dt, du, dv, ai, dw, aj, dx, dy int32
	var dz, dA, dB, dC, U, dD, dE, dF, dG, V, ak, al, am, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, a2, a3, dP, dQ, a4, dR, dS, dT, dU, dV, dW int32
	var dX, W, dY, dZ, d0, a5, d1, a6, d2, d3, d4, X, d5, k, l, n int32
	var o, p, q, d6, d7, d8, d9, ea, eb, r, ec, ed, ee int32
	_ = d3
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	c = l0
	d = l1
	C = l2
	i = l3
	D = l4
	an = B
	ao = B
	Y = B
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	f = B
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	j = an
	E = ao
q:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(f == ar) != 0 {
		goto r
	}
	v = C
s:
	bx = m.G1
	if bx != 0 {
		goto t
	}
	g = base.B2i32(v != 10)
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	F = v
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	au = F
y:
	e = au
d:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	Z = i
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	t = Z
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	u = e
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	w = c
G:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	S = d
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
K:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	y = w
	z = S
	A = u
	T = t
e:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	ai = z
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	aj = ai
R:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
	a6 = A
T:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
V:
	X = a6
b:
	d5 = m.G1
	if d5 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bc
	d = bj
	C = bd
	i = be
	D = bf
	an = bg
	ao = bh
	Y = bi
	goto m
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = q
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 32
	m.StepsLeft = b
	return 0
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	f = bq
	goto o
p:
	bs = m.G0
	ap = bs - 16
	m.G0 = ap
	bt = *(*int32)(unsafe.Add(a, _consts[75]))
	if bt != c {
		goto X
	}
	aq = 0
Y:
	j = ap
	E = aq
	goto q
X:
	aq = C
	goto Y
r:
	m.StepsLeft = b - 1
	bv = Fn4774(m, c, d, E, i, D)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = c
		l = d
		n = C
		o = i
		p = Y
		q = 0
		goto a
	}
	v = bv
	goto s
t:
	g = Y
	goto u
v:
	if g != 0 {
		e = v
		goto d
	}
	if E != 0 {
		e = v
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = base.B2i32(as&31 != 3)
	if as&31 != 3 {
		y = c
		z = d
		A = bz
		T = i
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
	F = bA
	goto w
x:
	m.StepsLeft = b - 1
	bC = Fn4774(m, F, d, 0, i, D)
	a = m.M
	b = m.StepsLeft
	at = 1
	bD = m.G1
	if bD == at {
		k = c
		l = d
		n = F
		o = i
		p = g
		q = at
		goto a
	}
	au = bC
	goto y
z:
	if e == 10 {
		y = c
		z = d
		A = e
		T = i
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[36]))
	if bF != 0 {
		X = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	av = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(av+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(bH+20)))
	bI = base.B2i32(aw == ax)
	if aw == ax {
		X = e
		goto b
	}
	Z = bI
	goto A
B:
	aa = 0
	bK = m.G1
	if bK == 2 {
		goto Z
	}
	s = e
	az = aa
aa:
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	aA = aa
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	G = az
	aB = aa
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	ac = G
ag:
	b1 = m.G1
	aC = 0
	if base.B2i32(b1 == aC)|base.B2i32(aA == aC) != 0 {
		goto ah
	}
	aD = ac
ai:
	H = aD
c:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		k = c
		l = d
		n = e
		o = Z
		p = g
		q = 2
		goto a
	}
	t = aF
	goto C
Z:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	s = bP
	az = bQ
	goto aa
ak:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ac
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	aF = 0
	goto f
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aA = bX
	goto ac
ad:
	G = 1
	aB = base.B2i32(s == 0)
	goto ae
af:
	if aB != 0 {
		H = G
		goto c
	}
	if s&3 != 0 {
		H = G
		goto c
	}
	ab = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if b0&ab != 0 {
		H = ab
		goto c
	}
	ac = ab
	goto ag
ah:
	m.StepsLeft = b - 1
	b2 = Fn3156(m, s)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ak
	}
	aD = b2
	goto ai
aj:
	aF = H
	goto f
D:
	if t != 0 {
		X = e
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[72]))
	u = cg
	goto E
F:
	I = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	K = c
	aG = I
	aH = I
	aI = I
am:
	cr = m.G1
	if cr == 2 {
		goto an
	}
	ad = I
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	L = aG
	N = aH
	af = aI
aq:
	cA = m.G1
	aJ = 0
	if base.B2i32(cA == aJ)|base.B2i32(ad == aJ) != 0 {
		goto ar
	}
	O = K
as:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto at
	}
	aK = base.B2i32(O == 2)
au:
	if aK != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	aO = L
ay:
	cI = m.G1
	if cI == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		k = c
		l = d
		n = u
		o = t
		p = g
		q = 3
		goto a
	}
	w = aR
	goto G
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cn
	aG = cq
	aH = co
	aI = cp
	goto am
h:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aQ
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = L
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aR = 0
	goto g
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ad = cx
	goto ao
ap:
	cz = m.G0
	ae = cz - 16
	m.G0 = ae
	L = 2
	N = ae + 15
	af = ae
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn4764(m, K, N, 2766)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aP = K
		aQ = 0
		goto h
	}
	O = cB
	goto as
at:
	aK = N
	goto au
av:
	aL = cD
	goto aw
ax:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(ad == 1) != 0 {
		goto aA
	}
	aN = L
aB:
	aO = aN
	goto ay
aA:
	m.StepsLeft = b - 1
	cG = Fn4014(m, O)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cH = m.G1
	if cH == aM {
		aP = O
		aQ = aM
		goto h
	}
	aN = cG
	goto aB
az:
	m.G0 = af + 16
	aR = aO
	goto g
H:
	aS = 0
	cU = m.G1
	if cU == 2 {
		goto aC
	}
	x = d
	aU = aS
aD:
	c1 = m.G1
	if c1 == 2 {
		goto aE
	}
	aV = aS
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
	Q = x
	ag = aU
aH:
	c9 = m.G1
	aX = 0
	if base.B2i32(c9 == aX)|base.B2i32(aV == aX) != 0 {
		goto aI
	}
	R = Q
aJ:
	dc = m.G1
	if dc == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	do = m.G1
	if do == 1 {
		k = w
		l = d
		n = u
		o = t
		p = g
		q = 4
		goto a
	}
	S = a1
	goto I
aC:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	x = cZ
	aU = c0
	goto aD
aL:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aY
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	a1 = 0
	goto i
aE:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aV = c7
	goto aF
aG:
	if 170 < uint32(x) {
		goto aM
	}
	aW = x
aN:
	Q = aW
	ag = 0
	goto aH
aM:
	aW = int32(uint32(x) >> 4)
	goto aN
aI:
	aY = 0
	m.StepsLeft = b - 1
	da = Fn4333(m, Q, aY)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aL
	}
	R = da
	goto aJ
aK:
	if R == 0 {
		ah = ag
		goto j
	}
	aZ = R + 12
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if dd&32 == 0 {
		ah = aZ
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ah = de
j:
	a1 = ah
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, u, 16893779, j)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = w
		l = S
		n = u
		o = t
		p = g
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	du = Fn4347(m, z)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = y
		l = z
		n = A
		o = T
		p = g
		q = 6
		goto a
	}
	ai = du
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
	aj = j + 12
	goto R
S:
	dy = m.G1
	if dy == 2 {
		goto aO
	}
	V = y
	ak = 2881
	al = 1
	am = aj
aP:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aQ
	}
	a2 = 0
aR:
	if base.B2i32(dH == 0)|base.B2i32(a2 == 0) != 0 {
		goto aS
	}
	a4 = V
aT:
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		k = y
		l = aj
		n = A
		o = T
		p = g
		q = 7
		goto a
	}
	a6 = a5
	goto T
aO:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	dE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dD
	ak = dE
	al = dF
	am = dG
	goto aP
aV:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = am
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	a5 = 0
	goto k
aQ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a2 = dO
	goto aR
aS:
	a3 = 1
	m.StepsLeft = b - 1
	dP = Fn4948(m, V, ak, al, am, a3)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == a3 {
		goto aV
	}
	a4 = dP
	goto aT
aU:
	a5 = a4
	goto k
U:
	d3 = 17868144
	d4 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = d4 + 1
	goto V
W:
	m.G0 = j + 16
	m.StepsLeft = b
	return X
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ag, ah, ai, aj, ak, q, al, am, an, ao, ap, d, i, r, J int32
	var K, aq, ar, as, at, au, av, aw, f, ax, ay, L, D, s, az, N int32
	var aA, u, aB, v, w, aC, O, P, aD, aE, g, aF, aG, E, aH, aI int32
	var Q, aJ, j, aK, k, aL, aM, aN, x, aO, aP, F, R, G, y, aQ int32
	var aR, aS, h, aT, aU, z, aV, aW, aX, c, aY, aZ, S, T, A, a0 int32
	var U, a1, a2, a3, a4, a5, V, a6, a7, B, W, a8, a9, ba, bb, bc int32
	var bd, be, X, bf, bg, bh, H, bi, Y, bj, bk, Z, bl, bm, aa, bn int32
	var bo, bp, bq, br, bs, ab, bt, bu, bv, ac, bw, ad, bx, ae, e, by int32
	var af, I, bz, l, n, o, p, bA, bB, bC, bD, bE, bF, t, bG, bH int32
	var bI int32
	var bJ, bK int64
	C = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	d = l0
	i = l1
	r = l2
	J = C
	K = C
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	f = C
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	D = J
	s = K
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	v = d
	w = D
m:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(f == O) != 0 {
		goto n
	}
	g = v
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	E = w
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	j = g
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	k = E
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	x = j
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	G = x
	y = i
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	h = y
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	z = G
C:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	c = z
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	A = h
G:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ad = A
I:
	bx = m.G1
	if ad != 0 {
		goto J
	}
	ae = 1
K:
	if ae == 0 {
		I = c
		goto d
	}
	e = c
a:
	by = m.G1
	if by != 0 {
		goto L
	}
	af = 0
M:
	I = af
d:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = al
	i = ap
	r = am
	J = an
	K = ao
	goto g
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = p
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto i
j:
	ay = m.G0
	L = ay - 16
	m.G0 = L
	D = base.B2i32(d == 0)
	s = L
	goto k
l:
	if D != 0 {
		u = d
		goto c
	}
	if d&3 != 0 {
		u = d
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 28 {
		u = d
		goto c
	}
	if N&4096 != 0 {
		e = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = aA
c:
	aB = *(*int32)(unsafe.Add(a, _consts[77]))
	v = u
	w = aB
	goto m
n:
	P = 0
	m.StepsLeft = b - 1
	aD = Fn4807(m, v, w, P)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		l = v
		n = i
		o = w
		p = P
		goto b
	}
	g = aD
	goto o
p:
	aG = base.B2i32(g&-3 == 0)
	if g&-3 == 0 {
		e = g
		goto a
	}
	E = aG
	goto q
r:
	m.StepsLeft = b - 1
	aI = Fn1043(m, g, 17211944)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aJ = m.G1
	if aJ == Q {
		l = g
		n = i
		o = E
		p = Q
		goto b
	}
	j = aI
	goto s
t:
	if j == 0 {
		e = j
		goto a
	}
	k = s + 12
	goto u
v:
	m.StepsLeft = b - 1
	aM = Fn3944(m, j, i, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = j
		n = i
		o = k
		p = 2
		goto b
	}
	x = aM
	goto w
x:
	aP = base.B2i32(x == 0)
	if x == 0 {
		e = aP
		goto a
	}
	F = 0
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if R == F {
		I = F
		goto d
	}
	G = F
	y = R
	goto y
z:
	m.StepsLeft = b - 1
	aR = Fn1043(m, y, 17211980)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = G
		n = y
		o = k
		p = 3
		goto b
	}
	h = aR
	goto A
B:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	z = aU
	goto C
D:
	m.StepsLeft = b - 1
	aW = Fn1043(m, z, 17212016)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		l = z
		n = h
		o = k
		p = 4
		goto b
	}
	c = aW
	goto E
F:
	if c != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	e = c
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if T == 2 {
		e = c
		goto a
	}
	A = T
	goto G
O:
	bJ = *(*int64)(unsafe.Add(a, uint32(c+8)))
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	bK = *(*int64)(unsafe.Add(a, uint32(aZ+152)))
	if bJ == bK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	S = c + 4
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	e = S
	goto a
H:
	U = 0
	a1 = m.G1
	if a1 == 2 {
		goto Q
	}
	B = A
	W = U
R:
	a8 = m.G1
	if a8 == 2 {
		goto S
	}
	X = U
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	H = W
V:
	bi = m.G1
	Y = 0
	if base.B2i32(bi == Y)|base.B2i32(X == Y) != 0 {
		goto W
	}
	Z = B
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G1
	if bw == 1 {
		l = c
		n = A
		o = k
		p = 5
		goto b
	}
	ad = ac
	goto I
Q:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	B = a6
	W = a7
	goto R
Z:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ac = 0
	goto e
S:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	X = be
	goto T
U:
	bg = *(*int32)(unsafe.Add(a, _consts[7]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+24)))
	H = bh
	goto V
W:
	m.StepsLeft = b - 1
	bj = Fn1043(m, B, 17208608)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Z
	}
	Z = bj
	goto X
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if H == bm {
		goto aa
	}
	aa = 0
ab:
	ac = aa
	goto e
aa:
	aa = 6
	goto ab
J:
	ae = bx
	goto K
L:
	af = e
	goto M
N:
	m.G0 = s + 16
	m.StepsLeft = b
	return I
}
func Fn4875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, az, aA, aB, aC, aD, o, aE, aF, aG, aH, c, g, V, h, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, j, aQ, aR, aS, W, aT, aU, aV int32
	var p, aW, q, X, Y, aX, Z, aa, H, k, aY, ab, aZ, a0, r, a1 int32
	var a2, I, s, a3, a4, ac, a5, t, a6, a7, ad, ae, a8, a9, af, u int32
	var J, ba, bb, e, bc, ag, ah, ai, aj, ak, l, f, bd, v, al, am int32
	var an, ao, ap, aq, ar, d, as, be, K, w, bf, n, at, bg, L, N int32
	var x, y, bh, bi, bj, z, bk, bl, O, A, bm, P, Q, au, av, R int32
	var S, T, bn, aw, ax, ay, bo, bp, U, bq, br, bs, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, F, bz, bA, bB int32
	G = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	g = l1
	V = G
	h = G
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	i = G
i:
	aP = m.G1
	if aP != 0 {
		goto j
	}
	j = base.B2i32(c == 0)
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	p = j
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	H = p
	k = h
o:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(i == ab) != 0 {
		goto p
	}
	r = H
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	I = r
	s = k
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	t = I
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	ad = t
	ae = s
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	af = ad
y:
	u = af
	J = ae
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	aj = u
	ak = J
B:
	l = aj
	f = ak
a:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	am = c
	an = l
D:
	ao = am
	ap = an
	aq = f
E:
	ar = ao
	d = ap
	as = aq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be == 0 {
		goto G
	}
	K = ar
	w = as
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	x = K
	y = w
J:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	z = x
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	O = z
	A = y
c:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	au = O
	av = d
O:
	R = au
	S = av
	T = A
d:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	aw = R
	ax = S
	ay = T
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	U = aw
S:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aE
	g = aH
	V = aF
	h = aG
	goto g
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto i
j:
	j = V
	goto k
l:
	if j != 0 {
		R = c
		S = j
		T = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	if aR == 0 {
		goto W
	}
X:
	p = c & 3
	goto m
W:
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	W = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(W+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	if base.B2i32(aT == aV) == 0 {
		aw = c
		ax = j
		ay = h
		goto Q
	}
	goto X
n:
	if p != 0 {
		I = p
		s = h
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 == 28 {
		goto Y
	}
	Z = q
	aa = c
Z:
	H = Z
	k = aa
	goto o
Y:
	X = q & 4096
	if X != 0 {
		u = q
		J = X
		goto z
	}
	Y = c + 4
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	aa = aX
	goto Z
p:
	m.StepsLeft = b - 1
	aZ = Fn4807(m, k, g, 10)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		B = c
		C = H
		D = k
		E = 0
		goto b
	}
	r = aZ
	goto q
r:
	a2 = base.B2i32(r == 10)
	if r == 10 {
		ad = a2
		ae = k
		goto w
	}
	m.StepsLeft = b
	return 6
t:
	m.StepsLeft = b - 1
	a4 = Fn4807(m, c, g, 10)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a5 = m.G1
	if a5 == ac {
		B = c
		C = I
		D = s
		E = ac
		goto b
	}
	t = a4
	goto u
v:
	a7 = base.B2i32(t == 10)
	if t == 10 {
		l = a7
		f = s
		goto a
	}
	m.StepsLeft = b
	return 6
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	af = a9
	goto y
A:
	bb = base.B2i32(u&8223 != 8194)
	if u&8223 != 8194 {
		l = bb
		f = J
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	bc = base.B2i32(e == 0)
	if e == 0 {
		l = e
		f = bc
		goto a
	}
	ag = e & 3
	if ag != 0 {
		l = e
		f = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = base.B2i32(ah&30 == 2)
	if ah&30 == 2 {
		ao = c
		ap = e
		aq = ai
		goto E
	}
	aj = e
	ak = ai
	goto B
C:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = base.B2i32(v == 0)
	if v == 0 {
		R = al
		S = v
		T = f
		goto d
	}
	am = al
	an = v
	goto D
G:
	K = d
	w = d & 3
	goto H
I:
	if w != 0 {
		L = K
		N = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n&31 != 28 {
		L = d
		N = n
		goto e
	}
	at = n & 4096
	if at != 0 {
		O = at
		A = n
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = bg
	N = n
e:
	x = L
	y = N
	goto J
K:
	m.StepsLeft = b - 1
	bi = Fn4807(m, x, g, 10)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		B = x
		C = d
		D = y
		E = 2
		goto b
	}
	z = bi
	goto L
M:
	bl = base.B2i32(z == 10)
	if z == 10 {
		O = bl
		A = y
		goto c
	}
	m.StepsLeft = b
	return 6
N:
	P = d + 8
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		ar = P
		d = Q
		as = A
		goto F
	}
	au = P
	av = Q
	goto O
P:
	m.StepsLeft = b
	return 0
R:
	bp = *(*int32)(unsafe.Add(a, _consts[72]))
	U = bp
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16794897, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		B = U
		C = ax
		D = ay
		E = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, D, aP, aQ, aR, q, E, F, aS, aT, aU int32
	var aV, aW, aX, aY, G, aZ, ad, a0, a1, a2, a3, a4, r, a5, a6, a7 int32
	var a8, f, H, ae, g, a9, ba, bb, bc, bd, be, bf, d, bg, bh, h int32
	var s, i, bi, af, t, bj, bk, bl, bm, bn, j, bo, bp, bq, br, bs int32
	var I, u, ag, J, ah, bt, bu, bv, bw, bx, by, bz, K, bA, ai, L int32
	var N, O, bB, aj, bC, bD, e, bE, ak, bF, bG, al, P, bH, am, bI int32
	var bJ, an, ao, ap, bK, bL, bM, bN, bO, bP, k, bQ, bR, bS, aq, bT int32
	var c, bU, v, bV, l, bW, ar, bX, Q, bY, bZ, R, b0, S, b1, b2 int32
	var b3, b4, as, w, b5, at, b6, b7, au, b8, b9, T, ca, av, cb, cc int32
	var cd, ce, cf, U, cg, ch, ci, V, W, aw, cj, ck, cl, cm, cn, co int32
	var cp, X, cq, cr, x, y, z, cs, ax, ct, cu, ay, cv, A, cw, Y int32
	var cx, cy, az, cz, aA, aB, cA, cB, cC, cD, cE, cF, Z, cG, cH, cI int32
	var aC, cJ, aD, cK, n, o, p, cL, cM, cN, cO, cP, cQ, B, cR, cS int32
	var cT, aE, cU, aa, cV, cW, cX, cY, cZ, c0, c1, c2, ab, c3, c4, c5 int32
	var c6, c7, c8, c9, da, aF, db, dc, dd, de, df, dg, dh, aG, di, dj int32
	var dk, dl, dm, aH, dn, do, aI, aJ, dp, dq, dr, ds, dt, du, ac, dv int32
	var dw, dx int32
	C = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	q = l0
	E = l1
	F = l2
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	G = C
l:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(G == ad) != 0 {
		goto m
	}
	aa = q
n:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(G == 1) != 0 {
		goto o
	}
p:
	do = m.G1
	if do == 0 {
		goto q
	}
	m.StepsLeft = b
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = aP
	E = aQ
	F = aR
	goto j
b:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aJ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	m.StepsLeft = b
	return
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	G = aY
	goto l
m:
	a0 = m.G1
	if a0 == 2 {
		goto r
	}
	f = E
	H = q
	ae = C
	g = F
s:
	a9 = m.G1
	if a9 == 2 {
		goto t
	}
	d = C
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	s = H
	i = ae
w:
	bi = m.G1
	af = 0
	if base.B2i32(bi == af)|base.B2i32(d == af) != 0 {
		goto x
	}
	c = s
y:
	bU = m.G1
	if bU != 0 {
		goto z
	}
	v = base.B2i32(f == g)
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	l = v
C:
	bW = m.G1
	if l != 0 {
		goto D
	}
	ar = 1
E:
	if ar != 0 {
		goto F
	}
	S = l
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
I:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	as = S
K:
	w = as
c:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	au = w
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	T = au
O:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	aD = c
Q:
	cK = m.G1
	if cK == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		aI = q
		aJ = 0
		goto b
	}
	aa = aE
	goto n
r:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = a8
	H = a5
	ae = a7
	g = a6
	goto s
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = p
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aE = 0
	goto d
t:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	d = bf
	goto u
v:
	bh = m.G0
	h = bh - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	s = h + 16
	i = h
	goto w
x:
	t = 0
	bj = m.G1
	if bj == 2 {
		goto S
	}
	I = 16862366
	u = s
	ag = t
	J = t
	ah = t
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	K = t
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	N = ag
	O = ah
X:
	bB = m.G1
	aj = 0
	if base.B2i32(bB == aj)|base.B2i32(K == aj) != 0 {
		goto Y
	}
	e = N
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
	P = J
ab:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bT = m.G1
	if bT == 1 {
		n = f
		o = s
		p = 0
		goto a
	}
	c = aq
	goto y
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = bo
	u = bs
	ag = bp
	J = bq
	ah = br
	goto T
f:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	aq = 0
	goto e
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	K = bz
	goto V
W:
	ai = m.G0
	L = ai - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = u
	N = ai
	O = L
	goto X
Y:
	m.StepsLeft = b - 1
	bC = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		an = N
		ao = J
		ap = 0
		goto f
	}
	e = bC
	goto Z
aa:
	ak = e + 12
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bF&32 != 0 {
		goto af
	}
	al = ak
ag:
	P = al
	goto ab
af:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bG
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn3923(m, e, P, I, u)
	a = m.M
	b = m.StepsLeft
	am = 1
	bI = m.G1
	if bI == am {
		an = e
		ao = P
		ap = am
		goto f
	}
	goto ad
ae:
	m.G0 = O + 16
	aq = e
	goto e
z:
	v = f
	goto A
B:
	if v != 0 {
		w = v
		goto c
	}
	l = base.B2i32(g != -1)
	goto C
D:
	ar = bW
	goto E
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 1) != 0 {
		goto ah
	}
	R = l
ai:
	b0 = m.G1
	if b0 == 0 {
		w = R
		goto c
	}
	S = R
	goto G
ah:
	Q = 1
	m.StepsLeft = b - 1
	bY = Fn4020(m, c, 16897330, Q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == Q {
		n = l
		o = c
		p = Q
		goto a
	}
	R = bY
	goto ai
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto I
J:
	m.StepsLeft = b - 1
	b3 = Fn3921(m, c, 16861947, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = S
		o = c
		p = 2
		goto a
	}
	as = b3
	goto K
L:
	at = 1
	m.StepsLeft = b - 1
	b6 = Fn4020(m, c, 16909086, at)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == at {
		n = w
		o = c
		p = 3
		goto a
	}
	au = b6
	goto M
N:
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	T = b9
	goto O
P:
	av = 0
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	V = T
	W = c
	aw = av
ak:
	cj = m.G1
	if cj == 2 {
		goto al
	}
	X = av
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	y = W
	z = aw
ao:
	cs = m.G1
	ax = 0
	if base.B2i32(cs == ax)|base.B2i32(X == ax) != 0 {
		goto ap
	}
	ay = y
aq:
	cv = m.G1
	if cv != 0 {
		goto ar
	}
	A = z + 12
as:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(X == 1) != 0 {
		goto at
	}
	az = A
au:
	cz = m.G1
	if cz == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G1
	if cJ == 1 {
		n = T
		o = c
		p = 4
		goto a
	}
	aD = aC
	goto Q
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = cg
	W = ci
	aw = ch
	goto ak
h:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aB
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aC = 0
	goto g
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto am
an:
	cr = m.G0
	x = cr - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	y = x + 12
	z = x
	goto ao
ap:
	m.StepsLeft = b - 1
	ct = Fn4050(m, y)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aA = y
		aB = 0
		goto h
	}
	ay = ct
	goto aq
ar:
	A = ay
	goto as
at:
	Y = 1
	m.StepsLeft = b - 1
	cx = Fn2836(m, Y, A, V)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == Y {
		aA = A
		aB = Y
		goto h
	}
	az = cx
	goto au
av:
	m.G0 = z + 16
	aC = az
	goto g
R:
	m.G0 = i + 32
	aE = aD
	goto d
o:
	cW = m.G1
	if cW == 2 {
		goto aw
	}
	ab = aa
ax:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	aF = 0
az:
	if base.B2i32(c3 == 0)|base.B2i32(aF == 0) != 0 {
		goto aA
	}
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
aD:
	aH = 1
	dn = m.G1
	if dn == aH {
		aI = aa
		aJ = aH
		goto b
	}
	goto p
aw:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ab = c2
	goto ax
aE:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + aG
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ab
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aG
	goto aD
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aF = da
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1149(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, ae int32
	var n, af, y, z, A, ag, g, o, i, p, B, c, q, r, C, D int32
	var j, ah, E, ai, F, d, s, aj, G, t, ak, u, v, H, h, I int32
	var e, w, al, k, am, J, K, an, ao, L, ap, aq, x, ar, N, as int32
	var at, O, P, au, av, aw, ax, ay, Q, az, aA, aB, aC, aD int32
	l = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	f = l0
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = l
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	z = l
	A = l
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	k = f
p:
	am = m.G1
	J = 0
	if base.B2i32(am == J)|base.B2i32(n == J) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	L = k
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	x = L
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	at = m.G1
	if at == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto j
e:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + Q
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = O
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + Q
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = y
	A = base.B2i32(y == 0)
	goto n
o:
	if A == 0 {
		goto z
	}
	t = f
A:
	if l1 != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	u = t
	v = ak & 524288
f:
	H = u + 8
	if v == 0 {
		e = H
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	e = h + 4
b:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 2 {
		L = w
		goto t
	}
	m.StepsLeft = b
	return w
B:
	al = *(*int32)(unsafe.Add(a, _consts[78]))
	k = al
	goto p
z:
	o = f
	p = z
	g = o
	i = p
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = g + 8
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = q & 524288
	if r != 0 {
		goto D
	}
	if c != 2 {
		d = B
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if G != 0 {
		o = i
		p = G
		g = o
		i = p
		goto C
	}
	t = i
	goto A
a:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	if q&655360 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj&8223 == 8194 {
		goto c
	}
	u = g
	v = r
	goto f
E:
	if c&1 != 0 {
		goto F
	}
	F = 17865128
G:
	d = F
	goto a
H:
	d = 17863912
	goto a
I:
	d = 17863908
	goto a
J:
	E = c + 4
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai != 2 {
		d = E
		goto a
	}
	goto c
D:
	C = 0
	if base.B2i32(c&3 == C)&base.B2i32(c != C) != 0 {
		goto J
	}
	switch c {
	case 0:
		j = 17863916
		goto d
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	D = 17865128
N:
	j = D
d:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 17863916
		goto a
	default:
		goto E
	case 2:
		goto I
	case 6:
		goto H
	}
L:
	j = 17863912
	goto d
K:
	j = 17863908
	goto d
M:
	D = 17863836
	goto N
F:
	F = 17863836
	goto G
h:
	if q&655360 == 0 {
		u = g
		v = r
		goto f
	}
	goto c
g:
	switch h {
	case 0:
		e = 17863916
		goto b
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if h&1 != 0 {
		goto Q
	}
	I = 17865128
R:
	e = I
	goto b
P:
	e = 17863912
	goto b
O:
	e = 17863908
	goto b
Q:
	I = 17863836
	goto R
q:
	K = 0
	m.StepsLeft = b - 1
	Fn1016(m, k, 16824467, K)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		O = k
		P = K
		goto e
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	x = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16845235, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		O = x
		P = N
		goto e
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, at, au, av, aw, ax, f, ay, az, aA, aB, aC, aD, aE, aF, c int32
	var B, d, e, J, X, Y, K, aG, aH, aI, aJ, aK, aL, aM, i, aN int32
	var aO, C, j, D, aP, Z, aQ, aR, k, aS, l, aT, aa, E, ab, o int32
	var n, aU, L, ac, F, N, ad, ae, O, af, ag, P, ah, ai, Q, aj int32
	var ak, aV, R, G, g, H, aW, al, aX, am, aY, aZ, an, w, x, a0 int32
	var a1, a2, a3, ao, y, z, a4, a5, I, a6, a7, S, a8, T, U, V int32
	var W, a9, ba, bb, ap, aq, ar, as, bc, bd, be, p, q, r, s, t int32
	var u, v, bf, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	var bo int64
	A = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	B = l1
	d = l2
	e = l3
	J = l4
	X = A
	Y = A
	K = A
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	i = A
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	j = X
	D = Y
k:
	aP = m.G1
	Z = 0
	if base.B2i32(aP == Z)|base.B2i32(i == Z) != 0 {
		goto l
	}
	k = D
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	o = B
	n = K
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	g = o
	H = d
q:
	aW = m.G1
	if H != 0 {
		goto r
	}
	al = 1
s:
	if al != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = H
	x = e
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	y = c
	z = x
B:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	I = y
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	S = I
d:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	T = S
	U = g
	V = w
	W = z
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	ap = T
	aq = U
	ar = V
	as = W
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 32
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ay
	B = aF
	d = az
	e = aA
	J = aB
	X = aC
	Y = aD
	K = aE
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	i = aM
	goto i
j:
	aO = m.G0
	C = aO - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	j = C
	D = C + 12
	goto k
l:
	m.StepsLeft = b - 1
	aQ = Fn4874(m, B, d, D)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		p = c
		q = B
		r = d
		s = e
		t = D
		u = K
		v = 0
		goto a
	}
	k = aQ
	goto m
n:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l == 0 {
		E = l
		goto c
	}
	if l&3 != 0 {
		E = l
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT&31 != 28 {
		E = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	E = aa
c:
	ab = *(*int32)(unsafe.Add(a, uint32(E+32)))
	o = ab
	n = base.B2i32(ab == 0)
	goto o
p:
	if n != 0 {
		T = c
		U = o
		V = d
		W = e
		goto H
	}
	L = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac <= L {
		R = L
		goto e
	}
	if 170 < uint32(d) {
		goto P
	}
	F = d
Q:
	N = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = 1
	ae = ac - ad
	O = F & ae
	af = *(*int32)(unsafe.Add(a, uint32(N+O<<3)))
	if F != int32(uint32(af)>>(uint(ad)%32)) {
		goto R
	}
	ak = O
S:
	aV = *(*int32)(unsafe.Add(a, uint32(N+ak<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aV
	R = 1
e:
	if R == 0 {
		ap = c
		aq = o
		ar = d
		as = e
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(G+16))) = e
	bo = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(G+8))) = bo
	g = G
	H = e & 3
	goto q
P:
	F = int32(uint32(d) >> 4)
	goto Q
R:
	ag = O
	P = 1
	ah = af
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah&1 == 0 {
		R = L
		goto e
	}
	ai = 1
	Q = (ag + P) & ae
	aj = *(*int32)(unsafe.Add(a, uint32(N+Q<<3)))
	if F != int32(uint32(aj)>>(uint(ai)%32)) {
		ag = Q
		P = P + ai
		ah = aj
		goto T
	}
	ak = Q
	goto S
r:
	al = aW
	goto s
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 1) != 0 {
		goto U
	}
V:
	goto u
U:
	m.StepsLeft = b - 1
	Fn1499(m, c, e)
	a = m.M
	b = m.StepsLeft
	am = 1
	aY = m.G1
	if aY == am {
		p = c
		q = g
		r = H
		s = e
		t = k
		u = n
		v = am
		goto a
	}
	goto V
v:
	an = *(*int32)(unsafe.Add(a, uint32(g+20)))
	w = base.B2i32(an == 0)
	x = an
	goto w
x:
	if w != 0 {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1499(m, c, x)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = c
		q = g
		r = w
		s = x
		t = k
		u = n
		v = 2
		goto a
	}
	goto b
A:
	ao = *(*int32)(unsafe.Add(a, uint32(g+16)))
	y = base.B2i32(ao == 0)
	z = ao
	goto B
C:
	if y != 0 {
		S = y
		goto d
	}
	if z&3 != 0 {
		S = y
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	I = a5
	goto D
E:
	m.StepsLeft = b - 1
	Fn1499(m, I, z)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		p = I
		q = g
		r = w
		s = z
		t = k
		u = n
		v = 3
		goto a
	}
	goto F
G:
	m.G0 = j + 16
	m.StepsLeft = b
	return k
I:
	m.StepsLeft = b - 1
	Fn1035(m, 16789419, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = T
		q = U
		r = V
		s = W
		t = k
		u = n
		v = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn1035(m, 16777793, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = ap
		q = aq
		r = ar
		s = as
		t = k
		u = n
		v = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aA, aB, aC, aD, aE, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var d, z, f, R, S, A, T, B, C, aO, aP, aQ, aR, aS, aT, aU int32
	var D, aV, aW, j, aX, p, q, r, aY, U, E, F, aZ, V, a0, a1 int32
	var G, a2, W, s, a3, X, i, a4, Y, a5, H, Z, aa, t, I, J int32
	var K, a6, a7, L, a8, ab, a9, k, u, ba, ac, bb, bc, bd, be, bf int32
	var l, bg, bh, bi, bj, bk, v, w, N, x, ad, bl, bm, bn, bo, bp int32
	var bq, br, O, bs, bt, y, bu, ae, bv, bw, g, bx, P, by, bz, af int32
	var bA, bB, ag, ah, ai, bC, bD, bE, bF, bG, bH, n, bI, bJ, bK, aj int32
	var ak, bL, Q, bM, al, am, an, ao, bN, ap, aq, bO, bP, ar, as, o int32
	var bQ, at, au, av, aw, ax, ay, az, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	h = 0
	aA = m.G1
	if aA == 2 {
		goto i
	}
	d = l0
	z = l1
	f = l2
	R = h
	S = h
	A = h
	T = h
	B = h
	C = h
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	D = h
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	p = R
	q = S
	r = T
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	F = p
p:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(D == V) != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	G = F
e:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	X = G
u:
	i = X
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	t = q
	I = A
	J = B
	K = C
x:
	a6 = m.G1
	if a6 == 0 {
		goto y
	}
	k = f
	u = t
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	Q = i
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	am = u
D:
	an = k
	ao = am
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	as = an
G:
	o = as
b:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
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
	d = aF
	z = aG
	f = aH
	R = aI
	S = aJ
	A = aN
	T = aK
	B = aL
	C = aM
	goto j
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = az
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 36
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aU
	goto l
m:
	aW = m.G0
	j = aW - 32
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 110618
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	p = base.B2i32(d == 0)
	q = aX
	r = j
	goto n
o:
	if p != 0 {
		G = p
		goto e
	}
	U = d & 3
	if U != 0 {
		G = U
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E != 0 {
		i = E
		goto v
	}
	F = E
	goto p
q:
	m.StepsLeft = b - 1
	Fn5041(m, d, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		at = f
		au = F
		av = q
		aw = A
		ax = B
		ay = C
		az = 0
		goto f
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	switch d {
	case 0:
		s = 17863916
		goto c
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if d&1 != 0 {
		goto K
	}
	W = 17865128
L:
	s = W
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	X = a3
	goto u
J:
	s = 17863912
	goto c
I:
	s = 17863908
	goto c
K:
	W = 17863836
	goto L
w:
	Y = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if Y != 0 {
		goto M
	}
	H = 0
N:
	Z = base.I32_rem_u_s(int32(uint32(i)>>3)^f, int32(1023))
	aa = *(*int32)(unsafe.Add(a, uint32(H+Z<<2+596)))
	t = aa
	I = H
	J = base.B2i32(aa == 0)
	K = Z
	goto x
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	H = a5
	goto N
y:
	if J != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if a7 != i {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if a8&32 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(L+12)))
	a9 = base.B2i32(ab == f)
	if ab == f {
		an = a9
		ao = L
		goto E
	}
d:
	k = 10
	u = r + 12
	goto z
A:
	ac = 0
	bb = m.G1
	if bb == 2 {
		goto O
	}
	v = I
	w = i
	N = K
	x = u
	ad = ac
P:
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	O = ac
R:
	bs = m.G1
	if bs == 0 {
		goto S
	}
	y = ad
T:
	bu = m.G1
	ae = 0
	if base.B2i32(bu == ae)|base.B2i32(O == ae) != 0 {
		goto U
	}
	g = w
V:
	bx = m.G1
	if bx != 0 {
		goto W
	}
	P = base.B2i32(y == 0)
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(O == 1) != 0 {
		goto aa
	}
a:
	bB = m.G1
	if bB == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ak = 1
	bL = m.G1
	if bL == ak {
		at = k
		au = i
		av = u
		aw = I
		ax = J
		ay = K
		az = ak
		goto f
	}
	Q = aj
	goto B
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = bg
	w = bk
	N = bh
	x = bi
	ad = bj
	goto P
h:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ai
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aj = 0
	goto g
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	O = br
	goto R
S:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	y = bt
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn4914(m, x, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ag = w
		ah = x
		ai = 0
		goto h
	}
	g = bv
	goto V
W:
	P = x
	goto X
Y:
	if P != 0 {
		goto a
	}
	if g == 17213584 {
		goto a
	}
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1499(m, y, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	bA = m.G1
	if bA == af {
		ag = g
		ah = P
		ai = af
		goto h
	}
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(N<<2+v+596))) = g
	aj = g
	goto g
C:
	if Q == 0 {
		o = k
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if al == 0 {
		o = k
		goto b
	}
	am = al
	goto D
F:
	ap = 10
	aq = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bO&15 != 1 {
		o = ap
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if bP != 1752 {
		o = ap
		goto b
	}
	if d == z {
		goto ac
	}
	ar = 0
ad:
	as = ar
	goto G
ac:
	ar = 6
	goto ad
H:
	m.G0 = r + 32
	m.StepsLeft = b
	return o
}
func Fn4920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj, e, I, J, K int32
	var L, ak, al, am, an, ao, ap, aq, l, ar, N, as, O, at, y, i int32
	var au, d, av, o, aw, P, f, ax, ay, g, az, aA, z, Q, R, S int32
	var A, B, aB, p, C, D, aC, T, aD, aE, c, aF, U, aG, q, r int32
	var aH, V, E, aI, W, aJ, aK, F, aL, X, aM, G, s, aN, Y, aO int32
	var aP, h, aQ, aR, H, aS, aT, Z, aU, aV, t, aW, u, v, w, x int32
	var aX, aY, aZ, a0, a1, a2, n, a3, a4, a5 int32
	_ = aR
	j = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	e = l0
	I = j
	J = j
	K = j
	L = j
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	l = j
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	y = I
	i = K
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	p = y
	C = J
	D = L
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(l == T) != 0 {
		goto n
	}
	c = i
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	q = p
	r = C
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	E = q
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	F = E
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	G = F
	s = r
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	h = G
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	Z = s
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	t = c
c:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = af
	I = aj
	J = ag
	K = ah
	L = ai
	goto g
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = b
	return 0
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto i
j:
	N = 8
	as = *(*int32)(unsafe.Add(a, uint32(e+N)))
	O = *(*int32)(unsafe.Add(a, uint32(as+N)))
	at = *(*int32)(unsafe.Add(a, uint32(O+4)))
	y = at
	i = O
	goto k
l:
	if y != 0 {
		t = i
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if d == 0 {
		f = d
		goto a
	}
	if d&3 != 0 {
		f = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&4127 != 4124 {
		f = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		f = d
		goto a
	}
	if o&3 != 0 {
		f = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if aw&31 == 2 {
		goto G
	}
	P = d
H:
	f = P
a:
	ax = base.B2i32(f&-3 == 0)
	if f&-3 == 0 {
		A = ax
		B = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+16)))
	g = f
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g&3 != 0 {
		z = g
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az&31 != 28 {
		z = g
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	z = aA
e:
	Q = base.B2i32(z != ay)
	if Q == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	S = R & -3
	if S != 0 {
		g = R
		goto I
	}
	A = S
	B = d
d:
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	p = aB
	C = A
	D = B
	goto m
G:
	P = o
	goto H
J:
	A = Q
	B = g
	goto d
n:
	m.StepsLeft = b - 1
	aD = Fn4921(m, i, p, D)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		u = p
		v = C
		w = i
		x = 0
		goto b
	}
	c = aD
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	q = U
	r = base.B2i32(aG&268435455 != 1)
	goto q
r:
	if r != 0 {
		F = q
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q+8))) = c
	if c == 0 {
		t = c
		goto c
	}
	V = c & 3
	if V != 0 {
		t = c
		goto c
	}
	E = V
	goto s
t:
	m.StepsLeft = b - 1
	Fn1499(m, e, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aJ = m.G1
	if aJ == W {
		u = E
		v = r
		w = c
		x = W
		goto b
	}
	goto u
v:
	m.StepsLeft = b
	return c
x:
	X = F + 20
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	G = X
	s = aM
	goto y
z:
	Y = 1
	m.StepsLeft = b - 1
	aO = Fn1441(m, Y, 28)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == Y {
		u = G
		v = s
		w = c
		x = 2
		goto b
	}
	h = aO
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	aR = 17841856
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, _consts[80])) = H + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aT = aS&240 | 6
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aT)
	Z = H
	goto C
D:
	m.StepsLeft = b - 1
	Fn4922(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = h
		v = Z
		w = c
		x = 3
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return t
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, a8, q int32
	var z, d, V, W, X, Y, Z, a9, ba, bb, bc, bd, be, bf, aa, bg int32
	var bh, ab, r, g, bi, A, e, ac, B, ad, bj, ae, bk, bl, af, C int32
	var D, bm, bn, s, bo, ag, bp, bq, br, bs, bt, ah, bu, bv, t, E int32
	var bw, bx, by, bz, bA, bB, bC, bD, ai, bE, bF, aj, bG, bH, bI, bJ int32
	var bK, bL, bM, ak, bN, bO, bP, al, bQ, l, bR, bS, F, u, am, G int32
	var an, v, H, ao, ap, I, aq, ar, J, as, at, K, au, av, bT, L int32
	var aw, ax, ay, h, az, aA, bU, j, bV, bW, n, aB, bX, N, bY, O int32
	var w, aC, aD, aE, P, aF, x, Q, aG, aH, R, aI, aJ, S, aK, aL int32
	var T, aM, aN, bZ, U, aO, aP, aQ, o, aR, b0, y, b1, aS, aT, aU int32
	var p, b2, aV, k, b3, b4, b5, b6, b7, b8, b9, f, ca, cb, cc int32
	i = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	q = l0
	z = l1
	d = l2
	V = i
	W = i
	X = i
	Y = i
	Z = i
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	aa = i
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	r = V
	g = X
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	A = Y
n:
	e = z
	ac = r
	B = W
	ad = Z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto p
	}
	C = ac
	D = ad
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	s = C
s:
	bo = m.G1
	ag = 0
	if base.B2i32(bo == ag)|base.B2i32(aa == ag) != 0 {
		goto t
	}
	l = B
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	j = s
a:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	aU = j
x:
	p = aU
c:
	b2 = m.G1
	if b2 != 0 {
		goto y
	}
	aV = 0
z:
	k = aV
b:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 32
	a0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = a1
	z = a8
	d = a2
	V = a3
	W = a4
	X = a5
	Y = a6
	Z = a7
	goto h
B:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 32
	m.StepsLeft = b
	return 0
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto j
k:
	bh = m.G0
	ab = bh - 16
	m.G0 = ab
	r = base.B2i32(z == 0)
	g = ab
	goto l
m:
	if r != 0 {
		p = r
		goto c
	}
	A = base.B2i32(q == 2)
	goto n
p:
	ae = e + 8
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	af = base.B2i32(bl&15 == 11)
	if af != 0 {
		C = af
		D = ae
		goto q
	}
	k = e
	goto b
r:
	if A != 0 {
		j = C
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	s = bn
	goto s
t:
	bp = m.G1
	if bp == 2 {
		goto C
	}
	t = q
	E = s
D:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto E
	}
	ai = 0
F:
	if base.B2i32(bw == 0)|base.B2i32(ai == 0) != 0 {
		goto G
	}
	aj = t
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		goto B
	}
	l = al
	goto u
C:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = bu
	E = bv
	goto D
J:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	al = 0
	goto d
E:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = bD
	goto F
G:
	m.StepsLeft = b - 1
	bE = Fn1648(m, t, E, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto J
	}
	aj = bE
	goto H
I:
	al = aj
	goto d
v:
	bS = base.B2i32(l == 2)
	if l == 2 {
		j = bS
		goto a
	}
	if l != 0 {
		goto K
	}
L:
	ay = 0
	h = ay
	az = ay
M:
	if d != 0 {
		goto N
	}
O:
	if h == 0 {
		j = h
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aA == 0 {
		j = h
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch bU&15 - 7 {
	case 0, 4:
		j = h
		goto a
	default:
		k = h
		goto b
	}
K:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	u = l
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(u+12)))
	G = 0
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= G {
		L = G
		goto e
	}
	if 170 < uint32(F) {
		goto Q
	}
	v = F
R:
	H = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = 1
	ap = an - ao
	I = v & ap
	aq = *(*int32)(unsafe.Add(a, uint32(H+I<<3)))
	if v != int32(uint32(aq)>>(uint(ao)%32)) {
		goto S
	}
	av = I
T:
	bT = *(*int32)(unsafe.Add(a, uint32(H+av<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bT
	L = 1
e:
	if L != 0 {
		goto U
	}
V:
	ax = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ax != 0 {
		u = ax
		goto P
	}
	goto L
Q:
	v = int32(uint32(F) >> 4)
	goto R
S:
	ar = I
	J = 1
	as = aq
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as&1 == 0 {
		L = G
		goto e
	}
	at = 1
	K = (ar + J) & ap
	au = *(*int32)(unsafe.Add(a, uint32(H+K<<3)))
	if v != int32(uint32(au)>>(uint(at)%32)) {
		ar = K
		J = J + at
		as = au
		goto W
	}
	av = K
	goto T
U:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aw != 0 {
		h = aw
		az = u
		goto M
	}
	goto V
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	goto O
w:
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	n = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	if n != 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+16)))
	N = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	bY = base.B2i32(N == 0)
	if N == 0 {
		p = bY
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+12)))
	w = N
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 12
	aD = *(*int32)(unsafe.Add(a, uint32(w+aC)))
	aE = g + aC
	P = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aF <= P {
		U = P
		goto f
	}
	if 170 < uint32(O) {
		goto Z
	}
	x = O
aa:
	Q = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aG = 1
	aH = aF - aG
	R = x & aH
	aI = *(*int32)(unsafe.Add(a, uint32(Q+R<<3)))
	if x != int32(uint32(aI)>>(uint(aG)%32)) {
		goto ab
	}
	aN = R
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q+aN<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bZ
	U = 1
f:
	if U != 0 {
		goto ad
	}
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aP != 0 {
		w = aP
		goto Y
	}
	aQ = 0
	o = aQ
	aR = aQ
af:
	if d != 0 {
		goto ag
	}
ah:
	b0 = base.B2i32(o == 0)
	if o == 0 {
		p = b0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+8)))
	b1 = base.B2i32(y == 0)
	if y == 0 {
		p = b1
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aT = base.B2i32(aS&15 != 7)
	if aS&15 != 7 {
		e = o
		ac = aT
		B = y
		ad = aE
		goto o
	}
	aU = aT
	goto x
X:
	if d == 0 {
		k = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aB == 0 {
		k = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	k = n
	goto b
Z:
	x = int32(uint32(O) >> 4)
	goto aa
ab:
	aJ = R
	S = 1
	aK = aI
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&1 == 0 {
		U = P
		goto f
	}
	aL = 1
	T = (aJ + S) & aH
	aM = *(*int32)(unsafe.Add(a, uint32(Q+T<<3)))
	if x != int32(uint32(aM)>>(uint(aL)%32)) {
		aJ = T
		S = S + aL
		aK = aM
		goto ai
	}
	aN = T
	goto ac
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aO != 0 {
		o = aO
		aR = w
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	goto ah
y:
	aV = p
	goto z
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return k
}
func Fn5299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, aP, aQ, aR, aS, aT, aU, aV, L, aW, aX, g, f, N int32
	var O, P, Q, R, S, T, aY, aZ, U, V, W, a0, a1, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, a2, a3, am, an int32
	var ao, a4, a5, ap, a6, a7, a8, aq, ar, a9, ba, as, bb, at, bc, bd int32
	var be, i, j, k, l, h, n, o, p, q, r, s, t, u, v, bf int32
	var au, bg, bh, bi, bj, w, bk, av, bl, bm, bn, bo, bp, bq, e, br int32
	var bs, bt int32
	c = 0
	aw = m.G1
	if aw == 2 {
		goto a
	}
	x = l0
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
b:
	aP = m.G1
	if aP == 2 {
		goto c
	}
	L = c
d:
	aW = m.G1
	if aW == 0 {
		goto e
	}
	i = x
	j = y
	k = z
	l = A
	h = B
	n = C
	o = D
	p = E
	q = F
	r = G
	s = H
	t = I
	u = J
	v = K
f:
	bf = m.G1
	au = 0
	if base.B2i32(bf == au)|base.B2i32(L == au) != 0 {
		goto g
	}
h:
	bh = m.G1
	if bh == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 56
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	x = aB
	y = aO
	z = aC
	A = aF
	B = aD
	C = aE
	D = aG
	E = aH
	F = aI
	G = aJ
	H = aK
	I = aL
	J = aM
	K = aN
	goto b
j:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = j
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 56
	m.StepsLeft = b
	return 0
c:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	L = aV
	goto d
e:
	aX = m.G0
	g = aX - 16
	m.G0 = g
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	N = f + 160
	O = -20
	P = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O + 20
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if R != N {
		O = Q
		P = R
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(f+240)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aY = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if aY != 0 {
		goto l
	}
	U = 32
m:
	V = *(*int32)(unsafe.Add(a, uint32(f+244)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a0 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if a0 != 0 {
		goto n
	}
	X = 32
o:
	Y = f + 520
	Z = -16
	aa = Y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z + 16
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ac != Y {
		Z = ab
		aa = ac
		goto p
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f+560)))
	if ae != 0 {
		goto q
	}
	aj = ad
r:
	ak = *(*int32)(unsafe.Add(a, uint32(f+572)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if a2 != 0 {
		goto s
	}
	am = 32
t:
	an = *(*int32)(unsafe.Add(a, uint32(f+564)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a4 = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if a4 != 0 {
		goto u
	}
	ap = 32
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+568)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f+576)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+580)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if a9 != 0 {
		goto w
	}
	as = 32
x:
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	at = bb + 588
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bd<<3 + 16
	be = *(*int32)(unsafe.Add(a, uint32(at)))
	i = int32(int64(as) + int64(int32(12)<<(uint(ar)%32)))
	j = a8<<3 + 16
	k = be
	l = int32(int64(am) + int64(int32(12)<<(uint(al)%32)))
	h = g
	n = aj
	o = g + 12
	p = Q
	q = int32(int64(U) + int64(int32(12)<<(uint(T)%32)))
	r = int32(int64(X) + int64(int32(12)<<(uint(W)%32)))
	s = 260
	t = ab
	u = int32(int64(ap) + int64(int32(12)<<(uint(ao)%32)))
	v = a6
	goto f
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[81])))
	U = aZ<<2 + 32
	goto m
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(W<<3)+uint32(_consts[81])))
	X = a1<<2 + 32
	goto o
q:
	af = ae
	ag = ad
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = ag + 8
	ai = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if ai != 0 {
		af = ai
		ag = ah
		goto y
	}
	aj = ah
	goto r
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[81])))
	am = a3<<2 + 32
	goto t
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao<<3)+uint32(_consts[81])))
	ap = a5<<2 + 32
	goto v
w:
	ba = *(*int32)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[81])))
	as = ba<<2 + 32
	goto x
g:
	m.StepsLeft = b - 1
	Fn4375(m, k, 2931, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto j
	}
	goto h
i:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, _consts[82]))
	w = 16
	bk = *(*int32)(unsafe.Add(a, uint32(bj+w)))
	m.G0 = h + w
	if v != 0 {
		goto z
	}
	av = 0
A:
	m.StepsLeft = b
	return bi + (j + (u + (n + (t + (s + (r + (p + q)))) + l) + av) + i) + bk<<4 + 4704
z:
	av = w
	goto A
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, g, aB, aC, aD, aE, aF, h, A, o, p int32
	var q, aG, aH, aI, aJ, aK, aL, aM, r, aN, aO, i, W, aP, X, aQ int32
	var aR, aS, aT, aU, B, aV, aW, aX, C, Y, D, aY, aZ, a0, a1, a2 int32
	var a3, a4, Z, a5, a6, j, E, s, a7, aa, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, F, bh, bi, bj, ab, bk, ac, bl, t, bm, bn, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, by, bz, bA, bB, ad, bC, bD int32
	var ae, bE, bF, bG, bH, bI, bJ, bK, bL, af, bM, bN, bO, bP, bQ, ag int32
	var ah, bR, v, bS, ai, bT, w, k, bU, d, x, aj, bV, bW, bX, l int32
	var ak, al, bY, G, H, bZ, y, b0, b1, b2, b3, b4, I, b5, b6, b7 int32
	var c, am, an, b8, b9, ca, cb, cc, cd, ce, ao, cf, ap, cg, ch, aq int32
	var J, ci, K, z, cj, ar, e, L, ck, cl, cm, cn, N, as, at, co int32
	var cp, au, O, P, cq, av, cr, cs, ct, cu, cv, cw, cx, cy, cz, Q int32
	var cA, cB, cC, cD, cE, cF, R, S, T, U, V, cG, cH, cI, cJ, cK int32
	var cL, n, cM, cN, cO int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	h = l0
	A = l1
	o = l2
	p = f
	q = f
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	r = f
l:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto m
	}
	i = base.B2i32(A == 0)
n:
	if i != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	t = h
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	v = q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	w = t
	k = p
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	G = w
	H = i
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
d:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aB
	A = aF
	o = aC
	p = aD
	q = aE
	goto j
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	m.StepsLeft = b
	return 0
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = aM
	goto l
m:
	i = A
	goto n
o:
	W = aN
	goto p
q:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(r == X) != 0 {
		goto C
	}
	ac = h
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	t = ac
	goto r
C:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	C = o
	Y = f
	D = h
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	Z = f
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	E = C
	s = Y
K:
	a7 = m.G1
	aa = 0
	if base.B2i32(a7 == aa)|base.B2i32(Z == aa) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		R = h
		S = i
		T = p
		U = q
		V = 0
		goto a
	}
	ac = ab
	goto D
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = aW
	Y = aX
	D = aV
	goto G
O:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	ab = 0
	goto e
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = a4
	goto I
J:
	a6 = m.G0
	j = a6 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	E = j + 8
	s = j
	goto K
L:
	m.StepsLeft = b - 1
	Fn2461(m, D, E)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto O
	}
	goto M
N:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.G0 = s + 16
	ab = ba
	goto e
E:
	m.StepsLeft = b
	return 0
s:
	bn = m.G1
	if bn == 2 {
		goto P
	}
	u = t
Q:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto R
	}
	ad = 0
S:
	if base.B2i32(bu == 0)|base.B2i32(ad == 0) != 0 {
		goto T
	}
	ae = u
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = 1
	bR = m.G1
	if bR == ah {
		R = t
		S = i
		T = p
		U = q
		V = ah
		goto a
	}
	v = ag
	goto t
P:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	u = bt
	goto Q
W:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + af
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + af
	ag = 0
	goto f
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ad = bB
	goto S
T:
	m.StepsLeft = b - 1
	bC = Fn1043(m, u, 17120260)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto W
	}
	ae = bC
	goto U
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	ag = bG
	goto f
u:
	ai = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = bT
	k = ai
	goto v
w:
	if w == 0 {
		goto X
	}
	d = w
	x = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if o == bV {
		goto Z
	}
	if aj&2 != 0 {
		l = x
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = x | bX
g:
	ak = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ak != 0 {
		d = ak
		x = l
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = l
	if l != 0 {
		goto d
	}
aa:
	al = v + 12
	bY = *(*int32)(unsafe.Add(a, uint32(al)))
	G = al
	H = bY
	goto x
X:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
	goto aa
Z:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(k+12))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d))) = aj | 2
	l = x
	goto g
y:
	y = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	c = H
	am = y
	an = y
ac:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	ao = y
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	aq = y
	J = am
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	O = J
	P = an
ai:
	cq = m.G1
	av = 0
	if base.B2i32(cq == av)|base.B2i32(ao == av) != 0 {
		goto aj
	}
b:
	cs = m.G1
	if cs == 0 {
		goto c
	}
h:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
c:
	cD = m.G1
	if cD == 1 {
		R = G
		S = H
		T = k
		U = v
		V = 2
		goto a
	}
	goto z
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = b5
	am = b6
	an = b7
	goto ac
al:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto c
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ao = ce
	goto ae
af:
	ap = c + 12
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = ap
	J = ch
	goto ag
ah:
	if J != 0 {
		goto b
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(K)
	z = c + 4
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		goto am
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if cp != 0 {
		goto h
	}
	au = K
an:
	O = au
	P = cj
	goto ai
am:
	e = ar
	L = c
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck&2 != 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	cn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cm | cn
	N = e + 16
aq:
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if as != 0 {
		e = as
		L = N
		goto ao
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if co == 0 {
		au = at
		goto an
	}
	if at != 0 {
		goto b
	}
	goto h
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	m.StepsLeft = b - 1
	Fn1451(m, e)
	a = m.M
	b = m.StepsLeft
	N = L
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn5349(m, P, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto al
	}
	goto b
ak:
	m.StepsLeft = b - 1
	Fn1451(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto d
B:
	m.StepsLeft = b
	return 0
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var d, j, K, h, ad, L, q, ae, k, a1, a2, a3, a4, a5, a6, a7 int32
	var n, a8, af, ag, N, o, a9, ah, ba, bb, l, bc, r, bd, be, bf int32
	var s, t, u, bg, O, bh, bi, bj, bk, bl, bm, bn, P, bo, ai, g int32
	var aj, bp, bq, br, bs, ak, bt, bu, bv, al, bw, bx, am, by, bz, bA int32
	var bB, bC, an, ao, bD, ap, aq, ar, Q, bE, R, p, bF, c, v, bG int32
	var bH, S, w, bI, bJ, as, x, y, z, bK, bL, bM, bN, bO, bP, T int32
	var bQ, bR, bS, A, U, V, bT, bU, bV, bW, bX, bY, bZ, b0, at, au int32
	var b1, b2, av, b3, b4, b5, b6, b7, b8, b9, W, ca, cb, cc, aw, cd int32
	var ax, X, ay, az, ce, cf, aA, cg, aB, aC, aD, ch, aE, aF, ci, aG int32
	var aH, aI, cj, ck, Y, cl, aJ, cm, cn, co, cp, cq, B, cr, cs, ct int32
	var cu, Z, aa, C, aK, cv, cw, cx, cy, cz, cA, cB, aL, cC, cD, ab int32
	var ac, cE, aM, cF, cG, cH, cI, cJ, cK, cL, cM, cN, D, cO, cP, cQ int32
	var cR, cS, E, F, G, H, I, J, cT, cU, cV, cW, cX, cY, f, cZ int32
	var c0, c1 int32
	var c2 int64
	_ = cF
	i = 0
	aN = m.G1
	if aN == 2 {
		goto g
	}
	d = l0
	j = l1
	K = l2
	h = l3
	ad = i
	L = i
	q = i
	ae = i
	k = i
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	n = i
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	N = ad
	o = ae
l:
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(n == ah) != 0 {
		goto m
	}
	l = N
n:
	bc = m.G1
	if bc != 0 {
		goto o
	}
	r = base.B2i32(l == 0)
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	s = l
	t = r
	u = q
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	ap = s
t:
	aq = ap
	ar = t
	Q = u
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	c = aq
	v = ar
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	S = v
	w = Q
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	x = S
	y = w
	z = k
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	ax = x
C:
	X = ax
	ay = y
	az = z
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	aG = X
	aH = ay
	aI = az
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	Y = d
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aS
	j = a0
	K = aT
	h = aU
	ad = aV
	L = aW
	q = aX
	ae = aY
	k = aZ
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = J
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 36
	m.StepsLeft = b
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	n = a7
	goto j
k:
	af = m.G0
	ag = af - 16
	m.G0 = ag
	N = af
	o = ag
	goto l
m:
	m.StepsLeft = b - 1
	ba = Fn5663(m, d, j)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		E = d
		F = N
		G = L
		H = q
		I = k
		J = 0
		goto a
	}
	l = ba
	goto n
o:
	r = L
	goto p
q:
	if r != 0 {
		aq = l
		ar = r
		Q = q
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	s = bf
	t = d + 264
	u = be
	goto r
s:
	O = 0
	bh = m.G1
	if bh == 2 {
		goto L
	}
	P = O
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	g = O
	aj = O
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	bs = m.G1
	ak = 0
	if base.B2i32(bs == ak)|base.B2i32(P == ak) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(P == 1) != 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bD = m.G1
	if bD == ao {
		E = d
		F = s
		G = t
		H = u
		I = k
		J = ao
		goto a
	}
	ap = an
	goto t
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	an = 0
	goto c
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	P = bn
	goto M
N:
	m.StepsLeft = b - 1
	ai = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	g = ai
	aj = base.B2i32(ai == 0)
	goto O
P:
	if aj == 0 {
		goto W
	}
X:
	an = base.B2i32(g != 0)
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = br
	m.StepsLeft = b - 1
	Fn5589(m, t, g)
	a = m.M
	b = m.StepsLeft
	goto X
Q:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		am = 0
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	al = 1
	bw = m.G1
	if bw == al {
		am = al
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = b - 1
	p = Fn6052(m, R)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if bF&3 == 0 {
		goto b
	}
	if R == 0 {
		goto b
	}
	base.MemoryFill(m, p, int32(0), R)
b:
	c = p
	v = base.B2i32(p == 0)
	goto w
x:
	if v != 0 {
		aG = v
		aH = Q
		aI = k
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	S = 0
	w = base.B2i32(bH != 40)
	goto y
z:
	if w != 0 {
		X = S
		ay = w
		az = k
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	as = *(*int32)(unsafe.Add(a, uint32(h+4)))
	x = as
	y = d + 316
	z = bJ - as
	goto A
B:
	bL = m.G1
	if bL == 2 {
		goto Y
	}
	A = y
	U = x
	V = z
Z:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	at = 0
ab:
	if base.B2i32(bT == 0)|base.B2i32(at == 0) != 0 {
		goto ac
	}
	av = A
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		E = d
		F = c
		G = x
		H = y
		I = z
		J = 2
		goto a
	}
	ax = aw
	goto C
Y:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	A = bQ
	U = bR
	V = bS
	goto Z
af:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = au
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aw = 0
	goto e
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto ab
ac:
	au = 0
	m.StepsLeft = b - 1
	b1 = Fn5569(m, A, U, V, au)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto af
	}
	av = b1
	goto ad
ae:
	aw = av
	goto e
E:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = cf + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	cg = 37
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cg)
	aB = 8
	aC = *(*int32)(unsafe.Add(a, uint32(h+aB)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	aD = 4
	ch = *(*int32)(unsafe.Add(a, uint32(h+aD)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	aE = K + aD
	if j != 0 {
		goto ag
	}
	aF = aE
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	c2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c2
	m.G0 = o + 16
	m.StepsLeft = b
	return c
ag:
	aF = j + aB
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = 40
	ck = *(*int32)(unsafe.Add(a, _consts[83]))
	Y = ck
	goto H
I:
	aJ = 0
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	Z = Y
	aa = 16925499
	C = o
	aK = aJ
aj:
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	aL = aJ
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
	ac = aK
an:
	cE = m.G1
	aM = 0
	if base.B2i32(cE == aM)|base.B2i32(aL == aM) != 0 {
		goto ao
	}
ap:
	cH = m.G1
	if cH == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		E = Y
		F = c
		G = aG
		H = aH
		I = aI
		J = 3
		goto a
	}
	goto J
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	cs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Z = cr
	aa = cs
	C = ct
	aK = cu
	goto aj
ar:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto f
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aL = cB
	goto al
am:
	cD = m.G0
	ab = cD - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = C
	ac = ab
	goto an
ao:
	m.StepsLeft = b - 1
	cF = Fn5876(m, Z, aa, C)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ac + 16
	goto f
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, c, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, h, g, i, E, j, F, k, ab, ac, ad int32
	var G, H, I, J, K, bb, bc, bd, be, bf, bg, bh, L, bi, bj, ae int32
	var N, l, bk, b, q, n, bl, bm, af, O, bn, P, bo, bp, bq, br int32
	var ag, Q, bs, bt, bu, ah, ai, aj, r, s, t, u, v, w, o, p int32
	var x, y, z, bv, ak, bw, bx, by, bz, bA, R, bB, bC, bD, A, S int32
	var T, bE, bF, bG, bH, bI, bJ, bK, bL, al, am, bM, bN, an, bO, bP int32
	var bQ, bR, bS, bT, bU, U, bV, bW, bX, ao, bY, V, bZ, b0, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, b1, b2, W, b3, aA, b4, b5 int32
	var b6, b7, b8, B, b9, ca, cb, cc, X, Y, C, aB, cd, ce, cf, cg int32
	var ch, ci, cj, aC, ck, cl, Z, aa, cm, aD, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, D, cw, cx, cy, aE, cz, cA, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, cB, cC, cD, cE, cF, cG, d, cH, cI, cJ int32
	_ = cn
	f = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	h = l0
	g = l1
	i = l2
	E = l3
	j = l4
	F = l5
	k = l6
	ab = f
	ac = f
	ad = f
	G = f
	H = f
	I = f
	J = f
	K = f
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	L = f
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	b = ab
	q = ac
	n = ad
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	r = h
	s = g
	t = i
	u = j
	v = k
	w = q
	o = G
	p = H
	x = I
	y = J
	z = K
l:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(L == ak) != 0 {
		goto m
	}
	V = r
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	ap = V
	aq = s
	ar = t
	as = u
	at = v
	au = w
	av = o
	aw = p
	ax = x
	ay = y
	az = z
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	W = ap
r:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(L == 1) != 0 {
		goto s
	}
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 60
	aV = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aW
	g = ba
	i = aX
	E = aY
	j = aZ
	F = a0
	k = a1
	ab = a2
	ac = a3
	ad = a4
	G = a5
	H = a6
	I = a7
	J = a8
	K = a9
	goto f
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aQ
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aP
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 60
	m.StepsLeft = e
	return 0
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = bh
	goto h
i:
	bj = m.G0
	ae = bj - 16
	m.G0 = ae
	N = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(56)))
	m.StepsLeft = e - 1
	l = Fn6052(m, N)
	a = m.M
	e = m.StepsLeft
	if l == 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if bk&3 == 0 {
		goto a
	}
	if N == 0 {
		goto a
	}
	base.MemoryFill(m, l, int32(0), N)
a:
	b = l
	q = base.B2i32(l == 0)
	n = ae
	goto j
k:
	if q != 0 {
		ap = h
		aq = g
		ar = i
		as = j
		at = k
		au = q
		av = G
		aw = H
		ax = I
		ay = J
		az = K
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bm + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	O = 8
	bn = *(*int32)(unsafe.Add(a, uint32(k+O)))
	P = 4
	bo = *(*int32)(unsafe.Add(a, uint32(i+P)))
	bp = *(*int32)(unsafe.Add(a, uint32(i+O)))
	bq = *(*int32)(unsafe.Add(a, uint32(k+P)))
	br = *(*int32)(unsafe.Add(a, uint32(j+O)))
	ag = *(*int32)(unsafe.Add(a, uint32(j+P)))
	if g == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bt
	ai = bs
	aj = bu
w:
	r = ag
	s = aj
	t = bp
	u = br - ag
	v = bq
	w = af
	o = bn
	p = bo
	x = ah
	y = ai
	z = h + 316
	goto l
v:
	Q = 0
	ah = Q
	ai = Q
	aj = Q
	goto w
m:
	bw = m.G1
	if bw == 2 {
		goto x
	}
	A = z
	S = r
	T = u
y:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto z
	}
	al = 0
A:
	if base.B2i32(bE == 0)|base.B2i32(al == 0) != 0 {
		goto B
	}
	an = A
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bY = m.G1
	if bY == 1 {
		aF = r
		aG = s
		aH = t
		aI = u
		aJ = v
		aK = w
		aL = o
		aM = p
		aN = x
		aO = y
		aP = z
		aQ = 0
		goto b
	}
	V = ao
	goto n
x:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	A = bB
	S = bC
	T = bD
	goto y
E:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	ao = 0
	goto c
z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	al = bL
	goto A
B:
	am = 0
	m.StepsLeft = e - 1
	bM = Fn5569(m, A, S, T, am)
	a = m.M
	e = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto E
	}
	an = bM
	goto C
D:
	ao = an
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	b0 = 104
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b0)
	m.G0 = n + 16
	m.StepsLeft = e
	return b
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = 56
	b2 = *(*int32)(unsafe.Add(a, _consts[83]))
	W = b2
	goto r
s:
	aA = 0
	b4 = m.G1
	if b4 == 2 {
		goto F
	}
	X = W
	Y = 16925499
	C = n
	aB = aA
G:
	cd = m.G1
	if cd == 2 {
		goto H
	}
	aC = aA
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	aa = aB
K:
	cm = m.G1
	aD = 0
	if base.B2i32(cm == aD)|base.B2i32(aC == aD) != 0 {
		goto L
	}
M:
	cp = m.G1
	if cp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	cz = m.G1
	if cz == aE {
		aF = W
		aG = aq
		aH = ar
		aI = as
		aJ = at
		aK = au
		aL = av
		aM = aw
		aN = ax
		aO = ay
		aP = az
		aQ = aE
		goto b
	}
	goto t
F:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = b9
	Y = ca
	C = cb
	aB = cc
	goto G
O:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto d
H:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aC = cj
	goto I
J:
	cl = m.G0
	Z = cl - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = C
	aa = Z
	goto K
L:
	m.StepsLeft = e - 1
	cn = Fn5876(m, X, Y, C)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto O
	}
	goto M
N:
	m.G0 = aa + 16
	goto d
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a6, a7, a8, a9, ba, e, bb, bc, bd, be, bf, bg, bh, bi, o int32
	var j, k, g, af, ag, L, N, bj, bk, bl, bm, bn, bo, bp, O, bq int32
	var br, ah, P, p, bs, ai, c, q, bt, bu, aj, ak, Q, bv, bw, al int32
	var R, S, bx, am, by, an, T, ao, v, w, x, y, z, bz, ap, bA int32
	var aq, l, ar, as, r, n, at, s, bB, bC, A, bD, bE, bF, t, bG int32
	var au, U, bH, bI, bJ, bK, bL, V, bM, bN, bO, u, h, d, bP, bQ int32
	var bR, bS, bT, bU, bV, av, bW, aw, W, ax, bX, bY, ay, bZ, b0, X int32
	var b1, b2, B, az, b3, b4, aA, aB, b5, b6, aC, b7, aD, b8, b9, Y int32
	var ca, aE, cb, cc, aF, cd, aG, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var Z, cn, co, cp, cq, cr, aH, aI, aJ, aK, C, aL, aM, aN, aO, aP int32
	var D, E, F, G, H, cs, aQ, aR, aS, aT, aU, ct, cu, aa, cv, aV int32
	var cw, cx, cy, cz, cA, I, cB, cC, cD, cE, ab, ac, J, aW, cF, cG int32
	var cH, cI, cJ, cK, cL, aX, cM, cN, ad, ae, cO, aY, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, K, cY, cZ, c0, aZ, c1, c2, a0, a1, a2, a3 int32
	var a4, a5, c3, c4, c5, c6, c7, c8, f, c9, da, db int32
	_ = cP
	i = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	o = l0
	j = l1
	k = l2
	g = l3
	af = i
	ag = i
	L = i
	N = i
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	O = i
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	ai = i
	c = af
	q = ag
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	v = o
	w = j
	x = g
	y = L
	z = N
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	l = v
	ar = w
	as = y
	r = z
r:
	n = ar
	at = x
	s = as
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto t
	}
	t = at
u:
	bG = m.G1
	au = 0
	if base.B2i32(bG == au)|base.B2i32(O == au) != 0 {
		goto v
	}
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	aN = n
	aO = t
	aP = s
y:
	D = l
	E = aN
	F = aO
	G = aP
	H = r
b:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	aQ = D
	aR = E
	aS = F
	aT = G
	aU = H
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	aa = aQ
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(O == 1) != 0 {
		goto D
	}
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 32
	ba = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = bb
	j = bc
	k = bd
	g = be
	af = bf
	ag = bi
	L = bg
	N = bh
	goto j
d:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = a5
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	O = bp
	goto l
m:
	br = m.G0
	ah = br - 16
	m.G0 = ah
	P = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(44)))
	m.StepsLeft = b - 1
	p = Fn6052(m, P)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if bs&3 == 0 {
		goto c
	}
	if P == 0 {
		goto c
	}
	base.MemoryFill(m, p, int32(0), P)
c:
	ai = base.B2i32(p == 0)
	c = p
	q = ah
	goto n
o:
	if ai != 0 {
		aQ = o
		aR = j
		aS = g
		aT = L
		aU = N
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = bu + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Q = 0
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv != 164 {
		goto G
	}
	al = Q
	R = Q
H:
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx != 164 {
		goto I
	}
	an = g
	T = Q
	ao = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = 131158
	v = base.B2i32(k == 0)
	w = S
	x = an
	y = T
	z = R
	goto p
G:
	bw = *(*int32)(unsafe.Add(a, uint32(j+8)))
	al = ak
	R = bw
	goto H
I:
	am = g + 4
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	T = by
	ao = S
	goto J
q:
	if v != 0 {
		D = v
		E = w
		F = x
		G = y
		H = z
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = base.B2i32(ap == 0)
	if ap == 0 {
		D = bA
		E = w
		F = x
		G = y
		H = z
		goto b
	}
	aq = 0
	l = c + 24
	ar = aq
	as = aq
	r = k + 8
	goto r
t:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(bC+n)))
	if A == 0 {
		D = l
		E = n
		F = A
		G = s
		H = r
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bE != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
e:
	t = A
	goto u
v:
	U = 0
	bH = m.G1
	if bH == 2 {
		goto K
	}
	u = c
	h = l
	d = t
L:
	bP = m.G1
	if bP == 2 {
		goto M
	}
	av = U
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	W = U
	ax = U
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	Y = u
R:
	ca = m.G1
	aE = 0
	if base.B2i32(ca == aE)|base.B2i32(av == aE) != 0 {
		goto S
	}
T:
	cc = m.G1
	if cc == 0 {
		goto U
	}
	aF = Y
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
f:
	cg = m.G1
	if cg == 0 {
		goto X
	}
a:
	cq = m.G1
	if cq == 1 {
		a0 = l
		a1 = n
		a2 = t
		a3 = s
		a4 = r
		a5 = 0
		goto d
	}
	goto w
K:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	bN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	u = bM
	h = bN
	d = bO
	goto L
Y:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = d
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto a
M:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	av = bV
	goto N
O:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	W = aw
	ax = aw - 48
	goto P
Q:
	switch ax {
	case 0:
		goto Z
	case 1:
		aF = u
		goto V
	default:
	}
	bY = base.B2i32(W != 141)
	if W == 141 {
		ay = d + 2
		bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
		b0 = bZ | 18
		*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(b0)
		m.StepsLeft = b - 1
		Fn5523(m, h, d)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	Y = bY
	goto R
Z:
	X = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if X == 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if b1 != 1 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X+24)))
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	if B != 0 {
		goto aa
	}
g:
	az = u + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	b4 = b3 & 65533
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(b4)
	m.StepsLeft = b - 1
	Fn5523(m, h, d)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if aA != 85 {
		goto ab
	}
	aC = 2
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+aC))))
	if b7&aC != 0 {
		goto f
	}
ac:
	aD = u + 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	b9 = b8 & 65533
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b9)
	m.StepsLeft = b - 1
	Fn5523(m, h, d)
	a = m.M
	b = m.StepsLeft
	goto a
ab:
	if aA != 141 {
		goto ac
	}
	aB = B + 2
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	b6 = b5 | 18
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(b6)
	m.StepsLeft = b - 1
	Fn5523(m, h, d)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	m.StepsLeft = b - 1
	Fn5941(m, 16912591, 16864238, 5193, 16853914)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto Y
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aG = aF + 2
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	cf = ce & 65533
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(cf)
	goto f
X:
	m.StepsLeft = b - 1
	Fn5523(m, h, d)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	aH = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aH) < uint32(aI) {
		goto ad
	}
	aJ = aH
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	aK = n + 4
	C = s + 1
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = base.B2i32(uint32(C) < uint32(aL))
	if uint32(C) < uint32(aL) {
		n = aK
		at = aM
		s = C
		goto s
	}
	aN = aK
	aO = aM
	aP = C
	goto y
ad:
	aJ = aI
	goto ae
z:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
B:
	*(*int32)(unsafe.Add(a, uint32(q))) = 44
	cu = *(*int32)(unsafe.Add(a, _consts[83]))
	aa = cu
	goto C
D:
	aV = 0
	cw = m.G1
	if cw == 2 {
		goto af
	}
	ab = aa
	ac = 16925499
	J = q
	aW = aV
ag:
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	aX = aV
ai:
	cM = m.G1
	if cM == 0 {
		goto aj
	}
	ae = aW
ak:
	cO = m.G1
	aY = 0
	if base.B2i32(cO == aY)|base.B2i32(aX == aY) != 0 {
		goto al
	}
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = 1
	c1 = m.G1
	if c1 == aZ {
		a0 = aa
		a1 = aR
		a2 = aS
		a3 = aT
		a4 = aU
		a5 = aZ
		goto d
	}
	goto E
af:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ab = cB
	ac = cC
	J = cD
	aW = cE
	goto ag
ao:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	goto h
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aX = cL
	goto ai
aj:
	cN = m.G0
	ad = cN - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = J
	ae = ad
	goto ak
al:
	m.StepsLeft = b - 1
	cP = Fn5876(m, ab, ac, J)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ao
	}
	goto am
an:
	m.G0 = ae + 16
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, q int32
	var i, n, ag, ah, ai, aj, ak, a3, a4, a5, a6, a7, a8, a9, u, ba int32
	var I, al, J, am, an, K, c, v, r, w, bb, x, bc, ao, bd, be int32
	var y, z, A, L, bf, ap, N, bg, bh, bi, bj, bk, bl, bm, O, bn int32
	var aq, e, ar, bo, bp, bq, br, as, bs, bt, bu, at, bv, bw, au, bx int32
	var by, bz, bA, bB, av, bC, aw, bD, o, j, s, P, bE, B, bF, ax int32
	var bG, bH, ay, C, D, E, Q, f, bI, R, bJ, bK, bL, bM, bN, bO int32
	var bP, S, bQ, az, g, aA, bR, aB, bS, bT, bU, aC, bV, bW, bX, aD int32
	var bY, bZ, aE, b0, b1, b2, b3, b4, aF, aG, b5, aH, b6, F, t, G int32
	var T, p, b7, U, b8, b9, ca, V, W, H, cb, X, cc, cd, ce, cf int32
	var cg, ch, ci, Y, cj, aI, k, aJ, ck, cl, cm, cn, aK, co, cp, cq int32
	var aL, cr, cs, aM, ct, cu, cv, cw, cx, cy, cz, aN, cA, aO, aP, Z int32
	var cB, aa, ab, ac, ad, ae, af, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	q = l0
	i = l1
	n = l2
	ag = l
	ah = l
	ai = l
	aj = l
	ak = l
n:
	a3 = m.G1
	if a3 == 2 {
		goto o
	}
	u = l
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	K = ag
	c = ah
	v = ai
	r = aj
	w = ak
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	x = K
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	y = q
	z = i
	A = n
	L = x
v:
	bf = m.G1
	ap = 0
	if base.B2i32(bf == ap)|base.B2i32(u == ap) != 0 {
		goto w
	}
	aw = y
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	o = aw
	j = z
	s = A
	P = L
b:
	bE = m.G1
	if bE != 0 {
		goto z
	}
	B = base.B2i32(v != 155)
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	C = o
	D = j
	E = s
	Q = B
	f = c
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(u == 1) != 0 {
		goto D
	}
	aH = C
E:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
	F = aH
	t = D
	G = E
	T = Q
	p = f
c:
	b7 = m.G1
	if b7 != 0 {
		goto G
	}
	U = base.B2i32(p == 1)
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	V = F
	W = t
	H = G
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(u == 2) != 0 {
		goto K
	}
L:
	cz = m.G1
	if cz == 0 {
		goto M
	}
	aN = H
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	aP = w
P:
	Z = aP
d:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = aV
	i = a2
	n = aW
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	goto n
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = af
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
o:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	u = a9
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[86])))
	if al == 0 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	am = I & 1073741823
	an = base.B2i32(am == 65) | base.B2i32(am == 123)
	if an == 0 {
		goto e
	}
	if J != 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 5
	m.StepsLeft = b
	return 1
R:
	m.StepsLeft = b
	return 1
e:
	K = base.B2i32(J == 5) & an
	c = J
	v = I
	r = al
	w = 1
	goto r
s:
	if K != 0 {
		Z = w
		goto d
	}
	x = base.B2i32(v != 159)
	goto t
u:
	if x != 0 {
		o = q
		j = i
		s = n
		P = x
		goto b
	}
	ao = base.B2i32(c != 5)
	if c != 5 {
		o = q
		j = i
		s = n
		P = ao
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i+4)))
	be = *(*int32)(unsafe.Add(a, uint32(i+8)))
	y = q + 264
	z = be
	A = bd
	L = ao
	goto v
w:
	N = 0
	bg = m.G1
	if bg == 2 {
		goto S
	}
	O = N
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	e = N
	ar = N
V:
	bo = m.G1
	if bo == 0 {
		goto W
	}
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(O == as) != 0 {
		goto X
	}
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(O == 1) != 0 {
		goto aa
	}
ab:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		aa = y
		ab = z
		ac = A
		ad = L
		ae = c
		af = 0
		goto a
	}
	aw = av
	goto x
g:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = au
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	av = 0
	goto f
S:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	O = bm
	goto T
U:
	m.StepsLeft = b - 1
	aq = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	e = aq
	ar = base.B2i32(aq == 0)
	goto V
W:
	if ar == 0 {
		goto ad
	}
ae:
	av = base.B2i32(e != 0)
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 214
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	m.StepsLeft = b - 1
	Fn5589(m, y, e)
	a = m.M
	b = m.StepsLeft
	goto ae
X:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		au = 0
		goto g
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	at = 1
	bv = m.G1
	if bv == at {
		au = at
		goto g
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return 0
z:
	B = P
	goto A
B:
	if B != 0 {
		F = o
		t = j
		G = s
		T = B
		p = c
		goto c
	}
	ax = base.B2i32(3 < uint32(c-2))
	if 3 < uint32(c-2) {
		F = o
		t = j
		G = s
		T = ax
		p = c
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if c == 5 {
		goto af
	}
	ay = 212
ag:
	C = o + 264
	D = bH
	E = bG
	Q = ax
	f = ay
	goto C
af:
	ay = 206
	goto ag
D:
	R = 0
	bJ = m.G1
	if bJ == 2 {
		goto ah
	}
	S = R
ai:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	g = R
	aA = R
ak:
	bR = m.G1
	if bR == 0 {
		goto al
	}
am:
	bU = m.G1
	aC = 0
	if base.B2i32(bU == aC)|base.B2i32(S == aC) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
h:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(S == 1) != 0 {
		goto aq
	}
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = 1
	b5 = m.G1
	if b5 == aG {
		aa = C
		ab = D
		ac = E
		ad = Q
		ae = f
		af = aG
		goto a
	}
	aH = aF
	goto E
j:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aE
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	aF = 0
	goto i
ah:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	S = bP
	goto ai
aj:
	m.StepsLeft = b - 1
	az = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	g = az
	aA = base.B2i32(az == 0)
	goto ak
al:
	if aA == 0 {
		goto at
	}
au:
	aF = base.B2i32(g != 0)
	goto i
at:
	if 322 <= uint32(f) {
		goto am
	}
	if f == 96 {
		goto h
	}
	if f == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	aB = f << 3
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bT
	m.StepsLeft = b - 1
	Fn5589(m, C, g)
	a = m.M
	b = m.StepsLeft
	goto au
an:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aE = 0
		goto j
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bY = m.G1
	if bY == aD {
		aE = aD
		goto j
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b
	return 0
G:
	U = T
	goto H
I:
	if base.B2i32(U == 0)&base.B2i32(uint32(r) <= uint32(p)) != 0 {
		aN = G
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(t+8)))
	V = F + 264
	W = ca
	H = b9
	goto J
K:
	X = 0
	cc = m.G1
	if cc == 2 {
		goto av
	}
	Y = X
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
	k = X
	aJ = X
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	cn = m.G1
	aK = 0
	if base.B2i32(cn == aK)|base.B2i32(Y == aK) != 0 {
		goto aA
	}
aB:
	cp = m.G1
	if cp == 0 {
		goto aC
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(Y == 1) != 0 {
		goto aD
	}
aE:
	cs = m.G1
	if cs == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cy = m.G1
	if cy == 1 {
		aa = V
		ab = W
		ac = H
		ad = U
		ae = p
		af = 2
		goto a
	}
	goto L
l:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aM
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	goto k
av:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Y = ci
	goto aw
ax:
	m.StepsLeft = b - 1
	aI = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k = aI
	aJ = base.B2i32(aI == 0)
	goto ay
az:
	if aJ == 0 {
		goto aG
	}
aH:
	goto k
aG:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 212
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cm
	m.StepsLeft = b - 1
	Fn5589(m, V, k)
	a = m.M
	b = m.StepsLeft
	goto aH
aA:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aM = 0
		goto l
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cr = m.G1
	if cr == aL {
		aM = aL
		goto l
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return 0
O:
	aO = 1
	if uint32(p) <= uint32(r) {
		Z = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = r
	aP = aO
	goto P
Q:
	m.StepsLeft = b
	return Z
}
func Fn5893(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, G, H, I, J, K, j, L, N, O, h, b, q, P, Q, R int32
	var S, T, U, V, r, W, X, s, c, Y, t, Z, aa, ab, ac, ad int32
	var u, ae, af, i, k, ag, ah, ai, aj, ak, al, am, an, v, ao, ap int32
	var w, aq, ar, as, at, au, av, aw, x, ax, ay, az, y, aA, l, aB int32
	var g, aC, z, aD, n, aE, aF, aG, aH, aI, aJ, o, aK, aL, aM int32
	var d, aN, aO, aP, aQ, A, f, B, C, D, E, F, aR, aS, aT int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	h = l0
	b = l1
	q = p
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	r = p
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	c = q
h:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(r == t) != 0 {
		goto i
	}
	l = h
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h = L
	b = N
	q = O
	goto d
l:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = e
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto f
g:
	X = m.G0
	s = X + -64
	m.G0 = s
	c = s
	goto h
i:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	i = h
	k = c
n:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto o
	}
	v = 0
p:
	if base.B2i32(ag == 0)|base.B2i32(v == 0) != 0 {
		goto q
	}
	w = i
r:
	aq = m.G1
	if aq == 0 {
		y = w & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto l
	}
	l = y
	goto j
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = ae
	k = af
	goto n
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	y = 0
	goto a
o:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	v = an
	goto p
q:
	m.StepsLeft = e - 1
	ao = m.Wasi_snapshot_preview1.Fd_filestat_get(m, i, k)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto s
	}
	w = ao
	goto r
k:
	if l != 0 {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	A = *(*int64)(unsafe.Add(a, uint32(c)+56))
	f = 1000000000
	B = base.I64_div_u_s(A, f)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+48))
	D = base.I64_div_u_s(C, f)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	F = base.I64_div_u_s(E, f)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aR = E - F*f
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aR)
	aS = C - D*f
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aS)
	aT = A - B*f
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	z = (aC - 2) & 255
	if 5 < uint32(z) {
		n = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aD
	n = g
b:
	m.G0 = c - -64
	m.StepsLeft = e
	return n
t:
	*(*int32)(unsafe.Add(a, _consts[30])) = l
	n = -1
	goto b
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pread(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn5907(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 2
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn5901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pwrite(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn5907(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 64
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn5921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c9, da, db, dc, dd, l, de, df, dg, dh, di, dj, dk, j, am int32
	var B, L, an, bd, be, dl, dm, dn, do, dp, dq, dr, bf, ds, dt, bg int32
	var bh, bi, ao, r, du, bj, dv, bk, ap, c, bl, g, dw, N, dx, O int32
	var dy, bm, P, dz, aq, s, bn, bo, bp, bq, ar, br, bs, bt, as, bu int32
	var bv, dA, C, D, dB, Q, dC, R, dD, bw, S, dE, at, t, bx, by int32
	var bz, bA, au, bB, bC, bD, av, bE, bF, dF, E, bG, bH, bI, bJ, aw int32
	var dG, ax, dH, d, e, dI, bK, bL, bM, ay, bN, bO, bP, az, bQ, aA int32
	var bR, aB, bS, bT, n, u, T, bU, bV, bW, aC, bX, bY, aD, U, bZ int32
	var aE, V, W, aF, b0, b1, b2, b3, dJ, k, dK, b4, b5, b6, aG, b7 int32
	var b8, b9, aH, ca, aI, cb, aJ, cc, cd, o, v, X, ce, cf, cg, aK int32
	var ch, ci, aL, Y, cj, aM, Z, aa, aN, ck, cl, cm, cn, aO, ab, aP int32
	var dL, co, cp, dM, dN, dO, dP, dQ, aQ, dR, dS, dT, aR, aS, aT, dU int32
	var aU, dV, dW, dX, dY, dZ, d0, d1, d2, cq, d3, d4, cr, w, d5, cs int32
	var d6, aV, F, G, ct, ac, x, cu, d7, ad, d8, cv, cw, d9, cx, cy int32
	var ea, y, H, cz, cA, aW, cB, cC, eb, ec, ed, ee, ef, eg, aX, eh int32
	var ei, ej, aY, ek, ae, el, aZ, em, cD, en, eo, h, ep, af, eq, ag int32
	var er, cE, ah, es, a0, z, cF, cG, cH, cI, a1, cJ, cK, cL, a2, cM int32
	var cN, et, I, cO, a3, eu, ev, a4, ew, f, i, ex, cP, cQ, cR, a5 int32
	var cS, cT, cU, a6, cV, a7, cW, a8, cX, cY, p, A, ai, cZ, c0, c1 int32
	var a9, c2, c3, ba, aj, c4, bb, ak, al, bc, c5, c6, c7, c8, J, ey int32
	var ez, eA, eB, eC, eD, eE, q, eF, eG, eH int32
	K = 0
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	j = l0
	am = l1
	B = l2
	L = l3
	an = l4
	bd = K
	be = K
y:
	dl = m.G1
	if dl == 2 {
		goto z
	}
	bf = K
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	bi = K
	ao = bd
	r = be
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	ab = j
	aP = ao
E:
	dL = m.G1
	co = 0
	if base.B2i32(dL == co)|base.B2i32(bf == co) != 0 {
		goto F
	}
	ae = ab
G:
	el = m.G1
	if el == 0 {
		goto H
	}
	aZ = ae
q:
	em = m.G1
	if em == 0 {
		goto I
	}
	cD = aZ
J:
	en = m.G1
	if en == 0 {
		goto K
	}
L:
	J = cD
d:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+24))
	j = de
	am = df
	B = dg
	L = dh
	an = di
	bd = dj
	be = dk
	goto y
N:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
z:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bf = dr
	goto A
B:
	dt = m.G0
	bg = dt - 16
	m.G0 = bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bi = bh
	ao = bh - 46
	r = bg
	goto C
D:
	switch ao {
	case 0:
		goto O
	case 1:
		aO = j
		goto n
	default:
	}
	if bi != 0 {
		c = j
		goto r
	}
s:
	ap = *(*int32)(unsafe.Add(a, _consts[94]))
	if ap != 0 {
		aO = ap
		goto n
	}
	aZ = ap
	goto q
n:
	ab = aO
	aP = r + 12
	goto E
r:
	bl = *(*int32)(unsafe.Add(a, _consts[95]))
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if g&3 == 0 {
		s = g
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dw == 0 {
		goto P
	}
	N = g + 1
	if N&3 == 0 {
		s = N
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dx == 0 {
		C = N
		goto f
	}
	O = g + 2
	if O&3 == 0 {
		s = O
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dy == 0 {
		C = O
		goto f
	}
	bm = 3
	P = g + bm
	if P&bm == 0 {
		s = P
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dz == 0 {
		C = P
		goto f
	}
	aq = g + 4
	if aq&3 != 0 {
		C = aq
		goto f
	}
	s = aq
e:
	bn = s - 5
	bo = s - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 4
	bq = bn + bp
	ar = bo + bp
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = -2139062144
	if (16843008-br|br)&bs == bs {
		bn = bq
		bo = ar
		goto Q
	}
	bt = bq
	as = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	bv = bt + bu
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dA != 0 {
		bt = bv
		as = as + bu
		goto R
	}
	C = bv
f:
	D = C - g
S:
	if c&3 == 0 {
		t = c
		goto g
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dB == 0 {
		goto T
	}
	Q = c + 1
	if Q&3 == 0 {
		t = Q
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dC == 0 {
		E = Q
		goto h
	}
	R = c + 2
	if R&3 == 0 {
		t = R
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dD == 0 {
		E = R
		goto h
	}
	bw = 3
	S = c + bw
	if S&bw == 0 {
		t = S
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dE == 0 {
		E = S
		goto h
	}
	at = c + 4
	if at&3 != 0 {
		E = at
		goto h
	}
	t = at
g:
	bx = t - 5
	by = t - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 4
	bA = bx + bz
	au = by + bz
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = au
		goto U
	}
	bD = bA
	av = au
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	bF = bD + bE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dF != 0 {
		bD = bF
		av = av + bE
		goto V
	}
	E = bF
h:
	bG = E - c
W:
	bH = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D+g-bH))))
	bJ = base.B2i32(bI != 47)
	aw = D + bG + bJ + bH
	dG = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(dG) < uint32(aw) {
		goto X
	}
	d = bl
	e = g
Y:
	if (e^d)&3 != 0 {
		goto Z
	}
	if e&3 == 0 {
		n = e
		u = d
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bK)
	if bK == 0 {
		goto a
	}
	bL = 1
	bM = d + bL
	ay = e + bL
	if ay&3 == 0 {
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bN)
	if bN == 0 {
		goto a
	}
	bO = 2
	bP = d + bO
	az = e + bO
	if az&3 == 0 {
		goto ab
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(bQ)
	if bQ == 0 {
		goto a
	}
	aA = 3
	bR = d + aA
	aB = e + aA
	if aB&aA == 0 {
		goto ac
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bS)
	if bS == 0 {
		goto a
	}
	bT = 4
	n = e + bT
	u = d + bT
i:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bU = -2139062144
	if (16843008-T|T)&bU != bU {
		aE = n
		V = T
		W = u
		goto t
	}
	bV = n
	bW = T
	aC = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	bX = 4
	bY = aC + bX
	aD = bV + bX
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	bZ = -2139062144
	if (16843008-U|U)&bZ == bZ {
		bV = aD
		bW = U
		aC = bY
		goto ad
	}
	aE = aD
	V = U
	W = bY
t:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(V)
	if V&255 == 0 {
		goto a
	}
	aF = aE + 1
	b0 = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	b2 = b0 + b1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if b3 != 0 {
		aF = aF + b1
		b0 = b2
		goto ae
	}
a:
	if bI != 47 {
		goto af
	}
ag:
	k = bJ + (D + d)
	if (c^k)&3 != 0 {
		goto ah
	}
	if c&3 == 0 {
		o = c
		v = k
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	if b4 == 0 {
		goto b
	}
	b5 = 1
	b6 = k + b5
	aG = c + b5
	if aG&3 == 0 {
		goto ai
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(b7)
	if b7 == 0 {
		goto b
	}
	b8 = 2
	b9 = k + b8
	aH = c + b8
	if aH&3 == 0 {
		goto aj
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ca)
	if ca == 0 {
		goto b
	}
	aI = 3
	cb = k + aI
	aJ = c + aI
	if aJ&aI == 0 {
		goto ak
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(cc)
	if cc == 0 {
		goto b
	}
	cd = 4
	o = c + cd
	v = k + cd
j:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = -2139062144
	if (16843008-X|X)&ce != ce {
		aM = o
		Z = X
		aa = v
		goto u
	}
	cf = o
	cg = X
	aK = v
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	ch = 4
	ci = aK + ch
	aL = cf + ch
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	cj = -2139062144
	if (16843008-Y|Y)&cj == cj {
		cf = aL
		cg = Y
		aK = ci
		goto al
	}
	aM = aL
	Z = Y
	aa = ci
u:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	if Z&255 == 0 {
		goto b
	}
	aN = aM + 1
	ck = aa
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cn)
	if cn != 0 {
		aN = aN + cl
		ck = cm
		goto am
	}
b:
	aO = d
	goto n
O:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bj == 0 {
		goto s
	}
	if bj != 47 {
		goto an
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if dv == 0 {
		goto s
	}
	bk = 2
ao:
	c = bk + j
	goto r
an:
	bk = 0
	goto ao
P:
	D = 0
	goto S
T:
	bG = 0
	goto W
X:
	m.StepsLeft = b - 1
	ax = Fn6055(m, bl, aw)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		aZ = c
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = aw
	*(*int32)(unsafe.Add(a, _consts[95])) = ax
	dH = *(*int32)(unsafe.Add(a, _consts[94]))
	d = ax
	e = dH
	goto Y
Z:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = e
	V = dI
	W = d
	goto t
aa:
	n = ay
	u = bM
	goto i
ab:
	n = az
	u = bP
	goto i
ac:
	n = aB
	u = bR
	goto i
af:
	dJ = 47
	*(*uint16)(unsafe.Add(a, uint32(D+d))) = uint16(dJ)
	goto ag
ah:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = c
	Z = dK
	aa = k
	goto u
ai:
	o = aG
	v = b6
	goto j
aj:
	o = aH
	v = b9
	goto j
ak:
	o = aJ
	v = cb
	goto j
F:
	cp = 0
	dM = m.G1
	if dM == 2 {
		goto ap
	}
	aR = ab
	aS = am
	aT = aP
aq:
	dU = m.G1
	if dU != 0 {
		goto ar
	}
	aU = aR - 1
as:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto at
	}
	cq = cp
au:
	if base.B2i32(dV == 0)|base.B2i32(cq == 0) != 0 {
		goto av
	}
aw:
	d4 = m.G1
	if d4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ek = m.G1
	if ek == 1 {
		goto N
	}
	ae = aY
	goto G
ap:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = dR
	aS = dS
	aT = dT
	goto aq
ay:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aT
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	aY = 0
	goto o
ar:
	aU = aR
	goto as
at:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cq = d2
	goto au
av:
	m.StepsLeft = b - 1
	Fn5935(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto ay
	}
	goto aw
ax:
	cr = aU
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = cr + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d5 == 47 {
		cr = w
		goto az
	}
	cs = *(*int32)(unsafe.Add(a, _consts[97]))
	if cs != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[30])) = 44
	aY = -1
	goto o
aC:
	cA = w + H - 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = cA + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cB == 47 {
		cA = aW
		goto aD
	}
	if cB != 0 {
		goto aE
	}
	cC = 16897137
aF:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC
	aY = y
	goto o
aA:
	d6 = *(*int32)(unsafe.Add(a, _consts[98]))
	aV = cs
	F = -1
	G = cp
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = d6 + aV<<3
	ac = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	m.StepsLeft = b - 1
	x = Fn6046(m, ac)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(F != -1)&base.B2i32(uint32(x) <= uint32(G)) != 0 {
		y = F
		H = G
		goto p
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(x == 0)&base.B2i32(cu != 47) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	d7 = Fn5854(m, w, ac, x)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		y = F
		H = G
		goto p
	}
	if x != 0 {
		goto aH
	}
	cx = cu
aI:
	cy = cx & 255
	if cy == 47 {
		goto v
	}
	if cy != 0 {
		y = F
		H = G
		goto p
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ac
	ea = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	y = ea
	H = x
p:
	cz = aV - 1
	if cz != 0 {
		aV = cz
		F = y
		G = H
		goto aG
	}
	if y != -1 {
		goto aC
	}
	goto aB
aH:
	ad = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(ac-1)))))
	if d8 != 47 {
		cw = ad
		goto aK
	}
	cv = ad - 1
	if cv != 0 {
		ad = cv
		goto aJ
	}
	cw = 0
aK:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(w+cw))))
	cx = d9
	goto aI
aE:
	cC = aW
	goto aF
H:
	if ae != -1 {
		cD = ae
		goto J
	}
	J = -1
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[30])) = 48
	J = -1
	goto d
K:
	eo = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h&3 == 0 {
		z = h
		goto k
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ep == 0 {
		goto aL
	}
	af = h + 1
	if af&3 == 0 {
		z = af
		goto k
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eq == 0 {
		I = af
		goto l
	}
	ag = h + 2
	if ag&3 == 0 {
		z = ag
		goto k
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if er == 0 {
		I = ag
		goto l
	}
	cE = 3
	ah = h + cE
	if ah&cE == 0 {
		z = ah
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if es == 0 {
		I = ah
		goto l
	}
	a0 = h + 4
	if a0&3 != 0 {
		I = a0
		goto l
	}
	z = a0
k:
	cF = z - 5
	cG = z - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 4
	cI = cF + cH
	a1 = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = a1
		goto aM
	}
	cL = cI
	a2 = a1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = 1
	cN = cL + cM
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if et != 0 {
		cL = cN
		a2 = a2 + cM
		goto aN
	}
	I = cN
l:
	cO = I - h
aO:
	a3 = cO + 1
	if uint32(a3) <= uint32(eo) {
		goto aP
	}
	if an == 0 {
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	a4 = Fn6055(m, ev, a3)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	ew = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = ew
	i = a4
aS:
	if (f^i)&3 != 0 {
		goto aT
	}
	if f&3 == 0 {
		p = f
		A = i
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cP)
	if cP == 0 {
		goto c
	}
	cQ = 1
	cR = i + cQ
	a5 = f + cQ
	if a5&3 == 0 {
		goto aU
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cS)
	if cS == 0 {
		goto c
	}
	cT = 2
	cU = i + cT
	a6 = f + cT
	if a6&3 == 0 {
		goto aV
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cV)
	if cV == 0 {
		goto c
	}
	a7 = 3
	cW = i + a7
	a8 = f + a7
	if a8&a7 == 0 {
		goto aW
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cX)
	if cX == 0 {
		goto c
	}
	cY = 4
	p = f + cY
	A = i + cY
m:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	cZ = -2139062144
	if (16843008-ai|ai)&cZ != cZ {
		bb = p
		ak = ai
		al = A
		goto w
	}
	c0 = p
	c1 = ai
	a9 = A
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c1
	c2 = 4
	c3 = a9 + c2
	ba = c0 + c2
	aj = *(*int32)(unsafe.Add(a, uint32(ba)))
	c4 = -2139062144
	if (16843008-aj|aj)&c4 == c4 {
		c0 = ba
		c1 = aj
		a9 = c3
		goto aX
	}
	bb = ba
	ak = aj
	al = c3
w:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto c
	}
	bc = bb + 1
	c5 = al
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 1
	c7 = c5 + c6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	if c8 != 0 {
		bc = bc + c6
		c5 = c7
		goto aY
	}
c:
	goto L
aL:
	cO = 0
	goto aO
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	f = h
	i = eu
	goto aS
aQ:
	*(*int32)(unsafe.Add(a, _consts[30])) = 68
	J = -1
	goto d
aR:
	*(*int32)(unsafe.Add(a, _consts[30])) = 48
	J = -1
	goto d
aT:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bb = f
	ak = ex
	al = i
	goto w
aU:
	p = a5
	A = cR
	goto m
aV:
	p = a6
	A = cU
	goto m
aW:
	p = a8
	A = cW
	goto m
M:
	m.G0 = r + 16
	m.StepsLeft = b
	return J
}
func Fn5948(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var y, e, b, a1, k, X, f, l, z, Y, n, Z, A, B, C, aa int32
	var ab, ac, D, ad, c, a2, ae, h, i, E, F, af, ag, ah, G, ai int32
	var aj, H, I, J, K, a3, ak, al, a4, o, p, am, q, a5, an, ao int32
	var a6, ap, d, aq, ar, r, as, a7, s, L, at, a8, t, N, au, a9 int32
	var u, av, g, aw, O, ax, ay, az, P, aA, v, aB, ba, Q, aC, aD int32
	var aE, aF, aG, w, bb, aH, aI, bc, aJ, R int32
	var aK, x, S, aL, aM, T, aN, bd, be, bf, aO, aP, aQ, bg, aR, aS int64
	var aT, aU, U, aV, V, aW, aX, W, aY, aZ, bh, bi, bj, bk, bl, bm int64
	var a0 int64
	y = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	a1 = m.G0
	k = a1 - 16
	m.G0 = k
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	X = 12
	f = k + X
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(X) <= uint32(l) {
		goto f
	}
	A = l
	x = aK
g:
	if uint64(x-2) <= 136 {
		goto h
	}
	S = x - 100
	aL = 400
	aM = base.I64_div_s(S, aL)
	T = S - aM*aL
	ad = base.I32_wrap_i64(T)
	if T < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	E = y
	F = 1
l:
	if f != 0 {
		G = F
		ai = E
		aj = y
		goto a
	}
	H = F
	I = E
	J = y
b:
	aN = S*31536000 + base.I64_extend_i32_s(J+(I*24+(base.I32_wrap_i64(T>>63)+base.I32_wrap_i64(aM))*97)-H)*86400 + 946771200
m:
	K = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[99])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 != 0 {
		goto n
	}
	ak = K
o:
	if 1 < A {
		goto p
	}
	al = K
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	be = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	am = e + -52
	q = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if am != 0 {
		goto v
	}
w:
	if q != 0 {
		goto x
	}
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != a6 {
		goto z
	}
	aO = 0
A:
	if 0 <= ao {
		goto B
	}
	aP = 0
C:
	aQ = bf + (aN + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a4-1)*86400 + bd*3600 + be*60) - (aP + base.I64_extend_i32_s(an))
	ap = e + -52
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if ap != 0 {
		goto H
	}
I:
	if q != 0 {
		goto J
	}
K:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aR = aQ + bg
	d = e + -48
	aq = -1
	if uint64(aR-67908586878892801) < 18310926899920143615 {
		R = aq
		goto c
	}
	aS = aR - 951868800
	aT = 86400
	aU = base.I64_div_s(aS, aT)
	U = aS - aU*aT
	aV = 63
	V = U>>(uint(aV)%64) + aU
	aW = 146097
	aX = base.I64_div_s(V, aW)
	W = V - aX*aW
	ar = base.I32_wrap_i64(W)
	if W < 0 {
		goto L
	}
	r = ar
M:
	as = 36524
	a7 = base.I32_div_u_s(r, as)
	if uint32(r-146096) < uint32(as) {
		goto N
	}
	s = a7
O:
	L = s*-36524 + r
	at = 1461
	a8 = base.I32_div_s(L, at)
	if uint32(L-36525) < uint32(at) {
		goto P
	}
	t = a8
Q:
	N = t*-1461 + L
	au = 365
	a9 = base.I32_div_s(N, au)
	if uint32(N-1460) < uint32(au) {
		goto R
	}
	u = a9
S:
	av = 31
	aY = base.I64_rem_s(V+3, int64(7))
	g = u*-365 + N
	aw = 0
	if av <= g {
		goto T
	}
	v = aw
	aB = g
U:
	ba = base.B2i32(9 < uint32(v))
	aZ = (W>>(uint(aV)%64)+aX)*400 + base.I64_extend_i32_s(t<<2+s*100+u) + base.I64_extend_i32_u(ba)
	if uint64(aZ-2147483548) < 18446744069414584320 {
		R = aq
		goto c
	}
	Q = 0
	aC = 306
	if g < aC {
		goto V
	}
	aD = g - aC
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	aE = base.I32_wrap_i64(aY)
	if aY < 0 {
		goto X
	}
	aF = aE
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB + 1
	aG = base.I32_wrap_i64(U)
	if U < 0 {
		goto Z
	}
	w = aG
aa:
	bb = base.I32_div_u_s(w, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aZ) + 100
	aH = 60
	aI = base.I32_div_u_s(w, aH)
	bc = base.I32_rem_u_s(aI, aH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	if 9 < uint32(v) {
		goto ab
	}
	aJ = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ + v
	*(*int32)(unsafe.Add(a, uint32(d))) = w - aI*60
	R = 0
c:
	if 0 <= R {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 61
	a0 = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return a0
f:
	z = 12
	Y = base.I32_div_s(l, z)
	n = l - Y*z
	if n < 0 {
		goto af
	}
	Z = n
ag:
	A = Z
	x = base.I64_extend_i32_s(Y+n>>31) + aK
	goto g
af:
	Z = n + z
	goto ag
h:
	B = base.I32_wrap_i64(x)
	C = (B - 68) >> 2
	if B&3 == 0 {
		goto ah
	}
	if f == 0 {
		D = C
		goto d
	}
	ab = C
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	D = ab
d:
	aN = base.I64_extend_i32_s(B*31536000 + D*86400 + 2087447296)
	goto m
ah:
	aa = C - 1
	if f == 0 {
		D = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = G
	I = ai
	J = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		H = ah
		I = h
		J = af
		goto b
	}
	G = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a2 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a2
	i = ae
e:
	if i != 0 {
		goto aj
	}
	E = h
	F = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = K + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = 17811126
	goto y
z:
	aO = base.I64_extend_i32_s(a5 - an)
	goto A
B:
	aP = aO
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = 17811126
	goto K
L:
	r = ar + 146097
	goto M
N:
	s = 3
	goto O
P:
	t = 24
	goto Q
R:
	u = 3
	goto S
T:
	O = aw
	ax = g
	ay = av
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	az = O + 1
	P = ax - ay
	aA = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[100]))))
	if aA <= P {
		O = az
		ax = P
		ay = aA
		goto an
	}
	v = az
	aB = P
	goto U
V:
	aD = g + base.B2i32(u == Q)&(base.B2i32(s == Q)|base.B2i32(t != Q)) + 59
	goto W
X:
	aF = aE + 7
	goto Y
Z:
	w = aG + 86400
	goto aa
ab:
	aJ = -10
	goto ac
ad:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	a0 = aQ
	goto ae
}
func Fn5974(m *base.Module, l0 int32, l1 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, d, a, D, E, o, p, ae, af, ag, F, G, H, ah, ai, h float64
	var r, aj, ak, al, am, an, s, I, t, J, i, K, L, N, O, P float64
	var e, q, ao, ap, aq, Q, R, S, ar, as, j, u, at, au, av, aw float64
	var ax, v, T, w, U, k, V, W, X, Y, Z, f float64
	var x, y, ay, z, A, B, az, C int64
	var l, aa, ab, n, ac, ad int32
	g = base.F64_abs(l1)
	if uint32(l0) <= 1072955391 {
		goto e
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if uint32(l0) <= 1074191212 {
		goto f
	}
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
g:
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & 9223372032559808512)
	p = base.F64_add(base.F64_mul(base.F64_sub(o, g), base.F64_add(g, o)), base.F64_div(D, base.F64_add(base.F64_mul(a, E), float64(1))))
	x = base.I64_reinterpret_f64(p)
	l = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(l-969) < 63 {
		goto h
	}
	if uint32(l) < 969 {
		goto i
	}
	if uint32(l) < 1033 {
		aa = 0
		goto c
	}
	if x == -4503599627370496 {
		goto j
	}
	if l == 2047 {
		goto k
	}
	if x < 0 {
		goto l
	}
	m.StepsLeft = c - 1
	af = Fn5977(m, 0)
	b = m.M
	c = m.StepsLeft
	e = af
a:
	q = base.F64_sub(float64(-0.5625), base.F64_mul(o, o))
	A = base.I64_reinterpret_f64(q)
	n = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if uint32(n-969) < 63 {
		goto m
	}
	if uint32(n) < 969 {
		goto n
	}
	if uint32(n) < 1033 {
		ac = 0
		goto d
	}
	if A == -4503599627370496 {
		goto o
	}
	if n == 2047 {
		goto p
	}
	if A < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	ap = Fn5977(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ap
b:
	m.StepsLeft = c
	return base.F64_div(base.F64_mul(e, f), g)
e:
	d = base.F64_add(g, float64(-1))
	m.StepsLeft = c
	return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
f:
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	goto g
c:
	ag = *(*float64)(unsafe.Add(b, _consts[101]))
	F = *(*float64)(unsafe.Add(b, _consts[102]))
	G = base.F64_add(base.F64_mul(p, ag), F)
	H = base.F64_sub(G, F)
	ah = *(*float64)(unsafe.Add(b, _consts[103]))
	ai = *(*float64)(unsafe.Add(b, _consts[104]))
	h = base.F64_add(base.F64_mul(H, ah), base.F64_add(base.F64_mul(H, ai), p))
	r = base.F64_mul(h, h)
	aj = *(*float64)(unsafe.Add(b, _consts[105]))
	ak = *(*float64)(unsafe.Add(b, _consts[106]))
	al = *(*float64)(unsafe.Add(b, _consts[107]))
	am = *(*float64)(unsafe.Add(b, _consts[108]))
	y = base.I64_reinterpret_f64(G)
	ab = base.I32_wrap_i64(y) << 4 & 2032
	an = *(*float64)(unsafe.Add(b, uint32(ab)+uint32(_consts[109])))
	s = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(h, aj), ak)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(h, al), am)), base.F64_add(an, h)))
	ay = *(*int64)(unsafe.Add(b, uint32(ab)+uint32(_consts[110])))
	z = ay + y<<45
	if aa == 0 {
		goto r
	}
	P = base.F64_reinterpret_i64(z)
	e = base.F64_add(base.F64_mul(P, s), P)
	goto a
h:
	aa = l
	goto c
i:
	e = float64(1)
	goto a
j:
	e = float64(0)
	goto a
k:
	e = base.F64_add(p, float64(1))
	goto a
l:
	m.StepsLeft = c - 1
	ae = Fn5976(m, 0)
	b = m.M
	c = m.StepsLeft
	e = ae
	goto a
r:
	if y&2147483648 == 0 {
		goto s
	}
	t = base.F64_reinterpret_i64(z + 4602678819172646912)
	J = base.F64_mul(t, s)
	i = base.F64_add(J, t)
	if base.F64_lt(i, float64(1)) != 0 {
		goto t
	}
	N = i
u:
	O = base.F64_mul(N, float64(2.2250738585072014e-308))
v:
	e = O
	goto a
s:
	I = base.F64_reinterpret_i64(z - 4544132024016830464)
	O = base.F64_mul(base.F64_add(base.F64_mul(I, s), I), float64(5.486124068793689e+303))
	goto v
t:
	K = float64(1)
	L = base.F64_add(i, K)
	N = base.F64_add(base.F64_add(L, base.F64_add(base.F64_add(J, base.F64_sub(t, i)), base.F64_add(i, base.F64_sub(K, L)))), float64(-1))
	goto u
d:
	aq = *(*float64)(unsafe.Add(b, _consts[101]))
	Q = *(*float64)(unsafe.Add(b, _consts[102]))
	R = base.F64_add(base.F64_mul(q, aq), Q)
	S = base.F64_sub(R, Q)
	ar = *(*float64)(unsafe.Add(b, _consts[103]))
	as = *(*float64)(unsafe.Add(b, _consts[104]))
	j = base.F64_add(base.F64_mul(S, ar), base.F64_add(base.F64_mul(S, as), q))
	u = base.F64_mul(j, j)
	at = *(*float64)(unsafe.Add(b, _consts[105]))
	au = *(*float64)(unsafe.Add(b, _consts[106]))
	av = *(*float64)(unsafe.Add(b, _consts[107]))
	aw = *(*float64)(unsafe.Add(b, _consts[108]))
	B = base.I64_reinterpret_f64(R)
	ad = base.I32_wrap_i64(B) << 4 & 2032
	ax = *(*float64)(unsafe.Add(b, uint32(ad)+uint32(_consts[109])))
	v = base.F64_add(base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(j, at), au)), base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(j, av), aw)), base.F64_add(ax, j)))
	az = *(*int64)(unsafe.Add(b, uint32(ad)+uint32(_consts[110])))
	C = az + B<<45
	if ac == 0 {
		goto w
	}
	Z = base.F64_reinterpret_i64(C)
	f = base.F64_add(base.F64_mul(Z, v), Z)
	goto b
m:
	ac = n
	goto d
n:
	f = float64(1)
	goto b
o:
	f = float64(0)
	goto b
p:
	f = base.F64_add(q, float64(1))
	goto b
q:
	m.StepsLeft = c - 1
	ao = Fn5976(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ao
	goto b
w:
	if B&2147483648 == 0 {
		goto x
	}
	w = base.F64_reinterpret_i64(C + 4602678819172646912)
	U = base.F64_mul(w, v)
	k = base.F64_add(U, w)
	if base.F64_lt(k, float64(1)) != 0 {
		goto y
	}
	X = k
z:
	Y = base.F64_mul(X, float64(2.2250738585072014e-308))
A:
	f = Y
	goto b
x:
	T = base.F64_reinterpret_i64(C - 4544132024016830464)
	Y = base.F64_mul(base.F64_add(base.F64_mul(T, v), T), float64(5.486124068793689e+303))
	goto A
y:
	V = float64(1)
	W = base.F64_add(k, V)
	X = base.F64_add(base.F64_add(W, base.F64_add(base.F64_add(U, base.F64_sub(w, k)), base.F64_add(k, base.F64_sub(V, W)))), float64(-1))
	goto z
}
func Fn5979(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	f = float64(-1.9082149292705877e-10)
	i = -1
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	j = base.F64_sub(base.F64_sub(g, p), f)
	b = i
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	j = float64(0)
	b = 0
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	i = n
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	f = float64(1.9082149292705877e-10)
	i = 1
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
