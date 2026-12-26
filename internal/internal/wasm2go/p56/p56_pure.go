package p56

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p46"
	"unsafe"
)

func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, bX, b int32
	var S, d, e, aF, aG, aH, aI, bY, bZ, b0, b1, b2, b3, b4, j, b5 int32
	var b6, aJ, aK, aL, T, U, V, k, b7, aM, b8, aN, b9, ca, y, f int32
	var J, cb, K, cc, aO, cd, aP, ce, cf, cg, aQ, W, ch, ci, cj, ck int32
	var cl, aR, X, L, cm, cn, Y, aS, co, aj, cp, cq, cr, aT, ak, cs int32
	var aU, ct, cu, aV, Z, al, am, cv, cw, cx, aW, aX, aY, N, z, A int32
	var n, cy, aZ, cz, O, cA, cB, cC, cD, cE, B, cF, cG, cH, cI, cJ int32
	var cK, g, an, a0, ao, ap, aq, cL, cM, cN, cO, cP, cQ, cR, ar, cS int32
	var cT, aa, ab, C, cU, a1, cV, cW, as, cX, cY, a2, o, at, cZ, c0 int32
	var c1, a3, ac, a4, a5, c2, a6, c3, c4, c5, a7, a8, c6, c7, c8, c9 int32
	var a9, ba, bb, bc, da, db, dc, dd, de, df, D, dg, dh, di, dj, dk int32
	var bd, dl, be, bf, bg, ad, dm, dn, P, do, Q, dp, dq, dr, ds, dt int32
	var E, du, dv, dw, dx, dy, dz, h, au, bh, av, aw, ax, dA, dB, dC int32
	var dD, dE, dF, dG, ay, dH, dI, ae, af, F, dJ, bi, dK, dL, az, dM int32
	var dN, bj, p, aA, dO, dP, dQ, bk, ag, bl, bm, dR, bn, dS, dT, dU int32
	var bo, bp, dV, dW, dX, dY, bq, br, bs, bt, dZ, d0, d1, d2, d3, d4 int32
	var G, d5, d6, d7, d8, d9, aB, bu, H, R, ea, eb, bv, ec, ah, bw int32
	var bx, ed, by, ee, ef, eg, bz, aC, eh, ei, ej, ek, bA, bB, bC, bD int32
	var bE, bF, el, bG, bH, aD, bI, ai, bJ, bK, em, en, aE, eo, ep, eq int32
	var q, r, s, t, u, v, w, x, er, es, et, eu, ev, ew, l, ex int32
	var ey, ez int32
	I = 0
	bL = m.G1
	if bL == 2 {
		goto i
	}
	b = l0
	S = l1
	d = l2
	e = l3
	aF = I
	aG = I
	aH = I
	aI = I
j:
	bY = m.G1
	if bY == 2 {
		goto k
	}
	j = I
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	T = aF
	U = aG
	V = aH
	k = aI
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	y = T
	f = U
	J = V
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	K = S
r:
	cc = m.G1
	if K != 0 {
		goto s
	}
	aO = 1
t:
	if aO != 0 {
		goto u
	}
	W = y
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	X = K
	L = W
x:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto y
	}
	Y = base.B2i32(L != f)
z:
	if Y != 0 {
		goto A
	}
	aS = 1
B:
	if aS != 0 {
		goto C
	}
	ak = L
D:
	cs = m.G1
	if cs == 0 {
		goto E
	}
	Z = X
	al = ak
	am = Y
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	cx = m.G1
	if cx == 0 {
		goto I
	}
	N = Z
	z = e
	A = al
	n = am
J:
	cy = m.G1
	if N != 0 {
		goto K
	}
	aZ = 1
L:
	if aZ == 0 {
		H = N
		R = z
		goto b
	}
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	bf = N
P:
	bg = bf
	ad = z
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dm = m.G1
	if dm == 0 {
		goto R
	}
	P = bg
S:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	bu = ad
W:
	H = P
	R = bu
b:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto X
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = bv
	bw = base.B2i32(bv != ec)
Y:
	if bw != 0 {
		goto Z
	}
	bx = 1
aa:
	if bx != 0 {
		goto ab
	}
	aC = ah
ac:
	eh = m.G1
	if eh == 0 {
		goto ad
	}
ae:
	bA = b
	bB = H
	bC = aC
	bD = R
	bE = A
	bF = n
af:
	el = m.G1
	if el == 0 {
		goto ag
	}
	bG = bA
	bH = bB
	aD = bC
	bI = bD
	ai = bE
	bJ = f
	bK = bF
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	aE = bG
aj:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(j == 6) != 0 {
		goto ak
	}
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	m.StepsLeft = c
	return
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b = bQ
	S = bR
	d = bS
	e = bT
	aF = bU
	aG = bX
	aH = bV
	aI = bW
	goto j
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = x
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = v
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 32
	m.StepsLeft = c
	return
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto l
m:
	b6 = m.G0
	aJ = b6 - 16
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = aK
	U = base.B2i32(aL == 0)
	V = aL
	k = aJ
	goto n
o:
	if base.B2i32(U == 0)&base.B2i32(V <= T) != 0 {
		bG = b
		bH = S
		aD = d
		bI = e
		ai = T
		bJ = U
		bK = V
		goto ah
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM&32768 == 0 {
		goto an
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aN = b8
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = ca
	f = b9
	J = aN
	goto p
an:
	aN = int32(uint32(aM)>>16) & 15
	goto ao
q:
	if J != 0 {
		X = S
		L = y
		goto x
	}
	K = base.B2i32(1 < uint32(f-y))
	goto r
s:
	aO = cc
	goto t
u:
	cd = m.G1
	aP = 0
	if base.B2i32(cd == aP)|base.B2i32(j == aP) != 0 {
		goto ap
	}
aq:
	cf = m.G1
	if cf != 0 {
		goto ar
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = cg
as:
	W = aQ
	goto v
ap:
	m.StepsLeft = c - 1
	Fn85(m, b, 2)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = b
		r = K
		s = d
		t = e
		u = y
		v = f
		w = J
		x = 0
		goto a
	}
	goto aq
ar:
	aQ = y
	goto as
w:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = 32123
	*(*uint16)(unsafe.Add(a, uint32(W+ci))) = uint16(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck + 2
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = cl - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aR
	bA = aR
	bB = K
	bC = d
	bD = e
	bE = W
	bF = J
	goto af
y:
	Y = J
	goto z
A:
	aS = cm
	goto B
C:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto at
	}
au:
	cq = m.G1
	if cq != 0 {
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = cr
aw:
	ak = aT
	goto D
at:
	aj = 1
	m.StepsLeft = c - 1
	Fn85(m, b, aj)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == aj {
		q = b
		r = X
		s = d
		t = e
		u = L
		v = f
		w = Y
		x = aj
		goto a
	}
	goto au
av:
	aT = L
	goto aw
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = 123
	*(*uint8)(unsafe.Add(a, uint32(aU+ak))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = cu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	Z = k + 8
	al = aV
	am = aU
	goto F
G:
	m.StepsLeft = c - 1
	Fn1626(m, e, 93, Z)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = b
		r = Z
		s = d
		t = e
		u = al
		v = f
		w = am
		x = 2
		goto a
	}
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aX = aW - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = base.B2i32(aY == 0)
	z = aX
	A = aY
	n = aW
	goto J
K:
	aZ = cy
	goto L
M:
	O = 0
	cA = m.G1
	if cA == 2 {
		goto ax
	}
	g = b
	an = A
	a0 = O
	ao = O
	ap = O
	aq = O
ay:
	cL = m.G1
	if cL == 2 {
		goto az
	}
	ar = O
aA:
	cS = m.G1
	if cS == 0 {
		goto aB
	}
	ab = an
	C = a0
aC:
	cU = m.G1
	a1 = 0
	if base.B2i32(cU == a1)|base.B2i32(ar == a1) != 0 {
		goto aD
	}
	as = ap
aE:
	cX = m.G1
	if cX == 0 {
		goto aF
	}
	o = ab
	at = ao
aG:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto aH
	}
	if at != 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = a3
	a4 = base.B2i32(uint32(o) <= uint32(c1-a3))
aI:
	if a4 != 0 {
		goto aJ
	}
	a5 = 1
aK:
	if a5 != 0 {
		goto aL
	}
	a8 = ac
aM:
	c6 = m.G1
	if c6 == 0 {
		goto aN
	}
c:
	c9 = m.G1
	if c9 == 0 {
		goto aO
	}
d:
	dj = m.G1
	if dj == 1 {
		q = b
		r = N
		s = d
		t = z
		u = A
		v = f
		w = n
		x = 3
		goto a
	}
	goto N
ax:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = cF
	an = cK
	a0 = cG
	ao = cH
	ap = cI
	aq = cJ
	goto ay
e:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bc
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aq
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	goto d
az:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ar = cR
	goto aA
aB:
	cT = m.G0
	aa = cT - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = an
	ab = aa + 12
	C = aa
	goto aC
aD:
	m.StepsLeft = c - 1
	cV = Fn4055(m, ab)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a9 = ab
		ba = ao
		bb = ap
		bc = 0
		goto e
	}
	as = cV
	goto aE
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	o = a2
	at = base.B2i32(a2 == 0)
	goto aG
aH:
	ac = at
	a4 = aq
	goto aI
aJ:
	a5 = cZ
	goto aK
aL:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ar == 1) != 0 {
		goto aP
	}
aQ:
	c4 = m.G1
	if c4 != 0 {
		goto aR
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = c5
aS:
	a8 = a7
	goto aM
aP:
	m.StepsLeft = c - 1
	Fn85(m, g, o)
	a = m.M
	c = m.StepsLeft
	a6 = 1
	c3 = m.G1
	if c3 == a6 {
		a9 = o
		ba = ac
		bb = as
		bc = a6
		goto e
	}
	goto aQ
aR:
	a7 = ac
	goto aS
aN:
	if o != 0 {
		goto aT
	}
aU:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c8 + o
	goto c
aT:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, c7+a8, as, o)
	goto aU
aO:
	m.G0 = C + 16
	goto d
O:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(bd == 0)
	if bd == 0 {
		H = dl
		R = z
		goto b
	}
	be = base.B2i32(n < 2)
	if n < 2 {
		H = be
		R = z
		goto b
	}
	bf = be
	goto P
R:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	P = dn
	goto S
T:
	Q = 0
	dp = m.G1
	if dp == 2 {
		goto aV
	}
	h = b
	au = P
	bh = Q
	av = Q
	aw = Q
	ax = Q
aW:
	dA = m.G1
	if dA == 2 {
		goto aX
	}
	ay = Q
aY:
	dH = m.G1
	if dH == 0 {
		goto aZ
	}
	af = au
	F = bh
a0:
	dJ = m.G1
	bi = 0
	if base.B2i32(dJ == bi)|base.B2i32(ay == bi) != 0 {
		goto a1
	}
	az = aw
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	p = af
	aA = av
a4:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto a5
	}
	if aA != 0 {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = bk
	bl = base.B2i32(uint32(p) <= uint32(dQ-bk))
a6:
	if bl != 0 {
		goto a7
	}
	bm = 1
a8:
	if bm != 0 {
		goto a9
	}
	bp = ag
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
f:
	dY = m.G1
	if dY == 0 {
		goto bc
	}
g:
	d8 = m.G1
	if d8 == 1 {
		q = b
		r = P
		s = d
		t = ad
		u = A
		v = f
		w = n
		x = 4
		goto a
	}
	goto U
aV:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	dv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = du
	au = dz
	bh = dv
	av = dw
	aw = dx
	ax = dy
	goto aW
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bt
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ax
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	goto g
aX:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ay = dG
	goto aY
aZ:
	dI = m.G0
	ae = dI - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = au
	af = ae + 12
	F = ae
	goto a0
a1:
	m.StepsLeft = c - 1
	dK = Fn4055(m, af)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bq = af
		br = av
		bs = aw
		bt = 0
		goto h
	}
	az = dK
	goto a2
a3:
	dN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	p = bj
	aA = base.B2i32(bj == 0)
	goto a4
a5:
	ag = aA
	bl = ax
	goto a6
a7:
	bm = dO
	goto a8
a9:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ay == 1) != 0 {
		goto bd
	}
be:
	dT = m.G1
	if dT != 0 {
		goto bf
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = dU
bg:
	bp = bo
	goto ba
bd:
	m.StepsLeft = c - 1
	Fn85(m, h, p)
	a = m.M
	c = m.StepsLeft
	bn = 1
	dS = m.G1
	if dS == bn {
		bq = p
		br = ag
		bs = az
		bt = bn
		goto h
	}
	goto be
bf:
	bo = ag
	goto bg
bb:
	if p != 0 {
		goto bh
	}
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dX + p
	goto f
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, dW+bp, az, p)
	goto bi
bc:
	m.G0 = F + 16
	goto g
V:
	aB = ad - 1
	if aB != 0 {
		bg = P
		ad = aB
		goto Q
	}
	bu = aB
	goto W
X:
	ah = d
	bw = H
	goto Y
Z:
	bx = ea
	goto aa
ab:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 5) != 0 {
		goto bj
	}
bk:
	ef = m.G1
	if ef != 0 {
		goto bl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = eg
bm:
	aC = bz
	goto ac
bj:
	by = 1
	m.StepsLeft = c - 1
	Fn85(m, b, by)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == by {
		q = b
		r = H
		s = ah
		t = R
		u = A
		v = f
		w = n
		x = 5
		goto a
	}
	goto bk
bl:
	bz = ah
	goto bm
ad:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = 125
	*(*uint8)(unsafe.Add(a, uint32(aC+ei))) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek + 1
	goto ae
ag:
	m.G0 = k + 16
	m.StepsLeft = c
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = ai
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	aE = en
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn1016(m, aE, 16813875, k)
	a = m.M
	c = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		q = aE
		r = bH
		s = aD
		t = bI
		u = ai
		v = bJ
		w = bK
		x = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cG, cH, cI, cJ, cK, h, cL, cM, cN, cO, cP, cQ, cR, cS, G int32
	var H, u, I, J, K, L, v, cT, cU, cV, cW, cX, cY, cZ, g, c0 int32
	var c1, c2, bq, c3, br, bs, bt, bu, x, N, y, e, O, bv, z, c4 int32
	var bw, c5, c6, bx, c7, ah, c8, by, c9, da, ax, db, P, dc, dd, ay int32
	var de, az, df, dg, dh, di, dj, aA, dk, dl, dm, Q, bz, bA, dn, do int32
	var dp, dq, dr, ds, dt, aB, du, dv, dw, ai, aC, dx, bB, dy, dz, c int32
	var dA, dB, dC, bC, dD, dE, bD, bE, aD, bF, dF, bG, bH, bI, bJ, dG int32
	var dH, dI, dJ, dK, dL, aE, dM, dN, dO, bK, bL, dP, aF, dQ, aG, aH int32
	var dR, aj, aI, aJ, aK, aL, aM, aN, dS, bM, dT, dU, bN, ak, R, aO int32
	var aP, aQ, bO, dV, dW, dX, dY, dZ, al, A, d0, bP, d1, S, d2, d3 int32
	var d4, d5, d6, T, d7, d8, d9, ea, eb, am, U, bQ, bR, bS, ec, ed int32
	var ee, ef, eg, eh, ei, aR, ej, ek, bT, el, em, i, aS, en, eo, ep int32
	var an, aT, eq, bU, bV, er, es, aU, et, eu, ev, aV, aW, aX, ew, aY int32
	var ex, ey, ez, bW, bX, bY, bZ, eA, eB, eC, eD, eE, eF, V, eG, eH int32
	var eI, eJ, eK, b0, b1, b2, b3, B, W, C, f, X, b4, D, eL, b5 int32
	var eM, eN, b6, eO, ao, eP, ap, eQ, eR, eS, eT, eU, Y, eV, eW, eX int32
	var eY, eZ, Z, aa, b7, b8, b9, e0, e1, e2, e3, e4, e5, e6, aZ, e7 int32
	var e8, ca, aq, ar, ab, e9, cb, fa, cc, fb, fc, ac, fd, a0, fe, ff int32
	var a1, fg, fh, cd, a2, fi, ce, cf, cg, fj, ch, ci, cj, fk, fl, fm int32
	var fn, fo, fp, ad, fq, fr, fs, ck, ft, a3, fu, ae, fv, fw, a4, fx int32
	var a5, fy, fz, fA, fB, fC, a6, fD, fE, fF, af, cl, cm, fG, fH, fI int32
	var fJ, fK, fL, fM, a7, fN, fO, fP, as, a8, fQ, cn, fR, fS, d, fT int32
	var fU, fV, co, fW, fX, cp, cq, a9, cr, fY, cs, ct, cu, cv, fZ, f0 int32
	var f1, f2, f3, f4, ba, f5, f6, f7, cw, f8, bb, f9, bc, bd, ga, cx int32
	var be, at, bf, bg, bh, bi, bj, gb, gc, gd, cy, ge, gf, cz, au, gg int32
	var gh, gi, av, gj, ag, gk, gl, gm, gn, gp, E, gq, gr, gs, gt, gu int32
	var gv, aw, bk, bl, bm, bn, cA, gw, gx, gy, gz, gA, gB, gC, cB, gD int32
	var gE, bo, gF, cC, gG, gH, cD, gI, gJ, gK, gL, gM, gN, gO, F, gP int32
	var gQ, gR, cE, gS, cF, bp, gT, j, k, l, n, o, p, q, r, s int32
	var gU, gV, gW, gX, gY, gZ, t, g0, g1, g2 int32
	_ = ex
	w = 0
	cG = m.G1
	if cG == 2 {
		goto o
	}
	G = l0
	H = l1
	u = l2
	I = w
	J = w
	K = w
	L = w
	v = w
p:
	cT = m.G1
	if cT == 2 {
		goto q
	}
	g = w
r:
	c0 = m.G1
	if c0 == 0 {
		goto s
	}
	bs = G
	bt = H
	bu = J
	x = K
	N = L
t:
	y = bs
	e = bt
	O = u
	bv = I
	z = bu
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	ah = bv
w:
	c8 = m.G1
	by = 0
	if base.B2i32(c8 == by)|base.B2i32(g == by) != 0 {
		goto x
	}
	ax = ah
y:
	db = m.G1
	if db != 0 {
		goto z
	}
	P = base.B2i32(ax&-3 == 0)
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	ay = O
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aF = y
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	aG = aF
	aH = ay
G:
	dR = m.G1
	if dR == 0 {
		goto H
	}
	aj = aG
	aI = e
	aJ = aH
	aK = P
	aL = z
	aM = x
	aN = N
I:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	bN = aj
	ak = aI
	R = aJ
	aO = aK
	aP = aL
	aQ = aM
	bO = aN
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	al = bN
	A = bO
O:
	d0 = m.G1
	if al != 0 {
		goto P
	}
	bP = 1
Q:
	if bP != 0 {
		goto R
	}
S:
	eK = m.G1
	if eK == 0 {
		goto T
	}
	b1 = al
	b2 = ak
	b3 = aP
	B = aQ
	W = v
U:
	C = b1
	f = b2
	X = R
	b4 = aO
	D = b3
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto W
	}
	ao = b4
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	a3 = ao
Z:
	fu = m.G1
	if fu != 0 {
		goto aa
	}
	ae = base.B2i32(a3 == 0)
ab:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
	a4 = X
ad:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	bb = C
af:
	f9 = m.G1
	if f9 == 0 {
		goto ag
	}
	bc = bb
	bd = a4
ah:
	ga = m.G1
	if ga == 0 {
		goto ai
	}
	cx = bc
	be = f
	at = bd
	bf = ae
	bg = D
	bh = B
	bi = A
	bj = W
aj:
	gb = m.G1
	if gb == 0 {
		goto ak
	}
	au = cx
al:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	av = au
an:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
	cF = av
ap:
	bp = cF
b:
	gT = m.G1
	if gT == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = cL
	H = cS
	u = cM
	I = cN
	J = cO
	K = cP
	L = cQ
	v = cR
	goto p
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = s
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 32
	m.StepsLeft = b
	return 0
q:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	g = cZ
	goto r
s:
	switch G {
	case 0:
	case 1:
		bN = G
		ak = H
		R = u
		aO = I
		aP = J
		aQ = K
		bO = L
		goto M
	default:
		aj = G
		aI = H
		aJ = u
		aK = I
		aL = J
		aM = K
		aN = L
		goto I
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	m.StepsLeft = b - 1
	bq = Fn4896(m, c2)
	a = m.M
	b = m.StepsLeft
	c3 = base.B2i32(base.B2i32(bq != 0) == 0)
	if base.B2i32(bq != 0) == 0 {
		cx = c3
		be = H
		at = u
		bf = I
		bg = J
		bh = K
		bi = L
		bj = v
		goto aj
	}
	br = 0
	bs = 1
	bt = br
	bu = br
	x = u + 8
	N = u + 16
	goto t
v:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if bw&8192 == 0 {
		goto ar
	}
	if e < int32(uint32(bw)>>15)&127 {
		bx = x
		goto c
	}
	m.StepsLeft = b
	return 2
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(bx+z)))
	ah = c7
	goto w
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	bx = c6
	goto c
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e < c5 {
		goto as
	}
	m.StepsLeft = b
	return 2
x:
	m.StepsLeft = b - 1
	c9 = Fn5057(m, ah)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = y
		k = e
		l = O
		n = ah
		o = z
		p = x
		q = N
		r = v
		s = 0
		goto a
	}
	ax = c9
	goto y
z:
	P = ax
	goto A
B:
	if P != 0 {
		aG = y
		aH = O
		goto G
	}
	dd = base.B2i32(0 <= e+1073741824)
	if 0 <= e+1073741824 {
		bp = y
		goto b
	}
	ay = dd
	goto C
D:
	az = 0
	df = m.G1
	if df == 2 {
		goto at
	}
	Q = e
	bz = az
	bA = az
au:
	dn = m.G1
	if dn == 2 {
		goto av
	}
	aB = az
aw:
	du = m.G1
	if du == 0 {
		goto ax
	}
	ai = bz
	aC = bA
ay:
	dx = m.G1
	bB = 0
	if base.B2i32(dx == bB)|base.B2i32(aB == bB) != 0 {
		goto az
	}
	c = ai
aA:
	dA = m.G1
	if dA == 0 {
		goto aB
	}
aC:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aB == 1) != 0 {
		goto aD
	}
aE:
	dE = m.G1
	if dE == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = 1
	dP = m.G1
	if dP == bL {
		j = y
		k = e
		l = ay
		n = P
		o = z
		p = x
		q = N
		r = v
		s = bL
		goto a
	}
	aF = bK
	goto E
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	dl = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Q = dk
	bz = dm
	bA = dl
	goto au
e:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bJ
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bK = 0
	goto d
av:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aB = dt
	goto aw
ax:
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = dw
	aC = dv
	goto ay
az:
	m.StepsLeft = b - 1
	dy = Fn1440(m, ai, aC, 10, 20)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bI = ai
		bJ = 0
		goto e
	}
	c = dy
	goto aA
aB:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dB&-253953 | 57344
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dD = m.G1
	if dD == bC {
		bI = c
		bJ = bC
		goto e
	}
	goto aE
aF:
	bD = Q >> 31
	bE = bD ^ Q - bD
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&16384 != 0 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bE
	bG = aD
	bH = 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bH
	if Q < 0 {
		goto aI
	}
aJ:
	bK = c
	goto d
aG:
	bF = aD&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	bG = bF
	bH = bE
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = bG & -8193
	goto aJ
F:
	m.StepsLeft = b
	return aF
H:
	y = aG + 2
	e = e + 1
	O = aH
	bv = P
	z = z + 4
	goto u
J:
	bM = 1
	m.StepsLeft = b - 1
	Fn4903(m, aj, 0, bM)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bM {
		j = aj
		k = aI
		l = aJ
		n = aK
		o = aL
		p = aM
		q = aN
		r = v
		s = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	m.StepsLeft = b - 1
	dZ = Fn4896(m, dY)
	a = m.M
	b = m.StepsLeft
	al = base.B2i32(base.B2i32(dZ != 0) == 0)
	A = dW
	goto O
P:
	bP = d0
	goto Q
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 3) != 0 {
		goto aK
	}
aL:
	goto S
aK:
	S = 0
	d2 = m.G1
	if d2 == 2 {
		goto aM
	}
	am = 16857708
	U = S
	bQ = S
	bR = S
	bS = S
aN:
	ec = m.G1
	if ec == 2 {
		goto aO
	}
	aR = S
aP:
	ej = m.G1
	if ej == 0 {
		goto aQ
	}
	i = bQ
	aS = bR
aR:
	en = m.G1
	if en == 0 {
		goto aS
	}
	an = aS
	aT = bS
aT:
	eq = m.G1
	bU = 0
	if base.B2i32(eq == bU)|base.B2i32(aR == bU) != 0 {
		goto aU
	}
	aU = U
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	aV = am
	aW = aU
	aX = an
aX:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aR == 1) != 0 {
		goto aY
	}
f:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
g:
	eJ = m.G1
	if eJ == 1 {
		j = al
		k = ak
		l = R
		n = aO
		o = aP
		p = aQ
		q = A
		r = v
		s = 3
		goto a
	}
	goto aL
aM:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	am = d7
	U = eb
	bQ = d8
	bR = d9
	bS = ea
	goto aN
h:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bZ
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aT
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 20
	goto g
aO:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aR = ei
	goto aP
aQ:
	ek = m.G0
	bT = ek - 16
	m.G0 = bT
	m.StepsLeft = b - 1
	el = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	i = bT
	aS = base.B2i32(em == 2)
	goto aR
aS:
	if aS != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	m.StepsLeft = b - 1
	eo = Fn5106(m, i+8)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = eo
	aT = ep
	goto aT
aU:
	bV = 0
	m.StepsLeft = b - 1
	er = Fn1023(m, bV, an, aT, am, U)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bW = am
		bX = U
		bY = an
		bZ = bV
		goto h
	}
	aU = er
	goto aV
aW:
	eu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aU
	ev = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = eu
	aW = ev
	aX = i + 12
	goto aX
aY:
	aY = 1
	m.StepsLeft = b - 1
	ex = Fn5004(m, aV, aW, aY, aX)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == aY {
		bW = aV
		bX = aW
		bY = aX
		bZ = aY
		goto h
	}
	goto f
aZ:
	m.G0 = i + 16
	goto g
T:
	b0 = 0
	b1 = 1
	b2 = b0
	b3 = b0
	B = R + 8
	W = R + 16
	goto U
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5&8192 == 0 {
		goto a0
	}
	if uint32(f) < uint32(int32(uint32(b5)>>15)&127) {
		b6 = B
		goto i
	}
	m.StepsLeft = b
	return 2
i:
	eO = *(*int32)(unsafe.Add(a, uint32(b6+D)))
	ao = eO
	goto X
a1:
	eN = *(*int32)(unsafe.Add(a, uint32(W)))
	b6 = eN
	goto i
a0:
	eM = *(*int32)(unsafe.Add(a, uint32(B)))
	if f < eM {
		goto a1
	}
	m.StepsLeft = b
	return 2
Y:
	ap = 0
	eQ = m.G1
	if eQ == 2 {
		goto a2
	}
	Z = ao
	aa = A
	b7 = ap
	b8 = ap
	b9 = ap
a3:
	e0 = m.G1
	if e0 == 2 {
		goto a4
	}
	aZ = ap
a5:
	e7 = m.G1
	if e7 == 0 {
		goto a6
	}
	aq = b7
	ar = b8
	ab = b9
a7:
	e9 = m.G1
	if ar != 0 {
		goto a8
	}
	cb = 1
a9:
	if cb != 0 {
		goto ba
	}
	cg = aq
bb:
	fj = m.G1
	if fj == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		j = C
		k = f
		l = X
		n = ao
		o = D
		p = B
		q = A
		r = W
		s = 4
		goto a
	}
	a3 = ck
	goto Z
a2:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(Y)))
	eW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = eV
	aa = eZ
	b7 = eW
	b8 = eX
	b9 = eY
	goto a3
k:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cj
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ab
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	ck = 0
	goto j
a4:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aZ = e6
	goto a5
a6:
	e8 = m.G0
	ca = e8 - 16
	m.G0 = ca
	aq = 6
	ar = base.B2i32(Z == aa)
	ab = ca
	goto a7
a8:
	cb = e9
	goto a9
ba:
	fa = m.G1
	cc = 0
	if base.B2i32(fa == cc)|base.B2i32(aZ == cc) != 0 {
		goto bd
	}
	ac = aq
be:
	fd = m.G1
	if fd != 0 {
		goto bf
	}
	a0 = base.B2i32(ac != 10)
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
bi:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aZ == 1) != 0 {
		goto bj
	}
	cd = ac
bk:
	a2 = cd
bl:
	fi = m.G1
	if fi != 0 {
		goto bm
	}
	if a2&-3 != 0 {
		goto bn
	}
	ce = 0
bo:
	cf = ce
bp:
	cg = cf
	goto bb
bd:
	m.StepsLeft = b - 1
	fb = Fn4917(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		ch = aq
		ci = ar
		cj = 0
		goto k
	}
	ac = fb
	goto be
bf:
	a0 = ar
	goto bg
bh:
	if a0 != 0 {
		a2 = ac
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	goto bi
bj:
	a1 = 1
	m.StepsLeft = b - 1
	fg = Fn5050(m, Z, 140, a1, ab)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == a1 {
		ch = ac
		ci = a0
		cj = a1
		goto k
	}
	cd = fg
	goto bk
bm:
	cf = a2
	goto bp
bn:
	ce = 6
	goto bo
bc:
	m.G0 = ab + 16
	ck = cg
	goto j
aa:
	ae = a3
	goto ab
ac:
	if ae != 0 {
		bc = C
		bd = X
		goto ah
	}
	fw = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		bp = C
		goto b
	}
	a4 = fw
	goto ad
ae:
	a5 = 0
	fy = m.G1
	if fy == 2 {
		goto bq
	}
	af = f
	cl = a5
	cm = a5
br:
	fG = m.G1
	if fG == 2 {
		goto bs
	}
	a7 = a5
bt:
	fN = m.G1
	if fN == 0 {
		goto bu
	}
	as = cl
	a8 = cm
bv:
	fQ = m.G1
	cn = 0
	if base.B2i32(fQ == cn)|base.B2i32(a7 == cn) != 0 {
		goto bw
	}
	d = as
bx:
	fT = m.G1
	if fT == 0 {
		goto by
	}
bz:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(a7 == 1) != 0 {
		goto bA
	}
bB:
	fX = m.G1
	if fX == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f8 = m.G1
	if f8 == 1 {
		j = C
		k = f
		l = a4
		n = ae
		o = D
		p = B
		q = A
		r = W
		s = 5
		goto a
	}
	bb = cw
	goto af
bq:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(a6)))
	fE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	af = fD
	cl = fF
	cm = fE
	goto br
m:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cv
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = af
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 12
	cw = 0
	goto l
bs:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a7 = fM
	goto bt
bu:
	fO = *(*int32)(unsafe.Add(a, _consts[2]))
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	as = fP
	a8 = fO
	goto bv
bw:
	m.StepsLeft = b - 1
	fR = Fn1440(m, as, a8, 10, 20)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		cu = as
		cv = 0
		goto m
	}
	d = fR
	goto bx
by:
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fU&-253953 | 57344
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	co = 1
	fW = m.G1
	if fW == co {
		cu = d
		cv = co
		goto m
	}
	goto bB
bC:
	cp = af >> 31
	cq = cp ^ af - cp
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&16384 != 0 {
		goto bD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cq
	cs = a9
	ct = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ct
	if af < 0 {
		goto bF
	}
bG:
	cw = d
	goto l
bD:
	cr = a9&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = cr
	ct = cq
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = cs & -8193
	goto bG
ag:
	m.StepsLeft = b
	return bb
ai:
	C = bc + 2
	f = f + 1
	X = bd
	b4 = ae
	D = D + 4
	goto V
ak:
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+8)))
	m.StepsLeft = b - 1
	cy = Fn4907(m, gd)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto bH
	}
	cz = 0
bI:
	au = cz
	goto al
bH:
	ge = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+20)))
	cz = gf
	goto bI
am:
	m.StepsLeft = b - 1
	gh = Fn4347(m, au)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		j = au
		k = be
		l = at
		n = bf
		o = bg
		p = bh
		q = bi
		r = bj
		s = 6
		goto a
	}
	av = gh
	goto an
ao:
	ag = 0
	gk = m.G1
	if gk == 2 {
		goto bJ
	}
	aw = at
	bk = av
	bl = ag
	bm = ag
	bn = ag
	cA = ag
bK:
	gw = m.G1
	if gw == 2 {
		goto bL
	}
	cB = ag
bM:
	gD = m.G1
	if gD == 0 {
		goto bN
	}
	bo = cA
bO:
	gF = m.G1
	cC = 0
	if base.B2i32(gF == cC)|base.B2i32(cB == cC) != 0 {
		goto bP
	}
	cD = aw
bQ:
	gI = m.G1
	if gI == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		j = av
		k = be
		l = at
		n = bf
		o = bg
		p = bh
		q = bi
		r = bj
		s = 7
		goto a
	}
	cF = cE
	goto ap
bJ:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 24
	gp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(E)))
	gr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aw = gq
	bk = gr
	bl = gs
	bm = gt
	bn = gu
	cA = gv
	goto bK
bS:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bo
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 24
	cE = 0
	goto n
bL:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cB = gC
	goto bM
bN:
	m.StepsLeft = b - 1
	gE = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	bo = gE
	goto bO
bP:
	m.StepsLeft = b - 1
	gG = Fn869(m, aw, bk, bl, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bS
	}
	cD = gG
	goto bQ
bR:
	cE = cD
	goto n
aq:
	m.StepsLeft = b
	return bp
}
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, o, d, c int32
	var aM, V, aN, bt, bu, bv, bw, bx, by, bz, e, bA, bB, aO, D, s int32
	var bC, E, W, F, G, bD, aP, an, bE, aQ, H, bF, bG, bH, bI, bJ int32
	var I, bK, bL, bM, bN, bO, f, aR, aS, ao, ap, bP, bQ, bR, bS, bT int32
	var bU, bV, X, bW, aT, Y, Z, bX, aU, bY, aV, bZ, b0, p, b1, aa int32
	var aq, ab, ac, b2, aW, aX, ad, ae, b3, aY, b4, b5, aZ, b6, a0, ar int32
	var b7, b8, a1, b9, a2, a3, as, at, ca, cb, cc, cd, a4, t, ce, au int32
	var av, aw, ax, ay, cf, cg, ch, ci, cj, ck, J, cl, cm, cn, co, af int32
	var cp, a5, ag, v, g, cq, ah, cr, cs, ct, a6, cu, a7, K, cv, a8 int32
	var ai, q, cw, L, cx, cy, cz, az, cA, N, aj, cB, cC, cD, O, cE int32
	var cF, cG, aA, cH, aB, aC, h, cI, a9, cJ, ba, ak, w, r, cK, cL int32
	var cM, P, cN, cO, cP, al, Q, cQ, cR, cS, aD, cT, bb, aE, aF, cU int32
	var aG, aH, aI, cV, cW, cX, bc, aJ, aK, am, cY, cZ, c0, bd, x, R int32
	var S, T, c1, y, z, A, B, c2, c3, c4, aL, be, bf, bg, c5, bh int32
	var c6, c7, i, j, k, l, n, c8, c9, da, db, dc, dd, C, de, df int32
	var dg int32
	U = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	o = l0
	d = l1
	c = l2
	aM = U
	V = U
	aN = U
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	e = U
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	D = aM
	s = aN
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	F = D
	G = V
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	an = F
q:
	bE = m.G1
	aQ = 0
	if base.B2i32(bE == aQ)|base.B2i32(e == aQ) != 0 {
		goto r
	}
s:
	af = an
f:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ag = o
	v = af
	g = G
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	ah = ag
w:
	cr = m.G1
	if cr|ah != 0 {
		goto x
	}
	K = v >> 1
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	ai = d
	q = v
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	L = ai
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	az = K
E:
	cA = m.G1
	if cA == 0 {
		x = az
		R = L
		S = q
		T = g
		goto c
	}
	N = az
	aj = L
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	O = aj
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aA = N
J:
	cH = m.G1
	if cH == 0 {
		x = aA
		R = O
		S = q
		T = g
		goto c
	}
	aB = aA
	aC = O
	h = q
K:
	cI = m.G1
	if cI == 0 {
		goto L
	}
	ak = aB
	w = aC
	r = g
M:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	P = ak
O:
	cN = m.G1
	if cN == 0 {
		goto P
	}
	al = P
	Q = w
Q:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	aD = al
S:
	cT = m.G1
	if cT == 0 {
		x = aD
		R = Q
		S = h
		T = r
		goto c
	}
	bb = aD
	aE = Q
	aF = r
T:
	cU = m.G1
	if cU == 0 {
		aJ = aE
		aK = aF
		am = h >> 1
		goto U
	}
	aG = bb
	aH = aE
	aI = aF
V:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	bc = aG
X:
	aJ = aH
	aK = aI
	am = bc
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
	bd = am
Z:
	x = bd
	R = aJ
	S = h
	T = aK
c:
	c1 = m.G1
	if c1 == 0 {
		goto aa
	}
	y = x
	z = R
	A = S
	B = T
d:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 9) != 0 {
		goto ab
	}
ac:
	c4 = m.G1
	if c4 == 0 {
		goto ad
	}
	aL = y
	be = z
	bf = A
	bg = B
ae:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 10) != 0 {
		goto af
	}
ag:
	c7 = m.G1
	if c7 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = bn
	d = bs
	c = bo
	aM = bp
	V = bq
	aN = br
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = n
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = s
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	e = bz
	goto k
l:
	bB = m.G0
	aO = bB - 16
	m.G0 = aO
	D = base.B2i32(c == 0)
	s = aO
	goto m
n:
	if D != 0 {
		y = o
		z = d
		A = D
		B = V
		goto d
	}
	if c&3 != 0 {
		y = o
		z = d
		A = D
		B = V
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	W = E & 31
	if W == 27 {
		y = o
		z = d
		A = E
		B = W
		goto d
	}
	if E&2048 != 0 {
		y = o
		z = d
		A = E
		B = W
		goto d
	}
	F = E
	G = base.B2i32(W != 5)
	goto o
p:
	if G != 0 {
		af = F
		goto f
	}
	aP = base.B2i32(F&49152 == 0)
	if F&49152 == 0 {
		af = aP
		goto f
	}
	an = aP
	goto q
r:
	H = 0
	bF = m.G1
	if bF == 2 {
		goto ai
	}
	f = c
	aR = H
	aS = H
	ao = H
	ap = H
aj:
	bP = m.G1
	if bP == 2 {
		goto ak
	}
	X = H
al:
	bW = m.G1
	if bW == 0 {
		goto am
	}
	Y = aR
	Z = aS
an:
	bX = m.G1
	if Z != 0 {
		goto ao
	}
	aU = 1
ap:
	if aU == 0 {
		t = Y
		goto b
	}
	bY = m.G1
	aV = 0
	if base.B2i32(bY == aV)|base.B2i32(X == aV) != 0 {
		goto aq
	}
ar:
	b0 = m.G1
	if b0 == 0 {
		goto as
	}
	aa = Y
	aq = Z
	ab = ao
	ac = ap
at:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	ad = aa
	ae = aq
av:
	b3 = m.G1
	if ae != 0 {
		goto aw
	}
	aY = 1
ax:
	if aY != 0 {
		goto ay
	}
	ar = ad
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	a2 = ar
	a3 = ae
aB:
	as = a2
	at = a3
aC:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(X == 2) != 0 {
		goto aD
	}
aE:
	cc = m.G1
	if cc == 0 {
		goto aF
	}
	a4 = as
aG:
	t = a4
b:
	ce = m.G1
	if ce == 0 {
		goto aH
	}
g:
	co = m.G1
	if co == 1 {
		i = o
		j = d
		k = an
		l = G
		n = 0
		goto a
	}
	goto s
ai:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	bL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = bK
	aR = bO
	aS = bL
	ao = bN
	ap = bM
	goto aj
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aw
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	goto g
ak:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	X = bV
	goto al
am:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = aT
	Z = base.B2i32(aT&1074321408 == 0)
	goto an
ao:
	aU = bX
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3983(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		au = Y
		av = Z
		aw = ao
		ax = ap
		ay = 0
		goto e
	}
	goto ar
as:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p&8192 == 0 {
		t = p
		goto b
	}
	if p&1073745920 == 0 {
		t = p
		goto b
	}
	if f == 0 {
		t = p
		goto b
	}
	if f&3 != 0 {
		t = p
		goto b
	}
	if p&31 == 27 {
		t = p
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aa = p
	aq = 1
	ab = base.B2i32(uint32(p&532676608) < 12582912)
	ac = b1
	goto at
au:
	if ab != 0 {
		as = aa
		at = aq
		goto aC
	}
	aW = 127
	aX = int32(uint32(aa)>>22) & aW
	ad = aX
	ae = base.B2i32(aX != aW)
	goto av
aw:
	aY = b3
	goto ax
ay:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(X == 1) != 0 {
		goto aI
	}
	a0 = ad
aJ:
	ar = a0
	goto az
aI:
	m.StepsLeft = b - 1
	b5 = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	b6 = m.G1
	if b6 == aZ {
		au = ad
		av = ae
		aw = ab
		ax = ac
		ay = aZ
		goto e
	}
	a0 = b5
	goto aJ
aA:
	m.StepsLeft = b - 1
	b8 = Fn611(m, ar)
	a = m.M
	b = m.StepsLeft
	a1 = b8 + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	a3 = b9
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn3975(m, f, ac, 0, at)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		au = as
		av = at
		aw = ab
		ax = ac
		ay = 2
		goto e
	}
	goto aE
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = cd
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(f))) = t & -3145729
	goto g
t:
	if uint32(o-3) <= 4294967293 {
		aL = o
		be = d
		bf = af
		bg = G
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = base.B2i32(o != 2)
	v = a5
	g = a5 & 1
	goto u
v:
	if ag != 0 {
		aB = ag
		aC = d
		h = v
		goto K
	}
	ah = base.B2i32(g == 0)
	goto w
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 1) != 0 {
		goto aK
	}
	a7 = ah
aL:
	K = a7
	goto y
aK:
	m.StepsLeft = b - 1
	ct = Fn2657(m, v)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cu = m.G1
	if cu == a6 {
		i = ah
		j = d
		k = v
		l = g
		n = a6
		goto a
	}
	a7 = ct
	goto aL
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = a8
	q = base.B2i32(a8&1 == 0)
	goto A
B:
	if q != 0 {
		N = K
		aj = ai
		goto F
	}
	L = ai >> 1
	goto C
D:
	m.StepsLeft = b - 1
	cy = Fn323(m, c, K, L)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = K
		j = L
		k = q
		l = g
		n = 2
		goto a
	}
	az = cy
	goto E
G:
	m.StepsLeft = b - 1
	cC = Fn2657(m, aj)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = N
		j = aj
		k = q
		l = g
		n = 3
		goto a
	}
	O = cC
	goto H
I:
	m.StepsLeft = b - 1
	cF = Fn323(m, c, N, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		i = N
		j = O
		k = q
		l = g
		n = 4
		goto a
	}
	aA = cF
	goto J
L:
	if g != 0 {
		bb = aB
		aE = aC
		aF = g
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&8192 != 0 {
		goto aM
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ba = cJ
aN:
	ak = ba
	w = s + 12
	r = s + 8
	goto M
aM:
	ba = int32(uint32(a9)>>15) & 127
	goto aN
N:
	m.StepsLeft = b - 1
	cL = Fn3267(m, h, w, r, ak, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = ak
		j = w
		k = h
		l = r
		n = 5
		goto a
	}
	P = cL
	goto O
P:
	switch P - 2 {
	case 0:
		x = P
		R = w
		S = h
		T = r
		goto c
	default:
		aG = P
		aH = w
		aI = r
		goto V
	case 4:
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	al = cP
	Q = cO
	goto Q
R:
	m.StepsLeft = b - 1
	cR = Fn323(m, c, al, Q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = al
		j = Q
		k = h
		l = r
		n = 6
		goto a
	}
	aD = cR
	goto S
W:
	m.StepsLeft = b - 1
	cW = Fn2657(m, h)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = aG
		j = aH
		k = h
		l = aI
		n = 7
		goto a
	}
	bc = cW
	goto X
Y:
	m.StepsLeft = b - 1
	cZ = Fn221(m, c, am)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = am
		j = aJ
		k = h
		l = aK
		n = 8
		goto a
	}
	bd = cZ
	goto Z
aa:
	m.G0 = s + 16
	m.StepsLeft = b
	return x
ab:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = y
		j = z
		k = A
		l = B
		n = 9
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bh = 1
	m.StepsLeft = b - 1
	Fn4903(m, aL, bh, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == bh {
		i = aL
		j = be
		k = bf
		l = bg
		n = 10
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bn, bo, bp, bq, br, d, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var k, j, c, ae, aC, af, aD, aE, l, bB, bC, bD, bE, bF, bG, bH int32
	var n, bI, bJ, aF, aG, bK, aH, i, B, o, bL, C, bM, bN, bO, bP int32
	var D, E, p, F, bQ, G, bR, aI, ag, bS, aJ, q, bT, bU, bV, bW int32
	var bX, r, bY, bZ, b0, b1, b2, H, s, aK, aL, aM, b3, b4, b5, b6 int32
	var b7, b8, b9, ah, ca, cb, aN, cc, cd, f, ai, ce, cf, cg, I, aj int32
	var ch, aO, aP, ci, cj, ak, ck, cl, cm, al, am, an, cn, ao, co, cp int32
	var cq, aQ, aR, aS, aT, cr, cs, ct, cu, cv, cw, t, cx, cy, cz, cA int32
	var cB, aU, aV, aW, u, J, aX, K, v, aY, cC, aZ, cD, cE, a0, cF int32
	var a1, ap, w, L, x, cG, aq, cH, cI, N, cJ, a2, a3, cK, a4, ar int32
	var as, O, a5, at, cL, cM, a6, a7, y, a8, a9, P, ba, Q, z, bb int32
	var cN, au, cO, cP, bc, cQ, R, A, S, T, cR, cS, cT, U, cU, bd int32
	var be, cV, av, bf, aw, ax, bg, bh, bi, cW, bj, cX, cY, ay, az, cZ int32
	var c0, aA, bk, c1, aB, c2, bl, V, c3, bm, g, c4, W, X, Y, Z int32
	var aa, ab, ac, ad, c5, c6, c7, c8, c9, da, e, db, dc, dd int32
	_ = co
	h = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	k = l0
	j = l1
	c = l2
	ae = h
	aC = h
	af = h
	aD = h
	aE = h
	l = h
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	n = h
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	i = aC
	B = aD
	o = aE
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	D = k
	E = ae
	p = af
	F = B
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	G = D
r:
	bR = m.G1
	if G != 0 {
		goto s
	}
	aI = 1
t:
	ag = 0
	bS = m.G1
	if base.B2i32(bS == ag)|base.B2i32(n == ag) != 0 {
		goto u
	}
	aJ = ag
v:
	if aJ != 0 {
		goto w
	}
x:
	cB = m.G1
	if cB == 0 {
		goto y
	}
	aV = E
	aW = i
	u = F
	J = l
z:
	aX = G
	K = aV
	v = aW
	aY = p
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto B
	}
	ap = aX
	w = K
	L = v
	x = aY
C:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	N = ap
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	a3 = N
G:
	cK = m.G1
	if cK == 0 {
		V = w
		goto c
	}
	a4 = a3
	ar = w
	as = L
	O = x
	a5 = u
	at = J
H:
	cL = m.G1
	if cL == 0 {
		goto I
	}
	a7 = a4
	y = j
	a8 = ar
	a9 = as
	P = a5
J:
	ba = a7
	Q = a8
	z = a9
	bb = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto L
	}
	R = ba
	A = Q
	S = z
	T = bb
M:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	U = R
O:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	be = U
Q:
	cV = m.G1
	if cV == 0 {
		V = A
		goto c
	}
	av = be
	bf = y
	aw = A
	ax = S
	bg = T
	bh = P
	bi = at
R:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 3) != 0 {
		goto S
	}
T:
	cY = m.G1
	if cY == 0 {
		goto U
	}
	ay = aw
	az = ax
V:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	V = ay
c:
	c3 = m.G1
	if c3 != 0 {
		goto X
	}
	bm = 6
Y:
	g = bm
a:
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 36
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bs
	j = bA
	c = bt
	ae = bu
	aC = bv
	af = bw
	aD = bx
	aE = by
	l = bz
	goto j
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ad
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	n = bH
	goto l
m:
	bJ = m.G0
	aF = bJ - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&8192 != 0 {
		goto aa
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aH = bK
ab:
	i = aH
	B = base.B2i32(2 <= uint32(k))
	o = aF
	goto n
aa:
	aH = int32(uint32(aG)>>15) & 127
	goto ab
o:
	if B != 0 {
		av = k
		bf = j
		aw = ae
		ax = i
		bg = af
		bh = B
		bi = l
		goto R
	}
	C = 0
	bM = base.B2i32(i == C)
	if i == C {
		g = C
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	bP = Fn4896(m, bO)
	a = m.M
	b = m.StepsLeft
	D = base.B2i32(k == 0)
	E = C
	p = base.B2i32(bP != 0)
	F = bM
	goto p
q:
	if D != 0 {
		a4 = D
		ar = E
		as = i
		O = p
		a5 = F
		at = l
		goto H
	}
	G = base.B2i32(p == 0)
	goto r
s:
	aI = bR
	goto t
u:
	aJ = aI
	goto v
w:
	q = 0
	bT = m.G1
	if bT == 2 {
		goto ac
	}
	H = 16857708
	s = q
	aK = q
	aL = q
	aM = q
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	ah = q
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	f = aK
	ai = aL
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	I = ai
	aj = aM
aj:
	ch = m.G1
	aO = 0
	if base.B2i32(ch == aO)|base.B2i32(ah == aO) != 0 {
		goto ak
	}
	ak = s
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	al = H
	am = ak
	an = I
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ah == 1) != 0 {
		goto ao
	}
d:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
e:
	cA = m.G1
	if cA == 1 {
		W = G
		X = j
		Y = E
		Z = i
		aa = p
		ab = F
		ac = l
		ad = 0
		goto b
	}
	goto x
ac:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = bY
	s = b2
	aK = bZ
	aL = b0
	aM = b1
	goto ad
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aT
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aj
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	goto e
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = b9
	goto af
ag:
	cb = m.G0
	aN = cb - 16
	m.G0 = aN
	m.StepsLeft = b - 1
	cc = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	f = aN
	ai = base.B2i32(cd == 2)
	goto ah
ai:
	if ai != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	m.StepsLeft = b - 1
	cf = Fn5106(m, f+8)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = cf
	aj = cg
	goto aj
ak:
	aP = 0
	m.StepsLeft = b - 1
	ci = Fn1023(m, aP, I, aj, H, s)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aQ = H
		aR = s
		aS = I
		aT = aP
		goto f
	}
	ak = ci
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	cm = *(*int32)(unsafe.Add(a, _consts[4]))
	al = cl
	am = cm
	an = f + 12
	goto an
ao:
	ao = 1
	m.StepsLeft = b - 1
	co = Fn5004(m, al, am, ao, an)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == ao {
		aQ = al
		aR = am
		aS = an
		aT = ao
		goto f
	}
	goto d
ap:
	m.G0 = f + 16
	goto e
y:
	aU = 0
	aV = aU
	aW = aU
	u = c + 8
	J = c + 16
	goto z
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&8192 == 0 {
		goto aq
	}
	if uint32(v) < uint32(int32(uint32(aZ)>>15)&127) {
		a0 = u
		goto g
	}
	g = 0
	goto a
g:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+K)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	ap = a1
	w = K + 4
	L = v + 1
	x = cF
	goto C
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	a0 = cE
	goto g
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < cD {
		goto ar
	}
	g = 0
	goto a
D:
	aq = 1
	m.StepsLeft = b - 1
	cH = Fn5050(m, x, 141, aq, o)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aq {
		W = ap
		X = j
		Y = w
		Z = L
		aa = x
		ab = u
		ac = J
		ad = aq
		goto b
	}
	N = cH
	goto E
F:
	a2 = base.B2i32(N&-3 == 0)
	if N&-3 == 0 {
		aX = a2
		K = w
		v = L
		aY = x
		goto A
	}
	a3 = a2
	goto G
I:
	cM = base.B2i32(O == 0)
	if O == 0 {
		ay = ar
		az = as
		goto V
	}
	a6 = 0
	a7 = cM
	y = c + 8
	a8 = a6
	a9 = a6
	P = c + 16
	goto J
L:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 == 0 {
		goto as
	}
	if uint32(z) < uint32(int32(uint32(au)>>15)&127) {
		bc = y
		goto h
	}
	g = 0
	goto a
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(bc+Q)))
	R = cQ
	A = Q + 4
	S = z + 1
	T = au
	goto M
at:
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = cP
	goto h
as:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < cO {
		goto at
	}
	g = 0
	goto a
N:
	m.StepsLeft = b - 1
	cS = Fn5057(m, R)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		W = R
		X = y
		Y = A
		Z = S
		aa = T
		ab = P
		ac = at
		ad = 2
		goto b
	}
	U = cS
	goto O
P:
	bd = base.B2i32(U&-3 == 0)
	if U&-3 == 0 {
		ba = bd
		Q = A
		z = S
		bb = T
		goto K
	}
	be = bd
	goto Q
S:
	bj = 1
	m.StepsLeft = b - 1
	Fn4903(m, av, 0, bj)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bj {
		W = av
		X = bf
		Y = aw
		Z = ax
		aa = bg
		ab = bh
		ac = bi
		ad = 3
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if az <= 0 {
		g = ay
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 0
	bk = az
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0&8192 == 0 {
		goto av
	}
	aB = c + 8
aw:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	if c2&-3 != 0 {
		V = aB
		goto c
	}
	bl = bk - 1
	if bl != 0 {
		aA = aA + 4
		bk = bl
		goto au
	}
	g = 0
	goto a
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = c1
	goto aw
X:
	bm = V
	goto Y
Z:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
}
func Fn356(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, aq, ar, as, at, au, g, av, aw, ax, ay, az, b, N, O, P int32
	var Q, aA, aB, aC, aD, aE, aF, aG, h, aH, x, aI, R, S, i, aJ int32
	var aK, o, e, p, q, aL, T, U, aM, aN, aO, aP, aQ, j, aR, aS int32
	var aT, aU, aV, y, z, A, B, V, aW, aX, aY, aZ, a0, a1, a2, W int32
	var a3, C, X, a4, Y, Z, D, E, a5, aa, r, ab, a6, a7, ac, a8 int32
	var a9, ba, bb, bc, bd, be, k, bf, bg, bh, ad, bi, c, bj, bk, ae int32
	var l, af, bl, bm, bn, ag, bo, F, bp, G, bq, br, bs, bt, bu, H int32
	var bv, bw, I, ah, ai, aj, bx, ak, by, bz, bA, bB, bC, al, bD, bE int32
	var J, am, bF, bG, bH, bI, bJ, bK, bL, an, bM, bN, s, bO, K, L int32
	var bP, ao, bQ, bR, bS, bT, bU, bV, bW, bX, ap, bY, bZ, b0, b1, b2 int32
	var t, u, v, w, b3, b4, b5, b6, b7, b8, n, b9, ca, cb int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	b = l0
	N = f
	O = f
	P = f
	Q = f
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	h = f
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	o = N
	e = O
	p = P
	q = Q
k:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(h == T) != 0 {
		goto l
	}
	c = o
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = p&8192 | bk&-8193
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	l = ae
	af = base.B2i32(3 < uint32(e))
o:
	bl = m.G1
	if af|bl == 0 {
		goto p
	}
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	F = l
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
t:
	G = F
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	ai = b
	aj = G
y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = av
	N = az
	O = aw
	P = ax
	Q = ay
	goto g
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = w
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	m.StepsLeft = d
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	h = aG
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x&16384 == 0 {
		goto C
	}
	R = int32(uint32(x)>>15) & 7
D:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	i = b + 4
b:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	o = aK
	e = R
	p = x
	q = aJ
	goto k
C:
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = aI
	goto D
c:
	switch b {
	case 0:
		i = 17863916
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if b&1 != 0 {
		goto G
	}
	S = 17865128
H:
	i = S
	goto b
F:
	i = 17863912
	goto b
E:
	i = 17863908
	goto b
G:
	S = 17863836
	goto H
l:
	U = 0
	aM = m.G1
	if aM == 2 {
		goto I
	}
	y = q
	z = o
	A = 10
	B = 20
	V = U
J:
	aW = m.G1
	if aW == 2 {
		goto K
	}
	W = U
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	D = y
	E = V
N:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(W == aa) != 0 {
		goto O
	}
	ac = D
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		t = b
		u = o
		v = p
		w = 0
		goto a
	}
	c = ad
	goto m
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = aR
	z = aS
	A = aT
	B = aU
	V = aV
	goto J
R:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	ad = 0
	goto d
K:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	W = a2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if C != 0 {
		goto S
	}
	Y = C
	Z = 0
T:
	D = Y
	E = Z
	goto N
S:
	X = C + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = X
	Z = a4
	goto T
O:
	r = 0
	ab = 1
	m.StepsLeft = d - 1
	a6 = Fn1438(m, E, z, A, r, r, r, ab, B)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == ab {
		goto R
	}
	ac = a6
	goto P
Q:
	ad = ac
	goto d
n:
	l = p
	af = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l&-245761 | e<<15 | 16384
	G = l
	goto u
q:
	m.StepsLeft = d - 1
	bn = Fn1544(m, e, 4)
	a = m.M
	d = m.StepsLeft
	ag = 1
	bo = m.G1
	if bo == ag {
		t = b
		u = c
		v = l
		w = ag
		goto a
	}
	F = bn
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	goto t
v:
	m.StepsLeft = d - 1
	Fn4765(m, c)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
		t = b
		u = c
		v = G
		w = 2
		goto a
	}
	goto w
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bt&64 != 0 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bu
V:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bv&64 != 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = bw
X:
	if uint32(e) < 1073741824 {
		goto Y
	}
	ai = I
	aj = H
	goto y
U:
	H = c + 8
	goto V
W:
	I = b + 8
	goto X
Y:
	if e == 0 {
		goto e
	}
	ah = e << 2
	if ah == 0 {
		goto e
	}
	base.MemoryCopy(m, H, I, ah)
e:
	m.StepsLeft = d
	return c
z:
	ak = 0
	by = m.G1
	if by == 2 {
		goto Z
	}
	J = 4
	am = ak
aa:
	bF = m.G1
	if bF == 2 {
		goto ab
	}
	an = ak
ac:
	bM = m.G1
	if bM == 0 {
		goto ad
	}
	K = J
	L = am
ae:
	bP = m.G1
	ao = 0
	if base.B2i32(bP == ao)|base.B2i32(an == ao) != 0 {
		goto af
	}
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
ai:
	b1 = m.G1
	if b1 == 1 {
		t = ai
		u = c
		v = aj
		w = 3
		goto a
	}
	goto A
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	bE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J = bD
	am = bE
	goto aa
aj:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = L
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto ai
ab:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	an = bL
	goto ac
ad:
	bN = m.G0
	s = bN - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	K = bO
	L = s
	goto ae
af:
	m.StepsLeft = d - 1
	Fn1016(m, K, 16898163, L)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ap, aq, ar, as, at, q, au, av, aw, ax, ay, az, n, c, u int32
	var o, G, X, aA, aB, aC, aD, aE, aF, aG, e, aH, aI, Y, v, d int32
	var aJ, t, aK, Z, aL, w, H, aM, aa, ab, aN, aO, ac, I, aP, aQ int32
	var x, aR, ad, aS, aT, r, f, aU, aV, ae, g, af, ag, aW, aX, y int32
	var aY, aZ, a0, ah, a1, a2, z, a3, a4, a5, p, a6, ai, J, K, a7 int32
	var a8, A, a9, ba, bb, aj, L, N, bc, bd, B, be, bf, bg, ak, O int32
	var P, bh, bi, C, D, bj, bk, bl, al, am, Q, R, bm, bn, E, F int32
	var bo, bp, bq, S, T, an, ao, br, bs, U, V, bt, bu, bv, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, s, bC, bD, bE int32
	W = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	o = l3
	G = l4
	X = W
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	e = W
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	v = G
	d = X
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	t = v
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = n
	H = t
m:
	aM = m.G1
	aa = 0
	if base.B2i32(aM == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	ac = w
	I = H
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	x = ac
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	r = x
	f = I
b:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto w
	}
	ae = int32(uint32(o)>>4) & 7
	g = ae
	af = base.B2i32(uint32(ae-1) < 2)
x:
	if af != 0 {
		goto y
	}
	ag = 1
z:
	if ag == 0 {
		p = r
		goto c
	}
	aW = m.G1
	if aW == 0 {
		goto A
	}
	y = r
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	ah = y
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	z = ah
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	p = z
c:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	ai = p
	J = g
	K = f
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	A = ai
O:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	aj = A
	L = J
	N = K
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	B = aj
U:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	ak = B
	O = L
	P = N
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	C = ak
	D = c
aa:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bl = m.G1
	if bl == 0 {
		goto ad
	}
	al = C
	am = D
	Q = O
	R = P
ae:
	bm = m.G1
	if bm == 0 {
		goto af
	}
	E = al
	F = am
ag:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
	S = E
	T = F
	an = Q
	ao = R
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	U = S
	V = T
am:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	bv = m.G1
	if bv == 0 {
		goto ap
	}
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	n = au
	c = av
	u = aw
	o = ax
	G = ay
	X = az
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	m.StepsLeft = b
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto g
h:
	aI = m.G0
	Y = aI + -64
	m.G0 = Y
	v = (G ^ -1) & o
	d = Y
	goto i
j:
	if v != 0 {
		ai = n
		J = o
		K = v
		goto M
	}
	t = o & 3
	goto k
l:
	switch t {
	case 0:
	default:
		r = n
		f = t
		goto b
	case 3:
		ac = n
		I = t
		goto q
	}
	Z = base.B2i32(uint32(n) < 2)
	if uint32(n) < 2 {
		r = n
		f = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	w = aL
	H = Z
	goto m
n:
	ab = 0
	m.StepsLeft = b - 1
	Fn1016(m, w, 16859949, ab)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = w
		i = c
		j = o
		k = H
		l = ab
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	x = aQ
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, x, 16811238, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		h = x
		i = c
		j = o
		k = I
		l = ad
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = o
	af = f
	goto x
y:
	ag = aU
	goto z
A:
	switch g {
	case 0:
	default:
		ah = r
		goto F
	case 4:
		p = r
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	y = aX
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, y, 16859924, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = y
		i = c
		j = g
		k = f
		l = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	z = a2
	goto H
I:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16811216, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = z
		i = c
		j = g
		k = f
		l = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if c == 0 {
		aj = p
		L = g
		N = f
		goto S
	}
	if c < 0 {
		ak = p
		O = g
		P = f
		goto Y
	}
	if uint32(c) <= uint32(int32(uint32(u)>>3)) {
		al = p
		am = c
		Q = g
		R = f
		goto ae
	}
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c)*base.I64_extend_i32_u(p))>>32)) != 0 {
		S = p
		T = c
		an = g
		ao = f
		goto ak
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	A = a8
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, A, 16860078, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = A
		i = c
		j = J
		k = K
		l = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	B = bd
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16781281, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = B
		i = c
		j = L
		k = N
		l = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bi
	D = d + 16
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, C, 16781259, D)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = C
		i = D
		j = O
		k = P
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bn
	F = d + 48
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16781240, F)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = E
		i = F
		j = Q
		k = R
		l = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	U = bs
	V = d + 32
	goto am
an:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16781303, V)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = U
		i = V
		j = an
		k = ao
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn384(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, c, E int32
	var aj, ak, al, am, F, bz, bA, bB, bC, bD, bE, bF, G, bG, bH, an int32
	var ao, ap, k, g, bI, r, o, H, I, aq, J, K, L, ar, as, N int32
	var at, au, av, aw, ax, ay, az, O, s, t, P, bJ, aA, Q, bK, bL int32
	var bM, bN, bO, R, bP, bQ, bR, d, aB, aC, bS, bT, bU, bV, bW, bX int32
	var bY, S, bZ, b0, b1, aD, b2, T, U, b3, aE, b4, b5, h, b6, b7 int32
	var b8, b9, aF, ca, cb, aG, aH, cc, cd, ce, cf, cg, ch, V, ci, cj int32
	var ck, u, cl, e, cm, aI, aJ, cn, co, W, aK, v, X, l, p, aL int32
	var aM, cp, cq, aN, aO, aP, w, x, y, z, q, cr, aQ, aR, aS, aT int32
	var A, n, aU, cs, Y, aV, aW, ct, aX, Z, aa, ab, ac, cu, cv, B int32
	var cw, aY, cx, cy, aZ, ad, ae, a0, af, cz, a1, a2, C, a3, a4, a5 int32
	var a6, a7, a8, a9, cA, ag, ba, bb, cB, bc, bd, be, bf, bg, bh, cC int32
	var cD, cE, cF, cG, cH, i, cI, cJ, cK int32
	var cL, ah, cM, cN, bi, bj, ai, bk, cO, bl, bm, D int64
	j = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	c = l0
	E = l1
	aj = j
	ak = j
	al = j
	am = j
	F = j
	ah = 0
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	G = j
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	ap = j
	k = aj
	g = am
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	O = k
	s = ak
	t = al
	P = F
p:
	bJ = m.G1
	aA = 0
	if base.B2i32(bJ == aA)|base.B2i32(G == aA) != 0 {
		goto q
	}
	e = c
r:
	cm = m.G1
	if cm != 0 {
		goto s
	}
	if e&1 != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ&16384 == 0 {
		goto u
	}
	W = e + 8
	aK = int32(uint32(aJ)>>15) & 7
v:
	v = W
	X = aK<<2 + W
w:
	l = X
	p = v - X
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(v) {
		goto y
	}
	aL = 4
	aM = l - aL
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cp == 0 {
		l = aM
		p = p + aL
		goto x
	}
y:
	if l == v {
		w = l
		x = s
		y = t
		z = p
		q = 0
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l-4)))
	aN = l
	aO = p
	aP = 0 - (p + int32(uint32(base.I32_clz(cq))>>3))
z:
	w = aN
	x = s
	y = t
	z = aO
	q = aP
e:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	aR = q
B:
	aS = aR
	aT = w
	A = x
	n = y
	aU = z
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	aX = aS
	Z = aT
	aa = A
	ab = n
	ac = aU
E:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	B = aX
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(G == 1) != 0 {
		goto H
	}
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	aZ = B
	ad = Z
	ae = aa
	a0 = ab
	af = ac
K:
	cz = m.G1
	if cz == 0 {
		goto L
	}
	a5 = aZ
	bj = ah
M:
	a6 = a5
	a7 = ad
	a8 = ae
	a9 = af
	ai = bj
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	bm = ai
P:
	D = bm
b:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 36
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	by = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = bs
	E = bt
	aj = bu
	ak = by
	al = bv
	am = bw
	F = bx
	ah = cL
	goto j
f:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bh
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = be
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 36
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	G = bF
	goto l
m:
	bH = m.G0
	an = bH - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = ao & 16384
	k = ao
	g = an
	goto n
o:
	if ap == 0 {
		goto R
	}
	o = int32(uint32(k)>>15) & 7
	if o == 0 {
		goto S
	}
	H = c + 8
	if k&229376 == 0 {
		aS = c
		aT = k
		A = H
		n = o
		aU = F
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(o<<2+c+4)))
	aq = base.B2i32(I == 0)
	if I == 0 {
		aw = k
		ax = H
		ay = o
		az = aq
		goto g
	}
	as = I
	N = int32(uint32(k)>>13) & 28
	at = H
	au = o
	av = aq
T:
	w = N
	x = at
	y = au
	z = av
	q = N - int32(uint32(base.I32_clz(as))>>3)
	goto e
g:
	O = aw
	s = ax
	t = ay
	P = az
	goto p
U:
	J = r << 2
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = *(*int32)(unsafe.Add(a, uint32(J+K-4)))
	ar = base.B2i32(L == 0)
	if L == 0 {
		aw = J
		ax = K
		ay = r
		az = ar
		goto g
	}
	as = L
	N = J
	at = K
	au = r
	av = ar
	goto T
R:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r != 0 {
		goto U
	}
	D = 0
	goto b
S:
	D = 0
	goto b
q:
	Q = 0
	bK = m.G1
	if bK == 2 {
		goto V
	}
	d = c
	aB = Q
	aC = Q
W:
	bS = m.G1
	if bS == 2 {
		goto X
	}
	S = Q
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	T = aB
	U = aC
aa:
	b3 = m.G1
	aE = 0
	if base.B2i32(b3 == aE)|base.B2i32(S == aE) != 0 {
		goto ab
	}
	h = T
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
ae:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(S == 1) != 0 {
		goto af
	}
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cl = m.G1
	if cl == 1 {
		bc = c
		bd = O
		be = s
		bf = t
		bg = P
		bh = 0
		goto f
	}
	e = u
	goto r
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = bP
	aB = bR
	aC = bQ
	goto W
h:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aH
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	u = 0
	goto a
X:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	S = bY
	goto Y
Z:
	if d&1 != 0 {
		goto ai
	}
	if d == 0 {
		goto c
	}
	if d&2 != 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0&31 != 10 {
		goto c
	}
	u = d
	goto a
ai:
	u = d
	goto a
c:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = b1 + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = aD
	U = b2
	goto aa
ab:
	m.StepsLeft = b - 1
	b4 = Fn2843(m, d, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aG = T
		aH = 0
		goto h
	}
	h = b4
	goto ac
ad:
	if h&1 == 0 {
		goto aj
	}
ak:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = U
	u = h
	goto a
d:
	goto ae
aj:
	if h == 0 {
		goto d
	}
	if h&2 != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b7&31 != 10 {
		goto d
	}
	goto ak
af:
	m.StepsLeft = b - 1
	Fn2844(m, d, 16811085, 16784433, h)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ca = m.G1
	if ca == aF {
		aG = h
		aH = aF
		goto h
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aN = O
	aO = P
	aP = e
	goto z
t:
	aI = e >> 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e>>1 ^ aI - aI
	v = g + 12
	X = g + 16
	goto w
u:
	cn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	co = *(*int32)(unsafe.Add(a, uint32(e+8)))
	W = cn
	aK = co
	goto v
A:
	aQ = base.B2i32(8 < uint32(q))
	if 8 < uint32(q) {
		aX = aQ
		Z = w
		aa = x
		ab = y
		ac = z
		goto E
	}
	aR = aQ
	goto B
D:
	Y = 3
	aV = n & Y
	aW = n << 2
	ct = base.B2i32(uint32(Y) <= uint32(n-1))
	if uint32(Y) <= uint32(n-1) {
		aZ = ct
		ad = aV
		ae = A
		a0 = n
		af = aW
		goto K
	}
	a6 = 0
	a7 = aV
	a8 = A
	a9 = aW
	ai = 0
	goto N
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	B = cv
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, B, 16909671, g)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cx = m.G1
	if cx == aY {
		bc = B
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = aY
		goto f
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a1 = ae + af
	a2 = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = a2 + 4
	if a0&-4 != C {
		a2 = C
		goto al
	}
	a3 = C - 4
	a4 = 2
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(a1+(a3^1073741821)<<(uint(a4)%32)))))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(a1+(a3^1073741820)<<(uint(a4)%32)))))
	bi = cM<<32 | cN
	if ad == 0 {
		D = bi
		goto b
	}
	a5 = C
	bj = bi
	goto M
O:
	ag = a8 + (a9 - a6<<2) - 4
	ba = a7
	bk = ai
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	bl = cO | bk<<32
	bb = ba - 1
	if bb != 0 {
		ag = ag - 4
		ba = bb
		bk = bl
		goto am
	}
	bm = bl
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return D
}
func Fn401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, b7, b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, cj, n int32
	var o, aI, aJ, aK, aL, R, S, ck, cl, cm, cn, co, cp, cq, A, cr int32
	var aM, cs, aN, aO, ct, aP, cu, cv, d, B, C, h, cw, aQ, aR, cx int32
	var cy, cz, cA, cB, u, cC, cD, cE, cF, cG, T, U, V, W, aS, cH int32
	var cI, cJ, cK, cL, cM, cN, aT, cO, X, aU, cP, aV, aW, Y, Z, cQ int32
	var aX, D, aY, cR, cS, aZ, cT, cU, cV, cW, cX, cY, cZ, v, c0, c1 int32
	var c2, a0, c3, e, c4, c5, a1, aa, w, c, a2, c6, c7, c8, a3, c9 int32
	var ab, da, a4, db, dc, dd, de, df, p, dg, dh, x, di, dj, f, ac int32
	var g, E, F, G, a5, ad, ae, af, a6, ag, a7, a8, a9, ah, ai, ba int32
	var bb, bc, bd, be, aj, bf, ak, bg, al, H, I, am, bh, bi, bj, bk int32
	var bl, an, ao, ap, bm, bn, r, bo, bp, j, J, aq, bq, ar, as, br int32
	var dk, bs, bt, at, bu, au, bv, av, K, L, dl, aw, dm, bw, dn, bx int32
	var do, by, bz, N, bA, s, bB, y, z, ax, bC, bD, bE, bF, bG, O int32
	var bH, dp, ay, az, q, bI, dq, P, bJ, bK, dr, bL, ds, bM, dt, bN int32
	var du, aA, aB, aC, aD, dv, dw, dx, dy, dz, dA, k, dB, dC, dD int32
	var aE, bO, dE, dF, bP, dG, dH, bQ, bR, aF, bS, dI, dJ, bT, t, bU int64
	var dK, bV, bW, aG, bX, dL, bY, Q, dM, bZ, dN, b0, dO, b1, b2, b3 int64
	var b4, dP, b5, b6, aH int64
	l = 0
	b7 = m.G1
	if b7 == 2 {
		goto h
	}
	n = l0
	o = l1
	aI = l
	aJ = l
	aK = l
	aL = l
	R = l
	S = l
i:
	ck = m.G1
	if ck == 2 {
		goto j
	}
	A = l
k:
	cr = m.G1
	if cr == 0 {
		goto l
	}
	d = aI
	B = aJ
	C = aK
	h = aL
m:
	cw = m.G1
	aQ = 0
	if base.B2i32(cw == aQ)|base.B2i32(A == aQ) != 0 {
		goto n
	}
	e = R
o:
	c4 = m.G1
	if c4 != 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = c5 | 8192
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if h < d {
		goto q
	}
	aa = h
r:
	w = a1
	c = aa
	a2 = base.B2i32(3 < uint32(aa))
s:
	c6 = m.G1
	if a2|c6 == 0 {
		goto t
	}
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
	ab = w
v:
	da = m.G1
	if da == 0 {
		goto w
	}
x:
	a4 = ab
y:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(A == 2) != 0 {
		goto z
	}
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 32
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = cc
	o = cj
	aI = cd
	aJ = ce
	aK = cf
	aL = cg
	R = ch
	S = ci
	goto i
c:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aD
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 32
	m.StepsLeft = b
	return 0
j:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	A = cq
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if aM&16384 == 0 {
		goto C
	}
	aN = int32(uint32(aM)>>15) & 7
D:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if aO&16384 == 0 {
		goto E
	}
	aP = int32(uint32(aO)>>15) & 7
F:
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	d = aN
	B = cv
	C = cu
	h = aP
	goto m
C:
	cs = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aN = cs
	goto D
E:
	ct = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aP = ct
	goto F
n:
	aR = 0
	cx = m.G1
	if cx == 2 {
		goto G
	}
	T = B
	U = C
	V = 10
	W = 20
	aS = aR
H:
	cH = m.G1
	if cH == 2 {
		goto I
	}
	aT = aR
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	Y = T
	Z = aS
L:
	cQ = m.G1
	aX = 0
	if base.B2i32(cQ == aX)|base.B2i32(aT == aX) != 0 {
		goto M
	}
	aZ = Y
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		aA = B
		aB = C
		aC = R
		aD = 0
		goto c
	}
	e = a0
	goto o
G:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 20
	cB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	T = cC
	U = cD
	V = cE
	W = cF
	aS = cG
	goto H
P:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = D
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	a0 = 0
	goto d
I:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aT = cN
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if X != 0 {
		goto Q
	}
	aV = X
	aW = 0
R:
	Y = aV
	Z = aW
	goto L
Q:
	aU = X + 12
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	aW = cP
	goto R
M:
	D = 0
	aY = 1
	m.StepsLeft = b - 1
	cR = Fn1438(m, Z, U, V, D, D, D, aY, W)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == aY {
		goto P
	}
	aZ = cR
	goto N
O:
	a0 = aZ
	goto d
p:
	w = B
	c = C
	a2 = S
	goto s
q:
	aa = d
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = w&-245761 | c<<15 | 16384
	a4 = w
	goto y
u:
	m.StepsLeft = b - 1
	c8 = Fn1544(m, c, 4)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c9 = m.G1
	if c9 == a3 {
		aA = w
		aB = c
		aC = e
		aD = a3
		goto c
	}
	ab = c8
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ab
	goto x
z:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aA = a4
		aB = c
		aC = e
		aD = 2
		goto c
	}
	goto A
B:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if de&64 != 0 {
		goto S
	}
	df = *(*int32)(unsafe.Add(a, uint32(n+12)))
	p = df
T:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dg&64 != 0 {
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o+12)))
	x = dh
V:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if di&64 != 0 {
		goto W
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	f = dj
X:
	ac = 0
	aE = base.I64_extend_i32_s(ac)
	if uint32(d) < uint32(h) {
		goto Y
	}
	g = h
Z:
	if g == 0 {
		t = aE
		goto e
	}
	if g != 1 {
		goto aa
	}
	bS = aE
	a6 = ac
ab:
	ag = a6 << 2
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(p+ag))))
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(x+ag))))
	bT = dI - dJ + bS
	*(*uint32)(unsafe.Add(a, uint32(f+ag))) = uint32(bT)
	t = bT >> 32
e:
	if uint32(d) < uint32(h) {
		goto ac
	}
	if uint32(d) <= uint32(h) {
		aH = t
		r = g
		goto f
	}
	bl = g << 2
	an = p + bl
	b4 = t
	ao = g
	ap = f + bl
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		j = ao
		goto g
	}
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	b5 = dP - 1
	*(*uint32)(unsafe.Add(a, uint32(ap))) = uint32(b5)
	bm = 4
	b6 = b5 >> 32
	bn = ao + 1
	if d != bn {
		an = an + bm
		b4 = b6
		ao = bn
		ap = ap + bm
		goto ad
	}
	aH = b6
	r = d
f:
	if aH == 0 {
		j = r
		goto g
	}
	bo = 1
	if uint32(c) <= uint32(r) {
		s = bo
		goto a
	}
	bp = (c - r) << 2
	if bp == 0 {
		s = bo
		goto a
	}
	base.MemoryFill(m, f+r<<2, int32(255), bp)
	bB = 1
ae:
	if bB != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return e
S:
	p = n + 8
	goto T
U:
	x = o + 8
	goto V
W:
	f = e + 8
	goto X
Y:
	g = d
	goto Z
aa:
	E = f
	bO = aE
	F = x
	G = p
	a5 = ac
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	bP = dE - dF + bO
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(bP)
	ad = 4
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(G+ad))))
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(F+ad))))
	bQ = 32
	bR = dG - dH + bP>>(uint(bQ)%64)
	*(*uint32)(unsafe.Add(a, uint32(E+ad))) = uint32(bR)
	aF = bR >> (uint(bQ) % 64)
	ae = 8
	af = a5 + 2
	if g&-2 != af {
		E = E + ae
		bO = aF
		F = F + ae
		G = G + ae
		a5 = af
		goto ah
	}
	if g&1 == 0 {
		t = aF
		goto e
	}
	bS = aF
	a6 = af
	goto ab
a:
	bB = s
	goto ae
g:
	J = 0
	if base.B2i32(f == p)&base.B2i32(c == d) != 0 {
		s = J
		goto a
	}
	if uint32(j) < uint32(d) {
		goto ai
	}
	N = j
aj:
	if uint32(c) <= uint32(N) {
		s = J
		goto a
	}
	bA = (c - N) << 2
	if bA == 0 {
		s = J
		goto a
	}
	base.MemoryFill(m, f+N<<2, int32(0), bA)
	s = J
	goto a
ac:
	a7 = (h - g) & 3
	if a7 == 0 {
		goto ak
	}
	a8 = g << 2
	a9 = g
	bU = t
	ah = x + a8
	ai = f + a8
	ba = a7
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bV = bU - dK
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(bV)
	bb = 4
	bc = 1
	bd = a9 + bc
	bW = bV >> 32
	be = ba - bc
	if be != 0 {
		a9 = bd
		bU = bW
		ah = ah + bb
		ai = ai + bb
		ba = be
		goto al
	}
	aj = bd
	aG = bW
am:
	if uint32(g-h) <= 4294967292 {
		goto an
	}
	b3 = aG
ao:
	aH = b3
	r = h
	goto f
ak:
	aj = g
	aG = t
	goto am
an:
	bf = aj << 2
	ak = x
	bg = aj
	bX = aG
	al = f
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = bf + al
	I = ak + bf
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	bY = bX - dL
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bY)
	am = 4
	Q = 32
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(I+am))))
	bZ = bY>>(uint(Q)%64) - dM
	*(*uint32)(unsafe.Add(a, uint32(H+am))) = uint32(bZ)
	bh = 8
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(I+bh))))
	b0 = bZ>>(uint(Q)%64) - dN
	*(*uint32)(unsafe.Add(a, uint32(H+bh))) = uint32(b0)
	bi = 12
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(I+bi))))
	b1 = b0>>(uint(Q)%64) - dO
	*(*uint32)(unsafe.Add(a, uint32(H+bi))) = uint32(b1)
	b2 = b1 >> (uint(Q) % 64)
	bj = 16
	bk = bg + am
	if h != bk {
		ak = ak + bj
		bg = bk
		bX = b2
		al = al + bj
		goto ap
	}
	b3 = b2
	goto ao
ai:
	aq = (d - j) & 3
	if aq != 0 {
		goto aq
	}
	at = j
ar:
	if uint32(j-d) <= 4294967292 {
		goto as
	}
at:
	N = d
	goto aj
aq:
	bq = j << 2
	ar = p + bq
	as = f + bq
	br = aq
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	bs = 4
	bt = br - 1
	if bt != 0 {
		ar = ar + bs
		as = as + bs
		br = bt
		goto au
	}
	at = j + aq
	goto ar
as:
	bu = at << 2
	au = p
	bv = at
	av = f
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = av + bu
	L = au + bu
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	aw = 4
	dm = *(*int32)(unsafe.Add(a, uint32(L+aw)))
	*(*int32)(unsafe.Add(a, uint32(K+aw))) = dm
	bw = 8
	dn = *(*int32)(unsafe.Add(a, uint32(L+bw)))
	*(*int32)(unsafe.Add(a, uint32(K+bw))) = dn
	bx = 12
	do = *(*int32)(unsafe.Add(a, uint32(L+bx)))
	*(*int32)(unsafe.Add(a, uint32(K+bx))) = do
	by = 16
	bz = bv + aw
	if d != bz {
		au = au + by
		bv = bz
		av = av + by
		goto av
	}
	goto at
af:
	if c == 0 {
		goto b
	}
	y = f
	z = 0
	ax = c + 3
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if bC != 0 {
		goto ax
	}
	bD = z + 1
	if c != bD {
		y = y + 4
		z = bD
		ax = ax + 3
		goto aw
	}
b:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = du & -8193
	goto ag
ax:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - bC
	bE = z + 1
	if uint32(c) <= uint32(bE) {
		goto b
	}
	bF = c - z
	if (bF-1)&3 != 0 {
		goto ay
	}
	az = bE
az:
	if uint32(bF-2) < 3 {
		goto b
	}
	q = f + az<<2
	bI = c - az
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	P = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq ^ P
	bJ = 4
	bK = q + bJ
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr ^ P
	bL = q + 8
	ds = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ds ^ P
	bM = q + 12
	dt = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dt ^ P
	bN = bI - bJ
	if bN != 0 {
		q = q + 16
		bI = bN
		goto aA
	}
	goto b
ay:
	bG = 0
	O = y + 4
	bH = bG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dp ^ -1
	ay = bH - 1
	if ay != bG-ax&3 {
		O = O + 4
		bH = ay
		goto aB
	}
	az = z - ay + 1
	goto az
}
func Fn459(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bD, bE, bF, bG, bH, x, bI, bJ, bK, bL, bM, u, aD, T, U int32
	var V, bN, bO, bP, bQ, bR, bS, bT, f, bU, bV, G, bW, aE, bX, aF int32
	var bY, bZ, W, b0, d, b1, aG, b2, b3, b4, H, I, n, e, b5, aH int32
	var aI, b6, b7, b8, b9, ca, y, cb, cc, cd, ce, cf, X, Y, Z, aa int32
	var aJ, cg, ch, ci, cj, ck, cl, cm, aK, cn, ab, aL, co, aM, aN, ac int32
	var ad, cp, aO, J, aP, cq, cr, aQ, cs, ct, cu, cv, cw, cx, cy, z int32
	var cz, cA, cB, aR, aS, cC, b, cD, aT, K, cE, ae, af, cF, cG, cH int32
	var aU, ag, cI, cJ, cK, aV, cL, L, cM, N, cN, cO, cP, cQ, cR, ah int32
	var cS, cT, cU, q, ai, aj, cV, cW, cX, cY, cZ, c0, c1, ak, c2, aW int32
	var c3, c4, r, c5, al, c6, am, aX, aY, aZ, a0, a1, a2, a3, O, a4 int32
	var c7, c8, a5, c9, a6, da, db, a7, a8, a9, ba, dc, dd, de, df, dg int32
	var dh, an, di, dj, dk, bb, dl, ao, dm, bc, bd, be, ap, o, dn, do int32
	var dp, bf, dq, dr, aq, P, ds, dt, du, A, v, dv, bg, ar, dw, dx int32
	var dy, as, dz, Q, dA, dB, dC, dD, dE, at, dF, dG, dH, s, au, av int32
	var dI, dJ, dK, dL, dM, dN, dO, aw, dP, bh, dQ, dR, t, dS, ax, dT int32
	var ay, bi, bj, bk, bl, bm, bn, bo, R, bp, dU, dV, bq, dW, br, dX int32
	var dY, bs, bt, bu, bv, dZ, d0, d1, d2, d3, d4, az, d5, d6, d7, bw int32
	var d8, aA, d9, bx, by, B, C, D, ea, w, eb, ec, bz, bA, aB, S int32
	var aC, ed, ee, ef, eg, g, h, i, j, k, l, eh, ei, ej, ek, el int32
	var em, E, en, eo, ep int32
	var p, bB, bC int64
	F = 0
	bD = m.G1
	if bD == 2 {
		goto l
	}
	u = l0
	aD = l1
	T = F
	U = F
	V = F
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	f = F
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	G = aD
q:
	bW = m.G1
	if G != 0 {
		goto r
	}
	aE = 1
s:
	if aE != 0 {
		goto t
	}
	d = u
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	H = G
	I = T
	n = U
	e = V
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	b = H
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	K = I
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	af = K
C:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	ag = af
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aV = ag
I:
	cL = m.G1
	if cL != 0 {
		goto J
	}
	L = b + 12
K:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ao = n
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
	ap = L
	o = ao
O:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	P = ap
S:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	du = m.G1
	if du == 0 {
		B = d
		C = P
		D = o
		goto b
	}
	A = P
	v = o
d:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	ar = d
W:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	as = ar
Y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 8) != 0 {
		goto Z
	}
	aA = as
aa:
	d9 = m.G1
	if d9 == 0 {
		goto ab
	}
	by = A
ac:
	B = aA
	C = by
	D = v
b:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	S = B
	aC = C
ae:
	ed = m.G1
	if ed == 0 {
		goto af
	}
ag:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
c:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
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
	u = bI
	aD = bM
	T = bJ
	U = bK
	V = bL
	goto m
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = l
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	m.StepsLeft = c
	return 0
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto o
p:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	G = base.B2i32(bV&31 != 2)
	goto q
r:
	aE = bW
	goto s
t:
	bX = m.G1
	aF = 0
	if base.B2i32(bX == aF)|base.B2i32(f == aF) != 0 {
		goto aj
	}
	W = u
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	d = W
	goto u
aj:
	m.StepsLeft = c - 1
	bY = Fn458(m, u)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		g = u
		h = G
		i = T
		j = U
		k = V
		l = 0
		goto a
	}
	W = bY
	goto ak
al:
	m.StepsLeft = c
	return W
v:
	aG = d + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = b4
	I = b3
	n = aG
	e = b2
	goto w
x:
	aH = 2
	aI = 0
	b6 = m.G1
	if b6 == aH {
		goto am
	}
	X = H
	Y = I
	Z = aH
	aa = 80
	aJ = aI
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	aK = aI
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	ac = X
	ad = aJ
ar:
	cp = m.G1
	aO = 0
	if base.B2i32(cp == aO)|base.B2i32(aK == aO) != 0 {
		goto as
	}
	aQ = ac
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cC = m.G1
	if cC == aS {
		g = d
		h = H
		i = I
		j = n
		k = e
		l = aS
		goto a
	}
	b = aR
	goto y
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	X = cb
	Y = cc
	Z = cd
	aa = ce
	aJ = cf
	goto an
av:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = J
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	aR = 0
	goto e
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aK = cm
	goto ap
aq:
	ab = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if ab != 0 {
		goto aw
	}
	aM = ab
	aN = 0
ax:
	ac = aM
	ad = aN
	goto ar
aw:
	aL = ab + 12
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = aL
	aN = co
	goto ax
as:
	J = 0
	aP = 1
	m.StepsLeft = c - 1
	cq = Fn1438(m, ad, Y, Z, J, J, J, aP, aa)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == aP {
		goto av
	}
	aQ = cq
	goto at
au:
	aR = aQ
	goto e
z:
	aT = b + 56
	p = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = p
	*(*int64)(unsafe.Add(a, uint32(b+72))) = p
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = p
	*(*int64)(unsafe.Add(a, uint32(b+48))) = p
	*(*int64)(unsafe.Add(a, uint32(b+40))) = p
	*(*int64)(unsafe.Add(a, uint32(b+32))) = p
	*(*int64)(unsafe.Add(a, uint32(b+24))) = p
	*(*int64)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(aT))) = b
	K = base.B2i32(b == 0)
	goto A
B:
	if K != 0 {
		A = K
		v = n
		goto d
	}
	ae = b & 3
	if ae != 0 {
		A = ae
		v = n
		goto d
	}
	af = ae
	goto C
D:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = d
		h = b
		i = af
		j = n
		k = e
		l = 2
		goto a
	}
	goto E
F:
	aU = b + 60
	*(*int64)(unsafe.Add(a, uint32(aU))) = 2
	ag = aU
	goto G
H:
	m.StepsLeft = c - 1
	cJ = Fn443(m, b, e)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = d
		h = b
		i = ag
		j = n
		k = e
		l = 3
		goto a
	}
	aV = cJ
	goto I
J:
	L = aV
	goto K
L:
	N = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	q = N
	ai = N
	aj = N
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	ak = N
aB:
	c2 = m.G1
	aW = 0
	if base.B2i32(c2 == aW)|base.B2i32(ak == aW) != 0 {
		goto aC
	}
	r = aj
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	al = ai
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	O = q
	a4 = al
aH:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ak == 1) != 0 {
		goto aI
	}
	a6 = O
aJ:
	da = m.G1
	if da == 0 {
		goto aK
	}
f:
	db = m.G1
	if db == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		g = d
		h = b
		i = L
		j = n
		k = e
		l = 4
		goto a
	}
	ao = bb
	goto M
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = cS
	ai = cT
	aj = cU
	goto az
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a9
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	bb = 0
	goto g
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ak = c1
	goto aB
aC:
	m.StepsLeft = c - 1
	c3 = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a7 = q
		a8 = ai
		a9 = aj
		ba = 0
		goto h
	}
	r = c3
	goto aD
aE:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(r))) = bB
	al = base.B2i32(q <= 0)
	goto aF
aG:
	if al != 0 {
		goto f
	}
	am = 2
	aX = int32(uint32(q) >> 3)
	aY = aX | int32(uint32(int32(uint32(q)>>(uint(am)%32))|q|aX)>>(uint(am)%32))
	aZ = 4
	a0 = aY | int32(uint32(aY)>>(uint(aZ)%32))
	a1 = a0 | int32(uint32(a0)>>8)
	a2 = int32(uint32(a1) >> 16)
	a3 = (a1|a2)<<(uint(am)%32) + aZ
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	O = a3
	a4 = a2
	goto aH
aI:
	m.StepsLeft = c - 1
	c8 = Fn1441(m, O, 8)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	c9 = m.G1
	if c9 == a5 {
		a7 = O
		a8 = a4
		a9 = r
		ba = a5
		goto h
	}
	a6 = c8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a6
	goto f
aL:
	bb = r
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = base.B2i32(bc&31 == 27)
	if bd == 0 {
		goto aM
	}
aN:
	be = d + 4
	*(*int32)(unsafe.Add(a, uint32(be))) = b
	ap = be
	o = bd
	goto O
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = bc | 8192
	goto aN
P:
	m.StepsLeft = c - 1
	Fn1499(m, d, b)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = d
		h = b
		i = ap
		j = o
		k = e
		l = 5
		goto a
	}
	goto Q
R:
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	dq = base.B2i32(bf&8223 != 8194)
	if bf&8223 != 8194 {
		B = d
		C = dq
		D = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = d
	dr = base.B2i32(d == 0)
	if d == 0 {
		B = d
		C = dr
		D = o
		goto b
	}
	aq = d & 3
	if aq != 0 {
		B = d
		C = aq
		D = o
		goto b
	}
	P = aq
	goto S
T:
	m.StepsLeft = c - 1
	Fn1499(m, b, d)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = d
		h = b
		i = P
		j = o
		k = e
		l = 6
		goto a
	}
	goto U
V:
	bg = b + 60
	*(*int64)(unsafe.Add(a, uint32(bg))) = 2
	ar = bg
	goto W
X:
	m.StepsLeft = c - 1
	dx = Fn443(m, b, e)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = ar
		h = b
		i = A
		j = v
		k = e
		l = 7
		goto a
	}
	as = dx
	goto Y
Z:
	Q = 0
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	s = Q
	au = Q
	av = Q
aP:
	dI = m.G1
	if dI == 2 {
		goto aQ
	}
	aw = Q
aR:
	dP = m.G1
	bh = 0
	if base.B2i32(dP == bh)|base.B2i32(aw == bh) != 0 {
		goto aS
	}
	t = av
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	ax = au
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	R = s
	bp = ax
aX:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aw == 1) != 0 {
		goto aY
	}
	br = R
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
i:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		g = as
		h = b
		i = A
		j = v
		k = e
		l = 8
		goto a
	}
	aA = bw
	goto aa
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	dG = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	s = dF
	au = dG
	av = dH
	goto aP
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bv
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bs
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bu
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	bw = 0
	goto j
aQ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aw = dO
	goto aR
aS:
	m.StepsLeft = c - 1
	dQ = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bs = s
		bt = au
		bu = av
		bv = 0
		goto k
	}
	t = dQ
	goto aT
aU:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(t))) = bC
	ax = base.B2i32(s <= 0)
	goto aV
aW:
	if ax != 0 {
		goto i
	}
	ay = 2
	bi = int32(uint32(s) >> 3)
	bj = bi | int32(uint32(int32(uint32(s)>>(uint(ay)%32))|s|bi)>>(uint(ay)%32))
	bk = 4
	bl = bj | int32(uint32(bj)>>(uint(bk)%32))
	bm = bl | int32(uint32(bl)>>8)
	bn = int32(uint32(bm) >> 16)
	bo = (bm|bn)<<(uint(ay)%32) + bk
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	R = bo
	bp = bn
	goto aX
aY:
	m.StepsLeft = c - 1
	dV = Fn1441(m, R, 8)
	a = m.M
	c = m.StepsLeft
	bq = 1
	dW = m.G1
	if dW == bq {
		bs = R
		bt = bp
		bu = t
		bv = bq
		goto k
	}
	br = dV
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = br
	goto i
a1:
	bw = t
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	bx = b + 12
	*(*int32)(unsafe.Add(a, uint32(bx))) = aA
	by = bx
	goto ac
ad:
	if e != 0 {
		goto a2
	}
a3:
	bA = 0
a4:
	aB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aB
	S = aB
	aC = base.B2i32(aB == 0)
	goto ae
a2:
	w = e
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w&3 == 0 {
		goto a6
	}
a7:
	ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if ec&31 != 28 {
		bA = w
		goto a4
	}
a8:
	bz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if bz != 0 {
		w = bz
		goto a5
	}
	goto a3
a6:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if eb&8223 == 8194 {
		goto a8
	}
	goto a7
af:
	if aC != 0 {
		goto c
	}
	if S&3 != 0 {
		goto c
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn1499(m, b, S)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = S
		h = b
		i = aC
		j = D
		k = e
		l = 9
		goto a
	}
	goto c
ai:
	m.StepsLeft = c
	return b
}
func Fn705(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cv, cw, cx, cy, cz, x, cA, cB, cC, cD, cE, cF, y, bc, ay int32
	var az, bd, aA, cG, cH, cI, cJ, cK, cL, cM, d, cN, be, bf, aB, p int32
	var cO, bg, bh, cP, cQ, cR, cS, cT, bi, cU, cV, l, aC, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, bj, bk, c4, c5, q, c6, bl, c7, aD, bm, aE int32
	var bn, bo, bp, bq, br, bs, z, bt, bu, c8, aF, c9, da, db, dc, dd int32
	var de, bv, df, dg, dh, aG, di, r, dj, dk, dl, dm, dn, U, bw, bx int32
	var by, do, dp, dq, n, A, o, dr, bz, ds, V, dt, du, dv, dw, dx int32
	var B, dy, dz, dA, dB, dC, dD, aH, W, aI, L, aJ, bA, dE, dF, dG int32
	var dH, dI, dJ, dK, aK, dL, dM, u, aL, X, aM, Y, dN, bB, aN, dO int32
	var bC, bD, dP, dQ, aO, dR, dS, aP, aQ, dT, dU, bE, dV, bF, dW, bG int32
	var bH, bI, bJ, dX, dY, dZ, d0, d1, d2, C, d3, d4, d5, bK, bL, d6 int32
	var bM, d7, Z, d8, bN, aR, c, N, d9, bO, aS, ea, bP, eb, ec, ed int32
	var ee, ef, bQ, eg, eh, aa, bR, ei, ej, ek, el, em, en, eo, bS, ep int32
	var eq, ab, ac, er, bT, es, et, bU, eu, ev, ew, ex, ey, ez, eA, bV int32
	var eB, eC, eD, bW, eE, aT, eF, aU, e, eG, ad, eH, eI, eJ, ae, eK int32
	var eL, af, eM, eN, eO, aV, eP, bX, bY, t, aW, eQ, eR, eS, ag, eT int32
	var eU, D, eV, eW, eX, O, eY, ah, ai, E, F, P, eZ, aj, e0, e1 int32
	var e2, e3, e4, G, e5, e6, e7, e8, e9, fa, aX, ak, aY, Q, aZ, bZ int32
	var fb, fc, fd, fe, ff, fg, fh, a0, fi, fj, v, a1, al, a2, am, fk int32
	var b0, a3, fl, b1, b2, fm, fn, a4, fo, fp, a5, a6, fq, fr, b3, fs int32
	var b4, ft, b5, b6, b7, b8, fu, fv, fw, fx, fy, fz, H, fA, fB, fC int32
	var b9, fD, ca, fE, an, cb, a7, R, fF, fG, S, T, s, I, J, fH int32
	var cc, ao, ap, fI, fJ, aq, fK, cd, fL, fM, fN, fO, fP, ce, fQ, fR int32
	var ar, cf, fS, fT, fU, fV, fW, fX, fY, cg, fZ, f0, as, at, f1, ch int32
	var f2, f3, ci, f4, f5, f6, f7, f8, f9, ga, cj, gb, gc, gd, ck, ge int32
	var a8, gf, cl, a9, gg, ba, cm, gh, gi, gj, gk, gl, cn, gm, gn, au int32
	var co, gp, gq, gr, gs, gt, gu, gv, cp, gw, gx, av, aw, gy, cq, gz int32
	var gA, cr, gB, gC, gD, gE, gF, gG, gH, cs, gI, gJ, gK, ct, gL, cu int32
	var bb, gM, f, g, h, i, j, k, gN, gO, gP, gQ, gR, gS, K, gT int32
	var gU, gV int32
	var ax int64
	w = 0
	cv = m.G1
	if cv == 2 {
		goto l
	}
	y = l0
	bc = w
	ay = w
	az = w
	bd = w
	aA = w
m:
	cG = m.G1
	if cG == 2 {
		goto n
	}
	d = w
o:
	cN = m.G1
	if cN == 0 {
		goto p
	}
	aB = bc
	p = bd
q:
	cO = m.G1
	bg = 0
	if base.B2i32(cO == bg)|base.B2i32(d == bg) != 0 {
		goto r
	}
	r = aB
s:
	dj = m.G1
	if dj == 0 {
		goto t
	}
	n = ay
	A = az
	o = aA
u:
	dr = m.G1
	if o != 0 {
		goto v
	}
	bz = 1
w:
	if bz != 0 {
		goto x
	}
	ah = y
	ai = r
	E = n
	F = A
	P = o
y:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 7) != 0 {
		goto z
	}
	ca = ah
A:
	fE = m.G1
	if fE == 0 {
		goto B
	}
	a7 = ca
	R = ai
C:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 8) != 0 {
		goto D
	}
E:
	S = a7
	T = R
	s = E
	I = F
	J = P
b:
	fH = m.G1
	if fH == 0 {
		goto F
	}
	ao = S
	ap = T
G:
	fI = m.G1
	if fI == 0 {
		goto H
	}
	aq = ao
I:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(d == 9) != 0 {
		goto J
	}
	a8 = s
K:
	gf = m.G1
	if gf == 0 {
		bb = a8
		goto d
	}
	cl = aq
	a9 = a8
L:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 10) != 0 {
		goto M
	}
	cu = a9
N:
	bb = cu
d:
	gM = m.G1
	if gM == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = cA
	bc = cB
	ay = cF
	az = cC
	bd = cD
	aA = cE
	goto m
a:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = k
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = j
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 24
	m.StepsLeft = b
	return 0
n:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	d = cM
	goto o
p:
	be = m.G0
	bf = be - 32
	m.G0 = bf
	aB = be
	p = bf
	goto q
r:
	bh = 0
	cP = m.G1
	if cP == 2 {
		goto P
	}
	l = 3
	aC = bh
Q:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto R
	}
	bj = bh
S:
	if base.B2i32(cW == 0)|base.B2i32(bj == 0) != 0 {
		goto T
	}
	q = aC
U:
	c6 = m.G1
	if c6 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	di = m.G1
	if di == 1 {
		f = y
		g = aB
		h = ay
		i = az
		j = aA
		k = 0
		goto a
	}
	r = aG
	goto s
P:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(bi)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	l = cU
	aC = cV
	goto Q
W:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bk
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = l
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aC
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	aG = 0
	goto c
R:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bj = c3
	goto S
T:
	bk = 0
	m.StepsLeft = b - 1
	c4 = Fn169(m, bk, l)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto W
	}
	q = c4
	goto U
V:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if bl&8192 != 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aD = c7
Y:
	if l != 0 {
		goto Z
	}
	aF = bl
aa:
	if aF&8192 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q+8))) = l
	aG = q
	goto c
X:
	aD = q + 8
	goto Y
Z:
	bm = l & 7
	if bm == 0 {
		goto ac
	}
	aE = aD
	bn = bm
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 2
	bo = aE + 4
	bp = bn - 1
	if bp != 0 {
		aE = bo
		bn = bp
		goto ad
	}
	bq = l & -8
	br = bo
ae:
	if 8 <= uint32(l) {
		goto af
	}
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = c8
	goto aa
ac:
	bq = l
	br = aD
	goto ae
af:
	bs = bq
	z = br
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 8589934594
	*(*int64)(unsafe.Add(a, uint32(z))) = ax
	*(*int64)(unsafe.Add(a, uint32(z+24))) = ax
	*(*int64)(unsafe.Add(a, uint32(z+16))) = ax
	bt = 8
	*(*int64)(unsafe.Add(a, uint32(z+bt))) = ax
	bu = bs - bt
	if bu != 0 {
		bs = bu
		z = z + 32
		goto ah
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(q))) = aF&-4161537 | l<<15
	aG = q
	goto c
t:
	dk = *(*int32)(unsafe.Add(a, _consts[8]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+552)))
	m.StepsLeft = b - 1
	Fn1501(m, dl, r)
	a = m.M
	b = m.StepsLeft
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if dm&32 != 0 {
		goto ai
	}
	dn = *(*int32)(unsafe.Add(a, uint32(r+16)))
	U = dn
aj:
	bw = 10
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	bx = 8
	by = U + bx
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*int32)(unsafe.Add(a, uint32(do+bx)))
	m.StepsLeft = b - 1
	dq = Fn4896(m, dp)
	a = m.M
	b = m.StepsLeft
	n = U
	A = by
	o = base.B2i32(base.B2i32(dq != 0) == 0)
	goto u
ai:
	U = r + 8
	goto aj
v:
	bz = dr
	goto w
x:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 1) != 0 {
		goto ak
	}
	bM = y
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	aR = bM
	c = r
	N = A
an:
	d9 = m.G1
	if d9 == 0 {
		goto ao
	}
	aS = aR
ap:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	aT = n
ar:
	eF = m.G1
	if eF == 0 {
		bb = aT
		goto d
	}
	aU = aS
	e = aT
as:
	eG = m.G1
	if eG == 0 {
		goto at
	}
	ad = aU
au:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 3) != 0 {
		goto av
	}
	ae = ad
aw:
	eK = m.G1
	if eK == 0 {
		goto ax
	}
	af = N
ay:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 4) != 0 {
		goto az
	}
	aV = ae
aA:
	eP = m.G1
	if eP == 0 {
		goto aB
	}
	t = aV
	aW = af
aC:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 5) != 0 {
		goto aD
	}
	ag = aW
aE:
	eT = m.G1
	if eT == 0 {
		goto aF
	}
	D = o
aG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 6) != 0 {
		goto aH
	}
	O = ag
aI:
	eY = m.G1
	if eY == 0 {
		goto aJ
	}
	ah = t
	ai = c
	E = e
	F = O
	P = D
	goto y
ak:
	V = 0
	dt = m.G1
	if dt == 2 {
		goto aK
	}
	aH = y
	W = 3073
	aI = V
	L = 435
	aJ = r
	bA = V
aL:
	dE = m.G1
	if dE == 2 {
		goto aM
	}
	aK = V
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	X = aH
	aM = aI
	Y = bA
aP:
	dN = m.G1
	if X != 0 {
		goto aQ
	}
	bB = 1
aR:
	aN = 0
	dO = m.G1
	if base.B2i32(dO == aN)|base.B2i32(aK == aN) != 0 {
		goto aS
	}
	bC = aN
aT:
	if bC != 0 {
		goto aU
	}
	aO = aM
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	aP = X
	aQ = W
aX:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aK == 1) != 0 {
		goto aY
	}
	bF = L
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = 1
	d6 = m.G1
	if d6 == bL {
		f = y
		g = r
		h = n
		i = A
		j = o
		k = bL
		goto a
	}
	bM = bK
	goto al
aK:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aH = dy
	W = dz
	aI = dA
	L = dB
	aJ = dC
	bA = dD
	goto aL
f:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bJ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Y
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 24
	bK = 0
	goto e
aM:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aK = dK
	goto aN
aO:
	dM = m.G0
	u = dM - 32
	m.G0 = u
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	X = base.B2i32(L == aL)
	aM = aL
	Y = u
	goto aP
aQ:
	bB = dN
	goto aR
aS:
	bC = bB
	goto aT
aU:
	bD = 0
	m.StepsLeft = b - 1
	dP = Fn2940(m, L, aJ, bD, -1)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bG = X
		bH = W
		bI = aM
		bJ = bD
		goto f
	}
	aO = dP
	goto aV
aW:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = Y + 12
	aQ = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn5061(m, 2859, aP, aO, aQ)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dV = m.G1
	if dV == bE {
		bG = aP
		bH = aQ
		bI = aO
		bJ = bE
		goto f
	}
	bF = dU
	goto aZ
a0:
	m.G0 = Y + 32
	bK = bF
	goto e
am:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	d8 = base.B2i32(Z == 10)
	if Z == 10 {
		S = d8
		T = Z
		s = n
		I = A
		J = o
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = bN
	c = Z
	N = base.B2i32(bN != 10)
	goto an
ao:
	if N != 0 {
		aU = aR
		e = n
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	bO = n + 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = c
	aS = bO
	goto ap
aq:
	bP = 0
	eb = m.G1
	if eb == 2 {
		goto a1
	}
	aa = c
	bR = bP
a2:
	ei = m.G1
	if ei == 2 {
		goto a3
	}
	bS = bP
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	ac = bR
a6:
	er = m.G1
	bT = 0
	if base.B2i32(er == bT)|base.B2i32(bS == bT) != 0 {
		goto a7
	}
	bU = aa
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eE = m.G1
	if eE == 1 {
		f = aS
		g = c
		h = n
		i = N
		j = o
		k = 2
		goto a
	}
	aT = bW
	goto ar
a1:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eh = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aa = eg
	bR = eh
	goto a2
ba:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = ac
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	bW = 0
	goto g
a3:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bS = eo
	goto a4
a5:
	eq = m.G0
	ab = eq - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	ac = ab
	goto a6
a7:
	m.StepsLeft = b - 1
	es = Fn171(m, 2, ac)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto ba
	}
	bU = es
	goto a8
a9:
	m.G0 = ac + 16
	bW = bU
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	ad = p + 16
	goto au
av:
	m.StepsLeft = b - 1
	eI = Fn5058(m, 2, ad)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		f = ad
		g = c
		h = e
		i = N
		j = o
		k = 3
		goto a
	}
	ae = eI
	goto aw
ax:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	af = eL
	goto ay
az:
	m.StepsLeft = b - 1
	eN = Fn355(m, ae, c, af)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = ae
		g = c
		h = e
		i = af
		j = o
		k = 4
		goto a
	}
	aV = eN
	goto aA
aB:
	if aV < 0 {
		goto bb
	}
bc:
	bX = e + 4
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	t = bX
	aW = bY
	goto aC
bb:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto bc
aD:
	m.StepsLeft = b - 1
	eR = Fn5058(m, 2, p)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		f = t
		g = c
		h = e
		i = aW
		j = o
		k = 5
		goto a
	}
	ag = eR
	goto aE
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(t)))
	D = eU
	goto aG
aH:
	m.StepsLeft = b - 1
	eW = Fn355(m, ag, c, D)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = t
		g = c
		h = e
		i = ag
		j = D
		k = 6
		goto a
	}
	O = eW
	goto aI
aJ:
	if O <= 0 {
		S = t
		T = c
		s = e
		I = O
		J = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	S = t
	T = c
	s = e
	I = O
	J = D
	goto b
z:
	aj = 0
	e0 = m.G1
	if e0 == 2 {
		goto bd
	}
	aX = ah
	ak = 3073
	aY = aj
	Q = 436
	aZ = ai
	bZ = aj
be:
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	a0 = aj
bg:
	fi = m.G1
	if fi == 0 {
		goto bh
	}
	al = aX
	a2 = aY
	am = bZ
bi:
	fk = m.G1
	if al != 0 {
		goto bj
	}
	b0 = 1
bk:
	a3 = 0
	fl = m.G1
	if base.B2i32(fl == a3)|base.B2i32(a0 == a3) != 0 {
		goto bl
	}
	b1 = a3
bm:
	if b1 != 0 {
		goto bn
	}
	a4 = a2
bo:
	fo = m.G1
	if fo == 0 {
		goto bp
	}
	a5 = al
	a6 = ak
bq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(a0 == 1) != 0 {
		goto br
	}
	b4 = Q
bs:
	ft = m.G1
	if ft == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fD = m.G1
	if fD == 1 {
		f = ah
		g = ai
		h = E
		i = F
		j = P
		k = 7
		goto a
	}
	ca = b9
	goto A
bd:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 24
	e4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(G)))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aX = e5
	ak = e6
	aY = e7
	Q = e8
	aZ = e9
	bZ = fa
	goto be
i:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = b8
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = am
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	b9 = 0
	goto h
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	a0 = fh
	goto bg
bh:
	fj = m.G0
	v = fj - 32
	m.G0 = v
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aX
	al = base.B2i32(Q == a1)
	a2 = a1
	am = v
	goto bi
bj:
	b0 = fk
	goto bk
bl:
	b1 = b0
	goto bm
bn:
	b2 = 0
	m.StepsLeft = b - 1
	fm = Fn2940(m, Q, aZ, b2, -1)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		b5 = al
		b6 = ak
		b7 = a2
		b8 = b2
		goto i
	}
	a4 = fm
	goto bo
bp:
	fp = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = am + 12
	a6 = fp
	goto bq
br:
	m.StepsLeft = b - 1
	fr = Fn5061(m, 2859, a5, a4, a6)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	fs = m.G1
	if fs == b3 {
		b5 = a5
		b6 = a6
		b7 = a4
		b8 = b3
		goto i
	}
	b4 = fr
	goto bs
bt:
	m.G0 = am + 32
	b9 = b4
	goto h
B:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	cb = base.B2i32(an == 10)
	if an == 10 {
		S = cb
		T = an
		s = E
		I = F
		J = P
		goto b
	}
	a7 = cb
	R = an
	goto C
D:
	m.StepsLeft = b - 1
	Fn774(m, R, R, E)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = a7
		g = R
		h = E
		i = F
		j = P
		k = 8
		goto a
	}
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = base.B2i32(cc == 10)
	ap = cc
	goto G
H:
	if ao != 0 {
		cl = ao
		a9 = s
		goto L
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aq = fJ
	goto I
J:
	cd = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	ar = aq
	cf = cd
bv:
	fS = m.G1
	if fS == 2 {
		goto bw
	}
	cg = cd
bx:
	fZ = m.G1
	if fZ == 0 {
		goto by
	}
	at = cf
bz:
	f1 = m.G1
	ch = 0
	if base.B2i32(f1 == ch)|base.B2i32(cg == ch) != 0 {
		goto bA
	}
	ci = ar
bB:
	f4 = m.G1
	if f4 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ge = m.G1
	if ge == 1 {
		f = aq
		g = ap
		h = s
		i = I
		j = J
		k = 9
		goto a
	}
	a8 = ck
	goto K
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ar = fQ
	cf = fR
	goto bv
bD:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ar
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = at
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	ck = 0
	goto j
bw:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	cg = fY
	goto bx
by:
	f0 = m.G0
	as = f0 - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	at = as
	goto bz
bA:
	m.StepsLeft = b - 1
	f2 = Fn171(m, 2, at)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bD
	}
	ci = f2
	goto bB
bC:
	m.G0 = at + 16
	ck = ci
	goto j
M:
	ba = 2
	cm = 0
	gh = m.G1
	if gh == ba {
		goto bE
	}
	au = ba
	co = cm
bF:
	gp = m.G1
	if gp == 2 {
		goto bG
	}
	cp = cm
bH:
	gw = m.G1
	if gw == 0 {
		goto bI
	}
	aw = co
bJ:
	gy = m.G1
	cq = 0
	if base.B2i32(gy == cq)|base.B2i32(cp == cq) != 0 {
		goto bK
	}
	cr = au
bL:
	gB = m.G1
	if gB == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gL = m.G1
	if gL == 1 {
		f = cl
		g = ap
		h = a9
		i = I
		j = J
		k = 10
		goto a
	}
	cu = ct
	goto N
bE:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 8
	gl = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(cn)))
	gn = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	au = gm
	co = gn
	goto bF
bN:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = au
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aw
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 8
	ct = 0
	goto k
bG:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cp = gv
	goto bH
bI:
	gx = m.G0
	av = gx - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = ba
	aw = av
	goto bJ
bK:
	m.StepsLeft = b - 1
	gz = Fn171(m, 2, aw)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bN
	}
	cr = gz
	goto bL
bM:
	m.G0 = aw + 16
	ct = cr
	goto k
O:
	m.G0 = p + 32
	m.StepsLeft = b
	return bb
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cy, cz, cA, cB, cC, g, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var d, S, at, bh, T, au, U, bi, av, cM, cN, cO, cP, cQ, cR, cS int32
	var e, cT, bj, bk, aw, J, cU, bl, bm, cV, cW, cX, cY, cZ, ax, c0 int32
	var c1, c2, V, ay, bn, c3, c4, c5, c6, c7, c8, c9, bo, da, db, az int32
	var dc, bp, dd, de, bq, df, dg, dh, di, dj, dk, dl, aA, dm, dn, do int32
	var br, dp, c, dq, dr, ds, dt, du, bs, u, W, h, dv, bt, bu, v int32
	var K, bv, dw, dx, X, dy, dz, dA, dB, dC, dD, dE, dF, Y, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, bw, dO, dP, bx, dQ, dR, dS, dT, dU, dV int32
	var by, dW, dX, dY, dZ, d0, bz, bA, d1, f, d2, bB, aB, aC, aD, d3 int32
	var aE, bC, d4, d5, Z, d6, bD, aF, aG, d7, d8, d9, z, ea, bE, bF int32
	var bG, A, bH, bI, eb, bJ, bK, i, B, ec, ed, aa, ee, bL, ef, eg int32
	var eh, ei, ej, aH, ek, el, em, ab, aI, bM, en, eo, ep, eq, er, es int32
	var et, bN, eu, ev, aJ, ew, bO, bP, ex, ey, bQ, ez, eA, eB, eC, eD int32
	var eE, eF, aK, eG, eH, eI, bR, eJ, ac, eK, eL, ad, eM, eN, eO, eP int32
	var eQ, eR, ae, eS, eT, eU, eV, af, aL, aM, aN, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, bS, bT, e4, e5, bU, e6, e7, e8, e9, fa, fb, fc, ag int32
	var fd, fe, ff, bV, fg, ah, fh, bW, aO, bX, bY, fi, bZ, aP, L, aQ int32
	var C, D, w, fj, fk, fl, fm, E, ai, fn, b0, fo, aj, fp, fq, fr int32
	var fs, ft, aR, fu, fv, fw, b1, b2, b3, fx, fy, fz, fA, fB, fC, fD int32
	var ak, fE, fF, fG, fH, N, O, al, fI, b4, fJ, b5, fK, fL, aS, fM int32
	var am, fN, fO, b6, fP, F, fQ, b7, aT, fR, fS, fT, b8, fU, aU, aV int32
	var aW, fV, fW, fX, fY, fZ, f0, aX, f1, f2, f3, aY, f4, b9, G, f5 int32
	var aZ, f6, f7, f8, f9, ga, a0, gb, gc, gd, a1, a2, ca, ge, gf, gg int32
	var gh, gi, gj, gk, cb, gl, gm, an, a3, gn, cc, gp, gq, cd, gr, gs int32
	var gt, gu, gv, gw, gx, a4, gy, gz, gA, ce, gB, x, gC, gD, ao, gE int32
	var gF, gG, gH, gI, H, gJ, gK, gL, gM, gN, gO, a5, ap, a6, aq, a7 int32
	var cf, gP, gQ, gR, gS, gT, gU, gV, a8, gW, gX, y, a9, ar, ba, as int32
	var gY, cg, bb, gZ, ch, ci, g0, g1, bc, g2, g3, bd, be, g4, g5, cj int32
	var g6, g7, ck, cl, cm, cn, g8, g9, ha, hb, hc, hd, I, he, hf, hg int32
	var hh, hi, co, bf, cp, cq, cr, cs, hj, hk, P, ct, Q, cu, R, cv int32
	var cw, cx, bg, hl, hm, hn, j, k, l, n, o, p, q, r, ho, hp int32
	var hq, hr, hs, ht, s, hu, hv, hw int32
	_ = g5
	t = 0
	cy = m.G1
	if cy == 2 {
		goto n
	}
	d = l0
	S = l1
	at = l2
	bh = t
	T = t
	au = t
	U = t
	bi = t
	av = t
o:
	cM = m.G1
	if cM == 2 {
		goto p
	}
	e = t
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	aw = bh
	J = bi
s:
	cU = m.G1
	bl = 0
	if base.B2i32(cU == bl)|base.B2i32(e == bl) != 0 {
		goto t
	}
	c = au
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	u = S
	W = aw
	h = av
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	bt = W
	bu = T
y:
	v = bt
	K = bu
	bv = U
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = m.G1
	if dw == 0 {
		goto A
	}
	X = bv
B:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	f = X
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	aC = v
	aD = K
F:
	d3 = m.G1
	if d3 == 0 {
		aP = d
		L = u
		aQ = aC
		C = aD
		D = f
		w = h
		goto e
	}
	aE = aC
	bC = aD
G:
	d4 = m.G1
	if d4 == 0 {
		goto H
	}
	Z = bC
I:
	d6 = m.G1
	if Z != 0 {
		goto J
	}
	bD = 1
K:
	if bD != 0 {
		goto L
	}
	bG = aE
	A = Z
M:
	bH = 1
	if d <= bH {
		goto N
	}
	bI = d
O:
	eb = m.G1
	if eb != 0 {
		goto P
	}
	bJ = bI
Q:
	bK = d
	i = u
	B = bJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = m.G1
	if ec == 0 {
		goto S
	}
	aa = bK
T:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	ac = aa
V:
	eK = m.G1
	if eK == 0 {
		goto W
	}
	ad = ac
X:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	ah = ad
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	bX = i
	bY = B
ab:
	fi = m.G1
	if fi != 0 {
		goto ac
	}
	bZ = 449
ad:
	aP = ah
	L = bX
	aQ = bY
	C = A
	D = f
	w = bZ
e:
	fj = m.G1
	if fj == 0 {
		goto ae
	}
	E = aP
	ai = aQ
af:
	fn = m.G1
	if E != 0 {
		goto ag
	}
	b0 = 1
ah:
	if b0 != 0 {
		goto ai
	}
	G = ai
aj:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	x = L
al:
	gC = m.G1
	if gC == 0 {
		goto am
	}
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
ap:
	hi = m.G1
	if hi == 0 {
		goto aq
	}
	co = E
	bf = x
	cp = G
	cq = C
	cr = D
	cs = w
ar:
	hj = m.G1
	if hj == 0 {
		goto as
	}
	bg = cp
at:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
av:
	hn = m.G1
	if hn == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 36
	cC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cD
	S = cL
	at = cE
	bh = cF
	T = cG
	au = cH
	U = cI
	bi = cJ
	av = cK
	goto o
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = r
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = q
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 36
	m.StepsLeft = b
	return 0
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	e = cS
	goto q
r:
	bj = m.G0
	bk = bj - 16
	m.G0 = bk
	aw = bj
	J = bk
	goto s
t:
	bm = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	V = d
	ay = S
	bn = bm
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	bo = bm
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	az = bn
aC:
	dc = m.G1
	bp = 0
	if base.B2i32(dc == bp)|base.B2i32(bo == bp) != 0 {
		goto aD
	}
	bq = V
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dp = m.G1
	if dp == 1 {
		j = d
		k = S
		l = aw
		n = T
		o = au
		p = U
		q = av
		r = 0
		goto a
	}
	c = br
	goto u
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	V = c0
	ay = c1
	bn = c2
	goto ay
aG:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	br = 0
	goto f
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bo = c9
	goto aA
aB:
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	az = db
	goto aC
aD:
	m.StepsLeft = b - 1
	dd = Fn172(m, az, V, ay)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aG
	}
	bq = dd
	goto aE
aF:
	br = bq
	goto f
v:
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+552)))
	m.StepsLeft = b - 1
	Fn1501(m, ds, c)
	a = m.M
	b = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dt&32 != 0 {
		goto aH
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = du
aI:
	u = bs
	W = base.B2i32(d <= 0)
	h = 448
	goto w
aH:
	bs = c + 8
	goto aI
x:
	if W != 0 {
		aP = d
		L = u
		aQ = W
		C = T
		D = U
		w = h
		goto e
	}
	bt = u
	bu = d
	goto y
A:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	X = dx
	goto B
C:
	dz = m.G1
	if dz == 2 {
		goto aJ
	}
	Y = X
aK:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aL
	}
	bw = 0
aM:
	if base.B2i32(dG == 0)|base.B2i32(bw == 0) != 0 {
		goto aN
	}
	bx = Y
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = 1
	d1 = m.G1
	if d1 == bA {
		j = d
		k = u
		l = v
		n = K
		o = c
		p = X
		q = h
		r = bA
		goto a
	}
	f = bz
	goto D
aJ:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	Y = dF
	goto aK
aQ:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + by
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = Y
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + by
	bz = 0
	goto g
aL:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bw = dN
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn2847(m, Y, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aQ
	}
	bx = dO
	goto aO
aP:
	bz = bx
	goto g
E:
	if f == 2 {
		aE = v
		bC = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	bB = v + 4
	aB = K - 1
	if aB != 0 {
		v = bB
		K = aB
		bv = f
		goto z
	}
	aC = bB
	aD = aB
	goto F
H:
	d5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = d5
	goto I
J:
	bD = d6
	goto K
L:
	aF = aE
	aG = Z
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 2) != 0 {
		goto aS
	}
	z = aG
aT:
	ea = m.G1
	if ea == 0 {
		goto aU
	}
	bF = aF
aV:
	bG = bF
	A = z
	goto M
aS:
	m.StepsLeft = b - 1
	d8 = Fn4342(m, 16822068, 7)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		j = d
		k = u
		l = aF
		n = aG
		o = c
		p = f
		q = h
		r = 2
		goto a
	}
	z = d8
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[10])) = z
	bE = base.B2i32(z == 0)
	if z == 0 {
		aF = bE
		aG = z
		goto aR
	}
	bF = bE
	goto aV
N:
	bI = bH
	goto O
P:
	bJ = bG
	goto Q
S:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = ed
	goto T
U:
	bL = 0
	ef = m.G1
	if ef == 2 {
		goto aW
	}
	ab = aa
	aI = 3073
	bM = bL
aX:
	en = m.G1
	if en == 2 {
		goto aY
	}
	bN = bL
aZ:
	eu = m.G1
	if eu == 0 {
		goto a0
	}
	aJ = bM
a1:
	ew = m.G1
	bO = 0
	if base.B2i32(ew == bO)|base.B2i32(bN == bO) != 0 {
		goto a2
	}
	bQ = ab
a3:
	ez = m.G1
	if ez == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eJ = m.G1
	if eJ == 1 {
		j = aa
		k = i
		l = B
		n = A
		o = c
		p = f
		q = h
		r = 3
		goto a
	}
	ac = bR
	goto V
aW:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	el = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ab = ek
	aI = el
	bM = em
	goto aX
a5:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bP
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ab
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bR = 0
	goto h
aY:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bN = et
	goto aZ
a0:
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = ev
	goto a1
a2:
	bP = 0
	m.StepsLeft = b - 1
	ex = Fn4926(m, aJ, ab, aI, bP)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto a5
	}
	bQ = ex
	goto a3
a4:
	bR = bQ
	goto h
W:
	if ac == 0 {
		co = ac
		bf = i
		cp = B
		cq = A
		cr = f
		cs = h
		goto ar
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = eL
	goto X
Y:
	eN = m.G1
	if eN == 2 {
		goto a6
	}
	af = ad
	aL = A
	aM = 1
	aN = 17109220
a7:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto a8
	}
	bS = 0
a9:
	if base.B2i32(eW == 0)|base.B2i32(bS == 0) != 0 {
		goto ba
	}
	bU = af
bb:
	e6 = m.G1
	if e6 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fg = m.G1
	if fg == 1 {
		j = ad
		k = i
		l = B
		n = A
		o = c
		p = f
		q = h
		r = 4
		goto a
	}
	ah = bV
	goto Z
a6:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)))
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = eS
	aL = eT
	aM = eU
	aN = eV
	goto a7
bd:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	bV = 0
	goto i
a8:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bS = e3
	goto a9
ba:
	bT = 1
	m.StepsLeft = b - 1
	e4 = Fn4948(m, af, aL, aM, aN, bT)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == bT {
		goto bd
	}
	bU = e4
	goto bb
bc:
	bV = bU
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	bW = i + 4
	aO = B - 1
	if aO != 0 {
		bK = ah
		i = bW
		B = aO
		goto R
	}
	bX = bW
	bY = aO
	goto ab
ac:
	bZ = h
	goto ad
ae:
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+8)))
	m.StepsLeft = b - 1
	fm = Fn4896(m, fl)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(fm != 0)
	ai = 2
	goto af
ag:
	b0 = fn
	goto ah
ai:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 5) != 0 {
		goto be
	}
	b9 = ai
bf:
	G = b9
	goto aj
be:
	aj = 0
	fp = m.G1
	if fp == 2 {
		goto bg
	}
	b1 = aj
	b2 = aj
	b3 = aj
bh:
	fx = m.G1
	if fx == 2 {
		goto bi
	}
	ak = aj
bj:
	fE = m.G1
	if fE == 0 {
		goto bk
	}
	N = b1
	O = b2
	al = b3
bl:
	fI = m.G1
	if O != 0 {
		goto bm
	}
	b4 = 1
bn:
	if b4 != 0 {
		goto bo
	}
	am = N
bp:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(ak == 1) != 0 {
		goto bq
	}
	F = am
br:
	fQ = m.G1
	if fQ == 0 {
		goto bs
	}
	aT = O
bt:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(ak == 2) != 0 {
		goto bu
	}
	b8 = aT
bv:
	fU = m.G1
	if fU == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f4 = m.G1
	if f4 == 1 {
		j = E
		k = L
		l = ai
		n = C
		o = c
		p = D
		q = w
		r = 5
		goto a
	}
	b9 = aY
	goto bf
bg:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aR)))
	fv = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b1 = fu
	b2 = fw
	b3 = fv
	goto bh
d:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aW
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = al
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	aY = 0
	goto c
bi:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ak = fD
	goto bj
bk:
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	fG = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	N = fF
	O = base.B2i32(fG == 0)
	al = fH
	goto bl
bm:
	b4 = fI
	goto bn
bo:
	fJ = m.G1
	b5 = 0
	if base.B2i32(fJ == b5)|base.B2i32(ak == b5) != 0 {
		goto bx
	}
	aS = N
by:
	fM = m.G1
	if fM == 0 {
		goto bz
	}
	am = aS
	goto bp
bx:
	m.StepsLeft = b - 1
	fK = Fn1440(m, al, N, 8199, 8)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aU = N
		aV = O
		aW = 0
		goto d
	}
	aS = fK
	goto by
bz:
	aY = aS
	goto c
bq:
	m.StepsLeft = b - 1
	fO = Fn1440(m, al, am, 7, 20)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fP = m.G1
	if fP == b6 {
		aU = am
		aV = O
		aW = b6
		goto d
	}
	F = fO
	goto br
bs:
	b7 = F + 12
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	aT = b7
	goto bt
bu:
	m.StepsLeft = b - 1
	fS = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		aU = F
		aV = aT
		aW = 2
		goto d
	}
	b8 = fS
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(F+16))) = b8
	aY = F
	goto c
ak:
	aZ = 0
	f6 = m.G1
	if f6 == 2 {
		goto bA
	}
	a1 = 5
	a2 = aZ
	ca = aZ
bB:
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	cb = aZ
bD:
	gl = m.G1
	if gl == 0 {
		goto bE
	}
	an = a1
	a3 = ca
bF:
	gn = m.G1
	cc = 0
	if base.B2i32(gn == cc)|base.B2i32(cb == cc) != 0 {
		goto bG
	}
	cd = an
bH:
	gr = m.G1
	if gr == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gB = m.G1
	if gB == 1 {
		j = E
		k = L
		l = G
		n = C
		o = c
		p = D
		q = w
		r = 6
		goto a
	}
	x = ce
	goto al
bA:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(a0)))
	gc = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = gb
	a2 = gc
	ca = gd
	goto bB
bJ:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = an
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 12
	ce = 0
	goto j
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cb = gk
	goto bD
bE:
	gm = *(*int32)(unsafe.Add(a, _consts[1]))
	an = a1<<12 | 26
	a3 = gm
	goto bF
bG:
	m.StepsLeft = b - 1
	gp = Fn1440(m, a3, a2, an, 20)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bJ
	}
	cd = gp
	goto bH
bI:
	ce = cd
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(x+12))) = c
	*(*int32)(unsafe.Add(a, uint32(x+8))) = G
	goto an
ao:
	ao = 0
	gE = m.G1
	if gE == 2 {
		goto bK
	}
	a5 = at
	ap = 3073
	a6 = ao
	aq = w
	a7 = x
	cf = ao
bL:
	gP = m.G1
	if gP == 2 {
		goto bM
	}
	a8 = ao
bN:
	gW = m.G1
	if gW == 0 {
		goto bO
	}
	ar = a5
	ba = a6
	as = cf
bP:
	gY = m.G1
	if ar != 0 {
		goto bQ
	}
	cg = 1
bR:
	bb = 0
	gZ = m.G1
	if base.B2i32(gZ == bb)|base.B2i32(a8 == bb) != 0 {
		goto bS
	}
	ch = bb
bT:
	if ch != 0 {
		goto bU
	}
	bc = ba
bV:
	g2 = m.G1
	if g2 == 0 {
		goto bW
	}
	bd = ar
	be = ap
bX:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(a8 == 1) != 0 {
		goto bY
	}
bZ:
	g7 = m.G1
	if g7 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hh = m.G1
	if hh == 1 {
		j = E
		k = x
		l = G
		n = C
		o = c
		p = D
		q = w
		r = 7
		goto a
	}
	goto ap
bK:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 24
	gI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(H)))
	gK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(H)+20))
	a5 = gJ
	ap = gK
	a6 = gL
	aq = gM
	a7 = gN
	cf = gO
	goto bL
l:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = cn
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = as
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	goto k
bM:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	a8 = gV
	goto bN
bO:
	gX = m.G0
	y = gX - 32
	m.G0 = y
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a5
	ar = base.B2i32(aq == a9)
	ba = a9
	as = y
	goto bP
bQ:
	cg = gY
	goto bR
bS:
	ch = cg
	goto bT
bU:
	ci = 0
	m.StepsLeft = b - 1
	g0 = Fn2940(m, aq, a7, ci, -1)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		ck = ar
		cl = ap
		cm = ba
		cn = ci
		goto l
	}
	bc = g0
	goto bV
bW:
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = as + 12
	be = g3
	goto bX
bY:
	m.StepsLeft = b - 1
	g5 = Fn5061(m, 2859, bd, bc, be)
	a = m.M
	b = m.StepsLeft
	cj = 1
	g6 = m.G1
	if g6 == cj {
		ck = bd
		cl = be
		cm = bc
		cn = cj
		goto l
	}
	goto bZ
b0:
	m.G0 = as + 32
	goto k
aq:
	m.G0 = J + 16
	m.StepsLeft = b
	return G
as:
	hk = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(bf)))
	if P == 0 {
		goto m
	}
	if P&3 != 0 {
		goto m
	}
	Q = P + 4
b:
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cu != 0 {
		goto b1
	}
b2:
	cx = 0
b3:
	*(*int32)(unsafe.Add(a, uint32(J))) = cx
	bg = hk
	goto at
m:
	switch P {
	case 0:
		Q = 17863916
		goto b
	default:
	case 2:
		goto b4
	case 6:
		goto b5
	}
	if P&1 != 0 {
		goto b6
	}
	ct = 17865128
b7:
	Q = ct
	goto b
b5:
	Q = 17863912
	goto b
b4:
	Q = 17863908
	goto b
b6:
	ct = 17863836
	goto b7
b1:
	R = cu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(R&3 == 0)&base.B2i32(cv&8223 == 8194) != 0 {
		goto b9
	}
	if cv&31 != 28 {
		cx = R
		goto b3
	}
b9:
	cw = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if cw != 0 {
		R = cw
		goto b8
	}
	goto b2
au:
	m.StepsLeft = b - 1
	Fn1016(m, bg, 16902967, J)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		j = co
		k = bf
		l = bg
		n = cq
		o = c
		p = cr
		q = cs
		r = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ax, ay, az, aA, aB, s, aC, aD, aE, aF, aG, aH, aI, d, J int32
	var f, e, h, v, j, aJ, aK, aL, aM, aN, aO, aP, i, aQ, ag, aR int32
	var aS, aT, K, L, N, aU, ah, aV, w, x, aW, aX, ai, aY, t, aZ int32
	var a0, a1, O, P, a2, aj, ak, Q, y, z, a3, al, a4, a5, c, a6 int32
	var a7, a8, am, R, a9, S, g, ba, T, an, A, B, C, D, bb, bc int32
	var F, bd, be, bf, ao, U, V, W, X, bg, bh, G, bi, bj, bk, ap int32
	var Y, Z, aa, ab, bl, bm, H, bn, bo, bp, aq, ac, ad, ae, af, bq int32
	var br, I, bs, bt, bu, ar, as, at, au, av, aw, bv, bw, bx, k, l int32
	var n, o, p, q, r, by, bz, bA, bB, bC, bD, u, bE, bF, bG int32
	E = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	J = l1
	f = l2
	e = l3
	h = E
	v = E
	j = E
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	i = E
h:
	aQ = m.G1
	if aQ != 0 {
		goto i
	}
	ag = e - 2
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	N = v
l:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(i == ah) != 0 {
		goto m
	}
n:
	w = e
	x = N
d:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	t = j
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	Q = w
	y = h
	z = x
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	c = Q
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	A = c
	B = y
	C = z
	D = t
b:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	F = d
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	bf = m.G1
	if bf == 0 {
		goto z
	}
	ao = F
	U = A
	V = B
	W = C
	X = D
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	G = ao
C:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	ap = G
	Y = U
	Z = V
	aa = W
	ab = X
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	H = ap
I:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	aq = H
	ac = Y
	ad = Z
	ae = aa
	af = ab
M:
	bq = m.G1
	if bq == 0 {
		goto N
	}
	I = aq
O:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 6) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	ar = I
	as = f
	at = ac
	au = ad
	av = ae
	aw = af
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 7) != 0 {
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
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	d = aC
	J = aD
	f = aE
	e = aF
	h = aI
	v = aG
	j = aH
	goto f
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = r
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	i = aP
	goto h
i:
	ag = 0
	goto j
k:
	switch ag {
	case 0:
		w = e
		x = v
		goto d
	default:
	case 4, 8:
		goto W
	}
	if e == 0 {
		A = e
		B = h
		C = v
		D = j
		goto b
	}
	if e&3 != 0 {
		A = e
		B = h
		C = v
		D = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = base.B2i32(K&31 != 8)
	if K&31 != 8 {
		A = e
		B = h
		C = L
		D = j
		goto b
	}
	if K&2048 != 0 {
		ao = d
		U = e
		V = h
		W = L
		X = j
		goto A
	}
	N = L
	goto l
W:
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+44)))
	w = aT
	x = v
	goto d
m:
	m.StepsLeft = b - 1
	Fn1626(m, e, 475, 10)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		k = d
		l = f
		n = e
		o = h
		p = N
		q = j
		r = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aX = Fn2817(m, w)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aY = m.G1
	if aY == ai {
		k = d
		l = f
		n = w
		o = h
		p = x
		q = j
		r = ai
		goto a
	}
	t = aX
	goto p
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a0 != 0 {
		ap = d
		Y = w
		Z = h
		aa = x
		ab = t
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	P = O + 24
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	ak = base.B2i32(aj == 0)
	if aj == 0 {
		aq = d
		ac = ak
		ad = P
		ae = O
		af = t
		goto M
	}
	Q = ak
	y = P
	z = O
	goto r
s:
	al = 1
	m.StepsLeft = b - 1
	a4 = Fn1441(m, al, 18700)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == al {
		k = d
		l = f
		n = Q
		o = y
		p = z
		q = t
		r = 2
		goto a
	}
	c = a4
	goto t
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	a8 = a7&231 | f<<3
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint8(a8)
	am = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	R = c + 44
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, R, a9, int32(6256))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	S = base.I32_wrap_i64(base.I64_extend_i32_u(am) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	g = Fn6052(m, S)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if ba&3 == 0 {
		goto c
	}
	if S == 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), S)
c:
	if g == 0 {
		ar = d
		as = g
		at = c
		au = y
		av = z
		aw = t
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	if T != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = an
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 17857244
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = an
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	m.StepsLeft = b
	return d
X:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = g
	goto Y
v:
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	F = bc
	goto w
x:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16829318, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = F
		l = f
		n = A
		o = B
		p = C
		q = D
		r = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	G = bh
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16820624, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		k = G
		l = f
		n = U
		o = V
		p = W
		q = X
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	H = bm
	goto I
J:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16851748, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		k = H
		l = f
		n = Y
		o = Z
		p = aa
		q = ab
		r = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	br = *(*int32)(unsafe.Add(a, _consts[21]))
	I = br
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16861142, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = I
		l = f
		n = ac
		o = ad
		p = ae
		q = af
		r = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = ar
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ah, ai, aj, ak, al, i, am, an, ao, ap, p, q, H, I, aq int32
	var ar, as, at, au, av, aw, r, ax, ay, az, aA, aB, aC, J, s, K int32
	var t, aD, aE, j, aF, L, N, aG, aH, k, aI, aJ, aK, aL, aM, aN int32
	var f, aO, aP, aQ, aR, aS, l, O, u, v, w, aT, aU, aV, aW, aX int32
	var aY, aZ, P, a0, a1, x, a2, Q, a3, a4, a5, a6, a7, d, a8, a9 int32
	var ba, bb, bc, bd, be, n, R, y, S, z, A, B, bf, bg, bh, bi int32
	var bj, bk, bl, T, bm, C, U, g, bn, V, bo, D, bp, W, bq, br int32
	var X, bs, E, F, G, bt, Y, bu, bv, Z, bw, bx, by, bz, bA, bB int32
	var bC, e, bD, bE, bF, aa, bG, ab, bH, bI, bJ, bK, bL, bM, bN, h int32
	var bO, bP, bQ, ac, ad, bR, ae, bS, af, ag, bT, bU, bV, bW, bX, bY int32
	var o, bZ, b0, b1 int32
	c = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	p = l0
	q = l1
	H = l2
	I = c
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	r = c
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	s = H
	K = c
	t = I
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	j = p
k:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(r == L) != 0 {
		goto l
	}
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	k = j
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	ae = k
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = am
	q = an
	H = ao
	I = ap
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ag
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	r = aw
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	aA = Fn4895(m, az)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	J = *(*int32)(unsafe.Add(a, uint32(aC+136)))
	s = J
	K = base.B2i32(J != 2)
	t = aA
	goto i
j:
	if K != 0 {
		k = p
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	j = aE
	goto k
l:
	N = 0
	m.StepsLeft = b - 1
	Fn1016(m, j, 16914939, N)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		af = j
		ag = N
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aJ = m.G1
	if aJ == 2 {
		goto s
	}
	l = s
	O = c
	u = k
	v = q
	w = t
t:
	aT = m.G1
	if aT == 2 {
		goto u
	}
	P = 0
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	x = O
x:
	a2 = m.G1
	Q = 0
	if base.B2i32(a2 == Q)|base.B2i32(P == Q) != 0 {
		goto y
	}
	ab = l
z:
	bH = m.G1
	if bH == 0 {
		ac = ab
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bR = m.G1
	if bR == ad {
		af = k
		ag = ad
		goto a
	}
	ae = ac
	goto q
s:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = aO
	O = aS
	u = aP
	v = aQ
	w = aR
	goto t
A:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ac = 0
	goto b
u:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = aZ
	goto v
w:
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	x = a1
	goto x
y:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	n = l
	R = c
	y = w
	S = c
	z = x
	A = u
	B = v
C:
	bf = m.G1
	if bf == 2 {
		goto D
	}
	T = c
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	E = R
	F = y
	G = S
G:
	bt = m.G1
	Y = 0
	if base.B2i32(bt == Y)|base.B2i32(T == Y) != 0 {
		goto H
	}
	Z = n
I:
	bw = m.G1
	if bw == 0 {
		aa = Z
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		goto A
	}
	ab = aa
	goto z
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = a8
	R = bb
	y = be
	S = bc
	z = bd
	A = a9
	B = ba
	goto C
J:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	aa = 0
	goto c
D:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	T = bl
	goto E
F:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(C+8)))
	g = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bn&2 == 0 {
		goto K
	}
	W = g
L:
	bq = *(*int32)(unsafe.Add(a, uint32(W-4)))
	*(*int32)(unsafe.Add(a, uint32(C - -64))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = br | 2048
	if y != 0 {
		goto M
	}
	X = 0
N:
	bs = *(*int32)(unsafe.Add(a, uint32(U+12)))
	E = X
	F = bs
	G = C
	goto G
K:
	V = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V-4)))
	D = bo & -4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bp&2 == 0 {
		V = D
		goto O
	}
	W = D
	goto L
M:
	X = 3
	goto N
H:
	m.StepsLeft = b - 1
	bu = Fn5048(m, G, n, z, A, B, E, F)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto J
	}
	Z = bu
	goto I
r:
	m.StepsLeft = b
	return ae
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bt, bu, bv, bw, bx, f, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, P, A, v, w, C, al, L, am, an, D, E, F, bK int32
	var bL, bM, bN, bO, bP, bQ, i, bR, aF, bS, bT, ao, bU, bV, aG, bW int32
	var bX, aH, Q, ap, aI, aJ, bY, N, G, R, S, d, bZ, aK, aq, ar int32
	var b0, b1, aL, b2, aM, as, c, b3, aN, aO, aP, b4, aQ, T, U, b5 int32
	var aR, b6, b7, b8, b9, ca, aS, cb, cc, V, aT, cd, ce, cf, cg, ch int32
	var ci, cj, aU, ck, cl, at, cm, aV, cn, co, aW, cp, cq, cr, cs, ct int32
	var cu, cv, aX, cw, cx, cy, aY, cz, e, cA, cB, W, cC, cD, cE, aZ int32
	var cF, a0, a1, a2, a3, B, x, a4, y, z, a5, cG, a6, au, H, cH int32
	var a7, cI, cJ, a8, a9, ba, X, I, J, cK, av, aw, cL, cM, ax, cN int32
	var Y, K, cO, bb, Z, cP, cQ, cR, aa, cS, ay, cT, cU, cV, cW, cX int32
	var az, cY, cZ, c0, O, bc, bd, c1, c2, c3, c4, c5, c6, c7, aA, c8 int32
	var c9, da, ab, aB, db, be, dc, dd, h, de, df, dg, bf, dh, di, bg int32
	var bh, aC, bi, dj, bj, bk, bl, bm, dk, dl, dm, dn, do, dp, aD, dq int32
	var dr, ds, bn, dt, ac, du, dv, dw, ad, ae, af, ag, dx, ah, bo, dy int32
	var dz, bp, ai, aE, bq, br, dA, aj, ak, dB, dC, dD, bs, dE, k, l int32
	var n, o, p, q, r, s, t, u, dF, dG, dH, dI, dJ, dK, g, dL int32
	var dM, dN int32
	j = 0
	bt = m.G1
	if bt == 2 {
		goto j
	}
	P = l0
	A = l1
	v = l2
	w = l3
	C = j
	al = j
	L = j
	am = j
	an = j
	D = j
	E = j
	F = j
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	i = j
m:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(i == aF) != 0 {
		goto n
	}
	ao = P
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	G = ao
	R = al
	S = am
	d = an
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	ar = R
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	aM = S
u:
	as = ar
	c = aM
d:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	T = G
	U = as
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	e = L
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	W = T
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	aZ = W
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	a1 = aZ
	a2 = U
	a3 = D
	B = F
E:
	x = a1
	a4 = C
	y = a2
	z = a3
	a5 = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = m.G1
	if cG == 0 {
		goto G
	}
	au = a4
	H = a5
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	X = x
	I = au
	J = H
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	aw = X
L:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	ax = aw
e:
	cN = m.G1
	if cN == 0 {
		goto O
	}
	Y = ax
	K = y
P:
	cO = m.G1
	if cO == 0 {
		goto Q
	}
	Z = Y
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	cR = m.G1
	if cR == 0 {
		goto U
	}
	aa = Z
V:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
	ac = aa
X:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
Z:
	dw = m.G1
	if dw == 0 {
		goto aa
	}
	ad = ac
	ae = I
	af = K
	ag = J
f:
	dx = m.G1
	if dx == 0 {
		goto ab
	}
	ak = ae
ac:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(i == 8) != 0 {
		goto ad
	}
	bs = ak
ae:
	dE = m.G1
	if dE == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 48
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = by
	A = bJ
	v = bz
	w = bA
	C = bB
	al = bC
	L = bD
	am = bF
	an = bE
	D = bG
	E = bH
	F = bI
	goto k
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = u
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 48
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
	i = bQ
	goto m
n:
	m.StepsLeft = b - 1
	bS = Fn1043(m, P, 17109404)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = P
		l = C
		n = al
		o = L
		p = am
		q = an
		r = D
		s = E
		t = F
		u = 0
		goto a
	}
	ao = bS
	goto o
p:
	bV = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if aG&8192 != 0 {
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aH = bW
	Q = bX
ah:
	ap = 2
	if Q == 0 {
		N = ap
		goto b
	}
	if w < 0 {
		goto ai
	}
	if Q <= w {
		N = ap
		goto b
	}
	aJ = w
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(aH+aJ<<2)))
	N = bY
b:
	G = N
	R = base.B2i32(N == 2)
	S = 0
	d = bV
	goto q
ag:
	aH = v + 8
	Q = int32(uint32(aG)>>15) & 127
	goto ah
ai:
	aI = Q + w
	if 0 <= aI {
		aJ = aI
		goto aj
	}
	N = ap
	goto b
r:
	if R != 0 {
		as = R
		c = S
		goto d
	}
	aK = 0
	aq = base.B2i32(G&1 == aK)
	if aq != aK {
		ar = aq
		goto s
	}
	as = aq
	c = G >> 1
	goto d
t:
	m.StepsLeft = b - 1
	b1 = Fn2657(m, G)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b2 = m.G1
	if b2 == aL {
		k = G
		l = C
		n = ar
		o = L
		p = S
		q = d
		r = D
		s = E
		t = F
		u = aL
		goto a
	}
	aM = b1
	goto u
v:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = 0
	aP = base.B2i32(aN&8192 == aO)
	if aP == aO {
		goto ak
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aQ = b4
al:
	T = aQ + 1
	U = aP
	goto w
ak:
	aQ = int32(uint32(aN)>>15) & 127
	goto al
x:
	aR = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	V = T
	aT = aR
an:
	cd = m.G1
	if cd == 2 {
		goto ao
	}
	aU = aR
ap:
	ck = m.G1
	if ck == 0 {
		goto aq
	}
	at = aT
ar:
	cm = m.G1
	aV = 0
	if base.B2i32(cm == aV)|base.B2i32(aU == aV) != 0 {
		goto as
	}
	aW = V
at:
	cp = m.G1
	if cp == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		k = T
		l = C
		n = U
		o = L
		p = c
		q = d
		r = D
		s = E
		t = F
		u = 2
		goto a
	}
	e = aY
	goto y
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aS)))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	V = cb
	aT = cc
	goto an
av:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = V
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = at
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aY = 0
	goto g
ao:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aU = cj
	goto ap
aq:
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	at = cl
	goto ar
as:
	m.StepsLeft = b - 1
	cn = Fn169(m, at, V)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto av
	}
	aW = cn
	goto at
au:
	aY = aW
	goto g
z:
	cB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	W = cB
	goto A
B:
	m.StepsLeft = b - 1
	cD = Fn183(m, e, W)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		k = W
		l = C
		n = U
		o = e
		p = c
		q = d
		r = D
		s = E
		t = F
		u = 3
		goto a
	}
	aZ = cD
	goto C
D:
	a0 = 0
	a1 = a0
	a2 = d + 8
	a3 = a0
	B = d + 16
	goto E
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	au = a6 & 8192
	H = a6
	goto H
I:
	if au == 0 {
		goto aw
	}
	a8 = base.B2i32(uint32(x) < uint32(int32(uint32(H)>>15)&127))
	if uint32(x) < uint32(int32(uint32(H)>>15)&127) {
		ad = x
		ae = y
		af = y
		ag = a8
		goto f
	}
	a9 = y
	ba = a8
ax:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = e
	X = base.B2i32(e == 0)
	I = a9
	J = ba
	goto J
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	cI = base.B2i32(a7 <= x)
	if a7 <= x {
		a9 = cI
		ba = H
		goto ax
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = x
	ae = cJ
	af = y
	ag = H
	goto f
K:
	if X != 0 {
		ax = X
		goto e
	}
	av = e & 3
	if av != 0 {
		ax = av
		goto e
	}
	aw = av
	goto L
M:
	m.StepsLeft = b - 1
	Fn1499(m, A, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		k = aw
		l = I
		n = y
		o = e
		p = c
		q = d
		r = z
		s = J
		t = B
		u = 4
		goto a
	}
	goto N
O:
	Y = c + 1
	K = base.B2i32(c+1073741825 < 0)
	goto P
Q:
	if K != 0 {
		aa = Y
		goto V
	}
	bb = 1
	Z = Y<<(uint(bb)%32) | bb
	goto R
S:
	m.StepsLeft = b - 1
	Fn181(m, v, w, Z)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = Z
		l = I
		n = K
		o = e
		p = c
		q = d
		r = z
		s = J
		t = B
		u = 5
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return A
W:
	ay = 0
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	O = aa
	bc = ay
	bd = ay
az:
	c1 = m.G1
	if c1 == 2 {
		goto aA
	}
	aA = ay
aB:
	c8 = m.G1
	if c8 == 0 {
		goto aC
	}
	ab = bc
	aB = bd
aD:
	db = m.G1
	be = 0
	if base.B2i32(db == be)|base.B2i32(aA == be) != 0 {
		goto aE
	}
	h = ab
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
aH:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aA == 1) != 0 {
		goto aI
	}
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		k = aa
		l = I
		n = K
		o = e
		p = c
		q = d
		r = z
		s = J
		t = B
		u = 6
		goto a
	}
	ac = bn
	goto X
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(az)))
	cZ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	O = cY
	bc = c0
	bd = cZ
	goto az
i:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bm
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = O
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bn = 0
	goto h
aA:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aA = c7
	goto aB
aC:
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = da
	aB = c9
	goto aD
aE:
	m.StepsLeft = b - 1
	dc = Fn1440(m, ab, aB, 10, 20)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bl = ab
		bm = 0
		goto i
	}
	h = dc
	goto aF
aG:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = df&-253953 | 57344
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4765(m, h)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dh = m.G1
	if dh == bf {
		bl = h
		bm = bf
		goto i
	}
	goto aJ
aK:
	bg = O >> 31
	bh = bg ^ O - bg
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC&16384 != 0 {
		goto aL
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bh
	bj = aC
	bk = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bk
	if O < 0 {
		goto aN
	}
aO:
	bn = h
	goto h
aL:
	bi = aC&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	bj = bi
	bk = bh
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(h))) = bj & -8193
	goto aO
Y:
	m.StepsLeft = b - 1
	Fn181(m, v, w, ac)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = ac
		l = I
		n = K
		o = e
		p = c
		q = d
		r = z
		s = J
		t = B
		u = 7
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return A
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(ae+z)))
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bo&8192 != 0 {
		goto aP
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	dz = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bp = dy
	ai = dz
aQ:
	aE = 2
	if ai == 0 {
		aj = aE
		goto c
	}
	if c < 0 {
		goto aR
	}
	if ai <= c {
		aj = aE
		goto c
	}
	br = c
aS:
	dA = *(*int32)(unsafe.Add(a, uint32(bp+br<<2)))
	aj = dA
c:
	ak = aj
	goto ac
aP:
	bp = ah + 8
	ai = int32(uint32(bo)>>15) & 127
	goto aQ
aR:
	bq = ai + c
	if 0 <= bq {
		br = bq
		goto aS
	}
	aj = aE
	goto c
ad:
	m.StepsLeft = b - 1
	dC = Fn183(m, e, ak)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		k = ad
		l = ak
		n = af
		o = e
		p = c
		q = d
		r = z
		s = ag
		t = B
		u = 8
		goto a
	}
	bs = dC
	goto ae
af:
	x = ad + 1
	a4 = bs
	y = af
	z = z + 4
	a5 = ag
	goto F
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bU, bV, bW, bX, bY, p, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var P, Q, t, aM, h, aN, aO, aP, R, b8, b9, ca, cb, cc, cd, ce int32
	var f, cf, cg, u, al, ch, S, aQ, am, ci, cj, aR, aS, D, ck, cl int32
	var aT, aU, cm, cn, an, aV, co, cp, T, aW, cq, aX, aY, d, U, V int32
	var ao, cr, aZ, cs, ct, c, cu, E, cv, cw, ap, cx, cy, a0, cz, q int32
	var cA, aq, cB, cC, cD, cE, cF, x, cG, cH, cI, cJ, cK, cL, v, W int32
	var ar, as, a1, a2, cM, cN, cO, cP, cQ, cR, cS, a3, cT, cU, a4, X int32
	var g, cV, a5, a6, cW, a7, at, au, av, cX, a8, cY, cZ, aw, c0, c1 int32
	var c2, ax, c3, c4, c5, c6, c7, c8, c9, y, da, db, dc, a9, dd, ba int32
	var de, Y, df, bb, dg, dh, di, dj, dk, ay, dl, dm, dn, F, az, bc int32
	var do, dp, dq, dr, ds, dt, du, bd, dv, dw, Z, dx, be, bf, dy, dz int32
	var bg, dA, bh, dB, dC, dD, dE, dF, dG, aA, dH, dI, dJ, bi, dK, bj int32
	var dL, dM, aa, dN, aB, dO, dP, dQ, dR, dS, z, dT, dU, dV, dW, dX int32
	var dY, w, ab, aC, ac, bk, bl, dZ, d0, d1, d2, d3, d4, d5, bm, d6 int32
	var d7, bn, ad, e, d8, bo, bp, d9, bq, aD, aE, aF, ea, br, eb, ec int32
	var aG, ed, ee, ef, aH, eg, eh, ei, ej, ek, el, em, A, en, eo, ep int32
	var bs, eq, bt, er, ae, es, bu, et, eu, ev, ew, ex, aI, ey, ez, eA int32
	var G, aJ, bv, eB, eC, eD, eE, eF, eG, eH, bw, eI, eJ, af, eK, bx int32
	var by, eL, eM, bz, eN, bA, eO, eP, eQ, eR, eS, eT, aK, eU, eV, eW int32
	var bB, eX, ag, eY, eZ, e0, bC, e1, e2, ah, e3, bD, bE, bF, B, bG int32
	var ai, e4, e5, e6, H, aj, e7, e8, e9, bH, ak, bI, bJ, bK, bL, bM int32
	var I, J, bN, K, fa, bO, fb, bP, bQ, aL, fc, fd, fe, bR, L, N int32
	var C, O, ff, fg, bS, bT, fh, fi, fj, fk, fl, i, j, k, l, n int32
	var o, fm, fn, fo, fp, fq, fr, r, fs, ft, fu int32
	s = 0
	bU = m.G1
	if bU == 2 {
		goto j
	}
	P = l0
	Q = l1
	t = l2
	aM = s
	h = s
	aN = s
	aO = s
	aP = s
	R = s
k:
	b8 = m.G1
	if b8 == 2 {
		goto l
	}
	f = s
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	d = aM
	U = aN
	V = aO
	ao = aP
o:
	cr = m.G1
	aZ = 0
	if base.B2i32(cr == aZ)|base.B2i32(f == aZ) != 0 {
		goto p
	}
	c = V
q:
	cu = m.G1
	if cu != 0 {
		goto r
	}
	E = base.B2i32(c == 0)
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
u:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	a0 = E
w:
	cz = m.G1
	if cz != 0 {
		goto x
	}
	q = d + 16
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ba = t
A:
	de = m.G1
	if de != 0 {
		goto B
	}
	Y = d + 16
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	bj = Y
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	aa = bj
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	bt = aa
I:
	er = m.G1
	if er != 0 {
		goto J
	}
	ae = d + 16
K:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
	ag = ae
M:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	bC = h
O:
	e1 = m.G1
	if e1 == 0 {
		goto P
	}
	ah = bC
Q:
	e3 = m.G1
	if e3 == 0 {
		goto R
	}
	bD = d
	bE = q
S:
	bF = ag
	B = bD
	bG = ah
	ai = bE
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto U
	}
	H = bF
	aj = bG
V:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
	bK = B
	bL = aj
	bM = ai
Z:
	I = H
	J = bK
	bN = bL
	K = bM
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	aL = bN
ac:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
	bR = aL
ae:
	L = I
	N = J
	C = bR
	O = K
c:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto af
	}
	bS = base.B2i32(P == 0)
ag:
	if bS != 0 {
		goto ah
	}
	bT = 1
ai:
	if bT != 0 {
		goto aj
	}
ak:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 10) != 0 {
		goto al
	}
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	m.StepsLeft = b
	return
j:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = bZ
	Q = b7
	t = b1
	aM = b3
	h = b0
	aN = b4
	aO = b5
	aP = b6
	R = b2
	goto k
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = o
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = ao
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 36
	m.StepsLeft = b
	return
l:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto m
n:
	cg = m.G0
	u = cg - 272
	m.G0 = u
	al = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = al
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	if ch != 0 {
		goto ao
	}
	aX = al
	aY = al
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	d = u
	U = aX
	V = aY
	ao = u + 8
	goto o
ao:
	S = u + 12
	aQ = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*int32)(unsafe.Add(a, uint32(am)))
	cj = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aR = ci + cj<<2
	aS = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(aS) < uint32(aR) {
		goto aq
	}
ar:
	if S == 0 {
		T = aQ
		goto b
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = aU
	aW = aU
as:
	cq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aX = cq
	aY = aW
	goto ap
b:
	aW = T
	goto as
at:
	if S != 0 {
		goto au
	}
av:
	cn = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	an = Fn2448(m, cn)
	a = m.M
	b = m.StepsLeft
	if an == 2 {
		T = aQ
		goto b
	}
	aV = an + 12
	co = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if co&32 == 0 {
		T = aV
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = cp
	goto b
aq:
	D = aS
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D+16)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if cl&128 == 0 {
		goto at
	}
	aT = D + 28
	if uint32(aT) < uint32(aR) {
		D = aT
		goto aw
	}
	goto ar
au:
	m.StepsLeft = b - 1
	cm = Fn5306(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	goto av
p:
	m.StepsLeft = b - 1
	cs = Fn1034(m, V, U, ao)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = t
		j = d
		k = h
		l = U
		n = V
		o = 0
		goto a
	}
	c = cs
	goto q
r:
	E = U
	goto s
t:
	if E != 0 {
		L = t
		N = d
		C = h
		O = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	goto u
v:
	ap = 1
	m.StepsLeft = b - 1
	cx = Fn6017(m, 16915778, 6, ap, c)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == ap {
		i = t
		j = d
		k = h
		l = E
		n = c
		o = ap
		goto a
	}
	a0 = cx
	goto w
x:
	q = a0
	goto y
z:
	aq = 0
	cB = m.G1
	if cB == 2 {
		goto ax
	}
	v = q
	W = 256
	ar = t
	as = R
	a1 = aq
	a2 = aq
ay:
	cM = m.G1
	if cM == 2 {
		goto az
	}
	a3 = aq
aA:
	cT = m.G1
	if cT == 0 {
		goto aB
	}
	X = a1
	g = a2
aC:
	cV = m.G1
	if cV == 0 {
		goto aD
	}
	au = W
	av = X
aE:
	cX = m.G1
	a8 = 0
	if base.B2i32(cX == a8)|base.B2i32(a3 == a8) != 0 {
		goto aF
	}
	aw = av
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
aI:
	ax = aw
d:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dd = m.G1
	if dd == 1 {
		i = t
		j = d
		k = h
		l = q
		n = c
		o = 2
		goto a
	}
	ba = a9
	goto A
ax:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	v = cG
	W = cH
	ar = cI
	as = cJ
	a1 = cL
	a2 = cK
	goto ay
aK:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = av
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	a9 = 0
	goto e
az:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a3 = cS
	goto aA
aB:
	cU = m.G0
	a4 = cU - 32
	m.G0 = a4
	X = base.B2i32(v == 0)
	g = a4
	goto aC
aD:
	if X == 0 {
		goto aL
	}
	a6 = X
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	cW = 520
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 2337
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a7
	if v != 0 {
		goto aN
	}
	at = a7
aO:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	au = g + 4
	av = a6
	goto aE
aL:
	a5 = -1
	if W <= 0 {
		ax = a5
		goto d
	}
	a6 = a5
	goto aM
aN:
	at = W - 1
	goto aO
aF:
	m.StepsLeft = b - 1
	cY = Fn3926(m, au, ar, as)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	aw = cY
	goto aG
aH:
	if v == 0 {
		ax = aw
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(c2)
	goto aI
aJ:
	m.G0 = g + 32
	a9 = ax
	goto e
B:
	Y = ba
	goto C
D:
	bb = 0
	dg = m.G1
	if dg == 2 {
		goto aP
	}
	F = Y
	az = c
	bc = bb
aQ:
	do = m.G1
	if do == 2 {
		goto aR
	}
	bd = bb
aS:
	dv = m.G1
	if dv == 0 {
		goto aT
	}
	Z = bc
aU:
	dx = m.G1
	be = 0
	if base.B2i32(dx == be)|base.B2i32(bd == be) != 0 {
		goto aV
	}
	bg = F
aW:
	dA = m.G1
	if dA == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		i = Y
		j = d
		k = h
		l = q
		n = c
		o = 3
		goto a
	}
	bj = bi
	goto E
aP:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	F = dl
	az = dm
	bc = dn
	goto aQ
aY:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = F
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = Z
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bi = 0
	goto f
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bd = du
	goto aS
aT:
	m.StepsLeft = b - 1
	dw = Fn6046(m, F)
	a = m.M
	b = m.StepsLeft
	Z = dw
	goto aU
aV:
	bf = 1
	m.StepsLeft = b - 1
	dy = Fn6017(m, F, bf, Z, az)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bf {
		goto aY
	}
	bg = dy
	goto aW
aX:
	if bg != Z {
		goto aZ
	}
	bh = 0
a0:
	bi = bh
	goto f
aZ:
	bh = -1
	goto a0
F:
	dM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	aa = d + 16
	goto G
H:
	aB = 0
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	w = aa
	ab = 256
	aC = 16938125
	ac = d
	bk = aB
	bl = aB
a2:
	dZ = m.G1
	if dZ == 2 {
		goto a3
	}
	bm = aB
a4:
	d6 = m.G1
	if d6 == 0 {
		goto a5
	}
	ad = bk
	e = bl
a6:
	d8 = m.G1
	if d8 == 0 {
		goto a7
	}
	aE = ab
	aF = ad
a8:
	ea = m.G1
	br = 0
	if base.B2i32(ea == br)|base.B2i32(bm == br) != 0 {
		goto a9
	}
	aG = aF
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
bc:
	aH = aG
g:
	eg = m.G1
	if eg == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		i = aa
		j = d
		k = h
		l = q
		n = c
		o = 4
		goto a
	}
	bt = bs
	goto I
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	dU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	w = dT
	ab = dU
	aC = dV
	ac = dW
	bk = dY
	bl = dX
	goto a2
be:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aF
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	bs = 0
	goto h
a3:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bm = d5
	goto a4
a5:
	d7 = m.G0
	bn = d7 - 32
	m.G0 = bn
	ad = base.B2i32(w == 0)
	e = bn
	goto a6
a7:
	if ad == 0 {
		goto bf
	}
	bp = ad
bg:
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	d9 = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(d9)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 2337
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bq
	if w != 0 {
		goto bh
	}
	aD = bq
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	aE = e + 4
	aF = bp
	goto a8
bf:
	bo = -1
	if ab <= 0 {
		aH = bo
		goto g
	}
	bp = bo
	goto bg
bh:
	aD = ab - 1
	goto bi
a9:
	m.StepsLeft = b - 1
	eb = Fn3926(m, aE, aC, ac)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto be
	}
	aG = eb
	goto ba
bb:
	if w == 0 {
		aH = aG
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(ef)
	goto bc
bd:
	m.G0 = e + 32
	bs = aH
	goto h
J:
	ae = bt
	goto K
L:
	bu = 0
	et = m.G1
	if et == 2 {
		goto bj
	}
	G = ae
	aJ = c
	bv = bu
bk:
	eB = m.G1
	if eB == 2 {
		goto bl
	}
	bw = bu
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	af = bv
bo:
	eK = m.G1
	bx = 0
	if base.B2i32(eK == bx)|base.B2i32(bw == bx) != 0 {
		goto bp
	}
	bz = G
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eX = m.G1
	if eX == 1 {
		i = ae
		j = d
		k = h
		l = q
		n = c
		o = 5
		goto a
	}
	ag = bB
	goto M
bj:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aI)))
	ez = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	G = ey
	aJ = ez
	bv = eA
	goto bk
bs:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = af
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	bB = 0
	goto i
bl:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bw = eH
	goto bm
bn:
	m.StepsLeft = b - 1
	eJ = Fn6046(m, G)
	a = m.M
	b = m.StepsLeft
	af = eJ
	goto bo
bp:
	by = 1
	m.StepsLeft = b - 1
	eL = Fn6017(m, G, by, af, aJ)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == by {
		goto bs
	}
	bz = eL
	goto bq
br:
	if bz != af {
		goto bt
	}
	bA = 0
bu:
	bB = bA
	goto i
bt:
	bA = -1
	goto bu
N:
	m.StepsLeft = b - 1
	eZ = Fn5338(m, h, c)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = ag
		j = d
		k = h
		l = q
		n = c
		o = 6
		goto a
	}
	bC = eZ
	goto O
P:
	e2 = *(*int32)(unsafe.Add(a, _consts[24]))
	ah = base.B2i32(e2 <= 0)
	goto Q
R:
	if ah != 0 {
		I = ag
		J = d
		bN = ah
		K = q
		goto aa
	}
	bD = 17857440
	bE = 0
	goto S
U:
	e5 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	H = e6
	aj = e5
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, c, aj)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		i = H
		j = B
		k = aj
		l = ai
		n = c
		o = 7
		goto a
	}
	goto X
Y:
	bH = B + 8
	ak = ai + 1
	bI = *(*int32)(unsafe.Add(a, _consts[24]))
	bJ = base.B2i32(ak < bI)
	if ak < bI {
		bF = H
		B = bH
		bG = bJ
		ai = ak
		goto T
	}
	bK = bH
	bL = bJ
	bM = ak
	goto Z
ab:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	fb = base.B2i32(c == bO)
	if c == bO {
		L = I
		N = J
		C = fb
		O = K
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, _consts[26]))
	bQ = base.B2i32(c == bP)
	if c == bP {
		L = I
		N = J
		C = bQ
		O = K
		goto c
	}
	aL = bQ
	goto ac
ad:
	m.StepsLeft = b - 1
	fd = Fn6007(m, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		i = I
		j = J
		k = aL
		l = K
		n = c
		o = 8
		goto a
	}
	bR = fd
	goto ae
af:
	bS = C
	goto ag
ah:
	bT = ff
	goto ai
aj:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 9) != 0 {
		goto bv
	}
bw:
	goto ak
bv:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = L
		j = N
		k = C
		l = O
		n = c
		o = 9
		goto a
	}
	goto bw
al:
	m.StepsLeft = b - 1
	Fn3904(m, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		i = L
		j = N
		k = C
		l = O
		n = c
		o = 10
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1046(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aY, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, a8, a9, d, ar int32
	var as, A, B, at, C, ba, bb, bc, bd, be, bf, bg, g, bh, bi, au int32
	var bj, av, u, bk, D, b, h, bl, aw, ax, bm, bn, bo, bp, bq, U int32
	var br, bs, bt, v, V, ay, bu, bv, bw, bx, by, bz, bA, az, bB, w int32
	var bC, aA, aB, bD, bE, E, bF, aC, bG, bH, F, bI, bJ, bK, bL, bM int32
	var bN, W, bO, bP, bQ, X, bR, Y, bS, G, bT, aD, bU, aE, bV, aF int32
	var aG, bW, e, H, I, f, bX, aH, bY, J, K, bZ, aI, b0, Z, aa int32
	var b1, b2, b3, b4, b5, b6, aJ, b7, b8, L, ab, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aK, ch, ci, aL, cj, ck, cl, cm, cn, co, cp, aM, cq int32
	var cr, cs, aN, ct, s, cu, cv, N, cw, aO, cx, cy, cz, aP, t, cA int32
	var cB, aQ, O, cC, aR, cD, x, y, P, cE, cF, cG, Q, ac, ad, ae int32
	var af, cH, ag, cI, cJ, cK, cL, cM, R, cN, cO, cP, cQ, S, ah, ai int32
	var aj, cR, cS, cT, cU, cV, cW, cX, cY, aS, aT, cZ, c0, aU, c1, c2 int32
	var c3, c4, c5, c6, c7, T, c8, c9, da, aV, db, aW, ak, al, z, am int32
	var an, dc, ao, ap, dd, de, df, aX, aq, dg, k, l, n, o, p, q int32
	var dh, di, dj, dk, dl, dm, r, dn, do, dp int32
	i = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	d = l0
	ar = i
	as = i
	A = i
	B = i
	at = i
	C = i
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	g = i
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	D = ar
	b = as
	h = at
o:
	bl = m.G1
	aw = 0
	if base.B2i32(bl == aw)|base.B2i32(g == aw) != 0 {
		goto p
	}
	Y = D
q:
	bS = m.G1
	if bS != 0 {
		goto r
	}
	G = base.B2i32(Y == 0)
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	e = G
	H = A
	I = B
	f = C
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	J = H
	K = I
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	Z = J
	aa = K
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	s = Z
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	N = aa
D:
	cw = m.G1
	if N != 0 {
		goto E
	}
	aO = 1
F:
	if aO != 0 {
		goto G
	}
	t = s
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	x = d
	y = e
	P = N
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cG = m.G1
	if cG == 0 {
		ak = x
		al = y
		z = t
		am = P
		an = f
		goto e
	}
	Q = x
	ac = y
	ad = t
	ae = P
	af = f
M:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aW = ad
O:
	ak = Q
	al = ac
	z = aW
	am = ae
	an = af
e:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	ap = al
Q:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 6) != 0 {
		goto R
	}
	aX = ap
S:
	aq = aX
f:
	dg = m.G1
	if dg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = a3
	ar = a4
	as = a5
	A = a9
	B = a6
	at = a7
	C = a8
	goto k
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = c
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	g = bg
	goto m
n:
	bi = m.G0
	au = bi - 48
	m.G0 = au
	bj = *(*int32)(unsafe.Add(a, _consts[27]))
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	u = d + 4
b:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	D = bk
	b = au
	h = bj
	goto o
g:
	switch d {
	case 0:
		u = 17863916
		goto b
	default:
	case 2:
		goto U
	case 6:
		goto V
	}
	if d&1 != 0 {
		goto W
	}
	av = 17865128
X:
	u = av
	goto b
V:
	u = 17863912
	goto b
U:
	u = 17863908
	goto b
W:
	av = 17863836
	goto X
p:
	ax = 0
	bm = m.G1
	if bm == 2 {
		goto Y
	}
	v = D
	V = h
	ay = ax
Z:
	bu = m.G1
	if bu == 2 {
		goto aa
	}
	az = ax
ab:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	w = ay
ad:
	bC = m.G1
	aA = 0
	if base.B2i32(bC == aA)|base.B2i32(az == aA) != 0 {
		goto ae
	}
	E = v
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bR = m.G1
	if bR == 1 {
		k = d
		l = D
		n = A
		o = B
		p = C
		q = 0
		goto a
	}
	Y = X
	goto q
Y:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	v = br
	V = bs
	ay = bt
	goto Z
ah:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = w
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	X = 0
	goto c
aa:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	az = bA
	goto ab
ac:
	if v != 0 {
		w = 0
		goto ad
	}
	X = 1
	goto c
ae:
	aB = 0
	m.StepsLeft = c - 1
	bD = Fn4915(m, v, V, aB)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ah
	}
	E = bD
	goto af
ag:
	if E == 0 {
		F = w
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aC == 0 {
		F = w
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bG&15 == 7 {
		F = w
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	F = int32(uint32(bH)>>18) & 1
d:
	X = F
	goto c
r:
	G = Y
	goto s
t:
	if G != 0 {
		Q = d
		ac = G
		ad = A
		ae = B
		af = C
		goto M
	}
	aD = 2
	if d == aD {
		aq = aD
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, _consts[28]))
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(bV+aF)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	e = aE
	H = aG
	I = base.B2i32(bW&32 == 0)
	f = bU
	goto u
v:
	if I != 0 {
		Z = H
		aa = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aH = 8
	bY = *(*int32)(unsafe.Add(a, uint32(e+aH)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	J = H + aH
	K = b + 4
	goto w
x:
	m.StepsLeft = c - 1
	Fn5351(m, K, J, 0)
	a = m.M
	c = m.StepsLeft
	aI = 1
	b0 = m.G1
	if b0 == aI {
		k = d
		l = e
		n = J
		o = K
		p = f
		q = aI
		goto a
	}
	goto y
A:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	L = d
	ab = 3425
aj:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ak
	}
	aK = 0
al:
	if base.B2i32(b9 == 0)|base.B2i32(aK == 0) != 0 {
		goto am
	}
	aL = L
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ct = m.G1
	if ct == 1 {
		k = d
		l = e
		n = Z
		o = aa
		p = f
		q = 2
		goto a
	}
	s = aN
	goto B
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	L = b7
	ab = b8
	goto aj
ap:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ab
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	aN = 0
	goto h
ak:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aK = cg
	goto al
am:
	m.StepsLeft = c - 1
	ch = Fn4807(m, L, ab, 2)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ap
	}
	aL = ch
	goto an
ao:
	aN = aL
	goto h
C:
	m.StepsLeft = c - 1
	cv = Fn1042(m, s, 17213976)
	a = m.M
	c = m.StepsLeft
	N = base.B2i32(cv == 0)
	goto D
E:
	aO = cw
	goto F
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 3) != 0 {
		goto aq
	}
	aP = s
ar:
	t = aP
	goto H
aq:
	m.StepsLeft = c - 1
	cy = Fn5314(m, s)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		k = d
		l = e
		n = s
		o = N
		p = f
		q = 3
		goto a
	}
	aP = cy
	goto ar
I:
	cB = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aQ = 12
	O = *(*int32)(unsafe.Add(a, uint32(cB+aQ)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O+aQ))))
	if cC&64 == 0 {
		ak = d
		al = e
		z = t
		am = O
		an = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aR = 8
	cD = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	x = b + 4
	y = O + aR
	P = O
	goto J
K:
	m.StepsLeft = c - 1
	Fn5351(m, x, y, 0)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = x
		l = y
		n = t
		o = P
		p = f
		q = 4
		goto a
	}
	goto L
N:
	ag = 0
	cI = m.G1
	if cI == 2 {
		goto as
	}
	S = Q
	ah = h
	ai = ag
	aj = ag
at:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto au
	}
	aS = ag
av:
	if base.B2i32(cR == 0)|base.B2i32(aS == 0) != 0 {
		goto aw
	}
	aU = S
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	db = m.G1
	if db == 1 {
		k = Q
		l = ac
		n = ad
		o = ae
		p = af
		q = 5
		goto a
	}
	aW = aV
	goto O
as:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	cO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = cN
	ah = cO
	ai = cP
	aj = cQ
	goto at
az:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aj
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aV = 0
	goto i
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aS = cY
	goto av
aw:
	aT = 1
	m.StepsLeft = c - 1
	cZ = Fn4948(m, S, ah, ai, aj, aT)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == aT {
		goto az
	}
	aU = cZ
	goto ax
ay:
	aV = aU
	goto i
P:
	ao = 2
	if z == ao {
		aq = ao
		goto f
	}
	ap = ao
	goto Q
R:
	m.StepsLeft = c - 1
	de = Fn1047(m, z)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		k = ak
		l = ap
		n = z
		o = am
		p = an
		q = 6
		goto a
	}
	aX = de
	goto S
T:
	m.G0 = b + 48
	m.StepsLeft = c
	return aq
}
func Fn1175(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bv, bw, bx, by, bz, bA, bB, Z, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, aF, bK, bL, bM, bN, bO, t, bP, bQ, bR, bS, bT, bU, r, aa int32
	var aG, ab, ac, u, bV, bW, bX, bY, bZ, b0, b1, g, b2, b3, aH, d int32
	var b4, aI, G, b5, b6, b7, b8, b9, ad, ca, cb, cc, aJ, aK, aL, cd int32
	var ce, cf, cg, ch, ci, cj, H, ck, cl, cm, cn, z, A, I, co, aM int32
	var cp, aN, cq, cr, ae, cs, J, ct, cu, aO, cv, v, cw, aP, af, cx int32
	var cy, cz, aQ, cA, ag, ah, ai, cB, cC, cD, cE, cF, cG, aj, cH, cI int32
	var cJ, ak, cK, f, cL, B, cM, s, cN, cO, cP, cQ, aR, cR, cS, al int32
	var cT, aS, cU, am, cV, cW, aT, K, cX, aU, aV, an, cY, cZ, ao, c0 int32
	var L, c, c1, c2, aW, c3, c4, c5, c6, N, c7, aX, c8, c9, C, da int32
	var aY, db, D, dc, aZ, h, ap, e, dd, de, df, dg, dh, di, dj, dk int32
	var w, dl, dm, dn, do, dp, dq, dr, a0, ds, O, dt, a1, a2, a3, du int32
	var dv, a4, P, dw, aq, dx, a5, a6, dy, dz, dA, dB, dC, dD, dE, a7 int32
	var dF, dG, dH, dI, dJ, a8, dK, ar, dL, Q, dM, R, dN, dO, S, dP int32
	var dQ, dR, T, dS, dT, dU, as, dV, at, dW, dX, U, dY, dZ, d0, d1 int32
	var d2, E, d3, d4, d5, d6, d7, au, V, a9, av, ba, d8, d9, ea, eb int32
	var ec, ed, ee, aw, ef, bb, ax, ay, az, eg, bc, eh, ei, x, ej, bd int32
	var ek, el, be, aA, em, bf, en, eo, bg, bh, bi, ep, eq, er, es, et int32
	var eu, F, ev, ew, ex, bj, ey, W, ez, eA, eB, bk, X, eC, eD, eE int32
	var bl, eF, Y, bm, bn, bo, aB, aC, aD, eG, bp, bq, br, eH, eI, aE int32
	var eJ, eK, eL, i, j, k, l, n, o, p, eM, eN, eO, eP, eQ, eR int32
	var y, eS, eT, eU, bs, eV, bt, eW, eX, eY, eZ, e0, e1, bu, e2, e3 int32
	var e4, e5, e6 int32
	_ = eD
	q = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	Z = l0
o:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto p
	}
	aF = 0
q:
	if base.B2i32(bC == 0)|base.B2i32(aF == 0) != 0 {
		goto r
	}
	bt = Z
s:
	eW = m.G1
	if eW == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = bB
	goto o
u:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + bu
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = Z
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bu
	m.StepsLeft = b
	return 0
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aF = bJ
	goto q
r:
	bK = m.G1
	if bK == 2 {
		goto v
	}
	r = q
	aa = q
	aG = q
	ab = q
	ac = q
	u = q
w:
	bV = m.G1
	if bV == 2 {
		goto x
	}
	g = q
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	d = aG
A:
	b4 = m.G1
	aI = 0
	if base.B2i32(b4 == aI)|base.B2i32(g == aI) != 0 {
		goto B
	}
	f = ac
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	L = aa
	c = ab
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	N = L
G:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
I:
	c9 = m.G1
	if c9 != 0 {
		goto J
	}
	C = base.B2i32(c == 2)
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	aZ = C
	h = u
M:
	ap = r
	e = aZ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	ar = ap
P:
	dL = m.G1
	if dL != 0 {
		goto Q
	}
	Q = base.B2i32(ar&-3 == 0)
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	R = Q
T:
	dN = m.G1
	if dN == 0 {
		goto U
	}
	S = R
V:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	T = S
X:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	as = T
Z:
	dV = m.G1
	if dV == 0 {
		X = as
		goto aa
	}
	at = as
ab:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
ad:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
	W = at
af:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bk = W
ah:
	X = bk
aa:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	bl = X
ak:
	eF = m.G1
	if eF == 0 {
		goto al
	}
	bn = bl
	bo = e
am:
	aB = bn
	aC = bo
	aD = h
f:
	eG = m.G1
	if eG == 0 {
		goto an
	}
	bp = aB
	bq = aC
	br = aD
ao:
	eH = m.G1
	if eH == 0 {
		goto ap
	}
	aE = d
aq:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	eL = m.G1
	if eL == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eV = m.G1
	if eV == 1 {
		goto u
	}
	bt = bs
	goto s
v:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	r = bP
	aa = bQ
	aG = bR
	ab = bS
	ac = bU
	u = bT
	goto w
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = p
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	bs = 0
	goto g
x:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	g = b1
	goto y
z:
	b3 = m.G0
	aH = b3 - 16
	m.G0 = aH
	d = aH
	goto A
B:
	G = 0
	b5 = m.G1
	if b5 == 2 {
		goto au
	}
	aJ = G
	aK = G
	aL = G
av:
	cd = m.G1
	if cd == 2 {
		goto aw
	}
	H = G
ax:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
	z = aJ
	A = aK
	I = aL
az:
	co = m.G1
	if A != 0 {
		goto aA
	}
	aM = 1
aB:
	if aM != 0 {
		goto aC
	}
	J = z
aD:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(H == 1) != 0 {
		goto aE
	}
	v = J
aF:
	cw = m.G1
	if cw == 0 {
		goto aG
	}
	af = A
aH:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(H == 2) != 0 {
		goto aI
	}
	aQ = af
aJ:
	cA = m.G1
	if cA == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cK = m.G1
	if cK == 1 {
		i = r
		j = aa
		k = d
		l = ab
		n = ac
		o = u
		p = 0
		goto a
	}
	f = ak
	goto C
au:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aJ = ca
	aK = cc
	aL = cb
	goto av
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ai
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = I
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	ak = 0
	goto b
aw:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	H = cj
	goto ax
ay:
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cm = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	z = cl
	A = base.B2i32(cm == 0)
	I = cn
	goto az
aA:
	aM = co
	goto aB
aC:
	cp = m.G1
	aN = 0
	if base.B2i32(cp == aN)|base.B2i32(H == aN) != 0 {
		goto aL
	}
	ae = z
aM:
	cs = m.G1
	if cs == 0 {
		goto aN
	}
	J = ae
	goto aD
aL:
	m.StepsLeft = b - 1
	cq = Fn1440(m, I, z, 8199, 8)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ag = z
		ah = A
		ai = 0
		goto c
	}
	ae = cq
	goto aM
aN:
	ak = ae
	goto b
aE:
	m.StepsLeft = b - 1
	cu = Fn1440(m, I, J, 7, 20)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		ag = J
		ah = A
		ai = aO
		goto c
	}
	v = cu
	goto aF
aG:
	aP = v + 12
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	af = aP
	goto aH
aI:
	m.StepsLeft = b - 1
	cy = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ag = v
		ah = af
		ai = 2
		goto c
	}
	aQ = cy
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aQ
	ak = v
	goto b
D:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*int32)(unsafe.Add(a, uint32(B+8)))
	s = cM
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if cN != 0 {
		goto aP
	}
aQ:
	cP = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ&2147418113 == 1717960705 {
		goto aR
	}
	aR = s + 28
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	cS = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if uint32(aR) < uint32(cR+cS<<2) {
		s = aR
		goto aO
	}
h:
	aU = B + 52
aS:
	aV = 2
	an = *(*int32)(unsafe.Add(a, uint32(aU)))
	if an == 0 {
		ao = aV
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if cY&61440 != 8192 {
		ao = aV
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ao = cZ
i:
	c0 = *(*int32)(unsafe.Add(a, _consts[29]))
	L = c0
	c = ao
	goto E
d:
	cX = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if cX == K {
		goto h
	}
	aU = K - 8
	goto aS
aR:
	cW = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	if aT == 0 {
		goto h
	}
	K = aT
	goto d
aT:
	al = *(*int32)(unsafe.Add(a, uint32(s+16)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cT&2 != 0 {
		K = al
		goto d
	}
	aS = al
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aS-4)))
	am = cU & -4
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cV&2 == 0 {
		aS = am
		goto aU
	}
	K = am
	goto d
aP:
	cO = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cO != 0 {
		goto aT
	}
	goto aQ
F:
	if L == 0 {
		goto aV
	}
aW:
	c6 = *(*int32)(unsafe.Add(a, _consts[30]))
	N = c6
	goto G
aV:
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(c2+28)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+20)))
	if base.B2i32(c3 == c5) == 0 {
		bp = r
		bq = L
		br = u
		goto ao
	}
	goto aW
H:
	m.StepsLeft = b - 1
	Fn4375(m, N, 2787, f)
	a = m.M
	b = m.StepsLeft
	aX = 1
	c8 = m.G1
	if c8 == aX {
		i = r
		j = N
		k = d
		l = c
		n = f
		o = u
		p = aX
		goto a
	}
	goto I
J:
	C = N
	goto K
L:
	if C != 0 {
		aB = r
		aC = C
		aD = u
		goto f
	}
	aY = -1
	if c == 2 {
		D = aY
		goto j
	}
	if c == -16 {
		D = aY
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+20)))
	D = db
j:
	dc = 36
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(dc)
	if D <= 0 {
		aB = r
		aC = C
		aD = D
		goto f
	}
	aZ = 1
	h = D
	goto M
O:
	de = m.G1
	if de == 2 {
		goto aX
	}
	w = e
aY:
	dl = m.G1
	if dl == 2 {
		goto aZ
	}
	a0 = 0
a0:
	ds = m.G1
	if ds == 0 {
		goto a1
	}
	aq = w
a2:
	dx = m.G1
	a5 = 0
	if base.B2i32(dx == a5)|base.B2i32(a0 == a5) != 0 {
		goto a3
	}
a4:
	dz = m.G1
	if dz == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		i = ap
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 2
		goto a
	}
	ar = a8
	goto P
aX:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	w = dk
	goto aY
a6:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = a6
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a7
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aq
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a7
	a8 = 0
	goto k
aZ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	a0 = dr
	goto a0
a1:
	O = 2
	if c == O {
		P = O
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dt == 0 {
		goto a7
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if a1 <= w {
		P = O
		goto e
	}
	if w < 0 {
		goto a8
	}
	a3 = w
a9:
	du = *(*int32)(unsafe.Add(a, uint32(c+24)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+a3<<2)))
	if dv != -1 {
		goto ba
	}
	a4 = 0
bb:
	P = a4
e:
	a8 = P
	goto k
a7:
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = dw
	goto a2
a8:
	a2 = w + a1
	if a2 <= 0 {
		P = O
		goto e
	}
	a3 = a2
	goto a9
ba:
	a4 = 6
	goto bb
a3:
	a6 = 0
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16865441, a6)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto a6
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Q = ar
	goto R
S:
	if Q != 0 {
		bl = Q
		goto ak
	}
	R = base.B2i32(9 < e)
	goto T
U:
	if R != 0 {
		at = R
		goto ab
	}
	dO = e + 48
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(dO)
	S = d + 14
	goto V
W:
	m.StepsLeft = b - 1
	dQ = Fn4342(m, S, 2)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		i = S
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 3
		goto a
	}
	T = dQ
	goto X
Y:
	m.StepsLeft = b - 1
	dT = Fn4347(m, T)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = T
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 4
		goto a
	}
	as = dT
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto ad
ae:
	U = 0
	dY = m.G1
	if dY == 2 {
		goto bc
	}
	au = 16861962
	V = d
	a9 = U
	av = U
	ba = U
bd:
	d8 = m.G1
	if d8 == 2 {
		goto be
	}
	aw = U
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	ay = a9
	az = ba
bh:
	eg = m.G1
	bc = 0
	if base.B2i32(eg == bc)|base.B2i32(aw == bc) != 0 {
		goto bi
	}
	x = ay
bj:
	ej = m.G1
	if ej == 0 {
		goto bk
	}
	aA = av
bl:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aw == 1) != 0 {
		goto bm
	}
bn:
	eo = m.G1
	if eo == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ey = m.G1
	if ey == 1 {
		i = at
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 5
		goto a
	}
	W = bj
	goto af
bc:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	au = d3
	V = d7
	a9 = d4
	av = d5
	ba = d6
	goto bd
m:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bi
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	bj = 0
	goto l
be:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aw = ee
	goto bf
bg:
	bb = m.G0
	ax = bb - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = V
	ay = bb
	az = ax
	goto bh
bi:
	m.StepsLeft = b - 1
	eh = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bg = ay
		bh = av
		bi = 0
		goto m
	}
	x = eh
	goto bj
bk:
	bd = x + 12
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ek&32 != 0 {
		goto bp
	}
	be = bd
bq:
	aA = be
	goto bl
bp:
	el = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = el
	goto bq
bm:
	m.StepsLeft = b - 1
	Fn3923(m, x, aA, au, V)
	a = m.M
	b = m.StepsLeft
	bf = 1
	en = m.G1
	if en == bf {
		bg = x
		bh = aA
		bi = bf
		goto m
	}
	goto bn
bo:
	m.G0 = az + 16
	bj = x
	goto l
ag:
	m.StepsLeft = b - 1
	eA = Fn4345(m, W)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		i = W
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 6
		goto a
	}
	bk = eA
	goto ah
ai:
	m.StepsLeft = b - 1
	eD = Fn183(m, f, X)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = X
		j = e
		k = d
		l = c
		n = f
		o = h
		p = 7
		goto a
	}
	goto aj
al:
	Y = e + 1
	bm = base.B2i32(Y <= h)
	if Y <= h {
		ap = bm
		e = Y
		goto N
	}
	bn = bm
	bo = Y
	goto am
an:
	m.G0 = d + 16
	bs = f
	goto g
ap:
	eI = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = eI
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16794950, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = bp
		j = bq
		k = aE
		l = c
		n = f
		o = br
		p = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return bt
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dD, dE, dF, dG, dH, u, dI, dJ, dK, dL, dM, dN, c, F, b0 int32
	var b1, b2, aU, dO, dP, dQ, dR, dS, dT, dU, e, dV, dW, b3, dX, dY int32
	var dZ, d0, v, ab, d, d1, d2, d3, b4, w, ac, G, d4, b5, ad, ae int32
	var af, ag, d5, b6, ah, d6, d7, d8, d9, ea, H, eb, ec, ed, ee, ef int32
	var ai, I, b7, b8, b9, eg, eh, ei, ej, ek, el, em, aV, en, eo, ca int32
	var ep, eq, l, aW, er, es, et, aj, aX, eu, cb, cc, ev, ew, aY, ex int32
	var ey, ez, aZ, a0, a1, eA, a2, eB, eC, eD, cd, ce, cf, cg, eE, eF int32
	var eG, eH, eI, eJ, J, eK, eL, eM, eN, eO, a3, ak, a4, a5, eP, ch int32
	var ci, n, a6, al, am, eQ, x, eR, eS, eT, eU, eV, an, eW, eX, eY int32
	var eZ, cj, ck, cl, cm, e0, e1, e2, e3, e4, e5, e6, cn, e7, e8, a7 int32
	var ao, co, a8, a9, K, ba, cp, e9, ap, fa, cq, fb, fc, bb, fd, cr int32
	var cs, ct, cu, cv, bc, fe, ff, fg, cw, fh, fi, fj, fk, fl, fm, aq int32
	var fn, fo, fp, cx, cy, fq, ar, fr, fs, cz, q, ft, bd, fu, fv, fw int32
	var fx, fy, be, fz, fA, fB, bf, bg, cA, fC, fD, fE, fF, fG, fH, fI int32
	var cB, fJ, fK, as, bh, fL, cC, fM, fN, cD, fO, fP, fQ, fR, fS, fT int32
	var fU, bi, fV, fW, fX, cE, fY, L, fZ, o, f0, r, f1, f2, f3, f4 int32
	var f5, y, f6, f7, f8, f9, ga, gb, cF, bj, at, bk, cG, N, gc, gd int32
	var ge, gf, gg, gh, gi, O, gj, cH, cI, au, P, gk, cJ, cK, gl, gm int32
	var s, gn, av, gp, gq, cL, gr, aw, gs, gt, ax, gu, Q, z, ay, cM int32
	var gv, bl, A, bm, gw, gx, gy, az, gz, cN, cO, cP, bn, cQ, cR, cS int32
	var gA, cT, cU, bo, cV, gB, gC, gD, gE, aA, aB, aC, aD, aE, aF, gF int32
	var gG, gH, gI, gJ, gK, B, gL, gM, gN, cW, gO, R, gP, gQ, aG, gR int32
	var gS, gT, gU, gV, aH, gW, gX, gY, gZ, aI, bp, bq, br, g0, g1, g2 int32
	var g3, g4, g5, g6, bs, g7, g8, aJ, g9, cX, cY, ha, hb, S, hc, hd int32
	var he, hf, bt, bu, bv, hg, hh, cZ, hi, c0, hj, c1, c2, c3, c4, c5 int32
	var hk, hl, hm, hn, ho, hp, aK, hq, hr, hs, c6, ht, C, hu, c7, bw int32
	var c8, c9, hv, da, aL, hw, hx, hy, aM, hz, db, T, U, hA, hB, hC int32
	var bx, hD, by, bz, bA, bB, bC, hE, V, hF, hG, hH, hI, hJ, W, hK int32
	var hL, hM, hN, hO, aN, X, dc, dd, de, hP, hQ, hR, hS, hT, hU, hV int32
	var bD, hW, hX, df, hY, hZ, p, bE, h0, h1, h2, aO, bF, h3, dg, dh int32
	var h4, h5, bG, h6, h7, h8, bH, bI, bJ, h9, bK, ia, ib, ic, di, dj int32
	var dk, dl, id, ie, ig, ih, ii, ij, Y, ik, il, im, in, t, bL, bM int32
	var Z, aa, io, dm, ip, iq, dn, aP, aQ, ir, is, it, aR, iu, do, dp int32
	var dq, dr, bN, ds, dt, iv, du, bO, bP, bQ, bR, iw, ix, aS, iy, iz int32
	var iA, bS, dv, dw, dx, dy, iB, iC, bT, iD, iE, iF, iG, iH, iI, bU int32
	var iJ, iK, iL, aT, bV, bW, iM, iN, iO, iP, iQ, iR, iS, bX, iT, dz int32
	var iU, iV, bY, iW, dA, iX, iY, dB, dC, iZ, i0, i1, i2, i3, i4, bZ int32
	var i5, i6, i7, i8, i9, f, g, h, i, j, k, ja, jb, jc, jd, je int32
	var jf, D, jg, jh, ji int32
	_, _ = eB, ia
	E = 0
	dD = m.G1
	if dD == 2 {
		goto p
	}
	c = l0
	F = l1
	b0 = E
	b1 = E
	b2 = E
	aU = E
q:
	dO = m.G1
	if dO == 2 {
		goto r
	}
	e = E
s:
	dV = m.G1
	if dV == 0 {
		goto t
	}
	v = b0
	ab = b1
	d = b2
u:
	d1 = m.G1
	if d1 == 0 {
		goto v
	}
	ad = F
	ae = v
	af = ab
	ag = aU
w:
	d5 = m.G1
	b6 = 0
	if base.B2i32(d5 == b6)|base.B2i32(e == b6) != 0 {
		goto x
	}
y:
	eO = m.G1
	if eO == 0 {
		t = c
		bL = ad
		bM = ae
		Z = af
		aa = ag
		goto c
	}
	a3 = ad
	ak = ae
	a4 = af
	a5 = ag
z:
	eP = m.G1
	if eP == 0 {
		goto A
	}
	ci = ak
B:
	n = a3
	a6 = ci
	al = a4
	am = a5
C:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ar = a6
E:
	fr = m.G1
	if fr == 0 {
		goto F
	}
	q = ar
G:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	L = al
I:
	fZ = m.G1
	if fZ == 0 {
		goto J
	}
	o = am
K:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	R = L
M:
	gP = m.G1
	if gP == 0 {
		goto N
	}
O:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	C = R
Q:
	hu = m.G1
	if hu == 0 {
		goto R
	}
	aL = q
S:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aM = aL
U:
	hz = m.G1
	if hz == 0 {
		goto V
	}
	T = c
	U = n
W:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	bx = aM
Y:
	hD = m.G1
	if hD == 0 {
		dq = T
		dr = U
		bN = bx
		ds = C
		dt = o
		goto Z
	}
	by = T
	bz = U
	bA = bx
	bB = C
	bC = o
aa:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	t = by
	bL = bz
	bM = bA
	Z = bB
	aa = bC
c:
	io = m.G1
	if io == 0 {
		goto ad
	}
	aP = bL
	aQ = bM
ae:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
	aR = aP
ag:
	iu = m.G1
	if iu == 0 {
		goto ah
	}
	dp = aR
ai:
	dq = t
	dr = dp
	bN = aQ
	ds = Z
	dt = aa
Z:
	iv = m.G1
	if iv == 0 {
		goto aj
	}
	du = dq
	bO = dr
	bP = bN
	bQ = ds
	bR = dt
ak:
	iw = m.G1
	if iw == 0 {
		goto al
	}
	aS = du
am:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	iA = m.G1
	if iA == 0 {
		goto ap
	}
	bS = aS
	dv = bO
	dw = bP
	dx = bQ
	dy = bR
aq:
	iB = m.G1
	if iB == 0 {
		goto ar
	}
	bT = dv
as:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	i9 = m.G1
	if i9 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 24
	dH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = dI
	F = dN
	b0 = dJ
	b1 = dL
	b2 = dK
	aU = dM
	goto q
a:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = k
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 24
	m.StepsLeft = b
	return 0
r:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	e = dU
	goto s
t:
	dW = m.G0
	b3 = dW - 32
	m.G0 = b3
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	m.StepsLeft = b - 1
	dZ = Fn4896(m, dY)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, _consts[32]))
	v = base.B2i32(dZ != 0)
	ab = base.B2i32(d0 <= 0)
	d = b3
	goto u
v:
	if ab != 0 {
		a3 = F
		ak = v
		a4 = ab
		a5 = aU
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = base.B2i32(b4 != w)
	if b4 != w {
		du = c
		bO = F
		bP = v
		bQ = ac
		bR = w
		goto ak
	}
	if v != 0 {
		n = F
		a6 = v
		al = ac
		am = w
		goto C
	}
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	d4 = base.B2i32(G == 2)
	if G == 2 {
		by = c
		bz = d4
		bA = G
		bB = ac
		bC = w
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	b5 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b5
	ad = b5
	ae = G
	af = ac
	ag = w
	goto w
x:
	ah = 0
	d6 = m.G1
	if d6 == 2 {
		goto aw
	}
	ai = 16840256
	I = d
	b7 = ah
	b8 = ah
	b9 = ah
ax:
	eg = m.G1
	if eg == 2 {
		goto ay
	}
	aV = ah
az:
	en = m.G1
	if en == 0 {
		goto aA
	}
	l = b7
	aW = b8
aB:
	er = m.G1
	if er == 0 {
		goto aC
	}
	aj = aW
	aX = b9
aD:
	eu = m.G1
	cb = 0
	if base.B2i32(eu == cb)|base.B2i32(aV == cb) != 0 {
		goto aE
	}
	aY = I
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
	aZ = ai
	a0 = aY
	a1 = aj
aH:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aV == 1) != 0 {
		goto aI
	}
d:
	eD = m.G1
	if eD == 0 {
		goto aJ
	}
e:
	eN = m.G1
	if eN == 1 {
		f = c
		g = ad
		h = ae
		i = af
		j = ag
		k = 0
		goto a
	}
	goto y
aw:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 20
	ea = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	ec = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ai = eb
	I = ef
	b7 = ec
	b8 = ed
	b9 = ee
	goto ax
f:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = cg
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cd
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aX
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	goto e
ay:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aV = em
	goto az
aA:
	eo = m.G0
	ca = eo - 16
	m.G0 = ca
	m.StepsLeft = b - 1
	ep = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	l = ca
	aW = base.B2i32(eq == 2)
	goto aB
aC:
	if aW != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	m.StepsLeft = b - 1
	es = Fn5106(m, l+8)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = es
	aX = et
	goto aD
aE:
	cc = 0
	m.StepsLeft = b - 1
	ev = Fn1023(m, cc, aj, aX, ai, I)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		cd = ai
		ce = I
		cf = aj
		cg = cc
		goto f
	}
	aY = ev
	goto aF
aG:
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aY
	ez = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = ey
	a0 = ez
	a1 = l + 12
	goto aH
aI:
	a2 = 1
	m.StepsLeft = b - 1
	eB = Fn5004(m, aZ, a0, a2, a1)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == a2 {
		cd = aZ
		ce = a0
		cf = a1
		cg = a2
		goto f
	}
	goto d
aJ:
	m.G0 = l + 16
	goto e
A:
	ch = base.B2i32(ak == 0)
	if ak == 0 {
		t = c
		bL = a3
		bM = ch
		Z = a4
		aa = a5
		goto c
	}
	ci = ch
	goto B
D:
	x = 0
	eR = m.G1
	if eR == 2 {
		goto aK
	}
	cj = x
	ck = x
	cl = x
	cm = x
aL:
	e0 = m.G1
	if e0 == 2 {
		goto aM
	}
	cn = x
aN:
	e7 = m.G1
	if e7 == 0 {
		goto aO
	}
	a8 = cj
	a9 = ck
	K = cl
	ba = cm
	cp = x
aP:
	e9 = m.G1
	if e9 == 0 {
		goto aQ
	}
	ap = a8
aR:
	fa = m.G1
	cq = 0
	if base.B2i32(fa == cq)|base.B2i32(cn == cq) != 0 {
		goto aS
	}
	bb = ap
aT:
	fd = m.G1
	if fd == 0 {
		goto aU
	}
	cv = bb
aV:
	bc = cv
aW:
	fe = m.G1
	if fe == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = 1
	fq = m.G1
	if fq == cy {
		f = c
		g = n
		h = a6
		i = al
		j = am
		k = cy
		goto a
	}
	ar = cx
	goto E
aK:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	eX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cj = eW
	ck = eZ
	cl = eX
	cm = eY
	goto aL
aY:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a9
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 16
	cx = 0
	goto g
aM:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cn = e6
	goto aN
aO:
	e8 = m.G0
	a7 = e8 - 16
	m.G0 = a7
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ao
	co = *(*int32)(unsafe.Add(a, _consts[36]))
	a8 = ao
	a9 = co
	K = a7
	ba = ao
	cp = base.B2i32(co == ao)
	goto aP
aQ:
	if cp != 0 {
		bc = a8
		goto aW
	}
	ap = K + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	fb = Fn3944(m, a9, 16822849, ap)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto aY
	}
	bb = fb
	goto aT
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cs = 0
	if cs < cr {
		goto aZ
	}
	ct = cs
a0:
	if bb != 0 {
		goto a1
	}
	cu = 0
a2:
	cv = cu
	goto aV
aZ:
	ct = cr
	goto a0
a1:
	cu = ct & 16777215
	goto a2
aX:
	ff = *(*int32)(unsafe.Add(a, _consts[37]))
	if bc < ff {
		goto a3
	}
	cw = ba
a4:
	m.G0 = K + 16
	cx = cw
	goto g
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(bc*12)+uint32(_consts[38])))
	cw = fg
	goto a4
F:
	if ar == 0 {
		goto a5
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	cz = fs & 16777215
a6:
	q = cz
	goto G
a5:
	cz = 0
	goto a6
H:
	bd = 0
	fu = m.G1
	if fu == 2 {
		goto a7
	}
	bf = 8
	bg = bd
	cA = bd
a8:
	fC = m.G1
	if fC == 2 {
		goto a9
	}
	cB = bd
ba:
	fJ = m.G1
	if fJ == 0 {
		goto bb
	}
	as = bf
	bh = cA
bc:
	fL = m.G1
	cC = 0
	if base.B2i32(fL == cC)|base.B2i32(cB == cC) != 0 {
		goto bd
	}
	cD = as
be:
	fO = m.G1
	if fO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fY = m.G1
	if fY == 1 {
		f = c
		g = n
		h = q
		i = al
		j = am
		k = 2
		goto a
	}
	L = cE
	goto I
a7:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(be)))
	fA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = fz
	bg = fA
	cA = fB
	goto a8
bg:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = as
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	cE = 0
	goto h
a9:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cB = fI
	goto ba
bb:
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bf<<12 | 26
	bh = fK
	goto bc
bd:
	m.StepsLeft = b - 1
	fM = Fn1440(m, bh, bg, as, 20)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bg
	}
	cD = fM
	goto be
bf:
	cE = cD
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	o = L + 8
	goto K
L:
	r = 0
	f1 = m.G1
	if f1 == 2 {
		goto bh
	}
	cF = r
	bj = r
	at = r
	bk = r
	cG = r
	N = r
bi:
	gc = m.G1
	if gc == 2 {
		goto bj
	}
	O = r
bk:
	gj = m.G1
	if gj == 0 {
		goto bl
	}
	au = cF
	P = cG
bm:
	gk = m.G1
	cJ = 0
	if base.B2i32(gk == cJ)|base.B2i32(O == cJ) != 0 {
		goto bn
	}
	s = bk
bo:
	gn = m.G1
	if gn == 0 {
		goto bp
	}
	av = bj
bq:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(O == 1) != 0 {
		goto br
	}
	aw = au
bs:
	gs = m.G1
	if gs == 0 {
		goto bt
	}
	ax = at
bu:
	gu = m.G1
	if gu == 0 {
		goto bv
	}
	Q = N
bw:
	z = aw
	ay = av
	cM = ax
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = m.G1
	if gv == 0 {
		goto by
	}
	A = ay
	bm = cM
bz:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(O == 2) != 0 {
		goto bA
	}
	az = z
bB:
	gz = m.G1
	if gz == 0 {
		goto bC
	}
	cP = bm
bD:
	bn = az
	cQ = A
	cR = cP
	cS = Q
bE:
	gA = m.G1
	if gA == 0 {
		goto bF
	}
	cT = bn
	cU = cQ
	bo = cR
	cV = cS
bG:
	gB = m.G1
	if gB == 0 {
		goto bH
	}
bI:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(O == 3) != 0 {
		goto bJ
	}
bK:
	gE = m.G1
	if gE == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gO = m.G1
	if gO == 1 {
		f = c
		g = n
		h = q
		i = L
		j = o
		k = 3
		goto a
	}
	R = cW
	goto M
bh:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 24
	f5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(y)))
	f7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cF = f6
	bj = f7
	at = f8
	bk = gb
	cG = f9
	N = ga
	goto bi
b:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = aF
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aE
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 24
	cW = 0
	goto i
bj:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	O = gi
	goto bk
bl:
	cH = m.G0
	cI = cH - 16
	m.G0 = cI
	au = cH
	P = cI
	goto bm
bn:
	cK = 0
	m.StepsLeft = b - 1
	gl = Fn1861(m, 8, cK)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aA = au
		aB = bj
		aC = at
		aD = bk
		aE = N
		aF = cK
		goto b
	}
	s = gl
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = s
	av = 200
	goto bq
br:
	m.StepsLeft = b - 1
	gq = Fn1509(m, 200)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gr = m.G1
	if gr == cL {
		aA = au
		aB = av
		aC = at
		aD = s
		aE = N
		aF = cL
		goto b
	}
	aw = gq
	goto bs
bt:
	m.StepsLeft = b - 1
	gt = Fn5924(m, aw, 200)
	a = m.M
	b = m.StepsLeft
	ax = gt
	goto bu
bv:
	if ax != 0 {
		bn = aw
		cQ = av
		cR = ax
		cS = N
		goto bE
	}
	Q = s + 8
	goto bw
by:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	if bl != 68 {
		cT = z
		cU = ay
		bo = bl
		cV = Q
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	A = ay << 1
	bm = bl
	goto bz
bA:
	m.StepsLeft = b - 1
	gx = Fn1545(m, z, A)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		aA = z
		aB = A
		aC = bm
		aD = s
		aE = Q
		aF = 2
		goto b
	}
	az = gx
	goto bB
bC:
	m.StepsLeft = b - 1
	cN = Fn5924(m, az, A)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		z = az
		ay = A
		cM = cO
		goto bx
	}
	cP = cO
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	m.G0 = P + 16
	cW = bn
	goto i
bH:
	m.StepsLeft = b - 1
	Fn1864(m, P+12)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1111(m, bo, 16852707)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aA = cT
		aB = cU
		aC = bo
		aD = s
		aE = cV
		aF = 3
		goto b
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	goto O
P:
	aG = 0
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	aI = R
	bp = aG
	bq = aG
	br = aG
bN:
	g0 = m.G1
	if g0 == 2 {
		goto bO
	}
	bs = aG
bP:
	g7 = m.G1
	if g7 == 0 {
		goto bQ
	}
	aJ = aI
bR:
	g9 = m.G1
	cX = 0
	if base.B2i32(g9 == cX)|base.B2i32(bs == cX) != 0 {
		goto bS
	}
bT:
	hb = m.G1
	if hb == 0 {
		goto bU
	}
	S = aJ
bV:
	hc = m.G1
	if hc == 0 {
		goto bW
	}
	bt = bp
	bu = bq
	bv = br
bX:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(bs == 1) != 0 {
		goto bY
	}
	c0 = S
bZ:
	hj = m.G1
	if hj == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ht = m.G1
	if ht == 1 {
		f = c
		g = n
		h = q
		i = R
		j = o
		k = 4
		goto a
	}
	C = c6
	goto Q
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 16
	gV = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(aH)))
	gX = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gW
	bp = gZ
	bq = gX
	br = gY
	goto bN
k:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = c5
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = c1
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c2
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	c6 = 0
	goto j
bO:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	bs = g6
	goto bP
bQ:
	if aI != 0 {
		S = aI
		goto bV
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = g8
	goto bR
bS:
	cY = 0
	m.StepsLeft = b - 1
	Fn1016(m, aJ, 16820794, cY)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		c1 = aJ
		c2 = bp
		c3 = bq
		c4 = br
		c5 = cY
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	hd = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	he = Fn6046(m, S)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, _consts[41]))
	bt = he
	bu = hf
	bv = hd
	goto bX
bY:
	m.StepsLeft = b - 1
	hh = Fn3998(m, bv, S, bt, bu)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hi = m.G1
	if hi == cZ {
		c1 = S
		c2 = bt
		c3 = bu
		c4 = bv
		c5 = cZ
		goto k
	}
	c0 = hh
	goto bZ
b0:
	c6 = c0
	goto j
R:
	c7 = d + 16
	bw = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	if bw != 0 {
		goto b1
	}
b2:
	if q != 2 {
		goto b3
	}
	da = 0
b4:
	aL = da
	goto S
b1:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(bw+16))) = c8
	c9 = bw + 8
	hv = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8
	m.StepsLeft = b - 1
	Fn1451(m, hv)
	a = m.M
	b = m.StepsLeft
	goto b2
b3:
	da = q
	goto b4
T:
	m.StepsLeft = b - 1
	hx = Fn626(m, C, aL)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		f = c
		g = n
		h = aL
		i = C
		j = o
		k = 5
		goto a
	}
	aM = hx
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	db = d + 16
	T = db
	U = db
	goto W
X:
	m.StepsLeft = b - 1
	hB = Fn1161(m, 787, T, 788, U)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		f = T
		g = U
		h = aM
		i = C
		j = o
		k = 6
		goto a
	}
	bx = hB
	goto Y
ab:
	V = 0
	hF = m.G1
	if hF == 2 {
		goto b5
	}
	aN = 16826667
	X = V
	dc = V
	dd = V
	de = V
b6:
	hP = m.G1
	if hP == 2 {
		goto b7
	}
	bD = V
b8:
	hW = m.G1
	if hW == 0 {
		goto b9
	}
	p = dc
	bE = dd
ca:
	h0 = m.G1
	if h0 == 0 {
		goto cb
	}
	aO = bE
	bF = de
cc:
	h3 = m.G1
	dg = 0
	if base.B2i32(h3 == dg)|base.B2i32(bD == dg) != 0 {
		goto cd
	}
	bG = X
ce:
	h6 = m.G1
	if h6 == 0 {
		goto cf
	}
	bH = aN
	bI = bG
	bJ = aO
cg:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(bD == 1) != 0 {
		goto ch
	}
l:
	ic = m.G1
	if ic == 0 {
		goto ci
	}
m:
	in = m.G1
	if in == 1 {
		f = by
		g = bz
		h = bA
		i = bB
		j = bC
		k = 7
		goto a
	}
	goto ac
b5:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 20
	hJ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(W)))
	hL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(W)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aN = hK
	X = hO
	dc = hL
	dd = hM
	de = hN
	goto b6
n:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = dl
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bF
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 20
	goto m
b7:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	bD = hV
	goto b8
b9:
	hX = m.G0
	df = hX - 16
	m.G0 = df
	m.StepsLeft = b - 1
	hY = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	p = df
	bE = base.B2i32(hZ == 2)
	goto ca
cb:
	if bE != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	m.StepsLeft = b - 1
	h1 = Fn5106(m, p+8)
	a = m.M
	b = m.StepsLeft
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = h1
	bF = h2
	goto cc
cd:
	dh = 0
	m.StepsLeft = b - 1
	h4 = Fn1023(m, dh, aO, bF, aN, X)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		di = aN
		dj = X
		dk = aO
		dl = dh
		goto n
	}
	bG = h4
	goto ce
cf:
	h7 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bG
	h8 = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = h7
	bI = h8
	bJ = p + 12
	goto cg
ch:
	bK = 1
	m.StepsLeft = b - 1
	ia = Fn5004(m, bH, bI, bK, bJ)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == bK {
		di = bH
		dj = bI
		dk = bJ
		dl = bK
		goto n
	}
	goto l
ci:
	m.G0 = p + 16
	goto m
ad:
	dm = t + 12
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ip&32 != 0 {
		goto cj
	}
	dn = dm
ck:
	aP = dn
	aQ = 1
	goto ae
cj:
	iq = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = iq
	goto ck
af:
	m.StepsLeft = b - 1
	is = Fn4419(m, 789, aP, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		f = t
		g = aP
		h = aQ
		i = Z
		j = aa
		k = 8
		goto a
	}
	aR = is
	goto ag
ah:
	do = base.B2i32(aR < 0)
	if aR < 0 {
		bS = t
		dv = do
		dw = aQ
		dx = Z
		dy = aa
		goto aq
	}
	dp = do
	goto ai
aj:
	m.G0 = d + 32
	m.StepsLeft = b
	return bN
al:
	ix = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = ix
	goto am
an:
	m.StepsLeft = b - 1
	Fn1016(m, aS, 16826667, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		f = aS
		g = bO
		h = bP
		i = bQ
		j = bR
		k = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	iC = *(*int32)(unsafe.Add(a, _consts[39]))
	bT = iC
	goto as
at:
	iE = m.G1
	if iE == 2 {
		goto cl
	}
	aT = 16828722
	bV = bT
	bW = bS
cm:
	iM = m.G1
	if iM == 2 {
		goto cn
	}
	bX = 0
co:
	iT = m.G1
	dz = 0
	if base.B2i32(iT == dz)|base.B2i32(bX == dz) != 0 {
		goto cp
	}
	bY = aT
cq:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(bX == 1) != 0 {
		goto cr
	}
cs:
	iY = m.G1
	if iY == 0 {
		goto ct
	}
cu:
	i8 = m.G1
	if i8 == 1 {
		f = bS
		g = bT
		h = dw
		i = dx
		j = dy
		k = 10
		goto a
	}
	goto au
cl:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	iK = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	aT = iJ
	bV = iK
	bW = iL
	goto cm
o:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = dC
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dB
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bW
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 12
	goto cu
cn:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	bX = iS
	goto co
cp:
	m.StepsLeft = b - 1
	iU = Fn1115(m, aT, bV, bW)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		dB = aT
		dC = 0
		goto o
	}
	bY = iU
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn1138(m, bY)
	a = m.M
	b = m.StepsLeft
	dA = 1
	iX = m.G1
	if iX == dA {
		dB = bY
		dC = dA
		goto o
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, f, o, V int32
	var aB, aC, r, bu, bv, bw, bx, by, bz, bA, d, bB, bC, W, c, E int32
	var bD, aD, aE, aF, X, bE, F, Y, bF, aG, Z, aa, bG, aH, bH, bI int32
	var v, bJ, aI, aJ, y, G, bK, ab, bL, bM, bN, bO, bP, z, bQ, bR int32
	var bS, bT, bU, H, ac, ad, ae, af, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var aK, aL, b3, b4, aM, b5, b6, b7, b8, b9, ca, cb, A, cc, cd, ce int32
	var aN, aO, cf, ag, cg, I, ch, ah, ci, cj, ck, cl, cm, aP, cn, co int32
	var J, aQ, cp, cq, cr, cs, ct, cu, cv, aR, cw, aS, s, aT, cx, cy int32
	var cz, aU, cA, cB, ai, cC, aV, cD, cE, cF, cG, cH, cI, cJ, aW, cK int32
	var cL, cM, aX, cN, aY, cO, cP, aZ, K, aj, L, cQ, cR, cS, ak, cT int32
	var al, am, cU, an, cV, cW, cX, cY, cZ, N, c0, c1, c2, c3, ao, ap int32
	var a0, O, c4, c5, c6, c7, c8, c9, da, a1, db, dc, dd, aq, ar, de int32
	var a2, df, dg, a3, dh, di, dj, dk, dl, dm, dn, P, do, dp, dq, a4 int32
	var dr, e, ds, t, a5, n, a6, dt, a7, a8, du, dv, a9, ba, dw, dx int32
	var bb, Q, as, dy, dz, dA, p, dB, dC, q, bc, dD, dE, dF, B, dG int32
	var dH, dI, at, dJ, C, dK, dL, dM, R, D, dN, dO, dP, bd, dQ, dR int32
	var S, dS, dT, dU, dV, dW, dX, au, dY, dZ, d0, T, av, aw, d1, d2 int32
	var d3, d4, d5, d6, d7, ax, d8, be, d9, ea, ay, eb, bf, ec, ed, bg int32
	var bh, ee, ef, eg, eh, ei, ej, az, ek, el, em, en, eo, U, aA, bi int32
	var ep, eq, er, es, g, h, i, j, k, l, et, eu, ev, ew, ex, ey int32
	var w, ez, eA, eB int32
	_ = eq
	x = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	f = l0
	o = l1
	V = x
	aB = x
	aC = x
	r = x
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	d = x
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	c = aB
	E = aC
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	F = V
	Y = E
o:
	bF = m.G1
	if F != 0 {
		goto p
	}
	aG = 1
q:
	if aG != 0 {
		goto r
	}
	y = F
	G = Y
s:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	ag = f
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	I = ag
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	aY = I
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	aZ = aY
A:
	K = aZ
	aj = y
	L = G
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	ak = aj
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	al = K
	am = ak
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
	e = al
H:
	ds = m.G1
	if ds != 0 {
		goto I
	}
	t = e + 12
J:
	a5 = o
	n = am
	a6 = r
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if dt == 0 {
		goto L
	}
	Q = a5
	as = a6
M:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	p = Q
O:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto P
	}
	q = base.B2i32(p != n)
Q:
	if q != 0 {
		goto R
	}
	bc = 1
S:
	if bc != 0 {
		goto T
	}
	at = n
U:
	dJ = m.G1
	if dJ != 0 {
		goto V
	}
	C = base.B2i32(0 <= p)
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	R = p
	D = at
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
	bd = e
aa:
	dQ = m.G1
	if dQ == 0 {
		goto ab
	}
	S = bd
ac:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 9) != 0 {
		goto ad
	}
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	U = S
	aA = R
	bi = D
ag:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 10) != 0 {
		goto ah
	}
ai:
	es = m.G1
	if es == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bo
	o = bt
	V = bp
	aB = bq
	aC = br
	r = bs
	goto i
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = l
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	d = bA
	goto k
l:
	bC = m.G0
	W = bC - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	c = W
	E = base.B2i32(f == 0)
	goto m
n:
	if E != 0 {
		X = E
		goto b
	}
	aD = f & 3
	if aD != 0 {
		X = aD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = base.B2i32(aE&31 == 5)
	if aE&31 == 5 {
		K = f
		aj = V
		L = aF
		goto B
	}
	X = aF
b:
	bE = *(*int32)(unsafe.Add(a, _consts[42]))
	F = bE
	Y = X
	goto o
p:
	aG = bF
	goto q
r:
	Z = F
	aa = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	aH = 0
	if base.B2i32(bG == aH)|base.B2i32(d == aH) != 0 {
		goto al
	}
	v = Z
am:
	bJ = m.G1
	if bJ == 0 {
		goto an
	}
	aJ = aa
ao:
	y = v
	G = aJ
	goto s
al:
	m.StepsLeft = b - 1
	bH = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = f
		h = o
		i = Z
		j = aa
		k = r
		l = 0
		goto a
	}
	v = bH
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[42])) = v
	aI = base.B2i32(v == 0)
	if v == 0 {
		Z = v
		aa = aI
		goto ak
	}
	aJ = aI
	goto ao
t:
	ab = 0
	bL = m.G1
	if bL == 2 {
		goto ap
	}
	H = f
	ac = y
	ad = ab
	ae = ab
	af = f
aq:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto ar
	}
	aK = ab
as:
	if base.B2i32(bV == 0)|base.B2i32(aK == 0) != 0 {
		goto at
	}
	aM = H
au:
	b5 = m.G1
	if b5 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cf = m.G1
	if cf == aO {
		g = f
		h = o
		i = y
		j = G
		k = r
		l = aO
		goto a
	}
	ag = aN
	goto u
ap:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	H = bQ
	ac = bR
	ad = bS
	ae = bT
	af = bU
	goto aq
aw:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aL
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = H
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = af
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	aN = 0
	goto c
ar:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aK = b2
	goto as
at:
	aL = 0
	m.StepsLeft = b - 1
	b3 = Fn4928(m, H, ac, ad, ae, af, aL)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aw
	}
	aM = b3
	goto au
av:
	aN = aM
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	I = c + 4
	goto w
x:
	ah = 0
	ci = m.G1
	if ci == 2 {
		goto ax
	}
	J = I
	aQ = ah
ay:
	cp = m.G1
	if cp == 2 {
		goto az
	}
	aR = ah
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	s = aQ
	aT = ah
aC:
	cx = m.G1
	if cx == 0 {
		goto aD
	}
aE:
	cz = m.G1
	aU = 0
	if base.B2i32(cz == aU)|base.B2i32(aR == aU) != 0 {
		goto aF
	}
	ai = s
aG:
	cC = m.G1
	if cC == 0 {
		goto aH
	}
aI:
	aV = ai
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cN = m.G1
	if cN == 1 {
		g = I
		h = o
		i = y
		j = G
		k = r
		l = 2
		goto a
	}
	aY = aX
	goto y
ax:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aP)))
	co = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	J = cn
	aQ = co
	goto ay
aL:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = s
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aX = 0
	goto d
az:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = cv
	goto aA
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	s = aS
	aT = base.B2i32(aS == 0)
	goto aC
aD:
	if aT != 0 {
		goto e
	}
	if s&3 != 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if cy&31 == 5 {
		aV = s
		goto aJ
	}
e:
	goto aE
aF:
	m.StepsLeft = b - 1
	cA = Fn2845(m, s, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aL
	}
	ai = cA
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	goto aI
aK:
	aX = aV
	goto d
z:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = cP
	goto A
C:
	m.StepsLeft = b - 1
	cR = Fn1278(m, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = K
		h = o
		i = aj
		j = L
		k = r
		l = 3
		goto a
	}
	ak = cR
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	al = c
	am = 100
	goto F
G:
	an = 0
	cV = m.G1
	if cV == 2 {
		goto aM
	}
	ao = 100
	ap = o
	a0 = an
	O = an
aN:
	c4 = m.G1
	if c4 == 2 {
		goto aO
	}
	a1 = an
aP:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	aq = ap
	ar = a0
aR:
	de = m.G1
	a2 = 0
	if base.B2i32(de == a2)|base.B2i32(a1 == a2) != 0 {
		goto aS
	}
	a3 = O
aT:
	dh = m.G1
	if dh == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		g = al
		h = o
		i = am
		j = L
		k = r
		l = 4
		goto a
	}
	e = a4
	goto H
aM:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ao = c1
	ap = c2
	a0 = c3
	O = c0
	goto aN
aV:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ar
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	a4 = 0
	goto f
aO:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aP
aQ:
	dc = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	dd = Fn600(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = dd
	ar = dc
	goto aR
aS:
	m.StepsLeft = b - 1
	df = Fn4007(m, ar, O, ao, aq)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aV
	}
	a3 = df
	goto aT
aU:
	a4 = a3
	goto f
I:
	t = L
	goto J
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = a7 + 12
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	if du&32 != 0 {
		goto aW
	}
	a9 = a8
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	dw = base.B2i32(ba&32 == 0)
	if ba&32 == 0 {
		goto aY
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = dx
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	Q = c + 4
	as = dw
	goto M
aW:
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dv
	goto aX
aY:
	bb = t
	goto aZ
N:
	m.StepsLeft = b - 1
	dz = Fn4419(m, 806, Q, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = e
		h = Q
		i = n
		j = t
		k = as
		l = 5
		goto a
	}
	p = dz
	goto O
P:
	q = as
	goto Q
R:
	bc = dB
	goto S
T:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 6) != 0 {
		goto a0
	}
a1:
	dF = m.G1
	if dF != 0 {
		goto a2
	}
	B = n << 1
a3:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 7) != 0 {
		goto a4
	}
a5:
	dI = m.G1
	if dI == 0 {
		a5 = p
		n = B
		a6 = q
		goto K
	}
	at = B
	goto U
a0:
	m.StepsLeft = b - 1
	Fn4053(m, e, n)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = e
		h = p
		i = n
		j = t
		k = q
		l = 6
		goto a
	}
	goto a1
a2:
	B = n
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4015(m, e, B)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = e
		h = p
		i = B
		j = t
		k = q
		l = 7
		goto a
	}
	goto a5
V:
	C = t
	goto W
X:
	if C != 0 {
		U = e
		aA = p
		bi = at
		goto ag
	}
	dL = 17882132
	dM = *(*int32)(unsafe.Add(a, _consts[39]))
	R = dL
	D = dM
	goto Y
Z:
	m.StepsLeft = b - 1
	dO = Fn3980(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = e
		h = R
		i = D
		j = C
		k = q
		l = 8
		goto a
	}
	bd = dO
	goto aa
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dR
	goto ac
ad:
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	T = 16826122
	av = D
	aw = S
a7:
	d1 = m.G1
	if d1 == 2 {
		goto a8
	}
	ax = 0
a9:
	d8 = m.G1
	be = 0
	if base.B2i32(d8 == be)|base.B2i32(ax == be) != 0 {
		goto ba
	}
	ay = T
bb:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ax == 1) != 0 {
		goto bc
	}
bd:
	ed = m.G1
	if ed == 0 {
		goto be
	}
bf:
	en = m.G1
	if en == 1 {
		g = S
		h = R
		i = D
		j = C
		k = q
		l = 9
		goto a
	}
	goto ae
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(au)))
	dZ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	T = dY
	av = dZ
	aw = d0
	goto a7
g:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bh
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bg
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	goto bf
a8:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ax = d7
	goto a9
ba:
	m.StepsLeft = b - 1
	d9 = Fn1115(m, T, av, aw)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bg = T
		bh = 0
		goto g
	}
	ay = d9
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1138(m, ay)
	a = m.M
	b = m.StepsLeft
	bf = 1
	ec = m.G1
	if ec == bf {
		bg = ay
		bh = bf
		goto g
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	eq = Fn3980(m, U, aA)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = U
		h = aA
		i = bi
		j = C
		k = q
		l = 10
		goto a
	}
	goto ai
aj:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bL, bM, bN, bO, bP, e, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var H, h, X, I, aM, aN, J, aO, Y, bZ, b0, b1, b2, b3, b4, b5 int32
	var i, b6, b7, Z, aP, aQ, x, y, f, b8, aR, K, b9, aS, aT, ca int32
	var cb, cc, cd, ce, aa, cf, cg, ch, ab, z, aU, ci, cj, ck, cl, cm int32
	var cn, co, L, cp, A, cq, cr, N, cs, aV, aW, ct, cu, B, cv, cw int32
	var aX, cx, C, cy, cz, cA, cB, ac, cC, ad, ae, af, cD, cE, cF, cG int32
	var cH, cI, ag, cJ, cK, cL, aY, cM, aZ, a0, c, cN, ah, a1, a2, a3 int32
	var O, ai, aj, j, cO, a4, l, a5, a6, P, cP, a7, Q, d, cQ, a8 int32
	var a9, ba, ak, cR, al, R, cS, bb, am, an, cT, cU, bc, cV, v, cW int32
	var bd, be, ao, D, cX, ap, cY, cZ, c0, c1, c2, E, c3, c4, c5, c6 int32
	var c7, S, aq, ar, as, at, c8, c9, da, db, dc, dd, de, df, bf, bg int32
	var dg, dh, bh, di, dj, dk, dl, dm, dn, do, F, dp, dq, dr, bi, ds int32
	var au, dt, T, du, av, dv, dw, dx, dy, dz, bj, dA, dB, U, bk, dC int32
	var dD, dE, dF, dG, dH, dI, bl, dJ, bm, n, bn, dK, dL, dM, bo, dN int32
	var dO, aw, dP, bp, dQ, dR, dS, dT, dU, dV, dW, bq, dX, dY, dZ, br int32
	var d0, bs, d1, d2, bt, ax, V, ay, d3, d4, d5, w, d6, bu, d7, d8 int32
	var bv, bw, G, bx, by, bz, bA, az, aA, aB, aC, d9, ea, eb, bB, ec int32
	var bC, ed, bD, aD, bE, bF, ee, bG, ef, eg, aE, aF, eh, ei, ej, ek int32
	var el, em, aG, en, eo, ep, W, aH, aI, eq, er, es, et, eu, ev, ew int32
	var aJ, ex, bH, ey, ez, aK, eA, bI, eB, eC, bJ, bK, eD, eE, eF, eG int32
	var eH, eI, aL, eJ, eK, eL, eM, eN, o, p, q, r, s, t, u, eO int32
	var eP, eQ, eR, eS, eT, g, eU, eV, eW int32
	k = 0
	bL = m.G1
	if bL == 2 {
		goto i
	}
	H = l0
	h = l1
	X = l2
	I = l3
	aM = k
	aN = k
	J = k
	aO = k
	Y = k
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	i = k
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	aQ = k
	x = aM
	y = aN
	f = aO
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	K = x
p:
	b9 = m.G1
	aS = 0
	if base.B2i32(b9 == aS)|base.B2i32(i == aS) != 0 {
		goto q
	}
	aZ = y
r:
	a0 = K
	c = aZ
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	O = H
	ai = I
	aj = a0
	j = Y
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	a4 = aj
	l = J
w:
	a5 = O
	a6 = ai
	P = a4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto y
	}
	Q = a5
	d = a6
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	al = Q
	R = P
B:
	cS = m.G1
	if R != 0 {
		goto C
	}
	bb = 1
D:
	if bb != 0 {
		goto E
	}
	ao = al
	D = R
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	au = ao
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	T = au
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	bs = T
L:
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bt = d
N:
	ax = bs
	V = bt
	ay = D
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	w = V
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	bz = ax
	bA = ay
S:
	az = bz
	aA = w
	aB = bA
	aC = l
T:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	bB = az
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	aE = bB
	aF = aB
X:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	eN = m.G1
	if eN == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 36
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	H = bQ
	h = bR
	X = bS
	I = bT
	aM = bU
	aN = bV
	J = bY
	aO = bW
	Y = bX
	goto j
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = u
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = s
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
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
	i = b5
	goto l
m:
	b7 = m.G0
	Z = b7 - 16
	m.G0 = Z
	aP = h<<3 + 20
	aQ = base.B2i32(1023 < aP)
	x = Z
	y = aP
	f = Z
	goto n
o:
	if aQ != 0 {
		K = f + 8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	aR = x - (y+15)&-16
	m.G0 = aR
	a0 = x
	c = aR
	goto s
q:
	aT = 0
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	ab = K
	z = y
	aU = aT
ac:
	ci = m.G1
	if ci == 2 {
		goto ad
	}
	L = aT
ae:
	cp = m.G1
	if cp != 0 {
		goto af
	}
	A = base.B2i32(0 <= z)
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	N = ab
ai:
	cs = m.G1
	aV = 0
	if base.B2i32(cs == aV)|base.B2i32(L == aV) != 0 {
		goto aj
	}
ak:
	cu = m.G1
	if cu == 0 {
		goto al
	}
	B = N
am:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(L == 1) != 0 {
		goto an
	}
	C = A
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
aq:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(L == 2) != 0 {
		goto ar
	}
	ac = B
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cM = m.G1
	if cM == 1 {
		o = H
		p = I
		q = K
		r = y
		s = J
		t = Y
		u = 0
		goto a
	}
	aZ = aY
	goto r
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = cf
	z = ch
	aU = cg
	goto ac
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = af
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aY = 0
	goto c
ad:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	L = co
	goto ae
af:
	A = aU
	goto ag
ah:
	if A != 0 {
		B = ab
		goto am
	}
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	N = cr
	goto ai
aj:
	aW = 0
	m.StepsLeft = b - 1
	Fn1016(m, N, 16903467, aW)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ad = N
		ae = A
		af = aW
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	cw = Fn1437(m, 0, 32794, 20)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cx = m.G1
	if cx == aX {
		ad = B
		ae = A
		af = aX
		goto b
	}
	C = cw
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	goto aq
ar:
	m.StepsLeft = b - 1
	cA = Fn1509(m, z)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ad = B
		ae = C
		af = 2
		goto b
	}
	ac = cA
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(C+16))) = int32(uint32(z+3) >> 2)
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ac
	aY = ac
	goto c
t:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	a1 = c + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = I
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
	a2 = c + 8
	*(*int32)(unsafe.Add(a, uint32(a2))) = ah
	a3 = c + 12
	*(*int32)(unsafe.Add(a, uint32(a3))) = H
	O = base.B2i32(h <= ah)
	ai = a3
	aj = a1
	j = a2
	goto u
v:
	if O != 0 {
		az = O
		aA = ai
		aB = aj
		aC = J
		goto T
	}
	a4 = 0
	l = c + 20
	goto w
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(X+P<<2)))
	Q = base.B2i32(a7 == 0)
	d = a7
	goto z
A:
	if Q != 0 {
		ak = Q
		goto d
	}
	a8 = d & 3
	if a8 != 0 {
		ak = a8
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = base.B2i32(a9&31 == 5)
	if a9&31 == 5 {
		ax = ba
		V = d
		ay = P
		goto O
	}
	ak = ba
d:
	cR = *(*int32)(unsafe.Add(a, _consts[42]))
	al = ak
	R = cR
	goto B
C:
	bb = cS
	goto D
E:
	am = al
	an = R
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 1) != 0 {
		goto av
	}
	v = an
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	be = am
ay:
	ao = be
	D = v
	goto F
av:
	m.StepsLeft = b - 1
	cU = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cV = m.G1
	if cV == bc {
		o = am
		p = d
		q = an
		r = c
		s = l
		t = j
		u = bc
		goto a
	}
	v = cU
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[42])) = v
	bd = base.B2i32(v == 0)
	if v == 0 {
		am = bd
		an = v
		goto au
	}
	be = bd
	goto ay
G:
	ap = 0
	cY = m.G1
	if cY == 2 {
		goto az
	}
	S = d
	aq = D
	ar = ap
	as = ap
	at = d
aA:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	bf = ap
aC:
	if base.B2i32(c8 == 0)|base.B2i32(bf == 0) != 0 {
		goto aD
	}
	bh = S
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		o = ao
		p = d
		q = D
		r = c
		s = l
		t = j
		u = 2
		goto a
	}
	au = bi
	goto H
az:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	S = c3
	aq = c4
	ar = c5
	as = c6
	at = c7
	goto aA
aG:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bg
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = at
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	bi = 0
	goto e
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bf = df
	goto aC
aD:
	bg = 0
	m.StepsLeft = b - 1
	dg = Fn4928(m, S, aq, ar, as, at, bg)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aG
	}
	bh = dg
	goto aE
aF:
	bi = bh
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	T = f + 12
	goto J
K:
	av = 0
	dv = m.G1
	if dv == 2 {
		goto aH
	}
	U = T
	bk = av
aI:
	dC = m.G1
	if dC == 2 {
		goto aJ
	}
	bl = av
aK:
	dJ = m.G1
	if dJ == 0 {
		goto aL
	}
	n = bk
	bn = av
aM:
	dK = m.G1
	if dK == 0 {
		goto aN
	}
aO:
	dM = m.G1
	bo = 0
	if base.B2i32(dM == bo)|base.B2i32(bl == bo) != 0 {
		goto aP
	}
	aw = n
aQ:
	dP = m.G1
	if dP == 0 {
		goto aR
	}
aS:
	bp = aw
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		o = T
		p = d
		q = D
		r = c
		s = l
		t = j
		u = 3
		goto a
	}
	bs = br
	goto L
aH:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bj)))
	dB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	U = dA
	bk = dB
	goto aI
aV:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = U
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = n
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	br = 0
	goto f
aJ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bl = dI
	goto aK
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	n = bm
	bn = base.B2i32(bm == 0)
	goto aM
aN:
	if bn != 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if dL&31 == 5 {
		bp = n
		goto aT
	}
g:
	goto aO
aP:
	m.StepsLeft = b - 1
	dN = Fn2845(m, n, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aV
	}
	aw = dN
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	goto aS
aU:
	br = bp
	goto f
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = d2
	goto N
P:
	m.StepsLeft = b - 1
	d4 = Fn1278(m, V)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = ax
		p = V
		q = ay
		r = c
		s = l
		t = j
		u = 4
		goto a
	}
	w = d4
	goto Q
R:
	bu = w + 12
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if d7&32 != 0 {
		goto aW
	}
	bv = bu
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	G = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bx = l + bw<<3
	*(*int32)(unsafe.Add(a, uint32(bx))) = bv
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = w
	by = base.B2i32(G < h)
	if G < h {
		a5 = by
		a6 = w
		P = G
		goto x
	}
	bz = by
	bA = G
	goto S
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = d8
	goto aX
U:
	m.StepsLeft = b - 1
	ea = Fn4419(m, 929, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		o = az
		p = aA
		q = aB
		r = c
		s = aC
		t = j
		u = 5
		goto a
	}
	bB = ea
	goto V
W:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC != 0 {
		ef = *(*int32)(unsafe.Add(a, uint32(c)))
		eg = *(*int32)(unsafe.Add(a, uint32(c+ef<<3+24)))
		aE = eg
		aF = bC
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ed != 0 {
		goto aY
	}
aZ:
	m.G0 = f + 16
	bG = 1
	m.StepsLeft = b
	return h<<(uint(bG)%32) | bG
aY:
	bD = f + 8
	aD = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	if aD != 0 {
		goto a0
	}
a1:
	goto aZ
a0:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = bE
	bF = aD + 8
	ee = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	m.StepsLeft = b - 1
	Fn1451(m, ee)
	a = m.M
	b = m.StepsLeft
	goto a1
Y:
	ei = m.G1
	if ei == 2 {
		goto a2
	}
	W = 16798298
	aH = aF
	aI = aE
a3:
	eq = m.G1
	if eq == 2 {
		goto a4
	}
	aJ = 0
a5:
	ex = m.G1
	bH = 0
	if base.B2i32(ex == bH)|base.B2i32(aJ == bH) != 0 {
		goto a6
	}
	aK = W
a7:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aJ == 1) != 0 {
		goto a8
	}
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
bb:
	eM = m.G1
	if eM == 1 {
		o = aE
		p = aA
		q = aF
		r = c
		s = aC
		t = j
		u = 6
		goto a
	}
	goto Z
a2:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	eo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	W = en
	aH = eo
	aI = ep
	goto a3
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bK
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 12
	goto bb
a4:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aJ = ew
	goto a5
a6:
	m.StepsLeft = b - 1
	ey = Fn1115(m, W, aH, aI)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bJ = W
		bK = 0
		goto h
	}
	aK = ey
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1138(m, aK)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eB = m.G1
	if eB == bI {
		bJ = aK
		bK = bI
		goto h
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aQ, aR, aS, aT, aU, q, aV, aW, aX, aY, aZ, d, e, ah, ai int32
	var aj, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, ak, al, f, y, b int32
	var a9, ba, r, bb, bc, T, bd, be, z, o, bf, am, bg, bh, A, bi int32
	var bj, B, an, bk, s, bl, bm, C, bn, bo, bp, bq, br, bs, ao, bt int32
	var bu, D, U, bv, bw, bx, by, bz, bA, bB, bC, ap, bD, bE, aq, bF int32
	var bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, as, at, bP, V, bQ, au int32
	var E, av, bR, F, W, X, bS, bT, bU, G, t, aw, bV, ax, ay, az int32
	var aA, H, aB, Y, bW, aC, bX, I, J, bY, bZ, b0, b1, b2, b3, Z int32
	var b4, b5, b6, aa, ab, ac, b7, b8, b9, ca, cb, cc, cd, ce, aD, cf int32
	var cg, ch, ci, cj, ck, cl, ad, cm, cn, co, cp, K, aE, ae, cq, L int32
	var cr, cs, ct, aF, N, O, p, cu, cv, aG, cw, cx, cy, cz, cA, aH int32
	var cB, cC, P, aI, cD, cE, cF, cG, cH, cI, cJ, aJ, cK, cL, Q, R int32
	var cM, aK, cN, cO, aL, cP, cQ, cR, cS, cT, cU, cV, aM, cW, cX, cY int32
	var aN, cZ, af, c0, h, u, v, c1, ag, c2, c3, c4, c5, aO, S, c6 int32
	var i, j, k, l, n, c7, c8, c9, da, db, dc, w, dd, de, df int32
	var dg, dh, aP, di int64
	x = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	d = l0
	e = l1
	ah = x
	ai = x
	aj = x
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	g = x
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	f = ah
	y = ai
	b = aj
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	T = y
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	z = f
	o = T
q:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(g == am) != 0 {
		goto r
	}
	A = z
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	B = A
	an = o
u:
	bk = m.G1
	if bk != 0 {
		goto v
	}
	s = base.B2i32(uint32(B) < 4261412864)
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	C = B
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	V = C
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	F = d
	W = V
	X = s
C:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	G = F
	t = W
	aw = X
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	az = t
	aA = aw
I:
	H = G
	aB = az
	Y = aA
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	I = aB
	J = Y
L:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	K = H
	aE = I
	ae = J
O:
	cq = m.G1
	if cq != 0 {
		goto P
	}
	L = b + 8
Q:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	aF = L
S:
	N = K
	O = ae
	p = aF
T:
	cu = m.G1
	if base.B2i32(cu == 0)&base.B2i32(p == 10) != 0 {
		h = N
		u = p
		v = O
		goto b
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	af = N
V:
	c0 = m.G1
	if c0 == 0 {
		S = af
		goto c
	}
	h = af
	u = p
	v = O
b:
	c1 = m.G1
	if c1 == 0 {
		goto W
	}
	ag = e
X:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
	aO = h
ab:
	S = aO
c:
	c6 = m.G1
	if c6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aV
	e = aZ
	ah = aW
	ai = aX
	aj = aY
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = n
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	m.StepsLeft = c
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto k
l:
	a8 = m.G0
	ak = a8 + -64
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	f = al
	y = base.B2i32(al&32768 == 0)
	b = ak
	goto m
n:
	if y == 0 {
		goto ad
	}
	if f&983040 != 0 {
		h = d
		u = f
		v = y
		goto b
	}
	S = 2
	goto c
ae:
	r = d + 12
	bb = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bb == 17111232 {
		h = d
		u = f
		v = r
		goto b
	}
	dg = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	aP = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	di = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1151
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aP)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	T = base.B2i32(d == 0)
	goto o
ad:
	ba = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ba != 0 {
		goto ae
	}
	S = 2
	goto c
p:
	if T != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	if f&31 == 27 {
		goto d
	}
	be = base.B2i32(f&2048 == 0)
	if f&2048 == 0 {
		B = f
		an = be
		goto u
	}
d:
	z = b + 24
	o = b + 60
	goto q
r:
	m.StepsLeft = c - 1
	bg = Fn3944(m, z, e, o)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = d
		j = e
		k = z
		l = o
		n = 0
		goto a
	}
	A = bg
	goto s
t:
	if A == 0 {
		h = d
		u = A
		v = o
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = d
	O = o
	p = bj
	goto T
v:
	s = an
	goto w
x:
	if s != 0 {
		G = d
		t = B
		aw = s
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, _consts[43]))
	C = bm
	goto y
z:
	bo = m.G1
	if bo == 2 {
		goto af
	}
	D = d
	U = C
ag:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto ah
	}
	ap = 0
ai:
	if base.B2i32(bv == 0)|base.B2i32(ap == 0) != 0 {
		goto aj
	}
	aq = D
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bP = m.G1
	if bP == at {
		i = d
		j = e
		k = C
		l = s
		n = at
		goto a
	}
	V = as
	goto A
af:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	D = bt
	U = bu
	goto ag
am:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = U
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	as = 0
	goto e
ah:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ap = bC
	goto ai
aj:
	m.StepsLeft = c - 1
	bD = Fn4807(m, D, U, 2)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto am
	}
	aq = bD
	goto ak
al:
	as = aq
	goto e
B:
	au = 1
	E = V>>(uint(au)%32) + au
	av = base.B2i32(uint32(E) < 1073741824)
	if uint32(E) < 1073741824 {
		H = d
		aB = av
		Y = E
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	F = bR
	W = av
	X = E
	goto C
D:
	m.StepsLeft = c - 1
	Fn1016(m, F, 16796168, 0)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = F
		j = e
		k = W
		l = X
		n = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(G))) = t&-2049 + 33554432
	ax = 127
	ay = base.B2i32(uint32(t) < 4227858432)
	if uint32(t) < 4227858432 {
		K = G
		aE = ay
		ae = ax
		goto O
	}
	az = ay
	aA = ax
	goto I
K:
	aC = 1
	bX = *(*int32)(unsafe.Add(a, _consts[43]))
	I = bX
	J = Y<<(uint(aC)%32) | aC
	goto L
M:
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	aa = H
	ab = I
	ac = J
ao:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	aD = 0
aq:
	if base.B2i32(b7 == 0)|base.B2i32(aD == 0) != 0 {
		goto ar
	}
f:
	cp = m.G1
	if cp == 1 {
		i = H
		j = e
		k = I
		l = J
		n = 3
		goto a
	}
	goto N
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = b4
	ab = b5
	ac = b6
	goto ao
as:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	goto f
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn4817(m, aa, ab, ac)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto as
	}
	goto f
P:
	L = aE
	goto Q
R:
	m.StepsLeft = c - 1
	cs = Fn1161(m, 1152, L, 1011, K)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = K
		j = e
		k = L
		l = ae
		n = 4
		goto a
	}
	aF = cs
	goto S
U:
	aG = 0
	cw = m.G1
	if cw == 2 {
		goto at
	}
	P = p
	aI = aG
au:
	cD = m.G1
	if cD == 2 {
		goto av
	}
	aJ = aG
aw:
	cK = m.G1
	if cK == 0 {
		goto ax
	}
	R = aI
ay:
	cM = m.G1
	aK = 0
	if base.B2i32(cM == aK)|base.B2i32(aJ == aK) != 0 {
		goto az
	}
	aL = P
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cZ = m.G1
	if cZ == 1 {
		i = N
		j = e
		k = p
		l = O
		n = 5
		goto a
	}
	af = aN
	goto V
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aH)))
	cC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	P = cB
	aI = cC
	goto au
aC:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = R
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	aN = 0
	goto g
av:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aJ = cJ
	goto aw
ax:
	cL = m.G0
	Q = cL - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	R = Q
	goto ay
az:
	m.StepsLeft = c - 1
	cN = Fn171(m, 2, R)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aC
	}
	aL = cN
	goto aA
aB:
	m.G0 = R + 16
	aN = aL
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ag = b + 24
	goto X
Y:
	m.StepsLeft = c - 1
	Fn1626(m, h, 1153, ag)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = h
		j = ag
		k = u
		l = v
		n = 6
		goto a
	}
	goto Z
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = c5
	goto ab
ac:
	m.G0 = b - -64
	m.StepsLeft = c
	return S
}
func Fn1763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b5, b6, b7, b8, b9, r, ca, cb, cc, cd, ce, cf, cg, aW, u int32
	var W, v, s, aX, C, ch, ci, cj, ck, cl, cm, cn, d, co, aY, aZ int32
	var ap, D, cp, a0, E, cq, cr, cs, ct, cu, F, cv, cw, cx, cy, cz int32
	var G, a1, a2, a3, a4, cA, cB, cC, cD, cE, cF, cG, X, cH, a5, cI int32
	var cJ, cK, H, I, Y, Z, cL, a6, cM, a7, cN, cO, aq, cP, J, cQ int32
	var cR, a8, cS, K, cT, aa, ar, cU, a9, cV, cW, as, cX, cY, at, au int32
	var av, aw, cZ, c0, c1, c2, c3, c4, L, c5, c6, c7, ax, c8, N, c9 int32
	var ay, da, db, c, dc, az, dd, de, df, dg, dh, ba, di, dj, aA, bb int32
	var dk, ab, dl, dm, dn, do, dp, dq, dr, ds, bc, dt, du, aB, dv, bd int32
	var dw, dx, aC, dy, dz, dA, dB, dC, dD, be, dE, dF, dG, bf, dH, f int32
	var dI, dJ, ac, dK, ad, dL, w, dM, dN, dO, dP, dQ, x, dR, dS, dT int32
	var dU, dV, dW, aD, bg, bh, bi, bj, bk, dX, dY, dZ, d0, d1, d2, d3 int32
	var bl, d4, bm, bn, d5, d6, O, bo, P, Q, d7, d8, bp, bq, d9, ea int32
	var aE, br, eb, aF, aG, aH, ec, ed, bs, ee, bt, aI, aJ, ef, bu, eg int32
	var eh, ei, ej, ek, el, em, en, bv, eo, bw, ep, eq, er, es, et, eu int32
	var y, ev, ew, ex, ey, bx, ez, by, bz, aK, ae, aL, eA, bA, aM, bB int32
	var g, af, eB, bC, bD, eC, bE, eD, e, R, eE, bF, eF, eG, eH, bG int32
	var bH, eI, ag, eJ, bI, ah, S, eK, eL, eM, z, eN, eO, eP, p, eQ int32
	var eR, eS, ai, eT, eU, eV, aN, eW, eX, eY, bJ, eZ, T, e0, aj, e1 int32
	var ak, e2, al, e3, aO, A, bK, bL, bM, bN, aP, bO, bP, bQ, aQ, bR int32
	var bS, e4, U, bT, am, V, e5, e6, e7, B, e8, e9, fa, an, fb, fc int32
	var fd, ao, fe, ff, fg, bU, aR, aS, fh, aT, aU, bV, bW, bX, bY, bZ int32
	var b0, fi, fj, b1, aV, fk, b2, fl, fm, b3, fn, fo, fp, h, i, j int32
	var k, l, n, o, fq, fr, fs, ft, fu, fv, t, fw, fx, fy, b4 int32
	_, _, _ = eg, ff, fn
	q = 0
	b5 = m.G1
	if b5 == 2 {
		goto l
	}
	aW = l0
	u = q
	W = q
	v = q
	s = q
	aX = q
	C = q
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	d = q
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	ap = aW
	D = aX
q:
	cp = m.G1
	a0 = 0
	if base.B2i32(cp == a0)|base.B2i32(d == a0) != 0 {
		goto r
	}
	N = ap
s:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	c = W
u:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	f = C
w:
	dI = m.G1
	if dI == 0 {
		goto x
	}
	ac = N
y:
	dK = m.G1
	if dK == 0 {
		goto z
	}
	ad = ac
A:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bx = ad
D:
	ez = m.G1
	if ez == 0 {
		goto E
	}
	aK = bx
	ae = u
	aL = v
F:
	eA = m.G1
	if ae != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
	bX = aK
	bY = ae
	bZ = aL
	b0 = s
J:
	fi = m.G1
	if fi == 0 {
		goto K
	}
L:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 14) != 0 {
		goto M
	}
N:
	fp = m.G1
	if fp == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 28
	b9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = ca
	u = cg
	W = cb
	v = cc
	s = ce
	aX = cd
	C = cf
	goto m
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = o
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
	m.StepsLeft = b
	return 0
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	d = cn
	goto o
p:
	aY = m.G0
	aZ = aY - 16
	m.G0 = aZ
	ap = aY
	D = aZ
	goto q
r:
	E = 0
	cq = m.G1
	if cq == 2 {
		goto P
	}
	G = 1
	a1 = E
	a2 = E
	a3 = E
	a4 = E
Q:
	cA = m.G1
	if cA == 2 {
		goto R
	}
	X = E
S:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	H = a1
	I = a2
	Y = a3
	Z = a4
U:
	cL = m.G1
	if H != 0 {
		goto V
	}
	a6 = 1
W:
	if a6 != 0 {
		goto X
	}
	J = G
Y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(X == 1) != 0 {
		goto Z
	}
	K = H
aa:
	cT = m.G1
	if cT == 0 {
		goto ab
	}
	aa = J
	ar = I
ac:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(X == 2) != 0 {
		goto ad
	}
	as = aa
ae:
	cX = m.G1
	if cX == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c8 = m.G1
	if c8 == 1 {
		h = ap
		i = u
		j = W
		k = v
		l = s
		n = C
		o = 0
		goto a
	}
	N = ax
	goto s
P:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = cv
	a1 = cz
	a2 = cw
	a3 = cx
	a4 = cy
	goto Q
f:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = Z
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	ax = 0
	goto e
R:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	X = cG
	goto S
T:
	a5 = G + 13
	m.StepsLeft = b - 1
	cI = Fn1448(m, a5)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	H = base.B2i32(cI == 0)
	I = a5
	Y = cJ
	Z = cK
	goto U
V:
	a6 = cL
	goto W
X:
	cM = m.G1
	a7 = 0
	if base.B2i32(cM == a7)|base.B2i32(X == a7) != 0 {
		goto ag
	}
	aq = G
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	J = aq
	goto Y
ag:
	m.StepsLeft = b - 1
	cN = Fn1440(m, Y, Z, 5, I)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		at = G
		au = H
		av = I
		aw = 0
		goto f
	}
	aq = cN
	goto ah
ai:
	ax = aq
	goto e
Z:
	m.StepsLeft = b - 1
	cR = Fn1440(m, Y, Z, 8197, 20)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cS = m.G1
	if cS == a8 {
		at = J
		au = H
		av = I
		aw = a8
		goto f
	}
	K = cR
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K+16))) = J
	aa = J + 1
	ar = K + 12
	goto ac
ad:
	a9 = 1
	m.StepsLeft = b - 1
	cV = Fn1544(m, aa, a9)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a9 {
		at = aa
		au = K
		av = ar
		aw = 2
		goto f
	}
	as = cV
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cY)
	ax = K
	goto e
t:
	ay = 1
	m.StepsLeft = b - 1
	da = Fn4020(m, N, 16777336, ay)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == ay {
		h = N
		i = u
		j = W
		k = v
		l = s
		n = C
		o = ay
		goto a
	}
	c = da
	goto u
v:
	az = 0
	dd = m.G1
	if dd == 2 {
		goto aj
	}
	aA = az
	bb = az
ak:
	dk = m.G1
	if dk != 0 {
		goto al
	}
	ab = 0
am:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto an
	}
	bc = az
ao:
	if base.B2i32(dl == 0)|base.B2i32(bc == 0) != 0 {
		goto ap
	}
	aB = aA
aq:
	dv = m.G1
	if dv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		h = N
		i = u
		j = c
		k = v
		l = s
		n = C
		o = 2
		goto a
	}
	f = bf
	goto w
as:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ab
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bf = 0
	goto h
aj:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ba)))
	dj = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aA = di
	bb = dj
	goto ak
al:
	ab = bb
	goto am
an:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bc = ds
	goto ao
ap:
	m.StepsLeft = b - 1
	dt = Fn642(m)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto as
	}
	aB = dt
	goto aq
ar:
	if aB < 0 {
		aC = ab
		goto i
	}
	bd = aB & 16777215
	dw = *(*int32)(unsafe.Add(a, _consts[37]))
	if dw <= bd {
		aC = ab
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bd*12)+uint32(_consts[38])))
	aC = dx
i:
	bf = aC
	goto h
x:
	dJ = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = dJ
	goto y
z:
	if ac != 0 {
		bx = ac
		goto D
	}
	ad = D + 12
	goto A
B:
	w = 0
	dM = m.G1
	if dM == 2 {
		goto at
	}
	aD = ad
	bg = w
	bh = w
	bi = w
	bj = w
	bk = w
au:
	dX = m.G1
	if dX == 2 {
		goto av
	}
	bl = w
aw:
	d4 = m.G1
	if d4 == 0 {
		goto ax
	}
	O = bg
	bo = bh
	P = bj
	Q = bk
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	aF = O
	aG = bo
	aH = Q
aA:
	ec = m.G1
	if ec == 0 {
		goto aB
	}
	aI = aG
	aJ = bi
aC:
	ef = m.G1
	bu = 0
	if base.B2i32(ef == bu)|base.B2i32(bl == bu) != 0 {
		goto aD
	}
aE:
	ei = m.G1
	if ei == 0 {
		goto aF
	}
j:
	em = m.G1
	if em == 0 {
		goto aG
	}
b:
	en = m.G1
	if en == 0 {
		goto aH
	}
k:
	ey = m.G1
	if ey == 1 {
		h = ad
		i = u
		j = c
		k = v
		l = s
		n = f
		o = 3
		goto a
	}
	goto C
at:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	dS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aD = dR
	bg = dS
	bh = dT
	bi = dW
	bj = dU
	bk = dV
	goto au
aI:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aJ
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	goto k
av:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bl = d3
	goto aw
ax:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	bn = bm + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	d6 = *(*int32)(unsafe.Add(a, _consts[29]))
	O = d6
	bo = bn
	P = bm
	Q = d5
	goto ay
az:
	if O == 0 {
		goto aJ
	}
	if O != Q {
		aE = O
		goto g
	}
	goto b
g:
	br = P + 45
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	aF = aE
	aG = base.B2i32(eb != 1)
	aH = br
	goto aA
aK:
	bq = bp + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if Q == d9 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bq)))
	aE = ea
	goto g
aJ:
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(d8+28)))
	if bp != 0 {
		goto aK
	}
	if Q != 0 {
		aE = 0
		goto g
	}
	goto b
aB:
	if aG != 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = ed + 28
	ee = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ee+24)))
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[44]))) = 0
	aI = bt + 88
	aJ = bs
	goto aC
aD:
	m.StepsLeft = b - 1
	eg = Fn5860(m, aI)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aI
	}
	goto aE
aF:
	ej = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+24)))
	m.StepsLeft = b - 1
	Fn4418(m, ek+80)
	a = m.M
	b = m.StepsLeft
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if el != 0 {
		goto aL
	}
	goto j
aG:
	*(*int32)(unsafe.Add(a, uint32(P+32))) = aF
	goto b
aH:
	bv = P + 36
	eo = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	*(*int32)(unsafe.Add(a, uint32(aD))) = bw
	goto k
E:
	by = *(*int32)(unsafe.Add(a, _consts[45]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aK = bz
	ae = base.B2i32(bz == 0)
	aL = by
	goto F
G:
	bA = eA
	goto H
I:
	aM = aK
	bB = ae
	g = aL
	af = s
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto aN
	}
	e = aM
	R = bB
aO:
	eE = m.G1
	if R != 0 {
		goto aP
	}
	bF = 1
aQ:
	if bF != 0 {
		goto aR
	}
	bH = R
aS:
	eI = m.G1
	if eI != 0 {
		goto aT
	}
	ag = base.B2i32(e == 0)
aU:
	eJ = m.G1
	if eJ == 0 {
		goto aV
	}
	ah = ag
	S = af
aW:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 5) != 0 {
		goto aX
	}
	z = ah
aY:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 6) != 0 {
		goto aZ
	}
	p = S
a0:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 7) != 0 {
		goto a1
	}
	ai = z
a2:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 8) != 0 {
		goto a3
	}
	aN = ai
a4:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 9) != 0 {
		goto a5
	}
	bJ = aN
a6:
	eZ = m.G1
	if eZ == 0 {
		goto a7
	}
	am = e
	V = bJ
a8:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 10) != 0 {
		goto a9
	}
	B = am
ba:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 11) != 0 {
		goto bb
	}
	an = V
bc:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 12) != 0 {
		goto bd
	}
	ao = B
be:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 13) != 0 {
		goto bf
	}
bg:
	bU = ao
	aR = an
	aS = p
bh:
	fh = m.G1
	if fh == 0 {
		goto bi
	}
	bV = bU
	bW = g
bj:
	bX = bV
	bY = aR
	bZ = bW
	b0 = aS
	goto J
aN:
	bC = 61
	m.StepsLeft = b - 1
	bD = Fn6040(m, aM, bC)
	a = m.M
	b = m.StepsLeft
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eC == bC {
		goto bk
	}
	bE = 0
bl:
	eD = *(*int32)(unsafe.Add(a, _consts[45]))
	e = bE
	R = base.B2i32(g == eD)
	goto aO
bk:
	bE = bD
	goto bl
aP:
	bF = eE
	goto aQ
aR:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 4) != 0 {
		goto bm
	}
	bG = R
bn:
	bH = bG
	goto aS
bm:
	m.StepsLeft = b - 1
	eG = Fn4020(m, c, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		h = e
		i = R
		j = c
		k = g
		l = af
		n = f
		o = 4
		goto a
	}
	bG = eG
	goto bn
aT:
	ag = bH
	goto aU
aV:
	if ag != 0 {
		bU = e
		aR = ag
		aS = af
		goto bh
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = bI
	S = e - bI
	goto aW
aX:
	m.StepsLeft = b - 1
	eL = Fn4022(m, ah, S, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = e
		i = ah
		j = c
		k = g
		l = S
		n = f
		o = 5
		goto a
	}
	z = eL
	goto aY
aZ:
	m.StepsLeft = b - 1
	eO = Fn2812(m, z)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = e
		i = z
		j = c
		k = g
		l = S
		n = f
		o = 6
		goto a
	}
	p = eO
	goto a0
a1:
	m.StepsLeft = b - 1
	eR = Fn4105(m, z)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = e
		i = z
		j = c
		k = g
		l = p
		n = f
		o = 7
		goto a
	}
	ai = eR
	goto a2
a3:
	m.StepsLeft = b - 1
	eU = Fn4079(m, c, ai)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		h = e
		i = ai
		j = c
		k = g
		l = p
		n = f
		o = 8
		goto a
	}
	aN = eU
	goto a4
a5:
	m.StepsLeft = b - 1
	eX = Fn4020(m, c, 16915794, 4)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		h = e
		i = aN
		j = c
		k = g
		l = p
		n = f
		o = 9
		goto a
	}
	bJ = eX
	goto a6
a7:
	T = e + 1
	if T&3 == 0 {
		A = T
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if e0 == 0 {
		goto bo
	}
	aj = e + 2
	if aj&3 == 0 {
		A = aj
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if e1 == 0 {
		U = aj
		goto d
	}
	b4 = 3
	ak = e + b4
	if ak&b4 == 0 {
		A = ak
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if e2 == 0 {
		U = ak
		goto d
	}
	al = e + 4
	if al&3 == 0 {
		A = al
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if e3 == 0 {
		U = al
		goto d
	}
	aO = e + 5
	if aO&3 != 0 {
		U = aO
		goto d
	}
	A = aO
c:
	bK = A - 5
	bL = A - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 4
	bN = bK + bM
	aP = bL + bM
	bO = *(*int32)(unsafe.Add(a, uint32(aP)))
	bP = -2139062144
	if (16843008-bO|bO)&bP == bP {
		bK = bN
		bL = aP
		goto bp
	}
	bQ = bN
	aQ = aP
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 1
	bS = bQ + bR
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if e4 != 0 {
		bQ = bS
		aQ = aQ + bR
		goto bq
	}
	U = bS
d:
	bT = U - T
br:
	am = T
	V = bT
	goto a8
bo:
	bT = 0
	goto br
a9:
	m.StepsLeft = b - 1
	e6 = Fn4022(m, am, V, f)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = am
		i = V
		j = c
		k = g
		l = p
		n = f
		o = 10
		goto a
	}
	B = e6
	goto ba
bb:
	m.StepsLeft = b - 1
	e9 = Fn2812(m, B)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		h = B
		i = V
		j = c
		k = g
		l = p
		n = f
		o = 11
		goto a
	}
	an = e9
	goto bc
bd:
	m.StepsLeft = b - 1
	fc = Fn4105(m, B)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		h = B
		i = an
		j = c
		k = g
		l = p
		n = f
		o = 12
		goto a
	}
	ao = fc
	goto be
bf:
	m.StepsLeft = b - 1
	ff = Fn4079(m, c, ao)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = ao
		i = an
		j = c
		k = g
		l = p
		n = f
		o = 13
		goto a
	}
	goto bg
bi:
	aT = g + 4
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		aM = aU
		bB = aR
		g = aT
		af = aS
		goto aM
	}
	bV = aU
	bW = aT
	goto bj
K:
	fj = *(*int32)(unsafe.Add(a, _consts[29]))
	if fj == 0 {
		goto bs
	}
bt:
	goto L
bs:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = b1 + 36
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	b2 = fk - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2
	*(*int32)(unsafe.Add(a, uint32(D+12))) = b2
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fl == 0 {
		goto bu
	}
bv:
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(b1+32))) = 0
	goto bv
M:
	b3 = 1
	m.StepsLeft = b - 1
	fn = Fn4020(m, c, 16777332, b3)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == b3 {
		h = bX
		i = bY
		j = c
		k = bZ
		l = b0
		n = f
		o = 14
		goto a
	}
	goto N
O:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
}
func Fn1841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, aR, P, D, E, I, Q, F, G, R, H, cg, ch, ci, cj, ck int32
	var cl, cm, e, cn, co, aS, c, cp, aT, cq, cr, ao, cs, ct, S, cu int32
	var ap, cv, cw, cx, cy, cz, aU, cA, cB, T, aV, cC, cD, cE, cF, cG int32
	var cH, cI, aW, cJ, aq, aX, cK, U, cL, cM, cN, aY, cO, cP, cQ, cR int32
	var cS, cT, cU, aZ, cV, cW, cX, a0, a1, cY, ar, cZ, c0, a2, c1, a3 int32
	var d, c2, a4, c3, V, f, c4, a5, c5, c6, c7, c8, c9, a6, da, db int32
	var W, a7, dc, dd, de, df, dg, dh, di, a8, dj, dk, as, dl, a9, dm int32
	var dn, ba, do, dp, dq, dr, ds, dt, du, bb, dv, dw, dx, bc, dy, g int32
	var dz, dA, X, dB, bd, be, bf, bg, bh, bi, i, at, x, dC, dD, bj int32
	var bk, bl, dE, dF, j, Y, Z, dG, au, dH, dI, dJ, dK, dL, aa, dM int32
	var dN, dO, dP, ab, av, bm, bn, dQ, dR, dS, dT, dU, dV, dW, bo, dX int32
	var dY, dZ, aw, ax, d0, bp, d1, d2, bq, d3, d4, d5, d6, d7, d8, d9 int32
	var ac, ea, eb, ec, br, ed, y, ee, ef, bs, eg, eh, ei, A, bt, ad int32
	var ay, ej, bu, ek, el, B, em, en, eo, ae, C, ep, az, eq, er, es int32
	var et, eu, aA, ev, ew, ex, J, bv, bw, ey, ez, eA, eB, eC, eD, eE int32
	var bx, eF, eG, eH, aB, aC, eI, by, eJ, eK, bz, eL, eM, eN, eO, eP int32
	var eQ, eR, aD, eS, eT, eU, bA, eV, af, eW, eX, eY, aE, eZ, bB, bC int32
	var aF, e0, e1, e2, ag, e3, e4, e5, e6, bD, ah, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, e7, K, e8, e9, fa, fb, fc, L, fd, fe int32
	var ff, fg, fh, z, bP, ai, bQ, aj, fi, fj, fk, fl, fm, fn, fo, aG int32
	var fp, aH, fq, aI, bR, ak, aJ, fr, aK, aL, fs, bS, ft, N, al, am int32
	var an, fu, bT, fv, fw, aM, fx, aN, aO, aP, aQ, fy, fz, bU, fA, fB int32
	var bV, bW, bX, bY, bZ, fC, fD, fE, fF, fG, fH, O, fI, fJ, fK, fL int32
	var b0, fM, k, l, n, o, p, q, r, s, t, u, fN, fO, fP, fQ int32
	var fR, fS, v, fT, fU, fV int32
	_, _ = e4, fz
	w = 0
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	aR = l0
	P = l1
	D = w
	E = w
	I = w
	Q = w
	F = w
	G = w
	R = w
	H = w
k:
	cg = m.G1
	if cg == 2 {
		goto l
	}
	e = w
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	c = aR
o:
	cp = m.G1
	aT = 0
	if base.B2i32(cp == aT)|base.B2i32(e == aT) != 0 {
		goto p
	}
	ao = P
q:
	cs = m.G1
	if cs == 0 {
		goto r
	}
	S = ao
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ar = S
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	a3 = ar
	d = Q
w:
	c2 = m.G1
	if c2 == 0 {
		goto x
	}
	V = a3
	f = R
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	g = I
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	X = V
C:
	dB = m.G1
	if dB == 0 {
		goto D
	}
	be = F
	bf = H
E:
	bg = X
	bh = D
	bi = E
	i = be
	at = G
	x = bf
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto G
	}
	j = bg
	Y = bh
	Z = bi
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	y = Z
J:
	ee = m.G1
	if ee == 0 {
		goto K
	}
	ad = Y
	ay = at
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	B = ad
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	ae = j
	C = ay
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	af = ae
R:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aE = af
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	aF = aE
V:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	ag = aF
X:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
Z:
	e6 = m.G1
	if e6 == 0 {
		goto aa
	}
	bG = ag
	bH = i
	bI = x
ab:
	bJ = bG
	bK = B
	bL = y
	bM = bH
	bN = C
	bO = bI
ac:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	b0 = g
af:
	fM = m.G1
	if fM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 40
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = b6
	P = cf
	D = b7
	E = b8
	I = ca
	Q = b9
	F = cb
	G = cc
	R = cd
	H = ce
	goto k
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = u
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 40
	m.StepsLeft = b
	return 0
l:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	e = cm
	goto m
n:
	co = m.G0
	aS = co - 32
	m.G0 = aS
	c = aS
	goto o
p:
	m.StepsLeft = b - 1
	cq = Fn1043(m, P, 17111664)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = P
		l = D
		n = E
		o = I
		p = Q
		q = F
		r = G
		s = R
		t = H
		u = 0
		goto a
	}
	ao = cq
	goto q
r:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	S = ct
	goto s
t:
	ap = 0
	cv = m.G1
	if cv == 2 {
		goto ah
	}
	T = S
	aV = ap
ai:
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	aW = ap
ak:
	cJ = m.G1
	if cJ != 0 {
		goto al
	}
	aq = 0
	aX = base.B2i32(T == 2)
am:
	cK = m.G1
	U = 0
	cL = m.G1
	if base.B2i32(aX&base.B2i32(cK == U) == U)&(base.B2i32(cL == U)|base.B2i32(aW == U)) != 0 {
		goto an
	}
	aY = aq
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = 1
	cY = m.G1
	if cY == a1 {
		k = S
		l = D
		n = E
		o = I
		p = Q
		q = F
		r = G
		s = R
		t = H
		u = a1
		goto a
	}
	ar = a0
	goto u
ah:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	T = cA
	aV = cB
	goto ai
aq:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = T
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	a0 = 0
	goto c
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aW = cI
	goto ak
al:
	aq = aV
	aX = ap
	goto am
an:
	m.StepsLeft = b - 1
	cM = Fn1043(m, T, 17206180)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aq
	}
	aY = cM
	goto ao
ap:
	a0 = aY
	goto c
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a2 = c0 + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a2
	d = c1
	goto w
x:
	if d != 0 {
		a4 = d + 8
		c3 = *(*int32)(unsafe.Add(a, uint32(a4)))
		V = c3
		f = a4
		goto y
	}
	b0 = 2
	goto af
z:
	a5 = 0
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	W = V
	a7 = a5
as:
	dc = m.G1
	if dc == 2 {
		goto at
	}
	a8 = a5
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	as = a7
aw:
	dl = m.G1
	a9 = 0
	if base.B2i32(dl == a9)|base.B2i32(a8 == a9) != 0 {
		goto ax
	}
	ba = W
ay:
	do = m.G1
	if do == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dy = m.G1
	if dy == 1 {
		k = V
		l = D
		n = E
		o = I
		p = d
		q = F
		r = G
		s = f
		t = H
		u = 2
		goto a
	}
	g = bc
	goto A
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 8
	c9 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(a6)))
	db = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	W = da
	a7 = db
	goto as
aA:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = W
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = as
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	bc = 0
	goto d
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a8 = di
	goto au
av:
	dk = *(*int32)(unsafe.Add(a, _consts[9]))
	as = dk
	goto aw
ax:
	m.StepsLeft = b - 1
	dm = Fn169(m, as, W)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aA
	}
	ba = dm
	goto ay
az:
	bc = ba
	goto d
B:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	X = base.B2i32(dA <= 0)
	goto C
D:
	if X != 0 {
		bJ = X
		bK = D
		bL = E
		bM = F
		bN = G
		bO = H
		goto ac
	}
	bd = 0
	be = bd
	bf = bd
	goto E
G:
	dD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(i+dD)))
	bk = 8
	bl = *(*int32)(unsafe.Add(a, uint32(bj+bk)))
	dE = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	dF = *(*int32)(unsafe.Add(a, uint32(bl+bk)))
	j = bj
	Y = dE
	Z = dF
	goto H
I:
	au = 0
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	ab = Y
	av = Z
	bm = au
	bn = au
aC:
	dQ = m.G1
	if dQ == 2 {
		goto aD
	}
	bo = au
aE:
	dX = m.G1
	if dX == 0 {
		goto aF
	}
	aw = bm
	ax = bn
aG:
	d0 = m.G1
	bp = 0
	if base.B2i32(d0 == bp)|base.B2i32(bo == bp) != 0 {
		goto aH
	}
	bq = ab
aI:
	d3 = m.G1
	if d3 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ed = m.G1
	if ed == 1 {
		k = j
		l = Y
		n = Z
		o = g
		p = d
		q = i
		r = at
		s = f
		t = x
		u = 3
		goto a
	}
	y = br
	goto J
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)))
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = dM
	av = dN
	bm = dP
	bn = dO
	goto aC
aK:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aw
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	br = 0
	goto e
aD:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bo = dW
	goto aE
aF:
	dY = *(*int32)(unsafe.Add(a, _consts[41]))
	dZ = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = dZ
	ax = dY
	goto aG
aH:
	m.StepsLeft = b - 1
	d1 = Fn3998(m, aw, ab, av, ax)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aK
	}
	bq = d1
	goto aI
aJ:
	br = bq
	goto e
K:
	ef = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bs = 16
	eg = *(*int32)(unsafe.Add(a, uint32(j+bs)))
	eh = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ei = *(*int32)(unsafe.Add(a, uint32(j+24)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ei<<(uint(A)%32) | A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eh<<(uint(A)%32) | A
	bt = eg<<(uint(A)%32) | A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ef<<(uint(A)%32) | A
	ad = c + bs
	ay = bt
	goto L
M:
	bu = 4
	m.StepsLeft = b - 1
	ek = Fn171(m, bu, ad)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		k = j
		l = ad
		n = y
		o = g
		p = d
		q = i
		r = ay
		s = f
		t = x
		u = bu
		goto a
	}
	B = ek
	goto N
O:
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	eo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ae = eo
	C = en
	goto P
Q:
	az = 0
	eq = m.G1
	if eq == 2 {
		goto aL
	}
	J = ae
	bv = az
	bw = az
aM:
	ey = m.G1
	if ey == 2 {
		goto aN
	}
	bx = az
aO:
	eF = m.G1
	if eF == 0 {
		goto aP
	}
	aB = bv
	aC = bw
aQ:
	eI = m.G1
	by = 0
	if base.B2i32(eI == by)|base.B2i32(bx == by) != 0 {
		goto aR
	}
	bz = J
aS:
	eL = m.G1
	if eL == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eV = m.G1
	if eV == 1 {
		k = ae
		l = B
		n = y
		o = g
		p = d
		q = i
		r = C
		s = f
		t = x
		u = 5
		goto a
	}
	af = bA
	goto R
aL:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	ew = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	J = ev
	bv = ex
	bw = ew
	goto aM
aU:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bA = 0
	goto f
aN:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bx = eE
	goto aO
aP:
	m.StepsLeft = b - 1
	eG = Fn6046(m, J)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, _consts[46]))
	aB = eG
	aC = eH
	goto aQ
aR:
	m.StepsLeft = b - 1
	eJ = Fn4341(m, J, aB, aC)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto aU
	}
	bz = eJ
	goto aS
aT:
	bA = bz
	goto f
S:
	m.StepsLeft = b - 1
	eX = Fn4347(m, af)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = af
		l = B
		n = y
		o = g
		p = d
		q = i
		r = C
		s = f
		t = x
		u = 6
		goto a
	}
	aE = eX
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	bB = 1
	bC = C<<(uint(bB)%32) | bB
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	aF = bC
	goto V
W:
	m.StepsLeft = b - 1
	e1 = Fn171(m, 4, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = aF
		l = B
		n = y
		o = g
		p = d
		q = i
		r = C
		s = f
		t = x
		u = 7
		goto a
	}
	ag = e1
	goto X
Y:
	m.StepsLeft = b - 1
	e4 = Fn183(m, g, ag)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = ag
		l = B
		n = y
		o = g
		p = d
		q = i
		r = C
		s = f
		t = x
		u = 8
		goto a
	}
	goto Z
aa:
	bD = i + 4
	ah = x + 1
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = base.B2i32(ah < bE)
	if ah < bE {
		bg = bF
		bh = B
		bi = y
		i = bD
		at = C
		x = ah
		goto F
	}
	bG = bF
	bH = bD
	bI = ah
	goto ab
ad:
	K = 0
	e8 = m.G1
	if e8 == 2 {
		goto aV
	}
	z = g
	bP = K
	ai = K
	bQ = K
	aj = K
aW:
	fi = m.G1
	if fi == 2 {
		goto aX
	}
	aG = K
aY:
	fp = m.G1
	if fp != 0 {
		goto aZ
	}
	aH = base.B2i32(z == 0)
a0:
	fq = m.G1
	if fq == 0 {
		goto a1
	}
	ak = aH
	aJ = bQ
a2:
	fr = m.G1
	if fr == 0 {
		goto a3
	}
	N = ak
	al = ai
	am = aJ
	an = aj
a4:
	fu = m.G1
	bT = 0
	if base.B2i32(fu == bT)|base.B2i32(aG == bT) != 0 {
		goto a5
	}
	aM = al
a6:
	fx = m.G1
	if fx == 0 {
		goto a7
	}
a8:
	aN = N
	aO = aM
	aP = am
	aQ = an
g:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aG == 1) != 0 {
		goto a9
	}
b:
	fB = m.G1
	if fB == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fL = m.G1
	if fL == 1 {
		k = bJ
		l = bK
		n = bL
		o = g
		p = d
		q = bM
		r = bN
		s = f
		t = bO
		u = 9
		goto a
	}
	goto ae
aV:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 20
	fc = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	fe = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	z = fd
	bP = fe
	ai = fh
	bQ = ff
	aj = fg
	goto aW
i:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bZ
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bY
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	goto h
aX:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aG = fo
	goto aY
aZ:
	aH = bP
	goto a0
a1:
	if aH != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI&31 == 27 {
		goto b
	}
	bR = aI & 2048
	if bR != 0 {
		goto b
	}
	ak = aI & 16789504
	aJ = bR
	goto a2
a3:
	if ak != 0 {
		aN = ak
		aO = ai
		aP = aJ
		aQ = aj
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aL = z + 12
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fs <= aK {
		aN = aK
		aO = ai
		aP = aL
		aQ = aj
		goto g
	}
	bS = z + 16
	ft = *(*int32)(unsafe.Add(a, uint32(bS)))
	N = aK
	al = ft
	am = aL
	an = bS
	goto a4
a5:
	m.StepsLeft = b - 1
	fv = Fn1546(m, al, N, 4)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		bV = N
		bW = al
		bX = am
		bY = an
		bZ = 0
		goto i
	}
	aM = fv
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(an))) = aM
	goto a8
a9:
	m.StepsLeft = b - 1
	fz = Fn2812(m, z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fA = m.G1
	if fA == bU {
		bV = aN
		bW = aO
		bX = aP
		bY = aQ
		bZ = bU
		goto i
	}
	goto b
ag:
	m.G0 = c + 32
	m.StepsLeft = b
	return b0
}
func Fn1872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, a5, d int32
	var w, T, U, V, W, X, Y, a6, a7, a8, a9, ba, bb, bc, Z, bd int32
	var aa, A, B, be, ab, bf, C, D, bg, ac, ad, E, ae, F, l, G int32
	var bh, bi, bj, c, bk, af, n, bl, bm, bn, bo, bp, o, bq, br, bs int32
	var bt, bu, ag, ah, e, ai, aj, bv, bw, bx, by, bz, bA, bB, ak, bC int32
	var bD, al, bE, x, H, p, bF, bG, bH, y, bI, am, I, J, K, h int32
	var bJ, an, bK, bL, L, bM, z, ao, ap, aq, ar, as, bN, bO, at, f int32
	var bP, bQ, bR, bS, bT, bU, bV, q, bW, bX, bY, au, bZ, N, b0, b1 int32
	var b2, r, b3, av, b4, b5, b6, b7, b8, aw, b9, ax, ca, cb, cc, s int32
	var cd, ay, az, ce, aA, aB, aC, k, aD, O, aE, cf, aF, cg, ch, aG int32
	var t, ci, aH, aI, u, aJ, P, aK, aL, Q, aM, cj, aN, aO, v, aP int32
	var R, aQ, aR, S, aS, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	d = l0
	w = l1
	T = j
	U = j
	V = j
	W = j
	X = j
	Y = j
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	Z = j
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	A = T
	B = V
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	C = A
	D = Y
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	ac = B
	ad = W
	E = X
s:
	ae = C
	F = U
	l = ac
	G = ad
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto u
	}
	c = ae
v:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(Z == af) != 0 {
		goto w
	}
	N = F
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	aF = l
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aG = aF
B:
	t = aG
C:
	ci = m.G1
	if ci == 0 {
		goto D
	}
g:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 32
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	w = a5
	T = aZ
	U = a1
	V = a0
	W = a2
	X = a4
	Y = a3
	goto k
F:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = E
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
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
	Z = bc
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = base.B2i32(aa == 0)
	B = aa
	goto o
p:
	if A != 0 {
		goto g
	}
	ab = d + 4
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = base.B2i32(bf <= 0)
	D = ab
	goto q
r:
	if C != 0 {
		t = B
		goto C
	}
	ac = 8
	ad = 0
	E = d + 12
	goto s
u:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	bj = *(*int32)(unsafe.Add(a, uint32(l+bi)))
	c = bj
	goto v
w:
	n = 0
	bl = m.G1
	if bl == 2 {
		goto G
	}
	ag = n
	ah = n
	e = c
	ai = n
	aj = n
H:
	bv = m.G1
	if bv == 2 {
		goto I
	}
	ak = n
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	x = ag
	H = ai
	p = aj
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	I = x
	J = ah
	K = H
	h = p
N:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(ak == an) != 0 {
		goto O
	}
	L = I
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	at = h
R:
	f = at
a:
	bP = m.G1
	if bP == 0 {
		au = f
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bZ = m.G1
	if bZ == 1 {
		goto F
	}
	N = au
	goto x
G:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	br = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = br
	ah = bu
	e = bq
	ai = bs
	aj = bt
	goto H
S:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	au = 0
	goto h
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ak = bB
	goto J
K:
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	al = *(*int32)(unsafe.Add(a, uint32(bD+552)))
	bE = *(*int32)(unsafe.Add(a, uint32(al+444)))
	x = al
	H = base.B2i32(uint32(e) < uint32(bE))
	p = 0
	goto L
M:
	if H != 0 {
		f = p
		goto a
	}
	bG = base.I32_rem_u_s(e, int32(20))
	if bG != 0 {
		f = p
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x+448)))
	if uint32(bH) < uint32(e) {
		f = p
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+432)))
	if y != 0 {
		goto T
	}
	am = 0
U:
	I = y
	J = y + 8
	K = am
	h = 0
	goto N
T:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	am = bI
	goto U
O:
	m.StepsLeft = b - 1
	bK = Fn6027(m, e, J, K, 4, 939)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto S
	}
	L = bK
	goto P
Q:
	if L == 0 {
		f = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(L)))
	if z == 0 {
		f = h
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if ao == 0 {
		f = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if uint32(e) < uint32(ap) {
		f = h
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(ap+aq*ao) <= uint32(e) {
		f = h
		goto a
	}
	ar = 65532
	as = e & ar
	bN = base.I32_rem_u_s(as, int32(20))
	bO = base.I32_rem_u_s((as-bN)&ar, aq)
	at = base.B2i32(bO == 0)
	goto R
y:
	b1 = base.B2i32(N == 0)
	if N == 0 {
		k = b1
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(b2+552)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	av = b3 & 31
	if 30 < uint32(av) {
		goto i
	}
	if int32(1)<<(uint(av)%32)&1610612737 == 0 {
		goto i
	}
	s = 1
d:
	if s != 0 {
		k = s
		goto b
	}
	cd = base.B2i32(c == 0)
	if c == 0 {
		k = cd
		goto b
	}
	ay = c & 3
	if ay != 0 {
		k = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = base.B2i32(az&61471 != 49178)
	if az&61471 != 49178 {
		k = ce
		goto b
	}
	aA = c + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = base.B2i32(aB != w)
	if aB != w {
		k = aC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	k = aC
b:
	aD = l + 12
	O = G + 1
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	cf = base.B2i32(O < aE)
	if O < aE {
		ae = cf
		F = k
		l = aD
		G = O
		goto t
	}
	aF = aD
	goto z
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(r+80)))
	if b4 != 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r+152)))
	if b5 != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r+224)))
	if b6 != 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r+296)))
	if b7 != 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r+368)))
	if b8 == 0 {
		s = 0
		goto d
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+12))))
	if b9&1 != 0 {
		ax = c & 65535
		ca = base.I32_div_u_s(ax, int32(640))
		cb = *(*int32)(unsafe.Add(a, uint32(aw+ca<<2+456)))
		cc = base.I32_div_u_s(ax, int32(20))
		s = int32(uint32(cb^-1)>>(uint(cc)%32)) & 1
		goto d
	}
	s = 0
	goto d
A:
	ch = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aG = ch
	goto B
D:
	if t == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if aH != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
e:
	goto g
V:
	aI = *(*int32)(unsafe.Add(a, uint32(aH+552)))
	m.StepsLeft = b - 1
	u = Fn6057(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto e
	}
	aJ = aI + 4
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(P) < uint32(u) {
		goto W
	}
	aK = u
X:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P - aK
	aL = aI + 632
	Q = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(Q) < uint32(u) {
		goto Y
	}
	aM = u
Z:
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q - aM
	goto e
W:
	aK = P
	goto X
Y:
	aM = Q
	goto Z
E:
	if d == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if aN != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b
	return 0
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+552)))
	m.StepsLeft = b - 1
	v = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, d)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto f
	}
	aP = aO + 4
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(R) < uint32(v) {
		goto ab
	}
	aQ = v
ac:
	*(*int32)(unsafe.Add(a, uint32(aP))) = R - aQ
	aR = aO + 632
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(S) < uint32(v) {
		goto ad
	}
	aS = v
ae:
	*(*int32)(unsafe.Add(a, uint32(aR))) = S - aS
	goto f
ab:
	aQ = R
	goto ac
ad:
	aS = S
	goto ae
}
func Fn1886(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, cg, ch, ci, cj, ck, au, cl, cm, cn, d, ba, l, co, cp, cq int32
	var cr, cs, ct, cu, c, cv, r, cw, cx, cy, cz, t, cA, bb, cB, bc int32
	var cC, cD, I, cE, bd, be, bf, cF, bg, j, u, cG, v, J, w, n int32
	var cH, bh, av, cI, x, cJ, cK, cL, cM, cN, y, cO, cP, cQ, cR, cS int32
	var i, bi, bj, aw, ax, cT, cU, cV, cW, cX, cY, cZ, K, c0, bk, L int32
	var N, c1, bl, c2, bm, c3, c4, k, c5, O, ay, P, Q, c6, bn, bo int32
	var R, S, c7, bp, c8, c9, bq, da, br, az, db, dc, bs, dd, bt, bu int32
	var aA, aB, de, df, dg, dh, bv, o, di, aC, aD, aE, aF, aG, dj, dk int32
	var dl, dm, dn, do, z, dp, dq, dr, bw, ds, T, dt, A, bx, by, B int32
	var aH, du, dv, dw, U, dx, bz, bA, bB, bC, dy, bD, aI, aJ, dz, dA int32
	var V, dB, dC, dD, aK, W, X, dE, Y, dF, dG, dH, dI, dJ, dK, dL int32
	var bE, dM, dN, dO, dP, dQ, dR, dS, bF, dT, bG, bH, bI, bJ, dU, bK int32
	var bL, Z, aa, dV, dW, dX, bM, dY, dZ, bN, d0, d1, bO, bP, d2, d3 int32
	var d4, d5, d6, d7, d8, bQ, d9, ea, eb, ec, ed, ee, ef, eg, ab, eh int32
	var ei, ej, bR, aL, aM, ek, el, ac, em, en, eo, ad, aN, aO, ep, aP int32
	var eq, er, es, et, eu, aQ, ev, ew, ex, p, bS, bT, ey, ez, eA, eB int32
	var eC, eD, eE, ae, eF, eG, eH, af, C, eI, bU, eJ, eK, D, eL, ag int32
	var eM, eN, eO, ah, eP, eQ, bV, eR, aR, eS, eT, eU, aS, aT, aU, aV int32
	var eV, eW, eX, eY, eZ, e0, aW, e1, e2, e3, e4, e5, s, E, F, e6 int32
	var e7, e8, bW, aX, aY, e9, fa, ai, fb, fc, fd, aZ, aj, ak, fe, al int32
	var ff, fg, fh, fi, fj, fk, fl, bX, fm, fn, fo, fp, fq, fr, fs, bY int32
	var ft, bZ, b0, b1, b2, fu, b3, b4, am, an, fv, fw, fx, b5, fy, fz int32
	var b6, fA, fB, b7, b8, fC, fD, fE, fF, fG, fH, fI, b9, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, ao, fR, fS, fT, a0, ca, cb, fU, a1, fV, fW int32
	var fX, fY, fZ, a2, f0, f1, f2, q, cc, cd, f3, f4, f5, f6, f7, f8 int32
	var f9, ap, ga, gb, gc, aq, G, gd, ce, ge, gf, H, gg, ar, gh, gi int32
	var gj, as, gk, gl, cf, gm, a3, gn, gp, gq, a4, a5, a6, a7, gr, gs int32
	var gt, gu, gv, gw, a8, gx, gy, gz, gA, gB, e, f, g, h, gC, gD int32
	var gE, gF, gG, gH, a9, gI, gJ, gK int32
	_, _, _, _ = d2, eQ, fC, gl
	at = 0
	cg = m.G1
	if cg == 2 {
		goto m
	}
	d = l0
	ba = at
	l = at
n:
	co = m.G1
	if co == 2 {
		goto o
	}
	c = at
p:
	cv = m.G1
	if cv != 0 {
		goto q
	}
	r = base.B2i32(d == 0)
r:
	cw = m.G1
	if cw == 0 {
		goto s
	}
	t = r
t:
	cA = m.G1
	if t != 0 {
		goto u
	}
	bb = 1
v:
	if bb != 0 {
		goto w
	}
	bf = t
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	j = d
	u = bf
z:
	cG = m.G1
	if cG == 0 {
		goto A
	}
	w = u
	n = l
B:
	cH = m.G1
	if cH == 0 {
		goto C
	}
	av = w
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(c == 1) != 0 {
		goto E
	}
F:
	T = av
i:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	B = j
	aH = T
H:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 2) != 0 {
		goto I
	}
	U = aH
J:
	dx = m.G1
	bz = 0
	if base.B2i32(dx == bz)&base.B2i32(U < bz) != 0 {
		a0 = B
		ca = U
		cb = n
		goto K
	}
	bA = B
	bB = U
	bC = n
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	bD = bA
	aI = bB
	aJ = bC
N:
	dz = m.G1
	if dz == 0 {
		goto O
	}
	V = bD
P:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(c == 3) != 0 {
		goto Q
	}
R:
	dD = m.G1
	if dD == 0 {
		goto S
	}
	aK = V
	W = aI
	X = aJ
T:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	ab = aK
X:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 5) != 0 {
		goto Y
	}
Z:
	ej = m.G1
	if ej == 0 {
		goto aa
	}
	bR = ab
	aL = W
	aM = X
ab:
	ek = m.G1
	if ek == 0 {
		goto ac
	}
	ac = bR
ad:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
af:
	eo = m.G1
	if eo == 0 {
		goto ag
	}
	ad = ac
	aN = aL
	aO = aM
ah:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(c == 7) != 0 {
		goto ai
	}
aj:
	e5 = m.G1
	if e5 == 0 {
		goto ak
	}
	s = ad
	E = aN
	F = aO
c:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
am:
	e8 = m.G1
	if e8 == 0 {
		goto an
	}
	bW = s
	aX = E
	aY = F
ao:
	e9 = m.G1
	if e9 == 0 {
		goto ap
	}
	ai = bW
aq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
as:
	fd = m.G1
	if fd == 0 {
		goto at
	}
	aZ = ai
	aj = aX
	ak = aY
au:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
aw:
	fP = m.G1
	if fP == 0 {
		goto ax
	}
	ao = aZ
ay:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
aA:
	fT = m.G1
	if fT == 0 {
		goto aB
	}
	a0 = ao
	ca = aj
	cb = ak
K:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(c == 12) != 0 {
		goto aC
	}
aD:
	gB = m.G1
	if gB == 0 {
		goto aE
	}
	m.StepsLeft = b
	return
m:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(au)))
	cm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = cl
	ba = cn
	l = cm
	goto n
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = h
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = e
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = g
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 12
	m.StepsLeft = b
	return
o:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	c = cu
	goto p
q:
	r = ba
	goto r
s:
	if r != 0 {
		bD = d
		aI = r
		aJ = l
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cx < 0 {
		aK = d
		W = r
		X = l
		goto T
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if cy&1 == 0 {
		bR = d
		aL = r
		aM = l
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+40)))
	t = base.B2i32(cz == 0)
	goto t
u:
	bb = cA
	goto v
w:
	cB = m.G1
	bc = 0
	if base.B2i32(cB == bc)|base.B2i32(c == bc) != 0 {
		goto aF
	}
	I = t
aG:
	cE = m.G1
	if cE == 0 {
		goto aH
	}
	be = I
aI:
	bf = be
	goto x
aF:
	m.StepsLeft = b - 1
	cC = Fn1887(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		e = d
		f = t
		g = l
		h = 0
		goto a
	}
	I = cC
	goto aG
aH:
	bd = base.B2i32(I < 0)
	if I < 0 {
		ad = d
		aN = bd
		aO = l
		goto ah
	}
	be = bd
	goto aI
y:
	bg = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	j = bg
	u = base.B2i32(bg == 0)
	goto z
A:
	if u != 0 {
		bA = j
		bB = u
		bC = l
		goto L
	}
	if j&3 != 0 {
		s = j
		E = u
		F = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	J = v & 31
	if J == 27 {
		s = j
		E = v
		F = J
		goto c
	}
	if v&2048 != 0 {
		s = j
		E = v
		F = J
		goto c
	}
	w = v
	n = base.B2i32(J != 5)
	goto B
C:
	if n != 0 {
		T = w
		goto i
	}
	bh = base.B2i32(w&49152 == 0)
	if w&49152 == 0 {
		T = bh
		goto i
	}
	av = bh
	goto D
E:
	x = 0
	cJ = m.G1
	if cJ == 2 {
		goto aJ
	}
	i = j
	bi = x
	bj = x
	aw = x
	ax = x
aK:
	cT = m.G1
	if cT == 2 {
		goto aL
	}
	K = x
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	L = bi
	N = bj
aO:
	c1 = m.G1
	if N != 0 {
		goto aP
	}
	bl = 1
aQ:
	if bl == 0 {
		o = L
		goto b
	}
	c2 = m.G1
	bm = 0
	if base.B2i32(c2 == bm)|base.B2i32(K == bm) != 0 {
		goto aR
	}
aS:
	c4 = m.G1
	if c4 == 0 {
		goto aT
	}
	O = L
	ay = N
	P = aw
	Q = ax
aU:
	c6 = m.G1
	if c6 == 0 {
		goto aV
	}
	R = O
	S = ay
aW:
	c7 = m.G1
	if S != 0 {
		goto aX
	}
	bp = 1
aY:
	if bp != 0 {
		goto aZ
	}
	az = R
a0:
	db = m.G1
	if db == 0 {
		goto a1
	}
	bt = az
	bu = S
a2:
	aA = bt
	aB = bu
a3:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(K == 2) != 0 {
		goto a4
	}
a5:
	dg = m.G1
	if dg == 0 {
		goto a6
	}
	bv = aA
a7:
	o = bv
b:
	di = m.G1
	if di == 0 {
		goto a8
	}
j:
	bw = 1
	ds = m.G1
	if ds == bw {
		e = j
		f = av
		g = n
		h = bw
		goto a
	}
	goto F
aJ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = cO
	bi = cS
	bj = cP
	aw = cR
	ax = cQ
	goto aK
d:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aE
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	goto j
aL:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	K = cZ
	goto aM
aN:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	L = bk
	N = base.B2i32(bk&1074321408 == 0)
	goto aO
aP:
	bl = c1
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3983(m, i)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aC = L
		aD = N
		aE = aw
		aF = ax
		aG = 0
		goto d
	}
	goto aS
aT:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k&8192 == 0 {
		o = k
		goto b
	}
	if k&1073745920 == 0 {
		o = k
		goto b
	}
	if i == 0 {
		o = k
		goto b
	}
	if i&3 != 0 {
		o = k
		goto b
	}
	if k&31 == 27 {
		o = k
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	O = k
	ay = 1
	P = base.B2i32(uint32(k&532676608) < 12582912)
	Q = c5
	goto aU
aV:
	if P != 0 {
		aA = O
		aB = ay
		goto a3
	}
	bn = 127
	bo = int32(uint32(O)>>22) & bn
	R = bo
	S = base.B2i32(bo != bn)
	goto aW
aX:
	bp = c7
	goto aY
aZ:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(K == 1) != 0 {
		goto a9
	}
	br = R
ba:
	az = br
	goto a0
a9:
	m.StepsLeft = b - 1
	c9 = Fn604(m, i)
	a = m.M
	b = m.StepsLeft
	bq = 1
	da = m.G1
	if da == bq {
		aC = R
		aD = S
		aE = P
		aF = Q
		aG = bq
		goto d
	}
	br = c9
	goto ba
a1:
	m.StepsLeft = b - 1
	dc = Fn611(m, az)
	a = m.M
	b = m.StepsLeft
	bs = dc + 12
	dd = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = bs
	bu = dd
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn3975(m, i, Q, 0, aB)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aC = aA
		aD = aB
		aE = P
		aF = Q
		aG = 2
		goto d
	}
	goto a5
a6:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = dh
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(i))) = o & -3145729
	goto j
G:
	A = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if A == 0 {
		bW = A
		aX = T
		aY = n
		goto ao
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A+8)))
	by = base.B2i32(bx < 0)
	if bx < 0 {
		aZ = A
		aj = by
		ak = n
		goto au
	}
	B = A
	aH = by
	goto H
I:
	m.StepsLeft = b - 1
	dv = Fn1887(m, B)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = B
		f = aH
		g = n
		h = 2
		goto a
	}
	U = dv
	goto J
M:
	m.StepsLeft = b
	return
O:
	dA = *(*int32)(unsafe.Add(a, _consts[47]))
	V = dA
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1016(m, V, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		e = V
		f = aI
		g = aJ
		h = 3
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Y = 0
	dF = m.G1
	if dF == 2 {
		goto bb
	}
	bE = Y
bc:
	dM = m.G1
	if dM == 2 {
		goto bd
	}
	bF = Y
be:
	dT = m.G1
	if dT == 0 {
		goto bf
	}
	bL = Y
	Z = bE
	aa = Y
bg:
	dV = m.G1
	if dV == 0 {
		goto bh
	}
bi:
	d1 = m.G1
	bO = 0
	if base.B2i32(d1 == bO)|base.B2i32(bF == bO) != 0 {
		goto bj
	}
e:
	ee = m.G1
	if ee == 1 {
		e = aK
		f = W
		g = X
		h = 4
		goto a
	}
	goto V
bb:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bE = dL
	goto bc
bk:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bQ
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = Z
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bQ
	goto e
bd:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bF = dS
	goto be
bf:
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+72)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ&8192 != 0 {
		goto bl
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	bK = dU
bm:
	bL = bK
	Z = bH
	aa = bG
	goto bg
bl:
	bK = int32(uint32(bJ)>>15) & 127
	goto bm
bh:
	if bL == 0 {
		goto bn
	}
	bM = Z + 52
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dZ = dY & 191
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dZ)
	bN = aa + 16
	d0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = d0 | 2
bo:
	goto bi
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	dX = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	if dW&(dX^-1) != 0 {
		goto bo
	}
	goto e
bj:
	bP = 1
	m.StepsLeft = b - 1
	d2 = Fn4380(m, Z, bP)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bP {
		goto bk
	}
	goto e
W:
	eg = *(*int32)(unsafe.Add(a, _consts[47]))
	ab = eg
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1016(m, ab, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = ab
		f = W
		g = X
		h = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	el = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = el
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, ac, 16832737, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		e = ac
		f = aL
		g = aM
		h = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aP = 0
	eq = m.G1
	if eq == 2 {
		goto bp
	}
	p = ad
	bS = aP
	bT = aP
bq:
	ey = m.G1
	if ey == 2 {
		goto br
	}
	ae = aP
bs:
	eF = m.G1
	if eF == 0 {
		goto bt
	}
	af = bS
	C = bT
bu:
	eI = m.G1
	bU = 0
	if base.B2i32(eI == bU)|base.B2i32(ae == bU) != 0 {
		goto bv
	}
	D = af
bw:
	eL = m.G1
	if eL != 0 {
		goto bx
	}
	ag = base.B2i32(C != 64)
by:
	eM = m.G1
	if eM == 0 {
		goto bz
	}
	ah = p
bA:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ae == 1) != 0 {
		goto bB
	}
bC:
	aR = ah
k:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(ae == 2) != 0 {
		goto bD
	}
bE:
	eU = m.G1
	if eU == 0 {
		goto bF
	}
bG:
	e4 = m.G1
	if e4 == 1 {
		e = ad
		f = aN
		g = aO
		h = 7
		goto a
	}
	goto aj
bp:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ew = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	p = ev
	bS = ex
	bT = ew
	goto bq
f:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = aV
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto bG
br:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ae = eE
	goto bs
bt:
	eG = *(*int32)(unsafe.Add(a, _consts[39]))
	eH = *(*int32)(unsafe.Add(a, uint32(p+24)))
	af = eH
	C = eG
	goto bu
bv:
	m.StepsLeft = b - 1
	eJ = Fn1115(m, 16836040, C, af)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aS = p
		aT = af
		aU = C
		aV = 0
		goto f
	}
	D = eJ
	goto bw
bx:
	ag = C
	goto by
bz:
	if ag != 0 {
		aR = p
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if eN&131072 == 0 {
		aR = p
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, _consts[48]))
	ah = eO
	goto bA
bB:
	m.StepsLeft = b - 1
	eQ = Fn4816(m, D, ah, 27)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eR = m.G1
	if eR == bV {
		aS = ah
		aT = D
		aU = ag
		aV = bV
		goto f
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1138(m, D)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aS = aR
		aT = D
		aU = ag
		aV = 2
		goto f
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn1119(m, s)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		e = s
		f = E
		g = F
		h = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fa = *(*int32)(unsafe.Add(a, _consts[47]))
	ai = fa
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		e = ai
		f = aX
		g = aY
		h = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	al = 0
	ff = m.G1
	if ff == 2 {
		goto bH
	}
	bX = al
bI:
	fm = m.G1
	if fm == 2 {
		goto bJ
	}
	bY = al
bK:
	ft = m.G1
	if ft == 0 {
		goto bL
	}
	b4 = al
	am = bX
	an = al
bM:
	fv = m.G1
	if fv == 0 {
		goto bN
	}
bO:
	fB = m.G1
	b7 = 0
	if base.B2i32(fB == b7)|base.B2i32(bY == b7) != 0 {
		goto bP
	}
g:
	fO = m.G1
	if fO == 1 {
		e = aZ
		f = aj
		g = ak
		h = 10
		goto a
	}
	goto aw
bH:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bX = fl
	goto bI
bQ:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + b9
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = am
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + b9
	goto g
bJ:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bY = fs
	goto bK
bL:
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+72)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2&8192 != 0 {
		goto bR
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	b3 = fu
bS:
	b4 = b3
	am = b0
	an = bZ
	goto bM
bR:
	b3 = int32(uint32(b2)>>15) & 127
	goto bS
bN:
	if b4 == 0 {
		goto bT
	}
	b5 = am + 52
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	fz = fy & 191
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(fz)
	b6 = an + 16
	fA = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = fA | 2
bU:
	goto bO
bT:
	fw = *(*int32)(unsafe.Add(a, uint32(an+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(an+20)))
	if fw&(fx^-1) != 0 {
		goto bU
	}
	goto g
bP:
	b8 = 1
	m.StepsLeft = b - 1
	fC = Fn4380(m, am, b8)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == b8 {
		goto bQ
	}
	goto g
ax:
	fQ = *(*int32)(unsafe.Add(a, _consts[47]))
	ao = fQ
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1016(m, ao, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		e = ao
		f = aj
		g = ak
		h = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a1 = 0
	fV = m.G1
	if fV == 2 {
		goto bV
	}
	q = a0
	cc = a1
	cd = a1
bW:
	f3 = m.G1
	if f3 == 2 {
		goto bX
	}
	ap = a1
bY:
	ga = m.G1
	if ga == 0 {
		goto bZ
	}
	aq = cc
	G = cd
b0:
	gd = m.G1
	ce = 0
	if base.B2i32(gd == ce)|base.B2i32(ap == ce) != 0 {
		goto b1
	}
	H = aq
b2:
	gg = m.G1
	if gg != 0 {
		goto b3
	}
	ar = base.B2i32(G != 64)
b4:
	gh = m.G1
	if gh == 0 {
		goto b5
	}
	as = q
b6:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(ap == 1) != 0 {
		goto b7
	}
b8:
	a3 = as
l:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(ap == 2) != 0 {
		goto b9
	}
ca:
	gq = m.G1
	if gq == 0 {
		goto cb
	}
cc:
	gA = m.G1
	if gA == 1 {
		e = a0
		f = ca
		g = cb
		h = 12
		goto a
	}
	goto aD
bV:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	q = f0
	cc = f2
	cd = f1
	goto bW
h:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = a7
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a5
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	goto cc
bX:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ap = f9
	goto bY
bZ:
	gb = *(*int32)(unsafe.Add(a, _consts[39]))
	gc = *(*int32)(unsafe.Add(a, uint32(q+24)))
	aq = gc
	G = gb
	goto b0
b1:
	m.StepsLeft = b - 1
	ge = Fn1115(m, 16836040, G, aq)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		a4 = q
		a5 = aq
		a6 = G
		a7 = 0
		goto h
	}
	H = ge
	goto b2
b3:
	ar = G
	goto b4
b5:
	if ar != 0 {
		a3 = q
		goto l
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if gi&131072 == 0 {
		a3 = q
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, _consts[48]))
	as = gj
	goto b6
b7:
	m.StepsLeft = b - 1
	gl = Fn4816(m, H, as, 27)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gm = m.G1
	if gm == cf {
		a4 = as
		a5 = H
		a6 = ar
		a7 = cf
		goto h
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1138(m, H)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		a4 = a3
		a5 = H
		a6 = ar
		a7 = 2
		goto h
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1917(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, E, bN, bO, bP, bQ, e, c, aK, aL, bR int32
	var bS, bT, bU, bV, bW, bX, d, bY, bZ, ai, n, v, b0, w, aM, aN int32
	var x, b1, aO, aj, b2, aP, y, b3, b4, b5, b6, b7, z, b8, b9, ca int32
	var cb, cc, f, aQ, aR, ak, al, cd, ce, cf, cg, ch, ci, cj, F, ck int32
	var aS, G, H, cl, aT, cm, aU, cn, co, l, cp, I, am, J, K, cq int32
	var aV, aW, L, N, cr, aX, cs, ct, aY, cu, aZ, an, cv, cw, a0, cx int32
	var a1, a2, ao, ap, cy, cz, cA, cB, a3, o, cC, aq, ar, as, at, au int32
	var cD, cE, cF, cG, cH, cI, A, cJ, cK, cL, cM, O, cN, B, a4, a5 int32
	var g, P, cO, a6, cP, cQ, cR, C, cS, cT, a7, Q, p, cU, cV, cW int32
	var s, cX, cY, a8, cZ, c0, c1, a9, av, c2, R, c3, aw, c4, c5, c6 int32
	var c7, c8, S, c9, da, db, dc, T, ax, ba, bb, dd, de, df, dg, dh int32
	var di, dj, bc, dk, dl, dm, ay, az, dn, bd, do, dp, be, dq, dr, ds int32
	var dt, du, dv, dw, U, dx, dy, dz, bf, dA, V, dB, aA, W, dC, X int32
	var dD, aB, dE, dF, dG, dH, dI, bg, dJ, dK, Y, bh, dL, dM, dN, dO int32
	var dP, dQ, dR, bi, dS, bj, q, bk, dT, dU, dV, bl, dW, dX, aC, dY int32
	var bm, dZ, d0, d1, d2, d3, d4, d5, bn, d6, d7, d8, bo, d9, bp, ea int32
	var eb, bq, Z, aD, ec, ed, aE, aF, ee, r, t, u, ef, eg, eh, br int32
	var aG, aH, ei, ej, aa, ek, el, em, aI, ab, ac, en, ad, eo, ep, eq int32
	var er, es, et, eu, bs, ev, ew, ex, ey, ez, eA, eB, bt, eC, bu, bv int32
	var bw, bx, eD, by, bz, ae, af, eE, eF, eG, bA, eH, eI, bB, eJ, eK int32
	var bC, bD, eL, eM, eN, eO, eP, eQ, eR, bE, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, ag, e0, e1, e2, bF, bG, bH, e3, e4, aJ, e5, e6, e7, h int32
	var i, j, k, e8, e9, fa, fb, fc, fd, ah, fe, ff, fg int32
	_ = eL
	D = 0
	bI = m.G1
	if bI == 2 {
		goto n
	}
	e = l0
	c = l1
	aK = D
	aL = D
o:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	d = D
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	n = aK
	v = aL
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	aN = D
	x = v
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	aj = x
w:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(d == aP) != 0 {
		goto x
	}
y:
	O = aj
f:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	g = e
	P = O
A:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	C = P
E:
	cS = m.G1
	if cS == 0 {
		goto F
	}
	p = C
G:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	s = c
I:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto J
	}
	a8 = base.B2i32(s&1 == 0)
K:
	if cX|a8 != 0 {
		goto L
	}
	av = s >> 1
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	R = av
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	V = R
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	aA = V
	W = p
g:
	dC = m.G1
	if dC != 0 {
		goto S
	}
	X = n + 12
T:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	bp = X
V:
	ea = m.G1
	if ea == 0 {
		goto W
	}
	bq = bp
X:
	Z = bq
	aD = W
Y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
aa:
	aE = Z
	aF = aD
h:
	ee = m.G1
	if ee == 0 {
		goto ab
	}
	r = g
	t = aE
	u = aF
c:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
ad:
	eh = m.G1
	if eh == 0 {
		goto ae
	}
	br = r
	aG = t
	aH = u
af:
	ei = m.G1
	if ei == 0 {
		goto ag
	}
	aa = br
ah:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
aj:
	em = m.G1
	if em == 0 {
		goto ak
	}
	aI = aa
	ab = aG
	ac = aH
al:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	ag = aI
ap:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
ar:
	e2 = m.G1
	if e2 == 0 {
		goto as
	}
	bF = ag
	bG = ab
	bH = ac
at:
	e3 = m.G1
	if e3 == 0 {
		goto au
	}
	aJ = bF
av:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 11) != 0 {
		goto aw
	}
ax:
	e7 = m.G1
	if e7 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = bN
	c = bO
	aK = bQ
	aL = bP
	goto o
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = k
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = n
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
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
	d = bX
	goto q
r:
	bZ = m.G0
	ai = bZ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	n = ai
	v = base.B2i32(e == 0)
	goto s
t:
	if v != 0 {
		r = e
		t = c
		u = v
		goto c
	}
	if e&3 != 0 {
		r = e
		t = c
		u = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = w & 31
	if aM == 27 {
		r = e
		t = c
		u = w
		goto c
	}
	if w&2048 != 0 {
		r = e
		t = c
		u = w
		goto c
	}
	aN = base.B2i32(aM != 5)
	x = w
	goto u
v:
	if aN != 0 {
		O = x
		goto f
	}
	aO = base.B2i32(x&49152 == 0)
	if x&49152 == 0 {
		O = aO
		goto f
	}
	aj = aO
	goto w
x:
	y = 0
	b3 = m.G1
	if b3 == 2 {
		goto az
	}
	f = e
	aQ = y
	aR = y
	ak = y
	al = y
aA:
	cd = m.G1
	if cd == 2 {
		goto aB
	}
	F = y
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	G = aQ
	H = aR
aE:
	cl = m.G1
	if H != 0 {
		goto aF
	}
	aT = 1
aG:
	if aT == 0 {
		o = G
		goto b
	}
	cm = m.G1
	aU = 0
	if base.B2i32(cm == aU)|base.B2i32(F == aU) != 0 {
		goto aH
	}
aI:
	co = m.G1
	if co == 0 {
		goto aJ
	}
	I = G
	am = H
	J = ak
	K = al
aK:
	cq = m.G1
	if cq == 0 {
		goto aL
	}
	L = I
	N = am
aM:
	cr = m.G1
	if N != 0 {
		goto aN
	}
	aX = 1
aO:
	if aX != 0 {
		goto aP
	}
	an = L
aQ:
	cv = m.G1
	if cv == 0 {
		goto aR
	}
	a1 = an
	a2 = N
aS:
	ao = a1
	ap = a2
aT:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(F == 2) != 0 {
		goto aU
	}
aV:
	cA = m.G1
	if cA == 0 {
		goto aW
	}
	a3 = ao
aX:
	o = a3
b:
	cC = m.G1
	if cC == 0 {
		goto aY
	}
i:
	cM = m.G1
	if cM == 1 {
		h = e
		i = c
		j = aj
		k = 0
		goto a
	}
	goto y
az:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = b8
	aQ = cc
	aR = b9
	ak = cb
	al = ca
	goto aA
d:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = au
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = as
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	goto i
aB:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	F = cj
	goto aC
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	G = aS
	H = base.B2i32(aS&1074321408 == 0)
	goto aE
aF:
	aT = cl
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3983(m, f)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aq = G
		ar = H
		as = ak
		at = al
		au = 0
		goto d
	}
	goto aI
aJ:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&8192 == 0 {
		o = l
		goto b
	}
	if l&1073745920 == 0 {
		o = l
		goto b
	}
	if f == 0 {
		o = l
		goto b
	}
	if f&3 != 0 {
		o = l
		goto b
	}
	if l&31 == 27 {
		o = l
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	I = l
	am = 1
	J = base.B2i32(uint32(l&532676608) < 12582912)
	K = cp
	goto aK
aL:
	if J != 0 {
		ao = I
		ap = am
		goto aT
	}
	aV = 127
	aW = int32(uint32(I)>>22) & aV
	L = aW
	N = base.B2i32(aW != aV)
	goto aM
aN:
	aX = cr
	goto aO
aP:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(F == 1) != 0 {
		goto aZ
	}
	aZ = L
a0:
	an = aZ
	goto aQ
aZ:
	m.StepsLeft = b - 1
	ct = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cu = m.G1
	if cu == aY {
		aq = L
		ar = N
		as = J
		at = K
		au = aY
		goto d
	}
	aZ = ct
	goto a0
aR:
	m.StepsLeft = b - 1
	cw = Fn611(m, an)
	a = m.M
	b = m.StepsLeft
	a0 = cw + 12
	cx = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	a2 = cx
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn3975(m, f, K, 0, ap)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aq = ao
		ar = ap
		as = J
		at = K
		au = 2
		goto d
	}
	goto aV
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = cB
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f))) = o & -3145729
	goto i
z:
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if B == 0 {
		br = B
		aG = c
		aH = O
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a5 = base.B2i32(a4 < 0)
	if a4 < 0 {
		aI = B
		ab = c
		ac = a5
		goto al
	}
	g = B
	P = a5
	goto A
B:
	m.StepsLeft = b - 1
	Fn1886(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cP = m.G1
	if cP == a6 {
		h = g
		i = c
		j = P
		k = a6
		goto a
	}
	goto C
D:
	cR = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if cR != 0 {
		bF = g
		bG = c
		bH = P
		goto at
	}
	C = base.B2i32(c == 0)
	goto E
F:
	if C != 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = cT & 31
a1:
	Q = a7 - 10
	switch Q {
	case 0, 11:
	default:
		aA = c
		W = Q
		goto g
	case 7:
		aE = c
		aF = Q
		goto h
	}
	p = Q
	goto G
j:
	switch base.I32_rotl(c, int32(31)) {
	case 0, 3, 5:
		aA = c
		W = C
		goto g
	case 1:
		aE = c
		aF = C
		goto h
	default:
	}
	a7 = c&1 | 20
	goto a1
H:
	m.StepsLeft = b - 1
	cV = Fn2672(m, c, 513)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = g
		i = c
		j = p
		k = 2
		goto a
	}
	s = cV
	goto I
J:
	a8 = p
	goto K
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 3) != 0 {
		goto a2
	}
	a9 = s
a3:
	av = a9
	goto M
a2:
	m.StepsLeft = b - 1
	c0 = Fn2657(m, s)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = g
		i = s
		j = p
		k = 3
		goto a
	}
	a9 = c0
	goto a3
N:
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(av)
	R = n + 11
	goto O
P:
	aw = 0
	c4 = m.G1
	if c4 == 2 {
		goto a4
	}
	T = R
	ax = 1
	ba = aw
	bb = aw
a5:
	dd = m.G1
	if dd == 2 {
		goto a6
	}
	bc = aw
a7:
	dk = m.G1
	if dk == 0 {
		goto a8
	}
	ay = ba
	az = bb
a9:
	dn = m.G1
	bd = 0
	if base.B2i32(dn == bd)|base.B2i32(bc == bd) != 0 {
		goto ba
	}
	be = T
bb:
	dq = m.G1
	if dq == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = m.G1
	if dA == 1 {
		h = g
		i = R
		j = p
		k = 4
		goto a
	}
	V = bf
	goto Q
a4:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	da = *(*int32)(unsafe.Add(a, uint32(S)+4))
	db = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = c9
	ax = da
	ba = dc
	bb = db
	goto a5
bd:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ay
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bf = 0
	goto k
a6:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bc = dj
	goto a7
a8:
	dl = *(*int32)(unsafe.Add(a, _consts[41]))
	dm = *(*int32)(unsafe.Add(a, _consts[40]))
	ay = dm
	az = dl
	goto a9
ba:
	m.StepsLeft = b - 1
	do = Fn3998(m, ay, T, ax, az)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto bd
	}
	be = do
	goto bb
bc:
	bf = be
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	Z = V
	aD = p
	goto Y
S:
	X = aA
	goto T
U:
	aB = 0
	dE = m.G1
	if dE == 2 {
		goto be
	}
	Y = X
	bh = aB
bf:
	dL = m.G1
	if dL == 2 {
		goto bg
	}
	bi = aB
bh:
	dS = m.G1
	if dS == 0 {
		goto bi
	}
	q = bh
	bk = aB
bj:
	dT = m.G1
	if dT == 0 {
		goto bk
	}
bl:
	dV = m.G1
	bl = 0
	if base.B2i32(dV == bl)|base.B2i32(bi == bl) != 0 {
		goto bm
	}
	aC = q
bn:
	dY = m.G1
	if dY == 0 {
		goto bo
	}
bp:
	bm = aC
bq:
	dZ = m.G1
	if dZ == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d9 = m.G1
	if d9 == 1 {
		h = g
		i = X
		j = W
		k = 5
		goto a
	}
	bp = bo
	goto V
be:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	dK = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Y = dJ
	bh = dK
	goto bf
bs:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = q
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	bo = 0
	goto l
bg:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bi = dR
	goto bh
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = bj
	bk = base.B2i32(bj == 0)
	goto bj
bk:
	if bk != 0 {
		goto m
	}
	if q&3 != 0 {
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)))
	if dU&31 == 5 {
		bm = q
		goto bq
	}
m:
	goto bl
bm:
	m.StepsLeft = b - 1
	dW = Fn2845(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto bs
	}
	aC = dW
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	goto bp
br:
	bo = bm
	goto l
W:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = eb
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1918(m, Z, g)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = g
		i = Z
		j = aD
		k = 6
		goto a
	}
	goto aa
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
ac:
	m.StepsLeft = b - 1
	Fn1119(m, r)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		h = r
		i = t
		j = u
		k = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ej = *(*int32)(unsafe.Add(a, _consts[47]))
	aa = ej
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		h = aa
		i = aG
		j = aH
		k = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ad = 0
	eo = m.G1
	if eo == 2 {
		goto bt
	}
	bs = ad
bu:
	ev = m.G1
	if ev == 2 {
		goto bv
	}
	bt = ad
bw:
	eC = m.G1
	if eC == 0 {
		goto bx
	}
	bz = ad
	ae = bs
	af = ad
by:
	eE = m.G1
	if eE == 0 {
		goto bz
	}
bA:
	eK = m.G1
	bC = 0
	if base.B2i32(eK == bC)|base.B2i32(bt == bC) != 0 {
		goto bB
	}
e:
	eX = m.G1
	if eX == 1 {
		h = aI
		i = ab
		j = ac
		k = 9
		goto a
	}
	goto an
bt:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bs = eu
	goto bu
bC:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + bE
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ae
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bE
	goto e
bv:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bt = eB
	goto bw
bx:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+72)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx&8192 != 0 {
		goto bD
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	by = eD
bE:
	bz = by
	ae = bv
	af = bu
	goto by
bD:
	by = int32(uint32(bx)>>15) & 127
	goto bE
bz:
	if bz == 0 {
		goto bF
	}
	bA = ae + 52
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	eI = eH & 191
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(eI)
	bB = af + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = eJ | 2
bG:
	goto bA
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(af+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(af+20)))
	if eF&(eG^-1) != 0 {
		goto bG
	}
	goto e
bB:
	bD = 1
	m.StepsLeft = b - 1
	eL = Fn4380(m, ae, bD)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bD {
		goto bC
	}
	goto e
ao:
	eZ = *(*int32)(unsafe.Add(a, _consts[47]))
	ag = eZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, ag, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = ag
		i = ab
		j = ac
		k = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	e4 = *(*int32)(unsafe.Add(a, _consts[47]))
	aJ = e4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, aJ, 16873023, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = aJ
		i = bG
		j = bH
		k = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var r, ar, G, a1, as, a2, at, au, av, b8, b9, ca, cb, cc, cd, ce int32
	var l, cf, cg, a3, R, c, ch, ci, a4, h, d, a5, a6, s, H, t int32
	var cj, a7, n, S, ck, a8, a9, ba, aw, I, cl, bb, bc, cm, cn, co int32
	var cp, cq, T, cr, cs, ct, cu, U, ax, ay, bd, cv, cw, cx, cy, cz int32
	var cA, cB, be, cC, cD, az, cE, bf, aA, cF, cG, bg, cH, cI, cJ, cK int32
	var cL, cM, cN, V, cO, cP, cQ, bh, cR, W, cS, cT, X, cU, aB, cV int32
	var cW, cX, cY, cZ, aC, c0, c1, c2, f, bi, aD, c3, c4, c5, c6, c7 int32
	var c8, c9, aE, da, db, bj, bk, dc, aF, aG, dd, bl, aH, de, df, o int32
	var dg, aI, dh, di, dj, dk, bm, dl, bn, bo, dm, bp, bq, br, dn, do int32
	var dp, dq, dr, ds, aJ, dt, du, dv, aK, bs, dw, bt, i, bu, dx, bv int32
	var dy, Y, Z, dz, dA, bw, dB, bx, dC, by, bz, bA, aa, p, j, J int32
	var dD, bB, dE, dF, dG, bC, ab, dH, aL, bD, dI, dJ, aM, q, ac, dK int32
	var aN, ad, ae, dL, aO, dM, u, v, w, K, dN, dO, dP, af, dQ, dR int32
	var bE, ag, L, N, ah, dS, bF, dT, ai, aj, ak, al, am, dU, dV, bG int32
	var an, O, P, Q, x, dW, ao, dX, dY, dZ, bH, aP, aQ, aR, aS, aT int32
	var d0, bI, aU, bJ, bK, d1, bL, bM, bN, bO, bP, bQ, bR, d2, d3, d4 int32
	var aV, aW, d5, d6, d7, d8, d9, ea, ap, eb, ec, ed, ee, aX, aY, aZ int32
	var a0, ef, eg, eh, ei, ej, ek, el, em, bS, bT, en, eo, ep, eq, er int32
	var es, et, eu, ev, aq, ew, ex, ey, ez, eA, y, z, A, B, C, D int32
	var E, F, eB, eC, eD, eE, eF, eG, g, eH, eI, eJ int32
	_ = en
	k = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	r = l0
	ar = l1
	G = l2
	a1 = k
	as = k
	a2 = k
	at = k
	au = k
	av = k
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	l = k
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	R = a1
	c = a2
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a4 = R
t:
	h = r
	d = ar
	a5 = a4
	a6 = as
	s = at
	H = au
	t = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto v
	}
	n = a5
	S = a6
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	I = S
y:
	cl = m.G1
	bb = 0
	if base.B2i32(cl == bb)|base.B2i32(l == bb) != 0 {
		goto z
	}
	W = n
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	X = W
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	bt = X
E:
	i = bt
	bu = I
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	Y = bu
	Z = H
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aa = Y
	p = s
	j = Z
	J = t
J:
	dD = m.G1
	if J != 0 {
		goto K
	}
	bB = 1
L:
	if bB != 0 {
		goto M
	}
	ab = aa
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	q = i
	ac = ab
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	ad = ac
	ae = J
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	u = ad
	v = p
	w = j
	K = ae
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	af = q
V:
	dQ = m.G1
	if dQ == 0 {
		goto W
	}
	bE = af
	ag = u
	L = v
	N = w
	ah = K
X:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
	ai = bE
	aj = ag
	ak = L
	al = N
	am = ah
b:
	dU = m.G1
	if dU != 0 {
		goto Z
	}
	dV = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV
	bG = 2
aa:
	an = aj
	O = ak
	P = al
	Q = am
	x = bG
c:
	dW = m.G1
	if dW != 0 {
		goto ab
	}
	ao = c + 4
ac:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	bH = x
ae:
	aP = bH
	aQ = ao
	aR = O
	aS = P
	aT = Q
af:
	d0 = m.G1
	if d0 == 0 {
		goto ag
	}
	bJ = h
	bK = d
ah:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	bL = bJ
	bM = bK
	bN = aP
	bO = aQ
	bP = aR
	bQ = aS
	bR = aT
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	aV = bL
	aW = bM
ak:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
d:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bZ
	ar = b7
	G = b0
	a1 = b1
	as = b2
	a2 = b3
	at = b4
	au = b5
	av = b6
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = F
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return 0
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto p
q:
	cg = m.G0
	a3 = cg - 16
	m.G0 = a3
	R = base.B2i32(r == 0)
	c = a3
	goto r
s:
	if R != 0 {
		bL = r
		bM = ar
		bN = R
		bO = as
		bP = at
		bQ = au
		bR = av
		goto ai
	}
	ci = base.B2i32(r <= 0)
	if r <= 0 {
		goto d
	}
	a4 = ci
	goto t
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	n = a7
	S = base.B2i32(a7 == 0)
	goto w
x:
	if S != 0 {
		aw = S
		goto g
	}
	a8 = n & 3
	if a8 != 0 {
		aw = a8
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = base.B2i32(a9&31 == 5)
	if a9&31 == 5 {
		i = n
		bu = ba
		goto F
	}
	aw = ba
g:
	I = aw
	goto y
z:
	bc = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = 1215
	ax = n
	ay = G
	bd = bc
ao:
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	be = bc
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	az = bd
as:
	cE = m.G1
	bf = 0
	if base.B2i32(cE == bf)|base.B2i32(be == bf) != 0 {
		goto at
	}
	bg = U
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		y = h
		z = d
		A = n
		B = I
		C = s
		D = H
		E = t
		F = 0
		goto a
	}
	W = bh
	goto A
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cr
	ax = cs
	ay = ct
	bd = cu
	goto ao
aw:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aA
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	bh = 0
	goto h
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	be = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	az = cD
	goto as
at:
	aA = 0
	m.StepsLeft = b - 1
	cF = Fn4446(m, U, ax, aA, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aw
	}
	bg = cF
	goto au
av:
	bh = bg
	goto h
B:
	if W != 0 {
		aP = W
		aQ = I
		aR = s
		aS = H
		aT = t
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	X = cT
	goto C
D:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	f = X
	bi = aB
	aD = aB
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	aE = aB
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	aG = bi
aC:
	dd = m.G1
	bl = 0
	if base.B2i32(dd == bl)|base.B2i32(aE == bl) != 0 {
		goto aD
	}
	o = aG
aE:
	dg = m.G1
	if dg != 0 {
		goto aF
	}
	aI = base.B2i32(o == 0)
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aJ
	}
	bn = o
aK:
	bo = bn
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	dw = m.G1
	if dw == bs {
		y = h
		z = d
		A = X
		B = I
		C = s
		D = H
		E = t
		F = bs
		goto a
	}
	bt = aK
	goto E
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f = c0
	bi = c2
	aD = c1
	goto ay
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = br
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bq
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	aK = 0
	goto e
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aA
aB:
	db = base.B2i32(f == 0)
	if f == 0 {
		aF = db
		goto f
	}
	bj = f & 3
	if bj != 0 {
		aF = bj
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = base.B2i32(bk&31 != 5)
	if bk&31 != 5 {
		aF = dc
		goto f
	}
	aK = f
	goto e
f:
	aG = aF
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	de = Fn5050(m, f, 3361, aH, aH)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bp = aG
		bq = aD
		br = aH
		goto i
	}
	o = de
	goto aE
aF:
	aI = aD
	goto aG
aH:
	if aI != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if di&31 == 5 {
		bo = o
		goto aL
	}
j:
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn2822(m, f)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dl = m.G1
	if dl == bm {
		bp = o
		bq = aI
		br = bm
		goto i
	}
	bn = dk
	goto aK
aM:
	aK = bo
	goto e
G:
	bv = i + 8
	dy = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = dy
	Z = bv
	goto H
I:
	if Y == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bw = i + 12
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if bx&8192 != 0 {
		goto aO
	}
	by = bw
aP:
	bz = 127
	bA = int32(uint32(bx)>>22) & bz
	aa = bA
	p = by
	j = dB
	J = base.B2i32(bA != bz)
	goto J
aN:
	dA = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	an = Y
	O = s
	P = Z
	Q = t
	x = 1
	goto c
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = dC
	goto aP
K:
	bB = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 2) != 0 {
		goto aQ
	}
	bC = aa
aR:
	ab = bC
	goto N
aQ:
	m.StepsLeft = b - 1
	dF = Fn604(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		y = h
		z = d
		A = i
		B = aa
		C = p
		D = j
		E = J
		F = 2
		goto a
	}
	bC = dF
	goto aR
O:
	aL = 0
	if ab < aL {
		aM = aL
		goto k
	}
	bD = ab & 16777215
	dI = *(*int32)(unsafe.Add(a, _consts[37]))
	if dI <= bD {
		aM = aL
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD*12)+uint32(_consts[38])))
	aM = dJ
k:
	q = aM
	ac = base.B2i32(j == 0)
	goto P
Q:
	if ac != 0 {
		ai = q
		aj = ac
		ak = p
		al = j
		am = J
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	ad = aN
	ae = base.B2i32(aN == 1)
	goto R
S:
	if ae != 0 {
		bE = q
		ag = ad
		L = p
		N = j
		ah = ae
		goto X
	}
	aO = j - 1
	dM = base.I32_rem_s(aO, ad)
	u = p + (aO - dM)
	v = c + 12
	w = p + j
	K = aO
	goto T
U:
	m.StepsLeft = b - 1
	dO = Fn638(m, u, w, v, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		y = h
		z = d
		A = q
		B = u
		C = v
		D = w
		E = K
		F = 3
		goto a
	}
	af = dO
	goto V
W:
	dR = base.B2i32(af != 10)
	if af != 10 {
		ai = dR
		aj = u
		ak = v
		al = w
		am = K
		goto b
	}
	an = u
	O = v
	P = w
	Q = K
	x = 1
	goto c
Y:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L+N-1))))
	dT = base.B2i32(bF != 10)
	if bF != 10 {
		ai = dT
		aj = ag
		ak = L
		al = N
		am = ah
		goto b
	}
	an = ag
	O = L
	P = N
	Q = ah
	x = 1
	goto c
Z:
	bG = ai
	goto aa
ab:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dY = Fn1947(m, G, x, ao)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		y = h
		z = d
		A = x
		B = ao
		C = O
		D = P
		E = Q
		F = 4
		goto a
	}
	bH = dY
	goto ae
ag:
	bI = d + 4
	aU = h - 1
	if aU != 0 {
		h = aU
		d = bI
		a5 = aP
		a6 = aQ
		s = aR
		H = aS
		t = aT
		goto u
	}
	bJ = aU
	bK = bI
	goto ah
aj:
	d3 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aV = d4
	aW = c + 4
	goto ak
al:
	d6 = m.G1
	if d6 == 2 {
		goto aS
	}
	aX = G
	aY = aV
	aZ = 1
	a0 = aW
aT:
	ef = m.G1
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	bS = 0
aV:
	if base.B2i32(ef == 0)|base.B2i32(bS == 0) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		y = aV
		z = aW
		A = bN
		B = bO
		C = bP
		D = bQ
		E = bR
		F = 5
		goto a
	}
	goto d
aS:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aX = eb
	aY = ec
	aZ = ed
	a0 = ee
	goto aT
aY:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto l
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bS = em
	goto aV
aW:
	bT = 1
	m.StepsLeft = b - 1
	en = Fn4948(m, aX, aY, aZ, a0, bT)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bT {
		goto aY
	}
	goto aX
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn2024(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ce, cf, cg, ch, ci, z, cj, ck, cl, cm, c, be, Q, A, cn int32
	var co, cp, cq, cr, cs, ct, f, cu, R, cv, bf, B, S, au, C, u int32
	var o, cw, bg, av, cx, bh, D, cy, cz, cA, cB, cC, E, cD, cE, cF int32
	var cG, cH, g, bi, bj, aw, ax, cI, cJ, cK, cL, cM, cN, cO, T, cP int32
	var bk, U, V, cQ, bl, cR, bm, cS, cT, p, cU, W, ay, X, Y, cV int32
	var bn, bo, Z, aa, cW, bp, cX, cY, bq, cZ, br, az, c0, c1, bs, c2 int32
	var bt, bu, aA, aB, c3, c4, c5, c6, bv, q, c7, aC, aD, aE, aF, aG int32
	var c8, c9, da, db, dc, dd, F, de, df, dg, dh, aH, di, G, dj, dk int32
	var d, aI, dl, dm, bw, dn, ab, do, bx, aJ, dp, by, dq, dr, ds, H int32
	var dt, du, dv, dw, dx, bz, dy, bA, dz, dA, bB, bC, bD, I, ac, ad int32
	var dB, bE, dC, dD, dE, bF, ae, r, bG, bH, J, bI, aK, bJ, bK, aL int32
	var bL, bM, bN, aM, aN, dF, s, v, w, x, dG, dH, dI, bO, aO, aP int32
	var aQ, dJ, dK, af, dL, dM, dN, aR, ag, ah, ai, dO, aj, dP, dQ, dR int32
	var dS, dT, dU, dV, bP, dW, dX, dY, dZ, d0, d1, d2, bQ, d3, bR, bS int32
	var bT, bU, d4, bV, bW, ak, al, d5, d6, d7, bX, d8, d9, bY, ea, eb int32
	var bZ, b0, ec, ed, ee, ef, eg, eh, ei, b1, ej, ek, el, em, en, eo int32
	var ep, eq, am, er, es, et, aS, an, aT, aU, eu, aV, ev, ew, ex, ey int32
	var ez, aW, eA, eB, eC, t, b2, b3, eD, eE, eF, eG, eH, eI, eJ, ao int32
	var eK, eL, eM, ap, K, eN, b4, eO, eP, L, eQ, aq, eR, eS, eT, ar int32
	var eU, eV, b5, eW, aX, eX, eY, eZ, aY, aZ, a0, a1, e0, e1, e2, e3 int32
	var e4, e5, a2, e6, e7, e8, e9, fa, b6, a3, b7, b8, fb, fc, fd, a4 int32
	var a5, fe, ff, fg, fh, fi, fj, a6, fk, fl, fm, as, a7, a8, fn, fo int32
	var fp, fq, fr, fs, ft, a9, fu, b9, fv, fw, ba, fx, ca, fy, fz, cb int32
	var cc, fA, fB, fC, fD, fE, fF, bb, fG, fH, fI, fJ, fK, h, i, j int32
	var k, l, fL, fM, fN, fO, fP, fQ, N, fR, fS, fT int32
	var fU, e, fV, O, y, bc, at, bd, cd, n int64
	_, _ = ec, eV
	P = 0
	ce = m.G1
	if ce == 2 {
		goto m
	}
	c = l0
	be = P
	Q = P
	A = P
	e = 0
n:
	cn = m.G1
	if cn == 2 {
		goto o
	}
	f = P
p:
	cu = m.G1
	if cu != 0 {
		goto q
	}
	R = base.B2i32(c == 0)
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	C = R
	u = Q
	o = A
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	av = C
v:
	cx = m.G1
	bh = 0
	if base.B2i32(cx == bh)|base.B2i32(f == bh) != 0 {
		goto w
	}
x:
	aH = av
h:
	di = m.G1
	if di == 0 {
		goto y
	}
	d = aH
	aI = u
z:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	ab = aI
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	aJ = ab
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	H = aJ
H:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	O = e
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	I = c
	ac = H
	ad = o
L:
	dB = m.G1
	if ad != 0 {
		goto M
	}
	bE = 1
N:
	if bE == 0 {
		aM = I
		aN = d
		goto i
	}
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	dE = m.G1
	if dE == 0 {
		goto Q
	}
	bM = I
	bN = d
R:
	aM = bM
	aN = bN
i:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	s = aM
	v = aN
	w = ac
	x = ad
	y = O
c:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
	bO = s
	aO = v
	aP = w
	aQ = x
	bc = y
W:
	dJ = m.G1
	if dJ == 0 {
		goto X
	}
	af = bO
Y:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	aR = af
	ag = aO
	ah = aP
	ai = aQ
	at = bc
ac:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	ep = m.G1
	if ep == 0 {
		goto af
	}
	am = aR
ag:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	aS = am
	an = ag
	aT = ah
	aU = ai
	bd = at
ak:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	fa = m.G1
	if fa == 0 {
		goto an
	}
	b6 = aS
	a3 = an
	b7 = aT
	b8 = aU
	cd = bd
ao:
	fb = m.G1
	if fb == 0 {
		goto ap
	}
	a4 = b6
	a5 = a3
aq:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	fK = m.G1
	if fK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 24
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fU = *(*int64)(unsafe.Add(a, uint32(z)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = cj
	be = ck
	Q = cm
	A = cl
	e = fU
	goto n
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = l
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = n
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	m.StepsLeft = b
	return 0
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	f = ct
	goto p
q:
	R = be
	goto r
s:
	if R != 0 {
		s = c
		v = R
		w = Q
		x = A
		y = e
		goto c
	}
	bf = c & 3
	if bf != 0 {
		s = c
		v = bf
		w = Q
		x = A
		y = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	S = B & 31
	if S == 27 {
		s = c
		v = B
		w = S
		x = A
		y = e
		goto c
	}
	au = B & 2048
	if au != 0 {
		s = c
		v = B
		w = S
		x = au
		y = e
		goto c
	}
	C = B
	u = base.B2i32(S != 5)
	o = au
	goto t
u:
	if u != 0 {
		aH = C
		goto h
	}
	bg = base.B2i32(C&49152 == 0)
	if C&49152 == 0 {
		aH = bg
		goto h
	}
	av = bg
	goto v
w:
	D = 0
	cy = m.G1
	if cy == 2 {
		goto au
	}
	g = c
	bi = D
	bj = D
	aw = D
	ax = D
av:
	cI = m.G1
	if cI == 2 {
		goto aw
	}
	T = D
ax:
	cP = m.G1
	if cP == 0 {
		goto ay
	}
	U = bi
	V = bj
az:
	cQ = m.G1
	if V != 0 {
		goto aA
	}
	bl = 1
aB:
	if bl == 0 {
		q = U
		goto b
	}
	cR = m.G1
	bm = 0
	if base.B2i32(cR == bm)|base.B2i32(T == bm) != 0 {
		goto aC
	}
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	W = U
	ay = V
	X = aw
	Y = ax
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	Z = W
	aa = ay
aH:
	cW = m.G1
	if aa != 0 {
		goto aI
	}
	bp = 1
aJ:
	if bp != 0 {
		goto aK
	}
	az = Z
aL:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	bt = az
	bu = aa
aN:
	aA = bt
	aB = bu
aO:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(T == 2) != 0 {
		goto aP
	}
aQ:
	c5 = m.G1
	if c5 == 0 {
		goto aR
	}
	bv = aA
aS:
	q = bv
b:
	c7 = m.G1
	if c7 == 0 {
		goto aT
	}
j:
	dh = m.G1
	if dh == 1 {
		h = c
		i = av
		j = u
		k = o
		n = e
		l = 0
		goto a
	}
	goto x
au:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = cD
	bi = cH
	bj = cE
	aw = cG
	ax = cF
	goto av
d:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aG
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aE
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	goto j
aw:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	T = cO
	goto ax
ay:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	U = bk
	V = base.B2i32(bk&1074321408 == 0)
	goto az
aA:
	bl = cQ
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3983(m, g)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aC = U
		aD = V
		aE = aw
		aF = ax
		aG = 0
		goto d
	}
	goto aD
aE:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p&8192 == 0 {
		q = p
		goto b
	}
	if p&1073745920 == 0 {
		q = p
		goto b
	}
	if g == 0 {
		q = p
		goto b
	}
	if g&3 != 0 {
		q = p
		goto b
	}
	if p&31 == 27 {
		q = p
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	W = p
	ay = 1
	X = base.B2i32(uint32(p&532676608) < 12582912)
	Y = cU
	goto aF
aG:
	if X != 0 {
		aA = W
		aB = ay
		goto aO
	}
	bn = 127
	bo = int32(uint32(W)>>22) & bn
	Z = bo
	aa = base.B2i32(bo != bn)
	goto aH
aI:
	bp = cW
	goto aJ
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(T == 1) != 0 {
		goto aU
	}
	br = Z
aV:
	az = br
	goto aL
aU:
	m.StepsLeft = b - 1
	cY = Fn604(m, g)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cZ = m.G1
	if cZ == bq {
		aC = Z
		aD = aa
		aE = X
		aF = Y
		aG = bq
		goto d
	}
	br = cY
	goto aV
aM:
	m.StepsLeft = b - 1
	c1 = Fn611(m, az)
	a = m.M
	b = m.StepsLeft
	bs = c1 + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = bs
	bu = c2
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn3975(m, g, Y, 0, aB)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aC = aA
		aD = aB
		aE = X
		aF = Y
		aG = 2
		goto d
	}
	goto aQ
aR:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = c6
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(g))) = q & -3145729
	goto j
y:
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if G == 0 {
		bO = c
		aO = G
		aP = u
		aQ = o
		bc = e
		goto W
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dj < 0 {
		aR = c
		ag = G
		ah = u
		ai = o
		at = e
		goto ac
	}
	dk = 17882132
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	d = G
	aI = dk
	goto z
A:
	m.StepsLeft = b - 1
	dm = Fn1887(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dn = m.G1
	if dn == bw {
		h = c
		i = d
		j = aI
		k = o
		n = e
		l = bw
		goto a
	}
	ab = dm
	goto B
C:
	bx = base.B2i32(ab < 0)
	if ab < 0 {
		aS = c
		an = d
		aT = bx
		aU = o
		bd = e
		goto ak
	}
	aJ = bx
	goto D
E:
	by = 1
	m.StepsLeft = b - 1
	Fn1893(m, d, by)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == by {
		h = c
		i = d
		j = aJ
		k = o
		n = e
		l = 2
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = ds
	goto H
I:
	m.StepsLeft = b - 1
	fV = Fn5899(m, H, 0, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = c
		i = d
		j = H
		k = o
		n = e
		l = 3
		goto a
	}
	O = fV
	goto J
K:
	if O < 0 {
		goto aW
	}
aX:
	dx = *(*int32)(unsafe.Add(a, _consts[51]))
	bz = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	dy = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if c == dy {
		goto aY
	}
aZ:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bB
	bC = d + 84
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	I = bC
	ac = bD
	ad = base.B2i32(bD == bB)
	goto L
aW:
	dw = *(*int32)(unsafe.Add(a, _consts[39]))
	if dw != 0 {
		b6 = c
		a3 = d
		b7 = H
		b8 = o
		cd = O
		goto ao
	}
	goto aX
aY:
	bA = bz + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	dA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dz - dA
	goto aZ
M:
	bE = dB
	goto N
O:
	m.StepsLeft = b - 1
	Fn4682(m, ac)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		h = I
		i = d
		j = ac
		k = ad
		n = O
		l = 4
		goto a
	}
	goto P
Q:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	ae = d + 88
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == bF {
		aM = r
		aN = ae
		goto i
	}
	if r == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	if bG != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn6053(m, r)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	bM = r
	bN = ae
	goto R
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(bG+552)))
	m.StepsLeft = b - 1
	J = Fn6057(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, r)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto e
	}
	bI = bH + 4
	aK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(aK) < uint32(J) {
		goto a1
	}
	bJ = J
a2:
	*(*int32)(unsafe.Add(a, uint32(bI))) = aK - bJ
	bK = bH + 632
	aL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(aL) < uint32(J) {
		goto a3
	}
	bL = J
a4:
	*(*int32)(unsafe.Add(a, uint32(bK))) = aL - bL
	goto e
a1:
	bJ = aK
	goto a2
a3:
	bL = aL
	goto a4
S:
	m.StepsLeft = b
	return 1
T:
	m.StepsLeft = b - 1
	Fn1119(m, s)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		h = s
		i = v
		j = w
		k = x
		n = y
		l = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dK = *(*int32)(unsafe.Add(a, _consts[47]))
	af = dK
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, af, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = af
		i = aO
		j = aP
		k = aQ
		n = bc
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aj = 0
	dP = m.G1
	if dP == 2 {
		goto a5
	}
	bP = aj
a6:
	dW = m.G1
	if dW == 2 {
		goto a7
	}
	bQ = aj
a8:
	d3 = m.G1
	if d3 == 0 {
		goto a9
	}
	bW = aj
	ak = bP
	al = aj
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
bc:
	eb = m.G1
	bZ = 0
	if base.B2i32(eb == bZ)|base.B2i32(bQ == bZ) != 0 {
		goto bd
	}
f:
	eo = m.G1
	if eo == 1 {
		h = aR
		i = ag
		j = ah
		k = ai
		n = at
		l = 7
		goto a
	}
	goto ae
a5:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bP = dV
	goto a6
be:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + b1
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ak
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + b1
	goto f
a7:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bQ = d2
	goto a8
a9:
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+72)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU&8192 != 0 {
		goto bf
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	bV = d4
bg:
	bW = bV
	ak = bS
	al = bR
	goto ba
bf:
	bV = int32(uint32(bU)>>15) & 127
	goto bg
bb:
	if bW == 0 {
		goto bh
	}
	bX = ak + 52
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	d9 = d8 & 191
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(d9)
	bY = al + 16
	ea = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ea | 2
bi:
	goto bc
bh:
	d6 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(al+20)))
	if d6&(d7^-1) != 0 {
		goto bi
	}
	goto f
bd:
	b0 = 1
	m.StepsLeft = b - 1
	ec = Fn4380(m, ak, b0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == b0 {
		goto be
	}
	goto f
af:
	eq = *(*int32)(unsafe.Add(a, _consts[47]))
	am = eq
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, am, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = am
		i = ag
		j = ah
		k = ai
		n = at
		l = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aV = 0
	ev = m.G1
	if ev == 2 {
		goto bj
	}
	t = an
	b2 = aV
	b3 = aV
bk:
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	ao = aV
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	ap = b2
	K = b3
bo:
	eN = m.G1
	b4 = 0
	if base.B2i32(eN == b4)|base.B2i32(ao == b4) != 0 {
		goto bp
	}
	L = ap
bq:
	eQ = m.G1
	if eQ != 0 {
		goto br
	}
	aq = base.B2i32(K != 64)
bs:
	eR = m.G1
	if eR == 0 {
		goto bt
	}
	ar = t
bu:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ao == 1) != 0 {
		goto bv
	}
bw:
	aX = ar
k:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ao == 2) != 0 {
		goto bx
	}
by:
	eZ = m.G1
	if eZ == 0 {
		goto bz
	}
bA:
	e9 = m.G1
	if e9 == 1 {
		h = aS
		i = an
		j = aT
		k = aU
		n = bd
		l = 9
		goto a
	}
	goto am
bj:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aW)))
	eB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	t = eA
	b2 = eC
	b3 = eB
	goto bk
g:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = a1
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aZ
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bA
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	ao = eJ
	goto bm
bn:
	eL = *(*int32)(unsafe.Add(a, _consts[39]))
	eM = *(*int32)(unsafe.Add(a, uint32(t+24)))
	ap = eM
	K = eL
	goto bo
bp:
	m.StepsLeft = b - 1
	eO = Fn1115(m, 16836040, K, ap)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aY = t
		aZ = ap
		a0 = K
		a1 = 0
		goto g
	}
	L = eO
	goto bq
br:
	aq = K
	goto bs
bt:
	if aq != 0 {
		aX = t
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if eS&131072 == 0 {
		aX = t
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, _consts[48]))
	ar = eT
	goto bu
bv:
	m.StepsLeft = b - 1
	eV = Fn4816(m, L, ar, 27)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eW = m.G1
	if eW == b5 {
		aY = ar
		aZ = L
		a0 = aq
		a1 = b5
		goto g
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1138(m, L)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		aY = aX
		aZ = L
		a0 = aq
		a1 = 2
		goto g
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fc = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	fd = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = fd
	a5 = fc
	goto aq
ar:
	ff = m.G1
	if ff == 2 {
		goto bB
	}
	as = 16853656
	a7 = a4
	a8 = a5
bC:
	fn = m.G1
	if fn == 2 {
		goto bD
	}
	a9 = 0
bE:
	fu = m.G1
	b9 = 0
	if base.B2i32(fu == b9)|base.B2i32(a9 == b9) != 0 {
		goto bF
	}
	ba = as
bG:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(a9 == 1) != 0 {
		goto bH
	}
bI:
	fz = m.G1
	if fz == 0 {
		goto bJ
	}
bK:
	fJ = m.G1
	if fJ == 1 {
		h = a4
		i = a5
		j = b7
		k = b8
		n = cd
		l = 10
		goto a
	}
	goto as
bB:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	fl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	as = fk
	a7 = fl
	a8 = fm
	goto bC
l:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cc
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto bK
bD:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	a9 = ft
	goto bE
bF:
	m.StepsLeft = b - 1
	fv = Fn1115(m, as, a7, a8)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cb = as
		cc = 0
		goto l
	}
	ba = fv
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1138(m, ba)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fy = m.G1
	if fy == ca {
		cb = ba
		cc = ca
		goto l
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2109(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cx, cy, cz, cA, cB, u, cC, cD, cE, cF, cG, cH, d, c, bd int32
	var C, be, bf, cI, cJ, cK, cL, cM, cN, cO, f, cP, cQ, bg, bh, P int32
	var v, w, cR, cS, bi, D, Q, E, q, cT, bj, aw, cU, bk, F, cV int32
	var cW, cX, cY, cZ, G, c0, c1, c2, c3, c4, g, bl, bm, ax, ay, c5 int32
	var c6, c7, c8, c9, da, db, R, dc, bn, S, T, dd, bo, de, bp, df int32
	var dg, o, dh, U, az, V, W, di, bq, br, X, Y, dj, bs, dk, dl int32
	var bt, dm, bu, aA, dn, do, bv, dp, bw, bx, aB, aC, dq, dr, ds, dt int32
	var by, s, du, aD, aE, aF, aG, aH, dv, dw, dx, dy, dz, dA, H, dB int32
	var dC, dD, dE, aI, dF, x, dG, bz, bA, Z, aJ, dH, bB, dI, dJ, dK int32
	var dL, dM, bC, dN, dO, aa, bD, dP, ab, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, bE, dY, dZ, aK, d0, bF, d1, d2, aL, d3, d4, d5, d6, d7, d8 int32
	var bG, d9, ea, eb, bH, bI, ec, h, ed, ee, I, ef, bJ, eg, aM, eh int32
	var ei, ej, ek, el, bK, em, en, bL, bM, eo, ep, eq, er, es, et, eu int32
	var bN, ev, ew, ac, ex, aN, bO, ey, ez, aO, aP, J, eA, bP, eB, eC int32
	var aQ, eD, bQ, eE, eF, bR, ad, eG, eH, eI, eJ, eK, eL, eM, bS, eN int32
	var eO, eP, aR, eQ, bT, e, eR, bU, aS, eS, ae, eT, eU, eV, eW, eX int32
	var af, eY, eZ, e0, e1, p, bV, bW, aT, e2, e3, e4, e5, e6, e7, e8 int32
	var aU, e9, bX, ag, aV, fa, bY, bZ, ah, aW, fb, b0, aX, fc, b1, fd int32
	var fe, aY, ff, b2, fg, fh, fi, fj, b3, ai, aZ, a0, fk, fl, b4, fm int32
	var a1, fn, fo, b5, fp, b6, b7, b8, b9, fq, fr, fs, ft, fu, fv, aj int32
	var fw, fx, fy, ca, fz, r, fA, fB, fC, fD, fE, fF, ak, fG, fH, fI int32
	var fJ, fK, al, fL, fM, fN, fO, a2, a3, cb, am, fP, fQ, fR, fS, fT int32
	var fU, fV, cc, fW, fX, fY, a4, a5, fZ, cd, f0, f1, ce, f2, f3, f4 int32
	var f5, f6, f7, f8, an, f9, ga, gb, cf, gc, K, gd, ge, gf, cg, gg int32
	var L, N, O, gh, t, y, z, gi, gj, gk, a6, a7, a8, gl, gm, ao int32
	var gn, gp, gq, a9, ap, aq, ar, gr, as, gs, gt, gu, gv, gw, gx, gy int32
	var ch, gz, gA, gB, gC, gD, gE, gF, ci, gG, cj, ck, cl, cm, gH, cn int32
	var co, at, au, gI, gJ, gK, cp, gL, gM, cq, gN, gO, cr, cs, gP, gQ int32
	var gR, gS, gT, gU, gV, ct, gW, gX, gY, gZ, g0, g1, g2, g3, av, g4 int32
	var g5, g6, cu, ba, bb, cv, g7, cw, g8, g9, ha, bc, hb, hc, hd, i int32
	var j, k, l, n, he, hf, hg, hh, hi, hj, A, hk, hl, hm int32
	_ = gP
	B = 0
	cx = m.G1
	if cx == 2 {
		goto q
	}
	d = l0
	c = l1
	bd = B
	C = B
	be = B
	bf = B
r:
	cI = m.G1
	if cI == 2 {
		goto s
	}
	f = B
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	P = bd
	v = be
	w = bf
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	E = P
	q = C
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	aw = E
z:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(f == bk) != 0 {
		goto A
	}
B:
	aI = aw
i:
	dF = m.G1
	if dF == 0 {
		goto C
	}
	Z = c
	aJ = aI
D:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	h = aJ
F:
	ed = m.G1
	if ed == 0 {
		goto G
	}
	I = Z
H:
	ef = m.G1
	if I != 0 {
		goto I
	}
	bJ = 1
J:
	if bJ != 0 {
		goto K
	}
	e = I
L:
	eR = m.G1
	if eR == 0 {
		goto M
	}
	aS = q
N:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	r = aS
P:
	fA = m.G1
	if fA == 0 {
		goto Q
	}
R:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	K = e
T:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	cg = h
V:
	gg = m.G1
	if gg == 0 {
		goto W
	}
X:
	L = K
	N = cg
	O = r
c:
	gh = m.G1
	if gh == 0 {
		goto Y
	}
	t = L
	y = N
	z = O
d:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	gk = m.G1
	if gk == 0 {
		goto ab
	}
	a6 = t
	a7 = y
	a8 = z
ac:
	gl = m.G1
	if gl == 0 {
		goto ad
	}
	ao = d
ae:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	a9 = ao
	ap = a6
	aq = a7
	ar = a8
ai:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	g2 = m.G1
	if g2 == 0 {
		goto al
	}
	av = a9
am:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
ao:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	cu = av
	ba = ap
	bb = aq
	cv = ar
aq:
	g7 = m.G1
	if g7 == 0 {
		goto ar
	}
	bc = cu
as:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
au:
	hd = m.G1
	if hd == 0 {
		goto av
	}
	m.StepsLeft = b
	return
q:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cC
	c = cH
	bd = cD
	C = cE
	be = cF
	bf = cG
	goto r
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = n
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = w
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 24
	m.StepsLeft = b
	return
s:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = cO
	goto t
u:
	cQ = m.G0
	bg = cQ - 16
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	P = base.B2i32(bh == 2)
	v = bg
	w = bh
	goto v
w:
	if P != 0 {
		L = c
		N = P
		O = C
		goto c
	}
	cS = base.B2i32(c == 0)
	if c == 0 {
		t = c
		y = cS
		z = C
		goto d
	}
	bi = c & 3
	if bi != 0 {
		t = c
		y = bi
		z = C
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = D & 31
	if Q == 27 {
		t = c
		y = D
		z = Q
		goto d
	}
	if D&2048 != 0 {
		t = c
		y = D
		z = Q
		goto d
	}
	E = D
	q = base.B2i32(Q != 5)
	goto x
y:
	if q != 0 {
		aI = E
		goto i
	}
	bj = base.B2i32(E&49152 == 0)
	if E&49152 == 0 {
		aI = bj
		goto i
	}
	aw = bj
	goto z
A:
	F = 0
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	g = c
	bl = F
	bm = F
	ax = F
	ay = F
ax:
	c5 = m.G1
	if c5 == 2 {
		goto ay
	}
	R = F
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	S = bl
	T = bm
aB:
	dd = m.G1
	if T != 0 {
		goto aC
	}
	bo = 1
aD:
	if bo == 0 {
		s = S
		goto b
	}
	de = m.G1
	bp = 0
	if base.B2i32(de == bp)|base.B2i32(R == bp) != 0 {
		goto aE
	}
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	U = S
	az = T
	V = ax
	W = ay
aH:
	di = m.G1
	if di == 0 {
		goto aI
	}
	X = U
	Y = az
aJ:
	dj = m.G1
	if Y != 0 {
		goto aK
	}
	bs = 1
aL:
	if bs != 0 {
		goto aM
	}
	aA = X
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	bw = aA
	bx = Y
aP:
	aB = bw
	aC = bx
aQ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(R == 2) != 0 {
		goto aR
	}
aS:
	ds = m.G1
	if ds == 0 {
		goto aT
	}
	by = aB
aU:
	s = by
b:
	du = m.G1
	if du == 0 {
		goto aV
	}
j:
	dE = m.G1
	if dE == 1 {
		i = d
		j = c
		k = aw
		l = q
		n = 0
		goto a
	}
	goto B
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = c0
	bl = c4
	bm = c1
	ax = c3
	ay = c2
	goto ax
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aH
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aF
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	goto j
ay:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	R = db
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bn
	T = base.B2i32(bn&1074321408 == 0)
	goto aB
aC:
	bo = dd
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3983(m, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aD = S
		aE = T
		aF = ax
		aG = ay
		aH = 0
		goto e
	}
	goto aF
aG:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o&8192 == 0 {
		s = o
		goto b
	}
	if o&1073745920 == 0 {
		s = o
		goto b
	}
	if g == 0 {
		s = o
		goto b
	}
	if g&3 != 0 {
		s = o
		goto b
	}
	if o&31 == 27 {
		s = o
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g+8)))
	U = o
	az = 1
	V = base.B2i32(uint32(o&532676608) < 12582912)
	W = dh
	goto aH
aI:
	if V != 0 {
		aB = U
		aC = az
		goto aQ
	}
	bq = 127
	br = int32(uint32(U)>>22) & bq
	X = br
	Y = base.B2i32(br != bq)
	goto aJ
aK:
	bs = dj
	goto aL
aM:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(R == 1) != 0 {
		goto aW
	}
	bu = X
aX:
	aA = bu
	goto aN
aW:
	m.StepsLeft = b - 1
	dl = Fn604(m, g)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dm = m.G1
	if dm == bt {
		aD = X
		aE = Y
		aF = V
		aG = W
		aH = bt
		goto e
	}
	bu = dl
	goto aX
aO:
	m.StepsLeft = b - 1
	do = Fn611(m, aA)
	a = m.M
	b = m.StepsLeft
	bv = do + 12
	dp = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = dp
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn3975(m, g, W, 0, aC)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aD = aB
		aE = aC
		aF = V
		aG = W
		aH = 2
		goto e
	}
	goto aS
aT:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	by = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(g))) = s & -3145729
	goto j
C:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dG = base.B2i32(x == 0)
	if x == 0 {
		a6 = x
		a7 = dG
		a8 = q
		goto ac
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bA = base.B2i32(bz < 0)
	if bz < 0 {
		a9 = d
		ap = x
		aq = bA
		ar = q
		goto ai
	}
	Z = x
	aJ = bA
	goto D
E:
	bB = 0
	dI = m.G1
	if dI == 2 {
		goto aY
	}
	aa = w
	bD = bB
aZ:
	dP = m.G1
	if dP != 0 {
		goto a0
	}
	ab = 0
a1:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto a2
	}
	bE = bB
a3:
	if base.B2i32(dQ == 0)|base.B2i32(bE == 0) != 0 {
		goto a4
	}
	aK = aa
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = 1
	ec = m.G1
	if ec == bI {
		i = d
		j = Z
		k = aJ
		l = q
		n = bI
		goto a
	}
	h = bH
	goto F
a7:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aa
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bH = 0
	goto k
aY:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)))
	dO = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aa = dN
	bD = dO
	goto aZ
a0:
	ab = bD
	goto a1
a2:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bE = dX
	goto a3
a4:
	m.StepsLeft = b - 1
	dY = Fn604(m, aa)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a7
	}
	aK = dY
	goto a5
a6:
	if aK < 0 {
		aL = ab
		goto l
	}
	bF = aK & 16777215
	d1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if d1 <= bF {
		aL = ab
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bF*12)+uint32(_consts[38])))
	aL = d2
l:
	bH = aL
	goto k
G:
	ee = *(*int32)(unsafe.Add(a, uint32(Z+68)))
	I = ee
	goto H
I:
	bJ = ef
	goto J
K:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 2) != 0 {
		goto a8
	}
	bT = I
a9:
	e = bT
	goto L
a8:
	aM = 0
	eh = m.G1
	if eh == 2 {
		goto ba
	}
	bL = aM
	bM = aM
bb:
	eo = m.G1
	if eo == 2 {
		goto bc
	}
	bN = aM
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
	ac = bM
bf:
	ex = m.G1
	if ex == 0 {
		goto bg
	}
	aP = bL
	J = ac
bh:
	eA = m.G1
	bP = 0
	if base.B2i32(eA == bP)|base.B2i32(bN == bP) != 0 {
		goto bi
	}
	aQ = aP
bj:
	eD = m.G1
	if eD == 0 {
		goto bk
	}
	bR = J
bl:
	ad = bR
f:
	eG = m.G1
	if eG == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eQ = m.G1
	if eQ == 1 {
		i = d
		j = I
		k = h
		l = q
		n = 2
		goto a
	}
	bT = aR
	goto a9
ba:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bK)))
	en = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = en
	bM = em
	goto bb
bn:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aP
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	aR = 0
	goto g
bc:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bN = eu
	goto bd
be:
	ew = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = ew
	goto bf
bg:
	if ac != 0 {
		ad = ac
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	if !(0 <= aN) {
		aP = aN
		J = 0
		goto bh
	}
	bO = aN & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[37]))
	if bO < ey {
		goto bo
	}
	aO = 0
bp:
	*(*int32)(unsafe.Add(a, _consts[52])) = aO
	aR = aO
	goto g
bo:
	ez = *(*int32)(unsafe.Add(a, uint32(bO*12)+uint32(_consts[38])))
	aO = ez
	goto bp
bi:
	m.StepsLeft = b - 1
	eB = Fn642(m)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bn
	}
	aQ = eB
	goto bj
bk:
	if aQ < 0 {
		ad = J
		goto f
	}
	bQ = aQ & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[37]))
	if eE <= bQ {
		ad = J
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bQ*12)+uint32(_consts[38])))
	bR = eF
	goto bl
bm:
	aR = ad
	goto g
M:
	bU = base.B2i32(e == h)
	if e == h {
		L = e
		N = h
		O = bU
		goto c
	}
	aS = bU
	goto N
O:
	ae = 0
	eT = m.G1
	if eT == 2 {
		goto bq
	}
	p = w
	bV = ae
	bW = ae
	aT = ae
br:
	e2 = m.G1
	if e2 == 2 {
		goto bs
	}
	aU = ae
bt:
	e9 = m.G1
	if e9 == 0 {
		goto bu
	}
	ag = bV
	aV = bW
bv:
	fa = m.G1
	if fa == 0 {
		goto bw
	}
	ah = ag
	aW = aV
bx:
	fb = m.G1
	if ah != 0 {
		goto by
	}
	b0 = 1
bz:
	aX = 0
	fc = m.G1
	if base.B2i32(fc == aX)|base.B2i32(aU == aX) != 0 {
		goto bA
	}
	b1 = aX
bB:
	if b1 != 0 {
		goto bC
	}
	aY = aW
bD:
	ff = m.G1
	if ff == 0 {
		goto bE
	}
	ai = ah
	aZ = aY
	a0 = aT
bF:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	a1 = ai
bH:
	fn = m.G1
	if fn == 0 {
		goto bI
	}
bJ:
	b5 = a1
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fz = m.G1
	if fz == 1 {
		i = d
		j = e
		k = h
		l = aS
		n = 3
		goto a
	}
	r = ca
	goto P
bq:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(af)))
	eZ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = eY
	bV = e1
	bW = eZ
	aT = e0
	goto br
n:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = b9
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = p
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b8
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 16
	ca = 0
	goto m
bs:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aU = e8
	goto bt
bu:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = bX & 3145728
	aV = bX
	goto bv
bw:
	if ag != 0 {
		b5 = ag
		goto bK
	}
	bY = 127
	bZ = int32(uint32(aV)>>22) & bY
	ah = base.B2i32(bZ != bY)
	aW = bZ
	goto bx
by:
	b0 = fb
	goto bz
bA:
	b1 = b0
	goto bB
bC:
	m.StepsLeft = b - 1
	fd = Fn604(m, p)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		b6 = ah
		b7 = aW
		b8 = aT
		b9 = 0
		goto n
	}
	aY = fd
	goto bD
bE:
	b2 = p + 12
	m.StepsLeft = b - 1
	fg = Fn611(m, aY)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(p+8)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if fi&32 != 0 {
		goto bM
	}
	b3 = b2
bN:
	ai = b3
	aZ = fg
	a0 = fh
	goto bF
bM:
	fj = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fj
	goto bN
bG:
	m.StepsLeft = b - 1
	fl = Fn3992(m, ai, a0, aZ)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fm = m.G1
	if fm == b4 {
		b6 = ai
		b7 = aZ
		b8 = a0
		b9 = b4
		goto n
	}
	a1 = fl
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1 | fo&-3145729
	goto bJ
bL:
	ca = b5
	goto m
Q:
	if r != 1048576 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if fB <= 0 {
		L = e
		N = h
		O = r
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if fC != 1 {
		goto o
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if fD&1 == 0 {
		L = e
		N = h
		O = r
		goto c
	}
o:
	fE = *(*int32)(unsafe.Add(a, _consts[49]))
	if w != fE {
		cu = d
		ba = e
		bb = h
		cv = r
		goto aq
	}
	goto R
S:
	ak = 0
	fG = m.G1
	if fG == 2 {
		goto bO
	}
	a2 = ak
	a3 = e
	cb = ak
	am = ak
bP:
	fP = m.G1
	if fP == 2 {
		goto bQ
	}
	cc = ak
bR:
	fW = m.G1
	if fW == 0 {
		goto bS
	}
	a4 = a3
	a5 = cb
bT:
	fZ = m.G1
	cd = 0
	if base.B2i32(fZ == cd)|base.B2i32(cc == cd) != 0 {
		goto bU
	}
	ce = am
bV:
	f2 = m.G1
	if f2 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gc = m.G1
	if gc == 1 {
		i = d
		j = e
		k = h
		l = r
		n = 4
		goto a
	}
	K = cf
	goto T
bO:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 16
	fK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	fM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a2 = fM
	a3 = fN
	cb = fO
	am = fL
	goto bP
bX:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a5
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 16
	cf = 0
	goto p
bQ:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cc = fV
	goto bR
bS:
	fX = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	fY = Fn600(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = fY
	a5 = fX
	goto bT
bU:
	m.StepsLeft = b - 1
	f0 = Fn4007(m, a5, am, a2, a4)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bX
	}
	ce = f0
	goto bV
bW:
	cf = ce
	goto p
U:
	m.StepsLeft = b - 1
	ge = Fn4078(m, K, 16938471)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = d
		j = K
		k = h
		l = r
		n = 5
		goto a
	}
	cg = ge
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	goto X
Y:
	m.G0 = v + 16
	m.StepsLeft = b
	return
Z:
	m.StepsLeft = b - 1
	Fn1119(m, t)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		i = d
		j = t
		k = y
		l = z
		n = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gm = *(*int32)(unsafe.Add(a, _consts[47]))
	ao = gm
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1016(m, ao, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		i = ao
		j = a6
		k = a7
		l = a8
		n = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	as = 0
	gs = m.G1
	if gs == 2 {
		goto bY
	}
	ch = as
bZ:
	gz = m.G1
	if gz == 2 {
		goto b0
	}
	ci = as
b1:
	gG = m.G1
	if gG == 0 {
		goto b2
	}
	co = as
	at = ch
	au = as
b3:
	gI = m.G1
	if gI == 0 {
		goto b4
	}
b5:
	gO = m.G1
	cr = 0
	if base.B2i32(gO == cr)|base.B2i32(ci == cr) != 0 {
		goto b6
	}
h:
	g1 = m.G1
	if g1 == 1 {
		i = a9
		j = ap
		k = aq
		l = ar
		n = 8
		goto a
	}
	goto ak
bY:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	ch = gy
	goto bZ
b7:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + ct
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = at
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + ct
	goto h
b0:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	ci = gF
	goto b1
b2:
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+72)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm&8192 != 0 {
		goto b8
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	cn = gH
b9:
	co = cn
	at = ck
	au = cj
	goto b3
b8:
	cn = int32(uint32(cm)>>15) & 127
	goto b9
b4:
	if co == 0 {
		goto ca
	}
	cp = at + 52
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	gM = gL & 191
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(gM)
	cq = au + 16
	gN = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = gN | 2
cb:
	goto b5
ca:
	gJ = *(*int32)(unsafe.Add(a, uint32(au+16)))
	gK = *(*int32)(unsafe.Add(a, uint32(au+20)))
	if gJ&(gK^-1) != 0 {
		goto cb
	}
	goto h
b6:
	cs = 1
	m.StepsLeft = b - 1
	gP = Fn4380(m, at, cs)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == cs {
		goto b7
	}
	goto h
al:
	g3 = *(*int32)(unsafe.Add(a, _consts[47]))
	av = g3
	goto am
an:
	m.StepsLeft = b - 1
	Fn1016(m, av, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		i = av
		j = ap
		k = aq
		l = ar
		n = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cw = 4
	g8 = *(*int32)(unsafe.Add(a, uint32(bb+cw)))
	g9 = *(*int32)(unsafe.Add(a, uint32(ba+cw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g9
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g8
	ha = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = ha
	goto as
at:
	m.StepsLeft = b - 1
	Fn1016(m, bc, 16870871, v)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		i = bc
		j = ba
		k = bb
		l = cv
		n = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2136(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, l, as, at, au, av, g, N, O, P, aw int32
	var ax, ay, az, aA, aB, aC, Q, aD, aE, B, aF, aG, R, C, D, n int32
	var E, aH, S, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, T, F int32
	var U, f, o, aS, aT, aU, aV, aW, aX, aY, p, aZ, a0, V, q, r int32
	var b, a1, W, X, s, t, u, a2, Y, a3, a4, v, a5, Z, aa, i int32
	var ab, ac, a6, ad, ae, G, af, j, a7, w, a8, a9, ag, ba, x, bb int32
	var ah, bc, bd, be, ai, aj, y, z, bf, bg, bh, H, bi, ak, bj, d int32
	var bk, I, J, K, L, bl, bm, bn, bo, bp, bq, k, br, bs, bt, al int32
	var bu, am, bv, bw, bx, by, bz, bA, bB, A, bC, bD, bE int32
	var bF int64
	e = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	g = l0
	N = e
	O = e
	P = e
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	Q = e
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	C = g
	D = N
	n = O
	E = P
j:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(Q == S) != 0 {
		goto k
	}
	am = C
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = as
	N = av
	O = at
	P = au
	goto f
n:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = D
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = c
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	Q = aC
	goto h
i:
	aE = m.G0
	B = aE - 16
	m.G0 = B
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	C = R
	D = aG
	n = B
	E = aF
	goto j
k:
	aI = m.G1
	if aI == 2 {
		goto o
	}
	T = e
	F = E
	U = e
	f = n
	o = D
p:
	aS = m.G1
	if aS == 2 {
		goto q
	}
	p = e
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	q = T
	r = F
	b = U
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	s = q
	t = r
	u = o
v:
	a2 = m.G1
	Y = 0
	if base.B2i32(a2 == Y)|base.B2i32(p == Y) != 0 {
		goto w
	}
	v = s
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	G = v
	af = t
	j = u
z:
	a7 = m.G1
	if a7 != 0 {
		goto A
	}
	w = b + 80
B:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	x = G
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	y = x
	z = w
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	H = z
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	ak = y
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	d = ak
a:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		goto n
	}
	am = al
	goto l
o:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = aP
	F = aR
	U = aQ
	f = aO
	o = aN
	goto p
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = L
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	al = 0
	goto c
q:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	p = aY
	goto r
s:
	a0 = m.G0
	V = a0 - 176
	m.G0 = V
	q = -1
	r = F - 1
	b = V
	goto t
u:
	switch r {
	case 0:
	case 1:
		G = q
		af = r
		j = o
		goto z
	default:
		ak = q
		goto J
	}
	W = b + 80
	base.MemoryFill(m, W, int32(0), int32(96))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(X)
	s = b + 12
	t = b + 16
	u = W
	goto v
w:
	m.StepsLeft = c - 1
	a3 = Fn5913(m, u, t, 2, s)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		I = s
		J = t
		K = u
		L = 0
		goto b
	}
	v = a3
	goto x
y:
	if v != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 4
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		goto d
	}
	i = b + 32
	ab = aa
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i-8))))
	if ac != 0 {
		goto P
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i-6))))
	if a6 != 1 {
		goto Q
	}
	bF = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(bF)
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[39])) = v
	d = -1
	goto a
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ae
	d = ae
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[39])) = ac
	d = -1
	goto a
Q:
	ad = ab - 1
	if ad == 0 {
		goto d
	}
	i = i + 32
	ab = ad
	goto O
A:
	w = af
	goto B
C:
	m.StepsLeft = c - 1
	a9 = Fn5907(m, j, w)
	a = m.M
	c = m.StepsLeft
	ag = 1
	ba = m.G1
	if ba == ag {
		I = G
		J = w
		K = j
		L = ag
		goto b
	}
	x = a9
	goto D
E:
	if x != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + ah
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be != 0 {
		goto S
	}
	ai = 0
T:
	aj = bc&65531 | ai
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(aj)
	y = 0
	z = aj
	goto F
R:
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	d = -1
	goto a
S:
	ai = ah
	goto T
G:
	m.StepsLeft = c - 1
	bg = Fn5908(m, j, z)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = y
		J = z
		K = j
		L = 2
		goto b
	}
	H = bg
	goto H
I:
	if H == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = H
	d = -1
	goto a
K:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	goto L
M:
	m.G0 = b + 176
	al = d
	goto c
m:
	m.G0 = n + 16
	m.StepsLeft = c
	return am
}
func Fn2190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, a2, e, c, aj int32
	var Q, R, ak, a3, a4, a5, a6, a7, a8, a9, g, ba, al, am, S, h int32
	var bb, an, bc, bd, d, be, ao, x, y, bf, bg, f, bh, bi, ap, t int32
	var bj, aq, bk, bl, i, bm, T, bn, ar, as, at, bo, bp, au, av, u int32
	var U, z, aw, bq, ax, v, br, ay, bs, bt, A, bu, az, V, w, bv int32
	var B, C, W, X, D, E, bw, Y, bx, aA, by, bz, aB, F, G, H int32
	var aC, aD, aE, aF, I, J, K, L, bA, aG, Z, aa, ab, bB, bC, N int32
	var bD, bE, bF, aH, ac, ad, ae, bG, bH, O, bI, bJ, bK, aI, aJ, aK int32
	var aL, bL, bM, af, bN, bO, bP, bQ, bR, bS, aM, bT, bU, P, ag, bV int32
	var bW, bX, bY, bZ, b0, b1, ah, b2, aN, b3, b4, ai, b5, aO, b6, b7 int32
	var aP, aQ, b8, b9, ca, cb, cc, cd, aR, ce, cf, cg, ch, ci, k, l int32
	var n, o, p, q, cj, ck, cl, cm, cn, co, r, cp, cq, cr int32
	var cs, ct int64
	s = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	e = l0
	c = l1
	aj = s
	Q = s
	R = s
	ak = s
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	g = s
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	S = aj
	h = ak
l:
	bb = m.G1
	an = 0
	if base.B2i32(bb == an)|base.B2i32(g == an) != 0 {
		goto m
	}
	d = S
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	x = Q
	y = R
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	f = y
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	t = x
t:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	bl = m.G1
	if bl == 0 {
		I = e
		J = c
		K = t
		L = f
		goto b
	}
	i = t
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	v = i
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	aC = e
	aD = c
	aE = v
	aF = f
C:
	I = aC
	J = aD
	K = aE
	L = aF
b:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	aG = I
	Z = J
	aa = K
	ab = L
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	N = aG
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	aH = N
	ac = Z
	ad = aa
	ae = ab
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	O = aH
M:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	aI = O
	aJ = ac
	aK = ad
	aL = ae
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	af = aI
S:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	ci = m.G1
	if ci == 0 {
		goto V
	}
	m.StepsLeft = b
	return
g:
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
	e = aX
	c = a2
	aj = aY
	Q = aZ
	R = a0
	ak = a1
	goto h
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = a9
	goto j
k:
	al = m.G0
	am = al - 16
	m.G0 = am
	S = al
	h = am
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn1043(m, e, 17112008)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = e
		l = c
		n = S
		o = Q
		p = R
		q = 0
		goto a
	}
	d = bc
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d+8)))
	x = ao
	y = ao & 32
	goto p
q:
	if y != 0 {
		aG = e
		Z = c
		aa = x
		ab = y
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	f = bg
	goto r
s:
	if f != 0 {
		i = x
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(c) < uint32(bi) {
		goto W
	}
	ap = 4
X:
	t = ap
	goto t
W:
	ap = 2
	goto X
u:
	m.StepsLeft = b - 1
	Fn2177(m, e, d, 0, c, t, 2)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bk = m.G1
	if bk == aq {
		k = e
		l = c
		n = d
		o = t
		p = f
		q = aq
		goto a
	}
	goto v
x:
	if i&1 != 0 {
		aH = e
		ac = c
		ad = i
		ae = f
		goto K
	}
	if i&2 != 0 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(c) < uint32(bq) {
		goto Z
	}
	ax = 4
aa:
	v = ax
	goto y
Y:
	if c == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	u = Fn6055(m, f, c)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		aI = u
		aJ = c
		aK = i
		aL = f
		goto Q
	}
	U = d + 4
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(c) <= uint32(z) {
		goto d
	}
	aw = c - z
	if aw == 0 {
		goto d
	}
	base.MemoryFill(m, u+z, int32(0), aw)
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	I = u
	J = c
	K = U
	L = z
	goto b
ab:
	m.StepsLeft = b - 1
	Fn6053(m, f)
	a = m.M
	b = m.StepsLeft
	T = d + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ar = 0
	as = base.B2i32(bn&4 == ar)
	if as == ar {
		goto ac
	}
	av = as
ad:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(T))) = 8589934592
	I = av
	J = T
	K = i
	L = f
	goto b
ac:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(at-8)))
	if bo != bp {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn6053(m, at-24)
	a = m.M
	b = m.StepsLeft
	au = 0
af:
	av = au
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	au = -1
	goto af
Z:
	ax = 2
	goto aa
z:
	ay = 2
	m.StepsLeft = b - 1
	Fn2177(m, e, h, 0, c, v, ay)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = e
		l = c
		n = d
		o = v
		p = f
		q = ay
		goto a
	}
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = base.B2i32(A == 0)
	if A == 0 {
		F = bu
		G = c
		H = v
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(V) < uint32(c) {
		goto ag
	}
	w = c
ah:
	if w != 0 {
		goto ai
	}
	B = V
aj:
	if uint32(c) <= uint32(B) {
		W = c
		goto e
	}
	C = c - B
	if C == 0 {
		W = C
		goto e
	}
	base.MemoryFill(m, B+az, int32(0), C)
	W = C
e:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X == 0 {
		F = X
		G = W
		H = w
		goto c
	}
	D = d + 8
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E&2 != 0 {
		goto ak
	}
	Y = E
al:
	bx = base.B2i32(Y&4 == 0)
	if Y&4 == 0 {
		F = bx
		G = E
		H = D
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(aA-8)))
	if by != bz {
		goto am
	}
	m.StepsLeft = b - 1
	Fn6053(m, aA-24)
	a = m.M
	b = m.StepsLeft
	aB = 0
an:
	F = aB
	G = E
	H = D
c:
	cs = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ct
	aC = F
	aD = G
	aE = H
	aF = A
	goto C
ag:
	w = V
	goto ah
ai:
	if w != 0 {
		goto ao
	}
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = bv
	goto aj
ao:
	base.MemoryCopy(m, az, A, w)
	goto ap
ak:
	m.StepsLeft = b - 1
	Fn6053(m, X)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = bw
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	aB = -1
	goto an
D:
	m.G0 = h + 16
	m.StepsLeft = b
	return
F:
	bC = *(*int32)(unsafe.Add(a, _consts[54]))
	N = bC
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16914095, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = N
		l = Z
		n = d
		o = aa
		p = ab
		q = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bH = *(*int32)(unsafe.Add(a, _consts[56]))
	O = bH
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16913899, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = O
		l = ac
		n = d
		o = ad
		p = ae
		q = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bM = *(*int32)(unsafe.Add(a, _consts[39]))
	af = bM
	goto S
T:
	bO = m.G1
	if bO == 2 {
		goto aq
	}
	P = af
	ag = 16863586
ar:
	bV = m.G1
	if bV == 2 {
		goto as
	}
	ah = 0
at:
	b2 = m.G1
	aN = 0
	if base.B2i32(b2 == aN)|base.B2i32(ah == aN) != 0 {
		goto au
	}
	ai = P
av:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(ah == 1) != 0 {
		goto aw
	}
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
az:
	ch = m.G1
	if ch == 1 {
		k = af
		l = aJ
		n = d
		o = aK
		p = aL
		q = 5
		goto a
	}
	goto U
aq:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	P = bT
	ag = bU
	goto ar
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aQ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ag
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	goto az
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = b1
	goto at
au:
	m.StepsLeft = b - 1
	b3 = Fn1108(m, P, ag)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aP = P
		aQ = 0
		goto f
	}
	ai = b3
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1138(m, ai)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b6 = m.G1
	if b6 == aO {
		aP = ai
		aQ = aO
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bW, bX, bY, bZ, b0, t, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var c, d, E, aY, F, aZ, G, B, u, ca, cb, cc, cd, ce, cf, cg int32
	var f, ch, ci, a0, cj, ck, cl, W, g, cm, cn, co, a1, cp, cq, a2 int32
	var X, cr, a3, cs, ct, N, cu, a4, cv, a5, cw, at, cx, e, au, cy int32
	var cz, cA, v, cB, a6, Y, O, cC, cD, cE, P, Q, cF, Z, cG, cH int32
	var cI, cJ, cK, H, cL, cM, cN, cO, cP, cQ, w, aa, av, a7, ab, aw int32
	var cR, cS, cT, cU, cV, cW, cX, ax, cY, ac, cZ, a8, ad, c0, a9, c1 int32
	var ba, ay, az, aA, aB, c2, bb, c3, c4, C, c5, bc, R, ae, c6, c7 int32
	var c8, S, aC, c9, da, bd, db, af, dc, aD, aE, dd, be, bf, bg, ag int32
	var bh, de, aF, df, aG, bi, bj, bk, bl, bm, dg, dh, di, dj, dk, dl int32
	var I, dm, dn, do, ah, dp, ai, dq, bn, bo, aj, bp, bq, dr, br, ds int32
	var bs, ak, h, x, dt, du, T, dv, dw, dx, aH, dy, bt, bu, dz, dA int32
	var bv, bw, y, dB, al, am, U, V, dC, dD, dE, an, bx, by, bz, bA int32
	var J, bB, aI, dF, dG, D, ao, dH, dI, dJ, K, dK, L, dL, dM, aJ int32
	var dN, dO, dP, dQ, dR, aK, dS, dT, dU, ap, bC, bD, dV, dW, dX, dY int32
	var dZ, d0, d1, aL, d2, d3, d4, aq, aM, d5, bE, d6, d7, i, d8, d9 int32
	var ea, bF, eb, ec, bG, ed, bH, bI, bJ, ee, ef, eg, eh, ei, ej, aN int32
	var ek, el, em, bK, en, bL, bM, ar, eo, ep, eq, er, aO, es, aP, bN int32
	var aQ, aR, as, aS, aT, aU, aV, aW, et, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, eu, ev, aX, ew, ex, ey, j, k, l, n, o, p, q, r, s int32
	var ez, eA, eB, eC, eD, eE, z, eF, eG, eH int32
	A = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	c = l0
	d = l1
	E = l2
	aY = A
	F = A
	aZ = A
	G = A
	B = A
	u = A
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	f = A
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	W = aY
	g = aZ
o:
	cm = m.G1
	if cm == 0 {
		goto p
	}
	X = W
q:
	cr = m.G1
	a3 = 0
	if base.B2i32(cr == a3)|base.B2i32(f == a3) != 0 {
		goto r
	}
	N = X
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	at = E
u:
	cx = m.G1
	if cx == 0 {
		aQ = c
		aR = d
		as = at
		aS = N
		aT = F
		aU = G
		aV = B
		aW = u
		goto d
	}
	e = at
	au = N
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	v = au
x:
	cB = m.G1
	if cB == 0 {
		goto y
	}
	Y = F
	O = G
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	P = Y
	Q = B
B:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	ai = O
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	bo = ai
F:
	aj = P
	bp = bo
	bq = Q
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	ak = v
	h = bp
	x = bq
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	T = ak
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aH = aj
M:
	dy = m.G1
	if dy == 0 {
		bw = T
		y = aH
		goto N
	}
	bt = T
	bu = aH
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	bv = bu
Q:
	bw = bt
	y = bv
N:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	al = c
	am = d
	U = bw
	V = u
S:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	dE = m.G1
	if dE == 0 {
		goto V
	}
	by = al
	bz = am
W:
	bA = by
	J = bz
	bB = U
	aI = V
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	D = bA
	ao = bB
Z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	K = ao
ab:
	dK = m.G1
	if dK != 0 {
		goto ac
	}
	L = base.B2i32(1073741823 < uint32(D))
ad:
	dL = m.G1
	if L|dL != 0 {
		goto ae
	}
	bM = 1
	ar = D<<(uint(bM)%32) | bM
af:
	eo = m.G1
	if eo == 0 {
		goto ag
	}
ah:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
	aO = ar
aj:
	es = m.G1
	if es == 0 {
		goto ak
	}
	bN = J
al:
	aQ = aO
	aR = bN
	as = e
	aS = K
	aT = y
	aU = h
	aV = x
	aW = L
d:
	et = m.G1
	if et == 0 {
		goto am
	}
	bO = aQ
	bP = aR
	bQ = as
	bR = aS
	bS = aT
	bT = aU
	bU = aV
	bV = aW
an:
	eu = m.G1
	if eu == 0 {
		goto ao
	}
	aX = bO
ap:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	ey = m.G1
	if ey == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = b1
	d = b9
	E = b2
	aY = b3
	F = b4
	aZ = b5
	G = b6
	B = b7
	u = b8
	goto k
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = s
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 36
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto m
n:
	ci = m.G0
	a0 = ci - 16
	m.G0 = a0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	cl = Fn4896(m, ck)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(cl != 0)
	g = a0
	goto o
p:
	if W != 0 {
		e = E
		au = W
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	m.StepsLeft = b - 1
	a1 = Fn4907(m, co)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto at
	}
	a2 = 0
au:
	X = a2
	goto q
at:
	cp = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	a2 = cq
	goto au
r:
	m.StepsLeft = b - 1
	cs = Fn4347(m, X)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = c
		k = d
		l = E
		n = X
		o = F
		p = G
		q = B
		r = u
		s = 0
		goto a
	}
	N = cs
	goto s
t:
	a4 = 0
	m.StepsLeft = b - 1
	cv = Fn869(m, E, N, c, d, a4, a4)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cw = m.G1
	if cw == a5 {
		j = c
		k = d
		l = E
		n = N
		o = F
		p = G
		q = B
		r = u
		s = a5
		goto a
	}
	at = cv
	goto u
w:
	m.StepsLeft = b - 1
	cz = Fn1043(m, e, 17112008)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		j = c
		k = d
		l = e
		n = au
		o = F
		p = G
		q = B
		r = u
		s = 2
		goto a
	}
	v = cz
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Y = base.B2i32(a6 == 2)
	O = a6
	goto z
A:
	if Y != 0 {
		aj = Y
		bp = O
		bq = B
		goto G
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	P = cE
	Q = cD
	goto B
C:
	Z = 0
	cG = m.G1
	if cG == 2 {
		goto av
	}
	w = O
	aa = P
	av = Q
	a7 = Z
	ab = Z
	aw = Z
aw:
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	ax = Z
ay:
	cY = m.G1
	if cY != 0 {
		goto az
	}
	ac = base.B2i32(w == 0)
aA:
	cZ = m.G1
	if cZ == 0 {
		goto aB
	}
	aA = ac
	aB = ab
aC:
	c2 = m.G1
	bb = 0
	if base.B2i32(c2 == bb)|base.B2i32(ax == bb) != 0 {
		goto aD
	}
	C = w
aE:
	c5 = m.G1
	if c5 == 0 {
		goto aF
	}
	R = aA
	ae = aB
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	S = ae
	aC = aw
aI:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ax == 1) != 0 {
		goto aJ
	}
	af = R
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
	aD = af
	aE = S
e:
	dd = m.G1
	if dd != 0 {
		goto aM
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be == 0 {
		goto aN
	}
	bf = be
	bg = C + 4
aO:
	ag = bf
	bh = bg
aP:
	de = m.G1
	if de == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dp = m.G1
	if dp == 1 {
		j = c
		k = d
		l = e
		n = v
		o = P
		p = O
		q = Q
		r = u
		s = 3
		goto a
	}
	ai = ah
	goto D
av:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	cM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(H)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = cL
	aa = cQ
	av = cM
	a7 = cN
	ab = cO
	aw = cP
	goto aw
f:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bm
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bl
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 24
	ah = 0
	goto b
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ax = cX
	goto ay
az:
	ac = a7
	goto aA
aB:
	if ac != 0 {
		ay = ac
		az = ab
		goto c
	}
	a8 = w & 3
	if a8 != 0 {
		ay = a8
		az = ab
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	c0 = base.B2i32(ad&31 != 5)
	if ad&31 != 5 {
		ay = c0
		az = ad
		goto c
	}
	a9 = w + 12
	if ad&8192 != 0 {
		goto aR
	}
	ba = a9
aS:
	ag = ba
	bh = w + 8
	goto aP
c:
	aA = ay
	aB = az
	goto aC
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = c1
	goto aS
aD:
	m.StepsLeft = b - 1
	c3 = Fn1043(m, w, 17112008)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bi = w
		bj = aA
		bk = aB
		bl = aw
		bm = 0
		goto f
	}
	C = c3
	goto aE
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(C+12)))
	R = bc
	ae = base.B2i32(bc == 2)
	goto aG
aH:
	if ae != 0 {
		aD = R
		aE = ae
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	S = c8
	aC = c7
	goto aI
aJ:
	m.StepsLeft = b - 1
	da = Fn2181(m, R, S, aC)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		bi = C
		bj = R
		bk = S
		bl = aC
		bm = bd
		goto f
	}
	af = da
	goto aK
aL:
	if af != 0 {
		aD = af
		aE = S
		goto e
	}
	ah = 0
	goto b
aM:
	bf = aD
	bg = aE
	goto aO
aN:
	ah = 0
	goto b
aQ:
	aF = 0
	if ag == aF {
		aG = aF
		goto g
	}
	if uint32(aa) < uint32(ag) {
		aG = aF
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	aG = base.B2i32(uint32(aa+av) <= uint32(ag+df))
g:
	ah = aG
	goto b
E:
	bn = base.B2i32(ai == 0)
	if ai == 0 {
		bO = c
		bP = d
		bQ = e
		bR = v
		bS = P
		bT = bn
		bU = Q
		bV = u
		goto an
	}
	bo = bn
	goto F
H:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br != 0 {
		goto aT
	}
	bs = 0
aU:
	ak = base.B2i32(c <= 0)
	h = bs
	x = br
	goto I
aT:
	ds = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bs = ds
	goto aU
J:
	if ak != 0 {
		bt = ak
		bu = aj
		goto O
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	T = du
	goto K
L:
	m.StepsLeft = b - 1
	dw = Fn4335(m, T)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = c
		k = d
		l = e
		n = T
		o = aj
		p = h
		q = x
		r = u
		s = 4
		goto a
	}
	aH = dw
	goto M
P:
	dA = *(*int32)(unsafe.Add(a, _consts[57]))
	bv = dA
	goto Q
R:
	al = c - 1
	am = d + 4
	U = g + 12
	V = g + 8
	goto S
T:
	m.StepsLeft = b - 1
	Fn2240(m, y, h, al, am, U, V)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = al
		k = am
		l = e
		n = U
		o = y
		p = h
		q = x
		r = V
		s = 5
		goto a
	}
	goto U
V:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = base.B2i32(an == 0)
	if an == 0 {
		aQ = bx
		aR = an
		as = e
		aS = U
		aT = y
		aU = h
		aV = x
		aW = V
		goto d
	}
	by = bx
	bz = an
	goto W
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = dG
	ao = g + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	dI = Fn2239(m, x, h, y, ao)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		j = D
		k = J
		l = e
		n = ao
		o = y
		p = h
		q = x
		r = aI
		s = 6
		goto a
	}
	K = dI
	goto ab
ac:
	L = aI
	goto ad
ae:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 7) != 0 {
		goto aV
	}
	bL = D
aW:
	ar = bL
	goto af
aV:
	aJ = 0
	dN = m.G1
	if dN == 2 {
		goto aX
	}
	ap = D
	bC = aJ
	bD = aJ
aY:
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	aL = aJ
a0:
	d2 = m.G1
	if d2 == 0 {
		goto a1
	}
	aq = bC
	aM = bD
a2:
	d5 = m.G1
	bE = 0
	if base.B2i32(d5 == bE)|base.B2i32(aL == bE) != 0 {
		goto a3
	}
	i = aq
a4:
	d8 = m.G1
	if d8 == 0 {
		goto a5
	}
a6:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aL == 1) != 0 {
		goto a7
	}
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = m.G1
	if en == 1 {
		j = D
		k = J
		l = e
		n = K
		o = y
		p = h
		q = x
		r = L
		s = 7
		goto a
	}
	bL = bK
	goto aW
aX:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aK)))
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ap = dS
	bC = dU
	bD = dT
	goto aY
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bJ
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ap
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bK = 0
	goto h
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aL = d1
	goto a0
a1:
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	d4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = d4
	aM = d3
	goto a2
a3:
	m.StepsLeft = b - 1
	d6 = Fn1440(m, aq, aM, 10, 20)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bI = aq
		bJ = 0
		goto i
	}
	i = d6
	goto a4
a5:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d9&-253953 | 57344
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4765(m, i)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eb = m.G1
	if eb == bF {
		bI = i
		bJ = bF
		goto i
	}
	goto a8
a9:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if bG&16384 != 0 {
		goto ba
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ap
	bH = 1
bb:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bH
	bK = i
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(i))) = bG&-229377 | 32768
	bH = ap
	goto bb
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	goto ah
ai:
	m.StepsLeft = b - 1
	eq = Fn5058(m, 2, g)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = ar
		k = J
		l = e
		n = K
		o = y
		p = h
		q = x
		r = L
		s = 8
		goto a
	}
	aO = eq
	goto aj
ak:
	aP = J - 1
	if aP != 0 {
		bA = aO
		J = aP
		bB = K
		aI = L
		goto X
	}
	bN = aP
	goto al
am:
	m.G0 = g + 16
	m.StepsLeft = b
	return as
ao:
	ev = *(*int32)(unsafe.Add(a, _consts[58]))
	aX = ev
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, aX, 16915089, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		j = aX
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = bV
		s = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, aE, d int32
	var o, p, k, c, H, I, J, aF, aG, aH, aI, aJ, aK, aL, w, aM int32
	var aN, q, K, L, N, O, P, Q, aO, R, S, x, T, U, V, e int32
	var aP, h, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var W, X, r, s, a4, a5, a6, a7, Y, a8, a9, y, z, t, u, v int32
	var ba, Z, bb, bc, l, bd, A, aa, B, ab, be, C, ac, ad, f, bf int32
	var i, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, D int32
	var ae, af, ag, ah, bu, ai, E, aj, ak, F, bv, bw, bx, G, al, am int32
	var by, an, bz, bA, ao, ap, aq, ar, bB, bC, bD, bE, bF, bG, j, bH int32
	var bI, bJ int32
	n = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	o = l1
	p = l2
	k = l3
	c = l4
	H = n
	I = n
	J = n
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	w = n
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	z = p
	t = H
	u = I
	v = J
j:
	ba = m.G1
	Z = 0
	if base.B2i32(ba == Z)|base.B2i32(w == Z) != 0 {
		goto k
	}
	l = t
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	B = o
	ab = u
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	G = B
	al = l
	am = ab
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
a:
	bA = m.G1
	if bA == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 32
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ax
	o = aE
	p = ay
	k = az
	c = aA
	H = aB
	I = aC
	J = aD
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto h
i:
	aN = m.G0
	q = aN - 16
	m.G0 = q
	if c == 0 {
		r = d
		goto c
	}
	K = c & 7
	if K == 0 {
		goto t
	}
	L = K
	N = d
	O = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O - P
	aO = *(*int32)(unsafe.Add(a, uint32(N+8)))
	R = *(*int32)(unsafe.Add(a, uint32(aO+112)))
	S = L - P
	if S != 0 {
		L = S
		N = R
		O = Q
		goto u
	}
	x = R
	T = Q
v:
	if uint32(c) < 8 {
		r = x
		goto c
	}
	U = x
	V = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 8
	aP = *(*int32)(unsafe.Add(a, uint32(U+e)))
	h = 112
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+h)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+e)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+h)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+h)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+e)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+h)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+e)))
	W = *(*int32)(unsafe.Add(a, uint32(a3+h)))
	X = V - e
	if X != 0 {
		U = W
		V = X
		goto w
	}
	r = W
c:
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s+116)))
	if a4 != r {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	if a5&64 == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s+148)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if a6-a7 == k {
		Y = 3
		goto x
	}
d:
	Y = 1
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c<<(uint(y)%32) | y
	*(*int32)(unsafe.Add(a, uint32(q))) = k<<(uint(y)%32) + 5
	z = a9 >> 15
	t = Y
	u = a8
	v = q
	goto j
t:
	x = d
	T = c
	goto v
k:
	m.StepsLeft = b - 1
	bb = Fn2247(m, d, z, u, t, 2, v)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ao = o
		ap = t
		aq = u
		ar = 0
		goto b
	}
	l = bb
	goto l
m:
	A = o + 12
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = l
	B = base.B2i32(c <= 0)
	ab = A
	goto n
o:
	if B != 0 {
		goto a
	}
	C = c & 7
	if 8 <= uint32(c) {
		goto y
	}
	af = d
z:
	ag = af
	ah = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(bu+112)))
	E = ah - 1
	if E != 0 {
		ag = ai
		ah = E
		goto A
	}
	aj = ai
	ak = E
B:
	F = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(F+104)))
	bw = *(*int32)(unsafe.Add(a, uint32(F+148)))
	bx = *(*int32)(unsafe.Add(a, uint32(bv+(bw-k)<<2)))
	G = bx
	al = F
	am = ak
	goto p
y:
	ac = c & 2147483640
	ad = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 8
	bf = *(*int32)(unsafe.Add(a, uint32(ad+f)))
	i = 112
	bg = *(*int32)(unsafe.Add(a, uint32(bf+i)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+f)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+i)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+f)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+f)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+i)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+f)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+f)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+i)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+f)))
	D = *(*int32)(unsafe.Add(a, uint32(bt+i)))
	ae = ac - f
	if ae != 0 {
		ac = ae
		ad = D
		goto C
	}
	if C == 0 {
		aj = D
		ak = C
		goto B
	}
	af = D
	goto z
q:
	m.StepsLeft = b - 1
	Fn2258(m, d, c, G, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bz = m.G1
	if bz == an {
		ao = G
		ap = al
		aq = am
		ar = an
		goto b
	}
	goto a
r:
	m.G0 = v + 16
	goto s
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, aE, d int32
	var o, p, k, c, I, J, K, aF, aG, aH, aI, aJ, aK, aL, w, aM int32
	var aN, q, L, N, O, P, Q, R, aO, S, T, x, U, V, W, e int32
	var aP, h, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var X, Y, r, s, a4, a5, a6, a7, Z, a8, a9, y, z, t, u, v int32
	var ba, aa, bb, bc, l, bd, A, ab, B, ac, be, C, ad, ae, f, bf int32
	var i, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, D int32
	var af, ag, ah, ai, bu, aj, E, ak, al, F, bv, bw, bx, G, am, an int32
	var by, H, bz, bA, ao, ap, aq, ar, bB, bC, bD, bE, bF, bG, j, bH int32
	var bI, bJ int32
	n = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	o = l1
	p = l2
	k = l3
	c = l4
	I = n
	J = n
	K = n
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	w = n
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	z = p
	t = I
	u = J
	v = K
j:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(w == aa) != 0 {
		goto k
	}
	l = t
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	B = o
	ac = u
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	G = B
	am = l
	an = ac
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
a:
	bA = m.G1
	if bA == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 32
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ax
	o = aE
	p = ay
	k = az
	c = aA
	I = aB
	J = aC
	K = aD
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto h
i:
	aN = m.G0
	q = aN - 16
	m.G0 = q
	if c == 0 {
		r = d
		goto c
	}
	L = c & 7
	if L == 0 {
		goto t
	}
	N = L
	O = d
	P = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P - Q
	aO = *(*int32)(unsafe.Add(a, uint32(O+8)))
	S = *(*int32)(unsafe.Add(a, uint32(aO+112)))
	T = N - Q
	if T != 0 {
		N = T
		O = S
		P = R
		goto u
	}
	x = S
	U = R
v:
	if uint32(c) < 8 {
		r = x
		goto c
	}
	V = x
	W = U
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 8
	aP = *(*int32)(unsafe.Add(a, uint32(V+e)))
	h = 112
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+h)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+e)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+h)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+h)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+e)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+h)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+e)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+e)))
	X = *(*int32)(unsafe.Add(a, uint32(a3+h)))
	Y = W - e
	if Y != 0 {
		V = X
		W = Y
		goto w
	}
	r = X
c:
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s+116)))
	if a4 != r {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	if a5&64 == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s+148)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if a6-a7 == k {
		Z = 4
		goto x
	}
d:
	Z = 2
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c<<(uint(y)%32) | y
	*(*int32)(unsafe.Add(a, uint32(q))) = k<<(uint(y)%32) + 5
	z = a9 >> 15
	t = Z
	u = a8
	v = q
	goto j
t:
	x = d
	U = c
	goto v
k:
	m.StepsLeft = b - 1
	bb = Fn2247(m, d, z, u, t, 2, v)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ao = o
		ap = t
		aq = u
		ar = 0
		goto b
	}
	l = bb
	goto l
m:
	A = o + 12
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = l
	B = base.B2i32(c <= 0)
	ac = A
	goto n
o:
	if B != 0 {
		goto a
	}
	C = c & 7
	if 8 <= uint32(c) {
		goto y
	}
	ag = d
z:
	ah = ag
	ai = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(bu+112)))
	E = ai - 1
	if E != 0 {
		ah = aj
		ai = E
		goto A
	}
	ak = aj
	al = E
B:
	F = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(F+104)))
	bw = *(*int32)(unsafe.Add(a, uint32(F+148)))
	bx = *(*int32)(unsafe.Add(a, uint32(bv+(bw-k)<<2)))
	G = bx
	am = F
	an = al
	goto p
y:
	ad = c & 2147483640
	ae = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 8
	bf = *(*int32)(unsafe.Add(a, uint32(ae+f)))
	i = 112
	bg = *(*int32)(unsafe.Add(a, uint32(bf+i)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+f)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+i)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+f)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+f)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+i)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+f)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+f)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+i)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+f)))
	D = *(*int32)(unsafe.Add(a, uint32(bt+i)))
	af = ad - f
	if af != 0 {
		ad = af
		ae = D
		goto C
	}
	if C == 0 {
		ak = D
		al = C
		goto B
	}
	ag = D
	goto z
q:
	H = 1
	m.StepsLeft = b - 1
	Fn2258(m, d, c, G, H)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == H {
		ao = G
		ap = am
		aq = an
		ar = H
		goto b
	}
	goto a
r:
	m.G0 = v + 16
	goto s
}
func Fn2379(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bJ, bK, bL, bM, bN, al, bO, bP, bQ, L, e, aT, bR, bS, bT int32
	var bU, bV, bW, bX, w, bY, bZ, aU, b0, aV, aW, x, b1, b2, b3, b4 int32
	var b5, b6, q, b7, b8, N, O, b9, aX, aY, ca, cb, cc, P, r, cd int32
	var am, ce, cf, cg, ch, ci, an, cj, ck, cl, Q, aZ, a0, cm, cn, co int32
	var cp, cq, cr, cs, ao, ct, cu, ap, y, aq, cv, a1, cw, cx, ar, cy int32
	var cz, as, cA, cB, a2, cC, cD, a3, a4, cE, cF, cG, cH, cI, cJ, at int32
	var cK, cL, cM, a5, cN, cO, cP, cQ, cR, cS, cT, R, cU, cV, cW, cX int32
	var S, T, a6, i, cY, cZ, c0, c1, c2, c3, c4, s, c5, c6, a7, j int32
	var c7, a8, au, c8, c9, da, db, dc, av, dd, de, df, U, V, z, dg int32
	var dh, di, dj, dk, dl, dm, h, dn, a9, aw, do, dp, W, dq, dr, ba int32
	var ds, c, dt, du, A, dv, bb, dw, dx, dy, bc, t, dz, dA, ax, dB int32
	var bd, be, X, dC, dD, dE, Y, dF, B, ay, dG, dH, dI, C, dJ, dK int32
	var az, dL, dM, dN, aA, dO, bf, bg, bh, dP, dQ, dR, bi, Z, dS, k int32
	var l, n, o, dT, dU, dV, dW, dX, dY, aB, dZ, d0, d1, bj, d2, aa int32
	var d3, aC, d4, d5, d6, d7, d8, aD, d9, ea, eb, f, bk, aE, ec, ed int32
	var ee, ef, eg, eh, ei, aF, ej, ek, bl, bm, el, aG, aH, em, bn, aI int32
	var en, eo, p, ep, aJ, eq, er, es, et, bo, eu, bp, bq, ev, br, bs int32
	var bt, ew, ex, ey, ez, eA, eB, aK, eC, eD, eE, aL, bu, eF, aM, eG int32
	var eH, eI, eJ, bv, bw, eK, eL, bx, by, bz, ab, d, eM, bA, bB, eN int32
	var eO, eP, ac, u, eQ, bC, eR, eS, eT, eU, eV, aN, eW, eX, eY, D int32
	var aO, bD, eZ, e0, e1, e2, e3, e4, e5, bE, e6, E, e7, bF, bG, e8 int32
	var e9, ad, fa, bH, fb, fc, ae, fd, fe, ff, fg, fh, fi, aP, fj, fk int32
	var fl, aQ, fm, af, fn, fo, ag, fp, fq, fr, bI, fs, F, v, G, ft int32
	var aR, fu, fv, fw, fx, H, I, J, K, fy, fz, fA, fB, fC, fD, ah int32
	var fE, fF, fG, fH, fI, fJ, fK, ai, aj, ak, fL, fM, fN, fO, fP, fQ int32
	var aS, fR, fS, fT int32
	_, _, _ = ca, cB, fv
	g = 0
	bJ = m.G1
	if bJ == 2 {
		goto r
	}
	L = l0
	e = l1
	aT = g
s:
	bR = m.G1
	if bR == 2 {
		goto t
	}
	w = g
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	aV = g
	aW = g
	x = aT
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	N = L
	O = e
y:
	b9 = m.G1
	aX = 0
	if base.B2i32(b9 == aX)|base.B2i32(w == aX) != 0 {
		goto z
	}
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	P = N
	r = O
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 1) != 0 {
		goto D
	}
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(w == 2) != 0 {
		goto F
	}
G:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(w == 3) != 0 {
		goto H
	}
I:
	fK = m.G1
	if fK == 0 {
		goto J
	}
	m.StepsLeft = b
	return
r:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(al)))
	bP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	L = bO
	e = bP
	aT = bQ
	goto s
d:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ak
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ai
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = x
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	m.StepsLeft = b
	return
t:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	w = bX
	goto u
v:
	bZ = m.G0
	aU = bZ - 16
	m.G0 = aU
	b0 = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = 1
	aW = base.B2i32(b0 == e)
	x = aU
	goto w
x:
	if aW != 0 {
		q = aV
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if e == b2 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if e == b3 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e == b4 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if e == b5 {
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if b6 != e {
		P = L
		r = e
		goto C
	}
	q = 11
b:
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(q)
	b7 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	N = b8
	O = x + 15
	goto y
K:
	q = 3
	goto b
L:
	q = 5
	goto b
M:
	q = 7
	goto b
N:
	q = 9
	goto b
z:
	aY = 1
	m.StepsLeft = b - 1
	ca = Fn4020(m, N, O, aY)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aY {
		ai = N
		aj = O
		ak = 0
		goto d
	}
	goto A
B:
	m.G0 = x + 16
	m.StepsLeft = b
	return
D:
	am = 0
	ce = m.G1
	if ce == 2 {
		goto O
	}
	Q = r
	aZ = am
	a0 = am
P:
	cm = m.G1
	if cm == 2 {
		goto Q
	}
	ao = am
R:
	ct = m.G1
	if ct == 0 {
		goto S
	}
	y = aZ
	aq = a0
T:
	cv = m.G1
	a1 = 0
	if base.B2i32(cv == a1)|base.B2i32(ao == a1) != 0 {
		goto U
	}
	ar = Q
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	as = ar
X:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ao == 1) != 0 {
		goto Y
	}
Z:
	cD = m.G1
	if cD == 0 {
		goto aa
	}
k:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		ai = P
		aj = r
		ak = a5
		goto d
	}
	goto E
O:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(an)))
	ck = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Q = cj
	aZ = cl
	a0 = ck
	goto P
l:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a4
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a3
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto k
Q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ao = cs
	goto R
S:
	cu = m.G0
	ap = cu - 272
	m.G0 = ap
	y = ap
	aq = ap + 16
	goto T
U:
	m.StepsLeft = b - 1
	cw = Fn1541(m, aq, 256, Q)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		a3 = Q
		a4 = 0
		goto l
	}
	ar = cw
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	cz = *(*int32)(unsafe.Add(a, _consts[26]))
	as = cz
	goto X
Y:
	m.StepsLeft = b - 1
	cB = Fn6012(m, as, 16926325, y)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cC = m.G1
	if cC == a2 {
		a3 = as
		a4 = a2
		goto l
	}
	goto Z
aa:
	m.G0 = y + 272
	goto k
F:
	cP = m.G1
	if cP == 2 {
		goto ab
	}
	S = g
	T = r
	a6 = g
	i = g
ac:
	cY = m.G1
	if cY == 2 {
		goto ad
	}
	s = g
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	j = a6
ag:
	c7 = m.G1
	a8 = 0
	if base.B2i32(c7 == a8)|base.B2i32(s == a8) != 0 {
		goto ah
	}
	aa = T
ai:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(s == 1) != 0 {
		goto aj
	}
	aM = aa
ak:
	eG = m.G1
	if eG == 0 {
		goto al
	}
	ab = S
	d = aM
am:
	eM = m.G1
	if eM == 0 {
		goto an
	}
	ac = ab
	u = i
ao:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(s == 2) != 0 {
		goto ap
	}
	af = ac
aq:
	fn = m.G1
	if fn == 0 {
		goto ar
	}
	ag = af
as:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(s == 3) != 0 {
		goto at
	}
	bI = d
au:
	fs = m.G1
	if fs == 0 {
		goto m
	}
	F = ag
	v = bI
	G = u
e:
	ft = m.G1
	if ft != 0 {
		goto av
	}
	aR = j + 8
aw:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(s == 4) != 0 {
		goto ax
	}
m:
	fx = m.G1
	if fx == 0 {
		goto ay
	}
n:
	fH = m.G1
	if fH == 1 {
		ai = P
		aj = r
		ak = 2
		goto d
	}
	goto G
ab:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = cX
	T = cU
	a6 = cV
	i = cW
	goto ac
c:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = K
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = J
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto n
ad:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	s = c4
	goto ae
af:
	c6 = m.G0
	a7 = c6 - 16
	m.G0 = a7
	j = a7
	goto ag
ah:
	au = 0
	c8 = m.G1
	if c8 == 2 {
		goto az
	}
	U = T
	V = au
	z = au
aA:
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	h = au
aC:
	dn = m.G1
	a9 = 0
	if base.B2i32(dn == a9)|base.B2i32(h == a9) != 0 {
		goto aD
	}
	W = U
aE:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(h == 1) != 0 {
		goto aF
	}
	c = W
aG:
	dt = m.G1
	if dt == 0 {
		goto aH
	}
	A = V
aI:
	dv = m.G1
	if A != 0 {
		goto aJ
	}
	bb = 1
aK:
	if bb != 0 {
		goto aL
	}
	t = A
aM:
	dz = m.G1
	if dz == 0 {
		goto aN
	}
	ax = z
aO:
	dB = m.G1
	if dB|ax == 0 {
		goto aP
	}
	X = ax
aQ:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto aR
	}
	Y = t
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	B = Y
	ay = X
aU:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto aV
	}
	C = ay
aW:
	dJ = m.G1
	if dJ == 0 {
		goto aX
	}
	az = B
aY:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 5) != 0 {
		goto aZ
	}
	aA = az
a0:
	dO = m.G1
	if aA != 0 {
		goto a1
	}
	bf = 1
a2:
	if bf == 0 {
		Z = c
		goto f
	}
	bg = aA
	bh = C
a3:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 6) != 0 {
		goto a4
	}
	bi = c
a5:
	Z = bi
f:
	dS = m.G1
	if dS == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d2 = m.G1
	if d2 == 1 {
		H = S
		I = T
		J = i
		K = 0
		goto c
	}
	aa = bj
	goto ai
az:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	de = *(*int32)(unsafe.Add(a, uint32(av)+8))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	U = dd
	V = df
	z = de
	goto aA
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = k
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = n
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bj = 0
	goto o
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	h = dm
	goto aC
aD:
	aw = 0
	m.StepsLeft = b - 1
	do = Fn5004(m, U, 2801, aw, aw)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		k = U
		l = V
		n = z
		o = aw
		goto a
	}
	W = do
	goto aE
aF:
	m.StepsLeft = b - 1
	dr = Fn4036(m, W)
	a = m.M
	b = m.StepsLeft
	ba = 1
	ds = m.G1
	if ds == ba {
		k = W
		l = V
		n = z
		o = ba
		goto a
	}
	c = dr
	goto aG
aH:
	m.StepsLeft = b - 1
	du = Fn650(m)
	a = m.M
	b = m.StepsLeft
	A = du
	goto aI
aJ:
	bb = dv
	goto aK
aL:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 2) != 0 {
		goto a7
	}
	bc = A
a8:
	t = bc
	goto aM
a7:
	m.StepsLeft = b - 1
	dx = Fn646(m)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = c
		l = A
		n = z
		o = 2
		goto a
	}
	bc = dx
	goto a8
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ax = base.B2i32(dA != 1)
	goto aO
aP:
	m.StepsLeft = b - 1
	bd = Fn601(m, t)
	a = m.M
	b = m.StepsLeft
	be = base.B2i32(bd == 0)
	if bd == 0 {
		B = t
		ay = be
		goto aU
	}
	X = be
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn3995(m, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = c
		l = t
		n = X
		o = 3
		goto a
	}
	Y = dD
	goto aS
aT:
	if Y == 0 {
		bg = Y
		bh = X
		goto a3
	}
	Z = c
	goto f
aV:
	m.StepsLeft = b - 1
	dH = Fn606(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = c
		l = B
		n = ay
		o = 4
		goto a
	}
	C = dH
	goto aW
aX:
	dK = base.B2i32(B == C)
	if B == C {
		Z = c
		goto f
	}
	az = dK
	goto aY
aZ:
	m.StepsLeft = b - 1
	dM = Fn3995(m, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = c
		l = az
		n = C
		o = 5
		goto a
	}
	aA = dM
	goto a0
a1:
	bf = dO
	goto a2
a4:
	m.StepsLeft = b - 1
	dQ = Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		k = c
		l = bg
		n = bh
		o = 6
		goto a
	}
	bi = dQ
	goto a5
a6:
	bj = Z
	goto o
aj:
	aC = 0
	d4 = m.G1
	if d4 == 2 {
		goto a9
	}
	f = aa
	bk = aC
	aE = aC
ba:
	ec = m.G1
	if ec == 2 {
		goto bb
	}
	aF = aC
bc:
	ej = m.G1
	if ej == 0 {
		goto bd
	}
	aH = bk
be:
	em = m.G1
	bn = 0
	if base.B2i32(em == bn)|base.B2i32(aF == bn) != 0 {
		goto bf
	}
	p = aH
bg:
	ep = m.G1
	if ep != 0 {
		goto bh
	}
	aJ = base.B2i32(p == 0)
bi:
	eq = m.G1
	if eq == 0 {
		goto bj
	}
bk:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aF == 1) != 0 {
		goto bl
	}
	bp = p
bm:
	bq = bp
bn:
	ev = m.G1
	if ev == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = 1
	eF = m.G1
	if eF == bu {
		H = S
		I = aa
		J = i
		K = bu
		goto c
	}
	aM = aL
	goto ak
a9:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f = d9
	bk = eb
	aE = ea
	goto ba
p:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bt
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bs
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	aL = 0
	goto g
bb:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aF = ei
	goto bc
bd:
	ek = base.B2i32(f == 0)
	if f == 0 {
		aG = ek
		goto h
	}
	bl = f & 3
	if bl != 0 {
		aG = bl
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	el = base.B2i32(bm&31 != 5)
	if bm&31 != 5 {
		aG = el
		goto h
	}
	aL = f
	goto g
h:
	aH = aG
	goto be
bf:
	aI = 0
	m.StepsLeft = b - 1
	en = Fn5050(m, f, 3361, aI, aI)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		br = aH
		bs = aE
		bt = aI
		goto p
	}
	p = en
	goto bg
bh:
	aJ = aE
	goto bi
bj:
	if aJ != 0 {
		goto q
	}
	if p&3 != 0 {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if er&31 == 5 {
		bq = p
		goto bn
	}
q:
	goto bk
bl:
	m.StepsLeft = b - 1
	et = Fn2822(m, f)
	a = m.M
	b = m.StepsLeft
	bo = 1
	eu = m.G1
	if eu == bo {
		br = p
		bs = aJ
		bt = bo
		goto p
	}
	bp = et
	goto bm
bo:
	aL = bq
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM
	eH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eH
	eI = *(*int32)(unsafe.Add(a, _consts[29]))
	if eI != 0 {
		goto bp
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(eJ+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+20)))
	if bw == eL {
		goto bq
	}
	bx = bw + 188
br:
	by = bx
bs:
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ab = base.B2i32(bz == 0)
	d = bz
	goto am
bp:
	by = 17860516
	goto bs
bq:
	bx = 17860516
	goto br
an:
	if ab != 0 {
		F = ab
		v = d
		G = i
		goto e
	}
	bA = d & 3
	if bA != 0 {
		F = bA
		v = d
		G = i
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	eN = base.B2i32(bB&31 != 11)
	if bB&31 != 11 {
		F = eN
		v = d
		G = i
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, _consts[50]))
	eP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = eP
	u = eO
	goto ao
ap:
	bC = 0
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	D = ac
	aO = u
	bD = bC
bu:
	eZ = m.G1
	if eZ == 2 {
		goto bv
	}
	bE = bC
bw:
	e6 = m.G1
	if e6 == 0 {
		goto bx
	}
	E = bD
by:
	e7 = m.G1
	bF = 0
	if base.B2i32(e7 == bF)|base.B2i32(bE == bF) != 0 {
		goto bz
	}
	ad = D
bA:
	fa = m.G1
	if fa == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fm = m.G1
	if fm == 1 {
		H = ac
		I = d
		J = u
		K = 2
		goto c
	}
	af = aQ
	goto aq
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(aN)))
	eX = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	D = eW
	aO = eX
	bD = eY
	goto bu
bC:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bG
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = E
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	aQ = 0
	goto i
bv:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bE = e5
	goto bw
bx:
	if D != 0 {
		E = 0
		goto by
	}
	aQ = 1
	goto i
bz:
	bG = 0
	m.StepsLeft = b - 1
	e8 = Fn4915(m, D, aO, bG)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bC
	}
	ad = e8
	goto bA
bB:
	if ad == 0 {
		ae = E
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if bH == 0 {
		ae = E
		goto j
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if fb&15 == 7 {
		ae = E
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(uint32(fc)>>18) & 1
j:
	aQ = ae
	goto i
ar:
	fo = base.B2i32(af == 0)
	if af == 0 {
		F = fo
		v = d
		G = u
		goto e
	}
	ag = j + 8
	goto as
at:
	m.StepsLeft = b - 1
	fq = Fn1948(m, 2, ag, d)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		H = ag
		I = d
		J = u
		K = 3
		goto c
	}
	bI = fq
	goto au
av:
	aR = F
	goto aw
ax:
	m.StepsLeft = b - 1
	fv = Fn1947(m, v, 2, aR)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		H = aR
		I = v
		J = G
		K = 4
		goto c
	}
	goto m
ay:
	m.G0 = j + 16
	goto n
H:
	m.StepsLeft = b - 1
	Fn1035(m, 16794428, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ai = P
		aj = r
		ak = 3
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, aJ, l, g int32
	var f, aa, ab, ac, A, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, L int32
	var aT, aU, B, o, b, aV, ad, aW, aX, N, aY, O, aZ, P, ae, af int32
	var a0, C, Q, a1, a2, ag, a3, ah, ai, d, D, a4, a5, a6, h, E int32
	var a7, a8, a9, R, ba, S, bb, T, aj, ak, bc, F, U, bd, be, bf int32
	var al, am, e, an, bg, ao, ap, aq, z, i, ar, V, bh, as, bi, bj int32
	var G, H, I, J, K, bk, bl, bm, at, bn, au, av, aw, j, q, W int32
	var bo, bp, bq, X, Y, Z, ax, br, bs, bt, bu, r, s, t, u, v int32
	var w, x, bv, bw, bx, by, bz, bA, p, bB, bC, bD int32
	_ = bs
	y = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	l = l0
	g = l1
	f = l2
	aa = y
	ab = y
	ac = y
	A = y
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	n = y
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	B = aa
	o = ab
	b = ac
i:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(n == ad) != 0 {
		goto j
	}
	N = B
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	O = base.B2i32(N == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = O
	Q = A
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	ah = l
q:
	ai = ah
	d = C
	D = Q
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	h = ai
	E = o
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	R = E
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	S = base.B2i32(R == 0)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = S
	U = D
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	al = h
B:
	am = al
	e = F
	an = U
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	G = am
	H = g
	I = f
	J = d
	K = an
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	at = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	X = G
	Y = at
	Z = I
	ax = J
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 5) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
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
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aD
	g = aJ
	f = aE
	aa = aF
	ab = aG
	ac = aH
	A = aI
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = aQ
	goto g
h:
	aS = m.G0
	L = aS - 16
	m.G0 = L
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	B = L + 8
	o = aU
	b = L
	goto i
j:
	m.StepsLeft = c - 1
	aW = Fn3944(m, o, l, B)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = g
		t = f
		u = B
		v = o
		w = A
		x = 0
		goto a
	}
	N = aW
	goto k
l:
	O = N
	goto m
n:
	if O == 0 {
		goto M
	}
	af = A
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = a0
	Q = af
	goto o
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = base.B2i32(0 <= P)
	if 0 <= P {
		ai = l
		d = P
		D = ae
		goto r
	}
	af = ae
	goto N
p:
	m.StepsLeft = c - 1
	a2 = Fn3947(m, o, l, C)
	a = m.M
	c = m.StepsLeft
	ag = 1
	a3 = m.G1
	if a3 == ag {
		r = l
		s = g
		t = f
		u = C
		v = o
		w = Q
		x = ag
		goto a
	}
	ah = a2
	goto q
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	h = a6
	E = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	a8 = Fn3944(m, h, g, E)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = h
		s = g
		t = f
		u = d
		v = E
		w = D
		x = 2
		goto a
	}
	R = a8
	goto v
w:
	S = R
	goto x
y:
	if S == 0 {
		goto O
	}
	ak = D
P:
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bc
	U = ak
	goto z
O:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.B2i32(0 <= T)
	if 0 <= T {
		am = h
		e = T
		an = aj
		goto C
	}
	ak = aj
	goto P
A:
	m.StepsLeft = c - 1
	be = Fn3947(m, h, g, F)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = h
		s = g
		t = f
		u = d
		v = F
		w = U
		x = 3
		goto a
	}
	al = be
	goto B
D:
	if uint32(d) < 128 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		z = ao
		i = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	ap = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		z = ap
		i = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ap)
	aq = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		z = aq
		i = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aq)
	z = 0
	i = 4
b:
	ar = 12
	V = 1
	bh = (z<<(uint(V)%32) | V) << (uint(i) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-i+ar))) = uint8(bh)
	as = f + ar
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = 0
	H = bj
	I = as
	J = i + V
	K = b + (i ^ -1) + 13
	goto E
Q:
	z = d
	i = 0
	goto b
F:
	m.StepsLeft = c - 1
	bl = Fn4020(m, H, K, J)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = G
		s = H
		t = I
		u = J
		v = e
		w = K
		x = 4
		goto a
	}
	at = bl
	goto G
H:
	if uint32(e) < 128 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	au = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(au)
	av = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(av)
	aw = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aw)
	j = 4
	q = 0
c:
	W = 1
	bo = (q<<(uint(W)%32) | W) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-j+12))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	X = j + W
	Y = bq
	Z = b + (j ^ -1) + 13
	ax = q
	goto I
R:
	j = G
	q = e
	goto c
S:
	j = 1
	q = au
	goto c
T:
	j = 2
	q = av
	goto c
U:
	j = 3
	q = aw
	goto c
J:
	m.StepsLeft = c - 1
	bs = Fn4020(m, Y, Z, X)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = X
		s = Y
		t = Z
		u = ax
		v = e
		w = K
		x = 5
		goto a
	}
	goto K
L:
	m.G0 = b + 16
	m.StepsLeft = c
	return 0
}
func Fn2386(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aV, aW, aX, aY, aZ, r, a0, a1, a2, a3, a4, a5, d, p, ao int32
	var ap, y, z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, aq, bf, A int32
	var c, bg, ar, bh, bi, Y, bj, B, bk, C, D, f, bl, bm, as, bn int32
	var at, bo, bp, bq, br, E, n, s, bs, bt, bu, Z, bv, aa, bw, au int32
	var bx, F, by, bz, bA, av, ab, aw, bB, bC, bD, bE, G, o, t, bF int32
	var bG, bH, ac, bI, ad, bJ, ax, bK, H, bL, bM, bN, ay, ae, az, bO int32
	var aA, bP, aB, bQ, aC, w, I, J, x, bR, K, bS, bT, bU, aD, bV int32
	var bW, bX, aE, L, af, bY, N, bZ, b0, b1, aF, b2, aG, q, ag, ah int32
	var ai, b3, b4, b5, b6, b7, aH, aI, b8, O, P, Q, b9, R, ca, cb int32
	var cc, cd, ce, S, cf, cg, ch, ci, aj, aJ, aK, aL, cj, ck, cl, cm int32
	var cn, co, cp, ak, cq, cr, al, cs, T, U, am, V, ct, aM, cu, cv int32
	var W, cw, cx, aN, aO, cy, cz, aP, cA, aQ, aR, cB, aS, aT, cC, cD int32
	var cE, cF, cG, cH, X, cI, cJ, cK, aU, cL, an, cM, cN, cO, cP, g int32
	var h, i, j, k, l, cQ, cR, cS, cT, cU, cV, u, cW, cX, cY int32
	v = 0
	aV = m.G1
	if aV == 2 {
		goto f
	}
	d = l0
	p = l1
	ao = v
	ap = v
	y = v
	z = v
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	e = v
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	A = ao
	c = ap
k:
	bg = m.G1
	ar = 0
	if base.B2i32(bg == ar)|base.B2i32(e == ar) != 0 {
		goto l
	}
	Y = A
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	B = base.B2i32(Y == 0)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	C = B
	D = y
	f = z
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	at = p
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	E = at
	n = C
	s = D
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	Z = E
w:
	bv = m.G1
	if bv != 0 {
		goto x
	}
	aa = base.B2i32(Z == 0)
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	F = aa
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	av = n
C:
	ab = F
	aw = av
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	G = ab
	o = aw
	t = s
F:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ac = G
H:
	bI = m.G1
	if bI != 0 {
		goto I
	}
	ad = base.B2i32(ac == 0)
J:
	bJ = m.G1
	if bJ == 0 {
		goto K
	}
	H = ad
L:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ay = o
N:
	ae = H
	az = ay
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	w = d
	I = ae
	J = az
	x = t
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	K = J
S:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aD = w
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	aE = aD
W:
	L = aE
	af = K
X:
	bY = m.G1
	if bY != 0 {
		goto Y
	}
	N = c + 24
Z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	aF = L
ab:
	b2 = m.G1
	if b2 == 0 {
		goto ac
	}
	aG = aF
	q = N
	ag = af
	ah = x
	ai = f
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	P = aG
	Q = q
af:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	an = Q
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
aj:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	m.StepsLeft = b
	return
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a0
	p = a5
	ao = a1
	ap = a2
	y = a3
	z = a4
	goto g
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = l
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	m.StepsLeft = b
	return
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = bc
	goto i
j:
	be = m.G0
	aq = be - 48
	m.G0 = aq
	bf = *(*int32)(unsafe.Add(a, _consts[63]))
	A = bf
	c = aq
	goto k
l:
	m.StepsLeft = b - 1
	bh = Fn2825(m, p, A)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = d
		h = p
		i = A
		j = y
		k = z
		l = 0
		goto a
	}
	Y = bh
	goto m
n:
	B = Y
	goto o
p:
	if B != 0 {
		aG = d
		q = p
		ag = B
		ah = y
		ai = z
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 12884901888
	C = c + 20
	D = c + 16
	f = c + 40
	goto q
r:
	m.StepsLeft = b - 1
	bm = Fn3265(m, p, C, D, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bn = m.G1
	if bn == as {
		g = d
		h = p
		i = C
		j = D
		k = f
		l = as
		goto a
	}
	at = bm
	goto s
t:
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = c + 44
	n = bq
	s = br
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn3944(m, n, s, E)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = d
		h = E
		i = n
		j = s
		k = f
		l = 2
		goto a
	}
	Z = bt
	goto w
x:
	aa = Z
	goto y
z:
	if aa == 0 {
		goto an
	}
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = bx
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= au {
		ab = au
		aw = n
		goto D
	}
	goto ao
B:
	m.StepsLeft = b - 1
	bz = Fn3947(m, n, s, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = d
		h = F
		i = n
		j = s
		k = f
		l = 3
		goto a
	}
	av = bz
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	bC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 44
	o = bD
	t = bE
	goto F
G:
	m.StepsLeft = b - 1
	bG = Fn3944(m, o, t, G)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		g = d
		h = G
		i = o
		j = t
		k = f
		l = 4
		goto a
	}
	ac = bG
	goto H
I:
	ad = ac
	goto J
K:
	if ad == 0 {
		goto ap
	}
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(o+12)))
	H = bK
	goto L
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= ax {
		ae = ax
		az = o
		goto O
	}
	goto aq
M:
	m.StepsLeft = b - 1
	bM = Fn3947(m, o, t, H)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = d
		h = H
		i = o
		j = t
		k = f
		l = 5
		goto a
	}
	ay = bM
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	aA = d + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	aC = bQ & 3
	w = aB
	I = aA
	J = aC
	x = base.B2i32(aC == 0)
	goto Q
R:
	if x != 0 {
		L = w
		af = J
		goto X
	}
	K = 4 - J
	goto S
T:
	m.StepsLeft = b - 1
	bT = Fn4020(m, w, 17112367, K)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = w
		h = I
		i = K
		j = x
		k = f
		l = 6
		goto a
	}
	aD = bT
	goto U
V:
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aE = bX
	goto W
Y:
	N = I
	goto Z
aa:
	m.StepsLeft = b - 1
	b0 = Fn4020(m, L, N, 20)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = L
		h = N
		i = af
		j = x
		k = f
		l = 7
		goto a
	}
	aF = b0
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ae:
	b4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = b5
b:
	P = b4
	Q = O
	goto af
c:
	switch q {
	case 0:
		aI = 17863916
		goto ar
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if q&1 != 0 {
		goto au
	}
	aH = 17865128
av:
	aI = aH
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	O = b8
	goto b
at:
	b7 = *(*int32)(unsafe.Add(a, _consts[65]))
	O = b7
	goto b
as:
	b6 = *(*int32)(unsafe.Add(a, _consts[66]))
	O = b6
	goto b
au:
	aH = 17863836
	goto av
ag:
	R = 0
	ca = m.G1
	if ca == 2 {
		goto aw
	}
	aj = Q
	aJ = R
	aK = R
	aL = R
ax:
	cj = m.G1
	if cj == 2 {
		goto ay
	}
	ak = R
az:
	cq = m.G1
	if cq == 0 {
		goto aA
	}
	T = aj
	U = aJ
	am = aK
	V = aL
aB:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(ak == aM) != 0 {
		goto aC
	}
	W = T
aD:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto aE
	}
	aN = base.B2i32(W == 2)
aF:
	if aN != 0 {
		goto aG
	}
	aO = 1
aH:
	if aO != 0 {
		goto aI
	}
	aR = U
aJ:
	cB = m.G1
	if cB == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = m.G1
	if cL == 1 {
		g = P
		h = Q
		i = ag
		j = ah
		k = ai
		l = 8
		goto a
	}
	an = aU
	goto ah
aw:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aj = cf
	aJ = ci
	aK = cg
	aL = ch
	goto ax
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aT
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aU = 0
	goto d
ay:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ak = cp
	goto az
aA:
	cr = m.G0
	al = cr - 16
	m.G0 = al
	m.StepsLeft = b - 1
	cs = Fn2805(m, aj)
	a = m.M
	b = m.StepsLeft
	T = cs
	U = 2
	am = al
	V = al + 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cu = Fn4764(m, T, V, 2766)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aS = T
		aT = 0
		goto e
	}
	W = cu
	goto aD
aE:
	aN = V
	goto aF
aG:
	aO = cw
	goto aH
aI:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ak == 1) != 0 {
		goto aL
	}
	aQ = U
aM:
	aR = aQ
	goto aJ
aL:
	m.StepsLeft = b - 1
	cz = Fn4014(m, W)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cA = m.G1
	if cA == aP {
		aS = W
		aT = aP
		goto e
	}
	aQ = cz
	goto aM
aK:
	m.G0 = am + 16
	aU = aR
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16921941, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = P
		h = an
		i = ag
		j = ah
		k = ai
		l = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, au, av, aw, ax, ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, I, J, K, L, N, O, P, i, Q, R, z, aK, aL, aM int32
	var aN, aO, aP, aQ, j, aR, ab, S, aS, aT, aU, aV, aW, T, aX, aY int32
	var aZ, U, V, ac, a0, a1, a2, a3, a4, a5, a6, ad, a7, a8, A, W int32
	var a9, ae, ba, bb, af, bc, bd, be, bf, bg, bh, bi, X, bj, bk, bl int32
	var ag, bm, e, bn, k, bo, Y, bp, bq, o, br, ah, p, bs, ai, aj int32
	var bt, bu, bv, bw, bx, by, bz, q, bA, bB, bC, bD, bE, B, ak, h int32
	var al, am, bF, bG, bH, bI, bJ, bK, bL, r, bM, bN, l, an, bO, bP int32
	var C, g, s, ao, bQ, ap, bR, bS, bT, bU, D, bV, aq, bW, ar, bX int32
	var n, bY, Z, aa, bZ, b0, b1, E, b2, b3, as, at, b4, b5, b6, F int32
	var G, H, b7, b8, b9, ca, cb, cc, t, cd, ce, cf, cg, ch, ci, cj int32
	var u, v, w, x, y, ck, cl, cm, cn, co, cp, d, cq, cr, cs int32
	f = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	I = l0
	J = l1
	K = l2
	L = l3
	N = l4
	O = l5
	P = l6
	i = l7
	Q = f
	R = f
	z = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	j = f
h:
	aR = m.G1
	ab = 0
	if base.B2i32(aR == ab)|base.B2i32(j == ab) != 0 {
		goto i
	}
	e = Q
j:
	bn = m.G1
	if bn != 0 {
		goto k
	}
	k = e + 8
l:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	o = z
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	p = i
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 3) != 0 {
		goto s
	}
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 4) != 0 {
		goto u
	}
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 44
	ay = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = az
	J = aJ
	K = aA
	L = aB
	N = aC
	O = aD
	P = aE
	i = aF
	Q = aG
	R = aH
	z = aI
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = y
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 44
	m.StepsLeft = b
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	j = aQ
	goto h
i:
	S = 0
	aS = m.G1
	if aS == 2 {
		goto x
	}
	U = 7
	V = S
	ac = S
y:
	a0 = m.G1
	if a0 == 2 {
		goto z
	}
	ad = S
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	A = U
	W = ac
C:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(ad == ae) != 0 {
		goto D
	}
	af = A
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		u = i
		v = Q
		w = R
		x = z
		y = 0
		goto a
	}
	e = ag
	goto j
x:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = aX
	V = aY
	ac = aZ
	goto y
G:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ag = 0
	goto c
z:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto A
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = U<<12 | 26
	W = a8
	goto C
D:
	m.StepsLeft = b - 1
	ba = Fn1440(m, W, V, A, 20)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto G
	}
	af = ba
	goto E
F:
	ag = af
	goto c
k:
	k = R
	goto l
m:
	Y = 1
	m.StepsLeft = b - 1
	bp = Fn1441(m, Y, 196)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == Y {
		u = i
		v = e
		w = k
		x = z
		y = Y
		goto a
	}
	o = bp
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if i != 0 {
		goto H
	}
	ah = 17841784
I:
	p = ah
	goto p
H:
	ah = i
	goto I
q:
	ai = 0
	aj = 2
	m.StepsLeft = b - 1
	Fn2439(m, e, J, K, L, N, ai, -1, O, ai, P, aj, p)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = p
		v = e
		w = k
		x = o
		y = aj
		goto a
	}
	goto r
s:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	B = I
	ak = f
	h = e
	al = f
	am = f
K:
	bF = m.G1
	if bF == 2 {
		goto L
	}
	r = f
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	C = B
	g = ak
	s = al
	ao = am
O:
	bQ = m.G1
	ap = 0
	if base.B2i32(bQ == ap)|base.B2i32(r == ap) != 0 {
		goto P
	}
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	D = C
S:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	n = D
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	aa = s
W:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	E = n
Y:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto Z
	}
	as = base.B2i32(E == 0)
aa:
	if as != 0 {
		goto ab
	}
	at = 1
ac:
	if at != 0 {
		goto ad
	}
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = bE
	ak = bB
	h = bA
	al = bC
	am = bD
	goto K
d:
	cg = m.G1
	if cg == 1 {
		u = p
		v = e
		w = k
		x = o
		y = 3
		goto a
	}
	goto t
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = H
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ao
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	goto d
L:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	r = bL
	goto M
N:
	bN = m.G0
	l = bN - 16
	m.G0 = l
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(B+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	C = bP
	g = l
	s = bO
	ao = an
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, h, g, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		F = C
		G = s
		H = 0
		goto b
	}
	goto Q
R:
	bT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+52)))
	D = bU
	goto S
T:
	aq = 0
	m.StepsLeft = b - 1
	bW = Fn2244(m, h, D, -1, 69, aq, aq)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bX = m.G1
	if bX == ar {
		F = D
		G = s
		H = ar
		goto b
	}
	n = bW
	goto U
V:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aa = Z
	goto W
X:
	m.StepsLeft = b - 1
	b0 = Fn2245(m, h, g)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		F = n
		G = aa
		H = 2
		goto b
	}
	E = b0
	goto Y
Z:
	as = E
	goto aa
ab:
	at = b2
	goto ac
ad:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 3) != 0 {
		goto ag
	}
ah:
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn2246(m, h, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		F = E
		G = aa
		H = 3
		goto b
	}
	goto ah
af:
	m.G0 = g + 16
	goto d
u:
	m.StepsLeft = b - 1
	Fn2440(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		u = p
		v = e
		w = k
		x = o
		y = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return e
}
func Fn2613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bN, bO, bP, bQ, bR, x, bS, bT, bU, bV, aR, c, E, aS, bW int32
	var bX, bY, bZ, b0, b1, b2, d, b3, b4, aT, Q, F, b5, aU, aV, b6 int32
	var aW, n, ab, b7, b8, aX, aY, aZ, ac, ad, b9, a0, a1, ca, cb, a2 int32
	var ae, o, cc, cd, l, ce, a3, cf, cg, ch, ci, G, cj, ck, cl, cm int32
	var af, cn, co, cp, cq, cr, ag, cs, ct, a4, a5, cu, cv, cw, cx, cy int32
	var cz, cA, ah, cB, cC, cD, R, ai, cE, a6, cF, cG, H, cH, cI, a7 int32
	var cJ, cK, a8, a9, cL, cM, cN, cO, cP, cQ, aj, cR, cS, cT, ba, cU int32
	var I, cV, cW, ak, cX, cY, cZ, c0, c1, al, c2, c3, bb, bc, c4, c5 int32
	var c6, c7, c8, c9, da, am, db, dc, dd, S, an, de, bd, df, dg, J int32
	var dh, di, be, dj, dk, bf, bg, dl, dm, dn, do, dp, dq, ao, dr, ds int32
	var dt, bh, du, K, dv, bi, dw, dx, dy, dz, dA, ap, dB, dC, dD, T int32
	var aq, bj, dE, dF, dG, dH, dI, dJ, dK, bk, dL, dM, ar, dN, bl, dO int32
	var dP, bm, dQ, dR, dS, dT, dU, dV, dW, as, dX, dY, dZ, bn, d0, at int32
	var d1, L, p, q, d2, d3, d4, bo, C, d5, bp, d6, au, d7, d8, d9 int32
	var ea, eb, av, ec, ed, bq, br, ee, ef, eg, eh, ei, ej, ek, aw, el int32
	var em, en, U, ax, eo, bs, ep, eq, N, er, es, bt, et, eu, bu, bv int32
	var ev, ew, ex, ey, ez, eA, ay, eB, eC, eD, bw, eE, az, eF, aA, eG int32
	var eH, aB, eI, eJ, eK, eL, eM, aC, eN, eO, bx, by, eP, eQ, eR, eS int32
	var eT, eU, eV, aD, eW, eX, eY, V, aE, eZ, bz, e0, e1, O, e2, e3 int32
	var bA, e4, e5, bB, bC, e6, e7, e8, e9, fa, fb, aF, fc, fd, fe, bD int32
	var ff, bE, aG, W, aH, fg, bF, bG, bH, fh, fi, aI, fj, fk, fl, e int32
	var f, g, h, fm, fn, fo, fp, fq, fr, y, fs, ft, fu int32
	var aJ, fv, fw, fx, z, r, s, X, Y, fy, A, fz, v, B, fA, aK float64
	var bI, bJ, D, fB, aL, P, t, u, fC, w, fD, aM, Z, fE, aN, aO float64
	var aP, aQ, bK, bL, bM, i, j, k float64
	aa = 0
	aJ = float64(0)
	bN = m.G1
	if bN == 2 {
		goto o
	}
	aR = l0
	c = l1
	E = aa
	aS = aa
	z = aJ
	r = aJ
	s = aJ
p:
	bW = m.G1
	if bW == 2 {
		goto q
	}
	d = aa
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	Q = aR
	F = aS
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	n = Q
	ab = E
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	ad = ab
x:
	b9 = m.G1
	a0 = 0
	if base.B2i32(b9 == a0)|base.B2i32(d == a0) != 0 {
		goto y
	}
	a2 = n
z:
	ae = ad
	Y = z
	o = a2
d:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	l = ae
B:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	A = Y
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	G = c
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	v = r
H:
	cl = m.G1
	if cl == 0 {
		goto I
	}
	B = s
J:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	I = G
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	D = A
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	K = o
P:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	at = I
R:
	d1 = m.G1
	if d1 == 0 {
		aG = K
		W = at
		aH = l
		aO = D
		aP = v
		aQ = B
		goto e
	}
	L = K
	p = at
	q = l
	P = D
	t = v
	u = B
b:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
	w = P
T:
	d4 = m.G1
	if d4 == 0 {
		goto U
	}
	C = L
V:
	d5 = m.G1
	if C != 0 {
		goto W
	}
	bp = 1
X:
	if bp != 0 {
		goto Y
	}
	aA = p
Z:
	eG = m.G1
	if eG != 0 {
		goto aa
	}
	Z = base.F64_sqrt(w)
ab:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
	bE = aA
ad:
	aG = C
	W = bE
	aH = q
	aO = Z
	aP = t
	aQ = u
e:
	fg = m.G1
	if fg == 0 {
		goto ae
	}
	bF = aG
	bG = W
	bH = aH
	bK = aO
	bL = aP
	bM = aQ
af:
	fh = m.G1
	if fh == 0 {
		goto ag
	}
	aI = bF
ah:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 10) != 0 {
		goto ai
	}
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 40
	bR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	fv = *(*float64)(unsafe.Add(a, uint32(x)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fw = *(*float64)(unsafe.Add(a, uint32(x)+24))
	fx = *(*float64)(unsafe.Add(a, uint32(x)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aR = bS
	c = bV
	E = bT
	aS = bU
	z = fv
	r = fw
	s = fx
	goto p
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = h
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = F
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = k
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 40
	m.StepsLeft = b
	return 0
q:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	d = b2
	goto r
s:
	b4 = m.G0
	aT = b4 - 16
	m.G0 = aT
	Q = base.B2i32(c == 0)
	F = aT
	goto t
u:
	if Q != 0 {
		L = Q
		p = c
		q = E
		P = z
		t = r
		u = s
		goto b
	}
	aU = c & 3
	if aU != 0 {
		L = aU
		p = c
		q = E
		P = z
		t = r
		u = s
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = base.B2i32(aV&31 != 14)
	if aV&31 != 14 {
		L = b6
		p = c
		q = E
		P = z
		t = r
		u = s
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = aW
	ab = base.B2i32(aW == 0)
	goto v
w:
	if ab != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b8&31 != 4 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(n+8)))
	aX = base.F64_eq(X, X)
	if aX != 0 {
		goto al
	}
	aY = 0
am:
	ae = aX
	Y = X
	o = aY
	goto d
c:
	aZ = 0
	ac = base.B2i32(n&1 == aZ)
	if ac == aZ {
		ae = ac
		Y = z
		o = n >> 31 & 6
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	ad = ac
	goto x
al:
	aY = base.I32_wrap_i64(base.I64_reinterpret_f64(X)>>63) & 6
	goto am
y:
	a1 = 1
	m.StepsLeft = b - 1
	ca = Fn5050(m, n, 60, a1, F)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == a1 {
		e = n
		f = c
		g = ad
		i = z
		j = r
		k = s
		h = 0
		goto a
	}
	a2 = ca
	goto z
A:
	cd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = cd
	goto B
C:
	m.StepsLeft = b - 1
	fy = Fn2868(m, l)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cf = m.G1
	if cf == a3 {
		e = o
		f = c
		g = l
		i = Y
		j = r
		k = s
		h = a3
		goto a
	}
	A = fy
	goto D
E:
	m.StepsLeft = b - 1
	ch = Fn543(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		e = o
		f = c
		g = l
		i = A
		j = r
		k = s
		h = 2
		goto a
	}
	G = ch
	goto F
G:
	m.StepsLeft = b - 1
	fz = Fn2868(m, G)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = o
		f = G
		g = l
		i = A
		j = r
		k = s
		h = 3
		goto a
	}
	v = fz
	goto H
I:
	B = base.F64_sqrt(base.F64_mul(base.F64_add(A, v), float64(0.5)))
	goto J
K:
	af = 0
	cn = m.G1
	if cn == 2 {
		goto an
	}
	aK = B
	a4 = af
	a5 = af
ao:
	cu = m.G1
	if cu == 2 {
		goto ap
	}
	ah = af
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	R = a4
	ai = a5
as:
	cE = m.G1
	a6 = 0
	if base.B2i32(cE == a6)|base.B2i32(ah == a6) != 0 {
		goto at
	}
	H = R
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
aw:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		e = o
		f = G
		g = l
		i = A
		j = v
		k = B
		h = 4
		goto a
	}
	I = ba
	goto L
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cr)))
	fA = *(*float64)(unsafe.Add(a, uint32(ag)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aK = fA
	a4 = ct
	a5 = cs
	goto ao
g:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = a9
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*float64)(unsafe.Add(a, uint32(aj))) = aK
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	ba = 0
	goto f
ap:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ah = cA
	goto aq
ar:
	cC = *(*int32)(unsafe.Add(a, _consts[68]))
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	R = cD
	ai = cC
	goto as
at:
	m.StepsLeft = b - 1
	cF = Fn1440(m, R, ai, 4, 16)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		a8 = R
		a9 = 0
		goto g
	}
	H = cF
	goto au
av:
	*(*float64)(unsafe.Add(a, uint32(H+8))) = aK
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4765(m, H)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cJ = m.G1
	if cJ == a7 {
		a8 = H
		a9 = a7
		goto g
	}
	goto ay
az:
	ba = H
	goto f
M:
	bI = base.F64_sqrt(base.F64_mul(base.F64_sub(v, A), float64(0.5)))
	if o != 0 {
		goto aA
	}
	bJ = bI
aB:
	D = bJ
	goto N
aA:
	bJ = base.F64_neg(bI)
	goto aB
O:
	ak = 0
	cX = m.G1
	if cX == 2 {
		goto aC
	}
	aL = D
	bb = ak
	bc = ak
aD:
	c4 = m.G1
	if c4 == 2 {
		goto aE
	}
	am = ak
aF:
	db = m.G1
	if db == 0 {
		goto aG
	}
	S = bb
	an = bc
aH:
	de = m.G1
	bd = 0
	if base.B2i32(de == bd)|base.B2i32(am == bd) != 0 {
		goto aI
	}
	J = S
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
aL:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(am == 1) != 0 {
		goto aM
	}
aN:
	dk = m.G1
	if dk == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		e = o
		f = I
		g = l
		i = D
		j = v
		k = B
		h = 5
		goto a
	}
	K = bh
	goto P
aC:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c1)))
	fB = *(*float64)(unsafe.Add(a, uint32(al)))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aL = fB
	bb = c3
	bc = c2
	goto aD
i:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bg
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*float64)(unsafe.Add(a, uint32(ao))) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = an
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	bh = 0
	goto h
aE:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	am = da
	goto aF
aG:
	dc = *(*int32)(unsafe.Add(a, _consts[68]))
	dd = *(*int32)(unsafe.Add(a, _consts[1]))
	S = dd
	an = dc
	goto aH
aI:
	m.StepsLeft = b - 1
	df = Fn1440(m, S, an, 4, 16)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bf = S
		bg = 0
		goto i
	}
	J = df
	goto aJ
aK:
	*(*float64)(unsafe.Add(a, uint32(J+8))) = aL
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4765(m, J)
	a = m.M
	b = m.StepsLeft
	be = 1
	dj = m.G1
	if dj == be {
		bf = J
		bg = be
		goto i
	}
	goto aN
aO:
	bh = J
	goto h
Q:
	bi = 0
	dw = m.G1
	if dw == 2 {
		goto aP
	}
	T = I
	aq = K
	bj = bi
aQ:
	dE = m.G1
	if dE == 2 {
		goto aR
	}
	bk = bi
aS:
	dL = m.G1
	if dL == 0 {
		goto aT
	}
	ar = bj
aU:
	dN = m.G1
	bl = 0
	if base.B2i32(dN == bl)|base.B2i32(bk == bl) != 0 {
		goto aV
	}
	bm = T
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		e = K
		f = I
		g = l
		i = D
		j = v
		k = B
		h = 6
		goto a
	}
	at = bn
	goto R
aP:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	T = dB
	aq = dC
	bj = dD
	goto aQ
aY:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(as))) = T
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bn = 0
	goto j
aR:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bk = dK
	goto aS
aT:
	dM = *(*int32)(unsafe.Add(a, _consts[69]))
	ar = dM
	goto aU
aV:
	m.StepsLeft = b - 1
	dO = Fn527(m, ar, T, aq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aY
	}
	bm = dO
	goto aW
aX:
	bn = bm
	goto j
S:
	m.StepsLeft = b - 1
	fC = Fn2868(m, p)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = L
		f = p
		g = q
		i = P
		j = t
		k = u
		h = 7
		goto a
	}
	w = fC
	goto T
U:
	bo = base.F64_lt(w, float64(0))
	if bo != 0 {
		bF = bo
		bG = p
		bH = q
		bK = w
		bL = t
		bM = u
		goto af
	}
	C = base.F64_ne(w, float64(0))
	goto V
W:
	bp = d5
	goto X
Y:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 8) != 0 {
		goto aZ
	}
	az = p
a0:
	eF = m.G1
	if eF == 0 {
		aG = C
		W = az
		aH = q
		aO = w
		aP = t
		aQ = u
		goto e
	}
	aA = az
	goto Z
aZ:
	au = 0
	d7 = m.G1
	if d7 == 2 {
		goto a1
	}
	aM = float64(0)
	bq = au
	br = au
a2:
	ee = m.G1
	if ee == 2 {
		goto a3
	}
	aw = au
a4:
	el = m.G1
	if el == 0 {
		goto a5
	}
	U = bq
	ax = br
a6:
	eo = m.G1
	bs = 0
	if base.B2i32(eo == bs)|base.B2i32(aw == bs) != 0 {
		goto a7
	}
	N = U
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
ba:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aw == 1) != 0 {
		goto bb
	}
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eE = m.G1
	if eE == 1 {
		e = C
		f = p
		g = q
		i = w
		j = t
		k = u
		h = 8
		goto a
	}
	az = bw
	goto a0
a1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eb)))
	fD = *(*float64)(unsafe.Add(a, uint32(av)))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aM = fD
	bq = ed
	br = ec
	goto a2
l:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bv
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*float64)(unsafe.Add(a, uint32(ay))) = aM
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bw = 0
	goto k
a3:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aw = ek
	goto a4
a5:
	em = *(*int32)(unsafe.Add(a, _consts[68]))
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	U = en
	ax = em
	goto a6
a7:
	m.StepsLeft = b - 1
	ep = Fn1440(m, U, ax, 4, 16)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bu = U
		bv = 0
		goto l
	}
	N = ep
	goto a8
a9:
	*(*float64)(unsafe.Add(a, uint32(N+8))) = aM
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4765(m, N)
	a = m.M
	b = m.StepsLeft
	bt = 1
	et = m.G1
	if et == bt {
		bu = N
		bv = bt
		goto l
	}
	goto bc
bd:
	bw = N
	goto k
aa:
	Z = w
	goto ab
ac:
	aB = 0
	eI = m.G1
	if eI == 2 {
		goto be
	}
	aN = Z
	bx = aB
	by = aB
bf:
	eP = m.G1
	if eP == 2 {
		goto bg
	}
	aD = aB
bh:
	eW = m.G1
	if eW == 0 {
		goto bi
	}
	V = bx
	aE = by
bj:
	eZ = m.G1
	bz = 0
	if base.B2i32(eZ == bz)|base.B2i32(aD == bz) != 0 {
		goto bk
	}
	O = V
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
bn:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aD == 1) != 0 {
		goto bo
	}
bp:
	e5 = m.G1
	if e5 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		e = C
		f = aA
		g = q
		i = Z
		j = t
		k = u
		h = 9
		goto a
	}
	bE = bD
	goto ad
be:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eM)))
	fE = *(*float64)(unsafe.Add(a, uint32(aC)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aN = fE
	bx = eO
	by = eN
	goto bf
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bC
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = aN
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aE
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	bD = 0
	goto m
bg:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	aD = eV
	goto bh
bi:
	eX = *(*int32)(unsafe.Add(a, _consts[68]))
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	V = eY
	aE = eX
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn1440(m, V, aE, 4, 16)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		bB = V
		bC = 0
		goto n
	}
	O = e0
	goto bl
bm:
	*(*float64)(unsafe.Add(a, uint32(O+8))) = aN
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4765(m, O)
	a = m.M
	b = m.StepsLeft
	bA = 1
	e4 = m.G1
	if e4 == bA {
		bB = O
		bC = bA
		goto n
	}
	goto bp
bq:
	bD = O
	goto m
ae:
	m.G0 = F + 16
	m.StepsLeft = b
	return W
ag:
	fi = *(*int32)(unsafe.Add(a, _consts[67]))
	aI = fi
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, aI, 16783398, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		e = aI
		f = bG
		g = bH
		i = bK
		j = bL
		k = bM
		h = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, a1, a2, a3, a4, a5, x, a6, a7, a8, a9, ba, p, l, c, as int32
	var V, bb, bc, bd, be, bf, bg, bh, e, bi, bj, at, r, bk, au, bl int32
	var bm, f, bn, bo, bp, C, bq, W, br, bs, bt, bu, bv, X, bw, bx int32
	var by, n, av, aw, bz, bA, bB, bC, bD, bE, bF, Y, bG, bH, bI, ax int32
	var bJ, Z, aa, bK, ay, bL, bM, q, bN, bO, bP, bQ, az, bR, bS, aA int32
	var aB, bT, bU, bV, bW, bX, bY, ab, bZ, b0, b1, D, aC, b2, d, b3 int32
	var b4, E, b5, aD, aE, F, b6, b7, b8, ac, b9, G, ad, ca, s, cb int32
	var aF, aG, aH, aI, o, cc, aJ, cd, y, aK, ce, cf, cg, ae, ch, aL int32
	var ci, af, cj, aM, H, ck, cl, cm, aN, t, w, cn, aO, ag, co, cp int32
	var I, cq, cr, cs, J, ah, ct, aP, cu, cv, K, u, cw, cx, cy, L int32
	var z, cz, N, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, v, aQ, aR int32
	var aS, cJ, cK, cL, cM, cN, cO, cP, aT, cQ, cR, ai, aU, A, cS, cT int32
	var aj, P, ak, al, cU, aV, cV, cW, Q, cX, aW, cY, cZ, am, c0, c1 int32
	var c2, c3, c4, c5, R, c6, c7, c8, aX, c9, S, da, db, dc, dd, aY int32
	var an, ao, de, df, T, dg, dh, di, aZ, ap, a0, dj, dk, aq, ar, dl int32
	var dm, dn, g, h, i, j, k, do, dp, dq, dr, ds, dt, B, du, dv int32
	var dw int32
	U = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	p = l0
	l = l1
	c = l2
	as = U
	V = U
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	e = U
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	r = as
r:
	bk = m.G1
	au = 0
	if base.B2i32(bk == au)|base.B2i32(e == au) != 0 {
		goto s
	}
	f = V
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	C = p
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	d = C
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	E = l
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	F = E
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	ac = d
F:
	b9 = m.G1
	if b9 == 0 {
		t = ac
		w = F
		goto b
	}
	G = ac
	ad = F
h:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	aG = G
	aH = ad
H:
	aI = aG
	o = aH
I:
	cc = m.G1
	aJ = 1
	cd = m.G1
	if cd != 0 {
		goto J
	}
	y = base.B2i32(c&aJ == 0)
K:
	if y != 0 {
		goto L
	}
	aK = aJ
M:
	if aK != 0 {
		goto N
	}
	aL = y
O:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	H = aL
Q:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	aN = H
S:
	t = aN
	w = o
b:
	cn = m.G1
	if cn == 0 {
		goto T
	}
	aO = t
	ag = w
U:
	co = m.G1
	if co == 0 {
		goto V
	}
	I = aO
W:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	cs = m.G1
	if cs == 0 {
		goto Z
	}
	J = I
	ah = ag
aa:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	K = J
	u = ah
e:
	cw = m.G1
	if cw == 0 {
		goto ae
	}
	L = K
	z = c
af:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	S = L
ah:
	da = m.G1
	if da == 0 {
		goto ai
	}
aj:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	aY = S
	an = u
	ao = z
an:
	de = m.G1
	if de == 0 {
		goto ao
	}
	T = aY
ap:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	aZ = T
	ap = an
	a0 = ao
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	aq = aZ
	ar = ap
av:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 10) != 0 {
		goto aw
	}
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = a6
	l = ba
	c = a7
	as = a8
	V = a9
	goto n
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = k
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
	m.StepsLeft = b
	return 0
o:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto p
q:
	bj = m.G0
	at = bj - 32
	m.G0 = at
	r = at
	goto r
s:
	m.StepsLeft = b - 1
	bl = Fn2637(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = p
		h = l
		i = c
		j = V
		k = 0
		goto a
	}
	f = bl
	goto t
u:
	if f != 0 {
		aO = p
		ag = l
		goto U
	}
	if 2 <= uint32(p) {
		J = p
		ah = l
		goto aa
	}
	goto v
w:
	if p != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(l)))
		C = bp
		goto x
	}
	aI = p
	o = 10
	goto I
y:
	W = 0
	br = m.G1
	if br == 2 {
		goto az
	}
	n = C
	av = W
	aw = W
aA:
	bz = m.G1
	if bz == 2 {
		goto aB
	}
	Y = W
aC:
	bG = m.G1
	if bG == 0 {
		goto aD
	}
	Z = av
	aa = aw
aE:
	bK = m.G1
	ay = 0
	if base.B2i32(bK == ay)|base.B2i32(Y == ay) != 0 {
		goto aF
	}
	q = Z
aG:
	bN = m.G1
	if bN == 0 {
		goto aH
	}
aI:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Y == 1) != 0 {
		goto aJ
	}
aK:
	bS = m.G1
	if bS == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 1
	b2 = m.G1
	if b2 == aC {
		g = C
		h = l
		i = c
		j = f
		k = aC
		goto a
	}
	d = D
	goto z
az:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	bx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	by = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n = bw
	av = by
	aw = bx
	goto aA
i:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	D = 0
	goto c
aB:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	Y = bF
	goto aC
aD:
	if n&1 != 0 {
		goto aM
	}
	if n == 0 {
		goto f
	}
	if n&2 != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if bH&31 != 10 {
		goto f
	}
	D = n
	goto c
aM:
	D = n
	goto c
f:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = bI + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	Z = ax
	aa = bJ
	goto aE
aF:
	m.StepsLeft = b - 1
	bL = Fn2843(m, n, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aA = Z
		aB = 0
		goto i
	}
	q = bL
	goto aG
aH:
	if q&1 == 0 {
		goto aN
	}
aO:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = aa
	D = q
	goto c
g:
	goto aI
aN:
	if q == 0 {
		goto g
	}
	if q&2 != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO&31 != 10 {
		goto g
	}
	goto aO
aJ:
	m.StepsLeft = b - 1
	Fn2844(m, n, 16811085, 16784433, q)
	a = m.M
	b = m.StepsLeft
	az = 1
	bR = m.G1
	if bR == az {
		aA = q
		aB = az
		goto i
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if d&1 == 0 {
		goto aP
	}
aQ:
	E = d & 3
	goto B
aP:
	if d == 0 {
		K = d
		u = l
		goto e
	}
	if d&2 != 0 {
		K = d
		u = l
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 != 10 {
		K = d
		u = l
		goto e
	}
	goto aQ
C:
	if E != 0 {
		G = d
		ad = E
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = base.B2i32(aD&31 != 10)
	if aD&31 != 10 {
		G = d
		ad = aE
		goto h
	}
	F = aE
	goto D
E:
	m.StepsLeft = b - 1
	b7 = Fn2777(m, c, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = d
		h = F
		i = c
		j = f
		k = 2
		goto a
	}
	ac = b7
	goto F
G:
	s = G >> 1
	cb = base.B2i32(s < 0)
	if s < 0 {
		aY = cb
		an = s
		ao = c
		goto an
	}
	aF = base.B2i32(uint32(s) <= 1)
	if uint32(s) <= 1 {
		aZ = aF
		ap = s
		a0 = c
		goto at
	}
	aG = aF
	aH = s
	goto H
J:
	y = aI
	goto K
L:
	aK = cc
	goto M
N:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 3) != 0 {
		goto aR
	}
	ae = y
aS:
	ch = m.G1
	if ch == 0 {
		t = ae
		w = o
		goto b
	}
	aL = ae
	goto O
aR:
	m.StepsLeft = b - 1
	cf = Fn2778(m, c, o)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = y
		h = o
		i = c
		j = f
		k = 3
		goto a
	}
	ae = cf
	goto aS
P:
	af = 2
	if c == 0 {
		t = af
		w = o
		goto b
	}
	if c&2 != 0 {
		t = af
		w = o
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 10 {
		t = af
		w = o
		goto b
	}
	aM = 1
	H = o<<(uint(aM)%32) | aM
	goto Q
R:
	m.StepsLeft = b - 1
	cl = Fn2777(m, c, H)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = H
		h = o
		i = c
		j = f
		k = 4
		goto a
	}
	aN = cl
	goto S
T:
	m.G0 = r + 32
	m.StepsLeft = b
	return t
V:
	cp = *(*int32)(unsafe.Add(a, _consts[67]))
	I = cp
	goto W
X:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16820399, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = I
		h = ag
		i = c
		j = f
		k = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aP = 1
	m.StepsLeft = b - 1
	Fn4903(m, J, 0, aP)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aP {
		g = J
		h = ah
		i = c
		j = f
		k = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cx = *(*int32)(unsafe.Add(a, _consts[11]))
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	L = cy
	z = cx
	goto af
ag:
	N = 0
	cA = m.G1
	if cA == 2 {
		goto aT
	}
	v = L
	aQ = N
	aR = N
	aS = N
aU:
	cJ = m.G1
	if cJ == 2 {
		goto aV
	}
	aT = N
aW:
	cQ = m.G1
	if cQ == 0 {
		goto aX
	}
	aj = v
	P = aQ
	ak = aR
	al = aS
aY:
	cU = m.G1
	aV = 0
	if base.B2i32(cU == aV)|base.B2i32(aT == aV) != 0 {
		goto aZ
	}
	Q = P
a0:
	cX = m.G1
	if cX == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c9 = m.G1
	if c9 == 1 {
		g = L
		h = u
		i = z
		j = f
		k = 7
		goto a
	}
	S = aX
	goto ah
aT:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = cF
	aQ = cG
	aR = cI
	aS = cH
	goto aU
a2:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ak
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	aX = 0
	goto j
aV:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aT = cP
	goto aW
aX:
	cR = m.G0
	ai = cR - 16
	m.G0 = ai
	if v == 0 {
		goto k
	}
	if v&3 != 0 {
		goto k
	}
	A = v + 4
d:
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	cT = Fn2805(m, cS)
	a = m.M
	b = m.StepsLeft
	aj = 0
	P = cT
	ak = ai + 15
	al = ai
	goto aY
k:
	switch v {
	case 0:
		A = 17863916
		goto d
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if v&1 != 0 {
		goto a5
	}
	aU = 17865128
a6:
	A = aU
	goto d
a4:
	A = 17863912
	goto d
a3:
	A = 17863908
	goto d
a5:
	aU = 17863836
	goto a6
aZ:
	m.StepsLeft = b - 1
	cV = Fn4764(m, P, ak, 2766)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto a2
	}
	Q = cV
	goto a0
a1:
	if Q == 2 {
		am = aj
		goto l
	}
	aW = Q + 12
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cY&32 == 0 {
		am = aW
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	am = cZ
l:
	m.G0 = al + 16
	aX = am
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, z, 16901176, r)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = S
		h = u
		i = z
		j = f
		k = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	T = df
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, T, 16780180, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = T
		h = an
		i = ao
		j = f
		k = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ap
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = dk
	ar = r + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16854669, ar)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = aq
		h = ar
		i = a0
		j = f
		k = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a3, a4, a5, a6, a7, f, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, x, y, B, ae, au, av, L, N, E, F, bi, bj, bk, bl, bm int32
	var bn, bo, h, bp, bq, aw, O, l, br, bs, bt, bu, bv, P, c, bw int32
	var bx, Q, by, ax, ay, bz, bA, az, af, d, bB, bC, e, bD, bE, aA int32
	var bF, G, bG, aB, H, bH, aC, bI, bJ, R, i, S, C, j, bK, aD int32
	var bL, bM, bN, bO, bP, ag, bQ, bR, bS, ah, T, aE, bT, U, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, aF, aG, b2, b3, V, b4, aH, b5, aI, ai int32
	var b6, b7, b8, b9, ca, cb, aj, cc, cd, ce, aJ, cf, z, cg, ch, W int32
	var ci, aK, cj, ck, cl, cm, I, J, cn, co, cp, ak, cq, aL, X, A int32
	var cr, Y, K, D, cs, ct, cu, Z, cv, cw, aM, aN, cx, cy, aa, ab int32
	var ac, cz, cA, cB, aO, aP, aQ, aR, al, aS, cC, ad, am, an, ao, ap int32
	var aq, ar, as, at, cD, aT, cE, cF, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, cG, cH, cI, n, o, p, q, r, s, t, u, v, w, cJ, cK int32
	var cL, cM, cN, cO, g, cP, cQ, cR int32
	k = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	x = l0
	y = l1
	B = l2
	ae = k
	au = k
	av = k
	L = k
	N = k
	E = k
	F = k
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	h = k
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	O = au
	l = av
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	P = ae
	c = O
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	Q = P
o:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(h == ax) != 0 {
		goto p
	}
	az = L
q:
	af = Q
	d = az
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	e = N
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	G = B
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	R = x
	i = y
	S = af
	C = E
	j = F
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	z = S
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	W = R
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	I = W
	J = G
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ak = c
F:
	cq = m.G1
	if cq == 0 {
		aP = I
		aQ = J
		aR = z
		al = ak
		aS = C
		goto G
	}
	aL = I
	X = J
	A = ak
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	Y = aL
	K = z
	D = C
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	cu = m.G1
	if cu == 0 {
		goto M
	}
	aa = Y
	ab = X
	ac = K
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	aO = A
P:
	aP = aa
	aQ = ab
	aR = ac
	al = aO
	aS = D
G:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	ad = aP
	am = i
	an = aQ
	ao = aR
	ap = al
	aq = d
	ar = e
	as = aS
	at = j
R:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
T:
	cF = m.G1
	if cF == 0 {
		goto U
	}
	aU = ad
	aV = am
	aW = an
	aX = ao
	aY = ap
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
V:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 40
	a7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	be = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = a8
	y = bh
	B = a9
	ae = ba
	au = bb
	av = bc
	L = bd
	N = be
	E = bf
	F = bg
	goto g
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 40
	m.StepsLeft = b
	return 0
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto i
j:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	O = base.B2i32(x <= 0)
	l = aw
	goto k
l:
	if O != 0 {
		ad = x
		am = y
		an = B
		ao = ae
		ap = O
		aq = L
		ar = N
		as = E
		at = F
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	m.StepsLeft = b - 1
	bv = Fn4896(m, bu)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(bv != 0)
	c = bs
	goto m
n:
	if P == 0 {
		af = P
		d = 2
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, _consts[70]))
	Q = bx
	goto o
p:
	ay = 0
	m.StepsLeft = b - 1
	bz = Fn2943(m, Q, ay)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		n = x
		o = y
		p = B
		q = Q
		r = c
		s = L
		t = N
		u = E
		v = F
		w = ay
		goto a
	}
	az = bz
	goto q
s:
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	e = bC
	goto t
u:
	m.StepsLeft = b - 1
	bE = Fn1043(m, B, 17120260)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bF = m.G1
	if bF == aA {
		n = x
		o = y
		p = B
		q = af
		r = c
		s = d
		t = e
		u = E
		v = F
		w = aA
		goto a
	}
	G = bE
	goto v
w:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	H = c + 4
b:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = G + 16
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	R = aC
	i = y + 4
	S = bH
	C = bJ
	j = x - 1
	goto x
c:
	switch c {
	case 0:
		H = 17863916
		goto b
	default:
	case 2:
		goto Z
	case 6:
		goto aa
	}
	if c&1 != 0 {
		goto ab
	}
	aB = 17865128
ac:
	H = aB
	goto b
aa:
	H = 17863912
	goto b
Z:
	H = 17863908
	goto b
ab:
	aB = 17863836
	goto ac
y:
	aD = 0
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	ah = S
	T = C
	aE = aD
ae:
	bT = m.G1
	if bT != 0 {
		goto af
	}
	U = 0
ag:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto ah
	}
	aF = aD
ai:
	if base.B2i32(bU == 0)|base.B2i32(aF == 0) != 0 {
		goto aj
	}
	V = T
ak:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		n = R
		o = i
		p = G
		q = S
		r = c
		s = d
		t = e
		u = C
		v = j
		w = 2
		goto a
	}
	z = aJ
	goto z
am:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aG
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aJ = 0
	goto d
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = bQ
	T = bR
	aE = bS
	goto ae
af:
	U = aE
	goto ag
ah:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aF = b1
	goto ai
aj:
	aG = 0
	m.StepsLeft = b - 1
	b2 = Fn4915(m, ah, T, aG)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto am
	}
	V = b2
	goto ak
al:
	if V == 0 {
		ai = U
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if aH == 0 {
		ai = U
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b5&15 != 7 {
		goto an
	}
	aI = 0
ao:
	ai = aI
e:
	aJ = ai
	goto d
an:
	aI = V
	goto ao
A:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	W = base.B2i32(z != ch)
	goto B
C:
	if W != 0 {
		aL = W
		X = G
		A = c
		goto H
	}
	if d != 2 {
		goto ap
	}
	aK = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = aK
	cj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	m.StepsLeft = b - 1
	cm = Fn4895(m, cl)
	a = m.M
	b = m.StepsLeft
	I = cj
	J = base.B2i32(cm != 0)
	goto D
ap:
	aK = d
	goto aq
E:
	m.StepsLeft = b - 1
	co = Fn4945(m, e, c, I, j, i, z, J)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = I
		o = i
		p = J
		q = z
		r = c
		s = d
		t = e
		u = C
		v = j
		w = 3
		goto a
	}
	ak = co
	goto F
I:
	Y = l + 12
	K = l + 8
	D = l + 4
	goto J
K:
	m.StepsLeft = b - 1
	Fn3020(m, X, A, Y, K, D, l, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = Y
		o = i
		p = X
		q = K
		r = A
		s = d
		t = e
		u = D
		v = j
		w = 4
		goto a
	}
	goto L
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.StepsLeft = b - 1
	aM = Fn4895(m, cw)
	a = m.M
	b = m.StepsLeft
	if d != 2 {
		goto ar
	}
	aN = 0
as:
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = aN
	cx = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if cx == 0 {
		aU = Z
		aV = i
		aW = aM
		aX = K
		aY = A
		aZ = d
		a0 = e
		a1 = D
		a2 = j
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	aa = Z
	ab = base.B2i32(aM != 0)
	ac = cy
	goto N
ar:
	aN = d
	goto as
O:
	m.StepsLeft = b - 1
	cA = Fn4945(m, e, A, ac, j, i, aa, ab)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		n = aa
		o = i
		p = ab
		q = ac
		r = A
		s = d
		t = e
		u = D
		v = j
		w = 5
		goto a
	}
	aO = cA
	goto P
Q:
	m.G0 = l + 16
	m.StepsLeft = b
	return al
S:
	aT = 1
	m.StepsLeft = b - 1
	Fn4903(m, ad, aT, -1)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == aT {
		n = ad
		o = am
		p = an
		q = ao
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn1035(m, 16894889, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		n = aU
		o = aV
		p = aW
		q = aX
		r = aY
		s = aZ
		t = a0
		u = a1
		v = a2
		w = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, dN, dO, dP, dQ, dR, s, dS, dT, dU, dV, dW, dX, dY, dZ, b5 int32
	var B, ak, C, h, b6, b7, b8, d0, d1, d2, d3, d4, d5, d6, i, d7 int32
	var d8, b9, ca, d9, cb, aY, aZ, ea, eb, ec, j, I, g, J, al, ed int32
	var cc, cd, ee, ef, eg, eh, ei, a0, ej, ek, el, am, a1, ce, em, en int32
	var eo, ep, eq, er, es, cf, et, eu, a2, ev, cg, ew, ex, ch, ey, ez int32
	var eA, eB, eC, eD, eE, a3, eF, eG, eH, ci, eI, K, eJ, eK, cj, eL int32
	var f, eM, L, eN, eO, eP, eQ, eR, N, eS, eT, eU, eV, eW, c, ck int32
	var an, cl, ao, eX, eY, eZ, e0, e1, e2, e3, a4, e4, a5, e5, a6, cm int32
	var ap, a7, e6, a8, a9, e7, cn, e8, O, aq, ar, as, e9, co, fa, fb int32
	var ba, fc, bb, bc, bd, be, fd, fe, cp, ff, cq, P, fg, cr, cs, ct int32
	var cu, cv, fh, fi, fj, fk, fl, fm, Q, fn, fo, fp, cw, fq, cx, fr int32
	var cy, bf, D, t, fs, bg, cz, ft, bh, cA, cB, R, w, fu, cC, fv int32
	var S, fw, fx, fy, fz, fA, T, fB, fC, fD, fE, fF, at, U, cD, cE int32
	var cF, fG, fH, fI, fJ, fK, fL, fM, bi, fN, fO, cG, fP, fQ, u, bj int32
	var fR, fS, fT, au, bk, fU, cH, cI, fV, fW, bl, fX, fY, fZ, bm, bn int32
	var bo, f0, bp, f1, f2, f3, cJ, cK, cL, cM, f4, f5, f6, f7, f8, f9 int32
	var V, ga, gb, gc, gd, ge, gf, gg, gh, x, gi, cN, gj, cO, gk, W int32
	var E, gl, X, gm, gn, gp, gq, gr, Y, gs, gt, gu, gv, gw, d, cP int32
	var av, cQ, aw, gx, gy, gz, gA, gB, gC, gD, bq, gE, br, gF, bs, cR int32
	var ax, bt, gG, bu, bv, gH, cS, gI, Z, ay, az, aA, gJ, cT, gK, gL int32
	var bw, gM, bx, by, bz, bA, gN, gO, cU, gP, cV, aa, gQ, cW, cX, cY int32
	var cZ, c0, gR, gS, gT, gU, gV, gW, ab, gX, gY, gZ, c1, g0, bB, g1 int32
	var ac, g2, g3, g4, g5, g6, ad, g7, g8, g9, ha, hb, e, c2, aB, c3 int32
	var aC, hc, hd, he, hf, hg, hh, hi, bC, hj, bD, hk, bE, c4, aD, bF int32
	var hl, bG, bH, hm, c5, hn, ae, aE, aF, aG, ho, c6, hp, hq, bI, hr int32
	var bJ, bK, bL, bM, hs, ht, c7, hu, c8, af, hv, c9, da, db, dc, dd int32
	var hw, hx, hy, hz, hA, hB, ag, hC, hD, hE, de, hF, df, hG, hH, aH int32
	var hI, aI, hJ, hK, hL, hM, hN, F, hO, hP, hQ, hR, hS, hT, bN, aJ int32
	var bO, ah, bP, dg, hU, hV, hW, hX, hY, hZ, h0, bQ, h1, h2, y, bR int32
	var aK, bS, aL, h3, dh, bT, h4, di, dj, h5, h6, bU, h7, h8, bV, bW int32
	var h9, ia, dk, ib, dl, ic, dm, dn, do, dp, id, ie, ig, ih, ii, ij int32
	var G, ik, il, im, dq, in, aM, io, dr, ip, ds, iq, ir, bX, dt, du int32
	var dv, dw, is, dx, bY, dy, aN, aO, aP, it, iu, dz, iv, bZ, b0, b1 int32
	var iw, aQ, ix, iy, iz, iA, iB, z, iC, iD, iE, iF, iG, iH, iI, ai int32
	var H, aR, aS, aT, aU, dA, iJ, iK, iL, iM, iN, iO, iP, b2, iQ, iR int32
	var aV, dB, iS, iT, iU, dC, iV, aW, dD, dE, iW, dF, dG, iX, iY, b3 int32
	var iZ, aX, i0, i1, dH, i2, dI, i3, dJ, dK, i4, i5, i6, i7, i8, i9 int32
	var A, ja, jb, jc, b4, jd, dL, je, dM, jf, k, l, n, o, p, q int32
	var r, jg, jh, ji, jj, jk, jl, v, jm, jn, jo int32
	_ = f1
	aj = 0
	dN = m.G1
	if dN == 2 {
		goto w
	}
	b5 = l0
	B = l1
	ak = l2
	C = l3
	h = l4
	b6 = aj
	b7 = aj
	b8 = aj
x:
	d0 = m.G1
	if d0 == 2 {
		goto y
	}
	i = aj
z:
	d7 = m.G1
	if d7 == 0 {
		goto A
	}
	j = b5
	I = B
	g = b6
	J = b7
	al = b8
B:
	ed = m.G1
	cc = 0
	if base.B2i32(ed == cc)|base.B2i32(i == cc) != 0 {
		goto C
	}
	K = ak
D:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	f = I
F:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	cx = K
H:
	fr = m.G1
	if fr == 0 {
		goto I
	}
	bf = cx
	D = C
	t = J
J:
	fs = m.G1
	if fs == 0 {
		goto K
	}
	R = bf
	w = D
L:
	fu = m.G1
	if R != 0 {
		goto M
	}
	cC = 1
N:
	if cC != 0 {
		goto O
	}
P:
	ge = m.G1
	if ge == 0 {
		goto Q
	}
R:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
	x = h
T:
	gi = m.G1
	if gi == 0 {
		goto U
	}
	W = R
	E = g
V:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	bB = f
X:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	df = bB
Z:
	hG = m.G1
	if hG == 0 {
		goto aa
	}
	aH = df
ab:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	aM = aH
ad:
	io = m.G1
	if io == 0 {
		goto ae
	}
	bX = aM
	dt = W
	du = w
	dv = x
	dw = E
af:
	is = m.G1
	if is != 0 {
		goto ag
	}
	dx = bX + 8
ah:
	bY = dt
	dy = du
	aN = dv
	aO = dw
	aP = dx
ai:
	it = m.G1
	if it == 0 {
		goto aj
	}
	bZ = dy
	b0 = aN
	b1 = aO
ak:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(i == 8) != 0 {
		goto al
	}
	dL = aP
am:
	je = m.G1
	if je == 0 {
		goto an
	}
ao:
	dM = dL
ap:
	jf = m.G1
	if jf == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 32
	dR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = dS
	B = dZ
	ak = dT
	C = dU
	h = dV
	b6 = dW
	b7 = dX
	b8 = dY
	goto x
a:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = r
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = al
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 32
	m.StepsLeft = b
	return 0
y:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	i = d6
	goto z
A:
	d8 = m.G0
	b9 = 32
	ca = d8 - b9
	m.G0 = ca
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if d9&b9 != 0 {
		goto ar
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aY = cb
	aZ = cb + 4
as:
	ea = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	eb = *(*int32)(unsafe.Add(a, uint32(aY)))
	ec = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j = ca
	I = ec
	g = eb
	J = aZ
	al = ea
	goto B
ar:
	aY = B + 8
	aZ = B + 12
	goto as
C:
	cd = 0
	ee = m.G1
	if ee == 2 {
		goto at
	}
	am = ak
	a1 = C
	ce = cd
au:
	em = m.G1
	if em == 2 {
		goto av
	}
	cf = cd
aw:
	et = m.G1
	if et == 0 {
		goto ax
	}
	a2 = ce
ay:
	ev = m.G1
	cg = 0
	if base.B2i32(ev == cg)|base.B2i32(cf == cg) != 0 {
		goto az
	}
	ch = am
aA:
	ey = m.G1
	if ey == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eI = m.G1
	if eI == 1 {
		k = I
		l = ak
		n = C
		o = h
		p = g
		q = J
		r = 0
		goto a
	}
	K = ci
	goto D
at:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(a0)))
	ek = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	el = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	am = ej
	a1 = ek
	ce = el
	goto au
aC:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = am
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	ci = 0
	goto f
av:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	cf = es
	goto aw
ax:
	eu = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = eu
	goto ay
az:
	m.StepsLeft = b - 1
	ew = Fn172(m, a2, am, a1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto aC
	}
	ch = ew
	goto aA
aB:
	ci = ch
	goto f
E:
	m.StepsLeft = b - 1
	eK = Fn225(m, I, K)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eL = m.G1
	if eL == cj {
		k = I
		l = K
		n = C
		o = h
		p = g
		q = J
		r = cj
		goto a
	}
	f = eK
	goto F
G:
	L = 0
	eN = m.G1
	if eN == 2 {
		goto aD
	}
	c = f
	ck = L
	an = L
	cl = L
	ao = L
aE:
	eX = m.G1
	if eX == 2 {
		goto aF
	}
	a4 = L
aG:
	e4 = m.G1
	if e4 != 0 {
		goto aH
	}
	a5 = base.B2i32(c == 0)
aI:
	e5 = m.G1
	if e5 == 0 {
		goto aJ
	}
	ap = a5
	a7 = cl
aK:
	e6 = m.G1
	if e6 == 0 {
		goto aL
	}
	O = ap
	aq = an
	ar = a7
	as = ao
aM:
	e9 = m.G1
	co = 0
	if base.B2i32(e9 == co)|base.B2i32(a4 == co) != 0 {
		goto aN
	}
	ba = aq
aO:
	fc = m.G1
	if fc == 0 {
		goto aP
	}
aQ:
	bb = O
	bc = ba
	bd = ar
	be = as
g:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(a4 == 1) != 0 {
		goto aR
	}
	cq = c
aS:
	P = cq
b:
	fg = m.G1
	if fg == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fq = m.G1
	if fq == 1 {
		k = f
		l = K
		n = C
		o = h
		p = g
		q = J
		r = 2
		goto a
	}
	cx = cw
	goto H
aD:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(N)))
	eT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = eS
	ck = eT
	an = eW
	cl = eU
	ao = eV
	goto aE
i:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = cv
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cu
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 20
	cw = 0
	goto h
aF:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	a4 = e3
	goto aG
aH:
	a5 = ck
	goto aI
aJ:
	if a5 != 0 {
		P = c
		goto b
	}
	if c&3 != 0 {
		P = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 == 27 {
		P = c
		goto b
	}
	cm = a6 & 2048
	if cm != 0 {
		P = c
		goto b
	}
	ap = a6 & 16789504
	a7 = cm
	goto aK
aL:
	if ap != 0 {
		bb = ap
		bc = an
		bd = a7
		be = ao
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a9 = c + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e7 <= a8 {
		bb = a8
		bc = an
		bd = a9
		be = ao
		goto g
	}
	cn = c + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	O = a8
	aq = e8
	ar = a9
	as = cn
	goto aM
aN:
	m.StepsLeft = b - 1
	fa = Fn1546(m, aq, O, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		cr = O
		cs = aq
		ct = ar
		cu = as
		cv = 0
		goto i
	}
	ba = fa
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(ar))) = O
	*(*int32)(unsafe.Add(a, uint32(as))) = ba
	goto aQ
aR:
	m.StepsLeft = b - 1
	fe = Fn2812(m, c)
	a = m.M
	b = m.StepsLeft
	cp = 1
	ff = m.G1
	if ff == cp {
		cr = bb
		cs = bc
		ct = bd
		cu = be
		cv = cp
		goto i
	}
	cq = fe
	goto aS
aT:
	cw = P
	goto h
I:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = cy
	D = al >> 1
	t = cy & 8192
	goto J
K:
	if t == 0 {
		goto aU
	}
	bh = int32(uint32(bf)>>15) & 127
	cA = base.B2i32(D <= bh)
	if D <= bh {
		bX = f
		dt = bh
		du = cA
		dv = h
		dw = g
		goto af
	}
	cB = cA
aV:
	R = base.B2i32(h == 2)
	w = cB
	goto L
aU:
	bg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cz = base.B2i32(bg < D)
	if bg < D {
		cB = cz
		goto aV
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bY = bg
	dy = cz
	aN = h
	aO = g
	aP = ft
	goto ai
M:
	cC = fu
	goto N
O:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 3) != 0 {
		goto aW
	}
aX:
	goto P
aW:
	S = 0
	fw = m.G1
	if fw == 2 {
		goto aY
	}
	at = 16857708
	U = S
	cD = S
	cE = S
	cF = S
aZ:
	fG = m.G1
	if fG == 2 {
		goto a0
	}
	bi = S
a1:
	fN = m.G1
	if fN == 0 {
		goto a2
	}
	u = cD
	bj = cE
a3:
	fR = m.G1
	if fR == 0 {
		goto a4
	}
	au = bj
	bk = cF
a5:
	fU = m.G1
	cH = 0
	if base.B2i32(fU == cH)|base.B2i32(bi == cH) != 0 {
		goto a6
	}
	bl = U
a7:
	fX = m.G1
	if fX == 0 {
		goto a8
	}
	bm = at
	bn = bl
	bo = au
a9:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bi == 1) != 0 {
		goto ba
	}
j:
	f3 = m.G1
	if f3 == 0 {
		goto bb
	}
k:
	gd = m.G1
	if gd == 1 {
		k = f
		l = R
		n = w
		o = h
		p = g
		q = t
		r = 3
		goto a
	}
	goto aX
aY:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	fC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = fB
	U = fF
	cD = fC
	cE = fD
	cF = fE
	goto aZ
l:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cM
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bk
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto k
a0:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bi = fM
	goto a1
a2:
	fO = m.G0
	cG = fO - 16
	m.G0 = cG
	m.StepsLeft = b - 1
	fP = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	u = cG
	bj = base.B2i32(fQ == 2)
	goto a3
a4:
	if bj != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	m.StepsLeft = b - 1
	fS = Fn5106(m, u+8)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	au = fS
	bk = fT
	goto a5
a6:
	cI = 0
	m.StepsLeft = b - 1
	fV = Fn1023(m, cI, au, bk, at, U)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		cJ = at
		cK = U
		cL = au
		cM = cI
		goto l
	}
	bl = fV
	goto a7
a8:
	fY = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bl
	fZ = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = fY
	bn = fZ
	bo = u + 12
	goto a9
ba:
	bp = 1
	m.StepsLeft = b - 1
	f1 = Fn5004(m, bm, bn, bp, bo)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == bp {
		cJ = bm
		cK = bn
		cL = bo
		cM = bp
		goto l
	}
	goto j
bb:
	m.G0 = u + 16
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	goto R
S:
	m.StepsLeft = b - 1
	gg = Fn171(m, 3, j)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = f
		l = R
		n = w
		o = h
		p = g
		q = t
		r = 4
		goto a
	}
	x = gg
	goto T
U:
	cN = 16
	gj = *(*int32)(unsafe.Add(a, uint32(g+cN)))
	cO = gj + cN
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	W = cO
	E = gk
	goto V
W:
	X = 0
	gm = m.G1
	if gm == 2 {
		goto bc
	}
	d = f
	cP = X
	av = X
	cQ = X
	aw = X
bd:
	gx = m.G1
	if gx == 2 {
		goto be
	}
	bq = X
bf:
	gE = m.G1
	if gE != 0 {
		goto bg
	}
	br = base.B2i32(d == 0)
bh:
	gF = m.G1
	if gF == 0 {
		goto bi
	}
	ax = br
	bt = cQ
bj:
	gG = m.G1
	if gG == 0 {
		goto bk
	}
	Z = ax
	ay = av
	az = bt
	aA = aw
bl:
	gJ = m.G1
	cT = 0
	if base.B2i32(gJ == cT)|base.B2i32(bq == cT) != 0 {
		goto bm
	}
	bw = ay
bn:
	gM = m.G1
	if gM == 0 {
		goto bo
	}
bp:
	bx = Z
	by = bw
	bz = az
	bA = aA
m:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bq == 1) != 0 {
		goto bq
	}
	cV = d
br:
	aa = cV
c:
	gQ = m.G1
	if gQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g0 = m.G1
	if g0 == 1 {
		k = f
		l = W
		n = w
		o = x
		p = E
		q = t
		r = 5
		goto a
	}
	bB = c1
	goto X
bc:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 20
	gr = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	gt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	d = gs
	cP = gt
	av = gw
	cQ = gu
	aw = gv
	goto bd
o:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = c0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cZ
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 20
	c1 = 0
	goto n
be:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bq = gD
	goto bf
bg:
	br = cP
	goto bh
bi:
	if br != 0 {
		aa = d
		goto c
	}
	if d&3 != 0 {
		aa = d
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 == 27 {
		aa = d
		goto c
	}
	cR = bs & 2048
	if cR != 0 {
		aa = d
		goto c
	}
	ax = bs & 16789504
	bt = cR
	goto bj
bk:
	if ax != 0 {
		bx = ax
		by = av
		bz = bt
		bA = aw
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bv = d + 12
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if gH <= bu {
		bx = bu
		by = av
		bz = bv
		bA = aw
		goto m
	}
	cS = d + 16
	gI = *(*int32)(unsafe.Add(a, uint32(cS)))
	Z = bu
	ay = gI
	az = bv
	aA = cS
	goto bl
bm:
	m.StepsLeft = b - 1
	gK = Fn1546(m, ay, Z, 4)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cW = Z
		cX = ay
		cY = az
		cZ = aA
		c0 = 0
		goto o
	}
	bw = gK
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(az))) = Z
	*(*int32)(unsafe.Add(a, uint32(aA))) = bw
	goto bp
bq:
	m.StepsLeft = b - 1
	gO = Fn2812(m, d)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gP = m.G1
	if gP == cU {
		cW = bx
		cX = by
		cY = bz
		cZ = bA
		c0 = cU
		goto o
	}
	cV = gO
	goto br
bs:
	c1 = aa
	goto n
Y:
	ac = 0
	g2 = m.G1
	if g2 == 2 {
		goto bt
	}
	e = x
	c2 = ac
	aB = ac
	c3 = ac
	aC = ac
bu:
	hc = m.G1
	if hc == 2 {
		goto bv
	}
	bC = ac
bw:
	hj = m.G1
	if hj != 0 {
		goto bx
	}
	bD = base.B2i32(e == 0)
by:
	hk = m.G1
	if hk == 0 {
		goto bz
	}
	aD = bD
	bF = c3
bA:
	hl = m.G1
	if hl == 0 {
		goto bB
	}
	ae = aD
	aE = aB
	aF = bF
	aG = aC
bC:
	ho = m.G1
	c6 = 0
	if base.B2i32(ho == c6)|base.B2i32(bC == c6) != 0 {
		goto bD
	}
	bI = aE
bE:
	hr = m.G1
	if hr == 0 {
		goto bF
	}
bG:
	bJ = ae
	bK = bI
	bL = aF
	bM = aG
p:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bC == 1) != 0 {
		goto bH
	}
	c8 = e
bI:
	af = c8
d:
	hv = m.G1
	if hv == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hF = m.G1
	if hF == 1 {
		k = bB
		l = W
		n = w
		o = x
		p = E
		q = t
		r = 6
		goto a
	}
	df = de
	goto Z
bt:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e = g7
	c2 = g8
	aB = hb
	c3 = g9
	aC = ha
	goto bu
r:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = dd
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dc
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 20
	de = 0
	goto q
bv:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	bC = hi
	goto bw
bx:
	bD = c2
	goto by
bz:
	if bD != 0 {
		af = e
		goto d
	}
	if e&3 != 0 {
		af = e
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&31 == 27 {
		af = e
		goto d
	}
	c4 = bE & 2048
	if c4 != 0 {
		af = e
		goto d
	}
	aD = bE & 16789504
	bF = c4
	goto bA
bB:
	if aD != 0 {
		bJ = aD
		bK = aB
		bL = bF
		bM = aC
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bH = e + 12
	hm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hm <= bG {
		bJ = bG
		bK = aB
		bL = bH
		bM = aC
		goto p
	}
	c5 = e + 16
	hn = *(*int32)(unsafe.Add(a, uint32(c5)))
	ae = bG
	aE = hn
	aF = bH
	aG = c5
	goto bC
bD:
	m.StepsLeft = b - 1
	hp = Fn1546(m, aE, ae, 4)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		c9 = ae
		da = aE
		db = aF
		dc = aG
		dd = 0
		goto r
	}
	bI = hp
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(aF))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI
	goto bG
bH:
	m.StepsLeft = b - 1
	ht = Fn2812(m, e)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hu = m.G1
	if hu == c7 {
		c9 = bJ
		da = bK
		db = bL
		dc = bM
		dd = c7
		goto r
	}
	c8 = ht
	goto bI
bJ:
	de = af
	goto q
aa:
	hH = *(*int32)(unsafe.Add(a, _consts[71]))
	aH = hH
	goto ab
ac:
	aI = 0
	hJ = m.G1
	if hJ == 2 {
		goto bK
	}
	bN = aH
	aJ = 3089
	bO = aI
	ah = 1914
	bP = x
	dg = aI
bL:
	hU = m.G1
	if hU == 2 {
		goto bM
	}
	bQ = aI
bN:
	h1 = m.G1
	if h1 == 0 {
		goto bO
	}
	aK = bN
	bS = bO
	aL = dg
bP:
	h3 = m.G1
	if aK != 0 {
		goto bQ
	}
	dh = 1
bR:
	bT = 0
	h4 = m.G1
	if base.B2i32(h4 == bT)|base.B2i32(bQ == bT) != 0 {
		goto bS
	}
	di = bT
bT:
	if di != 0 {
		goto bU
	}
	bU = bS
bV:
	h7 = m.G1
	if h7 == 0 {
		goto bW
	}
	bV = aK
	bW = aJ
bX:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(bQ == 1) != 0 {
		goto bY
	}
	dl = ah
bZ:
	ic = m.G1
	if ic == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	in = m.G1
	if in == 1 {
		k = aH
		l = W
		n = w
		o = x
		p = E
		q = t
		r = 7
		goto a
	}
	aM = dq
	goto ad
bK:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 24
	hN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	hP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bN = hO
	aJ = hP
	bO = hQ
	ah = hR
	bP = hS
	dg = hT
	goto bL
t:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = dp
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dm
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aL
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 24
	dq = 0
	goto s
bM:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bQ = h0
	goto bN
bO:
	h2 = m.G0
	y = h2 - 32
	m.G0 = y
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bR
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bN
	aK = base.B2i32(ah == bR)
	bS = bR
	aL = y
	goto bP
bQ:
	dh = h3
	goto bR
bS:
	di = dh
	goto bT
bU:
	dj = 0
	m.StepsLeft = b - 1
	h5 = Fn2940(m, ah, bP, dj, -1)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		dm = aK
		dn = aJ
		do = bS
		dp = dj
		goto t
	}
	bU = h5
	goto bV
bW:
	h8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = aL + 12
	bW = h8
	goto bX
bY:
	m.StepsLeft = b - 1
	ia = Fn5061(m, 2859, bV, bU, bW)
	a = m.M
	b = m.StepsLeft
	dk = 1
	ib = m.G1
	if ib == dk {
		dm = bV
		dn = bW
		do = bU
		dp = dk
		goto t
	}
	dl = ia
	goto bZ
b0:
	m.G0 = aL + 32
	dq = dl
	goto s
ae:
	dr = 16
	ip = *(*int32)(unsafe.Add(a, uint32(aM+dr)))
	ds = ip + dr
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	ir = iq&253 | E&2
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(ir)
	dM = aM
	goto ap
ag:
	dx = bX
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aO
	iu = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	if aN != 2 {
		goto b1
	}
	dz = 0
b2:
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = iv
	b0 = dz
	b1 = iu
	goto ak
b1:
	dz = aN
	goto b2
al:
	aQ = 0
	ix = m.G1
	if ix == 2 {
		goto b3
	}
	ai = bZ
	H = b1
	aR = bY
	aS = aP
	aT = aQ
	aU = b0
	dA = aQ
b4:
	iJ = m.G1
	if iJ == 2 {
		goto b5
	}
	b2 = aQ
b6:
	iQ = m.G1
	iR = m.G1
	if iR != 0 {
		goto b7
	}
	aV = H
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	if dB != 3 {
		goto b9
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aV)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+16)))
	aV = iU
	goto b8
e:
	jd = m.G1
	if jd == 1 {
		k = aP
		l = bY
		n = bZ
		o = b0
		p = b1
		q = t
		r = 8
		goto a
	}
	dL = b4
	goto am
b3:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 28
	iB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(z)))
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(z)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ai = iC
	H = iD
	aR = iE
	aS = iF
	aT = iG
	aU = iH
	dA = iI
	goto b4
u:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dK
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = aW
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 28
	b4 = 0
	goto e
b5:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	b2 = iP
	goto b6
b7:
	aW = dA
	dD = aQ
ca:
	if dD != 0 {
		goto cb
	}
	dE = 1
cc:
	if dE != 0 {
		goto cd
	}
	aX = ai
ce:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(b2 == 1) != 0 {
		goto cf
	}
	dI = aX
cg:
	i3 = m.G1
	if i3 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	aW = dC
	dD = base.B2i32(iV&1 == 0)
	goto ca
ci:
	dC = 10
	goto v
b9:
	if dB == 2 {
		goto ci
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aV)))
	dC = iS
	goto v
cb:
	dE = iQ
	goto cc
cd:
	iW = m.G1
	dF = 0
	if base.B2i32(iW == dF)|base.B2i32(b2 == dF) != 0 {
		goto cj
	}
	b3 = ai
ck:
	iZ = m.G1
	if iZ == 0 {
		goto cl
	}
	aX = b3
	goto ce
cj:
	dG = 0
	m.StepsLeft = b - 1
	iX = Fn5117(m, ai, H, aW, aR, aS, aT, aU, dG)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		dJ = ai
		dK = dG
		goto u
	}
	b3 = iX
	goto ck
cl:
	b4 = b3
	goto e
cf:
	m.StepsLeft = b - 1
	i1 = Fn5118(m, aX, H, aW, aR, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	dH = 1
	i2 = m.G1
	if i2 == dH {
		dJ = aX
		dK = dH
		goto u
	}
	dI = i1
	goto cg
ch:
	b4 = dI
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 28
	goto ao
aq:
	m.G0 = j + 32
	m.StepsLeft = b
	return dM
}
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cp, cq, cr, cs, ct, e, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, f, j, Z, N, aa, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, cI, cJ, cK, cL, cM, cN, cO, k, cP, cQ, aU, aV, aW int32
	var l, c, B, C, ab, ac, ad, D, ae, E, cR, aX, cS, cT, aY, cU int32
	var aZ, O, i, cV, P, cW, af, a0, ag, a1, a2, cX, a3, a4, a5, cY int32
	var a6, cZ, ah, ai, Q, v, c0, a7, c1, c2, c3, c4, c5, a8, c6, c7 int32
	var x, a9, c8, c9, da, db, dc, dd, de, R, df, S, dg, dh, di, F int32
	var dj, ba, dk, dl, G, dm, aj, ak, dn, bb, do, dp, bc, bd, dq, dr int32
	var ds, al, am, an, dt, du, dv, dw, dx, dy, be, dz, dA, dB, bf, bg int32
	var dC, w, dD, dE, dF, dG, dH, dI, dJ, bh, dK, dL, d, bi, dM, dN int32
	var ao, dO, dP, dQ, dR, dS, dT, dU, dV, bj, dW, bk, dX, ap, dY, bl int32
	var dZ, d0, d1, d2, d3, d4, d5, bm, d6, d7, d8, bn, d9, y, ea, bo int32
	var aq, eb, ar, ec, ed, ee, ef, eg, eh, ei, bp, ej, ek, el, em, en int32
	var eo, ep, bq, eq, br, bs, bt, er, bu, bv, T, es, et, eu, bw, ev int32
	var ew, bx, ex, ey, by, bz, ez, eA, eB, eC, eD, eE, eF, bA, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, H, bB, bC, I, bD, as, bE, bF, at, bG int32
	var au, av, aw, eO, ax, eP, eQ, eR, eS, eT, eU, eV, bH, eW, eX, eY int32
	var eZ, e0, e1, e2, bI, e3, bJ, bK, bL, e4, bM, bN, U, e5, e6, e7 int32
	var bO, e8, e9, bP, fa, fb, bQ, bR, fc, fd, fe, ff, fg, fh, fi, bS int32
	var fj, fk, fl, fm, fn, fo, bT, bU, bV, fp, bW, ay, az, fq, bX, bY int32
	var bZ, fr, n, V, J, fs, ft, z, fu, A, fv, fw, fx, fy, fz, W int32
	var fA, fB, fC, fD, K, b0, b1, b2, fE, fF, fG, fH, fI, fJ, fK, b3 int32
	var fL, fM, b4, b5, fN, aA, aB, fO, b6, b7, b8, b9, fP, fQ, aC, ca int32
	var aD, aE, aF, cb, cc, aG, fR, cd, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var X, f0, f1, f2, ce, f3, Y, f4, cf, cg, L, ch, aH, ci, cj, aI int32
	var ck, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aJ, gf, gg, gh, gi int32
	var gj, gk, gl, cl, gm, cm, gn, aK, gp, cn, gq, gr, gs, gt, gu, gv int32
	var gw, co, gx, gy, gz, gA, gB, gC, gD, o, p, q, r, s, t, u int32
	var gE, gF, gG, gH, gI, gJ, g, gK, gL, gM int32
	_, _ = ez, fc
	h = 0
	cp = m.G1
	if cp == 2 {
		goto k
	}
	f = l0
	j = l1
	Z = l2
	N = l3
	aa = l4
	aL = h
	aM = h
	aN = h
	aO = h
	aP = h
	aQ = h
	aR = h
	aS = h
	aT = h
l:
	cI = m.G1
	if cI == 2 {
		goto m
	}
	k = h
n:
	cP = m.G1
	if cP == 0 {
		goto o
	}
	l = Z
	c = aM
	B = aO
	C = aP
	ab = aQ
	ac = aR
p:
	ad = aL
	D = aN
	ae = aS
	E = aT
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	aX = 0
	if base.B2i32(cR == aX)|base.B2i32(k == aX) != 0 {
		goto r
	}
	aY = ad
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	O = aY
	i = ae
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	P = O
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	ai = P
	Q = D
	v = E
y:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	w = ai
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
C:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	y = Q
E:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	aq = w
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	eM = m.G1
	if eM == 0 {
		goto J
	}
	au = aq
	av = y
	aw = v
K:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
M:
	bT = au
	bU = av
	bV = aw
N:
	fp = m.G1
	if fp == 0 {
		goto O
	}
P:
	bW = bT
	ay = bU
	az = bV
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	bZ = bW
S:
	fr = m.G1
	if fr == 0 {
		goto T
	}
	n = bZ
	V = ay
	J = az
U:
	fs = m.G1
	if fs == 0 {
		goto V
	}
	z = c
W:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	Y = l
Y:
	f4 = m.G1
	if f4 == 0 {
		goto Z
	}
aa:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(k == 6) != 0 {
		goto ab
	}
ac:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(k == 7) != 0 {
		goto ad
	}
ae:
	gD = m.G1
	if gD == 0 {
		goto af
	}
	m.StepsLeft = b
	return
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 56
	ct = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = cu
	j = cH
	Z = cv
	N = cw
	aa = cx
	aL = cy
	aM = cz
	aN = cA
	aO = cB
	aP = cC
	aQ = cD
	aR = cE
	aS = cF
	aT = cG
	goto l
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = u
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = t
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 56
	m.StepsLeft = b
	return
m:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	k = cO
	goto n
o:
	cQ = m.G0
	aU = cQ - 32
	m.G0 = aU
	aV = j + 100
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = j + 96
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z
	l = j + 24
	c = aU
	B = aW
	C = f + 12
	ab = aV
	ac = f + 28
	goto p
r:
	m.StepsLeft = b - 1
	cS = Fn4419(m, 2017, j, 2018, j, 3)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		o = l
		p = ad
		q = c
		r = D
		s = ae
		t = E
		u = 0
		goto a
	}
	aY = cS
	goto s
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	O = base.B2i32(aZ == 0)
	i = aZ
	goto u
v:
	if O != 0 {
		bW = O
		ay = D
		az = E
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 21474836480
	P = base.B2i32(N == 0)
	goto w
x:
	if P != 0 {
		au = P
		av = D
		aw = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ag == af {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	cX = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	a3 = a2 + 32
	a4 = a2
	a5 = cX
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(a3)))
	a6 = base.B2i32(a5 != cY)
	if a6 == 0 {
		goto ai
	}
	ah = af
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	ai = ah
	Q = a6
	v = a0
	goto y
ag:
	a1 = 0
	a3 = 32
	a4 = a1
	a5 = a1
	goto ah
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(a4+36)))
	ah = cZ
	goto aj
z:
	a7 = 0
	c1 = m.G1
	if c1 == 2 {
		goto ak
	}
	x = 6168
	a9 = a7
al:
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	R = a7
an:
	df = m.G1
	if df != 0 {
		goto ao
	}
	S = base.B2i32(x < 0)
ap:
	dg = m.G1
	if dg == 0 {
		goto aq
	}
	F = S
ar:
	dj = m.G1
	ba = 0
	if base.B2i32(dj == ba)|base.B2i32(R == ba) != 0 {
		goto as
	}
	G = x
at:
	dm = m.G1
	if dm == 0 {
		goto au
	}
	aj = G
	ak = F
av:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(R == 1) != 0 {
		goto aw
	}
ax:
	dp = m.G1
	if dp == 0 {
		goto ay
	}
	bc = aj
	bd = ak
az:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(R == 2) != 0 {
		goto aA
	}
aB:
	ds = m.G1
	if ds == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bg = 1
	dC = m.G1
	if dC == bg {
		o = l
		p = ai
		q = c
		r = Q
		s = i
		t = v
		u = bg
		goto a
	}
	w = bf
	goto A
ak:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	x = c6
	a9 = c7
	goto al
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = an
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(be))) = al
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = am
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	bf = 0
	goto h
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	R = de
	goto an
ao:
	S = a9
	goto ap
aq:
	if S != 0 {
		aj = x
		ak = S
		goto av
	}
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	di = *(*int32)(unsafe.Add(a, uint32(dh+552)))
	F = di
	goto ar
as:
	m.StepsLeft = b - 1
	dk = Fn1430(m, F, x)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		al = x
		am = F
		an = 0
		goto b
	}
	G = dk
	goto at
au:
	if G == 0 {
		bc = G
		bd = F
		goto az
	}
	bf = G
	goto h
aw:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	bb = 1
	do = m.G1
	if do == bb {
		al = aj
		am = ak
		an = bb
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		al = bc
		am = bd
		an = 2
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	goto C
D:
	dF = m.G1
	if dF == 2 {
		goto aD
	}
	d = w
	bi = 0
aE:
	dM = m.G0
	dN = m.G1
	if dN != 0 {
		goto aF
	}
	ao = dM
aG:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aH
	}
	bj = 0
aI:
	if base.B2i32(dO == 0)|base.B2i32(bj == 0) != 0 {
		goto aJ
	}
	bl = d
aK:
	dZ = m.G1
	if dZ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d9 = m.G1
	if d9 == 1 {
		o = l
		p = w
		q = c
		r = Q
		s = i
		t = v
		u = 2
		goto a
	}
	y = bn
	goto E
aM:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = d
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ao
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	bn = 0
	goto i
aD:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bh)))
	dL = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	d = dK
	bi = dL
	goto aE
aF:
	ao = bi
	goto aG
aH:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bj = dV
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	switch dW {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	case 3:
		goto aP
	}
	m.StepsLeft = b - 1
	Fn5941(m, 16912567, 16864219, 108, 16825460)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dY = m.G1
	if dY == 1 {
		goto aM
	}
	bl = ap
	goto aK
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 6152
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[76])) = d
	m.StepsLeft = b - 1
	Fn6071(m, d)
	a = m.M
	b = m.StepsLeft
	ap = -1
	goto c
aP:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	ap = dX
	goto c
aO:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 2
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bk
	ap = bk
	goto c
aL:
	m.G0 = ao
	bn = bl
	goto i
F:
	if y != 0 {
		n = w
		V = y
		J = v
		goto U
	}
	bo = c + 4
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	aq = bo
	goto G
H:
	ar = 0
	ec = m.G1
	if ec == 2 {
		goto aQ
	}
	bp = ar
aR:
	ej = m.G1
	if ej == 2 {
		goto aS
	}
	bq = ar
aT:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
	bv = ar
	T = bp
aV:
	es = m.G1
	if es == 0 {
		goto aW
	}
aX:
	ey = m.G1
	by = 0
	if base.B2i32(ey == by)|base.B2i32(bq == by) != 0 {
		goto aY
	}
d:
	eL = m.G1
	if eL == 1 {
		o = l
		p = aq
		q = c
		r = y
		s = i
		t = v
		u = 3
		goto a
	}
	goto I
aQ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bp = ei
	goto aR
aZ:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bA
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = T
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + bA
	goto d
aS:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bq = ep
	goto aT
aU:
	br = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+72)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt&8192 != 0 {
		goto a0
	}
	er = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	bu = er
a1:
	bv = bu
	T = br
	goto aV
a0:
	bu = int32(uint32(bt)>>15) & 127
	goto a1
aW:
	if bv == 0 {
		goto a2
	}
	bw = T + 52
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	ew = ev & 191
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(ew)
	bx = f + 16
	ex = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ex | 2
a3:
	goto aX
a2:
	et = *(*int32)(unsafe.Add(a, uint32(f+16)))
	eu = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if et&(eu^-1) != 0 {
		goto a3
	}
	goto d
aY:
	bz = 1
	m.StepsLeft = b - 1
	ez = Fn4380(m, T, bz)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == bz {
		goto aZ
	}
	goto d
J:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	if bB != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn6053(m, H)
	a = m.M
	b = m.StepsLeft
e:
	bT = H
	bU = y
	bV = v
	goto N
a4:
	bC = *(*int32)(unsafe.Add(a, uint32(bB+552)))
	m.StepsLeft = b - 1
	I = Fn6057(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, H)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto e
	}
	bD = bC + 4
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(as) < uint32(I) {
		goto a5
	}
	bE = I
a6:
	*(*int32)(unsafe.Add(a, uint32(bD))) = as - bE
	bF = bC + 632
	at = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(at) < uint32(I) {
		goto a7
	}
	bG = I
a8:
	*(*int32)(unsafe.Add(a, uint32(bF))) = at - bG
	goto e
a5:
	bE = as
	goto a6
a7:
	bG = at
	goto a8
L:
	ax = 0
	eP = m.G1
	if eP == 2 {
		goto a9
	}
	bH = ax
ba:
	eW = m.G1
	if eW == 2 {
		goto bb
	}
	bI = ax
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	bN = ax
	U = bH
be:
	e5 = m.G1
	if e5 == 0 {
		goto bf
	}
bg:
	fb = m.G1
	bQ = 0
	if base.B2i32(fb == bQ)|base.B2i32(bI == bQ) != 0 {
		goto bh
	}
f:
	fo = m.G1
	if fo == 1 {
		o = l
		p = au
		q = c
		r = av
		s = i
		t = aw
		u = 4
		goto a
	}
	goto M
a9:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bH = eV
	goto ba
bi:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + bS
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = U
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bS
	goto f
bb:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bI = e2
	goto bc
bd:
	bJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+72)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL&8192 != 0 {
		goto bj
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	bM = e4
bk:
	bN = bM
	U = bJ
	goto be
bj:
	bM = int32(uint32(bL)>>15) & 127
	goto bk
bf:
	if bN == 0 {
		goto bl
	}
	bO = U + 52
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	e9 = e8 & 191
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(e9)
	bP = f + 16
	fa = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = fa | 2
bm:
	goto bg
bl:
	e6 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if e6&(e7^-1) != 0 {
		goto bm
	}
	goto f
bh:
	bR = 1
	m.StepsLeft = b - 1
	fc = Fn4380(m, U, bR)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == bR {
		goto bi
	}
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	goto P
R:
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = base.B2i32(bX == 0)
	if bX == 0 {
		ad = bY
		D = ay
		ae = i
		E = az
		goto q
	}
	bZ = bY
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(j+96))) = 0
	m.G0 = c + 32
	m.StepsLeft = b
	return
V:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = ft
	goto W
X:
	A = 0
	fv = m.G1
	if fv == 2 {
		goto bn
	}
	K = z
	b0 = A
	b1 = A
	b2 = A
bo:
	fE = m.G1
	if fE == 2 {
		goto bp
	}
	b3 = A
bq:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto br
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	b5 = b4 + 16
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if aB == aA {
		goto bs
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	b7 = b6
	b8 = fO
	b9 = b6 + 32
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(b9)))
	if fP == b8 {
		goto bu
	}
	aC = aA
bv:
	ca = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	aD = ca
	aE = fN
	aF = aC
	cb = base.B2i32(aC == ca)
bw:
	if cb != 0 {
		goto bx
	}
	cc = 1
by:
	aG = 0
	fR = m.G1
	if base.B2i32(fR == aG)|base.B2i32(b3 == aG) != 0 {
		goto bz
	}
	cd = aG
bA:
	if cd != 0 {
		goto bB
	}
bC:
	fT = m.G1
	if fT == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f3 = m.G1
	if f3 == 1 {
		o = l
		p = n
		q = z
		r = V
		s = i
		t = J
		u = 5
		goto a
	}
	Y = ce
	goto Y
bn:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	K = fA
	b0 = fB
	b1 = fD
	b2 = fC
	goto bo
bE:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = K
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aE
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	ce = 0
	goto j
bp:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	b3 = fK
	goto bq
br:
	aD = b0
	aE = b1
	aF = b2
	cb = A
	goto bw
bs:
	b7 = 0
	b8 = A
	b9 = 32
	goto bt
bu:
	fQ = *(*int32)(unsafe.Add(a, uint32(b7+36)))
	aC = fQ
	goto bv
bx:
	cc = fL
	goto by
bz:
	cd = cc
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5346(m, K, aD, aF)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bE
	}
	goto bC
bD:
	ce = aE
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = J
	if n == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	if cf != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
g:
	goto aa
bF:
	cg = *(*int32)(unsafe.Add(a, uint32(cf+552)))
	m.StepsLeft = b - 1
	L = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto g
	}
	ch = cg + 4
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(aH) < uint32(L) {
		goto bG
	}
	ci = L
bH:
	*(*int32)(unsafe.Add(a, uint32(ch))) = aH - ci
	cj = cg + 632
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if uint32(aI) < uint32(L) {
		goto bI
	}
	ck = L
bJ:
	*(*int32)(unsafe.Add(a, uint32(cj))) = aI - ck
	goto g
bG:
	ci = aH
	goto bH
bI:
	ck = aI
	goto bJ
ab:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, j, aa)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		o = Y
		p = n
		q = z
		r = V
		s = i
		t = J
		u = 6
		goto a
	}
	goto ac
ad:
	f8 = m.G1
	if f8 == 2 {
		goto bK
	}
	aJ = f
bL:
	gf = m.G1
	if gf == 2 {
		goto bM
	}
	cl = 0
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	aK = aJ
bP:
	gp = m.G1
	cn = 0
	if base.B2i32(gp == cn)|base.B2i32(cl == cn) != 0 {
		goto bQ
	}
bR:
	gr = m.G1
	if gr == 0 {
		goto bS
	}
bT:
	gC = m.G1
	if gC == 1 {
		o = Y
		p = n
		q = z
		r = V
		s = i
		t = J
		u = 7
		goto a
	}
	goto ae
bK:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	aJ = ge
	goto bL
bU:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + co
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aK
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + co
	goto bT
bM:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cl = gl
	goto bN
bO:
	cm = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(cm+16))) = Y
	gn = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	aK = gn
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5859(m, aK)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bU
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, b0, b1, b2, b3, b4, l, b5, b6, b7, b8, b9, ca, cb, d, e int32
	var aS, aT, aU, aV, aW, cc, cd, ce, cf, cg, ch, ci, h, cj, ck, aX int32
	var aY, aZ, P, G, n, ae, cl, af, ag, a0, cm, ah, a1, a2, cn, a3 int32
	var a4, a5, ai, aj, a6, co, a7, H, Q, R, a8, cp, ak, al, a9, cq int32
	var am, ba, bb, cr, bc, bd, be, an, ao, bf, cs, bg, I, J, bh, ap int32
	var aq, ar, ct, bi, cu, cv, i, cw, cx, bj, bk, cy, cz, bl, bm, bn int32
	var S, cA, as, cB, cC, cD, cE, cF, T, cG, cH, cI, cJ, w, U, bo int32
	var at, cK, cL, cM, cN, cO, cP, cQ, au, cR, bp, cS, V, bq, cT, br int32
	var cU, cV, av, cW, x, cX, y, aw, cY, cZ, c0, c1, bs, c2, bt, W int32
	var c3, bu, bv, bw, bx, c4, c5, c6, c7, c8, c9, X, da, db, dc, ax int32
	var by, dd, ay, de, z, K, df, Y, dg, bz, dh, di, bA, c, az, aA int32
	var dj, aB, A, dk, aC, dl, aD, g, dm, L, dn, bB, do, bC, bD, bE int32
	var N, aE, dp, dq, dr, aF, ds, O, dt, du, bF, dv, dw, bG, f, j int32
	var dx, bH, dy, bI, bJ, bK, bL, o, k, p, dz, aG, dA, dB, dC, dD int32
	var dE, aH, dF, dG, dH, B, bM, aI, dI, dJ, dK, dL, dM, dN, dO, aJ int32
	var dP, Z, dQ, bN, aK, bO, bP, aL, aM, dR, bQ, dS, dT, aN, dU, C int32
	var bR, dV, D, aO, dW, dX, dY, dZ, bS, d0, bT, aa, d1, bU, bV, bW int32
	var bX, d2, d3, d4, d5, d6, d7, aP, d8, d9, ea, ab, eb, aQ, ec, ac int32
	var E, ad, ed, ee, aR, ef, bY, eg, eh, bZ, F, ei, q, r, s, t int32
	var ej, ek, el, em, en, eo, u, ep, eq, er int32
	v = 0
	b0 = m.G1
	if b0 == 2 {
		goto y
	}
	d = l0
	e = l1
	aS = v
	aT = v
	aU = v
	aV = v
	aW = v
z:
	cc = m.G1
	if cc == 2 {
		goto A
	}
	h = v
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	P = aS
	G = aT
	n = aU
	ae = aV
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	ap = P
	aq = ae
	ar = aW
F:
	ct = m.G1
	bi = 0
	if base.B2i32(ct == bi)|base.B2i32(h == bi) != 0 {
		goto G
	}
	i = ap
H:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto I
	}
	bj = base.B2i32(i == 3)
J:
	if bj != 0 {
		goto K
	}
	bk = 1
L:
	if bk == 0 {
		c = d
		az = i
		aA = G
		goto r
	}
	cy = m.G1
	if cy|G == 0 {
		goto M
	}
	S = G
N:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
	ay = d
P:
	de = m.G1
	if de == 0 {
		c = ay
		az = i
		aA = S
		goto r
	}
	z = ay
	K = S
h:
	df = m.G1
	if df == 0 {
		goto Q
	}
	Y = i
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 2) != 0 {
		goto S
	}
	bA = z
T:
	c = bA
	az = Y
	aA = K
r:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	aB = az
	A = aA
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	aD = aB
	g = A
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	aE = aD
Z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
	aF = aE
ab:
	ds = m.G1
	if ds == 0 {
		f = aF
		j = g
		goto i
	}
	O = aF
j:
	dt = m.G1
	if dt == 0 {
		goto ac
	}
ad:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
	bG = O
af:
	f = bG
	j = g
i:
	dx = m.G1
	if dx == 0 {
		goto ag
	}
	bL = c
ah:
	o = bL
	k = f
	p = j
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	aQ = k
aj:
	ec = m.G1
	if ec == 0 {
		F = aQ
		goto c
	}
	ac = o
	E = aQ
	ad = p
k:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aR = ac
al:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	bZ = E
an:
	F = bZ
c:
	ei = m.G1
	if ei == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = b5
	e = cb
	aS = b6
	aT = b7
	aU = b8
	aV = b9
	aW = ca
	goto z
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = t
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ar
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 28
	m.StepsLeft = b
	return 0
A:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	h = ci
	goto B
C:
	ck = m.G0
	aX = ck - 32
	m.G0 = aX
	aY = 1
	aZ = d & aY
	P = aY
	G = aZ
	n = aX
	ae = base.B2i32(aZ == 0)
	goto D
E:
	if ae == 0 {
		goto ap
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&16384 == 0 {
		goto aq
	}
	ah = 1
	a1 = af & 229376
	if a1 == 0 {
		H = ah
		goto d
	}
	a2 = d + 8
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cn == 0 {
		goto ar
	}
	Q = 0
l:
	if Q != 0 {
		F = P
		goto c
	}
as:
	R = 1
	a8 = e & R
	if a8 != 0 {
		goto at
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&16384 == 0 {
		goto au
	}
	am = 1
	ba = ak & 229376
	if ba == 0 {
		I = am
		goto e
	}
	bb = e + 8
	cr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cr == 0 {
		goto av
	}
	J = 0
m:
	if J != 0 {
		F = R
		goto c
	}
	bh = J
aw:
	ap = R
	aq = a8
	ar = bh
	goto F
ap:
	if d != 1 {
		goto as
	}
	F = P
	goto c
d:
	Q = H
	goto l
s:
	H = 1
	goto d
t:
	aj = ai<<2 + a5 - 4
	a6 = ai
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if co != 0 {
		goto ay
	}
	a7 = a6 - 1
	if a7 != 0 {
		aj = aj - 4
		a6 = a7
		goto ax
	}
	goto s
ar:
	if a1 == 32768 {
		H = ah
		goto d
	}
	a4 = int32(uint32(af)>>15) & 7
	if a4 == 0 {
		H = ah
		goto d
	}
	a5 = a2
	ai = a4
	goto t
az:
	a3 = 1
	if ag != a3 {
		a5 = a0
		ai = ag
		goto t
	}
	H = a3
	goto d
aq:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cm == 0 {
		goto az
	}
	Q = 0
	goto l
ay:
	Q = 0
	goto l
at:
	cp = base.B2i32(e != 1)
	if e != 1 {
		bh = cp
		goto aw
	}
	F = R
	goto c
e:
	J = I
	goto m
u:
	I = 1
	goto e
v:
	ao = an<<2 + be - 4
	bf = an
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cs != 0 {
		goto aB
	}
	bg = bf - 1
	if bg != 0 {
		ao = ao - 4
		bf = bg
		goto aA
	}
	goto u
av:
	if ba == 32768 {
		I = am
		goto e
	}
	bd = int32(uint32(ak)>>15) & 7
	if bd == 0 {
		I = am
		goto e
	}
	be = bb
	an = bd
	goto v
aC:
	bc = 1
	if al != bc {
		be = a9
		an = al
		goto v
	}
	I = bc
	goto e
au:
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if al == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cq == 0 {
		goto aC
	}
	J = 0
	goto m
aB:
	J = 0
	goto m
G:
	m.StepsLeft = b - 1
	cu = Fn3313(m, d, e)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		q = d
		r = ap
		s = G
		t = 0
		goto a
	}
	i = cu
	goto H
I:
	bj = ar
	goto J
K:
	bk = cw
	goto L
M:
	cz = base.B2i32(d == 0)
	if d == 0 {
		z = d
		K = cz
		goto h
	}
	bl = d & 2
	if bl != 0 {
		z = d
		K = bl
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = base.B2i32(bm&31 != 10)
	if bm&31 != 10 {
		z = d
		K = bn
		goto h
	}
	S = bn
	goto N
O:
	as = 0
	cB = m.G1
	if cB == 2 {
		goto aD
	}
	w = d
	U = i
	bo = as
	at = as
aE:
	cK = m.G1
	if cK == 2 {
		goto aF
	}
	au = as
aG:
	cR = m.G1
	bp = 1
	cS = m.G1
	if cS != 0 {
		goto aH
	}
	V = base.B2i32(w&bp == 0)
aI:
	if V != 0 {
		goto aJ
	}
	bq = bp
aK:
	if bq != 0 {
		goto aL
	}
	x = w
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	y = V
	aw = at
aO:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
aQ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
	bt = y
aS:
	W = bt
n:
	c3 = m.G1
	if c3 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	by = 1
	dd = m.G1
	if dd == by {
		q = d
		r = i
		s = S
		t = by
		goto a
	}
	ay = ax
	goto P
aD:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = cG
	U = cJ
	bo = cH
	at = cI
	goto aE
w:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bx
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	ax = 0
	goto o
aF:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	au = cQ
	goto aG
aH:
	V = bo
	goto aI
aJ:
	bq = cR
	goto aK
aL:
	cT = m.G1
	br = 0
	if base.B2i32(cT == br)|base.B2i32(au == br) != 0 {
		goto aU
	}
	av = w
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	x = av
	goto aM
aU:
	m.StepsLeft = b - 1
	cU = Fn2668(m, w, U, 47)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bu = w
		bv = V
		bw = at
		bx = 0
		goto w
	}
	av = cU
	goto aV
aW:
	ax = av
	goto o
aN:
	y = 2
	aw = base.B2i32(x == 0)
	goto aO
aP:
	if aw != 0 {
		W = y
		goto n
	}
	if x&2 != 0 {
		W = y
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cZ&31 != 10 {
		W = y
		goto n
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	c1 = Fn406(m, x, U)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c2 = m.G1
	if c2 == bs {
		bu = x
		bv = y
		bw = aw
		bx = bs
		goto w
	}
	bt = c1
	goto aS
aT:
	ax = W
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	Y = n + 16
	goto R
S:
	bz = 1
	m.StepsLeft = b - 1
	dh = Fn5050(m, z, 47, bz, Y)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == bz {
		q = z
		r = Y
		s = K
		t = 2
		goto a
	}
	bA = dh
	goto T
U:
	aB = c
	A = e - 1
	goto V
W:
	switch A {
	case 0:
		goto aX
	default:
	case 2:
		f = aB
		j = A
		goto i
	}
p:
	aD = e
	g = c - 1
	goto X
aX:
	aC = 1
	if c&aC != 0 {
		o = c
		k = aC
		p = A
		goto b
	}
	if c == 0 {
		goto p
	}
	if c&2 != 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&31 == 10 {
		o = c
		k = aC
		p = A
		goto b
	}
	goto p
Y:
	switch g {
	case 0:
		goto aY
	default:
	case 2:
		f = aD
		j = g
		goto i
	}
	bB = c & 1
	if bB != 0 {
		N = bB
		goto f
	}
	do = base.B2i32(c == 0)
	if c == 0 {
		O = do
		goto j
	}
	bC = c & 2
	if bC != 0 {
		O = bC
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(bD&31 != 10)
	if bD&31 != 10 {
		O = bE
		goto j
	}
	N = bE
f:
	aE = N
	goto Z
aY:
	L = 1
	if aq != 0 {
		o = c
		k = L
		p = g
		goto b
	}
	if e == 0 {
		N = L
		goto f
	}
	if e&2 != 0 {
		N = L
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if dn&31 != 10 {
		N = L
		goto f
	}
	o = c
	k = L
	p = g
	goto b
aa:
	m.StepsLeft = b - 1
	dq = Fn2669(m, c, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = c
		r = aE
		s = g
		t = 3
		goto a
	}
	aF = dq
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	goto ad
ae:
	bF = 1
	m.StepsLeft = b - 1
	dv = Fn5050(m, c, 42, bF, n)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bF {
		q = c
		r = O
		s = g
		t = 4
		goto a
	}
	bG = dv
	goto af
ag:
	bH = f & 1
	if bH != 0 {
		o = bH
		k = f
		p = j
		goto b
	}
	dy = base.B2i32(f == 0)
	if f == 0 {
		ac = dy
		E = f
		ad = j
		goto k
	}
	bI = f & 2
	if bI != 0 {
		ac = bI
		E = f
		ad = j
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = base.B2i32(bJ&31 != 10)
	if bJ&31 != 10 {
		ac = bK
		E = f
		ad = j
		goto k
	}
	bL = bK
	goto ah
ai:
	aG = 0
	dA = m.G1
	if dA == 2 {
		goto aZ
	}
	B = k
	bM = aG
	aI = aG
a0:
	dI = m.G1
	if dI == 2 {
		goto a1
	}
	aJ = aG
a2:
	dP = m.G1
	if dP != 0 {
		goto a3
	}
	Z = base.B2i32(B&1 == 0)
a4:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	aL = B
	aM = Z
a6:
	dR = m.G1
	bQ = 0
	if base.B2i32(dR == bQ)|base.B2i32(aJ == bQ) != 0 {
		goto a7
	}
	aN = aL
a8:
	dU = m.G1
	if dU == 0 {
		goto a9
	}
	C = aN
	bR = aM
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	D = bR
	aO = aI
bc:
	dW = m.G1
	if dW == 0 {
		goto bd
	}
be:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aJ == 1) != 0 {
		goto bf
	}
	bT = D
bg:
	aa = bT
q:
	d1 = m.G1
	if d1 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		q = o
		r = k
		s = p
		t = 5
		goto a
	}
	aQ = ab
	goto aj
aZ:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	dG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = dF
	bM = dH
	aI = dG
	goto a0
x:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bX
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bW
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	ab = 0
	goto g
a1:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aJ = dO
	goto a2
a3:
	Z = bM
	goto a4
a5:
	if Z != 0 {
		C = B
		bR = Z
		goto ba
	}
	bN = B >> 31
	aK = B>>1 ^ bN - bN
	bO = base.B2i32(1073741823 < uint32(aK))
	if bO != 0 {
		aL = aK
		aM = bO
		goto a6
	}
	bP = 1
	ab = aK<<(uint(bP)%32) | bP
	goto g
a7:
	m.StepsLeft = b - 1
	dS = Fn360(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bU = aL
		bV = aM
		bW = aI
		bX = 0
		goto x
	}
	aN = dS
	goto a8
a9:
	ab = aN
	goto g
bb:
	D = 2
	aO = base.B2i32(C == 0)
	goto bc
bd:
	if aO != 0 {
		aa = D
		goto q
	}
	if C&2 != 0 {
		aa = D
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if dX&31 != 10 {
		aa = D
		goto q
	}
	goto be
bf:
	m.StepsLeft = b - 1
	dZ = Fn425(m, C)
	a = m.M
	b = m.StepsLeft
	bS = 1
	d0 = m.G1
	if d0 == bS {
		bU = C
		bV = D
		bW = aO
		bX = bS
		goto x
	}
	bT = dZ
	goto bg
bh:
	ab = aa
	goto g
ak:
	ee = *(*int32)(unsafe.Add(a, _consts[77]))
	aR = ee
	goto al
am:
	bY = 0
	m.StepsLeft = b - 1
	eg = Fn5050(m, E, aR, bY, bY)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		q = aR
		r = E
		s = ad
		t = 6
		goto a
	}
	bZ = eg
	goto an
ao:
	m.G0 = n + 32
	m.StepsLeft = b
	return F
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ar, as, at, au, av, r, aw, ax, ay, az, aA, h, x, i, y int32
	var s, aB, aC, aD, aE, aF, aG, aH, j, aI, aJ, z, aK, X, A, aL int32
	var aM, aN, aO, aP, B, aQ, aR, aS, aT, N, O, Y, C, aU, aV, aW int32
	var aX, aY, aZ, a0, Z, a1, a2, a3, P, Q, a4, aa, a5, a6, ab, a7 int32
	var a8, a9, ba, bb, bc, bd, D, be, bf, bg, ac, bh, t, bi, bj, E int32
	var bk, bl, ad, bm, c, bn, ae, af, ag, bo, bp, ah, F, R, S, bq int32
	var br, bs, T, bt, u, e, f, ai, U, bu, bv, G, bw, bx, by, bz int32
	var bA, bB, bC, V, bD, v, bE, aj, bF, H, I, bG, bH, bI, d, bJ int32
	var W, ak, al, bK, bL, bM, J, K, bN, bO, bP, g, bQ, am, an, bR int32
	var bS, k, l, n, o, p, q, bT, bU, bV, bW, bX, bY, w, bZ, b0 int32
	var b1 int32
	var ao, b2, b3, b4, b5, ap, b6, b7, aq, b8, b9 int64
	L = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	h = l0
	x = l1
	i = l2
	y = L
	s = L
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = L
f:
	aI = m.G1
	if aI == 0 {
		goto g
	}
	z = x
h:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(j == X) != 0 {
		goto i
	}
	t = y
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	E = z
l:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	c = E
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	F = h
	R = i
	S = s
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	T = R
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	u = F
	e = c
	f = T
	ai = t
	U = S
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	G = ai
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	V = u
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	v = V
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	H = G
	I = U
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
	d = H
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	J = v
	K = e
H:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
	g = K
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aw
	x = aA
	i = ax
	y = ay
	s = az
	goto d
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return 0
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto f
g:
	if x != 0 {
		u = h
		e = x
		f = i
		ai = y
		U = s
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+128)))
	z = aJ
	goto h
i:
	A = 0
	aL = m.G1
	if aL == 2 {
		goto L
	}
	N = A
	O = z
	Y = A
	C = A
M:
	aU = m.G1
	if aU == 2 {
		goto N
	}
	Z = A
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	P = O
	Q = Y
Q:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(Z == aa) != 0 {
		goto R
	}
	ab = C
S:
	a7 = m.G1
	if a7 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		k = h
		l = z
		n = i
		o = y
		p = s
		q = 0
		goto a
	}
	t = ac
	goto j
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = aR
	O = aS
	Y = aT
	C = aQ
	goto M
U:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ac = 0
	goto b
N:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto O
P:
	a2 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	a3 = Fn600(m, O)
	a = m.M
	b = m.StepsLeft
	P = a3
	Q = a2
	goto Q
R:
	m.StepsLeft = b - 1
	a5 = Fn4007(m, Q, C, N, P)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto U
	}
	ab = a5
	goto S
T:
	ac = ab
	goto b
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h+172)))
	E = bj
	goto l
m:
	m.StepsLeft = b - 1
	bl = Fn2626(m, E, 101, 28)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		k = h
		l = E
		n = i
		o = t
		p = s
		q = ad
		goto a
	}
	c = bl
	goto n
o:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ao
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25856
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b3
	ae = h + 176
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = af
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = bp & 32767
	*(*int32)(unsafe.Add(a, uint32(c))) = bo<<15 | ah
	F = c + 24
	R = ah
	S = ag
	goto p
q:
	m.StepsLeft = b - 1
	br = Fn3653(m, c, t)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = F
		l = c
		n = R
		o = t
		p = S
		q = 2
		goto a
	}
	T = br
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	m.StepsLeft = b
	return c
u:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(uint32(bv)>>8)&127 - 63
	goto v
w:
	switch G {
	case 0:
	case 1:
		goto V
	default:
		v = u
		goto B
	}
	goto x
V:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bx&-32513 | 26112
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b5
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by&32767 | bz<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bB = Fn3795(m, u, e, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = u
		l = e
		n = f
		o = G
		p = U
		q = 3
		goto a
	}
	V = bB
	goto z
A:
	m.StepsLeft = b
	return V
C:
	aj = v + 172
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = bF
	I = aj
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn2626(m, H, 43, 36)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = v
		l = e
		n = f
		o = H
		p = I
		q = 4
		goto a
	}
	d = bH
	goto F
G:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = b7
	W = v + 176
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + al
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = al
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ak
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL&32767 | bK<<15
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = W
	K = bM
	goto H
I:
	m.StepsLeft = b - 1
	bO = Fn2626(m, K, 102, 36)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = J
		l = K
		n = f
		o = d
		p = I
		q = 5
		goto a
	}
	g = bO
	goto J
K:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = am + an
	*(*int32)(unsafe.Add(a, uint32(g+32))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = am
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR&32767 | bS<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = an
	m.StepsLeft = b
	return g
}
func Fn3784(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, g, L, aL int32
	var aM, au, av, bt, bu, bv, bw, bx, by, bz, F, bA, aN, aw, N, bB int32
	var aO, d, e, aP, aQ, aR, bC, aS, aT, h, b, f, bD, bE, p, bF int32
	var bG, bH, aU, O, v, w, G, P, H, Q, R, bI, aV, bJ, bK, ax int32
	var S, aW, ay, bL, q, T, aX, aY, bM, az, x, U, bN, bO, I, V int32
	var W, bP, aZ, bQ, bR, aA, X, a0, aB, bS, Y, r, a1, aC, bT, bU int32
	var aD, bV, aE, y, Z, aa, bW, ab, aF, aG, aH, bX, bY, ac, s, J int32
	var K, bZ, b0, a2, aI, a3, a4, a5, b1, a6, a7, a8, l, n, i, k int32
	var o, b2, ad, b3, a9, ba, z, t, A, B, C, b4, bb, ae, af, ag int32
	var ah, ai, aj, b5, ak, al, aJ, bc, bd, be, b6, b7, aK, b8, b9, ca int32
	var j, cb, cc, bf, bg, am, cd, an, ao, ap, aq, ar, as, at, ce, cf int32
	var cg, ch, ci, cj, D, ck, cl, cm int32
	var bh, cn, co int64
	E = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	g = l0
	L = l1
	aL = E
	aM = E
	au = E
	av = E
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	F = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	aw = aL
	N = aM
m:
	bB = m.G1
	if N != 0 {
		goto n
	}
	aO = 1
o:
	if aO != 0 {
		goto p
	}
	ak = g
	al = L
	aJ = aw
	bc = N
	bd = au
	be = av
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aK = bc
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aJ
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	am = al
d:
	cd = m.G1
	if cd == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	g = bn
	L = bo
	aL = bp
	aM = bq
	au = bs
	av = br
	goto i
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = at
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ar
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = c
	return
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto k
l:
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = aN
	N = base.B2i32(aN == 0)
	goto m
n:
	aO = bB
	goto o
p:
	d = L
	e = aw
	aP = N
	aQ = au
	aR = av
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = m.G1
	if bC == 0 {
		goto z
	}
	h = aP
	b = aQ
	f = aR
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	P = d
	H = e
	Q = h
	R = f
C:
	bI = m.G1
	aV = 0
	if base.B2i32(bI == aV)|base.B2i32(F == aV) != 0 {
		goto D
	}
E:
	bK = m.G1
	if bK == 0 {
		l = P
		n = H
		i = Q
		k = b
		o = R
		goto a
	}
	ax = P
	S = H
	aW = Q
	ay = R
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	q = ax
	T = S
	aX = aW
	aY = ay
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	I = T
	V = aX
	W = aY
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		l = q
		n = I
		i = V
		k = b
		o = W
		goto a
	}
	aA = q
	X = I
	a0 = V
	aB = W
M:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	Y = aA
	r = X
	a1 = a0
	aC = aB
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	aD = a1
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	ab = r
	aF = aD
	aG = b
	aH = aC
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	ac = ab
	s = aF
	J = aG
	K = aH
e:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	a2 = Y
	aI = ac
	a3 = s
	a4 = J
	a5 = K
W:
	b1 = m.G1
	if b1 == 0 {
		goto X
	}
	a7 = a2
	a8 = a3
Y:
	l = a7
	n = aI
	i = a8
	k = a4
	o = a5
a:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	a9 = l
	ba = n
aa:
	z = a9
	t = ba
	A = i
	B = k
	C = o
c:
	b4 = m.G1
	if t != 0 {
		goto ab
	}
	bb = 1
ac:
	if bb == 0 {
		d = z
		e = t
		aP = A
		aQ = B
		aR = C
		goto y
	}
	ae = g
	af = z
	ag = t
	ah = A
	ai = B
	aj = C
f:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	ak = ae
	al = af
	aJ = ag
	bc = ah
	bd = ai
	be = aj
	goto q
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = int32(uint32(aS)>>8) & 127
	h = aT
	b = aS & 128
	f = aT - 1
	goto A
B:
	switch f {
	case 0:
		a2 = d
		aI = e
		a3 = h
		a4 = b
		a5 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		ax = d
		S = e
		aW = h
		ay = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		ae = g
		af = d
		ag = e
		ah = h
		ai = b
		aj = f
		goto f
	case 6:
		q = d
		T = e
		aX = h
		aY = f
		goto H
	case 17:
		goto af
	case 18:
		Y = d
		r = e
		a1 = h
		aC = f
		goto O
	case 20:
		aA = d
		X = e
		a0 = h
		aB = f
		goto M
	default:
	}
	bE = base.B2i32(h != 95)
	if h != 95 {
		ae = bE
		af = d
		ag = e
		ah = h
		ai = b
		aj = f
		goto f
	}
	am = d
	goto d
ae:
	O = e + 32
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	w = e + 28
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G == 0 {
		goto ag
	}
	if v == 0 {
		goto ah
	}
	P = v
	H = w
	Q = O
	R = G
	goto C
af:
	p = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	bF = base.B2i32(b == 0)
	if b == 0 {
		z = d
		t = p
		A = bF
		B = b
		C = f
		goto c
	}
	bG = base.B2i32(p == 0)
	if p == 0 {
		z = d
		t = p
		A = bG
		B = b
		C = f
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = bH | 128
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	z = d
	t = p
	A = aU
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		l = v
		n = w
		i = O
		k = b
		o = G
		goto a
	}
	ae = g
	af = v
	ag = w
	ah = O
	ai = b
	aj = G
	goto f
ah:
	l = v
	n = w
	i = w
	k = b
	o = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn3784(m, g, H)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		an = g
		ao = P
		ap = H
		aq = Q
		ar = b
		as = R
		at = 0
		goto b
	}
	goto E
G:
	l = ax
	n = S
	i = S + 28
	k = b
	o = ay
	goto a
I:
	az = T + 32
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	U = T + 28
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if bN == 0 {
		goto ai
	}
	if x == 0 {
		goto aj
	}
	I = U
	V = az
	W = x
	goto J
ai:
	bO = base.B2i32(x == 0)
	if x == 0 {
		am = q
		goto d
	}
	l = q
	n = bO
	i = az
	k = b
	o = x
	goto a
aj:
	l = q
	n = U
	i = U
	k = b
	o = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn3784(m, g, I)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	bQ = m.G1
	if bQ == aZ {
		an = g
		ao = q
		ap = I
		aq = V
		ar = b
		as = W
		at = aZ
		goto b
	}
	goto L
N:
	l = aA
	n = X
	i = X + 24
	k = b
	o = aB
	goto a
P:
	bU = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aD = base.B2i32(bU == 0)
	goto Q
R:
	if aD == 0 {
		goto ak
	}
	aE = r + 28
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	Z = r + 24
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto al
	}
	if y == 0 {
		goto am
	}
	ab = Z
	aF = aE
	aG = y
	aH = aa
	goto S
ak:
	ac = r
	s = r + 28
	J = b
	K = aC
	goto e
al:
	bW = base.B2i32(y == 0)
	if y == 0 {
		am = Y
		goto d
	}
	ac = bW
	s = aE
	J = y
	K = aa
	goto e
am:
	ac = Z
	s = Z
	J = y
	K = aa
	goto e
T:
	m.StepsLeft = c - 1
	Fn3784(m, g, ab)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = g
		ao = Y
		ap = ab
		aq = aF
		ar = aG
		as = aH
		at = 2
		goto b
	}
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = b0
	A = s
	B = J
	C = K
	goto c
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	a7 = a6
	a8 = a6 + 24
	goto Y
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if ad == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3 | 128
g:
	a9 = i
	ba = ad
	goto aa
ab:
	bb = b4
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	aK = b7
	goto s
t:
	m.StepsLeft = c - 1
	b9 = Fn2626(m, aK, 95, 24)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		an = ak
		ao = al
		ap = aJ
		aq = aK
		ar = bd
		as = be
		at = 3
		goto b
	}
	j = b9
	goto u
v:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bh
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cn = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cn
	co = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = co
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cc & 32767
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	bf = ak + 176
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto x
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cm, cn, co, cp, cq, x, cr, cs, ct, cu, cv, cw, l, d, I int32
	var a1, a2, J, cx, cy, cz, cA, cB, cC, cD, f, cE, cF, a3, K, e int32
	var cG, cH, L, cI, a4, cJ, cK, cL, cM, cN, a5, cO, cP, o, B, cQ int32
	var cR, cS, cT, cU, cV, cW, ak, cX, al, cY, cZ, a6, a7, a8, c0, c1 int32
	var c2, a9, c3, c4, ba, N, c5, bb, c6, bc, c7, s, c8, am, c9, bd int32
	var be, y, da, bf, bg, db, dc, dd, de, df, dg, bh, dh, di, dj, an int32
	var dk, p, dl, c, dm, bi, dn, do, dp, bj, dq, bk, t, dr, bl, bm int32
	var ao, ds, ap, dt, du, dv, dw, dx, bn, dy, dz, v, bo, dA, dB, dC int32
	var dD, dE, dF, dG, aq, dH, dI, bp, w, bq, dJ, br, ar, dK, bs, dL int32
	var dM, as, dN, O, dO, P, dP, dQ, bt, dR, bu, bv, dS, bw, bx, dT int32
	var dU, dV, dW, dX, dY, by, dZ, d0, d1, bz, d2, Q, d3, R, S, d4 int32
	var d5, T, z, d6, bA, d7, d8, C, d9, bB, bC, at, ea, bD, eb, ec int32
	var ed, ee, ef, au, eg, eh, ei, U, av, bE, ej, ek, el, em, en, eo int32
	var ep, bF, eq, er, aw, es, bG, bH, et, eu, bI, ev, ew, ex, ey, ez int32
	var eA, eB, ax, eC, eD, eE, bJ, eF, V, eG, eH, W, eI, ay, eJ, eK int32
	var eL, eM, eN, az, eO, eP, eQ, aA, q, bK, eR, eS, eT, eU, eV, eW int32
	var eX, aB, eY, eZ, aC, bL, X, e0, e1, e2, bM, e3, e4, aD, e5, Y int32
	var e6, e7, bN, e8, bO, e9, bP, bQ, fa, fb, fc, fd, fe, ff, aE, fg int32
	var fh, fi, bR, fj, aF, fk, Z, D, r, fl, aa, fm, fn, fo, fp, fq int32
	var fr, bS, fs, ft, ab, aG, fu, fv, fw, fx, fy, fz, fA, fB, bT, bU int32
	var fC, fD, bV, fE, fF, fG, fH, fI, fJ, fK, bW, fL, fM, fN, bX, fO int32
	var bY, fP, fQ, E, F, fR, fS, aH, fT, fU, fV, fW, fX, aI, fY, fZ int32
	var f0, G, bZ, b0, f1, f2, f3, f4, f5, f6, f7, aJ, f8, f9, ga, ac int32
	var aK, gb, b1, gc, gd, n, ge, gf, gg, b2, gh, gi, b3, b4, aL, b5 int32
	var gj, b6, b7, b8, b9, gk, gl, gm, gn, gp, gq, aM, gr, gs, gt, ca int32
	var gu, cb, cc, ad, gv, aN, gw, gx, gy, gz, gA, aO, gB, gC, gD, u int32
	var aP, ae, gE, gF, gG, gH, gI, gJ, gK, af, gL, aQ, gM, aR, cd, ce int32
	var cf, gN, gO, cg, gP, gQ, ch, gR, gS, gT, gU, gV, aS, gW, gX, gY int32
	var gZ, g0, g1, aT, g2, g3, g4, ci, g5, cj, g6, ag, aU, aV, g7, ck int32
	var g8, g9, cl, aW, ah, ha, hb, ai, hc, hd, he, aj, aX, aY, aZ, hf int32
	var a0, hg, hh, g, h, i, j, k, hi, hj, hk, hl, hm, hn, A, ho int32
	var hp, hq int32
	H = 0
	cm = m.G1
	if cm == 2 {
		goto v
	}
	l = l0
	d = l1
	I = l2
	a1 = H
	a2 = H
	J = H
w:
	cx = m.G1
	if cx == 2 {
		goto x
	}
	f = H
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	K = a1
	e = a2
A:
	cG = m.G1
	if cG == 0 {
		goto B
	}
	L = K
C:
	cI = m.G1
	a4 = 0
	if base.B2i32(cI == a4)|base.B2i32(f == a4) != 0 {
		goto D
	}
	p = L
E:
	dl = m.G1
	if dl != 0 {
		goto F
	}
	c = base.B2i32(p == 2)
G:
	dm = m.G1
	if dm != 0 {
		goto H
	}
	if c != 0 {
		R = l
		S = p
		goto I
	}
	if 3 <= uint32(l) {
		ag = l
		aU = d
		aV = p
		goto J
	}
	bi = base.B2i32(p&1 == 0)
K:
	dn = m.G1
	if bi|dn != 0 {
		goto L
	}
	t = p >> 1
M:
	dr = m.G1
	if dr == 0 {
		goto N
	}
	ao = l
O:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	Q = ao
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	R = Q
	S = t
I:
	d4 = m.G1
	if d4 == 0 {
		goto S
	}
	T = R
	z = d
T:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	C = S
V:
	d9 = m.G1
	if d9 == 0 {
		goto W
	}
	at = T
X:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	V = at
Z:
	eG = m.G1
	if eG == 0 {
		goto aa
	}
	W = z
ab:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	aF = V
ad:
	fk = m.G1
	if fk == 0 {
		goto ae
	}
af:
	Z = aF
	D = W
	r = C
d:
	fl = m.G1
	if fl != 0 {
		goto ag
	}
	aa = e + 12
ah:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	bY = aa
aj:
	fP = m.G1
	if fP == 0 {
		goto ak
	}
	E = bY
	F = D
al:
	fR = m.G1
	if fR|F != 0 {
		goto am
	}
	cc = 1
	ad = r<<(uint(cc)%32) | cc
an:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	cj = E
ap:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	ag = cj
	aU = F
	aV = ad
J:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
as:
	g9 = m.G1
	if g9 == 0 {
		goto at
	}
	cl = ag
	aW = aU
	ah = aV
au:
	ha = m.G1
	if ha == 0 {
		goto av
	}
	ai = cl
aw:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	he = m.G1
	if he == 0 {
		goto az
	}
	aj = ai
	aX = aW
	aY = ah
	aZ = c
h:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	hh = m.G1
	if hh == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = cr
	d = cw
	I = cs
	a1 = ct
	a2 = cu
	J = cv
	goto w
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = k
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	m.StepsLeft = b
	return 0
x:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	f = cD
	goto y
z:
	cF = m.G0
	a3 = cF - 16
	m.G0 = a3
	K = base.B2i32(l <= 0)
	e = a3
	goto A
B:
	if K != 0 {
		aj = l
		aX = d
		aY = K
		aZ = J
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	L = cH
	goto C
D:
	cJ = m.G1
	if cJ == 2 {
		goto aD
	}
	o = L
	B = 16784433
aE:
	cQ = m.G1
	if cQ == 2 {
		goto aF
	}
	ak = 0
aG:
	cX = m.G1
	if cX != 0 {
		goto aH
	}
	al = o & 1
aI:
	cY = m.G1
	if cY != 0 {
		goto aJ
	}
	if al != 0 {
		y = o
		goto b
	}
	if o == 0 {
		goto i
	}
	if o&2 != 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cZ&31 == 10 {
		y = o
		goto b
	}
i:
	m.StepsLeft = b - 1
	a6 = Fn2842(m, B)
	a = m.M
	b = m.StepsLeft
	a7 = a6
	a8 = base.B2i32(11 < uint32(a6))
aK:
	c0 = m.G1
	if a8|c0 == 0 {
		goto aL
	}
	c2 = m.G1
	a9 = 0
	if base.B2i32(c2 == a9)|base.B2i32(ak == a9) != 0 {
		goto aM
	}
	ba = B
aN:
	N = ba
aO:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ak == 1) != 0 {
		goto aP
	}
	s = N
aQ:
	c8 = m.G1
	if c8 == 0 {
		goto aR
	}
	be = o
aS:
	y = be
b:
	da = m.G1
	if da == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dk = m.G1
	if dk == 1 {
		g = l
		h = d
		i = L
		j = J
		k = 0
		goto a
	}
	p = an
	goto E
aD:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	o = cO
	B = cP
	goto aE
j:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bg
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = o
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	an = 0
	goto e
aF:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ak = cW
	goto aG
aH:
	al = 0
	goto aI
aJ:
	a7 = al
	a8 = 0
	goto aK
aL:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<3)+uint32(_consts[80]))))
	N = c1
	goto aO
aM:
	m.StepsLeft = b - 1
	c3 = Fn4343(m, B)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bf = B
		bg = 0
		goto j
	}
	ba = c3
	goto aN
aP:
	bb = 0
	m.StepsLeft = b - 1
	c6 = Fn5042(m, o, N, bb, bb)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c7 = m.G1
	if c7 == bc {
		bf = N
		bg = bc
		goto j
	}
	s = c6
	goto aQ
aR:
	am = 2
	if s == 10 {
		y = am
		goto b
	}
	if s&1 != 0 {
		goto aU
	}
	if s == 0 {
		y = am
		goto b
	}
	if s&2 != 0 {
		y = am
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c9&31 != 10 {
		goto aV
	}
	bd = s
aW:
	be = bd
	goto aS
aU:
	an = s
	goto e
aV:
	bd = 2
	goto aW
aT:
	an = y
	goto e
F:
	c = J
	goto G
H:
	bi = c
	goto K
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 1) != 0 {
		goto aX
	}
	bk = p
aY:
	t = bk
	goto M
aX:
	m.StepsLeft = b - 1
	dp = Fn2657(m, p)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dq = m.G1
	if dq == bj {
		g = l
		h = d
		i = p
		j = c
		k = bj
		goto a
	}
	bk = dp
	goto aY
N:
	if 66 <= uint32(t) {
		cl = l
		aW = d
		ah = t
		goto au
	}
	bl = base.B2i32(l == 1)
	if bl != 0 {
		ao = bl
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bm
	Z = bm
	D = d
	r = t
	goto d
P:
	ap = 0
	dt = m.G1
	if dt == 2 {
		goto aZ
	}
	v = t
	bo = ap
a0:
	dA = m.G1
	if dA == 2 {
		goto a1
	}
	aq = ap
a2:
	dH = m.G1
	if dH == 0 {
		goto a3
	}
	w = bo
	bq = ap
a4:
	dJ = m.G1
	if dJ == 0 {
		goto a5
	}
	ar = v
a6:
	dK = m.G1
	bs = 0
	if base.B2i32(dK == bs)|base.B2i32(aq == bs) != 0 {
		goto a7
	}
	as = ar
a8:
	dN = m.G1
	if dN == 0 {
		bv = as
		goto a9
	}
	O = as
k:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	P = O
bb:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aq == 1) != 0 {
		goto bc
	}
	bu = P
bd:
	bv = bu
a9:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d2 = m.G1
	if d2 == 1 {
		g = ao
		h = d
		i = t
		j = c
		k = 2
		goto a
	}
	Q = bz
	goto Q
aZ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(bn)))
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	v = dy
	bo = dz
	goto a0
m:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bx
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = w
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	bz = 0
	goto l
a1:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aq = dG
	goto a2
a3:
	dI = m.G0
	bp = dI - 32
	m.G0 = bp
	w = bp
	bq = base.B2i32(31 < uint32(v))
	goto a4
a5:
	if bq != 0 {
		O = v
		goto k
	}
	if int32(base.Ui32(int32(-65537))>>(uint(v)%32))&1 == 0 {
		O = v
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	ar = br
	goto a6
a7:
	m.StepsLeft = b - 1
	dL = Fn3932(m, 16800178, w)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bw = ar
		bx = 0
		goto m
	}
	as = dL
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = O
	P = w + 16
	goto bb
bc:
	m.StepsLeft = b - 1
	dQ = Fn3932(m, 16781454, P)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dR = m.G1
	if dR == bt {
		bw = P
		bx = bt
		goto m
	}
	bu = dQ
	goto bd
be:
	m.G0 = w + 32
	bz = bv
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	Z = Q
	D = d
	r = t
	goto d
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d5
	if R != 1 {
		aj = R
		aX = d
		aY = S
		aZ = c
		goto h
	}
	T = e + 12
	z = e + 8
	goto T
U:
	bA = 0
	m.StepsLeft = b - 1
	d7 = Fn3905(m, T, bA, bA, z)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = T
		h = z
		i = S
		j = c
		k = 3
		goto a
	}
	C = d7
	goto V
W:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = base.B2i32(bB == 3)
	if bB == 3 {
		Z = bC
		D = z
		r = C
		goto d
	}
	at = bC
	goto X
Y:
	bD = 0
	eb = m.G1
	if eb == 2 {
		goto bf
	}
	U = 17207256
	av = 3
	bE = bD
bg:
	ej = m.G1
	if ej == 2 {
		goto bh
	}
	bF = bD
bi:
	eq = m.G1
	if eq == 0 {
		goto bj
	}
	aw = bE
bk:
	es = m.G1
	bG = 0
	if base.B2i32(es == bG)|base.B2i32(bF == bG) != 0 {
		goto bl
	}
	bI = U
bm:
	ev = m.G1
	if ev == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eF = m.G1
	if eF == 1 {
		g = at
		h = z
		i = C
		j = c
		k = 4
		goto a
	}
	V = bJ
	goto Z
bf:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+8))
	U = eg
	av = eh
	bE = ei
	goto bg
bo:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bH
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = U
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	bJ = 0
	goto n
bh:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bF = ep
	goto bi
bj:
	er = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = er
	goto bk
bl:
	bH = 0
	m.StepsLeft = b - 1
	et = Fn4007(m, aw, U, av, bH)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bo
	}
	bI = et
	goto bm
bn:
	bJ = bI
	goto n
aa:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = eH
	goto ab
ac:
	ay = 0
	eJ = m.G1
	if eJ == 2 {
		goto bp
	}
	aA = V
	q = W
	bK = ay
bq:
	eR = m.G1
	if eR == 2 {
		goto br
	}
	aB = ay
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	bL = ay
	X = bK
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
bw:
	e2 = m.G1
	bM = 0
	if base.B2i32(e2 == bM)|base.B2i32(aB == bM) != 0 {
		goto bx
	}
	aD = q
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
bA:
	Y = aD
bB:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aB == 1) != 0 {
		goto bC
	}
	bO = Y
bD:
	e9 = m.G1
	if e9 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fj = m.G1
	if fj == 1 {
		g = V
		h = W
		i = C
		j = c
		k = 5
		goto a
	}
	aF = bR
	goto ad
bp:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(az)))
	eP = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = eO
	q = eP
	bK = eQ
	goto bq
p:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bQ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = X
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	bR = 0
	goto o
br:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aB = eX
	goto bs
bt:
	eZ = m.G0
	aC = eZ - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = q
	bL = base.B2i32(q == 0)
	X = aC
	goto bu
bv:
	if bL != 0 {
		goto q
	}
	if q&3 != 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e1&31 == 5 {
		Y = q
		goto bB
	}
q:
	goto bw
bx:
	m.StepsLeft = b - 1
	e3 = Fn2845(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bP = q
		bQ = 0
		goto p
	}
	aD = e3
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	goto bA
bC:
	m.StepsLeft = b - 1
	e7 = Fn4079(m, aA, Y)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e8 = m.G1
	if e8 == bN {
		bP = Y
		bQ = bN
		goto p
	}
	bO = e7
	goto bD
bE:
	m.G0 = X + 16
	bR = bO
	goto o
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	goto af
ag:
	aa = Z
	goto ah
ai:
	fn = m.G1
	if fn == 2 {
		goto bF
	}
	ab = 1
	aG = aa
bG:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto bH
	}
	bT = 0
bI:
	if base.B2i32(fu == 0)|base.B2i32(bT == 0) != 0 {
		goto bJ
	}
	bV = ab
bK:
	fE = m.G1
	if fE == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fO = m.G1
	if fO == 1 {
		g = aa
		h = D
		i = r
		j = c
		k = 6
		goto a
	}
	bY = bX
	goto aj
bF:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bS)))
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ab = fs
	aG = ft
	goto bG
bM:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bU
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ab
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aG
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	bX = 0
	goto r
bH:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bT = fB
	goto bI
bJ:
	bU = 0
	m.StepsLeft = b - 1
	fC = Fn5036(m, ab, aG, bU)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bM
	}
	bV = fC
	goto bK
bL:
	bX = bV
	goto r
ak:
	fQ = *(*int32)(unsafe.Add(a, _consts[48]))
	E = fQ
	F = base.B2i32(r+1073741824 < 0)
	goto al
am:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 7) != 0 {
		goto bN
	}
	cb = r
bO:
	ad = cb
	goto an
bN:
	aH = 0
	fT = m.G1
	if fT == 2 {
		goto bP
	}
	G = r
	bZ = aH
	b0 = aH
bQ:
	f1 = m.G1
	if f1 == 2 {
		goto bR
	}
	aJ = aH
bS:
	f8 = m.G1
	if f8 == 0 {
		goto bT
	}
	ac = bZ
	aK = b0
bU:
	gb = m.G1
	b1 = 0
	if base.B2i32(gb == b1)|base.B2i32(aJ == b1) != 0 {
		goto bV
	}
	n = ac
bW:
	ge = m.G1
	if ge == 0 {
		goto bX
	}
bY:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(aJ == 1) != 0 {
		goto bZ
	}
b0:
	gi = m.G1
	if gi == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gu = m.G1
	if gu == 1 {
		g = E
		h = F
		i = r
		j = c
		k = 7
		goto a
	}
	cb = ca
	goto bO
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(aI)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	G = fY
	bZ = f0
	b0 = fZ
	goto bQ
t:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = b9
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aK
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	ca = 0
	goto s
bR:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aJ = f7
	goto bS
bT:
	f9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = ga
	aK = f9
	goto bU
bV:
	m.StepsLeft = b - 1
	gc = Fn1440(m, ac, aK, 10, 20)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		b8 = ac
		b9 = 0
		goto t
	}
	n = gc
	goto bW
bX:
	gf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = gf&-253953 | 57344
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	gh = m.G1
	if gh == b2 {
		b8 = n
		b9 = b2
		goto t
	}
	goto b0
b1:
	b3 = G >> 31
	b4 = b3 ^ G - b3
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL&16384 != 0 {
		goto b2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = b4
	b6 = aL
	b7 = 1
b3:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b7
	if G < 0 {
		goto b4
	}
b5:
	ca = n
	goto s
b2:
	b5 = aL&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	b6 = b5
	b7 = b4
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(n))) = b6 & -8193
	goto b5
ao:
	aN = 0
	gw = m.G1
	if gw == 2 {
		goto b6
	}
	u = I
	aP = E
	ae = ad
b7:
	gE = m.G1
	if gE == 2 {
		goto b8
	}
	af = aN
b9:
	gL = m.G1
	if gL != 0 {
		goto ca
	}
	aQ = base.B2i32(u == 0)
cb:
	gM = m.G1
	if gM == 0 {
		goto cc
	}
	ce = aQ
	cf = aN
cd:
	gN = m.G1
	if gN == 0 {
		goto ce
	}
cf:
	gO = m.G1
	cg = 0
	if base.B2i32(gO == cg)|base.B2i32(af == cg) != 0 {
		goto cg
	}
f:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(af == 1) != 0 {
		goto ch
	}
ci:
	gS = m.G1
	if gS == 0 {
		goto cj
	}
c:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(af == 2) != 0 {
		goto ck
	}
cl:
	gV = m.G1
	if gV == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g5 = m.G1
	if g5 == 1 {
		g = E
		h = F
		i = ad
		j = c
		k = 8
		goto a
	}
	cj = ci
	goto ap
b6:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 12
	gA = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	gC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	u = gB
	aP = gC
	ae = gD
	goto b7
g:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = aS
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = u
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = ae
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 12
	ci = 0
	goto u
b8:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	af = gK
	goto b9
ca:
	aQ = aN
	goto cb
cc:
	if aQ != 0 {
		goto c
	}
	if u&3 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	cd = aR & 31
	if cd == 27 {
		goto c
	}
	if aR&2048 != 0 {
		goto c
	}
	ce = aR
	cf = base.B2i32(cd != 5)
	goto cd
ce:
	if cf != 0 {
		goto f
	}
	if ce&49152 == 0 {
		goto f
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4019(m, u)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aS = 0
		goto g
	}
	goto f
ch:
	m.StepsLeft = b - 1
	Fn4817(m, u, aP, ae)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gR = m.G1
	if gR == ch {
		aS = ch
		goto g
	}
	goto ci
cj:
	ci = ae
	goto u
ck:
	m.StepsLeft = b - 1
	Fn1119(m, u)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aS = 2
		goto g
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.G0 = e + 16
	m.StepsLeft = b
	return I
ar:
	ck = 1
	m.StepsLeft = b - 1
	Fn4903(m, ag, ck, 2)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == ck {
		g = ag
		h = aU
		i = aV
		j = c
		k = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	hb = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = hb
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16905804, e)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		g = ai
		h = aW
		i = ah
		j = c
		k = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	a0 = 1
	m.StepsLeft = b - 1
	Fn4903(m, aj, a0, a0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == a0 {
		g = aj
		h = aX
		i = aY
		j = aZ
		k = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, c, g, aj, ak, I, W, J, K, s, t, a4, a5, a6, a7, a8 int32
	var a9, ba, q, bb, bc, L, N, h, bd, al, am, an, X, Y, be, ao int32
	var bf, bg, Z, bh, o, aa, bi, u, bj, bk, ap, bl, k, bm, bn, bo int32
	var aq, ar, as, bp, bq, at, au, O, i, v, w, l, br, bs, bt, P int32
	var p, r, bu, bv, bw, j, bx, av, by, bz, Q, aw, bA, bB, ax, bC int32
	var bD, ay, R, bE, ab, az, aA, bF, aB, ac, ad, ae, S, T, bG, af int32
	var bH, bI, bJ, bK, bL, aC, bM, bN, n, U, bO, bP, bQ, bR, bS, bT int32
	var bU, x, bV, ag, bW, ah, aD, aE, aF, bX, bY, aG, bZ, b0, b1, aH int32
	var b2, b3, b4, b5, b6, b7, b8, V, b9, ca, cb, cc, cd, ce, aI, cf int32
	var cg, ch, ci, cj, ck, aJ, aK, aL, aM, aN, aO, cl, cm, ai, cn, co int32
	var cp, y, z, A, B, C, D, E, F, G, H, cq, cr, cs, ct, cu int32
	var cv, e, cw, cx, cy int32
	_ = b1
	f = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	c = l0
	g = l1
	aj = f
	ak = f
	I = f
	W = f
	J = f
	K = f
	s = f
	t = f
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	q = f
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	N = aj
	h = ak
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	Y = N
r:
	be = m.G1
	ao = 0
	if base.B2i32(be == ao)|base.B2i32(q == ao) != 0 {
		goto s
	}
	Z = g
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
v:
	o = Z
	aa = Y
w:
	bi = m.G1
	if bi != 0 {
		goto x
	}
	u = c + 12
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	k = I
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	O = o
	i = aa
	v = u
	w = J
	l = K
C:
	br = m.G1
	if br == 0 {
		goto D
	}
	P = O
	p = s
	r = t
E:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	j = P
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	ae = c
	S = i
	T = k
I:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(q == 3) != 0 {
		goto J
	}
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	aJ = ae
	aK = j
	aL = S
	aM = T
	aN = p
	aO = r
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	ai = aJ
O:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(q == 4) != 0 {
		goto P
	}
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 40
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aU
	g = a3
	aj = aV
	ak = aW
	I = aY
	W = aX
	J = aZ
	K = a0
	s = a1
	t = a2
	goto l
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = H
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = G
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 40
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto n
o:
	bc = m.G0
	L = bc - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	N = base.B2i32(g == 0)
	h = L
	goto p
q:
	if N != 0 {
		X = N
		goto e
	}
	al = g & 3
	if al != 0 {
		X = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = base.B2i32(am&31 == 5)
	if am&31 == 5 {
		o = g
		aa = an
		goto w
	}
	X = an
e:
	Y = X
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn2845(m, g, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		y = c
		z = g
		A = Y
		B = I
		C = W
		D = J
		E = K
		F = s
		G = t
		H = 0
		goto a
	}
	Z = bf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	goto v
x:
	u = W
	goto y
z:
	m.StepsLeft = b - 1
	bk = Fn629(m, c, o)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bl = m.G1
	if bl == ap {
		y = c
		z = o
		A = aa
		B = I
		C = u
		D = J
		E = K
		F = s
		G = t
		H = ap
		goto a
	}
	k = bk
	goto A
B:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bn&32 != 0 {
		goto S
	}
	aq = u
T:
	ar = o + 12
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bp&32 != 0 {
		goto U
	}
	at = ar
V:
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	O = base.B2i32(au^2147483647 < as)
	i = as
	v = aq
	w = at
	l = au
	goto C
S:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = bo
	goto T
U:
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = bq
	goto V
D:
	if O != 0 {
		aJ = c
		aK = O
		aL = i
		aM = k
		aN = s
		aO = t
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bt = *(*int32)(unsafe.Add(a, _consts[40]))
	P = bt
	p = bs
	r = i + l
	goto E
F:
	m.StepsLeft = b - 1
	bv = Fn3998(m, P, 0, r, k)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = c
		z = P
		A = i
		B = k
		C = v
		D = w
		E = l
		F = p
		G = r
		H = 2
		goto a
	}
	j = bv
	goto G
H:
	av = j + 12
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if by&32 != 0 {
		goto W
	}
	Q = av
X:
	if i == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	base.MemoryCopy(m, Q, v, i)
f:
	if l == 0 {
		goto g
	}
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, Q+i, w, l)
g:
	aw = Q + r
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bA)
	if p < 2 {
		goto h
	}
	if p == 0 {
		goto h
	}
	base.MemoryFill(m, aw, int32(0), p)
h:
	if k == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+68)))
	ax = bB & 16777215
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ay = 3145728
	R = bD & ay
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = bE & ay
	if ab == 1048576 {
		ac = ab
		ad = R
		goto i
	}
	az = 0
	aA = base.B2i32(ab == 2097152)
	if aA == az {
		ac = aA
		ad = az
		goto i
	}
	bF = base.B2i32(R == 1048576)
	if R == 1048576 {
		goto aa
	}
	aB = R
ab:
	ac = bF
	ad = aB
i:
	ae = ac
	S = ad
	T = ax
	goto I
W:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	Q = bz
	goto X
Y:
	ax = 0
	goto Z
aa:
	aB = 2097152
	goto ab
J:
	af = 0
	bH = m.G1
	if bH == 2 {
		goto ac
	}
	n = j
	U = T
ad:
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	x = af
af:
	bV = m.G1
	if bV != 0 {
		goto ag
	}
	ag = base.B2i32(n == 0)
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	aE = ag
	aF = af
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
al:
	bY = m.G1
	aG = 0
	if base.B2i32(bY == aG)|base.B2i32(x == aG) != 0 {
		goto am
	}
d:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(x == 1) != 0 {
		goto an
	}
ao:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(x == 2) != 0 {
		goto ap
	}
aq:
	b5 = m.G1
	if b5 == 0 {
		goto j
	}
b:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(x == 3) != 0 {
		goto ar
	}
as:
	b8 = m.G1
	if b8 == 0 {
		goto at
	}
j:
	ci = m.G1
	if ci == 1 {
		y = ae
		z = j
		A = S
		B = T
		C = v
		D = w
		E = l
		F = p
		G = r
		H = 3
		goto a
	}
	goto K
ac:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	n = bM
	U = bN
	goto ad
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = V
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	goto j
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	x = bU
	goto af
ag:
	ag = af
	goto ah
ai:
	if ag != 0 {
		goto b
	}
	if n&3 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = ah & 31
	if aD == 27 {
		goto b
	}
	if ah&2048 != 0 {
		goto b
	}
	aE = ah
	aF = base.B2i32(aD != 5)
	goto aj
ak:
	if aF != 0 {
		goto d
	}
	if aE&49152 == 0 {
		goto d
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4019(m, n)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		V = 0
		goto c
	}
	goto d
an:
	m.StepsLeft = b - 1
	b1 = Fn620(m, U)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b2 = m.G1
	if b2 == aH {
		V = aH
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn625(m, n, U)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		V = 2
		goto c
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1119(m, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		V = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S | ck&-3145729
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 8
	m.G0 = h + 16
	m.StepsLeft = b
	return j
N:
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = cm
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16833108, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		y = ai
		z = aK
		A = aL
		B = aM
		C = v
		D = w
		E = l
		F = aN
		G = aO
		H = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, d, y, aK, aL, z, am, L, aM, an, aN, A, bU, bV, bW int32
	var bX, bY, bZ, b0, B, b1, ao, aO, b2, b3, b4, aP, c, ap, e, N int32
	var b5, aQ, aR, b6, b7, b8, b9, ca, aS, cb, cc, O, aT, cd, P, ce int32
	var cf, cg, ch, ci, cj, ck, cl, aU, cm, cn, aq, co, aV, cp, cq, ar int32
	var cr, cs, ct, cu, cv, cw, aW, cx, cy, cz, aX, cA, t, cB, aY, C int32
	var f, cC, Q, aZ, a0, a1, n, u, a2, o, a3, cD, R, as, cE, at int32
	var a4, a5, a6, au, D, cF, cG, a7, cH, av, cI, S, a8, aw, ax, cJ int32
	var ay, a9, ba, az, aA, cK, aB, aC, cL, bb, E, bc, bd, F, cM, be int32
	var G, bf, bg, H, cN, aD, I, bh, bi, J, cO, bj, bk, h, i, p int32
	var cP, T, aE, cQ, bl, bm, bn, bo, aF, aG, U, v, w, V, bp, cR int32
	var bq, br, bs, bt, cS, bu, q, W, j, cT, X, cU, bv, cV, bw, cW int32
	var cX, cY, bx, Y, cZ, r, x, c0, c1, Z, aa, K, s, ab, c2, aH int32
	var aI, ac, c3, aJ, by, bz, bA, bB, c4, c5, c6, c7, bC, c8, bD, ad int32
	var c9, da, db, ae, af, ag, ah, ai, aj, ak, al, dc, dd, de, df, dg int32
	var dh, k, di, dj, dk int32
	l = 0
	bE = m.G1
	if bE == 2 {
		goto n
	}
	d = l0
	y = l1
	aK = l
	aL = l
	z = l
	am = l
	L = l
	aM = l
	an = l
	aN = l
	A = l
o:
	bU = m.G1
	if bU == 2 {
		goto p
	}
	B = l
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	c = aK
	ap = aL
	e = aM
	N = aN
s:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(B == aQ) != 0 {
		goto t
	}
	t = an
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	C = ap
	f = am
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	a0 = y
	a1 = C
	n = L
	u = A
y:
	a2 = a0
	o = a1
	a3 = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto A
	}
	au = a2
	D = a3
B:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	av = au
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	aw = av
	ax = o
F:
	cJ = m.G1
	if cJ == 0 {
		Z = aw
		aa = ax
		K = D
		s = n
		ab = u
		goto f
	}
	ay = aw
	a9 = ax
	ba = D
	az = n
	aA = u
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	q = ay
	W = a9
	j = ba
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	X = q
K:
	cU = m.G1
	if X != 0 {
		goto L
	}
	bv = 1
M:
	if bv != 0 {
		goto N
	}
	Y = j
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	r = X
	x = Y
b:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	Z = r
	aa = W
	K = x
	s = az
	ab = aA
f:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	bA = Z
	bB = s
S:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(B == 3) != 0 {
		goto T
	}
U:
	c6 = m.G1
	if c6 == 0 {
		goto V
	}
W:
	bC = K
X:
	c8 = m.G1
	if c8 != 0 {
		goto Y
	}
	bD = N
Z:
	ad = bD
g:
	c9 = m.G1
	if c9 == 0 {
		goto aa
	}
h:
	da = m.G1
	if da == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 44
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bJ
	y = bT
	aK = bK
	aL = bL
	z = bM
	am = bN
	L = bO
	aM = bP
	an = bR
	aN = bQ
	A = bS
	goto o
e:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = al
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ak
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 44
	m.StepsLeft = b
	return 0
p:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	B = b0
	goto q
r:
	ao = d + 12
	aO = d + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b3&32 != 0 {
		goto ac
	}
	aP = ao
ad:
	c = aP
	ap = aO
	e = b2
	N = ao
	goto s
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aP = b4
	goto ad
t:
	aR = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	O = d
	aT = aR
af:
	cd = m.G1
	if cd != 0 {
		goto ag
	}
	P = 0
ah:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	aU = aR
aj:
	if base.B2i32(ce == 0)|base.B2i32(aU == 0) != 0 {
		goto ak
	}
	aq = O
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cA = m.G1
	if cA == 1 {
		ae = y
		af = ap
		ag = z
		ah = am
		ai = L
		aj = an
		ak = A
		al = 0
		goto e
	}
	t = aX
	goto u
an:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = P
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aX = 0
	goto i
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aS)))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	O = cb
	aT = cc
	goto af
ag:
	P = aT
	goto ah
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aU = cl
	goto aj
ak:
	m.StepsLeft = b - 1
	cm = Fn604(m, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto an
	}
	aq = cm
	goto al
am:
	if aq < 0 {
		ar = P
		goto j
	}
	aV = aq & 16777215
	cp = *(*int32)(unsafe.Add(a, _consts[37]))
	if cp <= aV {
		ar = P
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aV*12)+uint32(_consts[38])))
	ar = cq
j:
	aX = ar
	goto i
v:
	aY = *(*int32)(unsafe.Add(a, uint32(t+12)))
	C = base.B2i32(aY < 2)
	f = aY
	goto w
x:
	if C != 0 {
		ay = y
		a9 = C
		ba = z
		az = L
		aA = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	Q = c + e
	aZ = base.B2i32(uint32(Q) < uint32(c+f))
	if uint32(Q) < uint32(c+f) {
		Z = aZ
		aa = C
		K = z
		s = Q
		ab = A
		goto f
	}
	a0 = aZ
	a1 = c
	n = Q
	u = f + 1
	goto y
A:
	R = o
	as = u
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cE != 0 {
		goto ap
	}
	at = 1
	a4 = R + at
	a5 = as - at
	if at < a5 {
		R = a4
		as = a5
		goto ao
	}
	a6 = 0
	if o != 0 {
		ad = a6
		goto g
	}
	Z = a4
	aa = o
	K = a6
	s = n
	ab = u
	goto f
ap:
	au = R
	D = as
	goto B
C:
	m.StepsLeft = b - 1
	cG = Fn636(m, o, n, t)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cH = m.G1
	if cH == a7 {
		ae = au
		af = o
		ag = D
		ah = f
		ai = n
		aj = t
		ak = u
		al = a7
		goto e
	}
	av = cG
	goto D
E:
	S = av + o
	a8 = base.B2i32(uint32(f+S) <= uint32(n))
	if uint32(f+S) <= uint32(n) {
		a2 = a8
		o = S
		a3 = D
		goto z
	}
	aw = a8
	ax = S
	goto F
H:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = aB
	if c == aB {
		ad = aB
		goto g
	}
	aC = 0
	if c&3 == aC {
		goto k
	}
	if e == 0 {
		goto k
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cL == 0 {
		goto aq
	}
	bb = 1
	E = e - bb
	bc = 0
	bd = base.B2i32(E != bc)
	F = c + bb
	if F&3 == bc {
		h = F
		i = E
		p = bd
		goto a
	}
	if E == 0 {
		h = F
		i = E
		p = bd
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cM == 0 {
		v = F
		w = E
		goto c
	}
	be = 2
	G = e - be
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + be
	if H&3 == bf {
		h = H
		i = G
		p = bg
		goto a
	}
	if G == 0 {
		h = H
		i = G
		p = bg
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cN == 0 {
		v = H
		w = G
		goto c
	}
	aD = 3
	I = e - aD
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + aD
	if J&aD == bh {
		h = J
		i = I
		p = bi
		goto a
	}
	if I == 0 {
		h = J
		i = I
		p = bi
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cO == 0 {
		v = J
		w = I
		goto c
	}
	bj = 4
	bk = e - bj
	h = c + bj
	i = bk
	p = base.B2i32(bk != 0)
a:
	if p == 0 {
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cP == 0 {
		aG = h
		U = i
		goto m
	}
	if uint32(i) < 4 {
		aG = h
		U = i
		goto m
	}
	T = h
	aE = i
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	bl = cQ ^ 0
	bm = -2139062144
	if (16843008-bl|bl)&bm != bm {
		v = T
		w = aE
		goto c
	}
	bn = 4
	bo = T + bn
	aF = aE - bn
	if 3 < uint32(aF) {
		T = bo
		aE = aF
		goto ar
	}
	aG = bo
	U = aF
m:
	if U == 0 {
		goto l
	}
	v = aG
	w = U
c:
	V = v
	bp = w
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 0 == cR {
		goto at
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		V = V + bq
		bp = br
		goto as
	}
l:
	bs = 0
au:
	if bs != 0 {
		ad = aC
		goto g
	}
	bt = c + e
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if cS == 0 {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bt
	W = base.B2i32(bu&8192 == 0)
	j = bu
	goto I
k:
	h = c
	i = e
	p = base.B2i32(e != aC)
	goto a
aq:
	v = c
	w = e
	goto c
at:
	bs = V
	goto au
av:
	m.StepsLeft = b
	return c
J:
	if W != 0 {
		r = q
		x = j
		goto b
	}
	if j&1073745920 == 0 {
		r = q
		x = j
		goto b
	}
	if d == 0 {
		r = q
		x = j
		goto b
	}
	if d&3 != 0 {
		r = q
		x = j
		goto b
	}
	if j&31 == 27 {
		r = q
		x = j
		goto b
	}
	X = base.B2i32(f != 1)
	goto K
L:
	bv = cU
	goto M
N:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(B == 2) != 0 {
		goto aw
	}
ax:
	cX = m.G1
	if cX != 0 {
		goto ay
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = cY
az:
	Y = bx
	goto O
aw:
	bw = 1
	m.StepsLeft = b - 1
	Fn3975(m, d, e, 0, bw)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bw {
		ae = X
		af = W
		ag = j
		ah = f
		ai = az
		aj = t
		ak = aA
		al = 2
		goto e
	}
	goto ax
ay:
	bx = j
	goto az
P:
	if Y&8192 != 0 {
		goto h
	}
	bC = Y
	goto X
Q:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(c1)
	m.StepsLeft = b
	return c
R:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&8192 == 0 {
		goto d
	}
	if aH&1073745920 == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	if aH&31 == 27 {
		goto d
	}
	aI = f + 1
	ac = s
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c3 != 0 {
		goto aB
	}
	aJ = 1
	by = aI - aJ
	if aJ < by {
		aI = by
		ac = ac + aJ
		goto aA
	}
	goto h
aB:
	bA = aI
	bB = ac
	goto S
d:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bz)
	if f != bz {
		base.MemoryFill(m, s, int32(0), f)
		m.StepsLeft = b
		return c
	}
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b - 1
	Fn3975(m, d, e, 0, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ae = bA
		af = aa
		ag = K
		ah = f
		ai = bB
		aj = t
		ak = ab
		al = 3
		goto e
	}
	goto U
V:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c7&32 != 0 {
		goto h
	}
	goto W
Y:
	bD = bC
	goto Z
aa:
	m.StepsLeft = b
	return ad
ab:
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b
	return db
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, a1, c int32
	var d, ah, v, ai, Q, aj, n, a2, a3, a4, a5, a6, a7, a8, j, a9 int32
	var ba, R, k, bb, bc, bd, ak, al, w, S, be, am, T, bf, an, bg int32
	var bh, e, bi, bj, ao, ap, x, y, bk, aq, bl, bm, ar, bn, as, g int32
	var bo, at, z, A, bp, au, av, B, C, bq, aw, br, bs, bt, ax, D int32
	var bu, ay, U, az, bv, bw, V, bx, by, bz, aA, E, F, G, bA, bB int32
	var bC, W, bD, bE, aB, aC, aD, H, X, bF, aE, I, Y, bG, aF, aG int32
	var J, K, bH, aH, bI, bJ, bK, aI, L, bL, aJ, Z, aK, bM, bN, aa int32
	var bO, bP, bQ, aL, N, ab, ac, bR, bS, bT, ad, bU, bV, ae, bW, af int32
	var aM, bX, bY, O, bZ, b0, ag, aN, b1, b2, P, b3, b4, aO, l, b5 int32
	var o, p, q, r, s, t, u, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	c = l0
	d = l1
	ah = i
	v = i
	ai = i
	Q = i
	aj = i
	n = i
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	j = i
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	R = ah
	k = ai
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	w = R
	S = aj
p:
	be = m.G1
	if w != 0 {
		goto q
	}
	am = 1
r:
	T = 0
	bf = m.G1
	if base.B2i32(bf == T)|base.B2i32(j == T) != 0 {
		goto s
	}
	an = T
t:
	if an != 0 {
		goto u
	}
	e = S
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	x = w
	y = Q
x:
	bk = m.G1
	if x != 0 {
		goto y
	}
	aq = 1
z:
	if aq != 0 {
		goto A
	}
	g = y
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	z = x
	A = v
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	B = z
	C = A
F:
	bq = m.G1
	if C != 0 {
		goto G
	}
	aw = 1
H:
	if aw != 0 {
		goto I
	}
	D = B
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	E = D
	F = C
	G = n
L:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	W = F
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	aC = E
P:
	aD = aC
	H = W
	X = G
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	I = c
	Y = aD
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	J = I
	K = Y
U:
	bH = m.G1
	if J != 0 {
		goto V
	}
	aH = 1
W:
	if aH != 0 {
		goto X
	}
	L = K
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	N = J
	ab = L
	ac = X
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
	ad = N
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
ae:
	ae = ad
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
	aO = k
ah:
	l = aO
a:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aU
	d = a1
	ah = aV
	v = aW
	ai = aX
	Q = a0
	aj = aZ
	n = aY
	goto j
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = u
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	j = a8
	goto l
m:
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = base.B2i32(ba == 0)
	k = 1
	goto n
o:
	if R != 0 {
		l = k
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bc == 0 {
		l = k
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = 127
	al = int32(uint32(bd)>>22) & ak
	w = base.B2i32(al != ak)
	S = al
	goto p
q:
	am = be
	goto r
s:
	an = am
	goto t
u:
	m.StepsLeft = b - 1
	bg = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = c
		p = w
		q = v
		r = Q
		s = S
		t = n
		u = 0
		goto b
	}
	e = bg
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = 127
	ap = int32(uint32(bj)>>22) & ao
	x = base.B2i32(ap != ao)
	y = ap
	goto x
y:
	aq = bk
	goto z
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 1) != 0 {
		goto aj
	}
	as = y
ak:
	g = as
	goto B
aj:
	m.StepsLeft = b - 1
	bm = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bn = m.G1
	if bn == ar {
		o = c
		p = x
		q = v
		r = y
		s = e
		t = n
		u = ar
		goto b
	}
	as = bm
	goto ak
C:
	if g == e {
		l = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	z = at
	A = at & 3145728
	goto D
E:
	if A != 0 {
		aD = z
		H = A
		X = n
		goto Q
	}
	au = 127
	av = int32(uint32(z)>>22) & au
	B = av
	C = base.B2i32(av != au)
	goto F
G:
	aw = bq
	goto H
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 2) != 0 {
		goto al
	}
	ax = B
am:
	D = ax
	goto J
al:
	m.StepsLeft = b - 1
	bs = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = c
		p = B
		q = C
		r = g
		s = e
		t = n
		u = 2
		goto b
	}
	ax = bs
	goto am
K:
	ay = c + 12
	U = 0
	if D < U {
		V = U
		goto c
	}
	az = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	if bv <= az {
		V = U
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az*12)+uint32(_consts[38])))
	V = bw
c:
	bx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&32 != 0 {
		goto an
	}
	aA = ay
ao:
	E = V
	F = aA
	G = bx
	goto L
an:
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bz
	goto ao
M:
	m.StepsLeft = b - 1
	bB = Fn3992(m, F, G, E)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = c
		p = E
		q = F
		r = g
		s = e
		t = G
		u = 3
		goto b
	}
	W = bB
	goto N
O:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = W | bE&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = aB
	goto P
R:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aE & 3145728
	Y = aE
	goto S
T:
	if I != 0 {
		ae = I
		goto af
	}
	aF = 127
	aG = int32(uint32(Y)>>22) & aF
	J = base.B2i32(aG != aF)
	K = aG
	goto U
V:
	aH = bH
	goto W
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 4) != 0 {
		goto ap
	}
	aI = K
aq:
	L = aI
	goto Y
ap:
	m.StepsLeft = b - 1
	bJ = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = J
		p = K
		q = H
		r = g
		s = e
		t = X
		u = 4
		goto b
	}
	aI = bJ
	goto aq
Z:
	aJ = d + 12
	Z = 0
	if L < Z {
		aa = Z
		goto d
	}
	aK = L & 16777215
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	if bM <= aK {
		aa = Z
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aK*12)+uint32(_consts[38])))
	aa = bN
d:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bP&32 != 0 {
		goto ar
	}
	aL = aJ
as:
	N = aL
	ab = aa
	ac = bO
	goto aa
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = bQ
	goto as
ab:
	m.StepsLeft = b - 1
	bS = Fn3992(m, N, ac, ab)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = N
		p = ab
		q = H
		r = g
		s = e
		t = ac
		u = 5
		goto b
	}
	ad = bS
	goto ac
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bV&-3145729 | ad
	goto ae
ag:
	if H != 1048576 {
		goto e
	}
	if ae == 1048576 {
		l = k
		goto a
	}
	af = 0
	if g < af {
		O = af
		goto f
	}
	aM = g & 16777215
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	if bX <= aM {
		O = af
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aM*12)+uint32(_consts[38])))
	O = bY
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bZ != 1 {
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	if b0&1 == 0 {
		l = 1
		goto a
	}
e:
	if ae != 1048576 {
		goto g
	}
	ag = 0
	if e < ag {
		P = ag
		goto h
	}
	aN = e & 16777215
	b1 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b1 <= aN {
		P = ag
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aN*12)+uint32(_consts[38])))
	P = b2
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if b3 != 1 {
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	if b4&1 == 0 {
		l = 1
		goto a
	}
g:
	aO = 0
	goto ah
ai:
	m.StepsLeft = b
	return l
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var c, d, f, ar, W, X, Y, Z, aa, aY, aZ, a0, a1, a2, a3, a4 int32
	var q, a5, a6, L, a7, e, I, J, ab, ac, ad, a8, as, g, h, D int32
	var i, E, j, a9, N, at, ae, ba, au, af, ag, r, bb, av, bc, bd int32
	var k, be, O, aw, bf, bg, ah, ai, bh, ax, s, bi, P, bj, bk, ay int32
	var bl, Q, bm, bn, aj, az, aA, aB, aC, bo, aD, ak, u, bp, al, aE int32
	var R, bq, aF, aG, aH, am, S, F, G, br, n, o, bs, bt, bu, an int32
	var bv, ao, bw, bx, T, by, bz, bA, ap, bB, bC, H, U, bD, bE, bF int32
	var K, bG, bH, V, bI, bJ, bK, bL, bM, bN, aI, bO, aJ, aq, bP, v int32
	var w, x, y, z, A, B, C, bQ, bR, bS, bT, bU, bV, p, bW, bX int32
	var bY int32
	_ = bJ
	t = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	d = l1
	f = l2
	ar = t
	W = t
	X = t
	Y = t
	Z = t
	aa = t
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	q = t
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	L = ar
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	e = X
	I = Z
	J = aa
m:
	ab = L
	ac = W
	ad = Y
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 != 0 {
		goto n
	}
	as = e
o:
	h = as
	i = ac
	j = ad
	g = h
	D = i
	E = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	af = g
	ag = D
	r = E
q:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(q == av) != 0 {
		goto r
	}
	k = ag
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ah = af
	ai = k
u:
	bh = m.G1
	if J&base.B2i32(bh == 0) != 0 {
		ak = ah
		u = ai
		goto d
	}
	ax = ah
	s = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto w
	}
	P = c + s
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	Q = P
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	aB = Q
	aC = s
B:
	bo = m.G1
	if bo != 0 {
		goto C
	}
	aD = 0
D:
	ak = aB
	u = aD
d:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	aE = ak
	R = r
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	aG = aE
	aH = u
	am = e
	S = R
	F = I
	G = J
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	n = aG
	o = aH
J:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	an = am
L:
	bv = m.G1
	if bv != 0 {
		goto M
	}
	ao = base.B2i32(an <= 0)
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	T = ao
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(q == 3) != 0 {
		goto Q
	}
	ap = T
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	H = ap
	U = S
T:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 4) != 0 {
		goto U
	}
	K = U
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	V = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 5) != 0 {
		goto Y
	}
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 6) != 0 {
		goto aa
	}
	aI = c
ab:
	bO = m.G1
	if bO != 0 {
		goto ac
	}
	aJ = base.B2i32(0 < aI)
ad:
	aq = aJ
e:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aP
	d = aX
	f = aQ
	ar = aR
	W = aS
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto g
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = C
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 36
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	q = a4
	goto i
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = base.B2i32(1 < a6)
	goto k
l:
	if L != 0 {
		aG = L
		aH = W
		am = X
		S = Y
		F = Z
		G = aa
		goto H
	}
	e = d - 1
	I = c + d
	J = base.B2i32(uint32(d) < 2)
	goto m
n:
	as = ab
	goto o
p:
	N = c + g
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if at != 255 {
		au = at + 1
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(au)
		af = au
		ag = N
		r = g
		goto q
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	ba = base.B2i32(ae < g)
	if ae < g {
		h = g - 1
		i = ba
		j = g
		g = h
		D = i
		E = j
		goto b
	}
	m.StepsLeft = b
	return 2
r:
	m.StepsLeft = b - 1
	bc = Fn637(m, c, I, f)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		v = d
		w = af
		x = ag
		y = e
		z = r
		A = I
		B = J
		C = 0
		goto a
	}
	k = bc
	goto s
t:
	if 0 < k {
		goto af
	}
	bf = base.B2i32(k != -1)
	if k != -1 {
		h = e
		i = bf
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	bg = base.B2i32(e <= r)
	if e <= r {
		h = e
		i = bg
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	ah = e
	ai = e
	goto u
af:
	if d == k {
		goto ag
	}
	O = d - k
	if O == 0 {
		h = e
		i = k
		j = O
		g = h
		D = i
		E = j
		goto b
	}
	aw = c + k
	base.MemoryFill(m, aw, int32(255), O)
	ab = aw
	ac = k
	ad = O
	goto c
ag:
	m.StepsLeft = b
	return 1
w:
	P = ax
	goto x
y:
	m.StepsLeft = b - 1
	bk = Fn637(m, c, P, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bl = m.G1
	if bl == ay {
		v = d
		w = P
		x = s
		y = e
		z = r
		A = I
		B = J
		C = ay
		goto a
	}
	Q = bk
	goto z
A:
	bn = base.B2i32(Q != -1)
	if Q != -1 {
		ak = bn
		u = s
		goto d
	}
	aj = 1
	az = base.B2i32(aj < s)
	aA = s - aj
	if aj < s {
		ax = az
		s = aA
		goto v
	}
	aB = az
	aC = aA
	goto B
C:
	aD = aC
	goto D
E:
	al = u ^ -1 + d
	if al == 0 {
		h = e
		i = u
		j = al
		g = h
		D = i
		E = j
		goto b
	}
	aE = e
	R = al
	goto F
G:
	aF = c + u + 1
	base.MemoryFill(m, aF, int32(255), R)
	ab = aF
	ac = u
	ad = R
	goto c
I:
	n = c + d
	o = 0
	goto J
K:
	m.StepsLeft = b - 1
	bt = Fn637(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = d
		w = n
		x = o
		y = am
		z = S
		A = F
		B = G
		C = 2
		goto a
	}
	an = bt
	goto L
M:
	ao = an
	goto N
O:
	if ao != 0 {
		aq = o
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	T = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		v = d
		w = n
		x = o
		y = T
		z = S
		A = F
		B = G
		C = 3
		goto a
	}
	ap = bz
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(f+24)))
	H = ap + 1
	U = bC
	goto T
U:
	m.StepsLeft = b - 1
	bE = m.T0[U].(func(*base.Module, int32, int32) int32)(m, H, f)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		v = d
		w = n
		x = o
		y = H
		z = U
		A = F
		B = G
		C = 4
		goto a
	}
	K = bE
	goto V
W:
	if K == 0 {
		aq = o
		goto e
	}
	if d == K {
		bH = *(*int32)(unsafe.Add(a, uint32(f+28)))
		V = bH
		goto X
	}
	m.StepsLeft = b
	return 2
Y:
	m.StepsLeft = b - 1
	bJ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, H, c, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bM = Fn637(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 6
		goto a
	}
	aI = bM
	goto ab
ac:
	aJ = o
	goto ad
ae:
	m.StepsLeft = b
	return aq
}
func Fn4119(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, b int32
	var G, B, aO, x, y, z, g, bN, bO, bP, bQ, bR, bS, bT, h, bU int32
	var H, bV, aP, aQ, av, aR, aS, bW, bX, aw, ax, O, ay, bY, aT, az int32
	var bZ, aU, aA, b0, b1, b2, b3, b4, aV, b5, b6, aW, aX, b7, b8, b9 int32
	var ca, cb, cc, cd, aY, ce, cf, P, cg, aB, aZ, ch, ci, aC, aD, I int32
	var cj, a0, ck, cl, aE, cm, a1, cn, co, a2, Q, cp, cq, cr, cs, ct int32
	var cu, cv, a3, cw, cx, cy, aF, cz, R, cA, cB, a4, a5, S, T, cC int32
	var a6, cD, cE, a7, cF, a8, U, cG, aG, a9, cH, cI, V, aH, ba, cJ int32
	var bb, cK, W, A, C, D, d, E, cL, X, cM, bc, bd, Y, Z, cN int32
	var be, cO, cP, cQ, bf, aa, cR, aI, bg, cS, cT, aJ, cU, cV, cW, bh int32
	var ab, ac, ad, cX, cY, cZ, aK, c0, c1, bi, bj, J, bk, aL, c2, bl int32
	var bm, bn, bo, bp, c3, e, u, v, bq, f, K, c4, br, aM, c5, c6 int32
	var c7, F, c8, c9, ae, da, db, dc, L, dd, de, af, ag, df, dg, dh int32
	var ah, di, bs, ai, aj, ak, al, am, an, dj, dk, dl, bt, aN, bu, bv int32
	var bw, bx, by, bz, dm, N, ao, ap, aq, ar, as, at, au, dn, do, dp int32
	var i, j, k, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, w int32
	var dw, dx, dy int32
	s = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	b = l0
	G = s
	B = s
	aO = s
	x = s
	y = s
	z = s
	g = s
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	h = s
l:
	bU = m.G1
	if bU != 0 {
		goto m
	}
	H = base.B2i32(b == 0)
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	O = G
	ay = H
p:
	bY = m.G1
	if O != 0 {
		goto q
	}
	aT = 1
r:
	az = 0
	bZ = m.G1
	if base.B2i32(bZ == az)|base.B2i32(h == az) != 0 {
		goto s
	}
	aU = az
t:
	if aU != 0 {
		goto u
	}
	R = O
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	S = B
	T = ay
x:
	cC = m.G1
	if S != 0 {
		goto y
	}
	a6 = 1
z:
	if a6 != 0 {
		goto A
	}
	U = T
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	W = R
	A = S
	C = U
	D = x
	d = y
	E = z
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	X = W
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	Y = X
	Z = D
H:
	cN = m.G1
	if Z != 0 {
		goto I
	}
	be = 1
J:
	if be != 0 {
		goto K
	}
	aa = Y
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	ab = aa
	ac = A
	ad = Z
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aK = ab
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	bj = ac
R:
	J = aK
	bk = bj
	aL = ad
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bm = bk
U:
	bn = J
	bo = bm
	bp = aL
V:
	c3 = m.G1
	if c3 == 0 {
		goto W
	}
	e = bn
	u = E
	v = g
X:
	bq = bo
	f = C
	K = bp
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	aM = bq
aa:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	F = aM
ac:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
	ae = K
ae:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
	L = ae
ag:
	dd = m.G1
	if dd == 0 {
		goto ah
	}
	af = F
	ag = f
ai:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	ah = af
ak:
	di = m.G1
	if ah != 0 {
		goto al
	}
	bs = 1
am:
	if bs == 0 {
		bq = ah
		f = ag
		K = L
		goto Y
	}
	ai = e
	aj = ah
	ak = ag
	al = L
	am = u
	an = v
e:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	bt = b
ao:
	aN = bt
	bu = ai
	bv = aj
	bw = ak
	bx = al
	by = am
	bz = an
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	N = aN
	ao = bu
	ap = bv
	aq = bw
	ar = bx
	as = d
	at = by
	au = bz
b:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	dp = m.G1
	if dp == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 32
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bF
	G = bM
	B = bG
	aO = bH
	x = bI
	y = bJ
	z = bK
	g = bL
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = c
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	h = bT
	goto l
m:
	H = aO
	goto n
o:
	if H != 0 {
		N = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	if b&3 != 0 {
		N = b
		ao = G
		ap = B
		aq = H
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = base.B2i32(aP&31 != 5)
	if aP&31 != 5 {
		N = b
		ao = G
		ap = B
		aq = aQ
		ar = x
		as = y
		at = z
		au = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, _consts[82]))
	if av != 0 {
		ax = av
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[83]))
	if aR < 0 {
		ax = av
		goto f
	}
	aS = aR & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[37]))
	if aS < bW {
		goto au
	}
	aw = 0
av:
	*(*int32)(unsafe.Add(a, _consts[82])) = aw
	ax = aw
f:
	O = ax
	ay = aQ
	goto p
au:
	bX = *(*int32)(unsafe.Add(a, uint32(aS*12)+uint32(_consts[38])))
	aw = bX
	goto av
q:
	aT = bY
	goto r
s:
	aU = aT
	goto t
u:
	aA = 0
	b0 = m.G1
	if b0 == 2 {
		goto aw
	}
	aW = aA
	aX = aA
ax:
	b7 = m.G1
	if b7 == 2 {
		goto ay
	}
	aY = aA
az:
	ce = m.G1
	if ce == 0 {
		goto aA
	}
	P = aX
aB:
	cg = m.G1
	if cg == 0 {
		goto aC
	}
	aD = aW
	I = P
aD:
	cj = m.G1
	a0 = 0
	if base.B2i32(cj == a0)|base.B2i32(aY == a0) != 0 {
		goto aE
	}
	aE = aD
aF:
	cm = m.G1
	if cm == 0 {
		goto aG
	}
	a2 = I
aH:
	Q = a2
c:
	cp = m.G1
	if cp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		i = b
		j = O
		k = B
		l = ay
		n = x
		o = y
		p = z
		q = g
		r = 0
		goto a
	}
	R = aF
	goto v
aw:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = b6
	aX = b5
	goto ax
aJ:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = I
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aF = 0
	goto d
ay:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aY = cd
	goto az
aA:
	cf = *(*int32)(unsafe.Add(a, _consts[52]))
	P = cf
	goto aB
aC:
	if P != 0 {
		Q = P
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	if !(0 <= aB) {
		aD = aB
		I = 0
		goto aD
	}
	aZ = aB & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[37]))
	if aZ < ch {
		goto aK
	}
	aC = 0
aL:
	*(*int32)(unsafe.Add(a, _consts[52])) = aC
	aF = aC
	goto d
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ*12)+uint32(_consts[38])))
	aC = ci
	goto aL
aE:
	m.StepsLeft = c - 1
	ck = Fn642(m)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aJ
	}
	aE = ck
	goto aF
aG:
	if aE < 0 {
		Q = I
		goto c
	}
	a1 = aE & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	if cn <= a1 {
		Q = I
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(a1*12)+uint32(_consts[38])))
	a2 = co
	goto aH
aI:
	aF = Q
	goto d
w:
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = 127
	a5 = int32(uint32(cB)>>22) & a4
	S = base.B2i32(a5 != a4)
	T = a5
	goto x
y:
	a6 = cC
	goto z
A:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto aM
	}
	a8 = T
aN:
	U = a8
	goto B
aM:
	m.StepsLeft = c - 1
	cE = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	a7 = 1
	cF = m.G1
	if cF == a7 {
		i = b
		j = R
		k = S
		l = T
		n = x
		o = y
		p = z
		q = g
		r = a7
		goto a
	}
	a8 = cE
	goto aN
C:
	aG = 0
	if U < aG {
		V = aG
		goto g
	}
	a9 = U & 16777215
	cH = *(*int32)(unsafe.Add(a, _consts[37]))
	if cH <= a9 {
		V = aG
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a9*12)+uint32(_consts[38])))
	V = cI
g:
	aH = b + 12
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba&8192 != 0 {
		goto aO
	}
	bb = aH
aP:
	cK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	W = base.B2i32(R == V)
	A = aH
	C = bb
	D = ba
	d = V
	E = cK
	goto D
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bb = cJ
	goto aP
E:
	if W != 0 {
		bn = W
		bo = A
		bp = D
		goto V
	}
	X = D & 3145728
	goto F
G:
	if X != 0 {
		J = X
		bk = A
		aL = D
		goto S
	}
	bc = 127
	bd = int32(uint32(D)>>22) & bc
	Y = bd
	Z = base.B2i32(bd != bc)
	goto H
I:
	be = cN
	goto J
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 2) != 0 {
		goto aQ
	}
	bf = Y
aR:
	aa = bf
	goto L
aQ:
	m.StepsLeft = c - 1
	cP = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = b
		j = Y
		k = A
		l = C
		n = Z
		o = d
		p = E
		q = g
		r = 2
		goto a
	}
	bf = cP
	goto aR
M:
	aI = 0
	if aa < aI {
		aJ = aI
		goto h
	}
	bg = aa & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[37]))
	if cS <= bg {
		aJ = aI
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg*12)+uint32(_consts[38])))
	aJ = cT
h:
	cU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cV&32 != 0 {
		goto aS
	}
	bh = A
aT:
	ab = aJ
	ac = bh
	ad = cU
	goto N
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = cW
	goto aT
O:
	m.StepsLeft = c - 1
	cY = Fn3992(m, ac, ad, ab)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = b
		j = ab
		k = ac
		l = C
		n = ad
		o = d
		p = E
		q = g
		r = 3
		goto a
	}
	aK = cY
	goto P
Q:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = aK | c1&-3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = bi
	goto R
T:
	bl = base.B2i32(J != 1048576)
	if J != 1048576 {
		ai = J
		aj = bl
		ak = C
		al = aL
		am = E
		an = g
		goto e
	}
	bm = bl
	goto U
W:
	e = C + E
	u = d + 48
	v = d + 20
	goto X
Z:
	br = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		aN = b
		bu = e
		bv = br
		bw = f
		bx = K
		by = u
		bz = v
		goto ap
	}
	aM = br
	goto aa
ab:
	m.StepsLeft = c - 1
	c6 = Fn637(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = b
		j = e
		k = aM
		l = f
		n = K
		o = d
		p = u
		q = v
		r = 4
		goto a
	}
	F = c6
	goto ac
ad:
	if F <= 0 {
		ai = e
		aj = F
		ak = f
		al = K
		am = u
		an = v
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = c9
	goto ae
af:
	m.StepsLeft = c - 1
	db = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, e, d)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = b
		j = e
		k = F
		l = f
		n = ae
		o = d
		p = u
		q = v
		r = 5
		goto a
	}
	L = db
	goto ag
ah:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	af = de
	ag = F + f
	goto ai
aj:
	m.StepsLeft = c - 1
	dg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, L, 7, d)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = b
		j = e
		k = af
		l = ag
		n = L
		o = d
		p = u
		q = v
		r = 6
		goto a
	}
	ah = dg
	goto ak
al:
	bs = di
	goto am
an:
	m.StepsLeft = c - 1
	dk = Fn4104(m, b)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = b
		j = ai
		k = aj
		l = ak
		n = al
		o = d
		p = am
		q = an
		r = 7
		goto a
	}
	bt = dk
	goto ao
aq:
	m.StepsLeft = c
	return aN
ar:
	m.StepsLeft = c - 1
	Fn1019(m, N, 5)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = N
		j = ao
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var e, c, f, ag, S, z, T, ah, v, a1, a2, a3, a4, a5, a6, a7 int32
	var h, a8, ai, aj, U, A, a9, ak, ba, bb, d, bc, al, F, G, bd int32
	var am, an, H, I, be, ao, bf, bg, ap, bh, aq, J, bi, ar, V, as int32
	var bj, bk, W, bl, bm, bn, at, K, L, N, bo, bp, bq, X, br, bs int32
	var au, av, Y, aw, B, bt, O, s, bu, ax, bv, bw, bx, t, by, P int32
	var bz, bA, bB, bC, bD, ay, u, bE, bF, bG, C, bH, w, Z, bI, az int32
	var aA, aB, bJ, bK, aC, aD, aa, ab, aE, bL, bM, aF, ac, aG, aH, aI int32
	var ad, bN, x, D, ae, Q, bO, R, bP, bQ, bR, aJ, y, aK, aL, bS int32
	var af, bT, bU, bV, aM, E, bW, j, k, l, n, o, p, q, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	r = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	e = l0
	c = l1
	f = l2
	ag = r
	S = r
	z = r
	T = r
	ah = r
	v = r
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	h = r
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	U = ag
	A = ah
j:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(h == ak) != 0 {
		goto k
	}
	d = T
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	F = U
	G = S
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	H = F
	I = G
p:
	be = m.G1
	if I != 0 {
		goto q
	}
	ao = 1
r:
	if ao != 0 {
		goto s
	}
	J = H
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	K = J
	L = I
	N = z
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	X = K
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	av = L
z:
	Y = X
	aw = av
	B = N
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	O = Y
	s = aw
C:
	bu = m.G1
	if O != 0 {
		goto D
	}
	ax = 1
E:
	if ax == 0 {
		E = s
		goto b
	}
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	t = v
G:
	by = m.G1
	if by != 0 {
		goto H
	}
	P = base.B2i32(t == 0)
I:
	bz = m.G1
	if P|bz == 0 {
		goto J
	}
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	ay = P
L:
	u = ay
M:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	C = B
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	x = f
	D = u
	ae = s
	Q = C
Q:
	bO = m.G1
	if bO == 0 {
		goto R
	}
	R = ae
S:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	aJ = R
U:
	y = aJ
V:
	if uint32(x) < uint32(y) {
		goto W
	}
	aK = y
X:
	if y != 0 {
		goto Y
	}
	aL = 0
Z:
	bS = m.G1
	if bS != 0 {
		goto aa
	}
	af = aL
ab:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
	aM = y
ad:
	E = aM
b:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aS
	c = a0
	f = aT
	ag = aU
	S = aV
	z = aW
	T = aX
	ah = aY
	v = aZ
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 36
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
	h = a7
	goto h
i:
	ai = m.G0
	aj = ai - 16
	m.G0 = aj
	U = ai
	A = aj
	goto j
k:
	m.StepsLeft = b - 1
	ba = Fn631(m, e, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = f
		k = U
		l = S
		n = z
		o = T
		p = v
		q = 0
		goto a
	}
	d = ba
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	F = al & 3145728
	G = al
	goto n
o:
	if F != 0 {
		Y = F
		aw = G
		B = z
		goto A
	}
	am = 127
	an = int32(uint32(G)>>22) & am
	H = an
	I = base.B2i32(an != am)
	goto p
q:
	ao = be
	goto r
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
	aq = H
ag:
	J = aq
	goto t
af:
	m.StepsLeft = b - 1
	bg = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bh = m.G1
	if bh == ap {
		j = f
		k = H
		l = I
		n = z
		o = d
		p = v
		q = ap
		goto a
	}
	aq = bg
	goto ag
u:
	ar = c + 12
	V = 0
	if J < V {
		W = V
		goto c
	}
	as = J & 16777215
	bj = *(*int32)(unsafe.Add(a, _consts[37]))
	if bj <= as {
		W = V
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(as*12)+uint32(_consts[38])))
	W = bk
c:
	bl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bm&32 != 0 {
		goto ah
	}
	at = ar
ai:
	K = W
	L = at
	N = bl
	goto v
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = bn
	goto ai
w:
	m.StepsLeft = b - 1
	bp = Fn3992(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = f
		k = K
		l = L
		n = N
		o = d
		p = v
		q = 2
		goto a
	}
	X = bp
	goto x
y:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bs&-3145729 | X
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	av = au
	goto z
B:
	O = base.B2i32(Y == 3145728)
	s = -1
	goto C
D:
	ax = bu
	goto E
F:
	m.StepsLeft = b - 1
	bw = Fn4046(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = f
		k = O
		l = s
		n = B
		o = d
		p = v
		q = 3
		goto a
	}
	t = bw
	goto G
H:
	P = O
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	u = bA
	goto M
K:
	m.StepsLeft = b - 1
	bC = Fn4045(m, e, d)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = f
		k = P
		l = s
		n = B
		o = d
		p = t
		q = 4
		goto a
	}
	ay = bC
	goto L
N:
	m.StepsLeft = b - 1
	bF = Fn4045(m, c, d)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = f
		k = u
		l = s
		n = B
		o = d
		p = t
		q = 5
		goto a
	}
	C = bF
	goto O
P:
	if u < C {
		E = s
		goto b
	}
	if u-f < C {
		goto aj
	}
	w = f
ak:
	if u == 0 {
		E = w
		goto b
	}
	Z = e + 12
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI&32 == 0 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w != 0 {
		ad = az
		goto d
	}
	aA = az
am:
	aB = c + 12
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bJ&32 != 0 {
		goto an
	}
	aC = aB
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aD != 0 {
		goto ap
	}
aq:
	aH = 0
ar:
	if aH != 0 {
		goto as
	}
	aI = 0
at:
	E = aI
	goto b
aj:
	w = u - C
	goto ak
d:
	bN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	x = bN + ad
	D = ad
	ae = w
	Q = base.B2i32(t == 0)
	goto Q
al:
	if w == 0 {
		aA = Z
		goto am
	}
	ad = Z
	goto d
an:
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bK
	goto ao
ap:
	aa = aA
	ab = aC
	aE = aD
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aF = bL - bM
	if aF != 0 {
		aH = aF
		goto ar
	}
	ac = 1
	aG = aE - ac
	if aG != 0 {
		aa = aa + ac
		ab = ab + ac
		aE = aG
		goto au
	}
	goto aq
as:
	aI = -1
	goto at
R:
	if Q == 0 {
		y = D + ae
		goto V
	}
	R = A + 12
	goto S
T:
	m.StepsLeft = b - 1
	bQ = Fn4063(m, D, x, R, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = x
		k = D
		l = R
		n = Q
		o = d
		p = t
		q = 6
		goto a
	}
	aJ = bQ
	goto U
W:
	aK = x
	goto X
Y:
	aL = aK
	goto Z
aa:
	af = x
	goto ab
ac:
	m.StepsLeft = b - 1
	bU = Fn4257(m, e, c, af, d)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = af
		k = D
		l = y
		n = Q
		o = d
		p = t
		q = 7
		goto a
	}
	aM = bU
	goto ad
ae:
	m.G0 = A + 16
	m.StepsLeft = b
	return E
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, R, g, aT, aU, aV, ao, I, aW, J, K, L, N int32
	var O, bU, bV, bW, bX, bY, bZ, b0, i, b1, aX, aY, aZ, b2, ap, S int32
	var aq, ar, E, b3, as, F, b4, G, T, at, U, b5, a0, b6, b7, b8 int32
	var b9, ca, cb, cc, V, cd, ce, cf, cg, ch, ci, cj, ck, a1, a2, cl int32
	var cm, a3, cn, co, cp, cq, cr, cs, a4, ct, cu, cv, cw, cx, a5, cy int32
	var c, a6, cz, W, cA, a7, cB, cC, a8, a9, j, k, l, n, ba, bb int32
	var au, X, bc, cD, cE, cF, bd, be, bf, cG, av, aw, h, cH, cI, cJ int32
	var ax, cK, bg, bh, bi, o, bj, ay, C, cL, cM, bk, bl, cN, P, H int32
	var cO, bm, cP, cQ, cR, az, Y, D, cS, cT, cU, Z, bn, aa, ab, cV int32
	var cW, cX, bo, aA, aB, cY, bp, aC, ac, Q, ad, ae, af, ag, ah, ai int32
	var aj, cZ, c0, ak, c1, aD, c2, c3, c4, c5, c6, aE, c7, c8, c9, p int32
	var aF, al, da, db, dc, dd, de, df, dg, am, dh, aG, di, aH, bq, br int32
	var bs, dj, dk, bt, dl, dm, bu, dn, do, dp, dq, dr, aI, ds, dt, du int32
	var dv, dw, dx, aJ, dy, dz, dA, bv, dB, bw, dC, dD, aK, dE, aL, dF int32
	var dG, dH, dI, dJ, aM, dK, dL, dM, q, aN, aO, dN, dO, dP, dQ, dR int32
	var dS, dT, an, dU, aP, dV, aQ, bx, by, bz, dW, dX, bA, dY, dZ, bB int32
	var d0, d1, d2, d3, d4, aR, d5, d6, d7, d8, d9, ea, aS, eb, ec, ed int32
	var ee, ef, r, s, t, u, v, w, x, y, z, A, B, eg, eh, ei int32
	var ej, ek, el, e, em, en, eo int32
	f = 0
	bC = m.G1
	if bC == 2 {
		goto l
	}
	R = l0
	g = l1
	aT = f
	aU = f
	aV = f
	ao = f
	I = f
	aW = f
	J = f
	K = f
	L = f
	N = f
	O = f
m:
	bU = m.G1
	if bU == 2 {
		goto n
	}
	i = f
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	S = aT
	aq = aU
	ar = aV
	E = aW
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	G = S
	T = aq
	at = ar
	U = ao
s:
	b5 = m.G1
	a0 = 0
	if base.B2i32(b5 == a0)|base.B2i32(i == a0) != 0 {
		goto t
	}
	c = at
u:
	a6 = 1
	cz = m.G1
	if cz != 0 {
		goto v
	}
	W = E<<(uint(a6)%32) | a6
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	a9 = I
	j = K
	k = L
	l = N
	n = O
A:
	ba = G
	bb = W
	au = U
	X = a9
	bc = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto C
	}
	av = ba
	aw = bb
	h = bc
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	ax = av
F:
	cK = m.G1
	if cK == 0 {
		goto G
	}
	bh = ax
	bi = aw
	o = au
H:
	bj = bh
	ay = bi
	C = X
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto J
	}
	P = bj
	H = ay
K:
	cO = m.G1
	if P != 0 {
		goto L
	}
	bm = 1
M:
	if bm != 0 {
		goto N
	}
	bo = P
	aA = H
	aB = C
O:
	cY = m.G1
	if cY == 0 {
		goto P
	}
	aC = bo
	ac = aA
	Q = c
	ad = o
	ae = aB
	af = h
	ag = j
	ah = k
	ai = l
	aj = n
h:
	cZ = m.G1
	if cZ == 0 {
		goto Q
	}
	ak = aC
R:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
	bw = ak
T:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	aK = bw
V:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	ef = m.G1
	if ef == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 52
	bG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = bH
	g = bT
	aT = bI
	aU = bJ
	aV = bK
	ao = bL
	I = bM
	aW = bN
	J = bO
	K = bP
	L = bQ
	N = bR
	O = bS
	goto m
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = B
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 52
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
	i = b0
	goto o
p:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = 0
	aZ = base.B2i32(aX&8192 == aY)
	if aZ == aY {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ap = b2
aa:
	S = base.B2i32(ap < 11)
	aq = aZ
	ar = g
	E = ap
	goto q
Z:
	ap = int32(uint32(aX)>>15) & 127
	goto aa
r:
	if S != 0 {
		aC = S
		ac = aq
		Q = ar
		ad = ao
		ae = I
		af = J
		ag = K
		ah = L
		ai = N
		aj = O
		goto h
	}
	as = E * 5
	F = 64
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = base.B2i32(F < as)
	if F < as {
		F = F << 1
		goto ab
	}
	G = F
	T = F | 1
	at = b4
	U = as
	goto s
t:
	b6 = m.G1
	if b6 == 2 {
		goto ac
	}
	V = T
ad:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ae
	}
	a1 = 0
af:
	if base.B2i32(cd == 0)|base.B2i32(a1 == 0) != 0 {
		goto ag
	}
	a3 = V
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cy = m.G1
	if cy == 1 {
		r = G
		s = T
		t = at
		u = U
		v = I
		w = J
		x = K
		y = L
		z = N
		A = O
		B = 0
		goto a
	}
	c = a5
	goto u
ac:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	V = cc
	goto ad
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = a2
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + a4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = V
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + a4
	a5 = 0
	goto i
ae:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a1 = ck
	goto af
ag:
	a2 = 0
	m.StepsLeft = b - 1
	cl = Fn169(m, a2, V)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aj
	}
	a3 = cl
	goto ah
ai:
	a5 = a3
	goto i
v:
	W = T
	goto w
x:
	m.StepsLeft = b - 1
	Fn181(m, c, G, W)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cB = m.G1
	if cB == a7 {
		r = G
		s = W
		t = c
		u = U
		v = I
		w = J
		x = K
		y = L
		z = N
		A = O
		B = a7
		goto a
	}
	goto y
z:
	a8 = 8
	a9 = 0
	j = g + a8
	k = G - 2
	l = c + a8
	n = g + 16
	goto A
C:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cE&32 != 0 {
		goto ak
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = cF
al:
	be = X << 2
	bf = bd + be
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	av = bf
	aw = be
	h = cG
	goto D
ak:
	bd = j
	goto al
E:
	m.StepsLeft = b - 1
	cI = Fn4335(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		r = av
		s = aw
		t = c
		u = au
		v = X
		w = h
		x = j
		y = k
		z = l
		A = n
		B = 2
		goto a
	}
	ax = cI
	goto F
G:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = bg
	bi = int32(uint32(ax) >> 3)
	o = bg & 8192
	goto H
J:
	if o != 0 {
		goto am
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bk = cM
an:
	bl = ay & k
	cN = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2)))
	P = cN & -3
	H = bl
	goto K
am:
	bk = l
	goto an
L:
	bm = cO
	goto M
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 3) != 0 {
		goto ao
	}
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	Y = P
	D = H
ar:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(i == 4) != 0 {
		goto as
	}
at:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	aa = Y
	ab = C
av:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 5) != 0 {
		goto aw
	}
ax:
	cX = m.G1
	if cX == 0 {
		aC = aa
		ac = D
		Q = c
		ad = o
		ae = ab
		af = h
		ag = j
		ah = k
		ai = l
		aj = n
		goto h
	}
	bo = aa
	aA = D
	aB = ab
	goto O
ao:
	m.StepsLeft = b - 1
	Fn181(m, c, H, h)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		r = P
		s = H
		t = c
		u = o
		v = C
		w = h
		x = j
		y = k
		z = l
		A = n
		B = 3
		goto a
	}
	goto ap
aq:
	az = 1
	Y = H | az
	D = C<<(uint(az)%32) | az
	goto ar
as:
	m.StepsLeft = b - 1
	Fn181(m, c, Y, D)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		r = Y
		s = D
		t = c
		u = o
		v = C
		w = h
		x = j
		y = k
		z = l
		A = n
		B = 4
		goto a
	}
	goto at
au:
	Z = C + 1
	bn = base.B2i32(Z != E)
	if Z != E {
		ba = bn
		bb = D
		au = o
		X = Z
		bc = h
		goto B
	}
	aa = bn
	ab = Z
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		r = aa
		s = D
		t = c
		u = o
		v = ab
		w = h
		x = j
		y = k
		z = l
		A = n
		B = 5
		goto a
	}
	goto ax
P:
	bp = aA * 5
	bj = bp
	ay = bp + 2
	C = aB
	goto I
Q:
	c0 = *(*int32)(unsafe.Add(a, _consts[84]))
	ak = c0
	goto R
S:
	aD = 0
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	p = R
	aF = ak
	al = g
az:
	da = m.G1
	if da == 2 {
		goto aA
	}
	am = aD
aB:
	dh = m.G1
	if dh != 0 {
		goto aC
	}
	aG = base.B2i32(p == 0)
aD:
	di = m.G1
	if di == 0 {
		goto aE
	}
	br = aG
	bs = aD
aF:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
aH:
	dk = m.G1
	bt = 0
	if base.B2i32(dk == bt)|base.B2i32(am == bt) != 0 {
		goto aI
	}
d:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(am == 1) != 0 {
		goto aJ
	}
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(am == 2) != 0 {
		goto aM
	}
aN:
	dr = m.G1
	if dr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dB = m.G1
	if dB == 1 {
		r = ak
		s = ac
		t = Q
		u = ad
		v = ae
		w = af
		x = ag
		y = ah
		z = ai
		A = aj
		B = 6
		goto a
	}
	bw = bv
	goto T
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	p = c7
	aF = c8
	al = c9
	goto az
e:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aI
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = p
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = al
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	bv = 0
	goto j
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	am = dg
	goto aB
aC:
	aG = aD
	goto aD
aE:
	if aG != 0 {
		goto b
	}
	if p&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = aH & 31
	if bq == 27 {
		goto b
	}
	if aH&2048 != 0 {
		goto b
	}
	br = aH
	bs = base.B2i32(bq != 5)
	goto aF
aG:
	if bs != 0 {
		goto d
	}
	if br&49152 == 0 {
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4019(m, p)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		aI = 0
		goto e
	}
	goto d
aJ:
	m.StepsLeft = b - 1
	Fn4817(m, p, aF, al)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dn = m.G1
	if dn == bu {
		aI = bu
		goto e
	}
	goto aK
aL:
	bv = al
	goto j
aM:
	m.StepsLeft = b - 1
	Fn1119(m, p)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aI = 2
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dD = *(*int32)(unsafe.Add(a, _consts[85]))
	aK = dD
	goto V
W:
	aL = 0
	dF = m.G1
	if dF == 2 {
		goto aP
	}
	q = R
	aN = aK
	aO = Q
aQ:
	dN = m.G1
	if dN == 2 {
		goto aR
	}
	an = aL
aS:
	dU = m.G1
	if dU != 0 {
		goto aT
	}
	aP = base.B2i32(q == 0)
aU:
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	by = aP
	bz = aL
aW:
	dW = m.G1
	if dW == 0 {
		goto aX
	}
aY:
	dX = m.G1
	bA = 0
	if base.B2i32(dX == bA)|base.B2i32(an == bA) != 0 {
		goto aZ
	}
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(an == 1) != 0 {
		goto a0
	}
a1:
	d1 = m.G1
	if d1 == 0 {
		goto k
	}
c:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(an == 2) != 0 {
		goto a2
	}
a3:
	d4 = m.G1
	if d4 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ee = m.G1
	if ee == 1 {
		r = aK
		s = ac
		t = Q
		u = ad
		v = ae
		w = af
		x = ag
		y = ah
		z = ai
		A = aj
		B = 7
		goto a
	}
	goto X
aP:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aM)))
	dL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	q = dK
	aN = dL
	aO = dM
	goto aQ
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aR
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = q
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aO
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	goto k
aR:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	an = dT
	goto aS
aT:
	aP = aL
	goto aU
aV:
	if aP != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = aQ & 31
	if bx == 27 {
		goto c
	}
	if aQ&2048 != 0 {
		goto c
	}
	by = aQ
	bz = base.B2i32(bx != 5)
	goto aW
aX:
	if bz != 0 {
		goto f
	}
	if by&49152 == 0 {
		goto f
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4019(m, q)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aR = 0
		goto g
	}
	goto f
a0:
	m.StepsLeft = b - 1
	Fn4817(m, q, aN, aO)
	a = m.M
	b = m.StepsLeft
	bB = 1
	d0 = m.G1
	if d0 == bB {
		aR = bB
		goto g
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1119(m, q)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aR = 2
		goto g
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b
	return g
}
func Fn4662(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bZ, b0, b1, b2, b3, u, b4, b5, b6, aD, aE, X, b7, b8, b9 int32
	var ca, cb, cc, cd, g, ce, cf, aF, cg, D, c, ch, aG, ci, aH, E int32
	var cj, ck, cl, cm, cn, Y, co, cp, cq, aI, aJ, F, cr, cs, ct, cu int32
	var cv, cw, cx, aK, cy, cz, G, Z, H, cA, aL, aM, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, aa, cK, cL, cM, cN, cO, f, aN, aO, I, aP int32
	var cP, J, ab, aQ, cQ, K, ac, aR, cR, L, aS, q, aT, ad, aU, aV int32
	var aW, ae, aX, N, aY, cS, af, aZ, a0, a1, a2, a3, O, cT, a4, a5 int32
	var cU, a6, ag, a7, cV, cW, a8, P, v, a9, cX, cY, ah, cZ, c0, c1 int32
	var c2, c3, ai, c4, c5, c6, w, ba, bb, c7, c8, c9, da, db, dc, dd int32
	var aj, de, df, dg, Q, ak, dh, bc, di, dj, e, dk, dl, dm, bd, dn int32
	var do, be, bf, al, bg, dp, bh, bi, bj, bk, dq, dr, ds, dt, du, dv int32
	var am, dw, dx, dy, bl, bm, dz, bn, an, dA, dB, dC, dD, dE, dF, bo int32
	var dG, bp, r, h, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, R, dR int32
	var bq, br, ao, dS, ap, dT, dU, dV, dW, dX, aq, dY, dZ, bs, bt, d0 int32
	var d1, d2, d3, d4, d5, d6, ar, d7, bu, d8, d9, S, as, ea, bv, eb int32
	var ec, d, ed, ee, ef, bw, eg, eh, bx, by, bz, ei, bA, ej, bB, bC int32
	var ek, el, em, en, eo, ep, at, eq, er, es, au, et, av, eu, bD, ev int32
	var bE, o, ew, ex, bF, ey, ez, eA, bG, bH, eB, eC, i, j, k, eD int32
	var eE, eF, eG, eH, eI, x, eJ, eK, eL int32
	var bI, eM, eN, aw, y, eO, bJ, bK, ax, bL, bM, bN, bO, ay, bP, az int64
	var bQ, bR, aA, bS, bT, bU, bV, bW, bX, T, eP, z, eQ, U, eR, s int64
	var eS, V, eT, A, W, B, eU, p, bY, t, aB, aC, l, n int64
	_ = cB
	C = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	aD = C
	aE = C
	X = C
	aw = bI
	y = bI
k:
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	g = C
m:
	ce = m.G1
	if ce == 0 {
		goto n
	}
	D = aD
	c = aE
o:
	ch = m.G1
	if D != 0 {
		goto p
	}
	aG = 1
q:
	if aG == 0 {
		goto b
	}
	ci = m.G1
	aH = 0
	if base.B2i32(ci == aH)|base.B2i32(g == aH) != 0 {
		goto r
	}
	ax = aw
s:
	cO = m.G1
	if cO == 0 {
		goto t
	}
	P = D
	v = X
	T = ax
u:
	a9 = 1
	cX = m.G1
	if cX|P == 0 {
		an = v<<(uint(a9)%32) | a9
		goto v
	}
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	bn = P
x:
	an = bn
v:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	r = an
	h = v
z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	z = T
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	U = y
D:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	s = U
F:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	V = z
H:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
	A = V
J:
	dQ = m.G1
	if dQ != 0 {
		goto K
	}
	R = base.B2i32(A&1 == 0)
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	ao = R
	B = A
N:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
	av = ao
P:
	eu = m.G1
	if eu == 0 {
		o = av
		aC = B
		goto d
	}
	bD = av
	aB = B
Q:
	ev = m.G1
	if ev != 0 {
		goto R
	}
	bE = base.I32_wrap_i64(aB)
S:
	o = bE
	aC = aB
d:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto T
	}
	bF = base.B2i32(o&1 == 0)
U:
	if ew|bF != 0 {
		goto V
	}
	bH = o >> 1
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
b:
	eC = m.G1
	if eC == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eM = *(*int64)(unsafe.Add(a, uint32(u)+20))
	eN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aD = b4
	aE = b5
	X = b6
	aw = eN
	y = eM
	goto k
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = k
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = n
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	m.StepsLeft = b
	return
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto m
n:
	cf = m.G0
	aF = cf - 80
	m.G0 = aF
	cg = *(*int32)(unsafe.Add(a, _consts[86]))
	D = cg
	c = aF
	goto o
p:
	aG = ch
	goto q
r:
	E = 0
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	aI = E
	aJ = E
	F = E
ab:
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	aK = E
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	Z = aI
	H = aJ
af:
	cA = m.G1
	aL = 0
	if base.B2i32(cA == aL)|base.B2i32(aK == aL) != 0 {
		goto ag
	}
ah:
	cD = m.G1
	if cD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		i = D
		j = X
		l = aw
		n = y
		k = 0
		goto a
	}
	ax = bK
	goto s
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aI = cq
	aJ = cp
	F = co
	goto ab
aj:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	bK = 0
	goto e
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aK = cx
	goto ad
ae:
	cz = m.G0
	G = cz - 16
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	Z = G + 8
	H = G
	goto af
ag:
	aM = 0
	m.StepsLeft = b - 1
	cB = Fn5906(m, aM, 1000000000, Z)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aj
	}
	goto ah
ai:
	eO = *(*int64)(unsafe.Add(a, uint32(H)+8))
	bJ = base.I64_div_u_s(eO, int64(1000000000))
	if F != 0 {
		goto ak
	}
al:
	m.G0 = H + 16
	bK = bJ
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(F))) = bJ
	goto al
t:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	bL = *(*int64)(unsafe.Add(a, uint32(c+72)))
	f = c + 24
	aN = -1
	if uint64(bL-67908586878892801) < 18310926899920143615 {
		ag = aN
		goto f
	}
	bM = bL - 951868800
	bN = 86400
	bO = base.I64_div_s(bM, bN)
	ay = bM - bO*bN
	bP = 63
	az = ay>>(uint(bP)%64) + bO
	bQ = 146097
	bR = base.I64_div_s(az, bQ)
	aA = az - bR*bQ
	aO = base.I32_wrap_i64(aA)
	if aA < 0 {
		goto am
	}
	I = aO
an:
	aP = 36524
	cP = base.I32_div_u_s(I, aP)
	if uint32(I-146096) < uint32(aP) {
		goto ao
	}
	J = cP
ap:
	ab = J*-36524 + I
	aQ = 1461
	cQ = base.I32_div_s(ab, aQ)
	if uint32(ab-36525) < uint32(aQ) {
		goto aq
	}
	K = cQ
ar:
	ac = K*-1461 + ab
	aR = 365
	cR = base.I32_div_s(ac, aR)
	if uint32(ac-1460) < uint32(aR) {
		goto as
	}
	L = cR
at:
	aS = 31
	bS = base.I64_rem_s(az+3, int64(7))
	q = L*-365 + ac
	aT = 0
	if aS <= q {
		goto au
	}
	N = aT
	aY = q
av:
	cS = base.B2i32(9 < uint32(N))
	bT = (aA>>(uint(bP)%64)+bR)*400 + base.I64_extend_i32_s(K<<2+J*100+L) + base.I64_extend_i32_u(cS)
	if uint64(bT-2147483548) < 18446744069414584320 {
		ag = aN
		goto f
	}
	af = 0
	aZ = 306
	if q < aZ {
		goto aw
	}
	a0 = q - aZ
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a0
	a1 = base.I32_wrap_i64(bS)
	if bS < 0 {
		goto ay
	}
	a2 = a1
az:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY + 1
	a3 = base.I32_wrap_i64(ay)
	if ay < 0 {
		goto aA
	}
	O = a3
aB:
	cT = base.I32_div_u_s(O, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(bT) + 100
	a4 = 60
	a5 = base.I32_div_u_s(O, a4)
	cU = base.I32_rem_u_s(a5, a4)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cU
	if 9 < uint32(N) {
		goto aC
	}
	a6 = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6 + N
	*(*int32)(unsafe.Add(a, uint32(f))) = O - a5*60
	ag = 0
f:
	if ag < 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 17811126
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
aF:
	m.StepsLeft = b - 1
	a7 = Fn4663(m, c+72, c+24)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	*(*int32)(unsafe.Add(a, _consts[86])) = cV
	bU = *(*int64)(unsafe.Add(a, uint32(c)+72))
	bV = 9223372036823153407
	if uint64(bU) < uint64(bV) {
		goto aG
	}
	bW = bV
aH:
	bX = bW + 31622400
	*(*int64)(unsafe.Add(a, _consts[88])) = bX
	m.StepsLeft = b - 1
	cW = Fn4663(m, 17865432, c+24)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = base.B2i32(a8+1073743724 < 0)
	v = a8 + 1900
	T = bX
	goto u
am:
	I = aO + 146097
	goto an
ao:
	J = 3
	goto ap
aq:
	K = 24
	goto ar
as:
	L = 3
	goto at
au:
	ad = aT
	aU = q
	aV = aS
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = ad + 1
	ae = aU - aV
	aX = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[87]))))
	if aX <= ae {
		ad = aW
		aU = ae
		aV = aX
		goto aI
	}
	N = aW
	aY = ae
	goto av
aw:
	a0 = q + base.B2i32(L == af)&(base.B2i32(J == af)|base.B2i32(K != af)) + 59
	goto ax
ay:
	a2 = a1 + 7
	goto az
aA:
	O = a3 + 86400
	goto aB
aC:
	a6 = -10
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[39])) = 61
	goto aF
aG:
	bW = bU
	goto aH
w:
	ah = 0
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	w = v
	ba = ah
	bb = ah
aK:
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	aj = ah
aM:
	de = m.G1
	if de == 0 {
		goto aN
	}
	Q = ba
	ak = bb
aO:
	dh = m.G1
	bc = 0
	if base.B2i32(dh == bc)|base.B2i32(aj == bc) != 0 {
		goto aP
	}
	e = Q
aQ:
	dk = m.G1
	if dk == 0 {
		goto aR
	}
aS:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aj == 1) != 0 {
		goto aT
	}
aU:
	do = m.G1
	if do == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dz = m.G1
	if dz == bm {
		i = P
		j = v
		l = T
		n = y
		k = bm
		goto a
	}
	bn = bl
	goto x
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = c4
	ba = c6
	bb = c5
	goto aK
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bk
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ak
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bl = 0
	goto g
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aj = dd
	goto aM
aN:
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = dg
	ak = df
	goto aO
aP:
	m.StepsLeft = b - 1
	di = Fn1440(m, Q, ak, 10, 20)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bj = Q
		bk = 0
		goto h
	}
	e = di
	goto aQ
aR:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dl&-253953 | 57344
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dn = m.G1
	if dn == bd {
		bj = e
		bk = bd
		goto h
	}
	goto aU
aV:
	be = w >> 31
	bf = be ^ w - be
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al&16384 != 0 {
		goto aW
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bf
	bh = al
	bi = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bi
	if w < 0 {
		goto aY
	}
aZ:
	bl = e
	goto g
aW:
	bg = al&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
	bi = bf
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = bh & -8193
	goto aZ
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967297
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	dC = dB & 63
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(dC)
	dD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = dD<<18&8126464 | (dE<<13&253952 | (dF<<9+512)&7680)
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = bo | dG<<23&528482304
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	r = bp
	h = bo
	goto z
A:
	m.StepsLeft = b - 1
	eP = Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = r
		j = h
		l = T
		n = y
		k = 2
		goto a
	}
	z = eP
	goto B
C:
	eQ = *(*int64)(unsafe.Add(a, _consts[88]))
	U = eQ
	goto D
E:
	m.StepsLeft = b - 1
	eR = Fn4556(m, U)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = r
		j = h
		l = z
		n = U
		k = 3
		goto a
	}
	s = eR
	goto F
G:
	m.StepsLeft = b - 1
	eS = Fn4569(m, z)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = r
		j = h
		l = z
		n = s
		k = 4
		goto a
	}
	V = eS
	goto H
I:
	m.StepsLeft = b - 1
	eT = Fn4580(m, s, V)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = r
		j = h
		l = V
		n = s
		k = 5
		goto a
	}
	A = eT
	goto J
K:
	R = r
	goto L
M:
	if R != 0 {
		bD = R
		aB = A
		goto Q
	}
	W = A >> 1
	bq = base.B2i32(2147483647 < uint64(W+1073741824))
	if bq != 0 {
		ao = bq
		B = W
		goto N
	}
	br = 1
	o = base.I32_wrap_i64(W)<<(uint(br)%32) | br
	aC = W
	goto d
O:
	ap = 0
	dT = m.G1
	if dT == 2 {
		goto a0
	}
	p = B
	bs = ap
	bt = ap
a1:
	d0 = m.G1
	if d0 == 2 {
		goto a2
	}
	ar = ap
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	S = bs
	as = bt
a5:
	ea = m.G1
	bv = 0
	if base.B2i32(ea == bv)|base.B2i32(ar == bv) != 0 {
		goto a6
	}
	d = S
a7:
	ed = m.G1
	if ed == 0 {
		goto a8
	}
a9:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ar == 1) != 0 {
		goto ba
	}
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	et = m.G1
	if et == 1 {
		i = ao
		j = h
		l = B
		n = s
		k = 6
		goto a
	}
	av = au
	goto P
a0:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dX)))
	eU = *(*int64)(unsafe.Add(a, uint32(aq)))
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	p = eU
	bs = dZ
	bt = dY
	goto a1
i:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bC
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(at))) = p
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = as
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	au = 0
	goto c
a2:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	ar = d6
	goto a3
a4:
	if !(uint64(p+1073741824) <= 2147483647) {
		d8 = *(*int32)(unsafe.Add(a, _consts[2]))
		d9 = *(*int32)(unsafe.Add(a, _consts[1]))
		S = d9
		as = d8
		goto a5
	}
	bu = 1
	au = base.I32_wrap_i64(p)<<(uint(bu)%32) | bu
	goto c
a6:
	m.StepsLeft = b - 1
	eb = Fn1440(m, S, as, 10, 20)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bB = S
		bC = 0
		goto i
	}
	d = eb
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ee&-253953 | 90112
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eg = m.G1
	if eg == bw {
		bB = d
		bC = bw
		goto i
	}
	goto bb
bc:
	bY = p >> 63
	t = bY ^ p - bY
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&16384 != 0 {
		goto bd
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(ei))) = t
	if 4294967296 <= uint64(t) {
		goto be
	}
	bA = base.B2i32(base.I32_wrap_i64(t) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bA
bg:
	if p < 0 {
		goto bh
	}
bi:
	au = d
	goto c
bd:
	*(*int64)(unsafe.Add(a, uint32(d+8))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto bj
	}
	by = 0
bk:
	if 4294967296 <= uint64(t) {
		goto bl
	}
	bz = by
bm:
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&-229377 | bz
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
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ej & -8193
	goto bi
R:
	bE = bD
	goto S
T:
	bF = h
	goto U
V:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 7) != 0 {
		goto bn
	}
	bG = o
bo:
	bH = bG
	goto W
bn:
	m.StepsLeft = b - 1
	ez = Fn2657(m, o)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = o
		j = h
		l = aC
		n = s
		k = 7
		goto a
	}
	bG = ez
	goto bo
X:
	*(*int32)(unsafe.Add(a, _consts[89])) = bH
	goto b
Y:
	m.G0 = c + 80
	goto Z
}
func Fn4750(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, n, ax, f, Y, ay, az, Z, aa, aA, o, aB, h, ab, aC, B int32
	var e, ac, aD, c, C, d, ad, D, ae, E, r, af, F, s, ag, G int32
	var t, ah, u, g, ai, aj, p, H, ak, I, al, J, v, am, K, w int32
	var an, L, x, ao, N, i, ap, aq, y, z, ar, as, O, at, P, A int32
	var Q, q, aE, R, j, aF, S, k, aG, T, l, aH, U, V, au, av int32
	var W, X int64
	_, _, _, _, _, _, _ = ax, ay, aB, aE, aF, aG, aH
	aw = *(*int32)(unsafe.Add(a, _consts[90]))
	n = aw
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	ax = 17865636
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	if n == f {
		goto g
	}
	Y = f
h:
	*(*int32)(unsafe.Add(a, _consts[90])) = Y
	if f == -1 {
		n = f
		goto b
	}
	if n != f {
		n = f
		goto b
	}
	ay = 17865636
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	if Z == -1 {
		goto i
	}
	aa = Z
j:
	*(*int32)(unsafe.Add(a, _consts[90])) = aa
	e = f
k:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	W = base.I64_reinterpret_f64(l0)
	ac = base.I32_wrap_i64(int64(uint64(W)>>32)) & 1048575
	X = int64(uint64(W&9218868437227405312) >> 52)
	aD = base.B2i32(X == 0)
	if X == 0 {
		goto l
	}
	c = ac | 1048576
m:
	C = e + 20
	d = base.I32_wrap_i64(W)
	if d != 0 {
		goto n
	}
	if c&7 != 0 {
		goto o
	}
	al = c & 65528
	if al != 0 {
		goto p
	}
	J = 16
q:
	if al != 0 {
		goto r
	}
	v = int32(uint32(c) >> 16)
s:
	am = v & 255
	if am != 0 {
		goto t
	}
	K = J | 8
u:
	if am != 0 {
		goto v
	}
	w = int32(uint32(v) >> 8)
w:
	an = w & 15
	if an != 0 {
		goto x
	}
	L = K | 4
y:
	if an != 0 {
		goto z
	}
	x = int32(uint32(w) >> 4)
A:
	ao = x & 3
	if ao != 0 {
		goto B
	}
	N = L | 2
C:
	if ao != 0 {
		goto D
	}
	i = int32(uint32(x) >> 2)
E:
	if i&1 != 0 {
		goto F
	}
	if i != 0 {
		goto G
	}
	ap = 32
H:
	if i != 0 {
		goto I
	}
	aq = c
J:
	y = aq
	z = ap
a:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ar
	*(*int32)(unsafe.Add(a, uint32(e+20))) = y
	A = z + 32
	Q = ar
K:
	if aD == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A - 1074
	q = *(*int32)(unsafe.Add(a, uint32(C+Q<<2-4)))
	aE = base.B2i32(uint32(q) < 65536)
	if uint32(q) < 65536 {
		goto M
	}
	R = 0
N:
	if uint32(q) < 65536 {
		goto O
	}
	j = q
P:
	aF = base.B2i32(uint32(j) < 16777216)
	if uint32(j) < 16777216 {
		goto Q
	}
	S = R
R:
	if uint32(j) < 16777216 {
		goto S
	}
	k = j
T:
	aG = base.B2i32(uint32(k) < 268435456)
	if uint32(k) < 268435456 {
		goto U
	}
	T = S
V:
	if uint32(k) < 268435456 {
		goto W
	}
	l = k
X:
	aH = base.B2i32(uint32(l) < 1073741824)
	if uint32(l) < 1073741824 {
		goto Y
	}
	U = T
Z:
	if uint32(l) < 1073741824 {
		goto aa
	}
	V = l
ab:
	if uint32(V) < 1073741824 {
		goto ac
	}
	au = U + 1
ad:
	if V < 0 {
		goto ae
	}
	av = au
af:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q<<5 - av
	m.StepsLeft = b
	return e
f:
	aA = *(*int32)(unsafe.Add(a, _consts[91]))
	o = aA
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((o-17865696)>>3+4) {
		goto ah
	}
	aB = 17841844
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if o == h {
		goto ai
	}
	ab = h
aj:
	*(*int32)(unsafe.Add(a, _consts[91])) = ab
	if o != h {
		o = h
		goto ag
	}
	if h != 0 {
		B = h
		goto ak
	}
ah:
	m.StepsLeft = b - 1
	aC = Fn6052(m, 32)
	a = m.M
	b = m.StepsLeft
	B = aC
ak:
	*(*int64)(unsafe.Add(a, uint32(B+4))) = 8589934593
	e = B
	goto k
g:
	Y = -1
	goto h
i:
	aa = az
	goto j
ai:
	ab = o + 32
	goto aj
l:
	c = ac
	goto m
c:
	if O != 0 {
		goto al
	}
	P = 1
am:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = P
	*(*int32)(unsafe.Add(a, uint32(e+24))) = O
	A = at
	Q = P
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	O = c
	at = 0
	goto c
n:
	if d&7 != 0 {
		goto an
	}
	ae = d & 65528
	if ae != 0 {
		goto ao
	}
	E = 16
ap:
	if ae != 0 {
		goto aq
	}
	r = int32(uint32(d) >> 16)
ar:
	af = r & 255
	if af != 0 {
		goto as
	}
	F = E | 8
at:
	if af != 0 {
		goto au
	}
	s = int32(uint32(r) >> 8)
av:
	ag = s & 15
	if ag != 0 {
		goto aw
	}
	G = F | 4
ax:
	if ag != 0 {
		goto ay
	}
	t = int32(uint32(s) >> 4)
az:
	ah = t & 3
	if ah != 0 {
		goto aA
	}
	u = G | 2
aB:
	if ah != 0 {
		goto aC
	}
	g = int32(uint32(t) >> 2)
aD:
	if g&1 == 0 {
		goto aE
	}
	if u == 0 {
		as = g
		goto d
	}
	p = u
	H = g
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(int64(c<<(uint(32-p)%32)) | int64(H))
	O = int32(uint32(c) >> (uint(p) % 32))
	at = p
	goto c
an:
	if d&1 != 0 {
		goto aF
	}
	ad = 2
	if d&ad != 0 {
		goto aG
	}
	D = ad
aH:
	p = D
	H = int32(uint32(d) >> (uint(D) % 32))
	goto e
aF:
	as = d
	goto d
aG:
	D = 1
	goto aH
ao:
	E = 0
	goto ap
aq:
	r = d
	goto ar
as:
	F = E
	goto at
au:
	s = r
	goto av
aw:
	G = F
	goto ax
ay:
	t = s
	goto az
aA:
	u = G
	goto aB
aC:
	g = t
	goto aD
aE:
	if g != 0 {
		goto aI
	}
	ai = 32
aJ:
	if g != 0 {
		goto aK
	}
	aj = d
aL:
	p = ai
	H = aj
	goto e
aI:
	ai = u + 1
	goto aJ
aK:
	aj = int32(uint32(g) >> 1)
	goto aL
o:
	if c&1 != 0 {
		y = c
		z = 0
		goto a
	}
	ak = 2
	if c&ak != 0 {
		goto aM
	}
	I = ak
aN:
	y = int32(uint32(c) >> (uint(I) % 32))
	z = I
	goto a
aM:
	I = 1
	goto aN
p:
	J = 0
	goto q
r:
	v = c
	goto s
t:
	K = J
	goto u
v:
	w = v
	goto w
x:
	L = K
	goto y
z:
	x = w
	goto A
B:
	N = L
	goto C
D:
	i = x
	goto E
F:
	y = i
	z = N
	goto a
G:
	ap = N + 1
	goto H
I:
	aq = int32(uint32(i) >> 1)
	goto J
al:
	P = 2
	goto am
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_wrap_i64(X) + A - 1075
	*(*int32)(unsafe.Add(a, uint32(l2))) = 53 - A
	m.StepsLeft = b
	return e
M:
	R = 16
	goto N
O:
	j = q << 16
	goto P
Q:
	S = R | 8
	goto R
S:
	k = j << 8
	goto T
U:
	T = S | 4
	goto V
W:
	l = k << 4
	goto X
Y:
	U = T | 2
	goto Z
aa:
	V = l << 2
	goto ab
ac:
	au = 32
	goto ad
ae:
	av = U
	goto af
}
func Fn4857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c0, c1, c2, c3, c4, s, c5, c6, c7, c8, c9, da, db, K, L int32
	var x, bc, bd, ae, af, dc, dd, de, df, dg, dh, di, d, dj, dk, be int32
	var N, t, dl, ax, dm, bf, dn, bg, bh, o, O, ag, ah, ai, do, bi int32
	var ay, dp, bj, az, dq, dr, ds, dt, du, bk, dv, dw, aA, aB, dx, dy int32
	var dz, dA, dB, dC, dD, aC, dE, bl, dF, dG, e, dH, bm, dI, dJ, dK int32
	var bn, dL, bo, dM, bp, bq, br, dN, dO, dP, dQ, dR, dS, bs, dT, dU int32
	var dV, bt, dW, c, dX, bu, bv, aj, ak, y, dY, dZ, z, d0, al, d1 int32
	var A, d2, d3, d4, d5, d6, B, d7, d8, d9, ea, eb, ec, aD, bw, bx int32
	var by, bz, bA, ed, ee, ef, eg, eh, ei, ej, bB, ek, bC, bD, el, em int32
	var P, bE, Q, R, en, eo, bF, bG, ep, eq, aE, bH, er, aF, aG, aH int32
	var es, et, bI, eu, bJ, aI, aJ, ev, bK, ew, ex, ey, ez, eA, eB, eC int32
	var eD, bL, eE, bM, eF, eG, eH, eI, eJ, eK, C, eL, eM, eN, bN, eO int32
	var eP, eQ, bO, S, eR, eS, eT, eU, bP, aK, eV, bQ, eW, am, n, eX int32
	var D, T, aL, bR, bS, bT, an, u, v, eY, bU, eZ, aM, e0, e1, e2 int32
	var e3, e4, bV, e5, e6, ao, bW, e7, e8, e9, fa, fb, fc, fd, bX, fe int32
	var ff, aN, fg, bY, fh, fi, bZ, fj, fk, fl, fm, fn, fo, fp, b0, fq int32
	var fr, fs, b1, ft, aO, fu, b2, fv, fw, ap, fx, b3, fy, fz, fA, fB int32
	var fC, b4, fD, fE, aq, b5, fF, fG, fH, fI, fJ, fK, fL, b6, fM, fN int32
	var aP, fO, b7, fP, fQ, b8, fR, fS, fT, fU, fV, fW, fX, b9, fY, fZ int32
	var f0, ca, f1, U, f2, cb, f3, f4, f5, f6, f7, aQ, f8, f9, ga, V int32
	var aR, cc, gb, gc, gd, ge, gf, gg, gh, aS, gi, gj, E, aT, aU, gk int32
	var cd, gl, gm, aV, gn, aW, gp, gq, aX, gr, ce, gs, gt, gu, cf, cg int32
	var gv, gw, gx, gy, gz, gA, aY, gB, gC, gD, gE, gF, gG, gH, ch, ci int32
	var p, q, r, gI, cj, gJ, ar, f, gK, ck, gL, aZ, gM, gN, gO, gP int32
	var gQ, cl, gR, gS, as, cm, gT, gU, gV, gW, gX, gY, gZ, cn, g0, g1 int32
	var a0, g2, co, g3, g4, cp, g5, g6, g7, g8, g9, ha, hb, cq, hc, hd int32
	var he, cr, hf, a1, hg, cs, hh, hi, at, hj, au, hk, F, hl, hm, hn int32
	var ho, hp, G, hq, hr, hs, ht, hu, hv, a2, ct, cu, cv, cw, cx, hw int32
	var hx, hy, hz, hA, hB, hC, cy, hD, cz, cA, hE, hF, W, cB, X, Y int32
	var hG, hH, cC, cD, hI, hJ, a3, cE, hK, a4, a5, a6, hL, hM, cF, hN int32
	var cG, a7, a8, hO, cH, hP, hQ, hR, hS, hT, hU, hV, hW, cI, hX, cJ int32
	var hY, hZ, h0, h1, h2, h3, H, h4, h5, h6, h7, cK, h8, h9, av, ia int32
	var cL, ib, ic, id, ie, ig, cM, ih, ii, aw, cN, ij, ik, il, im, in int32
	var io, ip, cO, iq, ir, a9, is, cP, it, iu, cQ, iv, iw, ix, iy, iz int32
	var iA, iB, cR, iC, iD, iE, cS, iF, Z, iG, iH, iI, iJ, cT, ba, iK int32
	var cU, iL, I, aa, ab, ac, ad, iM, bb, cV, cW, cX, cY, iN, cZ, iO int32
	var iP, g, h, i, j, k, l, iQ, iR, iS, iT, iU, iV, w, iW, iX int32
	var iY int32
	_, _ = ew, hP
	J = 0
	c0 = m.G1
	if c0 == 2 {
		goto u
	}
	K = l0
	L = l1
	x = l2
	bc = J
	bd = J
	ae = J
	af = J
v:
	dc = m.G1
	if dc == 2 {
		goto w
	}
	d = J
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	N = bc
	t = bd
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	ax = K
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	bg = ax
	bh = L
D:
	o = bg
	O = bh
	ag = N
	ah = ae
	ai = af
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if O != 0 {
		goto E
	}
	bi = 1
F:
	ay = 0
	dp = m.G1
	if base.B2i32(dp == ay)|base.B2i32(d == ay) != 0 {
		goto G
	}
	bj = ay
H:
	if bj != 0 {
		goto I
	}
	c = O
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	aj = ag
	ak = ah
	y = ai
L:
	dY = m.G1
	if dY == 0 {
		goto M
	}
	z = ak
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	al = aj
P:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	eP = m.G1
	if eP == 0 {
		goto S
	}
	bO = al
T:
	S = bO
U:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
W:
	eT = m.G1
	if eT == 0 {
		goto X
	}
Y:
	am = S
	n = z
h:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	an = o
	u = am
	v = y
aa:
	eY = m.G1
	if c != 0 {
		goto ab
	}
	bU = 1
ac:
	if bU != 0 {
		goto ad
	}
	b2 = an
ae:
	fv = m.G1
	if fv == 0 {
		goto af
	}
	ap = b2
ag:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	U = ap
ai:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
ak:
	gF = m.G1
	if gF == 0 {
		goto al
	}
	ch = U
	ci = c
	p = u
	q = n
	r = v
am:
	gI = m.G1
	if gI == 0 {
		goto an
	}
	ar = ch
	f = ci
ao:
	gK = m.G1
	if f != 0 {
		goto ap
	}
	ck = 1
aq:
	if ck != 0 {
		goto ar
	}
	cs = ar
as:
	hh = m.G1
	if hh == 0 {
		goto at
	}
	at = cs
au:
	hj = m.G1
	if hj == 0 {
		goto av
	}
	au = at
aw:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 7) != 0 {
		goto ax
	}
ay:
	cK = au
az:
	h8 = m.G1
	if h8 == 0 {
		goto aA
	}
	av = cK
aB:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 8) != 0 {
		goto aC
	}
	Z = av
aD:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
aF:
	iI = m.G1
	if iI == 0 {
		goto aG
	}
aH:
	I = Z
	aa = f
	ab = p
	ac = q
	ad = r
b:
	iM = m.G1
	if iM == 0 {
		goto aI
	}
	bb = I
	cV = aa
	cW = ab
	cX = ac
	cY = ad
aJ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
aL:
	iP = m.G1
	if iP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 28
	c4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	da = *(*int32)(unsafe.Add(a, uint32(s)+24))
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = c5
	L = db
	x = c6
	bc = c7
	bd = c8
	ae = c9
	af = da
	goto v
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = l
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 28
	m.StepsLeft = b
	return 0
w:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	d = di
	goto x
y:
	dk = m.G0
	be = dk - 16
	m.G0 = be
	N = base.B2i32(2 <= uint32(K))
	t = be
	goto z
A:
	if N != 0 {
		bb = K
		cV = L
		cW = N
		cX = ae
		cY = af
		goto aJ
	}
	ax = base.B2i32(K == 0)
	goto B
C:
	if ax == 0 {
		goto aN
	}
aO:
	bg = x
	bh = 0
	goto D
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	dn = base.B2i32(bf&-3 == 0)
	if bf&-3 == 0 {
		ch = dn
		ci = L
		p = N
		q = ae
		r = af
		goto am
	}
	goto aO
E:
	bi = do
	goto F
G:
	bj = bi
	goto H
I:
	az = 0
	dq = m.G1
	if dq == 2 {
		goto aP
	}
	aA = az
	aB = az
aQ:
	dx = m.G1
	if dx == 2 {
		goto aR
	}
	aC = az
aS:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(aC == bl) != 0 {
		goto aT
	}
	e = aA
aU:
	dH = m.G1
	if dH == 0 {
		goto aV
	}
aW:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aC == 1) != 0 {
		goto aX
	}
	bo = aB
aY:
	dM = m.G1
	if dM == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dW = m.G1
	if dW == 1 {
		g = o
		h = O
		i = ag
		j = ah
		k = ai
		l = 0
		goto a
	}
	c = bt
	goto J
aP:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bk)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aA = dv
	aB = dw
	goto aQ
j:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = br
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aB
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	bt = 0
	goto i
aR:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aC = dD
	goto aS
aT:
	m.StepsLeft = b - 1
	dF = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bq = aA
		br = 0
		goto j
	}
	e = dF
	goto aU
aV:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bm
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bm)
	dI = 770
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17207584
	goto aW
aX:
	m.StepsLeft = b - 1
	dK = Fn1509(m, 48)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dL = m.G1
	if dL == bn {
		bq = e
		br = bn
		goto j
	}
	bo = dK
	goto aY
aZ:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bo
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	bt = e
	goto i
K:
	bu = o + 20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aj = bv
	ak = base.B2i32(bv == 0)
	y = bu
	goto L
M:
	if ak != 0 {
		am = aj
		n = ak
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[29]))
	z = dZ
	goto N
O:
	if z != 0 {
		S = aj
		goto U
	}
	al = t + 8
	goto P
Q:
	A = 0
	d2 = m.G1
	if d2 == 2 {
		goto a0
	}
	aD = al
	bw = A
	bx = A
	by = A
	bz = A
	bA = A
a1:
	ed = m.G1
	if ed == 2 {
		goto a2
	}
	bB = A
a3:
	ek = m.G1
	if ek == 0 {
		goto a4
	}
	P = bw
	bE = bx
	Q = bz
	R = bA
a5:
	en = m.G1
	if en == 0 {
		goto a6
	}
	aF = P
	aG = bE
	aH = R
a7:
	es = m.G1
	if es == 0 {
		goto a8
	}
	aI = aG
	aJ = by
a9:
	ev = m.G1
	bK = 0
	if base.B2i32(ev == bK)|base.B2i32(bB == bK) != 0 {
		goto ba
	}
bb:
	ey = m.G1
	if ey == 0 {
		goto bc
	}
k:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
c:
	eD = m.G1
	if eD == 0 {
		goto be
	}
l:
	bN = 1
	eO = m.G1
	if eO == bN {
		g = o
		h = c
		i = al
		j = z
		k = y
		l = bN
		goto a
	}
	goto R
a0:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	d8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aD = d7
	bw = d8
	bx = d9
	by = ec
	bz = ea
	bA = eb
	goto a1
bf:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aJ
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 24
	goto l
a2:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bB = ej
	goto a3
a4:
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	bD = bC + 32
	el = *(*int32)(unsafe.Add(a, uint32(bD)))
	em = *(*int32)(unsafe.Add(a, _consts[29]))
	P = em
	bE = bD
	Q = bC
	R = el
	goto a5
a6:
	if P == 0 {
		goto bg
	}
	if P != R {
		aE = P
		goto e
	}
	goto c
e:
	bH = Q + 45
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	aF = aE
	aG = base.B2i32(er != 1)
	aH = bH
	goto a7
bh:
	bG = bF + 12
	ep = *(*int32)(unsafe.Add(a, uint32(bG)))
	if R == ep {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bG)))
	aE = eq
	goto e
bg:
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*int32)(unsafe.Add(a, uint32(eo+28)))
	if bF != 0 {
		goto bh
	}
	if R != 0 {
		aE = 0
		goto e
	}
	goto c
a8:
	if aG != 0 {
		goto k
	}
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = et + 28
	eu = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu+24)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[44]))) = 0
	aI = bJ + 88
	aJ = bI
	goto a9
ba:
	m.StepsLeft = b - 1
	ew = Fn5860(m, aI)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bf
	}
	goto bb
bc:
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+24)))
	m.StepsLeft = b - 1
	Fn4418(m, eA+80)
	a = m.M
	b = m.StepsLeft
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eB != 0 {
		goto bi
	}
	goto k
bd:
	*(*int32)(unsafe.Add(a, uint32(Q+32))) = aF
	goto c
be:
	bL = Q + 36
	eE = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = eE + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM
	goto l
S:
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = eQ
	goto T
V:
	m.StepsLeft = b - 1
	Fn4375(m, S, 2794, c)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		g = o
		h = c
		i = S
		j = z
		k = y
		l = 2
		goto a
	}
	goto W
X:
	eU = *(*int32)(unsafe.Add(a, _consts[29]))
	if eU != 0 {
		am = S
		n = z
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = bP + 36
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	bQ = eV - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bQ
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bQ
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eW == 0 {
		goto bj
	}
bk:
	goto Y
bj:
	*(*int32)(unsafe.Add(a, uint32(bP+32))) = 0
	goto bk
Z:
	D = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if D != 0 {
		goto bl
	}
	bS = am
	bT = y
bm:
	an = D
	u = bS
	v = bT
	goto aa
bl:
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = base.B2i32(T != D)
	if T != D {
		o = D
		O = c
		ag = T
		ah = n
		ai = aL
		goto g
	}
	bR = base.B2i32(x == T)
	if x == T {
		o = D
		O = c
		ag = bR
		ah = n
		ai = aL
		goto g
	}
	bS = bR
	bT = aL
	goto bm
ab:
	bU = eY
	goto ac
ad:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 3) != 0 {
		goto bn
	}
	aO = an
bo:
	fu = m.G1
	if fu == 0 {
		I = aO
		aa = c
		ab = u
		ac = n
		ad = v
		goto b
	}
	b2 = aO
	goto ae
bn:
	aM = 0
	e0 = m.G1
	if e0 == 2 {
		goto bp
	}
	ao = aM
	bW = aM
bq:
	e7 = m.G1
	if e7 == 2 {
		goto br
	}
	bX = aM
bs:
	fe = m.G1
	if fe == 0 {
		goto bt
	}
	aN = bW
bu:
	fg = m.G1
	bY = 0
	if base.B2i32(fg == bY)|base.B2i32(bX == bY) != 0 {
		goto bv
	}
	bZ = ao
bw:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ft = m.G1
	if ft == 1 {
		g = an
		h = c
		i = u
		j = n
		k = v
		l = 3
		goto a
	}
	aO = b1
	goto bo
bp:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ao = e5
	bW = e6
	goto bq
by:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ao
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aN
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	b1 = 0
	goto m
br:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bX = fd
	goto bs
bt:
	ff = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = ff
	goto bu
bv:
	m.StepsLeft = b - 1
	fh = Fn169(m, aN, ao)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto by
	}
	bZ = fh
	goto bw
bx:
	b1 = bZ
	goto m
af:
	fw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = fw
	goto ag
ah:
	b3 = 0
	fy = m.G1
	if fy == 2 {
		goto bz
	}
	aq = ap
	b5 = b3
bA:
	fF = m.G1
	if fF == 2 {
		goto bB
	}
	b6 = b3
bC:
	fM = m.G1
	if fM == 0 {
		goto bD
	}
	aP = b5
bE:
	fO = m.G1
	b7 = 0
	if base.B2i32(fO == b7)|base.B2i32(b6 == b7) != 0 {
		goto bF
	}
	b8 = aq
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f1 = m.G1
	if f1 == 1 {
		g = ap
		h = c
		i = u
		j = n
		k = v
		l = 4
		goto a
	}
	U = ca
	goto ai
bz:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(b4)))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aq = fD
	b5 = fE
	goto bA
bI:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aq
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aP
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 8
	ca = 0
	goto n
bB:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b6 = fL
	goto bC
bD:
	fN = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = fN
	goto bE
bF:
	m.StepsLeft = b - 1
	fP = Fn169(m, aP, aq)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bI
	}
	b8 = fP
	goto bG
bH:
	ca = b8
	goto n
aj:
	cb = 0
	f3 = m.G1
	if f3 == 2 {
		goto bJ
	}
	V = c
	aR = 2796
	cc = cb
bK:
	gb = m.G1
	if gb == 2 {
		goto bL
	}
	aS = cb
bM:
	gi = m.G1
	if gi == 0 {
		goto bN
	}
	aT = aR
	aU = cc
bO:
	gk = m.G1
	cd = 0
	if base.B2i32(gk == cd)|base.B2i32(aS == cd) != 0 {
		goto bP
	}
	aV = V
bQ:
	gn = m.G1
	if gn != 0 {
		goto bR
	}
	aW = base.B2i32(aV == 0)
bS:
	gp = m.G1
	if gp == 0 {
		goto bT
	}
	aX = aW
bU:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aS == 1) != 0 {
		goto bV
	}
bW:
	gt = m.G1
	if gt == 0 {
		goto bX
	}
bY:
	gu = m.G1
	if gu == 0 {
		goto bZ
	}
o:
	gE = m.G1
	if gE == 1 {
		g = U
		h = c
		i = u
		j = n
		k = v
		l = 5
		goto a
	}
	goto ak
bJ:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	V = f8
	aR = f9
	cc = ga
	goto bK
p:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cg
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cf
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aU
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	goto o
bL:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aS = gh
	goto bM
bN:
	gj = m.G0
	E = gj - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = V
	aT = E + 4
	aU = E
	goto bO
bP:
	m.StepsLeft = b - 1
	gl = Fn3961(m, V, 1009, aT)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		cf = V
		cg = 0
		goto p
	}
	aV = gl
	goto bQ
bR:
	aW = aV
	goto bS
bT:
	if aW != 0 {
		goto bY
	}
	gq = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = gq
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1016(m, aX, 16818357, 0)
	a = m.M
	b = m.StepsLeft
	ce = 1
	gs = m.G1
	if gs == ce {
		cf = aX
		cg = ce
		goto p
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = aU + 16
	goto o
al:
	gG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn1451(m, gG)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn1451(m, gH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, c)
	a = m.M
	b = m.StepsLeft
	I = U
	aa = c
	ab = u
	ac = n
	ad = v
	goto b
an:
	cj = x + 20
	gJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ar = cj
	f = gJ
	goto ao
ap:
	ck = gK
	goto aq
ar:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 6) != 0 {
		goto b0
	}
	a1 = ar
b1:
	hg = m.G1
	if hg == 0 {
		I = a1
		aa = f
		ab = p
		ac = q
		ad = r
		goto b
	}
	cs = a1
	goto as
b0:
	aZ = 0
	gM = m.G1
	if gM == 2 {
		goto b2
	}
	as = aZ
	cm = aZ
b3:
	gT = m.G1
	if gT == 2 {
		goto b4
	}
	cn = aZ
b5:
	g0 = m.G1
	if g0 == 0 {
		goto b6
	}
	a0 = cm
b7:
	g2 = m.G1
	co = 0
	if base.B2i32(g2 == co)|base.B2i32(cn == co) != 0 {
		goto b8
	}
	cp = as
b9:
	g5 = m.G1
	if g5 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hf = m.G1
	if hf == 1 {
		g = ar
		h = f
		i = p
		j = q
		k = r
		l = 6
		goto a
	}
	a1 = cr
	goto b1
b2:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 8
	gQ = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cl)))
	gS = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	as = gR
	cm = gS
	goto b3
cb:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = as
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	cr = 0
	goto q
b4:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cn = gZ
	goto b5
b6:
	g1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = g1
	goto b7
b8:
	m.StepsLeft = b - 1
	g3 = Fn169(m, a0, as)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cb
	}
	cp = g3
	goto b9
ca:
	cr = cp
	goto q
at:
	hi = *(*int32)(unsafe.Add(a, _consts[29]))
	at = hi
	goto au
av:
	if at != 0 {
		cK = at
		goto az
	}
	au = t + 12
	goto aw
ax:
	F = 0
	hl = m.G1
	if hl == 2 {
		goto cc
	}
	a2 = au
	ct = F
	cu = F
	cv = F
	cw = F
	cx = F
cd:
	hw = m.G1
	if hw == 2 {
		goto ce
	}
	cy = F
cf:
	hD = m.G1
	if hD == 0 {
		goto cg
	}
	W = ct
	cB = cu
	X = cw
	Y = cx
ch:
	hG = m.G1
	if hG == 0 {
		goto ci
	}
	a4 = W
	a5 = cB
	a6 = Y
cj:
	hL = m.G1
	if hL == 0 {
		goto ck
	}
	a7 = a5
	a8 = cv
cl:
	hO = m.G1
	cH = 0
	if base.B2i32(hO == cH)|base.B2i32(cy == cH) != 0 {
		goto cm
	}
cn:
	hR = m.G1
	if hR == 0 {
		goto co
	}
r:
	hV = m.G1
	if hV == 0 {
		goto cp
	}
d:
	hW = m.G1
	if hW == 0 {
		goto cq
	}
s:
	h7 = m.G1
	if h7 == 1 {
		g = au
		h = f
		i = p
		j = q
		k = r
		l = 7
		goto a
	}
	goto ay
cc:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(G)))
	hr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+20))
	a2 = hq
	ct = hr
	cu = hs
	cv = hv
	cw = ht
	cx = hu
	goto cd
cr:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a8
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 24
	goto s
ce:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	cy = hC
	goto cf
cg:
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = cz + 32
	hE = *(*int32)(unsafe.Add(a, uint32(cA)))
	hF = *(*int32)(unsafe.Add(a, _consts[29]))
	W = hF
	cB = cA
	X = cz
	Y = hE
	goto ch
ci:
	if W == 0 {
		goto cs
	}
	if W != Y {
		a3 = W
		goto f
	}
	goto d
f:
	cE = X + 45
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	a4 = a3
	a5 = base.B2i32(hK != 1)
	a6 = cE
	goto cj
ct:
	cD = cC + 12
	hI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if Y == hI {
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	a3 = hJ
	goto f
cs:
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, uint32(hH+28)))
	if cC != 0 {
		goto ct
	}
	if Y != 0 {
		a3 = 0
		goto f
	}
	goto d
ck:
	if a5 != 0 {
		goto r
	}
	hM = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = hM + 28
	hN = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(hN+24)))
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[44]))) = 0
	a7 = cG + 88
	a8 = cF
	goto cl
cm:
	m.StepsLeft = b - 1
	hP = Fn5860(m, a7)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cr
	}
	goto cn
co:
	hS = *(*int32)(unsafe.Add(a, uint32(a8)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+24)))
	m.StepsLeft = b - 1
	Fn4418(m, hT+80)
	a = m.M
	b = m.StepsLeft
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hU != 0 {
		goto cu
	}
	goto r
cp:
	*(*int32)(unsafe.Add(a, uint32(X+32))) = a4
	goto d
cq:
	cI = X + 36
	hX = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = hX + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	*(*int32)(unsafe.Add(a, uint32(a2))) = cJ
	goto s
aA:
	h9 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	av = h9
	goto aB
aC:
	cL = 0
	ib = m.G1
	if ib == 2 {
		goto cv
	}
	aw = av
	cN = cL
cw:
	ij = m.G1
	if ij == 2 {
		goto cx
	}
	cO = cL
cy:
	iq = m.G1
	if iq == 0 {
		goto cz
	}
	a9 = cN
cA:
	is = m.G1
	cP = 0
	if base.B2i32(is == cP)|base.B2i32(cO == cP) != 0 {
		goto cB
	}
	cQ = aw
cC:
	iv = m.G1
	if iv == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iF = m.G1
	if iF == 1 {
		g = av
		h = f
		i = p
		j = q
		k = r
		l = 8
		goto a
	}
	Z = cS
	goto aD
cv:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(cM)))
	ii = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aw = ih
	cN = ii
	goto cw
cE:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aw
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = a9
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	cS = 0
	goto t
cx:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cO = ip
	goto cy
cz:
	ir = *(*int32)(unsafe.Add(a, _consts[9]))
	a9 = ir
	goto cA
cB:
	m.StepsLeft = b - 1
	it = Fn169(m, a9, aw)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cE
	}
	cQ = it
	goto cC
cD:
	cS = cQ
	goto t
aE:
	m.StepsLeft = b - 1
	Fn4375(m, f, 2797, Z)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		g = Z
		h = f
		i = p
		j = q
		k = r
		l = 9
		goto a
	}
	goto aF
aG:
	iJ = *(*int32)(unsafe.Add(a, _consts[29]))
	if iJ != 0 {
		I = Z
		aa = f
		ab = p
		ac = q
		ad = r
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	ba = cT + 36
	iK = *(*int32)(unsafe.Add(a, uint32(ba)))
	cU = iK - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU
	*(*int32)(unsafe.Add(a, uint32(t+12))) = cU
	iL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if iL == 0 {
		goto cF
	}
cG:
	goto aH
cF:
	*(*int32)(unsafe.Add(a, uint32(cT+32))) = 0
	goto cG
aI:
	m.G0 = t + 16
	m.StepsLeft = b
	return I
aK:
	cZ = 1
	m.StepsLeft = b - 1
	Fn4903(m, bb, 0, cZ)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == cZ {
		g = bb
		h = cV
		i = cW
		j = cX
		k = cY
		l = 10
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cF, cG, cH, cI, cJ, j, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, d, w, J, X, A, bl, K, aB, L, N, cU, cV, cW, cX, cY int32
	var cZ, c0, g, c1, c2, bm, e, c3, bn, c4, c5, Y, c6, bo, bp, f int32
	var h, v, i, bq, Z, aC, c7, c8, O, c9, da, br, db, c, dc, bs int32
	var B, aa, dd, de, ab, df, ac, dg, C, dh, di, dj, dk, dl, D, dm int32
	var dn, do, dp, dq, dr, aD, bt, bu, bv, bw, bx, ds, dt, du, dv, dw int32
	var dx, dy, by, dz, bz, bA, dA, dB, P, bB, Q, R, dC, dD, bC, bD int32
	var dE, dF, aE, bE, dG, aF, aG, aH, dH, dI, bF, dJ, bG, aI, aJ, dK int32
	var bH, dL, dM, dN, dO, dP, dQ, dR, dS, bI, dT, bJ, dU, dV, dW, dX int32
	var dY, dZ, E, d0, d1, d2, d3, ad, d4, aK, bK, ae, aL, bL, bM, aM int32
	var bN, bO, aN, bP, bQ, aO, bR, bS, d5, af, d6, bT, aP, d7, bU, d8 int32
	var S, d9, bV, ea, ag, T, eb, ah, ec, ed, ee, ai, ef, eg, eh, aQ int32
	var ei, bW, bX, bY, F, G, ej, bZ, ek, el, em, en, eo, b0, ep, eq int32
	var aR, b1, er, es, et, eu, ev, ew, ex, b2, ey, ez, aS, eA, eB, eC int32
	var aT, aj, eD, eE, ak, eF, b3, b4, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, b5, eR, eS, eT, eU, eV, b6, aU, H, I, eW, eX, eY int32
	var al, eZ, e0, e1, e2, e3, e4, b7, e5, e6, aV, aW, e7, e8, e9, fa int32
	var fb, fc, fd, fe, b8, ff, fg, fh, fi, fj, fk, fl, fm, b9, fn, fo int32
	var fp, fq, fr, am, an, ao, ap, aq, ar, as, fs, ft, fu, ca, fv, cb int32
	var at, fw, cc, fx, fy, fz, fA, fB, cd, fC, fD, au, av, fE, fF, fG int32
	var fH, fI, fJ, fK, aw, fL, ce, fM, fN, y, fO, fP, cf, fQ, aX, fR int32
	var cg, fS, fT, fU, ch, ci, fV, aY, aZ, a0, fW, fX, fY, fZ, f0, f1 int32
	var cj, f2, f3, f4, ck, f5, ax, f6, f7, ay, f8, f9, ga, gb, gc, U int32
	var gd, ge, gf, gg, gh, az, V, cl, cm, cn, gi, gj, gk, gl, gm, gn int32
	var gp, a1, gq, gr, co, gs, gt, x, a2, gu, gv, gw, aA, a3, gx, cp int32
	var cq, gy, gz, a4, gA, gB, gC, a5, a6, a7, gD, a8, gE, gF, gG, cr int32
	var cs, ct, cu, gH, gI, gJ, gK, gL, gM, W, gN, gO, gP, gQ, a9, ba int32
	var bb, bc, bd, be, bf, bg, gR, bh, cv, cw, cx, cy, cz, cA, cB, gS int32
	var gT, bi, gU, gV, gW, gX, gY, gZ, cC, g0, g1, bj, bk, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, cD, ha, hb, hc, hd, he, hf, hg, hh, cE, hi int32
	var hj, hk, hl, hm, k, l, n, o, p, q, r, s, t, hn, ho, hp int32
	var hq, hr, hs, u, ht, hu, hv int32
	var hw, hx int64
	_, _, _, _ = dL, eG, eJ, gE
	z = 0
	cF = m.G1
	if cF == 2 {
		goto q
	}
	d = l0
	w = l1
	J = l2
	X = l3
	A = l4
	bl = z
	K = z
	aB = z
	L = z
	N = z
r:
	cU = m.G1
	if cU == 2 {
		goto s
	}
	g = z
t:
	c1 = m.G1
	if c1 == 0 {
		goto u
	}
	e = bl
v:
	c3 = m.G1
	bn = 0
	if base.B2i32(c3 == bn)|base.B2i32(g == bn) != 0 {
		goto w
	}
x:
	c5 = m.G1
	if c5 != 0 {
		goto y
	}
	Y = base.B2i32(w == 0)
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	bp = Y
	f = L
	h = N
B:
	v = w
	i = J
	bq = A
	Z = K
	aC = bp
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto D
	}
	O = bq
E:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	c = aC
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	B = O
	aa = Z
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	ab = aa
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	ac = ab
M:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
O:
	ad = ac
P:
	d4 = m.G1
	if d4 == 0 {
		goto Q
	}
	ag = B
	T = ad
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	ah = ag
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	ai = ah
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	bX = ai
	bY = T
X:
	F = bX
	G = bY
f:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	H = F
	I = G
c:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	al = v
ac:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	fr = m.G1
	if fr == 0 {
		goto af
	}
	am = al
	an = i
	ao = H
	ap = I
	aq = c
	ar = f
	as = h
ag:
	fs = m.G1
	if fs == 0 {
		goto ah
	}
	at = d
ai:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	ax = at
ak:
	f6 = m.G1
	if f6 == 0 {
		goto al
	}
am:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
ao:
	a9 = ax
	ba = am
	bb = an
	bc = ao
	bd = ap
	be = aq
	bf = ar
	bg = as
g:
	gR = m.G1
	if gR == 0 {
		goto ap
	}
	bh = a9
	cv = ba
	cw = bb
	cx = bc
	cy = bd
	cz = be
	cA = bf
	cB = bg
aq:
	gS = m.G1
	if gS == 0 {
		goto ar
	}
	bi = cv
as:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	hm = m.G1
	if hm == 0 {
		goto av
	}
	m.StepsLeft = b
	return
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 40
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cK
	w = cT
	J = cL
	X = cM
	A = cN
	bl = cO
	K = cP
	aB = cQ
	L = cR
	N = cS
	goto r
a:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = t
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 40
	m.StepsLeft = b
	return
s:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g = c0
	goto t
u:
	c2 = m.G0
	bm = c2 - 16
	m.G0 = bm
	e = bm
	goto v
w:
	m.StepsLeft = b - 1
	Fn1147(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = d
		l = w
		n = J
		o = A
		p = K
		q = aB
		r = L
		s = N
		t = 0
		goto a
	}
	goto x
y:
	Y = aB
	goto z
A:
	if Y != 0 {
		am = w
		an = J
		ao = A
		ap = K
		aq = Y
		ar = L
		as = N
		goto ag
	}
	bo = base.B2i32(w <= 0)
	if w <= 0 {
		a9 = d
		ba = w
		bb = J
		bc = A
		bd = K
		be = bo
		bf = L
		bg = N
		goto g
	}
	bp = bo
	f = A ^ -1
	h = d + 20
	goto B
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c8
	O = e + 4
	goto E
F:
	m.StepsLeft = b - 1
	da = Fn4359(m, O)
	a = m.M
	b = m.StepsLeft
	br = 1
	db = m.G1
	if db == br {
		k = d
		l = v
		n = i
		o = O
		p = Z
		q = aC
		r = f
		s = h
		t = br
		goto a
	}
	c = da
	goto G
H:
	if c == 0 {
		bh = d
		cv = v
		cw = i
		cx = O
		cy = Z
		cz = c
		cA = f
		cB = h
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	B = bs
	aa = base.B2i32(bs == 0)
	goto I
J:
	if aa != 0 {
		H = B
		I = aa
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = de
	goto K
L:
	if ab != 0 {
		ad = ab
		goto P
	}
	ac = e + 8
	goto M
N:
	C = 0
	dh = m.G1
	if dh == 2 {
		goto aw
	}
	aD = ac
	bt = C
	bu = C
	bv = C
	bw = C
	bx = C
ax:
	ds = m.G1
	if ds == 2 {
		goto ay
	}
	by = C
az:
	dz = m.G1
	if dz == 0 {
		goto aA
	}
	P = bt
	bB = bu
	Q = bw
	R = bx
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	aF = P
	aG = bB
	aH = R
aD:
	dH = m.G1
	if dH == 0 {
		goto aE
	}
	aI = aG
	aJ = bv
aF:
	dK = m.G1
	bH = 0
	if base.B2i32(dK == bH)|base.B2i32(by == bH) != 0 {
		goto aG
	}
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
h:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
b:
	dS = m.G1
	if dS == 0 {
		goto aK
	}
i:
	d3 = m.G1
	if d3 == 1 {
		k = d
		l = v
		n = i
		o = B
		p = ac
		q = c
		r = f
		s = h
		t = 2
		goto a
	}
	goto O
aw:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	do = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aD = dm
	bt = dn
	bu = do
	bv = dr
	bw = dp
	bx = dq
	goto ax
aL:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	goto i
ay:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	by = dy
	goto az
aA:
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	bA = bz + 32
	dA = *(*int32)(unsafe.Add(a, uint32(bA)))
	dB = *(*int32)(unsafe.Add(a, _consts[29]))
	P = dB
	bB = bA
	Q = bz
	R = dA
	goto aB
aC:
	if P == 0 {
		goto aM
	}
	if P != R {
		aE = P
		goto d
	}
	goto b
d:
	bE = Q + 45
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aF = aE
	aG = base.B2i32(dG != 1)
	aH = bE
	goto aD
aN:
	bD = bC + 12
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if R == dE {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = dF
	goto d
aM:
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	if bC != 0 {
		goto aN
	}
	if R != 0 {
		aE = 0
		goto d
	}
	goto b
aE:
	if aG != 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = dI + 28
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(dJ+24)))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44]))) = 0
	aI = bG + 88
	aJ = bF
	goto aF
aG:
	m.StepsLeft = b - 1
	dL = Fn5860(m, aI)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aL
	}
	goto aH
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+24)))
	m.StepsLeft = b - 1
	Fn4418(m, dP+80)
	a = m.M
	b = m.StepsLeft
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dQ != 0 {
		goto aO
	}
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q+32))) = aF
	goto b
aK:
	bI = Q + 36
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dT + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ
	goto i
Q:
	aK = 0
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if bK <= aK {
		af = aK
		goto j
	}
	if 170 < uint32(c) {
		goto aP
	}
	ae = c
aQ:
	aL = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bL = 1
	bM = bK - bL
	aM = ae & bM
	bN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)))
	if ae != int32(uint32(bN)>>(uint(bL)%32)) {
		goto aR
	}
	bS = aM
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(aL+bS<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d5
	af = 1
j:
	d6 = *(*int32)(unsafe.Add(a, _consts[29]))
	if d6 == 0 {
		goto aT
	}
aU:
	if af == 0 {
		H = af
		I = ad
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		H = S
		I = ad
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = f&d9 | X
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	ea = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ag = base.B2i32(ea != 10)
	T = bV
	goto R
aP:
	ae = int32(uint32(c) >> 4)
	goto aQ
aR:
	bO = aM
	aN = 1
	bP = bN
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP&1 == 0 {
		af = aK
		goto j
	}
	bQ = 1
	aO = (bO + aN) & bM
	bR = *(*int32)(unsafe.Add(a, uint32(aL+aO<<3)))
	if ae != int32(uint32(bR)>>(uint(bQ)%32)) {
		bO = aO
		aN = aN + bQ
		bP = bR
		goto aV
	}
	bS = aO
	goto aS
aT:
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	aP = bT + 36
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bU = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bU
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d8 == 0 {
		goto aW
	}
aX:
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(bT+32))) = 0
	goto aX
S:
	if ag != 0 {
		F = ag
		G = T
		goto f
	}
	ah = e + 12
	goto T
U:
	m.StepsLeft = b - 1
	ed = Fn4867(m, d, c, ah)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = v
		n = i
		o = ah
		p = T
		q = c
		r = f
		s = h
		t = 3
		goto a
	}
	ai = ed
	goto V
W:
	eg = base.B2i32(ai == 0)
	if ai == 0 {
		F = eg
		G = T
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = eh + 24
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bW = f&ei | X
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW
	bX = aQ
	bY = bW
	goto X
Y:
	bZ = 0
	ek = m.G1
	if ek == 2 {
		goto aY
	}
	aR = c
	b1 = bZ
aZ:
	er = m.G1
	if er == 2 {
		goto a0
	}
	b2 = bZ
a1:
	ey = m.G1
	if ey == 0 {
		goto a2
	}
	aT = aR
	aj = b1
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
	ak = aT
a5:
	eF = m.G1
	b3 = 0
	if base.B2i32(eF == b3)|base.B2i32(b2 == b3) != 0 {
		goto a6
	}
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
k:
	eK = m.G1
	if eK == 0 {
		goto a9
	}
l:
	eU = m.G1
	if eU == 1 {
		k = d
		l = v
		n = i
		o = F
		p = G
		q = c
		r = f
		s = h
		t = 4
		goto a
	}
	goto Z
aY:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	eq = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aR = ep
	b1 = eq
	goto aZ
ba:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = b4
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ak
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aj
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	goto l
a0:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	b2 = ex
	goto a1
a2:
	ez = m.G0
	aS = ez - 16
	m.G0 = aS
	eA = *(*int32)(unsafe.Add(a, _consts[8]))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+588)))
	m.StepsLeft = b - 1
	eC = Fn4372(m, eB, aR, aS+12)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(eC == 0)
	aj = aS
	goto a3
a4:
	if aT != 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = eE
	goto a5
a6:
	b4 = 0
	m.StepsLeft = b - 1
	eG = Fn3959(m, ak, 2833, b4)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto ba
	}
	goto a7
a8:
	eJ = 17868120
	hw = *(*int64)(unsafe.Add(a, _consts[92]))
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(ak+12))))
	*(*int64)(unsafe.Add(a, _consts[92])) = hw + hx
	goto k
a9:
	m.G0 = aj + 16
	goto l
aa:
	b6 = i + 4
	aU = v - 1
	if aU != 0 {
		v = aU
		i = b6
		bq = F
		Z = G
		aC = c
		goto C
	}
	a9 = d
	ba = aU
	bb = b6
	bc = F
	bd = G
	be = c
	bf = f
	bg = h
	goto g
ab:
	m.StepsLeft = b - 1
	eX = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = d
		l = v
		n = i
		o = H
		p = I
		q = c
		r = f
		s = h
		t = 5
		goto a
	}
	al = eX
	goto ac
ad:
	e0 = m.G1
	if e0 == 2 {
		goto bb
	}
	aV = d
	aW = al
bc:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto bd
	}
	b8 = 0
be:
	if base.B2i32(e7 == 0)|base.B2i32(b8 == 0) != 0 {
		goto bf
	}
bg:
	fg = m.G1
	if fg == 0 {
		goto bh
	}
bi:
	fq = m.G1
	if fq == 1 {
		k = d
		l = al
		n = i
		o = H
		p = I
		q = c
		r = f
		s = h
		t = 6
		goto a
	}
	goto ae
bb:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b7)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aV = e5
	aW = e6
	goto bc
bj:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aV
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aW
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 8
	goto bi
bd:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	b8 = fe
	goto be
bf:
	m.StepsLeft = b - 1
	Fn2913(m, 16859169, aV, aW)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+8)))
	m.StepsLeft = b - 1
	ca = Fn4907(m, fu)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto bk
	}
	cb = 0
bl:
	at = cb
	goto ai
bk:
	fv = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	cb = fv
	goto bl
aj:
	cc = 0
	fx = m.G1
	if fx == 2 {
		goto bm
	}
	au = at
	av = cc
bn:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	aw = cc
bp:
	fL = m.G1
	ce = 0
	if base.B2i32(fL == ce)|base.B2i32(aw == ce) != 0 {
		goto bq
	}
	y = au
br:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(aw == 1) != 0 {
		goto bs
	}
	aX = av
bt:
	fR = m.G1
	if aX != 0 {
		goto bu
	}
	cg = 1
bv:
	if cg != 0 {
		goto bw
	}
	ci = y
bx:
	fV = m.G1
	if fV == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		k = at
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = ar
		s = as
		t = 7
		goto a
	}
	ax = ck
	goto ak
bm:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cd)))
	fD = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	au = fC
	av = fD
	goto bn
e:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = a0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aY
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aZ
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	ck = 0
	goto m
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	aw = fK
	goto bp
bq:
	m.StepsLeft = b - 1
	fM = Fn4332(m, au)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		aY = au
		aZ = av
		a0 = 0
		goto e
	}
	y = fM
	goto br
bs:
	m.StepsLeft = b - 1
	fP = Fn4117(m, y)
	a = m.M
	b = m.StepsLeft
	cf = 1
	fQ = m.G1
	if fQ == cf {
		aY = y
		aZ = av
		a0 = cf
		goto e
	}
	aX = fP
	goto bt
bu:
	cg = fR
	goto bv
bw:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aw == 2) != 0 {
		goto bz
	}
	ch = y
bA:
	ci = ch
	goto bx
bz:
	m.StepsLeft = b - 1
	fT = Fn4104(m, y)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aY = y
		aZ = aX
		a0 = 2
		goto e
	}
	ch = fT
	goto bA
by:
	ck = ci
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	goto am
an:
	ay = 0
	f8 = m.G1
	if f8 == 2 {
		goto bB
	}
	az = 16857958
	V = e
	cl = ay
	cm = ay
	cn = ay
bC:
	gi = m.G1
	if gi == 2 {
		goto bD
	}
	a1 = ay
bE:
	gq = m.G1
	if gq == 0 {
		goto bF
	}
	x = cl
	a2 = cm
bG:
	gu = m.G1
	if gu == 0 {
		goto bH
	}
	aA = a2
	a3 = cn
bI:
	gx = m.G1
	cp = 0
	if base.B2i32(gx == cp)|base.B2i32(a1 == cp) != 0 {
		goto bJ
	}
	a4 = V
bK:
	gA = m.G1
	if gA == 0 {
		goto bL
	}
	a5 = az
	a6 = a4
	a7 = aA
bM:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(a1 == 1) != 0 {
		goto bN
	}
n:
	gG = m.G1
	if gG == 0 {
		goto bO
	}
o:
	gQ = m.G1
	if gQ == 1 {
		k = ax
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = ar
		s = as
		t = 8
		goto a
	}
	goto ao
bB:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 20
	gc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(U)))
	ge = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	az = gd
	V = gh
	cl = ge
	cm = gf
	cn = gg
	goto bC
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = cu
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a3
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	goto o
bD:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	a1 = gp
	goto bE
bF:
	gr = m.G0
	co = gr - 16
	m.G0 = co
	m.StepsLeft = b - 1
	gs = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	x = co
	a2 = base.B2i32(gt&-3 == 0)
	goto bG
bH:
	if a2 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	m.StepsLeft = b - 1
	gv = Fn5106(m, x+8)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aA = gv
	a3 = gw
	goto bI
bJ:
	cq = 0
	m.StepsLeft = b - 1
	gy = Fn1023(m, cq, aA, a3, az, V)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		cr = az
		cs = V
		ct = aA
		cu = cq
		goto p
	}
	a4 = gy
	goto bK
bL:
	gB = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a4
	gC = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = gB
	a6 = gC
	a7 = x + 12
	goto bM
bN:
	a8 = 1
	m.StepsLeft = b - 1
	gE = Fn5004(m, a5, a6, a8, a7)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == a8 {
		cr = a5
		cs = a6
		ct = a7
		cu = a8
		goto p
	}
	goto n
bO:
	m.G0 = x + 16
	goto o
ap:
	m.G0 = e + 16
	m.StepsLeft = b
	return
ar:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = gT
	goto as
at:
	gV = m.G1
	if gV == 2 {
		goto bP
	}
	bj = bh
	bk = bi
bQ:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto bR
	}
	cD = 0
bS:
	if base.B2i32(g2 == 0)|base.B2i32(cD == 0) != 0 {
		goto bT
	}
bU:
	hb = m.G1
	if hb == 0 {
		goto bV
	}
bW:
	hl = m.G1
	if hl == 1 {
		k = bh
		l = bi
		n = cw
		o = cx
		p = cy
		q = cz
		r = cA
		s = cB
		t = 9
		goto a
	}
	goto au
bP:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	bj = g0
	bk = g1
	goto bQ
bX:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bj
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = bk
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 8
	goto bW
bR:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cD = g9
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2913(m, 16859169, bj, bk)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto bX
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, aR, aS, aT, aU, aV, b, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, h, i, o, H, I, aa, c, n, ak, al int32
	var J, am, an, K, ao, bb, bc, bd, be, bf, bg, bh, p, bi, ap, aq int32
	var ar, bj, as, bk, ab, L, ac, N, O, bl, at, ad, j, bm, bn, au int32
	var bo, bp, s, P, bq, av, aw, br, bs, ae, bt, t, Q, bu, bv, ax int32
	var bw, ay, u, k, v, bx, az, af, aA, aB, aC, f, l, R, q, r int32
	var by, ag, bz, bA, ah, S, aD, ai, bB, bC, T, w, U, V, bD, bE int32
	var bF, W, bG, bH, bI, bJ, X, Y, bK, bL, Z, bM, bN, bO, aE, bP int32
	var aF, aG, aH, aI, aJ, aK, bQ, aL, bR, bS, bT, bU, bV, bW, bX, aM int32
	var bY, bZ, b0, b1, b2, b3, b4, aN, b5, b6, aj, b7, aO, aP, b8, b9 int32
	var ca, cb, cc, cd, ce, aQ, cf, cg, ch, ci, cj, ck, cl, x, y, z int32
	var A, B, C, D, E, F, G, cm, cn, co, cp, cq, cr, d, cs, ct int32
	var cu int32
	_ = bN
	g = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	h = l0
	i = l1
	o = l2
	H = l3
	I = l4
	aa = l5
	c = l6
	n = l7
	ak = g
	al = g
	J = g
	am = g
	an = g
	K = g
	ao = g
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	p = g
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	ab = ak
	L = al
	ac = am
	N = an
	O = ao
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	ad = ab
	j = L
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	s = c
	P = ad
m:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(p == av) != 0 {
		goto n
	}
	ae = P
o:
	bt = m.G1
	if bt == 0 {
		u = s
		k = ae
		v = j
		goto b
	}
	t = s
	Q = ae
c:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	ay = Q
q:
	u = t
	k = ay
	v = j
b:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	f = u
	l = v
	R = J
	q = N
	r = K
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	T = i
	w = o
	U = n
	V = R
u:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	W = f
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	X = T
	Y = l
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	Z = X
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	aE = Z
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	aF = aE
	aG = w
	aH = W
	aI = U
	aJ = Y
	aK = V
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
H:
	cl = m.G1
	if cl == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 60
	aV = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = aW
	i = ba
	o = aX
	H = aY
	I = aZ
	aa = a0
	c = a1
	n = a2
	ak = a4
	al = a3
	J = a5
	am = a6
	an = a7
	K = a8
	ao = a9
	goto e
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = G
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 60
	m.StepsLeft = e
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	p = bh
	goto g
h:
	ap = 2
	aq = 0
	ar = base.B2i32(H == aq)
	if ar == aq {
		goto J
	}
	as = ap
K:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ab = ap
	L = base.B2i32(c == 0)
	ac = as
	N = ar
	O = bk
	goto i
J:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	as = bj
	goto K
j:
	if L != 0 {
		u = c
		k = ab
		v = L
		goto b
	}
	at = c & 3
	ad = at - 1
	j = at
	goto k
l:
	switch ad {
	case 0, 2:
		goto L
	default:
	}
	bn = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		t = c
		Q = bn
		goto c
	}
	if j != 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(au&31 == 20)
	if au&31 == 20 {
		t = c
		Q = bo
		goto c
	}
	u = c
	k = c
	v = j
	goto b
L:
	bp = *(*int32)(unsafe.Add(a, _consts[70]))
	s = c & -4
	P = bp
	goto m
M:
	u = c
	k = c
	v = j
	goto b
n:
	aw = 0
	m.StepsLeft = e - 1
	br = Fn4906(m, h, s, P, aw)
	a = m.M
	e = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = i
		y = o
		z = s
		A = n
		B = P
		C = j
		D = J
		E = N
		F = K
		G = aw
		goto a
	}
	ae = br
	goto o
p:
	m.StepsLeft = e - 1
	bv = Fn2944(m, t)
	a = m.M
	e = m.StepsLeft
	ax = 1
	bw = m.G1
	if bw == ax {
		x = i
		y = o
		z = t
		A = n
		B = Q
		C = j
		D = J
		E = N
		F = K
		G = ax
		goto a
	}
	ay = bv
	goto q
r:
	az = h + 8
	af = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 28
	aB = af - aA
	aC = *(*int32)(unsafe.Add(a, uint32(af+4)))
	f = af
	l = aC
	R = base.B2i32(uint32(aB) <= uint32(aC+aA))
	q = az
	r = aB
	goto s
t:
	if R != 0 {
		aF = i
		aG = o
		aH = f
		aI = n
		aJ = l
		aK = R
		goto F
	}
	ag = 8
	bz = *(*int32)(unsafe.Add(a, uint32(i+ag)))
	bA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(f-ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	ah = l + ag
	if n != 0 {
		goto N
	}
	S = 1717960833
O:
	if aa != 0 {
		goto P
	}
	aD = S
Q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD
	*(*int32)(unsafe.Add(a, uint32(l+4))) = bA | 1
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(f-ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(f-20))) = bz
	*(*int32)(unsafe.Add(a, uint32(f-24))) = l + ai
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(f-16))) = o
	bB = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(O+ai)))
	T = bC
	w = bB
	U = S
	V = ah
	goto u
N:
	S = 1717960897
	goto O
P:
	aD = S | 1024
	goto Q
v:
	m.StepsLeft = e - 1
	bE = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ac, T, H, I, k)
	a = m.M
	e = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		x = T
		y = w
		z = f
		A = U
		B = k
		C = l
		D = V
		E = q
		F = r
		G = 2
		goto a
	}
	W = bE
	goto w
x:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+20)))
	X = base.B2i32(bI&(bJ^-1) == 0)
	Y = bH
	goto y
z:
	if X != 0 {
		aE = X
		goto D
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Z = bL
	goto A
B:
	m.StepsLeft = e - 1
	bN = Fn4380(m, Z, 0)
	a = m.M
	e = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		x = Z
		y = w
		z = W
		A = U
		B = k
		C = Y
		D = V
		E = q
		F = r
		G = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Y + 28
	m.StepsLeft = e
	return W
G:
	aL = 0
	bR = m.G1
	if bR == 2 {
		goto R
	}
	aM = aL
S:
	bY = m.G1
	if bY == 2 {
		goto T
	}
	aN = aL
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	aj = aM
W:
	b7 = m.G1
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(aN == aO) != 0 {
		goto X
	}
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
aa:
	ck = m.G1
	if ck == 1 {
		x = aF
		y = aG
		z = aH
		A = aI
		B = k
		C = aJ
		D = aK
		E = q
		F = r
		G = 4
		goto a
	}
	goto H
R:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aM = bX
	goto S
ab:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aQ
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aj
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aQ
	goto aa
T:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aN = b4
	goto U
V:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = b6
	goto W
X:
	aP = 1
	m.StepsLeft = e - 1
	Fn4899(m, aj, aP)
	a = m.M
	e = m.StepsLeft
	b8 = m.G1
	if b8 == aP {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, c, d, F, G, h, H, Y, at, au, av, Z, bt, bu, bv int32
	var bw, bx, by, bz, k, bA, aa, aw, ax, z, bB, bC, A, I, f, bD int32
	var ay, az, bE, bF, j, bG, J, bH, aA, B, K, aB, ab, L, bI, bJ int32
	var aC, bK, i, bL, N, bM, ac, bN, O, ad, bO, ae, aD, bP, bQ, bR int32
	var bS, bT, P, bU, bV, bW, bX, x, Q, aE, aF, bY, bZ, b0, b1, b2 int32
	var b3, b4, af, b5, b6, R, b7, S, T, b8, aG, b9, ca, l, cb, cc int32
	var cd, ce, ag, ah, cf, cg, aH, ch, aI, ai, ci, aJ, aK, aL, aM, cj int32
	var ck, cl, cm, cn, co, U, cp, cq, cr, aN, cs, C, ct, D, cu, aO int32
	var n, cv, cw, cx, V, cy, aP, y, E, cz, cA, aQ, aR, aS, aj, ak int32
	var al, aT, aU, am, cB, cC, cD, aV, aW, an, aX, aY, cE, W, ao, ap int32
	var aq, cF, cG, cH, aZ, a0, a1, a2, cI, ar, cJ, a3, a4, a5, cK, a6 int32
	var cL, cM, cN, cO, cP, cQ, cR, o, cS, cT, cU, cV, cW, cX, cY, X int32
	var cZ, c0, a7, c1, a8, c2, a9, ba, c3, c4, c5, bb, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, as, dg, dh, di, dj, dk, bc, dl, dm, dn int32
	var do, dp, dq, dr, p, q, r, s, t, u, v, ds, dt, du, dv, dw int32
	var dx, g, dy, dz, dA int32
	w = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	c = l0
	d = l1
	F = l2
	G = l3
	h = l4
	H = l5
	Y = w
	at = w
	au = w
	av = w
	Z = w
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	k = w
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	A = at
	I = au
	f = av
o:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(k == ay) != 0 {
		goto p
	}
	j = Z
q:
	bG = m.G1
	if bG != 0 {
		goto r
	}
	J = base.B2i32(j == 0)
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	ab = J
	L = A
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	i = L
w:
	bL = m.G1
	if bL != 0 {
		goto x
	}
	N = base.B2i32(i == 0)
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	ad = N
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	C = ad
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	aO = C
E:
	n = aO
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	V = c
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	y = V
	E = n
f:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	am = h
J:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	aV = am
L:
	aW = y
	an = aV
	aX = E
	aY = i
M:
	cE = m.G1
	if cE == 0 {
		goto N
	}
	W = aW
	ao = an
	ap = aX
	aq = aY
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
Q:
	cH = m.G1
	if cH == 0 {
		goto R
	}
	aZ = W
	a0 = ao
	a1 = ap
	a2 = aq
S:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	a4 = aZ
	a5 = d
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 6) != 0 {
		goto V
	}
W:
	dr = m.G1
	if dr == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 44
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	br = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bi
	d = bs
	F = bj
	G = bk
	h = bl
	H = bm
	Y = bo
	at = bn
	au = bp
	av = bq
	Z = br
	goto k
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 44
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
	k = bz
	goto m
n:
	aa = 0
	aw = base.B2i32(c == aa) | base.B2i32(c&3 != aa)
	if aw == aa {
		goto Y
	}
	switch c {
	case 0:
		z = 17863916
		goto c
	default:
	case 2:
		goto Z
	case 6:
		goto aa
	}
	if c&1 != 0 {
		goto ab
	}
	ax = 17865128
ac:
	z = ax
c:
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aw
	I = bC
	f = bB
	goto o
Y:
	z = c + 4
	goto c
aa:
	z = 17863912
	goto c
Z:
	z = 17863908
	goto c
ab:
	ax = 17863836
	goto ac
p:
	az = 1
	m.StepsLeft = b - 1
	bE = Fn5008(m, f, I, c, d, az)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == az {
		p = c
		q = d
		r = h
		s = Y
		t = A
		u = Z
		v = 0
		goto a
	}
	j = bE
	goto q
r:
	J = Y
	goto s
t:
	if J != 0 {
		aW = c
		an = h
		aX = J
		aY = A
		goto M
	}
	if A == 0 {
		goto ad
	}
	switch c {
	case 0:
		B = 17863916
		goto d
	default:
	case 2:
		goto ae
	case 6:
		goto af
	}
	if c&1 != 0 {
		goto ag
	}
	aA = 17865128
ah:
	B = aA
d:
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = base.B2i32(K == 0)
	if K == 0 {
		W = c
		ao = h
		ap = aB
		aq = K
		goto O
	}
	ab = aB
	L = K
	goto u
ad:
	B = c + 4
	goto d
af:
	B = 17863912
	goto d
ae:
	B = 17863908
	goto d
ag:
	aA = 17863836
	goto ah
v:
	m.StepsLeft = b - 1
	bJ = Fn4915(m, L, d, 0)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bK = m.G1
	if bK == aC {
		p = c
		q = d
		r = h
		s = ab
		t = L
		u = j
		v = aC
		goto a
	}
	i = bJ
	goto w
x:
	N = ab
	goto y
z:
	if N != 0 {
		n = N
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ac == 0 {
		n = ac
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	O = bN&15 - 7
	switch O {
	case 0:
		n = O
		goto b
	default:
		y = c
		E = O
		goto f
	case 4:
	}
	ad = O
	goto A
B:
	ae = 0
	aD = 2
	bP = m.G1
	if bP == aD {
		goto ai
	}
	x = i
	Q = aD
	aE = ae
	aF = ae
aj:
	bY = m.G1
	if bY == 2 {
		goto ak
	}
	af = ae
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	S = aE
	T = aF
an:
	b8 = m.G1
	aG = 0
	if base.B2i32(b8 == aG)|base.B2i32(af == aG) != 0 {
		goto ao
	}
	l = Q
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	ag = x
	ah = T
ar:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	aI = l
at:
	ai = aI
g:
	ci = m.G1
	if ci == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = m.G1
	if cs == 1 {
		p = c
		q = d
		r = h
		s = ad
		t = i
		u = j
		v = 2
		goto a
	}
	C = aN
	goto C
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = bX
	Q = bU
	aE = bV
	aF = bW
	goto aj
i:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aL
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aN = 0
	goto h
ak:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	af = b4
	goto al
am:
	b6 = m.G0
	R = b6 - 16
	m.G0 = R
	b7 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b7
	S = R
	T = R + 12
	goto an
ao:
	m.StepsLeft = b - 1
	b9 = Fn4993(m, Q, x, T)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aJ = x
		aK = Q
		aL = T
		aM = 0
		goto i
	}
	l = b9
	goto ap
aq:
	if l == 0 {
		goto av
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cc != 0 {
		ai = l
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ag = ce
	ah = cd
	goto ar
av:
	ai = 0
	goto g
as:
	m.StepsLeft = b - 1
	cg = Fn4921(m, l, ag, ah)
	a = m.M
	b = m.StepsLeft
	aH = 1
	ch = m.G1
	if ch == aH {
		aJ = ag
		aK = l
		aL = ah
		aM = aH
		goto i
	}
	aI = cg
	goto at
au:
	m.G0 = S + 16
	aN = ai
	goto h
D:
	if C == 0 {
		n = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if D == 0 {
		n = D
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cu&15 != 7 {
		y = c
		E = D
		goto f
	}
	aO = D
	goto E
F:
	m.StepsLeft = b - 1
	cw = Fn5040(m, f, I, c, d, F, G, j, h, H)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		p = c
		q = d
		r = h
		s = n
		t = i
		u = j
		v = 3
		goto a
	}
	V = cw
	goto G
H:
	if V == 10 {
		goto aw
	}
	aP = V
ax:
	m.StepsLeft = b
	return aP
aw:
	aP = h
	goto ax
I:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f+68))))
	aQ = cA & 2
	if aQ == 0 {
		goto ay
	}
	aU = aQ
az:
	am = aU
	goto J
ay:
	aR = f + 80
	m.StepsLeft = b - 1
	Fn4418(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aj = *(*int32)(unsafe.Add(a, uint32(aR)))
	ak = *(*int32)(unsafe.Add(a, uint32(f+76)))
	if uint32(aj) < uint32(ak) {
		goto aA
	}
	al = (aj-ak)>>2 + 1
aB:
	aT = base.B2i32(uint32(int32(uint32(aS)>>2)-2048) < uint32(al))
	if uint32(int32(uint32(aS)>>2)-2048) < uint32(al) {
		aZ = y
		a0 = aT
		a1 = E
		a2 = i
		goto S
	}
	aU = aT
	goto az
aA:
	al = (ak - aj) >> 2
	goto aB
K:
	m.StepsLeft = b - 1
	cC = Fn4945(m, f, y, d, F, G, i, H)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = y
		q = d
		r = am
		s = E
		t = i
		u = j
		v = 4
		goto a
	}
	aV = cC
	goto L
N:
	m.StepsLeft = b
	return an
P:
	m.StepsLeft = b - 1
	Fn5041(m, W, d)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = W
		q = d
		r = ao
		s = ap
		t = aq
		u = j
		v = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ar = f + 68
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	a3 = cJ | 2
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(a3)
	a4 = ar
	a5 = a3
	goto U
V:
	a6 = 0
	cL = m.G1
	if cL == 2 {
		goto aC
	}
	o = f
aD:
	cS = m.G1
	if cS == 2 {
		goto aE
	}
	X = a6
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	a7 = a6
aH:
	c1 = m.G1
	if a7 != 0 {
		goto aI
	}
	a8 = 1
aJ:
	if a8 != 0 {
		goto aK
	}
aL:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(X == 1) != 0 {
		goto aM
	}
aN:
	c7 = m.G1
	if c7 == 0 {
		goto aO
	}
	c8 = m.G1
	if c8 == 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(X == 2) != 0 {
		goto aR
	}
aS:
	df = m.G1
	if df == 0 {
		goto aT
	}
aU:
	dq = m.G1
	if dq == 1 {
		p = a4
		q = a5
		r = a0
		s = a1
		t = a2
		u = j
		v = 6
		goto a
	}
	goto W
aC:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	o = cR
	goto aD
e:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bc
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bc
	goto aU
aE:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	X = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	c0 = Fn1531(m)
	a = m.M
	b = m.StepsLeft
	a7 = c0
	goto aH
aI:
	a8 = c1
	goto aJ
aK:
	c2 = m.G1
	a9 = 0
	if base.B2i32(c2 == a9)|base.B2i32(X == a9) != 0 {
		goto aV
	}
aW:
	c4 = m.G1
	if c4 == 0 {
		goto aX
	}
	goto aL
aV:
	ba = 0
	m.StepsLeft = b - 1
	Fn4899(m, o, ba)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		as = ba
		goto e
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn1035(m, 16884786, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c6 = m.G1
	if c6 == bb {
		as = bb
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	c9 = 2
	*(*uint8)(unsafe.Add(a, uint32(o+68))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(o+28)))
	db = *(*int32)(unsafe.Add(a, uint32(da+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+196)))
	*(*int32)(unsafe.Add(a, uint32(o+60))) = dc
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1154(m, o, 6)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		as = 2
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, bk, bl, bm, o int32
	var H, c, aG, aH, aI, aj, ak, bn, bo, bp, bq, br, bs, bt, j, bu int32
	var bv, aJ, X, Y, y, bw, aK, bx, al, by, am, I, aL, J, an, k int32
	var z, f, A, bz, aM, bA, bB, Z, bC, aN, K, bD, bE, L, aa, bF int32
	var ao, bG, bH, bI, bJ, bK, ap, bL, bM, bN, d, aO, aP, bO, bP, bQ int32
	var bR, bS, bT, bU, ab, bV, bW, aQ, ac, N, bX, ad, bY, aq, bZ, aR int32
	var b0, ar, as, b1, aS, b2, b3, ae, b4, af, b5, b6, aT, b7, aU, ag int32
	var at, b8, au, aV, b9, ca, av, cb, cc, cd, aw, ax, ay, ce, cf, cg int32
	var ch, ci, cj, az, ck, cl, cm, aW, aX, cn, O, co, cp, cq, P, cr int32
	var aY, aZ, l, e, cs, a0, a1, a2, Q, ct, R, ah, g, h, cu, cv int32
	var cw, B, cx, C, cy, cz, cA, D, a3, cB, E, cC, cD, cE, F, cF int32
	var a4, a5, a6, a7, cG, a8, G, S, T, U, V, W, cH, ai, aA, aB int32
	var aC, aD, aE, aF, cI, a9, cJ, cK, p, q, r, s, t, u, v, w int32
	var cL, cM, cN, cO, cP, cQ, n, cR, cS, cT int32
	x = 0
	ba = m.G1
	if ba == 2 {
		goto l
	}
	o = l0
	H = l1
	c = l2
	aG = x
	aH = x
	aI = x
	aj = x
	ak = x
m:
	bn = m.G1
	if bn == 2 {
		goto n
	}
	j = x
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	X = aG
	Y = aH
	y = aI
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	J = o
	an = H
	k = X
	z = Y
	f = aj
	A = ak
s:
	bz = m.G1
	aM = 0
	if base.B2i32(bz == aM)|base.B2i32(j == aM) != 0 {
		goto t
	}
	Z = an
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	L = J
	aa = Z
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	O = aa
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	P = c
A:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	aZ = L
	l = O
	e = P
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	R = aZ
	ah = k
	g = z
	h = A
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	B = ah
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	C = R
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	D = l
K:
	if h != 0 {
		goto L
	}
	a3 = 0
M:
	cB = m.G1
	if cB != 0 {
		goto N
	}
	E = a3
O:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
	F = e
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
S:
	a4 = C
	a5 = D
	a6 = F
	a7 = E
T:
	cG = m.G1
	if cG != 0 {
		goto U
	}
	a8 = 0
V:
	G = a8
	S = a5
	T = a6
	U = a7
	V = g
	W = h
b:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	ai = G
	aA = S
	aB = T
	aC = U
	aD = V
	aE = f
	aF = W
g:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	H = bm
	c = bg
	aG = bh
	aH = bi
	aI = bj
	aj = bk
	ak = bl
	goto m
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = w
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = v
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 32
	m.StepsLeft = b
	return 0
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	j = bt
	goto o
p:
	bv = m.G0
	aJ = bv - 16
	m.G0 = aJ
	X = base.B2i32(o <= 0)
	Y = 1
	y = aJ
	goto q
r:
	if X != 0 {
		ai = o
		aA = H
		aB = c
		aC = X
		aD = Y
		aE = aj
		aF = ak
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bx
	al = base.B2i32(o == 1)
	if al == 0 {
		goto aa
	}
	am = 2
	I = Y
ab:
	aL = base.B2i32(I == 0)
	if I == 0 {
		ai = o
		aA = aL
		aB = c
		aC = am
		aD = I
		aE = aK
		aF = al
		goto g
	}
	J = y + 12
	an = aL
	k = am
	z = I
	f = aK
	A = al
	goto s
aa:
	by = *(*int32)(unsafe.Add(a, uint32(H+4)))
	am = by
	I = base.B2i32(o == 2)
	goto ab
t:
	m.StepsLeft = b - 1
	bA = Fn4359(m, J)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		p = J
		q = an
		r = c
		s = k
		t = z
		u = f
		v = A
		w = 0
		goto a
	}
	Z = bA
	goto u
v:
	if Z != 0 {
		aZ = J
		l = Z
		e = c
		goto C
	}
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	K = c + 4
c:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bE
	aa = bD
	goto w
h:
	switch c {
	case 0:
		K = 17863916
		goto c
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	aN = 17865128
af:
	K = aN
	goto c
ad:
	K = 17863912
	goto c
ac:
	K = 17863908
	goto c
ae:
	aN = 17863836
	goto af
x:
	ao = 0
	bG = m.G1
	if bG == 2 {
		goto ag
	}
	d = aa
	aO = ao
	aP = ao
ah:
	bO = m.G1
	if bO == 2 {
		goto ai
	}
	ab = ao
aj:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	ac = aO
	N = aP
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	ad = ac
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	as = ad
ap:
	b1 = m.G1
	aS = 0
	if base.B2i32(b1 == aS)|base.B2i32(ab == aS) != 0 {
		goto aq
	}
	ae = as
ar:
	b4 = m.G1
	if base.B2i32(b4 == 0)&base.B2i32(ae == 2) != 0 {
		au = d
		aV = ae
		goto as
	}
	af = ae
at:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(ab == 1) != 0 {
		goto au
	}
	aU = d
av:
	ag = aU
	at = af
i:
	b8 = m.G1
	if b8 == 0 {
		goto aw
	}
	au = ag
	aV = at
as:
	b9 = m.G1
	if b9 == 0 {
		goto ax
	}
	av = au
ay:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(ab == 2) != 0 {
		goto az
	}
aA:
	cd = m.G1
	if cd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = 1
	cn = m.G1
	if cn == aX {
		p = L
		q = aa
		r = c
		s = k
		t = z
		u = f
		v = A
		w = aX
		goto a
	}
	O = aW
	goto y
ag:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d = bL
	aO = bN
	aP = bM
	goto ah
e:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ay
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = N
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	aW = 0
	goto j
ai:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto aj
ak:
	bW = m.G0
	aQ = bW - 16
	m.G0 = aQ
	ac = base.B2i32(d&255 == 14)
	N = aQ
	goto al
am:
	if ac != 0 {
		ag = d
		at = ac
		goto i
	}
	ad = base.B2i32(d == 0)
	goto an
ao:
	if ad != 0 {
		ar = ad
		goto f
	}
	aq = d & 3
	if aq != 0 {
		ar = aq
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ&31 == 20 {
		ag = d
		at = aq
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = base.B2i32(aR&31 != 5)
	if aR&31 != 5 {
		ar = b0
		goto f
	}
	af = d
	goto at
f:
	as = ar
	goto ap
aq:
	m.StepsLeft = b - 1
	b2 = Fn2847(m, d, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aw = d
		ax = as
		ay = 0
		goto e
	}
	ae = b2
	goto ar
au:
	m.StepsLeft = b - 1
	b6 = Fn4345(m, af)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b7 = m.G1
	if b7 == aT {
		aw = d
		ax = af
		ay = aT
		goto e
	}
	aU = b6
	goto av
aw:
	m.G0 = N + 16
	aW = ag
	goto j
ax:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	av = ca
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1016(m, av, 16831385, N)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aw = av
		ax = aV
		ay = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	cp = Fn5009(m, f, L, c, O, k)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = L
		q = O
		r = c
		s = k
		t = z
		u = f
		v = A
		w = 2
		goto a
	}
	P = cp
	goto A
B:
	if P != 10 {
		goto aC
	}
	aY = 0
aD:
	G = aY
	S = O
	T = P
	U = k
	V = z
	W = A
	goto b
aC:
	aY = P
	goto aD
D:
	a0 = k & -3
	a1 = 0
	if e == a1 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	Q = e + 4
d:
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 6
	ah = base.B2i32(a0 == a1) | 2
	g = ct
	h = a0
	goto E
k:
	switch e {
	case 0:
		Q = 17863916
		goto d
	default:
	case 2:
		goto aE
	case 6:
		goto aF
	}
	if e&1 != 0 {
		goto aG
	}
	a2 = 17865128
aH:
	Q = a2
	goto d
aF:
	Q = 17863912
	goto d
aE:
	Q = 17863908
	goto d
aG:
	a2 = 17863836
	goto aH
F:
	m.StepsLeft = b - 1
	cv = Fn4929(m, g, l, ah)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = R
		q = l
		r = e
		s = ah
		t = g
		u = f
		v = h
		w = 3
		goto a
	}
	B = cv
	goto G
H:
	switch B {
	case 0:
	default:
		G = R
		S = l
		T = e
		U = B
		V = g
		W = h
		goto b
	case 2:
		a4 = R
		a5 = l
		a6 = e
		a7 = B
		goto T
	}
	C = 6
	goto I
J:
	m.StepsLeft = b - 1
	cz = Fn4347(m, l)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		p = C
		q = l
		r = e
		s = B
		t = g
		u = f
		v = h
		w = 4
		goto a
	}
	D = cz
	goto K
L:
	a3 = 6
	goto M
N:
	E = B
	goto O
P:
	m.StepsLeft = b - 1
	cD = Fn5009(m, f, g, e, D, E)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = C
		q = D
		r = e
		s = E
		t = g
		u = f
		v = h
		w = 5
		goto a
	}
	F = cD
	goto Q
R:
	if 10 < uint32(F) {
		G = C
		S = D
		T = F
		U = E
		V = g
		W = h
		goto b
	}
	if int32(1)<<(uint(F)%32)&1029 == 0 {
		G = C
		S = D
		T = F
		U = E
		V = g
		W = h
		goto b
	}
	goto S
U:
	a8 = a4
	goto V
W:
	m.G0 = y + 16
	m.StepsLeft = b
	return G
X:
	a9 = 1
	m.StepsLeft = b - 1
	Fn4903(m, ai, a9, 2)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a9 {
		p = ai
		q = aA
		r = aB
		s = aC
		t = aD
		u = aE
		v = aF
		w = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, e, n, L, F, d, ad, y, j, ae, aG, aH, N, bA int32
	var bB, bC, bD, bE, bF, bG, k, bH, bI, af, c, ag, bJ, aI, bK, bL int32
	var O, bM, bN, aJ, bO, l, bP, P, bQ, ah, bR, G, Q, bS, bT, bU int32
	var f, bV, z, R, bW, bX, aK, S, h, ai, bY, aL, aM, T, U, bZ int32
	var aN, b0, b1, b2, b3, b4, V, b5, b6, b7, b8, W, aj, ak, al, b9 int32
	var ca, cb, cc, cd, ce, cf, am, cg, aO, aP, ch, ci, H, cj, ck, cl int32
	var aQ, cm, an, cn, aR, aS, co, cp, cq, cr, cs, ct, X, cu, cv, cw int32
	var aT, cx, aU, ao, o, cy, cz, cA, I, cB, J, cC, aV, ap, aq, aW int32
	var cD, aX, Y, Z, ar, as, cE, cF, cG, aY, cH, aZ, at, a0, a1, cI int32
	var A, B, C, D, x, E, cJ, au, av, aw, ax, aa, ay, cK, a2, cL int32
	var cM, cN, cO, cP, a3, cQ, cR, az, a4, cS, cT, cU, cV, cW, cX, cY int32
	var a5, cZ, c0, ab, c1, aA, aB, c2, a6, c3, c4, c5, c6, c7, c8, c9 int32
	var da, a7, db, dc, dd, de, df, a8, a9, aC, ba, bb, bc, dg, bd, dh int32
	var di, dj, dk, dl, be, dm, dn, aD, bf, do, dp, dq, dr, ds, dt, du int32
	var bg, dv, dw, ac, dx, aE, aF, dy, bh, dz, dA, dB, dC, dD, dE, dF int32
	var dG, bi, dH, dI, dJ, dK, dL, p, q, r, s, t, u, v, w, dM int32
	var dN, dO, dP, dQ, dR, i, dS, dT, dU int32
	K = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	e = l0
	n = l1
	L = l2
	F = l3
	d = l4
	ad = l5
	y = l6
	j = l7
	ae = l8
	aG = K
	aH = K
	N = K
g:
	bA = m.G1
	if bA == 2 {
		goto h
	}
	k = K
i:
	bH = m.G1
	if bH == 0 {
		goto j
	}
	c = aG
	ag = aH
k:
	bJ = m.G1
	aI = 0
	if base.B2i32(bJ == aI)|base.B2i32(k == aI) != 0 {
		goto l
	}
	O = ag
m:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	l = N
o:
	bP = m.G1
	if bP != 0 {
		goto p
	}
	P = base.B2i32(l&-3 == 0)
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	G = y
	Q = P
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	f = n
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	S = G
	h = j
	ai = Q
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	T = S
	U = ai
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
	aU = U
A:
	ao = T
	o = aU
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
	I = ao
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	Y = e
	Z = f
	ar = d
	as = I
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 5) != 0 {
		goto G
	}
	aY = h
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
J:
	A = Y
	B = Z
	C = ar
	D = as
	x = aY
	E = o
b:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	au = A
	av = B
	aw = C
	ax = D
	aa = x
	ay = E
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 6) != 0 {
		goto M
	}
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	a8 = au
	a9 = av
	aC = aw
	ba = ax
	bb = aa
	bc = ay
P:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 7) != 0 {
		goto Q
	}
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 48
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	by = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bo
	n = bz
	L = bp
	F = bq
	d = br
	ad = bs
	y = bt
	j = bu
	ae = bv
	aG = bw
	aH = bx
	N = by
	goto g
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = w
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = v
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 48
	m.StepsLeft = b
	return 0
h:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	k = bG
	goto i
j:
	bI = m.G0
	af = bI - 48
	m.G0 = af
	c = af
	ag = af
	goto k
l:
	m.StepsLeft = b - 1
	bK = Fn4347(m, F)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		p = e
		q = n
		r = d
		s = y
		t = j
		u = ag
		v = N
		w = 0
		goto a
	}
	O = bK
	goto m
n:
	m.StepsLeft = b - 1
	bN = Fn5009(m, e, n, L, O, 6)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bO = m.G1
	if bO == aJ {
		p = e
		q = n
		r = d
		s = y
		t = j
		u = O
		v = N
		w = aJ
		goto a
	}
	l = bN
	goto o
p:
	P = O
	goto q
r:
	if P != 0 {
		A = e
		B = n
		C = d
		D = y
		x = j
		E = P
		goto b
	}
	if l != 10 {
		goto T
	}
	ah = 0
U:
	bR = ah | base.B2i32(0 < y)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bR)
	G = c + 12
	Q = ah
	goto s
T:
	ah = 2
	goto U
t:
	m.StepsLeft = b - 1
	bT = Fn4915(m, n, 2897, G)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = e
		q = n
		r = d
		s = G
		t = j
		u = Q
		v = l
		w = 2
		goto a
	}
	f = bT
	goto u
v:
	if f == 0 {
		A = e
		B = f
		C = d
		D = G
		x = j
		E = Q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	R = base.B2i32(z == 0)
	if z == 0 {
		A = e
		B = f
		C = d
		D = z
		x = j
		E = R
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bW&15 == 7 {
		A = e
		B = f
		C = d
		D = z
		x = j
		E = R
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bX&4 != 0 {
		A = e
		B = f
		C = d
		D = z
		x = j
		E = R
		goto b
	}
	aK = d + 1
	S = base.B2i32(255 < uint32(aK))
	h = aK
	ai = R
	goto w
x:
	if S == 0 {
		goto V
	}
	if 1073741824 <= uint32(h) {
		au = e
		av = f
		aw = d
		ax = S
		aa = h
		ay = ai
		goto L
	}
	T = h << 2
	U = c + 8
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aL = (h<<2 + 15) & -16
	aM = c - aL
	m.G0 = aM
	ao = aL
	o = aM
	goto B
z:
	aN = 0
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	W = U
	aj = T
	ak = h
	al = aN
X:
	b9 = m.G1
	if b9 == 2 {
		goto Y
	}
	am = aN
Z:
	cg = m.G1
	aO = 0
	if base.B2i32(cg == aO)|base.B2i32(am == aO) != 0 {
		goto aa
	}
	H = al
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
ad:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(am == 1) != 0 {
		goto ae
	}
	an = W
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cx = m.G1
	if cx == 1 {
		p = e
		q = f
		r = d
		s = T
		t = h
		u = U
		v = l
		w = 3
		goto a
	}
	aU = aT
	goto A
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = b5
	aj = b8
	ak = b6
	al = b7
	goto X
d:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aR
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aT = 0
	goto c
Y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	am = cf
	goto Z
aa:
	aP = 0
	m.StepsLeft = b - 1
	ch = Fn1437(m, aP, 32794, 20)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aR = al
		aS = aP
		goto d
	}
	H = ch
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	goto ad
ae:
	m.StepsLeft = b - 1
	cl = Fn1509(m, aj)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cm = m.G1
	if cm == aQ {
		aR = H
		aS = aQ
		goto d
	}
	an = cl
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(H+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(H+8))) = an
	aT = an
	goto c
C:
	m.StepsLeft = b - 1
	cz = Fn4347(m, F)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		p = e
		q = f
		r = d
		s = ao
		t = h
		u = o
		v = l
		w = 4
		goto a
	}
	I = cz
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	if 1073741824 <= uint32(d) {
		a8 = e
		a9 = f
		aC = d
		ba = I
		bb = h
		bc = o
		goto P
	}
	if d == 0 {
		ap = d
		aq = I
		goto e
	}
	J = d << 2
	cC = base.B2i32(J == 0)
	if J == 0 {
		ap = cC
		aq = J
		goto e
	}
	aV = o + 4
	base.MemoryCopy(m, aV, ad, J)
	ap = aV
	aq = J
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(e+69))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	cD = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	aX = c + 12
	Y = aX
	Z = aX
	ar = ap
	as = aq
	goto F
G:
	m.StepsLeft = b - 1
	cF = Fn1158(m, 2857, Z, 2858, Y, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = Y
		q = Z
		r = ar
		s = as
		t = h
		u = o
		v = l
		w = 5
		goto a
	}
	aY = cF
	goto H
I:
	aZ = c + 8
	at = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	if at != 0 {
		goto ah
	}
ai:
	goto J
ah:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(at+16))) = a0
	a1 = at + 8
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	m.StepsLeft = b - 1
	Fn1451(m, cI)
	a = m.M
	b = m.StepsLeft
	goto ai
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return x
M:
	a2 = 0
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	az = aa
	a4 = a2
ak:
	cS = m.G1
	if cS == 2 {
		goto al
	}
	a5 = a2
am:
	cZ = m.G1
	if cZ == 0 {
		goto an
	}
	aA = az
	aB = a4
ao:
	c2 = m.G1
	a6 = 0
	if base.B2i32(c2 == a6)|base.B2i32(a5 == a6) != 0 {
		goto ap
	}
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
as:
	de = m.G1
	if de == 1 {
		p = au
		q = av
		r = aw
		s = ax
		t = aa
		u = ay
		v = l
		w = 6
		goto a
	}
	goto N
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	az = cQ
	a4 = cR
	goto ak
at:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aA
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aB
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	goto as
al:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a5 = cY
	goto am
an:
	c0 = m.G0
	ab = c0 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 4
	c1 = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = c1
	aB = ab
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1016(m, aA, 16898163, aB)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bd = 0
	dh = m.G1
	if dh == 2 {
		goto au
	}
	aD = 4
	bf = bd
av:
	do = m.G1
	if do == 2 {
		goto aw
	}
	bg = bd
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
	aE = aD
	aF = bf
az:
	dy = m.G1
	bh = 0
	if base.B2i32(dy == bh)|base.B2i32(bg == bh) != 0 {
		goto aA
	}
aB:
	dA = m.G1
	if dA == 0 {
		goto aC
	}
aD:
	dK = m.G1
	if dK == 1 {
		p = a8
		q = a9
		r = aC
		s = ba
		t = bb
		u = bc
		v = l
		w = 7
		goto a
	}
	goto R
au:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(be)))
	dn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	aD = dm
	bf = dn
	goto av
aE:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aE
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aF
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	goto aD
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bg = du
	goto ax
ay:
	dw = m.G0
	ac = dw - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	dx = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = dx
	aF = ac
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16898163, aF)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, j int32
	var f, av, aw, ax, V, ay, az, bh, bi, bj, bk, bl, bm, bn, k, bo int32
	var A, W, bp, aA, bq, B, C, p, D, X, br, q, bs, aB, Y, aC int32
	var aD, aE, bt, r, E, F, G, bu, aF, bv, bw, aG, bx, aH, l, i int32
	var s, H, t, by, bz, I, J, bA, bB, aI, bC, aJ, Z, K, aa, ab int32
	var ac, bD, ad, L, ae, af, ag, bE, ah, ai, aK, bF, aj, N, bG, bH int32
	var ak, bI, aL, O, aM, al, n, P, c, Q, am, bJ, bK, bL, o, bM int32
	var R, bN, bO, bP, bQ, bR, an, bS, bT, bU, ao, ap, aN, bV, bW, bX int32
	var bY, bZ, b0, b1, aO, b2, b3, S, aq, b4, aP, b5, b6, aQ, b7, b8 int32
	var b9, ca, cb, cc, cd, ar, ce, cf, cg, aR, ch, d, ci, aS, aT, T int32
	var aU, aV, cj, ck, cl, aW, cm, aX, cn, aY, co, cp, cq, cr, cs, aZ int32
	var ct, cu, as, a0, cv, cw, cx, cy, cz, cA, cB, a1, cC, cD, U, cE int32
	var at, au, cF, a2, cG, cH, cI, cJ, cK, cL, cM, cN, a3, cO, cP, cQ int32
	var cR, cS, u, v, w, x, y, z, cT, cU, cV, cW, cX, cY, g, cZ int32
	var c0, c1 int32
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	j = l0
	f = l1
	av = h
	aw = h
	ax = h
	V = h
	ay = h
	az = h
h:
	bh = m.G1
	if bh == 2 {
		goto i
	}
	k = h
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	B = av
	C = aw
	p = ax
	D = ay
	X = az
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	r = B
	E = C
	F = p
	G = V
n:
	bu = m.G1
	aF = 0
	if base.B2i32(bu == aF)|base.B2i32(k == aF) != 0 {
		goto o
	}
	aG = j
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	l = aG
	i = r
	s = E
	H = F
	t = G
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	I = i
	J = H
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aJ = I
v:
	Z = l
	K = aJ
	aa = s
	ab = J
	ac = t
b:
	bD = m.G1
	if bD == 0 {
		goto w
	}
x:
	ad = Z
	L = K
	ae = aa
	af = ab
	ag = ac
c:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	n = ad
	P = L
	c = ae
	Q = af
	am = ag
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	o = am
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
	d = P
D:
	ci = m.G1
	if base.B2i32(ci == 0)&base.B2i32(uint32(c) < 1073741824) != 0 {
		goto E
	}
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 4) != 0 {
		goto F
	}
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 32
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = a9
	f = bg
	av = ba
	aw = bb
	ax = bc
	V = bd
	ay = be
	az = bf
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = z
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 32
	m.StepsLeft = b
	return 0
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	k = bn
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(f+16)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W&4 == 0 {
		aA = A - 4
		bq = *(*int32)(unsafe.Add(a, uint32(aA)))
		B = bq
		C = W
		p = W & 2
		D = A
		X = aA
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.StepsLeft = b
	return bp
m:
	if p != 0 {
		l = j
		i = B
		s = C
		H = p
		t = V
		goto r
	}
	q = B & -4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aB = bs & 4
	if aB != 0 {
		ad = j
		L = aB
		ae = C
		af = p
		ag = q
		goto c
	}
	Y = f
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Y + 44
	aD = Y + 28
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	bt = base.B2i32(q != aE)
	if q != aE {
		Y = aD
		goto I
	}
	r = aD
	E = aC
	F = bt
	G = q
	goto n
o:
	m.StepsLeft = b - 1
	bv = Fn5072(m, j, r)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = j
		v = r
		w = E
		x = F
		y = G
		z = 0
		goto a
	}
	aG = bv
	goto p
q:
	aH = *(*int32)(unsafe.Add(a, uint32(r+16)))
	Z = aH
	K = aH | 1
	aa = E
	ab = F
	ac = G
	goto b
s:
	if i == 0 {
		ad = l
		L = i
		ae = s
		af = H
		ag = t
		goto c
	}
	switch i&3 - 1 {
	case 0, 2:
	default:
		Z = l
		K = i
		aa = s
		ab = H
		ac = t
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	I = i & -4
	J = bz
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn4906(m, l, I, J, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bC = m.G1
	if bC == aI {
		u = l
		v = I
		w = s
		x = J
		y = t
		z = aI
		goto a
	}
	aJ = bB
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(X))) = K
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai&128 == 0 {
		goto J
	}
	aM = L
	al = 3
K:
	n = al + 1
	P = aM
	c = al
	Q = ah
	am = ai
	goto z
J:
	aK = 8
	bF = *(*int32)(unsafe.Add(a, uint32(f+aK)))
	aj = *(*int32)(unsafe.Add(a, uint32(bF+aK)))
	N = *(*int32)(unsafe.Add(a, uint32(aj+148)))
	if ai&2 == 0 {
		O = N
		goto d
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aj+12))))
	if bG&8192 == 0 {
		O = N
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(ah+(bH-N)<<2-12)))
	if ak&1 != 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	aL = bI
M:
	O = aL + N
d:
	aM = O
	al = O + 3
	goto K
L:
	aL = int32(uint32(ak)>>1) & 7
	goto M
A:
	m.StepsLeft = b - 1
	bK = Fn1544(m, n, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		u = n
		v = P
		w = c
		x = Q
		y = am
		z = 2
		goto a
	}
	o = bK
	goto B
C:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto N
	}
	ao = R
	ap = R
	aN = R
O:
	bV = m.G1
	if bV == 2 {
		goto P
	}
	aO = R
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	S = ao
	aq = aN
S:
	b4 = m.G1
	aP = 0
	if base.B2i32(b4 == aP)|base.B2i32(aO == aP) != 0 {
		goto T
	}
	aQ = S
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ch = m.G1
	if ch == 1 {
		u = n
		v = P
		w = c
		x = Q
		y = o
		z = 3
		goto a
	}
	d = aR
	goto D
N:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(an)))
	bT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = bS
	ap = bT
	aN = bU
	goto O
W:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	aR = 0
	goto e
P:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aO = b1
	goto Q
R:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = ao<<12 | 26
	aq = b3
	goto S
T:
	m.StepsLeft = b - 1
	b5 = Fn1440(m, aq, ap, S, 20)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto W
	}
	aQ = b5
	goto U
V:
	aR = aQ
	goto e
E:
	if c == 0 {
		goto f
	}
	aS = c << 2
	if aS == 0 {
		goto f
	}
	base.MemoryCopy(m, o, D+(1-c)<<2, aS)
f:
	aT = o + c<<2
	*(*int32)(unsafe.Add(a, uint32(aT))) = d
	T = aT - 4
	aU = 0
	aV = f + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ck&128 == aU {
		goto X
	}
	aW = aU
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = 12
	*(*int32)(unsafe.Add(a, uint32(T))) = cm | aX
	*(*int32)(unsafe.Add(a, uint32(d+16))) = n
	*(*int32)(unsafe.Add(a, uint32(d+aX))) = o
	*(*int32)(unsafe.Add(a, uint32(d+8))) = T
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aW
	*(*int32)(unsafe.Add(a, uint32(aV))) = T
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	m.StepsLeft = b
	return d
X:
	cl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aW = cl
	goto Y
F:
	aY = 0
	co = m.G1
	if co == 2 {
		goto Z
	}
	as = 4
	a0 = aY
aa:
	cv = m.G1
	if cv == 2 {
		goto ab
	}
	a1 = aY
ac:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
	at = as
	au = a0
ae:
	cF = m.G1
	a2 = 0
	if base.B2i32(cF == a2)|base.B2i32(a1 == a2) != 0 {
		goto af
	}
ag:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
ai:
	cR = m.G1
	if cR == 1 {
		u = n
		v = d
		w = c
		x = Q
		y = o
		z = 4
		goto a
	}
	goto G
Z:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	as = ct
	a0 = cu
	goto aa
aj:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = at
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = au
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	goto ai
ab:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a1 = cB
	goto ac
ad:
	cD = m.G0
	U = cD - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U))) = as
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	at = cE
	au = U
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1016(m, at, 16898163, au)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bo, bp, bq, br, bs, d, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, o, P, C, D, E, aw, ax, ay, az, aA, bD, bE, bF, bG, bH int32
	var bI, bJ, h, bK, bL, aB, aC, aD, aE, bM, Q, bN, aF, aG, bO, R int32
	var aH, bP, aI, aJ, bQ, p, aK, f, S, i, bR, T, bS, c, F, G int32
	var bT, aL, bU, aM, bV, bW, U, H, bX, bY, aN, q, r, s, bZ, aO int32
	var b0, b1, t, b2, V, b3, b4, b5, b6, b7, j, b8, b9, ca, cb, cc int32
	var cd, W, u, v, X, Y, aP, ce, cf, cg, ch, ci, cj, ck, Z, cl int32
	var I, cm, cn, J, co, aQ, aR, cp, cq, K, cr, cs, aa, ab, ac, ct int32
	var cu, aS, cv, aT, cw, aU, aV, aW, aX, aY, cx, cy, cz, cA, cB, cC int32
	var k, cD, cE, cF, aZ, a0, cG, ad, cH, ae, af, ag, ah, cI, ai, cJ int32
	var cK, aj, cL, a1, cM, ak, cN, a2, cO, a3, a4, a5, a6, l, al, L int32
	var n, cP, a7, cQ, cR, w, cS, cT, am, cU, a8, cV, an, cW, a9, ao int32
	var N, cX, cY, cZ, ba, bb, ap, bc, bd, c0, be, bf, bg, bh, c1, bi int32
	var bj, c2, c3, c4, c5, c6, aq, c7, c8, c9, O, ar, as, da, db, dc int32
	var dd, de, df, dg, at, dh, bk, di, dj, au, dk, bl, dl, dm, bm, bn int32
	var dn, do, dp, dq, dr, ds, av, dt, du, dv, dw, dx, x, y, z, A int32
	var B, dy, dz, dA, dB, dC, dD, e, dE, dF, dG int32
	var dH int64
	g = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	o = l0
	P = l1
	C = l2
	D = l3
	E = l4
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	h = g
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	p = aw
	aK = ax
	f = ay
	S = az
	i = aA
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	T = aK
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	q = p
	r = T
	s = S
q:
	bZ = m.G1
	aO = 0
	if base.B2i32(bZ == aO)|base.B2i32(h == aO) != 0 {
		goto r
	}
	t = o
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ad = q
u:
	cH = m.G1
	if cH == 0 {
		bb = t
		ap = ad
		bc = r
		bd = s
		goto v
	}
	ae = t
	af = ad
	ag = r
	ah = s
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	a4 = af
	a5 = ag
	a6 = ah
y:
	l = ae
	al = a4
	L = a5
	n = a6
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	w = L
B:
	cS = m.G1
	if cS == 0 {
		goto C
	}
	N = al
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ba = N
F:
	bb = l
	ap = ba
	bc = w
	bd = n
v:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	be = bb
	bf = ap
	bg = bc
	bh = bd
H:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bt
	P = bC
	C = bu
	D = bv
	E = bw
	aw = bx
	ax = by
	ay = bz
	az = bA
	aA = bB
	goto i
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = B
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = i
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 40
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
	h = bJ
	goto k
l:
	bL = m.G0
	aB = 16
	aC = bL - aB
	m.G0 = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(bM+aB)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aF = bN & 2
	if aF == aD {
		goto L
	}
	aI = Q
	aJ = aF
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	p = bQ
	aK = aJ
	f = aC
	S = aD
	i = aE
	goto m
L:
	aG = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	R = bO & -4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bP = base.B2i32(aH&2 == 0)
	if aH&2 == 0 {
		aG = R
		goto N
	}
	aI = R
	aJ = bP
	goto M
n:
	if p != 0 {
		T = 0
		goto o
	}
	l = o
	al = p
	L = 0
	n = S
	goto z
p:
	c = p
	F = T
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = c & 3
	switch G - 1 {
	case 0, 2:
		ae = o
		af = c
		ag = F
		ah = G
		goto w
	default:
	}
	bT = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		aN = bT
		goto c
	}
	if c == 0 {
		goto d
	}
	if G != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = base.B2i32(aL&31 == 20)
	if aL&31 == 20 {
		aN = bU
		goto c
	}
d:
	aM = 16
	bV = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+aM))))
	U = base.B2i32(bW<<30>>31&6 != 0)
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(H+12)))
	switch bX - 1 {
	case 0:
		goto O
	case 1, 2:
		goto P
	default:
	}
	c = H | 1
	F = U
	goto b
Q:
	q = c
	r = aN
	s = G
	goto q
c:
	goto Q
P:
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	c = bY
	F = U
	goto b
O:
	c = H | 3
	F = U
	goto b
r:
	m.StepsLeft = b - 1
	b0 = Fn4335(m, q)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		x = o
		y = q
		z = r
		A = s
		B = 0
		goto a
	}
	t = b0
	goto s
t:
	V = 0
	b3 = m.G1
	if b3 == 2 {
		goto R
	}
	W = t
	u = C
	v = D
	X = E
	Y = V
	aP = V
S:
	ce = m.G1
	if ce == 2 {
		goto T
	}
	Z = V
U:
	cl = m.G1
	if cl != 0 {
		goto V
	}
	I = base.B2i32(0 < u)
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	J = W
Y:
	co = m.G1
	aQ = 0
	if base.B2i32(co == aQ)|base.B2i32(Z == aQ) != 0 {
		goto Z
	}
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	K = J
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	aa = u
	ab = v
	ac = I
ae:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(Z == 1) != 0 {
		goto af
	}
	aT = K
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = 1
	cG = m.G1
	if cG == a0 {
		x = t
		y = q
		z = r
		A = s
		B = a0
		goto a
	}
	ad = aZ
	goto u
R:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = b8
	u = b9
	v = ca
	X = cb
	Y = cc
	aP = cd
	goto S
f:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aY
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	aZ = 0
	goto e
T:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	Z = ck
	goto U
V:
	I = aP
	goto W
X:
	if I != 0 {
		K = W
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	J = cn
	goto Y
Z:
	aR = 0
	m.StepsLeft = b - 1
	Fn1016(m, J, 16820776, aR)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aU = J
		aV = u
		aW = v
		aX = I
		aY = aR
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = u - 1
	ab = v + 4
	ac = cs
	goto ae
af:
	m.StepsLeft = b - 1
	cu = Fn5054(m, ac, K, aa, ab, Y, X)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cv = m.G1
	if cv == aS {
		aU = K
		aV = aa
		aW = ab
		aX = ac
		aY = aS
		goto f
	}
	aT = cu
	goto ag
ah:
	aZ = aT
	goto e
x:
	ai = af & -4
	dH = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dH
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	cK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cL&2 == 0 {
		goto ai
	}
	a2 = aj
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	a3 = a2 - 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = f | ah
	a4 = a3
	a5 = cO
	a6 = ag & 1
	goto y
ai:
	a1 = aj
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	ak = cM & -4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cN&2 == 0 {
		a1 = ak
		goto ak
	}
	a2 = ak
	goto aj
A:
	a7 = 1
	m.StepsLeft = b - 1
	cQ = Fn5075(m, i, l, L, a7, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == a7 {
		x = l
		y = al
		z = L
		A = n
		B = 2
		goto a
	}
	w = cQ
	goto B
C:
	cT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	am = *(*int32)(unsafe.Add(a, uint32(cT+16)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cU&2 == 0 {
		goto al
	}
	a9 = am
am:
	ao = *(*int32)(unsafe.Add(a, uint32(a9-4)))
	if ao == 0 {
		be = l
		bf = ao
		bg = w
		bh = n
		goto H
	}
	N = ao
	goto D
al:
	a8 = am
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a8-4)))
	an = cV & -4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cW&2 == 0 {
		a8 = an
		goto an
	}
	a9 = an
	goto am
E:
	m.StepsLeft = b - 1
	cY = Fn5056(m, i, N, C, D, E, w, n, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		x = l
		y = N
		z = w
		A = n
		B = 3
		goto a
	}
	ba = cY
	goto F
G:
	m.G0 = f + 16
	m.StepsLeft = b
	return ap
I:
	bi = 2
	bj = 0
	c2 = m.G1
	if c2 == bi {
		goto ao
	}
	O = 16820854
	ar = bi
	as = bj
ap:
	da = m.G1
	if da == 2 {
		goto aq
	}
	at = bj
ar:
	dh = m.G1
	bk = 0
	if base.B2i32(dh == bk)|base.B2i32(at == bk) != 0 {
		goto as
	}
	au = O
at:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(at == 1) != 0 {
		goto au
	}
av:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
ax:
	dw = m.G1
	if dw == 1 {
		x = be
		y = bf
		z = bg
		A = bh
		B = 4
		goto a
	}
	goto J
ao:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	O = c7
	ar = c8
	as = c9
	goto ap
g:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bn
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	goto ax
aq:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	at = dg
	goto ar
as:
	m.StepsLeft = b - 1
	di = Fn5131(m, O, ar, as)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bm = O
		bn = 0
		goto g
	}
	au = di
	goto at
au:
	m.StepsLeft = b - 1
	Fn1138(m, au)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		bm = au
		bn = bl
		goto g
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aL, aM, aN, aO, aP, d, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, i, g, c, V, W, X, Y, Z, aa, ab, a0, a1, a2, a3, a4 int32
	var a5, a6, q, a7, ac, a8, r, a9, ba, ad, ae, af, ag, ah, bb, bc int32
	var bd, B, be, s, t, j, u, v, w, n, x, bf, ai, bg, bh, o int32
	var bi, bj, y, bk, aj, C, ak, bl, D, bm, p, al, bn, E, am, bo int32
	var bp, F, z, h, an, G, H, bq, ao, br, ap, bs, bt, I, J, aq int32
	var k, ar, as, K, at, au, av, L, aw, ax, l, N, ay, az, bu, aA int32
	var bv, bw, aB, aC, aD, aE, bx, aF, by, bz, bA, bB, bC, bD, bE, aG int32
	var bF, bG, bH, bI, bJ, bK, bL, aH, bM, bN, O, bO, aI, aJ, bP, bQ int32
	var bR, bS, bT, bU, bV, aK, bW, bX, bY, bZ, b0, b1, b2, P, Q, R int32
	var S, T, U, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	var A int64
	f = 0
	aL = m.G1
	if aL == 2 {
		goto c
	}
	i = l0
	g = l1
	c = l2
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
d:
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	q = f
f:
	a7 = m.G1
	if a7 == 0 {
		goto g
	}
	t = V
	j = W
	u = X
	v = Y
	w = Z
	n = aa
	x = ab
h:
	bf = m.G1
	ai = 0
	if base.B2i32(bf == ai)|base.B2i32(q == ai) != 0 {
		goto i
	}
	o = u
j:
	bi = m.G1
	if bi != 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(bj)))
	if y&1 != 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aj = bk
m:
	C = y
	ak = aj & 128
n:
	bl = m.G1
	if ak|bl == 0 {
		goto o
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aB = g
	aC = C
	aD = j
	aE = n
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 40
	aP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aQ
	g = aZ
	c = aR
	V = aS
	W = aT
	X = aV
	Y = aU
	Z = aW
	aa = aX
	ab = aY
	goto d
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = U
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	q = a6
	goto f
g:
	ac = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	r = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+r)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+r)))
	ad = *(*int32)(unsafe.Add(a, uint32(ba+r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+r)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+148)))
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+ac)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+ag)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(bd)))
	if B&1 != 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(B+16)))
	s = be
x:
	t = s
	j = s + af
	u = bb - bc<<2
	v = af
	w = ah + s
	n = ad
	x = ah
	goto h
w:
	s = int32(uint32(B)>>1) & 7
	goto x
i:
	m.StepsLeft = b - 1
	bg = Fn5186(m, i, c, n, u, w, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		P = g
		Q = t
		R = j
		S = u
		T = n
		U = 0
		goto a
	}
	o = bg
	goto j
k:
	C = t
	ak = t
	goto n
l:
	aj = int32(uint32(y) >> 4)
	goto m
o:
	D = 4
	bm = *(*int32)(unsafe.Add(a, uint32(c+D)))
	p = 8
	al = *(*int32)(unsafe.Add(a, uint32(bm+p)))
	bn = *(*int32)(unsafe.Add(a, uint32(al+p)))
	E = *(*int32)(unsafe.Add(a, uint32(bn+p)))
	am = g + D
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	bp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = 2
	z = bo - bp<<(uint(F)%32)
	*(*int32)(unsafe.Add(a, uint32(am))) = z - D
	h = *(*int32)(unsafe.Add(a, uint32(i+p)))
	an = 28
	G = h - an
	H = *(*int32)(unsafe.Add(a, uint32(E+p)))
	bq = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if uint32(G) <= uint32(j<<(uint(F)%32)+z+bq<<(uint(F)%32)+an) {
		aB = z
		aC = h
		aD = H
		aE = E
		goto s
	}
	ao = 8
	br = *(*int32)(unsafe.Add(a, uint32(H+ao)))
	ap = 2
	bs = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = w<<(uint(ap)%32) + z
	J = v - x
	if J <= 0 {
		l = I
		goto b
	}
	aq = J & 7
	if uint32(x-v) <= 4294967288 {
		goto y
	}
	au = I
z:
	av = aq
	L = au
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	aw = L + 4
	ax = av - 1
	if ax != 0 {
		av = ax
		L = aw
		goto A
	}
	l = aw
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	N = 8
	ay = l + N
	*(*int32)(unsafe.Add(a, uint32(ay))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(l+4))) = bs
	*(*int64)(unsafe.Add(a, uint32(h-N))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = br + o<<(uint(ap)%32)
	az = 12
	*(*int32)(unsafe.Add(a, uint32(h-az))) = ay
	*(*int32)(unsafe.Add(a, uint32(h-20))) = E
	*(*int32)(unsafe.Add(a, uint32(h-24))) = l + az
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bt
	*(*int32)(unsafe.Add(a, uint32(i+N))) = G
	m.StepsLeft = b
	return 10
y:
	k = I
	ar = J & 2147483640
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 8589934594
	*(*int64)(unsafe.Add(a, uint32(k))) = A
	*(*int64)(unsafe.Add(a, uint32(k+24))) = A
	*(*int64)(unsafe.Add(a, uint32(k+16))) = A
	as = 8
	*(*int64)(unsafe.Add(a, uint32(k+as))) = A
	K = k + 32
	at = ar - as
	if at != 0 {
		k = K
		ar = at
		goto B
	}
	if aq == 0 {
		l = K
		goto b
	}
	au = K
	goto z
p:
	m.StepsLeft = b - 1
	Fn5187(m, i, g, c, o)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bv = m.G1
	if bv == aA {
		P = g
		Q = C
		R = j
		S = o
		T = n
		U = aA
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	aF = 0
	by = m.G1
	if by == 2 {
		goto C
	}
	aG = aF
D:
	bF = m.G1
	if bF == 2 {
		goto E
	}
	aH = aF
F:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	O = aG
H:
	bO = m.G1
	aI = 0
	if base.B2i32(bO == aI)|base.B2i32(aH == aI) != 0 {
		goto I
	}
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 1 {
		P = aB
		Q = aC
		R = aD
		S = o
		T = aE
		U = 2
		goto a
	}
	goto u
C:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aG = bE
	goto D
M:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aK
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aK
	goto L
E:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aH = bL
	goto F
G:
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bN
	goto H
I:
	aJ = 1
	m.StepsLeft = b - 1
	Fn4899(m, O, aJ)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aJ {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, aZ, c, d, as int32
	var f, g, at, a0, a1, a2, a3, a4, a5, a6, h, a7, a8, au, w, e int32
	var a9, ac, H, ba, bb, bc, B, C, I, bd, av, be, bf, J, bg, K int32
	var bh, bi, aw, bj, ax, bk, q, x, ad, ae, bl, bm, bn, bo, D, L int32
	var E, bp, bq, br, af, bs, N, O, bt, bu, bv, ay, bw, s, az, aA int32
	var ag, aB, bx, aC, P, Q, R, by, aD, bz, bA, bB, aE, ah, bC, bD int32
	var aF, aG, S, T, U, ai, V, bE, bF, bG, aH, bH, r, y, aj, ak int32
	var al, bI, bJ, bK, bL, F, W, G, bM, bN, bO, am, bP, X, Y, bQ int32
	var bR, bS, aI, bT, t, i, Z, aa, ab, bU, bV, bW, an, ao, ap, bX int32
	var aq, bY, bZ, b0, b1, b2, b3, b4, ar, b5, aJ, u, aK, b6, aL, b7 int32
	var b8, b9, aM, ca, cb, cc, aN, cd, ce, aO, cf, cg, ch, ci, cj, ck int32
	var cl, j, k, l, n, o, p, cm, cn, co, cp, cq, cr, z, cs, ct int32
	var cu int32
	A = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	c = l0
	d = l1
	as = A
	f = A
	g = A
	at = A
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	h = A
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	w = as
	e = at
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	B = d
	C = w
	I = g
p:
	bd = m.G1
	av = 0
	if base.B2i32(bd == av)|base.B2i32(h == av) != 0 {
		goto q
	}
	J = I
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	K = c
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	ax = K
v:
	bk = m.G1
	if bk == 0 {
		goto b
	}
	q = ax
	x = B
	ad = C
	ae = J
d:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	D = ad
	L = f
	E = ae
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	af = L
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	N = q
	O = af
B:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	ay = N
D:
	bw = m.G1
	if bw == 0 {
		goto b
	}
	s = ay
	az = x
	aA = D
	ag = O
	aB = E
E:
	bx = m.G1
	if bx == 0 {
		goto F
	}
	P = az
	Q = aA
	R = aB
G:
	by = m.G1
	if R != 0 {
		goto H
	}
	aD = 1
I:
	if aD != 0 {
		goto J
	}
	ah = P
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	S = s
	T = ah
	U = Q
	ai = ag
	V = R
M:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	aH = S
O:
	bH = m.G1
	if bH == 0 {
		goto b
	}
	r = aH
	y = T
	aj = U
	ak = ai
	al = V
e:
	bI = m.G1
	if bI == 0 {
		goto P
	}
	F = aj
	W = ak
	G = al
Q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	am = W
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	X = r
	Y = am
U:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	aI = X
W:
	bT = m.G1
	if bT == 0 {
		goto b
	}
	t = aI
	i = y
	Z = F
	aa = Y
	ab = G
c:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	an = t
	ao = Z
	ap = ab
Y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
b:
	cl = m.G1
	if cl == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aU
	d = aZ
	as = aV
	f = aX
	g = aW
	at = aY
	goto j
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = p
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = e
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	m.StepsLeft = b
	return
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	h = a6
	goto l
m:
	a8 = m.G0
	au = a8 + -64
	m.G0 = au
	w = d - 87
	e = au
	goto n
o:
	switch w {
	case 0:
		r = c
		y = d
		aj = w
		ak = f
		al = g
		goto e
	case 1, 2, 3, 4, 5, 6:
		t = c
		i = d
		Z = w
		aa = f
		ab = g
		goto c
	case 7:
		q = c
		x = d
		ad = w
		ae = g
		goto d
	default:
	}
	ac = d - 131
	switch ac {
	case 0:
		goto ac
	case 1, 2:
		t = c
		i = d
		Z = ac
		aa = f
		ab = g
		goto c
	case 3:
		q = c
		x = d
		ad = ac
		ae = g
		goto d
	default:
	}
	H = d - 273
	switch H {
	case 0:
		r = c
		y = d
		aj = H
		ak = f
		al = g
		goto e
	case 1:
		s = c
		az = d
		aA = H
		ag = f
		aB = g
		goto E
	default:
		t = c
		i = d
		Z = H
		aa = f
		ab = g
		goto c
	}
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+196)))
	B = bc
	C = ba
	I = bb
	goto p
q:
	m.StepsLeft = b - 1
	be = Fn5600(m, I)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = B
		l = C
		n = f
		o = I
		p = 0
		goto a
	}
	J = be
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	K = c + 264
	goto t
u:
	m.StepsLeft = b - 1
	bi = Fn5592(m, K, C, B, 131, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bj = m.G1
	if bj == aw {
		j = K
		k = B
		l = C
		n = f
		o = J
		p = aw
		goto a
	}
	ax = bi
	goto v
w:
	bm = *(*int32)(unsafe.Add(a, uint32(q+204)))
	bn = *(*int32)(unsafe.Add(a, uint32(q+208)))
	bo = *(*int32)(unsafe.Add(a, uint32(q+200)))
	D = bn
	L = bo
	E = bm
	goto x
y:
	m.StepsLeft = b - 1
	bq = Fn5600(m, L)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = q
		k = x
		l = D
		n = L
		o = E
		p = 2
		goto a
	}
	af = bq
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	N = q + 264
	O = e + 16
	goto B
C:
	m.StepsLeft = b - 1
	bu = Fn5592(m, N, E, D, x, O)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = N
		k = x
		l = D
		n = O
		o = E
		p = 3
		goto a
	}
	ay = bu
	goto D
F:
	aC = *(*int32)(unsafe.Add(a, uint32(s+200)))
	P = 16782279
	Q = aC
	R = base.B2i32(aC == 1)
	goto G
H:
	aD = by
	goto I
J:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	aE = P
ae:
	ah = aE
	goto K
ad:
	m.StepsLeft = b - 1
	bA = Fn5600(m, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = s
		k = P
		l = Q
		n = ag
		o = R
		p = 4
		goto a
	}
	aE = bA
	goto ae
L:
	bD = *(*int32)(unsafe.Add(a, uint32(s+196)))
	aF = *(*int32)(unsafe.Add(a, uint32(s+192)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	S = s + 264
	T = e + 32
	U = bD
	ai = aG
	V = aF
	goto M
N:
	m.StepsLeft = b - 1
	bF = Fn5592(m, S, V, U, 274, T)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = S
		k = T
		l = U
		n = ai
		o = V
		p = 5
		goto a
	}
	aH = bF
	goto O
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(r+204)))
	bK = *(*int32)(unsafe.Add(a, uint32(r+208)))
	bL = *(*int32)(unsafe.Add(a, uint32(r+200)))
	F = bK
	W = bL
	G = bJ
	goto Q
R:
	m.StepsLeft = b - 1
	bN = Fn5600(m, W)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = r
		k = y
		l = F
		n = W
		o = G
		p = 6
		goto a
	}
	am = bN
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	X = r + 264
	Y = e + 48
	goto U
V:
	m.StepsLeft = b - 1
	bR = Fn5592(m, X, G, F, y, Y)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = X
		k = y
		l = F
		n = Y
		o = G
		p = 7
		goto a
	}
	aI = bR
	goto W
X:
	bV = *(*int32)(unsafe.Add(a, uint32(t+192)))
	bW = *(*int32)(unsafe.Add(a, uint32(t+196)))
	an = bW
	ao = t + 264
	ap = bV
	goto Y
Z:
	aq = 0
	bY = m.G1
	if bY == 2 {
		goto af
	}
	ar = aq
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	u = aq
	aK = aq
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
ak:
	b9 = m.G1
	aM = 0
	if base.B2i32(b9 == aM)|base.B2i32(ar == aM) != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
f:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(ar == 1) != 0 {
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
g:
	ck = m.G1
	if ck == 1 {
		j = an
		k = i
		l = ao
		n = aa
		o = ap
		p = 8
		goto a
	}
	goto b
h:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	goto g
af:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ar = b4
	goto ag
ah:
	m.StepsLeft = b - 1
	aJ = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	u = aJ
	aK = base.B2i32(aJ == 0)
	goto ai
aj:
	if aK == 0 {
		goto ar
	}
as:
	goto g
ar:
	if 322 <= uint32(i) {
		goto ak
	}
	if i == 96 {
		goto f
	}
	if i == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ap
	aL = i << 3
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b8
	m.StepsLeft = b - 1
	Fn5589(m, ao, u)
	a = m.M
	b = m.StepsLeft
	goto as
al:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aO = 0
		goto h
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cd = m.G1
	if cd == aN {
		aO = aN
		goto h
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.G0 = e - -64
	goto ab
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b2, b3, b4, b5, b6, c, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, f, g, a5, a6, O, ap, Z, aa, P, r, ab, ac int32
	var Q, ck, cl, cm, cn, co, cp, cq, l, cr, cs, a7, ct, R, i, cu int32
	var aq, n, cv, cw, a8, ar, as, at, ad, s, au, ae, a9, ba, bb, S int32
	var t, cx, bc, bd, be, af, o, h, j, p, av, u, v, w, cy, bf int32
	var bg, cz, cA, cB, cC, cD, T, cE, cF, cG, cH, U, ag, bh, aw, cI int32
	var cJ, cK, cL, cM, cN, cO, bi, cP, cQ, x, q, cR, bj, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, V, c3, c4, c5, bk, c6, ax, c7 int32
	var bl, W, X, c8, c9, ah, da, ay, db, dc, dd, de, df, dg, dh, az int32
	var di, bm, k, bn, dj, dk, dl, dm, bo, dn, do, dp, bp, dq, dr, bq int32
	var ds, dt, du, dv, dw, br, bs, dx, bt, dy, bu, Y, dz, dA, ai, dB int32
	var dC, aj, ak, dD, dE, dF, bv, dG, bw, bx, by, aA, dH, dI, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, dJ, bz, dK, dL, dM, dN int32
	var dO, dP, dQ, bA, dR, dS, dT, dU, dV, dW, dX, bB, dY, dZ, y, aN int32
	var d0, bC, d1, d2, d3, d4, d5, d6, d7, d8, bD, d9, ea, eb, ec, ed int32
	var ee, ef, bE, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, eg, eh int32
	var al, ei, bF, ej, ek, el, em, en, am, eo, ep, eq, er, aZ, a0, an int32
	var bG, es, et, eu, ev, ew, ex, ey, bH, ez, eA, a1, a2, eB, bI, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, ao, eL, eM, eN, eO, eP, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, eQ, bV, eR, eS, eT, eU int32
	var eV, eW, eX, bW, eY, eZ, e0, e1, e2, e3, e4, bX, e5, e6, z, a3 int32
	var e7, bY, e8, e9, fa, fb, fc, fd, fe, ff, bZ, fg, fh, fi, fj, fk int32
	var fl, fm, A, B, C, D, E, F, G, H, I, J, K, L, N, fn int32
	var fo, fp, fq, fr, fs, d, ft, fu, fv int32
	var b0, fw, a4, fx, b1 int64
	_, _, _ = d1, eC, e8
	e = 0
	b2 = m.G1
	if b2 == 2 {
		goto i
	}
	f = l0
	g = l1
	a5 = e
	a6 = e
	O = e
	ap = e
	Z = e
	aa = e
	P = e
	r = e
	ab = e
	ac = e
	Q = e
j:
	ck = m.G1
	if ck == 2 {
		goto k
	}
	l = e
l:
	cr = m.G1
	if cr == 0 {
		goto m
	}
	R = a5
	i = a6
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	af = R
	o = O
	h = ap
	j = Z
	p = aa
	av = P
	u = ab
	v = ac
	w = Q
p:
	cy = m.G1
	bf = 0
	if base.B2i32(cy == bf)|base.B2i32(l == bf) != 0 {
		goto q
	}
	ax = af
r:
	c7 = m.G1
	if c7 == 0 {
		goto s
	}
	W = av
	X = r
t:
	c8 = m.G1
	if c8 == 0 {
		goto u
	}
	ah = ax
v:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	bt = ah
x:
	dy = m.G1
	if dy != 0 {
		goto y
	}
	bu = 0
z:
	Y = bu
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	ai = o
C:
	dB = m.G1
	if dB == 0 {
		goto D
	}
	aj = f
	ak = g
E:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bv = aj
G:
	dG = m.G1
	if dG != 0 {
		goto H
	}
	bw = 0
I:
	bx = bv
	by = ak
	aA = bw
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	aB = bx
	aC = by
	aD = aA
	aE = ai
	aF = h
	aG = j
	aH = p
	aI = W
	aJ = X
	aK = u
	aL = v
	aM = w
L:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	ef = m.G1
	if ef == 0 {
		goto O
	}
	bE = aB
	aO = aC
	aP = aD
	aQ = aE
	aR = aF
	aS = aG
	aT = aH
	aU = aI
	aV = aJ
	aW = aK
	aX = aL
	aY = aM
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	al = bE
R:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	bJ = al
	bK = aO
	bL = aP
	bM = aQ
	bN = aR
	bO = aS
	bP = aT
	bQ = aU
	bR = aV
	bS = aW
	bT = aX
	bU = aY
V:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	fm = m.G1
	if fm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 52
	b6 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = b7
	g = cj
	a5 = b8
	a6 = b9
	O = ca
	ap = cb
	Z = cc
	aa = cd
	P = ce
	r = cf
	ab = cg
	ac = ch
	Q = ci
	goto j
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = N
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 52
	m.StepsLeft = b
	return 0
k:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	l = cq
	goto l
m:
	cs = m.G0
	a7 = cs - 32
	m.G0 = a7
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	R = base.B2i32(ct != 122)
	i = a7
	goto n
o:
	if R != 0 {
		aB = f
		aC = g
		aD = R
		aE = O
		aF = ap
		aG = Z
		aH = aa
		aI = P
		aJ = r
		aK = ab
		aL = ac
		aM = Q
		goto L
	}
	aq = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	n = Fn6052(m, aq)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if cv&3 == 0 {
		goto b
	}
	if aq == 0 {
		goto b
	}
	base.MemoryFill(m, n, int32(0), aq)
b:
	if n == 0 {
		bE = f
		aO = g
		aP = R
		aQ = O
		aR = n
		aS = Z
		aT = aa
		aU = P
		aV = r
		aW = ab
		aX = ac
		aY = Q
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = 1
	ar = cw + a8
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g+8)))
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ad = at + a8
	s = as - ad
	if s <= 0 {
		bJ = f
		bK = g
		bL = s
		bM = O
		bN = n
		bO = as
		bP = ad
		bQ = P
		bR = r
		bS = ar
		bT = at
		bU = Q
		goto V
	}
	au = 1
	ae = s + au
	a9 = 0
	if ae == a9 {
		S = a9
		goto d
	}
	b0 = base.I64_extend_i32_u(ae) * base.I64_extend_i32_u(au)
	ba = base.I32_wrap_i64(b0)
	if uint32(ae|au) < 65536 {
		S = ba
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(b0)>>32)) != 0 {
		goto Z
	}
	bb = ba
aa:
	S = bb
d:
	m.StepsLeft = b - 1
	t = Fn6052(m, S)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t-4))))
	if cx&3 == 0 {
		goto c
	}
	if S == 0 {
		goto c
	}
	base.MemoryFill(m, t, int32(0), S)
c:
	bc = 0
	bd = base.B2i32(s == bc)
	if bd == bc {
		goto ab
	}
ac:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(be)
	*(*int32)(unsafe.Add(a, _consts[39])) = be
	af = i + 28
	o = t
	h = n
	j = as
	p = ad
	av = bd
	u = ar
	v = at
	w = ae
	goto p
Z:
	bb = -1
	goto aa
ab:
	base.MemoryCopy(m, t, ad, s)
	goto ac
q:
	bg = 0
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	U = o
	ag = af
	bh = bg
	aw = 10
	a4 = 0
ae:
	cI = m.G1
	if cI == 2 {
		goto af
	}
	bi = bg
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	q = bh
ai:
	cR = m.G1
	bj = 0
	if base.B2i32(cR == bj)|base.B2i32(bi == bj) != 0 {
		goto aj
	}
	b1 = a4
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		A = f
		B = g
		C = af
		D = o
		E = h
		F = j
		G = p
		H = av
		I = r
		J = u
		K = v
		L = w
		N = 0
		goto a
	}
	ax = bk
	goto r
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fw = *(*int64)(unsafe.Add(a, uint32(T)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cE
	ag = cH
	bh = cG
	aw = cF
	a4 = fw
	goto ae
am:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = a4
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	bk = 0
	goto e
af:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bi = cO
	goto ag
ah:
	cQ = m.G0
	x = cQ - 112
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = -1
	m.StepsLeft = b - 1
	Fn5943(m, x, 0)
	a = m.M
	b = m.StepsLeft
	q = x
	goto ai
aj:
	m.StepsLeft = b - 1
	fx = Fn6032(m, q, aw, 4294967295)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto am
	}
	b1 = fx
	goto ak
al:
	if ag != 0 {
		goto an
	}
ao:
	m.G0 = q + 112
	bk = base.I32_wrap_i64(b1)
	goto e
an:
	cU = *(*int32)(unsafe.Add(a, uint32(q)+96))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU + (cV - cW + U)
	goto ao
s:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+28))
	W = bl
	X = base.B2i32(bl == o)
	goto t
u:
	if X == 0 {
		goto ap
	}
aq:
	ah = f + 264
	goto v
ap:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if c9 == 0 {
		Y = ax
		goto A
	}
	goto aq
w:
	ay = 0
	db = m.G1
	if db == 2 {
		goto ar
	}
	az = ay
as:
	di = m.G1
	if di == 0 {
		goto at
	}
	k = ay
	bn = ay
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	dm = m.G1
	bo = 0
	if base.B2i32(dm == bo)|base.B2i32(az == bo) != 0 {
		goto aw
	}
ax:
	do = m.G1
	if do == 0 {
		goto ay
	}
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(az == 1) != 0 {
		goto az
	}
aA:
	dr = m.G1
	if dr == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = 1
	dx = m.G1
	if dx == bs {
		A = f
		B = g
		C = ah
		D = o
		E = h
		F = j
		G = p
		H = W
		I = X
		J = u
		K = v
		L = w
		N = bs
		goto a
	}
	bt = br
	goto x
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bq
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	br = 0
	goto f
ar:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	az = dh
	goto as
at:
	m.StepsLeft = b - 1
	bm = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k = bm
	bn = base.B2i32(bm == 0)
	goto au
av:
	if bn == 0 {
		goto aC
	}
aD:
	br = base.B2i32(k != 0)
	goto f
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 155
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dl
	m.StepsLeft = b - 1
	Fn5589(m, ah, k)
	a = m.M
	b = m.StepsLeft
	goto aD
aw:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bq = 0
		goto g
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dq = m.G1
	if dq == bp {
		bq = bp
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bu = bt
	goto z
B:
	m.StepsLeft = b - 1
	Fn6053(m, o)
	a = m.M
	b = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, _consts[39]))
	ai = base.B2i32(dA == 68)
	goto C
D:
	if base.B2i32(ai == 0)&base.B2i32(uint32(Y) < 1073741824) != 0 {
		bx = f
		by = g
		aA = Y
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	aj = f + 252
	ak = i + 16
	goto E
F:
	m.StepsLeft = b - 1
	dE = Fn5592(m, aj, p, j, 312, ak)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		A = aj
		B = ak
		C = Y
		D = ai
		E = h
		F = j
		G = p
		H = W
		I = X
		J = u
		K = v
		L = w
		N = 2
		goto a
	}
	bv = dE
	goto G
H:
	bw = Y
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	dI = 111
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dI)
	m.G0 = i + 32
	m.StepsLeft = b
	return h
M:
	bz = 0
	dK = m.G1
	if dK == 2 {
		goto aE
	}
	bA = bz
aF:
	dR = m.G1
	if dR == 2 {
		goto aG
	}
	bB = bz
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	aN = bA
aJ:
	d0 = m.G1
	bC = 0
	if base.B2i32(d0 == bC)|base.B2i32(bB == bC) != 0 {
		goto aK
	}
aL:
	d3 = m.G1
	if d3 == 0 {
		goto aM
	}
aN:
	ee = m.G1
	if ee == 1 {
		A = aB
		B = aC
		C = aD
		D = aE
		E = aF
		F = aG
		G = aH
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		N = 3
		goto a
	}
	goto N
aE:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bA = dQ
	goto aF
aO:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bD
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = aN
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bD
	goto aN
aG:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bB = dX
	goto aH
aI:
	dZ = m.G0
	y = dZ - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 6221
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16838260
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(y))) = 16882073
	aN = y
	goto aJ
aK:
	m.StepsLeft = b - 1
	d1 = Fn6012(m, 17843864, 16936608, aN)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 20
	eh = *(*int32)(unsafe.Add(a, _consts[26]))
	al = eh
	goto R
S:
	bF = 0
	ej = m.G1
	if ej == 2 {
		goto aP
	}
	aZ = al
	a0 = 16925499
	an = i
	bG = bF
aQ:
	es = m.G1
	if es == 2 {
		goto aR
	}
	bH = bF
aS:
	ez = m.G1
	if ez == 0 {
		goto aT
	}
	a2 = bG
aU:
	eB = m.G1
	bI = 0
	if base.B2i32(eB == bI)|base.B2i32(bH == bI) != 0 {
		goto aV
	}
aW:
	eE = m.G1
	if eE == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eO = m.G1
	if eO == 1 {
		A = al
		B = aO
		C = aP
		D = aQ
		E = aR
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		K = aX
		L = aY
		N = 4
		goto a
	}
	goto T
aP:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	ep = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	er = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aZ = eo
	a0 = ep
	an = eq
	bG = er
	goto aQ
aY:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a2
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	goto h
aR:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bH = ey
	goto aS
aT:
	eA = m.G0
	a1 = eA - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = an
	a2 = a1
	goto aU
aV:
	m.StepsLeft = b - 1
	eC = Fn5876(m, aZ, a0, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aY
	}
	goto aW
aX:
	m.G0 = a2 + 16
	goto h
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bV = 0
	eR = m.G1
	if eR == 2 {
		goto aZ
	}
	bW = bV
a0:
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	bX = bV
a2:
	e5 = m.G1
	if e5 == 0 {
		goto a3
	}
	a3 = bW
a4:
	e7 = m.G1
	bY = 0
	if base.B2i32(e7 == bY)|base.B2i32(bX == bY) != 0 {
		goto a5
	}
a6:
	fa = m.G1
	if fa == 0 {
		goto a7
	}
a8:
	fl = m.G1
	if fl == 1 {
		A = bJ
		B = bK
		C = bL
		D = bM
		E = bN
		F = bO
		G = bP
		H = bQ
		I = bR
		J = bS
		K = bT
		L = bU
		N = 5
		goto a
	}
	goto X
aZ:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bW = eX
	goto a0
a9:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + bZ
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = a3
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + bZ
	goto a8
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bX = e4
	goto a2
a3:
	e6 = m.G0
	z = e6 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 6185
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 16811432
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(z))) = 16891907
	a3 = z
	goto a4
a5:
	m.StepsLeft = b - 1
	e8 = Fn6012(m, 17843864, 16936608, a3)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto a9
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, e, w, x, b, f, g, aG, aH, k, l, bc, bd, be, bf, bg int32
	var bh, bi, G, bj, bk, aI, R, d, bl, bm, S, bn, aJ, aK, H, y int32
	var bo, bp, bq, aL, al, am, T, U, br, aM, bs, bt, at, bu, I, z int32
	var A, an, bv, aN, bw, aO, bx, by, B, C, V, W, D, E, bz, bA int32
	var aP, bB, bC, bD, bE, aQ, bF, X, Y, Z, ao, bG, bH, bI, au, bJ int32
	var n, F, J, K, aa, L, N, O, bK, bL, bM, bN, aR, bO, ap, aq int32
	var ar, as, av, bP, bQ, bR, o, p, q, i, r, s, t, u, v, bS int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, bT, aS, bU, bV, bW, bX, bY int32
	var bZ, b0, aT, b1, b2, b3, b4, b5, b6, b7, aU, b8, b9, P, aF, ca int32
	var aV, cb, cc, cd, ce, cf, cg, ch, ci, aW, cj, ck, cl, cm, cn, co int32
	var cp, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, cq, cr, cs, ct, cu int32
	var cv, j, cw, cx, cy int32
	_, _, _ = bA, bQ, cb
	Q = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	e = l0
	w = l1
	x = l2
	b = l3
	f = l4
	g = l5
	aG = Q
	aH = Q
	k = Q
	l = Q
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	G = Q
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	R = aG
	d = aH
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	S = R
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	H = x
	y = S
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	al = e
	am = w
	T = f
	U = g
p:
	br = m.G1
	aM = 0
	if base.B2i32(br == aM)|base.B2i32(G == aM) != 0 {
		goto q
	}
	at = al
r:
	bu = m.G1
	if bu == 0 {
		o = at
		p = am
		q = H
		i = b
		r = T
		s = U
		t = y
		u = k
		v = l
		goto a
	}
	I = at
	z = am
	A = T
	an = U
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	B = I
	C = H
	V = an
	W = y
	D = k
	E = l
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(G == 1) != 0 {
		goto v
	}
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	X = z
	Y = A
	Z = V
	ao = W
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(G == 2) != 0 {
		goto z
	}
	au = B
A:
	bJ = m.G1
	if bJ == 0 {
		o = au
		p = X
		q = C
		i = b
		r = Y
		s = Z
		t = ao
		u = D
		v = E
		goto a
	}
	n = au
	F = X
	J = C
	K = Y
	aa = Z
	L = ao
	N = D
	O = E
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	ap = n
	aq = F
	ar = K
	as = aa
	av = L
D:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(G == 3) != 0 {
		goto E
	}
F:
	o = ap
	p = aq
	q = J
	i = b
	r = ar
	s = as
	t = av
	u = N
	v = O
a:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	aw = o
	ax = p
	ay = q
	az = i
	aA = r
	aB = s
	aC = t
	aD = u
	aE = v
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 4) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a2
	w = bb
	x = a3
	b = a4
	f = a5
	g = a6
	aG = a7
	aH = a8
	k = a9
	l = ba
	goto f
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ak
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aj
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 40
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
	G = bi
	goto h
i:
	bk = m.G0
	aI = bk + -64
	m.G0 = aI
	R = base.B2i32(f != 110)
	d = aI
	goto j
k:
	if base.B2i32(R == 0)&base.B2i32(g == 17232384) != 0 {
		goto c
	}
	if base.B2i32(f == 117)&base.B2i32(g == 17232336) != 0 {
		goto c
	}
	if base.B2i32(f == 101)&base.B2i32(g == 17232408) != 0 {
		goto c
	}
	if f != 115 {
		aw = e
		ax = w
		ay = x
		az = b
		aA = f
		aB = g
		aC = R
		aD = k
		aE = l
		goto d
	}
	if g != 17232432 {
		aw = e
		ax = w
		ay = x
		az = b
		aA = f
		aB = g
		aC = R
		aD = k
		aE = l
		goto d
	}
c:
	bm = *(*int32)(unsafe.Add(a, uint32(e+368)))
	S = bm
	goto l
m:
	if S != 0 {
		n = e
		F = w
		J = x
		K = f
		aa = g
		L = S
		N = k
		O = l
		goto B
	}
	if x == 0 {
		aK = *(*int32)(unsafe.Add(a, uint32(e+288)))
		H = base.B2i32(aK != 17232360)
		y = aK
		goto n
	}
	if f == 110 {
		goto K
	}
	aJ = b
L:
	o = e
	p = w
	q = x
	i = aJ
	r = f
	s = g
	t = S
	u = k
	v = l
	goto a
K:
	aJ = 4096
	goto L
o:
	if H != 0 {
		I = e
		z = w
		A = f
		an = g
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+208)))
	bq = *(*int32)(unsafe.Add(a, uint32(e+204)))
	aL = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	al = e + 264
	am = aL
	T = bp
	U = bq
	goto p
q:
	m.StepsLeft = c - 1
	bs = Fn5592(m, al, U, T, 151, d)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ab = al
		ac = am
		ad = H
		ae = b
		af = T
		ag = U
		ah = y
		ai = k
		aj = l
		ak = 0
		goto b
	}
	at = bs
	goto r
t:
	if an == y {
		o = I
		p = z
		q = H
		i = b
		r = A
		s = an
		t = y
		u = k
		v = l
		goto a
	}
	aN = I + 208
	bw = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = I + 204
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	by = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	B = I + 264
	C = bx
	V = bw
	W = d + 32
	D = aN
	E = aO
	goto u
v:
	m.StepsLeft = c - 1
	bA = Fn5592(m, B, C, V, 244, W)
	a = m.M
	c = m.StepsLeft
	aP = 1
	bB = m.G1
	if bB == aP {
		ab = B
		ac = z
		ad = C
		ae = b
		af = A
		ag = V
		ah = W
		ai = D
		aj = E
		ak = aP
		goto b
	}
	goto w
x:
	if A != 110 {
		o = B
		p = z
		q = C
		i = b
		r = A
		s = V
		t = W
		u = D
		v = E
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	X = d + 16
	Y = bD
	Z = bE
	ao = aQ
	goto y
z:
	m.StepsLeft = c - 1
	bH = Fn5592(m, B, Z, Y, 247, X)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ab = B
		ac = X
		ad = C
		ae = b
		af = Y
		ag = Z
		ah = ao
		ai = D
		aj = E
		ak = 2
		goto b
	}
	au = bH
	goto A
C:
	if K == 117 {
		o = n
		p = F
		q = J
		i = b
		r = K
		s = aa
		t = L
		u = N
		v = O
		goto a
	}
	if L != 17232336 {
		o = n
		p = F
		q = J
		i = b
		r = K
		s = aa
		t = L
		u = N
		v = O
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n+288)))
	if bL == 17232336 {
		o = n
		p = F
		q = J
		i = b
		r = K
		s = aa
		t = L
		u = N
		v = O
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+208)))
	bN = *(*int32)(unsafe.Add(a, uint32(n+204)))
	aR = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aR
	ap = n + 264
	aq = d + 48
	ar = bM
	as = bN
	av = aR
	goto D
E:
	m.StepsLeft = c - 1
	bQ = Fn5592(m, ap, as, ar, 245, aq)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = ap
		ac = aq
		ad = J
		ae = b
		af = ar
		ag = as
		ah = av
		ai = N
		aj = O
		ak = 3
		goto b
	}
	goto F
G:
	m.G0 = d - -64
	m.StepsLeft = c
	return i
H:
	aS = 0
	bU = m.G1
	if bU == 2 {
		goto M
	}
	aT = aS
N:
	b1 = m.G1
	if b1 == 2 {
		goto O
	}
	aU = aS
P:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	aF = aT
R:
	ca = m.G1
	aV = 0
	if base.B2i32(ca == aV)|base.B2i32(aU == aV) != 0 {
		goto S
	}
T:
	cd = m.G1
	if cd == 0 {
		goto U
	}
V:
	co = m.G1
	if co == 1 {
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		ai = aD
		aj = aE
		ak = 4
		goto b
	}
	goto I
M:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aT = b0
	goto N
W:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aW
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aF
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aW
	goto V
O:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aU = b7
	goto P
Q:
	b9 = m.G0
	P = b9 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 7233
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16810561
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(P))) = 16906730
	aF = P
	goto R
S:
	m.StepsLeft = c - 1
	cb = Fn6012(m, 17843864, 16936608, aF)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, n int32
	var y, f, Z, aa, ab, z, A, a3, a4, a5, a6, a7, a8, a9, B, ba int32
	var bb, ac, ad, C, j, D, bc, ae, af, o, E, bd, ag, be, bf, p int32
	var bg, ah, ai, q, r, F, G, H, bh, bi, bj, bk, bl, bm, g, bn int32
	var bo, bp, bq, br, bs, bt, s, aj, c, I, J, K, L, bu, bv, bw int32
	var bx, by, bz, bA, ak, bB, bC, t, bD, u, bE, al, v, bF, N, k int32
	var am, an, ao, ap, O, aq, ar, as, P, at, au, bG, l, av, Q, bH int32
	var aw, bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT, ay int32
	var az, bU, R, bV, bW, aA, w, bX, aB, aC, aD, aE, aF, aG, bY, bZ int32
	var b0, b1, b2, b3, e, b4, b5, b6 int32
	var aH, b7, b8, aI, S, T, aJ, aK, aL, aM, x, U, aN, V, W, b9 int64
	var ca, X, Y, aO, aP int64
	i = 0
	aH = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	n = l0
	y = l1
	f = l2
	Z = i
	aa = i
	ab = i
	z = i
	A = i
	aI = aH
	S = aH
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	B = i
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	C = Z
	j = aa
	D = ab
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	o = C
	E = D
	x = aI
	U = S
n:
	bd = m.G1
	ag = 0
	if base.B2i32(bd == ag)|base.B2i32(B == ag) != 0 {
		goto o
	}
	p = o
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	q = f
	r = p
	F = E
	G = z
	H = A
	V = x
	W = U
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(B == 1) != 0 {
		goto s
	}
	R = q
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	aA = r
v:
	w = aA
c:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 48
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aV
	y = a2
	f = aW
	Z = aX
	aa = aY
	ab = aZ
	z = a0
	A = a1
	aI = b7
	S = b8
	goto h
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 48
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	B = a9
	goto j
k:
	bb = m.G0
	ac = bb - 32
	m.G0 = ac
	ad = int32(uint32(f&503316480-33554432) >> 25)
	C = ad
	j = ac
	D = base.B2i32(9 < uint32(ad))
	goto l
m:
	if D == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	w = -1
	goto c
e:
	o = j + 8
	E = af
	x = aM
	U = aL
	goto n
z:
	if f&67108864 != 0 {
		goto A
	}
	T = -4211012
B:
	aJ = T | 4194625
	if f&268435456 != 0 {
		goto C
	}
	aK = T
D:
	aL = aJ
	aM = aK
	goto e
x:
	ae = int32(1) << (uint(C) % 32)
	af = ae & 642
	if af != 0 {
		goto z
	}
	if ae&9 != 0 {
		aL = S
		aM = -4211012
		goto e
	}
	goto y
A:
	T = -4194626
	goto B
C:
	aK = aJ
	goto D
o:
	m.StepsLeft = b - 1
	be = Fn5907(m, n, o)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aB = f
		aC = o
		aD = E
		aE = z
		aF = A
		aO = x
		aP = U
		aG = 0
		goto d
	}
	p = be
	goto p
q:
	if p == 0 {
		ah = -1
		ai = 4095
		aN = *(*int64)(unsafe.Add(a, uint32(j)+24))
		q = f & ai
		r = ah
		F = int32(uint32(f^ah)>>24) & 1
		G = int32(uint32(f)>>12) & ai
		H = j + 4
		V = aN & x
		W = aN
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = p
	w = -1
	goto c
s:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	s = n
	aj = i
	c = y
	I = F
	J = G
	K = q
	L = H
	X = V
	Y = W
F:
	bu = m.G1
	if bu == 2 {
		goto G
	}
	ak = 0
H:
	bB = m.G1
	if bB == 0 {
		goto I
	}
	Q = aj
J:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(ak == aw) != 0 {
		goto K
	}
	ax = s
L:
	bK = m.G1
	if bK == 0 {
		ay = ax & 65535
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	bU = m.G1
	if bU == az {
		aB = q
		aC = r
		aD = F
		aE = G
		aF = H
		aO = V
		aP = W
		aG = az
		goto d
	}
	R = ay
	goto t
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 44
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+40))
	s = bn
	aj = bt
	c = bp
	I = bo
	J = bq
	K = br
	L = bs
	X = b9
	Y = ca
	goto F
M:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 44
	ay = 0
	goto f
G:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ak = bA
	goto H
I:
	if c&3 == 0 {
		k = c
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bC == 0 {
		goto N
	}
	t = c + 1
	if t&3 == 0 {
		k = t
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bD == 0 {
		l = t
		goto b
	}
	u = c + 2
	if u&3 == 0 {
		k = u
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bE == 0 {
		l = u
		goto b
	}
	al = 3
	v = c + al
	if v&al == 0 {
		k = v
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bF == 0 {
		l = v
		goto b
	}
	N = c + 4
	if N&3 != 0 {
		l = N
		goto b
	}
	k = N
a:
	am = k - 5
	an = k - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 4
	ap = am + ao
	O = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = O
		goto O
	}
	as = ap
	P = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	au = as + at
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bG != 0 {
		as = au
		P = P + at
		goto P
	}
	l = au
b:
	av = l - c
Q:
	Q = av
	goto J
N:
	av = 0
	goto Q
K:
	m.StepsLeft = b - 1
	bI = m.Wasi_snapshot_preview1.Path_open(m, s, I, c, Q, J, X, Y, K, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto M
	}
	ax = bI
	goto L
u:
	if R == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
		aA = bW
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = R
	w = r
	goto c
w:
	m.G0 = j + 32
	m.StepsLeft = b
	return w
}
