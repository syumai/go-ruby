package p69

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p59"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bY, bZ, b0, b1, b2, k, b3, b4, b5, b6, b7, b8, b9, f, B int32
	var aS, C, aT, l, D, ca, cb, cc, cd, ce, cf, cg, h, ch, ci, aU int32
	var T, d, cj, aV, aW, ck, aX, aY, U, am, w, cl, E, aZ, an, ao int32
	var ap, cm, a0, cn, co, a1, F, cp, a2, cq, e, a3, cr, a4, aq, cs int32
	var ct, ar, a5, cu, b, as, G, x, cv, cw, at, V, cx, cy, W, X int32
	var cz, cA, a6, cB, au, cC, cD, a7, Y, Z, a8, cE, a9, ba, cF, cG int32
	var bb, bc, bd, av, aa, aw, be, cH, cI, bf, cJ, bg, cK, bh, bi, cL int32
	var ax, bj, ab, H, ac, y, cM, cN, cO, ay, cP, bk, az, aA, ad, aB int32
	var cQ, cR, bl, z, I, J, K, L, N, cS, cT, cU, bm, aC, aD, aE int32
	var aF, aG, cV, cW, ae, cX, cY, cZ, bn, A, aH, bo, bp, bq, c0, c1 int32
	var br, c2, bs, bt, bu, af, g, i, O, ag, aI, c3, aJ, c4, P, c5 int32
	var aK, ah, ai, c6, bv, c7, Q, aj, c8, c9, ak, da, db, dc, bw, dd int32
	var de, bx, by, bz, bA, df, bB, aL, aM, al, dg, dh, di, bC, bD, bE int32
	var bF, bG, bH, bI, aN, dj, bJ, bK, bL, bM, bN, aO, bO, dk, aP, dl int32
	var dm, dn, do, dp, bP, dq, dr, R, bQ, ds, dt, du, dv, dw, dx, dy int32
	var aQ, dz, dA, bR, S, bS, dB, dC, bT, dD, dE, dF, dG, aR, dH, bU int32
	var dI, dJ, bV, bW, dK, dL, dM, dN, dO, dP, bX, dQ, dR, dS, dT, dU int32
	var n, o, p, q, r, s, t, u, dV, dW, dX, dY, dZ, d0, v, d1 int32
	var d2, d3 int32
	j = 0
	bY = m.G1
	if bY == 2 {
		goto e
	}
	f = l0
	B = j
	aS = j
	C = j
	aT = j
	l = j
	D = j
f:
	ca = m.G1
	if ca == 2 {
		goto g
	}
	h = j
h:
	ch = m.G1
	if ch == 0 {
		goto i
	}
	T = aS
	d = aT
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	U = B
	am = T
	w = C
l:
	cl = m.G1
	if cl == 0 {
		goto m
	}
	ao = am
	ap = D
n:
	cm = m.G1
	a0 = 0
	if base.B2i32(cm == a0)|base.B2i32(h == a0) != 0 {
		goto o
	}
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	a1 = ao
	F = ap
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	b = U
	as = a1
	G = w
	x = l
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	at = as
	V = F
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	W = at
	X = V
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	au = x
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	a7 = W
B:
	Y = a7
	Z = au
	a8 = X
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	bb = Y
	bc = G
	bd = a8
E:
	av = bb
	aa = bc
	aw = Z
	be = bd
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	ab = f
	H = av
	ac = aa
	y = be
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	ay = ab
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	z = ay
	I = b
	J = H
	K = ac
	L = aw
	N = y
b:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	cU = m.G1
	if cU == 0 {
		goto N
	}
	bm = z
	aC = I
	aD = J
	aE = K
	aF = L
	aG = N
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	ae = bm
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bn = ae
	A = aC
	aH = aD
	bo = aE
	bp = aF
	bq = aG
U:
	c0 = m.G1
	if c0 != 0 {
		goto V
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+364))
	br = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(A)+364)) = c1 + (br - aH)
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	bs = br
	bt = c2
	bu = 0
W:
	af = bs
	g = A
	i = bt
	O = bp
	ag = bq
	aI = bu
X:
	c3 = m.G1
	if c3 == 0 {
		goto Y
	}
	aJ = aI
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
	Q = af
	aj = aJ
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	ak = aj
ad:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
	bw = Q
af:
	dd = m.G1
	if dd == 0 {
		goto ag
	}
	bx = O
ah:
	by = bw
	bz = ak
	bA = bx
ai:
	df = m.G1
	if df == 0 {
		goto aj
	}
ak:
	aL = by
	aM = bz
	al = bA
al:
	dg = m.G1
	if dg != 0 {
		goto am
	}
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+381)) = uint8(dh)
	if al != 0 {
		bJ = aL
		bK = g
		bL = aM
		bM = i
		bN = d
		aO = al
		bO = ag
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 28
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+380)))
	if di != 0 {
		goto ao
	}
	bC = 0
ap:
	bD = bC
aq:
	bE = g
	bF = aM
	bG = i
	bH = al
	bI = ag
	aN = bD
ar:
	dj = m.G1
	if dj == 0 {
		goto as
	}
	bJ = aN
	bK = bE
	bL = bF
	bM = bG
	bN = d
	aO = bH
	bO = bI
an:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 6) != 0 {
		goto at
	}
au:
	dU = m.G1
	if dU == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f = b3
	B = b4
	aS = b5
	C = b6
	aT = b7
	l = b9
	D = b8
	goto f
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = u
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	m.StepsLeft = c
	return 0
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto h
i:
	ci = m.G0
	aU = ci - 32
	m.G0 = aU
	T = base.B2i32(f == 0)
	d = aU
	goto j
k:
	if T != 0 {
		z = f
		I = B
		J = T
		K = C
		L = l
		N = D
		goto b
	}
	aV = f & 3
	if aV != 0 {
		z = f
		I = B
		J = aV
		K = C
		L = l
		N = D
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = base.B2i32(aW&31 != 12)
	if aW&31 != 12 {
		z = f
		I = B
		J = ck
		K = C
		L = l
		N = D
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = aX & -2
	U = aY
	am = aY
	w = aX
	goto l
m:
	E = am
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = base.B2i32(E == 17159216)
	if E == 17159216 {
		a1 = E
		F = aZ
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if an != 0 {
		E = an
		goto aw
	}
	ao = an
	ap = aZ
	goto n
o:
	m.StepsLeft = c - 1
	Fn2295(m, U, 17159216)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = f
		o = U
		p = ao
		q = w
		r = d
		s = l
		t = ap
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a2 = f + 20
	if w&1 == 0 {
		goto ax
	}
	e = a2
ay:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+381)))
	cr = base.B2i32(a3 == 1)
	if a3 == 1 {
		bm = f
		aC = e
		aD = cr
		aE = w
		aF = l
		aG = F
		goto O
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+381)) = uint8(a4)
	aq = e + 344
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e + 328
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+380)))
	if cs == a4 {
		goto az
	}
aA:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if ar == 0 {
		goto aB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+352))
	b = e
	as = ar
	G = cu
	x = aq
	goto t
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = cq
	goto ay
az:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(e)+364)) = 0
	goto aA
aB:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+381)) = uint8(a5)
	bE = e
	bF = ar
	bG = w
	bH = aq
	bI = F
	aN = a5
	goto ar
u:
	if G != 0 {
		av = as
		aa = G
		aw = x
		be = F
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+348))
	at = 0
	V = cw
	goto v
w:
	if V != 0 {
		Y = at
		Z = x
		a8 = V
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = b + 48
	X = cy
	goto x
y:
	m.StepsLeft = c - 1
	cA = Fn89(m, x, X, W)
	a = m.M
	c = m.StepsLeft
	a6 = 1
	cB = m.G1
	if cB == a6 {
		n = f
		o = b
		p = W
		q = G
		r = d
		s = x
		t = X
		u = a6
		goto a
	}
	au = cA
	goto z
A:
	cD = *(*int32)(unsafe.Add(a, uint32(au)+8))
	a7 = cD
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ba = a9 + Y<<4
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 12884901888
	cF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bb = cG
	bc = cF
	bd = a9
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	cI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	bf = cI + aa<<4 - 12
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cJ == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bi != 0 {
		goto aE
	}
	bj = aa
aF:
	ab = d + 12
	H = bh
	ac = bj
	y = d + 16
	goto H
aC:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 3
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cK - 1
	goto aD
aE:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+372))
	ax = cL + bh
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bi + ax
	bj = ax
	goto aF
I:
	m.StepsLeft = c - 1
	cN = Fn2424(m, 66, y, ab)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		n = ab
		o = b
		p = H
		q = ac
		r = d
		s = aw
		t = y
		u = 2
		goto a
	}
	ay = cN
	goto J
K:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bk
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = az | ay
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(base.B2i32(aA != bk))
	if aA != 0 {
		bn = aA
		A = b
		aH = H
		bo = ac
		bp = az
		bq = y
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aB != 0 {
		goto aG
	}
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cR + (ad - H)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = ad
	g = b
	i = bl
	O = az
	ag = y
	aI = bl - ad
	goto X
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aB - ad
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cQ - aB
	goto aH
L:
	m.StepsLeft = c - 1
	Fn2296(m, z, 16817952)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = z
		o = I
		p = J
		q = K
		r = d
		s = L
		t = N
		u = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = cW
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2269(m, ae, 16779831, 0)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = ae
		o = aC
		p = aD
		q = aE
		r = d
		s = aF
		t = aG
		u = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = bn
	bt = bo
	bu = aH
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = aI
	aJ = base.B2i32(uint32(i) <= uint32(af))
	goto Z
aa:
	if aJ == 0 {
		goto aI
	}
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+360))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	Q = bv
	aj = c7 & 8
	goto ab
aI:
	P = af
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aK = c5 - 9
	if 23 < uint32(aK) {
		ai = P
		goto c
	}
	if int32(1)<<(uint(aK)%32)&8388627 == 0 {
		ai = P
		goto c
	}
	ah = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ah
	if uint32(ah) < uint32(i) {
		P = ah
		goto aK
	}
	ai = ah
c:
	c6 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		aL = c6
		aM = aK
		al = O
		goto al
	}
	goto aJ
ac:
	if aj != 0 {
		by = Q
		bz = aj
		bA = O
		goto ai
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = c9
	goto ad
ae:
	m.StepsLeft = c - 1
	db = Fn5872(m, Q, ak)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		n = Q
		o = g
		p = ak
		q = i
		r = d
		s = O
		t = ag
		u = 5
		goto a
	}
	bw = db
	goto af
ag:
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = de
	goto ah
aj:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = bB
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	goto ak
am:
	bD = aL
	goto aq
ao:
	bC = 6
	goto ap
as:
	m.G0 = d + 32
	m.StepsLeft = c
	return aN
at:
	aP = 0
	dl = m.G1
	if dl == 2 {
		goto aL
	}
	R = aO
	bQ = aP
aM:
	ds = m.G1
	if ds == 2 {
		goto aN
	}
	aQ = aP
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	S = bQ
	bS = aP
aQ:
	dB = m.G1
	if dB == 0 {
		goto aR
	}
aS:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(aQ == bT) != 0 {
		goto aT
	}
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	aR = S
aY:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aQ == 1) != 0 {
		goto aZ
	}
a0:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
a2:
	dT = m.G1
	if dT == 1 {
		n = bJ
		o = bK
		p = bL
		q = bM
		r = bN
		s = aO
		t = bO
		u = 6
		goto a
	}
	goto au
aL:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	R = dq
	bQ = dr
	goto aM
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bW
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = R
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto a2
aN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto aO
aP:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	S = bR
	bS = base.B2i32(4294967287 < uint32(R-9))
	goto aQ
aR:
	if bS != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn2289(m, 16882316, S)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bV = S
		bW = 0
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = c - 1
	dG = Fn2403(m)
	a = m.M
	c = m.StepsLeft
	aR = dG
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn2418(m, aR, R)
	a = m.M
	c = m.StepsLeft
	bU = 1
	dI = m.G1
	if dI == bU {
		bV = aR
		bW = bU
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cB, cC, cD, cE, cF, p, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, i, K, bU, aM, aN, bV, aO, be, d, e, cQ, cR, cS, cT, cU int32
	var cV, cW, q, cX, cY, bW, an, j, cZ, c0, bf, bX, c1, c2, c3, c4 int32
	var c, aP, l, aQ, f, g, c5, bY, c6, c7, bg, c8, aR, c9, da, aS int32
	var aT, db, dc, bZ, dd, aU, de, df, aV, aW, dg, dh, di, aX, dj, b0 int32
	var aY, aZ, r, dk, dl, dm, dn, b1, s, do, b2, a0, ao, dp, dq, dr int32
	var ds, b3, n, dt, b4, du, dv, dw, dx, dy, bh, dz, dA, h, b5, dB int32
	var dC, dD, dE, dF, dG, dH, Q, dI, bi, dJ, dK, b6, b7, bj, dL, b8 int32
	var dM, dN, b9, dO, dP, R, dQ, dR, ca, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, cb, d1, d2, cc, d3, ap, aq, d4, d5, d6, d7, d8, d9, bk int32
	var ea, eb, ec, ed, ee, a1, ef, cd, ce, cf, bl, bm, eg, ar, eh, ei int32
	var ej, ek, el, as, em, en, eo, ep, eq, at, S, cg, ch, bn, er, es int32
	var et, eu, ev, ew, ex, a2, ey, ez, ci, eA, eB, bo, L, eC, a3, eD int32
	var cj, eE, eF, a4, eG, eH, a5, eI, eJ, ck, eK, bp, eL, eM, eN, bq int32
	var br, bs, eO, cl, eP, eQ, eR, bt, bu, bv, bw, bx, eS, eT, eU, eV int32
	var eW, eX, au, eY, eZ, e0, e1, e2, by, e3, a6, e4, av, e5, e6, cm int32
	var e7, e8, bz, e9, bA, cn, fa, a7, a8, co, cp, cq, a9, aw, fb, fc int32
	var N, ax, fd, fe, ff, ba, ay, bb, fg, fh, cr, cs, T, U, ct, cu int32
	var bB, bC, fi, V, W, X, Y, Z, aa, fj, fk, fl, bc, fm, cv, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, fn, cw, ab, ac, O, ad, ae, af int32
	var ag, ah, ai, fo, bd, bD, bE, bF, bG, bH, bI, bJ, bK, fp, fq, fr int32
	var v, w, x, y, z, A, B, C, D, E, fs, ft, fu, fv, fw, fx int32
	var t, fy, fz, fA int32
	var cx, fB, fC, o, k, fD, P, fE, fF, bL, bM, fG, bN, bO, cy, fH float64
	var aI, aj, F, aJ, bP, bQ, cz, G, bR, aK, fI, fJ, fK, cA, u, ak float64
	var aL, al, am, bS, bT, H, I float64
	_ = eP
	J = 0
	cx = float64(0)
	cB = m.G1
	if cB == 2 {
		goto n
	}
	i = l0
	K = l1
	bU = l2
	aM = J
	aN = J
	bV = J
	aO = J
	be = J
	d = J
	e = J
	o = cx
	k = cx
o:
	cQ = m.G1
	if cQ == 2 {
		goto p
	}
	q = J
q:
	cX = m.G1
	if cX == 0 {
		goto r
	}
	an = bU
	j = bV
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	c = K
	aP = an
	l = aM
	aQ = aN
	f = aO
	g = be
u:
	c5 = m.G1
	bY = 0
	if base.B2i32(c5 == bY)|base.B2i32(q == bY) != 0 {
		goto v
	}
	bg = aQ
w:
	c8 = m.G1
	if c8 != 0 {
		goto x
	}
	aR = base.B2i32(bg&-3 == 0)
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	aS = aP
	aT = aR
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
	aU = aT
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aV = aS
	aW = aU
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	aX = aW
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aY = i
	aZ = aV
	r = aX
I:
	dk = m.G1
	if dk|aY != 0 {
		goto J
	}
	s = l >> 1
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	a0 = aZ
	ao = l
M:
	dp = m.G1
	if dp|a0 != 0 {
		goto N
	}
	n = f >> 1
O:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(q == 5) != 0 {
		goto P
	}
	F = o
Q:
	ee = m.G1
	if ee != 0 {
		goto R
	}
	a1 = base.F64_ne(F, F)
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bm = a1
	bQ = k
U:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 6) != 0 {
		goto V
	}
W:
	e2 = m.G1
	if e2 != 0 {
		goto X
	}
	cz = float64(0)
Y:
	by = bm
	G = cz
	bR = bQ
h:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	a6 = by
	aK = bR
aa:
	e4 = m.G1
	if e4 == 0 {
		goto ab
	}
	av = a6
ac:
	e5 = m.G1
	if e5 == 0 {
		goto ad
	}
ae:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(q == 7) != 0 {
		goto af
	}
	bz = av
ag:
	e9 = m.G1
	if e9 == 0 {
		goto ah
	}
	cn = bz
ai:
	fa = m.G1
	if fa == 0 {
		goto aj
	}
	cp = cn
	cq = f
	cA = aK
ak:
	a9 = cp
	aw = cq
	u = cA
f:
	fb = m.G1
	if fb == 0 {
		goto al
	}
	N = a9
	ax = aw
am:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(q == 8) != 0 {
		goto an
	}
ao:
	ff = m.G1
	if ff == 0 {
		goto ap
	}
	bB = N
	bC = ax
	ak = u
i:
	fi = m.G1
	if fi == 0 {
		goto aq
	}
	V = bB
	W = r
	X = bC
	Y = g
	Z = d
	aa = e
ar:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 9) != 0 {
		goto as
	}
	bc = s
at:
	fm = m.G1
	if fm == 0 {
		goto au
	}
	az = bc
	aA = c
	aB = n
	aC = V
	aD = W
	aE = X
	aF = Y
	aG = Z
	aH = aa
	aL = ak
e:
	fn = m.G1
	if fn != 0 {
		goto av
	}
	cw = 0
aw:
	ab = az
	ac = aA
	O = cw
	ad = aC
	ae = aD
	af = aE
	ag = aF
	ah = aG
	ai = aH
	al = G
	am = aL
c:
	fo = m.G1
	if fo == 0 {
		goto ax
	}
	bd = ab
	bD = ac
	bE = O
	bF = ad
	bG = ae
	bH = af
	bI = ag
	bJ = ah
	bK = ai
	bS = al
	bT = am
j:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(q == 10) != 0 {
		goto ay
	}
az:
	fr = m.G1
	if fr == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 56
	cF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fB = *(*float64)(unsafe.Add(a, uint32(p)+28))
	fC = *(*float64)(unsafe.Add(a, uint32(p)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = cG
	K = cP
	bU = cH
	aM = cI
	aN = cJ
	bV = cK
	aO = cL
	be = cM
	d = cN
	e = cO
	o = fB
	k = fC
	goto o
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = E
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(t)+28)) = H
	*(*float64)(unsafe.Add(a, uint32(t)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = D
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 56
	m.StepsLeft = b
	return 0
p:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = cW
	goto q
r:
	cY = m.G0
	bW = cY - 32
	m.G0 = bW
	an = base.B2i32(i < 3)
	j = bW
	goto s
t:
	if an != 0 {
		bd = i
		bD = K
		bE = an
		bF = aM
		bG = aN
		bH = aO
		bI = be
		bJ = d
		bK = e
		bS = o
		bT = k
		goto j
	}
	if i == 3 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bf = c0
	bX = base.B2i32(i == 4)
aC:
	if bX == 0 {
		bd = i
		bD = K
		bE = an
		bF = aM
		bG = aN
		bH = aO
		bI = bf
		bJ = d
		bK = e
		bS = o
		bT = k
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	c = c4
	aP = 0
	l = c2
	aQ = c3
	f = c1
	g = bf
	goto u
aB:
	bf = 2
	bX = 1
	goto aC
v:
	m.StepsLeft = b - 1
	c6 = Fn4349(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		v = i
		w = c
		x = aP
		y = l
		z = aQ
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 0
		goto a
	}
	bg = c6
	goto w
x:
	aR = bg
	goto y
z:
	if aR != 0 {
		ab = i
		ac = c
		O = aP
		ad = l
		ae = aR
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = 0
	aT = da
	goto A
B:
	m.StepsLeft = b - 1
	dc = Fn4349(m, l, aT)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	dd = m.G1
	if dd == bZ {
		v = i
		w = c
		x = aS
		y = l
		z = aT
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = bZ
		goto a
	}
	aU = dc
	goto C
D:
	if aU&-3 == 0 {
		ab = i
		ac = c
		O = aS
		ad = l
		ae = aU
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	aV = 0
	aW = df
	goto E
F:
	m.StepsLeft = b - 1
	dh = Fn4349(m, f, aW)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = i
		w = c
		x = aV
		y = l
		z = aW
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 2
		goto a
	}
	aX = dh
	goto G
H:
	b0 = base.B2i32(aX&-3 == 0)
	if aX&-3 == 0 {
		ab = i
		ac = c
		O = aV
		ad = l
		ae = b0
		af = f
		ag = g
		ah = d
		ai = e
		al = o
		am = k
		goto c
	}
	aY = base.B2i32(l&1 == 0)
	aZ = base.B2i32(i == 3)
	r = b0
	goto I
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(q == 3) != 0 {
		goto aD
	}
	b1 = aY
aE:
	s = b1
	goto K
aD:
	m.StepsLeft = b - 1
	dm = Fn4175(m, l)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		v = aY
		w = c
		x = aZ
		y = l
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 3
		goto a
	}
	b1 = dm
	goto aE
L:
	if aZ != 0 {
		goto aF
	}
	b2 = g
aG:
	a0 = base.B2i32(f&1 == 0)
	ao = b2
	goto M
aF:
	b2 = 4598323
	goto aG
N:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto aH
	}
	b3 = a0
aI:
	n = b3
	goto O
aH:
	m.StepsLeft = b - 1
	dr = Fn4175(m, f)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		v = s
		w = c
		x = a0
		y = ao
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 4
		goto a
	}
	b3 = dr
	goto aI
P:
	b4 = 0
	du = m.G1
	if du == 2 {
		goto aJ
	}
	h = ao
	b5 = b4
	P = float64(0)
aK:
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	Q = b4
aM:
	dI = m.G1
	if dI != 0 {
		goto aN
	}
	bi = base.B2i32(h == 0)
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	bj = bi
aQ:
	dL = m.G1
	b8 = 0
	if base.B2i32(dL == b8)|base.B2i32(Q == b8) != 0 {
		goto aR
	}
aS:
	dN = m.G1
	if dN == 0 {
		goto aT
	}
	b9 = bj
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	R = b9
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
aY:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(Q == 1) != 0 {
		goto aZ
	}
	bL = P
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	bM = bL
a2:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(Q == 2) != 0 {
		goto a3
	}
	bN = bM
a4:
	dW = m.G1
	if dW == 0 {
		goto a5
	}
	bO = bN
a6:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(Q == 3) != 0 {
		goto a7
	}
a8:
	dZ = m.G1
	if dZ == 0 {
		goto a9
	}
	cy = bO
ba:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(Q == 4) != 0 {
		goto bb
	}
	cc = h
bc:
	d3 = m.G1
	if d3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ed = m.G1
	if ed == 1 {
		v = s
		w = c
		x = n
		y = ao
		z = r
		A = f
		B = g
		C = d
		D = e
		H = o
		I = k
		E = 5
		goto a
	}
	F = aj
	goto Q
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bh)))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fD = *(*float64)(unsafe.Add(a, uint32(bh)+8))
	h = dz
	b5 = dA
	P = fD
	goto aK
d:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aq
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = h
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ap
	*(*float64)(unsafe.Add(a, uint32(bk)+8)) = aI
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	aj = float64(0)
	goto b
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	Q = dH
	goto aM
aN:
	bi = b5
	goto aO
aP:
	if bi == 0 {
		goto be
	}
bf:
	b6 = 0
	b7 = base.B2i32(h&1 == b6)
	if b7 == b6 {
		goto bg
	}
	bj = b7
	goto aQ
be:
	dK = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		b9 = dK
		goto aU
	}
	goto bf
bg:
	aj = base.F64_convert_i32_s(h >> 1)
	goto b
aR:
	m.StepsLeft = b - 1
	Fn2312(m, h, 16795536)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ap = bj
		aI = P
		aq = 0
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	R = dP&31 - 4
	goto aW
aX:
	switch R {
	case 0:
		goto bh
	case 1:
		bO = P
		goto a6
	default:
		cy = P
		goto ba
	case 6:
	case 11:
		bM = P
		goto a2
	}
	goto aY
bh:
	fE = *(*float64)(unsafe.Add(a, uint32(h+12)))
	aj = fE
	goto b
aZ:
	m.StepsLeft = b - 1
	fF = Fn1575(m, h)
	a = m.M
	b = m.StepsLeft
	ca = 1
	dS = m.G1
	if dS == ca {
		ap = R
		aI = P
		aq = ca
		goto d
	}
	bL = fF
	goto a0
a1:
	aj = bL
	goto b
a3:
	m.StepsLeft = b - 1
	fG = Fn4389(m, h)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ap = R
		aI = bM
		aq = 2
		goto d
	}
	bN = fG
	goto a4
a5:
	aj = bN
	goto b
a7:
	m.StepsLeft = b - 1
	Fn2312(m, h, 16795536)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		ap = R
		aI = bO
		aq = 3
		goto d
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	cb = 4
	m.StepsLeft = b - 1
	d1 = Fn4368(m, h, cb, 16795536, 3505)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ap = R
		aI = cy
		aq = cb
		goto d
	}
	cc = d1
	goto bc
bd:
	fH = *(*float64)(unsafe.Add(a, uint32(cc+12)))
	aj = fH
	goto b
R:
	a1 = ao
	goto S
T:
	if a1 != 0 {
		bl = a1
		bP = k
		goto k
	}
	aJ = base.F64_abs(F)
	cd = base.F64_eq(aJ, math.Float64frombits(uint64(0x7ff0000000000000)))
	if cd != 0 {
		by = cd
		G = F
		bR = aJ
		goto h
	}
	ce = base.F64_lt(F, float64(2.298874e+06))
	if ce != 0 {
		bl = ce
		bP = aJ
		goto k
	}
	cf = base.B2i32(base.F64_gt(F, float64(2.426355e+06)) == 0)
	if base.F64_gt(F, float64(2.426355e+06)) == 0 {
		by = cf
		G = F
		bR = aJ
		goto h
	}
	bl = cf
	bP = aJ
k:
	bm = bl
	bQ = bP
	goto U
V:
	ar = 0
	eh = m.G1
	if eh == 2 {
		goto bi
	}
	at = 16877686
	S = ar
	cg = ar
	ch = ar
	bn = ar
bj:
	er = m.G1
	if er == 2 {
		goto bk
	}
	a2 = ar
bl:
	ey = m.G1
	if ey == 0 {
		goto bm
	}
	bo = cg
	L = ch
bn:
	eC = m.G1
	if eC == 0 {
		goto bo
	}
	a3 = bo
bp:
	eD = m.G1
	cj = 0
	if base.B2i32(eD == cj)|base.B2i32(a2 == cj) != 0 {
		goto bq
	}
	a4 = a3
br:
	eG = m.G1
	if eG == 0 {
		goto bs
	}
	a5 = bn
bt:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(a2 == 1) != 0 {
		goto bu
	}
	bp = S
bv:
	eL = m.G1
	if eL == 0 {
		goto bw
	}
	bq = at
	br = bp
	bs = a4
bx:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(a2 == 2) != 0 {
		goto by
	}
l:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
m:
	e1 = m.G1
	if e1 == 1 {
		v = s
		w = c
		x = n
		y = bm
		z = r
		A = f
		B = g
		C = d
		D = e
		H = F
		I = bQ
		E = 6
		goto a
	}
	goto W
bi:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	en = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(as)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = em
	S = eq
	cg = en
	ch = eo
	bn = ep
	goto bj
g:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bx
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bt
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bw
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 20
	goto m
bk:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a2 = ex
	goto bl
bm:
	ez = m.G0
	ci = ez - 16
	m.G0 = ci
	m.StepsLeft = b - 1
	eA = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bo = base.B2i32(eB&-3 == 0)
	L = ci
	goto bn
bo:
	if bo != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = S
	a3 = L + 8
	goto bp
bq:
	m.StepsLeft = b - 1
	eE = Fn7102(m, a3)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bt = at
		bu = S
		bv = a3
		bw = bn
		bx = 0
		goto g
	}
	a4 = eE
	goto br
bs:
	eH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a5 = eH
	goto bt
bu:
	m.StepsLeft = b - 1
	eJ = Fn2276(m, 0, a4, a5, at, S)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eK = m.G1
	if eK == ck {
		bt = at
		bu = S
		bv = a4
		bw = a5
		bx = ck
		goto g
	}
	bp = eJ
	goto bv
bw:
	eM = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bp
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = eM
	br = eN
	bs = L + 12
	goto bx
by:
	cl = 1
	m.StepsLeft = b - 1
	eP = Fn6986(m, bq, br, cl, bs)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == cl {
		bt = bq
		bu = br
		bv = bs
		bw = a5
		bx = 2
		goto g
	}
	goto l
bz:
	m.G0 = L + 16
	goto m
X:
	cz = F
	goto Y
Z:
	a6 = base.F64_eq(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
	aK = G
	goto aa
ab:
	if a6 != 0 {
		a9 = a6
		aw = f
		u = aK
		goto f
	}
	av = c & 1
	goto ac
ad:
	if av != 0 {
		cn = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto ae
af:
	cm = 1
	m.StepsLeft = b - 1
	e7 = Fn6899(m, c, 60, cm, j)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == cm {
		v = s
		w = c
		x = n
		y = av
		z = r
		A = f
		B = g
		C = d
		D = e
		H = G
		I = aK
		E = 7
		goto a
	}
	bz = e7
	goto ag
ah:
	if bz != 0 {
		goto bA
	}
	bA = 18621608
bB:
	fI = *(*float64)(unsafe.Add(a, uint32(bA)))
	a9 = bA
	aw = f
	u = fI
	goto f
bA:
	bA = 18621600
	goto bB
aj:
	a7 = c >> 1
	a8 = base.B2i32(1581 < a7)
	if a8 == 0 {
		goto bC
	}
	co = base.B2i32(uint32(a7) < 1931)
	if uint32(a7) < 1931 {
		bB = co
		bC = a8
		ak = aK
		goto i
	}
	fK = *(*float64)(unsafe.Add(a, _consts[5]))
	cp = co
	cq = a8
	cA = fK
	goto ak
bC:
	fJ = *(*float64)(unsafe.Add(a, _consts[6]))
	a9 = a7
	aw = a8
	u = fJ
	goto f
al:
	fc = base.B2i32(base.F64_lt(u, float64(0)) == 0)
	if base.F64_lt(u, float64(0)) == 0 {
		bB = fc
		bC = aw
		ak = u
		goto i
	}
	N = j + 28
	ax = j + 24
	goto am
an:
	m.StepsLeft = b - 1
	Fn344(m, c, float64(-1), N, ax)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		v = s
		w = c
		x = n
		y = N
		z = r
		A = ax
		B = g
		C = d
		D = e
		H = G
		I = u
		E = 8
		goto a
	}
	goto ao
ap:
	if s < 0 {
		goto bD
	}
	ba = s
bE:
	if uint32(ba-13) < 4294967284 {
		az = ba
		aA = c
		aB = n
		aC = N
		aD = r
		aE = ax
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bb = base.I32_rem_s(ay, int32(100))
	if ay&3 == 0 {
		goto bF
	}
bG:
	if ay < 0 {
		goto bH
	}
	fh = base.I32_rem_u_s(ay, int32(400))
	cr = fh
bI:
	cs = base.B2i32(cr == 0)
bJ:
	T = *(*int32)(unsafe.Add(a, uint32(cs*52+ba<<2)+uint32(_consts[7])))
	if n < 0 {
		goto bK
	}
	U = n
bL:
	ct = base.B2i32(U <= 0)
	if U <= 0 {
		az = U
		aA = T
		aB = ct
		aC = N
		aD = r
		aE = bb
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	cu = base.B2i32(T < U)
	if T < U {
		az = cu
		aA = T
		aB = ct
		aC = N
		aD = r
		aE = bb
		aF = g
		aG = d
		aH = e
		aL = u
		goto e
	}
	ab = cu
	ac = T
	O = 6
	ad = N
	ae = r
	af = bb
	ag = g
	ah = d
	ai = e
	al = G
	am = u
	goto c
bD:
	ba = s + 13
	goto bE
bF:
	if bb != 0 {
		cs = 1
		goto bJ
	}
	goto bG
bH:
	fg = base.I32_rem_u_s(ay^-1, int32(400))
	cr = 399 - fg
	goto bI
bK:
	U = n + T + 1
	goto bL
aq:
	V = j + 28
	W = j + 16
	X = j + 24
	Y = j + 20
	Z = j + 12
	aa = j + 8
	goto ar
as:
	m.StepsLeft = b - 1
	fk = Fn345(m, c, s, n, G, V, X, Y, W, Z, aa)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		v = s
		w = c
		x = n
		y = V
		z = W
		A = X
		B = Y
		C = Z
		D = aa
		H = G
		I = ak
		E = 9
		goto a
	}
	bc = fk
	goto at
au:
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		az = cv
		aA = c
		aB = n
		aC = V
		aD = W
		aE = X
		aF = Y
		aG = Z
		aH = aa
		aL = ak
		goto e
	}
	ab = cv
	ac = c
	O = 6
	ad = V
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = aa
	al = G
	am = ak
	goto c
av:
	cw = aB
	goto aw
ax:
	m.G0 = j + 32
	m.StepsLeft = b
	return O
ay:
	m.StepsLeft = b - 1
	Fn6875(m, bd, 3, 4)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		v = bd
		w = bD
		x = bE
		y = bF
		z = bG
		A = bH
		B = bI
		C = bJ
		D = bK
		H = bS
		I = bT
		E = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn249(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bW, bX, bY, bZ, b0, x, b1, b2, b3, b4, b5, b6, l, F, aV int32
	var G, aW, H, b7, b8, b9, ca, cb, cc, cd, d, ce, cf, aX, y, e int32
	var cg, ch, aY, aZ, I, au, r, ci, J, a0, av, aw, ax, cj, a1, ck int32
	var cl, a2, s, cm, a3, a4, cn, a5, c, ay, co, cp, a6, cq, t, cr int32
	var W, cs, a7, a8, az, ct, cu, cv, X, cw, Y, cx, a9, cy, cz, ba int32
	var aA, Z, cA, bb, cB, cC, cD, cE, cF, aB, cG, cH, cI, aa, aC, bc int32
	var cJ, cK, cL, cM, cN, cO, cP, bd, cQ, cR, aD, cS, be, cT, cU, bf int32
	var cV, cW, cX, cY, cZ, c0, c1, aE, c2, c3, c4, bg, c5, u, c6, bh int32
	var ab, z, c7, c8, bi, aF, bj, c9, K, bk, bl, aG, aH, bm, ac, L int32
	var N, da, bn, ad, db, bo, dc, dd, de, df, dg, aI, dh, di, dj, ae int32
	var aJ, bp, dk, dl, dm, dn, do, dp, dq, bq, dr, ds, aK, dt, br, du int32
	var dv, bs, dw, dx, dy, dz, dA, dB, dC, aL, dD, dE, dF, bt, dG, aM int32
	var dH, af, dI, bu, dJ, dK, bv, dL, dM, bw, bx, n, o, dN, aN, ag int32
	var dO, A, dP, B, by, bz, bA, bB, q, C, bC, bD, bE, bF, bG, bH int32
	var dQ, ah, O, P, dR, bI, dS, dT, ai, dU, bJ, aj, p, v, dV, ak int32
	var dW, dX, al, dY, bK, dZ, d0, d1, d2, d3, aO, d4, d5, d6, am, aP int32
	var bL, d7, d8, d9, ea, eb, ec, ed, bM, ee, ef, aQ, eg, bN, eh, ei int32
	var bO, ej, ek, el, em, en, eo, ep, aR, eq, er, es, bP, et, aS, eu int32
	var bQ, ev, ew, Q, ex, bR, ey, ez, eA, aT, eB, an, eC, eD, ao, eE int32
	var bS, eF, eG, bT, ap, aU, eH, eI, bU, eJ, eK, bV, R, S, D, T int32
	var U, eL, V, aq, ar, as, at, eM, eN, eO, f, g, h, i, j, k int32
	var eP, eQ, eR, eS, eT, eU, E, eV, eW, eX int32
	w = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	l = l0
	F = w
	aV = w
	G = w
	aW = w
	H = w
k:
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	d = w
m:
	ce = m.G1
	if ce == 0 {
		goto n
	}
	y = aV
	e = aW
o:
	cg = m.G1
	if cg == 0 {
		goto p
	}
	I = F
	au = y
	r = H
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	aw = au
	ax = G
s:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	a2 = aw
	s = ax
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = l
	ay = a2
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	t = ay
A:
	cr = m.G1
	if cr != 0 {
		goto B
	}
	W = base.B2i32(t < -2142683646)
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	az = W
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	X = t
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	Y = az
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	ba = X
K:
	aA = Y
	Z = ba
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	u = Z
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	ab = aA
	z = r
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	ac = ab
	L = s
	N = z
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ad = ac
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aM = ad
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	af = aM
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	bv = u
Z:
	dL = m.G1
	if dL == 0 {
		goto aa
	}
	bw = N
ab:
	bx = af
	n = bv
	o = bw
ac:
	dN = m.G1
	if dN == 0 {
		goto ad
	}
	aN = bx
	ag = L
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	ah = c
	O = aN
	P = ag
ag:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	ai = ah
ai:
	dU = m.G1
	if ai != 0 {
		goto aj
	}
	bJ = 1
ak:
	if bJ == 0 {
		R = ai
		S = O
		D = n
		T = P
		U = o
		goto b
	}
	aj = ai
	p = O
	v = P
c:
	dV = m.G1
	if dV != 0 {
		goto al
	}
	ak = base.B2i32(p&1 == 0)
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	al = ak
ao:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	aS = al
aq:
	eu = m.G1
	if eu == 0 {
		ap = aS
		aU = v
		goto ar
	}
	bQ = aS
as:
	ev = m.G1
	if ev == 0 {
		goto at
	}
	Q = bQ
au:
	ex = m.G1
	if Q != 0 {
		goto av
	}
	bR = 1
aw:
	if bR != 0 {
		goto ax
	}
	an = Q
ay:
	eC = m.G1
	if eC == 0 {
		goto az
	}
	ao = v
aA:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	bT = an
aC:
	ap = bT
	aU = ao
ar:
	eH = m.G1
	if eH == 0 {
		goto aD
	}
aE:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	bV = n
aG:
	R = ap
	S = p
	D = bV
	T = aU
	U = o
b:
	eL = m.G1
	if eL == 0 {
		goto aH
	}
	V = R
	aq = S
	ar = D
	as = T
	at = U
d:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	l = b1
	F = b2
	aV = b6
	G = b3
	aW = b4
	H = b5
	goto k
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	m.StepsLeft = b
	return 0
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	d = cd
	goto m
n:
	cf = m.G0
	aX = cf - 80
	m.G0 = aX
	y = base.B2i32(l == 0)
	e = aX
	goto o
p:
	if y != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	if l&3 != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if ch&31 != 12 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = aY & -2
	I = aZ
	au = aZ
	r = aY
	goto q
r:
	J = au
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(J == 17161812)
	if J == 17161812 {
		a2 = J
		s = a0
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if av != 0 {
		J = av
		goto aL
	}
	aw = av
	ax = a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn2295(m, I, 17161812)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = l
		g = I
		h = aw
		i = ax
		j = r
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = l + 20
	a4 = r & 1
	if a4 != 0 {
		goto aM
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = cn
aN:
	c = a5
	ay = a4
	goto y
aM:
	a5 = a3
	goto aN
z:
	m.StepsLeft = b - 1
	cp = Fn354(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cq = m.G1
	if cq == a6 {
		f = c
		g = I
		h = ay
		i = s
		j = r
		k = a6
		goto a
	}
	t = cp
	goto A
B:
	W = I
	goto C
D:
	if W != 0 {
		a8 = W
		goto f
	}
	a7 = base.B2i32(t&1 == 0)
	if t&1 == 0 {
		a8 = a7
		goto f
	}
	aA = a7
	Z = t - 4800002
	goto L
f:
	az = a8
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn354(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = az
		h = t
		i = s
		j = r
		k = 2
		goto a
	}
	X = cu
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 4800003
	Y = e - -64
	goto I
J:
	a9 = 1
	m.StepsLeft = b - 1
	cy = Fn6899(m, X, 45, a9, Y)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == a9 {
		f = c
		g = Y
		h = X
		i = s
		j = r
		k = 3
		goto a
	}
	ba = cy
	goto K
M:
	bb = 0
	cB = m.G1
	if cB == 2 {
		goto aO
	}
	aa = Z
	aC = 3
	bc = bb
aP:
	cJ = m.G1
	if cJ == 2 {
		goto aQ
	}
	bd = bb
aR:
	cQ = m.G1
	if cQ == 0 {
		goto aS
	}
	aD = bc
aT:
	cS = m.G1
	be = 0
	if base.B2i32(cS == be)|base.B2i32(bd == be) != 0 {
		goto aU
	}
	bf = aa
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = aA
		h = Z
		i = s
		j = r
		k = 4
		goto a
	}
	u = bg
	goto N
aO:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aB)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = cG
	aC = cH
	bc = cI
	goto aP
aX:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	bg = 0
	goto g
aQ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bd = cP
	goto aR
aS:
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = cR
	goto aT
aU:
	m.StepsLeft = b - 1
	cT = Fn5145(m, aD, aa, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aX
	}
	bf = cT
	goto aV
aW:
	bg = bf
	goto g
O:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(bh&128 == 0)
	z = bh
	goto P
Q:
	if ab != 0 {
		R = c
		S = ab
		D = u
		T = s
		U = z
		goto b
	}
	if z&2 != 0 {
		goto aY
	}
	bi = z | 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = 63
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aF&bj - c9 + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bj*60
	bk = 86400
	if 86399 < uint32(K) {
		goto aZ
	}
	bl = K
a0:
	if K < 0 {
		goto a1
	}
	aG = bl
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = aG
	bm = bi
a3:
	ac = aH
	L = base.B2i32(aH == 0)
	N = bm
	goto R
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = c8
	bm = z
	goto a3
aZ:
	bl = K - bk
	goto a0
a1:
	aG = K + bk
	goto a2
S:
	if L != 0 {
		bx = ac
		n = u
		o = N
		goto ac
	}
	bn = 1
	ad = ac<<(uint(bn)%32) | bn
	goto T
U:
	bo = 0
	dc = m.G1
	if dc == 2 {
		goto a4
	}
	ae = ad
	aJ = 172801
	bp = bo
a5:
	dk = m.G1
	if dk == 2 {
		goto a6
	}
	bq = bo
a7:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	aK = bp
a9:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(bq == br) != 0 {
		goto ba
	}
	bs = ae
bb:
	dw = m.G1
	if dw == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		f = c
		g = ad
		h = u
		i = L
		j = N
		k = 5
		goto a
	}
	aM = bt
	goto V
a4:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aI)))
	di = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ae = dh
	aJ = di
	bp = dj
	goto a5
bd:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bt = 0
	goto h
a6:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bq = dq
	goto a7
a8:
	ds = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = ds
	goto a9
ba:
	m.StepsLeft = b - 1
	du = Fn5145(m, aK, ae, aJ)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto bd
	}
	bs = du
	goto bb
bc:
	bt = bs
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	af = e + 48
	goto X
Y:
	bu = 1
	m.StepsLeft = b - 1
	dJ = Fn6899(m, u, 43, bu, af)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bu {
		f = c
		g = af
		h = u
		i = L
		j = N
		k = 6
		goto a
	}
	bv = dJ
	goto Z
aa:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dM
	goto ab
ad:
	aN = 1
	ag = base.B2i32(o&128 == 0)
	goto ae
af:
	if ag != 0 {
		B = aN
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == 0 {
		B = A
		goto e
	}
	if A&3 != 0 {
		B = A
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	q = A
	C = ag
	bC = dP & 31
be:
	bD = bC - 10
	switch bD {
	case 0:
		aj = bD
		p = q
		v = C
		goto c
	default:
		bH = q
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	dQ = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = e + 32
	O = bH
	P = dQ
	goto ag
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bG = base.B2i32(bF != 1)
	if bF != 1 {
		aj = bG
		p = q
		v = C
		goto c
	}
	R = bG
	S = q
	D = n
	T = C
	U = o
	goto b
bg:
	bE = base.B2i32(2 <= uint32(q))
	if 2 <= uint32(q) {
		aj = bE
		p = q
		v = C
		goto c
	}
	R = bE
	S = q
	D = n
	T = C
	U = o
	goto b
e:
	by = base.I32_rotl(B, int32(31))
	bz = base.B2i32(5 < uint32(by))
	bA = 1
	if bA<<(uint(by)%32)&43 != 0 {
		goto bi
	}
	bB = bA
bj:
	if bB == 0 {
		bH = B
		goto bh
	}
	q = B
	C = bz
	bC = B&1 | 20
	goto be
bi:
	bB = bz
	goto bj
ah:
	bI = 1
	m.StepsLeft = b - 1
	dS = Fn6899(m, O, P, bI, ah)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bI {
		f = ah
		g = O
		h = n
		i = P
		j = o
		k = 7
		goto a
	}
	ai = dS
	goto ai
aj:
	bJ = dU
	goto ak
al:
	ak = aj
	goto am
an:
	if ak != 0 {
		bQ = ak
		goto as
	}
	dX = *(*int32)(unsafe.Add(a, _consts[10]))
	al = dX
	goto ao
ap:
	bK = 0
	dZ = m.G1
	if dZ == 2 {
		goto bk
	}
	am = p
	aP = al
	bL = bK
bl:
	d7 = m.G1
	if d7 == 2 {
		goto bm
	}
	bM = bK
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	aQ = bL
bp:
	eg = m.G1
	bN = 0
	if base.B2i32(eg == bN)|base.B2i32(bM == bN) != 0 {
		goto bq
	}
	bO = am
br:
	ej = m.G1
	if ej == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		f = al
		g = p
		h = n
		i = v
		j = o
		k = 8
		goto a
	}
	aS = bP
	goto aq
bk:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	am = d4
	aP = d5
	bL = d6
	goto bl
bt:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = am
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bP = 0
	goto i
bm:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bM = ed
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = ef
	goto bp
bq:
	m.StepsLeft = b - 1
	eh = Fn5145(m, aQ, am, aP)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bt
	}
	bO = eh
	goto br
bs:
	bP = bO
	goto i
at:
	ew = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = ew
	goto au
av:
	bR = ex
	goto aw
ax:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 9) != 0 {
		goto bu
	}
	aT = Q
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
bx:
	an = aT
	goto ay
bu:
	m.StepsLeft = b - 1
	ez = Fn6212(m, 16823766, 3)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = Q
		g = p
		h = n
		i = v
		j = o
		k = 9
		goto a
	}
	aT = ez
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[11])) = aT
	goto bx
az:
	eD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eD
	ao = e + 16
	goto aA
aB:
	bS = 1
	m.StepsLeft = b - 1
	eF = Fn6899(m, p, an, bS, ao)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bS {
		f = an
		g = p
		h = n
		i = ao
		j = o
		k = 10
		goto a
	}
	bT = eF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	goto aE
aF:
	bU = 1
	m.StepsLeft = b - 1
	eJ = Fn6899(m, n, 43, bU, e)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bU {
		f = ap
		g = p
		h = n
		i = aU
		j = o
		k = 11
		goto a
	}
	bV = eJ
	goto aG
aH:
	m.G0 = e + 80
	m.StepsLeft = b
	return D
aI:
	m.StepsLeft = b - 1
	Fn2296(m, V, 16854445)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		f = V
		g = aq
		h = ar
		i = as
		j = at
		k = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, de, df, dg, dh, di, x, dj, dk, dl, dm, dn, do, dp, dq, e int32
	var W, bm, bn, X, Y, h, t, dr, ds, dt, du, dv, dw, dx, i, dy int32
	var dz, aN, O, d, dA, dB, bo, bp, aO, an, v, dC, Z, bq, aP, aQ int32
	var aR, dD, br, dE, dF, bs, E, dG, bt, bu, dH, bv, y, aS, dI, dJ int32
	var bw, dK, aT, dL, F, dM, dN, dO, dP, u, dQ, dR, bx, by, aU, ao int32
	var ap, dS, aa, bz, aV, aW, aX, dT, dU, dV, bA, bB, dW, bC, bD, dX int32
	var bE, bF, bG, aq, c, ar, bH, J, dY, dZ, d0, ab, w, d1, bI, d2 int32
	var d3, d4, aY, d5, z, d6, d7, d8, G, d9, bJ, as, P, ea, bK, eb int32
	var K, ec, ed, ee, bL, bM, bN, bO, aZ, bP, bQ, bR, bS, bT, bU, bV int32
	var a0, ef, eg, bW, bX, bY, eh, bZ, ei, ej, ek, el, b0, b1, b2, a1 int32
	var em, at, en, eo, ep, eq, er, au, es, et, eu, f, b3, b4, ev, ew int32
	var ex, ey, ez, eA, eB, b5, eC, eD, b6, b7, av, b8, A, eE, eF, eG int32
	var a2, b9, ca, ac, cb, cc, a3, cd, ce, eH, cf, cg, a4, eI, ch, eJ int32
	var eK, ci, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aw, eX int32
	var eY, eZ, e0, a5, a6, a7, e1, cj, e2, Q, ax, R, e3, e4, L, e5 int32
	var e6, e7, ck, cl, cm, cn, a8, co, cp, cq, cr, cs, ct, cu, a9, e8 int32
	var e9, cv, cw, cx, fa, cy, fb, fc, cz, fd, cA, ba, fe, ay, ff, fg int32
	var fh, fi, fj, az, fk, fl, fm, g, cB, cC, fn, fo, fp, fq, fr, fs int32
	var ft, cD, fu, fv, cE, cF, aA, cG, B, fw, fx, fy, bb, cH, cI, ad int32
	var cJ, cK, bc, cL, cM, fz, cN, cO, bd, fA, cP, fB, fC, cQ, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aB, fP, fQ, fR, fS, fT int32
	var fU, cR, ae, aC, fV, cS, cT, be, fW, fX, fY, bf, fZ, S, af, ag int32
	var ah, ai, aj, ak, f0, f1, f2, al, aD, aE, aF, aG, aH, aI, f3, f4 int32
	var f5, j, k, l, n, o, p, q, r, f6, f7, f8, f9, ga, gb, C int32
	var gc, gd, ge int32
	var gf, H, gg, I, N, gh, T, aJ, cU, cV, cW, cX, cY, cZ, bg, c0 float64
	var c1, bh, gi, bi, gj, c2, U, gk, V, aK, c3, c4, c5, c6, c7, c8 float64
	var bj, c9, da, bk, gl, bl, gm, db, aL, am, aM, s float64
	var dc, dd int64
	D = 0
	de = m.G1
	if de == 2 {
		goto l
	}
	e = l0
	W = D
	bm = D
	bn = D
	X = D
	Y = D
	h = D
	t = D
	H = float64(0)
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	i = D
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	O = bm
	d = bn
q:
	dA = m.G1
	if dA == 0 {
		goto r
	}
	aO = W
	an = O
	v = X
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	aQ = aO
	aR = Y
u:
	dD = m.G1
	br = 0
	if base.B2i32(dD == br)|base.B2i32(i == br) != 0 {
		goto v
	}
w:
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bs = aQ
	E = aR
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	y = bs
	aS = an
A:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aT = aS
C:
	dL = m.G1
	if dL != 0 {
		goto D
	}
	F = base.B2i32(aT == 0)
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	I = H
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	u = e
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = y
	ao = F
	ap = v
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	aW = aU
	aX = E
M:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	bA = aW
	bB = aX
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bF = bA
	bG = ao
S:
	aq = u
	c = bF
	ar = bG
	bH = ap
	J = bB
	N = I
T:
	dY = m.G1
	if dY == 0 {
		goto U
	}
	ab = bH
	w = t
V:
	d1 = m.G1
	if ab != 0 {
		goto W
	}
	bI = 1
X:
	if bI != 0 {
		goto Y
	}
	z = ab
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	G = h
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	as = aq
	P = ar
ad:
	ea = m.G1
	if ea == 0 {
		goto ae
	}
	K = as
af:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	T = N
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	a1 = K
	bh = T
aj:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
al:
	a5 = a1
	a6 = P
	a7 = J
	U = bh
d:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	Q = a5
	ax = a6
	R = a7
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	L = ax
ap:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	V = U
ar:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = L
	bk = V
at:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	cR = ba
ax:
	ae = cR
	aC = R
	aL = bk
e:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	be = Q
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto aA
	}
	bf = c
aB:
	fZ = m.G1
	if fZ == 0 {
		goto aC
	}
	S = be
	af = bf
	ag = ae
	ah = z
	ai = aC
	aj = G
	ak = w
	am = aL
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 11) != 0 {
		goto aD
	}
aE:
	f2 = m.G1
	if f2 == 0 {
		goto aF
	}
	al = S
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = ak
	aM = am
c:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 12) != 0 {
		goto aG
	}
aH:
	f5 = m.G1
	if f5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 40
	di = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gf = *(*float64)(unsafe.Add(a, uint32(x)+24))
	do = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = dj
	W = dk
	bm = dq
	bn = dl
	X = dm
	Y = dn
	h = dp
	t = do
	H = gf
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 40
	m.StepsLeft = b
	return 0
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	i = dx
	goto o
p:
	dz = m.G0
	aN = dz - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	O = base.B2i32(e == 0)
	d = aN
	goto q
r:
	if O != 0 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	if e&3 != 0 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = bo & -2
	aO = bp
	an = bp
	v = bo
	goto s
t:
	Z = aO
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(Z == 17161812)
	if Z == 17161812 {
		bs = Z
		E = bq
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aP != 0 {
		Z = aP
		goto aJ
	}
	aQ = aP
	aR = bq
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, an, 17161812)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		j = e
		k = aQ
		l = an
		n = v
		o = aR
		p = h
		q = t
		s = H
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bt = e + 20
	bu = v & 1
	if bu != 0 {
		goto aK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = dH
aL:
	y = bv
	aS = bu
	goto A
aK:
	bv = bt
	goto aL
B:
	m.StepsLeft = b - 1
	dJ = Fn364(m, y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		j = e
		k = y
		l = aS
		n = v
		o = E
		p = h
		q = t
		s = H
		r = bw
		goto a
	}
	aT = dJ
	goto C
D:
	F = aT
	goto E
F:
	if F != 0 {
		aq = e
		c = y
		ar = F
		bH = v
		J = E
		N = H
		goto T
	}
	gg = *(*float64)(unsafe.Add(a, _consts[5]))
	I = gg
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn366(m, e, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = e
		k = y
		l = F
		n = v
		o = E
		p = h
		q = t
		s = I
		r = 2
		goto a
	}
	u = dO
	goto I
J:
	if u == 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	if u&3 != 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 != 12 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = bx & -2
	aU = by
	ao = by
	ap = bx
	goto K
L:
	aa = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(aa == 17161812)
	if aa == 17161812 {
		bA = aa
		bB = bz
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aV != 0 {
		aa = aV
		goto aM
	}
	aW = aV
	aX = bz
	goto M
N:
	m.StepsLeft = b - 1
	Fn2295(m, ao, 17161812)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = u
		k = aW
		l = ao
		n = ap
		o = aX
		p = h
		q = t
		s = I
		r = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = u + 20
	bD = ap & 1
	if bD == 0 {
		goto aN
	}
	bE = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	bF = bE
	bG = bD
	goto S
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = dX
	goto aO
U:
	dZ = *(*int32)(unsafe.Add(a, _consts[12]))
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = d0
	w = dZ
	goto V
W:
	bI = d1
	goto X
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 4) != 0 {
		goto aP
	}
	aY = ab
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	z = aY
	goto Z
aP:
	m.StepsLeft = b - 1
	d3 = Fn6212(m, 16837512, 5)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aq
		k = c
		l = ar
		n = ab
		o = J
		p = h
		q = w
		s = N
		r = 4
		goto a
	}
	aY = d3
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[13])) = aY
	goto aS
aa:
	m.StepsLeft = b - 1
	d7 = Fn358(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aq
		k = c
		l = ar
		n = z
		o = J
		p = h
		q = w
		s = N
		r = 5
		goto a
	}
	G = d7
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bJ
	P = bJ & 128
	goto ad
ae:
	if P != 0 {
		a1 = as
		bh = N
		goto aj
	}
	bK = as & 4
	if bK != 0 {
		a5 = bK
		a6 = P
		a7 = J
		U = N
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto af
ag:
	m.StepsLeft = b - 1
	gh = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = K
		k = c
		l = P
		n = z
		o = J
		p = G
		q = w
		s = N
		r = 6
		goto a
	}
	T = gh
	goto ah
ai:
	bL = d + 28
	bM = d + 24
	bN = d + 20
	aJ = base.F64_convert_i32_s(K)
	if uint32(K-538000001) < 3392967295 {
		goto f
	}
	if base.B2i32(base.F64_le(T, aJ) == 0)&base.F64_ne(T, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	bO = K << 2
	aZ = bO - 6884477
	if aZ < 0 {
		goto aT
	}
	bS = 146097
	bT = base.I32_div_u_s(aZ, bS)
	bU = aZ - bT*bS
	bV = bT
aU:
	dc = base.I64_extend_i32_u(bU|3) * 2939745
	a0 = base.I32_wrap_i64(dc)
	ef = base.B2i32(3598247879 < uint32(a0))
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_wrap_i64(int64(uint64(dc)>>32)) + bV*100 + ef
	eg = base.I32_div_u_s(a0, int32(11758980))
	bW = eg*2141 + 197913
	bX = int32(uint32(bW) >> 16)
	if 3598247879 < uint32(a0) {
		goto aV
	}
	bY = bX
aW:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bY
	eh = base.I32_div_u_s(bW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eh + 1
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+24))
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = el | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = ek << 22
	b2 = b1 | ej<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2
	a5 = b2
	a6 = b1
	a7 = b0
	U = T
	goto d
f:
	if base.F64_gt(T, aJ) != 0 {
		goto aY
	}
	cU = base.F64_floor(base.F64_div(base.F64_add(aJ, float64(-1.86721625e+06)), float64(36524.25)))
	cV = base.F64_sub(base.F64_add(cU, base.F64_convert_i32_s(K+1)), base.F64_floor(base.F64_mul(cU, float64(0.25))))
aZ:
	cW = base.F64_add(cV, float64(1524))
	cX = float64(365.25)
	cY = base.F64_floor(base.F64_div(base.F64_add(cW, float64(-122.1)), cX))
	cZ = base.F64_sub(cW, base.F64_floor(base.F64_mul(cY, cX)))
	bg = base.F64_floor(base.F64_div(cZ, float64(30.6001)))
	bZ = base.F64_le(bg, float64(13))
	if bZ != 0 {
		goto a0
	}
	c0 = float64(-4715)
a1:
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_trunc_sat_f64_s(base.F64_add(cY, c0))
	if bZ != 0 {
		goto a2
	}
	c1 = float64(-13)
a3:
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_trunc_sat_f64_s(base.F64_add(bg, c1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = base.I32_trunc_sat_f64_s(base.F64_sub(cZ, base.F64_floor(base.F64_mul(bg, float64(30.6001)))))
	goto aX
aT:
	bP = 6884476 - bO
	bQ = 146097
	bR = base.I32_div_u_s(bP, bQ)
	bU = bR*bQ - bP + 146096
	bV = bR ^ -1
	goto aU
aV:
	bY = bX - 12
	goto aW
aY:
	cV = aJ
	goto aZ
a0:
	c0 = float64(-4716)
	goto a1
a2:
	c1 = float64(-1)
	goto a3
ak:
	at = 0
	en = m.G1
	if en == 2 {
		goto a4
	}
	f = c
	b3 = at
	b4 = at
	bi = float64(0)
a5:
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	b5 = at
a7:
	eC = m.G1
	if eC == 0 {
		goto a8
	}
	av = b3
	b8 = at
	A = b4
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	a4 = av
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(b5 == ch) != 0 {
		goto bc
	}
	c2 = bi
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
g:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
h:
	e0 = m.G1
	if e0 == 1 {
		j = a1
		k = c
		l = P
		n = z
		o = J
		p = G
		q = w
		s = bh
		r = 7
		goto a
	}
	goto al
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(au)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(au)+12))
	f = es
	b3 = et
	b4 = eu
	bi = gi
	goto a5
bg:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = f
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aw)+12)) = bi
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	goto h
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b5 = eB
	goto a7
a8:
	eD = m.G0
	b6 = eD - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	av = b7
	b8 = b7 & 4
	A = b6
	goto a9
ba:
	if b8 != 0 {
		goto g
	}
	if av&2 != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av | 2
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b9 = 63
	ca = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ac = a2&b9 - ca + int32(uint32(a2)>>12)&31*3600 + int32(uint32(a2)>>6)&b9*60
	cb = 86400
	if 86399 < uint32(ac) {
		goto bi
	}
	cc = ac
bj:
	if ac < 0 {
		goto bk
	}
	a3 = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a3
	cd = a3
	ce = ca
bm:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = cd + ce
	if cf < 0 {
		goto bn
	}
	cg = base.B2i32(86399 < uint32(cf))
bo:
	a4 = eH + cg
	goto bb
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = eG
	ce = eF
	goto bm
bi:
	cc = ac - cb
	goto bj
bk:
	a3 = ac + cb
	goto bl
bn:
	cg = -1
	goto bo
bc:
	m.StepsLeft = b - 1
	gj = Fn360(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bg
	}
	c2 = gj
	goto bd
be:
	ci = 4
	m.StepsLeft = b - 1
	Fn361(m, a4, c2, A+12, A+8, A+ci)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eM | ci
	eN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eN&131071 | eO<<22 | eP<<17
	goto g
bf:
	m.G0 = A + 16
	goto h
am:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = e2
	ax = cj & 128
	R = cj
	goto an
ao:
	if ax != 0 {
		ba = ax
		bk = U
		goto at
	}
	if R&4 != 0 {
		ae = Q
		aC = R
		aL = U
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = e4
	goto ap
aq:
	m.StepsLeft = b - 1
	gk = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = Q
		k = c
		l = L
		n = z
		o = R
		p = G
		q = w
		s = U
		r = 8
		goto a
	}
	V = gk
	goto ar
as:
	ck = d + 28
	cl = d + 24
	cm = d + 20
	aK = base.F64_convert_i32_s(L)
	if uint32(L-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(V, aK) == 0)&base.F64_ne(V, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	cn = L << 2
	a8 = cn - 6884477
	if a8 < 0 {
		goto bp
	}
	cr = 146097
	cs = base.I32_div_u_s(a8, cr)
	ct = a8 - cs*cr
	cu = cs
bq:
	dd = base.I64_extend_i32_u(ct|3) * 2939745
	a9 = base.I32_wrap_i64(dd)
	e8 = base.B2i32(3598247879 < uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_wrap_i64(int64(uint64(dd)>>32)) + cu*100 + e8
	e9 = base.I32_div_u_s(a9, int32(11758980))
	cv = e9*2141 + 197913
	cw = int32(uint32(cv) >> 16)
	if 3598247879 < uint32(a9) {
		goto br
	}
	cx = cw
bs:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cx
	fa = base.I32_div_u_s(cv&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fd | 4
	cA = fc<<17 | cz<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA
	ae = cA
	aC = cz
	aL = V
	goto e
i:
	if base.F64_gt(V, aK) != 0 {
		goto bu
	}
	c3 = base.F64_floor(base.F64_div(base.F64_add(aK, float64(-1.86721625e+06)), float64(36524.25)))
	c4 = base.F64_sub(base.F64_add(c3, base.F64_convert_i32_s(L+1)), base.F64_floor(base.F64_mul(c3, float64(0.25))))
bv:
	c5 = base.F64_add(c4, float64(1524))
	c6 = float64(365.25)
	c7 = base.F64_floor(base.F64_div(base.F64_add(c5, float64(-122.1)), c6))
	c8 = base.F64_sub(c5, base.F64_floor(base.F64_mul(c7, c6)))
	bj = base.F64_floor(base.F64_div(c8, float64(30.6001)))
	cy = base.F64_le(bj, float64(13))
	if cy != 0 {
		goto bw
	}
	c9 = float64(-4715)
bx:
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_trunc_sat_f64_s(base.F64_add(c7, c9))
	if cy != 0 {
		goto by
	}
	da = float64(-13)
bz:
	*(*int32)(unsafe.Add(a, uint32(cl))) = base.I32_trunc_sat_f64_s(base.F64_add(bj, da))
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.I32_trunc_sat_f64_s(base.F64_sub(c8, base.F64_floor(base.F64_mul(bj, float64(30.6001)))))
	goto bt
bp:
	co = 6884476 - cn
	cp = 146097
	cq = base.I32_div_u_s(co, cp)
	ct = cq*cp - co + 146096
	cu = cq ^ -1
	goto bq
br:
	cx = cw - 12
	goto bs
bu:
	c4 = aK
	goto bv
bw:
	c9 = float64(-4716)
	goto bx
by:
	da = float64(-1)
	goto bz
au:
	ay = 0
	ff = m.G1
	if ff == 2 {
		goto bA
	}
	g = c
	cB = ay
	cC = ay
	bl = float64(0)
bB:
	fn = m.G1
	if fn == 2 {
		goto bC
	}
	cD = ay
bD:
	fu = m.G1
	if fu == 0 {
		goto bE
	}
	aA = cB
	cG = ay
	B = cC
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	bd = aA
bH:
	fA = m.G1
	cP = 0
	if base.B2i32(fA == cP)|base.B2i32(cD == cP) != 0 {
		goto bI
	}
	db = bl
bJ:
	fC = m.G1
	if fC == 0 {
		goto bK
	}
j:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
k:
	fS = m.G1
	if fS == 1 {
		j = Q
		k = c
		l = ba
		n = z
		o = R
		p = G
		q = w
		s = bk
		r = 9
		goto a
	}
	goto av
bA:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(az)+12))
	g = fk
	cB = fl
	cC = fm
	bl = gl
	goto bB
bM:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aB)+12)) = bl
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto k
bC:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cD = ft
	goto bD
bE:
	fv = m.G0
	cE = fv - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cF
	cG = cF & 4
	B = cE
	goto bF
bG:
	if cG != 0 {
		goto j
	}
	if aA&2 != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA | 2
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cH = 63
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ad = bb&cH - cI + int32(uint32(bb)>>12)&31*3600 + int32(uint32(bb)>>6)&cH*60
	cJ = 86400
	if 86399 < uint32(ad) {
		goto bO
	}
	cK = ad
bP:
	if ad < 0 {
		goto bQ
	}
	bc = cK
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bc
	cL = bc
	cM = cI
bS:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = cL + cM
	if cN < 0 {
		goto bT
	}
	cO = base.B2i32(86399 < uint32(cN))
bU:
	bd = fz + cO
	goto bH
bN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cL = fy
	cM = fx
	goto bS
bO:
	cK = ad - cJ
	goto bP
bQ:
	bc = ad + cJ
	goto bR
bT:
	cO = -1
	goto bU
bI:
	m.StepsLeft = b - 1
	gm = Fn360(m, g)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bM
	}
	db = gm
	goto bJ
bK:
	cQ = 4
	m.StepsLeft = b - 1
	Fn361(m, bd, db, B+12, B+8, B+cQ)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fE | cQ
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fF&131071 | fG<<22 | fH<<17
	goto j
bL:
	m.G0 = B + 16
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = fU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(ae)>>16)&62 | cS
	cT = int32(uint32(Q)>>21)&30 | cS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	be = cT
	goto az
aA:
	m.StepsLeft = b - 1
	fX = Fn6899(m, w, z, 3, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = be
		k = c
		l = ae
		n = z
		o = aC
		p = G
		q = w
		s = aL
		r = 10
		goto a
	}
	bf = fX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return bf
aD:
	m.StepsLeft = b - 1
	Fn2296(m, S, 16854445)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = S
		k = af
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		s = am
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn2296(m, al, 16854445)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = aI
		s = aM
		r = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn366(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b4, b5, b6, b7, b8, w, b9, ca, cb, cc, cd, ce, cf, i, br int32
	var T, U, B, V, bs, cg, ch, ci, cj, ck, cl, cm, g, cn, co, bt int32
	var L, e, cp, cq, bu, bv, ax, aV, ay, cr, W, bw, aW, aX, aY, cs int32
	var bx, ct, cu, aZ, a0, cv, by, cw, a1, cx, bz, X, az, cy, bA, a2 int32
	var cz, bB, bC, aA, aB, d, cA, a3, cB, cC, cD, cE, cF, Y, cG, cH int32
	var cI, cJ, cK, a4, a5, aC, bD, bE, cL, cM, cN, cO, cP, cQ, cR, bF int32
	var cS, cT, a6, bG, cU, cV, cW, a7, a8, cX, bH, cY, cZ, bI, c0, c1 int32
	var c2, c3, c4, c5, c6, Z, c7, c8, c9, bJ, bK, da, c, db, bL, h int32
	var aD, C, N, dc, dd, D, de, bM, bN, a9, E, F, df, aE, ba, bb int32
	var dg, dh, di, bO, dj, dk, aF, G, dl, bP, bQ, O, aa, dm, dn, v int32
	var do, bR, bS, bc, H, I, dp, aG, bd, be, dq, dr, ds, bT, dt, du int32
	var J, dv, bU, aH, aI, K, dw, bf, bg, dx, dy, bh, dz, P, dA, bi int32
	var bV, bW, aJ, bj, bk, bl, bm, dB, dC, ab, x, y, t, u, dD, dE int32
	var bX, bY, aK, ac, bn, ad, dF, aL, bo, bp, dG, dH, dI, bq, dJ, bZ int32
	var dK, b0, aM, dL, dM, dN, dO, Q, ae, af, ag, ah, ai, dP, dQ, dR int32
	var aj, ak, R, al, am, an, dS, dT, dU, ao, ap, S, aq, ar, as, at int32
	var au, dV, dW, dX, av, aN, aO, aP, aQ, aR, aS, aT, dY, dZ, d0, j int32
	var k, l, n, o, p, q, r, d1, d2, d3, d4, d5, d6, z, d7, d8 int32
	var d9 int32
	var ea, f, aw, aU, s float64
	var eb, b1, ec, b2, ed, ee, b3, ef int64
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	i = l0
	f = l1
	br = A
	T = A
	U = A
	B = A
	V = A
	bs = A
l:
	cg = m.G1
	if cg == 2 {
		goto m
	}
	g = A
n:
	cn = m.G1
	if cn == 0 {
		goto o
	}
	L = br
	e = bs
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	ax = L
	aV = T
	ay = U
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	aX = aV
	aY = V
t:
	cs = m.G1
	bx = 0
	if base.B2i32(cs == bx)|base.B2i32(g == bx) != 0 {
		goto u
	}
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	aZ = aX
	a0 = aY
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	aA = i
	aB = ax
	d = ay
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	c = aZ
B:
	db = m.G1
	if db == 0 {
		goto C
	}
	h = aA
	aD = aB
	C = B
	N = a0
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	a9 = aD
	E = C
	F = N
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	bb = a9
H:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	di = m.G1
	if di == 0 {
		goto K
	}
	bO = bb
L:
	dj = m.G1
	if dj == 0 {
		goto M
	}
	bQ = bO
	O = E
	aa = F
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	bc = bQ
	H = O
	I = aa
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	be = bc
R:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bT = be
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	aH = h
	aI = bT
	K = d
X:
	dw = m.G1
	if dw == 0 {
		goto Y
	}
	bg = aI
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bh = bg
h:
	dz = m.G1
	if dz == 0 {
		goto ac
	}
	bV = aH
	bW = bh
ad:
	aJ = bV
	bj = bW
	bk = K
	bl = H
	bm = I
ae:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	ab = aJ
	x = bj
	y = bk
	t = bl
	u = bm
b:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	aK = ab
	ac = x
	bn = c
	ad = y
ai:
	dF = m.G1
	if dF == 0 {
		goto aj
	}
	bp = bn
ak:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
am:
	dI = m.G1
	if dI == 0 {
		goto an
	}
	bq = bp
ao:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
	aM = aK
aq:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dN = m.G1
	if dN == 0 {
		goto at
	}
	Q = aM
	ae = ac
	af = bq
	ag = ad
	ah = t
	ai = u
d:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	dR = m.G1
	if dR == 0 {
		goto aw
	}
	aj = Q
	ak = ae
	R = af
	al = ag
	am = ah
	an = ai
e:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 9) != 0 {
		goto ax
	}
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ao = aj
	aw = f
	ap = ak
	S = R
	aq = al
	ar = g
	as = am
	at = an
	au = e
f:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ar == 10) != 0 {
		goto aA
	}
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	av = ao
	aU = aw
	aN = ap
	aO = S
	aP = aq
	aQ = ar
	aR = as
	aS = at
	aT = au
g:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aQ == 11) != 0 {
		goto aD
	}
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ea = *(*float64)(unsafe.Add(a, uint32(w)+4))
	i = b9
	f = ea
	br = ca
	T = cb
	U = cc
	B = cd
	V = ce
	bs = cf
	goto l
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = r
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*float64)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = q
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 36
	m.StepsLeft = b
	return 0
m:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	g = cm
	goto n
o:
	co = m.G0
	bt = co - 16
	m.G0 = bt
	L = base.B2i32(i == 0)
	e = bt
	goto p
q:
	if L != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	if i&3 != 0 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		Q = i
		ae = L
		af = T
		ag = U
		ah = B
		ai = V
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = bu & -2
	ax = bu
	aV = bv
	ay = bv
	goto r
s:
	W = aV
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.B2i32(W == 17161812)
	if W == 17161812 {
		aZ = W
		a0 = bw
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if aW != 0 {
		W = aW
		goto aG
	}
	aX = aW
	aY = bw
	goto t
u:
	m.StepsLeft = b - 1
	Fn2295(m, ay, 17161812)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		s = f
		k = ax
		l = aX
		n = ay
		o = B
		p = aY
		q = e
		r = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	by = i + 20
	if ax&1 == 0 {
		goto aH
	}
	a1 = by
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if i == 0 {
		goto i
	}
	if i&3 != 0 {
		goto i
	}
	X = i + 4
c:
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az == 0 {
		goto aJ
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if cy&8220 != 0 {
		goto aK
	}
	bB = az
aL:
	bC = bB
aM:
	aA = bC
	aB = cx
	d = a1
	goto z
aH:
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	a1 = cw
	goto aI
i:
	switch i {
	case 0:
		X = 18650180
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if i&1 != 0 {
		goto aP
	}
	bz = 18651740
aQ:
	X = bz
	goto c
aO:
	X = 18650176
	goto c
aN:
	X = 18650172
	goto c
aP:
	bz = 18650108
	goto aQ
aJ:
	bC = 0
	goto aM
aK:
	bA = az
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if cz&8220 != 0 {
		bA = a2
		goto aR
	}
	bB = a2
	goto aL
A:
	a3 = 0
	cB = m.G1
	if cB == 2 {
		goto aS
	}
	a4 = aA
	a5 = 36
	aC = 17161812
	bD = a3
	bE = a3
aT:
	cL = m.G1
	if cL == 2 {
		goto aU
	}
	bF = a3
aV:
	cS = m.G1
	if cS == 0 {
		goto aW
	}
	a7 = bD
	a8 = bE
aX:
	cX = m.G1
	bH = 0
	if base.B2i32(cX == bH)|base.B2i32(bF == bH) != 0 {
		goto aY
	}
	bI = aC
aZ:
	c0 = m.G1
	if c0 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = 1
	da = m.G1
	if da == bK {
		j = aA
		s = f
		k = aB
		l = aZ
		n = d
		o = B
		p = a0
		q = e
		r = bK
		goto a
	}
	c = bJ
	goto B
aS:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a4 = cG
	a5 = cH
	aC = cI
	bD = cK
	bE = cJ
	goto aT
a1:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = a7
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	bJ = 0
	goto j
aU:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bF = cR
	goto aV
aW:
	cT = m.G0
	a6 = cT - 16
	m.G0 = a6
	bG = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bG
	cU = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+328)))
	a7 = cW
	a8 = a6
	goto aX
aY:
	m.StepsLeft = b - 1
	cY = Fn2750(m, a7, a4, a5, aC)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto a1
	}
	bI = cY
	goto aZ
a0:
	m.G0 = a8 + 16
	bJ = bI
	goto j
C:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	aD = aB & 128
	C = bL & 1
	N = bL
	goto D
E:
	if aD != 0 {
		bQ = aD
		O = C
		aa = N
		goto N
	}
	if C == 0 {
		goto a2
	}
	D = h
a3:
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(D))) = 1
	if c == 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	if c&3 != 0 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de&31 != 12 {
		aj = h
		ak = D
		R = c
		al = d
		am = C
		an = N
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = bM & -2
	a9 = bN
	E = bM
	F = bN
	goto F
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	D = dd
	goto a3
G:
	aE = a9
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17161812 {
		bO = aE
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if ba != 0 {
		aE = ba
		goto a4
	}
	bb = ba
	goto H
I:
	m.StepsLeft = b - 1
	Fn2295(m, F, 17161812)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = h
		s = f
		k = bb
		l = c
		n = d
		o = E
		p = F
		q = e
		r = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if E&1 == 0 {
		goto a5
	}
	aF = h
a6:
	eb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = eb
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = b1
	ec = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ec
	G = base.I32_wrap_i64(b1)
	dl = base.B2i32(G == 0)
	if G == 0 {
		ab = G
		x = dl
		y = d
		t = E
		u = F
		goto b
	}
	bP = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		aJ = G
		bj = bP
		bk = d
		bl = E
		bm = F
		goto ae
	}
	ab = G
	x = bP
	y = d
	t = E
	u = F
	goto b
a5:
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = dk
	goto a6
O:
	if O == 0 {
		goto a7
	}
	v = h
a8:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 5335732447000657921
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
	*(*int64)(unsafe.Add(a, uint32(v))) = 131
	if c == 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	if c&3 != 0 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do&31 != 12 {
		ao = h
		aw = f
		ap = v
		S = c
		aq = d
		ar = g
		as = O
		at = aa
		au = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = bR & -2
	bc = bS
	H = bR
	I = bS
	goto P
a7:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	v = dn
	goto a8
Q:
	aG = bc
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 17161812 {
		bT = aG
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if bd != 0 {
		aG = bd
		goto a9
	}
	be = bd
	goto R
S:
	m.StepsLeft = b - 1
	Fn2295(m, I, 17161812)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = h
		s = f
		k = be
		l = c
		n = d
		o = H
		p = I
		q = e
		r = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if H&1 == 0 {
		goto ba
	}
	J = h
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = dv
	ed = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ee
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b3
	ef = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ef
	bU = base.I32_wrap_i64(b3)
	aH = J
	aI = base.B2i32(bU == 0)
	K = bU
	goto X
ba:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	J = du
	goto bb
Y:
	if aI != 0 {
		bh = aI
		goto h
	}
	bf = K & 3
	if bf != 0 {
		bh = bf
		goto h
	}
	bg = bf
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2743(m, c, K)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = aH
		s = f
		k = bg
		l = c
		n = K
		o = H
		p = I
		q = e
		r = 4
		goto a
	}
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	dA = base.B2i32(P == 0)
	if P == 0 {
		ab = P
		x = dA
		y = K
		t = H
		u = I
		goto b
	}
	bi = P & 3
	if bi != 0 {
		ab = P
		x = bi
		y = K
		t = H
		u = I
		goto b
	}
	bV = P
	bW = bi
	goto ad
af:
	m.StepsLeft = b - 1
	Fn2743(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = aJ
		s = f
		k = bj
		l = c
		n = bk
		o = bl
		p = bm
		q = e
		r = 5
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	if c&3 != 0 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE&31 != 12 {
		av = c
		aU = f
		aN = x
		aO = c
		aP = y
		aQ = g
		aR = t
		aS = u
		aT = e
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = bX & -2
	aK = c
	ac = bY
	bn = bY
	ad = bX
	goto ai
aj:
	aL = bn
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 17161812 {
		bq = aL
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if bo != 0 {
		aL = bo
		goto bc
	}
	bp = bo
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2295(m, ac, 17161812)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = aK
		s = f
		k = ac
		l = bp
		n = ad
		o = t
		p = u
		q = e
		r = 6
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bZ = aK + 20
	if ad&1 != 0 {
		goto bd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = dK
be:
	aM = b0
	goto aq
bd:
	b0 = bZ
	goto be
ar:
	m.StepsLeft = b - 1
	Fn349(m, aM, f)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		j = aM
		s = f
		k = ac
		l = bq
		n = ad
		o = t
		p = u
		q = e
		r = 7
		goto a
	}
	goto as
at:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	m.StepsLeft = b
	return dO
au:
	m.StepsLeft = b - 1
	Fn2296(m, Q, 16854445)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = Q
		s = f
		k = ae
		l = af
		n = ag
		o = ah
		p = ai
		q = e
		r = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn2296(m, R, 16854445)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = aj
		s = f
		k = ak
		l = R
		n = al
		o = am
		p = an
		q = e
		r = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn2296(m, S, 16854445)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = ao
		s = aw
		k = ap
		l = S
		n = aq
		o = as
		p = at
		q = au
		r = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn2296(m, av, 16854445)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = av
		s = aU
		k = aN
		l = aO
		n = aP
		o = aR
		p = aS
		q = aT
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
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
	cu = Fn8127(m, ai)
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
	ct = Fn8130(m, ag, ai)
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
	cI = Fn586(m, b, 16927317, at, at, at)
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
	c0 = Fn586(m, b, 16927317, aA, aA, aA)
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
	ds = Fn8127(m, aI)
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
	dr = Fn8130(m, aG, aI)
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
	dF = Fn586(m, d, 16912366, bU, bV, bV)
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
	dM = Fn8127(m, aX)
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
	dL = Fn8130(m, aV, aX)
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
	bO = Fn8127(m, Y)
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
	bN = Fn8130(m, W, Y)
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
	ck = Fn8127(m, am)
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
	cj = Fn8130(m, ak, am)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16869091
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16942945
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
	cG = *(*int32)(unsafe.Add(a, _consts[15]))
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
	R = 16840504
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
	c8 = *(*int32)(unsafe.Add(a, _consts[16]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn5801(m, aA, R, ay, az)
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
	dq = Fn6899(m, A, v, aC, T)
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
	X = 16784295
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
	dS = *(*int32)(unsafe.Add(a, _consts[16]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn5801(m, aL, X, aJ, aK)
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
	ea = Fn6899(m, C, v, bL, Z)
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
	ad = 16825150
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
	eB = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn5801(m, aW, ad, aU, aV)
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
	eT = Fn6899(m, F, v, bY, af)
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
	am = 16865492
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
	fm = *(*int32)(unsafe.Add(a, _consts[16]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn5801(m, a8, am, a6, a7)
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
	fE = Fn6899(m, ap, v, cc, e)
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
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dz, dA, dB, dC, dD, u, dE, dF, dG, dH, dI, dJ, dK, d, c int32
	var bV, bW, bX, A, bY, dL, dM, dN, dO, dP, dQ, dR, k, dS, dT, bZ int32
	var b0, b1, U, B, l, g, dU, b2, dV, b3, aK, V, dW, aL, dX, dY int32
	var b4, aM, b5, b6, b7, C, b8, b9, ca, dZ, cb, aN, cc, cd, ce, cf int32
	var aO, aP, cg, aQ, d0, W, D, ch, d1, aR, ci, d2, cj, ck, d3, aS int32
	var cl, d4, cm, aT, d5, cn, co, aU, cp, cq, aV, X, d6, cr, cs, d7 int32
	var ct, aW, d8, cu, d9, aX, aY, Y, aZ, a0, ea, cv, cw, a1, a2, a3 int32
	var Z, cx, eb, cy, ec, ed, E, F, cz, ee, a4, cA, ef, cB, cC, cD int32
	var eg, a5, cE, eh, cF, a6, G, cG, cH, a7, ei, cI, aa, ej, a8, H int32
	var ek, a9, cJ, el, em, ba, cK, en, eo, bb, cL, ep, eq, cM, ab, er int32
	var bc, I, es, cN, et, eu, bd, ev, ac, ew, ad, be, bf, bg, ae, ex int32
	var cO, cP, ey, ez, eA, eB, eC, af, eD, eE, eF, eG, ag, bh, bi, cQ int32
	var eH, eI, eJ, eK, eL, eM, eN, cR, eO, eP, bj, eQ, cS, eR, eS, cT int32
	var eT, eU, eV, eW, eX, eY, eZ, ah, e0, e1, e2, cU, e3, bk, e4, e5 int32
	var e6, ai, aj, ak, al, e7, bl, e8, e9, cV, fa, fb, fc, am, bm, bn int32
	var J, K, fd, fe, cW, L, f, ff, N, fg, fh, fi, an, fj, cX, fk int32
	var fl, x, O, ao, fm, cY, ap, fn, fo, fp, bo, fq, fr, cZ, aq, bp int32
	var c0, fs, c1, c2, c3, c4, c5, c6, bq, br, ft, bs, fu, bt, ar, as int32
	var y, fv, at, fw, fx, fy, i, fz, fA, c7, fB, fC, P, z, au, av int32
	var fD, c8, aw, fE, fF, fG, bu, fH, fI, c9, bv, ax, da, fJ, j, e int32
	var bw, bx, ay, az, fK, aA, by, bz, fL, db, dc, bA, bB, bC, aB, dd int32
	var fM, de, fN, fO, Q, R, df, fP, bD, dg, fQ, dh, di, dj, fR, bE int32
	var dk, fS, dl, bF, aC, fT, dm, aD, fU, bG, S, fV, bH, dn, fW, fX int32
	var bI, do, fY, fZ, bJ, dp, f0, f1, dq, aE, f2, bK, T, f3, dr, f4 int32
	var f5, bL, f6, aF, f7, aG, bM, bN, f8, ds, f9, ga, gb, gc, gd, aH int32
	var ge, gf, gg, gh, aI, bO, bP, dt, gi, gj, gk, gl, gm, gn, gp, du int32
	var gq, gr, bQ, gs, dv, gt, gu, dw, gv, gw, gx, gy, gz, gA, gB, aJ int32
	var gC, gD, gE, dx, gF, bR, gG, gH, gI, bS, bT, bU, gJ, dy, gK, gL int32
	var gM, gN, gO, h, gP, n, o, p, q, r, s, t, gQ, gR, gS, gT int32
	var gU, gV, v, gW, gX, gY int32
	_ = gK
	w = 0
	dz = m.G1
	if dz == 2 {
		goto C
	}
	d = l0
	c = l1
	bV = w
	bW = w
	bX = w
	A = w
	bY = w
D:
	dL = m.G1
	if dL == 2 {
		goto E
	}
	k = w
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	U = bV
	B = bW
	l = bX
	g = bY
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aK = U
	V = B
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	ad = c
	be = aK
	bf = V
	bg = l
	ae = A
L:
	ex = m.G1
	cO = 0
	if base.B2i32(ex == cO)|base.B2i32(k == cO) != 0 {
		goto M
	}
	bk = ad
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	ai = bk
	aj = be
	ak = bf
	al = bg
P:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	cV = ai
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	am = cV
	bm = aj
	bn = ak
	J = al
	K = ae
l:
	fd = m.G1
	if fd == 0 {
		goto T
	}
	L = bm
	f = bn
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	N = am
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
Y:
	fi = m.G1
	if fi == 0 {
		c5 = N
		c6 = L
		bq = J
		br = K
		goto Z
	}
	an = N
aa:
	fj = m.G1
	if fj == 0 {
		goto ab
	}
	x = L
	O = J
	ao = K
ac:
	fm = m.G1
	if fm == 0 {
		goto ad
	}
	ap = ao
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
	bo = O
ag:
	fq = m.G1
	if fq == 0 {
		goto ah
	}
	cZ = x
ai:
	aq = cZ
	bp = bo
	c0 = ap
aj:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	c3 = aq
	c4 = c0
al:
	c5 = an
	c6 = c3
	bq = bp
	br = c4
Z:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	ar = c5
	as = c6
	y = f
an:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	at = ar
ap:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(k == 4) != 0 {
		goto aq
	}
ar:
	fy = m.G1
	if fy == 0 {
		h = y
		goto a
	}
	i = at
as:
	fz = m.G1
	if fz == 0 {
		goto at
	}
	P = d
	z = as
	au = bq
	av = br
au:
	fD = m.G1
	if fD == 0 {
		goto av
	}
	aw = av
aw:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 5) != 0 {
		goto ax
	}
	bu = P
ay:
	fH = m.G1
	if fH == 0 {
		goto az
	}
	c9 = z
aA:
	bv = bu
	ax = c9
	da = aw
aB:
	fJ = m.G1
	if fJ == 0 {
		goto aC
	}
	j = bv
	e = i
	bw = ax
	bx = y
	ay = au
	az = da
m:
	fK = m.G1
	if fK == 0 {
		goto aD
	}
	aG = e
	bM = bw
	bN = bx
aE:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(k == 6) != 0 {
		goto aF
	}
	bR = aG
aG:
	gG = m.G1
	if gG == 0 {
		goto aH
	}
	bS = bR
	bT = bM
	bU = bN
aI:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(k == 7) != 0 {
		goto aJ
	}
aK:
	gM = m.G1
	if gM == 0 {
		goto aL
	}
aM:
	h = bU
a:
	gP = m.G1
	if gP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 28
	dD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = dE
	c = dK
	bV = dF
	bW = dG
	bX = dH
	A = dI
	bY = dJ
	goto D
b:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = t
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 28
	m.StepsLeft = b
	return 0
E:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	k = dR
	goto F
G:
	dT = m.G0
	bZ = dT + -64
	m.G0 = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	U = base.B2i32(uint32(b1) < 2)
	B = b0
	l = b1
	g = bZ
	goto H
I:
	if U != 0 {
		j = d
		e = c
		bw = U
		bx = B
		ay = l
		az = A
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = base.B2i32(b2 == 0)
	if b2 == 0 {
		j = d
		e = c
		bw = dV
		bx = B
		ay = l
		az = A
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = base.B2i32(uint32(b3) < 2)
	V = b3
	goto J
K:
	if aK != 0 {
		C = A
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dX = base.B2i32(aL <= 0)
	if aL <= 0 {
		C = dX
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = aL
	aM = dY
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = base.B2i32(b5 == c)
	if b5 == c {
		cG = l
		cH = b6
		goto o
	}
	b7 = b4 - 1
	if b7 != 0 {
		b4 = b7
		aM = aM + 4
		goto aO
	}
	C = b6
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b9 = 0
	ca = base.B2i32(b8 <= b9)
	if ca == b9 {
		goto aP
	}
	aO = ca
	aP = l
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if 2 <= uint32(aQ) {
		goto aR
	}
	cn = aQ
aS:
	co = 0
	if cn != 1 {
		aY = co
		goto c
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		aY = co
		goto c
	}
p:
	aU = 0
	cp = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if cp == aU {
		aX = aU
		goto q
	}
	cq = cp
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	X = *(*int32)(unsafe.Add(a, uint32(cq+aV)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	cr = d6 & 31
	if base.B2i32(uint32(aV) <= uint32(cr-aV))&base.B2i32(cr != 2) != 0 {
		aX = aU
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if cs == 0 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(X+24)))
	ct = cs
	aW = d7
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if c != d8 {
		goto aV
	}
	aX = 1
q:
	Y = aX
s:
	if Y != 0 {
		am = c
		bm = Y
		bn = aO
		J = aP
		K = C
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cw == aZ {
		E = cv
		F = aZ
		goto d
	}
	a1 = cv
	a2 = ea
	a3 = cw
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if 2 <= uint32(Z) {
		goto aX
	}
	if Z != 1 {
		E = a1
		F = a3
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	ed = Fn3705(m, c, ec)
	a = m.M
	b = m.StepsLeft
	G = ed
e:
	if G != 0 {
		am = c
		bm = G
		bn = aO
		J = aP
		K = C
		goto l
	}
	h = 1
	goto a
o:
	a7 = 1
	if c == 3889 {
		h = a7
		goto a
	}
	ei = base.B2i32(uint32(c) < 175)
	if uint32(c) < 175 {
		ac = ei
		goto f
	}
	cI = c & 14
	if cI != 0 {
		ac = cI
		goto f
	}
	aa = 0
	ej = m.G0
	a8 = ej - 16
	if 174 < uint32(c) {
		goto aY
	}
	H = c
aZ:
	if H == 0 {
		bc = aa
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(ek) <= uint32(H) {
		bc = aa
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	cJ = a9 + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if el&1 == 0 {
		goto a0
	}
	ba = cJ
a1:
	cK = int32(uint32(H) >> 9)
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(en) <= uint32(cK) {
		ab = aa
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(eo+cK<<2)))
	if bb == 0 {
		ab = aa
		goto u
	}
	cL = bb + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if ep&1 != 0 {
		goto a2
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eq
a3:
	ab = cM + H&511<<3 + 8
u:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a8 + 12
	if ab == 0 {
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bc = er
t:
	I = bc
a5:
	es = base.B2i32(I == 0)
	if I == 0 {
		ac = es
		goto f
	}
	cN = I + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if et&32 != 0 {
		goto a6
	}
	bd = cN
a7:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ev == 95 {
		h = a7
		goto a
	}
	ac = bd
f:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ad = ew
	be = ac
	bf = a7
	bg = cG
	ae = cH
	goto L
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = b8
	aN = dZ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	cd = base.B2i32(cc == c)
	if cc == c {
		cG = cd
		cH = C
		goto o
	}
	ce = aN + 4
	cf = cb - 1
	if cf != 0 {
		cb = cf
		aN = ce
		goto a8
	}
	aO = ce
	aP = cd
	goto aQ
c:
	Y = aY
	goto s
a9:
	aY = 1
	goto c
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = aQ
	D = d0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < 2 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ch <= 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = d1
	ci = ch
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == d2 {
		goto bc
	}
	cj = ci - 1
	if cj != 0 {
		aR = aR + 4
		ci = cj
		goto bb
	}
v:
	ck = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if 0 < ck {
		goto bd
	}
be:
	aT = *(*int32)(unsafe.Add(a, uint32(W+12)))
	d5 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if 1 < uint32(aT) {
		W = aT
		D = d5
		goto ba
	}
	cn = aT
	goto aS
bc:
	Y = 1
	goto s
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = 0
	cl = ck
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS+d3)))
	if d4 == c {
		goto a9
	}
	cm = cl - 1
	if cm != 0 {
		aS = aS + 4
		cl = cm
		goto bf
	}
	goto be
r:
	d9 = *(*int32)(unsafe.Add(a, uint32(X+104)))
	cq = d9
	goto aT
aV:
	cu = ct - 1
	if cu != 0 {
		ct = cu
		aW = aW + 4
		goto aU
	}
	goto r
d:
	if uint32(E) < 2 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cz <= 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	a4 = ee
	cA = cz
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == ef {
		goto bh
	}
	cB = cA - 1
	if cB != 0 {
		a4 = a4 + 4
		cA = cB
		goto bg
	}
w:
	cC = 0
	if uint32(F) < 2 {
		a6 = cC
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cD <= 0 {
		a6 = cC
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	a5 = 0
	cE = cD
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a5+eg)))
	if eh == c {
		goto bj
	}
	cF = cE - 1
	if cF != 0 {
		a5 = a5 + 4
		cE = cF
		goto bi
	}
	G = 0
	goto e
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if a2 != 0 {
		goto bk
	}
	cy = 0
bl:
	if Z != 0 {
		a1 = cx
		a2 = cy
		a3 = Z
		goto aW
	}
	E = cx
	F = aZ
	goto d
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	cy = eb
	goto bl
bh:
	G = 1
	goto e
g:
	G = a6
	goto e
bj:
	a6 = 1
	goto g
aY:
	H = int32(uint32(c) >> 4)
	goto aZ
a0:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ba = em
	goto a1
a2:
	cM = cL
	goto a3
a4:
	I = 0
	goto a5
a6:
	eu = *(*int32)(unsafe.Add(a, uint32(cN)))
	bd = eu
	goto a7
M:
	cP = 0
	ey = m.G1
	if ey == 2 {
		goto bm
	}
	ag = 16859202
	bh = 24
	bi = ad
	cQ = cP
bn:
	eH = m.G1
	if eH == 2 {
		goto bo
	}
	cR = cP
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	bj = cQ
br:
	eQ = m.G1
	cS = 0
	if base.B2i32(eQ == cS)|base.B2i32(cR == cS) != 0 {
		goto bs
	}
	cT = ag
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e3 = m.G1
	if e3 == 1 {
		n = d
		o = ad
		p = be
		q = bf
		r = bg
		s = ae
		t = 0
		goto b
	}
	bk = cU
	goto N
bm:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	eE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = eD
	bh = eE
	bi = eF
	cQ = eG
	goto bn
bv:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	cU = 0
	goto x
bo:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cR = eN
	goto bp
bq:
	eP = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = eP
	goto br
bs:
	m.StepsLeft = b - 1
	eR = Fn5801(m, bj, ag, bh, bi)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bv
	}
	cT = eR
	goto bt
bu:
	cU = cT
	goto x
O:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bk
	e6 = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = e6
	aj = e5
	ak = 1
	al = g + 16
	goto P
Q:
	bl = 1
	m.StepsLeft = b - 1
	e8 = Fn6899(m, aj, ai, bl, al)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bl {
		n = d
		o = ai
		p = aj
		q = ak
		r = al
		s = ae
		t = bl
		goto b
	}
	cV = e8
	goto R
S:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	fc = fb | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(fc)
	h = ak
	goto a
T:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+128))
	cW = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	L = base.B2i32(1 < uint32(cW))
	f = cW
	goto U
V:
	if L != 0 {
		an = am
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = f
	N = g + 48
	goto W
X:
	m.StepsLeft = b - 1
	Fn4617(m, d, 16932552, N)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		n = d
		o = N
		p = L
		q = f
		r = J
		s = K
		t = 2
		goto b
	}
	goto Y
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	x = cX
	O = fl
	ao = base.B2i32(cX != fk)
	goto ac
ad:
	if ao != 0 {
		aq = x
		bp = O
		c0 = ao
		goto aj
	}
	cY = x << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	ap = cY
	goto ae
af:
	m.StepsLeft = b - 1
	fo = Fn2886(m, O, ap, 4, x)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		n = d
		o = an
		p = x
		q = f
		r = O
		s = ap
		t = 3
		goto b
	}
	bo = fo
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = fr
	goto ai
ak:
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c1
	c2 = bp + aq<<2
	*(*int32)(unsafe.Add(a, uint32(c2))) = an
	c3 = c2
	c4 = c1
	goto al
am:
	bs = 0
	fu = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if bt == bs {
		h = bs
		goto a
	}
	ar = bt
	as = base.B2i32(1 < uint32(bt))
	y = bs
	goto an
ao:
	if as != 0 {
		i = ar
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	at = g + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4617(m, d, 16932552, at)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = d
		o = at
		p = as
		q = y
		r = bq
		s = br
		t = 4
		goto b
	}
	goto ar
at:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	P = fC
	z = c7
	au = fA | -2147483648
	av = base.B2i32(c7 != fB)
	goto au
av:
	if av != 0 {
		bv = P
		ax = z
		da = av
		goto aB
	}
	c8 = z << 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c8
	aw = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	fF = Fn2886(m, P, aw, 4, z)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = P
		o = i
		p = z
		q = y
		r = au
		s = aw
		t = 5
		goto b
	}
	bu = fF
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = fI
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(ax<<2+bv))) = au
	h = y
	goto a
aD:
	aA = 1
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(j)+128))
	fL = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if dc == by {
		Q = db
		R = by
		goto h
	}
	bA = db
	bB = fL
	bC = dc
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if 2 <= uint32(aB) {
		goto bx
	}
	if aB != 1 {
		Q = bA
		R = bC
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+236))
	m.StepsLeft = b - 1
	fO = Fn3705(m, e, fN)
	a = m.M
	b = m.StepsLeft
	aC = fO
i:
	if e == 3889 {
		h = aA
		goto a
	}
	if aC == 0 {
		h = aA
		goto a
	}
	fT = base.B2i32(uint32(e) < 175)
	if uint32(e) < 175 {
		aF = fT
		goto j
	}
	dm = e & 14
	if dm != 0 {
		aF = dm
		goto j
	}
	aD = 0
	fU = m.G0
	bG = fU - 16
	if 174 < uint32(e) {
		goto by
	}
	S = e
bz:
	if S == 0 {
		bK = aD
		goto y
	}
	fV = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(fV) <= uint32(S) {
		bK = aD
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bH
	dn = bH + 20
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bH+16))))
	if fW&1 == 0 {
		goto bA
	}
	bI = dn
bB:
	do = int32(uint32(S) >> 9)
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(fY) <= uint32(do) {
		aE = aD
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(fZ+do<<2)))
	if bJ == 0 {
		aE = aD
		goto z
	}
	dp = bJ + 20
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+16))))
	if f0&1 != 0 {
		goto bC
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = f1
bD:
	aE = dq + S&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bG + 12
	if aE == 0 {
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	bK = f2
y:
	T = bK
bF:
	f3 = base.B2i32(T == 0)
	if T == 0 {
		aF = f3
		goto j
	}
	dr = T + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if f4&32 != 0 {
		goto bG
	}
	bL = dr
bH:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if f6 == 95 {
		h = aA
		goto a
	}
	aF = bL
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+156))
	aG = f7
	bM = aF
	bN = aA
	goto aE
h:
	if uint32(Q) < 2 {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if df <= 0 {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = fP
	dg = df
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if e == fQ {
		goto bJ
	}
	dh = dg - 1
	if dh != 0 {
		bD = bD + 4
		dg = dh
		goto bI
	}
A:
	di = 0
	if uint32(R) < 2 {
		bF = di
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dj <= 0 {
		bF = di
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = 0
	dk = dj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bE+fR)))
	if fS == e {
		goto bL
	}
	dl = dk - 1
	if dl != 0 {
		bE = bE + 4
		dk = dl
		goto bK
	}
	aC = 0
	goto i
bx:
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if bB != 0 {
		goto bM
	}
	de = 0
bN:
	if aB != 0 {
		bA = dd
		bB = de
		bC = aB
		goto bw
	}
	Q = dd
	R = by
	goto h
bM:
	fM = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	de = fM
	goto bN
bJ:
	aC = 1
	goto i
k:
	aC = bF
	goto i
bL:
	bF = 1
	goto k
by:
	S = int32(uint32(e) >> 4)
	goto bz
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dn)))
	bI = fX
	goto bB
bC:
	dq = dp
	goto bD
bE:
	T = 0
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	bL = f5
	goto bH
aF:
	ds = 0
	f9 = m.G1
	if f9 == 2 {
		goto bO
	}
	aI = 16859202
	bO = 24
	bP = aG
	dt = ds
bP:
	gi = m.G1
	if gi == 2 {
		goto bQ
	}
	du = ds
bR:
	gq = m.G1
	if gq == 0 {
		goto bS
	}
	bQ = dt
bT:
	gs = m.G1
	dv = 0
	if base.B2i32(gs == dv)|base.B2i32(du == dv) != 0 {
		goto bU
	}
	dw = aI
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gF = m.G1
	if gF == 1 {
		n = j
		o = aG
		p = bM
		q = bN
		r = ay
		s = az
		t = 6
		goto b
	}
	bR = dx
	goto aG
bO:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	gf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = ge
	bO = gf
	bP = gg
	dt = gh
	goto bP
bX:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bQ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	dx = 0
	goto B
bQ:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	du = gp
	goto bR
bS:
	gr = *(*int32)(unsafe.Add(a, _consts[16]))
	bQ = gr
	goto bT
bU:
	m.StepsLeft = b - 1
	gt = Fn5801(m, bQ, aI, bO, bP)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bX
	}
	dw = gt
	goto bV
bW:
	dx = dw
	goto B
aH:
	gH = *(*int32)(unsafe.Add(a, uint32(j)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	gI = *(*int32)(unsafe.Add(a, _consts[15]))
	bS = gI
	bT = gH
	bU = 1
	goto aI
aJ:
	dy = 1
	m.StepsLeft = b - 1
	gK = Fn6899(m, bT, bS, dy, g)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == dy {
		n = j
		o = bS
		p = bT
		q = bU
		r = ay
		s = az
		t = 7
		goto b
	}
	goto aK
aL:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	gO = gN | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(gO)
	goto aM
aN:
	m.G0 = g - -64
	m.StepsLeft = b
	return h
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if b != 0 {
		goto l
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = i
	J = e + 65526
	if 10 <= i {
		goto p
	}
	bz = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(bz)
	j = i + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = j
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
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	R = k
	l = a0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	T = int32(int64(a1) | int64(S<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(T)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if 16-u < l {
		goto y
	}
	v = l + u
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = v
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	a5 = int32(uint32(S) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(a5)
	v = Y + u - X
	goto z
l:
	if s == b {
		goto A
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	aa = N + b<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(ac)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if 16-w < c {
		goto B
	}
	x = w + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = x
	n = x
	ai = e
D:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-z < n {
		goto E
	}
	g = z + n
	A = y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = g
	B = ai + 65533
	if 15 <= g {
		goto G
	}
	bj = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(bj)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(ba)
	x = w + ah - ag
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	ao = 16
	g = z + an - ao
	A = int32(uint32(aj) >> (uint(ao-an) % 32))
	goto F
G:
	ap = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(bi)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = h
	F = e + 65534
	if 14 <= h {
		goto J
	}
	br = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(br)
	j = h + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(C)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	aA = 16
	h = D + az - aA
	E = int32(uint32(av) >> (uint(aA-az) % 32))
	goto I
J:
	aB = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(bq)
	j = aF - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(G)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	aL = 16
	i = H + aK - aL
	I = int32(uint32(aG) >> (uint(aL-aK) % 32))
	goto o
p:
	aM = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = uint16(by)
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
func Fn2140(m *base.Module, l0 int32) int32 {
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
	cN = base.B2i32(U == 17886768)
	if U == 17886768 {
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
	Fn2295(m, s, 17886768)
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
	bR = base.B2i32(V == 17887000)
	if V == 17887000 {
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
	Fn2295(m, E, 17887000)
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
	do = Fn6911(m, ay, bo, bp, bq, 10, bX)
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
	if aB == 17887064 {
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
	Fn2295(m, aA, 17887064)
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
	em = Fn6911(m, aJ, by, bz, bA, 10, bB)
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
	Fn2296(m, O, 16813714)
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
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = eG
	goto at
au:
	m.StepsLeft = b - 1
	Fn2269(m, aW, 16813677, 0)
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
	Fn2296(m, P, 16813657)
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
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = eO
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2269(m, a4, 16813621, 0)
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
	Fn2296(m, at, 16778210)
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
func Fn2519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, a9, d int32
	var C, v, av, ba, q, cB, cC, cD, cE, cF, cG, cH, e, cI, cJ, aw int32
	var I, n, cK, bb, bc, bd, cL, cM, ax, cN, be, cO, cP, bf, l, cQ int32
	var ay, cR, cS, cT, cU, cV, az, cW, cX, cY, r, bg, bh, cZ, c0, c1 int32
	var c2, c3, c4, c5, J, c6, c7, bi, Z, D, c8, c9, da, K, db, bj int32
	var dc, bk, dd, de, aA, df, L, dg, bl, dh, bm, di, aB, dj, aa, dk int32
	var dl, dm, bn, dn, do, bo, ab, bp, dp, dq, dr, bq, ds, ac, ad, ae int32
	var dt, du, dv, dw, dx, dy, aC, dz, dA, dB, br, bs, dC, af, dD, bt int32
	var dE, ag, dF, bu, dG, dH, dI, dJ, dK, bv, dL, dM, w, bw, dN, dO int32
	var dP, dQ, dR, dS, dT, bx, dU, dV, aD, dW, dX, aE, dY, by, bz, dZ int32
	var d0, bA, bB, d1, d2, d3, d4, d5, d6, d7, bC, d8, d9, ea, bD, eb int32
	var c, ec, aF, aG, E, ed, bE, ee, ef, eg, eh, ei, bF, ej, ek, x int32
	var bG, el, em, en, eo, ep, eq, er, bH, es, et, aH, eu, ev, aI, ew int32
	var bI, bJ, ex, ey, bK, bL, ez, eA, eB, eC, eD, eE, eF, bM, eG, eH int32
	var eI, bN, eJ, aJ, eK, F, eL, ah, N, ai, eM, bO, eN, eO, eP, eQ int32
	var bP, aj, eR, bQ, bR, y, aK, z, eS, ak, aL, aM, eT, eU, eV, bS int32
	var eW, bT, eX, s, eY, eZ, e0, aN, bU, e1, e2, bV, e3, G, o, p int32
	var al, e4, bW, e5, e6, e7, aO, e8, aP, e9, fa, fb, bX, O, fc, fd int32
	var fe, ff, aQ, t, fg, aR, fh, fi, fj, fk, fl, fm, fn, bY, fo, fp int32
	var fq, fr, fs, ft, fu, bZ, fv, b0, b1, P, b2, fw, fx, b3, fy, fz int32
	var b4, aS, fA, fB, fC, fD, fE, fF, b5, fG, fH, fI, fJ, fK, b6, fL int32
	var aT, fM, am, fN, fO, A, fP, b7, fQ, fR, fS, an, fT, ao, fU, fV int32
	var fW, ap, fX, b8, b9, fY, fZ, ca, aU, H, f0, cb, cc, cd, aV, aW int32
	var f1, aq, f2, f3, f4, f5, Q, R, S, T, f6, f7, f8, aX, aY, aZ int32
	var a0, f9, ga, gb, U, ar, V, W, gc, gd, ce, X, as, ge, cf, a1 int32
	var gf, cg, ch, at, gg, gh, gi, ci, cj, ck, a2, gj, gk, gl, gm, gn int32
	var gp, gq, a3, gr, gs, gt, au, a4, a5, gu, gv, gw, gx, gy, gz, gA int32
	var a6, gB, cl, gC, gD, a7, gE, cm, gF, gG, cn, co, gH, gI, gJ, gK int32
	var gL, gM, a8, gN, gO, gP, gQ, gR, f, g, h, i, j, k, gS, gT int32
	var gU, gV, gW, gX, B, gY, gZ, g0 int32
	Y = 0
	cp = m.G1
	if cp == 2 {
		goto q
	}
	a9 = l0
	d = l1
	C = l2
	v = l3
	av = Y
	ba = Y
	q = Y
r:
	cB = m.G1
	if cB == 2 {
		goto s
	}
	e = Y
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	I = a9
	n = ba
v:
	cK = m.G1
	if cK|I == 0 {
		goto w
	}
	cN = m.G1
	be = 0
	if base.B2i32(cN == be)|base.B2i32(e == be) != 0 {
		goto x
	}
	bf = av
y:
	l = bf
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	af = C
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	ag = I
D:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	c = v
F:
	ec = m.G1
	if ec == 0 {
		goto G
	}
	aG = ag
	E = af
H:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aJ = aG
J:
	eK = m.G1
	if eK == 0 {
		goto K
	}
	F = aJ
L:
	eL = m.G1
	if eL == 0 {
		goto M
	}
	N = F
	ai = E
N:
	eM = m.G1
	if N != 0 {
		goto O
	}
	bO = 1
P:
	if bO != 0 {
		goto Q
	}
	aj = ai
R:
	eR = m.G1
	if eR == 0 {
		goto S
	}
	y = N
	aK = aj
	z = q
T:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	aM = aK
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	bS = aM
Z:
	eW = m.G1
	if eW == 0 {
		goto aa
	}
	G = y
	o = bS
	p = l
	al = z
ab:
	e4 = m.G1
	if G != 0 {
		goto ac
	}
	bW = 1
ad:
	if bW != 0 {
		goto ae
	}
	aP = al
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	bX = aP
ah:
	O = bX
ai:
	fc = m.G1
	if fc == 0 {
		goto aj
	}
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aQ = G
	t = O
am:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	aT = aQ
ao:
	fM = m.G1
	if fM != 0 {
		goto ap
	}
	am = base.B2i32(aT == 0)
aq:
	fN = m.G1
	if fN == 0 {
		goto ar
	}
	A = am
as:
	fP = m.G1
	if A != 0 {
		goto at
	}
	b7 = 1
au:
	if b7 != 0 {
		goto av
	}
	ao = p
aw:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	ap = ao
ay:
	fX = m.G1
	if fX == 0 {
		goto az
	}
	b8 = A
	b9 = ap
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	ca = b9
aC:
	aU = b8
	H = ca
g:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	cc = aU
aE:
	cd = cc
	aV = H
	aW = t
aF:
	f1 = m.G1
	if f1 == 0 {
		goto aG
	}
	aq = cd
aH:
	f2 = m.G1
	if f2 == 0 {
		goto aI
	}
aJ:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
d:
	f5 = m.G1
	if f5 == 0 {
		goto aL
	}
	Q = aq
	R = o
	S = aV
	T = aW
e:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
aN:
	f8 = m.G1
	if f8 == 0 {
		goto aO
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
aP:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	U = aX
	ar = aY
	V = aZ
	W = a0
f:
	gc = m.G1
	if gc == 0 {
		goto aT
	}
	at = ar
aU:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	gi = m.G1
	if gi == 0 {
		goto aX
	}
	ci = U
	cj = at
	ck = V
	a2 = W
aY:
	gj = m.G1
	if gj == 0 {
		goto aZ
	}
a0:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 15) != 0 {
		goto a1
	}
a2:
	gR = m.G1
	if gR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = cu
	d = cA
	C = cv
	v = cw
	av = cx
	ba = cy
	q = cz
	goto r
a:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 28
	m.StepsLeft = b
	return 0
s:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto t
u:
	cJ = m.G0
	aw = cJ - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	I = base.B2i32(v != 2)
	n = aw
	goto v
w:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	if bc < bb {
		ax = bb
		goto h
	}
	bd = bc & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	if cL <= bd {
		ax = 0
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[24])))
	ax = cM
h:
	l = ax
	goto z
x:
	m.StepsLeft = b - 1
	cO = Fn1847(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = I
		g = C
		h = v
		i = av
		j = q
		k = 0
		goto a
	}
	bf = cO
	goto y
A:
	ay = 0
	cR = m.G1
	if cR == 2 {
		goto a4
	}
	r = C
	bg = ay
	bh = ay
a5:
	cZ = m.G1
	if cZ == 2 {
		goto a6
	}
	J = ay
a7:
	c6 = m.G1
	if c6 == 0 {
		goto a8
	}
	Z = bg
	D = bh
a9:
	c8 = m.G1
	if c8 == 0 {
		goto ba
	}
	K = Z
bb:
	db = m.G1
	if K != 0 {
		goto bc
	}
	bj = 1
bd:
	if bj != 0 {
		goto be
	}
	L = K
bf:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(J == 1) != 0 {
		goto bg
	}
	aB = r
bh:
	dj = m.G1
	if dj == 0 {
		goto bi
	}
	aa = aB
bj:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(J == 2) != 0 {
		goto bk
	}
	bn = aa
bl:
	dn = m.G1
	if dn == 0 {
		goto bm
	}
	bo = bn
bn:
	ab = bo
	bp = L
bo:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(J == 3) != 0 {
		goto bp
	}
	bq = ab
bq:
	ds = m.G1
	if ds == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = 1
	dC = m.G1
	if dC == bs {
		f = I
		g = C
		h = v
		i = l
		j = q
		k = bs
		goto a
	}
	af = br
	goto B
a4:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	r = cW
	bg = cY
	bh = cX
	goto a5
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ae
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	br = 0
	goto i
a6:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	J = c5
	goto a7
a8:
	c7 = m.G0
	bi = c7 - 16
	m.G0 = bi
	Z = base.B2i32(r == 0)
	D = bi
	goto a9
ba:
	if Z != 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9&31 == 5 {
		ab = r
		bp = Z
		goto bo
	}
j:
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	K = da
	goto bb
bc:
	bj = db
	goto bd
be:
	dc = m.G1
	bk = 0
	if base.B2i32(dc == bk)|base.B2i32(J == bk) != 0 {
		goto bs
	}
	aA = K
bt:
	df = m.G1
	if df == 0 {
		goto bu
	}
bv:
	L = aA
	goto bf
bs:
	m.StepsLeft = b - 1
	dd = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ac = r
		ad = K
		ae = 0
		goto b
	}
	aA = dd
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[25])) = aA
	goto bv
bg:
	bl = 0
	m.StepsLeft = b - 1
	dh = Fn7037(m, r, L, bl, bl, r)
	a = m.M
	b = m.StepsLeft
	bm = 1
	di = m.G1
	if di == bm {
		ac = r
		ad = L
		ae = bm
		goto b
	}
	aB = dh
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aB
	aa = D + 12
	goto bj
bk:
	m.StepsLeft = b - 1
	dl = Fn5880(m, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ac = aa
		ad = L
		ae = 2
		goto b
	}
	bn = dl
	goto bl
bm:
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bo = do
	goto bn
bp:
	m.StepsLeft = b - 1
	dq = Fn2559(m, ab)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ac = ab
		ad = bp
		ae = 3
		goto b
	}
	bq = dq
	goto bq
br:
	m.G0 = D + 16
	br = bq
	goto i
C:
	bt = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = af
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = dE
	goto D
E:
	bu = 0
	dG = m.G1
	if dG == 2 {
		goto bw
	}
	w = ag
	bw = bu
bx:
	dN = m.G1
	if dN == 2 {
		goto by
	}
	bx = bu
bz:
	dU = m.G1
	if dU == 0 {
		goto bA
	}
	aD = bw
bB:
	dW = m.G1
	if dW == 0 {
		goto bC
	}
	aE = aD
bD:
	dY = m.G1
	by = 0
	if base.B2i32(dY == by)|base.B2i32(bx == by) != 0 {
		goto bE
	}
	bA = w
bF:
	bB = bA
bG:
	d1 = m.G1
	if d1 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		f = ag
		g = af
		h = v
		i = l
		j = q
		k = 2
		goto a
	}
	c = bD
	goto F
bw:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bv)))
	dM = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	w = dL
	bw = dM
	goto bx
bI:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = w
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bD = 0
	goto k
by:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = dT
	goto bz
bA:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = base.B2i32(dV&18432 == 2048)
	goto bB
bC:
	if aD != 0 {
		bB = w
		goto bG
	}
	m.StepsLeft = b - 1
	dX = Fn4331(m, w)
	a = m.M
	b = m.StepsLeft
	aE = dX
	goto bD
bE:
	bz = 1
	m.StepsLeft = b - 1
	dZ = Fn5806(m, aE, w, bz)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bz {
		goto bI
	}
	bA = dZ
	goto bF
bH:
	bD = bB
	goto k
G:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	aG = aF
	E = aF
	goto H
I:
	bE = 0
	ee = m.G1
	if ee == 2 {
		goto bJ
	}
	x = E
	bG = bE
bK:
	el = m.G1
	if el == 2 {
		goto bL
	}
	bH = bE
bM:
	es = m.G1
	if es == 0 {
		goto bN
	}
	aH = bG
bO:
	eu = m.G1
	if eu == 0 {
		goto bP
	}
	aI = aH
bQ:
	ew = m.G1
	bI = 0
	if base.B2i32(ew == bI)|base.B2i32(bH == bI) != 0 {
		goto bR
	}
	bK = x
bS:
	bL = bK
bT:
	ez = m.G1
	if ez == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eJ = m.G1
	if eJ == 1 {
		f = aG
		g = E
		h = c
		i = l
		j = q
		k = 3
		goto a
	}
	aJ = bN
	goto J
bJ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	ek = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	x = ej
	bG = ek
	goto bK
bV:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = x
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	bN = 0
	goto l
bL:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bH = er
	goto bM
bN:
	et = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = base.B2i32(et&18432 == 2048)
	goto bO
bP:
	if aH != 0 {
		bL = x
		goto bT
	}
	m.StepsLeft = b - 1
	ev = Fn4331(m, x)
	a = m.M
	b = m.StepsLeft
	aI = ev
	goto bQ
bR:
	bJ = 1
	m.StepsLeft = b - 1
	ex = Fn5806(m, aI, x, bJ)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bJ {
		goto bV
	}
	bK = ex
	goto bS
bU:
	bN = bL
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	F = base.B2i32(d == 0)
	goto L
M:
	if F != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	if d&3 != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&2048 != 0 {
		Q = F
		R = ah
		S = l
		T = q
		goto e
	}
	N = base.B2i32(ah&16415 != 16389)
	ai = ah
	goto N
O:
	bO = eM
	goto P
Q:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto bW
	}
bX:
	eP = m.G1
	if eP != 0 {
		goto bY
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = eQ
bZ:
	aj = bP
	goto R
bW:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = N
		g = ai
		h = c
		i = l
		j = q
		k = 4
		goto a
	}
	goto bX
bY:
	bP = ai
	goto bZ
S:
	if aj&31 != 12 {
		aX = N
		aY = aj
		aZ = l
		a0 = q
		goto aP
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bR = bQ & -2
	y = bR
	aK = bR
	z = bQ
	goto T
U:
	ak = aK
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 17888592 {
		bS = ak
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aL != 0 {
		ak = aL
		goto b0
	}
	aM = aL
	goto V
W:
	m.StepsLeft = b - 1
	Fn2295(m, y, 17888592)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = y
		g = aM
		h = c
		i = l
		j = z
		k = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bT = d + 20
	if z&1 == 0 {
		goto b1
	}
	s = bT
b2:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if eY != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if eZ&-3 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e0 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = l
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = aN + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if e1&32 != 0 {
		goto b3
	}
	bV = bU
b4:
	e3 = *(*int32)(unsafe.Add(a, _consts[26]))
	G = base.B2i32(e3 == 0)
	o = s
	p = bV
	al = aN
	goto ab
b1:
	eX = *(*int32)(unsafe.Add(a, uint32(bT)))
	s = eX
	goto b2
b3:
	e2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = e2
	goto b4
ac:
	bW = e4
	goto ad
ae:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 6) != 0 {
		goto b5
	}
	aO = al
b6:
	e8 = m.G1
	if e8 == 0 {
		O = aO
		goto ai
	}
	aP = aO
	goto af
b5:
	m.StepsLeft = b - 1
	e6 = Fn6365(m, 1625, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		f = G
		g = o
		h = c
		i = p
		j = al
		k = 6
		goto a
	}
	aO = e6
	goto b6
ag:
	m.StepsLeft = b - 1
	fa = Fn8010(m, p)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = G
		g = o
		h = c
		i = p
		j = aP
		k = 7
		goto a
	}
	bX = fa
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	goto ak
al:
	if O != 0 {
		cd = G
		aV = p
		aW = O
		goto aF
	}
	fe = 18815604
	ff = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = fe
	t = ff
	goto am
an:
	aR = 0
	fh = m.G1
	if fh == 2 {
		goto b7
	}
	bY = aR
b8:
	fo = m.G1
	if fo == 2 {
		goto b9
	}
	bZ = aR
ca:
	fv = m.G1
	if fv == 0 {
		goto cb
	}
	b1 = t
	P = bY
	b2 = aR
cc:
	fw = m.G1
	if fw == 0 {
		goto cd
	}
ce:
	fx = m.G1
	b3 = 0
	if base.B2i32(fx == b3)|base.B2i32(bZ == b3) != 0 {
		goto cf
	}
cg:
	fz = m.G1
	if fz != 0 {
		goto ch
	}
	b4 = 1
ci:
	aS = b4
m:
	fA = m.G1
	if fA == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		f = aQ
		g = o
		h = c
		i = p
		j = t
		k = 8
		goto a
	}
	aT = b6
	goto ao
b7:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bY = fn
	goto b8
ck:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + b5
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = P
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + b5
	b6 = 0
	goto n
b9:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bZ = fu
	goto ca
cb:
	b0 = t - 33
	b1 = b0
	P = 0
	b2 = base.B2i32(15 < uint32(b0))
	goto cc
cd:
	if b2 != 0 {
		aS = P
		goto m
	}
	if int32(1)<<(uint(b1)%32)&33025 == 0 {
		aS = P
		goto m
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2855(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto ck
	}
	goto cg
ch:
	b4 = P
	goto ci
cj:
	b6 = aS
	goto n
ap:
	am = aT
	goto aq
ar:
	if am != 0 {
		b8 = am
		b9 = p
		goto aA
	}
	fO = *(*int32)(unsafe.Add(a, _consts[26]))
	A = base.B2i32(fO == 0)
	goto as
at:
	b7 = fP
	goto au
av:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 9) != 0 {
		goto cl
	}
	an = p
cm:
	fT = m.G1
	if fT == 0 {
		goto cn
	}
	ao = an
	goto aw
cl:
	m.StepsLeft = b - 1
	fR = Fn6365(m, 1625, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = A
		g = o
		h = c
		i = p
		j = t
		k = 9
		goto a
	}
	an = fR
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	aU = A
	H = an
	goto g
ax:
	m.StepsLeft = b - 1
	fV = Fn8010(m, ao)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = A
		g = o
		h = c
		i = ao
		j = t
		k = 10
		goto a
	}
	ap = fV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	aU = A
	H = ap
	goto g
aB:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = fZ
	goto aC
aD:
	cb = base.B2i32(H == 0)
	if H == 0 {
		ci = cb
		cj = o
		ck = H
		a2 = t
		goto aY
	}
	cc = cb
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = c
	aq = base.B2i32(c == 0)
	goto aH
aI:
	if aq != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2743(m, d, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = aq
		g = o
		h = c
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto d
aL:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
aM:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		f = Q
		g = R
		h = c
		i = S
		j = T
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16815667)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = aX
		g = aY
		h = c
		i = aZ
		j = a0
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	gd = *(*int32)(unsafe.Add(a, _consts[28]))
	if d == 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	X = d + 4
c:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if as == 0 {
		goto co
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ge&8220 != 0 {
		goto cp
	}
	cg = as
cq:
	ch = cg
cr:
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	at = gd
	goto aU
o:
	switch d {
	case 0:
		X = 18650180
		goto c
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if d&1 != 0 {
		goto cu
	}
	ce = 18651740
cv:
	X = ce
	goto c
ct:
	X = 18650176
	goto c
cs:
	X = 18650172
	goto c
cu:
	ce = 18650108
	goto cv
co:
	ch = 0
	goto cr
cp:
	cf = as
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gf&8220 != 0 {
		cf = a1
		goto cw
	}
	cg = a1
	goto cq
aV:
	m.StepsLeft = b - 1
	Fn2269(m, at, 16957098, n)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		f = U
		g = at
		h = c
		i = V
		j = W
		k = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto a0
a1:
	gl = m.G1
	if gl == 2 {
		goto cx
	}
	au = 16848985
	a4 = a2
	a5 = c
cy:
	gu = m.G1
	if gu == 2 {
		goto cz
	}
	a6 = 0
cA:
	gB = m.G1
	cl = 0
	if base.B2i32(gB == cl)|base.B2i32(a6 == cl) != 0 {
		goto cB
	}
	a7 = au
cC:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(a6 == 1) != 0 {
		goto cD
	}
cE:
	gG = m.G1
	if gG == 0 {
		goto cF
	}
cG:
	gQ = m.G1
	if gQ == 1 {
		f = ci
		g = cj
		h = c
		i = ck
		j = a2
		k = 15
		goto a
	}
	goto a2
cx:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 12
	gq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(a3)))
	gs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	au = gr
	a4 = gs
	a5 = gt
	goto cy
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = co
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a5
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	goto cG
cz:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	a6 = gA
	goto cA
cB:
	m.StepsLeft = b - 1
	gC = Fn2375(m, au, a4, a5)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cn = au
		co = 0
		goto p
	}
	a7 = gC
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn2398(m, a7)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gF = m.G1
	if gF == cm {
		cn = a7
		co = cm
		goto p
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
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
	cK = base.B2i32(ao == 17889516)
	if ao == 17889516 {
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
	Fn2295(m, O, 17889516)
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
	if aI == 18001724 {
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
	Fn2295(m, aq, 18001724)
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
	Fn2296(m, ar, 16891472)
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
	gt = *(*int32)(unsafe.Add(a, _consts[29]))
	bK = gt
	goto bj
bk:
	m.StepsLeft = b - 1
	gv = Fn1339(m, bK, aP)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[30]))
	g8 = *(*int32)(unsafe.Add(a, _consts[16]))
	bO = g8
	bP = g7
	goto bt
bu:
	m.StepsLeft = b - 1
	ha = Fn5801(m, bO, aV, bN, bP)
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
	hG = *(*int32)(unsafe.Add(a, _consts[31]))
	aY = hG
	aZ = dz ^ au - dz
	goto bD
bE:
	bS = 1
	m.StepsLeft = b - 1
	hI = Fn1529(m, aY, bS, bS)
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
	ig = *(*int32)(unsafe.Add(a, _consts[31]))
	a1 = ig
	a2 = dL ^ aw - dL
	goto bR
bS:
	bX = 1
	m.StepsLeft = b - 1
	ii = Fn1529(m, a1, bX, bX)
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
	iP = *(*int32)(unsafe.Add(a, _consts[31]))
	a4 = iP
	a5 = dX ^ ay - dX
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	iR = Fn1529(m, a4, b2, b2)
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
	jo = *(*int32)(unsafe.Add(a, _consts[31]))
	a6 = jo
	a7 = d9 ^ aA - d9
	goto cj
ck:
	b7 = 1
	m.StepsLeft = b - 1
	jq = Fn1529(m, a6, b7, b7)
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
	jG = Fn1341(m, 4, a8)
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
	j2 = Fn8120(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = *(*int32)(unsafe.Add(a, _consts[32]))
	cc = j2
	cd = j3
	goto cx
cy:
	el = 0
	m.StepsLeft = b - 1
	j5 = Fn6211(m, aB, cc, cd, el)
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
	kk = Fn6218(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = kk
	goto cD
aC:
	m.StepsLeft = b - 1
	km = Fn1341(m, 4, v)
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
	kp = Fn1353(m, e, ba)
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
	kQ = Fn2886(m, bg, aD, 4, bf)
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
	kU = Fn4351(m, K)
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
	Fn2296(m, aE, 16865324)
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
func Fn3438(m *base.Module, l0 int32) int32 {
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
	Fn5838(m, l)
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
	dz = Fn7962(m, S, z)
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
	dH = Fn3291(m, p)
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
	dO = Fn3331(m, l)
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
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ei = Fn4808(m, au, aw)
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
	en = Fn2297(m, W, 17995564)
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
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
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
	*(*int32)(unsafe.Add(a, _consts[27])) = er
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
	Fn5838(m, e)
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
	eL = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn6772(m, aC)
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
	e5 = Fn6775(m, aC, bd, aD)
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
	fj = Fn3331(m, q)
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
	cz = *(*int32)(unsafe.Add(a, _consts[14]))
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
	fN = Fn4808(m, aH, aJ)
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
	fS = Fn2297(m, Y, 17995564)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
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
	*(*int32)(unsafe.Add(a, _consts[27])) = fW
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
	gc = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = gc
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2269(m, aN, 16834138, 0)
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
	Fn2379(m, O)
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
	gk = *(*int32)(unsafe.Add(a, _consts[33]))
	aO = gk
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2269(m, aO, 16834138, 0)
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
	gq = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = gq
	goto aO
aP:
	gs = m.G1
	if gs == 2 {
		goto b6
	}
	aR = 16793426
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
	gI = Fn2375(m, aR, bx, by)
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
	Fn2398(m, bA)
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
	hf = *(*int32)(unsafe.Add(a, _consts[27]))
	hg = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hg
	ad = hf
	goto cl
cm:
	m.StepsLeft = b - 1
	hi = Fn2375(m, 16851380, ad, aU)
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
	hn = *(*int32)(unsafe.Add(a, _consts[35]))
	aW = hn
	goto cr
cs:
	m.StepsLeft = b - 1
	hp = Fn6774(m, ae, aW, 27)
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
	Fn2398(m, ae)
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
	hG = *(*int32)(unsafe.Add(a, _consts[33]))
	aX = hG
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2269(m, aX, 16843760, 0)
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
	Fn2379(m, P)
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
	hO = *(*int32)(unsafe.Add(a, _consts[33]))
	bS = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2269(m, bS, 16834138, 0)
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
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	dq = *(*int32)(unsafe.Add(a, _consts[25]))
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
	dt = Fn6212(m, 16841439, 7)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = aV
	goto aW
aH:
	bv = 0
	m.StepsLeft = b - 1
	dx = Fn7037(m, i, T, bv, bv, i)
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
	dB = Fn5880(m, al)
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
	dG = Fn2559(m, am)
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
		dV = *(*int32)(unsafe.Add(a, _consts[36]))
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
	dX = Fn3034(m, y, ar)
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
	eg = Fn4368(m, at, 7, 16780906, 3361)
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
	eQ = Fn3019(m, J, ay)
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
	eW = Fn3019(m, W, a6)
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
	Fn3340(m, aC, aD, ab, ac, D, N)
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
	fC = Fn4200(m, aG, cu)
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
	cz = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cz
	ad = fS
	ae = fR
	af = cz
	goto ag
ah:
	m.StepsLeft = b - 1
	fU = Fn2735(m, af, e, 11, 1610612736, 0, 16)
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
	fY = Fn3344(m, ag, C, ad, ae, aI, P)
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
	Fn6875(m, ah, 0, 3)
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
	Fn6875(m, bj, 0, 2)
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
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	cM = Fn3310(m, B, N, O)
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
	db = Fn7981(m, aC, aF, bn, Y)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = bo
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
	dt = Fn7970(m, ac, N, O, T)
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
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dP = Fn2297(m, ae, 18010064)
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
	ep = Fn2297(m, ag, 18010064)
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
	es = Fn6286(m, aL, aM)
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
	eH = Fn6378(m, 2277, t)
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
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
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
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 16881088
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
	eP = Fn3297(m, ak, 3, 2)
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
	eT = Fn4175(m, F)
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
	fg = Fn2297(m, an, 18010064)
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
	fy = Fn6378(m, 2274, ao)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[27])) = 28
	a0 = -1
	goto l
bU:
	m.StepsLeft = b - 1
	fZ = Fn7960(m, ar, as, at, au, w)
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
	f3 = Fn7960(m, ar, as, at, au, 0)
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
	gi = *(*int32)(unsafe.Add(a, _consts[27]))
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
	gC = Fn2297(m, ax, 18010064)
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
	gX = Fn6378(m, 2277, Q)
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
	hg = Fn2297(m, az, 18010064)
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
	hj = Fn6286(m, a5, a6)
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
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 16794376
	hy = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hy
	S = a7
	goto c
aZ:
	if T < 0 {
		goto ch
	}
	ci = 16881088
ci:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = ci
	hA = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hA
	goto a0
ch:
	ci = 16881606
	goto ci
a1:
	m.G0 = k + 4112
	m.StepsLeft = b
	return S
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	R = 17891008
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
	bz = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	c0 = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ay = c2
	az = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn2750(m, ay, av, aw, R)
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
	Fn2743(m, u, w)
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
	W = 17891008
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
	bK = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bK
	dI = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+328)))
	aF = dK
	aG = aE
	goto aU
aV:
	m.StepsLeft = b - 1
	dM = Fn2750(m, aF, aC, aD, W)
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
	Fn2743(m, u, t)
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
	bR = 16909922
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
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[38]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16795581, 0)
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
	eh = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16795581, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[39]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, ac, 16795559, 0)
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
	er = *(*int32)(unsafe.Add(a, _consts[39]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2269(m, ag, 16928512, ah)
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
	ew = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2269(m, aj, 16885736, ak)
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
	eB = *(*int32)(unsafe.Add(a, _consts[39]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16883112, an)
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
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = eG
	aq = e + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn2269(m, ap, 16783598, aq)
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
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = eL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2269(m, bk, 16783657, e)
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
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d7 = Fn1843(m, az)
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
	ea = *(*int32)(unsafe.Add(a, _consts[23]))
	if ea <= bV {
		bh = 0
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[24])))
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
	eG = Fn5806(m, bj, ag, bj)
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
	Fn7857(m, eV+8, b8, eY)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	e0 = Fn7578(m, 16919714, 3, eZ+40)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e2 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e2) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn6364(m, b9)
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
	fr = Fn2867(m, 576)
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
	Fn7633(m, bl, aF, bm, bn, bo)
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
	fI = Fn7640(m, ak)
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
	fL = Fn3765(m, c, aG, L)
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
	fO = *(*int32)(unsafe.Add(a, _consts[40]))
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
	fR = Fn6212(m, 16888813, 14)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = br
	goto bl
S:
	fV = *(*int32)(unsafe.Add(a, _consts[41]))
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
	gi = Fn6822(m, W, an, ap)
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
	gq = Fn6803(m, W, an, 0)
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
	gu = Fn6801(m, W, an)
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
	gL = *(*int32)(unsafe.Add(a, _consts[41]))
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
	g2 = Fn6812(m, aP, bA, cB, bB, bB)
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
	hz = *(*int32)(unsafe.Add(a, _consts[29]))
	bD = hz
	goto bW
bX:
	m.StepsLeft = b - 1
	hB = Fn1339(m, bD, aU)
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
	id = *(*int32)(unsafe.Add(a, _consts[16]))
	bG = id
	goto b6
b7:
	m.StepsLeft = b - 1
	ig = Fn5801(m, bG, aY, bE, bF)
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
	iu = Fn1353(m, R, a0)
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
	iR = *(*int32)(unsafe.Add(a, _consts[16]))
	bL = iR
	goto cg
ch:
	m.StepsLeft = b - 1
	iT = Fn5801(m, bL, ba, bJ, bK)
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
	i7 = Fn1353(m, R, bc)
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
	ja = Fn3049(m, F, X, R)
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
func Fn4047(m *base.Module, l0 int32) int32 {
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
	dv = *(*int32)(unsafe.Add(a, _consts[42]))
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
	dO = Fn6923(m, aq, aR, aS, aT, bI)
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
	ep = *(*int32)(unsafe.Add(a, _consts[31]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn1529(m, at, aZ, aZ)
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
	eI = *(*int32)(unsafe.Add(a, _consts[43]))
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
	e1 = Fn6923(m, ay, a2, a3, a4, b8)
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
	fA = Fn4368(m, H, 5, 16845228, 3377)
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
	fT = Fn2886(m, V, A, cq, aF)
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
	f7 = Fn4175(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16881606
	gb = *(*int32)(unsafe.Add(a, _consts[39]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn2269(m, aL, 16805834, g)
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
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = gw
	goto bx
by:
	cJ = 0
	m.StepsLeft = c - 1
	Fn2269(m, bn, 16786078, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16851062
	gN = *(*int32)(unsafe.Add(a, _consts[39]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2269(m, aN, 16805834, aM)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[44]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn2269(m, bu, 16880300, cZ)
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
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d2, d3, d4, d5, d6, y, d7, d8, d9, ea, eb, as, at, b1, b2 int32
	var V, ec, ed, ee, ef, eg, eh, ei, g, ej, ek, b3, W, h, el, b4 int32
	var em, au, av, en, b5, bd, eo, ep, eq, er, es, G, et, eu, ev, ew int32
	var ex, ey, be, aw, ax, ay, b6, b7, ez, eA, eB, eC, eD, eE, eF, bf int32
	var eG, eH, bg, b8, eI, eJ, eK, az, aA, bh, eL, b9, ca, eM, eN, l int32
	var eO, eP, cb, aB, aC, bi, eQ, cc, cd, ce, eR, cf, cg, ch, ci, eS int32
	var cj, eT, eU, ck, cl, cm, cn, eV, eW, eX, eY, eZ, e0, H, e1, e2 int32
	var e3, co, e4, e, e5, e6, cp, bj, e7, cq, e8, e9, I, i, fa, aD int32
	var fb, X, cr, bk, fc, aE, fd, cs, J, z, fe, ff, bl, ct, cu, fg int32
	var aF, aG, aH, fh, bm, fi, fj, fk, fl, fm, K, fn, fo, fp, fq, fr int32
	var fs, bn, aI, aJ, aK, cv, cw, ft, fu, fv, fw, fx, fy, fz, bo, fA int32
	var fB, bp, cx, fC, fD, fE, aL, aM, bq, fF, cy, cz, fG, fH, n, fI int32
	var fJ, cA, aN, aO, br, fK, cB, cC, cD, fL, cE, cF, cG, cH, fM, cI int32
	var fN, fO, cJ, cK, cL, cM, fP, fQ, fR, fS, fT, fU, L, fV, fW, fX int32
	var cN, fY, f, fZ, cO, f0, N, A, O, f1, f2, cP, cQ, f3, f4, f5 int32
	var f6, f7, f8, bs, f9, ga, gb, aP, B, bt, gc, gd, ge, gf, gg, gh int32
	var gi, Y, gj, cR, gk, gl, Z, gm, gn, cS, gp, bu, gq, gr, gs, gt int32
	var gu, bv, gv, gw, gx, aa, cT, cU, gy, gz, gA, gB, gC, gD, gE, cV int32
	var gF, cW, gG, aQ, aR, gH, cX, bw, gI, gJ, C, gK, bx, cY, gL, cZ int32
	var c0, gM, gN, gO, gP, gQ, gR, by, gS, gT, gU, c1, c2, gV, c3, c4 int32
	var aS, gW, gX, gY, aT, gZ, bz, g0, g1, g2, g3, g4, ab, g5, g6, g7 int32
	var o, c5, c6, g8, g9, ha, hb, hc, hd, he, P, hf, c7, bA, p, hg int32
	var hh, c8, c9, hi, j, hj, Q, ac, hk, da, hl, hm, hn, ad, ho, db int32
	var hp, hq, hr, hs, ht, bB, hu, ae, af, hv, hw, hx, hy, hz, dc, hA int32
	var ag, ah, ai, hB, hC, hD, hE, hF, hG, aj, hH, hI, hJ, bC, hK, dd int32
	var hL, aU, aV, aW, hM, hN, hO, hP, hQ, hR, bD, hS, hT, hU, de, hV int32
	var bE, hW, df, hX, hY, hZ, h0, aX, aY, h1, bF, h2, h3, h4, h5, h6 int32
	var R, h7, h8, h9, ia, ib, ic, bG, aZ, a0, a1, dg, dh, id, ie, ig int32
	var ih, ii, ij, ik, bH, il, im, bI, di, in, io, ip, a2, a3, bJ, iq int32
	var dj, dk, ir, is, q, it, iu, dl, a4, a5, bK, iv, dm, dn, do, iw int32
	var dp, dq, dr, ds, ix, dt, iy, iz, du, dv, dw, dx, iA, iB, iC, iD int32
	var iE, iF, S, iG, iH, iI, dy, iJ, k, iK, dz, iL, dA, dB, dC, ak int32
	var bL, bM, iM, iN, iO, dD, al, bN, bO, iP, a6, iQ, iR, dE, dF, bP int32
	var iS, dG, iT, iU, iV, iW, iX, dH, iY, bQ, iZ, i0, i1, i2, i3, i4 int32
	var i5, bR, i6, dI, i7, i8, a7, i9, ja, dJ, jb, dK, jc, dL, dM, jd int32
	var je, jf, jg, jh, ji, dN, jj, jk, jl, dO, jm, dP, am, jn, dQ, jo int32
	var jp, jq, dR, d, jr, r, s, t, u, v, js, jt, ju, jv, jw, jx int32
	var D, jy, jz, jA int32
	var dS, jB, jC, dT, an, dU, c, jD, dV, bS, ao, dW, jE, jF, ap, T float64
	var jG, a8, jH, a9, ba, bb, bc, jI, bT, aq, ar, jJ, U, dX, bU, bV float64
	var dY, dZ, bW, bX, bY, bZ, d0, E, jK, b0, w, x float64
	var d1 int64
	F = 0
	dS = float64(0)
	d2 = m.G1
	if d2 == 2 {
		goto x
	}
	as = l0
	at = l1
	b1 = F
	b2 = F
	V = F
	dT = dS
	an = dS
y:
	ec = m.G1
	if ec == 2 {
		goto z
	}
	g = F
A:
	ej = m.G1
	if ej == 0 {
		goto B
	}
	W = b1
	h = b2
	c = dT
C:
	el = m.G1
	if el == 0 {
		goto D
	}
	au = as
	av = at
E:
	en = m.G1
	b5 = 0
	if base.B2i32(en == b5)|base.B2i32(g == b5) != 0 {
		goto F
	}
	e = au
G:
	e5 = m.G1
	if e5 == 0 {
		goto H
	}
	bj = av
I:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	e9 = m.G1
	if e9 == 0 {
		d = e
		goto a
	}
	I = e
	i = bj
L:
	fa = m.G1
	if fa != 0 {
		goto M
	}
	aD = base.B2i32(i <= 0)
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	J = aD
	z = V
	ao = an
P:
	fe = m.G1
	if fe == 0 {
		goto Q
	}
	aF = I
	aG = i
	aH = J
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	f = aF
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	N = f
	A = aG
	O = aH
j:
	f1 = m.G1
	f2 = m.G1
	if f2 != 0 {
		goto V
	}
	cP = base.B2i32(uint32(A) < 15)
W:
	if cP != 0 {
		goto X
	}
	cQ = 1
Y:
	if cQ != 0 {
		goto Z
	}
	df = N
aa:
	hX = m.G1
	if hX == 0 {
		goto ab
	}
	aX = df
	aY = A
	U = ao
ac:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	k = aX
ae:
	iK = m.G1
	if iK == 0 {
		goto af
	}
	dB = aY
	dC = O
	dY = c
	dZ = U
ag:
	ak = k
	bL = dB
	bM = dC
	bW = dY
	bX = dZ
ah:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	iO = m.G1
	if iO == 0 {
		d = ak
		goto a
	}
	dD = ak
	al = bL
	bN = bM
	bO = z
	bY = bW
	bZ = bX
ak:
	iP = m.G1
	if iP == 0 {
		goto al
	}
	a6 = dD
	E = bY
am:
	iQ = m.G1
	if iQ == 0 {
		goto an
	}
	bP = a6
ao:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	dP = bP
aq:
	am = dP
ar:
	jn = m.G1
	dQ = 0
	if base.B2i32(jn == dQ)&base.B2i32(dQ <= al) != 0 {
		d = am
		goto a
	}
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	dR = am
at:
	d = dR
a:
	jr = m.G1
	if jr == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 36
	d6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jB = *(*float64)(unsafe.Add(a, uint32(y)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	jC = *(*float64)(unsafe.Add(a, uint32(y)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	as = d7
	at = eb
	b1 = d8
	b2 = d9
	V = ea
	dT = jB
	an = jC
	goto y
b:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = v
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(D)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = h
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = u
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 36
	m.StepsLeft = b
	return 0
z:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	g = ei
	goto A
B:
	ek = m.G0
	b3 = ek - 16
	m.G0 = b3
	dU = *(*float64)(unsafe.Add(a, uint32(as+12)))
	W = base.F64_ne(dU, float64(0))
	h = b3
	c = dU
	goto C
D:
	if W != 0 {
		I = as
		i = at
		goto L
	}
	if at <= 0 {
		d = 1
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b4
	em = *(*int32)(unsafe.Add(a, _consts[45]))
	au = b4
	av = em
	goto E
F:
	bd = 0
	eo = m.G1
	if eo == 2 {
		goto av
	}
	be = au
	aw = av
	ax = 4
	ay = 20
	b6 = bd
	b7 = bd
aw:
	ez = m.G1
	if ez == 2 {
		goto ax
	}
	bf = bd
ay:
	eG = m.G1
	if eG == 0 {
		goto az
	}
	az = be
	aA = b6
	bh = b7
aA:
	eL = m.G1
	b9 = 0
	if base.B2i32(eL == b9)|base.B2i32(bf == b9) != 0 {
		goto aB
	}
	l = az
aC:
	eO = m.G1
	eP = m.G1
	if eP != 0 {
		goto aD
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if l&3 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if aB&31 != 26 {
		goto f
	}
	if aB&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB & -131078
	cd = aB
	ce = cb
aE:
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	cf = cd
	cg = ce
	ch = base.B2i32(eR&64 == 0)
aF:
	if ch != 0 {
		goto aG
	}
	ci = 1
aH:
	if ci != 0 {
		goto aI
	}
aJ:
	eU = m.G1
	if eU == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e4 = m.G1
	if e4 == 1 {
		r = au
		s = av
		t = W
		u = V
		w = c
		x = an
		v = 0
		goto b
	}
	e = co
	goto G
av:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 24
	es = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = et
	aw = ey
	ax = eu
	ay = ev
	b6 = ew
	b7 = ex
	goto aw
l:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = cn
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bh
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 24
	co = 0
	goto k
ax:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bf = eF
	goto ay
az:
	eH = m.G0
	bg = eH - 16
	m.G0 = bg
	b8 = 12
	eI = *(*int32)(unsafe.Add(a, uint32(be+28)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+b8)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+328)))
	az = eK
	aA = bg
	bh = bg + b8
	goto aA
aB:
	ca = 1
	m.StepsLeft = b - 1
	eM = Fn2736(m, az, aw, ax, ca, ay, bh)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == ca {
		ck = az
		cl = ax
		cm = ay
		cn = 0
		goto l
	}
	l = eM
	goto aC
aD:
	cf = ax
	cg = ay
	ch = aw
	goto aF
f:
	aC = int32(uint32(cb-12) >> 2)
	bi = 127
	eQ = base.B2i32(uint32(aC) < uint32(bi))
	if uint32(aC) < uint32(bi) {
		goto aL
	}
	cc = bi
aM:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cc<<19 | 1610612736
	cd = eQ
	ce = aC
	goto aE
aL:
	cc = aC
	goto aM
aG:
	ci = eO
	goto aH
aI:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(bf == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn2737(m, l)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eT = m.G1
	if eT == cj {
		ck = l
		cl = cf
		cm = cg
		cn = cj
		goto l
	}
	goto aO
aK:
	m.G0 = aA + 16
	co = l
	goto k
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = c
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cp = e6 & 8
	if cp != 0 {
		d = e
		goto a
	}
	bj = cp
	goto I
J:
	m.StepsLeft = b - 1
	Fn6705(m, e)
	a = m.M
	b = m.StepsLeft
	cq = 1
	e8 = m.G1
	if e8 == cq {
		r = e
		s = bj
		t = W
		u = V
		w = c
		x = an
		v = cq
		goto b
	}
	goto K
M:
	aD = W
	goto N
O:
	if aD != 0 {
		dD = I
		al = i
		bN = aD
		bO = V
		bY = c
		bZ = an
		goto ak
	}
	X = h + 8
	d1 = base.I64_reinterpret_f64(c)
	cr = 2047
	bk = base.I32_wrap_i64(int64(uint64(d1)>>52)) & cr
	if bk != cr {
		goto aP
	}
	dV = c
aQ:
	bS = dV
m:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aE {
		goto aR
	}
	fd = base.I32_div_u_s(0-aE, int32(3))
	cs = fd ^ -1
aS:
	if 17-cs <= i {
		d = I
		goto a
	}
	J = aE
	z = base.B2i32(base.F64_gt(c, float64(0)) == 0)
	ao = bS
	goto P
aP:
	if bk != 0 {
		*(*int32)(unsafe.Add(a, uint32(X))) = bk - 1022
		dV = base.F64_reinterpret_i64(d1&-9218868437227405313 | 4602678819172646912)
		goto aQ
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		jD = Fn8059(m, base.F64_mul(c, float64(1.8446744073709552e+19)), X)
		a = m.M
		b = m.StepsLeft
		fc = *(*int32)(unsafe.Add(a, uint32(X)))
		*(*int32)(unsafe.Add(a, uint32(X))) = fc + -64
		bS = jD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	bS = c
	goto m
aR:
	cs = int32(uint32(aE) >> 2)
	goto aS
Q:
	if z != 0 {
		N = I
		A = i
		O = J
		goto j
	}
	if 0 < J {
		goto aT
	}
	bl = int32(uint32(0-J) >> 2)
aU:
	ct = base.B2i32(bl <= i)
	if bl <= i {
		N = I
		A = i
		O = ct
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cu
	fg = *(*int32)(unsafe.Add(a, _consts[45]))
	aF = cu
	aG = fg
	aH = ct
	goto R
aT:
	ff = base.I32_div_u_s(J, int32(3))
	bl = ff ^ -1
	goto aU
S:
	bm = 0
	fi = m.G1
	if fi == 2 {
		goto aV
	}
	bn = aF
	aI = aG
	aJ = 4
	aK = 20
	cv = bm
	cw = bm
aW:
	ft = m.G1
	if ft == 2 {
		goto aX
	}
	bo = bm
aY:
	fA = m.G1
	if fA == 0 {
		goto aZ
	}
	aL = bn
	aM = cv
	bq = cw
a0:
	fF = m.G1
	cy = 0
	if base.B2i32(fF == cy)|base.B2i32(bo == cy) != 0 {
		goto a1
	}
	n = aL
a2:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto a3
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if n&3 != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN&31 != 26 {
		goto g
	}
	if aN&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN & -131078
	cC = aN
	cD = cA
a4:
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	cE = cC
	cF = cD
	cG = base.B2i32(fL&64 == 0)
a5:
	if cG != 0 {
		goto a6
	}
	cH = 1
a7:
	if cH != 0 {
		goto a8
	}
a9:
	fO = m.G1
	if fO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		r = aF
		s = aG
		t = aH
		u = z
		w = c
		x = ao
		v = 2
		goto b
	}
	f = cN
	goto T
aV:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(K)))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bn = fn
	aI = fs
	aJ = fo
	aK = fp
	cv = fq
	cw = fr
	goto aW
o:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cM
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bq
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	cN = 0
	goto n
aX:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bo = fz
	goto aY
aZ:
	fB = m.G0
	bp = fB - 16
	m.G0 = bp
	cx = 12
	fC = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+cx)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+328)))
	aL = fE
	aM = bp
	bq = bp + cx
	goto a0
a1:
	cz = 1
	m.StepsLeft = b - 1
	fG = Fn2736(m, aL, aI, aJ, cz, aK, bq)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == cz {
		cJ = aL
		cK = aJ
		cL = aK
		cM = 0
		goto o
	}
	n = fG
	goto a2
a3:
	cE = aJ
	cF = aK
	cG = aI
	goto a5
g:
	aO = int32(uint32(cA-12) >> 2)
	br = 127
	fK = base.B2i32(uint32(aO) < uint32(br))
	if uint32(aO) < uint32(br) {
		goto bb
	}
	cB = br
bc:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cB<<19 | 1610612736
	cC = fK
	cD = aO
	goto a4
bb:
	cB = aO
	goto bc
a6:
	cH = fI
	goto a7
a8:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(bo == 1) != 0 {
		goto bd
	}
be:
	goto a9
bd:
	m.StepsLeft = b - 1
	Fn2737(m, n)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fN = m.G1
	if fN == cI {
		cJ = n
		cK = cE
		cL = cF
		cM = cI
		goto o
	}
	goto be
ba:
	m.G0 = aM + 16
	cN = n
	goto n
U:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	f0 = base.B2i32(cO&8 == 0)
	if cO&8 == 0 {
		ak = f
		bL = f0
		bM = aH
		bW = c
		bX = ao
		goto ah
	}
	d = f
	goto a
V:
	cP = O
	goto W
X:
	cQ = f1
	goto Y
Z:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 3) != 0 {
		goto bf
	}
	bE = N
bg:
	hW = m.G1
	if hW == 0 {
		d = bE
		goto a
	}
	df = bE
	goto aa
bf:
	f4 = m.G1
	if f4 == 2 {
		goto bh
	}
	aP = N
	B = A
	bt = F
bi:
	gc = m.G1
	if gc == 2 {
		goto bj
	}
	Y = F
bk:
	gj = m.G1
	cR = 0
	if base.B2i32(gj == cR)|base.B2i32(Y == cR) != 0 {
		goto bl
	}
	Z = aP
bm:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto bn
	}
	cS = base.B2i32(B+1073741824 < 0)
bo:
	if gm|cS != 0 {
		goto bp
	}
	c4 = 1
	aS = B<<(uint(c4)%32) | c4
bq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(Y == 2) != 0 {
		goto br
	}
	aT = Z
bs:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(Y == 3) != 0 {
		goto bt
	}
	dd = aT
bu:
	hL = m.G1
	if hL == 0 {
		de = dd
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hV = m.G1
	if hV == 1 {
		r = N
		s = A
		t = O
		u = z
		w = c
		x = ao
		v = 3
		goto b
	}
	bE = de
	goto bg
bh:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ga = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aP = f9
	B = gb
	bt = ga
	goto bi
e:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aW
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aU
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bt
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	de = 0
	goto p
bj:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	Y = gi
	goto bk
bl:
	m.StepsLeft = b - 1
	gk = Fn5163(m, aP)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		aU = aP
		aV = B
		aW = 0
		goto e
	}
	Z = gk
	goto bm
bn:
	cS = bt
	goto bo
bp:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(Y == 1) != 0 {
		goto bv
	}
	c3 = B
bw:
	aS = c3
	goto bq
bv:
	bu = 0
	gq = m.G1
	if gq == 2 {
		goto bx
	}
	aa = B
	cT = bu
	cU = bu
by:
	gy = m.G1
	if gy == 2 {
		goto bz
	}
	cV = bu
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	aQ = cT
	aR = cU
bC:
	gH = m.G1
	cX = 0
	if base.B2i32(gH == cX)|base.B2i32(cV == cX) != 0 {
		goto bD
	}
	C = aQ
bE:
	gK = m.G1
	if gK == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c2 = 1
	gV = m.G1
	if gV == c2 {
		aU = Z
		aV = B
		aW = c2
		goto e
	}
	c3 = c1
	goto bw
bx:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aa = gv
	cT = gw
	cU = gx
	goto by
bG:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aa
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aR
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	c1 = 0
	goto q
bz:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cV = gE
	goto bA
bB:
	cW = aa >> 31
	gG = *(*int32)(unsafe.Add(a, _consts[31]))
	aQ = gG
	aR = cW ^ aa - cW
	goto bC
bD:
	bw = 1
	m.StepsLeft = b - 1
	gI = Fn1529(m, aQ, bw, bw)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == bw {
		goto bG
	}
	C = gI
	goto bE
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if bx&16384 != 0 {
		goto bH
	}
	gL = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = aR
	cZ = bx
	c0 = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = c0
	if aa < 0 {
		goto bJ
	}
bK:
	c1 = C
	goto q
bH:
	cY = bx&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	cZ = cY
	c0 = aR
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ & -8193
	goto bK
br:
	m.StepsLeft = b - 1
	gX = Fn5162(m, Z, aS, 3119)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aU = Z
		aV = aS
		aW = 2
		goto e
	}
	aT = gX
	goto bs
bt:
	bz = 0
	dW = float64(0)
	g0 = m.G1
	if g0 == 2 {
		goto bL
	}
	o = aT
	c5 = bz
	c6 = bz
	ap = dW
	T = dW
bM:
	g8 = m.G1
	if g8 == 2 {
		goto bN
	}
	P = bz
bO:
	hf = m.G1
	if hf == 0 {
		goto bP
	}
	bA = c5
	p = c6
bQ:
	hg = m.G1
	if hg == 0 {
		goto bR
	}
	ac = bA
bS:
	hk = m.G1
	da = 0
	if base.B2i32(hk == da)|base.B2i32(P == da) != 0 {
		goto bT
	}
	a8 = ap
bU:
	hm = m.G1
	if hm == 0 {
		goto bV
	}
	ad = o
bW:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(P == 1) != 0 {
		goto bX
	}
	a9 = T
bY:
	hq = m.G1
	if hq != 0 {
		goto bZ
	}
	ba = base.F64_div(a8, a9)
b0:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(P == 2) != 0 {
		goto b1
	}
	bB = ad
b2:
	hu = m.G1
	if hu == 0 {
		goto b3
	}
	ae = bB
	af = ac
	bb = ba
	bc = a9
r:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(P == 3) != 0 {
		goto b4
	}
	bT = bb
b5:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(P == 4) != 0 {
		goto b6
	}
	dc = ae
b7:
	hA = m.G1
	if hA == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hK = m.G1
	if hK == 1 {
		aU = aT
		aV = aS
		aW = 3
		goto e
	}
	dd = bC
	goto bu
bL:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 28
	g4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jE = *(*float64)(unsafe.Add(a, uint32(ab)+20))
	jF = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	o = g5
	c5 = g6
	c6 = g7
	ap = jF
	T = jE
	goto bM
c:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = ai
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(aj)+20)) = ar
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	bC = 0
	goto h
bN:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	P = he
	goto bO
bP:
	c7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bA = c7 & 1
	p = c7
	goto bQ
bR:
	if bA == 0 {
		goto b9
	}
ca:
	j = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if j&1 != 0 {
		ae = o
		af = j
		bb = ap
		bc = T
		goto r
	}
	if j == 0 {
		Q = j
		goto d
	}
	if j&2 != 0 {
		Q = j
		goto d
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if hj&31 == 10 {
		ae = o
		af = j
		bb = ap
		bc = T
		goto r
	}
	Q = j
d:
	ac = Q
	goto bS
b9:
	hh = base.B2i32(p == 0)
	if p == 0 {
		Q = hh
		goto d
	}
	c8 = p & 2
	if c8 != 0 {
		Q = c8
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	hi = base.B2i32(c9&31 != 10)
	if c9&31 != 10 {
		Q = hi
		goto d
	}
	goto ca
bT:
	m.StepsLeft = b - 1
	jG = Fn4392(m, p)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		ag = o
		ah = ac
		aq = ap
		ar = T
		ai = 0
		goto c
	}
	a8 = jG
	goto bU
bV:
	hn = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ad = hn
	goto bW
bX:
	m.StepsLeft = b - 1
	jH = Fn4392(m, ad)
	a = m.M
	b = m.StepsLeft
	db = 1
	hp = m.G1
	if hp == db {
		ag = ad
		ah = ac
		aq = a8
		ar = T
		ai = db
		goto c
	}
	a9 = jH
	goto bY
bZ:
	ba = a8
	goto b0
b1:
	m.StepsLeft = b - 1
	hs = Fn4162(m, ba)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		ag = ad
		ah = ac
		aq = ba
		ar = a9
		ai = 2
		goto c
	}
	bB = hs
	goto b2
b3:
	bC = bB
	goto h
b4:
	m.StepsLeft = b - 1
	jI = Fn4216(m, p, af)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		ag = ae
		ah = af
		aq = bb
		ar = bc
		ai = 3
		goto c
	}
	bT = jI
	goto b5
b6:
	m.StepsLeft = b - 1
	hy = Fn4162(m, bT)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		ag = ae
		ah = af
		aq = bT
		ar = bc
		ai = 4
		goto c
	}
	dc = hy
	goto b7
b8:
	bC = dc
	goto h
ab:
	hY = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hY
	m.StepsLeft = b - 1
	jJ = Fn8069(m, float64(10), base.F64_convert_i32_u(A))
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, _consts[45]))
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = h0
	aY = hZ
	U = jJ
	goto ac
ad:
	bF = 0
	h2 = m.G1
	if h2 == 2 {
		goto cb
	}
	bG = aX
	aZ = aY
	a0 = 4
	a1 = 20
	dg = bF
	dh = bF
cc:
	id = m.G1
	if id == 2 {
		goto cd
	}
	bH = bF
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	a2 = bG
	a3 = dg
	bJ = dh
cg:
	iq = m.G1
	dj = 0
	if base.B2i32(iq == dj)|base.B2i32(bH == dj) != 0 {
		goto ch
	}
	q = a2
ci:
	it = m.G1
	iu = m.G1
	if iu != 0 {
		goto cj
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if q&3 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a4&31 != 26 {
		goto i
	}
	if a4&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 & -131078
	dn = a4
	do = dl
ck:
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	dp = dn
	dq = do
	dr = base.B2i32(iw&64 == 0)
cl:
	if dr != 0 {
		goto cm
	}
	ds = 1
cn:
	if ds != 0 {
		goto co
	}
cp:
	iz = m.G1
	if iz == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iJ = m.G1
	if iJ == 1 {
		r = aX
		s = aY
		t = O
		u = z
		w = c
		x = U
		v = 4
		goto b
	}
	k = dy
	goto ae
cb:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 24
	h6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	h8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = h7
	aZ = ic
	a0 = h8
	a1 = h9
	dg = ia
	dh = ib
	goto cc
t:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = dx
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = du
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bJ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 24
	dy = 0
	goto s
cd:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	bH = ik
	goto ce
cf:
	im = m.G0
	bI = im - 16
	m.G0 = bI
	di = 12
	in = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	io = *(*int32)(unsafe.Add(a, uint32(in+di)))
	ip = *(*int32)(unsafe.Add(a, uint32(io+328)))
	a2 = ip
	a3 = bI
	bJ = bI + di
	goto cg
ch:
	dk = 1
	m.StepsLeft = b - 1
	ir = Fn2736(m, a2, aZ, a0, dk, a1, bJ)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == dk {
		du = a2
		dv = a0
		dw = a1
		dx = 0
		goto t
	}
	q = ir
	goto ci
cj:
	dp = a0
	dq = a1
	dr = aZ
	goto cl
i:
	a5 = int32(uint32(dl-12) >> 2)
	bK = 127
	iv = base.B2i32(uint32(a5) < uint32(bK))
	if uint32(a5) < uint32(bK) {
		goto cr
	}
	dm = bK
cs:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = dm<<19 | 1610612736
	dn = iv
	do = a5
	goto ck
cr:
	dm = a5
	goto cs
cm:
	ds = it
	goto cn
co:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(bH == 1) != 0 {
		goto ct
	}
cu:
	goto cp
ct:
	m.StepsLeft = b - 1
	Fn2737(m, q)
	a = m.M
	b = m.StepsLeft
	dt = 1
	iy = m.G1
	if iy == dt {
		du = q
		dv = dp
		dw = dq
		dx = dt
		goto t
	}
	goto cu
cq:
	m.G0 = a3 + 16
	dy = q
	goto s
af:
	dX = base.F64_floor(base.F64_mul(U, c))
	bU = base.F64_div(base.F64_add(dX, float64(1)), U)
	dz = base.F64_gt(bU, c)
	if dz != 0 {
		goto cv
	}
	bV = bU
cw:
	*(*float64)(unsafe.Add(a, uint32(k+12))) = bV
	if k == 0 {
		d = k
		goto a
	}
	if k&3 != 0 {
		d = k
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	dA = iL & 8
	if dA != 0 {
		d = k
		goto a
	}
	dB = dA
	dC = dz
	dY = bV
	dZ = bU
	goto ag
cv:
	bV = base.F64_div(dX, U)
	goto cw
ai:
	m.StepsLeft = b - 1
	Fn6705(m, ak)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		r = ak
		s = bL
		t = bM
		u = z
		w = bW
		x = bX
		v = 5
		goto b
	}
	goto aj
al:
	d0 = base.F64_floor(bY)
	a6 = base.B2i32(base.F64_lt(d0, float64(1.073741824e+09)) == 0)
	E = d0
	goto am
an:
	if a6 != 0 {
		dF = a6
		goto u
	}
	iR = base.B2i32(base.F64_ge(E, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(E, float64(-1.073741824e+09)) == 0 {
		dF = iR
		goto u
	}
	dE = 1
	am = base.I32_trunc_sat_f64_s(E)<<(uint(dE)%32) | dE
	goto ar
u:
	bP = dF
	goto ao
ap:
	dG = 0
	iT = m.G1
	if iT == 2 {
		goto cx
	}
	b0 = E
	bQ = dG
cy:
	iZ = m.G1
	if iZ == 2 {
		goto cz
	}
	bR = dG
cA:
	i6 = m.G1
	dI = 0
	if base.B2i32(i6 == dI)|base.B2i32(bR == dI) != 0 {
		goto cB
	}
	a7 = bQ
cC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(bR == 1) != 0 {
		goto cD
	}
	dK = a7
cE:
	jc = m.G1
	if jc == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jm = m.G1
	if jm == 1 {
		r = bP
		s = al
		t = bN
		u = bO
		w = E
		x = bZ
		v = 6
		goto b
	}
	dP = dO
	goto aq
cx:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 12
	iX = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(iX)))
	jK = *(*float64)(unsafe.Add(a, uint32(dH)))
	iY = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	b0 = jK
	bQ = iY
	goto cy
w:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = dM
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*float64)(unsafe.Add(a, uint32(dN))) = b0
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = dL
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 12
	dO = 0
	goto v
cz:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	bR = i5
	goto cA
cB:
	m.StepsLeft = b - 1
	i7 = Fn1574(m, b0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		dL = bQ
		dM = 0
		goto w
	}
	a7 = i7
	goto cC
cD:
	m.StepsLeft = b - 1
	ja = Fn1544(m, a7)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	jb = m.G1
	if jb == dJ {
		dL = a7
		dM = dJ
		goto w
	}
	dK = ja
	goto cE
cF:
	dO = dK
	goto v
as:
	m.StepsLeft = b - 1
	jp = Fn4182(m, am, al)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		r = am
		s = al
		t = bN
		u = bO
		w = E
		x = bZ
		v = 7
		goto b
	}
	dR = jp
	goto at
au:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
}
func Fn4892(m *base.Module, l0 int32, l1 int32) {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cw = Fn2724(m, aA)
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
	az = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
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
	cB = Fn5754(m, S, 1786, aD)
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
	Fn2790(m, E, X)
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
	Fn2790(m, c, Z)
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
	Fn2790(m, c, aa)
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
	Fn2790(m, c, ab)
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
	Fn2790(m, c, ac)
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
	Fn2790(m, c, ad)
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
	Fn2790(m, c, ae)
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
	Fn2790(m, ai, ak)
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
	Fn2790(m, ai, an)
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
	Fn2790(m, c, ap)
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
	Fn2790(m, c, ar)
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
	Fn2790(m, c, D)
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
	Fn2790(m, c, as)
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
	Fn2790(m, c, aR)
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
func Fn4928(m *base.Module, l0 int32, l1 int32) int32 {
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
	g0 = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(g0) <= uint32(aE) {
		bG = ab
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, _consts[18]))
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
	g9 = Fn5946(m, G)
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
	hd = Fn5933(m, G)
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
	bJ = 16945975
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
	hA = Fn5832(m, 120)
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
	Fn5719(m, P, bP, bJ, aI)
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
	h5 = *(*int32)(unsafe.Add(a, _consts[49]))
	eb = *(*int32)(unsafe.Add(a, _consts[47]))
	if eb != 0 {
		bW = eb
		goto C
	}
	ec = *(*int32)(unsafe.Add(a, _consts[14]))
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
	h9 = Fn5816(m, s)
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
	id = Fn5933(m, s)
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
	b1 = 16955776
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
	iB = Fn5832(m, 120)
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
	Fn5719(m, S, b7, b1, aR)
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
	iX = Fn4212(m, F, 10)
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
	aT = 16835561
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
	eB = 16974672
	if J == 0 {
		aV = eB
		goto F
	}
	cc = eB
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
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
	jo = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jo
	jp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+30)) = uint16(jp)
	aW = n + 4
	goto cC
cD:
	m.StepsLeft = b - 1
	jr = Fn5803(m, aW)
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
	jv = Fn5787(m, 18651696, aX, ce)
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
	aY = 16849923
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
	eI = 16974672
	if K == 0 {
		a0 = eI
		goto H
	}
	cn = eI
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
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
	j6 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j6
	j7 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(j7)
	a1 = o + 4
	goto cW
cX:
	m.StepsLeft = b - 1
	j9 = Fn5803(m, a1)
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
	kd = Fn5787(m, 18651696, a2, cp)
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
	a3 = 16855421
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
	eP = 16974672
	if L == 0 {
		a5 = eP
		goto J
	}
	cy = eP
	goto db
dc:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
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
	kO = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = kO
	kP = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(kP)
	a6 = p + 4
	goto dg
dh:
	m.StepsLeft = b - 1
	kR = Fn5803(m, a6)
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
	kV = Fn5787(m, 18651696, a7, cA)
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
	le = *(*int32)(unsafe.Add(a, _consts[49]))
	eU = *(*int32)(unsafe.Add(a, _consts[47]))
	if eU != 0 {
		cH = eU
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, _consts[14]))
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
	lk = Fn5933(m, w)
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
	cK = 16946037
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
	lH = Fn5832(m, 120)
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
	Fn5719(m, T, cQ, cK, bc)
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
	l3 = Fn5934(m, au)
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
	mo = Fn8110(m, fe, 0, mn)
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
	mq = Fn7356(m)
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
	mt = Fn5816(m, x)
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
	mx = Fn5933(m, x)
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
	m4 = Fn4330(m, cW)
	a = m.M
	b = m.StepsLeft
	bj = m4
	bk = 2
	cZ = cY
	bl = cY + 15
	goto d2
d3:
	m.StepsLeft = b - 1
	m6 = Fn6704(m, bj, bl, 3896)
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
	nb = Fn5834(m, bm)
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
	nH = Fn8110(m, fG, 0, nG)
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
	nJ = Fn7356(m)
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
	nM = Fn5816(m, y)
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
	nQ = Fn5933(m, y)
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
	if c5 == 17995232 {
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
	ay = ob << 22 >> 31 & 16938058
	goto bk
eA:
	n9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	aw = n9
	goto eB
bl:
	m.StepsLeft = b - 1
	od = Fn4710(m, q, ax, ay)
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
	oy = Fn8110(m, fZ, 0, ox)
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
	oA = Fn7356(m)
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
	oD = Fn5816(m, z)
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
	oH = Fn5933(m, z)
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
		Y = 18650180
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
	ge = 18651740
fj:
	Y = ge
	goto e
fh:
	Y = 18650176
	goto e
fg:
	Y = 18650172
	goto e
fi:
	ge = 18650108
	goto fj
e2:
	m.StepsLeft = b - 1
	pe = Fn6712(m, bw)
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
	pk = Fn8110(m, gh, 0, pj)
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
	pm = Fn7356(m)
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
	pp = Fn5816(m, t)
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
	pt = Fn5933(m, t)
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
	dk = 16912610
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
	p1 = Fn5832(m, 120)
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
	Fn5719(m, Z, dq, dk, bB)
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
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ct, cu, cv, cw, cx, D, cy, cz, cA, cB, cC, cD, cE, cF, c int32
	var q, bp, n, U, aV, o, p, cG, cH, cI, cJ, cK, cL, cM, d, cN int32
	var ad, cO, bq, cP, aW, cQ, aX, ae, cR, br, aY, cS, cT, af, cU, bs int32
	var ag, ah, cV, bt, bu, cW, aZ, O, cX, ai, cY, cZ, bv, c0, aj, c1 int32
	var e, c2, c3, c4, bw, c5, bx, a0, c6, c7, c8, u, r, c9, da, ak int32
	var db, dc, dd, a1, de, df, al, dg, dh, di, am, dj, by, dk, dl, dm int32
	var a2, bz, an, a3, dn, do, dp, ao, dq, bA, dr, bB, E, bC, bD, P int32
	var bE, F, bF, Q, ds, ap, bG, dt, du, bH, dv, aq, ar, V, as, dw int32
	var dx, dy, at, dz, bI, dA, a4, au, av, W, aw, ax, dB, dC, dD, ay int32
	var dE, bJ, bK, bL, v, bM, bN, dF, bO, bP, a5, a6, w, G, X, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, az, dO, dP, dQ, dR, dS, dT, dU, bQ int32
	var dV, bR, dW, aA, bS, aB, dX, bT, dY, dZ, bU, d0, d1, d2, d3, d4 int32
	var d5, bV, d6, d7, d8, d9, ea, a7, eb, R, bW, ec, aC, ed, ee, ef int32
	var eg, bX, aD, eh, a8, Y, aE, J, ei, bY, ej, a9, ek, el, em, en int32
	var eo, ba, ep, eq, er, Z, bZ, b0, es, et, eu, ev, ew, ex, ey, b1 int32
	var ez, b2, eA, aF, aG, eB, b3, bb, eC, eD, K, eE, bc, b4, eF, b5 int32
	var b6, eG, eH, eI, eJ, eK, eL, bd, eM, eN, eO, b7, eP, b8, S, eQ int32
	var aa, ab, eR, b9, eS, eT, eU, eV, eW, be, eX, eY, eZ, L, bf, ca int32
	var e0, e1, e2, e3, e4, e5, e6, bg, e7, e8, aH, aI, aJ, e9, cb, cc int32
	var fa, fb, aK, fc, fd, fe, cd, ff, fg, bh, fh, ce, fi, fj, cf, cg int32
	var fk, fl, fm, fn, fo, fp, bi, fq, fr, fs, ch, ft, aL, fu, fv, fw int32
	var aM, fx, ci, fy, bj, aN, aO, T, aP, aQ, fz, fA, fB, cj, fC, fD int32
	var fE, aR, fF, fG, fH, bk, fI, x, y, z, t, A, B, fJ, bl, fK int32
	var fL, fM, fN, fO, aS, fP, fQ, fR, fS, C, ac, aT, ck, fT, fU, fV int32
	var fW, fX, fY, fZ, bm, f0, f1, cl, N, cm, f2, f3, f4, f5, f6, f7 int32
	var cn, co, f8, f9, ga, bn, gb, bo, gc, gd, cp, cq, ge, gf, gg, gh int32
	var gi, gj, aU, gk, gl, gm, gn, gp, gq, cr, s, gr, f, g, h, i int32
	var j, k, l, gs, gt, gu, gv, gw, gx, H, gy, gz, gA int32
	var cs int64
	I = 0
	ct = m.G1
	if ct == 2 {
		goto o
	}
	c = l0
	q = l1
	bp = I
	n = I
	U = I
	aV = I
	o = I
	p = I
p:
	cG = m.G1
	if cG == 2 {
		goto q
	}
	d = I
r:
	cN = m.G1
	if cN != 0 {
		goto s
	}
	ad = base.B2i32(c == 0)
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	aX = ad
	ae = U
v:
	cR = m.G1
	br = 0
	if base.B2i32(cR == br)|base.B2i32(d == br) != 0 {
		goto w
	}
	af = aX
x:
	cU = m.G1
	if af != 0 {
		goto y
	}
	bs = 1
z:
	if bs == 0 {
		aZ = af
		O = ae
		goto A
	}
	ag = af
	ah = ae
e:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aZ = ag
	O = ah
A:
	cX = m.G1
	if cX != 0 {
		goto C
	}
	ai = 1
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	aj = aZ
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	e = ai
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bw = aj
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	u = bw
	r = O
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	ak = u
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	a1 = ak
P:
	de = m.G1
	if de == 0 {
		goto Q
	}
	al = a1
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	am = al
T:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	by = am
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	a3 = by
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	ao = a3
Z:
	dq = m.G1
	if dq == 0 {
		goto aa
	}
	bA = ao
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	E = bA
	bC = r
	bD = o
	P = p
ad:
	bE = n
	F = bC
	bF = e
	Q = bD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto af
	}
	aq = bE
	ar = F
	V = bF
	as = Q
ag:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	at = aq
ai:
	dz = m.G1
	if at != 0 {
		goto aj
	}
	bI = 1
ak:
	if bI == 0 {
		bE = at
		F = ar
		bF = V
		Q = as
		goto ae
	}
	dA = m.G1
	if dA == 0 {
		s = V
		goto b
	}
	a4 = E
	au = at
	av = ar
	W = V
	aw = as
	ax = P
al:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	ay = a4
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	bJ = ay
	bK = au
	bL = av
	v = W
	bM = aw
	bN = ax
ap:
	dF = m.G1
	if dF == 0 {
		goto aq
	}
	bO = bL
	bP = bM
ar:
	a5 = bJ
	a6 = bK
	w = bO
	G = bP
	X = bN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 8) != 0 {
		goto at
	}
	R = a6
au:
	bW = 1
	ec = m.G1
	if ec != 0 {
		goto av
	}
	aC = base.B2i32(R&bW == 0)
aw:
	ed = m.G1
	if aC|ed == 0 {
		aD = R >> (uint(bW) % 32)
		goto ax
	}
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
	bX = R
az:
	aD = bX
ax:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
	Y = aC
	aE = aD
	J = X
aB:
	ei = m.G1
	if J != 0 {
		goto aC
	}
	bY = 1
aD:
	if bY != 0 {
		goto aE
	}
	S = aE
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	aa = w
	ab = G
aH:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 11) != 0 {
		goto aI
	}
	aL = Y
aJ:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	aM = aL
aL:
	fx = m.G1
	if aM != 0 {
		goto aM
	}
	ci = 1
aN:
	if ci == 0 {
		a5 = aM
		a6 = S
		w = aa
		G = ab
		X = J
		goto as
	}
	fy = m.G1
	if fy == 0 {
		s = v
		goto b
	}
	bj = aM
	aN = S
	aO = aa
	T = v
	aP = ab
	aQ = J
aO:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 13) != 0 {
		goto aP
	}
	cj = bj
aQ:
	fC = m.G1
	if fC == 0 {
		goto aR
	}
	aR = cj
aS:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 14) != 0 {
		goto aT
	}
	bk = aR
aU:
	fI = m.G1
	if fI|bk == 0 {
		s = T
		goto b
	}
	x = bk
	y = aN
	z = aO
	t = T
	A = aP
	B = aQ
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
aW:
	gp = m.G1
	if gp == 0 {
		goto aX
	}
	cr = t
aY:
	s = cr
b:
	gr = m.G1
	if gr == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = cy
	q = cF
	bp = cz
	n = cA
	U = cB
	aV = cC
	o = cD
	p = cE
	goto p
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = l
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 32
	m.StepsLeft = b
	return 0
q:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	d = cM
	goto r
s:
	ad = bp
	goto t
u:
	if ad != 0 {
		ag = ad
		ah = U
		goto e
	}
	bq = c & 3
	if bq != 0 {
		ag = bq
		ah = U
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aW = cP & 1
	if aW != 0 {
		ag = aW
		ah = U
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = aW
	ae = cQ
	goto v
w:
	aY = 0
	m.StepsLeft = b - 1
	cS = Fn4935(m, c, 2968, aY, aY)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		f = aX
		g = n
		h = ae
		i = aV
		j = o
		k = p
		l = aY
		goto a
	}
	af = cS
	goto x
y:
	bs = cU
	goto z
B:
	bt = 1
	bu = q + 8
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cW + bt
	s = bt
	goto b
C:
	ai = aV
	goto D
E:
	m.StepsLeft = b - 1
	cZ = Fn5738(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	c0 = m.G1
	if c0 == bv {
		f = aZ
		g = n
		h = O
		i = ai
		j = o
		k = p
		l = bv
		goto a
	}
	aj = cZ
	goto F
G:
	if aj != 0 {
		s = ai
		goto b
	}
	e = 0
	goto H
I:
	m.StepsLeft = b - 1
	c3 = Fn5741(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		f = aj
		g = n
		h = O
		i = e
		j = o
		k = p
		l = 2
		goto a
	}
	bw = c3
	goto J
K:
	bx = 4
	a0 = q + bx
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = c6 + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	if c7 == 0 {
		s = e
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = c8&31 - 1
	r = a0
	goto L
M:
	switch u {
	case 0, 4, 5:
		x = u
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	default:
		a4 = u
		au = n
		av = r
		W = e
		aw = o
		ax = p
		goto al
	case 6:
		bA = u
		goto ab
	case 7:
		bj = u
		aN = n
		aO = r
		T = e
		aP = o
		aQ = p
		goto aO
	case 8:
		bJ = u
		bK = n
		bL = r
		v = e
		bM = o
		bN = p
		goto ap
	case 11:
		by = u
		goto V
	case 12:
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = da
	goto N
O:
	m.StepsLeft = b - 1
	dc = Fn4951(m, ak, q)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = ak
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 3
		goto a
	}
	a1 = dc
	goto P
Q:
	if a1 == 0 {
		s = e
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = df
	goto R
S:
	m.StepsLeft = b - 1
	dh = Fn4951(m, al, q)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = al
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 4
		goto a
	}
	am = dh
	goto T
U:
	if am != 0 {
		x = am
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
W:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&31 != 12 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a2 = dm & -2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18011768 {
		an = 1
		goto a1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if bz != 0 {
		a2 = bz
		goto a0
	}
f:
	an = 0
a1:
	if an != 0 {
		x = an
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	a3 = an
	goto X
Y:
	m.StepsLeft = b - 1
	do = Fn4953(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = a3
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 5
		goto a
	}
	ao = do
	goto Z
aa:
	if ao != 0 {
		x = ao
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
ac:
	bB = 0
	E = c + 12
	bC = bB
	bD = bB
	P = c + 20
	goto ad
af:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 == 0 {
		goto a2
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(F) {
		x = E
		y = ap
		z = F
		t = E
		A = Q
		B = P
		goto c
	}
	bH = E
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(bH+Q)))
	aq = dv
	ar = F + 1
	V = 0
	as = Q + 4
	goto ag
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	dt = base.B2i32(bG <= F)
	if bG <= F {
		x = E
		y = ap
		z = F
		t = dt
		A = Q
		B = P
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = du
	goto a3
ah:
	m.StepsLeft = b - 1
	dx = Fn4951(m, aq, q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = E
		g = aq
		h = ar
		i = V
		j = as
		k = P
		l = 6
		goto a
	}
	at = dx
	goto ai
aj:
	bI = dz
	goto ak
am:
	m.StepsLeft = b - 1
	dC = Fn4953(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = a4
		g = au
		h = av
		i = W
		j = aw
		k = ax
		l = 7
		goto a
	}
	ay = dC
	goto an
ao:
	if ay == 0 {
		s = W
		goto b
	}
	x = ay
	y = au
	z = av
	t = W
	A = aw
	B = ax
	goto c
aq:
	bO = 1073741824
	bP = 1
	goto ar
at:
	dH = m.G1
	if dH == 2 {
		goto a4
	}
	az = c
a5:
	dO = m.G1
	if dO == 2 {
		goto a6
	}
	bQ = 0
a7:
	dV = m.G1
	if dV == 0 {
		goto a8
	}
	aB = az
a9:
	dX = m.G1
	bT = 0
	if base.B2i32(dX == bT)|base.B2i32(bQ == bT) != 0 {
		goto ba
	}
	bU = aB
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = a5
		g = a6
		h = w
		i = v
		j = G
		k = X
		l = 8
		goto a
	}
	R = a7
	goto au
a4:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	az = dN
	goto a5
bd:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bV
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bV
	a7 = 0
	goto g
a6:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bQ = dU
	goto a7
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if bR&1040384 != 0 {
		goto be
	}
	dW = *(*int32)(unsafe.Add(a, uint32(az+16)))
	aA = dW
bf:
	if 0 <= aA+1073741824 {
		goto bg
	}
	aB = aA
	goto a9
be:
	aA = int32(uint32(bR)>>13) & 127
	goto bf
bg:
	bS = 1
	a7 = aA<<(uint(bS)%32) | bS
	goto g
ba:
	m.StepsLeft = b - 1
	dY = Fn1546(m, aB)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto bd
	}
	bU = dY
	goto bb
bc:
	a7 = bU
	goto g
av:
	aC = a5
	goto aw
ay:
	m.StepsLeft = b - 1
	ef = Fn4175(m, R)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = aC
		g = R
		h = w
		i = v
		j = G
		k = X
		l = 9
		goto a
	}
	bX = ef
	goto az
aA:
	a8 = w - 1073741824
	if aD <= a8 {
		x = a8
		y = aD
		z = w
		t = v
		A = G
		B = X
		goto c
	}
	Y = a8
	aE = G
	J = base.B2i32(0 <= w)
	goto aB
aC:
	bY = ei
	goto aD
aE:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 10) != 0 {
		goto bh
	}
	b8 = aE
bi:
	S = b8
	goto aF
bh:
	a9 = 0
	ek = m.G1
	if ek == 2 {
		goto bj
	}
	Z = Y
	bZ = a9
	b0 = a9
bk:
	es = m.G1
	if es == 2 {
		goto bl
	}
	b1 = a9
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	aF = bZ
	aG = b0
bo:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(b1 == b3) != 0 {
		goto bp
	}
	K = aF
bq:
	eE = m.G1
	if eE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		f = Y
		g = aE
		h = w
		i = v
		j = G
		k = J
		l = 10
		goto a
	}
	b8 = b7
	goto bi
bj:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	Z = ep
	bZ = eq
	b0 = er
	goto bk
bs:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = aG
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	b7 = 0
	goto h
bl:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	b1 = ey
	goto bm
bn:
	b2 = Z >> 31
	eA = *(*int32)(unsafe.Add(a, _consts[31]))
	aF = eA
	aG = b2 ^ Z - b2
	goto bo
bp:
	bb = 1
	m.StepsLeft = b - 1
	eC = Fn1529(m, aF, bb, bb)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bb {
		goto bs
	}
	K = eC
	goto bq
br:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc&16384 != 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aG
	b5 = bc
	b6 = 1
bu:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = b6
	if Z < 0 {
		goto bv
	}
bw:
	b7 = K
	goto h
bt:
	b4 = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	b5 = b4
	b6 = aG
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(K))) = b5 & -8193
	goto bw
aG:
	aa = w + 1
	ab = G + 2
	goto aH
aI:
	b9 = 0
	eS = m.G1
	if eS == 2 {
		goto bx
	}
	L = c
	bf = S
	ca = b9
by:
	e0 = m.G1
	if e0 == 2 {
		goto bz
	}
	bg = b9
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
	aI = bf
	aJ = ca
bC:
	e9 = m.G1
	cb = 0
	if base.B2i32(e9 == cb)|base.B2i32(bg == cb) != 0 {
		goto bD
	}
	aK = aI
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
	bh = aK
bG:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bg == 1) != 0 {
		goto bH
	}
bI:
	fj = m.G1
	if fj == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		f = Y
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 11
		goto a
	}
	aL = ch
	goto aJ
bx:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(be)))
	eY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	L = eX
	bf = eZ
	ca = eY
	goto by
j:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cg
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = L
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aJ
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	ch = 0
	goto i
bz:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bg = e6
	goto bA
bB:
	e8 = m.G0
	aH = e8 - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bf
	aI = aH + 12
	aJ = aH
	goto bC
bD:
	cc = 0
	m.StepsLeft = b - 1
	fa = Fn6165(m, L, aI, cc)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		cf = aI
		cg = cc
		goto j
	}
	aK = fa
	goto bE
bF:
	if !(0 <= aK) {
		fg = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
		bh = fg
		goto bG
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(L)+1)))
	if fd&4064 != 0 {
		goto bK
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cd = fe
bL:
	ff = *(*int32)(unsafe.Add(a, uint32(cd+aK<<2)))
	m.G0 = aJ + 16
	ch = ff
	goto i
bK:
	cd = L + 16
	goto bL
bH:
	m.StepsLeft = b - 1
	Fn6166(m, L, bh)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fi = m.G1
	if fi == ce {
		cf = bh
		cg = ce
		goto j
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	fv = Fn4951(m, aL, q)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		f = aL
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 12
		goto a
	}
	aM = fv
	goto aL
aM:
	ci = fx
	goto aN
aP:
	m.StepsLeft = b - 1
	fA = Fn3007(m, c, 2976, q)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = bj
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 13
		goto a
	}
	cj = fA
	goto aQ
aR:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	if fD != 1 {
		s = T
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = fE
	goto aS
aT:
	m.StepsLeft = b - 1
	fG = Fn4951(m, aR, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = aR
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 14
		goto a
	}
	bk = fG
	goto aU
aV:
	bl = 0
	fK = m.G1
	if fK == 2 {
		goto bM
	}
	C = c
	ac = 2977
	aT = q
	ck = bl
bN:
	fT = m.G1
	if fT == 2 {
		goto bO
	}
	bm = bl
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
	N = ck
	cm = bl
bR:
	f2 = m.G1
	if f2 == 0 {
		goto bS
	}
bT:
	f7 = m.G1
	cn = 0
	if base.B2i32(f7 == cn)|base.B2i32(bm == cn) != 0 {
		goto bU
	}
bV:
	f9 = m.G1
	if f9 == 0 {
		goto k
	}
l:
	ga = m.G1
	if ga == 0 {
		goto bW
	}
	bn = ac
bX:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bm == 1) != 0 {
		goto bY
	}
k:
	gd = m.G1
	if gd == 0 {
		goto bZ
	}
m:
	gn = m.G1
	if gn == 1 {
		f = x
		g = y
		h = z
		i = t
		j = A
		k = B
		l = 15
		goto a
	}
	goto aW
bM:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 16
	fO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(aS)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	C = fP
	ac = fQ
	aT = fR
	ck = fS
	goto bN
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cq
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = C
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = N
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 16
	goto m
bO:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	bm = fZ
	goto bP
bQ:
	f1 = m.G0
	cl = f1 - 16
	m.G0 = cl
	N = cl
	cm = base.B2i32(C == 0)
	goto bR
bS:
	if cm != 0 {
		goto d
	}
	if C&3 != 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f3&30 != 2 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(C+80)))
	if cs == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	f6 = Fn1675(m, cs)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto l
	}
d:
	goto bT
b0:
	f4 = *(*int32)(unsafe.Add(a, _consts[47]))
	if f4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f5 = Fn4913(m)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto d
	}
	goto l
bU:
	co = 1
	m.StepsLeft = b - 1
	Fn6767(m, C, ac, aT, co)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == co {
		cp = ac
		cq = 0
		goto n
	}
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = C
	bn = N + 4
	goto bX
bY:
	bo = 1
	m.StepsLeft = b - 1
	Fn6767(m, C, 3924, bn, bo)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bo {
		cp = bn
		cq = bo
		goto n
	}
	goto k
bZ:
	m.G0 = N + 16
	goto m
aX:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	cr = gq
	goto aY
aZ:
	m.StepsLeft = b
	return s & 1
}
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dR = Fn5052(m, K, Z, 8)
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
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bX
	ei = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = bX
	ad = ei
	aV = aU
	goto bk
bl:
	m.StepsLeft = b - 1
	ek = Fn2738(m, ac, ad, 4, 20)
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
	Fn6705(m, w)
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
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cc
	e6 = *(*int32)(unsafe.Add(a, _consts[45]))
	al = cc
	am = e6
	a4 = a3
	goto by
bz:
	m.StepsLeft = b - 1
	e8 = Fn2738(m, al, am, 4, 20)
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
	Fn6705(m, x)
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
	fL = Fn7036(m, r, 3345, bc, bc)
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
	f1 = Fn5080(m, K, v, k, F, cx)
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
	gm = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = gm
	goto b2
b3:
	m.StepsLeft = b - 1
	gp = Fn4349(m, o, aw)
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
	gt = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = gt
	goto b7
b8:
	m.StepsLeft = b - 1
	gv = Fn4349(m, o, ay)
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
	gB = Fn4370(m, o, 4, 16795536, 3505)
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
	gS = Fn5052(m, K, aB, 8)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cZ
	hw = *(*int32)(unsafe.Add(a, _consts[45]))
	aI = cZ
	aJ = hw
	br = bq
	goto cr
cs:
	m.StepsLeft = b - 1
	hy = Fn2738(m, aI, aJ, 4, 20)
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
	Fn6705(m, z)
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
	hS = Fn5079(m, K, v, k, aL)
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
	Fn6875(m, aM, 0, c7)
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
	ig = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = bz + 12
	bA = ig
	goto cF
cG:
	df = 1
	m.StepsLeft = b - 1
	ii = Fn4361(m, df, aN, bA)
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
	Fn2398(m, bB)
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
func Fn5121(m *base.Module, l0 int32, l1 int32) int32 {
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
	bK = *(*int32)(unsafe.Add(a, _consts[51]))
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
	bM = Fn4349(m, c, T)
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
	bX = Fn5127(m, g, e)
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
	b4 = Fn5127(m, j, g)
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
	cc = Fn5127(m, g, f)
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
	ck = Fn6899(m, f, 135, aX, ac)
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
	co = Fn1540(m, D, f, e)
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
	cs = Fn5127(m, f, e)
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
	ba = *(*int32)(unsafe.Add(a, _consts[28]))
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
	cz = Fn2422(m, 3118, c, 0, 2, w)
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
	cE = Fn5127(m, f, E)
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
	cK = Fn5127(m, F, P)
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
	cR = Fn5127(m, P, f)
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
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6875(m, B, b3, 2)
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
	dA = Fn5092(m, W, av, X, Y)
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
	dK = Fn5142(m, d, c)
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
	dQ = Fn5142(m, i, d)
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
	dY = Fn5142(m, h, d)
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
	d4 = Fn5142(m, J, c)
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
	eb = Fn5142(m, E, c)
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
	ei = *(*int32)(unsafe.Add(a, _consts[28]))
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
	aO = 16834725
	cQ = base.B2i32(w&254 == 14)
	goto bg
bn:
	aQ = 16835561
	goto b
bo:
	aQ = 16818999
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
	bv = 16855421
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
	bv = 16849923
	goto bq
bj:
	m.StepsLeft = b - 1
	eC = Fn6714(m, w)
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
	Fn2269(m, an, 16935848, e)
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
	eU = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = eU
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2269(m, aS, 16787955, 0)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[51]))
	a6 = e1
	goto aS
aT:
	m.StepsLeft = b - 1
	e3 = Fn4342(m, a6)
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
	Fn5091(m, a7, ap, aq, bR)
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
func Fn5162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dR = Fn4224(m, 21, d)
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
	dU = Fn5150(m, c, e)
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
	bX = *(*int32)(unsafe.Add(a, _consts[14]))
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
		X = 18650180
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
	bW = 18651740
a1:
	X = bW
	goto d
aZ:
	X = 18650176
	goto d
aY:
	X = 18650172
	goto d
a0:
	bW = 18650108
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
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	eq = Fn2736(m, an, ak, al, b2, am, a5)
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
	Fn2737(m, I)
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
	Fn2743(m, u, z)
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
	Fn6705(m, u)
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
	cl = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cl
	au = eX
	av = cl
	A = P
	goto ag
v:
	switch c {
	case 0:
		P = 18650180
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
	ck = 18651740
br:
	P = ck
	goto e
bp:
	P = 18650176
	goto e
bo:
	P = 18650172
	goto e
bq:
	ck = 18650108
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
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	fn = Fn2736(m, az, aw, ax, cq, ay, be)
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
	Fn2737(m, J)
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
	Fn2743(m, t, x)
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
	Fn6705(m, t)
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
	fQ = Fn5154(m, t, e)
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
	fV = Fn4228(m, d, 3)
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
	gi = Fn1546(m, aF)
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
	gm = Fn1583(m, aG)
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
	gV = Fn4186(m, S, ab, 3697)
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
	g2 = Fn1596(m, C, ab)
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
	g6 = Fn4217(m, T, ab)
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
	hB = Fn1546(m, aP)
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
	hF = Fn1583(m, aQ)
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
	ie = Fn4186(m, U, ad, 3697)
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
	im = Fn1596(m, D, ad)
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
	iq = Fn4217(m, V, ad)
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
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cS = Fn5369(m, S, e, T, f)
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
	cZ = Fn5369(m, Y, e, Z, f)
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
	c6 = Fn5369(m, ad, e, ae, f)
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
	di = Fn5377(m, K, L, aj)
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
	dt = Fn5369(m, ap, an, aq, ao)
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
	dB = Fn5369(m, aw, at, d, av)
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
	dL = Fn5369(m, ay, P, d, Q)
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
	dT = Fn5369(m, a4, P, d, Q)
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
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5838(m, c)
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
	cs = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cs
	er = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.StepsLeft = b - 1
	es = Fn6862(m, er)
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
	cv = base.B2i32(ah == 18001916)
	if ah == 18001916 {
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
	Fn2295(m, aR, 18001916)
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
	eH = Fn7050(m, ai)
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
	aU = base.B2i32(eK == 18001980)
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
	cL = *(*int32)(unsafe.Add(a, _consts[16]))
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
		aj = 18650180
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
	cI = 18651740
bl:
	aj = cI
	goto d
bj:
	aj = 18650176
	goto d
bi:
	aj = 18650172
	goto d
bk:
	cI = 18650108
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
	fc = *(*int32)(unsafe.Add(a, _consts[16]))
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
	fe = Fn5800(m, f)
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
	fi = Fn5846(m, Z)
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
	fx = Fn5774(m, P, l)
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
	Fn2743(m, c, l)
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
	Fn2296(m, c, 16793422)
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
	Fn6875(m, aY, 0, c2)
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
	fL = *(*int32)(unsafe.Add(a, _consts[39]))
	aZ = fL
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2269(m, aZ, 16793316, 0)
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
	Fn2379(m, c)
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
	fT = *(*int32)(unsafe.Add(a, _consts[52]))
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
	c7 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = c7
	b0 = c7
	b1 = bZ
	goto bS
bT:
	c9 = 0
	m.StepsLeft = b - 1
	ge = Fn6909(m, b0, bY, a3, c9)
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
	gu = *(*int32)(unsafe.Add(a, _consts[52]))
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
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = df
	b6 = df
	b7 = b5
	goto b2
b3:
	dh = 0
	m.StepsLeft = b - 1
	gP = Fn6909(m, b6, b4, a7, dh)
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
	do = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = do
	g5 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	m.StepsLeft = b - 1
	g6 = Fn6862(m, g5)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + dn
	if g6 != 0 {
		goto b7
	}
	dp = 3357
b8:
	bb = dp
	goto aT
b7:
	dp = 3356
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
	hu = Fn4687(m, ay, cb, dt, -1)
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
	du = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = du
	ch = az + 8
	ci = du
	goto cm
cn:
	m.StepsLeft = b - 1
	hy = Fn7057(m, 3995, ch, cg, ci)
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
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = hN
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2269(m, cj, 16861899, 0)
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
func Fn5642(m *base.Module, l0 int32, l1 int32) {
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
	dR = *(*int32)(unsafe.Add(a, _consts[53]))
	aF = dR
	E = a6
	goto z
A:
	m.StepsLeft = b - 1
	dT = Fn4349(m, j, aF)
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
	d0 = base.B2i32(ae == 18001916)
	if ae == 18001916 {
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
	Fn2295(m, Z, 18001916)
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
	Fn5579(m, j, 3378, af)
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
	cj = base.B2i32(ag == 18001916)
	if ag == 18001916 {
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
	Fn2295(m, aM, 18001916)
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
	aO = base.B2i32(ep == 18001980)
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
	cz = *(*int32)(unsafe.Add(a, _consts[16]))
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
		ai = 18650180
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
	cw = 18651740
a6:
	ai = cw
	goto c
a4:
	ai = 18650176
	goto c
a3:
	ai = 18650172
	goto c
a5:
	cw = 18650108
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
	eR = *(*int32)(unsafe.Add(a, _consts[16]))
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
	eT = Fn5800(m, d)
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
	eX = Fn5846(m, V)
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
	fc = Fn5774(m, S, n)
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
	Fn2743(m, e, n)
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
	Fn2296(m, e, 16793422)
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
	Fn2296(m, ab, 16793422)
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
	fr = *(*int32)(unsafe.Add(a, _consts[52]))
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
	cT = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cT
	bx = cT
	by = bw
	goto bD
bE:
	cV = 0
	m.StepsLeft = b - 1
	fM = Fn6909(m, bx, bv, aV, cV)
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
	f1 = *(*int32)(unsafe.Add(a, _consts[52]))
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
	c1 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c1
	bD = c1
	bE = bC
	goto bN
bO:
	c3 = 0
	m.StepsLeft = b - 1
	gm = Fn6909(m, bD, bB, aZ, c3)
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
	aD = 3379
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
	gY = Fn4687(m, aD, bI, c9, -1)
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
	da = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = da
	bO = aE + 8
	bP = da
	goto b5
b6:
	m.StepsLeft = b - 1
	g2 = Fn7057(m, 3995, bO, bN, bP)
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
	hh = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = hh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2269(m, bZ, 16861899, 0)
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
func Fn5835(m *base.Module, l0 int32, l1 int32) {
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
	Fn2381(m, b)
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
	cC = *(*int32)(unsafe.Add(a, _consts[39]))
	aw = cC
	goto aS
aT:
	a5 = 0
	m.StepsLeft = c - 1
	Fn2269(m, aw, 16879519, a5)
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
	Fn5838(m, x)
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
	Fn2379(m, x)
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
	dw = Fn1843(m, b)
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
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	if dz <= bn {
		aA = 0
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[24])))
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
	d2 = Fn1865(m, ak)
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
	eH = Fn1843(m, an)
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
	eK = *(*int32)(unsafe.Add(a, _consts[23]))
	if eK <= bN {
		aL = 0
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[24])))
	aL = eL
p:
	bP = aL
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	eY = Fn5813(m, Q, F, R, S)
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
	fa = *(*int32)(unsafe.Add(a, _consts[39]))
	as = fa
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn2269(m, as, 16844973, 0)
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
	Fn2289(m, 16873752, j)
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
func Fn5888(m *base.Module, l0 int32, l1 int32) int32 {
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
	cH = Fn1843(m, V)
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
	cK = Fn1850(m, a8)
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
	dl = Fn1883(m, v, E, ax)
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
	Fn5795(m, k, G, by, l)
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
	Fn5795(m, n, d, 0, bW)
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
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b1, b2, b3, b4, b5, v, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, b, d, e, av, be, C, bf, w, x, E, y, L, ci int32
	var cj, ck, cl, cm, cn, co, f, cp, cq, aw, bg, F, ag, g, cr, ah int32
	var cs, bh, bi, bj, ax, ay, ct, bk, cu, N, O, cv, cw, cx, cy, cz int32
	var cA, cB, cC, U, cD, cE, cF, cG, cH, cI, cJ, bl, cK, cL, cM, az int32
	var cN, bm, bn, cO, cP, cQ, cR, cS, cT, cU, bo, cV, cW, cX, cY, cZ int32
	var bp, c0, c1, bq, c2, c3, c4, c5, c6, c7, c8, H, c9, da, db, dc int32
	var dd, de, df, aA, dg, aB, dh, di, br, bs, bt, aC, dj, bu, dk, dl int32
	var dm, bv, dn, do, bw, dp, dq, dr, ds, dt, bx, du, dv, dw, dx, dy int32
	var dz, aD, ai, dA, dB, dC, z, dD, aj, dE, by, I, ak, dF, bz, bA int32
	var bB, aE, aF, dG, dH, dI, aG, dJ, P, Q, dK, dL, dM, h, dN, dO int32
	var dP, J, dQ, aH, al, aI, bC, dR, aJ, dS, A, aK, V, R, am, G int32
	var an, dT, ao, dU, dV, dW, bD, dX, dY, bE, W, X, dZ, d0, bF, aL int32
	var d1, bG, d2, bH, aM, d3, bI, d4, aN, K, S, T, Y, d5, ap, d6 int32
	var d7, d8, bJ, d9, ea, bK, Z, aO, eb, aP, aQ, ec, bL, ed, bM, ee int32
	var bN, bO, ef, aa, ab, ac, ad, aq, eg, eh, ei, ej, ek, el, em, en int32
	var bP, eo, ep, ae, af, eq, er, es, et, eu, ev, ew, aR, ex, bQ, ey int32
	var bR, bS, ez, eA, aS, eB, ar, eC, eD, aT, eE, eF, bT, eG, bU, eH int32
	var bV, bW, bX, eI, eJ, eK, eL, eM, eN, bY, eO, eP, eQ, aU, eR, bZ int32
	var eS, b0, aV, as, aW, aX, aY, aZ, a0, a1, a2, eT, eU, at, eV, eW int32
	var eX, a3, au, a4, a5, a6, a7, a8, a9, ba, bb, eY, eZ, bc, bd, e0 int32
	var e1, e2, i, j, k, l, n, o, p, q, r, s, t, u, e3, e4 int32
	var e5, e6, e7, e8, B, e9, fa, fb int32
	D = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	b = l0
	d = l1
	e = l2
	av = l3
	be = D
	C = D
	bf = D
	w = D
	x = D
	E = D
	y = D
	L = D
l:
	ci = m.G1
	if ci == 2 {
		goto m
	}
	f = D
n:
	cp = m.G1
	if cp == 0 {
		goto o
	}
	F = av
	ag = be
	g = bf
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	ah = ag
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	ax = F
	ay = ah
t:
	ct = m.G1
	bk = 0
	if base.B2i32(ct == bk)|base.B2i32(f == bk) != 0 {
		goto u
	}
v:
	N = ax
	O = ay
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	aD = N
	ai = O
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	z = L
C:
	dD = m.G1
	if dD != 0 {
		goto D
	}
	aj = base.B2i32(e < 0)
E:
	dE = m.G1
	if dE == 0 {
		goto F
	}
	I = aj
	ak = ai
G:
	dF = m.G1
	if dF == 0 {
		goto H
	}
	aF = ak
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	aG = I
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
M:
	P = aG
	Q = aF
N:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	h = E
P:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
	J = C
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	A = d
	aK = P
	V = Q
	R = J
	am = w
	G = x
	an = y
T:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	ao = aK
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
	bD = ao
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	bE = am
Z:
	W = bD
	X = bE
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
	aN = e
	K = W
	S = V
	T = R
	Y = an
ac:
	d5 = m.G1
	if d5 == 0 {
		goto ad
	}
	ap = aN
ae:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
	bJ = ap
ag:
	d9 = m.G1
	if d9 == 0 {
		goto ah
	}
	bK = X
ai:
	Z = bJ
	aO = bK
aj:
	eb = m.G1
	if eb == 0 {
		goto ak
	}
	aa = A
	ab = Z
	ac = K
	ad = S
	aq = aO
al:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	bZ = b
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	b0 = bZ
	aV = aa
	as = ab
	aW = ac
	aX = ad
	aY = T
	aZ = aq
	a0 = G
	a1 = h
	a2 = Y
ar:
	eT = m.G1
	if eT == 0 {
		goto as
	}
	at = b0
at:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	eX = m.G1
	if eX == 0 {
		goto aw
	}
	a3 = at
	au = aV
	a4 = as
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
f:
	eY = m.G1
	if eY == 0 {
		goto ax
	}
	bc = a3
	bd = au
ay:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 12) != 0 {
		goto az
	}
aA:
	e2 = m.G1
	if e2 == 0 {
		goto aB
	}
	m.StepsLeft = c
	return
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 48
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b6
	d = ch
	e = b7
	av = b8
	be = b9
	C = ca
	bf = cb
	w = cc
	x = cd
	E = ce
	y = cf
	L = cg
	goto l
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = u
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = t
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 48
	m.StepsLeft = c
	return
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto n
o:
	cq = m.G0
	aw = cq - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = av
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	F = bg
	ag = base.B2i32(bg&542720 == 0)
	g = aw
	goto p
q:
	if ag != 0 {
		aD = F
		ai = ag
		goto A
	}
	ah = base.B2i32(b == 0)
	goto r
s:
	if ah != 0 {
		N = F
		O = ah
		goto c
	}
	bh = b & 3
	if bh != 0 {
		N = F
		O = bh
		goto c
	}
	bi = base.B2i32(F&16415 != 16389)
	if F&16415 != 16389 {
		N = F
		O = bi
		goto c
	}
	bj = F & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	ax = bj
	ay = bi
	goto t
u:
	m.StepsLeft = c - 1
	Fn2381(m, b)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = b
		j = d
		k = e
		l = ax
		n = ay
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 0
		goto a
	}
	goto v
w:
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	U = b
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	bl = 0
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	az = U
aH:
	cN = m.G1
	bm = 0
	if base.B2i32(cN == bm)|base.B2i32(bl == bm) != 0 {
		goto aI
	}
aJ:
	cP = m.G1
	if cP == 0 {
		goto aK
	}
b:
	bp = 1
	c0 = m.G1
	if c0 == bp {
		i = b
		j = d
		k = e
		l = N
		n = O
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = bp
		goto a
	}
	goto x
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	U = cC
	goto aD
aL:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bn
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bo
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = az
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + bo
	goto b
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bl = cJ
	goto aF
aG:
	if U == 0 {
		goto b
	}
	if U&3 != 0 {
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cL&8 == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, _consts[39]))
	az = cM
	goto aH
aI:
	bn = 0
	m.StepsLeft = c - 1
	Fn2269(m, az, 16879519, bn)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aL
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bq = 0
	c2 = m.G1
	if c2 == 2 {
		goto aM
	}
	H = b
aN:
	c9 = m.G1
	if c9 == 2 {
		goto aO
	}
	aA = bq
aP:
	dg = m.G1
	if dg != 0 {
		goto aQ
	}
	aB = base.B2i32(H == 0)
aR:
	dh = m.G1
	di = m.G1
	if di != 0 {
		goto aS
	}
	if aB != 0 {
		goto d
	}
	if H&3 != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if br&2048 != 0 {
		goto d
	}
	bs = base.B2i32(br&16415 != 16389)
aT:
	if bs != 0 {
		goto aU
	}
	bt = 1
aV:
	aC = 0
	dj = m.G1
	if base.B2i32(dj == aC)|base.B2i32(aA == aC) != 0 {
		goto aW
	}
	bu = aC
aX:
	if bu != 0 {
		goto aY
	}
aZ:
	dl = m.G1
	if dl == 0 {
		goto g
	}
d:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aA == 1) != 0 {
		goto a0
	}
a1:
	do = m.G1
	if do == 0 {
		goto a2
	}
g:
	dz = m.G1
	if dz == 1 {
		i = b
		j = d
		k = e
		l = N
		n = O
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 2
		goto a
	}
	goto z
aM:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	H = c8
	goto aN
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bw
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + bx
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = H
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bx
	goto g
aO:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aA = df
	goto aP
aQ:
	aB = bq
	goto aR
aS:
	bs = aB
	goto aT
aU:
	bt = dh
	goto aV
aW:
	bu = bt
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn5838(m, H)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bw = 0
		goto h
	}
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn2379(m, H)
	a = m.M
	c = m.StepsLeft
	bv = 1
	dn = m.G1
	if dn == bv {
		bw = bv
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = c - 1
	dB = Fn5876(m, b)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = b
		j = d
		k = e
		l = aD
		n = ai
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 3
		goto a
	}
	z = dB
	goto C
D:
	aj = aD
	goto E
F:
	if aj != 0 {
		b0 = b
		aV = d
		as = e
		aW = aj
		aX = ai
		aY = C
		aZ = w
		a0 = x
		a1 = E
		a2 = y
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+24))
	I = by
	ak = base.B2i32(by == 0)
	goto G
H:
	if ak != 0 {
		aE = ak
		goto i
	}
	bz = I & 3
	if bz != 0 {
		aE = bz
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	bB = base.B2i32(bA&31 == 5)
	if bA&31 == 5 {
		P = I
		Q = bB
		goto N
	}
	aE = bB
i:
	aF = aE
	goto I
J:
	m.StepsLeft = c - 1
	dH = Fn4368(m, I, 5, 16845228, 3377)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = b
		j = d
		k = e
		l = I
		n = aF
		o = C
		p = w
		q = x
		r = E
		s = y
		t = z
		u = 4
		goto a
	}
	aG = dH
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aG
	goto M
O:
	m.StepsLeft = c - 1
	dL = Fn1877(m, b, P)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		i = b
		j = d
		k = e
		l = P
		n = Q
		o = C
		p = w
		q = x
		r = E
		s = y
		t = z
		u = 5
		goto a
	}
	h = dL
	goto P
Q:
	m.StepsLeft = c - 1
	dO = Fn5875(m, b, h)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = b
		j = d
		k = e
		l = P
		n = Q
		o = C
		p = w
		q = x
		r = h
		s = y
		t = z
		u = 6
		goto a
	}
	J = dO
	goto R
S:
	if J < d {
		a3 = b
		au = d
		a4 = e
		a5 = P
		a6 = Q
		a7 = J
		a8 = w
		a9 = x
		ba = h
		bb = y
		goto f
	}
	aH = d + J
	if aH&d < 0 {
		a3 = b
		au = d
		a4 = e
		a5 = aH
		a6 = Q
		a7 = J
		a8 = w
		a9 = x
		ba = h
		bb = y
		goto f
	}
	if d < 0 {
		goto a3
	}
	al = d
a4:
	aI = b + 16
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if bC&8192 != 0 {
		goto a5
	}
	aJ = aI
a6:
	dS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = al
	A = aI
	aK = al
	V = aJ
	R = J - al
	am = bC
	G = aJ + dS
	an = base.B2i32(z == 0)
	goto T
a3:
	al = aH
	goto a4
a5:
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dR
	goto a6
U:
	if an != 0 {
		ao = g + 28
		goto V
	}
	W = aK + V
	X = am
	goto aa
W:
	m.StepsLeft = c - 1
	dV = Fn5893(m, V, G, ao, h)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = b
		j = A
		k = e
		l = ao
		n = V
		o = R
		p = am
		q = G
		r = h
		s = an
		t = z
		u = 7
		goto a
	}
	bD = dV
	goto X
Y:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = dY
	goto Z
ab:
	d0 = base.B2i32(e < R)
	bF = X & 8192
	if W != 0 {
		goto a7
	}
a8:
	if bF != 0 {
		goto a9
	}
	bG = A
ba:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = bG + d2
bb:
	if e < R {
		goto bc
	}
	aM = R
bd:
	if bF != 0 {
		goto be
	}
	bI = A
bf:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aM
	aN = aM
	K = bH
	S = d4 + bI
	T = base.B2i32(z == 0)
	Y = d0
	goto ac
a7:
	if uint32(G) < uint32(W) {
		goto bg
	}
	aL = W
bh:
	if aL != 0 {
		bH = aL
		goto bb
	}
	goto a8
bg:
	aL = G
	goto bh
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	bG = d1
	goto ba
bc:
	aM = e
	goto bd
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	bI = d3
	goto bf
ad:
	if T != 0 {
		ap = g + 28
		goto ae
	}
	Z = aN + K
	aO = X
	goto aj
af:
	m.StepsLeft = c - 1
	d7 = Fn5893(m, K, S, ap, h)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		i = b
		j = A
		k = ap
		l = K
		n = S
		o = T
		p = X
		q = G
		r = h
		s = Y
		t = z
		u = 8
		goto a
	}
	bJ = d7
	goto ag
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = ea
	goto ai
ak:
	aP = aO & 8192
	if Z != 0 {
		goto bi
	}
bj:
	if aP != 0 {
		goto bk
	}
	bL = A
bl:
	ed = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bM = bL + ed
bm:
	if aP != 0 {
		goto bn
	}
	bN = A
bo:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	aa = bO
	ab = bM - K
	ac = ef
	ad = K - bN
	aq = aP
	goto al
bi:
	if uint32(S) < uint32(Z) {
		goto bp
	}
	aQ = Z
bq:
	if aQ != 0 {
		bM = aQ
		goto bm
	}
	goto bj
bp:
	aQ = S
	goto bq
bk:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = ec
	goto bl
bn:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = ee
	goto bo
am:
	m.StepsLeft = c - 1
	Fn5927(m, b, ad, ab, aa, 0, ac)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = b
		j = aa
		k = ab
		l = ac
		n = ad
		o = T
		p = aq
		q = G
		r = h
		s = Y
		t = z
		u = 9
		goto a
	}
	goto an
ao:
	ej = m.G1
	if ej == 2 {
		goto br
	}
	ae = b
	af = h
bs:
	eq = m.G1
	if eq == 2 {
		goto bt
	}
	aR = 0
bu:
	ex = m.G1
	if af != 0 {
		goto bv
	}
	bQ = 1
bw:
	if bQ != 0 {
		goto bx
	}
	ar = ae
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	aT = af
bA:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aR == 1) != 0 {
		goto bB
	}
	bU = ar
bC:
	eH = m.G1
	if eH == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eR = m.G1
	if eR == 1 {
		i = b
		j = aa
		k = ab
		l = ac
		n = ad
		o = T
		p = aq
		q = G
		r = h
		s = Y
		t = z
		u = 10
		goto a
	}
	bZ = aU
	goto ap
br:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bP)))
	ep = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ae = eo
	af = ep
	goto bs
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bX
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	aU = 0
	goto e
bt:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aR = ew
	goto bu
bv:
	bQ = ex
	goto bw
bx:
	ey = m.G1
	bR = 0
	if base.B2i32(ey == bR)|base.B2i32(aR == bR) != 0 {
		goto bE
	}
	aS = ae
bF:
	eB = m.G1
	if eB == 0 {
		goto bG
	}
	ar = aS
	goto by
bE:
	bS = 0
	m.StepsLeft = c - 1
	ez = Fn1872(m, ae, bS)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bV = ae
		bW = af
		bX = bS
		goto j
	}
	aS = ez
	goto bF
bG:
	aU = aS
	goto e
bz:
	eD = *(*int32)(unsafe.Add(a, uint32(af+68)))
	aT = eD & 16777215
	goto bA
bB:
	m.StepsLeft = c - 1
	eF = Fn1872(m, ar, aT)
	a = m.M
	c = m.StepsLeft
	bT = 1
	eG = m.G1
	if eG == bT {
		bV = ar
		bW = aT
		bX = bT
		goto j
	}
	bU = eF
	goto bC
bD:
	aU = bU
	goto e
aq:
	m.G0 = g + 32
	m.StepsLeft = c
	return
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	eU = *(*int32)(unsafe.Add(a, _consts[54]))
	at = eU
	goto at
au:
	m.StepsLeft = c - 1
	Fn2269(m, at, 16873866, g)
	a = m.M
	c = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		i = at
		j = aV
		k = as
		l = aW
		n = aX
		o = aY
		p = aZ
		q = a0
		r = a1
		s = a2
		t = z
		u = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	eZ = *(*int32)(unsafe.Add(a, _consts[54]))
	bc = eZ
	bd = g + 16
	goto ay
az:
	m.StepsLeft = c - 1
	Fn2269(m, bc, 16844579, bd)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = bc
		j = bd
		k = a4
		l = a5
		n = a6
		o = a7
		p = a8
		q = a9
		r = ba
		s = bb
		t = z
		u = 12
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6094(m, q, r, K, L)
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
	bV = Fn4175(m, r)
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
	b0 = Fn4175(m, P)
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
	Fn5926(m, q, O, al, am)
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
	Fn6875(m, an, 2, 3)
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
	Fn6094(m, q, d, a3, c)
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
	ck = Fn5932(m, q, d, a4, a4)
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
	co = Fn5876(m, q)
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
	cu = Fn1843(m, q)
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
	cx = *(*int32)(unsafe.Add(a, _consts[23]))
	if cx <= bd {
		aG = 0
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[24])))
	aG = cy
g:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	as = aG
	at = cz & 3145728
	goto aj
ak:
	m.StepsLeft = b - 1
	cB = Fn5874(m, Q, R, as, at)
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
	cE = Fn5875(m, d, 0)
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
	Fn5926(m, q, F, V, c)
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
	cL = Fn5875(m, q, 0)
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
	cO = Fn5094(m, B, W, w, C, 2)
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
	Fn5926(m, q, X, Y, c)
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
	c0 = Fn4175(m, D)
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
	Fn5926(m, q, aw, bh, c)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[54]))
	aJ = c6
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16880231, 0)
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
func Fn6123(m *base.Module, l0 int32, l1 int32) int32 {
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
	c0 = Fn1843(m, Z)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c3 <= bk {
		aM = 0
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[24])))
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
	di = Fn4368(m, H, 5, 16845228, 3377)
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
	dq = Fn1843(m, y)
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
	dt = *(*int32)(unsafe.Add(a, _consts[23]))
	if dt <= by {
		aS = 0
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[24])))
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
	dz = Fn5814(m, ai, ah, aj)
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
	dZ = Fn1843(m, al)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if d2 <= bI {
		aW = 0
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[24])))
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
	ej = Fn1877(m, c, am)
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
	ev = Fn1843(m, f)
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
	ey = *(*int32)(unsafe.Add(a, _consts[23]))
	if ey <= b6 {
		a5 = 0
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[24])))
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
	eE = Fn5814(m, au, at, as)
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
	eN = Fn1843(m, c)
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
	eQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if eQ <= ce {
		a9 = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[24])))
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
	eW = Fn5814(m, aE, aD, aC)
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
	e2 = Fn5379(m, I, z, aG, aF)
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
func Fn6498(m *base.Module, l0 int32, l1 int32) int32 {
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
	if al == 18006512 {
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
	Fn2295(m, R, 18006512)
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
	Fn2296(m, q, 16858794)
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
	dK = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	dL = Fn4331(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	aP = dK
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2269(m, aP, 16957079, P)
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
	ao = 18006512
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
	b4 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b4
	ej = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+328)))
	aY = el
	aZ = aX
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn2750(m, aY, aV, aW, ao)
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
	eI = Fn6496(m, ar, Y)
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
	fa = Fn4372(m, au)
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
	fS = Fn4372(m, ab)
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
	fY = Fn1549(m, bs, ay, br, bb, bc, bd, be, bf)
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
	Fn6508(m, az, aA, c)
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
	Fn2743(m, d, x)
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
	Fn2743(m, d, ad)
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
	Fn2743(m, d, ae)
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
	Fn2743(m, d, af)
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
	Fn2743(m, d, ag)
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
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = gH
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2269(m, bF, 16814365, 0)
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
func Fn6553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c8, c9, da, db, dc, w, dd, de, df, dg, dh, di, dj, dk, dl int32
	var c, an, bJ, aV, bK, q, x, p, r, dm, dn, do, dp, dq, dr, ds int32
	var e, dt, bL, aW, aX, t, du, bM, U, dv, dw, dx, dy, dz, V, dA int32
	var dB, dC, dD, dE, y, W, X, bN, bO, dF, dG, dH, dI, dJ, dK, dL int32
	var ao, dM, dN, bP, N, Y, dO, dP, bQ, bR, aY, Z, aa, dQ, ap, aZ int32
	var a0, dR, bS, dS, dT, bT, dU, bU, dV, aq, dW, ab, ac, ad, dX, bV int32
	var dY, dZ, bW, bX, bY, d0, d1, d2, a1, d3, d4, d5, a2, a3, a4, a5 int32
	var d6, d7, d8, d9, ea, eb, ae, ec, ed, ee, bZ, ef, d, eg, b0, ar int32
	var F, eh, O, ei, ej, ek, b1, el, a6, em, a7, en, eo, ep, a8, eq int32
	var a9, er, es, et, b2, as, eu, ev, at, ew, b3, au, z, ex, b4, ey int32
	var b5, b6, ba, ez, eA, eB, av, eC, b7, aw, eD, b8, bb, b9, P, G int32
	var H, eE, eF, eG, eH, bc, eI, bd, eJ, eK, eL, be, eM, bf, eN, eO int32
	var eP, ca, af, I, s, eQ, ax, eR, bg, eS, eT, eU, eV, eW, cb, eX int32
	var eY, ay, cc, eZ, e0, e1, e2, e3, e4, e5, cd, e6, ce, J, cf, e7 int32
	var e8, e9, cg, fa, fb, bh, fc, ch, fd, fe, ff, fg, fh, fi, fj, ci int32
	var fk, fl, fm, cj, fn, ck, fo, fp, az, fq, cl, fr, fs, ft, fu, fv int32
	var cm, fw, fx, aA, cn, fy, bi, fz, fA, fB, fC, fD, fE, fF, fG, co int32
	var fH, fI, bj, fJ, cp, fK, fL, bk, fM, fN, fO, fP, fQ, fR, cq, fS int32
	var fT, fU, cr, fV, K, fW, fX, ag, fY, fZ, f0, aB, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, f8, ah, f9, ga, gb, gc, gd, ge, gf, ct, gg, gh int32
	var gi, cu, cv, bl, gj, cw, bm, gk, gl, cx, gm, gn, gp, gq, gr, gs int32
	var cy, gt, gu, gv, gw, gx, cz, gy, u, gz, cA, gA, gB, cB, gC, gD int32
	var L, A, v, gE, cC, gF, gG, gH, gI, gJ, cD, gK, gL, aC, cE, gM int32
	var bn, gN, gO, gP, gQ, gR, gS, gT, gU, cF, gV, gW, bo, gX, cG, gY int32
	var gZ, bp, g0, g1, g2, g3, g4, g5, cH, g6, g7, g8, cI, g9, B, ha int32
	var cJ, hb, ai, hc, hd, he, hf, hg, aj, hh, hi, hj, hk, hl, ak, Q int32
	var cK, cL, bq, hm, hn, ho, hp, hq, hr, hs, aD, ht, hu, cM, hv, hw int32
	var br, E, hx, aE, hy, cN, hz, hA, aF, hB, hC, aG, hD, hE, cO, hF int32
	var bs, hG, hH, hI, bt, bu, bv, hJ, cP, hK, hL, hM, bw, bx, by, bz int32
	var bA, hN, hO, hP, hQ, hR, hS, al, hT, hU, hV, hW, hX, aH, hY, hZ int32
	var h0, h1, h2, aI, h3, h4, h5, h6, aJ, bB, bC, cQ, h7, h8, h9, ia int32
	var ib, ic, id, cR, ie, ig, ih, bD, bE, ii, cS, ij, ik, cT, il, im int32
	var in, io, ip, iq, ir, aK, is, it, iu, cU, iv, bF, iw, am, ix, iy int32
	var aL, R, S, iz, iA, iB, T, iC, iD, aM, iE, iF, iG, cV, cW, cX int32
	var bG, cY, cZ, iH, bH, aN, aO, aP, aQ, aR, aS, aT, iI, iJ, aU, iK int32
	var iL, iM, c0, c1, c2, c3, c4, c5, c6, c7, iN, iO, iP, bI, iQ, iR int32
	var iS, f, g, h, i, j, k, l, n, o, iT, iU, iV, iW, iX, iY int32
	var C, iZ, i0, i1 int32
	var i2 int64
	_ = hK
	D = 0
	c8 = m.G1
	if c8 == 2 {
		goto t
	}
	c = l0
	an = l1
	bJ = D
	aV = D
	bK = D
	q = D
	x = D
	p = D
	r = D
u:
	dm = m.G1
	if dm == 2 {
		goto v
	}
	e = D
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	aX = bJ
	t = bK
y:
	du = m.G1
	bM = 0
	if base.B2i32(du == bM)|base.B2i32(e == bM) != 0 {
		goto z
	}
	d = an
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	ar = aX
	F = aV
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	O = ar
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	a6 = O
I:
	em = m.G1
	if em == 0 {
		as = a6
		goto c
	}
	a7 = a6
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	a8 = a7
L:
	eq = m.G1
	if eq == 0 {
		as = a8
		goto c
	}
	a9 = a8
M:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b2 = a9
O:
	as = b2
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	at = as
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	au = at
	z = F
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	ba = au
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	av = ba
W:
	eC = m.G1
	if av != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 == 0 {
		af = av
		I = z
		s = x
		goto b
	}
	aw = av
d:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	P = aw
	G = z
	H = x
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	bc = P
ae:
	eI = m.G1
	if eI == 0 {
		af = bc
		I = G
		s = H
		goto b
	}
	bd = bc
af:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	be = bd
ah:
	eM = m.G1
	if eM == 0 {
		af = be
		I = G
		s = H
		goto b
	}
	bf = be
ai:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	ca = bf
ak:
	af = ca
	I = G
	s = H
b:
	eQ = m.G1
	if eQ != 0 {
		goto al
	}
	ax = t + 28
am:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	ck = ax
ao:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
	az = ck
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
	K = I
as:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	ag = az
au:
	fY = m.G1
	if fY == 0 {
		goto av
	}
	aB = ag
aw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	u = K
ay:
	gz = m.G1
	if gz == 0 {
		goto az
	}
	L = aB
	A = q
	v = r
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	B = p
aC:
	ha = m.G1
	if v != 0 {
		goto aD
	}
	cJ = 1
aE:
	if cJ != 0 {
		goto aF
	}
	am = d
aG:
	ix = m.G1
	if ix == 0 {
		goto aH
	}
	aL = am
	R = L
	S = s
aI:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	T = aL
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	aM = c
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
aO:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	cW = aM
aQ:
	cX = cW
	bG = T
	cY = R
	cZ = S
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	bH = cX
	aN = bG
	aO = cY
	aP = u
	aQ = A
	aR = cZ
	aS = B
	aT = v
h:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aU = bH
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	c0 = aU
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
aY:
	iN = m.G1
	if iN == 0 {
		goto aZ
	}
	bI = c0
a0:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
a2:
	iS = m.G1
	if iS == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	de = *(*int32)(unsafe.Add(a, uint32(w)+8))
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	di = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dd
	an = dl
	bJ = de
	aV = df
	bK = dg
	q = dh
	x = di
	p = dk
	r = dj
	goto u
a:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = o
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 36
	m.StepsLeft = b
	return 0
v:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto w
x:
	bL = m.G0
	aW = bL - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = an
	aX = bL
	t = aW
	goto y
z:
	U = 0
	dv = m.G1
	if dv == 2 {
		goto a4
	}
	y = c
	W = U
	X = U
	bN = U
	bO = U
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	ao = U
a7:
	dM = m.G1
	if dM == 0 {
		goto a8
	}
	N = bN
	Y = bO
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aY = W
	Z = X
	aa = N
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	a0 = aY
bd:
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(ao == bS) != 0 {
		goto be
	}
bf:
	dT = m.G1
	if dT == 0 {
		goto bg
	}
	bT = a0
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	ab = bT
	ac = Z
	ad = aa
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ao == 1) != 0 {
		goto bj
	}
bk:
	dZ = m.G1
	if dZ == 0 {
		goto bl
	}
	bW = ab
	bX = ac
	bY = ad
bm:
	d0 = m.G1
	if d0 == 0 {
		goto bn
	}
	a1 = bW
bo:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ao == 2) != 0 {
		goto bp
	}
bq:
	d5 = m.G1
	if d5 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ef = m.G1
	if ef == 1 {
		f = c
		g = an
		h = aX
		i = aV
		j = q
		k = x
		l = p
		n = r
		o = 0
		goto a
	}
	d = bZ
	goto A
a4:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	y = dA
	W = dB
	X = dE
	bN = dC
	bO = dD
	goto a5
f:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = a5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a3
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bZ = 0
	goto i
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ao = dL
	goto a7
a8:
	dN = m.G0
	bP = dN - 16
	m.G0 = bP
	N = base.B2i32(y == 0)
	Y = bP
	goto a9
ba:
	if N != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	if y&3 != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 != 12 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bR = bQ & -2
	aY = bR
	Z = bQ
	aa = bR
	goto bb
bc:
	ap = aY
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 18006512 {
		bT = ap
		goto bh
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aZ != 0 {
		ap = aZ
		goto bs
	}
	a0 = aZ
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2295(m, aa, 18006512)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a2 = a0
		a3 = Z
		a4 = aa
		a5 = 0
		goto f
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bU = y + 20
	if Z&1 == 0 {
		goto bt
	}
	aq = bU
bu:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aq+28))))
	if dW&14336 == 6144 {
		bW = aq
		bX = Z
		bY = aa
		goto bm
	}
	m.G0 = Y + 16
	bZ = aq
	goto i
bt:
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aq = dV
	goto bu
bj:
	m.StepsLeft = b - 1
	Fn2296(m, y, 16858794)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dY = m.G1
	if dY == bV {
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = bV
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	d1 = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	d2 = Fn4331(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	a1 = d1
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2269(m, a1, 16957079, Y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a2 = a1
		a3 = bX
		a4 = bY
		a5 = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	ar = b0 & 16384
	F = b0
	goto C
D:
	if ar != 0 {
		as = ar
		goto c
	}
	O = int32(uint32(F)>>11)&7 - 1
	goto E
F:
	switch O {
	case 0:
	case 1:
		a7 = O
		goto J
	default:
		a9 = O
		goto M
	}
	goto G
H:
	m.StepsLeft = b - 1
	ek = Fn6489(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		f = c
		g = d
		h = O
		i = F
		j = q
		k = x
		l = p
		n = r
		o = b1
		goto a
	}
	a6 = ek
	goto I
K:
	m.StepsLeft = b - 1
	eo = Fn6506(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = c
		g = d
		h = a7
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 2
		goto a
	}
	a8 = eo
	goto L
N:
	m.StepsLeft = b - 1
	es = Fn6507(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = d
		h = a9
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 3
		goto a
	}
	b2 = es
	goto O
P:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	at = ev & 511
	goto Q
R:
	if at != 0 {
		af = at
		I = F
		s = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	au = base.B2i32(b3 == 2)
	z = b3
	goto S
T:
	if au != 0 {
		aw = au
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	ey = base.B2i32(z == b4)
	if z == b4 {
		aw = ey
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	b6 = base.B2i32(z == b5)
	if z == b5 {
		aw = b6
		goto d
	}
	ba = b6
	goto U
V:
	m.StepsLeft = b - 1
	eA = Fn6568(m, z, c)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = c
		g = d
		h = ba
		i = z
		j = q
		k = x
		l = p
		n = r
		o = 4
		goto a
	}
	av = eA
	goto W
X:
	b7 = eC
	goto Y
Z:
	b8 = d + 28
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	b9 = bb & 49151
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(b9)
	P = int32(uint32(bb)>>11)&7 - 1
	G = bb
	H = b9
	goto aa
ab:
	switch P {
	case 0:
	case 1:
		bd = P
		goto af
	default:
		bf = P
		goto ai
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	eG = Fn6489(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = c
		g = d
		h = P
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 5
		goto a
	}
	bc = eG
	goto ae
ag:
	m.StepsLeft = b - 1
	eK = Fn6506(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = c
		g = d
		h = bd
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 6
		goto a
	}
	be = eK
	goto ah
aj:
	m.StepsLeft = b - 1
	eO = Fn6507(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = c
		g = d
		h = bf
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 7
		goto a
	}
	ca = eO
	goto ak
al:
	ax = af
	goto am
an:
	bg = 0
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	ay = ax
	cc = bg
bw:
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	cd = bg
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	J = cc
	cf = bg
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
bC:
	e9 = m.G1
	cg = 0
	if base.B2i32(e9 == cg)|base.B2i32(cd == cg) != 0 {
		goto bD
	}
	bh = J
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
bG:
	ch = bh
bH:
	fd = m.G1
	if fd == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fn = m.G1
	if fn == 1 {
		f = c
		g = d
		h = ax
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 8
		goto a
	}
	ck = cj
	goto ao
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = eX
	cc = eY
	goto bw
bJ:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = J
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	cj = 0
	goto j
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cd = e5
	goto by
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	J = ce
	cf = base.B2i32(ce == 0)
	goto bA
bB:
	if cf != 0 {
		goto k
	}
	if J&3 != 0 {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e8&31 == 5 {
		ch = J
		goto bH
	}
k:
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn4368(m, J, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bJ
	}
	bh = fa
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh
	goto bG
bI:
	cj = ch
	goto j
ap:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	az = fp
	goto aq
ar:
	cl = 0
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	aA = az
	cn = cl
bL:
	fy = m.G1
	if fy != 0 {
		goto bM
	}
	bi = 0
bN:
	fz = m.G1
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	co = cl
bP:
	if base.B2i32(fz == 0)|base.B2i32(co == 0) != 0 {
		goto bQ
	}
	bj = aA
bR:
	fJ = m.G1
	if fJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fV = m.G1
	if fV == 1 {
		f = c
		g = d
		h = az
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 9
		goto a
	}
	K = cr
	goto as
bT:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bi
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cr = 0
	goto l
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cm)))
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aA = fw
	cn = fx
	goto bL
bM:
	bi = cn
	goto bN
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	co = fG
	goto bP
bQ:
	m.StepsLeft = b - 1
	fH = Fn1843(m, aA)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bT
	}
	bj = fH
	goto bR
bS:
	if bj < 0 {
		bk = bi
		goto m
	}
	cp = bj & 16777215
	fK = *(*int32)(unsafe.Add(a, _consts[23]))
	if fK <= cp {
		bk = 0
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cp<<4)+uint32(_consts[24])))
	bk = fL
m:
	cr = bk
	goto l
at:
	fX = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ag = base.B2i32(fX != 1)
	goto au
av:
	if ag != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	if fZ&1 != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = f0
	goto aw
ax:
	cs = 0
	f2 = m.G1
	if f2 == 2 {
		goto bU
	}
	ah = aB
bV:
	f9 = m.G1
	if f9 == 2 {
		goto bW
	}
	ct = cs
bX:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bY
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	cu = gi & 8
bZ:
	if cu != 0 {
		goto b0
	}
	cv = 1
b1:
	bl = 0
	gj = m.G1
	if base.B2i32(gj == bl)|base.B2i32(ct == bl) != 0 {
		goto b2
	}
	cw = bl
b3:
	if cw != 0 {
		goto b4
	}
	cx = ah
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gy = m.G1
	if gy == 1 {
		f = c
		g = d
		h = aB
		i = K
		j = q
		k = s
		l = p
		n = r
		o = 10
		goto a
	}
	u = cz
	goto ay
bU:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = f8
	goto bV
b7:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cy
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = ah
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + cy
	cz = 0
	goto n
bW:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ct = gf
	goto bX
bY:
	cu = cs
	goto bZ
b0:
	cv = gg
	goto b1
b2:
	cw = cv
	goto b3
b4:
	bm = 0
	m.StepsLeft = b - 1
	gk = Fn5806(m, bm, ah, bm)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto b7
	}
	cx = gk
	goto b5
b6:
	cz = cx
	goto n
az:
	cA = u + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if gA&32 != 0 {
		goto b8
	}
	cB = cA
b9:
	gC = *(*int32)(unsafe.Add(a, uint32(u+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	L = gD
	A = cB
	v = gC
	goto aA
b8:
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = gB
	goto b9
aB:
	cC = 0
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	aC = L
	cE = cC
cb:
	gM = m.G1
	if gM != 0 {
		goto cc
	}
	bn = 0
cd:
	gN = m.G1
	gO = m.G1
	if gO == 2 {
		goto ce
	}
	cF = cC
cf:
	if base.B2i32(gN == 0)|base.B2i32(cF == 0) != 0 {
		goto cg
	}
	bo = aC
ch:
	gX = m.G1
	if gX == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g9 = m.G1
	if g9 == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = p
		n = v
		o = 11
		goto a
	}
	B = cI
	goto aC
cj:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bn
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	cI = 0
	goto o
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cD)))
	gL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aC = gK
	cE = gL
	goto cb
cc:
	bn = cE
	goto cd
ce:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cF = gU
	goto cf
cg:
	m.StepsLeft = b - 1
	gV = Fn1843(m, aC)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto cj
	}
	bo = gV
	goto ch
ci:
	if bo < 0 {
		bp = bn
		goto p
	}
	cG = bo & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[23]))
	if gY <= cG {
		bp = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cG<<4)+uint32(_consts[24])))
	bp = gZ
p:
	cI = bp
	goto o
aD:
	cJ = ha
	goto aE
aF:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
cl:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto cm
	}
	bF = d
cn:
	iw = m.G1
	if iw == 0 {
		cX = c
		bG = bF
		cY = L
		cZ = s
		goto aR
	}
	am = bF
	goto aG
ck:
	ai = 0
	hc = m.G1
	if hc == 2 {
		goto co
	}
	ak = 16844117
	Q = ai
	cK = ai
	cL = ai
	bq = ai
cp:
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	aD = ai
cr:
	ht = m.G1
	if ht == 0 {
		goto cs
	}
	br = cK
	E = cL
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	aE = br
cv:
	hy = m.G1
	cN = 0
	if base.B2i32(hy == cN)|base.B2i32(aD == cN) != 0 {
		goto cw
	}
	aF = aE
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	aG = bq
cz:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aD == 1) != 0 {
		goto cA
	}
	bs = Q
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	bt = ak
	bu = bs
	bv = aF
cD:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aD == 2) != 0 {
		goto cE
	}
q:
	hM = m.G1
	if hM == 0 {
		goto cF
	}
r:
	hW = m.G1
	if hW == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 12
		goto a
	}
	goto cl
co:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 20
	hg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = hh
	Q = hl
	cK = hi
	cL = hj
	bq = hk
	goto cp
g:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = bA
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bz
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	goto r
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aD = hs
	goto cr
cs:
	hu = m.G0
	cM = hu - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	hv = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	br = base.B2i32(hw&-3 == 0)
	E = cM
	goto ct
cu:
	if br != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Q
	aE = E + 8
	goto cv
cw:
	m.StepsLeft = b - 1
	hz = Fn7102(m, aE)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		bw = ak
		bx = Q
		by = aE
		bz = bq
		bA = 0
		goto g
	}
	aF = hz
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = hC
	goto cz
cA:
	m.StepsLeft = b - 1
	hE = Fn2276(m, 0, aF, aG, ak, Q)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hF = m.G1
	if hF == cO {
		bw = ak
		bx = Q
		by = aF
		bz = aG
		bA = cO
		goto g
	}
	bs = hE
	goto cB
cC:
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	hI = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = hH
	bu = hI
	bv = E + 12
	goto cD
cE:
	cP = 1
	m.StepsLeft = b - 1
	hK = Fn6986(m, bt, bu, cP, bv)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == cP {
		bw = bt
		bx = bu
		by = bv
		bz = aG
		bA = 2
		goto g
	}
	goto q
cF:
	m.G0 = E + 16
	goto r
cm:
	aH = 0
	hY = m.G1
	if hY == 2 {
		goto cG
	}
	aJ = aH
	bB = aH
	bC = B
	cQ = aH
cH:
	h7 = m.G1
	if h7 == 2 {
		goto cI
	}
	cR = aH
cJ:
	ie = m.G1
	if ie == 0 {
		goto cK
	}
	bD = bC
	bE = cQ
cL:
	ii = m.G1
	cS = 0
	if base.B2i32(ii == cS)|base.B2i32(cR == cS) != 0 {
		goto cM
	}
	cT = aJ
cN:
	il = m.G1
	if il == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iv = m.G1
	if iv == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 13
		goto a
	}
	bF = cU
	goto cn
cG:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = h3
	bB = h4
	bC = h5
	cQ = h6
	goto cH
cP:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	cU = 0
	goto s
cI:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cR = id
	goto cJ
cK:
	ig = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	ih = Fn1839(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = ih
	bE = ig
	goto cL
cM:
	m.StepsLeft = b - 1
	ij = Fn5826(m, bE, aJ, bB, bD)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cP
	}
	cT = ij
	goto cN
cO:
	cU = cT
	goto s
aH:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	i2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = i2
	aL = base.B2i32(iy&14336 == 2048)
	R = t + 16
	S = am + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	iA = Fn6573(m, A, v, B, c, S, R, aL)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = c
		g = aL
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 14
		goto a
	}
	T = iA
	goto aK
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aM = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5852(m, aM, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = aM
		g = T
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 15
		goto a
	}
	goto aO
aP:
	cV = base.B2i32(T == 0)
	if T == 0 {
		c0 = cV
		c1 = T
		c2 = R
		c3 = u
		c4 = A
		c5 = S
		c6 = B
		c7 = v
		goto aY
	}
	cW = cV
	goto aQ
aS:
	m.G0 = t + 32
	m.StepsLeft = b
	return bG
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2269(m, aU, 16846389, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = aU
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = aT
		o = 16
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	iO = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = iP
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2269(m, bI, 16957497, t)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = bI
		g = c1
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = c7
		o = 17
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, eX, eY, eZ, e0, e1, w, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var as, cq, cr, cs, ct, cu, cv, cw, cx, fb, fc, fd, fe, ff, fg, fh int32
	var e, fi, fj, cy, bD, z, fk, cz, u, G, Z, at, cA, f, d, c int32
	var fl, au, fm, cB, fn, fo, bE, fp, g, fq, cC, cD, cE, fr, cF, fs int32
	var A, r, ft, fu, cG, fv, H, fw, av, fx, cH, fy, aw, cI, ax, bF int32
	var fz, ay, fA, fB, fC, fD, fE, az, fF, fG, fH, fI, B, N, aa, cJ int32
	var fJ, fK, fL, fM, fN, fO, fP, bG, fQ, O, fR, fS, cK, cL, cM, aA int32
	var aB, fT, bH, cN, fU, cO, fV, fW, fX, cP, fY, cQ, aC, aD, fZ, f0 int32
	var bI, f1, cR, f2, f3, cS, cT, cU, cV, f4, f5, f6, f7, f8, f9, aE int32
	var ga, gb, gc, cW, gd, v, ge, gf, aF, gg, aG, gh, gi, gj, gk, gl int32
	var aH, gm, gn, gp, gq, C, P, ab, cX, gr, gs, gt, gu, gv, gw, gx int32
	var bJ, gy, Q, gz, gA, cY, cZ, c0, aI, aJ, gB, bK, c1, gC, c2, gD int32
	var gE, gF, c3, gG, c4, aK, aL, gH, gI, bL, gJ, c5, gK, gL, c6, c7 int32
	var c8, c9, gM, gN, gO, gP, gQ, gR, aM, gS, gT, gU, da, gV, D, gW int32
	var gX, gY, R, gZ, g0, aN, g1, ac, g2, g3, g4, g5, g6, ad, g7, g8 int32
	var g9, ha, E, ae, db, dc, hb, hc, hd, he, hf, hg, hh, bM, hi, hj int32
	var bN, dd, bO, S, bP, hk, hl, de, df, dg, aO, aP, hm, bQ, dh, hn int32
	var di, ho, hp, hq, dj, hr, dk, dl, aQ, aR, hs, dm, ht, hu, dn, do int32
	var dp, hv, hw, hx, hy, hz, hA, af, hB, hC, hD, dq, hE, aS, hF, hG int32
	var hH, dr, aT, I, T, hI, ds, aU, hJ, dt, hK, hL, hM, hN, hO, du int32
	var hP, hQ, aV, dv, hR, hS, hT, hU, hV, hW, hX, dw, hY, hZ, aW, aX int32
	var h0, dx, h1, h2, dy, h3, h4, h5, h6, h7, h8, h9, dz, ia, ib, ic int32
	var dA, id, bR, ie, aY, ig, bS, ih, ii, ij, ik, il, bT, im, in, io int32
	var ag, dB, dC, ip, iq, ir, is, it, iu, iv, dD, iw, dE, ix, aZ, a0 int32
	var iy, dF, bU, iz, iA, J, iB, bV, dG, iC, dH, dI, iD, iE, iF, iG int32
	var iH, iI, bW, iJ, iK, iL, dJ, iM, a1, iN, dK, iO, iP, iQ, iR, iS int32
	var dL, iT, iU, a2, dM, iV, iW, iX, iY, iZ, i0, i1, dN, i2, i3, a3 int32
	var a4, i4, dO, i5, i6, dP, i7, i8, i9, ja, jb, jc, jd, dQ, je, jf int32
	var jg, dR, jh, bX, ji, a5, bY, bZ, jj, dS, jk, dT, dU, a6, ah, F int32
	var s, jl, jm, ai, dV, jn, U, jo, jp, jq, jr, js, aj, jt, ju, jv int32
	var jw, jx, dW, dX, dY, b0, a7, jy, jz, jA, jB, jC, jD, jE, a8, jF int32
	var jG, dZ, jH, jI, ak, a9, ba, jJ, d0, jK, d1, jL, jM, b1, jN, bb int32
	var jO, d2, bc, jP, jQ, d3, jR, al, jS, d4, d5, b2, b3, jT, jU, jV int32
	var d6, jW, d7, jX, b4, b5, b6, b7, jY, jZ, j0, j1, j2, j3, am, j4 int32
	var j5, j6, d8, j7, b8, j8, d9, j9, ea, bd, V, ka, eb, be, kb, ec int32
	var kc, kd, ke, kf, kg, ed, kh, ki, bf, ee, kj, kk, kl, km, kn, ko int32
	var kp, ef, kq, kr, bg, bh, ks, eg, kt, ku, eh, kv, kw, kx, ky, kz int32
	var kA, kB, ei, kC, kD, kE, ej, kF, b9, kG, bi, kH, ca, kI, kJ, kK int32
	var kL, kM, cb, kN, kO, kP, an, ek, el, kQ, kR, kS, kT, kU, kV, kW int32
	var em, kX, en, kY, bj, bk, kZ, eo, cc, k0, k1, K, k2, cd, ep, k3 int32
	var eq, er, k4, k5, k6, k7, k8, k9, ce, la, lb, lc, es, ld, bl, le int32
	var et, lf, lg, lh, li, lj, eu, lk, ll, bm, ev, lm, ln, lo, lp, lq int32
	var lr, ls, ew, lt, lu, bn, bo, lv, ex, lw, lx, ey, ly, lz, lA, lB int32
	var lC, lD, lE, ez, lF, lG, lH, eA, lI, cf, lJ, t, bp, bq, ao, lK int32
	var lL, cg, lM, eB, ch, eC, br, ci, lN, cj, lO, lP, lQ, lR, lS, eD int32
	var lT, lU, eE, eF, lV, lW, lX, lY, lZ, l4, l5, eG, l6, l7, eH, l8 int32
	var bs, bt, l9, ma, eI, bu, mb, eJ, mc, md, eK, ck, me, mf, mg, mh int32
	var mi, mj, mk, eL, ml, mm, mn, eM, mo, x, mp, mq, eN, mr, eO, W int32
	var bv, ms, cl, mt, mu, bw, ap, aq, mv, mw, mx, eP, my, mz, eQ, bx int32
	var X, by, eR, mA, eS, cm, cn, co, bz, mB, cp, eT, eU, bA, mC, eV int32
	var Y, mD, h, i, j, k, l, n, o, p, q, mE, mF, mG, mH, mI int32
	var mJ, y, mK, mL, mM int32
	var mN, mO, mP, ar, mQ, bB, mR, bC, eW int64
	L = 0
	eX = m.G1
	if eX == 2 {
		goto C
	}
	as = l0
	cq = l1
	cr = l2
	cs = l3
	ct = L
	cu = L
	cv = L
	cw = L
	cx = L
D:
	fb = m.G1
	if fb == 2 {
		goto E
	}
	e = L
F:
	fi = m.G1
	if fi == 0 {
		goto G
	}
	bD = ct
	z = cv
H:
	fk = m.G1
	if bD != 0 {
		goto I
	}
	cz = 1
J:
	if cz == 0 {
		bA = as
		goto c
	}
	u = as
	G = cq
	Z = cr
	at = cs
	cA = bD
	f = cu
	d = cw
	c = cx
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl != 0 {
		goto L
	}
	au = z + 12
M:
	fm = m.G1
	cB = 0
	if base.B2i32(fm == cB)|base.B2i32(e == cB) != 0 {
		goto N
	}
	bE = au
O:
	fp = m.G1
	if fp != 0 {
		goto P
	}
	g = base.B2i32(bE == 0)
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	A = Z
	r = at
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	H = u
U:
	fw = m.G1
	if fw != 0 {
		goto V
	}
	av = base.B2i32(H == 0)
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	ax = H
	bF = av
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	v = ax
aa:
	ge = m.G1
	if ge == 0 {
		goto ab
	}
	aF = bF
ac:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	D = aF
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	R = A
ag:
	gZ = m.G1
	if gZ == 0 {
		goto ah
	}
	aN = D
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	aS = aN
ak:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	aT = v
	I = aS
	T = R
am:
	hI = m.G1
	if hI == 0 {
		goto an
	}
	aU = aT
ao:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	bR = aU
aq:
	ie = m.G1
	if ie == 0 {
		Y = bR
		goto b
	}
	aY = bR
ar:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	a1 = aY
at:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bX = a1
av:
	ji = m.G1
	if ji == 0 {
		Y = bX
		goto b
	}
	a5 = bX
	bY = I
	bZ = T
j:
	jj = m.G1
	if jj == 0 {
		goto aw
	}
	dT = a5
	dU = r
ax:
	a6 = dT
	ah = bY
	F = bZ
	s = dU
d:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto ay
	}
	ai = base.B2i32(s != 2)
az:
	if ai != 0 {
		goto aA
	}
	dV = 1
aB:
	if dV != 0 {
		goto aC
	}
	d9 = ai
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bd = d9
	V = ah
aF:
	ka = m.G1
	if ka == 0 {
		goto aG
	}
	be = bd
aH:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	b9 = be
aJ:
	kG = m.G1
	if kG == 0 {
		Y = b9
		goto b
	}
	bi = b9
aK:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	bl = bi
aM:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cf = bl
aO:
	lJ = m.G1
	if lJ == 0 {
		Y = cf
		goto b
	}
	t = cf
	bp = V
	bq = F
	ao = s
aP:
	lK = m.G1
	if lK == 0 {
		goto aQ
	}
	cg = g
aR:
	lM = m.G1
	if lM == 0 {
		goto aS
	}
	br = cg
	ci = f
aT:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
	x = ci
aV:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	W = d
	bv = c
aX:
	ms = m.G1
	if ms == 0 {
		goto aY
	}
	bw = br
	ap = x
	aq = bv
aZ:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	eP = bw
a1:
	my = m.G1
	if my == 0 {
		goto a2
	}
	eQ = W
a3:
	bx = ap
	X = eQ
	by = aq
e:
	if X != 0 {
		goto a4
	}
	eR = t + 16
a5:
	mA = m.G1
	if mA != 0 {
		goto a6
	}
	eS = eR
a7:
	cm = bx
	cn = X
	co = by
	bz = eS
k:
	mB = m.G1
	if mB == 0 {
		goto a8
	}
	eU = bz
a9:
	bA = eU
c:
	mC = m.G1
	if mC != 0 {
		goto ba
	}
	eV = 2
bb:
	Y = eV
b:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 36
	e1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = e2
	cq = fa
	cr = e3
	cs = e4
	ct = e5
	cu = e6
	cv = e7
	cw = e8
	cx = e9
	goto D
a:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = q
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 36
	m.StepsLeft = b
	return 0
E:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	e = fh
	goto F
G:
	fj = m.G0
	cy = fj - 32
	m.G0 = cy
	bD = base.B2i32(as&-3 == 0)
	z = cy
	goto H
I:
	cz = fk
	goto J
L:
	au = cA
	goto M
N:
	m.StepsLeft = b - 1
	fn = Fn6822(m, u, G, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = u
		i = G
		j = Z
		k = at
		l = au
		n = f
		o = d
		p = c
		q = 0
		goto a
	}
	bE = fn
	goto O
P:
	g = bE
	goto Q
R:
	if g != 0 {
		t = u
		bp = G
		bq = Z
		ao = at
		goto aP
	}
	cC = 0
	cD = base.B2i32(Z == cC)
	if cD == cC {
		goto bd
	}
	cF = cD
be:
	fs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	A = cF
	r = fs
	goto S
bd:
	cE = *(*int32)(unsafe.Add(a, _consts[41]))
	fr = base.B2i32(cE == u)
	if cE == u {
		bA = u
		goto c
	}
	cF = fr
	goto be
T:
	m.StepsLeft = b - 1
	fu = Fn6796(m, u, G)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fv = m.G1
	if fv == cG {
		h = u
		i = G
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = cG
		goto a
	}
	H = fu
	goto U
V:
	av = G
	goto W
X:
	if av != 0 {
		a6 = H
		ah = av
		F = A
		s = r
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	fy = base.B2i32(cH != 10)
	if cH != 10 {
		a6 = H
		ah = fy
		F = A
		s = r
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cI = base.B2i32(aw == 0)
	if aw == 0 {
		a6 = aw
		ah = cI
		F = A
		s = r
		goto d
	}
	ax = aw
	bF = cI
	goto Y
Z:
	ay = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	B = ax
	N = 18009384
	aa = ay
	cJ = ay
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	bG = ay
bi:
	fQ = m.G1
	if fQ != 0 {
		goto bj
	}
	O = base.B2i32(B == 0)
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
	cM = ay
	aA = aa
	aB = O
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
bo:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(bG == cO) != 0 {
		goto bp
	}
bq:
	fW = m.G1
	if fW == 0 {
		goto br
	}
bs:
	fX = m.G1
	if fX == 0 {
		goto bt
	}
	aC = aA
	aD = aB
f:
	fZ = m.G1
	if fZ == 0 {
		goto bu
	}
	bI = N
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bG == 1) != 0 {
		goto bw
	}
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gd = m.G1
	if gd == 1 {
		h = ax
		i = bF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 2
		goto a
	}
	v = cW
	goto aa
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(az)))
	fG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	B = fF
	N = fG
	aa = fI
	cJ = fH
	goto bg
m:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cW = 0
	goto l
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bG = fP
	goto bi
bj:
	O = cJ
	goto bk
bl:
	if O != 0 {
		aC = aa
		aD = O
		goto f
	}
	if B&3 != 0 {
		aC = aa
		aD = O
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(B)))
	if fS&31 != 12 {
		aC = aa
		aD = O
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cL = cK & -2
	cM = cL
	aA = cK
	aB = cL
	goto bm
bn:
	bH = cM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bH {
		goto bs
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if cN != 0 {
		bH = cN
		goto bz
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2295(m, aB, N)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cS = N
		cT = aA
		cU = aB
		cV = 0
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cP = B + 20
	if aA&1 != 0 {
		goto bA
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fY
bB:
	cW = cQ
	goto l
bA:
	cQ = cP
	goto bB
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2296(m, B, bI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	f2 = m.G1
	if f2 == cR {
		cS = bI
		cT = aC
		cU = aD
		cV = cR
		goto m
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aF = gf
	goto ac
ad:
	aG = 0
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	C = aF
	P = 18009448
	ab = aG
	cX = aG
bD:
	gr = m.G1
	if gr == 2 {
		goto bE
	}
	bJ = aG
bF:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	Q = base.B2i32(C == 0)
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	c0 = aG
	aI = ab
	aJ = Q
bJ:
	gB = m.G1
	if gB == 0 {
		goto bK
	}
bL:
	gC = m.G1
	c2 = 0
	if base.B2i32(gC == c2)|base.B2i32(bJ == c2) != 0 {
		goto bM
	}
bN:
	gE = m.G1
	if gE == 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
	aK = aI
	aL = aJ
g:
	gH = m.G1
	if gH == 0 {
		goto bR
	}
	bL = P
bS:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bJ == 1) != 0 {
		goto bT
	}
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		h = v
		i = aF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 3
		goto a
	}
	D = da
	goto ae
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aH)))
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	C = gm
	P = gn
	ab = gq
	cX = gp
	goto bD
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = c9
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = C
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = c7
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	da = 0
	goto n
bE:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bJ = gx
	goto bF
bG:
	Q = cX
	goto bH
bI:
	if Q != 0 {
		aK = ab
		aL = Q
		goto g
	}
	if C&3 != 0 {
		aK = ab
		aL = Q
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if gA&31 != 12 {
		aK = ab
		aL = Q
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C+16)))
	cZ = cY & -2
	c0 = cZ
	aI = cY
	aJ = cZ
	goto bJ
bK:
	bK = c0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == bK {
		goto bP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bK+52)))
	if c1 != 0 {
		bK = c1
		goto bW
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2295(m, aJ, P)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		c6 = P
		c7 = aI
		c8 = aJ
		c9 = 0
		goto o
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	c3 = C + 20
	if aI&1 != 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = gG
bY:
	da = c4
	goto n
bX:
	c4 = c3
	goto bY
bR:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	bL = gI
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2296(m, C, bL)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gK = m.G1
	if gK == c5 {
		c6 = bL
		c7 = aK
		c8 = aL
		c9 = c5
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if D == 0 {
		goto p
	}
	mN = *(*int64)(unsafe.Add(a, uint32(D+8)))
	gX = *(*int32)(unsafe.Add(a, _consts[49]))
	mO = *(*int64)(unsafe.Add(a, uint32(gX+192)))
	if mN == mO {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(D+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 2
p:
	gY = *(*int32)(unsafe.Add(a, uint32(v+28)))
	R = base.B2i32(gY == 10)
	goto ag
ah:
	if R != 0 {
		a5 = v
		bY = D
		bZ = R
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aN = g0
	goto ai
aj:
	ac = 0
	g2 = m.G1
	if g2 == 2 {
		goto bZ
	}
	E = aN
	ae = ac
	db = ac
	dc = ac
	ar = 0
b0:
	hb = m.G1
	if hb == 2 {
		goto b1
	}
	bM = ac
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	bO = ac
	S = db
	bP = dc
b4:
	hk = m.G1
	if hk == 0 {
		goto b5
	}
	dg = bO
	aO = ae
	aP = S
	bB = ar
b6:
	hm = m.G1
	if hm == 0 {
		goto b7
	}
b8:
	hn = m.G1
	di = 0
	if base.B2i32(hn == di)|base.B2i32(bM == di) != 0 {
		goto b9
	}
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	aQ = aO
	aR = aP
	bC = bB
h:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bM == 1) != 0 {
		goto ce
	}
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		h = v
		i = aN
		j = R
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 4
		goto a
	}
	aS = dq
	goto ak
bZ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 24
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mP = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	E = g7
	ae = ha
	db = g8
	dc = g9
	ar = mP
	goto b0
r:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dp
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dn
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dq = 0
	goto q
b1:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bM = hh
	goto b2
b3:
	hj = m.G0
	bN = hj - 16
	m.G0 = bN
	dd = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dd
	bO = dd
	S = base.B2i32(E == 0)
	bP = bN
	goto b4
b5:
	if S != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	if E&3 != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if hl&31 != 12 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(bO+32)))
	de = *(*int32)(unsafe.Add(a, uint32(E+16)))
	df = de & -2
	dg = df
	aO = de
	aP = df
	bB = mQ
	goto b6
b7:
	bQ = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == 18005248 {
		goto cc
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bQ+52)))
	if dh != 0 {
		bQ = dh
		goto ch
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2295(m, aP, 18005248)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dn = aO
		do = aP
		eW = bB
		dp = 0
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dj = E + 20
	if aO&1 != 0 {
		goto ci
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = hr
cj:
	mR = *(*int64)(unsafe.Add(a, uint32(dk)))
	m.G0 = bP + 16
	if bB == mR {
		goto ck
	}
	dl = 0
cl:
	dq = dl
	goto q
ci:
	dk = dj
	goto cj
ck:
	dl = 6
	goto cl
ce:
	m.StepsLeft = b - 1
	Fn2296(m, E, 16781987)
	a = m.M
	b = m.StepsLeft
	dm = 1
	ht = m.G1
	if ht == dm {
		dn = aQ
		do = aR
		eW = bC
		dp = dm
		goto r
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hG = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		a5 = v
		bY = hG
		bZ = R
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(v+36)))
	dr = *(*int32)(unsafe.Add(a, uint32(v+40)))
	aT = dr
	I = hH
	T = base.B2i32(dr+1073741824 < 0)
	goto am
an:
	if T != 0 {
		aY = aT
		goto ar
	}
	ds = 1
	aU = aT<<(uint(ds)%32) | ds
	goto ao
ap:
	dt = 0
	hK = m.G1
	if hK == 2 {
		goto cm
	}
	aV = aU
	dv = dt
cn:
	hR = m.G1
	if hR == 2 {
		goto co
	}
	dw = dt
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
	aX = dv
cr:
	h0 = m.G1
	dx = 0
	if base.B2i32(h0 == dx)|base.B2i32(dw == dx) != 0 {
		goto cs
	}
	dy = aV
ct:
	h3 = m.G1
	if h3 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		h = aU
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 5
		goto a
	}
	bR = dA
	goto aq
cm:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aV = hP
	dv = hQ
	goto cn
cv:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aV
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aX
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dA = 0
	goto s
co:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dw = hX
	goto cp
cq:
	hZ = m.G0
	aW = hZ - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	aX = aW
	goto cr
cs:
	m.StepsLeft = b - 1
	h1 = Fn1341(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cv
	}
	dy = h1
	goto ct
cu:
	m.G0 = aX + 16
	dA = dy
	goto s
as:
	bS = 0
	ih = m.G1
	if ih == 2 {
		goto cw
	}
	ag = aY
	dB = bS
	dC = bS
cx:
	ip = m.G1
	if ip == 2 {
		goto cy
	}
	dD = bS
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	aZ = dB
	a0 = dC
cB:
	iy = m.G1
	dF = 0
	if base.B2i32(iy == dF)|base.B2i32(dD == dF) != 0 {
		goto cC
	}
	J = aZ
cD:
	iB = m.G1
	if iB == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		h = aY
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 6
		goto a
	}
	a1 = dJ
	goto at
cw:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ag = im
	dB = in
	dC = io
	goto cx
cF:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	dJ = 0
	goto t
cy:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dD = iv
	goto cz
cA:
	dE = ag >> 31
	ix = *(*int32)(unsafe.Add(a, _consts[31]))
	aZ = ix
	a0 = dE ^ ag - dE
	goto cB
cC:
	bU = 1
	m.StepsLeft = b - 1
	iz = Fn1529(m, aZ, bU, bU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == bU {
		goto cF
	}
	J = iz
	goto cD
cE:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV&16384 != 0 {
		goto cG
	}
	iC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = a0
	dH = bV
	dI = 1
cH:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = dI
	if ag < 0 {
		goto cI
	}
cJ:
	dJ = J
	goto t
cG:
	dG = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	dH = dG
	dI = a0
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(J))) = dH & -8193
	goto cJ
au:
	dK = 0
	iO = m.G1
	if iO == 2 {
		goto cK
	}
	a2 = a1
	dM = dK
cL:
	iV = m.G1
	if iV == 2 {
		goto cM
	}
	dN = dK
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	a4 = dM
cP:
	i4 = m.G1
	dO = 0
	if base.B2i32(i4 == dO)|base.B2i32(dN == dO) != 0 {
		goto cQ
	}
	dP = a2
cR:
	i7 = m.G1
	if i7 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jh = m.G1
	if jh == 1 {
		h = a1
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 7
		goto a
	}
	bX = dR
	goto av
cK:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(dL)))
	iU = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	a2 = iT
	dM = iU
	goto cL
cT:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a2
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	dR = 0
	goto u
cM:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	dN = i1
	goto cN
cO:
	i3 = m.G0
	a3 = i3 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = I
	a4 = a3
	goto cP
cQ:
	m.StepsLeft = b - 1
	i5 = Fn1341(m, 2, a4)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cT
	}
	dP = i5
	goto cR
cS:
	m.G0 = a4 + 16
	dR = dP
	goto u
aw:
	dS = a5 + 20
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	dU = jk
	goto ax
ay:
	ai = a6
	goto az
aA:
	dV = jl
	goto aB
aC:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(e == 8) != 0 {
		goto cU
	}
	b8 = ai
cV:
	j8 = m.G1
	if j8 == 0 {
		Y = b8
		goto b
	}
	d9 = b8
	goto aD
cU:
	U = 0
	jo = m.G1
	if jo == 2 {
		goto cW
	}
	dW = U
	dX = U
	dY = U
	b0 = U
	a7 = U
cX:
	jy = m.G1
	if jy == 2 {
		goto cY
	}
	a8 = U
cZ:
	jF = m.G1
	if jF == 0 {
		goto c0
	}
	ak = dW
	a9 = dX
	ba = dY
c1:
	jJ = m.G1
	if a9 != 0 {
		goto c2
	}
	d0 = 1
c3:
	if d0 != 0 {
		goto c4
	}
	bb = ak
c5:
	jO = m.G1
	if jO == 0 {
		goto c6
	}
	bc = a9
c7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(a8 == 1) != 0 {
		goto c8
	}
	al = bb
c9:
	jS = m.G1
	if jS == 0 {
		goto da
	}
	b2 = bc
	b3 = a7
db:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a8 == 2) != 0 {
		goto dc
	}
	d6 = b0
dd:
	jW = m.G1
	if jW == 0 {
		goto de
	}
df:
	d7 = al
dg:
	jX = m.G1
	if jX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		h = ai
		i = ah
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 8
		goto a
	}
	b8 = d8
	goto cV
cW:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aj)))
	ju = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dW = jt
	dX = ju
	dY = jv
	b0 = jx
	a7 = jw
	goto cX
i:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b7
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	d8 = 0
	goto v
cY:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	a8 = jE
	goto cZ
c0:
	jG = m.G0
	dZ = jG - 16
	m.G0 = dZ
	jH = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	jI = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = jH
	a9 = base.B2i32(jI == 0)
	ba = dZ
	goto c1
c2:
	d0 = jJ
	goto c3
c4:
	jK = m.G1
	d1 = 0
	if base.B2i32(jK == d1)|base.B2i32(a8 == d1) != 0 {
		goto di
	}
	b1 = ak
dj:
	jN = m.G1
	if jN == 0 {
		d7 = b1
		goto dg
	}
	bb = b1
	goto c5
di:
	m.StepsLeft = b - 1
	jL = Fn2739(m, ak, 8199, 24)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		b4 = ak
		b5 = a9
		b6 = a7
		b7 = 0
		goto i
	}
	b1 = jL
	goto dj
c6:
	d2 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d2
	bc = d2
	goto c7
c8:
	m.StepsLeft = b - 1
	jQ = Fn2738(m, bc, bb, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	jR = m.G1
	if jR == d3 {
		b4 = bb
		b5 = bc
		b6 = a7
		b7 = d3
		goto i
	}
	al = jQ
	goto c9
da:
	d4 = al + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = al + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	b2 = d4
	b3 = d5
	goto db
dc:
	m.StepsLeft = b - 1
	jU = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		b4 = al
		b5 = b2
		b6 = b3
		b7 = 2
		goto i
	}
	d6 = jU
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6
	goto df
dh:
	m.G0 = ba + 16
	d8 = d7
	goto v
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bd = ea
	V = base.B2i32(ea+1073741824 < 0)
	goto aF
aG:
	if V != 0 {
		bi = bd
		goto aK
	}
	eb = 1
	be = bd<<(uint(eb)%32) | eb
	goto aH
aI:
	ec = 0
	kc = m.G1
	if kc == 2 {
		goto dk
	}
	bf = be
	ee = ec
dl:
	kj = m.G1
	if kj == 2 {
		goto dm
	}
	ef = ec
dn:
	kq = m.G1
	if kq == 0 {
		goto do
	}
	bh = ee
dp:
	ks = m.G1
	eg = 0
	if base.B2i32(ks == eg)|base.B2i32(ef == eg) != 0 {
		goto dq
	}
	eh = bf
dr:
	kv = m.G1
	if kv == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kF = m.G1
	if kF == 1 {
		h = be
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 9
		goto a
	}
	b9 = ej
	goto aJ
dk:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ed)))
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	bf = kh
	ee = ki
	goto dl
dt:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bh
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	ej = 0
	goto w
dm:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	ef = kp
	goto dn
do:
	kr = m.G0
	bg = kr - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = s
	bh = bg
	goto dp
dq:
	m.StepsLeft = b - 1
	kt = Fn1341(m, 2, bh)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dt
	}
	eh = kt
	goto dr
ds:
	m.G0 = bh + 16
	ej = eh
	goto w
aL:
	ca = 0
	kI = m.G1
	if kI == 2 {
		goto du
	}
	an = bi
	ek = ca
	el = ca
dv:
	kQ = m.G1
	if kQ == 2 {
		goto dw
	}
	em = ca
dx:
	kX = m.G1
	if kX == 0 {
		goto dy
	}
	bj = ek
	bk = el
dz:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(em == eo) != 0 {
		goto dA
	}
	K = bj
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ld = m.G1
	if ld == 1 {
		h = bi
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 10
		goto a
	}
	bl = es
	goto aM
du:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)))
	kO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	an = kN
	ek = kO
	el = kP
	goto dv
dD:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = bk
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 12
	es = 0
	goto x
dw:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	em = kW
	goto dx
dy:
	en = an >> 31
	kY = *(*int32)(unsafe.Add(a, _consts[31]))
	bj = kY
	bk = en ^ an - en
	goto dz
dA:
	cc = 1
	m.StepsLeft = b - 1
	k0 = Fn1529(m, bj, cc, cc)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == cc {
		goto dD
	}
	K = k0
	goto dB
dC:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if cd&16384 != 0 {
		goto dE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bk
	eq = cd
	er = 1
dF:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = er
	if an < 0 {
		goto dG
	}
dH:
	es = K
	goto x
dE:
	ep = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ep
	eq = ep
	er = bk
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(K))) = eq & -8193
	goto dH
aN:
	et = 0
	lf = m.G1
	if lf == 2 {
		goto dI
	}
	bm = bl
	ev = et
dJ:
	lm = m.G1
	if lm == 2 {
		goto dK
	}
	ew = et
dL:
	lt = m.G1
	if lt == 0 {
		goto dM
	}
	bo = ev
dN:
	lv = m.G1
	ex = 0
	if base.B2i32(lv == ex)|base.B2i32(ew == ex) != 0 {
		goto dO
	}
	ey = bm
dP:
	ly = m.G1
	if ly == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lI = m.G1
	if lI == 1 {
		h = bl
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 11
		goto a
	}
	cf = eA
	goto aO
dI:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ll = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bm = lk
	ev = ll
	goto dJ
dR:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bm
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = bo
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 8
	eA = 0
	goto y
dK:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ew = ls
	goto dL
dM:
	lu = m.G0
	bn = lu - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = bn
	goto dN
dO:
	m.StepsLeft = b - 1
	lw = Fn1341(m, 2, bo)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dR
	}
	ey = lw
	goto dP
dQ:
	m.G0 = bo + 16
	eA = ey
	goto y
aQ:
	if ao == 0 {
		bA = t
		goto c
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cg = base.B2i32(lL&1 == 0)
	goto aR
aS:
	if cg == 0 {
		goto dS
	}
	eC = f
dT:
	cm = eC
	cn = d
	co = c
	bz = t + 16
	goto k
dU:
	br = eB
	ci = ch
	goto aT
dS:
	eB = t + 96
	ch = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ch != 0 {
		goto dU
	}
	eC = ch
	goto dT
aU:
	cj = 0
	lO = m.G1
	if lO == 2 {
		goto dV
	}
	eE = cj
	eF = cj
dW:
	lV = m.G1
	if lV == 2 {
		goto dX
	}
	eG = cj
dY:
	l6 = m.G1
	if l6 == 0 {
		goto dZ
	}
	bs = eE
	bt = eF
d0:
	l9 = m.G1
	if l9 == 0 {
		goto d1
	}
	bu = bs
d2:
	mb = m.G1
	eJ = 0
	if base.B2i32(mb == eJ)|base.B2i32(eG == eJ) != 0 {
		goto d3
	}
	eK = bu
d4:
	ck = eK
z:
	me = m.G1
	if me == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mo = m.G1
	if mo == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = br
		n = ci
		o = d
		p = c
		q = 12
		goto a
	}
	x = eM
	goto aV
dV:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 8
	lS = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(eD)))
	lU = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = lT
	eF = lU
	goto dW
d6:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bu
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = bt
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	eM = 0
	goto A
dX:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eG = l5
	goto dY
dZ:
	l7 = m.G0
	eH = l7 - 16
	m.G0 = eH
	l8 = *(*int32)(unsafe.Add(a, _consts[57]))
	bs = l8
	bt = eH
	goto d0
d1:
	if bs == 0 {
		goto d7
	}
	ma = *(*int32)(unsafe.Add(a, _consts[58]))
	if ma == 0 {
		ck = bs
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eI
	bu = eI
	goto d2
d7:
	ck = 18634480
	goto z
d3:
	m.StepsLeft = b - 1
	mc = Fn7137(m, bu)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto d6
	}
	eK = mc
	goto d4
d5:
	m.G0 = bt + 16
	eM = ck
	goto A
aW:
	if x == 0 {
		goto B
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if mq != 0 {
		goto B
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if eN == 0 {
		cm = x
		cn = eN
		co = c
		bz = t + 16
		goto k
	}
B:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eO = 0
	W = eO
	bv = base.B2i32(mr&1 == eO)
	goto aX
aY:
	if bv != 0 {
		bx = x
		X = W
		by = bv
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	mt = base.B2i32(cl == 0)
	if cl == 0 {
		bx = x
		X = W
		by = mt
		goto e
	}
	mu = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = cl
	ap = mu
	aq = z + 28
	goto aZ
a0:
	m.StepsLeft = b - 1
	mw = Fn5738(m, bw, ap, aq)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = bw
		n = ap
		o = W
		p = aq
		q = 13
		goto a
	}
	eP = mw
	goto a1
a2:
	if eP == 0 {
		bx = ap
		X = W
		by = aq
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eQ = mz
	goto a3
a4:
	eR = X
	goto a5
a6:
	eS = t
	goto a7
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eT = cp & -3
	if eT != 0 {
		u = cp
		G = bp
		Z = bq
		at = ao
		cA = eT
		f = cm
		d = cn
		c = co
		goto K
	}
	eU = cp
	goto a9
ba:
	eV = bA
	goto bb
bc:
	m.G0 = z + 32
	m.StepsLeft = b
	return Y
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a3 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[47]))
	if cn != 0 {
		goto n
	}
	co = m.G0
	am = 16
	an = co - am
	m.G0 = an
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[57]))
	I = cO
	J = bb
	goto ah
ai:
	if I == 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[58]))
	if cQ == 0 {
		aq = I
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	K = bc
	goto aj
ao:
	aq = 18634480
	goto o
ak:
	m.StepsLeft = b - 1
	cS = Fn7137(m, K)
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
	c8 = Fn1668(m, d, i)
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
	df = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn2743(m, c, h)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[57]))
	X = d1
	Y = bE
	goto aT
aU:
	if X == 0 {
		goto a0
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[58]))
	if d3 == 0 {
		aI = X
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bF
	Z = bF
	goto aV
a0:
	aI = 18634480
	goto u
aW:
	m.StepsLeft = b - 1
	d5 = Fn7137(m, Z)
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
	el = Fn1668(m, r, k)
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
	Fn6747(m, aM, l)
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
	eS = Fn6226(m, C)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eT = Fn6225(m, C)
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
	Fn2743(m, ad, aV)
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
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dx = *(*int32)(unsafe.Add(a, _consts[60]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[61]))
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
	dF = Fn6892(m, Y, 3425, bW)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	dY = Fn2724(m, a4)
	a = m.M
	b = m.StepsLeft
	ca = dY
a1:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	dX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	eo = Fn3033(m, a6, aw, a8)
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
	eT = Fn1339(m, cp, aA)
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
	e8 = Fn1353(m, r, c)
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
	fb = Fn1353(m, r, h)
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
	Fn6705(m, J)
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
	aC = 3953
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
	fZ = Fn4687(m, aC, ae, aD, af)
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
	f2 = *(*int32)(unsafe.Add(a, _consts[63]))
	aF = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn2749(m, aF, 32, 17995232)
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
	Fn2743(m, K, D)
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
	cB = *(*int32)(unsafe.Add(a, _consts[47]))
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
	gw = Fn2724(m, bk)
	a = m.M
	b = m.StepsLeft
	cD = gw
b1:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	bj = *(*int32)(unsafe.Add(a, _consts[14]))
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
	gv = *(*int32)(unsafe.Add(a, _consts[48]))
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
	gC = Fn3049(m, h, c, x)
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
	if bm == 17995232 {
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
		cH = 18650180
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
	cG = 18651740
cc:
	cH = cG
b8:
	gL = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = gL
	goto k
ca:
	gK = *(*int32)(unsafe.Add(a, _consts[64]))
	aL = gK
	goto k
b9:
	gJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aL = gJ
	goto k
cb:
	cG = 18650108
	goto cc
ag:
	cI = 1
	m.StepsLeft = b - 1
	gN = Fn6910(m, aM, 3425, 0, cI)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cJ
	aO = cJ
	goto al
am:
	bn = 0
	m.StepsLeft = b - 1
	gS = Fn6917(m, aO, c, 3425, bn, bn, s, bn)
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
	br = 16884319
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
	hg = Fn7036(m, aP, aR, bu, bu)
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
	hl = Fn6220(m, aR)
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
	hk = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[66])))
	bv = ah
	bw = hk
	goto v
cn:
	m.StepsLeft = b - 1
	Fn2316(m, aP, br, bx, t)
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
	if by == 17995232 {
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
	bC = 16884319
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
	Fn2313(m, bB, bC, 16847333)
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
	Fn2316(m, bF, 16884319, 16883822, bE)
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
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bY, bZ, b0, b1, b2, c, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, aK, e, G, t, p, u, i int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, X, cl, cm, cn, co, cp int32
	var cq, cr, v, cs, aV, aW, k, j, ct, cu, cv, Y, aX, Z, cw, cx int32
	var cy, aY, aZ, a0, aa, a1, ab, a2, a3, a4, cz, a5, a6, a7, a8, H int32
	var w, g, ac, h, x, ad, ae, af, ag, ah, cA, a9, ai, cB, ba, bb int32
	var cC, cD, aj, cE, bc, cF, ak, al, cG, q, y, bd, cH, am, be, bf int32
	var z, bg, I, cI, bh, cJ, bi, bj, bk, bl, bm, l, r, J, K, n int32
	var cK, bn, cL, an, bo, bp, A, bq, cM, ao, br, cN, bs, ap, bt, cO int32
	var cP, cQ, cR, aq, bu, L, B, C, cS, o, s, D, cT, ar, as, bv int32
	var bw, cU, at, cV, bx, E, F, by, bz, au, cW, av, aw, ax, ay, az int32
	var aA, cX, bA, cY, cZ, c0, c1, c2, c3, c4, bB, c5, c6, c7, c8, c9 int32
	var da, db, bC, dc, dd, bD, bE, aB, de, bF, bG, df, dg, dh, di, dj int32
	var dk, dl, bH, dm, dn, do, dp, dq, bI, dr, ds, N, aC, aD, dt, bJ int32
	var du, dv, dw, dx, dy, bK, dz, dA, aE, bL, dB, dC, dD, dE, dF, dG int32
	var dH, bM, dI, dJ, O, dK, aF, aG, dL, bN, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, bO, dU, dV, dW, dX, dY, bP, bQ, bR, dZ, bS, d0, d1, d2 int32
	var d3, d4, bT, d5, d6, aH, bU, d7, d8, d9, ea, eb, ec, ed, bV, ee int32
	var ef, P, eg, aI, aJ, eh, bW, ei, ej, ek, el, em, en, eo, ep, bX int32
	var eq, er, es, et, eu, Q, R, S, T, U, V, W, ev, ew, ex, ey int32
	var ez, eA, d, eB, eC, eD int32
	f = 0
	bY = m.G1
	if bY == 2 {
		goto f
	}
	aK = l0
	e = l1
	G = l2
	t = l3
	p = l4
	u = l5
	i = l6
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	aS = f
	aT = f
	aU = f
	X = f
g:
	cl = m.G1
	if cl == 2 {
		goto h
	}
	v = f
i:
	cs = m.G1
	if cs == 0 {
		goto j
	}
	H = aK
	w = aL
	g = aM
	ac = aN
	h = aO
	x = aP
	ad = aQ
	ae = aR
	af = aS
	ag = aT
	ah = aU
k:
	cA = m.G1
	if cA == 0 {
		goto l
	}
	ai = H
m:
	cB = m.G1
	ba = 0
	if base.B2i32(cB == ba)|base.B2i32(v == ba) != 0 {
		goto n
	}
	aj = x
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	ak = ai
	al = aj
d:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	bi = ak
	bj = t
	bk = p
	bl = w
	bm = al
r:
	l = bi
	r = bj
	J = bk
	K = bl
	n = bm
b:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	aq = l
	bu = r
	L = J
	B = K
	C = X
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	ay = aq
	az = bu
	aA = L
v:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	N = ay
	aC = az
	aD = aA
z:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(v == 2) != 0 {
		goto A
	}
B:
	dY = m.G1
	if dY == 0 {
		goto C
	}
	bP = N
	bQ = aC
	bR = aD
D:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(v == 3) != 0 {
		goto E
	}
F:
	eu = m.G1
	if eu == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 72
	b2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = b3
	e = ck
	G = b4
	t = b5
	p = b6
	u = b7
	i = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	aP = cd
	aQ = ce
	aR = cf
	aS = cg
	aT = ch
	aU = ci
	X = cj
	goto g
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = W
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = V
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 72
	m.StepsLeft = b
	return 0
h:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	v = cr
	goto i
j:
	aV = 4
	aW = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	k = *(*int32)(unsafe.Add(a, uint32(aW-aV)))
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j&1 != 0 {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Y = cu
	aX = ct
	Z = cv
I:
	if k&1 != 0 {
		goto J
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aY = cx
	aZ = cw
	a0 = cy
K:
	aa = 0
	a1 = base.B2i32(Y&1 == aa)
	if a1 == aa {
		goto L
	}
	a6 = aa
	a7 = a1
	a8 = Z
M:
	H = base.B2i32(t == 0)
	w = j
	g = a6
	ac = k
	h = a0
	x = a7
	ad = a8
	ae = Y
	af = aX
	ag = aY
	ah = aZ
	goto k
H:
	Y = int32(uint32(j)>>4) & 8191
	aX = int32(uint32(j) >> 17)
	Z = int32(uint32(j)>>1) & 7
	goto I
J:
	aY = int32(uint32(k)>>4) & 8191
	aZ = 0
	a0 = int32(uint32(k)>>1) & 7
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aW-8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = 0
	a4 = base.B2i32(a2&8192 == a3)
	if a4 == a3 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	a5 = cz
O:
	a6 = ab
	a7 = a4
	a8 = a5 + Z - 1
	goto M
N:
	a5 = int32(uint32(a2)>>15) & 127
	goto O
l:
	if H != 0 {
		ak = H
		al = x
		goto d
	}
	a9 = base.B2i32(p == 0)
	if p == 0 {
		ak = a9
		al = x
		goto d
	}
	ai = a9
	goto m
n:
	bb = 1
	m.StepsLeft = b - 1
	cC = Fn6914(m, e, w, t, bb)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == bb {
		Q = ai
		R = t
		S = p
		T = w
		U = x
		V = X
		W = 0
		goto a
	}
	aj = cC
	goto o
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	l = bc
	r = cF
	J = p
	K = w
	n = aj
	goto b
q:
	q = *(*int32)(unsafe.Add(a, uint32(e+16)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y&2 == 0 {
		goto P
	}
	bf = y
	z = q
Q:
	bg = 0
	I = bf & 2147418113
	if I == 858980353 {
		l = q
		r = y
		J = I
		K = z
		n = bg
		goto b
	}
	cI = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		l = q
		r = y
		J = cI
		K = z
		n = bg
		goto b
	}
	bh = z - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = q
	bj = y
	bk = bh
	bl = z
	bm = cJ
	goto r
P:
	bd = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bd-4)))
	am = cH & -4
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if be&2 == 0 {
		bd = am
		goto R
	}
	bf = be
	z = am
	goto Q
s:
	if r&2 == 0 {
		goto S
	}
	bp = r
	A = l
T:
	if bp&4 != 0 {
		goto U
	}
	if l != A {
		goto V
	}
	bs = e
W:
	ap = bs + 8
X:
	bt = 4
	cO = *(*int32)(unsafe.Add(a, uint32(e+bt)))
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+bt)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	aq = g & -3
	bu = ap
	L = cO
	B = A
	C = cR
	goto t
S:
	bn = l
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	an = cL & -4
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if bo&2 == 0 {
		bn = an
		goto Y
	}
	bp = bo
	A = an
	goto T
U:
	bq = 4
	cM = *(*int32)(unsafe.Add(a, uint32(A+bq)))
	ap = cM + bq
	goto X
V:
	ao = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = ao + 28
	cN = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	if A != cN {
		ao = br
		goto Z
	}
	bs = br
	goto W
u:
	if aq != 0 {
		goto aa
	}
	E = L - 4
ab:
	F = E + h<<2
	by = base.B2i32(uint32(e) <= uint32(F+28))
	if uint32(e) <= uint32(F+28) {
		av = by
		aw = E
		ax = F
		goto c
	}
	if 1073741824 <= uint32(h) {
		bP = by
		bQ = E
		bR = F
		goto D
	}
	if h == 0 {
		goto e
	}
	bz = h << 2
	if bz == 0 {
		goto e
	}
	base.MemoryCopy(m, E, B+(-2-(h+C))<<2, bz)
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(i))) = 303130
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h + ad
	au = 4
	*(*int32)(unsafe.Add(a, uint32(e+au))) = F
	*(*int32)(unsafe.Add(a, uint32(u+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag&-405 | ae&8452
	cW = *(*int32)(unsafe.Add(a, uint32(G+au)))
	*(*int32)(unsafe.Add(a, uint32(u+au))) = cW
	m.StepsLeft = b
	return n
c:
	ay = av
	az = aw
	aA = ax
	goto v
aa:
	o = L - 8
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s&8192 == 0 {
		goto ac
	}
	ar = int32(uint32(s)>>15) & 127
	if uint32(e) <= uint32(ar<<2+o+28) {
		av = ar
		aw = s
		ax = o
		goto c
	}
	as = ar
	bv = g + 12
ad:
	if as != 0 {
		goto ae
	}
	at = s
af:
	if at&8192 != 0 {
		bx = int32(uint32(at)>>15) & 127
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bx = cV
ag:
	E = o + bx<<2
	goto ab
ac:
	D = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(e) <= uint32(D<<2+o+28) {
		av = D
		aw = s
		ax = o
		goto c
	}
	if 1073741824 <= uint32(D) {
		N = D
		aC = s
		aD = o
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	as = D
	bv = cT
	goto ad
ae:
	bw = as << 2
	if bw != 0 {
		goto ah
	}
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cU
	goto af
ah:
	base.MemoryCopy(m, o, bv, bw)
	goto ai
w:
	bA = 0
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	bB = bA
ak:
	c5 = m.G1
	if c5 == 2 {
		goto al
	}
	bC = bA
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
	aB = bB
ao:
	de = m.G1
	bF = 0
	if base.B2i32(de == bF)|base.B2i32(bC == bF) != 0 {
		goto ap
	}
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
as:
	bI = 1
	dr = m.G1
	if dr == bI {
		Q = ay
		R = az
		S = aA
		T = B
		U = n
		V = C
		W = bI
		goto a
	}
	goto x
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bB = c4
	goto ak
at:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bH
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aB
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bH
	goto as
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bC = db
	goto am
an:
	dd = m.G0
	bD = dd - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bE
	aB = bE
	goto ao
ap:
	bG = 1
	m.StepsLeft = b - 1
	Fn6871(m, aB, bG)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bG {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bJ = 0
	du = m.G1
	if du == 2 {
		goto au
	}
	aE = 4
	bL = bJ
av:
	dB = m.G1
	if dB == 2 {
		goto aw
	}
	bM = bJ
ax:
	dI = m.G1
	if dI == 0 {
		goto ay
	}
	aF = aE
	aG = bL
az:
	dL = m.G1
	bN = 0
	if base.B2i32(dL == bN)|base.B2i32(bM == bN) != 0 {
		goto aA
	}
aB:
	dN = m.G1
	if dN == 0 {
		goto aC
	}
aD:
	dX = m.G1
	if dX == 1 {
		Q = N
		R = aC
		S = aD
		T = B
		U = n
		V = C
		W = 2
		goto a
	}
	goto B
au:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aE = dz
	bL = dA
	goto av
aE:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aG
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto aD
aw:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bM = dH
	goto ax
ay:
	dJ = m.G0
	O = dJ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = dK
	aG = O
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2269(m, aF, 16928276, aG)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bS = 0
	d0 = m.G1
	if d0 == 2 {
		goto aF
	}
	aH = 4
	bU = bS
aG:
	d7 = m.G1
	if d7 == 2 {
		goto aH
	}
	bV = bS
aI:
	ee = m.G1
	if ee == 0 {
		goto aJ
	}
	aI = aH
	aJ = bU
aK:
	eh = m.G1
	bW = 0
	if base.B2i32(eh == bW)|base.B2i32(bV == bW) != 0 {
		goto aL
	}
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 1 {
		Q = bP
		R = bQ
		S = bR
		T = B
		U = n
		V = C
		W = 3
		goto a
	}
	goto F
aF:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aH = d5
	bU = d6
	goto aG
aP:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aJ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto aO
aH:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bV = ed
	goto aI
aJ:
	ef = m.G0
	P = ef - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = h
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = eg
	aJ = P
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2269(m, aI, 16928276, aJ)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5838(m, e)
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
	bW = Fn6885(m, e, p, N)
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
	b4 = Fn6886(m, e, p, P)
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
	ca = Fn6887(m, e, g, p, Q)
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
	Fn2381(m, f)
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
	Fn5871(m, f)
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
	cW = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	cX = Fn4331(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	aq = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16956989, E)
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
	dw = Fn6775(m, Z, aw, ax)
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
	d3 = Fn6775(m, ab, aC, aD)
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
	Fn2379(m, e)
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
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn6871(m, Y, bd)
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
func Fn7461(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, f, ad, ae, af, ag, q, A, B, j, k, aU, aV, aW, aX, aY int32
	var aZ, a0, C, a1, a2, D, E, ah, F, n, r, o, s, a3, G, t int32
	var ai, aj, u, h, g, l, i, a4, a5, ak, H, v, I, al, am, a6 int32
	var p, w, x, a7, an, a8, a9, J, ba, K, y, L, N, bb, O, P int32
	var Q, R, S, T, U, bc, V, W, X, Y, Z, aa, ab, bd, ao, be int32
	var bf, bg, bh, bi, bj, bk, ap, bl, bm, bn, bo, bp, bq, br, aq, bs int32
	var bt, ac, bu, ar, as, bv, bw, bx, by, bz, bA, bB, bC, at, bD, bE int32
	var bF, bG, bH, au, bI, bJ, av, aw, ax, ay, az, aA, aB, aC, bK, bL int32
	var bM, bN, bO, bP, e, bQ, bR, bS int32
	var z, aD, aE int64
	_ = bv
	c = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	f = l0
	ad = c
	ae = c
	af = c
	ag = c
	q = c
	A = c
	B = c
	j = c
	k = c
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = c
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = ad
	r = ae
	o = af
	s = ag
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = n
	h = r
	g = q
	l = A
	i = B
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	p = u
	w = j
	x = k
m:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(C == an) != 0 {
		goto n
	}
	J = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	K = p
	y = J
	L = w
	N = x
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	O = K
	P = y
	Q = g
	R = l
	S = i
	T = L
	U = N
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	V = O
	W = P
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aK
	ad = aL
	ae = aT
	af = aM
	ag = aN
	q = aO
	A = aP
	B = aQ
	j = aR
	k = aS
	goto e
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 40
	m.StepsLeft = b
	return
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
	D = a2 - 32
	m.G0 = D
	z = l1
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 10
	aE = base.I64_div_u_s(z, aD)
	ah = base.I32_wrap_i64(z-aE*aD) | 48
	*(*uint8)(unsafe.Add(a, uint32(E+D+19))) = uint8(ah)
	F = E - 1
	if 9 < uint64(z) {
		z = aE
		E = F
		goto y
	}
	n = base.B2i32(F == 0)
	r = ah
	o = F
	s = D
	goto i
j:
	if n != 0 {
		O = n
		P = r
		Q = q
		R = A
		S = B
		T = j
		U = k
		goto a
	}
	G = 0 - o
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(t^-1) < uint32(G) {
		V = n
		W = r
		X = q
		Y = t
		Z = G
		aa = j
		ab = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = t - o
	u = base.B2i32(uint32(ai) < uint32(aj))
	h = ai
	g = aj
	l = t
	i = G
	goto k
l:
	if u == 0 {
		goto z
	}
	ak = 1
	if uint32(h) <= uint32(ak) {
		goto A
	}
	H = h
B:
	if 2 <= uint32(g) {
		goto C
	}
	al = H
D:
	am = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	p = al
	w = a6
	x = am
	goto m
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = u
	y = a5
	L = j
	N = k
	goto r
A:
	H = ak
	goto B
C:
	v = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		V = v
		W = h
		X = g
		Y = l
		Z = i
		aa = j
		ab = k
		goto b
	}
	I = v << 1
	if uint32(I) < uint32(g) {
		v = I
		goto E
	}
	al = I
	goto D
n:
	m.StepsLeft = b - 1
	a8 = Fn2883(m, w, p, h)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		av = p
		aw = h
		ax = g
		ay = l
		az = i
		aA = w
		aB = x
		aC = 0
		goto c
	}
	J = a8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if i == 0 {
		O = K
		P = y
		Q = g
		R = l
		S = i
		T = L
		U = N
		goto a
	}
	base.MemoryCopy(m, y+l, o+s+20, i)
	goto t
u:
	m.G0 = s + 32
	m.StepsLeft = b
	return
v:
	ao = 0
	be = m.G1
	if be == 2 {
		goto F
	}
	ap = ao
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	aq = ao
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	ac = ap
K:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto L
	}
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
O:
	au = 1
	bI = m.G1
	if bI == au {
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = au
		goto c
	}
	goto w
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto G
P:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + at
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ac
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + at
	goto O
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aq = br
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = bt
	goto K
L:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn8092(m, 16963964, 33, as, ac)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn7621(m, Q, aa, o, g, e)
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
	Fn7616(m, aC, aD, ae, aA, af, ay)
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
	Fn7621(m, d, p, k, g, e)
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
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(w))) = 16786954
	a5 = w
	goto aw
ax:
	m.StepsLeft = b - 1
	d8 = Fn8087(m, 18620688, 16972695, a5)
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
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16802017
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16885132
	*(*int32)(unsafe.Add(a, uint32(x))) = 16930406
	be = x
	goto aH
aI:
	m.StepsLeft = b - 1
	eF = Fn8087(m, 18620688, 16972695, be)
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(y))) = 16786954
	bf = y
	goto aS
aT:
	m.StepsLeft = b - 1
	fc = Fn8087(m, 18620688, 16972695, bf)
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
func Fn7835(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fj, fk, fl, fm, fn, h, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, d, dR, dS, dT, dU, dV, aC, dW, ak, al, I, fz, fA, fB int32
	var fC, fD, fE, fF, k, fG, fH, am, dX, dY, fI, aD, aE, c, aF, aG int32
	var an, fJ, dZ, fK, fL, aH, fM, fN, aI, fO, bT, fP, fQ, J, bU, bV int32
	var bW, bX, aJ, bY, d0, bZ, b0, fR, aa, b1, d1, fS, fT, aK, ao, d2 int32
	var d3, o, fU, ap, b2, aL, b3, d4, b4, b5, fV, p, b6, d5, aM, fW int32
	var b7, d6, fX, b8, aN, d7, d8, b9, ca, fY, fZ, f0, K, cb, cc, cd int32
	var ce, aO, cf, d9, cg, ch, f1, ab, ci, ea, f2, f3, aP, aq, eb, ec int32
	var L, f4, aQ, cj, aR, ck, ed, cl, cm, f5, N, cn, f6, f7, co, aS int32
	var ee, ef, eg, eh, ei, ej, aT, cp, ac, q, ar, cq, f8, ek, aU, aV int32
	var aW, aX, f9, el, ga, gb, cr, cs, ct, aY, gc, em, gd, aZ, a0, cu int32
	var ge, gf, gg, e, l, cv, a1, O, a2, P, gh, gi, en, a3, r, Q int32
	var gj, eo, gk, ep, eq, a4, a5, a6, n, gl, gm, gn, as, gp, gq, a7 int32
	var gr, cw, gs, gt, R, cx, cy, cz, cA, a8, cB, er, cC, cD, gu, ad int32
	var cE, es, gv, gw, a9, at, et, eu, s, gx, au, cF, ba, cG, ev, cH int32
	var cI, gy, t, cJ, ew, bb, gz, cK, ex, gA, cL, bc, ey, ez, cM, cN int32
	var gB, gC, gD, S, cO, cP, cQ, cR, bd, cS, eA, cT, cU, gE, ae, cV int32
	var eB, gF, gG, be, av, eC, eD, T, gH, bf, cW, bg, cX, eE, cY, cZ int32
	var gI, U, c0, gJ, gK, c1, bh, eF, eG, eH, eI, eJ, eK, u, bi, bj int32
	var c2, aw, gL, eL, bk, bl, bm, bn, gM, gN, gO, c3, eM, bo, bp, gP int32
	var gQ, gR, bq, br, gS, gT, gU, bs, c4, af, ax, bt, bu, gV, eN, bv int32
	var gW, c5, ay, c6, c7, c8, c9, da, db, gX, eO, eP, eQ, eR, f, bw int32
	var ag, dc, bx, dd, by, bz, gY, de, gZ, g0, eS, df, eT, dg, bA, g1 int32
	var dh, g2, g3, V, di, dj, dk, dl, bB, dm, eU, dn, do, g4, ah, dp int32
	var eV, g5, g6, bC, az, eW, eX, v, g7, aA, dq, bD, dr, eY, ds, dt int32
	var g8, w, du, eZ, bE, g9, dv, e0, ha, dw, bF, e1, e2, dx, dy, hb int32
	var hc, hd, W, dz, dA, dB, dC, bG, dD, e3, dE, dF, he, ai, dG, e4 int32
	var hf, hg, bH, aB, e5, e6, X, hh, bI, dH, bJ, dI, e7, dJ, dK, hi int32
	var Y, dL, hj, hk, dM, bK, e8, e9, fa, fb, fc, fd, Z, dN, aj, bL int32
	var bM, bN, hl, fe, bO, bP, bQ, hm, hn, ho, dO, dP, bR, hp, hq, hr int32
	var bS, dQ, hs, ht, hu, ff, fg, fh, hv, fi, i, hw, x, y, z, A int32
	var B, C, D, E, F, G, H, hx, hy, hz, hA, hB, hC, j, hD, hE int32
	var hF int32
	var hG, hH, hI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fR, fV, f1, f5, gu, gy, gE, gI, g4, g8, he, hi
	g = 0
	fj = m.G1
	if fj == 2 {
		goto z
	}
	d = l0
	dR = g
	dS = g
	dT = g
	dU = g
	dV = g
	aC = g
	dW = g
	ak = g
	al = g
	I = g
A:
	fz = m.G1
	if fz == 2 {
		goto B
	}
	k = g
C:
	fG = m.G1
	if fG == 0 {
		goto D
	}
	aD = dR
	aE = dS
	c = dT
	aF = dU
	aG = dV
	an = dW
E:
	fJ = m.G1
	dZ = 0
	if base.B2i32(fJ == dZ)|base.B2i32(k == dZ) != 0 {
		goto F
	}
	aH = aF
G:
	fM = m.G1
	if fM == 0 {
		goto H
	}
	aI = aD
I:
	fO = m.G1
	if fO == 0 {
		goto J
	}
	aT = aI
	cp = aE
	ac = aH
	q = aG
	ar = aC
	cq = an
K:
	f8 = m.G1
	if f8 == 0 {
		goto L
	}
	aU = d
	aV = aT
	aW = cp
	aX = cq
M:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(k == 1) != 0 {
		goto N
	}
O:
	gb = m.G1
	if gb == 0 {
		i = ac
		goto a
	}
	cr = aU
	cs = aV
	ct = aW
	aY = aX
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	aZ = cr
	a0 = cs
	cu = ct
R:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
T:
	gg = m.G1
	if gg == 0 {
		i = ac
		goto a
	}
	e = aZ
	l = a0
	cv = cu
	a1 = ac
	O = q
	a2 = ar
	P = aY
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	a3 = cv
	r = ak
	Q = al
W:
	gj = m.G1
	if gj == 0 {
		goto X
	}
	a4 = a3
	a5 = a1
	a6 = a2
	n = I
Y:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	as = a6
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	a7 = a4
ac:
	gr = m.G1
	if gr == 0 {
		goto ad
	}
	u = l
	bi = a7
	bj = a5
	c2 = O
	aw = P
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	bk = e
	bl = bi
	bm = bj
	bn = c2
ag:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(k == 4) != 0 {
		goto ah
	}
ai:
	gO = m.G1
	if gO == 0 {
		goto aj
	}
	c3 = bk
	eM = bl
	bo = bm
	bp = bn
ak:
	gP = m.G1
	if gP == 0 {
		goto al
	}
	bq = c3
	br = eM
am:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
ao:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	bs = bq
	c4 = u
	af = br
	ax = bo
	bt = bp
	bu = aw
aq:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	c5 = bs
	ay = c4
	c6 = af
	c7 = ax
	c8 = bt
	c9 = as
	da = bu
	db = n
c:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	eP = ay
	eQ = c6
	eR = c7
at:
	f = c5
	bw = eP
	ag = eQ
	dc = eR
	bx = c8
	dd = c9
	by = da
	bz = db
d:
	gY = m.G1
	if gY == 0 {
		goto au
	}
	df = bw
	eT = ag
	dg = dc
	bA = bx
av:
	g1 = m.G1
	if g1 == 0 {
		goto aw
	}
	Z = df
	dN = eT
	aj = dg
	bL = bA
	bM = dd
	bN = by
ax:
	hl = m.G1
	if hl == 0 {
		goto ay
	}
	bO = f
	bP = dN
	bQ = bL
az:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(k == 6) != 0 {
		goto aA
	}
aB:
	ho = m.G1
	if ho == 0 {
		i = aj
		goto a
	}
	dO = bO
	dP = bP
	bR = bQ
aC:
	hp = m.G1
	if hp == 0 {
		goto aD
	}
	bS = dO
	dQ = dP
aE:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(k == 7) != 0 {
		goto aF
	}
aG:
	hu = m.G1
	if hu == 0 {
		i = aj
		goto a
	}
	ff = bS
	fg = aj
	fh = bR
aH:
	hv = m.G1
	if hv == 0 {
		goto aI
	}
	fi = fg
aJ:
	i = fi
a:
	hw = m.G1
	if hw == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 44
	fn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	fp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = fo
	dR = fy
	dS = fp
	dT = fq
	dU = fs
	dV = fr
	aC = ft
	dW = fu
	ak = fv
	al = fw
	I = fx
	goto A
b:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = H
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = G
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 44
	m.StepsLeft = b
	return 0
B:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	k = fF
	goto C
D:
	fH = m.G0
	am = fH - 48
	m.G0 = am
	dX = d + 12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = dY
	fI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = am + 36
	aE = dX
	c = am
	aF = am + 32
	aG = fI
	an = dY - 1
	goto E
F:
	m.StepsLeft = b - 1
	fK = Fn7839(m, d, aD, aF)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		x = d
		y = aD
		z = aE
		A = aF
		B = aG
		C = aC
		D = an
		E = ak
		F = al
		G = I
		H = 0
		goto b
	}
	aH = fK
	goto G
H:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = fN
	goto I
J:
	if aH != 0 {
		e = d
		l = aI
		cv = aE
		a1 = aH
		O = aG
		a2 = aC
		P = an
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bT == 0 {
		goto aL
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = an - fQ
	bU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bU == 0 {
		o = J
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if bX == bW {
		aK = bW
		ao = J
		goto f
	}
	aJ = bW
	bY = bX
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 1
	bZ = int32(uint32(bY-aJ)>>(uint(d0)%32)) + aJ
	b0 = *(*int32)(unsafe.Add(a, uint32(bV+bZ<<3)))
	fR = base.B2i32(uint32(J) < uint32(b0))
	if uint32(J) < uint32(b0) {
		goto aN
	}
	aa = bZ + d0
aO:
	if uint32(J) < uint32(b0) {
		goto aP
	}
	b1 = bY
aQ:
	if uint32(aa) < uint32(b1) {
		aJ = aa
		bY = b1
		goto aM
	}
	if aa == 0 {
		goto aR
	}
	d1 = bV + aa<<3
	fS = *(*int32)(unsafe.Add(a, uint32(d1-8)))
	fT = *(*int32)(unsafe.Add(a, uint32(d1-4)))
	aK = aa
	ao = J - fS + fT
f:
	if uint32(bX) <= uint32(aK) {
		o = ao
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV+aK<<3+4)))
	if uint32(ao) < uint32(d2) {
		goto aS
	}
	d3 = d2
aT:
	o = d3
e:
	fU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(bT)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if b2 == 0 {
		goto g
	}
	aL = 0
	b3 = b2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	b4 = int32(uint32(b3-aL)>>(uint(d4)%32)) + aL
	b5 = *(*int32)(unsafe.Add(a, uint32(ap+b4<<3)))
	fV = base.B2i32(uint32(o) < uint32(b5))
	if uint32(o) < uint32(b5) {
		goto aV
	}
	p = b4 + d4
aW:
	if uint32(o) < uint32(b5) {
		goto aX
	}
	b6 = b3
aY:
	if uint32(p) < uint32(b6) {
		aL = p
		b3 = b6
		goto aU
	}
	if p == 0 {
		aM = p
		goto aZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ap+p<<3-8)))
	if d5 != o {
		b7 = p
		d6 = d5
		goto a0
	}
	aM = p - 1
aZ:
	if aM == 0 {
		goto g
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap+aM<<3-8)))
	b7 = aM
	d6 = fW
a0:
	fX = *(*int32)(unsafe.Add(a, uint32(ap+b7<<3-4)))
	b8 = b7
	aN = fX + (o - d6)
a1:
	if uint32(b2) <= uint32(b8) {
		b9 = aN
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ap+b8<<3+4)))
	if uint32(aN) < uint32(d7) {
		goto a2
	}
	d8 = d7
a3:
	b9 = d8
h:
	ca = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ca == 0 {
		goto a4
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = aI - f0
	cb = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cb == 0 {
		L = K
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if ce == cd {
		aP = cd
		aq = K
		goto j
	}
	aO = cd
	cf = ce
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 1
	cg = int32(uint32(cf-aO)>>(uint(d9)%32)) + aO
	ch = *(*int32)(unsafe.Add(a, uint32(cc+cg<<3)))
	f1 = base.B2i32(uint32(K) < uint32(ch))
	if uint32(K) < uint32(ch) {
		goto a6
	}
	ab = cg + d9
a7:
	if uint32(K) < uint32(ch) {
		goto a8
	}
	ci = cf
a9:
	if uint32(ab) < uint32(ci) {
		aO = ab
		cf = ci
		goto a5
	}
	if ab == 0 {
		goto ba
	}
	ea = cc + ab<<3
	f2 = *(*int32)(unsafe.Add(a, uint32(ea-8)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ea-4)))
	aP = ab
	aq = K - f2 + f3
j:
	if uint32(ce) <= uint32(aP) {
		L = aq
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cc+aP<<3+4)))
	if uint32(aq) < uint32(eb) {
		goto bb
	}
	ec = eb
bc:
	L = ec
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cj = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if cj == 0 {
		goto k
	}
	aR = 0
	ck = cj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 1
	cl = int32(uint32(ck-aR)>>(uint(ed)%32)) + aR
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+cl<<3)))
	f5 = base.B2i32(uint32(L) < uint32(cm))
	if uint32(L) < uint32(cm) {
		goto be
	}
	N = cl + ed
bf:
	if uint32(L) < uint32(cm) {
		goto bg
	}
	cn = ck
bh:
	if uint32(N) < uint32(cn) {
		aR = N
		ck = cn
		goto bd
	}
	if N == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ+N<<3-8)))
	f7 = *(*int32)(unsafe.Add(a, uint32(aQ+N<<3-4)))
	co = N
	aS = f7 + (L - f6)
bi:
	if uint32(cj) <= uint32(co) {
		eg = aS
		goto bj
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aQ+co<<3+4)))
	if uint32(aS) < uint32(ee) {
		goto bk
	}
	ef = ee
bl:
	eg = ef
bj:
	eh = eg
bm:
	ei = d + 62
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	aT = eh
	cp = ej
	ac = 0
	q = b9
	ar = base.B2i32(ej != 8)
	cq = ei
	goto K
aL:
	fP = *(*int32)(unsafe.Add(a, uint32(d+32)))
	b9 = fP
	goto h
aN:
	aa = aJ
	goto aO
aP:
	b1 = bZ
	goto aQ
aR:
	aK = 0
	ao = J
	goto f
aS:
	d3 = ao
	goto aT
g:
	b8 = 0
	aN = o + fU
	goto a1
aV:
	p = aL
	goto aW
aX:
	b6 = b4
	goto aY
a2:
	d8 = aN
	goto a3
a4:
	fY = *(*int32)(unsafe.Add(a, uint32(d+32)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	eh = fZ + fY
	goto bm
a6:
	ab = aO
	goto a7
a8:
	ci = cg
	goto a9
ba:
	aP = 0
	aq = K
	goto j
bb:
	ec = aq
	goto bc
k:
	co = 0
	aS = L + f4
	goto bi
be:
	N = aR
	goto bf
bg:
	cn = cl
	goto bh
bk:
	ef = aS
	goto bl
L:
	if ar != 0 {
		cr = d
		cs = aT
		ct = cp
		aY = cq
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 31
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16863911
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hG
	aU = ek + 276
	aV = aT - q
	aW = ek + 4
	aX = c + 16
	goto M
N:
	m.StepsLeft = b - 1
	Fn7501(m, aW, aU, q, aV, 253, aX)
	a = m.M
	b = m.StepsLeft
	el = 1
	ga = m.G1
	if ga == el {
		x = aU
		y = aV
		z = aW
		A = ac
		B = q
		C = ar
		D = aX
		E = ak
		F = al
		G = I
		H = el
		goto b
	}
	goto O
Q:
	em = ct + 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(em)
	gd = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	aZ = gd
	a0 = cs - q
	cu = em
	goto R
S:
	m.StepsLeft = b - 1
	Fn7818(m, aZ, q, a0, 16863911, 31)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		x = aZ
		y = a0
		z = cu
		A = ac
		B = q
		C = ar
		D = aY
		E = ak
		F = al
		G = I
		H = 2
		goto b
	}
	goto T
V:
	gi = *(*int32)(unsafe.Add(a, uint32(cv)))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = en
	a3 = base.B2i32(uint32(O) <= uint32(l))
	r = gi
	Q = en
	goto W
X:
	if a3 != 0 {
		c5 = e
		ay = l
		c6 = a3
		c7 = a1
		c8 = O
		c9 = a2
		da = P
		db = I
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	gk = base.B2i32(eo != 44)
	if eo != 44 {
		c5 = e
		ay = l
		c6 = gk
		c7 = a1
		c8 = O
		c9 = a2
		da = P
		db = I
		goto c
	}
	ep = 1
	eq = l + ep
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eq
	a4 = c + 36
	a5 = ep
	a6 = c + 28
	n = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	gm = Fn7839(m, e, a4, a6)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		x = e
		y = l
		z = a4
		A = a5
		B = O
		C = a6
		D = P
		E = r
		F = Q
		G = n
		H = 3
		goto b
	}
	as = gm
	goto aa
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a7 = gq
	goto ac
ad:
	if as != 0 {
		bs = e
		c4 = l
		af = a7
		ax = a5
		bt = O
		bu = P
		goto aq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cw == 0 {
		goto bn
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	R = P - gt
	cx = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cx == 0 {
		s = R
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if cA == cz {
		a9 = cz
		at = R
		goto m
	}
	a8 = cz
	cB = cA
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 1
	cC = int32(uint32(cB-a8)>>(uint(er)%32)) + a8
	cD = *(*int32)(unsafe.Add(a, uint32(cy+cC<<3)))
	gu = base.B2i32(uint32(R) < uint32(cD))
	if uint32(R) < uint32(cD) {
		goto bp
	}
	ad = cC + er
bq:
	if uint32(R) < uint32(cD) {
		goto br
	}
	cE = cB
bs:
	if uint32(ad) < uint32(cE) {
		a8 = ad
		cB = cE
		goto bo
	}
	if ad == 0 {
		goto bt
	}
	es = cy + ad<<3
	gv = *(*int32)(unsafe.Add(a, uint32(es-8)))
	gw = *(*int32)(unsafe.Add(a, uint32(es-4)))
	a9 = ad
	at = R - gv + gw
m:
	if uint32(cA) <= uint32(a9) {
		s = at
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(cy+a9<<3+4)))
	if uint32(at) < uint32(et) {
		goto bu
	}
	eu = et
bv:
	s = eu
l:
	gx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	cF = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	if cF == 0 {
		goto n
	}
	ba = 0
	cG = cF
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 1
	cH = int32(uint32(cG-ba)>>(uint(ev)%32)) + ba
	cI = *(*int32)(unsafe.Add(a, uint32(au+cH<<3)))
	gy = base.B2i32(uint32(s) < uint32(cI))
	if uint32(s) < uint32(cI) {
		goto bx
	}
	t = cH + ev
by:
	if uint32(s) < uint32(cI) {
		goto bz
	}
	cJ = cG
bA:
	if uint32(t) < uint32(cJ) {
		ba = t
		cG = cJ
		goto bw
	}
	if t == 0 {
		bb = t
		goto bB
	}
	ew = *(*int32)(unsafe.Add(a, uint32(au+t<<3-8)))
	if ew != s {
		cK = t
		ex = ew
		goto bC
	}
	bb = t - 1
bB:
	if bb == 0 {
		goto n
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au+bb<<3-8)))
	cK = bb
	ex = gz
bC:
	gA = *(*int32)(unsafe.Add(a, uint32(au+cK<<3-4)))
	cL = cK
	bc = gA + (s - ex)
bD:
	if uint32(cF) <= uint32(cL) {
		cM = bc
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(au+cL<<3+4)))
	if uint32(bc) < uint32(ey) {
		goto bE
	}
	ez = ey
bF:
	cM = ez
o:
	cN = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cN == 0 {
		goto bG
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	S = a7 - gD
	cO = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cO == 0 {
		T = S
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if cR == cQ {
		be = cQ
		av = S
		goto q
	}
	bd = cQ
	cS = cR
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 1
	cT = int32(uint32(cS-bd)>>(uint(eA)%32)) + bd
	cU = *(*int32)(unsafe.Add(a, uint32(cP+cT<<3)))
	gE = base.B2i32(uint32(S) < uint32(cU))
	if uint32(S) < uint32(cU) {
		goto bI
	}
	ae = cT + eA
bJ:
	if uint32(S) < uint32(cU) {
		goto bK
	}
	cV = cS
bL:
	if uint32(ae) < uint32(cV) {
		bd = ae
		cS = cV
		goto bH
	}
	if ae == 0 {
		goto bM
	}
	eB = cP + ae<<3
	gF = *(*int32)(unsafe.Add(a, uint32(eB-8)))
	gG = *(*int32)(unsafe.Add(a, uint32(eB-4)))
	be = ae
	av = S - gF + gG
q:
	if uint32(cR) <= uint32(be) {
		T = av
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cP+be<<3+4)))
	if uint32(av) < uint32(eC) {
		goto bN
	}
	eD = eC
bO:
	T = eD
p:
	gH = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cN)))
	cW = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if cW == 0 {
		goto r
	}
	bg = 0
	cX = cW
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 1
	cY = int32(uint32(cX-bg)>>(uint(eE)%32)) + bg
	cZ = *(*int32)(unsafe.Add(a, uint32(bf+cY<<3)))
	gI = base.B2i32(uint32(T) < uint32(cZ))
	if uint32(T) < uint32(cZ) {
		goto bQ
	}
	U = cY + eE
bR:
	if uint32(T) < uint32(cZ) {
		goto bS
	}
	c0 = cX
bT:
	if uint32(U) < uint32(c0) {
		bg = U
		cX = c0
		goto bP
	}
	if U == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bf+U<<3-8)))
	gK = *(*int32)(unsafe.Add(a, uint32(bf+U<<3-4)))
	c1 = U
	bh = gK + (T - gJ)
bU:
	if uint32(cW) <= uint32(c1) {
		eH = bh
		goto bV
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf+c1<<3+4)))
	if uint32(bh) < uint32(eF) {
		goto bW
	}
	eG = eF
bX:
	eH = eG
bV:
	eI = eH
bY:
	eJ = e + 62
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	u = cM
	bi = base.B2i32(eK != 8)
	bj = eI
	c2 = eJ
	aw = eK
	goto ae
bn:
	gs = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cM = gs
	goto o
bp:
	ad = a8
	goto bq
br:
	cE = cC
	goto bs
bt:
	a9 = 0
	at = R
	goto m
bu:
	eu = at
	goto bv
n:
	cL = 0
	bc = s + gx
	goto bD
bx:
	t = ba
	goto by
bz:
	cJ = cH
	goto bA
bE:
	ez = bc
	goto bF
bG:
	gB = *(*int32)(unsafe.Add(a, uint32(e+32)))
	gC = *(*int32)(unsafe.Add(a, uint32(e+36)))
	eI = gC + gB
	goto bY
bI:
	ae = bd
	goto bJ
bK:
	cV = cT
	goto bL
bM:
	be = 0
	av = S
	goto q
bN:
	eD = av
	goto bO
r:
	c1 = 0
	bh = T + gH
	goto bU
bQ:
	U = bg
	goto bR
bS:
	c0 = cY
	goto bT
bW:
	eG = bh
	goto bX
af:
	if bi != 0 {
		c3 = e
		eM = bi
		bo = bj
		bp = c2
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 31
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16863911
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	hH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hH
	bk = eL + 276
	bl = eL + 4
	bm = c + 8
	bn = bj - u
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7501(m, bl, bk, u, bn, 253, bm)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		x = bk
		y = u
		z = bl
		A = bm
		B = bn
		C = as
		D = aw
		E = r
		F = Q
		G = n
		H = 4
		goto b
	}
	goto ai
aj:
	i = 0
	goto a
al:
	gQ = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	bq = gR
	br = bo - u
	goto am
an:
	m.StepsLeft = b - 1
	Fn7818(m, bq, u, br, 16863911, 31)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		x = bq
		y = u
		z = br
		A = bo
		B = bp
		C = as
		D = aw
		E = r
		F = Q
		G = n
		H = 5
		goto b
	}
	goto ao
ap:
	i = 0
	goto a
ar:
	eN = base.B2i32(af != n)
	bv = eN | base.B2i32(c4 == r)
	if af != n {
		f = bs
		bw = bv
		ag = af
		dc = ax
		bx = bt
		dd = eN
		by = bu
		bz = n
		goto d
	}
	gW = base.B2i32(bv == 0)
	if bv == 0 {
		f = bs
		bw = bv
		ag = af
		dc = ax
		bx = bt
		dd = gW
		by = bu
		bz = n
		goto d
	}
	i = ax
	goto a
as:
	eO = 1
	if ay == r {
		i = eO
		goto a
	}
	eP = 1
	eQ = ay
	eR = eO
	goto at
au:
	de = 1
	if ag == bx {
		i = de
		goto a
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if gZ != 125 {
		i = de
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eS = base.B2i32(uint32(g0) < uint32(Q))
	df = base.B2i32(bw&eS == 0)
	eT = eS
	dg = de
	bA = ag + 1
	goto av
aw:
	if df != 0 {
		ff = f
		fg = dg
		fh = bA
		goto aH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dh == 0 {
		goto bZ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	V = by - g3
	di = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if di == 0 {
		v = V
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(di+4)))
	if dl == dk {
		bC = dk
		az = V
		goto t
	}
	bB = dk
	dm = dl
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	dn = int32(uint32(dm-bB)>>(uint(eU)%32)) + bB
	do = *(*int32)(unsafe.Add(a, uint32(dj+dn<<3)))
	g4 = base.B2i32(uint32(V) < uint32(do))
	if uint32(V) < uint32(do) {
		goto b1
	}
	ah = dn + eU
b2:
	if uint32(V) < uint32(do) {
		goto b3
	}
	dp = dm
b4:
	if uint32(ah) < uint32(dp) {
		bB = ah
		dm = dp
		goto b0
	}
	if ah == 0 {
		goto b5
	}
	eV = dj + ah<<3
	g5 = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	bC = ah
	az = V - g5 + g6
t:
	if uint32(dl) <= uint32(bC) {
		v = az
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(dj+bC<<3+4)))
	if uint32(az) < uint32(eW) {
		goto b6
	}
	eX = eW
b7:
	v = eX
s:
	g7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(dh)))
	dq = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	if dq == 0 {
		goto u
	}
	bD = 0
	dr = dq
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	ds = int32(uint32(dr-bD)>>(uint(eY)%32)) + bD
	dt = *(*int32)(unsafe.Add(a, uint32(aA+ds<<3)))
	g8 = base.B2i32(uint32(v) < uint32(dt))
	if uint32(v) < uint32(dt) {
		goto b9
	}
	w = ds + eY
ca:
	if uint32(v) < uint32(dt) {
		goto cb
	}
	du = dr
cc:
	if uint32(w) < uint32(du) {
		bD = w
		dr = du
		goto b8
	}
	if w == 0 {
		bE = w
		goto cd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA+w<<3-8)))
	if eZ != v {
		dv = w
		e0 = eZ
		goto ce
	}
	bE = w - 1
cd:
	if bE == 0 {
		goto u
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aA+bE<<3-8)))
	dv = bE
	e0 = g9
ce:
	ha = *(*int32)(unsafe.Add(a, uint32(aA+dv<<3-4)))
	dw = dv
	bF = ha + (v - e0)
cf:
	if uint32(dq) <= uint32(dw) {
		dx = bF
		goto v
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aA+dw<<3+4)))
	if uint32(bF) < uint32(e1) {
		goto cg
	}
	e2 = e1
ch:
	dx = e2
v:
	dy = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dy == 0 {
		goto ci
	}
	hd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	W = bA - hd
	dz = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if dz == 0 {
		X = W
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if dC == dB {
		bH = dB
		aB = W
		goto x
	}
	bG = dB
	dD = dC
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	dE = int32(uint32(dD-bG)>>(uint(e3)%32)) + bG
	dF = *(*int32)(unsafe.Add(a, uint32(dA+dE<<3)))
	he = base.B2i32(uint32(W) < uint32(dF))
	if uint32(W) < uint32(dF) {
		goto ck
	}
	ai = dE + e3
cl:
	if uint32(W) < uint32(dF) {
		goto cm
	}
	dG = dD
cn:
	if uint32(ai) < uint32(dG) {
		bG = ai
		dD = dG
		goto cj
	}
	if ai == 0 {
		goto co
	}
	e4 = dA + ai<<3
	hf = *(*int32)(unsafe.Add(a, uint32(e4-8)))
	hg = *(*int32)(unsafe.Add(a, uint32(e4-4)))
	bH = ai
	aB = W - hf + hg
x:
	if uint32(dC) <= uint32(bH) {
		X = aB
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(dA+bH<<3+4)))
	if uint32(aB) < uint32(e5) {
		goto cp
	}
	e6 = e5
cq:
	X = e6
w:
	hh = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(dy)))
	dH = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	if dH == 0 {
		goto y
	}
	bJ = 0
	dI = dH
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	dJ = int32(uint32(dI-bJ)>>(uint(e7)%32)) + bJ
	dK = *(*int32)(unsafe.Add(a, uint32(bI+dJ<<3)))
	hi = base.B2i32(uint32(X) < uint32(dK))
	if uint32(X) < uint32(dK) {
		goto cs
	}
	Y = dJ + e7
ct:
	if uint32(X) < uint32(dK) {
		goto cu
	}
	dL = dI
cv:
	if uint32(Y) < uint32(dL) {
		bJ = Y
		dI = dL
		goto cr
	}
	if Y == 0 {
		goto y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bI+Y<<3-8)))
	hk = *(*int32)(unsafe.Add(a, uint32(bI+Y<<3-4)))
	dM = Y
	bK = hk + (X - hj)
cw:
	if uint32(dH) <= uint32(dM) {
		fa = bK
		goto cx
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bI+dM<<3+4)))
	if uint32(bK) < uint32(e8) {
		goto cy
	}
	e9 = e8
cz:
	fa = e9
cx:
	fb = fa
cA:
	fc = f + 62
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	Z = dx
	dN = fd
	aj = 0
	bL = fb
	bM = base.B2i32(fd != 8)
	bN = fc
	goto ax
bZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	dx = g2
	goto v
b1:
	ah = bB
	goto b2
b3:
	dp = dn
	goto b4
b5:
	bC = 0
	az = V
	goto t
b6:
	eX = az
	goto b7
u:
	dw = 0
	bF = v + g7
	goto cf
b9:
	w = bD
	goto ca
cb:
	du = ds
	goto cc
cg:
	e2 = bF
	goto ch
ci:
	hb = *(*int32)(unsafe.Add(a, uint32(f+32)))
	hc = *(*int32)(unsafe.Add(a, uint32(f+36)))
	fb = hc + hb
	goto cA
ck:
	ai = bG
	goto cl
cm:
	dG = dE
	goto cn
co:
	bH = 0
	aB = W
	goto x
cp:
	e6 = aB
	goto cq
y:
	dM = 0
	bK = X + hh
	goto cw
cs:
	Y = bJ
	goto ct
cu:
	dL = dJ
	goto cv
cy:
	e9 = bK
	goto cz
ay:
	if bM != 0 {
		dO = f
		dP = dN
		bR = bL
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 43
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16863943
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	bO = fe + 276
	bP = fe + 4
	bQ = bL - Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn7501(m, bP, bO, Z, bQ, 253, c)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		x = bO
		y = Z
		z = bP
		A = aj
		B = bQ
		C = bM
		D = bN
		E = r
		F = Q
		G = bz
		H = 6
		goto b
	}
	goto aB
aD:
	hq = dP + 1
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	bS = hr
	dQ = bR - Z
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn7818(m, bS, Z, dQ, 16863943, 43)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		x = bS
		y = Z
		z = dQ
		A = aj
		B = bR
		C = bM
		D = bN
		E = r
		F = Q
		G = bz
		H = 7
		goto b
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(ff+12))) = fh
	fi = 2
	goto aJ
aK:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
}
