package p93

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p83"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, ak, al, I int32
	var am, t, d, a8, a9, ba, bb, bc, bd, be, e, bf, bg, w, an, c int32
	var x, J, bh, ao, bi, bj, y, bk, bl, K, bm, bn, ap, L, aq, bo int32
	var bp, f, z, bq, br, ar, bs, j, bt, as, N, bu, bv, bw, bx, by int32
	var O, bz, bA, bB, g, at, au, bC, bD, bE, bF, bG, bH, bI, P, bJ int32
	var bK, av, Q, A, bL, bM, B, bN, aw, bO, bP, R, bQ, bR, C, bS int32
	var ax, bT, bU, S, bV, ay, az, aA, aB, bW, bX, bY, bZ, b0, b1, T int32
	var b2, b3, b4, b5, b6, u, b7, b8, b9, k, ca, cb, aC, U, cc, cd int32
	var ce, cf, cg, V, ch, ci, cj, h, aD, aE, ck, cl, cm, cn, co, cp int32
	var cq, W, cr, cs, aF, X, D, ct, cu, E, cv, aG, cw, cx, Y, cy int32
	var cz, F, cA, aH, cB, cC, Z, cD, aI, aJ, aK, aL, cE, cF, cG, cH int32
	var cI, cJ, aa, cK, cL, cM, cN, cO, ab, cP, ac, cQ, aM, cR, cS, cT int32
	var cU, cV, ad, cW, cX, cY, G, ae, aN, cZ, c0, c1, c2, c3, c4, c5 int32
	var aO, c6, c7, af, c8, aP, aQ, c9, da, aR, db, dc, dd, de, df, dg int32
	var dh, ag, di, dj, dk, aS, dl, ah, dm, v, ai, dn, aj, aT, H, aU int32
	var do, dp, aV, aW, l, n, o, p, q, dq, dr, ds, dt, du, dv, r int32
	var dw, dx, dy int32
	s = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	ak = l0
	al = l1
	I = s
	am = s
	t = s
	d = s
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	e = s
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	c = ak
	x = al
	J = am
o:
	bh = m.G1
	ao = 0
	if base.B2i32(bh == ao)|base.B2i32(e == ao) != 0 {
		goto p
	}
	y = x
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	K = I
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	f = y
	z = K
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	j = z
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	b6 = m.G1
	if b6 != 0 {
		goto z
	}
	u = c + 12
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	k = f
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	cO = m.G1
	if cO == 0 {
		goto H
	}
	ac = d
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	ah = k
K:
	dm = m.G1
	if dm == 0 {
		goto L
	}
M:
	v = ah
	ai = ac
b:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = a2
	al = a7
	I = a3
	am = a4
	t = a5
	d = a6
	goto k
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto m
n:
	bg = m.G0
	w = bg - 16
	m.G0 = w
	an = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	c = w
	x = w + 12
	J = an
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn2424(m, 3, 2, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = x
		n = I
		o = t
		p = d
		q = 0
		goto a
	}
	y = bi
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = bl
	goto s
t:
	if K != 0 {
		bn = m.G0
		ap = 16
		L = bn - ap
		m.G0 = L
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
		bo = *(*int32)(unsafe.Add(a, uint32(aq+76)))
		m.G0 = L + ap
		bp = *(*int32)(unsafe.Add(a, _consts[3]))
		f = bo
		z = bp
		goto u
	}
	v = y
	ai = 118
	goto b
v:
	m.StepsLeft = b - 1
	br = Fn4349(m, f, z)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bs = m.G1
	if bs == ar {
		l = f
		n = z
		o = t
		p = d
		q = ar
		goto a
	}
	j = br
	goto w
x:
	as = 2
	N = 0
	bu = m.G1
	if bu == as {
		goto O
	}
	g = as
	at = N
	au = N
P:
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	P = N
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	Q = at
	A = au
T:
	bL = m.G1
	if bL == 0 {
		goto U
	}
	B = Q
V:
	bN = m.G1
	aw = 0
	if base.B2i32(bN == aw)|base.B2i32(P == aw) != 0 {
		goto W
	}
	R = B
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	C = g
Z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	S = C
c:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
d:
	b5 = m.G1
	if b5 == 1 {
		l = f
		n = j
		o = t
		p = d
		q = 2
		goto a
	}
	goto y
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g = bz
	at = bB
	au = bA
	goto P
e:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto d
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	P = bI
	goto R
S:
	bK = m.G0
	av = bK - 16
	m.G0 = av
	Q = base.B2i32(g == 2)
	A = av
	goto T
U:
	if Q != 0 {
		S = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	B = bM
	goto V
W:
	m.StepsLeft = b - 1
	bO = Fn4349(m, g, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		az = g
		aA = B
		aB = 0
		goto e
	}
	R = bO
	goto X
Y:
	if R != 0 {
		S = g
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bR
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2269(m, C, 16948734, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bT = m.G1
	if bT == ax {
		az = C
		aA = R
		aB = ax
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+76))) = S
	m.G0 = A + 16
	goto d
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	b8 = Fn2424(m, 4, f, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = f
		n = j
		o = u
		p = d
		q = 3
		goto a
	}
	k = b8
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto E
F:
	aC = 2
	U = 0
	cc = m.G1
	if cc == aC {
		goto ae
	}
	h = aC
	aD = U
	aE = U
af:
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	W = U
ah:
	cr = m.G1
	if cr == 0 {
		goto ai
	}
	X = aD
	D = aE
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	E = X
al:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(W == aG) != 0 {
		goto am
	}
	Y = E
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	F = h
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
	Z = F
f:
	cD = m.G1
	if cD == 0 {
		goto at
	}
g:
	cN = m.G1
	if cN == 1 {
		l = k
		n = j
		o = u
		p = d
		q = 4
		goto a
	}
	goto G
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = ch
	aD = cj
	aE = ci
	goto af
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aL
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto g
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	W = cq
	goto ah
ai:
	cs = m.G0
	aF = cs - 16
	m.G0 = aF
	X = base.B2i32(h == 2)
	D = aF
	goto aj
ak:
	if X != 0 {
		Z = h
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	E = cu
	goto al
am:
	m.StepsLeft = b - 1
	cw = Fn4349(m, h, E)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aJ = h
		aK = E
		aL = 0
		goto h
	}
	Y = cw
	goto an
ao:
	if Y != 0 {
		Z = h
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	F = cz
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16948734, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cB = m.G1
	if cB == aH {
		aJ = F
		aK = Y
		aL = aH
		goto h
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI+76))) = Z
	m.G0 = D + 16
	goto g
H:
	if j != 0 {
		goto au
	}
	ab = 101
av:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cP == 0 {
		v = k
		ai = ab
		goto b
	}
	ac = ab
	goto I
au:
	ab = 120
	goto av
J:
	aM = 0
	cR = m.G1
	if cR == 2 {
		goto aw
	}
	G = 16826514
	ae = 14
	aN = aM
ax:
	cZ = m.G1
	if cZ == 2 {
		goto ay
	}
	aO = aM
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
	af = aN
aB:
	c8 = m.G1
	aP = 0
	if base.B2i32(c8 == aP)|base.B2i32(aO == aP) != 0 {
		goto aC
	}
	aR = G
aD:
	db = m.G1
	if db == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G1
	if dl == 1 {
		l = k
		n = j
		o = u
		p = ac
		q = 5
		goto a
	}
	ah = aS
	goto K
aw:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	G = cW
	ae = cX
	aN = cY
	goto ax
aF:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aS = 0
	goto i
ay:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto az
aA:
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
	af = c7
	goto aB
aC:
	aQ = 0
	m.StepsLeft = b - 1
	c9 = Fn5826(m, af, G, ae, aQ)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aF
	}
	aR = c9
	goto aD
aE:
	aS = aR
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	goto M
N:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = aj + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	m.StepsLeft = b - 1
	H = Fn8127(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	if H != 0 {
		goto aG
	}
	aW = J
aH:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
aG:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ai)
	aU = v + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if do&32 != 0 {
		goto aI
	}
	aV = aU
aJ:
	if aj != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	aW = 1
	goto aH
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dp
	goto aJ
aK:
	base.MemoryCopy(m, H+1, aV, aj)
	goto aL
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, L, af, ag, ah, ai, aj, t, ak, al, am, an, k, c, d, N int32
	var ao, ap, aq, ar, as, at, au, h, av, aw, f, H, g, e, ax, ay int32
	var O, az, P, u, aA, Q, aB, aC, r, aD, R, i, v, j, aE, S int32
	var T, aF, U, V, W, aG, aH, w, I, aI, X, aJ, aK, l, x, aL int32
	var Y, aM, aN, aO, aP, aQ, aR, aS, J, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, Z, a1, a2, aa, a3, a4, a5, a6, a7, a8, ab, a9, ba, bb, bc int32
	var bd, ac, be, y, bf, bg, bh, K, bi, bj, z, A, bk, bl, bm, B int32
	var C, D, bn, E, s, F, bo, bp, bq, n, o, p, q, br, bs, bt int32
	var bu, bv, bw, G, bx, by, bz int32
	var ad int64
	ae = l3
	L = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	k = l0
	c = l1
	d = l2
	N = L
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	h = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	g = k
	e = N
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	u = g
m:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(h == Q) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	i = u
	v = c
	j = d
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	w = i
	I = v
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	l = w
	x = I
d:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	y = x
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	K = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	z = K
	A = y
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	B = z
	C = A
	D = j
b:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	E = B
	s = C
	F = D
c:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	m.StepsLeft = b
	return
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = ak
	c = al
	d = am
	N = an
	goto g
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = q
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	m.StepsLeft = b
	return
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto i
j:
	aw = m.G0
	f = aw - 48
	m.G0 = f
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(k))) = ad
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+45)) = uint16(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(H)
	g = base.B2i32(c == 2)
	e = f
	goto k
l:
	if g != 0 {
		B = g
		C = c
		D = d
		goto b
	}
	if c == 0 {
		E = g
		s = c
		F = d
		goto c
	}
	if c&3 != 0 {
		E = g
		s = c
		F = d
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 8 {
		E = g
		s = c
		F = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&32768 == 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	P = az
K:
	if P == 0 {
		B = g
		C = c
		D = d
		goto b
	}
	u = e + 32
	goto m
J:
	P = int32(uint32(O)>>16) & 15
	goto K
n:
	m.StepsLeft = b - 1
	Fn3008(m, c, 68, u)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		n = u
		o = c
		p = d
		q = 0
		goto a
	}
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aD = base.B2i32(r == 0)
	if r == 0 {
		B = r
		C = aD
		D = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	v = R
	j = R & 8192
	goto q
r:
	if j == 0 {
		goto L
	}
	U = base.B2i32(v&4161536 != 32768)
	if v&4161536 != 32768 {
		l = i
		x = U
		goto d
	}
	V = U
	W = i + 12
M:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	w = aH
	I = V
	goto s
L:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = base.B2i32(S != 1)
	if S != 1 {
		l = i
		x = T
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = T
	W = aF
	goto M
t:
	m.StepsLeft = b - 1
	Fn2269(m, w, 16958218, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	aJ = m.G1
	if aJ == X {
		n = w
		o = I
		p = j
		q = X
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Y = 0
	aM = m.G1
	if aM == 2 {
		goto N
	}
	J = Y
O:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto P
	}
	Z = Y
Q:
	if base.B2i32(aT == 0)|base.B2i32(Z == 0) != 0 {
		goto R
	}
	aa = J
S:
	a3 = m.G1
	if a3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	if be == 1 {
		n = l
		o = x
		p = j
		q = 2
		goto a
	}
	y = ac
	goto x
N:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	J = aS
	goto O
U:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + ab
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + ab
	ac = 0
	goto e
P:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto Q
R:
	m.StepsLeft = b - 1
	a1 = Fn5828(m, 16955097, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto U
	}
	aa = a1
	goto S
T:
	ac = aa
	goto e
y:
	m.StepsLeft = b - 1
	bg = Fn1383(m, l, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		n = l
		o = y
		p = j
		q = 3
		goto a
	}
	K = bg
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	z = bj
	A = e + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn2269(m, z, 16957518, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = z
		o = A
		p = j
		q = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = e + 48
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn2272(m, s, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = E
		o = s
		p = F
		q = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17159280 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17159280)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4331(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5806(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16851801)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2272(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17159280 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17159280)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4331(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5806(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16851801)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2272(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17159280 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17159280)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4331(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5806(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16851801)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2272(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17159280 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17159280)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4331(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5806(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16851801)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2272(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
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
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17159280 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17159280)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4331(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5806(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16851801)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2272(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ao, ap, aq, ar, as, s, at, au, av, aw, ax, c, d, B, U int32
	var e, ay, az, aA, aB, aC, aD, aE, f, aF, i, aG, C, D, t, aH int32
	var V, aI, W, aJ, aK, aL, X, E, aM, Y, Z, L, F, j, aN, G int32
	var N, O, aO, aa, aP, aQ, ab, aR, ac, aS, ad, aT, aU, P, ae, af int32
	var g, u, aV, aW, h, H, aX, aY, aZ, a0, I, a1, Q, ag, ah, ai int32
	var R, J, a2, aj, S, a3, a4, K, a5, a6, a7, k, v, w, x, y int32
	var a8, a9, ba, T, ak, al, am, an, bb, bc, bd, l, n, o, p, q int32
	var r, be, bf, bg, bh, bi, bj, z, bk, bl, bm int32
	A = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	d = l1
	B = A
	U = A
	e = A
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	f = A
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	D = B
	t = i
l:
	aH = m.G1
	if t != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	E = D
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	L = E
	F = t
	j = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	O = L
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	ab = O
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	g = ab
	u = F
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	H = d
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	I = H
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	ah = c
	ai = I
H:
	R = ah
	J = ai
d:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	aj = R
	S = J
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	K = aj
L:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	k = K
	v = S
	w = g
	x = u
	y = j
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	T = k
	ak = v
	al = w
	am = x
	an = y
S:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = at
	d = au
	B = av
	U = aw
	e = ax
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto h
i:
	i = U
	goto j
k:
	if i != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	if c&3 != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		k = c
		v = d
		w = C
		x = i
		y = e
		goto b
	}
	D = C
	t = base.B2i32(C&16415 != 16389)
	goto l
m:
	V = aH
	goto n
o:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(f == W) != 0 {
		goto W
	}
X:
	aK = m.G1
	if aK != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aL
Z:
	E = X
	goto p
W:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = d
		o = D
		p = t
		q = e
		r = 0
		goto a
	}
	goto X
Y:
	X = D
	goto Z
q:
	if E&31 != 12 {
		T = c
		ak = d
		al = E
		am = t
		an = e
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	L = Z
	F = Z
	j = Y
	goto r
s:
	G = L
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17159280 {
		ab = G
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if N != 0 {
		G = N
		goto aa
	}
	O = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn2295(m, F, 17159280)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		l = c
		n = d
		o = O
		p = F
		q = j
		r = aa
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = c + 20
	if j&1 == 0 {
		goto ab
	}
	ad = ac
ac:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 12 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = aU & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 17995232 {
		af = 6
		goto ae
	}
	ae = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ae != 0 {
		P = ae
		goto ad
	}
c:
	af = 0
ae:
	g = ad
	u = af
	goto z
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aS
	goto ac
A:
	if u == 0 {
		goto af
	}
	h = d
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	if h == 0 {
		R = c
		J = h
		goto d
	}
	if h&3 != 0 {
		R = c
		J = h
		goto d
	}
	H = h
	goto B
af:
	if d != 6 {
		I = d
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	h = aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn2743(m, c, H)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = H
		o = g
		p = u
		q = j
		r = 2
		goto a
	}
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	m.StepsLeft = b
	return a0
G:
	Q = I & -3
	if Q != 0 {
		aj = Q
		S = I
		goto J
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ag
	ah = Q
	ai = ag
	goto H
I:
	m.StepsLeft = b
	return J
K:
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	K = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, K, 16884113, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = K
		n = S
		o = g
		p = u
		q = j
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn2379(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		l = k
		n = v
		o = w
		p = x
		q = y
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn2296(m, T, 16851801)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = T
		n = ak
		o = al
		p = am
		q = an
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bp, bq, br, bs, bt, t, bu, bv, bw, bx, by, E, av, u, aw int32
	var v, bz, bA, bB, bC, bD, bE, bF, f, bG, bH, ax, d, i, bI, F int32
	var bJ, ay, az, aA, bK, bL, w, bM, aB, x, aC, aD, bN, G, H, I int32
	var g, ab, bO, J, bP, bQ, bR, bS, bT, K, bU, bV, bW, bX, L, ac int32
	var aE, aF, bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, b7, ad, ae, b8 int32
	var aH, b9, ca, aI, cb, cc, cd, ce, cf, cg, ch, N, ci, cj, ck, aJ int32
	var aK, cl, y, cm, aL, cn, co, aM, cp, cq, cr, aN, c, af, O, cs int32
	var ag, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, h, P, ah int32
	var Q, aO, aP, cE, cF, cG, cH, cI, cJ, cK, aQ, cL, cM, aR, R, e int32
	var cN, aS, aT, cO, aU, ai, aj, ak, cP, aV, cQ, cR, al, cS, cT, cU int32
	var am, cV, cW, cX, cY, cZ, c0, c1, k, c2, c3, c4, aW, c5, aX, c6 int32
	var c7, S, c8, T, c9, aY, U, da, an, l, aZ, a0, a1, a2, ao, a3 int32
	var a4, a5, ap, a6, a7, db, z, aq, dc, dd, A, B, de, a8, df, dg int32
	var dh, di, V, dj, W, dk, a9, X, dl, ar, n, ba, bb, bc, bd, as int32
	var be, bf, bg, at, bh, bi, dm, C, bj, Y, Z, dn, do, dp, bk, dq int32
	var dr, au, bl, bm, bn, ds, bo, dt, du, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, D, dB, dC, dD int32
	aa = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	E = l0
	av = l1
	u = l2
	aw = aa
	v = aa
k:
	bz = m.G1
	if bz == 2 {
		goto l
	}
	f = aa
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	d = av
	i = aw
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	F = E
q:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(f == ay) != 0 {
		goto r
	}
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	I = F
	g = u
	ab = i
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	y = I
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = y
	af = ab
	O = v
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aX = af
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	A = aX
	B = O
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	Y = c
	Z = g
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	bk = Y
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	au = bk
	bl = Z
	bm = A
	bn = B
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = bu
	av = by
	u = bv
	aw = bw
	v = bx
	goto k
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	m.StepsLeft = b
	return 0
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	f = bF
	goto m
n:
	bH = m.G0
	ax = bH - 32
	m.G0 = ax
	d = ax
	i = base.B2i32(2 <= uint32(E))
	goto o
p:
	if i != 0 {
		au = E
		bl = u
		bm = i
		bn = v
		goto K
	}
	F = d + 24
	goto q
r:
	az = 0
	aA = 1
	m.StepsLeft = b - 1
	Fn514(m, F, u, az, aA)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aA {
		o = F
		p = u
		q = i
		r = v
		s = az
		goto a
	}
	goto s
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM
	if w == 0 {
		goto O
	}
	aB = 82
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	switch x {
	case 0, 3:
		G = aB
		H = x
		goto f
	case 1, 2:
		aD = x
		goto P
	default:
	}
	aC = base.B2i32(x == 65533)
	if x == 65533 {
		G = aB
		H = aC
		goto f
	}
	aD = aC
P:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = bN*9 + 75
	H = aD
f:
	I = G
	g = w
	ab = H
	goto u
O:
	G = 74
	H = i
	goto f
v:
	J = 0
	bP = m.G1
	if bP == 2 {
		goto Q
	}
	L = J
	ac = I
	aE = J
	aF = J
R:
	bY = m.G1
	if bY == 2 {
		goto S
	}
	aG = J
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	ad = aE
	ae = aF
V:
	b8 = m.G1
	aH = 0
	if base.B2i32(b8 == aH)|base.B2i32(aG == aH) != 0 {
		goto W
	}
	aI = L
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = 1
	cl = m.G1
	if cl == aK {
		o = I
		p = g
		q = ab
		r = v
		s = aK
		goto a
	}
	y = aJ
	goto w
Q:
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
	L = bU
	ac = bV
	aE = bX
	aF = bW
	goto R
Z:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ad
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aJ = 0
	goto g
S:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto T
U:
	b6 = *(*int32)(unsafe.Add(a, _consts[9]))
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = b7
	ae = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn5801(m, ad, L, ac, ae)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Z
	}
	aI = b9
	goto X
Y:
	aJ = aI
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	aL = y + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if cn&32 != 0 {
		goto aa
	}
	aM = aL
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = cr * 9
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	c = aM
	af = aN
	O = cq
	goto y
aa:
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = co
	goto ab
z:
	ag = 0
	ct = m.G1
	if ct == 2 {
		goto ac
	}
	h = c
	P = O
	ah = 16914465
	Q = d
	aO = ag
	aP = ag
ad:
	cE = m.G1
	if cE == 2 {
		goto ae
	}
	aQ = ag
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	R = aO
	e = aP
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	aj = P
	ak = R
aj:
	cP = m.G1
	aV = 0
	if base.B2i32(cP == aV)|base.B2i32(aQ == aV) != 0 {
		goto ak
	}
	al = ak
al:
	cS = m.G1
	if cS == 0 {
		goto am
	}
an:
	am = al
h:
	cV = m.G1
	if cV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		o = c
		p = g
		q = af
		r = O
		s = 2
		goto a
	}
	aX = aW
	goto A
ac:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = cy
	P = cz
	ah = cA
	Q = cB
	aO = cD
	aP = cC
	goto ad
ap:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	aW = 0
	goto i
ae:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aQ = cK
	goto af
ag:
	cM = m.G0
	aR = cM - 32
	m.G0 = aR
	R = base.B2i32(h == 0)
	e = aR
	goto ah
ai:
	if R == 0 {
		goto aq
	}
	aT = R
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	cO = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3407
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aU
	if h != 0 {
		goto as
	}
	ai = aU
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	aj = e + 4
	ak = aT
	goto aj
aq:
	aS = -1
	if P <= 0 {
		am = aS
		goto h
	}
	aT = aS
	goto ar
as:
	ai = P - 1
	goto at
ak:
	m.StepsLeft = b - 1
	cQ = Fn5717(m, aj, ah, Q)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ap
	}
	al = cQ
	goto al
am:
	if h == 0 {
		am = al
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(cU)
	goto an
ao:
	m.G0 = e + 32
	aW = am
	goto i
B:
	if c&3 == 0 {
		l = c
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c7 == 0 {
		goto au
	}
	S = c + 1
	if S&3 == 0 {
		l = S
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c8 == 0 {
		z = S
		goto c
	}
	T = c + 2
	if T&3 == 0 {
		l = T
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c9 == 0 {
		z = T
		goto c
	}
	aY = 3
	U = c + aY
	if U&aY == 0 {
		l = U
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if da == 0 {
		z = U
		goto c
	}
	an = c + 4
	if an&3 != 0 {
		z = an
		goto c
	}
	l = an
b:
	aZ = l - 5
	a0 = l - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ao = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ao
		goto av
	}
	a5 = a2
	ap = ao
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if db != 0 {
		a5 = a7
		ap = ap + a6
		goto aw
	}
	z = a7
c:
	aq = z - c
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	A = dd - aq
	B = aq + c
	goto C
au:
	aq = 0
	goto ax
D:
	a8 = 0
	m.StepsLeft = b - 1
	Fn520(m, g, B, A, a8, a8)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = c
		p = g
		q = A
		r = B
		s = 3
		goto a
	}
	goto E
F:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c&3 == 0 {
		n = c
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto ay
	}
	V = c + 1
	if V&3 == 0 {
		n = V
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dj == 0 {
		C = V
		goto e
	}
	W = c + 2
	if W&3 == 0 {
		n = W
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dk == 0 {
		C = W
		goto e
	}
	a9 = 3
	X = c + a9
	if X&a9 == 0 {
		n = X
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dl == 0 {
		C = X
		goto e
	}
	ar = c + 4
	if ar&3 != 0 {
		C = ar
		goto e
	}
	n = ar
d:
	ba = n - 5
	bb = n - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 4
	bd = ba + bc
	as = bb + bc
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = -2139062144
	if (16843008-be|be)&bf == bf {
		ba = bd
		bb = as
		goto az
	}
	bg = bd
	at = as
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	bi = bg + bh
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dm != 0 {
		bg = bi
		at = at + bh
		goto aA
	}
	C = bi
e:
	bj = C - c
aB:
	Y = bj
	Z = dh
	goto G
ay:
	bj = 0
	goto aB
H:
	m.StepsLeft = b - 1
	do = Fn5802(m, Z, Y)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = Y
		p = Z
		q = A
		r = B
		s = 4
		goto a
	}
	bk = do
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.G0 = d + 32
	m.StepsLeft = b
	return dr
L:
	bo = 1
	m.StepsLeft = b - 1
	Fn6875(m, au, 0, bo)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bo {
		o = au
		p = bl
		q = bm
		r = bn
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, T, x, y, z int32
	var g, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, n, c, o, aX, U int32
	var A, aY, aZ, a0, a1, a2, V, a3, a4, p, W, a5, a6, a7, a8, a9 int32
	var ba, bb, X, bc, Y, e, Z, bd, be, bf, aa, bg, bh, B, bi, ab int32
	var bj, bk, bl, bm, bn, bo, bp, ac, bq, br, bs, ad, bt, ae, bu, C int32
	var af, bv, bw, ag, ah, d, q, h, bx, r, by, s, bz, bA, bB, bC int32
	var bD, t, bE, bF, bG, bH, u, D, ai, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, ak, bP, bQ, bR, E, F, bS, al, bT, bU, am, bV, bW, bX, bY int32
	var bZ, b0, b1, v, b2, b3, b4, an, ao, b5, i, b6, ap, b7, b8, G int32
	var aq, ar, H, I, w, as, at, au, av, b9, J, ca, aw, cb, ax, cc int32
	var ay, az, K, aA, aB, cd, ce, aC, aD, cf, cg, L, ch, ci, cj, N int32
	var O, P, Q, R, S, ck, cl, cm, cn, co, cp, j, cq, cr, cs int32
	k = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	T = l0
	x = l1
	y = k
	z = k
	g = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	l = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	c = T
	o = x
k:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(l == U) != 0 {
		goto l
	}
	ae = o
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	d = ae
	q = y
	h = z
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	r = q
q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	i = g
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	aC = r
	aD = i
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	L = c
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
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
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = aJ
	x = aN
	y = aK
	z = aL
	g = aM
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = S
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	l = aU
	goto i
j:
	aW = m.G0
	n = aW - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	c = n
	o = n + 12
	goto k
l:
	A = 0
	aY = m.G1
	if aY == 2 {
		goto A
	}
	p = o
	W = A
B:
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	X = A
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	e = W
	Z = A
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
H:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(X == aa) != 0 {
		goto I
	}
	B = e
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
L:
	ab = B
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		N = c
		O = o
		P = y
		Q = z
		R = g
		S = 0
		goto a
	}
	ae = ad
	goto m
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = a3
	W = a4
	goto B
O:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	ad = 0
	goto b
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Y
	Z = base.B2i32(Y == 0)
	goto F
G:
	if Z != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&31 == 5 {
		ab = e
		goto M
	}
c:
	goto H
I:
	m.StepsLeft = b - 1
	bg = Fn4368(m, e, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto O
	}
	B = bg
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto L
N:
	ad = ab
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = C + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bv&32 != 0 {
		goto P
	}
	ag = af
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = ah
	q = base.B2i32(1073741824 <= uint32(ah))
	h = ag
	goto o
P:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bw
	goto Q
p:
	if q != 0 {
		aC = q
		aD = g
		goto u
	}
	r = d << 1
	goto q
r:
	s = 0
	bz = m.G1
	if bz == 2 {
		goto R
	}
	u = s
	D = r
	ai = s
	aj = s
S:
	bI = m.G1
	if bI == 2 {
		goto T
	}
	ak = s
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	E = ai
	F = aj
W:
	bS = m.G1
	al = 0
	if base.B2i32(bS == al)|base.B2i32(ak == al) != 0 {
		goto X
	}
	am = u
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	b5 = m.G1
	if b5 == ao {
		N = c
		O = d
		P = r
		Q = h
		R = g
		S = ao
		goto a
	}
	i = an
	goto s
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bE
	D = bF
	ai = bH
	aj = bG
	goto S
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	an = 0
	goto d
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto U
V:
	bQ = *(*int32)(unsafe.Add(a, _consts[11]))
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bR
	F = bQ
	goto W
X:
	m.StepsLeft = b - 1
	bT = Fn5801(m, E, u, D, F)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	am = bT
	goto Y
Z:
	an = am
	goto d
t:
	ap = i + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b7&32 != 0 {
		goto ab
	}
	G = ap
ac:
	if d == 0 {
		goto e
	}
	aq = 0
	if d != 1 {
		goto ad
	}
	K = aq
ae:
	aA = G + K<<1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ce)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return i
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = b8
	goto ac
ad:
	ar = 1
	H = aq
	I = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = G + I
	as = 1
	at = H + h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au&av)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(w+as))) = uint8(b9)
	J = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(J)%32)))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ca)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aw&av)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(cb)
	ax = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(J)%32)))+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(w+ax))) = uint8(cc)
	ay = H + ax
	az = I + J
	if d<<(uint(ar)%32)&2147483644 != az {
		H = ay
		I = az
		goto af
	}
	if d&ar == 0 {
		goto e
	}
	K = ay
	goto ae
v:
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	L = cg
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, L, 16843417, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		N = L
		O = d
		P = aC
		Q = h
		R = aD
		S = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, c int32
	var h, R, S, x, al, am, y, a0, a1, a2, a3, a4, a5, a6, g, a7 int32
	var a8, an, d, i, a9, ba, ao, ap, T, j, k, bb, D, U, V, bc int32
	var aq, bd, be, ar, bf, as, bg, l, bh, E, F, bi, W, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, X, Y, Z, G, at, au, bu int32
	var bv, bw, bx, by, bz, bA, av, bB, bC, aa, aw, ab, ac, bD, ax, bE int32
	var bF, ay, bG, bH, bI, bJ, bK, bL, bM, o, bN, bO, bP, az, aA, bQ int32
	var ad, bR, p, z, A, B, bS, bT, bU, ae, H, I, J, bV, bW, C int32
	var bX, aB, bY, bZ, b0, b1, b2, af, b3, b4, b5, K, L, aC, b6, b7 int32
	var b8, b9, ca, cb, cc, aD, cd, ce, N, cf, cg, O, ch, aE, ci, cj int32
	var ag, ck, aF, cl, cm, cn, co, cp, cq, cr, ah, cs, ct, cu, aG, cv int32
	var P, cw, cx, cy, cz, cA, cB, aH, cC, cD, Q, ai, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, aI, aj, aJ, cM, cN, aK, cO, cP, cQ, cR, cS, cT int32
	var cU, aL, cV, cW, cX, aM, cY, ak, cZ, c0, c1, q, r, s, t, u int32
	var v, c2, c3, c4, c5, c6, c7, f, c8, c9, da int32
	w = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	c = l0
	h = l1
	R = l2
	S = l3
	x = w
	al = w
	am = w
	y = w
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = w
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	d = al
	i = am
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	T = x
	j = i
	k = y
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	V = T
o:
	bc = m.G1
	aq = 0
	if base.B2i32(bc == aq)|base.B2i32(g == aq) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	ar = V
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	E = c
	F = ar
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ad = E
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	p = ad
	z = F
	A = j
	B = k
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	ae = p
	H = z
	I = A
	J = B
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	C = h
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	P = ae
F:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	ak = P
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aS
	h = aZ
	R = aT
	S = aU
	x = aV
	al = aW
	am = aX
	y = aY
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = v
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	an = a8 - 32
	m.G0 = an
	d = an
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	if c&3 != 0 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 12 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = ao & -2
	T = ap
	j = ap
	k = ao
	goto m
n:
	D = T
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17178840 {
		ar = D
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if U != 0 {
		D = U
		goto L
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, j, 17178840)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = c
		r = h
		s = V
		t = j
		u = k
		v = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = c + 20
	if k&1 == 0 {
		goto M
	}
	l = as
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+248))
	if bh != 0 {
		ae = c
		H = l
		I = j
		J = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	E = d + 12
	F = l
	goto u
M:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	l = bg
	goto N
v:
	W = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	X = 472
	Y = E
	Z = 473
	G = F
	at = W
	au = W
P:
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	av = W
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	ab = at
	ac = au
T:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(av == ax) != 0 {
		goto U
	}
	ay = G
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	bQ = m.G1
	if bQ == aA {
		q = E
		r = h
		s = F
		t = j
		u = k
		v = aA
		goto a
	}
	ad = az
	goto w
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	X = bo
	Y = bp
	Z = bq
	G = br
	at = bt
	au = bs
	goto P
X:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	az = 0
	goto c
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = bA
	goto R
S:
	bC = m.G0
	aa = bC - 16
	m.G0 = aa
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	ab = aw
	ac = aa
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn2425(m, ab, X, Y, Z, G)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto X
	}
	ay = bE
	goto V
W:
	m.G0 = ac + 16
	az = ay
	goto c
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return ad
y:
	m.StepsLeft = b - 1
	Fn2296(m, p, 16817882)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = p
		r = h
		s = z
		t = A
		u = B
		v = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bW = *(*int32)(unsafe.Add(a, _consts[13]))
	C = bW
	goto D
E:
	aB = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	K = 18624956
	L = 16826555
	aC = aB
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aD = aB
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	N = aC
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	O = N
af:
	ch = m.G1
	aE = 0
	if base.B2i32(ch == aE)|base.B2i32(aD == aE) != 0 {
		goto ag
	}
	ag = O
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
aj:
	aF = ag
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = m.G1
	if cv == 1 {
		q = ae
		r = C
		s = H
		t = I
		u = J
		v = 3
		goto a
	}
	P = aG
	goto F
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	K = b3
	L = b4
	aC = b5
	goto Z
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	aG = 0
	goto d
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aD = cc
	goto ab
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	N = ce
	goto ad
ae:
	if N != 0 {
		aF = N
		goto ak
	}
	m.StepsLeft = b - 1
	cg = Fn8120(m, L)
	a = m.M
	b = m.StepsLeft
	O = cg
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn6212(m, L, O)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto am
	}
	ag = ci
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = ag
	goto aj
al:
	aG = aF
	goto d
G:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	Q = C
	ai = P
ao:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	aI = 0
aq:
	if base.B2i32(cE == 0)|base.B2i32(aI == 0) != 0 {
		goto ar
	}
	aK = Q
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		q = P
		r = C
		s = H
		t = I
		u = J
		v = 4
		goto a
	}
	ak = aM
	goto H
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aH)))
	cD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Q = cC
	ai = cD
	goto ao
au:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ai
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aM = 0
	goto e
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aI = cL
	goto aq
ar:
	aj = 0
	aJ = 1
	m.StepsLeft = b - 1
	cM = Fn6812(m, Q, ai, aj, aJ, aj)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aJ {
		goto au
	}
	aK = cM
	goto as
at:
	aM = aK
	goto e
I:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16840251, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		q = ak
		r = C
		s = H
		t = I
		u = J
		v = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1160(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var j, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad, d int32
	var f, x, y, z, A, B, C, ae, af, ag, ah, ai, aj, ak, D, al int32
	var r, c, am, an, E, l, ao, ap, F, G, H, o, I, J, K, s int32
	var h, t, u, n, p, aq, ar, as, v, at, L, au, av, N, aw, ax int32
	var ay, b, az, aA, q, O, w, P, e, aB, aC, aD, aE, aF, aG, aH int32
	var i, aI, aJ, aK int32
	var Q int64
	j = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	f = l1
	x = j
	y = j
	z = j
	A = j
	B = j
	C = j
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	D = j
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	c = C
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	s = f
	h = r
	t = y
	u = z
	n = A
	p = B
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	v = u
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(D == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	P = c
q:
	e = P
a:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = W
	f = X
	x = Y
	y = ad
	z = Z
	A = aa
	B = ab
	C = ac
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 32
	m.StepsLeft = k
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	D = ak
	goto f
g:
	r = base.B2i32(d == 0)
	c = -2
	goto h
i:
	if r != 0 {
		e = c
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if an == 0 {
		e = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == 0 {
		e = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != d {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 31 < uint32(ap-16180) {
		e = c
		goto a
	}
	if f < 0 {
		goto t
	}
	if uint32(f) < 48 {
		goto u
	}
	G = f
v:
	H = int32(uint32(f)>>4) + 5
	o = G
w:
	I = 8
	if o != 0 {
		goto x
	}
	J = 0
y:
	if J != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+56))
	s = K
	h = l
	t = E
	u = base.B2i32(K == 0)
	n = o
	p = H
	goto j
t:
	if uint32(f) < 4294967281 {
		e = c
		goto a
	}
	F = 0
	H = F
	o = F - f
	goto w
u:
	G = f & 15
	goto v
x:
	J = base.B2i32(uint32(I) <= uint32(o-I))
	goto y
k:
	if u == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	goto b
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = as
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ar != n {
		goto B
	}
	goto A
m:
	m.StepsLeft = k - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, v, s)
	a = m.M
	k = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto s
	}
	goto n
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == N {
		e = c
		goto a
	}
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b == 0 {
		e = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != d {
		e = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(aA-16180) {
		e = c
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = -4294967295
	w = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = q
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = O & 1
	goto D
r:
	m.StepsLeft = k
	return e
}
func Fn1214(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, A, am, an, ao, ap, c, l, n, R, aq int32
	var ar, as, at, au, av, aw, f, ax, g, ay, az, S, T, I, h, e int32
	var aA, B, J, K, aB, U, aC, aD, V, aE, W, aF, i, C, j, o int32
	var aG, aH, D, aI, X, aJ, d, p, E, q, aK, aL, F, aM, Y, aN int32
	var aO, Z, aP, aa, ab, L, aQ, k, r, s, t, aR, aS, aT, ac, N int32
	var O, P, aU, aV, G, aW, aX, aY, ad, ae, af, ag, aZ, a0, Q, a1 int32
	var a2, a3, u, v, w, x, y, a4, a5, a6, a7, a8, a9, H, ba, bb int32
	var bc int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	l = z
	n = z
	R = z
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = z
g:
	ax = m.G1
	if ax != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	I = l
	h = n
	e = g
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	K = I
m:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(f == U) != 0 {
		goto n
	}
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	V = K
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	p = c
	E = V
	q = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = p
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	Z = F
y:
	aP = m.G1
	if aP != 0 {
		goto z
	}
	aa = 0
A:
	ab = Z
	L = aa
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	k = ab
	r = L
	s = q
	t = e
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ac = k
	N = r
	O = s
	P = t
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	G = ac
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	ad = G
	ae = N
	af = O
	ag = P
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Q = ad
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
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
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = am
	l = an
	n = ap
	R = ao
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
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
	f = aw
	goto g
h:
	g = R
	goto i
j:
	if g != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	if c&3 != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = S & -2
	I = T
	h = S
	e = T
	goto k
l:
	B = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17884984 {
		V = B
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if J != 0 {
		B = J
		goto S
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, e, 17884984)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = c
		v = K
		w = h
		x = e
		y = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto T
	}
	i = W
U:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C&1 == 0 {
		ac = i
		N = C
		O = h
		P = e
		goto G
	}
	if C&64 != 0 {
		ad = i
		ae = C
		af = h
		ag = e
		goto M
	}
	j = -2
	o = i + 20
	if o == 0 {
		d = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aG == 0 {
		d = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aH == 0 {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if D == 0 {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI != o {
		d = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 31 < uint32(X-16180) {
		d = j
		goto a
	}
	if X != 16193 {
		d = 0
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	d = base.B2i32(aJ == 0)
a:
	p = i
	E = 6
	q = d
	goto s
T:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	i = aF
	goto U
t:
	switch q {
	case 0:
		Z = p
		goto y
	case 1:
		ab = p
		L = E
		goto B
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+44))
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	Fn1268(m, q, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aN = m.G1
	if aN == Y {
		u = F
		v = E
		w = q
		x = e
		y = Y
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = E
	goto A
C:
	m.StepsLeft = b
	return L
D:
	m.StepsLeft = b - 1
	Fn2296(m, k, 16834021)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = k
		v = r
		w = s
		x = t
		y = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	G = aV
	goto I
J:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16780489, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = G
		v = N
		w = O
		x = P
		y = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn2269(m, Q, 16798255, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = Q
		v = ae
		w = af
		x = ag
		y = 4
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1266(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, aR, aS, aT, aU, aV, B, aW, aX, aY, af, C, g, aZ, a0, a1 int32
	var a2, a3, a4, a5, e, a6, a7, p, b, q, a8, ag, D, a9, ba, bb int32
	var bc, bd, ah, be, bf, r, ai, bg, bh, bi, bj, bk, bl, bm, aj, bn int32
	var ak, f, al, bo, bp, bq, am, br, bs, E, bt, an, bu, bv, bw, bx int32
	var by, bz, bA, ao, bB, bC, bD, ap, bE, F, bF, bG, G, bH, bI, bJ int32
	var bK, bL, aq, bM, bN, ar, H, bO, bP, bQ, bR, bS, bT, bU, as, bV int32
	var bW, I, bX, at, bY, bZ, s, b0, au, b1, b2, J, K, b3, b4, b5 int32
	var b6, b7, b8, av, b9, ca, cb, aw, ax, cc, L, cd, ay, N, ce, O int32
	var cf, cg, ch, ci, cj, az, ck, cl, aA, aB, cm, cn, co, cp, cq, cr int32
	var cs, aC, ct, cu, t, cv, P, aD, cw, cx, Q, R, u, cy, aE, cz int32
	var cA, S, cB, aF, cC, cD, aG, v, cE, cF, cG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, T, cO, U, cP, w, cQ, cR, cS, o, cT, x, cU, cV int32
	var y, cW, cX, cY, d, cZ, c0, c1, aI, V, c2, W, c3, c4, c5, c6 int32
	var c7, h, c8, c9, da, db, dc, dd, X, Y, Z, z, aJ, aK, de, df int32
	var dg, dh, di, dj, dk, aL, dl, dm, aa, aM, ab, ac, dn, aN, do, dp int32
	var aO, dq, dr, ds, dt, du, dv, dw, i, dx, dy, dz, aP, dA, aQ, dB int32
	var j, k, l, n, dC, dD, dE, dF, dG, dH, ad, dI, dJ, dK int32
	var A int64
	ae = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	af = l0
	C = l1
	g = ae
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = ae
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	b = af
	q = C
m:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(e == ag) != 0 {
		goto n
	}
	F = q
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	L = F
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	N = L
u:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	U = N
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	w = U
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	o = w
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	x = base.B2i32(o == 0)
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	y = b
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	d = y
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	V = o
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aQ = V
M:
	dB = m.G1
	if dB == 0 {
		goto N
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
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = aW
	C = aY
	g = aX
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	m.StepsLeft = c
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto k
l:
	a7 = m.G0
	p = a7 - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = C
	b = p
	q = p + 156
	goto m
n:
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	r = q
	ai = D
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	aj = D
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	f = ai
	al = D
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
V:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(aj == am) != 0 {
		goto W
	}
	E = f
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
Z:
	an = E
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		j = b
		k = q
		l = g
		n = 0
		goto a
	}
	F = ap
	goto o
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = be
	ai = bf
	goto P
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ap = 0
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = bm
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	f = ak
	al = base.B2i32(ak == 0)
	goto T
U:
	if al != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&31 == 5 {
		an = f
		goto aa
	}
e:
	goto V
W:
	m.StepsLeft = c - 1
	br = Fn4368(m, f, 5, 16845228, 3377)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ac
	}
	E = br
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	goto Z
ab:
	ap = an
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 2
	goto q
r:
	G = 0
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	ar = G
	H = G
ae:
	bO = m.G1
	if bO == 2 {
		goto af
	}
	as = G
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	I = ar
ai:
	bX = m.G1
	at = 0
	if base.B2i32(bX == at)|base.B2i32(as == at) != 0 {
		goto aj
	}
	s = H
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	cc = m.G1
	if cc == ax {
		j = b
		k = F
		l = g
		n = ax
		goto a
	}
	L = aw
	goto s
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bM
	H = bN
	goto ae
am:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = H
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aw = 0
	goto f
af:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	as = bU
	goto ag
ah:
	bW = *(*int32)(unsafe.Add(a, _consts[17]))
	I = bW
	goto ai
aj:
	m.StepsLeft = c - 1
	bY = Fn2749(m, I, 24, 18005248)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto am
	}
	s = bY
	goto ak
al:
	au = s + 20
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if b1&1 == 0 {
		goto an
	}
	J = au
ao:
	K = J + 16
	*(*int32)(unsafe.Add(a, uint32(J+20))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	aw = s
	goto f
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	J = b2
	goto ao
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 848
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 849
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 17885060
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 862
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	N = ay
	goto u
v:
	O = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aA = O
	aB = O
aq:
	cm = m.G1
	if cm == 2 {
		goto ar
	}
	aC = O
as:
	ct = m.G1
	if ct == 0 {
		goto at
	}
	t = aB
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	R = aA
	u = t
aw:
	cy = m.G1
	aE = 0
	if base.B2i32(cy == aE)|base.B2i32(aC == aE) != 0 {
		goto ax
	}
	S = R
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	aG = u
aA:
	v = aG
b:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cO = m.G1
	if cO == 1 {
		j = b
		k = N
		l = g
		n = 2
		goto a
	}
	U = T
	goto w
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = cl
	aB = ck
	goto aq
aC:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = u
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	T = 0
	goto c
ar:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto as
at:
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	t = cu
	goto au
av:
	if t != 0 {
		v = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(0 <= P) {
		R = P
		u = 0
		goto aw
	}
	aD = P & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
	if aD < cw {
		goto aD
	}
	Q = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[18])) = Q
	T = Q
	goto c
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[21])))
	Q = cx
	goto aE
ax:
	m.StepsLeft = c - 1
	cz = Fn1889(m)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aC
	}
	S = cz
	goto ay
az:
	if S < 0 {
		v = u
		goto b
	}
	aF = S & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[20]))
	if cC <= aF {
		v = 0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[21])))
	aG = cD
	goto aA
aB:
	T = v
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	w = b + 20
	goto y
z:
	m.StepsLeft = c - 1
	cR = Fn1161(m, w, -15)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = b
		k = w
		l = g
		n = 3
		goto a
	}
	o = cR
	goto A
B:
	x = g
	goto C
D:
	if x != 0 {
		d = b
		goto I
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = cV
	goto E
F:
	m.StepsLeft = c - 1
	Fn1268(m, o, y)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = y
		k = o
		l = x
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 10
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = c1 | 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	V = aI
	goto K
L:
	W = 0
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	X = 863
	Y = d
	Z = 861
	z = d
	aJ = W
	aK = W
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	aL = W
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	ab = aJ
	ac = aK
aK:
	dn = m.G1
	aN = 0
	if base.B2i32(dn == aN)|base.B2i32(aL == aN) != 0 {
		goto aL
	}
	aO = z
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		j = d
		k = V
		l = x
		n = 5
		goto a
	}
	aQ = aP
	goto M
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	X = c8
	Y = c9
	Z = da
	z = db
	aJ = dd
	aK = dc
	goto aG
aO:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	aP = 0
	goto g
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aL = dk
	goto aI
aJ:
	dm = m.G0
	aa = dm - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	ab = aM
	ac = aa
	goto aK
aL:
	m.StepsLeft = c - 1
	do = Fn2425(m, ab, X, Y, Z, z)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aO
	}
	aO = do
	goto aM
aN:
	m.G0 = ac + 16
	aP = aO
	goto g
N:
	m.G0 = d + 160
	m.StepsLeft = c
	return aQ
}
func Fn1400(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, au, av, aw, ax, ay, i, az, aA, aB, aC, aD, b, f, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, W, H, aN, I, p int32
	var k, d, g, X, aO, aP, J, q, K, e, r, Y, Z, L, aQ, aa int32
	var aR, aS, ab, aT, aU, aV, ac, aW, ad, aX, aY, aZ, ae, s, N, t int32
	var af, u, O, a0, ag, ah, ai, aj, ak, v, w, l, x, a1, n, y int32
	var z, A, a2, a3, a4, al, am, an, P, a5, ao, a6, a7, a8, a9, ba int32
	var ap, bb, bc, Q, aq, bd, be, bf, bg, bh, bi, bj, ar, bk, bl, B int32
	var bm, R, S, bn, as, bo, bp, bq, br, bs, bt, bu, bv, at, bw, bx int32
	var by, bz, bA, C, D, E, F, G, bB, bC, bD, bE, bF, bG, o, bH int32
	var bI, bJ int32
	h = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	b = l0
	f = l1
	T = h
	U = h
	V = h
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	j = h
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	p = h
	k = T
	d = U
	g = V
	X = h
i:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto j
	}
	if X != 0 {
		v = b
		w = f
		l = k
		x = d
		goto b
	}
	if f < 0 {
		goto k
	}
	q = f
l:
	if b == 0 {
		n = b
		y = q
		z = k
		A = d
		goto c
	}
	K = p&2048 | b&3
	if K != 0 {
		n = b
		y = q
		z = K
		A = d
		goto c
	}
	e = q
	r = K
	Y = base.B2i32(p&16415 != 16389)
m:
	if Y != 0 {
		goto n
	}
	Z = 1
o:
	L = 0
	aQ = m.G1
	if base.B2i32(aQ == L)|base.B2i32(j == L) != 0 {
		goto p
	}
	aa = L
q:
	if aa != 0 {
		goto r
	}
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	ah = b
	ai = e
	aj = r
	ak = d
w:
	v = ah
	w = ai
	l = aj
	x = ak
b:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	n = v
	y = w
	z = l
	A = x
c:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	al = n
	am = y
	an = z
	P = A
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = az
	f = aA
	T = aD
	U = aB
	V = aC
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = G
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto g
h:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&8192 != 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = aN
G:
	p = H
	k = 2
	d = I
	g = W
	X = base.B2i32(I <= f)
	goto i
F:
	I = int32(uint32(H)>>15) & 127
	goto G
j:
	e = f
	r = k
	Y = p
	goto m
k:
	J = f + d
	if J < 0 {
		v = b
		w = J
		l = k
		x = d
		goto b
	}
	q = J
	goto l
n:
	Z = aO
	goto o
p:
	aa = Z
	goto q
r:
	m.StepsLeft = c - 1
	Fn5838(m, b)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = b
		D = e
		E = r
		F = d
		G = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn1334(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		C = b
		D = e
		E = r
		F = d
		G = ab
		goto a
	}
	goto u
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aV&32 != 0 {
		goto H
	}
	ad = b + 20
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ
	s = aY
I:
	N = e ^ -1 + d
	if 1073741824 <= uint32(N) {
		al = b
		am = e
		an = s
		P = N
		goto B
	}
	t = N << 2
	if t != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&8192 != 0 {
		goto L
	}
	O = b + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	ah = O
	ai = ag
	aj = s
	ak = t
	goto w
H:
	ac = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	ae = ac
	s = aW
	goto I
J:
	af = ae + e<<2
	base.MemoryCopy(m, af, af+4, t)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = u&4161536 - 32768 | u&-4161537
	v = b
	w = u
	l = s
	x = t
	goto b
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return l
y:
	m.StepsLeft = c - 1
	Fn2379(m, n)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		C = n
		D = y
		E = z
		F = A
		G = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ao = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	Q = 4
	aq = ao
N:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	ar = ao
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	R = Q
	S = aq
R:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(ar == as) != 0 {
		goto S
	}
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 1 {
		C = al
		D = am
		E = an
		F = P
		G = 3
		goto a
	}
	goto D
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Q = bb
	aq = bc
	goto N
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto V
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ar = bj
	goto P
Q:
	bl = m.G0
	B = bl - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	R = bm
	S = B
	goto R
S:
	m.StepsLeft = c - 1
	Fn2269(m, R, 16928276, S)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, c, h int32
	var d, t, ax, ay, o, bq, br, bs, bt, bu, bv, bw, p, bx, az, u int32
	var v, by, bz, aA, bA, aB, U, aC, bB, bC, w, e, bD, bE, V, aD int32
	var bF, aE, bG, bH, x, aF, aG, aH, bI, aI, aJ, y, W, bJ, aK, X int32
	var bK, bL, bM, bN, bO, i, bP, bQ, bR, bS, bT, bU, z, Y, Z, aa int32
	var ab, aL, bV, bW, bX, bY, bZ, b0, b1, aM, b2, b3, ac, b4, aN, b5 int32
	var b6, aO, b7, b8, b9, ca, cb, cc, cd, j, ce, cf, cg, aP, ch, ad int32
	var ci, aQ, aR, ae, cj, af, ck, ag, ah, A, ai, cl, k, q, aj, aS int32
	var ak, cm, cn, aT, aU, aV, co, l, r, al, cp, cq, aW, cr, B, cs int32
	var C, ct, s, D, aX, aY, aZ, a0, a1, E, F, G, cu, H, a2, am int32
	var an, cv, ao, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, J, ap, aq int32
	var ar, cF, cG, cH, cI, cJ, cK, cL, cM, a3, a4, cN, cO, a5, cP, cQ int32
	var cR, cS, cT, cU, cV, K, cW, cX, cY, a6, cZ, a7, as, L, at, au int32
	var av, c0, aw, a8, a9, ba, bb, bc, c1, bd, c2, c3, N, O, P, Q int32
	var R, S, T, c4, c5, c6, c7, c8, c9, g, da, db, dc int32
	n = 0
	be = m.G1
	if be == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	t = n
	ax = n
	ay = n
	o = n
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	p = n
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	u = ax
	v = ay
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	w = u
	e = v
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	y = t
	W = w
n:
	bJ = m.G1
	aK = 0
	if base.B2i32(bJ == aK)|base.B2i32(p == aK) != 0 {
		goto o
	}
	ad = c
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aQ = ad
	aR = y
	ae = W
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	ah = aQ
	A = h
	ai = aR
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	k = ae
	q = o
v:
	aj = ah
	aS = A
	ak = ai
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto x
	}
	l = aj
	r = aS
	al = ak
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
	B = al
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	aX = l
	aY = r
	aZ = B
C:
	a0 = aX
	a1 = aY
	E = aZ
	F = k
	G = q
D:
	cu = m.G1
	if cu == 0 {
		goto E
	}
	am = a0
	an = a1
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	a7 = an
H:
	as = am
	L = a7
	at = E
	au = F
	av = G
b:
	c0 = m.G1
	if c0 == 0 {
		goto I
	}
	aw = as
	a8 = L
	a9 = at
	ba = au
	bb = e
	bc = av
J:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bj
	h = bp
	d = bk
	t = bl
	ax = bm
	ay = bn
	o = bo
	goto f
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = T
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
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
	p = bw
	goto h
i:
	az = 2
	u = base.B2i32(uint32(az) <= uint32(c))
	v = az
	goto j
k:
	if u != 0 {
		aw = c
		a8 = h
		a9 = t
		ba = u
		bb = v
		bc = o
		goto J
	}
	if c != 0 {
		goto N
	}
	aA = v
O:
	bA = m.G0
	aB = 16
	U = bA - aB
	m.G0 = U
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aC
	bB = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	bC = Fn6862(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aB
	w = base.B2i32(bC != 0)
	e = aA
	goto l
N:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = bz
	goto O
m:
	if w != 0 {
		aQ = c
		aR = t
		ae = w
		goto r
	}
	bE = m.G0
	V = bE - 16
	m.G0 = V
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aD
	bF = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	aE = Fn6879(m, bF)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto P
	}
	x = 0
Q:
	m.G0 = V + 16
	aF = 0
	aG = base.B2i32(x&1 == aF)
	if aG == aF {
		goto R
	}
	m.StepsLeft = b - 1
	bI = Fn6218(m, x)
	a = m.M
	b = m.StepsLeft
	aI = aG
	aJ = bI
S:
	y = aJ
	W = aI
	goto n
P:
	bG = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	x = bH
	goto Q
R:
	aH = x << 8
	aI = aH
	aJ = aH | 14
	goto S
o:
	X = 0
	bK = m.G1
	if bK == 2 {
		goto T
	}
	z = d
	Y = y
	Z = c
	aa = h
	ab = X
	aL = X
U:
	bV = m.G1
	if bV == 2 {
		goto V
	}
	aM = X
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	ac = aL
Y:
	b4 = m.G1
	aN = 0
	if base.B2i32(b4 == aN)|base.B2i32(aM == aN) != 0 {
		goto Z
	}
	aO = z
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		N = c
		O = h
		P = y
		Q = W
		R = e
		S = o
		T = 0
		goto a
	}
	ad = aP
	goto p
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = bP
	Y = bQ
	Z = bR
	aa = bS
	ab = bT
	aL = bU
	goto U
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	aP = 0
	goto c
V:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aM = b1
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	ac = b3
	goto Y
Z:
	m.StepsLeft = b - 1
	b5 = Fn2118(m, z, Y, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aO = b5
	goto aa
ab:
	aP = aO
	goto c
q:
	m.StepsLeft = b
	return ad
s:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&8192 != 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = ck
ae:
	ah = ag
	A = base.B2i32(ag == 0)
	ai = af
	goto t
ad:
	ag = int32(uint32(af)>>15) & 127
	goto ae
u:
	if A != 0 {
		a0 = ah
		a1 = A
		E = ai
		F = ae
		G = o
		goto D
	}
	k = d + 12
	q = d + 20
	goto v
x:
	if ak&8192 != 0 {
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = cn
ag:
	aU = aj - 1
	aV = aU << 2
	co = *(*int32)(unsafe.Add(a, uint32(aT+aV)))
	l = aU
	r = co
	al = aV
	goto y
af:
	aT = k
	goto ag
z:
	m.StepsLeft = b - 1
	cq = Fn7050(m, r)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cr = m.G1
	if cr == aW {
		N = l
		O = r
		P = al
		Q = k
		R = e
		S = q
		T = aW
		goto a
	}
	B = cq
	goto A
B:
	if B&-3 != 0 {
		as = l
		L = r
		at = B
		au = k
		av = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	s = ct
ai:
	if l < s {
		goto aj
	}
	D = s
ak:
	if D != 0 {
		aj = D
		aS = s
		ak = C
		goto w
	}
	aX = D
	aY = s
	aZ = C
	goto C
ah:
	s = int32(uint32(C)>>15) & 127
	goto ai
aj:
	D = l
	goto ak
E:
	H = 2
	a2 = base.B2i32(e == H)
	if e == H {
		as = a2
		L = H
		at = E
		au = F
		av = G
		goto b
	}
	am = a2
	an = H
	goto F
G:
	ao = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	J = e
	ap = 3569
	aq = ao
	ar = ao
am:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto an
	}
	a3 = ao
ao:
	if base.B2i32(cF == 0)|base.B2i32(a3 == 0) != 0 {
		goto ap
	}
	a5 = J
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cZ = m.G1
	if cZ == 1 {
		N = am
		O = an
		P = E
		Q = F
		R = e
		S = G
		T = 2
		goto a
	}
	a7 = a6
	goto H
al:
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
	J = cB
	ap = cC
	aq = cD
	ar = cE
	goto am
as:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	a6 = 0
	goto d
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto ao
ap:
	a4 = 1
	m.StepsLeft = b - 1
	cN = Fn6923(m, J, ap, aq, ar, a4)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a4 {
		goto as
	}
	a5 = cN
	goto aq
ar:
	a6 = a5
	goto d
I:
	m.StepsLeft = b
	return L
K:
	bd = 1
	m.StepsLeft = b - 1
	Fn6875(m, aw, 0, bd)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == bd {
		N = aw
		O = a8
		P = a9
		Q = ba
		R = bb
		S = bc
		T = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, a6, a7, a8, a9, ba, x, bb, bc, bd, be, j, e, ai, aj, bf int32
	var bg, bh, bi, bj, bk, bl, k, bm, N, ak, bn, bo, al, bp, l, am int32
	var an, ao, bq, ap, y, f, z, br, aq, bs, ar, A, bt, bu, bv, bw int32
	var bx, B, by, bz, bA, as, at, au, bB, bC, bD, bE, bF, bG, bH, O int32
	var bI, bJ, P, av, bK, C, D, Q, bL, aw, bM, bN, c, bO, R, bP int32
	var bQ, bR, ax, bS, bT, ay, az, aA, bU, bV, bW, bX, bY, bZ, E, b0 int32
	var b1, b2, aB, b3, S, b4, d, b5, F, b6, b7, b8, aC, b9, aD, g int32
	var ca, T, n, cb, G, cc, aE, aF, cd, U, ce, cf, cg, ch, ci, V int32
	var cj, ck, cl, o, aG, aH, cm, cn, co, cp, cq, cr, cs, aI, ct, aJ int32
	var cu, H, I, cv, aK, W, cw, cx, h, cy, X, aL, cz, aM, aN, cA int32
	var cB, cC, cD, cE, cF, Y, cG, cH, cI, aO, cJ, aP, aQ, p, cK, aR int32
	var cL, Z, q, aS, cM, aT, cN, aa, cO, cP, cQ, cR, cS, ab, cT, cU int32
	var cV, r, aU, aV, cW, cX, cY, cZ, c0, c1, c2, aW, c3, aX, c4, J int32
	var K, c5, aY, ac, c6, c7, i, c8, ad, aZ, c9, a0, a1, da, db, dc int32
	var dd, de, df, ae, dg, dh, di, a2, dj, a3, af, dk, dl, dm, a4, a5 int32
	var dn, s, t, u, v, w, do, dp, dq, dr, ds, dt, L, du, dv, dw int32
	var dx, ag float64
	ah = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	j = l0
	e = l1
	ai = l2
	aj = ah
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	k = ah
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	y = e
	f = ai
	z = aj
m:
	br = m.G1
	if y != 0 {
		goto n
	}
	aq = 1
o:
	if aq != 0 {
		goto p
	}
	d = j
q:
	b5 = m.G1
	if b5 != 0 {
		goto r
	}
	F = base.B2i32(f&1 == 0)
s:
	b6 = m.G1
	if F|b6 != 0 {
		goto t
	}
	g = f >> 1
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	T = f
	n = z
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	G = T
y:
	cc = m.G1
	if cc|G == 0 {
		goto z
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aP = G
B:
	aQ = g
	p = aP
C:
	cK = m.G1
	if cK != 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&8192 != 0 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = cL
F:
	q = Z
	aS = base.B2i32(Z+1073741824 < 0)
G:
	cM = m.G1
	if aS|cM == 0 {
		goto H
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	a3 = q
J:
	af = a3
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
	a4 = p
M:
	a5 = a4
N:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = bb
	e = be
	ai = bc
	aj = bd
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = w
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
	goto k
l:
	N = 2
	if e == 0 {
		l = N
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&8192 == 0 {
		goto P
	}
	if ak&4161536 == 0 {
		l = N
		goto c
	}
	al = e + 12
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	l = bp
c:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = 0
	ao = base.B2i32(am&8192 == an)
	if ao == an {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ap = bq
S:
	if ap == 0 {
		goto T
	}
	y = base.B2i32(l != 2)
	f = l
	z = ao
	goto m
P:
	bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bn <= 0 {
		l = N
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+20)))
	al = bo
	goto Q
R:
	ap = int32(uint32(am)>>15) & 127
	goto S
T:
	m.StepsLeft = b
	return 1
n:
	aq = br
	goto o
p:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(k == ar) != 0 {
		goto U
	}
	S = j
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	d = S
	goto q
U:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	ag = math.Float64frombits(uint64(0x7ff0000000000000))
	as = A
	at = A
	au = A
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	O = A
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	C = as
	D = at
	Q = au
ac:
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(O == aw) != 0 {
		goto ad
	}
	c = C
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	R = D
ag:
	bP = m.G1
	if bP == 0 {
		goto ah
	}
ai:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(O == 1) != 0 {
		goto aj
	}
b:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		s = j
		t = y
		u = f
		v = z
		w = 0
		goto a
	}
	S = aB
	goto V
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	dx = *(*float64)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ag = dx
	as = bA
	at = by
	au = bz
	goto Y
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*float64)(unsafe.Add(a, uint32(E))) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = Q
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aB = 0
	goto d
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	O = bH
	goto aa
ab:
	bJ = m.G0
	P = bJ - 16
	m.G0 = P
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	C = av
	D = bK
	Q = P
	goto ac
ad:
	m.StepsLeft = b - 1
	bM = Fn2738(m, C, D, 4, 20)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		ay = C
		az = D
		aA = 0
		goto e
	}
	c = bM
	goto ae
af:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = ag
	R = base.B2i32(c == 0)
	goto ag
ah:
	if R != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bQ&8 != 0 {
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bS = m.G1
	if bS == ax {
		ay = c
		az = R
		aA = ax
		goto e
	}
	goto b
ak:
	m.G0 = Q + 16
	aB = c
	goto d
W:
	m.StepsLeft = b
	return S
r:
	F = y
	goto s
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 1) != 0 {
		goto al
	}
	aD = F
am:
	g = aD
	goto u
al:
	m.StepsLeft = b - 1
	b8 = Fn4175(m, f)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b9 = m.G1
	if b9 == aC {
		s = d
		t = F
		u = f
		v = z
		w = aC
		goto a
	}
	aD = b8
	goto am
v:
	T = 1
	n = base.B2i32(g <= 0)
	goto w
x:
	if n != 0 {
		a5 = T
		goto N
	}
	G = base.B2i32(1073741823 < uint32(g))
	goto y
z:
	aE = 1
	aF = g << (uint(aE) % 32)
	aQ = aF
	p = aF | aE
	goto C
A:
	U = 0
	ce = m.G1
	if ce == 2 {
		goto an
	}
	o = g
	aG = U
	aH = U
ao:
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	aI = U
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	H = aG
	I = aH
as:
	cv = m.G1
	aK = 0
	if base.B2i32(cv == aK)|base.B2i32(aI == aK) != 0 {
		goto at
	}
	h = H
au:
	cy = m.G1
	if cy == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		s = d
		t = g
		u = G
		v = n
		w = 2
		goto a
	}
	aP = aO
	goto B
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	o = cj
	aG = ck
	aH = cl
	goto ao
aw:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aO = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aI = cs
	goto aq
ar:
	aJ = o >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[23]))
	H = cu
	I = aJ ^ o - aJ
	goto as
at:
	W = 1
	m.StepsLeft = b - 1
	cw = Fn1529(m, H, W, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == W {
		goto aw
	}
	h = cw
	goto au
av:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&16384 != 0 {
		goto ax
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	aM = X
	aN = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aN
	if o < 0 {
		goto az
	}
aA:
	aO = h
	goto f
ax:
	aL = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	aM = aL
	aN = I
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(h))) = aM & -8193
	goto aA
D:
	q = aQ
	aS = d
	goto G
E:
	Z = int32(uint32(aR)>>15) & 127
	goto F
H:
	aT = 1
	af = q<<(uint(aT)%32) | aT
	goto K
I:
	aa = 0
	cO = m.G1
	if cO == 2 {
		goto aB
	}
	r = q
	aU = aa
	aV = aa
aC:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aW = aa
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	J = aU
	K = aV
aG:
	c5 = m.G1
	aY = 0
	if base.B2i32(c5 == aY)|base.B2i32(aW == aY) != 0 {
		goto aH
	}
	i = J
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		s = d
		t = q
		u = p
		v = n
		w = 3
		goto a
	}
	a3 = a2
	goto J
aB:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	r = cT
	aU = cU
	aV = cV
	goto aC
aK:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = K
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	a2 = 0
	goto g
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = c2
	goto aE
aF:
	aX = r >> 31
	c4 = *(*int32)(unsafe.Add(a, _consts[23]))
	J = c4
	K = aX ^ r - aX
	goto aG
aH:
	ac = 1
	m.StepsLeft = b - 1
	c6 = Fn1529(m, J, ac, ac)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ac {
		goto aK
	}
	i = c6
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad&16384 != 0 {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = K
	a0 = ad
	a1 = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a1
	if r < 0 {
		goto aN
	}
aO:
	a2 = i
	goto g
aL:
	aZ = ad&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	a0 = aZ
	a1 = K
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 & -8193
	goto aO
L:
	m.StepsLeft = b - 1
	dl = Fn4187(m, af, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		s = d
		t = af
		u = p
		v = n
		w = 4
		goto a
	}
	a4 = dl
	goto M
O:
	m.StepsLeft = b
	return a5
}
func Fn1599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, e, n, ah int32
	var S, ai, T, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, aj, A, g int32
	var a8, ak, al, am, a9, B, U, z, h, ba, an, V, bb, bc, c, bd int32
	var W, ao, be, X, ap, aq, ar, d, as, C, D, bf, bg, at, au, av int32
	var Y, Z, bh, aw, bi, bj, bk, bl, bm, E, bn, bo, bp, bq, aa, ab int32
	var ac, ax, br, bs, bt, bu, bv, bw, bx, ad, by, bz, o, F, G, i int32
	var bA, ay, bB, bC, bD, bE, ae, bF, af, bG, bH, az, bI, aA, aB, bJ int32
	var bK, bL, bM, bN, bO, H, bP, bQ, bR, aC, aD, bS, ag, bT, j, I int32
	var J, k, bU, p, q, bV, bW, bX, bY, K, bZ, b0, b1, L, b2, b3 int32
	var N, b4, b5, b6, O, b7, aE, b8, b9, ca, cb, cc, aF, cd, ce, P int32
	var aG, cf, cg, ch, ci, cj, ck, cl, aH, cm, cn, Q, R, co, aI, cp int32
	var cq, aJ, cr, cs, ct, cu, cv, cw, cx, aK, cy, cz, cA, aL, cB, aM int32
	var aN, cC, r, s, t, u, v, w, cD, cE, cF, cG, cH, cI, x, cJ int32
	var cK, cL int32
	y = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = l0
	n = l1
	ah = y
	S = y
	ai = y
	T = y
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = y
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	A = ah
	g = ai
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	B = n
	U = A
	z = S
	h = T
n:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	c = B
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	d = c
	as = U
	C = z
	D = h
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	Z = as
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ag = d
v:
	bT = m.G1
	if bT == 0 {
		aN = ag
		goto w
	}
	j = ag
	I = Z
	J = C
	k = D
b:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	p = I
	q = J
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	K = e
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	L = K
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	N = j
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	O = N
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	aM = O
K:
	aN = aM
w:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aT
	n = aY
	ah = aU
	S = aV
	ai = aW
	T = aX
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = w
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto j
k:
	a7 = m.G0
	aj = a7 - 16
	m.G0 = aj
	A = base.B2i32(n&1 == 0)
	g = aj
	goto l
m:
	if A != 0 {
		d = n
		as = A
		C = S
		D = T
		goto r
	}
	ak = n >> 1
	al = n >> 31
	am = ak ^ al
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	B = a9
	U = am
	z = am - al
	h = ak
	goto n
o:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn1529(m, B, V, V)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		r = e
		s = B
		t = U
		u = z
		v = h
		w = 0
		goto a
	}
	c = bb
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = z
	X = W
	ap = 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	aq = base.B2i32(0 <= h)
	if 0 <= h {
		j = c
		I = X
		J = aq
		k = h
		goto b
	}
	ar = X & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	j = c
	I = ar
	J = aq
	k = h
	goto b
M:
	ao = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	X = ao
	ap = z
	goto N
s:
	bg = base.B2i32(d == 0)
	if d == 0 {
		Y = bg
		goto c
	}
	at = d & 2
	if at != 0 {
		Y = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = base.B2i32(au&31 == 10)
	if au&31 == 10 {
		j = d
		I = av
		J = C
		k = D
		goto b
	}
	Y = av
c:
	Z = Y
	goto t
u:
	aw = 0
	bi = m.G1
	if bi == 2 {
		goto O
	}
	aa = e
	ab = d
	ac = 3713
	ax = aw
P:
	br = m.G1
	if br == 2 {
		goto Q
	}
	ad = aw
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	F = aa
	G = ab
	i = ax
T:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ad == ay) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	ae = F
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(ad == 1) != 0 {
		goto Y
	}
	az = G
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bS = m.G1
	if bS == aD {
		r = e
		s = d
		t = Z
		u = C
		v = D
		w = aD
		goto a
	}
	ag = aC
	goto v
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = bn
	ab = bo
	ac = bp
	ax = bq
	goto P
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aB
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	aC = 0
	goto d
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ad = bx
	goto R
S:
	bz = m.G0
	o = bz - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	F = o + 12
	G = o + 8
	i = o
	goto T
U:
	m.StepsLeft = b - 1
	Fn4157(m, F, G)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aA = F
		aB = 0
		goto e
	}
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = bE
	goto X
Y:
	af = 1
	m.StepsLeft = b - 1
	bG = Fn6899(m, ae, ac, af, i)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == af {
		aA = ae
		aB = af
		goto e
	}
	az = bG
	goto Z
aa:
	m.G0 = i + 16
	aC = az
	goto d
x:
	p = g + 12
	q = g + 8
	goto y
z:
	m.StepsLeft = b - 1
	Fn1595(m, e, j, p, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		r = e
		s = j
		t = p
		u = q
		v = k
		w = 2
		goto a
	}
	goto A
B:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bY
	goto C
D:
	m.StepsLeft = b - 1
	b0 = Fn1544(m, K)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = K
		s = j
		t = p
		u = q
		v = k
		w = 3
		goto a
	}
	L = b0
	goto E
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = b3
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn1544(m, N)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		r = L
		s = N
		t = p
		u = q
		v = k
		w = 4
		goto a
	}
	O = b5
	goto I
J:
	aE = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	P = O
	aG = aE
ac:
	cf = m.G1
	if cf == 2 {
		goto ad
	}
	aH = aE
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	R = aG
ag:
	co = m.G1
	aI = 0
	if base.B2i32(co == aI)|base.B2i32(aH == aI) != 0 {
		goto ah
	}
	aJ = P
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = m.G1
	if cB == 1 {
		r = L
		s = O
		t = p
		u = q
		v = k
		w = 5
		goto a
	}
	aM = aL
	goto K
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	P = cd
	aG = ce
	goto ac
ak:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = R
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aL = 0
	goto f
ad:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aH = cl
	goto ae
af:
	cn = m.G0
	Q = cn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	R = Q
	goto ag
ah:
	m.StepsLeft = b - 1
	cp = Fn1341(m, 2, R)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ak
	}
	aJ = cp
	goto ai
aj:
	m.G0 = R + 16
	aL = aJ
	goto f
L:
	m.G0 = g + 16
	m.StepsLeft = b
	return aN
}
func Fn1668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, c, j, ah int32
	var X, ai, t, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, Y, aj, a8 int32
	var u, d, a9, v, ba, bb, w, l, n, bc, ak, bd, be, x, bf, al int32
	var Z, am, an, y, g, e, bg, bh, z, bi, A, bj, o, bk, bl, bm int32
	var bn, bo, B, bp, bq, br, bs, C, ao, ap, aq, bt, bu, bv, bw, bx int32
	var by, bz, ar, bA, bB, aa, as, at, au, av, aw, bC, D, bD, ax, E int32
	var ay, F, bE, az, bF, aA, aB, aC, aD, aE, bG, ab, ac, bH, aF, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, G, bQ, bR, bS, aG, bT, aH, bU, bV int32
	var H, bW, I, bX, bY, J, p, q, bZ, b0, b1, K, b2, aI, ad, aJ int32
	var aK, L, N, O, b3, ae, P, b4, b5, b6, Q, b7, b8, b9, r, aL int32
	var R, aM, s, ca, cb, S, cc, cd, af, ce, aN, cf, ag, cg, T, U int32
	var V, W, ch, ci, cj, ck, cl, cm, h, cn, co, cp int32
	i = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	j = l1
	ah = i
	X = i
	ai = i
	t = i
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	k = i
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	u = ah
	d = ai
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	w = u
	l = X
	n = t
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(k == ak) != 0 {
		goto r
	}
	x = w
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	am = x
	an = l
u:
	y = am
	g = an
	e = n
b:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	z = y
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	A = z
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aH = A
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	H = aH
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = H
	p = g
	q = e
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	K = J
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
	aJ = K
	aK = p
J:
	L = aJ
	N = aK
	O = q
c:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	ae = L
	P = N
L:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	Q = P
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
P:
	s = Q
d:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
R:
	ag = s
e:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aT
	j = aY
	ah = aU
	X = aV
	ai = aW
	t = aX
	goto k
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = W
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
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
	k = a5
	goto m
n:
	a7 = m.G0
	Y = a7 - 16
	m.G0 = Y
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aj
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = base.B2i32(a8&1 == aj)
	d = Y
	goto o
p:
	if u != 0 {
		y = u
		g = X
		e = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ba = base.B2i32(v == 0)
	if v == 0 {
		y = v
		g = ba
		e = t
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	w = v
	l = bb
	n = d + 12
	goto q
r:
	m.StepsLeft = b - 1
	bd = Fn5738(m, w, l, n)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		T = w
		U = l
		V = n
		W = 0
		goto a
	}
	x = bd
	goto s
t:
	al = base.B2i32(x == 0)
	if x == 0 {
		y = al
		g = l
		e = n
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ag = Z
		goto e
	}
	am = al
	an = Z
	goto u
v:
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	z = bh
	goto w
x:
	if z != 0 {
		aH = z
		goto B
	}
	A = d + 4
	goto y
z:
	o = 0
	bk = m.G1
	if bk == 2 {
		goto T
	}
	C = A
	ao = o
	ap = o
	aq = o
U:
	bt = m.G1
	if bt == 2 {
		goto V
	}
	ar = o
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	ax = o
	E = ao
	ay = ap
	F = aq
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	ac = ay
aa:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(ar == aF) != 0 {
		goto ab
	}
f:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
g:
	aG = 1
	bT = m.G1
	if bT == aG {
		T = A
		U = g
		V = e
		W = aG
		goto a
	}
	goto A
T:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bp
	ao = bs
	ap = bq
	aq = br
	goto U
ad:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto g
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ar = bz
	goto W
X:
	bB = m.G0
	aa = bB - 16
	m.G0 = aa
	as = *(*int32)(unsafe.Add(a, _consts[25]))
	at = *(*int32)(unsafe.Add(a, _consts[24]))
	if at != 0 {
		D = at
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		D = av
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	D = bC
h:
	bD = *(*int32)(unsafe.Add(a, uint32(as+44)))
	ax = base.B2i32(D != bD)
	E = aa
	ay = D
	F = as
	goto Y
Z:
	if ax == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, _consts[24]))
	if aB != 0 {
		ab = aB
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	if aE == aD {
		ab = aD
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	ab = bG
i:
	ac = ab
	goto aa
ae:
	az = F + 48
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bF + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	goto f
ab:
	m.StepsLeft = b - 1
	Fn7358(m, ac, F, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ad
	}
	goto f
ac:
	m.G0 = E + 16
	goto g
C:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(bV&1 == 0)
	goto D
E:
	if H != 0 {
		L = H
		N = g
		O = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bX = base.B2i32(I == 0)
	if I == 0 {
		L = I
		N = bX
		O = e
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	J = I
	p = bY
	q = d + 12
	goto F
G:
	m.StepsLeft = b - 1
	b0 = Fn5738(m, J, p, q)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		T = J
		U = p
		V = q
		W = 2
		goto a
	}
	K = b0
	goto H
I:
	aI = base.B2i32(K == 0)
	if K == 0 {
		L = aI
		N = p
		O = q
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		s = ad
		goto d
	}
	aJ = aI
	aK = ad
	goto J
K:
	ae = c + 16
	P = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	b5 = Fn1665(m, ae, c, j, P)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = ae
		U = P
		V = O
		W = 3
		goto a
	}
	Q = b5
	goto N
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 == 0 {
		s = Q
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = b9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = r & -16385
	if aL == r {
		s = Q
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == R {
		goto ag
	}
	aM = R
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if r != R {
		r = R
		goto af
	}
	goto P
ag:
	aM = aL
	goto ah
Q:
	cb = *(*int32)(unsafe.Add(a, _consts[24]))
	if cb != 0 {
		ag = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[25]))
	cc = *(*int32)(unsafe.Add(a, uint32(S+184)))
	cd = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if cc == cd {
	}
	af = S + 48
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = ce - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aN
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if cf == 0 {
		goto ai
	}
aj:
	goto R
ai:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	goto aj
S:
	m.G0 = d + 16
	m.StepsLeft = b
	return ag
}
func Fn1751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, ai int32
	var l, aV, aW, aX, aj, E, F, b3, b4, b5, b6, b7, b8, b9, n, ca int32
	var cb, G, aY, aZ, a0, cc, a1, ak, a2, al, H, o, R, cd, a3, S int32
	var ce, cf, cg, ch, ci, I, cj, ck, cl, cm, cn, am, T, a4, an, a5 int32
	var co, cp, cq, cr, cs, ct, cu, ao, cv, a6, ap, aq, ar, cw, a7, cx int32
	var cy, v, cz, a8, cA, cB, a9, as, cC, ba, cD, cE, bb, bc, bd, cF int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, be, cO, d, cP, cQ, K, bf int32
	var cR, cS, bg, cT, bh, cU, bi, bj, p, q, h, bk, e, cV, cW, cX int32
	var bl, cY, U, cZ, at, c0, c1, c2, c3, c4, au, c5, c6, c7, V, W int32
	var L, c8, c9, da, db, dc, dd, de, i, df, bm, av, dg, dh, X, di int32
	var dj, bn, dk, c, dl, dm, N, dn, bo, do, dp, dq, bp, w, dr, ds int32
	var aw, dt, bq, br, Y, du, dv, dw, Z, dx, O, ax, dy, dz, dA, P int32
	var dB, dC, ay, dD, dE, dF, az, dG, bs, bt, bu, dH, dI, dJ, bv, aa int32
	var dK, r, s, t, u, dL, dM, dN, dO, dP, dQ, aA, dR, dS, dT, bw int32
	var dU, ab, dV, aB, dW, dX, dY, dZ, d0, aC, d1, d2, d3, aD, f, bx int32
	var d4, d5, d6, d7, d8, d9, ea, aE, eb, ec, aF, by, ac, ed, ee, ef int32
	var bz, eg, eh, aG, ei, ad, ej, ek, bA, el, bB, em, bC, bD, en, eo int32
	var ep, eq, er, es, aH, et, eu, ev, bE, ew, bF, ex, bG, aI, ey, ez int32
	var eA, aJ, eB, aK, aL, ae, aM, aN, eC, eD, aO, eE, bH, eF, eG, eH int32
	var eI, eJ, aP, eK, eL, eM, aQ, aR, bI, eN, eO, eP, eQ, eR, eS, eT int32
	var aS, eU, eV, Q, eW, af, ag, eX, bJ, eY, eZ, bK, e0, ah, e1, aT int32
	var e2, e3, bL, e4, bM, bN, e5, e6, e7, e8, e9, fa, aU, fb, fc, fd int32
	var bO, fe, bP, ff, x, y, z, A, B, C, D, fg, fh, fi, fj, fk int32
	var fl, j, fm, fn, fo int32
	k = 0
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	ai = l0
	l = l1
	aV = k
	aW = k
	aX = k
	aj = k
	E = k
	F = k
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	n = k
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	al = ai
	H = aV
	o = aW
	R = aX
r:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(n == a3) != 0 {
		goto s
	}
	d = aj
t:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto u
	}
	K = base.B2i32(o <= 0)
v:
	if K != 0 {
		goto w
	}
	bf = 1
x:
	if bf == 0 {
		aK = K
		aL = H
		ae = o
		aM = E
		aN = F
		goto d
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	bh = K
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bi = bh
	bj = o
	p = E
	q = F
B:
	h = bi
	bk = H
	e = bj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto D
	}
	U = bk
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	ab = U
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	bF = ab
I:
	ex = m.G1
	if ex == 0 {
		goto J
	}
	aI = bF
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
	aJ = aI
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	aK = h
	aL = aJ
	ae = e
	aM = p
	aN = q
d:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	aO = aK
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
	bP = ae
R:
	ff = m.G1
	if ff == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 32
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = bV
	l = b2
	aV = bX
	aW = bW
	aX = bY
	aj = bZ
	E = b0
	F = b1
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = D
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 32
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
	n = b9
	goto p
q:
	cb = m.G0
	G = cb - 16
	m.G0 = G
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY&8192 != 0 {
		goto T
	}
	a0 = l + 12
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	ak = cc
U:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16810505
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a2 = base.B2i32(1 < ak)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	al = a2
	H = a1
	o = ak
	R = G
	goto r
T:
	aZ = int32(uint32(aY) >> 15)
	a1 = aZ
	ak = aZ & 127
	goto U
s:
	S = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	am = 16804868
	T = R
	a4 = S
	an = S
	a5 = S
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	ao = S
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aq = a4
	ar = a5
aa:
	cw = m.G1
	a7 = 0
	if base.B2i32(cw == a7)|base.B2i32(ao == a7) != 0 {
		goto ab
	}
	v = aq
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	as = an
ae:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto af
	}
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		x = al
		y = H
		z = o
		A = aj
		B = E
		C = F
		D = 0
		goto b
	}
	d = be
	goto t
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = cj
	T = cn
	a4 = ck
	an = cl
	a5 = cm
	goto W
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ar
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	be = 0
	goto e
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto Y
Z:
	a6 = m.G0
	ap = a6 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	aq = a6
	ar = ap
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bb = aq
		bc = an
		bd = 0
		goto f
	}
	v = cx
	goto ac
ad:
	a8 = v + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cA&32 != 0 {
		goto ai
	}
	a9 = a8
aj:
	as = a9
	goto ae
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cB
	goto aj
af:
	m.StepsLeft = b - 1
	Fn5719(m, v, as, am, T)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cD = m.G1
	if cD == ba {
		bb = v
		bc = as
		bd = ba
		goto f
	}
	goto ag
ah:
	m.G0 = ar + 16
	be = v
	goto e
u:
	K = al
	goto v
w:
	bf = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn5839(m, d, 16954926, 2)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cT = m.G1
	if cT == bg {
		x = K
		y = H
		z = o
		A = d
		B = E
		C = F
		D = bg
		goto b
	}
	bh = cS
	goto z
A:
	bi = 0
	bj = o - 1
	p = l + 12
	q = l + 20
	goto B
D:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cW&32 != 0 {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = cX
al:
	cY = *(*int32)(unsafe.Add(a, uint32(bl+h)))
	U = cY
	goto E
ak:
	bl = p
	goto al
F:
	at = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	V = U
	W = at
	L = at
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	i = at
ap:
	df = m.G1
	bm = 0
	if base.B2i32(df == bm)|base.B2i32(i == bm) != 0 {
		goto aq
	}
	X = V
ar:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	c = X
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	N = W
av:
	dn = m.G1
	if N != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
	w = N
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aw = L
aB:
	dt = m.G1
	if dt|aw == 0 {
		goto aC
	}
	Y = aw
aD:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
	Z = w
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	O = Z
	ax = Y
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 4) != 0 {
		goto aI
	}
	P = ax
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ay = O
aL:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto aM
	}
	az = ay
aN:
	dG = m.G1
	if az != 0 {
		goto aO
	}
	bs = 1
aP:
	if bs == 0 {
		aa = c
		goto c
	}
	bt = az
	bu = P
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 6) != 0 {
		goto aR
	}
	bv = c
aS:
	aa = bv
c:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		x = h
		y = U
		z = e
		A = d
		B = p
		C = q
		D = 2
		goto b
	}
	ab = bw
	goto G
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = c5
	W = c7
	L = c6
	goto an
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bw = 0
	goto g
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	i = de
	goto ap
aq:
	av = 0
	m.StepsLeft = b - 1
	dg = Fn6986(m, V, 2865, av, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		r = V
		s = W
		t = L
		u = av
		goto a
	}
	X = dg
	goto ar
as:
	m.StepsLeft = b - 1
	dj = Fn5860(m, X)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		r = X
		s = W
		t = L
		u = bn
		goto a
	}
	c = dj
	goto at
au:
	m.StepsLeft = b - 1
	dm = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	N = dm
	goto av
aw:
	bo = dn
	goto ax
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto aU
	}
	bp = N
aV:
	w = bp
	goto az
aU:
	m.StepsLeft = b - 1
	dp = Fn1892(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = c
		s = N
		t = L
		u = 2
		goto a
	}
	bp = dp
	goto aV
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aw = base.B2i32(ds != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	bq = Fn1840(m, w)
	a = m.M
	b = m.StepsLeft
	br = base.B2i32(bq == 0)
	if bq == 0 {
		O = w
		ax = br
		goto aH
	}
	Y = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn5816(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = c
		s = w
		t = Y
		u = 3
		goto a
	}
	Z = dv
	goto aF
aG:
	if Z == 0 {
		bt = Z
		bu = Y
		goto aQ
	}
	aa = c
	goto c
aI:
	m.StepsLeft = b - 1
	dz = Fn1845(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = c
		s = O
		t = ax
		u = 4
		goto a
	}
	P = dz
	goto aJ
aK:
	dC = base.B2i32(O == P)
	if O == P {
		aa = c
		goto c
	}
	ay = dC
	goto aL
aM:
	m.StepsLeft = b - 1
	dE = Fn5816(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		r = c
		s = ay
		t = P
		u = 5
		goto a
	}
	az = dE
	goto aN
aO:
	bs = dG
	goto aP
aR:
	m.StepsLeft = b - 1
	dI = Fn5933(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		r = c
		s = bt
		t = bu
		u = 6
		goto a
	}
	bv = dI
	goto aS
aT:
	bw = aa
	goto g
H:
	aB = 0
	dW = m.G1
	if dW == 2 {
		goto aW
	}
	aD = d
	f = ab
	bx = aB
aX:
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aE = aB
aZ:
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	by = aB
	ac = bx
a1:
	ed = m.G1
	if ed == 0 {
		goto a2
	}
a3:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(aE == bz) != 0 {
		goto a4
	}
	aG = f
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
a7:
	ad = aG
a8:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 1) != 0 {
		goto a9
	}
	bB = ad
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		x = h
		y = ab
		z = e
		A = d
		B = p
		C = q
		D = 3
		goto b
	}
	bF = bE
	goto I
aW:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = d1
	f = d2
	bx = d3
	goto aX
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ac
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bE = 0
	goto h
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto aZ
a0:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = f
	by = base.B2i32(f == 0)
	ac = aF
	goto a1
a2:
	if by != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee&31 == 5 {
		ad = f
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	eg = Fn4368(m, f, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bC = f
		bD = 0
		goto i
	}
	aG = eg
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aG
	goto a7
a9:
	m.StepsLeft = b - 1
	ek = Fn5907(m, aD, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	el = m.G1
	if el == bA {
		bC = ad
		bD = bA
		goto i
	}
	bB = ek
	goto ba
bb:
	m.G0 = ac + 16
	bE = bB
	goto h
J:
	bG = base.B2i32(e == 0)
	if e == 0 {
		aK = h
		aL = bG
		ae = e
		aM = p
		aN = q
		goto d
	}
	aI = bG
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn5839(m, d, 16955097, 2)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		x = h
		y = aI
		z = e
		A = d
		B = p
		C = q
		D = 4
		goto b
	}
	aJ = ez
	goto M
N:
	h = h + 4
	bk = aJ
	e = e - 1
	goto C
O:
	eD = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = eD
	goto P
Q:
	bH = 0
	eF = m.G1
	if eF == 2 {
		goto bc
	}
	aQ = aO
	aR = d
	bI = bH
bd:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aS = bH
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
	af = aR
	ag = bI
bh:
	eX = m.G1
	bJ = 0
	if base.B2i32(eX == bJ)|base.B2i32(aS == bJ) != 0 {
		goto bi
	}
	bK = af
bj:
	e0 = m.G1
	if e0 != 0 {
		goto bk
	}
	ah = ag + 8
bl:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aS == 1) != 0 {
		goto bm
	}
	bL = ah
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		x = aO
		y = aL
		z = ae
		A = d
		B = aM
		C = aN
		D = 5
		goto b
	}
	bP = bO
	goto R
bc:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	eL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = eK
	aR = eM
	bI = eL
	goto bd
l:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bN
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ag
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bO = 0
	goto k
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aS = eT
	goto bf
bg:
	eV = m.G0
	Q = eV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aR
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn5880(m, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bM = af
		bN = 0
		goto l
	}
	bK = eY
	goto bj
bk:
	ah = bK
	goto bl
bm:
	aT = 1
	m.StepsLeft = b - 1
	e2 = Fn4361(m, aT, ah, aQ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == aT {
		bM = ah
		bN = aT
		goto l
	}
	bL = e2
	goto bn
bo:
	m.G0 = ag + 16
	bO = bL
	goto k
S:
	m.G0 = R + 16
	m.StepsLeft = b
	return bP
}
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, g, s, h, ab int32
	var ac, aO, aP, aQ, aR, aS, aT, aU, d, aV, aW, ad, w, x, aX, N int32
	var ae, O, aY, af, ag, aZ, a0, y, a1, z, a2, a3, ah, a4, P, a5 int32
	var t, A, a6, a7, u, a8, a9, ba, Q, bb, bc, bd, ai, aj, e, f int32
	var be, ak, B, bf, R, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp int32
	var bq, S, C, D, E, al, am, br, bs, bt, bu, bv, bw, bx, T, by int32
	var bz, U, an, bA, bB, bC, F, G, V, bD, ao, ap, bE, bF, i, bG int32
	var bH, aq, H, I, W, bI, ar, as, at, bJ, au, av, aw, ax, bK, ay int32
	var bL, bM, az, aA, aB, aC, bN, bO, bP, bQ, bR, bS, q, bT, bU, bV int32
	var aD, bW, c, bX, J, bY, X, Y, bZ, b0, Z, b1, K, b2, b3, b4 int32
	var b5, aa, b6, b7, b8, b9, ca, j, k, l, n, o, cb, cc, cd, ce int32
	var cf, cg, v, ch, ci, cj int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	g = l0
	s = l1
	h = l2
	ab = L
	ac = L
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	d = L
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	w = ab
	x = ac
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	O = w
o:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(d == af) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	y = O
s:
	a1 = m.G1
	if a1 != 0 {
		goto t
	}
	z = 1
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	P = y
w:
	a5 = m.G1
	if a5 == 0 {
		aj = g
		e = z
		f = P
		goto x
	}
	t = z
	A = P
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	u = g
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	Q = A
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	ai = t
E:
	aj = u
	e = ai
	f = Q
x:
	be = m.G1
	if be == 0 {
		goto F
	}
	B = aj
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	c = B
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	J = h
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	Y = J
M:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	Z = Y
e:
	b1 = m.G1
	if b1 == 0 {
		goto P
	}
	K = Z
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
S:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
c:
	b5 = m.G1
	if b5 != 0 {
		goto U
	}
	aa = base.B2i32(c == 0)
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
b:
	ca = m.G1
	if ca == 0 {
		goto Z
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
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aJ
	s = aN
	h = aK
	ab = aL
	ac = aM
	goto i
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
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
	d = aU
	goto k
l:
	aW = m.G0
	ad = aW - 16
	m.G0 = ad
	w = base.B2i32(g <= 0)
	x = ad
	goto m
n:
	if w != 0 {
		ae = w
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	switch g - 1 {
	case 0:
		y = N
		goto s
	case 1:
		t = s
		A = N
		goto y
	default:
		ae = N
	}
aa:
	O = ae
	goto o
p:
	ag = 1
	m.StepsLeft = b - 1
	Fn6875(m, g, ag, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == ag {
		j = g
		k = s
		l = h
		n = O
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = s
	goto u
v:
	m.StepsLeft = b - 1
	a3 = Fn1787(m, y)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a4 = m.G1
	if a4 == ah {
		j = g
		k = z
		l = h
		n = y
		o = ah
		goto a
	}
	P = a3
	goto w
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = a7
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn1787(m, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = u
		k = t
		l = h
		n = A
		o = 2
		goto a
	}
	Q = a9
	goto C
D:
	m.StepsLeft = b - 1
	bc = Fn1787(m, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		j = u
		k = t
		l = h
		n = Q
		o = 3
		goto a
	}
	ai = bc
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	B = ak
	goto G
H:
	R = 0
	bg = m.G1
	if bg == 2 {
		goto ab
	}
	S = B
	C = h
	D = 14
	E = 20
	al = R
	am = R
ac:
	br = m.G1
	if br == 2 {
		goto ad
	}
	T = R
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	F = S
	G = al
	V = am
ag:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(T == ao) != 0 {
		goto ah
	}
	i = F
ai:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if i&3 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&31 != 26 {
		goto d
	}
	if H&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H & -131078
	as = H
	at = aq
ak:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	au = as
	av = at
	aw = base.B2i32(bJ&64 == 0)
al:
	if aw != 0 {
		goto am
	}
	ax = 1
an:
	if ax != 0 {
		goto ao
	}
ap:
	bM = m.G1
	if bM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = B
		k = e
		l = h
		n = f
		o = 4
		goto a
	}
	c = aD
	goto I
ab:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bl
	C = bq
	D = bm
	E = bn
	al = bo
	am = bp
	goto ac
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aD = 0
	goto f
ad:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto ae
af:
	bz = m.G0
	U = bz - 16
	m.G0 = U
	an = 12
	bA = *(*int32)(unsafe.Add(a, uint32(S+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+an)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+328)))
	F = bC
	G = U
	V = U + an
	goto ag
ah:
	ap = 1
	m.StepsLeft = b - 1
	bE = Fn2736(m, F, C, D, ap, E, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == ap {
		az = F
		aA = D
		aB = E
		aC = 0
		goto g
	}
	i = bE
	goto ai
aj:
	au = D
	av = E
	aw = C
	goto al
d:
	I = int32(uint32(aq-12) >> 2)
	W = 127
	bI = base.B2i32(uint32(I) < uint32(W))
	if uint32(I) < uint32(W) {
		goto ar
	}
	ar = W
as:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ar<<19 | 1610612736
	as = bI
	at = I
	goto ak
ar:
	ar = I
	goto as
am:
	ax = bG
	goto an
ao:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(T == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn2737(m, i)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bL = m.G1
	if bL == ay {
		az = i
		aA = au
		aB = av
		aC = ay
		goto g
	}
	goto au
aq:
	m.G0 = G + 16
	aD = i
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	J = base.B2i32(f == 0)
	goto K
L:
	if J != 0 {
		Z = J
		goto e
	}
	X = f & 3
	if X != 0 {
		Z = X
		goto e
	}
	Y = X
	goto M
N:
	m.StepsLeft = b - 1
	Fn2743(m, c, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = e
		l = Y
		n = f
		o = 5
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	K = base.B2i32(e == 0)
	goto Q
R:
	if K != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2743(m, c, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = e
		l = K
		n = f
		o = 6
		goto a
	}
	goto c
U:
	aa = e
	goto V
W:
	if aa != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7&8 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = c
		k = aa
		l = K
		n = f
		o = 7
		goto a
	}
	goto b
Z:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn1813(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, E, F, G, H, I, q, J, K, L, e, b, t, N, O, P int32
	var Q, R, S, T, u, U, v, w, c, V, W, g, x, h, X, i int32
	var y, j, Y, k, z, l, Z, n, A, o, aa, r, ab, ac, ad, B int32
	var C, ae, D, f, af, ag, ah, ai, aj, ak, al, s, am, an, ao int32
	p = 0
	E = m.G1
	if E == 2 {
		goto j
	}
	e = l0
	b = l1
	t = p
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	u = p
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	w = p
	c = t
o:
	V = m.G1
	if V == 0 {
		goto p
	}
q:
	r = 0
	ab = m.G1
	if base.B2i32(ab == r)|base.B2i32(u == r) != 0 {
		goto r
	}
	B = e
s:
	if B != 0 {
		goto t
	}
	C = r
u:
	ae = m.G1
	if ae != 0 {
		goto v
	}
	D = C
w:
	f = D
a:
	af = m.G1
	if af == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = J
	b = L
	t = K
	goto k
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = d
	return 0
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = T
	goto m
n:
	v = 0
	w = base.B2i32(b == v)
	c = v
	goto o
p:
	if w != 0 {
		f = c
		goto a
	}
	if b&3 != 0 {
		f = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 14 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	h = g + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	j = i + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != Y {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	l = k + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	o = n + 4
e:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z != aa {
		f = c
		goto a
	}
	goto q
f:
	switch g {
	case 0:
		h = 18650180
		goto b
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	if g&1 != 0 {
		goto B
	}
	x = 18651740
C:
	h = x
	goto b
A:
	h = 18650176
	goto b
z:
	h = 18650172
	goto b
B:
	x = 18650108
	goto C
g:
	switch i {
	case 0:
		j = 18650180
		goto c
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if i&1 != 0 {
		goto F
	}
	y = 18651740
G:
	j = y
	goto c
E:
	j = 18650176
	goto c
D:
	j = 18650172
	goto c
F:
	y = 18650108
	goto G
h:
	switch k {
	case 0:
		l = 18650180
		goto d
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	z = 18651740
K:
	l = z
	goto d
I:
	l = 18650176
	goto d
H:
	l = 18650172
	goto d
J:
	z = 18650108
	goto K
i:
	switch n {
	case 0:
		o = 18650180
		goto e
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if n&1 != 0 {
		goto N
	}
	A = 18651740
O:
	o = A
	goto e
M:
	o = 18650176
	goto e
L:
	o = 18650172
	goto e
N:
	A = 18650108
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn1785(m, e, b)
	a = m.M
	d = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	B = ac
	goto s
t:
	C = 6
	goto u
v:
	D = c
	goto w
x:
	m.StepsLeft = d
	return f
}
func Fn1821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bg, bh, bi, bj, bk, af, bl, bm, bn, d, ax, ay, bo, bp, bq int32
	var br, bs, bt, bu, q, bv, bw, az, aA, aB, c, ag, r, bx, by, ah int32
	var bz, aC, ai, bA, bB, aD, aE, bC, aF, aG, bD, bE, bF, aH, B, bG int32
	var bH, bI, bJ, bK, s, bL, bM, bN, bO, bP, j, C, aI, aJ, aK, bQ int32
	var bR, bS, bT, bU, bV, bW, aj, bX, bY, h, aL, t, D, E, bZ, aM int32
	var b0, b1, u, b2, ak, b3, al, F, b4, b5, aN, G, aO, b6, am, b7 int32
	var b8, an, b9, aP, aQ, aR, ca, aS, aT, aU, cb, cc, cd, ce, cf, cg int32
	var v, ch, ci, cj, aV, ck, H, cl, aW, ao, cm, ap, w, cn, aX, aY int32
	var I, co, aZ, J, e, cp, a0, a1, a2, K, cq, x, cr, cs, ct, cu int32
	var cv, k, cw, cx, cy, cz, cA, cB, aq, l, L, a3, N, O, cC, cD int32
	var cE, cF, cG, cH, cI, y, cJ, cK, P, Q, i, cL, a4, cM, cN, a5 int32
	var cO, cP, R, cQ, a6, cR, cS, ar, a7, cT, cU, a8, a9, cV, S, T int32
	var U, cW, cX, cY, z, cZ, as, c0, c1, V, c2, c3, c4, W, c5, ba int32
	var X, Y, Z, aa, ab, c6, c7, c8, c9, da, db, n, dc, dd, de, bb int32
	var bc, df, at, dg, A, o, dh, bd, di, dj, be, bf, au, dk, f, g int32
	var dl, dm, av, dn, do, dp, ac, ad, ae, dq, dr, ds, dt, du, dv, aw int32
	var dw, dx, dy int32
	var dz float64
	p = 0
	bg = m.G1
	if bg == 2 {
		goto o
	}
	d = l0
	ax = p
	ay = p
p:
	bo = m.G1
	if bo == 2 {
		goto q
	}
	q = p
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	c = ax
	ag = p
	r = ay
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	ah = ag
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	aC = p
	ai = ah
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(q == aH) != 0 {
		goto A
	}
	H = c
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ao = H
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	w = ao
g:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aY = w
G:
	I = aY
e:
	co = m.G1
	if co == 0 {
		goto H
	}
	J = d
	e = I
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	K = J
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 1) != 0 {
		goto L
	}
	at = e
M:
	dg = m.G1
	if dg == 0 {
		bf = K
		au = at
		goto N
	}
	A = K
	o = at
f:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	be = o
P:
	bf = A
	au = be
N:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	f = bf
	g = au
a:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	av = f
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
U:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d = bl
	ax = bm
	ay = bn
	goto p
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ae
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ac
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = b
	return 0
q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto r
s:
	bw = m.G0
	az = 16
	aA = bw - az
	m.G0 = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d+az)))
	c = aB
	ag = base.B2i32(aB == 0)
	r = aA
	goto t
u:
	if ag != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&31 == 4 {
		f = d
		g = c
		goto a
	}
h:
	ah = c & 1
	goto v
w:
	if ah != 0 {
		w = c
		goto g
	}
	aC = base.B2i32(c == 0)
	ai = c & 2
	goto x
y:
	if aC != 0 {
		goto i
	}
	if ai != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bB&31 - 4 {
	case 0:
		ao = c
		goto D
	default:
	case 6:
		w = c
		goto g
	case 11:
		goto W
	}
i:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if bC&32 != 0 {
		goto j
	}
	aF = 0
	if base.B2i32(ai == aF) == base.B2i32(c == aF) {
		f = d
		g = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[29]))
	if bE == aG {
		f = d
		g = c
		goto a
	}
j:
	goto z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(aD != 1)
	if aD != 1 {
		f = d
		g = aE
		goto a
	}
	I = aE
	goto e
A:
	B = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	j = c
	C = 1
	aI = B
	aJ = B
	aK = B
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	aj = B
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	t = aI
	D = aJ
	E = aK
ac:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(aj == aM) != 0 {
		goto ad
	}
	u = D
ae:
	b2 = m.G1
	if b2 != 0 {
		goto af
	}
	ak = base.B2i32(u == 0)
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	aO = u
ai:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aj == 1) != 0 {
		goto aj
	}
	an = j
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	if an&-3 != 0 {
		goto am
	}
	aP = 0
an:
	aQ = aP
ao:
	aR = aQ
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G1
	if ck == 1 {
		ac = d
		ad = c
		ae = 0
		goto b
	}
	H = aV
	goto B
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bL
	C = bP
	aI = bM
	aJ = bN
	aK = bO
	goto Y
l:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aU
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aT
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aV = 0
	goto k
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aj = bW
	goto aa
ab:
	bY = m.G0
	h = bY - 32
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	t = h
	D = aL
	E = h + 8
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn6898(m, D, j, 140, E)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aS = D
		aT = E
		aU = 0
		goto l
	}
	u = b0
	goto ae
af:
	ak = E
	goto ag
ah:
	if ak != 0 {
		G = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if al == 0 {
		G = al
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(al+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&15 != 1 {
		G = F
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if b5 != 2658 {
		G = F
		goto c
	}
	if j == C {
		goto ar
	}
	aN = 0
as:
	aR = aN
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	aO = G
	goto ai
ar:
	aN = 6
	goto as
aj:
	am = 1
	m.StepsLeft = b - 1
	b7 = Fn6899(m, j, 140, am, t)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == am {
		aS = aO
		aT = ak
		aU = am
		goto l
	}
	an = b7
	goto ak
al:
	aQ = an
	goto ao
am:
	aP = 6
	goto an
aq:
	m.G0 = t + 32
	aV = aR
	goto k
C:
	aW = base.B2i32(H == 0)
	if H == 0 {
		f = d
		g = aW
		goto a
	}
	I = aW
	goto e
E:
	dz = *(*float64)(unsafe.Add(a, uint32(ao+12)))
	ap = base.F64_eq(dz, float64(0))
	if ap != 0 {
		I = ap
		goto e
	}
	f = d
	g = ap
	goto a
F:
	aX = base.B2i32(w != 1)
	if w != 1 {
		f = d
		g = aX
		goto a
	}
	aY = aX
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = base.B2i32(aZ == 0)
	e = aZ
	goto I
J:
	if J != 0 {
		A = J
		o = e
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		A = a0
		o = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		A = a2
		o = e
		goto f
	}
	K = a2
	goto K
L:
	x = 0
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aq = e
	l = 10
	L = x
	a3 = x
	N = x
	O = x
au:
	cC = m.G1
	if cC == 2 {
		goto av
	}
	y = x
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	Q = aq
	i = a3
ay:
	cL = m.G1
	a4 = 0
	if base.B2i32(cL == a4)|base.B2i32(y == a4) != 0 {
		goto az
	}
	a5 = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	R = a5
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 1) != 0 {
		goto aD
	}
aE:
	cS = m.G1
	if cS == 0 {
		goto aF
	}
	S = R
	T = N
	U = O
aG:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
	z = S
aI:
	cZ = m.G1
	if cZ != 0 {
		goto aJ
	}
	as = base.B2i32(L == 0)
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	V = z
aM:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	W = V
m:
	c5 = m.G1
	if c5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = 1
	df = m.G1
	if df == bc {
		ac = K
		ad = e
		ae = bc
		goto b
	}
	at = bb
	goto M
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = cw
	l = cB
	L = cx
	a3 = cy
	N = cz
	O = cA
	goto au
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bb = 0
	goto n
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	y = cI
	goto aw
ax:
	cK = m.G0
	P = cK - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	Q = P + 12
	i = P
	goto ay
az:
	m.StepsLeft = b - 1
	cM = Fn5880(m, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = Q
		Y = l
		Z = N
		aa = O
		ab = 0
		goto d
	}
	a5 = cM
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = cP
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5884(m, R)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		X = R
		Y = l
		Z = N
		aa = O
		ab = a6
		goto d
	}
	goto aE
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = ar + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cT&32 != 0 {
		goto aR
	}
	a8 = a7
aS:
	if L != 0 {
		goto aT
	}
	a9 = i + 8
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	S = cV
	T = a8
	U = a9
	goto aG
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cU
	goto aS
aT:
	a9 = 0
	goto aU
aH:
	m.StepsLeft = b - 1
	cX = Fn1558(m, T, S, U, 0, l, 7)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		X = S
		Y = l
		Z = T
		aa = U
		ab = 2
		goto d
	}
	z = cX
	goto aI
aJ:
	as = l
	goto aK
aL:
	if as != 0 {
		W = z
		goto m
	}
	if z != 2 {
		W = z
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = c1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1563(m, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		X = V
		Y = as
		Z = T
		aa = U
		ab = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = i + 16
	if W == 2 {
		goto aV
	}
	ba = W
aW:
	bb = ba
	goto n
aV:
	ba = 1
	goto aW
O:
	bd = 0
	m.StepsLeft = b - 1
	di = Fn6899(m, o, 3489, bd, bd)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ac = A
		ad = o
		ae = 2
		goto b
	}
	be = di
	goto P
Q:
	m.G0 = r + 16
	m.StepsLeft = b
	return au
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	dm = *(*int32)(unsafe.Add(a, _consts[27]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16818924, r)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = av
		ad = g
		ae = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, f, O, d, af int32
	var ag, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, ah, v, o, a4, i int32
	var a5, b, P, a6, ai, Q, a7, a8, aj, ak, a9, al, am, ba, bb, bc int32
	var an, w, bd, be, bf, bg, bh, p, bi, bj, bk, bl, bm, j, x, ao int32
	var ap, aq, bn, bo, bp, bq, br, bs, bt, R, bu, bv, h, ar, q, y int32
	var z, bw, as, bx, by, r, bz, S, bA, T, A, bB, bC, at, B, au int32
	var bD, U, bE, bF, V, bG, av, aw, ax, bH, ay, az, aA, bI, bJ, bK int32
	var bL, bM, bN, s, bO, bP, bQ, aB, bR, C, bS, aC, W, bT, X, t int32
	var bU, aD, aE, D, bV, bW, bX, E, F, bY, bZ, b0, b1, b2, b3, G int32
	var b4, b5, b6, b7, H, Y, Z, aa, b8, b9, ca, cb, cc, cd, ce, cf int32
	var aF, aG, cg, ch, aH, ci, cj, ck, cl, cm, cn, co, I, cp, cq, cr int32
	var aI, aJ, cs, ab, ct, ac, ad, cu, aK, cv, cw, e, g, cx, cy, ae int32
	var cz, cA, cB, J, K, L, N, cC, cD, cE, cF, cG, cH, u, cI, cJ int32
	var cK int32
	var cL float64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = l0
	O = l1
	d = l2
	af = k
	ag = k
m:
	aV = m.G1
	if aV == 2 {
		goto n
	}
	n = k
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	v = af
	o = ag
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	b = v
	P = k
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	ai = k
	Q = P
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
w:
	bc = m.G1
	an = 0
	if base.B2i32(bc == an)|base.B2i32(n == an) != 0 {
		goto x
	}
	C = b
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	W = C
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	t = W
e:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aE = t
D:
	D = aE
d:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	E = d
	F = D
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 1) != 0 {
		goto G
	}
	ab = F
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	ac = E
	ad = ab
J:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
L:
	cw = m.G1
	if cw == 0 {
		goto M
	}
	e = ac
	g = ad
a:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	ae = f
O:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	cB = m.G1
	if cB == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = aQ
	O = aR
	d = aS
	af = aT
	ag = aU
	goto m
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = N
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = c
	return 0
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto o
p:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	v = base.B2i32(2 <= uint32(f))
	o = ah
	goto q
r:
	if v != 0 {
		ac = d
		ad = v
		goto J
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a5&31 == 4 {
		e = d
		g = i
		goto a
	}
f:
	b = i
	P = i & 1
	goto s
t:
	if P != 0 {
		t = b
		goto e
	}
	ai = base.B2i32(b == 0)
	Q = b & 2
	goto u
v:
	if ai != 0 {
		goto g
	}
	if Q != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch a8&31 - 4 {
	case 0:
		W = b
		goto A
	default:
	case 6:
		t = b
		goto e
	case 11:
		goto S
	}
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if a9&32 != 0 {
		goto h
	}
	al = 0
	if base.B2i32(Q == al) == base.B2i32(b == al) {
		e = d
		g = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == ba {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb == am {
		e = d
		g = b
		goto a
	}
h:
	goto w
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ak = base.B2i32(aj != 1)
	if aj != 1 {
		e = d
		g = ak
		goto a
	}
	D = ak
	goto d
x:
	w = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	j = b
	x = 1
	ao = w
	ap = w
	aq = w
U:
	bn = m.G1
	if bn == 2 {
		goto V
	}
	R = w
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	q = ao
	y = ap
	z = aq
Y:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(R == as) != 0 {
		goto Z
	}
	r = y
aa:
	bz = m.G1
	if bz != 0 {
		goto ab
	}
	S = base.B2i32(r == 0)
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	au = r
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
	V = j
ag:
	bG = m.G1
	if bG != 0 {
		goto ah
	}
	if V&-3 != 0 {
		goto ai
	}
	av = 0
aj:
	aw = av
ak:
	ax = aw
al:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bR = m.G1
	if bR == 1 {
		J = f
		K = d
		L = b
		N = 0
		goto b
	}
	C = aB
	goto y
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bi
	x = bm
	ao = bj
	ap = bk
	aq = bl
	goto U
j:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aA
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = az
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aB = 0
	goto i
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	R = bt
	goto W
X:
	bv = m.G0
	h = bv - 32
	m.G0 = h
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	q = h
	y = ar
	z = h + 8
	goto Y
Z:
	m.StepsLeft = c - 1
	bx = Fn6898(m, y, j, 140, z)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		ay = y
		az = z
		aA = 0
		goto j
	}
	r = bx
	goto aa
ab:
	S = z
	goto ac
ad:
	if S != 0 {
		B = r
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if T == 0 {
		B = T
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bB&15 != 1 {
		B = A
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bC != 2658 {
		B = A
		goto c
	}
	if j == x {
		goto an
	}
	at = 0
ao:
	ax = at
	goto al
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	au = B
	goto ae
an:
	at = 6
	goto ao
af:
	U = 1
	m.StepsLeft = c - 1
	bE = Fn6899(m, j, 140, U, q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == U {
		ay = au
		az = S
		aA = U
		goto j
	}
	V = bE
	goto ag
ah:
	aw = V
	goto ak
ai:
	av = 6
	goto aj
am:
	m.G0 = q + 32
	aB = ax
	goto i
z:
	aC = base.B2i32(C == 0)
	if C == 0 {
		e = d
		g = aC
		goto a
	}
	D = aC
	goto d
B:
	cL = *(*float64)(unsafe.Add(a, uint32(W+12)))
	X = base.F64_eq(cL, float64(0))
	if X != 0 {
		D = X
		goto d
	}
	e = d
	g = X
	goto a
C:
	aD = base.B2i32(t != 1)
	if t != 1 {
		e = d
		g = aD
		goto a
	}
	aE = aD
	goto D
E:
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	bX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = bX
	F = bW
	goto F
G:
	bZ = m.G1
	if bZ == 2 {
		goto ap
	}
	H = E
	Y = F
	Z = f
	aa = O
aq:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	aF = 0
as:
	if base.B2i32(b8 == 0)|base.B2i32(aF == 0) != 0 {
		goto at
	}
	aH = H
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = 1
	cs = m.G1
	if cs == aJ {
		J = f
		K = E
		L = F
		N = aJ
		goto b
	}
	ab = aI
	goto H
ap:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b4
	Y = b5
	Z = b6
	aa = b7
	goto aq
aw:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aI = 0
	goto k
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aF = cf
	goto as
at:
	aG = 1
	m.StepsLeft = c - 1
	cg = Fn6923(m, H, Y, Z, aa, aG)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == aG {
		goto aw
	}
	aH = cg
	goto au
av:
	aI = aH
	goto k
I:
	m.G0 = o + 16
	m.StepsLeft = c
	return ab
K:
	aK = 1
	m.StepsLeft = c - 1
	Fn6875(m, f, 0, aK)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == aK {
		J = f
		K = ac
		L = ad
		N = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	cy = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = cy
	goto O
P:
	m.StepsLeft = c - 1
	Fn2269(m, ae, 16837057, o)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		J = ae
		K = e
		L = g
		N = 3
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1889(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, E, F, P, k, aL int32
	var aM, aN, aO, aP, aQ, aR, f, aS, aT, Q, c, aU, R, aV, aW, aX int32
	var aY, aZ, a0, a1, S, a2, a3, a4, a5, a6, a7, a8, T, a9, U, V int32
	var W, ba, X, l, bb, Y, bc, bd, Z, be, bf, bg, bh, bi, bj, aa int32
	var bk, bl, bm, bn, bo, ab, bp, n, bq, ac, br, G, e, bs, bt, o int32
	var bu, p, bv, g, bw, bx, by, bz, bA, q, bB, bC, bD, bE, r, ad int32
	var ae, af, bF, bG, bH, bI, bJ, bK, bL, ag, bM, bN, H, ah, ai, aj int32
	var ak, al, bO, s, bP, am, t, an, u, bQ, ao, bR, ap, aq, ar, as int32
	var at, bS, I, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, b1, v, b2 int32
	var b3, b4, av, b5, aw, b6, ax, ay, h, w, b7, i, b8, b9, ca, x int32
	var cb, cc, az, cd, aA, K, L, ce, cf, N, cg, ch, ci, cj, ck, y int32
	var cl, cm, O, cn, aB, co, cp, z, A, B, C, cq, cr, cs, ct, cu int32
	var cv, D, cw, cx, cy int32
	_ = ch
	d = 0
	aC = m.G1
	if aC == 2 {
		goto j
	}
	E = d
	F = d
	P = d
	k = d
k:
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = d
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	c = P
o:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(f == R) != 0 {
		goto p
	}
	n = F
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	G = E
	e = n
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	o = G
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	p = o
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	aw = p
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	h = aw
	w = k
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	i = w
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	x = h
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	aA = x
H:
	K = aA
	L = i
c:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	N = K
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
d:
	cj = m.G1
	if cj == 0 {
		goto L
	}
b:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = aH
	F = aK
	P = aI
	k = aJ
	goto k
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = C
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return 0
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto m
n:
	aT = m.G0
	Q = aT - 16
	m.G0 = Q
	c = Q
	goto o
p:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	S = 0
O:
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	T = d
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	l = S
S:
	bb = m.G1
	Y = 0
	if base.B2i32(bb == Y)|base.B2i32(T == Y) != 0 {
		goto T
	}
	Z = l
U:
	be = m.G1
	if be == 0 {
		ab = Z
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		z = E
		A = F
		B = k
		C = 0
		goto a
	}
	n = ab
	goto q
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = a1
	goto O
V:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + aa
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = l
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + aa
	ab = 0
	goto e
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	T = a8
	goto Q
R:
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	if U != 0 {
		goto W
	}
	V = 18815684
	*(*int32)(unsafe.Add(a, _consts[31])) = V
	W = V
X:
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if ba != 0 {
		goto Y
	}
	X = 16900247
Z:
	l = X
	goto S
W:
	W = U
	goto X
Y:
	X = 16917284
	goto Z
T:
	m.StepsLeft = b - 1
	bc = Fn1844(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto V
	}
	Z = bc
	goto U
r:
	if n < 0 {
		goto aa
	}
	ac = n
ab:
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	G = br
	e = ac
	goto s
aa:
	ac = 1
	goto ab
t:
	if G != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	o = bt
	goto u
v:
	if o != 0 {
		aw = o
		goto z
	}
	p = c + 8
	goto w
x:
	g = 0
	bw = m.G1
	if bw == 2 {
		goto ac
	}
	r = p
	ad = g
	ae = g
	af = g
ad:
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	ag = g
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	am = g
	t = ad
	an = ae
	u = af
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	J = an
aj:
	bT = m.G1
	au = 0
	if base.B2i32(bT == au)|base.B2i32(ag == au) != 0 {
		goto ak
	}
f:
	bV = m.G1
	if bV == 0 {
		goto al
	}
g:
	av = 1
	b5 = m.G1
	if b5 == av {
		z = p
		A = e
		B = k
		C = av
		goto a
	}
	goto y
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bB
	ad = bE
	ae = bC
	af = bD
	goto ad
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto g
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ag = bL
	goto af
ag:
	bN = m.G0
	H = bN - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	if ai != 0 {
		s = ai
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		s = ak
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al+12)))
	s = bO
h:
	bP = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(s != bP)
	t = H
	an = s
	u = ah
	goto ah
ai:
	if am == 0 {
		goto an
	}
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	if aq != 0 {
		I = aq
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		I = as
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(at+12)))
	I = bS
i:
	J = I
	goto aj
an:
	ao = u + 48
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bR + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	goto f
ak:
	m.StepsLeft = b - 1
	Fn7358(m, J, u, r)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	goto f
al:
	m.G0 = t + 16
	goto g
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	h = ay
	w = base.B2i32(ay == ax)
	goto B
C:
	if w != 0 {
		K = h
		L = w
		goto c
	}
	i = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	b9 = Fn5738(m, h, 16863519, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		z = h
		A = e
		B = i
		C = 2
		goto a
	}
	x = b9
	goto F
G:
	cc = base.B2i32(x == 0)
	if x == 0 {
		K = cc
		L = i
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = base.B2i32(0 <= az)
	if 0 <= az {
		goto d
	}
	aA = cd
	goto H
I:
	cf = *(*int32)(unsafe.Add(a, _consts[33]))
	N = cf
	goto J
K:
	m.StepsLeft = b - 1
	ch = Fn5746(m, N, 16863519, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		z = N
		A = e
		B = L
		C = 3
		goto a
	}
	goto d
L:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	if ck != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	cl = *(*int32)(unsafe.Add(a, uint32(y+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if cl == cm {
	}
	O = y + 48
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = cn - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if co == 0 {
		goto ao
	}
ap:
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto ap
M:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn1962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, br, bs, bt, bu, bv, u, bw, bx, by, bz, bA, l, n, aG, f int32
	var aH, bB, bC, bD, bE, bF, bG, bH, e, bI, bJ, Y, F, G, bK, bL int32
	var aI, bM, bN, aJ, v, bO, H, bP, bQ, aK, Z, aL, bR, bS, I, bT int32
	var bU, aa, aM, bV, aN, bW, bX, J, bY, aO, w, x, bZ, aP, b0, b1 int32
	var b2, b3, b4, q, b5, b6, b7, b8, b9, ca, K, ab, ac, ad, ae, aQ int32
	var cb, cc, cd, ce, cf, cg, ch, aR, ci, cj, af, ck, aS, cl, cm, aT int32
	var cn, co, cp, cq, cr, cs, ct, r, cu, cv, cw, aU, aV, cx, ag, cy int32
	var d, c, ah, cz, cA, cB, o, cC, ai, cD, cE, cF, cG, cH, L, cI int32
	var cJ, cK, cL, N, aj, ak, al, cM, cN, cO, cP, cQ, cR, cS, cT, aW int32
	var aX, cU, cV, aY, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, aZ int32
	var c6, y, c7, a0, am, c8, a1, c9, da, db, dc, dd, a2, de, df, P int32
	var a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, an, dp, a5, dq, dr int32
	var a6, ds, dt, du, dv, dw, dx, dy, a7, dz, dA, dB, a8, dC, z, dD int32
	var A, dE, a9, dF, dG, dH, dI, dJ, Q, dK, dL, dM, dN, ao, ap, aq int32
	var ar, dO, dP, dQ, dR, dS, dT, dU, dV, ba, bb, dW, dX, B, dY, dZ int32
	var d0, d1, d2, d3, d4, R, d5, d6, d7, bc, d8, S, d9, T, ea, eb int32
	var ec, ed, ee, s, ef, eg, eh, ei, ej, ek, as, U, at, V, au, bd int32
	var el, em, en, eo, ep, eq, er, av, es, et, p, aw, W, ax, C, eu int32
	var be, ay, ev, bf, bg, ew, ex, az, ey, bh, aA, aB, ez, eA, bi, eB int32
	var eC, bj, bk, bl, bm, eD, eE, eF, eG, eH, eI, t, eJ, eK, eL, eM int32
	var X, aC, aD, aE, eN, bn, bo, bp, bq, eO, eP, aF, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, D, eZ, e0, e1 int32
	_ = eA
	E = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	l = l0
	n = l1
	aG = E
	f = E
	aH = E
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = E
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	F = aG
	G = aH
n:
	bK = m.G1
	if bK|F != 0 {
		goto o
	}
	v = n >> 1
p:
	bO = m.G1
	if bO != 0 {
		goto q
	}
	H = base.B2i32(v <= 0)
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	I = H
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	w = v
	x = I
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ag = l
x:
	cy = m.G1
	if cy == 0 {
		X = ag
		aC = w
		aD = x
		aE = f
		goto b
	}
	d = ag
	c = w
	ah = x
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	o = ah
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	y = f
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)&(y&1) != 0 {
		goto D
	}
	am = y
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	z = am
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	A = o
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	S = c
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
M:
	X = d
	aC = S
	aD = A
	aE = z
b:
	eN = m.G1
	if eN == 0 {
		goto N
	}
	bn = X
	bo = aC
	bp = aD
	bq = aE
O:
	eO = m.G1
	if eO == 0 {
		goto P
	}
	aF = bn
Q:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bw
	n = bA
	aG = bx
	f = by
	aH = bz
	goto j
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = G
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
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
	e = bH
	goto l
m:
	bJ = m.G0
	Y = bJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	F = base.B2i32(n&1 == 0)
	G = Y
	goto n
o:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(e == aI) != 0 {
		goto U
	}
	aJ = n
V:
	v = aJ
	goto p
U:
	m.StepsLeft = b - 1
	bM = Fn4175(m, n)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = l
		h = n
		i = F
		j = f
		k = 0
		goto a
	}
	aJ = bM
	goto V
q:
	H = F
	goto r
s:
	if H != 0 {
		bn = l
		bo = v
		bp = H
		bq = f
		goto O
	}
	bQ = m.G0
	aK = 16
	Z = bQ - aK
	m.G0 = Z
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bS = Fn6862(m, bR)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aK
	I = base.B2i32(bS != 0)
	goto t
u:
	if I != 0 {
		d = l
		c = v
		ah = I
		goto y
	}
	bU = m.G0
	aa = bU - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	aN = Fn6879(m, bV)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto W
	}
	J = 0
X:
	m.G0 = aa + 16
	if J&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bY = Fn6218(m, J)
	a = m.M
	b = m.StepsLeft
	aO = bY
Z:
	w = aO
	x = G + 12
	goto v
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+32)))
	J = bX
	goto X
Y:
	aO = J<<8 | 14
	goto Z
w:
	aP = 0
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	K = l
	ab = w
	ac = 1
	ad = x
	ae = 1276
	aQ = aP
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	aR = aP
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	af = aQ
af:
	ck = m.G1
	aS = 0
	if base.B2i32(ck == aS)|base.B2i32(aR == aS) != 0 {
		goto ag
	}
	aT = K
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cx = m.G1
	if cx == aV {
		g = l
		h = w
		i = x
		j = f
		k = aV
		goto a
	}
	ag = aU
	goto x
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = b5
	ab = b6
	ac = b7
	ad = b8
	ae = b9
	aQ = ca
	goto ab
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = af
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	aU = 0
	goto c
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aR = ch
	goto ad
ae:
	m.StepsLeft = b - 1
	cj = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	af = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn2118(m, K, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aj
	}
	aT = cl
	goto ah
ai:
	aU = aT
	goto c
z:
	m.StepsLeft = b - 1
	cA = Fn4702(m)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = ah
		j = f
		k = 2
		goto a
	}
	o = cA
	goto A
B:
	ai = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	N = d
	aj = 3121
	ak = ai
	al = ai
al:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto am
	}
	aW = ai
an:
	if base.B2i32(cM == 0)|base.B2i32(aW == 0) != 0 {
		goto ao
	}
	aY = N
ap:
	cW = m.G1
	if cW == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = c
		i = o
		j = f
		k = 3
		goto a
	}
	y = aZ
	goto C
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cI
	aj = cJ
	ak = cK
	al = cL
	goto al
ar:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aX
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aZ = 0
	goto d
am:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aW = cT
	goto an
ao:
	aX = 0
	m.StepsLeft = b - 1
	cU = Fn6911(m, N, aj, ak, al, 10, aX)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ar
	}
	aY = cU
	goto ap
aq:
	aZ = aY
	goto d
D:
	a0 = base.B2i32(uint32(y>>1) < uint32(c))
	if uint32(y>>1) < uint32(c) {
		X = d
		aC = c
		aD = o
		aE = a0
		goto b
	}
	am = a0
	goto E
F:
	a1 = 0
	c9 = m.G1
	if c9 == 2 {
		goto as
	}
	P = c
	a3 = a1
at:
	dg = m.G1
	if dg == 2 {
		goto au
	}
	a4 = a1
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
	an = a3
ax:
	dp = m.G1
	a5 = 0
	if base.B2i32(dp == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
	a6 = P
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dC = m.G1
	if dC == 1 {
		g = d
		h = c
		i = o
		j = am
		k = 4
		goto a
	}
	z = a8
	goto G
as:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	df = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	P = de
	a3 = df
	goto at
aB:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = P
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = an
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	a8 = 0
	goto e
au:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a4 = dm
	goto av
aw:
	do = *(*int32)(unsafe.Add(a, _consts[34]))
	an = do
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn1339(m, an, P)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	a6 = dq
	goto az
aA:
	a8 = a6
	goto e
H:
	A = base.B2i32(o == 1) | base.B2i32(o < 0)
	goto I
J:
	a9 = 0
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	ao = z
	ap = A
	aq = c
	ar = a9
aD:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aE
	}
	ba = a9
aF:
	if base.B2i32(dO == 0)|base.B2i32(ba == 0) != 0 {
		goto aG
	}
	B = ar
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = c
		i = A
		j = z
		k = 5
		goto a
	}
	S = bc
	goto K
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ao = dK
	ap = dL
	aq = dM
	ar = dN
	goto aD
aJ:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ar
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bc = 0
	goto f
aE:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ba = dV
	goto aF
aG:
	bb = 0
	m.StepsLeft = b - 1
	dW = Fn2739(m, bb, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aJ
	}
	B = dW
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ao
	bc = B
	goto f
L:
	T = 0
	ea = m.G1
	if ea == 2 {
		goto aK
	}
	as = d
	U = 3169
	at = T
	V = 1277
	au = S
	bd = T
aL:
	el = m.G1
	if el == 2 {
		goto aM
	}
	av = T
aN:
	es = m.G1
	if es == 0 {
		goto aO
	}
	W = as
	ax = at
	C = bd
aP:
	eu = m.G1
	if W != 0 {
		goto aQ
	}
	be = 1
aR:
	ay = 0
	ev = m.G1
	if base.B2i32(ev == ay)|base.B2i32(av == ay) != 0 {
		goto aS
	}
	bf = ay
aT:
	if bf != 0 {
		goto aU
	}
	az = ax
aV:
	ey = m.G1
	if ey == 0 {
		goto aW
	}
	aA = W
	aB = U
aX:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(av == 1) != 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eM = m.G1
	if eM == 1 {
		g = d
		h = S
		i = A
		j = z
		k = 6
		goto a
	}
	goto M
aK:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(s)+20))
	as = ef
	U = eg
	at = eh
	V = ei
	au = ej
	bd = ek
	goto aL
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bm
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = C
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	goto g
aM:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	av = er
	goto aN
aO:
	et = m.G0
	p = et - 32
	m.G0 = p
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	W = base.B2i32(V == aw)
	ax = aw
	C = p
	goto aP
aQ:
	be = eu
	goto aR
aS:
	bf = be
	goto aT
aU:
	bg = 0
	m.StepsLeft = b - 1
	ew = Fn4687(m, V, au, bg, -1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bj = W
		bk = U
		bl = ax
		bm = bg
		goto h
	}
	az = ew
	goto aV
aW:
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bh
	aA = C + 8
	aB = bh
	goto aX
aY:
	m.StepsLeft = b - 1
	eA = Fn7057(m, 3995, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	bi = 1
	eB = m.G1
	if eB == bi {
		bj = aA
		bk = aB
		bl = az
		bm = bi
		goto h
	}
	goto aZ
a0:
	m.G0 = C + 32
	goto g
N:
	m.G0 = G + 16
	m.StepsLeft = b
	return X
P:
	eP = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = eP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, aF, 16848507, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		g = aF
		h = bo
		i = bp
		j = bq
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, c, i, r, s, T int32
	var U, V, W, X, Y, Z, d, aa, v, ab, ac, w, j, x, y, ad int32
	var ae, af, z, ag, A, B, ah, ai, t, aj, C, ak, al, k, am, D int32
	var an, ao, E, ap, aq, l, ar, as, at, F, au, av, n, aw, ax, ay int32
	var G, az, aA, o, aB, aC, aD, H, aE, aF, p, aG, aH, aI, I, aJ int32
	var aK, u, aL, aM, aN, e, f, aO, aP, aQ, aR, aS, aT, q, aU, aV int32
	var aW int32
	g = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	c = l0
	i = l1
	r = l2
	s = l3
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	d = g
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	w = g
	j = g
	x = g
	y = g
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(d == A) != 0 {
		goto j
	}
	t = c
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	C = t
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	k = C
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	E = k
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	l = E
u:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	F = l
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	n = F
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
	}
	G = n
E:
	az = m.G1
	if az == 0 {
		goto F
	}
	o = G
G:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	H = o
K:
	aE = m.G1
	if aE == 0 {
		goto L
	}
	p = H
M:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	aI = m.G1
	if aI == 0 {
		goto P
	}
	I = p
Q:
	aJ = m.G1
	if aJ == 0 {
		goto R
	}
	u = I
S:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = P
	i = Q
	r = R
	s = S
	goto c
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = b
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = Z
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	w = ac
	j = v & 3
	x = v
	y = base.B2i32(i != -1)
	goto g
h:
	if j|y == 0 {
		C = c
		goto m
	}
	if j == 3 {
		E = c
		goto s
	}
	if c == w {
		F = c
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if af != 0 {
		H = c
		goto K
	}
	if j != 0 {
		goto W
	}
	z = 1
X:
	if z == 0 {
		I = c
		goto Q
	}
	goto i
W:
	z = x & 4
	goto X
j:
	B = 0
	m.StepsLeft = b - 1
	ah = Fn2077(m, c, i, r, s, c, B)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		e = c
		f = B
		goto a
	}
	t = ah
	goto k
l:
	m.StepsLeft = b
	return t
n:
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, k, 16819923, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	an = m.G1
	if an == D {
		e = k
		f = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn2269(m, l, 16820136, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = l
		f = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn2269(m, n, 16819887, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = n
		f = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn2269(m, o, 16935103, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		e = o
		f = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn2269(m, p, 16820041, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		e = p
		f = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aK = *(*int32)(unsafe.Add(a, _consts[36]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn2269(m, u, 16819962, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = u
		f = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, I, J, K, L, N, ac, ad, f, aO, aP, aQ, aR, aS, aT, aU int32
	var g, aV, aW, aX, x, h, aY, ae, aZ, a0, O, a1, y, a2, a3, a4 int32
	var z, a5, a6, af, a7, A, a8, a9, B, ba, P, bb, bc, bd, be, bf int32
	var q, bg, bh, bi, bj, bk, Q, R, C, ag, ah, bl, bm, bn, bo, bp int32
	var bq, br, ai, bs, bt, S, aj, bu, bv, bw, T, U, bx, ak, by, bz int32
	var al, bA, bB, bC, bD, bE, bF, bG, r, bH, bI, bJ, am, bK, i, bL int32
	var an, bM, bN, ao, bO, D, bP, E, bQ, bR, ap, j, F, s, G, bS int32
	var V, bT, bU, bV, bW, bX, t, bY, bZ, b0, b1, b2, W, X, H, aq int32
	var ar, b3, b4, b5, b6, b7, b8, b9, as, ca, cb, Y, at, cc, cd, ce int32
	var Z, aa, cf, au, cg, ch, av, ci, cj, ck, cl, cm, cn, co, u, cp int32
	var cq, cr, aw, cs, v, ct, ab, cu, cv, ax, ay, cw, cx, cy, az, cz int32
	var k, l, n, o, p, cA, cB, cC, cD, cE, cF, e, cG, cH, cI int32
	w = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	I = l1
	J = l2
	K = l3
	L = l4
	N = l5
	ac = w
	ad = w
	f = w
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	g = w
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	x = ac
	h = ad
j:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(g == ae) != 0 {
		goto k
	}
	O = x
l:
	a1 = m.G1
	if a1 != 0 {
		goto m
	}
	y = base.B2i32(O&-3 == 0)
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	z = y
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	A = z
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	B = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	i = B
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	D = f
x:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	ap = c
z:
	j = ap
	F = i
	s = h
	G = D
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	v = s
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	ay = F
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
	az = j
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	I = aN
	J = aG
	K = aH
	L = aI
	N = aJ
	ac = aK
	ad = aL
	f = aM
	goto f
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = p
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 36
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto h
i:
	aW = *(*int32)(unsafe.Add(a, _consts[39]))
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	x = aX
	h = aW
	goto j
k:
	m.StepsLeft = b - 1
	aZ = Fn4349(m, c, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = x
		n = h
		o = f
		p = 0
		goto a
	}
	O = aZ
	goto l
m:
	y = O
	goto n
o:
	if y != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[41]))
		z = a4
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[40]))
	j = c
	F = y
	s = a3
	G = f
	goto b
q:
	m.StepsLeft = b - 1
	a6 = Fn4349(m, c, z)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		k = c
		l = z
		n = h
		o = f
		p = af
		goto a
	}
	A = a6
	goto r
s:
	if A&-3 == 0 {
		j = c
		F = A
		s = h
		G = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[39]))
	B = a9
	goto t
u:
	P = 0
	bb = m.G1
	if bb == 2 {
		goto H
	}
	Q = B
	R = 48
	C = 17886768
	ag = P
	ah = P
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	ai = P
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	T = ag
	U = ah
M:
	bx = m.G1
	ak = 0
	if base.B2i32(bx == ak)|base.B2i32(ai == ak) != 0 {
		goto N
	}
	al = C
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
		k = c
		l = B
		n = h
		o = f
		p = 2
		goto a
	}
	i = am
	goto v
H:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Q = bg
	R = bh
	C = bi
	ag = bk
	ah = bj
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
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	am = 0
	goto c
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = br
	goto K
L:
	bt = m.G0
	S = bt - 16
	m.G0 = S
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aj
	bu = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	T = bw
	U = S
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn2750(m, T, Q, R, C)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	al = by
	goto O
P:
	m.G0 = U + 16
	am = al
	goto c
w:
	an = i + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if bM&1 != 0 {
		goto R
	}
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bN
S:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 10
	bO = *(*int32)(unsafe.Add(a, _consts[42]))
	D = bO
	goto x
R:
	ao = an
	goto S
y:
	E = 0
	m.StepsLeft = b - 1
	bQ = Fn2120(m, i, c, D, E, E, E, 2, E)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = c
		l = i
		n = h
		o = D
		p = 3
		goto a
	}
	ap = bQ
	goto z
A:
	V = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	W = s
	X = 48
	H = 17886768
	aq = V
	ar = V
U:
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	as = V
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	Z = aq
	aa = ar
Y:
	cf = m.G1
	au = 0
	if base.B2i32(cf == au)|base.B2i32(as == au) != 0 {
		goto Z
	}
	av = H
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cs = m.G1
	if cs == 1 {
		k = j
		l = F
		n = s
		o = G
		p = 4
		goto a
	}
	v = aw
	goto B
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = bY
	X = bZ
	H = b0
	aq = b2
	ar = b1
	goto U
ac:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aw = 0
	goto d
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = b9
	goto W
X:
	cb = m.G0
	Y = cb - 16
	m.G0 = Y
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = at
	cc = *(*int32)(unsafe.Add(a, uint32(at+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	Z = ce
	aa = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	cg = Fn2750(m, Z, W, X, H)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ac
	}
	av = cg
	goto aa
ab:
	m.G0 = aa + 16
	aw = av
	goto d
C:
	ab = v + 20
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if cu&1 != 0 {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ax = cv
ae:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 10
	ay = ab
	goto D
ad:
	ax = ab
	goto ae
E:
	m.StepsLeft = b - 1
	cx = Fn2120(m, v, j, I, J, K, L, 2, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = j
		l = ay
		n = v
		o = G
		p = 5
		goto a
	}
	az = cx
	goto F
G:
	m.StepsLeft = b
	return az
}
func Fn2179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aU, aV, aW, aX, aY, v, aZ, a0, a1, a2, a3, c, e, F, ar int32
	var g, a4, a5, a6, a7, a8, a9, ba, f, bb, q, bc, G, H, w, bd int32
	var as, be, at, bf, bg, bh, au, I, bi, av, aw, V, J, h, bj, K int32
	var W, X, bk, ax, bl, bm, ay, bn, az, bo, x, aA, r, Y, bp, s int32
	var bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, bA, d, aB, aC, L int32
	var Z, N, bB, bC, bD, bE, bF, bG, bH, aa, bI, ab, bJ, aD, aE, O int32
	var ac, bK, ad, ae, af, aF, bL, y, P, Q, R, S, bM, aG, bN, bO int32
	var ag, bP, ah, ai, aj, ak, al, bQ, bR, aH, bS, aI, T, bT, aJ, aK int32
	var aL, aM, aN, aO, bU, bV, bW, bX, bY, bZ, u, b0, b1, b2, aP, b3 int32
	var i, b4, U, b5, b6, b7, b8, z, A, B, C, b9, ca, cb, am, an int32
	var ao, ap, cc, cd, ce, aQ, aR, aS, aT, cf, cg, aq, ch, ci, cj, j int32
	var k, l, n, o, p, ck, cl, cm, cn, co, cp, D, cq, cr, cs int32
	E = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	c = l0
	e = l1
	F = E
	ar = E
	g = E
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	f = E
k:
	bb = m.G1
	if bb != 0 {
		goto l
	}
	q = base.B2i32(c == 0)
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	H = F
	w = q
o:
	bd = m.G1
	if w != 0 {
		goto p
	}
	as = 1
q:
	if as != 0 {
		goto r
	}
	I = H
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	V = I
	J = w
	h = g
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	X = V
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	ay = X
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	r = ay
	Y = J
C:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	i = e
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	U = Y
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	z = i
	A = r
	B = U
	C = h
c:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	am = z
	an = A
	ao = B
	ap = C
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	ce = m.G1
	if ce == 0 {
		goto R
	}
	aQ = am
	aR = an
	aS = ao
	aT = ap
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	aq = c
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	cj = m.G1
	if cj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aZ
	e = a3
	F = a0
	ar = a1
	g = a2
	goto i
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = p
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto k
l:
	q = ar
	goto m
n:
	if q != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	if c&3 != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		z = e
		A = G
		B = q
		C = g
		goto c
	}
	H = G
	w = base.B2i32(G&16415 != 16389)
	goto o
p:
	as = bd
	goto q
r:
	be = m.G1
	at = 0
	if base.B2i32(be == at)|base.B2i32(f == at) != 0 {
		goto Y
	}
Z:
	bg = m.G1
	if bg != 0 {
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bh
ab:
	I = au
	goto s
Y:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = e
		l = H
		n = w
		o = g
		p = 0
		goto a
	}
	goto Z
aa:
	au = H
	goto ab
t:
	if I&31 != 12 {
		am = e
		an = I
		ao = w
		ap = g
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = av & -2
	V = aw
	J = aw
	h = av
	goto u
v:
	K = V
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17887508 {
		ay = K
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto ac
	}
	X = W
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, J, 17887508)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bl = m.G1
	if bl == ax {
		j = c
		k = e
		l = X
		n = J
		o = h
		p = ax
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	az = c + 20
	if h&1 == 0 {
		goto ad
	}
	x = az
ae:
	aA = base.B2i32(x == 0)
	if x == 0 {
		aQ = e
		aR = x
		aS = aA
		aT = h
		goto S
	}
	r = x
	Y = aA
	goto C
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	x = bo
	goto ae
D:
	s = 0
	bq = m.G1
	if bq == 2 {
		goto af
	}
	d = e
	aB = s
	aC = s
	L = s
	Z = s
	N = s
ag:
	bB = m.G1
	if bB == 2 {
		goto ah
	}
	aa = s
ai:
	bI = m.G1
	if bI != 0 {
		goto aj
	}
	ab = base.B2i32(d == 0)
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	O = ab
	ac = aC
am:
	bK = m.G1
	if bK == 0 {
		goto an
	}
	y = O
	P = ac
	Q = L
	R = Z
	S = N
ao:
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(aa == aG) != 0 {
		goto ap
	}
	ag = P
aq:
	bP = m.G1
	if bP == 0 {
		goto ar
	}
as:
	ah = y
	ai = ag
	aj = Q
	ak = R
	al = S
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(aa == 1) != 0 {
		goto at
	}
	aI = d
au:
	T = aI
d:
	bT = m.G1
	if bT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		j = c
		k = e
		l = r
		n = Y
		o = h
		p = 2
		goto a
	}
	i = aP
	goto E
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bv
	aB = bw
	aC = bA
	L = bx
	Z = by
	N = bz
	goto ag
g:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aO
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aP = 0
	goto f
ah:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aa = bH
	goto ai
aj:
	ab = aB
	goto ak
al:
	if ab != 0 {
		T = d
		goto d
	}
	if d&3 != 0 {
		T = d
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = aD & 2048
	if aE != 0 {
		T = d
		goto d
	}
	O = aD & 16789504
	ac = aE
	goto am
an:
	if O != 0 {
		ah = O
		ai = ac
		aj = L
		ak = Z
		al = N
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = d + 16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af <= ad {
		ah = ad
		ai = af
		aj = L
		ak = ae
		al = N
		goto e
	}
	aF = d + 20
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = ad
	P = af
	Q = bL
	R = ae
	S = aF
	goto ao
ap:
	m.StepsLeft = b - 1
	bN = Fn2886(m, Q, y, 4, P)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aJ = y
		aK = P
		aL = Q
		aM = R
		aN = S
		aO = 0
		goto g
	}
	ag = bN
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(S))) = ag
	goto as
at:
	m.StepsLeft = b - 1
	bR = Fn4351(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bS = m.G1
	if bS == aH {
		aJ = ah
		aK = ai
		aL = aj
		aM = ak
		aN = al
		aO = aH
		goto g
	}
	aI = bR
	goto au
av:
	aP = T
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	U = base.B2i32(i == 0)
	goto G
H:
	if U != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn2743(m, c, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = c
		k = i
		l = r
		n = U
		o = h
		p = 3
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = -1
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = c
		k = z
		l = A
		n = B
		o = C
		p = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16831056)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = c
		k = am
		l = an
		n = ao
		o = ap
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cg
	goto U
V:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16831044, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aq
		k = aQ
		l = aR
		n = aS
		o = aT
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2190(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var aq, o, p, q, i, f, g, aY, aZ, a0, a1, a2, a3, a4, r, a5 int32
	var j, a6, a7, ar, as, y, ag, k, a8, s, at, ah, ai, aj, a9, au int32
	var ba, bb, av, z, bc, aw, bd, ak, A, t, be, l, ax, ay, az, aA int32
	var aB, u, B, C, aC, n, v, aD, bf, aE, bg, bh, aF, bi, bj, D int32
	var w, bk, al, bl, bm, bn, bo, bp, E, bq, br, bs, bt, F, am, an int32
	var ao, bu, bv, bw, bx, by, bz, bA, bB, aG, aH, bC, bD, aI, bE, bF int32
	var bG, bH, bI, bJ, bK, G, bL, bM, bN, aJ, aK, bO, ap, bP, H, I int32
	var J, K, L, N, O, bQ, bR, P, bS, bT, bU, x, Q, R, S, T int32
	var U, V, W, bV, bW, bX, X, Y, Z, aa, ab, ac, ad, ae, af, bY int32
	var bZ, b0, b1, b2, b3, h, b4, b5, b6 int32
	d = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	c = l0
	aq = d
	o = d
	p = d
	q = d
	i = d
	f = d
	g = d
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	r = d
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	j = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	y = j
	ag = o
	k = p
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	ai = ag
	aj = q
o:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(r == au) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	av = ai
	z = aj
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	A = y
	t = av
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	az = A
	aA = t
	aB = k
	u = z
	B = i
	C = g
w:
	aC = az
	n = aA
	v = aB
	aD = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto y
	}
	D = aC
	w = aD
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	ap = D
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	H = ap
	I = n
	J = v
	K = u
	L = B
	N = w
	O = C
c:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	P = c
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	x = P
	Q = H
	R = I
	S = J
	T = K
	U = L
	V = N
	W = O
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aQ
	aq = aX
	o = aR
	p = aS
	q = aT
	i = aU
	f = aV
	g = aW
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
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
	r = a4
	goto i
j:
	j = aq
	goto k
l:
	if j != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	if c&3 != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	y = as
	ag = as
	k = ar
	goto m
n:
	s = ag
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(s == 17887572)
	if s == 17887572 {
		av = s
		z = at
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if ah != 0 {
		s = ah
		goto L
	}
	ai = ah
	aj = at
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, y, 17887572)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = c
		Y = y
		Z = ai
		aa = k
		ab = aj
		ac = i
		ad = f
		ae = g
		af = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	if k&1 == 0 {
		goto M
	}
	ak = aw
N:
	A = base.B2i32(ak == 0)
	t = ak
	goto u
M:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ak = bd
	goto N
v:
	if A != 0 {
		H = A
		I = t
		J = k
		K = z
		L = i
		N = f
		O = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = base.B2i32(l == 10)
	if l == 10 {
		H = ax
		I = t
		J = k
		K = z
		L = l
		N = f
		O = g
		goto c
	}
	ay = 0
	az = ax
	aA = ay
	aB = ay
	u = l + 12
	B = l
	C = l + 20
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE&8192 == 0 {
		goto O
	}
	if uint32(n) < uint32(int32(uint32(aE)>>15)&127) {
		aF = u
		goto d
	}
P:
	m.StepsLeft = b
	return c
d:
	bi = *(*int32)(unsafe.Add(a, _consts[43]))
	bj = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	D = bj
	w = bi
	goto z
O:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg <= n {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bh
	goto d
A:
	al = 0
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	F = D
	am = w
	an = al
	ao = al
R:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto S
	}
	aG = al
T:
	if base.B2i32(bu == 0)|base.B2i32(aG == 0) != 0 {
		goto U
	}
	aI = F
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	bO = m.G1
	if bO == aK {
		X = c
		Y = D
		Z = n
		aa = v
		ab = u
		ac = B
		ad = w
		ae = C
		af = aK
		goto a
	}
	ap = aJ
	goto B
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bq
	am = br
	an = bs
	ao = bt
	goto R
X:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	aJ = 0
	goto e
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto T
U:
	aH = 0
	m.StepsLeft = b - 1
	bC = Fn6911(m, F, am, an, ao, 10, aH)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto X
	}
	aI = bC
	goto V
W:
	aJ = aI
	goto e
C:
	aC = ap
	n = n + 1
	v = v + 4
	aD = w
	goto x
D:
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	P = bR
	goto E
F:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16794118, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		X = P
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn2296(m, x, 16794152)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		X = x
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		af = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, c int32
	var S, T, q, ar, as, r, s, a3, a4, a5, a6, a7, a8, a9, t, ba int32
	var bb, at, i, j, bc, bd, au, av, U, k, u, be, v, aw, V, W int32
	var X, bf, ax, bg, bh, C, D, bi, ay, bj, e, Y, bk, l, az, aA int32
	var bl, bm, Z, aa, bn, E, F, G, H, I, bo, aB, bp, bq, br, bs int32
	var bt, n, bu, bv, bw, bx, by, bz, ab, J, w, ac, ad, aC, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, g, aD, K, af, x, bJ, aE, ag int32
	var bK, aF, aG, bL, bM, ah, bN, aH, ai, aj, bO, bP, aI, bQ, aJ, bR int32
	var aK, aL, aM, aN, bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, aO, aP int32
	var b1, ak, b2, p, y, z, A, B, b3, b4, b5, al, am, an, ao, ap int32
	var b6, b7, aq, b8, b9, ca, L, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	c = l0
	S = l1
	T = l2
	q = h
	ar = h
	as = h
	r = h
	s = h
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	t = h
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	i = ar
	j = as
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	U = q
	k = i
	u = s
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	W = U
	X = r
p:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(t == ax) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	C = W
	D = X
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = c
	F = C
	G = k
	H = D
	I = u
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	ak = E
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	p = ak
	y = F
	z = G
	A = H
	B = I
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	al = p
	am = y
	an = z
	ao = A
	ap = B
c:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = al
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	c = aV
	S = a2
	T = aW
	q = aX
	ar = aY
	as = aZ
	r = a0
	s = a1
	goto h
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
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
	t = a9
	goto j
k:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	i = base.B2i32(c == 0)
	j = at
	goto l
m:
	if i != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	if c&3 != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	k = av
	u = au
	goto n
o:
	v = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(v == 17886768)
	if v == 17886768 {
		C = v
		D = aw
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if V != 0 {
		v = V
		goto H
	}
	W = V
	X = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn2295(m, k, 17886768)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = c
		N = W
		O = k
		P = X
		Q = u
		R = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	if u&1 == 0 {
		goto I
	}
	e = ay
J:
	if e == 0 {
		al = e
		am = C
		an = k
		ao = D
		ap = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 10 {
		al = e
		am = C
		an = k
		ao = D
		ap = Y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	if l == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA&8192 != 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Z = bl
	aa = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(e+44)))
	E = bn
	F = aa
	G = bk
	H = Z
	I = Y
	goto v
I:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bj
	goto J
K:
	az = 0
	Z = az
	aa = az
	goto d
L:
	Z = l + 12
	aa = int32(uint32(aA)>>15) & 127
	goto d
w:
	aB = 0
	bp = m.G1
	if bp == 2 {
		goto M
	}
	ab = I
	J = G
	w = S
	ac = T
	ad = E
	aC = aB
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	ae = aB
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	K = ab
	af = ad
	x = aC
R:
	bJ = m.G1
	if K != 0 {
		goto S
	}
	aE = 1
T:
	ag = 0
	bK = m.G1
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto U
	}
	aF = ag
V:
	if aF != 0 {
		goto W
	}
	ah = af
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	ai = K
	aj = J
Z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(ae == 1) != 0 {
		goto aa
	}
	aJ = w
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	b1 = m.G1
	if b1 == aP {
		L = E
		N = F
		O = G
		P = H
		Q = I
		R = aP
		goto a
	}
	ak = aO
	goto x
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = bu
	J = bv
	w = bw
	ac = bx
	ad = by
	aC = bz
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aO = 0
	goto e
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto P
Q:
	bI = m.G0
	g = bI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	aD = 0
	K = base.B2i32(w == aD)
	af = aD
	x = g
	goto R
S:
	aE = bJ
	goto T
U:
	aF = aE
	goto V
W:
	aG = 0
	m.StepsLeft = b - 1
	bL = Fn4687(m, w, ac, aG, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aK = K
		aL = J
		aM = af
		aN = aG
		goto f
	}
	ah = bL
	goto X
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn7057(m, 3995, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bQ = m.G1
	if bQ == aI {
		aK = ai
		aL = aj
		aM = ah
		aN = aI
		goto f
	}
	aJ = bP
	goto ab
ac:
	m.G0 = x + 32
	aO = aJ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = b
	return ak
z:
	m.StepsLeft = b - 1
	Fn2296(m, p, 16813714)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = p
		N = y
		O = z
		P = A
		Q = B
		R = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16813677, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		L = aq
		N = am
		O = an
		P = ao
		Q = ap
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ap, aq, ar, as, at, l, au, av, aw, L, n, o, ax, ay, az int32
	var aA, aB, aC, aD, N, aE, aF, O, p, P, aG, aH, h, aI, Q, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, q, r, R, S, s int32
	var T, aU, aV, aW, aX, aY, aZ, a0, t, a1, a2, U, u, v, a3, V int32
	var W, X, Y, w, e, x, y, Z, a4, aa, a5, z, ab, i, A, B int32
	var g, C, a6, ac, ad, ae, a7, a8, a9, ba, bb, D, bc, bd, be, j int32
	var E, F, bf, bg, bh, bi, bj, bk, bl, G, bm, af, bn, bo, H, bp int32
	var ag, bq, br, ah, ai, bs, bt, bu, bv, bw, bx, I, by, bz, bA, bB int32
	var bC, k, bD, J, bE, aj, bF, ak, bG, al, am, bH, bI, bJ, bK, bL int32
	var bM, f, bN, bO, bP, an, bQ, ao, bR, bS, bT, bU, bV, bW, bX, K int32
	var bY, bZ, b0 int32
	c = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	L = l0
	n = l2
	o = l3
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	N = c
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	h = L
j:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(N == Q) != 0 {
		goto k
	}
	ao = h
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = au
	n = aw
	o = av
	goto f
n:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	m.StepsLeft = b
	return 0
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = aD
	goto h
i:
	aF = m.G0
	O = 16
	p = aF - O
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aH = Fn6861(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + O
	h = base.B2i32(aH != 0)
	goto j
k:
	aJ = m.G1
	if aJ == 2 {
		goto o
	}
	q = h
	r = o
	R = c
	S = c
	s = n
	T = c
p:
	aU = m.G1
	if aU == 2 {
		goto q
	}
	t = c
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	Y = c
	w = R
	e = S
	x = c
	y = T
	Z = c
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	C = e
v:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(t == ac) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	k = C
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
	ak = k
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = m.G1
	if bQ == 1 {
		goto n
	}
	ao = an
	goto l
o:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aQ
	r = aP
	R = aT
	S = aR
	s = aO
	T = aS
	goto p
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = am
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	an = 0
	goto b
q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	t = a0
	goto r
s:
	a2 = m.G0
	U = 16
	u = a2 - U
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	a3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	V = *(*int32)(unsafe.Add(a, uint32(a3+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = W & 2147418113
	Y = base.B2i32(X == 858980353)
	w = v
	e = V
	x = X
	y = u
	Z = W
	goto t
u:
	if Y != 0 {
		g = e
		goto a
	}
	if x == 1145307137 {
		g = e
		goto a
	}
	if Z&2 == 0 {
		goto D
	}
	i = e
	A = x
E:
	if A == 858980353 {
		g = i
		goto a
	}
	if A == 1145307137 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if B != 0 {
		k = B
		goto z
	}
	g = B
a:
	C = g
	goto v
D:
	aa = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	z = a5 & -4
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab&2 == 0 {
		aa = z
		goto F
	}
	i = z
	A = ab & 2147418113
	goto E
w:
	ad = 2
	ae = 0
	a7 = m.G1
	if a7 == ad {
		goto G
	}
	j = 16831550
	E = ad
	F = ae
H:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	G = ae
J:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(G == af) != 0 {
		goto K
	}
	H = j
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(G == 1) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bB = m.G1
	if bB == 1 {
		al = C
		am = 0
		goto c
	}
	goto x
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = bc
	E = bd
	F = be
	goto H
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = F
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto P
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	G = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = Fn7126(m, j, E, F)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ah = j
		ai = 0
		goto d
	}
	H = bn
	goto L
M:
	m.StepsLeft = b - 1
	Fn2398(m, H)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		ah = H
		ai = ag
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = 0
	m.StepsLeft = b - 1
	bE = Fn7049(m, w, k, s, r, q, J, J, J)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bF = m.G1
	if bF == aj {
		al = k
		am = aj
		goto c
	}
	ak = bE
	goto B
C:
	m.G0 = y + 16
	an = ak
	goto b
m:
	m.StepsLeft = b
	return ao
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, c, d, Z int32
	var n, aa, o, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, L, j, e int32
	var aM, aN, ab, ac, N, y, z, aO, A, O, P, aP, ad, aQ, aR, ae int32
	var aS, af, aT, Q, aU, ag, ah, p, f, R, k, aV, S, aW, aX, T int32
	var aY, q, aZ, a0, B, a1, ai, a2, a3, a4, a5, a6, C, a7, a8, a9 int32
	var ba, D, U, V, W, bb, bc, bd, be, bf, bg, bh, bi, aj, ak, bj int32
	var bk, al, bl, bm, bn, bo, bp, bq, br, E, bs, bt, bu, am, bv, g int32
	var bw, F, bx, by, bz, bA, X, bB, an, ao, ap, aq, Y, ar, bC, r int32
	var G, H, I, J, bD, bE, bF, s, t, u, v, w, x, bG, bH, bI int32
	var bJ, bK, bL, l, bM, bN, bO int32
	K = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	d = l1
	Z = l2
	n = l3
	aa = K
	o = K
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = K
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	j = Z
	e = aa
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	N = j
	y = n
	z = o
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	P = N
n:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(i == ad) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	ae = P
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	p = c
	f = ae
	R = y
	k = z
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	T = R
v:
	aY = m.G1
	if aY != 0 {
		goto w
	}
	q = T & -3
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	B = p
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	g = B
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	F = f
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	ao = g
	ap = F
I:
	aq = ao
	Y = d
	ar = ap
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	r = aq
	G = Y
	H = ar
	I = q
	J = k
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ax
	d = aC
	Z = ay
	n = az
	aa = aA
	o = aB
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto h
i:
	aL = m.G0
	L = aL - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	j = base.B2i32(c == 0)
	e = L
	goto j
k:
	if j != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	if c&3 != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	N = ac
	y = ac
	z = ab
	goto l
m:
	A = N
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17887064 {
		ae = A
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if O != 0 {
		A = O
		goto O
	}
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, y, 17887064)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		s = c
		t = d
		u = P
		v = y
		w = z
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = c + 20
	if z&1 == 0 {
		goto P
	}
	Q = af
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ag = d + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	p = Q
	f = ag
	R = ah
	k = aU
	goto t
P:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	Q = aT
	goto Q
u:
	S = 1
	m.StepsLeft = b - 1
	aW = Fn6899(m, k, 141, S, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == S {
		s = p
		t = d
		u = f
		v = R
		w = k
		x = S
		goto a
	}
	T = aW
	goto v
w:
	q = T
	goto x
y:
	if q != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(p)))
		B = a0
		goto z
	}
	aq = p
	Y = 0
	ar = f
	goto J
A:
	ai = 2
	a2 = m.G1
	if a2 == ai {
		goto R
	}
	D = B
	U = 1
	V = f
	W = ai
S:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto T
	}
	aj = 0
U:
	if base.B2i32(bb == 0)|base.B2i32(aj == 0) != 0 {
		goto V
	}
	al = D
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		s = B
		t = d
		u = f
		v = q
		w = k
		x = 2
		goto a
	}
	g = am
	goto B
R:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a7
	U = a8
	V = a9
	W = ba
	goto S
Y:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	am = 0
	goto d
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto U
V:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn4695(m, D, U, V, W, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Y
	}
	al = bj
	goto W
X:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	F = base.B2i32(g == 0)
	goto D
E:
	if F != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn2743(m, d, g)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = g
		t = d
		u = F
		v = q
		w = k
		x = 3
		goto a
	}
	goto b
H:
	X = d + 12
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	an = bB & -3
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	ao = X
	ap = an
	goto I
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
L:
	m.StepsLeft = b - 1
	Fn2296(m, r, 16778210)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		s = r
		t = G
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, c, h, aa int32
	var l, n, ab, aB, aC, aD, aE, aF, aG, aH, i, aI, aJ, K, j, d int32
	var aK, aL, ac, ad, L, x, y, aM, z, N, O, aN, ae, aO, aP, af int32
	var aQ, ag, aR, P, aS, ah, aT, o, p, e, A, aU, Q, aV, aW, R int32
	var aX, q, aY, aZ, B, a0, ai, a1, a2, a3, a4, a5, C, a6, a7, a8 int32
	var a9, D, S, T, U, ba, bb, bc, bd, be, bf, bg, bh, aj, ak, bi int32
	var bj, al, bk, bl, bm, bn, bo, bp, bq, E, br, bs, bt, am, bu, f int32
	var bv, F, bw, V, W, bx, by, X, bz, Y, bA, an, ao, ap, Z, bB int32
	var r, G, H, I, bC, bD, bE, s, t, u, v, w, bF, bG, bH, bI int32
	var bJ, bK, k, bL, bM, bN int32
	J = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	h = l1
	aa = l2
	l = l3
	n = J
	ab = J
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = aa
	d = ab
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	L = j
	x = l
	y = n
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	O = L
n:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(i == ae) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	af = O
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	o = c
	p = af
	e = x
	A = y
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	R = A
v:
	aX = m.G1
	if aX != 0 {
		goto w
	}
	q = R & -3
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	B = o
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	f = B
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	F = p
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	W = F
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	X = W
c:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	an = f
	ao = X
J:
	ap = an
	Z = ao
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	r = ap
	G = Z
	H = e
	I = q
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = av
	h = aA
	aa = aw
	l = ax
	n = ay
	ab = az
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = w
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto h
i:
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	j = base.B2i32(c == 0)
	d = K
	goto j
k:
	if j != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	if c&3 != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	L = ad
	x = ad
	y = ac
	goto l
m:
	z = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17887064 {
		af = z
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if N != 0 {
		z = N
		goto P
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, x, 17887064)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = c
		t = O
		u = x
		v = y
		w = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if y&1 == 0 {
		goto Q
	}
	P = ag
R:
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ah = h + 8
	aT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	o = P
	p = 0
	e = ah
	A = aS
	goto t
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	P = aR
	goto R
u:
	Q = 1
	m.StepsLeft = b - 1
	aV = Fn6899(m, A, 141, Q, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == Q {
		s = o
		t = p
		u = e
		v = A
		w = Q
		goto a
	}
	R = aV
	goto v
w:
	q = R
	goto x
y:
	if q != 0 {
		ap = o
		Z = p
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aZ
	goto z
A:
	ai = 2
	a1 = m.G1
	if a1 == ai {
		goto S
	}
	D = B
	S = 1
	T = e
	U = ai
T:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto U
	}
	aj = 0
V:
	if base.B2i32(ba == 0)|base.B2i32(aj == 0) != 0 {
		goto W
	}
	al = D
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		s = B
		t = p
		u = e
		v = q
		w = 2
		goto a
	}
	f = am
	goto B
S:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a6
	S = a7
	T = a8
	U = a9
	goto T
Z:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	am = 0
	goto d
U:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto V
W:
	ak = 0
	m.StepsLeft = b - 1
	bi = Fn4695(m, D, S, T, U, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto Z
	}
	al = bi
	goto X
Y:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	F = base.B2i32(f == 0)
	goto D
E:
	if F != 0 {
		X = F
		goto c
	}
	V = f & 3
	if V != 0 {
		X = V
		goto c
	}
	W = V
	goto F
G:
	m.StepsLeft = b - 1
	Fn2743(m, h, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = f
		t = W
		u = e
		v = q
		w = 3
		goto a
	}
	goto H
I:
	Y = h + 12
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA & -3
	an = Y
	ao = h
	goto J
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return Z
M:
	m.StepsLeft = b - 1
	Fn2296(m, r, 16778210)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, c, t int32
	var d, e, u, ac, v, aN, aO, aP, aQ, aR, aS, aT, i, aU, l, aV int32
	var aW, ad, ae, O, C, f, aX, D, P, Q, aY, af, aZ, a0, ag, a1 int32
	var ah, a2, R, ai, a3, a4, aj, E, S, ak, al, a5, w, a6, T, x int32
	var U, n, a7, a8, a9, am, ba, an, y, bb, g, bc, ao, bd, ap, be int32
	var aq, ar, F, V, bf, bg, bh, W, G, bi, X, bj, bk, bl, bm, bn int32
	var Y, bo, bp, bq, z, as, at, br, bs, bt, bu, bv, bw, bx, au, by int32
	var av, bz, H, I, bA, aw, Z, bB, bC, j, bD, aa, ax, bE, ay, az int32
	var bF, bG, bH, bI, bJ, bK, ab, bL, bM, bN, aA, bO, J, bP, bQ, bR int32
	var A, K, L, N, bS, bT, bU, o, p, q, r, s, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3 int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	c = l0
	t = l1
	d = l2
	e = l3
	u = B
	ac = B
	v = B
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	i = B
h:
	aU = m.G1
	if aU != 0 {
		goto i
	}
	l = base.B2i32(c == 0)
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	O = u
	C = l
	f = v
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	Q = O
n:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(i == af) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	ag = Q
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	x = c
	U = ag
	n = C
t:
	a7 = m.G1
	if a7|n == 0 {
		y = x >> 1
		goto u
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	an = x
w:
	y = an
u:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	g = y - 1
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	F = y
	V = n
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	W = F
	G = V
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	J = W
G:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	A = J
	K = g
	L = G
	N = f
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aG
	t = aM
	d = aH
	e = aI
	u = aJ
	ac = aK
	v = aL
	goto f
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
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
	i = aT
	goto h
i:
	l = ac
	goto j
k:
	if l != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	O = ae
	C = ae
	f = ad
	goto l
m:
	D = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17887064 {
		ag = D
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if P != 0 {
		D = P
		goto N
	}
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, C, 17887064)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = c
		p = Q
		q = C
		r = f
		s = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = c + 20
	if f&1 == 0 {
		goto O
	}
	R = ah
P:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&8192 != 0 {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = a3
	E = a4
R:
	S = 2
	if E == 0 {
		w = S
		goto c
	}
	if e < 0 {
		goto S
	}
	if E <= e {
		w = S
		goto c
	}
	al = e
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+al<<2)))
	w = a5
c:
	if w == 2 {
		goto U
	}
	T = w
V:
	x = T
	U = R
	n = base.B2i32(T&1 == 0)
	goto t
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = a2
	goto P
Q:
	aj = d + 12
	E = int32(uint32(ai)>>15) & 127
	goto R
S:
	ak = E + e
	if 0 <= ak {
		al = ak
		goto T
	}
	w = S
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	T = a6
	goto V
v:
	m.StepsLeft = b - 1
	a9 = Fn4175(m, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	ba = m.G1
	if ba == am {
		o = x
		p = U
		q = n
		r = f
		s = am
		goto a
	}
	an = a9
	goto w
x:
	g = U
	goto y
z:
	if g == 0 {
		goto W
	}
	be = base.B2i32(y+1073741823 < 0)
	if y+1073741823 < 0 {
		W = be
		G = n
		goto E
	}
	aq = n
X:
	ar = 1
	F = g<<(uint(ar)%32) | ar
	V = aq
	goto A
W:
	ao = t + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bd | 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap
	goto X
B:
	m.StepsLeft = b - 1
	Fn1351(m, d, e, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		o = F
		p = g
		q = V
		r = f
		s = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return t
F:
	X = 0
	bj = m.G1
	if bj == 2 {
		goto Y
	}
	z = g
	as = X
	at = X
Z:
	br = m.G1
	if br == 2 {
		goto aa
	}
	au = X
ab:
	by = m.G1
	if by == 0 {
		goto ac
	}
	H = as
	I = at
ad:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	j = H
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		o = W
		p = g
		q = G
		r = f
		s = 3
		goto a
	}
	J = aA
	goto G
Y:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bo
	as = bp
	at = bq
	goto Z
ah:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	aA = 0
	goto d
aa:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	au = bx
	goto ab
ac:
	av = z >> 31
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	H = bz
	I = av ^ z - av
	goto ad
ae:
	Z = 1
	m.StepsLeft = b - 1
	bB = Fn1529(m, H, Z, Z)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == Z {
		goto ah
	}
	j = bB
	goto af
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa&16384 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = I
	ay = aa
	az = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = az
	if z < 0 {
		goto ak
	}
al:
	aA = j
	goto d
ai:
	ax = aa&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	ay = ax
	az = I
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = ay & -8193
	goto al
H:
	m.StepsLeft = b - 1
	Fn1351(m, d, e, J)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = J
		p = g
		q = G
		r = f
		s = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return t
K:
	m.StepsLeft = b - 1
	Fn2296(m, A, 16778210)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = A
		p = K
		q = L
		r = N
		s = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, e, p, am, t int32
	var q, a0, a1, a2, a3, a4, a5, a6, f, a7, u, a8, z, an, A, R int32
	var a9, ao, ap, ba, bb, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl int32
	var bm, bn, aq, bo, ar, bp, bq, br, as, bs, bt, at, au, bu, bv, bw int32
	var bx, by, bz, av, bA, bB, bC, bD, bE, aw, bF, o, bG, ax, bH, B int32
	var S, bI, ay, bJ, bK, bL, bM, bN, T, bO, bP, bQ, U, V, az, bR int32
	var bS, bT, bU, bV, bW, bX, W, bY, bZ, v, b0, C, D, b1, aA, b2 int32
	var b3, aB, b4, E, b5, X, b6, b7, aC, b8, aD, aE, b9, ca, cb, cc int32
	var cd, ce, Y, cf, cg, ch, aF, aG, ci, Z, cj, F, aa, ab, ck, cl int32
	var cm, c, G, H, cn, co, I, w, g, cp, cq, cr, cs, ct, cu, J int32
	var cv, cw, cx, cy, K, ac, ad, ae, cz, cA, cB, cC, cD, cE, cF, cG int32
	var aH, aI, cH, cI, aJ, cJ, cK, cL, cM, cN, cO, cP, L, cQ, cR, cS int32
	var aK, cT, d, cU, cV, N, cW, cX, cY, r, cZ, c0, c1, O, c2, c3 int32
	var af, P, ag, ah, c4, aL, ai, aj, ak, c5, c6, Q, c7, c8, c9, aM int32
	var aN, aO, aP, da, db, al, dc, dd, de, i, j, k, l, n, df, dg int32
	var dh, di, dj, dk, x, dl, dm, dn int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	e = l0
	p = l1
	am = y
	t = y
	q = y
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	f = y
l:
	a7 = m.G1
	if a7 != 0 {
		goto m
	}
	u = 2
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	A = u
	R = t
p:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(f == ao) != 0 {
		goto q
	}
	o = A
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	B = e
	S = R
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	Z = B
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	F = Z
	aa = o
	ab = S
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	c = F
	G = aa
	H = ab
b:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	I = G
	w = H
	g = q
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	d = I
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	N = w
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	r = N
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	O = c
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	af = O
	P = d
	ag = r
	ah = g
c:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	aL = af
	ai = P
	aj = ag
	ak = ah
O:
	c5 = m.G1
	if c5 == 0 {
		goto P
	}
	Q = aL
Q:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	c9 = m.G1
	if c9 == 0 {
		goto T
	}
	aM = Q
	aN = ai
	aO = aj
	aP = ak
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	al = aM
W:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	de = m.G1
	if de == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = aV
	p = aZ
	am = aW
	t = aX
	q = aY
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = n
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto l
m:
	u = am
	goto n
o:
	switch e {
	case 0:
		af = e
		P = u
		ag = t
		ah = q
		goto c
	case 1:
	case 2, 3:
		c = e
		G = u
		H = t
		goto b
	default:
		F = e
		aa = u
		ab = t
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	an = base.B2i32(z == 2)
	if z == 2 {
		c = e
		G = z
		H = an
		goto b
	}
	A = z
	R = an
	goto p
q:
	ap = 0
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	h = A
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	aq = ap
ad:
	bo = m.G1
	if bo != 0 {
		goto ae
	}
	ar = base.B2i32(h == 0)
af:
	bp = m.G1
	if bp == 0 {
		goto ag
	}
ah:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
	at = h
aj:
	au = at
ak:
	bu = m.G1
	if bu == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		i = e
		j = A
		k = R
		l = q
		n = 0
		goto a
	}
	o = aw
	goto r
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto ab
am:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + av
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + av
	aw = 0
	goto d
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aq = bn
	goto ad
ae:
	ar = ap
	goto af
ag:
	if ar != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 == 5 {
		au = h
		goto ak
	}
e:
	goto ah
ai:
	m.StepsLeft = b - 1
	bs = Fn4370(m, h, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto am
	}
	at = bs
	goto aj
al:
	aw = au
	goto d
s:
	ax = base.B2i32(o == 2)
	if o == 2 {
		c = e
		G = o
		H = ax
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	B = bH
	S = ax
	goto t
u:
	ay = 0
	bJ = m.G1
	if bJ == 2 {
		goto an
	}
	U = B
	V = o
	az = ay
ao:
	bR = m.G1
	if bR == 2 {
		goto ap
	}
	W = ay
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	C = V
	D = az
as:
	b1 = m.G1
	aA = 0
	if base.B2i32(b1 == aA)|base.B2i32(W == aA) != 0 {
		goto at
	}
	aB = C
au:
	b4 = m.G1
	if b4 != 0 {
		goto av
	}
	E = D + 8
aw:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	aC = E
ay:
	b8 = m.G1
	if b8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ci = m.G1
	if ci == aG {
		i = B
		j = o
		k = S
		l = q
		n = aG
		goto a
	}
	Z = aF
	goto v
an:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = bO
	V = bQ
	az = bP
	goto ao
g:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = D
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aF = 0
	goto f
ap:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto aq
ar:
	bZ = m.G0
	v = bZ - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b0
	C = v + 8
	D = v
	goto as
at:
	m.StepsLeft = b - 1
	b2 = Fn5880(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aD = C
		aE = 0
		goto g
	}
	aB = b2
	goto au
av:
	E = aB
	goto aw
ax:
	X = 1
	m.StepsLeft = b - 1
	b6 = Fn4361(m, X, E, U)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == X {
		aD = E
		aE = X
		goto g
	}
	aC = b6
	goto ay
az:
	m.G0 = D + 16
	aF = aC
	goto f
w:
	m.StepsLeft = b
	return Z
y:
	m.StepsLeft = b - 1
	Fn6875(m, F, 0, 3)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = F
		j = aa
		k = ab
		l = q
		n = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	I = co
	w = base.B2i32(c != 1)
	g = p + 4
	goto C
D:
	cq = m.G1
	if cq == 2 {
		goto aA
	}
	K = I
	ac = 3617
	ad = w
	ae = g
aB:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	aH = 0
aD:
	if base.B2i32(cz == 0)|base.B2i32(aH == 0) != 0 {
		goto aE
	}
	aJ = K
aF:
	cJ = m.G1
	if cJ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		i = c
		j = I
		k = w
		l = g
		n = 3
		goto a
	}
	d = aK
	goto E
aA:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cv
	ac = cw
	ad = cx
	ae = cy
	goto aB
aH:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aI
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aK = 0
	goto h
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto aD
aE:
	aI = 0
	m.StepsLeft = b - 1
	cH = Fn6911(m, K, ac, ad, ae, 10, aI)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aH
	}
	aJ = cH
	goto aF
aG:
	aK = aJ
	goto h
F:
	if d == 10 {
		aL = c
		ai = d
		aj = w
		ak = g
		goto O
	}
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	N = cV
	goto G
H:
	m.StepsLeft = b - 1
	cX = Fn4349(m, d, N)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = c
		j = d
		k = N
		l = g
		n = 4
		goto a
	}
	r = cX
	goto I
J:
	if r == 0 {
		aM = c
		aN = d
		aO = r
		aP = g
		goto U
	}
	c0 = base.B2i32(c != 3)
	if c != 3 {
		af = c0
		P = d
		ag = r
		ah = g
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	O = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn2415(m, d, O)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = O
		j = d
		k = r
		l = g
		n = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return P
P:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = c6
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, Q, 16876532, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = Q
		j = ai
		k = aj
		l = ak
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	al = db
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16876564, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = al
		j = aN
		k = aO
		l = aP
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, c, q, aE, r, bF int32
	var bG, bH, bI, bJ, bK, bL, f, bM, p, bN, bO, aF, aG, W, d, v int32
	var bP, w, X, Y, bQ, aH, bR, bS, aI, bT, bU, aJ, bV, Z, aK, bW int32
	var x, g, aL, aM, bX, aN, aO, bY, bZ, b0, b1, b2, aa, b3, b4, b5 int32
	var y, ab, aP, b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, ac, cf, aR int32
	var aS, cg, ch, aT, ci, cj, ck, cl, cm, cn, co, ad, cp, cq, cr, aU int32
	var aV, cs, e, ct, cu, z, cv, A, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, cE, ae, aW, aX, aY, cF, cG, cH, cI, cJ, cK, cL, af, cM, cN int32
	var ag, cO, C, D, ah, E, cP, aZ, cQ, cR, F, cS, cT, a0, a1, cU int32
	var cV, a2, cW, a3, a4, cX, a5, a6, cY, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, a7, c7, H, c8, ai, c9, da, db, dc, dd, aj, de, df, dg int32
	var ak, h, a8, dh, di, dj, dk, dl, dm, dn, al, do, dp, am, a9, I int32
	var dq, dr, ds, ba, dt, du, an, dv, J, dw, dx, bb, dy, bc, dz, bd int32
	var be, dA, dB, dC, dD, dE, dF, ao, dG, dH, dI, bf, dJ, ap, dK, bg int32
	var dL, dM, bh, dN, dO, K, dP, aq, dQ, dR, dS, dT, dU, ar, dV, dW int32
	var dX, as, i, bi, dY, dZ, d0, d1, d2, d3, d4, at, d5, d6, au, bj int32
	var L, d7, d8, d9, bk, ea, eb, av, ec, N, ed, ee, bl, ef, bm, eg int32
	var bn, bo, eh, ei, ej, ek, el, em, aw, en, eo, ep, bp, eq, ax, er int32
	var bq, es, et, br, eu, O, ay, ev, az, ew, ex, ey, ez, eA, P, eB int32
	var eC, eD, eE, Q, aA, aB, aC, eF, eG, eH, eI, eJ, eK, eL, eM, bs int32
	var bt, eN, eO, bu, eP, eQ, eR, eS, eT, eU, eV, R, eW, eX, eY, bv int32
	var eZ, aD, e0, s, S, T, U, e1, e2, e3, j, k, l, n, o, e4 int32
	var e5, e6, e7, e8, e9, V, fa, fb, fc int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto m
	}
	c = l0
	q = t
	aE = t
	r = t
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	f = t
p:
	bM = m.G1
	if bM != 0 {
		goto q
	}
	p = base.B2i32(c == 0)
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	W = q
	d = p
	v = r
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	Y = W
v:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(f == aH) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aI = Y
z:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto A
	}
	aJ = c + 20
	if v&1 == 0 {
		goto B
	}
	Z = aJ
C:
	aK = Z + 4
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = Z
	g = aK
	aL = base.B2i32(bW == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	O = c
	ay = x
H:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto I
	}
	aD = O
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	s = aD
	S = ay
	T = d
	U = g
b:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	e3 = m.G1
	if e3 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	q = bE
	aE = bC
	r = bD
	goto n
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = o
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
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
	f = bL
	goto p
q:
	p = aE
	goto r
s:
	if p != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	if c&3 != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&31 != 12 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	W = aG
	d = aG
	v = aF
	goto t
u:
	w = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17888592 {
		aI = w
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if X != 0 {
		w = X
		goto O
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn2295(m, d, 17888592)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		k = Y
		l = d
		n = v
		o = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = aI
	g = v
	aL = d
	goto D
B:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bV
	goto C
E:
	aM = bT
	goto F
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	e = x
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	z = c
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	H = z
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ap = H
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bh = ap
Y:
	dN = m.G1
	if dN == 0 {
		goto Z
	}
	K = bh
aa:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ax = K
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	br = ax
ae:
	eu = m.G1
	if eu == 0 {
		goto af
	}
	O = br
	ay = e
	goto H
P:
	aN = 2
	aO = 0
	bY = m.G1
	if bY == aN {
		goto ag
	}
	y = 16914306
	ab = aN
	aP = aO
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	aQ = aO
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	ac = aP
al:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(aQ == aR) != 0 {
		goto am
	}
	aT = y
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cs = m.G1
	if cs == aV {
		j = c
		k = x
		l = d
		n = g
		o = aV
		goto a
	}
	e = aU
	goto Q
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	y = b3
	ab = b4
	aP = b5
	goto ah
ap:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aS
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aU = 0
	goto c
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto aj
ak:
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn5826(m, ac, y, ab, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ap
	}
	aT = cg
	goto an
ao:
	aU = aT
	goto c
R:
	cu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = cu
	goto S
T:
	A = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	ae = z
	aW = A
	aX = A
	aY = A
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	af = A
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	C = ae
	D = aW
	ah = aX
	E = aY
av:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	F = C
ax:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	a0 = base.B2i32(F == 2)
az:
	if a0 != 0 {
		goto aA
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto aC
	}
	a4 = D
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		j = z
		k = e
		l = d
		n = g
		o = 2
		goto a
	}
	H = a7
	goto U
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ae = cB
	aW = cE
	aX = cC
	aY = cD
	goto ar
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a6
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a7 = 0
	goto d
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto at
au:
	cN = m.G0
	ag = cN - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	cO = Fn4330(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn6704(m, C, E, 3896)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = C
		a6 = 0
		goto e
	}
	F = cQ
	goto ax
ay:
	a0 = E
	goto az
aA:
	a1 = cS
	goto aB
aC:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(af == 1) != 0 {
		goto aF
	}
	a3 = D
aG:
	a4 = a3
	goto aD
aF:
	m.StepsLeft = b - 1
	cV = Fn5834(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cW = m.G1
	if cW == a2 {
		a5 = F
		a6 = a2
		goto e
	}
	a3 = cV
	goto aG
aE:
	m.G0 = ah + 16
	a7 = a4
	goto d
V:
	ai = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	ak = e
	h = H
	a8 = ai
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	al = ai
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	a9 = ai
	I = a8
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
aO:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(al == ba) != 0 {
		goto aP
	}
	an = h
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
aS:
	J = an
aT:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aU
	}
	bc = J
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		j = H
		k = e
		l = d
		n = g
		o = 3
		goto a
	}
	ap = bf
	goto W
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = de
	h = df
	a8 = dg
	goto aI
g:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = be
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bf = 0
	goto f
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	al = dn
	goto aK
aL:
	dp = m.G0
	am = dp - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = h
	a9 = base.B2i32(h == 0)
	I = am
	goto aM
aN:
	if a9 != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if dr&31 == 5 {
		J = h
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	dt = Fn4368(m, h, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bd = h
		be = 0
		goto g
	}
	an = dt
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = an
	goto aS
aU:
	m.StepsLeft = b - 1
	dx = Fn5907(m, ak, J)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dy = m.G1
	if dy == bb {
		bd = J
		be = bb
		goto g
	}
	bc = dx
	goto aV
aW:
	m.G0 = I + 16
	bf = bc
	goto f
X:
	bg = 1
	m.StepsLeft = b - 1
	dL = Fn5839(m, e, 16916452, bg)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bg {
		j = ap
		k = e
		l = d
		n = g
		o = 4
		goto a
	}
	bh = dL
	goto Y
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	K = dO
	goto aa
ab:
	aq = 0
	dQ = m.G1
	if dQ == 2 {
		goto aX
	}
	as = e
	i = K
	bi = aq
aY:
	dY = m.G1
	if dY == 2 {
		goto aZ
	}
	at = aq
a0:
	d5 = m.G1
	if d5 == 0 {
		goto a1
	}
	bj = aq
	L = bi
a2:
	d7 = m.G1
	if d7 == 0 {
		goto a3
	}
a4:
	d9 = m.G1
	bk = 0
	if base.B2i32(d9 == bk)|base.B2i32(at == bk) != 0 {
		goto a5
	}
	av = i
a6:
	ec = m.G1
	if ec == 0 {
		goto a7
	}
a8:
	N = av
a9:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(at == 1) != 0 {
		goto ba
	}
	bm = N
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		j = K
		k = e
		l = d
		n = g
		o = 5
		goto a
	}
	ax = bp
	goto ac
aX:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dV
	i = dW
	bi = dX
	goto aY
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = L
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bp = 0
	goto i
aZ:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = d4
	goto a0
a1:
	d6 = m.G0
	au = d6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	bj = base.B2i32(i == 0)
	L = au
	goto a2
a3:
	if bj != 0 {
		goto k
	}
	if i&3 != 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d8&31 == 5 {
		N = i
		goto a9
	}
k:
	goto a4
a5:
	m.StepsLeft = b - 1
	ea = Fn4368(m, i, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = i
		bo = 0
		goto j
	}
	av = ea
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	goto a8
ba:
	m.StepsLeft = b - 1
	ee = Fn5907(m, as, N)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bn = N
		bo = bl
		goto j
	}
	bm = ee
	goto bb
bc:
	m.G0 = L + 16
	bp = bm
	goto i
ad:
	bq = 1
	m.StepsLeft = b - 1
	es = Fn5839(m, e, 16913500, bq)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bq {
		j = ax
		k = e
		l = d
		n = g
		o = 6
		goto a
	}
	br = es
	goto ae
af:
	m.StepsLeft = b
	return e
I:
	az = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	Q = O
	aA = 3473
	aB = az
	aC = az
be:
	eF = m.G1
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	bs = az
bg:
	if base.B2i32(eF == 0)|base.B2i32(bs == 0) != 0 {
		goto bh
	}
	bu = Q
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eZ = m.G1
	if eZ == 1 {
		j = O
		k = ay
		l = d
		n = g
		o = 7
		goto a
	}
	aD = bv
	goto J
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = eB
	aA = eC
	aB = eD
	aC = eE
	goto be
bk:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bv = 0
	goto l
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bs = eM
	goto bg
bh:
	bt = 1
	m.StepsLeft = b - 1
	eN = Fn6923(m, Q, aA, aB, aC, bt)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bt {
		goto bk
	}
	bu = eN
	goto bi
bj:
	bv = bu
	goto l
K:
	m.StepsLeft = b
	return aD
L:
	m.StepsLeft = b - 1
	Fn2296(m, s, 16815667)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = s
		k = S
		l = T
		n = U
		o = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, g, c, d, aP int32
	var aQ, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, ad, H, p, ca, aR int32
	var aS, aT, ae, af, cb, aU, ag, cc, cd, ce, cf, cg, ah, ch, ci, cj int32
	var f, aV, aW, ck, cl, cm, cn, co, cp, cq, u, cr, cs, aX, I, q int32
	var ct, cu, cv, v, cw, aY, cx, aZ, cy, cz, ai, cA, w, cB, a0, cC int32
	var a1, cD, aj, cE, J, cF, cG, cH, a2, cI, cJ, a3, K, a4, cK, cL int32
	var cM, a5, cN, L, N, O, cO, cP, cQ, cR, cS, cT, ak, cU, cV, cW int32
	var a6, cX, P, cY, al, n, am, cZ, an, c0, c1, c2, c3, c4, ao, c5 int32
	var c6, c7, Q, a7, a8, c8, c9, da, db, dc, dd, de, a9, df, dg, ap int32
	var aq, ar, dh, ba, di, dj, bb, dk, dl, dm, dn, do, dp, dq, as, dr int32
	var ds, dt, bc, bd, du, R, dv, dw, S, dx, be, dy, dz, dA, dB, dC int32
	var bf, dD, dE, T, bg, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, bi int32
	var x, dO, dP, at, bj, dQ, au, bk, av, dR, bl, dS, dT, aw, dU, dV int32
	var dW, dX, dY, dZ, d0, bm, d1, d2, d3, bn, d4, U, d5, d6, d7, bo int32
	var ax, ay, d8, r, d9, ea, eb, ec, ed, y, ee, ef, eg, eh, ei, bp int32
	var bq, br, az, V, ej, ek, el, em, en, eo, ep, W, eq, er, bs, es int32
	var et, z, X, Y, eu, bt, ev, bu, ew, ex, aA, ey, Z, ez, bv, aa int32
	var eA, eB, bw, eC, A, eD, bx, by, aB, aC, eE, eF, eG, bz, eH, bA int32
	var eI, aD, aE, aF, aG, eJ, eK, eL, eM, eN, eO, B, eP, eQ, eR, bB int32
	var eS, C, eT, eU, s, eV, eW, eX, o, eY, D, eZ, bC, aH, e0, aI int32
	var e1, e2, e3, e4, e5, bD, e6, e7, E, bE, e8, e9, fa, fb, fc, fd int32
	var fe, aJ, ff, fg, bF, F, bG, fh, fi, bH, fj, fk, fl, fm, aK, fn int32
	var bI, fo, fp, bJ, bK, fq, fr, fs, ft, fu, fv, bL, fw, fx, fy, fz int32
	var fA, aL, fB, bM, aM, aN, aO, fC, fD, ab, fE, fF, fG, bN, bO, bP int32
	var bQ, fH, fI, fJ, h, i, j, k, l, fK, fL, fM, fN, fO, fP, G int32
	var fQ, fR, fS int32
	ac = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	g = l0
	c = l1
	d = l2
	aP = ac
	aQ = ac
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	e = ac
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	H = aP
	p = aQ
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	af = H
s:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(e == aU) != 0 {
		goto t
	}
	P = g
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	n = P
	am = af
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	R = am
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	S = R
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	U = S
C:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	bo = n
E:
	ax = bo
	ay = U
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	C = ax
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	s = ay
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	o = d
L:
	eY = m.G1
	if eY != 0 {
		goto M
	}
	D = base.B2i32(o == 0)
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aH = C
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	aL = aH
T:
	fB = m.G1
	if fB == 0 {
		goto U
	}
	bM = aL
	aM = D
	aN = o
	aO = s
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	ab = bM
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fG = m.G1
	if fG == 0 {
		goto aa
	}
	bN = ab
	bO = aM
	bP = aN
	bQ = aO
ab:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	fJ = m.G1
	if fJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = bW
	c = b0
	d = bX
	aP = bY
	aQ = bZ
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = l
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto o
p:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	H = base.B2i32(g == 0)
	p = ad
	goto q
r:
	if H != 0 {
		ae = H
		goto d
	}
	aR = g & 3
	if aR != 0 {
		ae = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = base.B2i32(aS&31 == 5)
	if aS&31 == 5 {
		n = g
		am = aT
		goto w
	}
	ae = aT
d:
	af = ae
	goto s
t:
	ag = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	f = g
	aV = ag
	aW = ag
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	u = ag
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	I = aV
	q = aW
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	v = I
am:
	cw = m.G1
	if v != 0 {
		goto an
	}
	aY = 1
ao:
	if aY != 0 {
		goto ap
	}
	w = v
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(u == 1) != 0 {
		goto ar
	}
	aj = f
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	J = aj
au:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 2) != 0 {
		goto av
	}
	a2 = J
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	a3 = a2
ay:
	K = a3
	a4 = w
az:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	a5 = K
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		h = g
		i = c
		j = d
		k = af
		l = 0
		goto a
	}
	P = a6
	goto u
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ch
	aV = cj
	aW = ci
	goto ag
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = O
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a6 = 0
	goto e
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ai
aj:
	cs = m.G0
	aX = cs - 16
	m.G0 = aX
	I = base.B2i32(f == 0)
	q = aX
	goto ak
al:
	if I != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu&31 == 5 {
		K = f
		a4 = I
		goto az
	}
f:
	cv = *(*int32)(unsafe.Add(a, _consts[44]))
	v = cv
	goto am
an:
	aY = cw
	goto ao
ap:
	cx = m.G1
	aZ = 0
	if base.B2i32(cx == aZ)|base.B2i32(u == aZ) != 0 {
		goto aD
	}
	ai = v
aE:
	cA = m.G1
	if cA == 0 {
		goto aF
	}
aG:
	w = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cy = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		L = f
		N = v
		O = 0
		goto b
	}
	ai = cy
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[44])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn7037(m, f, w, a0, a0, f)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		L = f
		N = w
		O = a1
		goto b
	}
	aj = cC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	J = q + 12
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn5880(m, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		L = J
		N = w
		O = 2
		goto b
	}
	a2 = cG
	goto aw
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = cJ
	goto ay
aA:
	m.StepsLeft = b - 1
	cL = Fn2559(m, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		L = K
		N = a4
		O = 3
		goto b
	}
	a5 = cL
	goto aB
aC:
	m.G0 = q + 16
	a6 = a5
	goto e
v:
	al = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	ax = P
	ay = al
	goto F
x:
	an = 0
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	Q = n
	a7 = an
	a8 = an
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	a9 = an
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	aq = a7
	ar = a8
aM:
	dh = m.G1
	ba = 0
	if base.B2i32(dh == ba)|base.B2i32(a9 == ba) != 0 {
		goto aN
	}
	bb = Q
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	du = m.G1
	if du == bd {
		h = n
		i = c
		j = d
		k = am
		l = bd
		goto a
	}
	R = bc
	goto y
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c5
	a7 = c7
	a8 = c6
	goto aI
aQ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bc = 0
	goto g
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = de
	goto aK
aL:
	dg = m.G0
	ap = dg - 16
	m.G0 = ap
	aq = ap + 12
	ar = ap
	goto aM
aN:
	m.StepsLeft = b - 1
	di = Fn5888(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aQ
	}
	bb = di
	goto aO
aP:
	m.G0 = ar + 16
	bc = bb
	goto g
z:
	if R == 0 {
		bM = n
		aM = c
		aN = d
		aO = R
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	S = dw
	goto A
B:
	be = 0
	dy = m.G1
	if dy == 2 {
		goto aR
	}
	T = S
	bg = be
aS:
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	bh = be
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	x = bg
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	av = T
aY:
	dR = m.G1
	bl = 0
	if base.B2i32(dR == bl)|base.B2i32(bh == bl) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aw = av
h:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		h = n
		i = c
		j = d
		k = S
		l = 2
		goto a
	}
	U = bn
	goto C
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	T = dD
	bg = dE
	goto aS
a3:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bn = 0
	goto i
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bh = dL
	goto aU
aV:
	dN = m.G0
	bi = dN - 16
	m.G0 = bi
	x = bi
	goto aW
aX:
	if T == 0 {
		goto a4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(T+68)))
	at = dP & 16777215
	bj = base.B2i32(255 < uint32(at))
	if bj == 0 {
		goto a5
	}
	bk = bj
a6:
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	av = bk
	goto aY
a4:
	aw = 2
	goto h
a5:
	dQ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	au = Fn1363(m, dQ, at)
	a = m.M
	b = m.StepsLeft
	if au != 2 {
		aw = au
		goto h
	}
	bk = au
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn2289(m, 16792301, x)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = x + 16
	bn = aw
	goto i
D:
	m.StepsLeft = b - 1
	d6 = Fn1877(m, n, U)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = n
		i = c
		j = d
		k = U
		l = 3
		goto a
	}
	bo = d6
	goto E
G:
	r = 0
	d9 = m.G1
	if d9 == 2 {
		goto a7
	}
	bp = r
	bq = r
	br = r
	az = r
	V = r
a8:
	ej = m.G1
	if ej == 2 {
		goto a9
	}
	W = r
ba:
	eq = m.G1
	if eq == 0 {
		goto bb
	}
	z = bp
	X = bq
	Y = br
bc:
	eu = m.G1
	if X != 0 {
		goto bd
	}
	bt = 1
be:
	if bt != 0 {
		goto bf
	}
	Z = z
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aa = X
bi:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	A = Z
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	aB = aa
	aC = V
bm:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
	bz = az
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
bq:
	bA = A
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eS = m.G1
	if eS == 1 {
		h = ax
		i = c
		j = d
		k = ay
		l = 4
		goto a
	}
	C = bB
	goto H
a7:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = ee
	bq = ef
	br = eg
	az = ei
	V = eh
	goto a8
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aG
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	bB = 0
	goto j
a9:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	W = ep
	goto ba
bb:
	er = m.G0
	bs = er - 16
	m.G0 = bs
	es = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	et = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	z = es
	X = base.B2i32(et == 0)
	Y = bs
	goto bc
bd:
	bt = eu
	goto be
bf:
	ev = m.G1
	bu = 0
	if base.B2i32(ev == bu)|base.B2i32(W == bu) != 0 {
		goto bt
	}
	aA = z
bu:
	ey = m.G1
	if ey == 0 {
		bA = aA
		goto br
	}
	Z = aA
	goto bg
bt:
	m.StepsLeft = b - 1
	ew = Fn2739(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aD = z
		aE = X
		aF = V
		aG = 0
		goto c
	}
	aA = ew
	goto bu
bh:
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn2738(m, aa, Z, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eC = m.G1
	if eC == bw {
		aD = Z
		aE = aa
		aF = V
		aG = bw
		goto c
	}
	A = eB
	goto bk
bl:
	bx = A + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = A + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aB = bx
	aC = by
	goto bm
bn:
	m.StepsLeft = b - 1
	eF = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aD = A
		aE = aB
		aF = aC
		aG = 2
		goto c
	}
	bz = eF
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	goto bq
bs:
	m.G0 = Y + 16
	bB = bA
	goto j
I:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	s = eU
	goto J
K:
	m.StepsLeft = b - 1
	eW = Fn2556(m, C, s, c, d)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = C
		i = c
		j = d
		k = s
		l = 5
		goto a
	}
	o = eW
	goto L
M:
	D = c
	goto N
O:
	if D != 0 {
		aL = C
		goto T
	}
	bC = base.B2i32(o == -1)
	if o == -1 {
		bN = bC
		bO = D
		bP = o
		bQ = s
		goto ab
	}
	aH = bC
	goto P
Q:
	aI = 0
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	E = o
	bE = aI
bw:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	aJ = aI
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
	F = bE
	bG = aI
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
bC:
	fi = m.G1
	bH = 0
	if base.B2i32(fi == bH)|base.B2i32(aJ == bH) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
bG:
	fl = m.G1
	if fl == 0 {
		goto bH
	}
	aK = F
bI:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aJ == 1) != 0 {
		goto bJ
	}
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
bM:
	fz = m.G1
	if fz == 1 {
		h = aH
		i = D
		j = o
		k = s
		l = 6
		goto a
	}
	goto R
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	E = e6
	bE = e7
	goto bw
k:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	goto bM
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aJ = fe
	goto by
bz:
	fg = m.G0
	bF = fg - 16
	m.G0 = bF
	F = bF
	bG = base.B2i32(4294967287 < uint32(E-9))
	goto bA
bB:
	if bG != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, F)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		bJ = F
		bK = 0
		goto k
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fm = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2418(m, aK, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fo = m.G1
	if fo == bI {
		bJ = aK
		bK = bI
		goto k
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = p + 16
	m.StepsLeft = b
	return aL
W:
	fD = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16877178, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ab
		i = aM
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bN
		i = bO
		j = bP
		k = bQ
		l = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, n, ab, ac, ad, aK, ae, af, aL, ag, aM, ah, bM, bN, bO int32
	var bP, bQ, bR, bS, o, bT, bU, ai, g, aj, ak, bV, aN, p, bW, bX int32
	var bY, bZ, b0, t, b1, b2, b3, b4, b5, aO, aP, aQ, al, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aR, cf, cg, u, N, O, ch, aS int32
	var ci, aT, cj, ck, am, cl, P, cm, aU, Q, cn, co, aV, cp, v, cq int32
	var aW, aX, an, ao, cr, cs, ct, aY, cu, aZ, cv, ap, aq, ar, as, cw int32
	var cx, cy, cz, cA, cB, w, cC, cD, cE, a0, cF, k, cG, a1, q, h int32
	var a2, j, a3, l, cH, R, S, cI, cJ, a4, a5, T, at, cK, au, cL int32
	var cM, cN, cO, cP, av, cQ, cR, cS, e, a6, a7, cT, cU, cV, cW, cX int32
	var cY, cZ, x, c0, c1, a8, U, r, c2, c3, c4, y, c5, a9, c6, ba int32
	var c7, c8, aw, c9, z, da, bb, db, bc, dc, ax, dd, V, de, df, dg int32
	var bd, dh, di, be, W, bf, dj, dk, dl, bg, dm, X, Y, Z, dn, do int32
	var dp, dq, dr, ds, ay, dt, du, dv, bh, bi, dw, az, dx, aA, dy, aa int32
	var aB, dz, dA, dB, i, dC, s, dD, bj, aC, dE, aD, dF, dG, dH, dI int32
	var dJ, bk, dK, dL, A, bl, dM, dN, dO, dP, dQ, dR, dS, aE, dT, dU int32
	var bm, B, bn, dV, dW, bo, dX, dY, dZ, d0, aF, d1, bp, d2, d3, bq int32
	var br, d4, d5, d6, d7, d8, d9, bs, ea, eb, ec, ed, ee, aG, ef, aH int32
	var aI, aJ, eg, bt, bu, bv, eh, ei, ej, C, D, E, F, G, H, I int32
	var J, ek, el, em, en, eo, ep, d, eq, er, es int32
	f = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	n = l0
	ab = l1
	ac = l2
	ad = f
	aK = f
	ae = f
	af = f
	aL = f
	ag = f
	aM = f
	ah = f
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	o = f
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	g = aK
	aj = aL
	ak = aM
n:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(o == aN) != 0 {
		goto o
	}
	k = ag
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	a1 = ae
	q = ah
r:
	h = n
	a2 = ad
	j = a1
	a3 = af
	l = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto t
	}
	T = a2
	at = a3
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	az = T
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aa = az
	aB = at
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	i = aa
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	s = base.B2i32(i == 0)
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	aC = h
E:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	ee = m.G1
	if ee == 0 {
		goto H
	}
	aG = aC
I:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	aH = aG
	aI = i
	aJ = s
d:
	eg = m.G1
	if eg == 0 {
		goto K
	}
	bt = aH
	bu = aI
	bv = aJ
L:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 44
	bA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bB
	ab = bL
	ac = bC
	ad = bD
	aK = bE
	ae = bF
	af = bG
	aL = bH
	ag = bJ
	aM = bI
	ah = bK
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = J
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 44
	m.StepsLeft = b
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	o = bS
	goto l
m:
	bU = m.G0
	ai = bU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	g = ai
	aj = 0
	ak = n + 12
	goto n
o:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aO = p
	aP = p
	aQ = p
	al = p
	K = p
Q:
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	L = p
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
	u = aO
	N = aP
	O = aQ
U:
	ch = m.G1
	if N != 0 {
		goto V
	}
	aS = 1
W:
	if aS != 0 {
		goto X
	}
	P = u
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	Q = N
aa:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
	v = P
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	an = Q
	ao = K
ae:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto af
	}
	aY = al
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	aZ = v
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		C = n
		D = ad
		E = ae
		F = af
		G = aj
		H = ag
		I = ah
		J = 0
		goto a
	}
	k = a0
	goto p
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aO = b1
	aP = b2
	aQ = b3
	al = b5
	K = b4
	goto Q
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = as
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a0 = 0
	goto e
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto S
T:
	ce = m.G0
	aR = ce - 16
	m.G0 = aR
	cf = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	cg = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cf
	N = base.B2i32(cg == 0)
	O = aR
	goto U
V:
	aS = ch
	goto W
X:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(L == aT) != 0 {
		goto al
	}
	am = u
am:
	cl = m.G1
	if cl == 0 {
		aZ = am
		goto aj
	}
	P = am
	goto Y
al:
	m.StepsLeft = b - 1
	cj = Fn2739(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ap = u
		aq = N
		ar = K
		as = 0
		goto c
	}
	am = cj
	goto am
Z:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn2738(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		ap = P
		aq = Q
		ar = K
		as = aV
		goto c
	}
	v = co
	goto ac
ad:
	aW = v + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = v + 12
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	an = aW
	ao = aX
	goto ae
af:
	m.StepsLeft = b - 1
	cs = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ap = v
		aq = an
		ar = ao
		as = 2
		goto c
	}
	aY = cs
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = aY
	goto ai
ak:
	m.G0 = O + 16
	a0 = aZ
	goto e
q:
	a1 = 0
	q = n + 20
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = R & 8192
	if S == 0 {
		goto an
	}
	if uint32(int32(uint32(R)>>15)&127) <= uint32(j) {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	a4 = ak
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+l)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
	T = a5
	at = S
	goto u
an:
	cI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cI <= j {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = cJ
	goto ao
v:
	au = 0
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	e = T
	a6 = au
	a7 = au
aq:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	x = au
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	U = a6
	r = a7
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	y = U
aw:
	c5 = m.G1
	if y != 0 {
		goto ax
	}
	a9 = 1
ay:
	if a9 != 0 {
		goto az
	}
	z = y
aA:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(x == 1) != 0 {
		goto aB
	}
	ax = e
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	V = ax
aE:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(x == 2) != 0 {
		goto aF
	}
	bd = V
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	be = bd
aI:
	W = be
	bf = z
aJ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(x == 3) != 0 {
		goto aK
	}
	bg = W
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dw = m.G1
	if dw == bi {
		C = h
		D = T
		E = j
		F = at
		G = l
		H = k
		I = q
		J = bi
		goto a
	}
	az = bh
	goto w
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = cQ
	a6 = cS
	a7 = cR
	goto aq
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = Z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bh = 0
	goto f
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	x = cZ
	goto as
at:
	c1 = m.G0
	a8 = c1 - 16
	m.G0 = a8
	U = base.B2i32(e == 0)
	r = a8
	goto au
av:
	if U != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c3&31 == 5 {
		W = e
		bf = U
		goto aJ
	}
g:
	c4 = *(*int32)(unsafe.Add(a, _consts[44]))
	y = c4
	goto aw
ax:
	a9 = c5
	goto ay
az:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(x == ba) != 0 {
		goto aN
	}
	aw = y
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
aQ:
	z = aw
	goto aA
aN:
	m.StepsLeft = b - 1
	c7 = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = e
		Y = y
		Z = 0
		goto b
	}
	aw = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[44])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn7037(m, e, z, bb, bb, e)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dc = m.G1
	if dc == bc {
		X = e
		Y = z
		Z = bc
		goto b
	}
	ax = db
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	V = r + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn5880(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		X = V
		Y = z
		Z = 2
		goto b
	}
	bd = df
	goto aG
aH:
	di = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = di
	goto aI
aK:
	m.StepsLeft = b - 1
	dk = Fn2559(m, W)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		X = W
		Y = bf
		Z = 3
		goto b
	}
	bg = dk
	goto aL
aM:
	m.G0 = r + 16
	bh = bg
	goto f
x:
	aA = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dy
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn2556(m, k, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = h
		D = aa
		E = j
		F = aB
		G = l
		H = k
		I = q
		J = 2
		goto a
	}
	i = dA
	goto A
B:
	s = aB
	goto C
D:
	if s != 0 {
		aG = h
		goto I
	}
	bj = base.B2i32(i == -1)
	if i == -1 {
		bt = bj
		bu = i
		bv = s
		goto L
	}
	aC = bj
	goto E
F:
	aD = 0
	dF = m.G1
	if dF == 2 {
		goto aR
	}
	A = i
	bl = aD
aS:
	dM = m.G1
	if dM == 2 {
		goto aT
	}
	aE = aD
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	B = bl
	bn = aD
aW:
	dV = m.G1
	if dV == 0 {
		goto aX
	}
aY:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(aE == bo) != 0 {
		goto aZ
	}
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
a2:
	dZ = m.G1
	if dZ == 0 {
		goto a3
	}
	aF = B
a4:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aE == 1) != 0 {
		goto a5
	}
a6:
	d3 = m.G1
	if d3 == 0 {
		goto a7
	}
a8:
	ed = m.G1
	if ed == 1 {
		C = aC
		D = i
		E = j
		F = s
		G = l
		H = k
		I = q
		J = 3
		goto a
	}
	goto G
aR:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	A = dK
	bl = dL
	goto aS
h:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = br
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	goto a8
aT:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aE = dS
	goto aU
aV:
	dU = m.G0
	bm = dU - 16
	m.G0 = bm
	B = bm
	bn = base.B2i32(4294967287 < uint32(A-9))
	goto aW
aX:
	if bn != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, B)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bq = B
		br = 0
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	d0 = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2418(m, aF, A)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d2 = m.G1
	if d2 == bp {
		bq = aF
		br = bp
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h = aG
	a2 = i
	j = j + 1
	a3 = s
	l = l + 4
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return k
M:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		C = bt
		D = bu
		E = j
		F = bv
		G = l
		H = k
		I = q
		J = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2551(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var h, ab, ac, O, P, ad, Q, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, aY, n, ae, o, af, v, g, p, aZ, ag, ah, a0, a1, T int32
	var a2, U, a3, q, r, c, ai, aj, ak, a4, s, a5, w, a6, x, a7 int32
	var y, a8, V, k, al, am, an, ao, W, ap, aq, ar, X, as, at, a9 int32
	var t, au, ba, i, Y, j, bb, bc, av, aw, bd, be, u, bf, bg, ax int32
	var bh, z, bi, bj, bk, A, B, bl, bm, bn, ay, bo, az, bp, aA, Z int32
	var C, D, E, bq, F, br, bs, bt, aa, bu, aB, bv, bw, G, H, I int32
	var J, K, L, N, bx, by, bz, bA, bB, bC, f, bD, bE, bF int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	h = l0
	ab = d
	ac = d
	O = d
	P = d
	ad = d
	Q = d
	R = d
	S = d
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	l = d
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = ab
	g = ac
	p = ad
l:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
	T = v
n:
	a2 = m.G1
	if a2 != 0 {
		goto o
	}
	U = base.B2i32(T == 0)
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	q = R
	r = S
r:
	c = T
	ai = U
	aj = P
	ak = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	i = ai
	Y = aj
	j = ak
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	u = Y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	z = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	A = c
	B = j
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ay = A
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	aA = ay
E:
	Z = aA
	C = z
	D = u
	E = B
e:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	F = g + 8
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	aa = F
I:
	bu = m.G1
	if aa != 0 {
		goto J
	}
	aB = 1
K:
	if aB == 0 {
		c = aa
		ai = C
		aj = D
		ak = E
		goto s
	}
f:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aH
	ab = aP
	ac = aI
	O = aJ
	P = aK
	ad = aL
	Q = aM
	R = aN
	S = aO
	goto h
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 36
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto j
k:
	aY = m.G0
	n = aY - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	v = n + 8
	g = n
	p = ae
	goto l
m:
	ah = 0
	m.StepsLeft = b - 1
	a0 = Fn6365(m, 1579, v, -1, ah, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = v
		H = O
		I = P
		J = Q
		K = R
		L = S
		N = ah
		goto a
	}
	T = a0
	goto n
o:
	U = O
	goto p
q:
	if U != 0 {
		goto f
	}
	q = h + 20
	r = h + 16
	goto r
t:
	s = c + 9
	if s&3 == 0 {
		k = s
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 == 0 {
		goto M
	}
	w = c + 10
	if w&3 == 0 {
		k = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		t = w
		goto c
	}
	x = c + 11
	if x&3 == 0 {
		k = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		t = x
		goto c
	}
	y = c + 12
	if y&3 == 0 {
		k = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 == 0 {
		t = y
		goto c
	}
	V = c + 13
	if V&3 != 0 {
		t = V
		goto c
	}
	k = V
b:
	al = k - 5
	am = k - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	W = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = W
		goto N
	}
	ar = ao
	X = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 != 0 {
		ar = at
		X = X + as
		goto O
	}
	t = at
c:
	au = t - s
P:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	i = s
	Y = base.B2i32(ba == 0)
	j = au
	goto u
M:
	au = 0
	goto P
v:
	if Y != 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bc != 46 {
		goto d
	}
	av = j - 1
	switch av {
	case 0:
		Z = c
		C = i
		D = av
		E = j
		goto e
	case 1:
		goto Q
	default:
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	u = be
	goto w
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bd = base.B2i32(aw == 46)
	if aw == 46 {
		Z = c
		C = i
		D = bd
		E = j
		goto e
	}
	goto d
x:
	m.StepsLeft = b - 1
	bg = Fn5841(m, i, j, u)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		G = c
		H = i
		I = u
		J = j
		K = q
		L = r
		N = ax
		goto a
	}
	z = bg
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	B = bj
	goto A
B:
	m.StepsLeft = b - 1
	bm = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, z, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = A
		H = z
		I = u
		J = B
		K = q
		L = r
		N = 2
		goto a
	}
	ay = bm
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = base.B2i32(az == 0)
	if az == 0 {
		goto f
	}
	aA = bp
	goto E
F:
	F = Z
	goto G
H:
	m.StepsLeft = b - 1
	bs = Fn6365(m, 1579, F, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		G = F
		H = C
		I = D
		J = E
		K = q
		L = r
		N = 3
		goto a
	}
	aa = bs
	goto I
J:
	aB = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bw
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn2656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, o, g int32
	var c, aj, ak, al, am, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, an int32
	var ao, L, i, x, j, br, ap, aq, N, bs, ar, bt, bu, bv, bw, bx int32
	var by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, as, at, bI, bJ, au int32
	var bK, bL, bM, bN, bO, bP, av, bQ, bR, bS, bT, bU, aw, bV, ax, d int32
	var bW, A, bX, ay, O, P, bY, bZ, b0, b1, b2, b3, b4, b5, B, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, az, aA, ce, cf, aB, cg, ch, ci, cj int32
	var ck, cl, aC, cm, cn, co, cp, cq, aD, aE, cr, aF, y, k, cs, aG int32
	var ct, cu, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, Q int32
	var cH, R, cI, cJ, aH, aI, aJ, S, cK, aK, cL, cM, cN, aL, cO, cP int32
	var aM, cQ, cR, cS, cT, cU, aN, cV, cW, cX, cY, cZ, aO, c0, T, c1 int32
	var aP, c2, U, l, c3, aQ, c4, c5, c6, c7, c8, c9, da, C, db, dc int32
	var dd, de, df, dg, dh, D, di, aR, dj, aS, dk, dl, E, dm, aT, aU int32
	var dn, do, V, dp, aV, dq, dr, ds, W, dt, du, dv, X, Y, dw, dx int32
	var dy, dz, dA, aW, dB, dC, dD, dE, dF, dG, dH, aX, aY, F, Z, G int32
	var dI, aZ, dJ, dK, a0, H, I, dL, a1, dM, dN, aa, dO, dP, dQ, ab int32
	var J, dR, dS, dT, dU, dV, dW, ac, dX, dY, dZ, K, ad, ae, d0, d1 int32
	var d2, d3, d4, d5, d6, af, d7, a2, d8, d9, ag, ea, a3, eb, ec, a4 int32
	var a5, ed, ee, ef, eg, eh, ei, ah, ej, ek, el, em, en, ai, eo, p int32
	var q, r, s, t, u, v, ep, eq, er, es, et, eu, n, ev, ew, ex int32
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	o = l0
	g = l1
	c = l2
	aj = w
	ak = w
	al = w
	am = w
n:
	bi = m.G1
	if bi == 2 {
		goto o
	}
	h = w
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = aj
	i = ak
	x = al
	j = am
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(h == ar) != 0 {
		goto u
	}
	ax = N
v:
	d = ax
d:
	bW = m.G1
	if bW != 0 {
		goto w
	}
	A = base.B2i32(c == 2)
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = A
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aF = x
B:
	y = P
	k = aF
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	T = o
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	U = T
	l = c
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	F = U
	Z = y
	G = j
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	H = F
	I = Z
L:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aa = H
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	ab = aa
	J = I
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	ai = J
f:
	eo = m.G1
	if eo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bb
	g = bh
	c = bc
	aj = be
	ak = bd
	al = bf
	am = bg
	goto n
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = v
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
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
	h = bo
	goto p
q:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	ao = -1
	L = ao
	i = an
	x = ao
	j = base.B2i32(g == 2)
	goto r
s:
	if j != 0 {
		d = L
		goto d
	}
	ap = 0
	aq = base.B2i32(g&1 == ap)
	if aq != ap {
		N = aq
		goto t
	}
	d = g >> 1
	goto d
u:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	z = g
V:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto W
	}
	as = 0
X:
	if base.B2i32(bA == 0)|base.B2i32(as == 0) != 0 {
		goto Y
	}
	au = z
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		p = o
		q = g
		r = c
		s = N
		t = x
		u = j
		v = 0
		goto a
	}
	ax = aw
	goto v
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto V
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + av
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + av
	aw = 0
	goto g
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto X
Y:
	at = 0
	m.StepsLeft = b - 1
	bI = Fn4200(m, z, at)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ab
	}
	au = bI
	goto Z
aa:
	aw = au
	goto g
w:
	A = g
	goto x
y:
	if A != 0 {
		y = A
		k = x
		goto e
	}
	ay = 0
	O = base.B2i32(c&1 == ay)
	if O != ay {
		P = O
		goto z
	}
	y = O
	k = c >> 1
	goto e
A:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	B = c
ad:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	az = 0
af:
	if base.B2i32(b6 == 0)|base.B2i32(az == 0) != 0 {
		goto ag
	}
	aB = B
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = 1
	cr = m.G1
	if cr == aE {
		p = o
		q = P
		r = c
		s = d
		t = x
		u = j
		v = aE
		goto a
	}
	aF = aD
	goto B
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto ad
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aA
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aC
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aC
	aD = 0
	goto h
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto af
ag:
	aA = 0
	m.StepsLeft = b - 1
	ce = Fn4200(m, B, aA)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aj
	}
	aB = ce
	goto ah
ai:
	aD = aB
	goto h
C:
	aG = 0
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	e = o
al:
	cA = m.G1
	if cA == 2 {
		goto am
	}
	Q = aG
an:
	cH = m.G1
	if cH != 0 {
		goto ao
	}
	R = base.B2i32(e == 0)
ap:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto aq
	}
	if R != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&2048 != 0 {
		goto b
	}
	aI = base.B2i32(aH&16415 != 16389)
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	S = 0
	cK = m.G1
	if base.B2i32(cK == S)|base.B2i32(Q == S) != 0 {
		goto au
	}
	aK = S
av:
	if aK != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
b:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G1
	if c0 == 1 {
		p = o
		q = y
		r = c
		s = d
		t = k
		u = j
		v = 2
		goto a
	}
	T = aO
	goto D
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = cz
	goto al
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aN
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aN
	aO = 0
	goto i
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Q = cG
	goto an
ao:
	R = aG
	goto ap
aq:
	aI = R
	goto ar
as:
	aJ = cI
	goto at
au:
	aK = aJ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5838(m, e)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = 0
		goto j
	}
	goto ax
ay:
	aO = e
	goto i
az:
	m.StepsLeft = b - 1
	Fn2379(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cO = m.G1
	if cO == aL {
		aM = aL
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = T + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aP
	l = c2
	goto F
G:
	aQ = 0
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	C = l
aD:
	db = m.G1
	if db == 2 {
		goto aE
	}
	D = aQ
aF:
	di = m.G1
	if di != 0 {
		goto aG
	}
	aR = base.B2i32(C == 0)
aH:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	E = C
aJ:
	dm = m.G1
	aT = 0
	if base.B2i32(dm == aT)|base.B2i32(D == aT) != 0 {
		goto aK
	}
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	V = E
aN:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = V
aR:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(D == 2) != 0 {
		goto aS
	}
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
k:
	dG = m.G1
	if dG == 1 {
		p = U
		q = y
		r = l
		s = d
		t = k
		u = j
		v = 3
		goto a
	}
	goto H
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	C = da
	goto aD
c:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aW
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = X
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aW
	goto k
aE:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	D = dh
	goto aF
aG:
	aR = aQ
	goto aH
aI:
	if aR != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[46]))
		E = dl
		goto aJ
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dk = base.B2i32(aS < 0)
	if aS < 0 {
		V = dk
		goto aN
	}
	goto k
aK:
	aU = 0
	m.StepsLeft = b - 1
	Fn2269(m, E, 16834138, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		X = E
		Y = aU
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn6361(m)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dq = m.G1
	if dq == aV {
		X = V
		Y = aV
		goto c
	}
	goto aP
aQ:
	ds = *(*int32)(unsafe.Add(a, _consts[46]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2269(m, W, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = W
		Y = 2
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	aY = 2
	F = aX
	Z = aY
	G = base.B2i32(aX == aY)
	goto J
K:
	if G != 0 {
		ai = Z
		goto f
	}
	aZ = F + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dJ&32 != 0 {
		goto aV
	}
	a0 = aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a0
	H = i + 4
	I = 1
	goto L
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = dK
	goto aW
M:
	a1 = 4
	m.StepsLeft = b - 1
	dM = Fn6365(m, 1765, H, -1, 0, a1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = H
		q = I
		r = l
		s = d
		t = k
		u = G
		v = a1
		goto a
	}
	aa = dM
	goto N
O:
	if aa != -1 {
		ai = I
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l+24)))
	dQ = *(*int32)(unsafe.Add(a, _consts[47]))
	ab = dQ
	J = dP
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 16825248
	ad = ab
	ae = J
aY:
	d0 = m.G1
	if d0 == 2 {
		goto aZ
	}
	af = 0
a0:
	d7 = m.G1
	a2 = 0
	if base.B2i32(d7 == a2)|base.B2i32(af == a2) != 0 {
		goto a1
	}
	ag = K
a2:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	em = m.G1
	if em == 1 {
		p = ab
		q = J
		r = l
		s = d
		t = k
		u = G
		v = 5
		goto a
	}
	goto R
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = dX
	ad = dY
	ae = dZ
	goto aY
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto a6
aZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	af = d6
	goto a0
a1:
	m.StepsLeft = b - 1
	d8 = Fn2375(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		a4 = K
		a5 = 0
		goto l
	}
	ag = d8
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2398(m, ag)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eb = m.G1
	if eb == a3 {
		a4 = ag
		a5 = a3
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = i + 16
	m.StepsLeft = b
	return ai
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, c, v, w, T, aw, ax, o, p, q, r, bo, bp, bq, br, bs int32
	var bt, bu, x, bv, ay, i, k, bw, y, az, aA, aB, l, aC, U, f int32
	var aD, z, j, bx, aE, by, A, h, bz, bA, bB, s, B, bC, aF, bD int32
	var bE, C, bF, D, aG, V, bG, W, aH, X, aI, aJ, Y, aK, aL, aM int32
	var aN, E, n, Z, F, bH, aO, G, aP, aQ, aR, aS, bI, aa, ab, ac int32
	var ad, ae, af, ag, bJ, H, bK, aT, bL, bM, bN, bO, bP, I, bQ, bR int32
	var bS, bT, ah, ai, J, aU, bU, bV, bW, bX, bY, bZ, b0, aV, b1, b2 int32
	var t, aj, ak, b3, aW, al, b4, b5, aX, b6, b7, b8, b9, ca, cb, cc int32
	var K, cd, ce, cf, aY, aZ, cg, a0, L, u, N, O, P, Q, R, S int32
	var ch, a1, a2, a3, a4, a5, a6, a7, a8, ci, cj, am, ck, cl, cm, an int32
	var ao, ap, aq, ar, as, at, au, av, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	c = l0
	v = l1
	w = l2
	T = g
	aw = g
	ax = g
	o = g
	p = g
	q = g
	r = g
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	x = g
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	i = aw
	k = ax
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	az = T
	aA = k
	aB = q
	l = r
l:
	aC = az
	U = i
	f = aA
	aD = o
	z = p
	j = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	A = aC
	h = aD
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	s = A
	B = U
q:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(x == aF) != 0 {
		goto r
	}
	C = z
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aK = s
	aL = B
	aM = h
	aN = C
u:
	E = aK
	n = aL
	Z = aM
	F = aN
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	aQ = f
	aR = Z
	aS = j
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	aa = E
	ab = n
	ac = aQ
	ad = aR
	ae = F
	af = aS
	ag = l
y:
	bJ = m.G1
	if bJ != 0 {
		goto z
	}
	H = c + 16
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
	a0 = aa
C:
	L = H
	u = a0
	N = ab
	O = ac
	P = ad
	Q = ae
	R = af
	S = ag
a:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	a1 = L
	a2 = u
	a3 = N
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	am = a1
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = be
	v = bn
	w = bf
	T = bh
	aw = bg
	ax = bi
	o = bj
	p = bl
	q = bk
	r = bm
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = av
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	x = bu
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ay
	k = ay & 32768
	goto j
k:
	if k != 0 {
		aa = T
		ab = i
		ac = k
		ad = o
		ae = p
		af = q
		ag = r
		goto y
	}
	y = 0
	if i&983040 == y {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	if i&15728640 == 0 {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	az = y
	aA = c + 20
	aB = 0
	l = c + 16
	goto l
n:
	aE = j + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	A = base.B2i32(by == 0)
	h = aE
	goto o
p:
	if A != 0 {
		E = A
		n = U
		Z = h
		F = z
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	s = bB
	B = bA
	goto q
r:
	m.StepsLeft = b - 1
	bD = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, B, s, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		an = c
		ao = s
		ap = B
		aq = f
		ar = h
		as = z
		at = j
		au = l
		av = 0
		goto b
	}
	C = bD
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&32768 != 0 {
		a1 = c
		a2 = s
		a3 = D
		a4 = f
		a5 = h
		a6 = C
		a7 = j
		a8 = l
		goto E
	}
	aG = 0
	V = C - 1
	switch V {
	case 0, 2:
		L = c
		u = aG
		N = D
		O = f
		P = h
		Q = V
		R = j
		S = l
		goto a
	case 1:
	default:
		E = aG
		n = D
		Z = h
		F = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 10
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bG)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	X = int32(uint32(W)>>(uint(aH)%32))&15 - 1
	aI = W & -983041
	aJ = X<<(uint(aH)%32) | aI
	if X != 0 {
		goto K
	}
	Y = W & -16711681
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aK = aJ
	aL = Y
	aM = X
	aN = aI
	goto u
K:
	Y = aJ
	goto L
v:
	aO = f + 8
	G = j + 1
	aP = base.B2i32(uint32(G) < uint32(int32(uint32(n)>>20)&15))
	if uint32(G) < uint32(int32(uint32(n)>>20)&15) {
		aC = E
		U = n
		f = aO
		aD = aP
		z = F
		j = G
		goto m
	}
	aQ = aO
	aR = aP
	aS = G
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	H = c
	goto A
B:
	aT = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	ah = H
	ai = v
	J = w
	aU = aT
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	aV = aT
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	aj = ai
	ak = aU
R:
	b3 = m.G1
	aW = 0
	if base.B2i32(b3 == aW)|base.B2i32(aV == aW) != 0 {
		goto S
	}
	aX = J
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cg = m.G1
	if cg == aZ {
		an = H
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		at = af
		au = ag
		av = aZ
		goto b
	}
	a0 = aY
	goto C
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = bQ
	ai = bR
	J = bS
	aU = bT
	goto N
V:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = al
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aY = 0
	goto d
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aV = b0
	goto P
Q:
	b2 = m.G0
	t = b2 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ai
	aj = t + 8
	ak = t
	goto R
S:
	al = 0
	m.StepsLeft = b - 1
	b4 = Fn5753(m, ah, 3410, al, aj, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto V
	}
	aX = b4
	goto T
U:
	m.G0 = ak + 16
	aY = aX
	goto d
D:
	m.StepsLeft = b
	return u
F:
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	am = cj
	goto G
H:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16828562, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = am
		ao = a2
		ap = a3
		aq = a4
		ar = a5
		as = a6
		at = a7
		au = a8
		av = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b4, b5, b6, b7, b8, c, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aQ, p, A, aq, aR, B, aS, C, D, ci, cj, ck, cl, cm, cn, co int32
	var q, cp, aT, aU, ar, r, s, cq, aV, aW, cr, cs, ct, cu, cv, cw int32
	var cx, g, cy, cz, cA, cB, cC, cD, cE, aX, cF, aY, cG, cH, cI, aZ int32
	var cJ, cK, a0, a1, cL, cM, cN, cO, cP, cQ, a2, cR, cS, cT, cU, cV int32
	var a3, cW, d, cX, as, cY, cZ, E, c0, F, c1, t, c2, c3, c4, c5 int32
	var c6, G, c7, c8, c9, da, H, a4, a5, a6, db, dc, dd, de, df, dg int32
	var dh, a7, di, dj, at, a8, a9, ba, bb, bc, dk, I, dl, bd, J, be int32
	var K, dm, bf, dn, bg, bh, bi, bj, bk, do, au, av, dp, bl, dq, dr int32
	var ds, dt, du, dv, dw, dx, L, dy, dz, dA, bm, dB, bn, dC, bo, bp int32
	var aw, ax, ay, bq, dD, br, u, N, az, bs, bt, i, j, dE, bu, bv int32
	var dF, aA, h, v, O, dG, bw, k, dH, P, dI, Q, dJ, R, dK, aB int32
	var l, bx, by, bz, bA, aC, bB, bC, bD, aD, bE, bF, dL, w, x, dM int32
	var dN, dO, aE, bG, aF, n, aG, y, bH, aH, bI, bJ, S, T, bK, bL int32
	var dP, U, bM, V, W, X, dQ, aI, dR, dS, dT, dU, dV, Y, dW, dX int32
	var dY, dZ, Z, aJ, bN, bO, d0, d1, d2, d3, d4, d5, d6, bP, d7, d8 int32
	var d9, aK, aL, ea, bQ, eb, ec, bR, ed, ee, ef, eg, eh, ei, ej, aa int32
	var ek, el, em, bS, en, aM, eo, bT, ep, eq, er, es, et, bU, eu, ev int32
	var ab, bV, ew, ex, ey, ez, eA, eB, eC, bW, eD, eE, ac, ad, eF, bX int32
	var eG, eH, bY, eI, eJ, eK, eL, eM, eN, eO, bZ, eP, eQ, eR, b0, eS int32
	var aN, eT, o, ae, z, eU, b1, af, eV, eW, ag, eX, eY, aO, eZ, b2 int32
	var e0, aP, e1, ah, ai, aj, ak, al, am, an, ao, ap, e2, e3, e4, e5 int32
	var e6, e7, e, e8, e9, fa, b3 int32
	f = 0
	b4 = m.G1
	if b4 == 2 {
		goto p
	}
	aQ = l0
	p = l1
	A = f
	aq = f
	aR = f
	B = f
	aS = f
	C = f
	D = f
q:
	ci = m.G1
	if ci == 2 {
		goto r
	}
	q = f
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ar = aQ
	r = aR
	s = aS
u:
	cq = m.G1
	aV = 0
	if base.B2i32(cq == aV)|base.B2i32(q == aV) != 0 {
		goto v
	}
	d = aq
w:
	cX = m.G1
	if cX != 0 {
		goto x
	}
	as = base.B2i32(d == 2)
y:
	cY = m.G1
	if cY == 0 {
		goto z
	}
	E = as
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	F = E
C:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	bn = F
F:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	aw = bn
	ax = p
	ay = r
	bq = B
H:
	dD = m.G1
	if dD == 0 {
		goto I
	}
	br = aw
	u = C
	N = D
J:
	az = br
	bs = ax
	bt = A
	i = ay
	j = bq
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto L
	}
	h = az
	v = bs
	O = bt
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	V = h
	W = v
	X = O
O:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 2) != 0 {
		goto P
	}
	aM = V
Q:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(q == 3) != 0 {
		goto R
	}
	aN = i
S:
	eT = m.G1
	if eT == 0 {
		af = aN
		goto f
	}
	o = W
	ae = X
	z = aN
d:
	eU = m.G1
	if eU == 0 {
		goto T
	}
U:
	af = z
f:
	eV = m.G1
	if eV == 0 {
		goto V
	}
W:
	aP = af
g:
	e1 = m.G1
	if e1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = b9
	p = ch
	A = ca
	aq = cb
	aR = cc
	B = cd
	aS = ce
	C = cf
	D = cg
	goto q
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ap
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 36
	m.StepsLeft = b
	return 0
r:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	q = co
	goto s
t:
	aT = m.G0
	aU = aT - 16
	m.G0 = aU
	ar = aT
	r = 2
	s = aU
	goto u
v:
	aW = 0
	cr = m.G1
	if cr == 2 {
		goto Y
	}
	g = p
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	aX = aW
ab:
	cF = m.G1
	if cF != 0 {
		goto ac
	}
	aY = base.B2i32(g == 0)
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
af:
	cI = m.G1
	aZ = 0
	if base.B2i32(cI == aZ)|base.B2i32(aX == aZ) != 0 {
		goto ag
	}
	a0 = g
ah:
	a1 = a0
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		ah = ar
		ai = p
		aj = A
		ak = aq
		al = r
		am = B
		an = C
		ao = D
		ap = 0
		goto a
	}
	d = a3
	goto w
Y:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	g = cx
	goto Z
ak:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + a2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = g
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + a2
	a3 = 0
	goto h
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aX = cE
	goto ab
ac:
	aY = aW
	goto ad
ae:
	if aY != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH&31 == 5 {
		a1 = g
		goto ai
	}
i:
	goto af
ag:
	m.StepsLeft = b - 1
	cJ = Fn4370(m, g, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ak
	}
	a0 = cJ
	goto ah
aj:
	a3 = a1
	goto h
x:
	as = ar
	goto y
z:
	if as != 0 {
		aP = r
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[24]))
	E = cZ
	goto A
B:
	if E != 0 {
		bn = E
		goto F
	}
	F = s + 12
	goto C
D:
	t = 0
	c2 = m.G1
	if c2 == 2 {
		goto al
	}
	H = F
	a4 = t
	a5 = t
	a6 = t
am:
	db = m.G1
	if db == 2 {
		goto an
	}
	a7 = t
ao:
	di = m.G1
	if di == 0 {
		goto ap
	}
	bd = t
	J = a4
	be = a5
	K = a6
aq:
	dm = m.G1
	if dm == 0 {
		goto ar
	}
	av = be
as:
	dp = m.G1
	bl = 0
	if base.B2i32(dp == bl)|base.B2i32(a7 == bl) != 0 {
		goto at
	}
j:
	dr = m.G1
	if dr == 0 {
		goto au
	}
k:
	bm = 1
	dB = m.G1
	if dB == bm {
		ah = F
		ai = p
		aj = A
		ak = d
		al = r
		am = B
		an = C
		ao = D
		ap = bm
		goto a
	}
	goto E
al:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = c7
	a4 = da
	a5 = c8
	a6 = c9
	goto am
av:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	goto k
an:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a7 = dh
	goto ao
ap:
	dj = m.G0
	at = dj - 16
	m.G0 = at
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if a9 != 0 {
		I = a9
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if bc == bb {
		I = bb
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	I = dk
l:
	dl = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	bd = base.B2i32(I != dl)
	J = at
	be = I
	K = a8
	goto aq
ar:
	if bd == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	if bh != 0 {
		au = bh
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		au = bj
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	au = do
m:
	av = au
	goto as
aw:
	bf = K + 48
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dn + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	goto j
at:
	m.StepsLeft = b - 1
	Fn7358(m, av, K, H)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto av
	}
	goto j
au:
	m.G0 = J + 16
	goto k
G:
	bo = *(*int32)(unsafe.Add(a, _consts[48]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = base.B2i32(bp == 0)
	ax = bo
	ay = 2
	bq = bp
	goto H
I:
	if aw != 0 {
		af = ay
		goto f
	}
	br = ax + 4
	u = d + 16
	N = d + 12
	goto J
L:
	bu = 61
	m.StepsLeft = b - 1
	bv = Fn8114(m, j, bu)
	a = m.M
	b = m.StepsLeft
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dF == bu {
		goto ax
	}
	aA = 0
ay:
	h = aA
	v = az
	O = base.B2i32(aA == 0)
	goto M
ax:
	aA = bv
	goto ay
N:
	if O != 0 {
		o = v
		ae = O
		z = i
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	k = h + 1
	if k&3 == 0 {
		l = k
		goto b
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dH == 0 {
		goto az
	}
	P = h + 2
	if P&3 == 0 {
		l = P
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dI == 0 {
		w = P
		goto c
	}
	b3 = 3
	Q = h + b3
	if Q&b3 == 0 {
		l = Q
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dJ == 0 {
		w = Q
		goto c
	}
	R = h + 4
	if R&3 == 0 {
		l = R
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dK == 0 {
		w = R
		goto c
	}
	aB = h + 5
	if aB&3 != 0 {
		w = aB
		goto c
	}
	l = aB
b:
	bx = l - 5
	by = l - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 4
	bA = bx + bz
	aC = by + bz
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = aC
		goto aA
	}
	bD = bA
	aD = aC
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	bF = bD + bE
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dL != 0 {
		bD = bF
		aD = aD + bE
		goto aB
	}
	w = bF
c:
	x = w - k
aC:
	dM = base.B2i32(bw != x)
	if bw != x {
		o = v
		ae = dM
		z = i
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dN&32 != 0 {
		goto aD
	}
	aE = u
aE:
	if x == 0 {
		goto aF
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bG == 0 {
		goto aG
	}
	aF = h + 2
	n = aE
	aG = x - 1
	y = bG
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != bH {
		S = n
		T = y
		goto e
	}
	if bH == 0 {
		S = n
		T = y
		goto e
	}
	if aG == 0 {
		S = n
		T = y
		goto e
	}
	aH = 1
	bI = n + aH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bJ != 0 {
		aF = aF + aH
		n = bI
		aG = aG - aH
		y = bJ
		goto aH
	}
	S = bI
	T = 0
e:
	bK = S
	bL = T
aI:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = bL - dP
aJ:
	if U != 0 {
		o = v
		ae = U
		z = i
		goto d
	}
	bM = j ^ -1
	V = bM + k
	W = bM
	X = U
	goto O
az:
	x = 0
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = dO
	goto aE
aF:
	U = 0
	goto aJ
aG:
	bK = aE
	bL = 0
	goto aI
P:
	aI = 0
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	Z = j
	aJ = V
	bN = aI
	bO = aI
aL:
	d0 = m.G1
	if d0 == 2 {
		goto aM
	}
	bP = aI
aN:
	d7 = m.G1
	if d7 == 0 {
		goto aO
	}
	aK = bN
	aL = bO
aP:
	ea = m.G1
	bQ = 0
	if base.B2i32(ea == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aQ
	}
	bR = Z
aR:
	ed = m.G1
	if ed == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = m.G1
	if en == 1 {
		ah = V
		ai = W
		aj = X
		ak = d
		al = i
		am = j
		an = u
		ao = N
		ap = 2
		goto a
	}
	aM = bS
	goto Q
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(Y)))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = dW
	aJ = dX
	bN = dZ
	bO = dY
	goto aL
aT:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aK
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bS = 0
	goto n
aM:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bP = d6
	goto aN
aO:
	d8 = *(*int32)(unsafe.Add(a, _consts[9]))
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = d9
	aL = d8
	goto aP
aQ:
	m.StepsLeft = b - 1
	eb = Fn5801(m, aK, Z, aJ, aL)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aT
	}
	bR = eb
	goto aR
aS:
	bS = bR
	goto n
R:
	bT = 0
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	ab = d
	bV = bT
aV:
	ew = m.G1
	if ew == 2 {
		goto aW
	}
	bW = bT
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	ad = bV
aZ:
	eF = m.G1
	bX = 0
	if base.B2i32(eF == bX)|base.B2i32(bW == bX) != 0 {
		goto a0
	}
	bY = ab
a1:
	eI = m.G1
	if eI == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eS = m.G1
	if eS == 1 {
		ah = aM
		ai = W
		aj = X
		ak = d
		al = i
		am = j
		an = u
		ao = N
		ap = 3
		goto a
	}
	aN = b0
	goto S
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bU)))
	ev = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ab = eu
	bV = ev
	goto aV
a3:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ab
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ad
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	b0 = 0
	goto o
aW:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bW = eC
	goto aX
aY:
	eE = m.G0
	ac = eE - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	ad = ac
	goto aZ
a0:
	m.StepsLeft = b - 1
	eG = Fn1341(m, 2, ad)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto a3
	}
	bY = eG
	goto a1
a2:
	m.G0 = ad + 16
	b0 = bY
	goto o
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b1 != 0 {
		az = o + 4
		bs = o
		bt = ae
		i = z
		j = b1
		goto K
	}
	goto U
V:
	eW = *(*int32)(unsafe.Add(a, _consts[24]))
	if eW != 0 {
		aP = af
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
	eX = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	eY = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if eX == eY {
	}
	aO = ag + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	b2 = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = b2
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b2
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if e0 == 0 {
		goto a4
	}
a5:
	goto W
a4:
	*(*int32)(unsafe.Add(a, uint32(ag+44))) = 0
	goto a5
X:
	m.G0 = s + 16
	m.StepsLeft = b
	return aP
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, e, c int32
	var n, ag, ah, ai, v, a2, a3, a4, a5, a6, a7, a8, o, a9, ba, aj int32
	var L, g, i, bb, w, bc, ak, x, al, N, O, P, p, bd, am, Q int32
	var be, bf, bg, bh, bi, y, bj, bk, bl, bm, R, z, an, ao, bn, bo int32
	var bp, bq, br, bs, bt, ap, bu, bv, S, aq, T, U, bw, ar, as, bx int32
	var by, at, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, au, bJ, q int32
	var bK, r, bL, av, bM, bN, aw, bO, V, bP, ax, B, bQ, bR, bS, W int32
	var bT, j, X, ay, C, k, bU, s, az, bV, aA, aB, bW, aC, bX, aD int32
	var bY, aE, aF, Y, aG, Z, bZ, aH, b0, b1, b2, b3, b4, t, b5, b6 int32
	var b7, b8, b9, D, aa, E, ab, ac, ca, cb, cc, cd, ce, cf, cg, ad int32
	var ch, aI, ci, cj, ae, ck, cl, af, cm, cn, aJ, co, aK, cp, aL, aM int32
	var aN, cq, cr, cs, ct, cu, cv, u, cw, cx, cy, aO, cz, aP, d, cA int32
	var F, G, H, I, J, K, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	e = l0
	c = l1
	n = l2
	ag = l
	ah = l
	ai = l
	v = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	o = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	L = ag
	g = ah
	i = ai
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	w = L
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	P = w
	p = v
p:
	bd = m.G1
	am = 0
	if base.B2i32(bd == am)|base.B2i32(o == am) != 0 {
		goto q
	}
	q = P
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	r = n
t:
	bL = m.G1
	if r != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	B = e
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	W = g
z:
	bT = m.G1
	if bT == 0 {
		d = W
		goto a
	}
	j = B
	X = r
	ay = q
	C = W
	k = p
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	Y = X
	aG = ay
	Z = C
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	aP = Z
E:
	d = aP
a:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aV
	c = a1
	n = aW
	ag = aX
	ah = aY
	ai = aZ
	v = a0
	goto h
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = K
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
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
	o = a8
	goto j
k:
	ba = m.G0
	aj = ba - 16
	m.G0 = aj
	L = base.B2i32(e == c)
	g = 6
	i = aj
	goto l
m:
	if L != 0 {
		d = g
		goto a
	}
	w = base.B2i32(c == 0)
	goto n
o:
	if w != 0 {
		N = w
		O = v
		goto c
	}
	ak = c & 3
	if ak != 0 {
		N = ak
		O = v
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	al = base.B2i32(x&31 == 8)
	if x&31 == 8 {
		j = e
		X = n
		ay = al
		C = g
		k = x
		goto A
	}
	N = al
	O = x
c:
	P = N
	p = O
	goto p
q:
	Q = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	R = c
	z = 3409
	an = Q
	ao = Q
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	ap = Q
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	T = an
	U = ao
L:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(ap == ar) != 0 {
		goto M
	}
	at = z
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		F = e
		G = n
		H = P
		I = g
		J = p
		K = 0
		goto b
	}
	q = au
	goto r
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bj
	z = bk
	an = bm
	ao = bl
	goto H
P:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = as
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	au = 0
	goto d
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto J
K:
	bv = m.G0
	S = bv - 16
	m.G0 = S
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	T = aq
	U = S
	goto L
M:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn6909(m, T, R, z, as)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto P
	}
	at = bx
	goto N
O:
	m.G0 = U + 16
	au = at
	goto d
s:
	if q != 0 {
		r = base.B2i32(n == 0)
		goto t
	}
	d = 0
	goto a
u:
	av = bL
	goto v
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	V = e
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	B = V
	goto x
Q:
	m.StepsLeft = b - 1
	bN = Fn1414(m, c, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		F = e
		G = r
		H = q
		I = g
		J = p
		K = aw
		goto b
	}
	V = bN
	goto R
S:
	if V != 0 {
		goto T
	}
	ax = 0
U:
	d = ax
	goto a
T:
	ax = 6
	goto U
y:
	m.StepsLeft = b - 1
	bR = Fn1399(m, c, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = B
		G = r
		H = q
		I = g
		J = p
		K = 2
		goto b
	}
	W = bR
	goto z
B:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	az = s & 32768
	if az == 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aA = bV
W:
	aB = k & 32768
	if aB != 0 {
		goto X
	}
	aC = int32(uint32(k)>>16) & 15
Y:
	if aA != aC {
		goto Z
	}
	if az != 0 {
		goto aa
	}
	aD = int32(uint32(s)>>16) & 15
ab:
	if aD == 0 {
		d = C
		goto a
	}
	if aB != 0 {
		goto ac
	}
	aE = int32(uint32(k)>>16) & 15
ad:
	if aE == 0 {
		d = C
		goto a
	}
	aF = 0
	if (s^k)&16777216 != 0 {
		d = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	Y = i + 4
	aG = s
	Z = aF
	goto C
V:
	aA = int32(uint32(s)>>16) & 15
	goto W
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = bW
	goto Y
Z:
	d = 0
	goto a
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aD = bX
	goto ab
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = bY
	goto ad
D:
	aH = 0
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	D = 2028
	aa = j
	E = c
	ab = Y
	ac = aH
af:
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ad = aH
ah:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(ad == aI) != 0 {
		goto ai
	}
	ae = E
aj:
	ck = m.G1
	if ck == 0 {
		goto ak
	}
	af = ac
al:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
	aK = D
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		F = j
		G = Y
		H = aG
		I = Z
		J = k
		K = 3
		goto b
	}
	aP = aO
	goto E
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = b5
	aa = b9
	E = b6
	ab = b7
	ac = b8
	goto af
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aN
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aO = 0
	goto e
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ad = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	ci = Fn2775(m, E)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aL = E
		aM = ac
		aN = 0
		goto f
	}
	ae = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	cl = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn6400(m, D, aa, ae, ab, 0, af)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	co = m.G1
	if co == aJ {
		aL = ae
		aM = af
		aN = aJ
		goto f
	}
	aK = cn
	goto an
ao:
	aO = aK
	goto e
F:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var ab, j, k, aw, p, q, ax, r, s, bs, bt, bu, bv, bw, bx, by int32
	var t, bz, ay, B, C, l, u, bA, az, ac, bB, bC, bD, bE, bF, aA int32
	var bG, bH, D, aB, bI, bJ, bK, bL, bM, bN, bO, aC, bP, aD, i, aE int32
	var bQ, bR, bS, aF, bT, bU, ad, bV, aG, bW, bX, bY, bZ, b0, b1, b2 int32
	var aH, b3, b4, b5, aI, b6, aJ, b7, b8, E, b9, F, ca, cb, cc, cd int32
	var ce, v, cf, cg, ch, ci, cj, c, n, ae, aK, af, ck, cl, cm, cn int32
	var co, cp, cq, w, cr, cs, aL, g, ct, aM, cu, cv, o, cw, cx, x int32
	var cy, cz, aN, cA, cB, aO, cC, ag, ah, cD, cE, aP, cF, ai, cG, aj int32
	var y, cH, cI, cJ, G, H, cK, cL, cM, aQ, ak, aR, cN, cO, al, cP int32
	var cQ, cR, I, J, K, L, N, cS, cT, cU, cV, cW, cX, z, cY, cZ int32
	var c0, aS, aT, c1, aU, c2, c3, O, c4, c5, c6, aV, c7, am, aW, c8 int32
	var aX, aY, c9, aZ, a0, da, a1, a2, an, P, A, ao, d, a3, a4, db int32
	var a5, dc, dd, a6, ap, a7, de, df, a8, dg, Q, R, dh, aq, ar, a9 int32
	var di, dj, ba, as, bb, S, at, dk, dl, dm, bc, dn, bd, au, av, do int32
	var T, U, V, W, X, Y, Z, aa, dp, dq, dr, ds, dt, du, f, dv int32
	var dw, dx int32
	h = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	ab = l0
	j = l1
	k = l2
	aw = h
	p = h
	q = h
	ax = h
	r = h
	s = h
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	t = h
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	C = ab
	l = aw
	u = ax
n:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(t == az) != 0 {
		goto o
	}
	aJ = C
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	E = aJ
r:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	aU = E
t:
	c2 = m.G1
	if c2 == 0 {
		goto u
	}
	O = aU
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(t == 2) != 0 {
		goto w
	}
	aV = O
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
	a1 = aV
	a2 = j
	an = q
	P = u
	A = r
	ao = s
z:
	d = a1
	a3 = a2
	a4 = p
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto B
	}
	Q = a3
	R = a4
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	at = Q
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	bc = at
G:
	dn = m.G1
	if dn != 0 {
		goto H
	}
	bd = d - 1
I:
	au = bd
	av = bc
c:
	do = m.G1
	if do == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 36
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = bj
	j = br
	k = bk
	aw = bl
	p = bm
	q = bn
	ax = bo
	r = bp
	s = bq
	goto j
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Z
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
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
	t = by
	goto l
m:
	ay = m.G0
	B = ay - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = B + 12
	l = B
	u = ay
	goto n
o:
	ac = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	D = C
	aB = ac
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	aC = ac
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	i = aB
	aE = ac
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
R:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(aC == aF) != 0 {
		goto S
	}
	ad = i
T:
	bV = m.G1
	if bV == 0 {
		goto U
	}
V:
	aG = ad
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		T = C
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = 0
		goto a
	}
	aJ = aI
	goto p
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	D = bG
	aB = bH
	goto L
Y:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = D
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = i
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aI = 0
	goto d
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto N
O:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	i = aD
	aE = base.B2i32(aD == 0)
	goto P
Q:
	if aE != 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bR&31 == 5 {
		aG = i
		goto W
	}
e:
	goto R
S:
	m.StepsLeft = b - 1
	bT = Fn4368(m, i, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto Y
	}
	ad = bT
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	goto V
X:
	aI = aG
	goto d
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = b8
	goto r
s:
	F = 0
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	c = E
	n = 16860193
	ae = F
	aK = F
	af = F
aa:
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	w = F
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	g = aK
ae:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(w == aM) != 0 {
		goto af
	}
	o = ae
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	x = af
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	ah = o
ak:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(w == 1) != 0 {
		goto al
	}
	ai = c
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	aj = ai
	y = ah
f:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	G = aj
	H = n
ap:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(w == 2) != 0 {
		goto aq
	}
ar:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	aQ = G
	ak = H
	aR = y
at:
	cN = m.G1
	if cN == 0 {
		goto au
	}
	al = aQ
av:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(w == 3) != 0 {
		goto aw
	}
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = 1
	c1 = m.G1
	if c1 == aT {
		T = E
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = aT
		goto a
	}
	aU = aS
	goto t
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cf
	n = cj
	ae = cg
	aK = ch
	af = ci
	goto aa
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = N
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = L
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	aS = 0
	goto g
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	w = cq
	goto ac
ad:
	cs = m.G0
	aL = cs - 32
	m.G0 = aL
	g = aL
	goto ae
af:
	m.StepsLeft = b - 1
	cu = Fn1845(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		I = c
		J = n
		K = ae
		L = af
		N = 0
		goto b
	}
	o = cu
	goto ag
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	x = base.B2i32(cx != 1)
	goto ai
aj:
	if x != 0 {
		aj = c
		y = o
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn1840(m, o)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		aj = c
		y = o
		goto f
	}
	aN = c + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cA&32 != 0 {
		goto az
	}
	aO = aN
aA:
	cC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ag = Fn8110(m, aO, 0, cC)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		aQ = c
		ak = n
		aR = ag
		goto at
	}
	ah = ag
	goto ak
az:
	cB = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cB
	goto aA
al:
	m.StepsLeft = b - 1
	cE = Fn5891(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cF = m.G1
	if cF == aP {
		I = c
		J = n
		K = ah
		L = x
		N = aP
		goto b
	}
	ai = cE
	goto am
an:
	m.G0 = g + 32
	aS = ai
	goto g
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cI
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	G = cJ
	H = g + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16808263, H)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		I = G
		J = H
		K = y
		L = x
		N = 2
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	al = cO
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16851221, g)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		I = al
		J = ak
		K = aR
		L = x
		N = 3
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = c3
	goto v
w:
	m.StepsLeft = b - 1
	c5 = Fn3202(m, O, j)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		T = O
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = 2
		goto a
	}
	aV = c5
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = am + 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	aX = 0
	aY = base.B2i32(c8&32 == aX)
	if aY == aX {
		goto aB
	}
	aZ = aW
aC:
	a0 = 12
	da = *(*int32)(unsafe.Add(a, uint32(am+a0)))
	a1 = 0
	a2 = aY
	an = aZ
	P = k + a0
	A = da
	ao = k + 20
	goto z
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aZ = c9
	goto aC
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5&8192 == 0 {
		goto aD
	}
	if d < int32(uint32(a5)>>15)&127 {
		a6 = P
		goto h
	}
aE:
	m.G0 = l + 16
	m.StepsLeft = b
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(d<<2+a6)))
	a7 = ap + 16
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if de&32 != 0 {
		goto aF
	}
	a8 = a7
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	Q = base.B2i32(A != dg)
	R = a8
	goto C
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if dc <= d {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = dd
	goto h
aF:
	df = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = df
	goto aG
D:
	if Q != 0 {
		au = d
		av = Q
		goto c
	}
	if A != 0 {
		goto aH
	}
aI:
	S = 0
aJ:
	if S != 0 {
		au = d
		av = S
		goto c
	}
	at = S
	goto E
aH:
	aq = an
	ar = R
	a9 = A
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ba = di - dj
	if ba != 0 {
		S = ba
		goto aJ
	}
	as = 1
	bb = a9 - as
	if bb != 0 {
		aq = aq + as
		ar = ar + as
		a9 = bb
		goto aK
	}
	goto aI
F:
	m.StepsLeft = b - 1
	dl = Fn1400(m, k, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		T = d
		U = at
		V = R
		W = an
		X = P
		Y = A
		Z = ao
		aa = 3
		goto a
	}
	bc = dl
	goto G
H:
	bd = d
	goto I
J:
	d = au + 1
	a3 = av
	a4 = R
	goto A
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, f, C int32
	var D, c, W, d, w, az, aA, aB, aC, aD, aE, aF, g, aG, p, aH int32
	var E, F, x, q, aI, X, G, aJ, Y, aK, aL, i, aM, Z, aN, y int32
	var r, z, aO, aP, aa, aQ, A, aR, H, aS, I, aT, ab, ac, aU, aV int32
	var ad, aW, ae, af, s, t, u, aX, aY, aZ, J, K, L, a0, a1, B int32
	var a2, a3, a4, N, O, P, Q, a5, R, a6, a7, a8, a9, ba, ag, bb int32
	var bc, ah, ai, bd, be, bf, bg, bh, bi, bj, aj, bk, bl, S, ak, T int32
	var U, bm, al, bn, bo, bp, bq, br, bs, bt, bu, am, bv, bw, bx, by int32
	var bz, bA, V, bB, bC, bD, j, k, l, n, o, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	v = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	C = l1
	D = l2
	c = l3
	W = v
	d = v
	w = v
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	g = v
h:
	aG = m.G1
	if aG != 0 {
		goto i
	}
	p = base.B2i32(c == 0)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	x = p
	q = w
l:
	aI = m.G1
	if x != 0 {
		goto m
	}
	X = 1
n:
	G = 0
	aJ = m.G1
	if base.B2i32(aJ == G)|base.B2i32(g == G) != 0 {
		goto o
	}
	Y = G
p:
	if Y != 0 {
		goto q
	}
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	y = x
	r = d
	z = q
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	A = y
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	s = A
	t = r
	u = z
b:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	J = s
	K = t
	L = u
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	B = f
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	N = B
	O = J
	P = K
	Q = L
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	V = N
K:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = as
	C = ay
	D = at
	c = au
	W = av
	d = aw
	w = ax
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = o
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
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
	p = W
	goto j
k:
	if p != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	if c&3 != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = E & 2048
	if F != 0 {
		s = E
		t = d
		u = F
		goto b
	}
	x = base.B2i32(E&16415 != 16389)
	q = F
	goto l
m:
	X = aI
	goto n
o:
	Y = X
	goto p
q:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = f
		k = x
		l = d
		n = q
		o = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		J = i
		K = d
		L = q
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM < 0 {
		N = f
		O = i
		P = d
		Q = q
		goto G
	}
	Z = i + 20
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = i
	r = aN
	z = Z
	goto t
u:
	m.StepsLeft = b - 1
	aP = Fn3316(m, f, C, D, y)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aQ = m.G1
	if aQ == aa {
		j = f
		k = y
		l = r
		n = z
		o = aa
		goto a
	}
	A = aP
	goto v
w:
	if A == 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if r == H {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
	I = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aT == c {
		goto O
	}
	ae = I
	af = H
P:
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = af
c:
	m.StepsLeft = b
	return A
O:
	ab = 12
	ac = I + ab
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + (H - r)
	aV = *(*int32)(unsafe.Add(a, _consts[49]))
	ad = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = ad
	af = aW
	goto P
x:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = f
		k = s
		l = t
		n = u
		o = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	B = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn2269(m, B, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = B
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	R = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	ah = R
	ai = R
R:
	bd = m.G1
	if bd == 2 {
		goto S
	}
	aj = R
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	T = ah
	U = ai
V:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(aj == al) != 0 {
		goto W
	}
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
d:
	by = m.G1
	if by == 1 {
		j = N
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto I
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bc
	ai = bb
	goto R
Z:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = U
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	goto d
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto T
U:
	bl = m.G0
	S = bl - 16
	m.G0 = S
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	T = ak
	U = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn6360(m, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = U + 16
	goto d
J:
	bA = *(*int32)(unsafe.Add(a, _consts[46]))
	V = bA
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, V, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = V
		k = O
		l = P
		n = Q
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, an, ao, ap, aq, ar, t, as, at, au, d, L, N, av, aw, ax int32
	var ay, az, aA, aB, O, aC, P, aD, Q, aE, u, v, aF, R, aG, aH int32
	var aI, aJ, aK, g, aL, aM, aN, aO, aP, w, S, x, T, y, aQ, aR int32
	var aS, aT, aU, aV, aW, z, aX, aY, U, aZ, n, o, a0, V, A, a1 int32
	var a2, a3, a4, a5, h, a6, a7, a8, a9, ba, B, C, p, W, X, bb int32
	var bc, bd, be, bf, bg, bh, Y, bi, bj, D, Z, bk, bl, bm, E, F int32
	var bn, aa, bo, bp, ab, bq, br, bs, bt, bu, bv, bw, i, bx, by, bz int32
	var ac, bA, e, bB, ad, bC, bD, j, ae, bE, bF, af, bG, bH, ag, bI int32
	var ah, ai, aj, bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS, bT, q int32
	var bU, G, r, bV, f, ak, bW, bX, H, bY, al, I, J, am, bZ, l int32
	var b0, b1, s, b2, b3, b4, b5, b6, b7, b8, K, b9, ca, cb int32
	_ = bF
	c = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	d = l0
	L = l1
	N = c
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	O = c
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = L
	v = N
l:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(O == R) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = as
	L = at
	N = au
	goto h
q:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	m.StepsLeft = b
	return
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	O = aB
	goto j
k:
	P = d + 4
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if aD != 0 {
		goto r
	}
	Q = 0
s:
	*(*int64)(unsafe.Add(a, uint32(P))) = -4294967296
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = Q
	v = aE
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[47])) = 58
	Q = -1
	goto s
m:
	aG = m.G1
	if aG == 2 {
		goto t
	}
	w = v
	S = c
	x = c
	T = c
	y = u
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	z = c
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	n = S
	o = T
y:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(z == V) != 0 {
		goto z
	}
	e = x
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	ae = n
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
c:
	bS = m.G1
	if bS == 1 {
		goto q
	}
	goto n
t:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = aO
	S = aM
	x = aP
	T = aN
	y = aL
	goto u
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	goto c
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto w
x:
	aY = m.G0
	U = aY - 16
	m.G0 = U
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	n = aZ
	o = U
	goto y
z:
	A = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	B = n
	C = 12
	p = 17995564
	W = A
	X = A
H:
	bb = m.G1
	if bb == 2 {
		goto I
	}
	Y = A
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	E = W
	F = X
L:
	bn = m.G1
	aa = 0
	if base.B2i32(bn == aa)|base.B2i32(Y == aa) != 0 {
		goto M
	}
	ab = p
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		ah = n
		ai = x
		aj = 0
		goto d
	}
	e = ac
	goto A
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = a6
	C = a7
	p = a8
	W = ba
	X = a9
	goto H
P:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	ac = 0
	goto e
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	Y = bh
	goto J
K:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	E = bm
	F = D
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn2750(m, E, B, C, p)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto P
	}
	ab = bo
	goto N
O:
	m.G0 = F + 16
	ac = ab
	goto e
B:
	ad = e + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bC&1 == 0 {
		goto Q
	}
	j = ad
R:
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = y
	ae = j
	goto C
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = bD
	goto R
D:
	m.StepsLeft = b - 1
	bF = Fn4351(m, e)
	a = m.M
	b = m.StepsLeft
	af = 1
	bG = m.G1
	if bG == af {
		ah = ae
		ai = e
		aj = af
		goto d
	}
	goto E
F:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	*(*int32)(unsafe.Add(a, uint32(bI+144))) = e
	m.G0 = o + 16
	goto c
o:
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	if q == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == bU {
		goto S
	}
	G = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if r == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV != d {
		G = r
		goto T
	}
	f = r
	ak = G + 4
U:
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW
	bX = m.G0
	H = bX - 16
	m.G0 = H
	if f == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[25]))
	if bY != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn8128(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H + 16
f:
	goto p
S:
	f = q
	ak = 18646832
	goto U
V:
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	if al == 0 {
		goto W
	}
	l = al
X:
	if l == 0 {
		s = l
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b0 != 0 {
		s = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn2813(m, b1, f)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	b2 = Fn2724(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, b2, f)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	J = 0
	if I == J {
		s = J
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if am == 0 {
		s = J
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	l = bZ
	goto X
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, q, br, bs, bt, bu, bv, d, c, Y, aK int32
	var Z, bw, bx, by, bz, bA, bB, bC, e, bD, bE, aa, f, bF, aL, bG int32
	var bH, w, bI, i, bJ, x, bK, aM, aN, aO, ab, bL, y, bM, bN, bO int32
	var bP, bQ, r, bR, bS, bT, bU, bV, j, z, ac, aP, ad, bW, bX, bY int32
	var bZ, b0, b1, b2, A, b3, b4, B, C, D, b5, aQ, b6, b7, E, b8 int32
	var aR, b9, ca, cb, ae, F, af, G, cc, cd, aS, ce, H, cf, cg, aT int32
	var ch, ag, ah, ai, aj, ci, cj, ck, cl, cm, cn, s, co, cp, cq, aU int32
	var aV, cr, ak, cs, I, ct, J, cu, cv, cw, cx, aW, al, cy, K, cz int32
	var am, cA, cB, cC, cD, cE, L, cF, cG, cH, cI, N, an, aX, aY, cJ int32
	var cK, cL, cM, cN, cO, cP, aZ, cQ, cR, cS, ao, ap, cT, a0, cU, cV int32
	var a1, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, a2, c6, a3, aq int32
	var c7, c8, P, Q, c9, da, db, dc, dd, de, R, df, dg, dh, di, S int32
	var ar, as, at, dj, dk, dl, dm, dn, do, dp, dq, a4, a5, dr, ds, a6 int32
	var dt, du, dv, dw, dx, dy, dz, T, dA, dB, dC, a7, dD, a8, dE, au int32
	var U, av, dF, dG, t, dH, a9, dI, dJ, dK, aw, dL, V, dM, dN, ba int32
	var ax, bb, dO, dP, ay, az, dQ, W, dR, dS, dT, dU, dV, g, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, aA, aB, aC, aD, aE, bc, bd, be, d4, d5 int32
	var d6, d7, d8, d9, ea, bf, eb, ec, aF, aG, ed, ee, bg, X, aH, aI int32
	var aJ, ef, bh, eg, eh, bi, ei, ej, ek, el, em, en, eo, h, ep, eq int32
	var er, bj, es, bk, bl, et, k, l, n, o, p, eu, ev, ew, ex, ey int32
	var ez, u, eA, eB, eC int32
	v = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	d = l0
	c = l1
	Y = v
	aK = v
	Z = v
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	e = v
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	f = aK
m:
	bF = m.G1
	aL = 0
	if base.B2i32(bF == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	w = Y
o:
	bI = m.G1
	if bI != 0 {
		goto p
	}
	i = base.B2i32(d != w)
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	x = w
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	ab = x
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ak = ab
w:
	cs = m.G1
	if cs == 0 {
		aq = ak
		goto x
	}
	I = ak
b:
	ct = m.G1
	if ct != 0 {
		goto y
	}
	J = base.B2i32(c&1 == 0)
z:
	cu = m.G1
	if J|cu != 0 {
		goto A
	}
	al = c >> 1
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	K = al
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	a3 = K
F:
	aq = a3
x:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	P = aq
	Q = i
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	a8 = d
J:
	dE = m.G1
	if dE == 0 {
		bl = c
		goto K
	}
	au = a8
	U = P
	av = Q
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	t = c
N:
	dH = m.G1
	if t != 0 {
		goto O
	}
	a9 = 1
P:
	if a9 != 0 {
		goto Q
	}
	V = t
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	ay = au
	az = av
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bk = V
V:
	bl = bk
K:
	et = m.G1
	if et == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = br
	c = bv
	Y = bs
	aK = bt
	Z = bu
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = p
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto k
l:
	bE = m.G0
	aa = bE - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	f = aa
	goto m
n:
	m.StepsLeft = b - 1
	bG = Fn4922(m)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = d
		l = c
		n = Y
		o = Z
		p = 0
		goto a
	}
	w = bG
	goto o
p:
	i = Z
	goto q
r:
	if i != 0 {
		au = d
		U = w
		av = i
		goto L
	}
	x = base.B2i32(c == 0)
	goto s
t:
	if x != 0 {
		I = x
		goto b
	}
	aM = c & 3
	if aM != 0 {
		I = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		I = aO
		goto b
	}
	ab = aO
	goto u
v:
	y = 0
	bM = m.G1
	if bM == 2 {
		goto X
	}
	j = c
	z = y
	ac = 1
	aP = y
	ad = y
Y:
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	A = y
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	C = ac
	D = aP
ac:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(A == aQ) != 0 {
		goto ad
	}
	E = z
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	F = E
	af = C
	G = ad
ag:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 1) != 0 {
		goto ah
	}
	H = af
ai:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(A == 2) != 0 {
		goto aj
	}
ak:
	aT = H
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cr = m.G1
	if cr == aV {
		k = d
		l = c
		n = ab
		o = i
		p = aV
		goto a
	}
	ak = aU
	goto w
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = bR
	z = bV
	ac = bS
	aP = bT
	ad = bU
	goto Y
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aU = 0
	goto d
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	A = b2
	goto aa
ab:
	b4 = m.G0
	B = b4 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	C = B + 12
	D = B
	goto ac
ad:
	m.StepsLeft = b - 1
	b6 = Fn5897(m, j, z, C)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ag = z
		ah = C
		ai = ad
		aj = 0
		goto c
	}
	E = b6
	goto ae
af:
	if E == 0 {
		goto an
	}
	aR = j + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ca&32 != 0 {
		goto ao
	}
	ae = aR
ap:
	F = E - ae
	af = ae
	G = b9
	goto ag
an:
	aT = 2
	goto al
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = cb
	goto ap
ah:
	m.StepsLeft = b - 1
	cd = Fn5896(m, j, F, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		ag = F
		ah = af
		ai = G
		aj = aS
		goto c
	}
	H = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5882(m, H, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ag = F
		ah = H
		ai = G
		aj = 2
		goto c
	}
	goto ak
am:
	m.G0 = D + 16
	aU = aT
	goto d
y:
	J = I
	goto z
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto aq
	}
	aW = J
ar:
	al = aW
	goto B
aq:
	m.StepsLeft = b - 1
	cw = Fn4175(m, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = d
		l = c
		n = J
		o = i
		p = 2
		goto a
	}
	aW = cw
	goto ar
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(al)
	K = f + 11
	goto D
E:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto as
	}
	N = K
	an = 1
	aX = am
	aY = am
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	aZ = am
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ao = aX
	ap = aY
ax:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(aZ == a0) != 0 {
		goto ay
	}
	a1 = N
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		k = d
		l = c
		n = K
		o = i
		p = 3
		goto a
	}
	a3 = a2
	goto F
as:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cF
	an = cG
	aX = cI
	aY = cH
	goto at
aB:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a2 = 0
	goto e
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aZ = cP
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = cS
	ap = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn5801(m, ao, N, an, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aB
	}
	a1 = cU
	goto az
aA:
	a2 = a1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	c8 = *(*int32)(unsafe.Add(a, _consts[54]))
	P = c8
	Q = f + 12
	goto H
I:
	da = m.G1
	if da == 2 {
		goto aC
	}
	S = d
	ar = P
	as = 1
	at = Q
aD:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	a4 = 0
aF:
	if base.B2i32(dj == 0)|base.B2i32(a4 == 0) != 0 {
		goto aG
	}
	a6 = S
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		k = d
		l = c
		n = P
		o = Q
		p = 4
		goto a
	}
	a8 = a7
	goto J
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	dg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	di = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = df
	ar = dg
	as = dh
	at = di
	goto aD
aJ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a7 = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a4 = dq
	goto aF
aG:
	a5 = 1
	m.StepsLeft = b - 1
	dr = Fn6923(m, S, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a5 {
		goto aJ
	}
	a6 = dr
	goto aH
aI:
	a7 = a6
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, _consts[53]))
	t = dG
	goto N
O:
	a9 = dH
	goto P
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto aK
	}
	aw = t
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
aN:
	V = aw
	goto R
aK:
	m.StepsLeft = b - 1
	dJ = Fn6212(m, 16883718, 4)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = au
		l = t
		n = U
		o = av
		p = 5
		goto a
	}
	aw = dJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[53])) = aw
	goto aN
S:
	dN = m.G0
	ba = 16
	ax = dN - ba
	m.G0 = ax
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bb
	dO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	dP = Fn6861(m, dO)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ba
	ay = f + 4
	az = base.B2i32(dP != 0)
	goto T
U:
	W = 0
	dR = m.G1
	if dR == 2 {
		goto aO
	}
	aA = U
	aB = V
	aC = 1
	aD = ay
	aE = az
	bc = W
	bd = W
	be = W
aP:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	bf = W
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	X = aE
	aH = bc
	aI = bd
	aJ = be
aT:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(bf == bh) != 0 {
		goto aU
	}
	bi = X
aV:
	ei = m.G1
	if ei == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		k = ay
		l = V
		n = U
		o = az
		p = 6
		goto a
	}
	bk = bj
	goto V
aO:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 32
	dV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = dW
	aB = dX
	aC = dY
	aD = dZ
	aE = d0
	bc = d3
	bd = d1
	be = d2
	goto aP
aX:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aH
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	bj = 0
	goto g
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bf = ea
	goto aR
aS:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	ed = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	if aE != 0 {
		goto aY
	}
	bg = 1
aZ:
	X = bg
	aH = ee
	aI = aF
	aJ = aG
	goto aT
aY:
	bg = 4
	goto aZ
aU:
	m.StepsLeft = b - 1
	eg = Fn7042(m, aJ, aA, aB, aC, aD, X, aH)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aX
	}
	bi = eg
	goto aV
aW:
	m.G0 = aI + 16
	bj = bi
	goto g
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bl
}
func Fn3542(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bb, bc, bd, be, bf, u, bg, bh, bi, bj, c, g, ax, h, bk int32
	var bl, bm, bn, bo, bp, bq, e, br, bs, O, bt, ay, bu, bv, P, bw int32
	var bx, v, az, by, Q, bz, bA, bB, w, bC, bD, bE, aA, aB, aC, x int32
	var y, z, bF, aD, bG, r, bH, bI, bJ, bK, bL, s, bM, bN, bO, bP int32
	var bQ, bR, d, aE, R, aF, aG, aH, bS, bT, bU, bV, bW, bX, bY, aI int32
	var bZ, b0, b1, b2, aJ, aK, b3, S, aL, T, b4, aM, aN, E, A, U int32
	var aO, b5, b6, b7, V, b8, aP, b9, ca, cb, cc, W, aQ, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, aR, X, aS int32
	var aT, aU, aV, Y, cs, F, ct, aW, aX, Z, cu, cv, cw, aY, aa, ab int32
	var cx, G, ac, ad, ae, cy, af, cz, cA, cB, cC, cD, ag, cE, cF, cG int32
	var i, aZ, a0, cH, cI, cJ, cK, cL, cM, cN, H, cO, cP, cQ, I, B int32
	var cR, a1, cS, cT, C, cU, J, cV, cW, cX, K, cY, cZ, a2, c0, ah int32
	var c1, c2, c3, ai, aj, ak, al, c4, c5, c6, c7, c8, c9, am, da, db int32
	var dc, dd, de, an, a3, a4, a5, df, dg, dh, ao, ap, di, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, L, ar, as, dr, ds, dt, du, dv, dw, dx int32
	var at, dy, a6, dz, dA, au, dB, a7, dC, dD, a8, a9, dE, dF, dG, dH int32
	var dI, dJ, av, dK, dL, dM, dN, dO, j, k, l, n, o, dP, dQ, dR int32
	var dS, dT, dU, D, dV, dW, dX int32
	var dY, p, dZ, f, aw, ba, q int64
	_ = cZ
	N = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	c = l0
	p = l1
	g = l2
	ax = N
	h = N
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	e = N
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	O = ax
m:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(e == ay) != 0 {
		goto n
	}
	P = O
o:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto p
	}
	v = base.B2i32(P < 0)
q:
	if v != 0 {
		goto r
	}
	az = 1
s:
	if az != 0 {
		goto t
	}
	G = c
	aw = p
	ac = g
	ad = v
	ae = h
u:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 5) != 0 {
		goto v
	}
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	an = G
	ba = aw
	a3 = ac
	a4 = ad
	a5 = ae
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	ao = an
	ap = a3
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 6) != 0 {
		goto B
	}
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dY = *(*int64)(unsafe.Add(a, uint32(u)+4))
	c = bg
	p = dY
	g = bh
	ax = bi
	h = bj
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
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
	e = bq
	goto k
l:
	bs = 18815604
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	O = bs
	goto m
n:
	m.StepsLeft = b - 1
	bu = Fn3291(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = c
		q = p
		k = g
		l = O
		n = h
		o = 0
		goto a
	}
	P = bu
	goto o
p:
	v = P
	goto q
r:
	az = bw
	goto s
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	w = v
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	f = p
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	x = g
	y = w
	z = h
L:
	bF = m.G1
	aD = 0
	if z&base.B2i32(bF == aD) == aD {
		goto M
	}
	aV = x
	Y = y
N:
	cs = m.G1
	if cs != 0 {
		goto O
	}
	F = base.B2i32(f != 0)
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	Z = F
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	aY = c
T:
	aa = aY
	ab = Z
c:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	G = aa
	aw = f
	ac = ab
	ad = Y
	ae = z
	goto u
E:
	Q = 1
	m.StepsLeft = b - 1
	Fn3296(m, c, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Q {
		j = c
		q = p
		k = g
		l = v
		n = h
		o = Q
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = bB
	goto H
I:
	m.StepsLeft = b - 1
	dZ = Fn7969(m, w, p, g)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = c
		q = p
		k = g
		l = w
		n = h
		o = 2
		goto a
	}
	f = dZ
	goto J
K:
	if f < 0 {
		goto V
	}
W:
	aB = c + 84
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = aB
	y = aC
	z = base.B2i32(aC == 0)
	goto L
V:
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	if aA != 0 {
		an = c
		ba = f
		a3 = aA
		a4 = w
		a5 = h
		goto y
	}
	goto W
M:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	aT = x
	aU = y
aa:
	aV = aT
	Y = aU
	goto N
X:
	r = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	d = y
	aE = r
	R = r
	aF = r
	aG = r
	aH = r
ac:
	bS = m.G1
	if bS == 2 {
		goto ad
	}
	aI = r
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	S = aE
	aL = R
	T = aH
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	aM = S
	aN = aL
	E = aG
ai:
	A = aM
	U = aN
	aO = aF
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	V = aO
al:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(aI == aP) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
d:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
e:
	cq = m.G1
	if cq == 1 {
		j = c
		q = f
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	goto Y
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bM
	aE = bR
	R = bN
	aF = bO
	aG = bP
	aH = bQ
	goto ac
aq:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	goto e
ad:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aI = bY
	goto ae
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if b0 != 0 {
		goto ar
	}
	aJ = R
as:
	aK = d + 60
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	S = base.B2i32(b3 <= 0)
	aL = aJ
	T = aK
	goto ag
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn2888(m, b1)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto as
ah:
	if S != 0 {
		goto d
	}
	aM = 16
	aN = 0
	E = d + 48
	goto ai
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+A-16)))
	V = b7
	goto al
am:
	m.StepsLeft = b - 1
	Fn6615(m, V)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+A-12)))
	m.StepsLeft = b - 1
	Fn2888(m, cc)
	a = m.M
	b = m.StepsLeft
	W = U + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = base.B2i32(W < aQ)
	if W < aQ {
		A = A + 24
		U = W
		aO = cd
		goto aj
	}
	goto d
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn2888(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2888(m, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aR = c + 88
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if X != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	aS = c + 92
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	aT = aS
	aU = X
	goto aa
at:
	m.StepsLeft = b - 1
	Fn2888(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	goto au
O:
	F = aV
	goto P
Q:
	if F != 0 {
		aa = c
		ab = F
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aX = base.B2i32(aW&16 == 0)
	if aW&16 == 0 {
		aa = c
		ab = aX
		goto c
	}
	Z = aX
	goto R
S:
	m.StepsLeft = b - 1
	cv = Fn3548(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		j = c
		q = f
		k = Z
		l = Y
		n = z
		o = 4
		goto a
	}
	aY = cv
	goto T
U:
	m.StepsLeft = b
	return f
v:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto av
	}
	i = G
	aZ = af
	a0 = af
aw:
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	H = af
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	I = aZ
	B = a0
aA:
	cR = m.G1
	a1 = 0
	if base.B2i32(cR == a1)|base.B2i32(H == a1) != 0 {
		goto aB
	}
	C = I
aC:
	cU = m.G1
	if cU != 0 {
		goto aD
	}
	J = base.B2i32(B != 64)
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	K = i
aG:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(H == 1) != 0 {
		goto aH
	}
aI:
	ah = K
f:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(H == 2) != 0 {
		goto aJ
	}
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
aM:
	dd = m.G1
	if dd == 1 {
		j = G
		q = aw
		k = ac
		l = ad
		n = ae
		o = 5
		goto a
	}
	goto w
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	i = cE
	aZ = cG
	a0 = cF
	goto aw
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = al
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto aM
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	H = cN
	goto ay
az:
	cP = *(*int32)(unsafe.Add(a, _consts[47]))
	cQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	I = cQ
	B = cP
	goto aA
aB:
	m.StepsLeft = b - 1
	cS = Fn2375(m, 16851380, B, I)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ai = i
		aj = I
		ak = B
		al = 0
		goto b
	}
	C = cS
	goto aC
aD:
	J = B
	goto aE
aF:
	if J != 0 {
		ah = i
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cW&131072 == 0 {
		ah = i
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, _consts[55]))
	K = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn6774(m, C, K, 27)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c0 = m.G1
	if c0 == a2 {
		ai = K
		aj = C
		ak = J
		al = a2
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2398(m, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ai = ah
		aj = C
		ak = J
		al = 2
		goto b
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
z:
	dg = *(*int32)(unsafe.Add(a, _consts[47]))
	dh = *(*int32)(unsafe.Add(a, uint32(an+24)))
	ao = dh
	ap = dg
	goto A
B:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	L = 16800605
	ar = ap
	as = ao
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	at = 0
aQ:
	dy = m.G1
	a6 = 0
	if base.B2i32(dy == a6)|base.B2i32(at == a6) != 0 {
		goto aR
	}
	au = L
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(at == 1) != 0 {
		goto aT
	}
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	dN = m.G1
	if dN == 1 {
		j = ao
		q = ba
		k = ap
		l = a4
		n = a5
		o = 6
		goto a
	}
	goto C
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	L = do
	ar = dp
	as = dq
	goto aO
g:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto aW
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	at = dx
	goto aQ
aR:
	m.StepsLeft = b - 1
	dz = Fn2375(m, L, ar, as)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		a8 = L
		a9 = 0
		goto g
	}
	au = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2398(m, au)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dC = m.G1
	if dC == a7 {
		a8 = au
		a9 = a7
		goto g
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var k, j, l, af, ag, ah, ai, R, S, a3, a4, a5, a6, a7, a8, a9 int32
	var r, ba, bb, aj, b, bc, ak, T, bd, be, U, s, x, V, bf, bg int32
	var bh, bi, n, o, p, bj, al, am, bk, bl, bm, bn, bo, t, bp, bq int32
	var br, bs, bt, W, X, y, u, an, bu, bv, bw, bx, by, bz, bA, Y int32
	var bB, bC, ao, d, bD, ap, bE, bF, z, bG, bH, bI, aq, bJ, ar, bK int32
	var as, at, bL, bM, bN, bO, bP, bQ, v, bR, bS, bT, au, bU, e, bV int32
	var av, aw, Z, bW, bX, bY, bZ, b0, b1, b2, b3, A, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, ax, ay, cc, cd, az, ce, cf, cg, ch, ci, cj, aA int32
	var ck, cl, cm, cn, co, aB, aC, cp, aa, cq, g, B, C, D, E, cr int32
	var aD, aE, cs, ct, aF, F, G, cu, aG, cv, aH, cw, cx, cy, cz, cA int32
	var ab, cB, cC, cD, H, ac, aI, cE, cF, cG, cH, cI, cJ, cK, aJ, cL int32
	var cM, aK, q, cN, aL, aM, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var ad, cY, cZ, c0, c1, c2, c3, ae, c4, c5, c6, aN, w, c7, I, J int32
	var K, L, N, O, P, Q, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var aO, dh int64
	i = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	k = l0
	j = l1
	l = l2
	af = i
	ag = i
	ah = i
	ai = i
	R = i
	S = i
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	r = i
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	b = af
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	s = ag
	x = ah
	V = ai
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	n = x
	o = R
	p = S
q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(r == al) != 0 {
		goto r
	}
	e = s
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	Z = k
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	aa = Z
w:
	cq = m.G1
	if cq == 0 {
		w = aa
		goto a
	}
	g = aa
	B = e
	C = n
	D = o
	E = p
c:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	F = j
	G = l
y:
	cu = m.G1
	if F != 0 {
		goto z
	}
	aG = 1
A:
	if aG != 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 != 0 {
		goto D
	}
	ae = b + 20
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 3) != 0 {
		goto F
	}
	aN = g
G:
	w = aN
a:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = aU
	j = a2
	l = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	R = a0
	S = a1
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = Q
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = P
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	m.StepsLeft = c
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto k
l:
	bb = m.G0
	aj = bb - 48
	m.G0 = aj
	b = aj
	goto m
n:
	if l == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(T+248)))
	if bd != 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(T+244)))
	U = be
K:
	s = U
	x = base.B2i32(U == 2)
	V = T
	goto o
I:
	w = 0
	goto a
J:
	U = 2
	goto K
p:
	if x != 0 {
		g = k
		B = s
		C = x
		D = R
		E = S
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	n = bi
	o = bg
	p = bh
	goto q
r:
	am = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	W = s
	X = n
	y = o
	u = p
	an = am
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	Y = am
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	d = an
Q:
	bD = m.G1
	ap = 0
	if base.B2i32(bD == ap)|base.B2i32(Y == ap) != 0 {
		goto R
	}
	z = y
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
U:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(Y == 1) != 0 {
		goto V
	}
	ar = u
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		I = k
		J = j
		K = l
		L = s
		N = n
		O = o
		P = p
		Q = 0
		goto b
	}
	e = au
	goto s
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = bp
	X = bt
	y = bq
	u = br
	an = bs
	goto M
e:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	au = 0
	goto d
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = bA
	goto O
P:
	bC = m.G0
	ao = bC - 32
	m.G0 = ao
	d = ao
	goto Q
R:
	m.StepsLeft = c - 1
	bE = Fn3594(m, y, u, 128)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		as = y
		at = 0
		goto e
	}
	z = bE
	goto S
T:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	goto U
V:
	m.StepsLeft = c - 1
	bI = Fn2426(m, 3297, d, 3296, z)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bJ = m.G1
	if bJ == aq {
		as = z
		at = aq
		goto e
	}
	ar = bI
	goto W
X:
	m.G0 = d + 32
	au = ar
	goto d
t:
	if e == 10 {
		g = k
		B = e
		C = n
		D = o
		E = p
		goto c
	}
	av = 0
	aw = base.B2i32(e&1 == av)
	if aw != av {
		Z = aw
		goto u
	}
	if !(e < 0) {
		w = int32(uint32(e) >> 1)
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0 - e>>1
	w = -1
	goto a
v:
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	A = e
Z:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	ax = 0
ab:
	if base.B2i32(b4 == 0)|base.B2i32(ax == 0) != 0 {
		goto ac
	}
	az = A
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cp = m.G1
	if cp == aC {
		I = Z
		J = j
		K = l
		L = e
		N = n
		O = o
		P = p
		Q = aC
		goto b
	}
	aa = aB
	goto w
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	A = b3
	goto Z
af:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aA
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = A
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aA
	aB = 0
	goto f
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ax = cb
	goto ab
ac:
	ay = 0
	m.StepsLeft = c - 1
	cc = Fn4200(m, A, ay)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto af
	}
	az = cc
	goto ad
ae:
	aB = az
	goto f
x:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aE = 8
	cs = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ct = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	aF = *(*int32)(unsafe.Add(a, uint32(g+128)))
	F = base.B2i32(aF == 2)
	G = aF
	goto y
z:
	aG = cu
	goto A
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
aj:
	goto C
ag:
	aH = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	H = b
	ac = G
	aI = aH
al:
	cE = m.G1
	if cE == 2 {
		goto am
	}
	aJ = aH
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
	q = aI
ap:
	cN = m.G1
	aL = 0
	if base.B2i32(cN == aL)|base.B2i32(aJ == aL) != 0 {
		goto aq
	}
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
g:
	c1 = m.G1
	if c1 == 1 {
		I = g
		J = F
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 2
		goto b
	}
	goto ah
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	H = cB
	ac = cC
	aI = cD
	goto al
at:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto g
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aJ = cK
	goto an
ao:
	cM = m.G0
	aK = cM - 16
	m.G0 = aK
	q = aK
	goto ap
aq:
	aM = 1
	m.StepsLeft = c - 1
	Fn6502(m, q, ac, aM)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == aM {
		goto at
	}
	goto ar
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dh
	cR = base.I32_div_s(cQ, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_s(cR)
	m.G0 = q + 16
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	goto aj
D:
	ae = F
	goto E
F:
	m.StepsLeft = c - 1
	c5 = Fn6375(m, g, 2273, ae, 2)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		I = g
		J = ae
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 3
		goto b
	}
	aN = c5
	goto G
H:
	m.G0 = b + 48
	m.StepsLeft = c
	return w
}
func Fn3601(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ, c, ag, x int32
	var ah, y, z, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, ai, k, d int32
	var aT, aU, aj, ak, T, E, g, aV, A, al, U, V, W, aW, am, aX int32
	var aY, an, X, aZ, ao, ap, a0, aq, e, Y, a1, a2, ar, a3, h, a4 int32
	var F, l, a5, a6, a7, Z, a8, B, a9, aa, as, ab, ba, at, n, o int32
	var G, p, bb, au, bc, bd, C, be, bf, bg, av, bh, bi, bj, bk, bl int32
	var H, bm, bn, bo, bp, ac, ad, I, aw, bq, br, bs, bt, bu, bv, bw int32
	var ax, bx, by, ae, af, bz, ay, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var J, bJ, bK, bL, bM, K, L, N, O, bN, D, P, Q, R, S, bO int32
	var bP, bQ, q, r, s, t, u, v, bR, bS, bT, bU, bV, bW, w, bX int32
	var bY, bZ int32
	_ = bA
	i = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	ag = i
	x = i
	ah = i
	y = i
	z = i
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	f = i
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = ag
	d = ah
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	T = k
	E = x
	g = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	V = T
	W = z
n:
	aW = m.G1
	am = 0
	if base.B2i32(aW == am)|base.B2i32(f == am) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	an = V
	X = W
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	e = an
	Y = E
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	h = c
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	F = Y
	l = X
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	Z = F
z:
	a8 = m.G1
	if a8 != 0 {
		goto A
	}
	B = base.B2i32(Z == 0)
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	n = e
	o = B
	G = g
	p = l
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	C = G
F:
	be = m.G1
	if be == 0 {
		goto G
	}
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	K = n
	L = o
	N = C
	O = p
b:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	D = h
	P = K
	Q = L
	R = N
	S = O
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = aE
	ag = aF
	x = aJ
	ah = aG
	y = aH
	z = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	f = aQ
	goto h
i:
	aS = m.G0
	ai = aS - 16
	m.G0 = ai
	k = base.B2i32(c == 0)
	d = ai
	goto j
k:
	if k != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	if c&3 != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	T = ak
	E = ak
	g = aj
	goto l
m:
	A = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(A == 17890288)
	if A == 17890288 {
		an = A
		X = al
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto O
	}
	V = U
	W = al
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, E, 17890288)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		q = c
		r = V
		s = E
		t = g
		u = W
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = c + 20
	ap = g & 1
	if ap != 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = a0
Q:
	e = aq
	Y = ap
	goto t
P:
	aq = ao
	goto Q
u:
	m.StepsLeft = b - 1
	a2 = Fn3600(m, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a3 = m.G1
	if a3 == ar {
		q = c
		r = e
		s = Y
		t = g
		u = X
		v = ar
		goto a
	}
	h = a2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	F = d + 12
	l = d + 8
	goto x
y:
	m.StepsLeft = b - 1
	a6 = Fn3598(m, e, F, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		q = h
		r = e
		s = F
		t = g
		u = l
		v = 2
		goto a
	}
	Z = a6
	goto z
A:
	B = Z
	goto B
C:
	if B != 0 {
		K = e
		L = B
		N = g
		O = l
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		K = e
		L = B
		N = aa
		O = l
		goto b
	}
	as = e + 4
	ab = *(*int32)(unsafe.Add(a, uint32(as)))
	ba = base.B2i32(uint32(ab) < 257)
	if uint32(ab) < 257 {
		goto R
	}
	at = 256
S:
	n = ba
	o = as
	G = aa
	p = at
	goto D
R:
	at = ab
	goto S
E:
	au = 0
	m.StepsLeft = b - 1
	bc = Fn3602(m, h, 16, G, p, au, au)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = h
		r = n
		s = o
		t = G
		u = p
		v = 3
		goto a
	}
	C = bc
	goto F
G:
	if n != 0 {
		K = n
		L = o
		N = C
		O = p
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf - 256
	goto H
I:
	av = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	ac = C
	ad = 16936679
	I = d
	aw = av
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	ax = av
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	af = aw
Y:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(ax == ay) != 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		q = h
		r = n
		s = o
		t = C
		u = p
		v = 4
		goto a
	}
	goto J
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = bm
	ad = bn
	I = bo
	aw = bp
	goto U
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ax = bw
	goto W
X:
	by = m.G0
	ae = by - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = I
	af = ae
	goto Y
Z:
	m.StepsLeft = b - 1
	bA = Fn5714(m, ac, ad, I)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = af + 16
	goto d
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn2296(m, D, 16819091)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = D
		r = P
		s = Q
		t = R
		u = S
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, h, d, K, i, q, L, aj, ak, al, am, a5, a6, a7, a8, a9 int32
	var ba, bb, k, bc, bd, N, an, O, be, P, f, ao, l, bf, ap, aq int32
	var ar, r, n, s, as, at, bg, Q, t, bh, au, av, bi, bj, bk, bl int32
	var bm, u, bn, bo, bp, bq, R, S, o, aw, br, bs, bt, bu, bv, bw int32
	var bx, ax, by, bz, T, U, bA, ay, bB, bC, az, bD, bE, bF, bG, bH int32
	var bI, bJ, v, bK, bL, bM, aA, bN, aB, aC, g, V, bO, w, bP, W int32
	var X, p, x, bQ, aD, bR, bS, bT, bU, bV, y, bW, bX, bY, bZ, Y int32
	var Z, z, aE, b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aa, ab, b9 int32
	var aG, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, cj, ck, cl, aH, cm int32
	var cn, ac, ad, co, cp, cq, aI, B, cr, C, aJ, aK, aL, cs, ct, aM int32
	var cu, cv, cw, cx, cy, D, cz, cA, cB, cC, ae, af, E, aN, cD, cE int32
	var cF, cG, cH, cI, cJ, aO, cK, cL, ag, ah, cM, aP, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, F, cW, cX, cY, cZ, c0, ai, c1, c2, G, H int32
	var I, J, c3, c4, c5, c6, c7, c8, e, c9, da, db int32
	_, _, _ = ca, cp, cN
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	d = l1
	K = l2
	i = l3
	q = l4
	L = l5
	aj = j
	ak = j
	al = j
	am = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	P = aj
	f = ak
	ao = al
	l = am
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	aq = K
	ar = L
m:
	r = aq
	n = q
	s = ar
	as = P
	at = ao
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Q = as
	t = at
p:
	bh = m.G1
	au = 0
	if base.B2i32(bh == au)|base.B2i32(k == au) != 0 {
		goto q
	}
	aB = s
r:
	aC = aB
	g = Q
	V = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO != 0 {
		goto t
	}
	w = base.B2i32(uint32(i) <= uint32(n+g))
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	p = w
	x = V
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		aI = p
		B = x
		goto z
	}
	ac = p
	ad = x
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	aI = ac
	B = ad
z:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	aK = aI
	aL = g
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 40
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a4
	K = aW
	i = aX
	q = aY
	L = aZ
	aj = a0
	ak = a1
	al = a2
	am = a3
	goto g
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 40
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
	k = bb
	goto i
j:
	bd = m.G0
	N = bd - 48
	m.G0 = N
	an = (d + 16) & -16
	O = N - an
	m.G0 = O
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+O))) = uint8(be)
	P = base.B2i32(uint32(i) <= uint32(q))
	f = N
	ao = an
	l = O
	goto k
l:
	if P != 0 {
		goto b
	}
	if L != 0 {
		goto L
	}
	ap = 16948810
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 16948811
	goto M
o:
	if d != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	Q = 0
	t = f + 32
	goto p
N:
	base.MemoryFill(m, l, int32(0), d)
	goto O
q:
	av = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	R = h
	S = s
	o = t
	aw = av
Q:
	br = m.G1
	if br == 2 {
		goto R
	}
	ax = av
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	U = aw
U:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ax == ay) != 0 {
		goto V
	}
	az = o
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		G = s
		H = Q
		I = t
		J = 0
		goto a
	}
	aB = aA
	goto r
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = bn
	S = bo
	o = bp
	aw = bq
	goto Q
Y:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	aA = 0
	goto c
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ax = bx
	goto S
T:
	bz = m.G0
	T = bz - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	U = T
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn5714(m, R, S, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Y
	}
	az = bB
	goto W
X:
	m.G0 = U + 16
	aA = az
	goto c
t:
	w = aC
	goto u
v:
	if w != 0 {
		ac = w
		ad = V
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	if uint32((W-32)&255) < 95 {
		goto Z
	}
	X = 46
aa:
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	p = f + 16
	x = X
	goto w
Z:
	X = W
	goto aa
x:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	Y = h
	Z = 16782345
	z = p
	aE = aD
ac:
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	aF = aD
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	ab = aE
ag:
	b9 = m.G1
	aG = 0
	if base.B2i32(b9 == aG)|base.B2i32(aF == aG) != 0 {
		goto ah
	}
ai:
	cc = m.G1
	if cc == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cm = m.G1
	if cm == aH {
		G = p
		H = g
		I = x
		J = aH
		goto a
	}
	goto y
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = bW
	Z = bX
	z = bY
	aE = bZ
	goto ac
ak:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto d
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ae
af:
	b8 = m.G0
	aa = b8 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = z
	ab = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	ca = Fn5714(m, Y, Z, z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = ab + 16
	goto d
B:
	m.StepsLeft = b - 1
	cp = Fn5839(m, h, 16955127, 3)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto a
	}
	goto C
D:
	C = g + 1
	aJ = base.B2i32(C != d)
	if C != d {
		aC = aJ
		g = C
		V = B
		goto s
	}
	aK = aJ
	aL = C
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto G
H:
	aM = 0
	cu = m.G1
	if cu == 2 {
		goto al
	}
	ae = h
	af = 16809831
	E = f
	aN = aM
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aO = aM
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	ah = aN
aq:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto ar
	}
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		G = aK
		H = aL
		I = B
		J = 3
		goto a
	}
	goto I
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = cz
	af = cA
	E = cB
	aN = cC
	goto am
au:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto e
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = cJ
	goto ao
ap:
	cL = m.G0
	ag = cL - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ah = ag
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn5714(m, ae, af, E)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	goto as
at:
	m.G0 = ah + 16
	goto e
J:
	ai = d + n
	c1 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		r = d + r
		n = ai
		s = 16948810
		as = c1
		at = B
		goto n
	}
	goto b
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return h
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, j, aB, aC, aD, aE, aF, f, c, g, O int32
	var P, aG, aH, aI, aJ, aK, aL, aM, q, aN, Q, R, S, T, U, h int32
	var d, V, r, W, X, aO, k, v, aP, Y, aQ, Z, aa, ab, w, x int32
	var ac, ad, ae, af, ag, ah, y, ai, aR, aj, ak, al, i, z, am, s int32
	var t, l, aS, n, aT, an, aU, aV, o, aW, ao, ap, aX, aY, aq, A int32
	var u, aZ, a0, ar, a1, B, a2, as, at, au, av, a3, C, D, E, F int32
	var a4, a5, G, a6, a7, a8, H, I, J, K, L, N, a9, ba, bb, bc int32
	var bd, be, p, bf, bg, bh int32
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	O = e
	P = e
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = e
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = O
	d = P
	V = e
	r = e
	W = e
	X = e
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = g
	t = h
	l = d
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	n = s
m:
	aT = m.G1
	an = 0
	if base.B2i32(aT == an)|base.B2i32(q == an) != 0 {
		goto n
	}
	o = t
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	A = c
	u = l
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	B = A
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
u:
	as = B
	at = n
	au = o
	av = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	C = as
	D = at
	E = au
	F = av
b:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	G = f
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = aB
	c = aC
	g = aD
	O = aF
	P = aE
	goto e
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = Q + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	h = R
	d = U
	V = U & 1
	r = Q
	W = S
	X = T
	goto i
j:
	if V == 0 {
		goto C
	}
	Y = r + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aQ) < uint32(Y) {
		C = c
		D = g
		E = h
		F = d
		goto b
	}
	i = int32(uint32(d) >> 1)
	z = Y
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	am = int32(uint32(i) >> 2)
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i << 20 & 3145728
	s = base.B2i32(uint32(i) < 52)
	t = i
	l = am
	goto k
D:
	Z = k - 1
	aa = 3
	ab = Z & aa
	if uint32(k-2) < uint32(aa) {
		goto E
	}
	w = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 4
	if x != Z&-4 {
		w = x
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+X-3)))
	ad = 16711935
	ae = base.I32_rotr(ac&ad, int32(8)) | base.I32_rotr(ac, int32(24))&ad
	if ab == 0 {
		i = ae
		z = v
		goto c
	}
	af = ae
	ag = w + 5
G:
	ah = af
	y = W + (ag + r)
	ai = ab
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = aR | ah<<8
	ak = 1
	al = ai - ak
	if al != 0 {
		ah = aj
		y = y + ak
		ai = al
		goto H
	}
	i = aj
	z = v
	goto c
C:
	if d != 0 {
		goto I
	}
	k = 9
J:
	v = r + k
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(v) <= uint32(aP) {
		goto D
	}
	C = c
	D = g
	E = h
	F = d
	goto b
I:
	k = base.I32_ctz(d) + 1
	goto J
E:
	af = int32(uint32(d) >> (uint(k) % 32))
	ag = 1
	goto G
l:
	if s != 0 {
		as = c
		at = s
		au = t
		av = l
		goto v
	}
	n = l - 12
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn3709(m, c, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = f
		I = c
		J = n
		K = t
		L = l
		N = 0
		goto a
	}
	o = aU
	goto o
p:
	ao = o + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aX = base.B2i32(ap&32 == 0)
	if ap&32 == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = aY
L:
	A = aX
	u = aq
	goto q
K:
	aq = ao
	goto L
r:
	m.StepsLeft = b - 1
	a0 = Fn1844(m, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a1 = m.G1
	if a1 == ar {
		H = f
		I = A
		J = n
		K = o
		L = u
		N = ar
		goto a
	}
	B = a0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto u
w:
	m.StepsLeft = b
	return
x:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16869179, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		H = G
		I = C
		J = D
		K = E
		L = F
		N = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, f, Z, aa, ab int32
	var q, aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, ac, aT, aU, r, s int32
	var t, aV, ad, aW, ae, aX, aY, N, aZ, u, a0, O, a1, a2, a3, a4 int32
	var a5, A, a6, a7, a8, a9, P, B, af, ag, ba, bb, bc, bd, be, bf int32
	var bg, ah, bh, bi, Q, ai, R, S, bj, aj, ak, bk, bl, al, bm, bn int32
	var bo, bp, bq, br, bs, C, bt, bu, bv, am, an, bw, T, bx, by, D int32
	var ao, bz, U, bA, bB, bC, bD, bE, V, bF, bG, bH, e, ap, W, bI int32
	var bJ, bK, bL, bM, bN, bO, v, bP, bQ, E, bR, aq, bS, bT, c, bU int32
	var ar, bV, bW, as, w, bX, bY, at, bZ, b0, F, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, G, H, I, J, b9, ca, cb, cc, cd, ce, X, cf, cg int32
	var ch, au, ci, h, cj, ck, cl, x, y, cm, av, cn, co, cp, Y, cq int32
	var K, cr, cs, aw, ct, cu, d, cv, ax, i, cw, cx, ay, cy, cz, cA int32
	var az, L, cB, j, k, l, n, cC, cD, cE, cF, cG, cH, z, cI, cJ int32
	var cK int32
	_ = b6
	o = 0
	aA = m.G1
	if aA == 2 {
		goto j
	}
	f = l0
	Z = o
	aa = o
	ab = o
	q = o
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	g = o
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	r = Z
	s = aa
	t = ab
o:
	aV = m.G1
	if s != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	u = s
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	T = r
u:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto v
	}
	D = base.B2i32(T == 0)
w:
	if D != 0 {
		goto x
	}
	ao = 1
y:
	if ao == 0 {
		L = f
		goto e
	}
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = u
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	x = D
	y = q
C:
	cm = m.G1
	if x != 0 {
		goto D
	}
	av = 1
E:
	if av != 0 {
		goto F
	}
	K = x
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	d = K
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	ay = h
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	az = f
O:
	L = az
e:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aF
	Z = aJ
	aa = aG
	ab = aH
	q = aI
	goto k
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = n
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = b
	return 0
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto m
n:
	aS = m.G0
	ac = aS - 16
	m.G0 = ac
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	aU = *(*int32)(unsafe.Add(a, _consts[57]))
	r = aU
	s = aT
	t = ac
	goto o
p:
	ad = aV
	goto q
r:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(g == ae) != 0 {
		goto Q
	}
	N = s
R:
	aZ = m.G1
	if aZ == 0 {
		goto S
	}
T:
	u = N
	goto s
Q:
	m.StepsLeft = b - 1
	aX = Fn6212(m, 16851841, 9)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = r
		k = s
		l = q
		n = 0
		goto a
	}
	N = aX
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[56])) = N
	goto T
t:
	O = 0
	a1 = m.G1
	if a1 == 2 {
		goto U
	}
	P = r
	B = u
	af = O
	ag = O
V:
	ba = m.G1
	if ba == 2 {
		goto W
	}
	ah = O
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	R = af
	S = ag
Z:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(ah == aj) != 0 {
		goto aa
	}
	al = B
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = 1
	bw = m.G1
	if bw == an {
		j = r
		k = u
		l = q
		n = an
		goto a
	}
	T = am
	goto u
U:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	P = a6
	B = a7
	af = a9
	ag = a8
	goto V
ad:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	am = 0
	goto g
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto X
Y:
	bi = m.G0
	Q = bi - 16
	m.G0 = Q
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	R = ai
	S = Q
	goto Z
aa:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn6909(m, R, P, B, ak)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto ad
	}
	al = bk
	goto ab
ac:
	m.G0 = S + 16
	am = al
	goto g
v:
	D = T
	goto w
x:
	ao = bx
	goto y
z:
	U = 0
	bA = m.G1
	if bA == 2 {
		goto ae
	}
	e = f
	ap = U
	W = U
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	v = U
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	E = ap
aj:
	bR = m.G1
	aq = 0
	if base.B2i32(bR == aq)|base.B2i32(v == aq) != 0 {
		goto ak
	}
	c = E
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
	w = W
an:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
ap:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(v == 1) != 0 {
		goto aq
	}
f:
	b0 = m.G1
	if b0 != 0 {
		goto ar
	}
	F = base.B2i32(c == 0)
as:
	b1 = m.G1
	if b1 == 0 {
		goto at
	}
au:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(v == 2) != 0 {
		goto av
	}
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(v == 3) != 0 {
		goto aw
	}
ax:
	b8 = m.G1
	if b8 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ci = m.G1
	if ci == 1 {
		j = D
		k = u
		l = q
		n = 2
		goto a
	}
	h = au
	goto A
ae:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = bF
	ap = bH
	W = bG
	goto af
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = J
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = G
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = I
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	au = 0
	goto h
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	v = bO
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, _consts[57]))
	E = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	bS = Fn2749(m, E, 4, 17896500)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		G = e
		H = E
		I = W
		J = 0
		goto c
	}
	c = bS
	goto al
am:
	ar = c + 20
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bV&1 != 0 {
		goto az
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bW
aA:
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	w = base.B2i32(e == 0)
	goto an
az:
	as = ar
	goto aA
ao:
	if w != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2743(m, c, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bZ = m.G1
	if bZ == at {
		G = e
		H = c
		I = w
		J = at
		goto c
	}
	goto f
ar:
	F = e
	goto as
at:
	if F != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b2&8 != 0 {
		goto b
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		G = F
		H = c
		I = w
		J = 2
		goto c
	}
	goto b
aw:
	m.StepsLeft = b - 1
	b6 = Fn4906(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		G = F
		H = c
		I = w
		J = 3
		goto c
	}
	goto ax
ay:
	au = c
	goto h
B:
	ck = *(*int32)(unsafe.Add(a, _consts[57]))
	cl = *(*int32)(unsafe.Add(a, _consts[58]))
	x = cl
	y = ck
	goto C
D:
	av = cm
	goto E
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 3) != 0 {
		goto aB
	}
	Y = x
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
aE:
	K = Y
	goto G
aB:
	m.StepsLeft = b - 1
	co = Fn6212(m, 16851841, 9)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = x
		k = h
		l = y
		n = 3
		goto a
	}
	Y = co
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[58])) = Y
	goto aE
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto I
J:
	aw = 1
	m.StepsLeft = b - 1
	ct = Fn6899(m, y, K, aw, t)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aw {
		j = K
		k = h
		l = y
		n = 4
		goto a
	}
	d = ct
	goto K
L:
	if d == h {
		L = f
		goto e
	}
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	i = d + 4
d:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = *(*int32)(unsafe.Add(a, _consts[57]))
	if cw != cx {
		L = f
		goto e
	}
	ay = i
	goto M
i:
	switch d {
	case 0:
		i = 18650180
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	ax = 18651740
aI:
	i = ax
	goto d
aG:
	i = 18650176
	goto d
aF:
	i = 18650172
	goto d
aH:
	ax = 18650108
	goto aI
N:
	m.StepsLeft = b - 1
	cz = Fn3937(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		j = d
		k = ay
		l = y
		n = 5
		goto a
	}
	az = cz
	goto O
P:
	m.G0 = t + 16
	m.StepsLeft = b
	return L
}
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, bP, bQ, bR, bS, bT, q, bU, bV, bW, aq, c, i, bX, bY, bZ int32
	var b0, b1, b2, b3, j, b4, aR, aS, b5, ar, as, b6, aT, aU, aV, b7 int32
	var b8, G, b9, aW, k, R, aX, ca, cb, aY, cc, cd, ce, cf, cg, aZ int32
	var ch, ci, S, a0, cj, ck, cl, cm, cn, co, cp, a1, cq, cr, T, cs int32
	var a2, at, ct, cu, r, cv, a3, cw, a4, cx, cy, cz, cA, cB, cC, a5 int32
	var cD, cE, cF, a6, a7, cG, a8, U, cH, cI, au, cJ, cK, cL, cM, cN int32
	var V, cO, cP, cQ, cR, av, W, a9, H, cS, cT, cU, cV, cW, cX, cY int32
	var s, cZ, ba, c0, X, bb, l, e, bc, c1, Y, c2, bd, be, bf, Z int32
	var c3, bg, bh, c4, c5, aa, c6, c7, bi, c8, aw, c9, t, I, da, db int32
	var dc, J, dd, bj, bk, ab, K, bl, de, ax, bm, bn, ac, ad, ae, df int32
	var dg, dh, af, di, dj, dk, bo, dl, L, N, O, P, Q, dm, dn, do int32
	var dp, dq, dr, ag, ds, dt, du, ay, dv, bp, u, f, n, dw, dx, dy int32
	var ah, dz, bq, br, az, aA, bs, aB, dA, ai, dB, dC, dD, dE, dF, aj int32
	var dG, dH, dI, bt, bu, bv, dJ, dK, dL, dM, dN, dO, dP, aC, dQ, dR int32
	var aD, bw, dS, ak, al, aE, dT, bx, dU, dV, g, dW, aF, dX, dY, dZ int32
	var by, d0, d1, bz, bA, bB, d2, d3, d4, d5, d6, d7, am, d8, d9, ea int32
	var bC, eb, aG, ec, bD, ed, ee, aH, ef, eg, eh, v, w, x, y, ei int32
	var ej, ek, el, em, en, z, eo, ep, eq int32
	var aI, er, es, et, an, o, A, aJ, h, eu, d, bE, bF, B, aK, aL float64
	var bG, bH, bI, aM, aN, C, bJ, bK, ao, bL, ap, ev, aO, bM, D, E float64
	var F float64
	var p, bN, bO, aP int64
	aQ = 0
	aI = float64(0)
	bP = m.G1
	if bP == 2 {
		goto m
	}
	aq = l0
	c = l1
	i = aQ
	an = aI
	o = aI
	A = aI
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	j = aQ
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	as = aq
r:
	b6 = m.G1
	aT = 0
	if base.B2i32(b6 == aT)|base.B2i32(j == aT) != 0 {
		goto s
	}
	G = as
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	k = G
	R = i
v:
	aX = 1
	ca = m.G1
	if ca|R == 0 {
		U = k<<(uint(aX)%32) | aX
		goto w
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	a8 = R
y:
	U = a8
w:
	cH = m.G1
	if cH != 0 {
		goto z
	}
	aJ = base.F64_convert_i32_u(k)
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	bp = c
C:
	u = k
	f = bp
	n = U
	h = aJ
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	d = A
E:
	dy = m.G1
	if dy != 0 {
		goto F
	}
	ah = base.F64_lt(d, float64(0))
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aB = ah
	ap = o
I:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	aG = aB
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	bD = aG
	bM = ap
M:
	ed = m.G1
	if ed == 0 {
		goto N
	}
	aH = bD
O:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	eh = m.G1
	if eh == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 36
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	er = *(*float64)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	es = *(*float64)(unsafe.Add(a, uint32(q)+20))
	et = *(*float64)(unsafe.Add(a, uint32(q)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = bU
	c = bW
	i = bV
	an = er
	o = es
	A = et
	goto n
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = y
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(z)+20)) = E
	*(*float64)(unsafe.Add(a, uint32(z)+28)) = F
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 36
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	j = b3
	goto p
q:
	if c == 0 {
		goto S
	}
	aR = 0
	aS = base.B2i32(c&3 == aR)
	if aS == aR {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = base.B2i32(b5&8223 == 8202)
	if ar == 0 {
		goto U
	}
	as = ar
	goto r
S:
	u = aq
	f = c
	n = i
	h = float64(0)
	goto c
T:
	u = aS
	f = c
	n = i
	h = float64(0)
	goto c
U:
	u = ar
	f = c
	n = i
	h = float64(0)
	goto c
s:
	aU = 1
	aV = 0
	m.StepsLeft = b - 1
	b7 = Fn1555(m, c, aU, aV)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aU {
		v = as
		w = c
		x = i
		D = an
		E = o
		F = A
		y = aV
		goto a
	}
	G = b7
	goto t
u:
	if !(uint32(G) < 1024) {
		aW = G - 53
		k = aW
		R = base.B2i32(1073741823 < uint32(aW))
		goto v
	}
	u = G
	f = c
	n = i
	h = float64(0)
	goto c
x:
	aY = 0
	cc = m.G1
	if cc == 2 {
		goto V
	}
	S = k
	a0 = aY
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	a1 = aY
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	T = a0
aa:
	cs = m.G1
	a2 = 0
	if base.B2i32(cs == a2)|base.B2i32(a1 == a2) != 0 {
		goto ab
	}
	r = T
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	cG = m.G1
	if cG == a7 {
		v = k
		w = c
		x = R
		D = an
		E = o
		F = A
		y = a7
		goto a
	}
	a8 = a6
	goto y
V:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	S = ch
	a0 = ci
	goto W
ae:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = T
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	a6 = 0
	goto i
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a1 = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	T = cr
	goto aa
ab:
	at = 1
	m.StepsLeft = b - 1
	ct = Fn1529(m, T, at, at)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == at {
		goto ae
	}
	r = ct
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3&16384 != 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = S
	a4 = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = a4
	a6 = r
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(r))) = a3&-16744449 | 32768
	a4 = S
	goto ag
z:
	aJ = an
	goto A
B:
	au = 0
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	av = c
	W = U
	a9 = au
	H = au
ai:
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	s = au
ak:
	cZ = m.G1
	ba = 1
	c0 = m.G1
	if c0 != 0 {
		goto al
	}
	X = W & ba
am:
	if X != 0 {
		goto an
	}
	bb = ba
ao:
	if bb != 0 {
		goto ap
	}
	ab = av
	K = W
	bl = X
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
	ac = K
	ad = bl
	ae = H
as:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(s == 3) != 0 {
		goto at
	}
	af = ab
au:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(s == 4) != 0 {
		goto av
	}
	bo = af
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dv = m.G1
	if dv == 1 {
		v = k
		w = c
		x = U
		D = aJ
		E = o
		F = A
		y = 2
		goto a
	}
	bp = ay
	goto C
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	av = cO
	W = cR
	a9 = cP
	H = cQ
	goto ai
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = Q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	ay = 0
	goto e
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	s = cY
	goto ak
al:
	X = a9
	goto am
an:
	bb = cZ
	goto ao
ap:
	l = av
	e = W
	bc = X
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 != 0 {
		goto az
	}
	Y = base.B2i32(e == 0)
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
	Z = Y
aC:
	c3 = m.G1
	bg = 0
	if base.B2i32(c3 == bg)|base.B2i32(s == bg) != 0 {
		goto aD
	}
	aa = l
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 1) != 0 {
		goto aF
	}
	aw = aa
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	t = aw
	I = Z
f:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(s == 2) != 0 {
		goto aI
	}
	J = e
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	bk = I
aL:
	ab = t
	K = J
	bl = bk
	goto aq
az:
	Y = bc
	goto aA
aB:
	if Y != 0 {
		t = l
		I = Y
		goto f
	}
	bd = e & 2
	if bd != 0 {
		t = l
		I = bd
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = base.B2i32(be&31 != 10)
	if be&31 != 10 {
		t = l
		I = bf
		goto f
	}
	Z = bf
	goto aC
aD:
	bh = 0
	m.StepsLeft = b - 1
	c4 = Fn1610(m, l, bh, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		L = l
		N = e
		O = Z
		P = H
		Q = bh
		goto b
	}
	aa = c4
	goto aE
aF:
	m.StepsLeft = b - 1
	c7 = Fn1544(m, aa)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c8 = m.G1
	if c8 == bi {
		L = aa
		N = e
		O = Z
		P = H
		Q = bi
		goto b
	}
	aw = c7
	goto aG
aH:
	ay = aw
	goto e
aI:
	m.StepsLeft = b - 1
	db = Fn4372(m, e)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		L = t
		N = e
		O = I
		P = H
		Q = 2
		goto b
	}
	J = db
	goto aJ
aK:
	bj = base.B2i32(J&1 == 0)
	if J&1 == 0 {
		l = t
		e = J
		bc = bj
		goto ay
	}
	bk = bj
	goto aL
ar:
	ax = 31
	bm = K >> (uint(ax) % 32)
	bn = K>>1 ^ bm - bm
	ac = bn & ax
	ad = int32(uint32(K) >> (uint(ax) % 32))
	ae = int32(uint32(bn) >> 5)
	goto as
at:
	m.StepsLeft = b - 1
	dg = Fn1603(m, ab, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 3
		goto b
	}
	af = dg
	goto au
av:
	m.StepsLeft = b - 1
	dj = Fn1544(m, af)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		L = af
		N = ac
		O = ad
		P = ae
		Q = 4
		goto b
	}
	bo = dj
	goto aw
ax:
	ay = bo
	goto e
D:
	m.StepsLeft = b - 1
	eu = Fn4391(m, f)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		v = u
		w = f
		x = n
		D = h
		E = o
		F = A
		y = 3
		goto a
	}
	d = eu
	goto E
F:
	ah = u
	goto G
H:
	if ah != 0 {
		bD = ah
		bM = o
		goto M
	}
	bq = base.F64_eq(d, float64(0))
	if bq != 0 {
		goto aM
	}
	p = base.I64_reinterpret_f64(d)
	if p <= 4503599627370495 {
		goto aN
	}
	if 9218868437227405311 < uint64(p) {
		bK = d
		goto j
	}
	br = -1023
	bN = int64(uint64(p) >> 32)
	if bN != 1072693248 {
		goto aO
	}
	if base.I32_wrap_i64(p) != 0 {
		aP = p
		az = br
		aA = 1072693248
		goto g
	}
	ao = float64(0)
h:
	bL = base.F64_add(base.F64_mul(h, float64(0.3010299956639812)), ao)
aP:
	aB = bq
	ap = bL
	goto I
aM:
	bL = math.Float64frombits(uint64(0xfff0000000000000))
	goto aP
j:
	ao = bK
	goto h
g:
	bs = aA + 614242
	bE = base.F64_convert_i32_s(int32(uint32(bs)>>20) + az)
	bF = base.F64_mul(bE, float64(0.30102999566361177))
	B = base.F64_add(base.F64_reinterpret_i64(aP&4294967295|base.I64_extend_i32_u(bs&1048575+1072079006)<<32), float64(-1))
	aK = base.F64_mul(B, base.F64_mul(B, float64(0.5)))
	aL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(B, aK)) & -4294967296)
	bG = float64(0.4342944818781689)
	bH = base.F64_mul(aL, bG)
	bI = base.F64_add(bF, bH)
	aM = base.F64_div(B, base.F64_add(B, float64(2)))
	aN = base.F64_mul(aM, aM)
	C = base.F64_mul(aN, aN)
	bJ = base.F64_add(base.F64_mul(aM, base.F64_add(aK, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(aN, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(B, aL), aK))
	bK = base.F64_add(bI, base.F64_add(base.F64_add(bH, base.F64_sub(bF, bI)), base.F64_add(base.F64_mul(bJ, bG), base.F64_add(base.F64_mul(bE, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(bJ, aL), float64(2.5082946711645275e-11))))))
	goto j
aQ:
	bO = base.I64_reinterpret_f64(base.F64_mul(d, float64(1.8014398509481984e+16)))
	aP = bO
	az = -1077
	aA = base.I32_wrap_i64(int64(uint64(bO) >> 32))
	goto g
aN:
	if base.F64_eq(d, float64(0)) != 0 {
		goto aR
	}
	if 0 <= p {
		goto aQ
	}
	ao = base.F64_div(base.F64_sub(d, d), float64(0))
	goto h
aR:
	ao = base.F64_div(float64(-1), base.F64_mul(d, d))
	goto h
aO:
	aP = p
	az = br
	aA = base.I32_wrap_i64(bN)
	goto g
J:
	ai = 0
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	aO = ap
	bt = ai
	bu = ai
	bv = ai
aT:
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	aC = ai
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	ak = bt
	al = bu
	aE = bv
aX:
	dT = m.G1
	bx = 0
	if base.B2i32(dT == bx)|base.B2i32(aC == bx) != 0 {
		goto aY
	}
	g = ak
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	aF = al
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aC == 1) != 0 {
		goto a4
	}
d:
	d1 = m.G1
	if d1 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		v = aB
		w = f
		x = n
		D = h
		E = ap
		F = d
		y = 4
		goto a
	}
	aG = bC
	goto K
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dF)))
	ev = *(*float64)(unsafe.Add(a, uint32(aj)))
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aO = ev
	bt = dI
	bu = dG
	bv = dH
	goto aT
l:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bB
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*float64)(unsafe.Add(a, uint32(am))) = aO
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bC = 0
	goto k
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aC = dP
	goto aV
aW:
	dR = m.G0
	aD = dR - 16
	m.G0 = aD
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	dS = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = bw
	al = dS
	aE = aD
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn2738(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bz = ak
		bA = al
		bB = 0
		goto l
	}
	g = dU
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aO
	aF = base.B2i32(g == 0)
	goto a1
a2:
	if aF != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dY&8 != 0 {
		goto d
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn6705(m, g)
	a = m.M
	b = m.StepsLeft
	by = 1
	d0 = m.G1
	if d0 == by {
		bz = g
		bA = aF
		bB = by
		goto l
	}
	goto d
a5:
	m.G0 = aE + 16
	bC = g
	goto k
L:
	m.StepsLeft = b
	return aG
N:
	ee = *(*int32)(unsafe.Add(a, _consts[59]))
	aH = ee
	goto O
P:
	m.StepsLeft = b - 1
	Fn2269(m, aH, 16920146, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		v = aH
		w = f
		x = n
		D = h
		E = bM
		F = d
		y = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak int32
	var e, al, y, am, z, g, A, an, B, d, q, C, D, E, F, r int32
	var G, H, s, I, J, ao, h, ap, K, L, aq, ar, N, as, at, i int32
	var au, O, av, aw, t, ax, ay, j, az, aA, aB, k, aC, aD, u, aE int32
	var aF, aG, l, n, aH, aI, aJ, aK, aL, P, aM, aN, aO, aP, aQ int32
	var f, Q, R, S, T, v, U, w, V, aR, W, o, p int64
	x = 0
	f = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	c = l0
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = x
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	y = base.B2i32(l1&1 == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	h = c
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(e == K) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	N = h
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	i = N
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	t = i
d:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	j = t
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	k = j
b:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	u = k
B:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto f
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + P
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + P
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto h
i:
	y = x
	goto j
k:
	if y == 0 {
		goto F
	}
	if l1 == 0 {
		k = c
		goto b
	}
	if l1&2 != 0 {
		k = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g&31 != 10 {
		k = c
		goto b
	}
	if g&8192 == 0 {
		N = c
		goto p
	}
	if g&16384 == 0 {
		goto G
	}
	B = int32(uint32(g)>>15) & 511
	if 5 <= uint32(B) {
		t = c
		goto d
	}
	d = B
	q = l1 + 12
H:
	if d == 0 {
		goto I
	}
	C = d & 3
	if uint32(d) < 4 {
		goto J
	}
	D = d
	E = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = D - 4
	r = E - 16
	if d<<2&16+r != 0 {
		D = F
		E = r
		goto K
	}
	G = r + (q + d<<2)
	Q = *(*int64)(unsafe.Add(a, uint32(G)))
	R = *(*int64)(unsafe.Add(a, uint32(G+8)))
	if C == 0 {
		o = Q
		p = R
		goto c
	}
	H = F
	S = Q
	T = R
L:
	s = q + H<<2 - 4
	I = C
	v = S
	U = T
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 32
	V = U<<(uint(w)%64) | int64(uint64(v)>>(uint(w)%64))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	W = aR | v<<(uint(w)%64)
	J = I - 1
	if J != 0 {
		s = s - 4
		I = J
		v = W
		U = V
		goto M
	}
	o = W
	p = V
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b
	return
N:
	ao = *(*int32)(unsafe.Add(a, _consts[27]))
	h = ao
	goto l
F:
	z = l1 >> 1
	if z < 0 {
		goto N
	}
	o = base.I64_extend_i32_u(z)
	p = f
	goto c
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if 4 < uint32(A) {
		t = c
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = A
	q = an
	goto H
I:
	o = f
	p = f
	goto c
J:
	H = d
	S = f
	T = f
	goto L
m:
	L = 0
	m.StepsLeft = b - 1
	Fn2269(m, h, 16818648, L)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		l = h
		n = L
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	i = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn2269(m, i, 16818648, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	av = m.G1
	if av == O {
		l = i
		n = O
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	j = ay
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, j, 16942358, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = j
		n = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	u = aD
	goto B
C:
	m.StepsLeft = b - 1
	Fn2269(m, u, 16818785, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		l = u
		n = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dn, do, dp, dq, dr, al, ds, dt, du, dv, E, c, bR, v, dw int32
	var dx, dy, dz, dA, dB, dC, h, dD, F, dE, G, dF, bS, dG, bT, dH int32
	var dI, bU, dJ, H, dK, bV, dL, I, bW, dM, bd, dN, dO, dP, dQ, dR int32
	var be, dS, dT, dU, J, bX, bY, dV, dW, dX, dY, dZ, d0, d1, bZ, d2 int32
	var b0, d3, am, an, d4, b1, bf, d5, d6, j, d7, bg, b2, d8, b3, b4 int32
	var d9, ea, eb, ec, ed, ee, bh, ef, eg, eh, b5, b6, ei, ao, ej, bi int32
	var ek, el, em, en, eo, ap, ep, eq, er, es, bj, aq, b7, K, et, eu int32
	var ev, ew, ex, ey, ez, w, eA, b8, eB, ar, b9, k, d, ca, eC, as int32
	var eD, cb, cc, cd, at, eE, ce, cf, eF, eG, au, eH, eI, cg, eJ, bk int32
	var eK, x, L, eL, eM, eN, N, eO, ch, ci, av, aw, cj, eP, ck, bl int32
	var cl, cm, ax, ay, az, eQ, eR, eS, aA, eT, eU, eV, cn, eW, O, P int32
	var Q, R, S, eX, eY, eZ, e0, e1, e2, aB, e3, e4, e5, bm, e6, bn int32
	var e7, g, e8, aC, co, cp, i, bo, e9, cq, aD, fa, bp, fb, fc, fd int32
	var fe, ff, bq, fg, fh, fi, T, cr, cs, fj, fk, fl, fm, fn, fo, fp int32
	var ct, fq, cu, fr, aE, aF, fs, cv, br, ft, fu, l, fv, bs, cw, fw int32
	var cx, cy, fx, fy, fz, fA, fB, fC, bt, fD, fE, fF, cz, fG, aG, fH int32
	var bu, fI, fJ, fK, fL, fM, aH, fN, fO, fP, fQ, bv, aI, cA, U, fR int32
	var fS, fT, fU, fV, fW, fX, y, fY, cB, fZ, aJ, cC, n, e, cD, f0 int32
	var aK, f1, cE, cF, cG, aL, f2, cH, cI, f3, f4, aM, f5, f6, cJ, f7 int32
	var bw, f8, z, V, f9, ga, gb, W, gc, cK, cL, aN, aO, cM, gd, cN int32
	var bx, cO, cP, aP, aQ, aR, ge, gf, gg, aS, gh, gi, gj, cQ, gk, X int32
	var Y, Z, aa, ab, gl, gm, gn, gp, gq, gr, aT, gs, gt, gu, by, gv int32
	var bz, gw, bA, bB, gx, bC, cR, cS, cT, aU, bD, gy, bE, gz, gA, gB int32
	var gC, gD, bF, gE, gF, gG, ac, cU, cV, gH, gI, gJ, gK, gL, gM, gN int32
	var cW, gO, cX, gP, aV, aW, gQ, cY, bG, gR, gS, o, gT, bH, cZ, gU int32
	var c0, c1, gV, gW, gX, gY, gZ, g0, bI, g1, g2, g3, c2, g4, bJ, g5 int32
	var A, bK, c3, c4, g6, B, bL, g7, g8, g9, bM, ha, hb, hc, hd, he int32
	var aX, hf, hg, hh, hi, bN, aY, c5, ad, hj, hk, hl, hm, hn, ho, hp int32
	var C, hq, c6, hr, aZ, c7, p, f, c8, hs, a0, ht, c9, da, db, a1 int32
	var hu, dc, dd, hv, hw, a2, hx, hy, de, hz, bO, hA, D, ae, hB, hC int32
	var hD, af, hE, df, dg, a3, a4, dh, hF, di, bP, dj, dk, a5, a6, a7 int32
	var hG, hH, hI, a8, hJ, hK, hL, dl, hM, ag, ah, ai, aj, ak, hN, hO int32
	var hP, hQ, hR, hS, a9, hT, hU, hV, bQ, hW, dm, ba, hX, q, r, s int32
	var t, u, hY, hZ, h0, h1, h2, h3, bb, h4, h5, h6 int32
	bc = 0
	dn = m.G1
	if dn == 2 {
		goto o
	}
	E = l0
	c = l1
	bR = bc
	v = bc
p:
	dw = m.G1
	if dw == 2 {
		goto q
	}
	h = bc
r:
	dD = m.G1
	if dD != 0 {
		goto s
	}
	F = base.B2i32(E&1 == 0)
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	G = E
v:
	dF = m.G1
	if G != 0 {
		goto w
	}
	bS = 1
x:
	if bS != 0 {
		goto y
	}
	H = G
z:
	dK = m.G1
	bV = 1
	dL = m.G1
	if dL != 0 {
		goto A
	}
	I = c & bV
B:
	if I != 0 {
		goto C
	}
	bW = bV
D:
	if bW != 0 {
		goto E
	}
	g = H
F:
	e8 = m.G1
	if e8 == 0 {
		goto G
	}
	i = I
	bo = v
H:
	e9 = m.G1
	if e9|bo == 0 {
		goto I
	}
	aD = bo
J:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aG = g
L:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	bz = aG
N:
	gw = m.G1
	if gw == 0 {
		goto O
	}
	bA = bz
	bB = aD
P:
	gx = m.G1
	if gx == 0 {
		goto Q
	}
	aU = bA
	bD = c
R:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bJ = aU
T:
	g5 = m.G1
	if g5 == 0 {
		goto U
	}
	A = bJ
	bK = bD
	c3 = i
	c4 = bB
V:
	g6 = m.G1
	if g6 == 0 {
		goto W
	}
	B = c3
	bL = c4
X:
	g7 = m.G1
	if g7 == 0 {
		goto Y
	}
Z:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	dm = B
ab:
	ba = dm
e:
	hX = m.G1
	if hX == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+8))
	du = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	E = ds
	c = dv
	bR = dt
	v = du
	goto p
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = u
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = t
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	m.StepsLeft = b
	return 0
q:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	h = dC
	goto r
s:
	F = bR
	goto t
u:
	if F != 0 {
		A = E
		bK = c
		c3 = F
		c4 = v
		goto V
	}
	G = E >> 1
	goto v
w:
	bS = dF
	goto x
y:
	dG = m.G1
	bT = 0
	if base.B2i32(dG == bT)|base.B2i32(h == bT) != 0 {
		goto ad
	}
	bU = G
ae:
	dJ = m.G1
	if dJ == 0 {
		goto af
	}
	H = bU
	goto z
ad:
	m.StepsLeft = b - 1
	dH = Fn4372(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		q = G
		r = c
		s = F
		t = v
		u = 0
		goto a
	}
	bU = dH
	goto ae
af:
	m.StepsLeft = b
	return 1
A:
	I = F
	goto B
C:
	bW = dK
	goto D
E:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 1) != 0 {
		goto ag
	}
	ao = H
ah:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 2) != 0 {
		goto ai
	}
	bn = ao
aj:
	e7 = m.G1
	if e7 == 0 {
		goto ak
	}
	g = bn
	goto F
ag:
	bd = 0
	dN = m.G1
	if dN == 2 {
		goto al
	}
	J = H
	bX = bd
	bY = bd
am:
	dV = m.G1
	if dV == 2 {
		goto an
	}
	bZ = bd
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	am = bX
	an = bY
aq:
	d4 = m.G1
	b1 = 0
	if base.B2i32(d4 == b1)|base.B2i32(bZ == b1) != 0 {
		goto ar
	}
	j = am
as:
	d7 = m.G1
	if d7 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b6 = 1
	ei = m.G1
	if ei == b6 {
		q = H
		r = c
		s = I
		t = v
		u = b6
		goto a
	}
	ao = b5
	goto ah
al:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	dT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(be)+8))
	J = dS
	bX = dT
	bY = dU
	goto am
au:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = an
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	b5 = 0
	goto l
an:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bZ = d1
	goto ao
ap:
	b0 = J >> 31
	d3 = *(*int32)(unsafe.Add(a, _consts[23]))
	am = d3
	an = b0 ^ J - b0
	goto aq
ar:
	bf = 1
	m.StepsLeft = b - 1
	d5 = Fn1529(m, am, bf, bf)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bf {
		goto au
	}
	j = d5
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg&16384 != 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = an
	b3 = bg
	b4 = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b4
	if J < 0 {
		goto ax
	}
ay:
	b5 = j
	goto l
av:
	b2 = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	b3 = b2
	b4 = an
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 & -8193
	goto ay
ai:
	bi = 0
	ek = m.G1
	if ek == 2 {
		goto az
	}
	bj = ao
	aq = c
	b7 = bi
	K = bi
aA:
	et = m.G1
	if et == 2 {
		goto aB
	}
	w = bi
aC:
	eA = m.G1
	b8 = 1
	eB = m.G1
	if eB != 0 {
		goto aD
	}
	ar = aq & b8
aE:
	if ar != 0 {
		goto aF
	}
	b9 = b8
aG:
	if b9 != 0 {
		goto aH
	}
	av = bj
	aw = aq
	cj = ar
aI:
	eP = m.G1
	if eP == 0 {
		goto aJ
	}
	ax = aw
	ay = cj
	az = K
aK:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(w == 3) != 0 {
		goto aL
	}
	aA = av
aM:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(w == 4) != 0 {
		goto aN
	}
	cn = aA
aO:
	eW = m.G1
	if eW == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e6 = m.G1
	if e6 == 1 {
		q = ao
		r = c
		s = I
		t = v
		u = 2
		goto a
	}
	bn = bm
	goto aj
az:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	es = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = ep
	aq = es
	b7 = eq
	K = er
	goto aA
b:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = S
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = R
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	bm = 0
	goto f
aB:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	w = ez
	goto aC
aD:
	ar = b7
	goto aE
aF:
	b9 = eA
	goto aG
aH:
	k = bj
	d = aq
	ca = ar
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC != 0 {
		goto aR
	}
	as = base.B2i32(d == 0)
aS:
	eD = m.G1
	if eD == 0 {
		goto aT
	}
	at = as
aU:
	eE = m.G1
	ce = 0
	if base.B2i32(eE == ce)|base.B2i32(w == ce) != 0 {
		goto aV
	}
	au = k
aW:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(w == 1) != 0 {
		goto aX
	}
	bk = au
aY:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
	x = bk
	L = at
g:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(w == 2) != 0 {
		goto a0
	}
	N = d
a1:
	eO = m.G1
	if eO == 0 {
		goto a2
	}
	ci = L
a3:
	av = x
	aw = N
	cj = ci
	goto aI
aR:
	as = ca
	goto aS
aT:
	if as != 0 {
		x = k
		L = as
		goto g
	}
	cb = d & 2
	if cb != 0 {
		x = k
		L = cb
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(cc&31 != 10)
	if cc&31 != 10 {
		x = k
		L = cd
		goto g
	}
	at = cd
	goto aU
aV:
	cf = 1
	m.StepsLeft = b - 1
	eF = Fn1610(m, k, cf, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == cf {
		O = k
		P = d
		Q = at
		R = K
		S = 0
		goto b
	}
	au = eF
	goto aW
aX:
	m.StepsLeft = b - 1
	eI = Fn1544(m, au)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eJ = m.G1
	if eJ == cg {
		O = au
		P = d
		Q = at
		R = K
		S = cg
		goto b
	}
	bk = eI
	goto aY
aZ:
	bm = bk
	goto f
a0:
	m.StepsLeft = b - 1
	eM = Fn4372(m, d)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		O = x
		P = d
		Q = L
		R = K
		S = 2
		goto b
	}
	N = eM
	goto a1
a2:
	ch = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		k = x
		d = N
		ca = ch
		goto aQ
	}
	ci = ch
	goto a3
aJ:
	ck = aw >> 1
	bl = 31
	cl = aw >> (uint(bl) % 32)
	cm = ck ^ cl - cl
	ax = cm & bl
	ay = int32(uint32(cm) >> 5)
	az = int32(uint32(ck^-1) >> (uint(bl) % 32))
	goto aK
aL:
	m.StepsLeft = b - 1
	eR = Fn1603(m, av, az, ay, ax)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		O = av
		P = ax
		Q = ay
		R = az
		S = 3
		goto b
	}
	aA = eR
	goto aM
aN:
	m.StepsLeft = b - 1
	eU = Fn1544(m, aA)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		O = aA
		P = ax
		Q = ay
		R = az
		S = 4
		goto b
	}
	cn = eU
	goto aO
aP:
	bm = cn
	goto f
ak:
	m.StepsLeft = b
	return bn
G:
	aC = c >> 1
	if !(aC < 0) {
		i = aC
		bo = base.B2i32(31 < uint32(aC))
		goto H
	}
	co = 0 - aC
	if !(31 <= uint32(co)) {
		cp = 1
		m.StepsLeft = b
		return g>>(uint(co)%32)<<(uint(cp)%32) | cp
	}
	m.StepsLeft = b
	return g>>31 | 1
I:
	cq = base.B2i32(int32(uint32(g)>>(uint(31-i)%32)) == 0)
	if int32(uint32(g)>>(uint(31-i)%32)) == 0 {
		bA = g
		bB = cq
		goto P
	}
	aD = cq
	goto J
K:
	bp = 0
	fb = m.G1
	if fb == 2 {
		goto a4
	}
	T = g
	cr = bp
	cs = bp
a5:
	fj = m.G1
	if fj == 2 {
		goto a6
	}
	ct = bp
a7:
	fq = m.G1
	if fq == 0 {
		goto a8
	}
	aE = cr
	aF = cs
a9:
	fs = m.G1
	cv = 0
	if base.B2i32(fs == cv)|base.B2i32(ct == cv) != 0 {
		goto ba
	}
	l = aE
bb:
	fv = m.G1
	if fv == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fG = m.G1
	if fG == 1 {
		q = g
		r = c
		s = i
		t = aD
		u = 3
		goto a
	}
	aG = cz
	goto L
a4:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	fh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	T = fg
	cr = fh
	cs = fi
	goto a5
bd:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = T
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aF
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	cz = 0
	goto m
a6:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ct = fp
	goto a7
a8:
	cu = T >> 31
	fr = *(*int32)(unsafe.Add(a, _consts[23]))
	aE = fr
	aF = cu ^ T - cu
	goto a9
ba:
	br = 1
	m.StepsLeft = b - 1
	ft = Fn1529(m, aE, br, br)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == br {
		goto bd
	}
	l = ft
	goto bb
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs&16384 != 0 {
		goto be
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = aF
	cx = bs
	cy = 1
bf:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cy
	if T < 0 {
		goto bg
	}
bh:
	cz = l
	goto m
be:
	cw = bs&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	cx = cw
	cy = aF
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l))) = cx & -8193
	goto bh
M:
	bu = 0
	fI = m.G1
	if fI == 2 {
		goto bi
	}
	bv = aG
	aI = c
	cA = bu
	U = bu
bj:
	fR = m.G1
	if fR == 2 {
		goto bk
	}
	y = bu
bl:
	fY = m.G1
	cB = 1
	fZ = m.G1
	if fZ != 0 {
		goto bm
	}
	aJ = aI & cB
bn:
	if aJ != 0 {
		goto bo
	}
	cC = cB
bp:
	if cC != 0 {
		goto bq
	}
	aN = bv
	aO = aI
	cM = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	aP = aO
	aQ = cM
	aR = U
bt:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(y == 3) != 0 {
		goto bu
	}
	aS = aN
bv:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(y == 4) != 0 {
		goto bw
	}
	cQ = aS
bx:
	gk = m.G1
	if gk == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		q = aG
		r = c
		s = i
		t = aD
		u = 4
		goto a
	}
	bz = by
	goto N
bi:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aH)))
	fO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bv = fN
	aI = fQ
	cA = fO
	U = fP
	goto bj
c:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = ab
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aa
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	by = 0
	goto h
bk:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	y = fX
	goto bl
bm:
	aJ = cA
	goto bn
bo:
	cC = fY
	goto bp
bq:
	n = bv
	e = aI
	cD = aJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 != 0 {
		goto bA
	}
	aK = base.B2i32(e == 0)
bB:
	f1 = m.G1
	if f1 == 0 {
		goto bC
	}
	aL = aK
bD:
	f2 = m.G1
	cH = 0
	if base.B2i32(f2 == cH)|base.B2i32(y == cH) != 0 {
		goto bE
	}
	aM = n
bF:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(y == 1) != 0 {
		goto bG
	}
	bw = aM
bH:
	f8 = m.G1
	if f8 == 0 {
		goto bI
	}
	z = bw
	V = aL
i:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(y == 2) != 0 {
		goto bJ
	}
	W = e
bK:
	gc = m.G1
	if gc == 0 {
		goto bL
	}
	cL = V
bM:
	aN = z
	aO = W
	cM = cL
	goto br
bA:
	aK = cD
	goto bB
bC:
	if aK != 0 {
		z = n
		V = aK
		goto i
	}
	cE = e & 2
	if cE != 0 {
		z = n
		V = cE
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = base.B2i32(cF&31 != 10)
	if cF&31 != 10 {
		z = n
		V = cG
		goto i
	}
	aL = cG
	goto bD
bE:
	cI = 1
	m.StepsLeft = b - 1
	f3 = Fn1610(m, n, cI, e)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cI {
		X = n
		Y = e
		Z = aL
		aa = U
		ab = 0
		goto c
	}
	aM = f3
	goto bF
bG:
	m.StepsLeft = b - 1
	f6 = Fn1544(m, aM)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f7 = m.G1
	if f7 == cJ {
		X = aM
		Y = e
		Z = aL
		aa = U
		ab = cJ
		goto c
	}
	bw = f6
	goto bH
bI:
	by = bw
	goto h
bJ:
	m.StepsLeft = b - 1
	ga = Fn4372(m, e)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		X = z
		Y = e
		Z = V
		aa = U
		ab = 2
		goto c
	}
	W = ga
	goto bK
bL:
	cK = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		n = z
		e = W
		cD = cK
		goto bz
	}
	cL = cK
	goto bM
bs:
	cN = aO >> 1
	bx = 31
	cO = aO >> (uint(bx) % 32)
	cP = cN ^ cO - cO
	aP = cP & bx
	aQ = int32(uint32(cP) >> 5)
	aR = int32(uint32(cN^-1) >> (uint(bx) % 32))
	goto bt
bu:
	m.StepsLeft = b - 1
	gf = Fn1603(m, aN, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		X = aN
		Y = aP
		Z = aQ
		aa = aR
		ab = 3
		goto c
	}
	aS = gf
	goto bv
bw:
	m.StepsLeft = b - 1
	gi = Fn1544(m, aS)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		X = aS
		Y = aP
		Z = aQ
		aa = aR
		ab = 4
		goto c
	}
	cQ = gi
	goto bx
by:
	by = cQ
	goto h
O:
	m.StepsLeft = b
	return bz
Q:
	bC = bA << (uint(i) % 32)
	cR = 0
	cS = base.B2i32(int32(int64(bC)+int64(int32(1073741824))) < cR)
	if cS != cR {
		aU = bC
		bD = cS
		goto R
	}
	cT = 1
	m.StepsLeft = b
	return bC<<(uint(cT)%32) | cT
S:
	bE = 0
	gz = m.G1
	if gz == 2 {
		goto bN
	}
	ac = aU
	cU = bE
	cV = bE
bO:
	gH = m.G1
	if gH == 2 {
		goto bP
	}
	cW = bE
bQ:
	gO = m.G1
	if gO == 0 {
		goto bR
	}
	aV = cU
	aW = cV
bS:
	gQ = m.G1
	cY = 0
	if base.B2i32(gQ == cY)|base.B2i32(cW == cY) != 0 {
		goto bT
	}
	o = aV
bU:
	gT = m.G1
	if gT == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g4 = m.G1
	if g4 == 1 {
		q = aU
		r = bD
		s = i
		t = bB
		u = 5
		goto a
	}
	bJ = c2
	goto T
bN:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bF)))
	gF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ac = gE
	cU = gF
	cV = gG
	goto bO
bW:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aW
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	c2 = 0
	goto n
bP:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cW = gN
	goto bQ
bR:
	cX = ac >> 31
	gP = *(*int32)(unsafe.Add(a, _consts[23]))
	aV = gP
	aW = cX ^ ac - cX
	goto bS
bT:
	bG = 1
	m.StepsLeft = b - 1
	gR = Fn1529(m, aV, bG, bG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == bG {
		goto bW
	}
	o = gR
	goto bU
bV:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH&16384 != 0 {
		goto bX
	}
	gU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = aW
	c0 = bH
	c1 = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c1
	if ac < 0 {
		goto bZ
	}
b0:
	c2 = o
	goto n
bX:
	cZ = bH&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	c0 = cZ
	c1 = aW
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = c0 & -8193
	goto b0
U:
	m.StepsLeft = b
	return bJ
W:
	B = 2
	bL = base.B2i32(A == 0)
	goto X
Y:
	if bL != 0 {
		ba = B
		goto e
	}
	if A&2 != 0 {
		ba = B
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g8&31 != 10 {
		ba = B
		goto e
	}
	goto Z
aa:
	bM = 0
	ha = m.G1
	if ha == 2 {
		goto b1
	}
	bN = A
	aY = bK
	c5 = bM
	ad = bM
b2:
	hj = m.G1
	if hj == 2 {
		goto b3
	}
	C = bM
b4:
	hq = m.G1
	c6 = 1
	hr = m.G1
	if hr != 0 {
		goto b5
	}
	aZ = aY & c6
b6:
	if aZ != 0 {
		goto b7
	}
	c7 = c6
b8:
	if c7 != 0 {
		goto b9
	}
	a3 = bN
	a4 = aY
	dh = aZ
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	a5 = a4
	a6 = dh
	a7 = ad
cc:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(C == 3) != 0 {
		goto cd
	}
	a8 = a3
ce:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(C == 4) != 0 {
		goto cf
	}
	dl = a8
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		q = A
		r = bK
		s = B
		t = bL
		u = 6
		goto a
	}
	dm = bQ
	goto ab
b1:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aX)))
	hg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bN = hf
	aY = hi
	c5 = hg
	ad = hh
	goto b2
d:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ak
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ag
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = aj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	bQ = 0
	goto j
b3:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	C = hp
	goto b4
b5:
	aZ = c5
	goto b6
b7:
	c7 = hq
	goto b8
b9:
	p = bN
	f = aY
	c8 = aZ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs != 0 {
		goto cj
	}
	a0 = base.B2i32(f == 0)
ck:
	ht = m.G1
	if ht == 0 {
		goto cl
	}
	a1 = a0
cm:
	hu = m.G1
	dc = 0
	if base.B2i32(hu == dc)|base.B2i32(C == dc) != 0 {
		goto cn
	}
	a2 = p
co:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(C == 1) != 0 {
		goto cp
	}
	bO = a2
cq:
	hA = m.G1
	if hA == 0 {
		goto cr
	}
	D = bO
	ae = a1
k:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(C == 2) != 0 {
		goto cs
	}
	af = f
ct:
	hE = m.G1
	if hE == 0 {
		goto cu
	}
	dg = ae
cv:
	a3 = D
	a4 = af
	dh = dg
	goto ca
cj:
	a0 = c8
	goto ck
cl:
	if a0 != 0 {
		D = p
		ae = a0
		goto k
	}
	c9 = f & 2
	if c9 != 0 {
		D = p
		ae = c9
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	db = base.B2i32(da&31 != 10)
	if da&31 != 10 {
		D = p
		ae = db
		goto k
	}
	a1 = db
	goto cm
cn:
	dd = 1
	m.StepsLeft = b - 1
	hv = Fn1610(m, p, dd, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == dd {
		ag = p
		ah = f
		ai = a1
		aj = ad
		ak = 0
		goto d
	}
	a2 = hv
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn1544(m, a2)
	a = m.M
	b = m.StepsLeft
	de = 1
	hz = m.G1
	if hz == de {
		ag = a2
		ah = f
		ai = a1
		aj = ad
		ak = de
		goto d
	}
	bO = hy
	goto cq
cr:
	bQ = bO
	goto j
cs:
	m.StepsLeft = b - 1
	hC = Fn4372(m, f)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		ag = D
		ah = f
		ai = ae
		aj = ad
		ak = 2
		goto d
	}
	af = hC
	goto ct
cu:
	df = base.B2i32(af&1 == 0)
	if af&1 == 0 {
		p = D
		f = af
		c8 = df
		goto ci
	}
	dg = df
	goto cv
cb:
	di = a4 >> 1
	bP = 31
	dj = a4 >> (uint(bP) % 32)
	dk = di ^ dj - dj
	a5 = dk & bP
	a6 = int32(uint32(dk) >> 5)
	a7 = int32(uint32(di^-1) >> (uint(bP) % 32))
	goto cc
cd:
	m.StepsLeft = b - 1
	hH = Fn1603(m, a3, a7, a6, a5)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ag = a3
		ah = a5
		ai = a6
		aj = a7
		ak = 3
		goto d
	}
	a8 = hH
	goto ce
cf:
	m.StepsLeft = b - 1
	hK = Fn1544(m, a8)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		ag = a8
		ah = a5
		ai = a6
		aj = a7
		ak = 4
		goto d
	}
	dl = hK
	goto cg
ch:
	bQ = dl
	goto j
ac:
	m.StepsLeft = b
	return ba
}
func Fn4261(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, af, ag, ah, ai, aj, D, ak, al, s, t, am, an, ao, ap, aq int32
	var ar, as, at, E, au, av, aw, ax, ay, j, az, aA, aB, aC, F, b int32
	var G, k, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, H, v, e, aM int32
	var aN, aO, I, aP, J, w, f, aQ, K, x, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY, aZ, n, y, z, A, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var L, N, a8, a9, O, ba, bb, bc, bd, be, bf, bg, o, bh, bi, bj int32
	var P, bk, c, bl, Q, bm, R, S, T, U, V, W, p, B, C, bn int32
	var g, h, q, bo, X, bp, bq, Y, Z, aa, ab, br, bs, bt, bu, bv int32
	var bw, r, bx, by, bz, ac, bA, ad, bB, bC, bD, bE, bF, bG, bH, ae int32
	var bI, bJ, bK int32
	_ = aO
	i = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	s = l0
	t = l1
h:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto i
	}
	E = 0
j:
	if base.B2i32(am == 0)|base.B2i32(E == 0) != 0 {
		goto k
	}
	ad = s
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	s = ak
	t = al
	goto h
n:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	m.StepsLeft = d
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	E = at
	goto j
k:
	au = m.G1
	if au == 2 {
		goto o
	}
	F = i
	b = t
	G = i
	k = i
p:
	aD = m.G1
	if aD == 2 {
		goto q
	}
	u = i
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = F
	e = G
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	w = v
	f = k
v:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(u == K) != 0 {
		goto w
	}
	c = w
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	V = c
	W = b
z:
	p = V
	B = W
	C = f
c:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	g = p
	h = B
	q = C
a:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 1) != 0 {
		goto B
	}
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G1
	if bA == 1 {
		goto n
	}
	ad = ac
	goto l
o:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = aC
	b = az
	G = aA
	k = aB
	goto p
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ac = 0
	goto d
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto r
s:
	aL = m.G0
	H = aL - 16
	m.G0 = H
	v = base.B2i32(b&1 == 0)
	e = H
	goto t
u:
	if v == 0 {
		goto E
	}
	if b == 0 {
		goto b
	}
	if b&2 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN&31 != 10 {
		goto b
	}
	p = b
	B = b
	C = k
	goto c
E:
	p = b
	B = b
	C = k
	goto c
b:
	aO = 18653296
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	w = J
	f = aP
	goto v
w:
	x = 0
	aR = m.G1
	if aR == 2 {
		goto F
	}
	n = b
	y = 3345
	z = x
	A = x
G:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	L = x
I:
	if base.B2i32(a0 == 0)|base.B2i32(L == 0) != 0 {
		goto J
	}
	O = n
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G1
	if bk == 1 {
		Y = w
		Z = b
		aa = f
		ab = 0
		goto e
	}
	c = P
	goto x
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aW
	y = aX
	z = aY
	A = aZ
	goto G
M:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	P = 0
	goto f
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	L = a7
	goto I
J:
	N = 0
	m.StepsLeft = d - 1
	a8 = Fn6911(m, n, y, z, A, 10, N)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto M
	}
	O = a8
	goto K
L:
	P = O
	goto f
y:
	switch c - 2 {
	case 0, 8:
		goto N
	default:
	}
	if c&1 == 0 {
		goto O
	}
P:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	S = c
	T = R
Q:
	U = T + 8
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	V = S
	W = U
	goto z
N:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	S = 2
	T = Q
	goto Q
O:
	if c == 0 {
		g = c
		h = b
		q = f
		goto a
	}
	if c&2 != 0 {
		g = c
		h = b
		q = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 10 {
		g = c
		h = b
		q = f
		goto a
	}
	goto P
A:
	m.G0 = e + 16
	ac = p
	goto d
B:
	m.StepsLeft = d - 1
	Fn2316(m, h, 16818999, 16787141, g)
	a = m.M
	d = m.StepsLeft
	X = 1
	bp = m.G1
	if bp == X {
		Y = g
		Z = h
		aa = q
		ab = X
		goto e
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = d
	return ad
}
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, br, bs, bt, bu, bv, n, bw, bx, by, bz, bA, bB, bC, aP, c int32
	var h, t, o, i, j, bD, bE, bF, bG, bH, bI, bJ, u, bK, D, bL int32
	var aQ, aR, aA, bM, aS, ad, bN, bO, bP, bQ, bR, ae, bS, bT, bU, bV int32
	var e, aT, aU, af, bW, bX, bY, bZ, b0, b1, b2, v, b3, b4, aV, b5 int32
	var E, w, b6, aW, b7, aX, b8, b9, x, ca, aY, cb, aB, aZ, aC, ag int32
	var cc, cd, a0, ce, ah, cf, ai, aD, cg, ch, ci, F, G, cj, ck, cl int32
	var aj, cm, cn, co, cp, a1, a2, a3, cq, cr, aE, cs, ct, cu, H, I int32
	var J, K, cv, cw, cx, cy, cz, cA, ak, cB, cC, cD, a4, cE, a5, cF int32
	var a6, y, p, cG, L, cH, a7, cI, cJ, cK, cL, cM, a8, cN, cO, al int32
	var a9, cP, aF, cQ, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, aG, c0 int32
	var bb, c1, c2, aH, c3, c4, c5, c6, c7, c8, bc, c9, da, db, bd, be int32
	var dc, k, dd, de, df, f, z, bf, bg, bh, A, aI, q, l, dg, am int32
	var d, dh, di, dj, B, an, dk, dl, dm, aJ, bi, dn, bj, N, g, ao int32
	var do, ap, aq, aK, dp, bk, dq, dr, ds, dt, du, aL, dv, dw, dx, ar int32
	var aM, as, dy, dz, dA, dB, dC, dD, dE, aN, dF, bl, dG, dH, at, dI int32
	var bm, dJ, dK, bn, bo, dL, dM, dN, dO, dP, dQ, aO, dR, dS, dT, bp int32
	var dU, bq, O, C, P, Q, R, S, T, dV, au, U, av, aw, ax, ay int32
	var az, dW, dX, dY, V, W, X, Y, Z, aa, ab, ac, dZ, d0, d1, d2 int32
	var d3, d4, r, d5, d6, d7 int32
	s = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	aP = l0
	c = l1
	h = s
	t = s
	o = s
	i = s
	j = s
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	u = s
o:
	bK = m.G1
	if bK != 0 {
		goto p
	}
	D = base.B2i32(c == 0)
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aA = D
s:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(u == aS) != 0 {
		goto t
	}
	a5 = aA
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	y = a5
	p = t
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	L = o
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	k = j
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	bh = y
	A = h
	aI = p
	q = L
	l = i
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	B = bh
	an = aI
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	aJ = A
G:
	if B == aJ {
		goto H
	}
	bi = an
I:
	dn = m.G1
	if dn != 0 {
		goto J
	}
	bj = bi
K:
	N = B
	g = bj
	ao = an
d:
	do = m.G1
	if do == 0 {
		goto L
	}
	aq = N
	aK = ao
M:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
	bq = c
O:
	O = aq
	C = bq
	P = g
	Q = aK
	R = q
	S = l
	T = k
c:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	au = O
	U = C
	av = P
	aw = Q
	ax = R
	ay = S
	az = T
e:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(u == 4) != 0 {
		goto Q
	}
R:
	dY = m.G1
	if dY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aP = bw
	c = bC
	h = by
	t = bx
	o = bz
	i = bA
	j = bB
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ac
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ab
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 28
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	u = bJ
	goto o
p:
	D = aP
	goto q
r:
	if D != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	if c&3 != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&31 != 5)
	if aQ&31 != 5 {
		au = aR
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aA = aR
	goto s
t:
	ad = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	e = c
	aT = ad
	aU = ad
	af = ad
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	v = ad
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	E = aT
	w = aU
Y:
	b6 = m.G1
	if E != 0 {
		goto Z
	}
	aW = 1
aa:
	if aW != 0 {
		goto ab
	}
	aC = E
	ag = af
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(v == 1) != 0 {
		goto ad
	}
	ah = aC
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	ai = ah
	aD = ag
f:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	F = ai
	G = aD
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto ai
	}
	aj = e
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(v == 3) != 0 {
		goto am
	}
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	a1 = aj
	a2 = F
	a3 = G
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aE = a1
ar:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(v == 4) != 0 {
		goto as
	}
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		V = aA
		W = c
		X = h
		Y = t
		Z = o
		aa = i
		ab = j
		ac = 0
		goto a
	}
	a5 = a4
	goto u
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	bT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e = bS
	aT = bV
	aU = bT
	af = bU
	goto U
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = K
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = J
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	a4 = 0
	goto g
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	v = b2
	goto W
X:
	b4 = m.G0
	aV = b4 - 16
	m.G0 = aV
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	E = base.B2i32(uint32(b5&532676608) < 12582912)
	w = aV
	goto Y
Z:
	aW = b6
	goto aa
ab:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(v == aX) != 0 {
		goto av
	}
	x = E
aw:
	ca = m.G1
	if ca == 0 {
		goto ax
	}
	aZ = af
ay:
	aC = x
	ag = aZ
	goto ac
av:
	m.StepsLeft = b - 1
	b8 = Fn2561(m, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		H = e
		I = E
		J = af
		K = 0
		goto b
	}
	x = b8
	goto aw
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = base.B2i32(aY != 1)
	if aY != 1 {
		ai = x
		aD = cb
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn1840(m, x)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		ai = x
		aD = aB
		goto f
	}
	aZ = aB
	goto ay
ad:
	m.StepsLeft = b - 1
	cd = Fn5889(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		H = e
		I = aC
		J = ag
		K = a0
		goto b
	}
	ah = cd
	goto ae
af:
	if ah == 0 {
		a1 = e
		a2 = ah
		a3 = ag
		goto ap
	}
	m.G0 = w + 16
	a4 = e
	goto g
ag:
	ch = *(*int32)(unsafe.Add(a, _consts[60]))
	ci = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	F = ci
	G = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	ck = Fn5934(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		H = e
		I = F
		J = G
		K = 2
		goto b
	}
	aj = ck
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, G, 16958260, w)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		H = aj
		I = F
		J = G
		K = 3
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = cr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, aE, 16851192, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		H = aE
		I = a2
		J = a3
		K = 4
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(a6 <= 0)
	p = a6
	goto w
x:
	if y != 0 {
		O = y
		C = c
		P = h
		Q = p
		R = o
		S = i
		T = j
		goto c
	}
	L = c + 16
	goto y
z:
	a7 = 0
	cI = m.G1
	if cI == 2 {
		goto az
	}
	al = c
	a9 = a7
aA:
	cP = m.G1
	if cP != 0 {
		goto aB
	}
	aF = 0
aC:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aD
	}
	ba = a7
aE:
	if base.B2i32(cQ == 0)|base.B2i32(ba == 0) != 0 {
		goto aF
	}
	aG = al
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = 1
	dc = m.G1
	if dc == be {
		V = y
		W = c
		X = h
		Y = p
		Z = L
		aa = i
		ab = j
		ac = be
		goto a
	}
	k = bd
	goto A
aI:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aF
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	bd = 0
	goto h
az:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	al = cN
	a9 = cO
	goto aA
aB:
	aF = a9
	goto aC
aD:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto aE
aF:
	m.StepsLeft = b - 1
	cY = Fn1843(m, al)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aI
	}
	aG = cY
	goto aG
aH:
	if aG < 0 {
		aH = aF
		goto i
	}
	bb = aG & 16777215
	c1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c1 <= bb {
		aH = 0
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[21])))
	aH = c2
i:
	bd = aH
	goto h
B:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if de&32 != 0 {
		goto aJ
	}
	f = L
aK:
	z = f + p
	if uint32(z) <= uint32(f) {
		O = y
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	bg = base.B2i32(bf != 47)
	if bf != 47 {
		O = bg
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bh = bg
	A = f
	aI = z
	q = f
	l = z
	goto C
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	f = df
	goto aK
D:
	am = aI
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = am - 1
	if uint32(d) <= uint32(A) {
		N = d
		g = A
		ao = am
		goto d
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(am-2))))
	if dh == 47 {
		am = d
		goto aL
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if di == 47 {
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dj&532676608) < 12582912 {
		goto aN
	}
	B = d
	an = d + 1
	goto E
aM:
	N = d
	g = d
	ao = d
	goto d
aN:
	N = d
	g = d
	ao = d
	goto d
F:
	m.StepsLeft = b - 1
	dl = Fn5384(m, k, A, B, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		V = B
		W = c
		X = A
		Y = an
		Z = q
		aa = l
		ab = k
		ac = 2
		goto a
	}
	aJ = dl
	goto G
H:
	bi = B
	goto I
J:
	bj = aJ
	goto K
L:
	ap = g + base.B2i32(g == q)&base.B2i32(uint32(g) < uint32(l))
	if l == ap {
		O = N
		C = c
		P = g
		Q = ap
		R = q
		S = l
		T = k
		goto c
	}
	aq = ap - q
	aK = ap
	goto M
N:
	bk = 0
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	ar = c
	aM = bk
	as = aq
aP:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	aN = bk
aR:
	dF = m.G1
	bl = 0
	if base.B2i32(dF == bl)|base.B2i32(aN == bl) != 0 {
		goto aS
	}
	at = as
aT:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aN == 1) != 0 {
		goto aU
	}
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = m.G1
	if dU == 1 {
		V = aq
		W = c
		X = g
		Y = aK
		Z = q
		aa = l
		ab = k
		ac = 3
		goto a
	}
	bq = bp
	goto O
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	dw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ar = dv
	aM = dw
	as = dx
	goto aP
k:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bo
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ar
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bn
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bp = 0
	goto j
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aN = dE
	goto aR
aS:
	m.StepsLeft = b - 1
	dG = Fn5896(m, ar, aM, as)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bn = as
		bo = 0
		goto k
	}
	at = dG
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5882(m, at, ar)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dJ = m.G1
	if dJ == bm {
		bn = at
		bo = bm
		goto k
	}
	goto aV
aW:
	bp = at
	goto j
P:
	m.StepsLeft = b
	return C
Q:
	m.StepsLeft = b - 1
	Fn2272(m, U, 5)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		V = au
		W = U
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4487(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, as, at, au, av, aw, v, ax, ay, az, w, g, R, aA, aB, aC int32
	var aD, aE, aF, aG, S, aH, aI, T, U, aJ, V, W, X, Y, aK, x int32
	var Z, i, aa, aL, aM, ab, y, aN, z, b, p, q, aO, A, j, aP int32
	var B, ac, aQ, aR, C, ad, aS, aT, D, ae, aU, aV, af, r, E, F int32
	var ag, aW, aX, f, aY, c, d, aZ, G, H, a0, ah, I, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, a9, ba, s, t, u, l, ai, bb, bc, bd int32
	var be, bf, bg, bh, J, bi, bj, aj, bk, bl, h, ak, bm, bn, al, am int32
	var bo, bp, K, bq, br, bs, L, N, O, bt, P, bu, bv, bw, an, ao int32
	var ap, aq, ar, bx, by, bz, bA, bB, bC, n, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, Q, bO, bP, bQ int32
	_ = bu
	o = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	w = l0
	g = l1
	R = o
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	S = o
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	Z = o
	i = R
	aa = o
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	G = w
	H = g
p:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(S == ah) != 0 {
		goto q
	}
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
s:
	m.StepsLeft = e
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = ax
	g = ay
	R = az
	goto j
t:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = G
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	m.StepsLeft = e
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	S = aG
	goto l
m:
	aI = m.G0
	T = 16
	U = aI - T
	m.G0 = U
	aJ = m.G0
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	if V != 0 {
		x = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aJ-T)+12)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		x = X
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	x = aK
d:
	Z = base.B2i32(g == 0)
	i = U
	aa = x + 312
	goto n
o:
	if Z != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aM&-3 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&32512 == 17920 {
		goto u
	}
	z = g
	b = ab
v:
	switch int32(uint32(b)>>8)&127 - 37 {
	case 0:
		goto w
	default:
		goto b
	case 11, 12, 13, 14, 16, 17, 18:
		c = 16862844
		d = b
		goto a
	case 15:
		goto x
	case 22, 23, 24, 25, 26, 27, 31, 32, 64, 72, 73, 74:
		goto y
	case 51, 52:
		goto z
	case 53:
		goto A
	case 54:
		goto B
	case 57:
		goto C
	case 58:
		goto D
	case 59:
		goto E
	case 60:
		goto F
	case 62:
		goto G
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if y == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	b = aN
	goto v
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(w+148)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	G = d >> 15
	H = aZ
	goto p
H:
	q = 0
	aO = m.G0
	A = aO - 16
	if 174 < uint32(p) {
		goto I
	}
	j = p
J:
	if j == 0 {
		f = q
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(aP) <= uint32(j) {
		f = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	ac = B + 20
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if aQ&1 == 0 {
		goto K
	}
	C = ac
L:
	ad = int32(uint32(j) >> 9)
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aS) <= uint32(ad) {
		r = q
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(aT+ad<<2)))
	if D == 0 {
		r = q
		goto e
	}
	ae = D + 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aU&1 != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV
N:
	r = af + j&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	E = 0
	if r == E {
		f = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if F == 0 {
		f = E
		goto c
	}
	ag = F + 16
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if aW&32 == 0 {
		f = ag
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = aX
c:
	if f == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	c = f
	d = aY
	goto a
G:
	c = 16912201
	d = b
	goto a
F:
	c = 16855421
	d = b
	goto a
E:
	c = 16849923
	d = b
	goto a
D:
	c = 16835561
	d = b
	goto a
C:
	c = 16847521
	d = b
	goto a
B:
	c = 16926345
	d = b
	goto a
A:
	c = 16926346
	d = b
	goto a
z:
	c = 16916424
	d = b
	goto a
y:
	c = 16836799
	d = b
	goto a
x:
	c = 16791158
	d = b
	goto a
w:
	p = *(*int32)(unsafe.Add(a, uint32(z+28)))
	switch p - 37 {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87, 95, 96, 97, 98, 101, 102, 103, 105:
		goto H
	default:
		goto b
	}
I:
	j = int32(uint32(p) >> 4)
	goto J
K:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = aR
	goto L
M:
	af = ae
	goto N
q:
	I = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	s = H
	t = G
	u = 16784148
	l = i
	ai = I
P:
	bb = m.G1
	if bb == 2 {
		goto Q
	}
	J = I
R:
	bi = m.G1
	if bi == 0 {
		goto S
	}
	h = ai
	ak = I
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
V:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(J == al) != 0 {
		goto W
	}
	K = l
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	L = s
	N = t
	O = u
Z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(J == 1) != 0 {
		goto aa
	}
f:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
g:
	bG = m.G1
	if bG == 1 {
		goto t
	}
	goto b
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = a6
	t = a7
	u = a8
	l = a9
	ai = ba
	goto P
h:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = h
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	goto g
Q:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	J = bh
	goto R
S:
	bj = m.G0
	aj = bj - 16
	m.G0 = aj
	m.StepsLeft = e - 1
	bk = Fn7002(m)
	a = m.M
	e = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = aj
	ak = base.B2i32(bl == 2)
	goto T
U:
	if ak != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	goto V
W:
	am = 0
	m.StepsLeft = e - 1
	bo = Fn2276(m, am, s, t, u, l)
	a = m.M
	e = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = s
		ao = t
		ap = u
		aq = l
		ar = am
		goto h
	}
	K = bo
	goto X
Y:
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	bs = *(*int32)(unsafe.Add(a, _consts[64]))
	L = bs
	N = h + 12
	O = br
	goto Z
aa:
	P = 1
	m.StepsLeft = e - 1
	bu = Fn6986(m, O, L, P, N)
	a = m.M
	e = m.StepsLeft
	bv = m.G1
	if bv == P {
		an = L
		ao = N
		ap = O
		aq = K
		ar = P
		goto h
	}
	goto f
ab:
	m.G0 = h + 16
	goto g
r:
	m.G0 = i + 16
	goto s
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, i, j int32
	var g, h, n, k, z, al, am, an, ao, ap, aq, ar, v, as, o, A int32
	var at, B, au, p, av, C, aw, ax, b, ay, D, w, E, az, aA, F int32
	var G, H, I, J, q, aB, aC, r, aD, aE, K, aF, c, aG, L, N int32
	var aH, aI, l, aJ, aK, aL, O, P, Q, R, aM, aN, aO, aP, aQ, aR int32
	var e, aS, aT, aU int32
	var S, aV, aW, x, y, aX, aY, s, t, T, U, V, W, aZ, a0, X int64
	var Y int64
	u = 0
	S = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	i = l0
	j = l1
	g = l2
	h = l3
	n = l4
	k = l5
	z = u
	x = S
	y = S
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	v = u
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = z
	A = u
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	av = m.G1
	C = 0
	if base.B2i32(av == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	G = g
	H = h
n:
	I = G
	J = H
	q = b
	U = s
	V = t
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	r = I
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
u:
	l = c
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 44
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aW = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ae
	j = ak
	g = af
	h = ag
	n = ah
	k = ai
	z = aj
	x = aV
	y = aW
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 44
	m.StepsLeft = f
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto f
g:
	o = j
	A = base.B2i32(g == 0)
	goto h
i:
	if A != 0 {
		I = g
		J = h
		q = o
		U = x
		V = y
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(o+4)))
	if h != 0 {
		goto x
	}
	B = g
y:
	aY = *(*int64)(unsafe.Add(a, uint32(B+12)))
	au = *(*int32)(unsafe.Add(a, uint32(i+204)))
	p = au
	s = aX
	t = aY
	goto j
x:
	B = h
	goto y
k:
	m.StepsLeft = f - 1
	aw = Fn4142(m, p, 19, 36)
	a = m.M
	f = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		O = g
		P = h
		Q = p
		X = s
		Y = t
		R = 0
		goto a
	}
	b = aw
	goto l
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = T
	*(*int64)(unsafe.Add(a, uint32(b+12))) = T
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	D = 4
	*(*int64)(unsafe.Add(a, uint32(b+D))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	w = i + 208
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	F = az&32767 | aA<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = F
	H = w
	goto n
p:
	if n != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(i+204)))
		r = aC
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aE = Fn4142(m, r, 21, 32)
	a = m.M
	f = m.StepsLeft
	K = 1
	aF = m.G1
	if aF == K {
		O = r
		P = J
		Q = q
		X = U
		Y = V
		R = K
		goto a
	}
	c = aE
	goto s
t:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = W
	*(*int64)(unsafe.Add(a, uint32(c+12))) = W
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = i + 208
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH&32767 | aI<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK&32767 | aL&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, i, k int32
	var e, l, o, p, q, an, ao, ap, aq, ar, as, at, r, au, av, n int32
	var aw, y, ax, ay, b, az, z, A, B, C, D, E, aA, aB, g, F int32
	var aC, G, H, aD, I, s, aE, aF, t, u, v, w, aG, aH, J, aI int32
	var c, aJ, x, K, L, N, O, P, Q, R, aK, S, aL, aM, T, U int32
	var V, W, X, Y, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var Z, aW, aX, aa, aY, aZ, a0 int64
	j = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	i = l0
	k = l1
	e = l2
	l = j
	o = j
	p = j
	q = j
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	r = j
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	n = k
g:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(r == y) != 0 {
		goto h
	}
	b = l
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	g = n
	F = b
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	t = F
	u = o
	v = p
	w = q
m:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	c = t
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = ag
	k = am
	e = ah
	l = ai
	o = aj
	p = ak
	q = al
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = d
	return 0
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto e
f:
	if k != 0 {
		g = k
		F = l
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+204)))
	n = av
	goto g
h:
	m.StepsLeft = d - 1
	ax = Fn4142(m, n, 43, 36)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		T = n
		U = l
		V = o
		W = p
		X = q
		Y = 0
		goto a
	}
	b = ax
	goto i
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	z = 12
	aW = *(*int64)(unsafe.Add(a, uint32(e+z)))
	*(*int64)(unsafe.Add(a, uint32(b+z))) = aW
	A = 4
	B = e + A
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = aX
	C = i + 208
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D + E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&32767 | aB<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	m.StepsLeft = d
	return b
l:
	G = g + 32
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto q
	}
	I = g
r:
	s = g + 28
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(i+204)))
	t = s
	u = aF
	v = I
	w = G
	goto m
q:
	aD = *(*int32)(unsafe.Add(a, uint32(H+28)))
	I = aD
	goto r
n:
	m.StepsLeft = d - 1
	aH = Fn4142(m, u, 43, 36)
	a = m.M
	d = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		T = g
		U = t
		V = u
		W = v
		X = w
		Y = J
		goto a
	}
	c = aH
	goto o
p:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	x = 12
	K = e + x
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c+x))) = aY
	L = 4
	N = e + L
	aZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aZ
	O = i + 208
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P + Q
	R = 32
	*(*int32)(unsafe.Add(a, uint32(c+R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	S = 28
	*(*int32)(unsafe.Add(a, uint32(c+S))) = Q
	*(*int32)(unsafe.Add(a, uint32(v+R))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+20))) = P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&32767 | aK<<15
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aM+S))) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g+x))) = a0
	m.StepsLeft = d
	return g
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var i, d, F, ad, ae, af, ag, ah, ai, a4, a5, a6, a7, a8, a9, ba int32
	var r, bb, bc, n, s, bd, aj, G, be, H, ak, I, al, bf, t, bg int32
	var J, bh, bi, am, bj, an, bk, ao, u, ap, bl, bm, aq, ar, bn, bo int32
	var K, bp, as, k, at, L, j, N, O, P, Q, bq, br, bs, o, bt int32
	var au, R, bu, av, bv, bw, bx, v, by, bz, bA, bB, bC, bD, aw, bE int32
	var bF, w, S, bG, bH, bI, bJ, bK, bL, bM, bN, ax, bO, bP, ay, bQ int32
	var bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, aA, aB, b0, p, b1, b2 int32
	var b3, T, b4, aC, aD, U, V, b5, x, b6, b7, b8, b9, ca, g, cb int32
	var cc, cd, ce, cf, cg, ch, ci, q, l, y, z, A, B, W, aE, cj int32
	var ck, cl, cm, cn, co, cp, X, cq, cr, C, aF, cs, ct, cu, aG, cv int32
	var D, aH, aI, cw, aJ, aK, cx, cy, Y, cz, E, cA, cB, aL, cC, aM int32
	var cD, aN, aO, cE, cF, cG, cH, cI, cJ, h, cK, cL, cM, Z, cN, aP int32
	var cO, aa, ab, ac, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	i = l0
	d = l1
	F = l2
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = f
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	k = d
	at = f
	L = ad
	j = ae
	N = af
	O = ag
	P = ah
	Q = ai
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	o = N
n:
	bt = m.G1
	if o != 0 {
		goto o
	}
	au = 1
p:
	R = 0
	bu = m.G1
	if base.B2i32(bu == R)|base.B2i32(r == R) != 0 {
		goto q
	}
	av = R
r:
	if av != 0 {
		goto s
	}
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	v = k
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	p = v
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	aC = p
	aD = o
z:
	U = aC
	V = aD
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
	aP = U
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = aV
	d = aW
	F = aX
	ad = a3
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 36
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = bd
F:
	if s&2048 != 0 {
		goto G
	}
	G = 0
	be = m.G0
	H = be - 16
	m.G0 = H
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	if ak == G {
		goto H
	}
	t = ak
I:
	if t != 0 {
		goto J
	}
K:
	J = t
c:
	m.StepsLeft = b - 1
	bh = Fn2724(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn2818(m, am, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 16
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bj
M:
	if an&8192 != 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ao = bk
O:
	u = i + 20
	ap = i + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bl&1 == 0 {
		goto P
	}
	aq = u
Q:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bn&1 == 0 {
		goto R
	}
	K = u
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	as = 0
	k = K
	at = base.B2i32(bp&8 == as)
	L = ar
	j = n
	N = as
	O = aq
	P = aj
	Q = ao
	goto l
E:
	aj = int32(uint32(s)>>15) & 127
	goto F
G:
	an = s
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(t+328)))
	am = bi
	goto L
H:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	if I == 0 {
		J = G
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if al == 0 {
		J = G
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = bf
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, _consts[52]))
	if bg == 0 {
		goto T
	}
	goto K
N:
	ao = d + 12
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = bm
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	K = bo
	goto S
m:
	if at != 0 {
		U = k
		V = N
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	o = bs & 64
	goto n
o:
	au = bt
	goto p
q:
	av = au
	goto r
s:
	m.StepsLeft = b - 1
	Fn4681(m, i, k)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aa = k
		ab = o
		ac = 0
		goto a
	}
	goto t
u:
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	v = bx
	goto v
w:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	w = i
	S = v
V:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	ax = 0
X:
	if base.B2i32(bG == 0)|base.B2i32(ax == 0) != 0 {
		goto Y
	}
	ay = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b0 = m.G1
	if b0 == aB {
		aa = v
		ab = o
		ac = aB
		goto a
	}
	p = aA
	goto x
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = bE
	S = bF
	goto V
ab:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aA = 0
	goto d
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = bN
	goto X
Y:
	m.StepsLeft = b - 1
	bO = Fn6759(m, w, S, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ab
	}
	ay = bO
	goto Z
aa:
	aA = ay
	goto d
y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if b2&32 != 0 {
		goto ac
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	T = b3
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aC = T
	aD = b4
	goto z
ac:
	T = p + 12
	goto ad
B:
	x = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	q = L
	l = O
	y = P
	z = Q
	A = F
	B = x
	W = V
	aE = x
af:
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	X = x
ah:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	C = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 3 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	C = cu
	goto aj
b:
	cN = m.G1
	if cN == 1 {
		aa = U
		ab = V
		ac = 2
		goto a
	}
	aP = Z
	goto C
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 32
	ca = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q = cb
	l = cc
	y = cd
	z = ce
	A = cf
	B = cg
	W = ch
	aE = ci
	goto af
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	Z = 0
	goto b
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ah
ai:
	D = aE
	aH = x
al:
	if aH != 0 {
		goto am
	}
	aI = 1
an:
	if aI != 0 {
		goto ao
	}
	E = q
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aM = E
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = aG
	aH = base.B2i32(cv&1 == 0)
	goto al
at:
	aG = 10
	goto f
ak:
	if aF == 2 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aG = cs
	goto f
am:
	aI = cq
	goto an
ao:
	cw = m.G1
	aJ = 0
	if base.B2i32(cw == aJ)|base.B2i32(X == aJ) != 0 {
		goto au
	}
	Y = q
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	E = Y
	goto ap
au:
	aK = 0
	m.StepsLeft = b - 1
	cx = Fn7113(m, q, l, D, y, z, A, B, aK)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aN = q
		aO = aK
		goto e
	}
	Y = cx
	goto av
aw:
	Z = Y
	goto b
aq:
	m.StepsLeft = b - 1
	cB = Fn7114(m, E, l, D, y, z, A, B, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cC = m.G1
	if cC == aL {
		aN = E
		aO = aL
		goto e
	}
	aM = cB
	goto ar
as:
	Z = aM
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
}
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa, b, j int32
	var p, q, B, r, C, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k int32
	var l, n, ak, D, al, am, an, ao, ap, t, aq, ar, as, o, u, v int32
	var at, au, av, aw, ax, ay, az, aA, E, F, aB, aC, G, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, aM, H, aN, h, aO, f, x, aP, aQ int32
	var y, I, J, c, z, aR, A, aS, aT, K, aU, L, N, O, aV, aW int32
	var aX, aY, aZ, a0, g, a1, a2, a3 int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	b = l0
	j = l1
	p = l2
	q = l3
	B = i
	r = i
	C = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	l = B
	n = C
i:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto j
	}
	h = r
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	z = l
m:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	K = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 28
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = U
	j = aa
	p = V
	q = W
	B = X
	r = Y
	C = Z
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = d
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto g
h:
	aj = m.G0
	k = aj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 2
	l = k + 12
	n = k
	goto i
j:
	al = m.G1
	if al == 2 {
		goto q
	}
	o = b
	u = j
	v = l
r:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto s
	}
	E = 0
t:
	if base.B2i32(at == 0)|base.B2i32(E == 0) != 0 {
		goto u
	}
	G = o
v:
	aD = m.G1
	if aD == 0 {
		H = G
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G1
	if aN == 1 {
		L = l
		N = r
		O = 0
		goto b
	}
	h = H
	goto k
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o = aq
	u = ar
	v = as
	goto r
w:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	H = 0
	goto c
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto t
u:
	F = 1
	m.StepsLeft = d - 1
	aB = Fn6989(m, o, u, F, v)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == F {
		goto w
	}
	G = aB
	goto v
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x == 0 {
		goto y
	}
	if x&3 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP&8223 != 8195 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 28 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y == 0 {
		c = b
		goto a
	}
	if y&3 != 0 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I&31 != 3 {
		c = b
		goto a
	}
	if I&8192 != 0 {
		goto B
	}
	J = b
C:
	c = J
a:
	z = c
	goto m
x:
	c = f
	goto a
y:
	c = f
	goto a
z:
	c = f
	goto a
A:
	c = f
	goto a
B:
	J = f
	goto C
n:
	A = 1
	m.StepsLeft = d - 1
	aS = Fn4716(m, h, b, z, 10, j, p, q, A)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == A {
		L = z
		N = h
		O = A
		goto b
	}
	K = aS
	goto o
p:
	m.G0 = n + 16
	m.StepsLeft = d
	return K
}
func Fn4970(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, c, t, ac, ad int32
	var u, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, ae, h, i, aX, aY int32
	var af, ag, O, d, e, aZ, z, P, Q, a0, ah, a1, a2, ai, a3, aj int32
	var a4, R, a5, a6, A, v, a7, ak, a8, a9, al, ba, S, bb, j, bc int32
	var bd, B, be, bf, C, bg, bh, bi, k, bj, am, an, bk, T, bl, bm int32
	var bn, bo, bp, U, bq, br, bs, w, ao, ap, bt, bu, bv, bw, bx, by int32
	var bz, aq, bA, ar, bB, D, E, bC, as, V, bD, bE, g, bF, W, at int32
	var bG, au, av, bH, bI, bJ, bK, bL, bM, X, bN, bO, bP, aw, bQ, Y int32
	var bR, ax, bS, F, bT, ay, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2 int32
	var H, Z, aa, ab, b3, b4, b5, b6, b7, b8, b9, ca, az, aA, cb, cc int32
	var aB, cd, ce, cf, cg, ch, ci, cj, I, ck, cl, cm, aC, cn, aD, J int32
	var co, x, K, L, N, cp, cq, cr, l, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, y, cy, cz, cA int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	t = r
	ac = r
	ad = r
	u = r
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = r
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	h = ac
	i = ad
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	O = t
	d = i
	e = u
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	Q = O
o:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(f == ah) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ai = Q
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = c
	v = ai
u:
	a7 = m.G1
	if v != 0 {
		goto v
	}
	ak = 1
w:
	if ak != 0 {
		goto x
	}
	j = v
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = A
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	k = C
E:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)&base.B2i32(am <= k+1073741824) != 0 {
		goto F
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	Y = k
H:
	bR = m.G1
	if bR == 0 {
		J = Y
		goto c
	}
	ax = Y
I:
	bS = m.G1
	if bS != 0 {
		goto J
	}
	F = h + 12
K:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aD = F
M:
	J = aD
c:
	co = m.G1
	if co == 0 {
		goto N
	}
	x = J
	K = j
	L = d
	N = e
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aJ
	t = aN
	ac = aK
	ad = aL
	u = aM
	goto g
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	f = aU
	goto i
j:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	h = ae
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	if c&3 != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	O = ag
	d = ag
	e = af
	goto m
n:
	z = O
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17996032 {
		ai = z
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if P != 0 {
		z = P
		goto R
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, d, 17996032)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = c
		n = Q
		o = d
		p = e
		q = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if e&1 == 0 {
		goto S
	}
	R = aj
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[66]))
	A = R
	v = a6
	goto u
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	R = a4
	goto T
v:
	ak = a7
	goto w
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	S = v
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
X:
	j = S
	goto y
U:
	m.StepsLeft = b - 1
	a9 = Fn6212(m, 16856157, 7)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		l = A
		n = v
		o = d
		p = e
		q = al
		goto a
	}
	S = a9
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[66])) = S
	goto X
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A+24))))
	B = base.B2i32(bd != 1)
	goto A
B:
	if B != 0 {
		ax = B
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = bf
	goto C
D:
	m.StepsLeft = b - 1
	bh = Fn4019(m, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = C
		n = j
		o = d
		p = e
		q = 2
		goto a
	}
	k = bh
	goto E
F:
	an = 1
	J = k<<(uint(an)%32) | an
	goto c
G:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	w = k
	ao = T
	ap = T
Z:
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	aq = T
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	D = ao
	E = ap
ad:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(aq == as) != 0 {
		goto ae
	}
	g = D
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		l = k
		n = j
		o = d
		p = e
		q = 3
		goto a
	}
	Y = aw
	goto H
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	w = bq
	ao = br
	ap = bs
	goto Z
ah:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto d
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = bz
	goto ab
ac:
	ar = w >> 31
	bB = *(*int32)(unsafe.Add(a, _consts[23]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn1529(m, D, V, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == V {
		goto ah
	}
	g = bD
	goto af
ag:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W&16384 != 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = E
	au = W
	av = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = av
	if w < 0 {
		goto ak
	}
al:
	aw = g
	goto d
ai:
	at = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = at
	av = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = au & -8193
	goto al
J:
	F = ax
	goto K
L:
	ay = 2
	bU = m.G1
	if bU == ay {
		goto am
	}
	H = ay
	Z = j
	aa = 1
	ab = F
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	az = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(az == 0) != 0 {
		goto aq
	}
	aB = H
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		l = F
		n = j
		o = d
		p = e
		q = 4
		goto a
	}
	aD = aC
	goto M
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bZ
	Z = b0
	aa = b1
	ab = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto e
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = ca
	goto ap
aq:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn6923(m, H, Z, aa, ab, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		goto at
	}
	aB = cb
	goto ar
as:
	aC = aB
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
O:
	m.StepsLeft = b - 1
	Fn2296(m, x, 16856137)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = x
		n = K
		o = L
		p = N
		q = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, c, x, y int32
	var ab, ac, z, aQ, aR, aS, aT, aU, aV, aW, d, aX, K, A, aY, L int32
	var ad, aZ, ae, N, af, a0, ag, ah, ai, O, a1, aj, ak, a2, a3, P int32
	var al, B, a4, am, Q, R, a5, S, a6, a7, a8, a9, ba, an, bb, bc int32
	var o, ao, bd, be, bf, bg, bh, bi, bj, T, bk, ap, C, aq, bl, D int32
	var bm, ar, bn, bo, U, bp, s, as, bq, br, V, bs, bt, at, bu, au int32
	var bv, av, aw, ax, bw, bx, by, bz, bA, bB, ay, bC, bD, bE, W, az int32
	var bF, aA, p, t, e, E, bG, bH, bI, u, bJ, q, bK, aB, aC, v int32
	var F, bL, aD, bM, bN, bO, X, bP, g, bQ, f, bR, G, bS, bT, bU int32
	var Y, bV, H, Z, bW, aE, bX, bY, I, J, bZ, b0, aa, b1, b2, b3 int32
	var h, i, j, k, l, b4, b5, b6, b7, b8, b9, r, ca, cb, cc int32
	w = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	x = l1
	y = l2
	ab = w
	ac = w
	z = w
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	d = w
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	K = ab
	A = ac
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	O = K
m:
	a1 = m.G1
	aj = 0
	if base.B2i32(a1 == aj)|base.B2i32(d == aj) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	P = O
	al = A
	B = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	Q = c
	R = al
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	aA = P
u:
	p = Q
	t = aA
	e = R
	E = B
d:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	u = t
w:
	bJ = m.G1
	if bJ != 0 {
		goto x
	}
	q = base.B2i32(2 <= uint32(p))
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	v = p
	F = u
A:
	bL = m.G1
	if F != 0 {
		goto B
	}
	aD = 1
C:
	if aD != 0 {
		goto D
	}
	g = v
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	G = F
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	Y = g
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	H = Y
	Z = G
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	I = H
	J = Z
b:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	aa = I
P:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aK
	x = aP
	y = aL
	ab = aM
	ac = aN
	z = aO
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = l
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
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
	d = aW
	goto i
j:
	K = base.B2i32(c <= 0)
	A = 1
	goto k
l:
	if K == 0 {
		goto T
	}
	ah = 0
	ai = base.B2i32(c < ah)
	if ai == ah {
		goto U
	}
	O = ai
	goto m
T:
	L = 2
	ad = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+x-4)))
	aZ = m.G0
	ae = 16
	N = aZ - ae
	m.G0 = N
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn6861(m, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	if ag != 0 {
		P = L
		al = ag
		B = ad
		goto q
	}
	p = c
	t = L
	e = 0
	E = ad
	goto d
U:
	p = 0
	t = 2
	e = A
	E = z
	goto d
n:
	ak = 0
	m.StepsLeft = b - 1
	Fn6875(m, c, ak, -1)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = c
		i = O
		j = A
		k = z
		l = ak
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = c - 1
	Q = am
	R = base.B2i32(am == 0)
	goto s
t:
	S = 0
	a6 = m.G1
	if a6 == 2 {
		goto V
	}
	o = B
	ao = S
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	T = S
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	C = ao
	aq = S
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	D = C
ac:
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(T == ar) != 0 {
		goto ad
	}
	U = o
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
	s = U
	as = D
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	V = as
ai:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(T == 1) != 0 {
		goto aj
	}
	au = s
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = 1
	bF = m.G1
	if bF == az {
		h = Q
		i = P
		j = R
		k = B
		l = az
		goto a
	}
	aA = W
	goto u
V:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = bb
	ao = bc
	goto W
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ax
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	W = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ap
	aq = ap & 32768
	goto aa
ab:
	if aq != 0 {
		s = o
		as = C
		goto ag
	}
	D = int32(uint32(C)>>16) & 15
	goto ac
ad:
	m.StepsLeft = b - 1
	bn = Fn3019(m, o, D)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		av = o
		aw = D
		ax = 0
		goto e
	}
	U = bn
	goto ae
af:
	W = U
	goto c
ah:
	br = *(*int32)(unsafe.Add(a, uint32(s+28)))
	V = br
	goto ai
aj:
	m.StepsLeft = b - 1
	bt = Fn3019(m, s, V)
	a = m.M
	b = m.StepsLeft
	at = 1
	bu = m.G1
	if bu == at {
		av = s
		aw = V
		ax = at
		goto e
	}
	au = bt
	goto ak
al:
	W = au
	goto c
v:
	m.StepsLeft = b - 1
	bH = Fn4151(m, t)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		h = p
		i = t
		j = e
		k = E
		l = 2
		goto a
	}
	u = bH
	goto w
x:
	q = E
	goto y
z:
	if q != 0 {
		H = p
		Z = u
		goto K
	}
	if u != 0 {
		goto am
	}
	aB = 3122
an:
	if u == 1 {
		goto ao
	}
	aC = aB
ap:
	v = aC
	F = base.B2i32(e == 0)
	goto A
am:
	aB = 3121
	goto an
ao:
	aC = 3120
	goto ap
B:
	aD = bL
	goto C
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 3) != 0 {
		goto aq
	}
	X = v
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
	g = X
	goto E
aq:
	m.StepsLeft = b - 1
	bN = m.T0[v].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = v
		i = F
		j = e
		k = q
		l = 3
		goto a
	}
	X = bN
	goto ar
as:
	m.StepsLeft = b
	return X
F:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f&1 == 0 {
		goto at
	}
au:
	G = f
	goto G
at:
	if f == 0 {
		I = g
		J = f
		goto b
	}
	if f&2 != 0 {
		I = g
		J = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR&31 != 10 {
		I = g
		J = f
		goto b
	}
	goto au
H:
	m.StepsLeft = b - 1
	bT = Fn5162(m, y, G, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = g
		i = G
		j = e
		k = q
		l = 4
		goto a
	}
	Y = bT
	goto I
J:
	m.StepsLeft = b
	return Y
L:
	aE = 1
	m.StepsLeft = b - 1
	Fn6875(m, H, 0, aE)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aE {
		h = H
		i = Z
		j = e
		k = q
		l = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = b0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16818785, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = aa
		i = J
		j = e
		k = q
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, v, o, am, e, a2 int32
	var a3, a4, a5, a6, a7, a8, w, a9, y, ba, bb, p, bc, h, bd, be int32
	var bf, bg, an, bh, bi, R, bj, ao, bk, S, bl, bm, ap, q, bn, bo int32
	var aq, bp, bq, ar, as, T, br, bs, U, z, c, bt, V, bu, r, A int32
	var bv, at, bw, bx, f, by, bz, W, X, i, bA, au, av, Y, aw, bB int32
	var Z, bC, aa, ax, bD, bE, B, ab, C, D, bF, bG, bH, bI, bJ, bK int32
	var ac, bL, bM, bN, E, ad, F, bO, bP, bQ, bR, bS, bT, bU, ae, bV int32
	var ay, bW, bX, G, bY, az, bZ, b0, aA, aB, b1, b2, b3, b4, b5, b6 int32
	var af, b7, b8, b9, aC, aD, ca, ag, cb, aE, s, d, t, cc, aF, cd int32
	var u, aG, aH, aI, j, aJ, aK, H, I, aL, aM, aN, g, k, l, n int32
	var ce, J, ah, ai, aj, cf, aO, cg, ch, aP, aQ, aR, aS, ci, cj, ak int32
	var ck, cl, cm, K, L, N, O, P, cn, co, cp, cq, cr, cs, Q, ct int32
	var cu, cv int32
	al = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	v = l0
	o = l1
	am = l2
	e = al
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	w = al
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	y = base.B2i32(2 <= uint32(v))
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	z = v
	c = y
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	r = z
	A = o
s:
	bv = m.G1
	at = 0
	if base.B2i32(bv == at)|base.B2i32(w == at) != 0 {
		goto t
	}
	f = A
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	B = r
	ab = f
	C = c
	D = e
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	ag = B
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aE = ag
	s = ab
	d = C
	t = D
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aL = aE
	aM = s
	aN = t
C:
	g = aL
	k = aM
	l = d
	n = aN
a:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	J = g
	ah = k
	ai = l
	aj = n
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(w == 2) != 0 {
		goto F
	}
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	aP = J
	aQ = ah
	aR = ai
	aS = aj
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	ak = aP
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(w == 3) != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = aY
	o = a1
	am = aZ
	e = a0
	goto k
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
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
	w = a8
	goto m
n:
	y = am
	goto o
p:
	if y != 0 {
		J = v
		ah = o
		ai = y
		aj = e
		goto E
	}
	bb = m.G0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bb-16)+12)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = bc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if bd != 0 {
		goto P
	}
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg&2147418113 == 1717960705 {
		goto R
	}
	an = h + 28
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(an) < uint32(bh+bi<<2) {
		h = an
		goto O
	}
c:
	ar = p + 68
S:
	as = 2
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	if T == 0 {
		U = as
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if br&126976 != 8192 {
		U = as
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = bs
f:
	z = base.B2i32(v != 1)
	c = U
	goto q
g:
	ar = q - 8
	goto S
d:
	bn = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if bn == q {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = 5
	if bo&aq != aq {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if bq&1 == 0 {
		goto g
	}
	goto c
R:
	bm = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if ap == 0 {
		goto c
	}
	q = ap
	goto d
T:
	R = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj&2 != 0 {
		q = R
		goto d
	}
	ao = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	S = bk & -4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bl&2 == 0 {
		ao = S
		goto U
	}
	q = S
	goto d
P:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be != 0 {
		goto T
	}
	goto Q
r:
	if z != 0 {
		aE = z
		s = o
		d = c
		t = e
		goto A
	}
	V = 2
	if c == V {
		g = V
		k = o
		l = c
		n = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	r = V
	A = bu
	goto s
t:
	m.StepsLeft = b - 1
	bw = Fn5219(m, c, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		K = r
		L = A
		N = c
		O = e
		P = 0
		goto b
	}
	f = bw
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bz == 0 {
		aP = r
		aQ = f
		aR = c
		aS = e
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if W <= f {
		g = r
		k = f
		l = c
		n = e
		goto a
	}
	if f < 0 {
		goto V
	}
	i = f
W:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bA&32 == 0 {
		goto X
	}
	aw = 2
	bB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(bB+i<<(uint(aw)%32))))
	if Z == -1 {
		g = aw
		k = i
		l = c
		n = Z
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aa = Z
	ax = bC
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(i<<2+ax)))
	B = bE - aa
	ab = i
	C = bD
	D = aa
	goto w
V:
	X = f + W
	if X <= 0 {
		g = r
		k = X
		l = c
		n = e
		goto a
	}
	i = X
	goto W
X:
	au = 2
	av = c + 36
	Y = *(*int32)(unsafe.Add(a, uint32(av+i<<(uint(au)%32))))
	if Y == -1 {
		g = au
		k = i
		l = c
		n = Y
		goto a
	}
	aa = Y
	ax = av + W<<2
	goto Y
x:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	E = C
	ad = D
	F = B
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ae = 0
ac:
	bV = m.G1
	ay = 0
	if base.B2i32(bV == ay)|base.B2i32(ae == ay) != 0 {
		goto ad
	}
	G = F
ae:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ae == 1) != 0 {
		goto af
	}
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 1
	ca = m.G1
	if ca == aD {
		K = B
		L = ab
		N = C
		O = D
		P = aD
		goto b
	}
	ag = aC
	goto y
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	E = bL
	ad = bM
	F = bN
	goto aa
i:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aC = 0
	goto h
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ae = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn5896(m, E, ad, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aA = F
		aB = 0
		goto i
	}
	G = bW
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5882(m, G, E)
	a = m.M
	b = m.StepsLeft
	az = 1
	bZ = m.G1
	if bZ == az {
		aA = G
		aB = az
		goto i
	}
	goto ag
ah:
	aC = G
	goto h
z:
	m.StepsLeft = b
	return ag
B:
	aF = 2
	if d == aF {
		g = aF
		k = s
		l = d
		n = t
		goto a
	}
	if d == 0 {
		H = s
		I = t
		goto e
	}
	if d&3 != 0 {
		H = s
		I = t
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	u = cd
	aG = s
	aH = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = u | 4096
	if aI == u {
		H = aG
		I = aH
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = base.B2i32(j == u)
	if j == u {
		goto aj
	}
	aK = j
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if u != j {
		u = j
		aG = j
		aH = aJ
		goto ai
	}
	H = j
	I = aJ
e:
	aL = d
	aM = H
	aN = I
	goto C
aj:
	aK = aI
	goto ak
D:
	m.StepsLeft = b
	return g
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn6875(m, J, 0, aO)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aO {
		K = J
		L = ah
		N = ai
		O = aj
		P = 2
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = cj
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		K = ak
		L = aQ
		N = aR
		O = aS
		P = 3
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, c, g, ai, z, l, A, W, n, o, p, q, bi, bj, bk int32
	var bl, bm, bn, bo, r, bp, bq, B, br, aj, bs, i, j, bt, ak, al int32
	var bu, bv, bw, bx, by, am, bz, bA, C, an, bB, bC, bD, bE, bF, bG int32
	var bH, ao, bI, bJ, X, bK, ap, bL, bM, aq, bN, bO, bP, bQ, bR, bS int32
	var bT, ar, bU, bV, bW, as, bX, k, bY, D, bZ, b0, at, au, s, t int32
	var u, v, av, w, h, aw, b1, b2, Y, b3, Z, b4, b5, ax, ay, b6 int32
	var b7, aa, az, b8, E, F, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch int32
	var G, ac, H, ci, cj, ck, cl, cm, cn, co, ad, cp, aA, cq, cr, I int32
	var cs, aB, ct, cu, aC, aD, cv, cw, cx, cy, cz, cA, ae, cB, cC, cD int32
	var aE, aF, cE, aG, x, y, cF, cG, cH, af, cI, aH, ag, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, cJ, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, cK, cL, ah, cM, cN, cO, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	g = l1
	ai = f
	z = f
	l = f
	A = f
	W = f
	n = f
	o = f
	p = f
	q = f
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	r = f
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	B = ai
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	i = B
	j = W
m:
	bt = m.G1
	ak = 0
	if base.B2i32(bt == ak)|base.B2i32(r == ak) != 0 {
		goto n
	}
	k = A
o:
	bY = m.G1
	if bY != 0 {
		goto p
	}
	D = base.B2i32(i <= g)
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	at = i
	au = D
	s = n
	t = o
	u = p
	v = q
s:
	av = g
	w = at
	h = au
	aw = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	Y = av
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	E = Y
	F = aw
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	aG = E
z:
	x = F
	y = aG
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	af = y
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aI = w
	aJ = h
D:
	aK = af
	aL = aI
	aM = aJ
	aN = x
	aO = s
	aP = t
	aQ = u
	aR = v
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = k
	aX = j
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	ah = c
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 44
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
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a7
	g = bh
	ai = a8
	z = a9
	l = ba
	A = bb
	W = bc
	n = bd
	o = be
	p = bf
	q = bg
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = V
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 44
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
	r = bo
	goto i
j:
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = base.B2i32(bq == 0)
	goto k
l:
	if B != 0 {
		aS = g
		aT = B
		aU = z
		aV = l
		aW = A
		aX = W
		aY = n
		aZ = o
		a0 = p
		a1 = q
		goto G
	}
	aj = c + 28
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = bs
	j = aj
	goto m
n:
	al = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	C = i
	an = al
N:
	bB = m.G1
	if bB == 2 {
		goto O
	}
	ao = al
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	X = an
R:
	bK = m.G1
	ap = 0
	if base.B2i32(bK == ap)|base.B2i32(ao == ap) != 0 {
		goto S
	}
	aq = C
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		J = c
		K = g
		L = i
		N = z
		O = l
		P = A
		Q = j
		R = n
		S = o
		T = p
		U = q
		V = 0
		goto a
	}
	k = as
	goto o
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = bz
	an = bA
	goto N
V:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	as = 0
	goto c
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = bH
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[34]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn1339(m, X, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aq = bL
	goto T
U:
	as = aq
	goto c
p:
	D = z
	goto q
r:
	if D != 0 {
		aK = g
		aL = i
		aM = D
		aN = l
		aO = n
		aP = o
		aQ = p
		aR = q
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	at = i - g
	au = g << 2
	s = b0
	t = c + 36
	u = c + 44
	v = c + 48
	goto s
u:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b2 & 32
	goto v
w:
	if Y == 0 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+b5)))
	ay = base.B2i32(ax != -1)
	if ay == 0 {
		x = ay
		y = 2
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = ax
	az = b6
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(az+h)))
	E = aa
	F = b8 - aa
	goto x
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = Z
	az = t + b7<<2
	goto X
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c+h+36)))
	b4 = base.B2i32(Z != -1)
	if Z != -1 {
		goto Y
	}
	x = b4
	y = 2
	goto b
y:
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	G = s
	ac = E
	H = F
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	ad = 0
ac:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
	I = H
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto af
	}
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cE = m.G1
	if cE == aF {
		J = c
		K = E
		L = w
		N = h
		O = F
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = aF
		goto a
	}
	aG = aE
	goto z
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	G = cf
	ac = cg
	H = ch
	goto aa
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aD
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aE = 0
	goto d
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ad = co
	goto ac
ad:
	m.StepsLeft = b - 1
	cq = Fn5896(m, G, ac, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aC = H
		aD = 0
		goto e
	}
	I = cq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5882(m, I, G)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ct = m.G1
	if ct == aB {
		aC = I
		aD = aB
		goto e
	}
	goto ag
ah:
	aE = I
	goto d
A:
	m.StepsLeft = b - 1
	cG = Fn1353(m, k, y)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		J = c
		K = y
		L = w
		N = h
		O = x
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = 2
		goto a
	}
	af = cG
	goto B
C:
	aH = h + 4
	ag = w - 1
	if ag != 0 {
		av = af
		w = ag
		h = aH
		aw = x
		goto t
	}
	aI = ag
	aJ = aH
	goto D
F:
	m.StepsLeft = b
	return k
H:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = cL
	goto I
J:
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		J = ah
		K = aS
		L = aT
		N = aU
		O = aV
		P = aW
		Q = aX
		R = aY
		S = aZ
		T = a0
		U = a1
		V = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, g, j, l, G, H, I, J, K, L, N, O, aE, aF, aG int32
	var aH, aI, aJ, aK, P, aL, Q, R, S, aM, o, s, t, T, aN, U int32
	var V, aO, u, aP, W, v, w, i, x, y, aQ, z, A, B, X, f int32
	var h, Y, aR, aS, Z, aT, C, aa, ab, D, aU, ac, aV, aW, n, aX int32
	var p, ad, aY, q, k, r, aZ, ae, af, E, F, a0, ag, ah, ai, aj int32
	var a1, ak, a2, al, am, an, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int32
	c = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	g = l0
	j = l1
	l = l2
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	P = c
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	o = c
	s = H
	t = I
	T = c
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	v = o
	w = s
	i = t
	x = J
	y = O
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	z = G
	A = L
	B = N
m:
	X = v
	f = w
	h = x
	Y = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	C = Z
	aa = base.B2i32(Z == aT)
p:
	if aa != 0 {
		goto q
	}
	ab = 1
r:
	D = 0
	aU = m.G1
	if base.B2i32(aU == D)|base.B2i32(P == D) != 0 {
		goto s
	}
	ac = D
t:
	if ac != 0 {
		goto u
	}
	n = C
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	ae = f
	af = h
x:
	E = ae
	F = af
a:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 44
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g = at
	j = au
	l = av
	G = aD
	H = aw
	I = ax
	J = ay
	K = az
	L = aC
	N = aA
	O = aB
	goto e
z:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 44
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	P = aK
	goto g
h:
	Q = 24
	R = g + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+Q)))
	o = aM
	s = R
	t = base.B2i32(0 <= S)
	T = S
	goto i
j:
	if t == 0 {
		goto A
	}
	if o != T {
		goto b
	}
B:
	U = 28
	V = g + U
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	u = j + 32
	aP = *(*int32)(unsafe.Add(a, uint32(j+U)))
	W = u + aP
	v = base.B2i32(uint32(W) <= uint32(u))
	w = u
	i = W
	x = aO
	y = V
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	goto B
l:
	if v != 0 {
		E = w
		F = x
		goto a
	}
	z = l + 8
	A = l + 12
	B = g + 32
	goto m
o:
	C = Y
	aa = X
	goto p
q:
	ab = aR
	goto r
s:
	ac = ab
	goto t
u:
	m.StepsLeft = b - 1
	aV = Fn5377(m, f, i, l)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto z
	}
	n = aV
	goto v
w:
	if 24 < h+n {
		E = f
		F = h
		goto a
	}
	if n <= 0 {
		k = f
		r = h
		goto c
	}
	if uint32(i) <= uint32(f) {
		k = f
		r = h
		goto c
	}
	p = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = p + f
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(p+(h+B)))) = uint8(aY)
	q = p + 1
	if n <= q {
		goto D
	}
	if uint32(ad+1) < uint32(i) {
		p = q
		goto C
	}
D:
	k = q + f
	r = q + h
c:
	aZ = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		X = aZ
		f = k
		h = r
		Y = n
		goto n
	}
	ae = k
	af = r
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	if E != i {
		goto E
	}
	ah = 20
	ai = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ai
	aj = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	ak = g + aj
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ai != 0 {
		goto F
	}
	al = 0
G:
	am = ak
	an = al
H:
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	goto b
E:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ag
	am = g + 12
	an = ag
	goto H
F:
	al = a1 | a2&2048
	goto G
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, o, i, w, g, N, O, P, Q, R, S, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, p, aL, W, x, y, z, aM, X int32
	var Y, q, A, B, C, Z, D, E, h, f, F, aN, aa, aO, G, H int32
	var aP, aQ, aR, r, aS, ab, aT, aU, ac, aV, aW, ad, j, k, aX, aY int32
	var s, aZ, ae, a0, a1, af, a2, ag, t, a3, a4, u, a5, a6, a7, ah int32
	var a8, ai, aj, v, a9, ak, al, l, n, ba, I, J, K, L, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj int32
	e = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	o = l0
	i = l1
	w = l2
	g = l3
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	p = e
f:
	aL = m.G1
	if aL == 0 {
		goto g
	}
	x = N
	y = P
	z = Q
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	X = y
	Y = R
	q = S
	A = T
	B = U
	C = V
j:
	Z = w
	D = x
	E = O
	h = X
	f = z
	F = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	G = Z
	H = F
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	r = G
o:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(p == ab) != 0 {
		goto p
	}
	ac = r
q:
	aV = m.G1
	if aV != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = aW
s:
	j = ac
	k = ad
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	s = E
v:
	aZ = m.G1
	if s != 0 {
		goto w
	}
	ae = 1
x:
	if ae != 0 {
		goto y
	}
	t = k
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	u = s
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	ah = u
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	ak = h
	al = f
F:
	l = ak
	n = al
a:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 52
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ar
	i = aD
	w = as
	g = at
	N = ax
	O = av
	P = au
	Q = aw
	R = ay
	S = az
	T = aA
	U = aB
	V = aC
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 52
	m.StepsLeft = b
	return 0
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(uint32(i) <= uint32(W))
	y = 0
	z = W
	goto h
i:
	if x != 0 {
		l = y
		n = z
		goto a
	}
	X = 0
	Y = w + 1
	q = g + 8
	A = g + 12
	B = g + 48
	C = g + 20
	goto j
l:
	aa = F - 1
	if aa == 0 {
		l = h
		n = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(aO != 1)
	H = aa
	goto m
n:
	if G != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(C)))
		r = aR
		goto o
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = aQ
	k = 1
	goto t
p:
	m.StepsLeft = b - 1
	aT = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		I = r
		J = D
		K = E
		L = 0
		goto b
	}
	ac = aT
	goto q
r:
	ad = D
	goto s
u:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	s = base.B2i32(k == aY)
	goto v
w:
	ae = aZ
	goto x
y:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ag = k
I:
	t = ag
	goto z
H:
	m.StepsLeft = b - 1
	a1 = Fn5377(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a2 = m.G1
	if a2 == af {
		I = j
		J = k
		K = s
		L = af
		goto b
	}
	ag = a1
	goto I
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	u = a4
	goto B
C:
	m.StepsLeft = b - 1
	a6 = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, j, 4, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		I = j
		J = t
		K = u
		L = 2
		goto b
	}
	ah = a6
	goto D
E:
	if ah == 0 {
		l = h
		n = f
		goto a
	}
	if 55 < uint32(j) {
		l = h
		n = f
		goto a
	}
	ai = base.B2i32(uint32(h) <= uint32(int32(uint32(-2147483601-j)>>3)))
	if ai == 0 {
		goto J
	}
	aj = h<<3 + j - 48
	v = t + f
	a9 = base.B2i32(uint32(v) < uint32(i))
	if uint32(v) < uint32(i) {
		Z = a9
		D = t
		E = ai
		h = aj
		f = v
		F = H
		goto k
	}
	ak = aj
	al = v
	goto F
J:
	m.StepsLeft = b
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.StepsLeft = b
	return l
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var j, k, c, r, N, O, P, Q, z, aM, aN, aO, aP, aQ, aR, aS int32
	var A, aT, aU, e, o, aV, aW, s, aX, t, aY, R, u, aZ, B, l int32
	var S, T, U, V, C, W, X, Y, D, Z, aa, a0, p, ab, a1, a2 int32
	var v, w, a3, ac, a4, a5, n, a6, E, a7, ad, x, a8, ae, a9, af int32
	var ba, y, bb, ag, ah, F, bc, ai, d, aj, bd, G, be, ak, H, bf int32
	var bg, bh, bi, bj, al, am, an, bk, ao, ap, I, J, g, bl, aq, ar int32
	var K, L, bm, as, bn, at, au, av, aw, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, bw int32
	var q, ax int64
	i = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	j = l0
	k = l1
	c = l2
	r = l3
	N = i
	O = i
	P = i
	Q = i
	z = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	A = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = N
	o = P
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = O
	w = Q
o:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(A == ac) != 0 {
		goto p
	}
	n = v
q:
	a6 = m.G1
	if a6 != 0 {
		goto r
	}
	E = base.B2i32(0 <= n)
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	x = c
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	y = n
w:
	bb = m.G1
	if bb|y == 0 {
		al = x
		am = r
		an = y
		goto x
	}
	ag = x
	ah = r
	F = y
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	al = ag
	am = ah
	an = F
x:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	aq = an
	ar = o
B:
	K = aq
	L = ar
d:
	bm = m.G1
	if bm == 0 {
		goto C
	}
D:
	as = K
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aD
	k = aL
	c = aE
	r = aF
	N = aG
	O = aH
	P = aI
	Q = aJ
	z = aK
	goto i
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aw
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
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
	A = aS
	goto k
l:
	m.StepsLeft = b - 1
	aU = Fn8127(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aU
	o = 0
	goto m
n:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = q
	*(*int64)(unsafe.Add(a, uint32(e+12))) = q
	*(*int64)(unsafe.Add(a, uint32(e+20))) = q
	*(*int64)(unsafe.Add(a, uint32(e+28))) = q
	*(*int64)(unsafe.Add(a, uint32(e+36))) = q
	if c&3 == 0 {
		l = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto H
	}
	s = c + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		p = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		p = t
		goto c
	}
	R = 3
	u = c + R
	if u&R == 0 {
		l = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		p = u
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		p = B
		goto c
	}
	l = B
b:
	S = l - 5
	T = l - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	C = T + U
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = C
		goto I
	}
	Y = V
	D = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 != 0 {
		Y = aa
		D = D + Z
		goto J
	}
	p = aa
c:
	ab = p - c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	v = a2
	w = ab + c
	goto o
G:
	K = -5
	L = o
	goto d
H:
	ab = 0
	goto K
p:
	m.StepsLeft = b - 1
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 18029584, c, w)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		at = c
		au = v
		av = z
		aw = 0
		goto e
	}
	n = a4
	goto q
r:
	E = z
	goto s
t:
	if E != 0 {
		x = 0
		goto u
	}
	ad = k + 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(k+40))) = c
	ag = c
	ah = ad
	F = n
	goto y
v:
	ae = 0
	m.StepsLeft = b - 1
	a9 = Fn5460(m, e, n, ae, ae, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		at = x
		au = n
		av = E
		aw = af
		goto e
	}
	y = a9
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai == 0 {
		goto f
	}
	d = ai
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aj-8) {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5433(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8128(m, d)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		d = ak
		goto L
	}
f:
	K = F
	L = o
	goto d
a:
	m.StepsLeft = b - 1
	Fn8128(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5433(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn8128(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5433(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5433(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	H = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if H == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn8128(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8128(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	switch aj {
	case 0:
	case 1:
		goto R
	default:
		goto a
	case 4:
		goto O
	case 5:
		goto Q
	case 6:
		goto P
	case 7:
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bd == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto a
	}
	if G == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8128(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	ao = -1
	switch am - 42 {
	case 0:
		I = al
		J = ao
	case 1:
		goto S
	default:
		as = -11
		goto E
	case 8:
		goto T
	}
g:
	m.StepsLeft = b - 1
	g = Fn8127(m, 44)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 5
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = ax
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ax
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bl
	aq = 0
	ar = g
	goto B
T:
	ap = 2
	I = ap
	J = ap
	goto g
S:
	I = 1
	J = ao
	goto g
U:
	m.StepsLeft = b
	return -5
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	goto D
F:
	m.StepsLeft = b
	return as
}
func Fn5514(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, Y, Z, aa, q, ab, ac, ad, c, g, D, ae, af, ag int32
	var ah, ai, aj, ak, k, al, e, am, an, E, F, G, h, i, ao, r int32
	var H, ap, I, aq, ar, as, J, at, K, au, l, av, aw, ax, ay, az int32
	var aA, s, aB, aC, aD, L, N, n, aE, aF, aG, aH, aI, aJ, aK, t int32
	var aL, u, aM, O, v, w, aN, P, Q, aO, aP, f, aQ, aR, aS, R int32
	var aT, S, aU, T, U, aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, V int32
	var a4, a5, j, o, p, a6, a7, a8, y, z, A, B, a9, ba, bb, bc int32
	var bd, be, C, bf, bg, bh int32
	d = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	g = d
	D = d
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	k = d
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	G = d
	h = g
	i = e
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	l = c
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	j = l
	o = h
	p = i
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ab
	g = ad
	D = ac
	goto f
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto h
i:
	e = D
	goto j
k:
	if e != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	if c&3 != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		j = c
		o = g
		p = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	h = E
	i = F
	goto l
m:
	r = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18001660 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if H != 0 {
		r = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, i, 18001660)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = c
		z = h
		A = i
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if h&1 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	K = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	l = au
	goto t
B:
	K = J
	goto C
u:
	aw = m.G1
	if aw == 2 {
		goto D
	}
	L = d
	N = d
	n = l
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	t = d
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	v = L
	w = N
I:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(t == P) != 0 {
		goto J
	}
	f = v
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
M:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
	S = w
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
c:
	V = 1
	a4 = m.G1
	if a4 == V {
		y = l
		z = h
		A = i
		B = V
		goto b
	}
	goto v
D:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	L = aD
	N = aC
	n = aB
	goto E
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto c
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	t = aK
	goto G
H:
	u = n + 256
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = aM | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	v = u
	w = O
	goto I
J:
	Q = 1
	m.StepsLeft = b - 1
	aO = Fn2751(m, Q, 16)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == Q {
		T = v
		U = 0
		goto d
	}
	f = aO
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672960
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn2751(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		T = f
		U = R
		goto d
	}
	S = aS
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n+276))) = f
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn2296(m, j, 16817945)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = j
		z = o
		A = p
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck, cl, c, g int32
	var e, a3, ao, a4, a5, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ap int32
	var O, A, o, cv, cw, P, cx, Q, cy, a6, R, cz, aq, p, a7, a8 int32
	var a9, ba, ar, bb, bc, bd, as, be, bf, cA, B, at, au, av, cB, i int32
	var cC, bg, cD, aw, bh, S, ax, T, cE, bi, q, cF, cG, cH, cI, cJ int32
	var j, cK, cL, cM, cN, cO, cP, cQ, ay, C, az, bj, bk, U, V, cR int32
	var cS, cT, cU, cV, cW, cX, W, cY, cZ, bl, X, Y, c0, c1, Z, c2 int32
	var bm, bn, c3, c4, D, c5, bo, aa, c6, bp, c7, bq, c8, r, c9, br int32
	var da, bs, aA, aB, db, dc, dd, aC, de, aD, aE, aF, aG, aH, df, dg int32
	var dh, di, dj, dk, k, dl, dm, dn, bt, do, bu, l, d, bv, dp, ab int32
	var bw, dq, aI, s, dr, ac, ds, dt, du, dv, dw, E, dx, dy, dz, dA int32
	var dB, ad, ae, F, bx, by, dC, dD, dE, dF, dG, dH, dI, aJ, dJ, dK int32
	var aK, bz, aL, aM, dL, bA, bB, dM, dN, G, dO, aN, dP, dQ, bC, dR int32
	var dS, dT, bD, bE, bF, bG, dU, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var bH, bI, d3, I, d4, d5, d6, d7, d8, d9, bJ, ea, eb, af, aO, ec int32
	var ed, ee, ef, eg, eh, ei, ej, bK, ek, el, bL, em, en, eo, ep, eq int32
	var er, es, bM, et, eu, ev, bN, ew, ag, ex, bO, ey, ez, eA, eB, eC int32
	var aP, eD, eE, eF, ah, aQ, bP, eG, eH, eI, eJ, eK, eL, eM, bQ, eN int32
	var eO, aR, eP, bR, eQ, eR, bS, eS, eT, eU, eV, eW, eX, eY, aS, eZ int32
	var e0, e1, bT, e2, aT, e3, aU, e4, bU, bV, bW, e5, ai, aj, ak, aV int32
	var aW, e6, al, e7, e8, e9, fa, fb, J, fc, fd, fe, ff, fg, am, an int32
	var K, bX, bY, fh, fi, fj, fk, fl, fm, fn, aX, fo, fp, aY, bZ, aZ int32
	var a0, fq, b0, b1, fr, fs, L, ft, a1, fu, fv, b2, fw, fx, fy, b3 int32
	var b4, b5, b6, fz, fA, fB, fC, fD, fE, N, fF, fG, fH, b7, fI, a2 int32
	var fJ, fK, fL, b8, b9, fM, t, u, v, w, x, y, fN, fO, fP, fQ int32
	var fR, fS, n, fT, fU, fV int32
	z = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	a3 = z
	ao = z
	a4 = z
	a5 = z
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	h = z
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	O = a3
	A = a4
	o = a5
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	au = O
	av = ao
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	S = au
	ax = av
	T = A
y:
	cE = m.G1
	bi = 0
	if base.B2i32(cE == bi)|base.B2i32(h == bi) != 0 {
		goto z
	}
	bu = ax
A:
	l = S
	d = bu
	bv = T
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	aI = c
	s = bv
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	I = aI
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	ag = g
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aT = l
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	ai = I
	aj = ag
	ak = aT
	aV = d
	aW = s
L:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	a2 = ai
N:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	b8 = ak
P:
	b9 = b8
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cf
	g = cl
	e = cg
	a3 = ch
	ao = ci
	a4 = cj
	a5 = ck
	goto q
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = y
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = o
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	m.StepsLeft = b
	return 0
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto s
t:
	cu = m.G0
	ap = cu - 16
	m.G0 = ap
	O = base.B2i32(e <= 0)
	A = ap
	o = ap
	goto u
v:
	if O != 0 {
		ai = c
		aj = g
		ak = O
		aV = ao
		aW = A
		goto L
	}
	if c&3 == 0 {
		p = c
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw == 0 {
		goto S
	}
	P = c + 1
	if P&3 == 0 {
		p = P
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		B = P
		goto c
	}
	Q = c + 2
	if Q&3 == 0 {
		p = Q
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy == 0 {
		B = Q
		goto c
	}
	a6 = 3
	R = c + a6
	if R&a6 == 0 {
		p = R
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cz == 0 {
		B = R
		goto c
	}
	aq = c + 4
	if aq&3 != 0 {
		B = aq
		goto c
	}
	p = aq
b:
	a7 = p - 5
	a8 = p - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	ba = a7 + a9
	ar = a8 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = ar
		goto T
	}
	bd = ba
	as = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cA != 0 {
		bd = bf
		as = as + be
		goto U
	}
	B = bf
c:
	at = B - c
V:
	au = at
	av = base.B2i32(at == 0)
	goto w
S:
	at = 0
	goto V
x:
	if av == 0 {
		goto W
	}
X:
	aw = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	bh = A - (aw+15)&-16
	m.G0 = bh
	l = aw
	d = bh
	bv = A
	goto B
Z:
	S = i
	ax = cD
	T = o + 12
	goto y
aa:
	cD = base.B2i32(1023 < uint32(i))
	if 1023 < uint32(i) {
		goto Z
	}
	aw = i
	goto Y
W:
	i = au
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c-1)))))
	if cC != 48 {
		goto aa
	}
	bg = i - 1
	if bg != 0 {
		i = bg
		goto ab
	}
	goto X
z:
	q = 0
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	ay = T
	C = S
	az = q
	bj = q
	bk = q
	U = q
	V = q
ad:
	cR = m.G1
	if cR == 2 {
		goto ae
	}
	W = q
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	X = bj
	Y = bk
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	Z = ay
aj:
	c2 = m.G1
	bm = 0
	if base.B2i32(c2 == bm)|base.B2i32(W == bm) != 0 {
		goto ak
	}
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	D = Z
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	aa = X
ap:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	r = aa
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	aA = U
	aB = V
at:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
	aC = D
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		t = c
		u = g
		v = S
		w = ax
		x = T
		y = 0
		goto a
	}
	bu = bt
	goto A
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 28
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = cK
	C = cQ
	az = cL
	bj = cM
	bk = cN
	U = cO
	V = cP
	goto ad
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	bt = 0
	goto e
ae:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	W = cX
	goto af
ag:
	cZ = m.G0
	bl = cZ - 16
	m.G0 = bl
	X = base.B2i32(0 <= C)
	Y = bl
	goto ah
ai:
	if X != 0 {
		D = ay
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = c1
	goto aj
ak:
	bn = 0
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16934528, bn)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = Z
		aE = X
		aF = U
		aG = V
		aH = bn
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bo
	aa = bo
	goto ap
aq:
	bp = 0
	m.StepsLeft = b - 1
	c7 = Fn2735(m, aa, bp, 32794, 1610612736, bp, 16)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c8 = m.G1
	if c8 == bq {
		aD = D
		aE = aa
		aF = U
		aG = V
		aH = bq
		goto d
	}
	r = c7
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	br = r + 12
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(da)
	bs = r + 4
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	aA = br
	aB = bs
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn2867(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aD = D
		aE = r
		aF = aA
		aG = aB
		aH = 2
		goto d
	}
	aC = dc
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
	m.G0 = Y + 16
	bt = aC
	goto e
C:
	if e != 0 {
		goto ax
	}
ay:
	ab = l + (e ^ -1)
	if ab == 0 {
		goto f
	}
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, e+d, c+e+1, ab)
f:
	bw = l + d - 1
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dq)
	aI = bw
	s = ab
	goto D
ax:
	base.MemoryCopy(m, d, c, e)
	goto ay
E:
	ac = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	ad = d
	ae = g
	F = ac
	bx = ac
	by = ac
aA:
	dC = m.G1
	if dC == 2 {
		goto aB
	}
	aJ = ac
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	aL = bx
	aM = by
aE:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(aJ == bA) != 0 {
		goto aF
	}
	G = ae
aG:
	dO = m.G1
	if dO != 0 {
		goto aH
	}
	aN = base.B2i32(F == 0)
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aJ == 1) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bI = 1
	d3 = m.G1
	if d3 == bI {
		t = aI
		u = g
		v = l
		w = d
		x = s
		y = bI
		goto a
	}
	I = bH
	goto F
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dx
	ae = dB
	F = dy
	bx = dz
	by = dA
	goto aA
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bG
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aM
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bH = 0
	goto h
aB:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aC
aD:
	dK = m.G0
	aK = dK - 16
	m.G0 = aK
	if F != 0 {
		goto aP
	}
	bz = aK + 12
aQ:
	aL = aK
	aM = bz
	goto aE
aP:
	bz = 0
	goto aQ
aF:
	bB = 0
	m.StepsLeft = b - 1
	dM = Fn1558(m, ad, -1, aM, bB, ae, 7)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bE = ae
		bF = F
		bG = bB
		goto i
	}
	G = dM
	goto aG
aH:
	aN = F
	goto aI
aJ:
	if aN != 0 {
		goto g
	}
	if G != 2 {
		goto g
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2317(m, ad)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dR = m.G1
	if dR == bC {
		bE = G
		bF = aN
		bG = bC
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = aL + 16
	if G == 2 {
		goto aR
	}
	bD = G
aS:
	bH = bD
	goto h
aR:
	bD = 1
	goto aS
G:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	af = 10
	aO = s
aU:
	ec = m.G1
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	bK = 0
aW:
	if base.B2i32(ec == 0)|base.B2i32(bK == 0) != 0 {
		goto aX
	}
	bL = af
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		t = I
		u = g
		v = l
		w = d
		x = s
		y = 2
		goto a
	}
	ag = bN
	goto H
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eb = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	af = ea
	aO = eb
	goto aU
a0:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = af
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bN = 0
	goto j
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bK = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn4183(m, af, aO)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a0
	}
	bL = ek
	goto aY
aZ:
	bN = bL
	goto j
I:
	bO = 0
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	ah = I
	aQ = ag
	bP = bO
a2:
	eG = m.G1
	if eG == 2 {
		goto a3
	}
	bQ = bO
a4:
	eN = m.G1
	if eN == 0 {
		goto a5
	}
	aR = bP
a6:
	eP = m.G1
	bR = 0
	if base.B2i32(eP == bR)|base.B2i32(bQ == bR) != 0 {
		goto a7
	}
	bS = ah
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		t = I
		u = ag
		v = l
		w = d
		x = s
		y = 3
		goto a
	}
	aT = bT
	goto J
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ah = eD
	aQ = eE
	bP = eF
	goto a2
ba:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bT = 0
	goto k
a3:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bQ = eM
	goto a4
a5:
	eO = *(*int32)(unsafe.Add(a, _consts[67]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn5145(m, aR, ah, aQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto ba
	}
	bS = eQ
	goto a8
a9:
	bT = bS
	goto k
K:
	aU = o + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if bU == bV {
		goto l
	}
	bW = bU + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, e5)
	a = m.M
	b = m.StepsLeft
l:
	b9 = aT
	goto Q
M:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto bb
	}
	am = ai
	an = aj
	K = al
	bX = al
	bY = al
bc:
	fh = m.G1
	if fh == 2 {
		goto bd
	}
	aX = al
be:
	fo = m.G1
	if fo == 0 {
		goto bf
	}
	aZ = bX
	a0 = bY
bg:
	fq = m.G1
	b0 = 0
	if base.B2i32(fq == b0)|base.B2i32(aX == b0) != 0 {
		goto bh
	}
	L = an
bi:
	ft = m.G1
	if ft != 0 {
		goto bj
	}
	a1 = base.B2i32(K == 0)
bk:
	fu = m.G1
	if fu == 0 {
		goto bl
	}
bm:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto bp
	}
m:
	fy = m.G1
	if fy == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fI = m.G1
	if fI == 1 {
		t = ai
		u = aj
		v = ak
		w = aV
		x = aW
		y = 4
		goto a
	}
	a2 = b7
	goto N
bb:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(J)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = fc
	an = fg
	K = fd
	bX = fe
	bY = ff
	goto bc
o:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b6
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	b7 = 0
	goto n
bd:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aX = fn
	goto be
bf:
	fp = m.G0
	aY = fp - 16
	m.G0 = aY
	if K != 0 {
		goto br
	}
	bZ = aY + 12
bs:
	aZ = aY
	a0 = bZ
	goto bg
br:
	bZ = 0
	goto bs
bh:
	b1 = 0
	m.StepsLeft = b - 1
	fr = Fn1558(m, am, -1, a0, b1, an, 7)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b4 = an
		b5 = K
		b6 = b1
		goto o
	}
	L = fr
	goto bi
bj:
	a1 = K
	goto bk
bl:
	if a1 != 0 {
		goto m
	}
	if L != 2 {
		goto m
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2317(m, am)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fw = m.G1
	if fw == b2 {
		b4 = L
		b5 = a1
		b6 = b2
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = aZ + 16
	if L == 2 {
		goto bt
	}
	b3 = L
bu:
	b7 = b3
	goto n
bt:
	b3 = 1
	goto bu
O:
	m.StepsLeft = b - 1
	fK = Fn5177(m, a2, 3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		t = a2
		u = aj
		v = ak
		w = aV
		x = aW
		y = 5
		goto a
	}
	b8 = fK
	goto P
R:
	m.G0 = o + 16
	m.StepsLeft = b
	return b9
}
func Fn5608(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, o, K, Y, d, aM int32
	var aN, aO, aP, aQ, aR, aS, e, aT, aU, Z, L, aa, aV, aW, z, aX int32
	var aY, N, ab, aZ, ac, a0, a1, A, ad, ae, af, a2, ag, ah, B, O int32
	var a3, ai, C, a4, a5, a6, a7, a8, k, a9, ba, bb, bc, bd, be, D int32
	var P, Q, R, S, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, T int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, l, by, bz, bA int32
	var an, bB, U, bC, c, E, ao, bD, n, bE, F, G, p, bF, ap, bG int32
	var aq, bH, bI, bJ, bK, ar, q, r, bL, as, at, V, s, t, bM, H int32
	var W, X, bN, bO, bP, au, bQ, av, bR, aw, I, bS, bT, ax, ay, az int32
	var bU, u, v, w, bV, bW, bX, aA, aB, aC, bY, bZ, b0, f, g, h int32
	var i, j, b1, b2, b3, b4, b5, b6, J, b7, b8, b9 int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	o = l0
	K = x
	Y = x
	d = x
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = x
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = Y
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	B = K
	O = z
k:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(e == ai) != 0 {
		goto l
	}
	U = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	c = U
	E = B
	ao = O
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	G = E
	p = n
s:
	bF = m.G1
	if p != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	q = G
	r = p
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	V = q
	s = r
	t = d
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	X = V
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	au = X
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	I = au
K:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ax = I
	ay = s
	az = t
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	u = ax
	v = ay
	w = az
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	aA = u
	aB = v
	aC = w
S:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = aI
	K = aL
	Y = aJ
	d = aK
	goto e
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	aU = m.G0
	Z = 16
	L = aU - Z
	m.G0 = L
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn6862(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Z
	z = base.B2i32(aW != 0)
	goto i
j:
	if z != 0 {
		c = o
		E = K
		ao = z
		goto o
	}
	aY = m.G0
	N = aY - 16
	m.G0 = N
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn6879(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto W
	}
	A = 0
X:
	m.G0 = N + 16
	ad = 0
	ae = base.B2i32(A&1 == ad)
	if ae == ad {
		goto Y
	}
	m.StepsLeft = b - 1
	a2 = Fn6218(m, A)
	a = m.M
	b = m.StepsLeft
	ag = ae
	ah = a2
Z:
	B = ah
	O = ag
	goto k
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	A = a1
	goto X
Y:
	af = A << 8
	ag = af
	ah = af | 14
	goto Z
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto aa
	}
	D = o
	P = B
	Q = C
	R = C
	S = 3363
	aj = C
ab:
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	ak = C
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	T = aj
af:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto ag
	}
	am = D
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		f = o
		g = B
		h = O
		i = d
		j = 0
		goto a
	}
	U = an
	goto m
aa:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = a9
	P = ba
	Q = bb
	R = bc
	S = bd
	aj = be
	goto ab
aj:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	bn = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn2118(m, D, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	am = bp
	goto ah
ai:
	an = am
	goto c
n:
	m.StepsLeft = b
	return U
p:
	n = ao
	goto q
r:
	if n != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	if c&3 != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		u = F
		v = n
		w = d
		goto b
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto s
t:
	ap = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
al:
	goto w
ak:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		f = c
		g = G
		h = p
		i = d
		j = aq
		goto a
	}
	goto al
x:
	m.StepsLeft = b - 1
	Fn5579(m, c, 3366, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = G
		h = p
		i = d
		j = 2
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	r = base.B2i32(33554431 < uint32(ar))
	goto A
B:
	if r != 0 {
		ax = q
		ay = r
		az = d
		goto N
	}
	if q&31 != 12 {
		aA = q
		aB = r
		aC = d
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	V = at
	s = at
	t = as
	goto C
D:
	H = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18001916 {
		au = H
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if W != 0 {
		H = W
		goto am
	}
	X = W
	goto E
F:
	m.StepsLeft = b - 1
	Fn2295(m, s, 18001916)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		f = c
		g = X
		h = s
		i = t
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = c + 20
	if t&1 != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR
ao:
	I = aw
	goto K
an:
	aw = av
	goto ao
L:
	m.StepsLeft = b - 1
	Fn5781(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = c
		g = I
		h = s
		i = t
		j = 4
		goto a
	}
	goto M
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = c
		g = u
		h = v
		i = w
		j = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16793422)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = aA
		h = aB
		i = aC
		j = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5620(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, o, K, Y, d, aM int32
	var aN, aO, aP, aQ, aR, aS, e, aT, aU, Z, L, aa, aV, aW, z, aX int32
	var aY, N, ab, aZ, ac, a0, a1, A, ad, ae, af, a2, ag, ah, B, O int32
	var a3, ai, C, a4, a5, a6, a7, a8, k, a9, ba, bb, bc, bd, be, D int32
	var P, Q, R, S, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, T int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, l, by, bz, bA int32
	var an, bB, U, bC, c, E, ao, bD, n, bE, F, G, p, bF, ap, bG int32
	var aq, bH, bI, bJ, bK, ar, q, r, bL, as, at, V, s, t, bM, H int32
	var W, X, bN, bO, bP, au, bQ, av, bR, aw, I, bS, bT, ax, ay, az int32
	var bU, u, v, w, bV, bW, bX, aA, aB, aC, bY, bZ, b0, f, g, h int32
	var i, j, b1, b2, b3, b4, b5, b6, J, b7, b8, b9 int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	o = l0
	K = x
	Y = x
	d = x
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = x
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = Y
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	B = K
	O = z
k:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(e == ai) != 0 {
		goto l
	}
	U = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	c = U
	E = B
	ao = O
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	G = E
	p = n
s:
	bF = m.G1
	if p != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	q = G
	r = p
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	V = q
	s = r
	t = d
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	X = V
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	au = X
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	I = au
K:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ax = I
	ay = s
	az = t
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	u = ax
	v = ay
	w = az
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	aA = u
	aB = v
	aC = w
S:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = aI
	K = aL
	Y = aJ
	d = aK
	goto e
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	aU = m.G0
	Z = 16
	L = aU - Z
	m.G0 = L
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn6862(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Z
	z = base.B2i32(aW != 0)
	goto i
j:
	if z != 0 {
		c = o
		E = K
		ao = z
		goto o
	}
	aY = m.G0
	N = aY - 16
	m.G0 = N
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn6879(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto W
	}
	A = 0
X:
	m.G0 = N + 16
	ad = 0
	ae = base.B2i32(A&1 == ad)
	if ae == ad {
		goto Y
	}
	m.StepsLeft = b - 1
	a2 = Fn6218(m, A)
	a = m.M
	b = m.StepsLeft
	ag = ae
	ah = a2
Z:
	B = ah
	O = ag
	goto k
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	A = a1
	goto X
Y:
	af = A << 8
	ag = af
	ah = af | 14
	goto Z
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto aa
	}
	D = o
	P = B
	Q = C
	R = C
	S = 3363
	aj = C
ab:
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	ak = C
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	T = aj
af:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto ag
	}
	am = D
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		f = o
		g = B
		h = O
		i = d
		j = 0
		goto a
	}
	U = an
	goto m
aa:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = a9
	P = ba
	Q = bb
	R = bc
	S = bd
	aj = be
	goto ab
aj:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	bn = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn2118(m, D, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	am = bp
	goto ah
ai:
	an = am
	goto c
n:
	m.StepsLeft = b
	return U
p:
	n = ao
	goto q
r:
	if n != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	if c&3 != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		u = F
		v = n
		w = d
		goto b
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto s
t:
	ap = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
al:
	goto w
ak:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		f = c
		g = G
		h = p
		i = d
		j = aq
		goto a
	}
	goto al
x:
	m.StepsLeft = b - 1
	Fn5579(m, c, 3373, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = G
		h = p
		i = d
		j = 2
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	r = base.B2i32(33554431 < uint32(ar))
	goto A
B:
	if r != 0 {
		ax = q
		ay = r
		az = d
		goto N
	}
	if q&31 != 12 {
		aA = q
		aB = r
		aC = d
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	V = at
	s = at
	t = as
	goto C
D:
	H = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18001916 {
		au = H
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if W != 0 {
		H = W
		goto am
	}
	X = W
	goto E
F:
	m.StepsLeft = b - 1
	Fn2295(m, s, 18001916)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		f = c
		g = X
		h = s
		i = t
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = c + 20
	if t&1 != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR
ao:
	I = aw
	goto K
an:
	aw = av
	goto ao
L:
	m.StepsLeft = b - 1
	Fn5781(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = c
		g = I
		h = s
		i = t
		j = 4
		goto a
	}
	goto M
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = c
		g = u
		h = v
		i = w
		j = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16793422)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = aA
		h = aB
		i = aC
		j = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aD, aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, aN, c, f, ab int32
	var v, ac, w, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, N, n, A int32
	var aX, aY, ad, ae, B, O, g, aZ, C, P, Q, a0, af, a1, a2, ag int32
	var a3, ah, a4, R, a5, D, h, a6, ai, x, E, a7, aj, S, a8, ak int32
	var T, al, a9, ba, am, bb, U, V, bc, an, bd, be, bf, bg, bh, bi int32
	var bj, d, bk, bl, bm, bn, bo, bp, bq, W, br, ao, F, bs, bt, ap int32
	var aq, X, y, ar, bu, as, Y, at, bv, au, bw, bx, by, av, bz, bA int32
	var Z, bB, j, bC, bD, aw, bE, ax, bF, ay, az, bG, bH, bI, bJ, bK int32
	var aA, bL, bM, bN, bO, bP, aa, aB, bQ, aC, e, k, bR, bS, bT, z int32
	var bU, bV, bW, bX, bY, G, bZ, b0, b1, H, b2, I, J, K, L, b3 int32
	var b4, b5, o, p, q, r, s, b6, b7, b8, b9, ca, cb, t, cc, cd int32
	var ce int32
	_ = b0
	u = 0
	aD = m.G1
	if aD == 2 {
		goto m
	}
	c = l0
	f = l1
	ab = u
	v = u
	ac = u
	w = u
n:
	aO = m.G1
	if aO == 2 {
		goto o
	}
	i = u
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	n = ab
	A = ac
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	B = n
	O = v
	g = w
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	Q = O
v:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(i == af) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ag = Q
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	D = B
	h = ag
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	V = D
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aC = c
F:
	e = aC
	k = V
b:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	z = k
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
J:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	bX = m.G1
	if bX == 0 {
		H = e
		goto f
	}
M:
	bY = m.G1
	if bY != 0 {
		goto N
	}
	G = A + 12
O:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	H = G
f:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	I = H
	J = z
	K = h
	L = g
g:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aI
	f = aN
	ab = aJ
	v = aK
	ac = aL
	w = aM
	goto n
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	m.StepsLeft = b
	return 0
o:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto p
q:
	aW = m.G0
	N = aW - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	n = base.B2i32(f == 0)
	A = N
	goto r
s:
	if n != 0 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	if f&3 != 0 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY&31 != 12 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ae = ad & -2
	B = ae
	O = ae
	g = ad
	goto t
u:
	C = O
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18001916 {
		ag = C
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if P != 0 {
		C = P
		goto V
	}
	Q = P
	goto v
w:
	m.StepsLeft = b - 1
	Fn2295(m, B, 18001916)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		o = c
		p = B
		q = Q
		r = g
		s = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ah = f + 20
	if g&1 == 0 {
		goto W
	}
	R = ah
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	D = base.B2i32(a5 == 18001980)
	h = R
	goto B
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = a4
	goto X
C:
	if D != 0 {
		e = c
		k = D
		goto b
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	x = c + 4
c:
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if E == 0 {
		goto Y
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if a7&8220 != 0 {
		goto Z
	}
	ak = E
aa:
	T = ak
ab:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = base.B2i32(T != al)
	if T != al {
		e = c
		k = a9
		goto b
	}
	ba = base.B2i32(c == 0)
	if c == 0 {
		e = c
		k = ba
		goto b
	}
	am = c & 3
	if am != 0 {
		e = c
		k = am
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	U = bb & 8
	if U != 0 {
		e = c
		k = U
		goto b
	}
	V = U
	goto D
k:
	switch c {
	case 0:
		x = 18650180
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
	ai = 18651740
af:
	x = ai
	goto c
ad:
	x = 18650176
	goto c
ac:
	x = 18650172
	goto c
ae:
	ai = 18650108
	goto af
Y:
	T = 0
	goto ab
Z:
	aj = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if a8&8220 != 0 {
		aj = S
		goto ag
	}
	ak = S
	goto aa
E:
	an = 0
	bd = m.G1
	if bd == 2 {
		goto ah
	}
	d = c
ai:
	bk = m.G1
	if bk == 2 {
		goto aj
	}
	W = an
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	F = an
am:
	bs = m.G1
	if bs == 0 {
		goto an
	}
ao:
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(W == av) != 0 {
		goto ap
	}
	Z = d
aq:
	bB = m.G1
	if bB == 0 {
		goto ar
	}
	j = Z
d:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto as
	}
	ax = j
at:
	bF = m.G1
	if bF == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = 1
	bQ = m.G1
	if bQ == aB {
		o = c
		p = V
		q = h
		r = g
		s = aB
		goto a
	}
	aC = aa
	goto F
ah:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	d = bj
	goto ai
l:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = az
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + aA
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ay
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aA
	aa = 0
	goto h
aj:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	W = bq
	goto ak
al:
	ao = 0
	F = base.B2i32(d == ao) | base.B2i32(d&3 != ao)
	goto am
an:
	if F == 0 {
		goto av
	}
	ap = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(ap)%32)&43 != 0 {
		goto aw
	}
	aq = 0
ax:
	if aq != 0 {
		goto e
	}
	X = d&1 | 20
ay:
	if uint32(X) < 4 {
		goto i
	}
	if X == 26 {
		goto az
	}
	if F != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y&31 != 26 {
		goto e
	}
	if Y&127002 == 53274 {
		goto e
	}
	if Y&131072 != 0 {
		goto aA
	}
	at = 1610612736
aB:
	au = at
aC:
	if au&67633151 != 0 {
		j = d
		goto d
	}
i:
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if bw != bx {
		j = d
		goto d
	}
	goto ao
aD:
	if y&131072 != 0 {
		j = d
		goto d
	}
	goto i
e:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = bv
	goto aC
av:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	X = bt & 31
	goto ay
aw:
	aq = base.B2i32(uint32(ap) <= 5)
	goto ax
az:
	if F != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&127007 == 53274 {
		goto aD
	}
	if y&31 != 26 {
		goto j
	}
	if y&127002 == 53274 {
		goto j
	}
	if y&131072 != 0 {
		goto aE
	}
	ar = 1610612736
aF:
	as = ar
aG:
	if as&67633151 == 0 {
		goto i
	}
	j = d
	goto d
j:
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = bu
	goto aG
aE:
	ar = 1879048193
	goto aF
aA:
	at = 1879048193
	goto aB
ap:
	m.StepsLeft = b - 1
	bz = Fn5800(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ay = d
		az = 0
		goto l
	}
	Z = bz
	goto aq
ar:
	aa = Z
	goto h
as:
	m.StepsLeft = b - 1
	bD = Fn5846(m, j)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bE = m.G1
	if bE == aw {
		ay = j
		az = aw
		goto l
	}
	ax = bD
	goto at
au:
	aa = ax
	goto h
G:
	m.StepsLeft = b - 1
	bS = Fn5774(m, h, e)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = e
		p = k
		q = h
		r = g
		s = 2
		goto a
	}
	z = bS
	goto H
I:
	if z != 0 {
		goto M
	}
	if e == 0 {
		H = e
		goto f
	}
	if e&3 != 0 {
		H = e
		goto f
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn2743(m, f, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = e
		p = z
		q = h
		r = g
		s = 3
		goto a
	}
	goto L
N:
	G = e
	goto O
P:
	m.StepsLeft = b - 1
	b0 = Fn5776(m, h, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		o = G
		p = z
		q = h
		r = g
		s = 4
		goto a
	}
	goto Q
R:
	m.G0 = A + 16
	m.StepsLeft = b
	return 0
S:
	m.StepsLeft = b - 1
	Fn2296(m, f, 16793422)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = I
		p = J
		q = K
		r = L
		s = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5852(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, c, b int32
	var B, C, D, E, F, az, aA, aB, aC, aD, aE, aF, q, aG, aH, G int32
	var H, aI, I, aJ, aK, J, aL, aM, K, aN, L, N, r, O, s, i int32
	var t, j, aO, P, Q, u, k, aP, R, v, aQ, S, aR, aS, l, aT int32
	var T, U, aU, aV, w, aW, aX, V, W, h, x, aY, y, z, aZ, X int32
	var Y, n, o, a0, Z, a1, a2, aa, a3, ab, p, a4, ac, ad, a5, a6 int32
	var A, a7, a8, ae, af, ag, ah, a9, ba, bb, ai, aj, ak, al, am, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk int32
	e = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	b = l1
	B = e
	C = e
	D = e
	E = e
	F = e
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	q = e
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	r = B
	O = e
	s = C
	i = D
	t = E
	j = F
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	u = r
	k = t
m:
	aP = m.G1
	if k != 0 {
		goto n
	}
	R = 1
o:
	v = 0
	aQ = m.G1
	if base.B2i32(aQ == v)|base.B2i32(q == v) != 0 {
		goto p
	}
	S = v
q:
	if S != 0 {
		goto r
	}
	l = u
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	V = l
	W = k
u:
	h = V
	x = W
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	y = x
	z = j
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	n = h
	o = i
z:
	a0 = m.G1
	if o != 0 {
		goto A
	}
	Z = 1
B:
	if Z != 0 {
		goto C
	}
	p = n
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	ae = p
	af = o
F:
	ag = ae
	ah = af
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
a:
	m.StepsLeft = d
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = as
	b = at
	B = au
	C = ay
	D = av
	E = aw
	F = ax
	goto g
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = am
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = d
	return
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto i
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aH != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G&8192 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&530432 != 4096 {
		goto a
	}
	if G&262144 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aI != b {
		goto a
	}
	I = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(c+I)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+I)))
	if aJ != aK {
		goto a
	}
	J = 12
	aL = *(*int32)(unsafe.Add(a, uint32(c+J)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+J)))
	if aL != aM {
		goto a
	}
	K = H & -530433
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	r = K
	O = base.B2i32(uint32(N&532676608) < 12582912)
	s = aN
	i = L
	t = L
	j = N
	goto k
l:
	if O != 0 {
		h = r
		x = t
		goto v
	}
	P = 127
	Q = int32(uint32(j)>>22) & P
	u = Q
	k = base.B2i32(Q != P)
	goto m
n:
	R = aP
	goto o
p:
	S = R
	goto q
r:
	m.StepsLeft = d - 1
	aR = Fn1843(m, b)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ai = u
		aj = i
		ak = k
		al = j
		am = 0
		goto b
	}
	l = aR
	goto s
t:
	T = 0
	if l < T {
		w = T
		goto c
	}
	U = l & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
	if aU <= U {
		w = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[21])))
	w = aV
c:
	aW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aX
	W = aW
	goto u
w:
	y = s + x
	z = base.B2i32(uint32(h&532676608) < 12582912)
	goto x
y:
	if z != 0 {
		ag = h
		ah = i
		goto G
	}
	X = 127
	Y = int32(uint32(h)>>22) & X
	n = Y
	o = base.B2i32(Y != X)
	goto z
A:
	Z = a0
	goto B
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	ab = n
J:
	p = ab
	goto D
I:
	m.StepsLeft = d - 1
	a2 = Fn1843(m, c)
	a = m.M
	d = m.StepsLeft
	aa = 1
	a3 = m.G1
	if a3 == aa {
		ai = n
		aj = o
		ak = y
		al = z
		am = aa
		goto b
	}
	ab = a2
	goto J
E:
	ac = 0
	if p < ac {
		A = ac
		goto d
	}
	ad = p & 16777215
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a5 <= ad {
		A = 0
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[21])))
	A = a6
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = a8
	af = a7
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = y - ah
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba&1073741824 | ag
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb & -1073754113
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto a
}
func Fn6077(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, d, o int32
	var ac, p, ad, j, k, aO, aP, aQ, aR, aS, aT, aU, l, aV, ae, af int32
	var ag, q, aW, O, aX, aY, ah, D, aZ, P, ai, a0, a1, Q, aj, a2 int32
	var a3, R, ak, a4, a5, al, E, a6, S, T, g, U, n, a7, am, a8 int32
	var a9, r, ba, an, bb, bc, ao, bd, h, be, ap, s, F, t, bf, bg int32
	var bh, G, bi, bj, bk, u, c, aq, ar, V, bl, bm, as, at, H, I int32
	var bn, au, bo, bp, bq, av, J, br, aw, ax, bs, bt, W, ay, bu, K int32
	var v, L, X, Y, bv, bw, bx, N, by, bz, bA, az, aA, bB, bC, Z int32
	var aB, aa, ab, bD, bE, w, x, y, z, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	e = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	d = l0
	o = e
	ac = e
	p = e
	ad = e
	j = e
	k = e
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	l = e
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	g = d
	U = ac
	n = ad
n:
	a7 = m.G1
	am = 0
	if base.B2i32(a7 == am)|base.B2i32(l == am) != 0 {
		goto o
	}
	r = U
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	c = g
	aq = o
	ar = r
	V = p
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	H = aq
	I = ar
v:
	bn = m.G1
	if I != 0 {
		goto w
	}
	au = 1
x:
	if au != 0 {
		goto y
	}
	J = H
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	K = J
	v = I
	L = V
	X = j
	Y = k
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	N = K
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	aB = c
F:
	aa = aB
	ab = N
c:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = aH
	o = aN
	ac = aI
	p = aJ
	ad = aK
	j = aL
	k = aM
	goto j
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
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
	l = aU
	goto l
m:
	ae = m.G0
	af = 16
	ag = ae - af
	m.G0 = ag
	q = 0
	aW = m.G0
	O = aW - af
	if d == q {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 20 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	T = aY
d:
	g = T
	U = ae
	n = ag
	goto n
b:
	if 44799 < uint32(d) {
		goto H
	}
	ah = 8
I:
	D = int32(uint32(d) >> (uint(ah) % 32))
	if D == 0 {
		S = q
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	ai = P + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if a0&1 == 0 {
		goto J
	}
	Q = ai
K:
	aj = int32(uint32(D) >> 9)
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(a2) <= uint32(aj) {
		E = q
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = *(*int32)(unsafe.Add(a, uint32(a3+aj<<2)))
	if R == 0 {
		E = q
		goto f
	}
	ak = R + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if a4&1 != 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a5
M:
	E = al + D&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = O + 12
	if E == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	S = a6
e:
	T = S
	goto d
H:
	ah = 12
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	Q = a1
	goto K
L:
	al = ak
	goto M
N:
	T = 0
	goto d
o:
	m.StepsLeft = b - 1
	a8 = Fn5946(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = g
		x = o
		y = U
		z = p
		A = j
		B = k
		C = 0
		goto a
	}
	r = a8
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
	h = r
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	s = g
	F = o
	t = p
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	G = F
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	c = s
	aq = G
	ar = h
	V = t
	goto t
O:
	m.StepsLeft = b - 1
	bc = Fn5934(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		w = g
		x = o
		y = r
		z = p
		A = j
		B = k
		C = ao
		goto a
	}
	h = bc
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h+12)))
	s = h + 16
	F = ap + 1
	t = ap
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn5802(m, h, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		w = s
		x = F
		y = h
		z = t
		A = j
		B = k
		C = 2
		goto a
	}
	G = bg
	goto T
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bj&32 != 0 {
		goto V
	}
	u = s
W:
	if t == 0 {
		aa = u
		ab = G
		goto c
	}
	base.MemoryCopy(m, u+1, u, t)
	aa = u
	ab = G
	goto c
V:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	u = bk
	goto W
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	H = at
	I = base.B2i32(at != as)
	goto v
w:
	au = bn
	goto x
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
	av = H
Y:
	J = av
	goto z
X:
	m.StepsLeft = b - 1
	bp = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		w = c
		x = H
		y = I
		z = V
		A = j
		B = k
		C = 3
		goto a
	}
	av = bp
	goto Y
A:
	aw = 0
	if J < aw {
		W = aw
		goto g
	}
	ax = J & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[21])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	K = W
	v = ay
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn5801(m, X, 0, Y, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		w = c
		x = K
		y = v
		z = L
		A = X
		B = Y
		C = 4
		goto a
	}
	N = bw
	goto D
E:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto Z
	}
	az = L
aa:
	aA = N + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bB&32 != 0 {
		goto ab
	}
	Z = aA
ac:
	if v == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, Z+1, az, v)
h:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	aB = Z
	goto F
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	az = bA
	goto aa
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = bC
	goto ac
G:
	bE = 58
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bE)
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, c, e int32
	var E, ai, aj, aw, h, bi, k, bj, bk, bl, bm, bn, bo, bp, l, bq int32
	var ax, F, br, bs, bt, bu, bv, G, bw, bx, by, bz, f, n, s, ay int32
	var bA, bB, bC, bD, bE, bF, bG, ak, bH, o, bI, bJ, az, aA, aB, H int32
	var I, bK, al, aC, bL, aD, bM, bN, bO, aE, bP, aF, J, K, bQ, bR int32
	var am, bS, aG, bT, bU, aH, aI, aJ, aK, bV, bW, bX, bY, bZ, b0, L int32
	var b1, b2, b3, aL, b4, d, b5, aM, p, N, b6, q, b7, aN, an, aO int32
	var b8, b9, ca, O, P, Q, R, t, i, cb, cc, aP, cd, S, ce, aQ int32
	var aR, aS, T, U, aT, u, aU, cf, V, ao, cg, ch, aV, ci, W, X int32
	var Y, Z, cj, ck, cl, aa, cm, aW, aX, ab, ac, ad, ae, af, v, ag int32
	var cn, ah, ap, aq, ar, as, at, au, co, aY, cp, cq, aZ, a0, a1, a2 int32
	var a3, a4, a5, cr, cs, av, ct, cu, cv, w, x, y, z, A, B, C int32
	var D, cw, cx, cy, cz, cA, cB, j, cC, cD, cE int32
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	c = l0
	e = l1
	E = l2
	ai = r
	aj = r
	aw = r
	h = r
g:
	bi = m.G1
	if bi != 0 {
		goto h
	}
	k = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = r
k:
	bq = m.G1
	ax = 0
	if base.B2i32(bq == ax)|base.B2i32(l == ax) != 0 {
		goto l
	}
	d = aj
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	p = E
	N = ai
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	O = c
	P = e
	Q = p
	R = N
	t = k
	i = h
q:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	S = P
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	aR = S
	aS = Q
	T = R
u:
	U = O
	aT = aR
	u = aS
	aU = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto w
	}
	W = U
	X = aT
	Y = u
	Z = aU
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = X
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	aX = aa
B:
	ab = W
	ac = aX
	ad = Y
	ae = T
	af = Z
	v = t
	ag = i
b:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ah = ab
	ap = ac
	aq = ad
	ar = ae
	as = af
	at = v
	au = ag
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aZ = ah
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	av = aZ
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bb
	e = bh
	E = bc
	ai = bd
	aj = be
	aw = bf
	h = bg
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
	m.StepsLeft = b
	return 0
h:
	k = aw
	goto i
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	F = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	f = E
	n = 18010064
	s = F
	ay = F
O:
	bA = m.G1
	if bA == 2 {
		goto P
	}
	ak = F
Q:
	bH = m.G1
	if bH != 0 {
		goto R
	}
	o = base.B2i32(f == 0)
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aB = F
	H = s
	I = o
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
W:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(ak == aD) != 0 {
		goto X
	}
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	J = H
	K = I
c:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	am = n
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(ak == 1) != 0 {
		goto ae
	}
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		w = c
		x = e
		y = E
		z = ai
		A = aj
		B = k
		C = h
		D = 0
		goto a
	}
	d = aL
	goto m
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = bw
	n = bx
	s = bz
	ay = by
	goto O
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aL = 0
	goto d
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = bG
	goto Q
R:
	o = ay
	goto S
T:
	if o != 0 {
		J = s
		K = o
		goto c
	}
	if f&3 != 0 {
		J = s
		K = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&31 != 12 {
		J = s
		K = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aA = az & -2
	aB = aA
	H = az
	I = aA
	goto U
V:
	al = aB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == al {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aC != 0 {
		al = aC
		goto ah
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2295(m, I, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aH = n
		aI = H
		aJ = I
		aK = 0
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aE = f + 20
	if H&1 != 0 {
		goto ai
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bP
aj:
	aL = aF
	goto d
ai:
	aF = aE
	goto aj
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	am = bR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2296(m, f, am)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bT = m.G1
	if bT == aG {
		aH = am
		aI = J
		aJ = K
		aK = aG
		goto e
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	p = aM
	N = base.B2i32(aM == 0)
	goto o
p:
	if N != 0 {
		ab = c
		ac = e
		ad = p
		ae = N
		af = d
		v = k
		ag = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&8192 != 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aN = b7
al:
	if aN == 0 {
		ab = c
		ac = e
		ad = p
		ae = q
		af = d
		v = k
		ag = h
		goto b
	}
	an = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		ah = c
		ap = e
		aq = an
		ar = q
		as = d
		at = k
		au = h
		goto D
	}
	aO = 6
	b8 = base.B2i32(c == 0)
	if c == 0 {
		ab = b8
		ac = e
		ad = an
		ae = q
		af = d
		v = aO
		ag = h
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = *(*int32)(unsafe.Add(a, _consts[68]))
	O = 0
	P = ca
	Q = an
	R = q
	t = aO
	i = b9
	goto q
ak:
	aN = int32(uint32(q)>>15) & 127
	goto al
r:
	m.StepsLeft = b - 1
	cc = Fn4349(m, i, P)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cd = m.G1
	if cd == aP {
		w = O
		x = P
		y = Q
		z = R
		A = d
		B = t
		C = i
		D = aP
		goto a
	}
	S = cc
	goto s
t:
	aQ = base.B2i32(S == 0)
	if S == 0 {
		aZ = O
		a0 = aQ
		a1 = Q
		a2 = R
		a3 = d
		a4 = t
		a5 = i
		goto H
	}
	aR = aQ
	aS = 0
	T = d + 180
	goto u
w:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if ao&8192 == 0 {
		goto am
	}
	if uint32(int32(uint32(ao)>>15)&127) <= uint32(u) {
		goto an
	}
	aV = V + 12
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(U+aV)))
	W = U + 4
	X = ci
	Y = u + 1
	Z = ao
	goto x
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aV = ch
	goto ao
am:
	cg = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if u < cg {
		goto ap
	}
	m.StepsLeft = b
	return 0
an:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	ck = Fn4349(m, X, i)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		w = W
		x = X
		y = Y
		z = T
		A = Z
		B = t
		C = i
		D = 2
		goto a
	}
	aa = ck
	goto z
A:
	aW = base.B2i32(aa == 0)
	if aa == 0 {
		U = W
		aT = aW
		u = Y
		aU = Z
		goto v
	}
	aX = aW
	goto B
C:
	m.StepsLeft = b
	return v
E:
	aY = 1
	m.StepsLeft = b - 1
	Fn6875(m, ah, 0, aY)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aY {
		w = ah
		x = ap
		y = aq
		z = ar
		A = as
		B = at
		C = au
		D = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	av = cs
	goto J
K:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16854531, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		w = av
		x = a0
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6500(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var L, a5, a6, a7, a8, a9, N, ba, bb, bc, b, am, y, bd, be, bf int32
	var bg, bh, bi, bj, o, bk, O, bl, bm, P, an, p, ao, ap, Q, R int32
	var bn, aq, S, bo, bp, bq, br, bs, z, bt, bu, bv, bw, A, T, U int32
	var V, bx, by, bz, bA, bB, bC, bD, bE, ar, as, bF, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, B, bO, bP, bQ, au, bR, c, bS, av, W, bT int32
	var X, bU, bV, bW, bX, bY, C, bZ, b0, b1, b2, Y, D, aw, ax, b3 int32
	var b4, b5, b6, b7, b8, b9, ay, ca, cb, Z, az, aa, ab, cc, aA, aB int32
	var cd, ce, aC, cf, cg, ch, ci, cj, ck, cl, E, cm, cn, co, aD, aE int32
	var cp, g, cq, cr, q, F, cs, ac, ct, cu, cv, cw, cx, aF, cy, cz int32
	var d, aG, cA, cB, cC, cD, cE, cF, cG, aH, cH, ad, cI, cJ, aI, f int32
	var aJ, cK, aK, cL, cM, cN, cO, aL, aM, cP, cQ, cR, aN, cS, cT, aO int32
	var cU, cV, cW, aP, h, cX, cY, cZ, c0, c1, c2, c3, aQ, c4, c5, c6 int32
	var aR, c7, ae, c8, r, af, G, c9, aS, da, db, dc, dd, de, aT, df int32
	var dg, i, aU, dh, di, dj, dk, dl, dm, dn, aV, do, dp, ag, dq, aW int32
	var ah, dr, ds, k, dt, aX, du, aY, H, dv, dw, dx, dy, dz, dA, aZ int32
	var dB, dC, dD, s, dE, I, dF, J, t, K, dG, j, l, n, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, ai, dP, dQ, dR, dS, dT, dU, dV, dW, a0 int32
	var dX, dY, dZ, d0, d1, a1, d2, d3, aj, ak, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, a2, ec, ed, ee, ef, eg, eh, ei, ej, a3, ek, el, em, en int32
	var eo, ep, eq, er, es, et, a4, eu, ev, ew, ex, ey, ez, eA, u, v int32
	var w, x, eB, eC, eD, eE, eF, eG, al, eH, eI, eJ int32
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto q
	}
	b = l0
	am = L
	y = L
r:
	bd = m.G1
	if bd == 2 {
		goto s
	}
	o = L
t:
	bk = m.G1
	if bk != 0 {
		goto u
	}
	O = base.B2i32(b == 0)
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	Q = O
	R = y
x:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(o == aq) != 0 {
		goto y
	}
	c = Q
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	W = R
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	g = W
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	q = c
	F = g
h:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	ae = b
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	r = ae
	af = q
	G = F
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	I = af
K:
	dF = m.G1
	if base.B2i32(dF == 0)&base.B2i32(I == 2) != 0 {
		j = r
		l = I
		n = G
		goto b
	}
	J = r
	t = I
	K = G
e:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	j = J
	l = t
	n = K
b:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = ba
	am = bc
	y = bb
	goto r
c:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = x
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = w
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	m.StepsLeft = e
	return 0
s:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	o = bj
	goto t
u:
	O = am
	goto v
w:
	if O != 0 {
		goto i
	}
	if b&3 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bm & 31
P:
	p = an - 5
	switch p {
	case 0, 12:
		j = b
		l = b
		n = p
		goto b
	default:
		ao = b
		ap = p
	case 5, 16:
		J = b
		t = b
		K = p
		goto e
	case 10:
		q = b
		F = p
		goto h
	}
Q:
	Q = ao
	R = ap
	goto x
i:
	P = base.I32_rotl(b, int32(31))
	switch P {
	case 0, 3, 5:
		ao = P
		ap = y
		goto Q
	case 1:
		j = b
		l = P
		n = y
		goto b
	default:
	}
	an = b&1 | 20
	goto P
y:
	S = 0
	bo = m.G1
	if bo == 2 {
		goto R
	}
	A = b
	T = 3521
	U = S
	V = S
S:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto T
	}
	ar = S
U:
	if base.B2i32(bx == 0)|base.B2i32(ar == 0) != 0 {
		goto V
	}
	at = A
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bR = m.G1
	if bR == 1 {
		u = b
		v = Q
		w = R
		x = 0
		goto c
	}
	c = au
	goto z
R:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bt
	T = bu
	U = bv
	V = bw
	goto S
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	au = 0
	goto j
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = bE
	goto U
V:
	as = 0
	m.StepsLeft = e - 1
	bF = Fn6911(m, A, T, U, V, 10, as)
	a = m.M
	e = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Y
	}
	at = bF
	goto W
X:
	au = at
	goto j
A:
	av = base.B2i32(c == 10)
	if c == 10 {
		r = b
		af = c
		G = av
		goto I
	}
	W = av
	goto B
C:
	X = 0
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	Y = b
	D = 3345
	aw = X
	ax = X
aa:
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	ay = X
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	aa = aw
	ab = ax
ae:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
	aC = D
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = 1
	cp = m.G1
	if cp == aE {
		u = b
		v = c
		w = W
		x = aE
		goto c
	}
	g = aD
	goto D
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Y = bZ
	D = b0
	aw = b2
	ax = b1
	goto aa
ai:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aD = 0
	goto k
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ay = b9
	goto ac
ad:
	cb = m.G0
	Z = cb - 16
	m.G0 = Z
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	aa = az
	ab = Z
	goto ae
af:
	aB = 0
	m.StepsLeft = e - 1
	cd = Fn6909(m, aa, Y, D, aB)
	a = m.M
	e = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ai
	}
	aC = cd
	goto ag
ah:
	m.G0 = ab + 16
	aD = aC
	goto k
E:
	if g == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&1 != 0 {
		J = b
		t = c
		K = g
		goto e
	}
	if c == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&2 != 0 {
		j = b
		l = c
		n = g
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cr&31 - 10 {
	case 0:
		J = b
		t = c
		K = g
		goto e
	default:
		j = b
		l = c
		n = g
		goto b
	case 5:
		q = c
		F = g
		goto h
	}
F:
	ac = 0
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	d = q
	aG = ac
ak:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	aH = ac
am:
	cH = m.G1
	if cH != 0 {
		goto an
	}
	ad = base.B2i32(d == 0)
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	f = ad
	aJ = ac
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	cR = m.G1
	aN = 0
	if base.B2i32(cR == aN)|base.B2i32(aH == aN) != 0 {
		goto at
	}
	aO = f
au:
	cU = m.G1
	if aO|cU == 0 {
		h = d
		goto a
	}
l:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	aP = d
aw:
	h = aP
a:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c7 = m.G1
	if c7 == 1 {
		u = b
		v = q
		w = F
		x = 2
		goto c
	}
	ae = aR
	goto G
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d = cy
	aG = cz
	goto ak
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aR = 0
	goto m
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto am
an:
	ad = aG
	goto ao
ap:
	if ad != 0 {
		h = d
		goto a
	}
	if d&3 != 0 {
		h = d
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ&31 != 15 {
		h = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	f = aI
	aJ = aI & 1
	goto aq
ar:
	if aJ != 0 {
		goto n
	}
	aK = f & 2
	if f == 0 {
		goto o
	}
	if aK != 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cL&31 - 10 {
	case 0:
		goto n
	default:
	case 5:
		goto az
	}
o:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cO&32 != 0 {
		goto p
	}
	aL = 0
	if base.B2i32(aK == aL) == base.B2i32(f == aL) {
		h = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aM == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if cQ == aM {
		h = d
		goto a
	}
p:
	goto as
az:
	cM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cM != 3 {
		h = d
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cN == 3 {
		goto l
	}
	h = d
	goto a
n:
	if f == 3 {
		goto l
	}
	h = d
	goto a
at:
	m.StepsLeft = e - 1
	cS = Fn6897(m, f, 3)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto ay
	}
	aO = cS
	goto au
av:
	cW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aP = cW
	goto aw
ax:
	aR = h
	goto m
H:
	m.StepsLeft = e
	return ae
J:
	aS = 0
	da = m.G1
	if da == 2 {
		goto aA
	}
	i = r
	aU = aS
aB:
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	aV = aS
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	ag = aU
aF:
	dq = m.G1
	aW = 0
	if base.B2i32(dq == aW)|base.B2i32(aV == aW) != 0 {
		goto aG
	}
	k = i
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		u = r
		v = af
		w = G
		x = 3
		goto c
	}
	I = s
	goto K
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aT)))
	dg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i = df
	aU = dg
	goto aB
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ah
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ag
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	s = 0
	goto d
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aV = dn
	goto aD
aE:
	if i&1 != 0 {
		goto aK
	}
	if i == 0 {
		goto f
	}
	if i&2 != 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp&31 != 10 {
		goto f
	}
	s = i
	goto d
aK:
	s = i
	goto d
f:
	ag = 2
	goto aF
aG:
	ah = 0
	m.StepsLeft = e - 1
	dr = Fn7036(m, i, 3345, ah, ah)
	a = m.M
	e = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aJ
	}
	k = dr
	goto aH
aI:
	if k == 10 {
		H = ag
		goto g
	}
	if k&1 != 0 {
		goto aL
	}
	aX = 2
	if k == 0 {
		H = aX
		goto g
	}
	if k&2 != 0 {
		H = aX
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du&31 != 10 {
		goto aM
	}
	aY = k
aN:
	H = aY
g:
	s = H
	goto d
aL:
	s = k
	goto d
aM:
	aY = 2
	goto aN
L:
	m.StepsLeft = e
	return t
M:
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	ai = j
aP:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	a0 = 0
aR:
	if base.B2i32(dP == 0)|base.B2i32(a0 == 0) != 0 {
		goto aS
	}
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 1 {
		u = j
		v = l
		w = n
		x = 4
		goto c
	}
	goto N
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ai = dO
	goto aP
aW:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + a4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ai
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + a4
	goto aV
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a0 = dW
	goto aR
aS:
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	aj = ai
	ak = 16819540
aY:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto aZ
	}
	a2 = 0
a0:
	if base.B2i32(d4 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a1
	}
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
a4:
	en = m.G1
	if en == 1 {
		goto aW
	}
	goto aT
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aj = d2
	ak = d3
	goto aY
a5:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aj
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ak
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	goto a4
aZ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a2 = eb
	goto a0
a1:
	m.StepsLeft = e - 1
	Fn2313(m, aj, ak, 16786195)
	a = m.M
	e = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, f, g, p int32
	var P, al, am, be, bf, bg, bh, bi, bj, bk, l, bl, bm, an, B, h int32
	var bn, C, ao, D, q, d, bo, ap, Q, bp, aq, R, bq, br, bs, bt int32
	var bu, S, bv, bw, bx, r, ar, as, by, bz, bA, bB, bC, bD, bE, at int32
	var bF, au, bG, E, F, bH, av, T, bI, bJ, i, bK, U, aw, bL, ax int32
	var ay, bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, az, bV, G, bW, W int32
	var bX, H, s, X, Y, I, aA, t, J, n, bY, u, bZ, Z, b0, b1 int32
	var v, b2, aB, b3, b4, b5, b6, b7, b8, b9, e, ca, cb, cc, cd, ce int32
	var cf, cg, aC, ch, aD, ci, cj, ck, aE, cl, cm, aF, aG, cn, co, cp int32
	var cq, cr, cs, aH, ct, cu, cv, cw, cx, aI, cy, c, cz, aJ, cA, cB int32
	var aK, aa, aL, cC, K, aM, cD, cE, aN, ab, aO, cF, ac, aP, aQ, ad int32
	var ae, L, cG, af, ag, ah, cH, aR, cI, cJ, cK, cL, cM, cN, cO, aS int32
	var cP, cQ, cR, cS, cT, cU, cV, aT, cW, cX, ai, cY, aU, aV, cZ, c0 int32
	var c1, c2, c3, c4, c5, aW, c6, c7, c8, c9, da, db, dc, j, aX, aY int32
	var dd, de, aZ, w, N, df, a0, aj, dg, a1, a2, ak, dh, di, dj, x int32
	var y, z, A, dk, dl, dm, dn, do, dp, o, dq, dr, ds int32
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto m
	}
	f = l0
	g = l1
	p = l2
	P = l3
	al = O
	am = O
n:
	be = m.G1
	if be == 2 {
		goto o
	}
	l = O
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	B = al
	h = am
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	D = f
	q = g
	d = B
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	Q = D
v:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(l == aq) != 0 {
		goto w
	}
	G = Q
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	W = G
c:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	t = W
	J = q
	n = d
d:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	u = J
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	v = t
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	c = u
F:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	if c == 2 {
		j = v
		aX = c
		aY = n
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cA
	aa = cB
J:
	aL = 2
	if aa == 0 {
		K = aL
		goto e
	}
	if aa <= 0 {
		K = aL
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK+0)))
	K = cC
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&8192 != 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aN = cD
	ab = cE
L:
	aO = 2
	if ab == 0 {
		ac = aO
		goto f
	}
	if ab <= 1 {
		ac = aO
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	ac = cF
f:
	aP = K
	aQ = ac
M:
	ad = aP
	ae = n
	L = aQ
g:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	af = ad
	ag = L
	ah = ae
O:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
Q:
	dc = m.G1
	if dc == 0 {
		goto R
	}
	j = af
	aX = ag
	aY = ah
H:
	dd = m.G1
	if dd == 0 {
		goto S
	}
	ak = aX
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	m.StepsLeft = b
	return
m:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = a8
	g = bd
	p = a9
	P = ba
	al = bb
	am = bc
	goto n
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = A
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	m.StepsLeft = b
	return
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto p
q:
	bm = m.G0
	an = bm - 32
	m.G0 = an
	B = base.B2i32(g&1 == 0)
	h = an
	goto r
s:
	if B != 0 {
		t = f
		J = g
		n = B
		goto d
	}
	C = g >> 1
	if C == 0 {
		af = f
		ag = g
		ah = C
		goto O
	}
	if f&1 == 0 {
		t = f
		J = g
		n = C
		goto d
	}
	ao = f >> 1
	D = base.B2i32(ao != -1073741824)
	q = ao
	d = C
	goto t
u:
	if D != 0 {
		W = D
		goto c
	}
	ap = base.B2i32(d != -1)
	if d != -1 {
		W = ap
		goto c
	}
	Q = ap
	goto v
w:
	R = 0
	bq = m.G1
	if bq == 2 {
		goto X
	}
	r = 1073741824
	ar = R
	as = R
Y:
	by = m.G1
	if by == 2 {
		goto Z
	}
	at = R
aa:
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	E = ar
	F = as
ac:
	bH = m.G1
	av = 0
	if base.B2i32(bH == av)|base.B2i32(at == av) != 0 {
		goto ad
	}
	i = E
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bV = m.G1
	if bV == 1 {
		x = Q
		y = q
		z = d
		A = 0
		goto a
	}
	G = az
	goto x
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	r = bv
	ar = bw
	as = bx
	goto Y
ag:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	az = 0
	goto h
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	at = bE
	goto aa
ab:
	au = r >> 31
	bG = *(*int32)(unsafe.Add(a, _consts[23]))
	E = bG
	F = au ^ r - au
	goto ac
ad:
	T = 1
	m.StepsLeft = b - 1
	bI = Fn1529(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == T {
		goto ag
	}
	i = bI
	goto ae
af:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&16384 != 0 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = F
	ax = U
	ay = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	if r < 0 {
		goto aj
	}
ak:
	az = i
	goto h
ah:
	aw = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = aw
	ay = F
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax & -8193
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	ad = G
	ae = d
	L = 1
	goto g
z:
	H = base.I32_div_s(q, d)
	s = q - d*H
	if 0 < d {
		goto al
	}
	if s <= 0 {
		X = H
		Y = s
		goto i
	}
am:
	X = H - 1
	Y = s + d
i:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = X<<(uint(I)%32) | I
	aA = Y << (uint(I) % 32)
	ad = aA
	ae = d
	L = aA | I
	goto g
al:
	if s < 0 {
		goto am
	}
	X = H
	Y = s
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	u = h + 16
	goto B
C:
	Z = 1
	m.StepsLeft = b - 1
	b0 = Fn6899(m, t, 3713, Z, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == Z {
		x = t
		y = u
		z = n
		A = Z
		goto a
	}
	v = b0
	goto D
E:
	aB = 0
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	e = v
ao:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	aC = aB
aq:
	ch = m.G1
	if ch != 0 {
		goto ar
	}
	aD = base.B2i32(e == 0)
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
au:
	ck = m.G1
	aE = 0
	if base.B2i32(ck == aE)|base.B2i32(aC == aE) != 0 {
		goto av
	}
	aF = e
aw:
	aG = aF
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = v
		y = u
		z = n
		A = 2
		goto a
	}
	c = aI
	goto F
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto ao
az:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aH
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = e
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aH
	aI = 0
	goto j
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aC = cg
	goto aq
ar:
	aD = aB
	goto as
at:
	if aD != 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 == 7 {
		aG = e
		goto ax
	}
k:
	goto au
av:
	m.StepsLeft = b - 1
	cl = Fn4370(m, e, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto az
	}
	aF = cl
	goto aw
ay:
	aI = aG
	goto j
G:
	aP = v
	aQ = c
	goto M
I:
	aK = c + 12
	aa = int32(uint32(aJ)>>15) & 127
	goto J
K:
	aN = c + 12
	ab = int32(uint32(aM)>>15) & 127
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	m.G0 = h + 32
	m.StepsLeft = b
	return
P:
	aR = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	aS = aR
aB:
	cP = m.G1
	if cP == 2 {
		goto aC
	}
	aT = aR
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
	ai = aS
aF:
	cY = m.G1
	aU = 0
	if base.B2i32(cY == aU)|base.B2i32(aT == aU) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	db = m.G1
	if db == 1 {
		x = af
		y = ag
		z = ah
		A = 3
		goto a
	}
	goto Q
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aS = cO
	goto aB
aK:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aV
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aW
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	goto aJ
aC:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aT = cV
	goto aD
aE:
	cX = *(*int32)(unsafe.Add(a, _consts[69]))
	ai = cX
	goto aF
aG:
	aV = 0
	m.StepsLeft = b - 1
	Fn2269(m, ai, 16920358, aV)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	if j == 0 {
		goto l
	}
	if j&3 != 0 {
		goto l
	}
	w = j + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		goto aL
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if df&8220 != 0 {
		goto aM
	}
	a1 = N
aN:
	a2 = a1
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	ak = de
	goto T
l:
	switch j {
	case 0:
		w = 18650180
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if j&1 != 0 {
		goto aR
	}
	aZ = 18651740
aS:
	w = aZ
	goto b
aQ:
	w = 18650176
	goto b
aP:
	w = 18650172
	goto b
aR:
	aZ = 18650108
	goto aS
aL:
	a2 = 0
	goto aO
aM:
	a0 = N
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dg&8220 != 0 {
		a0 = aj
		goto aT
	}
	a1 = aj
	goto aN
U:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16956620, h)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		x = j
		y = ak
		z = aY
		A = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6601(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, l, am, an, ao, ap, e, F, G, H, aq int32
	var ar, as, at, au, av, aw, n, ax, ay, I, J, K, L, v, o, w int32
	var h, az, N, aA, O, b, x, aB, P, Q, y, R, p, aC, S, T int32
	var U, q, aD, V, aE, aF, z, aG, f, i, aH, aI, A, aJ, aK, W int32
	var d, r, aL, aM, X, aN, aO, aP, Y, j, aQ, Z, s, aa, ab, ac int32
	var t, B, ad, k, aR, ae, af, ag, aS, aT, C, D, E, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	g = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = l0
	F = g
	G = g
	H = g
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	n = g
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	o = G
	w = g
	h = H
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	N = w
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	b = v
	x = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = x
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	q = p
s:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(n == V) != 0 {
		goto t
	}
	z = b
u:
	aG = m.G1
	if aG == 0 {
		d = z
		r = q
		goto d
	}
	f = z
	i = q
b:
	aH = m.G1
	if aH == 0 {
		goto v
	}
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	W = f
y:
	d = W
	r = i
d:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto z
	}
	X = base.B2i32(d&1 == 0)
A:
	if aL|X != 0 {
		goto B
	}
	j = d >> 1
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	k = j
E:
	aR = m.G1
	if aR != 0 {
		goto F
	}
	ae = 253952
	if k&ae != ae {
		goto a
	}
	af = (k+512)&7680 | k&-253441
G:
	ag = af
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
a:
	aT = m.G1
	if aT == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = am
	F = ap
	G = an
	H = ao
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto i
j:
	ay = m.G0
	I = 16
	J = ay - I
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(e+I)))
	L = int32(uint32(K)>>9) & 15
	v = K
	o = L
	w = base.B2i32(11 < uint32(L))
	h = J
	goto k
l:
	if w != 0 {
		goto a
	}
	N = int32(1) << (uint(o) % 32) & 2640
	goto m
n:
	if N != 0 {
		k = v
		goto E
	}
	if o != 2 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	b = O
	x = base.B2i32(O&1 == 0)
	goto o
p:
	if x != 0 {
		p = base.B2i32(b == 0)
		goto q
	}
	P = 1
	Q = base.I32_rem_s(b>>(uint(P)%32), int32(400))
	y = Q << (uint(P) % 32)
	if Q < 0 {
		goto L
	}
	R = y
M:
	d = R | 1
	r = y
	goto d
L:
	R = y + 800
	goto M
r:
	if p != 0 {
		f = b
		i = p
		goto b
	}
	S = b & 2
	if S != 0 {
		f = b
		i = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		f = b
		i = U
		goto b
	}
	q = U
	goto s
t:
	m.StepsLeft = c - 1
	aE = Fn1597(m, b, 801)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		C = b
		D = q
		E = 0
		goto c
	}
	z = aE
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 801
	goto w
x:
	A = 1
	m.StepsLeft = c - 1
	aJ = Fn6899(m, f, 37, A, h)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == A {
		C = f
		D = i
		E = A
		goto c
	}
	W = aJ
	goto y
z:
	X = r
	goto A
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	Y = d
O:
	j = Y
	goto C
N:
	m.StepsLeft = c - 1
	aO = Fn4175(m, d)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		C = d
		D = r
		E = 2
		goto c
	}
	Y = aO
	goto O
D:
	Z = 0
	if j < Z {
		goto P
	}
	s = j
Q:
	if s&3 == 0 {
		goto R
	}
S:
	t = 28
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = int32(uint32(B)>>13) & 31
	if uint32(ad) <= uint32(t) {
		goto a
	}
	ag = (B+512)&7680 | (B&-261633 | (ad-t)<<13)
	goto H
P:
	s = Z - j
	goto Q
R:
	aa = 29
	ab = 100
	ac = base.I32_div_u_s(s, ab)
	if ac*ab != s {
		t = aa
		goto e
	}
	if ac&3 == 0 {
		t = aa
		goto e
	}
	goto S
F:
	af = k
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ag
	goto a
J:
	m.G0 = h + 16
	goto K
}
func Fn6652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, bv, c, r, aA int32
	var aB, s, aa, bw, bx, by, bz, bA, bB, bC, f, bD, aC, aD, ab, g int32
	var bE, aE, I, bF, bG, bH, bI, bJ, J, bK, bL, bM, bN, h, aF, aG int32
	var aH, bO, bP, bQ, bR, bS, bT, bU, aI, bV, bW, ac, aJ, B, bX, bY int32
	var ad, K, ae, af, bZ, aK, b0, b1, L, b2, aL, b3, b4, ag, b5, b6 int32
	var b7, b8, b9, ca, N, cb, cc, cd, aM, ce, d, cf, t, cg, ch, aN int32
	var aO, ah, O, u, ci, P, ai, aj, cj, aP, ck, cl, Q, cm, aQ, aR int32
	var cn, aS, e, R, co, cp, S, cq, cr, cs, ct, cu, C, cv, cw, cx int32
	var cy, cz, ak, T, aT, al, aU, cA, cB, cC, cD, cE, cF, cG, am, cH int32
	var aV, an, ao, ap, cI, aW, cJ, cK, v, cL, aX, cM, cN, aY, aq, cO int32
	var aZ, cP, cQ, a0, a1, a2, cR, cS, cT, cU, cV, cW, D, cX, cY, cZ int32
	var a3, c0, ar, c1, a4, c2, c3, c4, U, w, x, c5, V, c6, c7, c8 int32
	var c9, da, E, db, dc, dd, de, df, as, W, a5, at, a6, dg, dh, di int32
	var dj, dk, dl, dm, au, dn, a7, av, aw, ax, do, a8, dp, dq, y, dr int32
	var a9, ds, dt, ba, ay, du, bb, dv, dw, bc, bd, be, dx, dy, dz, dA int32
	var dB, dC, F, dD, dE, dF, bf, dG, z, dH, dI, G, dJ, dK, dL, bg int32
	var dM, dN, bh, bi, az, bj, bk, dO, H, X, Y, Z, dP, dQ, dR, i int32
	var j, k, l, n, o, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	p = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = l0
	r = p
	aA = p
	aB = p
	s = p
	aa = p
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = p
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ab = aA
	g = aB
p:
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	d = aa
r:
	cf = m.G1
	if cf != 0 {
		goto s
	}
	t = base.B2i32(c == 0)
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	ah = r
	O = t
	u = s
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aj = ah
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	Q = aj
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	e = c
	R = O
D:
	co = m.G1
	if co == 0 {
		goto E
	}
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	ar = Q
H:
	c1 = m.G1
	if c1 == 0 {
		bi = e
		az = ar
		bj = R
		bk = u
		goto I
	}
	a4 = ar
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	U = a4
	w = R
	x = u
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	z = U
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	G = e
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	bh = G
T:
	bi = bh
	az = z
	bj = w
	bk = x
I:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	H = bi
	X = az
	Y = bj
	Z = bk
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bq
	r = bv
	aA = br
	aB = bs
	s = bt
	aa = bu
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = o
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto n
o:
	aC = m.G0
	aD = aC - 32
	m.G0 = aD
	ab = aC
	g = aD
	goto p
q:
	I = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	h = c
	aF = I
	aG = I
	aH = I
Z:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	aI = I
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	ad = h
	K = aF
	ae = aG
	af = aH
ad:
	bZ = m.G1
	aK = 0
	if base.B2i32(bZ == aK)|base.B2i32(aI == aK) != 0 {
		goto ae
	}
	L = K
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		i = c
		j = r
		k = ab
		l = s
		n = aa
		o = 0
		goto a
	}
	d = aM
	goto r
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	h = bK
	aF = bL
	aG = bN
	aH = bM
	goto Z
ah:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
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
	bW = m.G0
	ac = bW - 16
	m.G0 = ac
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	B = h + 4
b:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bY = Fn4330(m, bX)
	a = m.M
	b = m.StepsLeft
	ad = 0
	K = bY
	ae = ac + 15
	af = ac
	goto ad
e:
	switch h {
	case 0:
		B = 18650180
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if h&1 != 0 {
		goto ak
	}
	aJ = 18651740
al:
	B = aJ
	goto b
aj:
	B = 18650176
	goto b
ai:
	B = 18650172
	goto b
ak:
	aJ = 18650108
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn6704(m, K, ae, 3896)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	L = b0
	goto af
ag:
	if L == 2 {
		ag = ad
		goto f
	}
	aL = L + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if b3&32 == 0 {
		ag = aL
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = b4
f:
	m.G0 = af + 16
	aM = ag
	goto d
s:
	t = ab
	goto t
u:
	if t != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	if c&3 != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aO = aN & -2
	ah = aO
	O = aO
	u = aN
	goto v
w:
	P = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 18008688 {
		Q = P
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ai != 0 {
		P = ai
		goto am
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn2295(m, O, 18008688)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ck = m.G1
	if ck == aP {
		i = c
		j = aj
		k = O
		l = u
		n = d
		o = aP
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = c + 20
	aR = u & 1
	if aR != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = cn
ao:
	e = aS
	R = aR
	goto D
an:
	aS = aQ
	goto ao
E:
	if e != 0 {
		a4 = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto F
G:
	S = 0
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	ak = 16912779
	T = g
	aT = S
	al = S
	aU = S
aq:
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	am = S
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	ao = aT
	ap = aU
au:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(am == aW) != 0 {
		goto av
	}
	v = ao
aw:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
	aq = al
ay:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		i = e
		j = Q
		k = R
		l = u
		n = d
		o = 2
		goto a
	}
	ar = a3
	goto H
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ak = cv
	T = cz
	aT = cw
	al = cx
	aU = cy
	goto aq
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	a3 = 0
	goto g
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	am = cG
	goto as
at:
	aV = m.G0
	an = aV - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	ao = aV
	ap = an
	goto au
av:
	m.StepsLeft = b - 1
	cJ = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a0 = ao
		a1 = al
		a2 = 0
		goto h
	}
	v = cJ
	goto aw
ax:
	aX = v + 16
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cM&32 != 0 {
		goto aC
	}
	aY = aX
aD:
	aq = aY
	goto ay
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cN
	goto aD
az:
	m.StepsLeft = b - 1
	Fn5719(m, v, aq, ak, T)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		a0 = v
		a1 = aq
		a2 = aZ
		goto h
	}
	goto aA
aB:
	m.G0 = ap + 16
	a3 = v
	goto g
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	U = g + 16
	w = c4
	x = c3
	goto L
M:
	V = 0
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	as = 16949832
	W = U
	a5 = V
	at = V
	a6 = V
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = V
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	aw = a5
	ax = a6
aJ:
	do = m.G1
	a8 = 0
	if base.B2i32(do == a8)|base.B2i32(au == a8) != 0 {
		goto aK
	}
	y = aw
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	ay = at
aN:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		i = e
		j = U
		k = w
		l = x
		n = d
		o = 3
		goto a
	}
	z = bf
	goto N
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = db
	W = df
	a5 = dc
	at = dd
	a6 = de
	goto aF
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = be
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	bf = 0
	goto i
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	au = dm
	goto aH
aI:
	a7 = m.G0
	av = a7 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	aw = a7
	ax = av
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bc = aw
		bd = at
		be = 0
		goto j
	}
	y = dp
	goto aL
aM:
	a9 = y + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ds&32 != 0 {
		goto aR
	}
	ba = a9
aS:
	ay = ba
	goto aN
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dt
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn5719(m, y, ay, as, W)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dv = m.G1
	if dv == bb {
		bc = y
		bd = ay
		be = bb
		goto j
	}
	goto aP
aQ:
	m.G0 = ax + 16
	bf = y
	goto i
O:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = dI
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6630(m, w, x, G, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 4
		goto a
	}
	goto R
S:
	bg = 1
	m.StepsLeft = b - 1
	dM = Fn5839(m, z, 16913500, bg)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bg {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 5
		goto a
	}
	bh = dM
	goto T
U:
	m.G0 = g + 32
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn2296(m, H, 16782995)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = X
		k = Y
		l = Z
		n = d
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, V, W, f, X, Y, Z, aa, ab, ac, ad int32
	var n, ae, t, u, v, af, h, o, i, p, w, c, x, y, z, A int32
	var j, ag, B, ah, C, d, ai, aj, D, q, ak, E, F, G, g, H int32
	var e, r, al, k, am, I, J, an, ao, K, ap, aq, s, ar, L, as int32
	var at, N, O, au, av, aw, ax, ay, P, az, aA, aB, aC, aD int32
	l = 0
	Q = m.G1
	if Q == 2 {
		goto g
	}
	f = l0
h:
	X = m.G1
	if X == 2 {
		goto i
	}
	n = l
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	u = l
	v = l
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = f
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(n == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	K = k
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	s = K
t:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = W
	goto h
e:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + P
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + P
	m.StepsLeft = b
	return 0
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	u = base.B2i32(t == 0)
	v = t
	goto l
m:
	if u == 0 {
		goto x
	}
	q = f
y:
	if l1 != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	E = q
	F = ak & 2097152
A:
	G = E + 8
	if F == 0 {
		e = G
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	e = g + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 2 {
		K = r
		goto r
	}
	m.StepsLeft = b
	return r
z:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	k = al
	goto n
x:
	o = f
	p = v
	h = o
	i = p
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + 8
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x & 2097152
	if y != 0 {
		goto C
	}
	if c != 2 {
		d = w
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if D != 0 {
		o = i
		p = D
		h = o
		i = p
		goto B
	}
	q = i
	goto y
a:
	if x&2621440 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj&8223 != 8194 {
		E = h
		F = y
		goto A
	}
	goto c
D:
	if c&1 != 0 {
		goto E
	}
	C = 18651740
F:
	d = C
	goto a
G:
	d = 18650176
	goto a
H:
	d = 18650172
	goto a
I:
	B = c + 4
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah != 2 {
		d = B
		goto a
	}
	goto c
C:
	z = 0
	if base.B2i32(c&3 == z)&base.B2i32(c != z) != 0 {
		goto I
	}
	switch c {
	case 0:
		j = 18650180
		goto d
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	A = 18651740
M:
	j = A
d:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 18650180
		goto a
	default:
		goto D
	case 2:
		goto H
	case 6:
		goto G
	}
K:
	j = 18650176
	goto d
J:
	j = 18650172
	goto d
L:
	A = 18650108
	goto M
E:
	C = 18650108
	goto F
f:
	switch g {
	case 0:
		e = 18650180
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if g&1 != 0 {
		goto P
	}
	H = 18651740
Q:
	e = H
	goto b
O:
	e = 18650176
	goto b
N:
	e = 18650172
	goto b
P:
	H = 18650108
	goto Q
o:
	J = 0
	m.StepsLeft = b - 1
	Fn2269(m, k, 16835777, J)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = k
		O = J
		goto e
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	s = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn2269(m, s, 16862142, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	as = m.G1
	if as == L {
		N = s
		O = L
		goto e
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, I, J, K, L, N, h, O, P, Q, R, S, b, d, i, t int32
	var u, T, U, V, W, X, Y, Z, v, aa, ab, r, f, ac, ad, g int32
	var w, ae, x, y, z, af, A, B, ag, s, o, C, j, c, ah, ai int32
	var D, aj, ak, E, p, F, al, q, G, am, H, k, an, ao, ap, aq int32
	var ar, as, at, l, au, av, aw int32
	n = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	b = l0
	d = l1
	i = l2
	t = n
	u = n
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	v = n
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	r = n
	f = u
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	o = i
	C = r
	j = t
	c = f
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto q
	}
d:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	H = c
s:
	k = H
a:
	an = m.G1
	if an == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = O
	d = P
	i = Q
	t = S
	u = R
	goto h
u:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	r = base.B2i32(ab&31 != 1)
	f = 10
	goto l
m:
	if r != 0 {
		k = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != g&-1945632769 {
		k = f
		goto a
	}
	w = int32(uint32(g)>>19) & 127
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g&524287*20+17))))
	if uint32(x) < uint32(w) {
		goto v
	}
	y = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(y) <= uint32(z) {
		k = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 524287
	B = af&A | g&2146959360
	if B == A {
		k = f
		goto a
	}
	if g&1610612736 != 0 {
		goto x
	}
	s = b
y:
	*(*int32)(unsafe.Add(a, uint32(s+z<<2+12))) = d
	o = B
	C = base.B2i32(d == 0)
	j = g
	c = s
	goto n
v:
	y = w
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ag
	goto y
o:
	if C != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto p
q:
	m.StepsLeft = e - 1
	Fn2743(m, c, d)
	a = m.M
	e = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	goto d
r:
	if o == j {
		goto b
	}
	E = o & 470286335
	if base.B2i32(b == 0)|b&3 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&31 != 26 {
		goto e
	}
	if p&127002 == 53274 {
		goto e
	}
	if j&268435456 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p & -131078
f:
	if b == c {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 26 {
		goto c
	}
	if q&127002 == 53274 {
		goto c
	}
	if j&268435456 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q & -131078
b:
	H = d
	goto s
e:
	F = b + 8
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al&1677197312 | E
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 131072
	goto f
c:
	G = c + 8
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am&1677197312 | E
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = q | 131072
	goto b
t:
	m.StepsLeft = e
	return k
}
func Fn7051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, v, x, ak int32
	var al, am, an, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, ao, Q, a6 int32
	var ap, aq, c, e, d, y, z, a7, ar, a8, R, as, A, f, B, at int32
	var C, D, E, a9, au, g, ba, bb, S, bc, h, p, i, bd, av, be int32
	var T, aw, F, j, U, G, H, V, bf, W, I, bg, bh, ax, ay, X int32
	var az, bi, k, l, n, bj, aA, aB, bk, bl, bm, bn, bo, Y, bp, bq int32
	var br, J, Z, aa, bs, bt, bu, bv, bw, bx, by, ab, bz, aC, bA, bB int32
	var ac, bC, aD, bD, bE, aE, aF, bF, bG, bH, bI, bJ, bK, ad, bL, bM int32
	var bN, bO, bP, q, r, s, bQ, aG, aH, bR, bS, bT, bU, bV, ae, bW int32
	var bX, bY, K, af, ag, bZ, b0, b1, b2, b3, b4, b5, ah, b6, aI, b7 int32
	var b8, ai, b9, aJ, ca, cb, aK, aL, cc, cd, ce, cf, cg, ch, aj, ci int32
	var cj, ck, cl, cm, L, N, O, P, cn, co, cp, cq, cr, cs, t, ct int32
	var cu, cv int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	v = l0
	x = l1
	ak = u
	al = u
	am = u
	an = u
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = u
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	c = x
	e = ak
	d = al
	y = am
	z = an
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	C = c
	D = e
	E = d
m:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(w == au) != 0 {
		goto n
	}
	S = D
o:
	bc = m.G1
	if bc == 0 {
		ay = C
		X = S
		az = E
		goto p
	}
	h = C
	p = S
	i = E
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	G = h
	H = p
	V = i
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	ax = H
u:
	ay = G
	X = ax
	az = V
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	k = ay
	l = X
	n = az
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(w == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	q = k
	r = l
	s = n
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = aR
	x = aW
	ak = aS
	al = aT
	am = aU
	an = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto i
j:
	a5 = m.G0
	ao = 16
	Q = a5 - ao
	m.G0 = Q
	a6 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+ao)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	c = base.B2i32(x != 10)
	e = ap
	d = aq & 2147418113
	y = Q
	z = aq
	goto k
l:
	if c != 0 {
		h = c
		p = e
		i = d
		goto q
	}
	if d == 858980353 {
		k = c
		l = e
		n = d
		goto a
	}
	if d == 1145307137 {
		k = c
		l = e
		n = d
		goto a
	}
	if z&2 == 0 {
		goto C
	}
	A = e
	f = d
D:
	if f == 858980353 {
		k = c
		l = A
		n = f
		goto a
	}
	if f == 1145307137 {
		k = c
		l = A
		n = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A-4)))
	at = base.B2i32(B == 0)
	if B == 0 {
		k = at
		l = B
		n = f
		goto a
	}
	C = at
	D = B
	E = f
	goto m
C:
	ar = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	R = a8 & -4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if as&2 == 0 {
		ar = R
		goto E
	}
	A = R
	f = as & 2147418113
	goto D
n:
	g = 0
	m.StepsLeft = b - 1
	ba = Fn7049(m, v, D, g, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		L = C
		N = D
		O = E
		P = g
		goto c
	}
	S = ba
	goto o
r:
	if i == 858980353 {
		q = h
		r = p
		s = i
		goto b
	}
	if i == 1145307137 {
		q = h
		r = p
		s = i
		goto b
	}
	if z&2 == 0 {
		goto F
	}
	F = p
	j = i
G:
	if j == 858980353 {
		q = h
		r = F
		s = j
		goto b
	}
	if j == 1145307137 {
		q = h
		r = F
		s = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(F-4)))
	if U == 0 {
		q = h
		r = U
		s = j
		goto b
	}
	G = y + 12
	H = U
	V = j
	goto s
F:
	av = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(av-4)))
	T = be & -4
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw&2 == 0 {
		av = T
		goto H
	}
	F = T
	j = aw & 2147418113
	goto G
t:
	W = 1
	I = 0
	m.StepsLeft = b - 1
	bg = Fn7049(m, v, H, W, G, I, I, I, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == W {
		L = G
		N = H
		O = V
		P = W
		goto c
	}
	ax = bg
	goto u
v:
	m.G0 = y + 16
	m.StepsLeft = b
	return X
w:
	aA = 2
	aB = 0
	bk = m.G1
	if bk == aA {
		goto I
	}
	J = 16831550
	Z = aA
	aa = aB
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ab = aB
L:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(ab == aC) != 0 {
		goto M
	}
	ac = J
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		L = k
		N = l
		O = n
		P = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	J = bp
	Z = bq
	aa = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aF
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn7126(m, J, Z, aa)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aE = J
		aF = 0
		goto d
	}
	ac = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn2398(m, ac)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		aE = ac
		aF = aD
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = 2
	aH = 0
	bR = m.G1
	if bR == aG {
		goto S
	}
	K = 16831550
	af = aG
	ag = aH
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ah = aH
V:
	b6 = m.G1
	aI = 0
	if base.B2i32(b6 == aI)|base.B2i32(ah == aI) != 0 {
		goto W
	}
	ai = K
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ah == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		L = q
		N = r
		O = s
		P = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	K = bW
	af = bX
	ag = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aL
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ah = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn7126(m, K, af, ag)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aK = K
		aL = 0
		goto e
	}
	ai = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2398(m, ai)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ca = m.G1
	if ca == aJ {
		aK = ai
		aL = aJ
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7060(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, V, W, X, Y, g, Z, aa, ab, ac, ad, A, B, C, D int32
	var E, ae, af, ag, ah, ai, aj, ak, r, al, am, s, k, l, F, t int32
	var an, u, v, ao, ap, w, aq, G, n, ar, x, as, H, f, at, I int32
	var au, o, h, c, J, i, e, av, K, aw, ax, ay, p, q, az, L int32
	var N, aA, O, P, aB, aC, aD, y, aE, aF, z, aG, aH, Q, aI, aJ int32
	var R, S, T, aK, aL, aM, aN, aO, aP, j, aQ, aR, aS int32
	var aT int64
	_ = aH
	d = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	A = d
	B = d
	C = d
	D = d
	E = d
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = d
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	o = A
	h = B
	c = C
	J = d
	i = D
	e = E
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	p = o
	q = h
l:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(r == L) != 0 {
		goto m
	}
n:
	O = p
	P = q
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	y = P
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	z = y
s:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
b:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = Z
	B = aa
	C = ab
	D = ad
	E = ac
	goto f
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = ak
	goto h
i:
	am = m.G0
	s = am - 48
	m.G0 = s
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	t = *(*int32)(unsafe.Add(a, uint32(F+16)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an&2 == k {
		goto w
	}
	G = t
x:
	n = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if n == 0 {
		f = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	switch int32(uint32(ar)>>12)&31 - 2 {
	case 0:
		goto y
	default:
		f = k
	case 4:
		goto z
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l+28)))
	I = *(*int32)(unsafe.Add(a, uint32(at+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I+20))))
	o = I
	h = f
	c = s
	J = base.B2i32(au&64 == 0)
	i = F
	e = l
	goto j
w:
	u = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if v == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao&126976 != 24576 {
		goto d
	}
	f = v
	goto a
B:
	G = w
	goto x
d:
	ap = *(*int32)(unsafe.Add(a, uint32(u-4)))
	w = ap & -4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq&2 == 0 {
		u = w
		goto A
	}
	goto B
y:
	x = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if x == 0 {
		f = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as&126976 == 24576 {
		goto C
	}
	H = 0
D:
	f = H
	goto a
z:
	f = n
	goto a
C:
	H = x
	goto D
k:
	if J != 0 {
		O = o
		P = h
		goto o
	}
	K = 12
	aw = *(*int32)(unsafe.Add(a, uint32(i+K)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	aT = *(*int64)(unsafe.Add(a, uint32(h+K)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	p = o + 16
	q = c + 4
	goto l
m:
	N = 0
	m.StepsLeft = b - 1
	Fn7372(m, q, p, N)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		R = p
		S = q
		T = N
		goto c
	}
	goto n
p:
	aC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+20)))
	y = base.B2i32(aC&(aD^-1) == 0)
	goto q
r:
	if y != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+28)))
	z = aF
	goto s
t:
	m.StepsLeft = b - 1
	aH = Fn6286(m, z, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		R = O
		S = z
		T = Q
		goto c
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = i + 28
	m.G0 = c + 48
	goto v
}
func Fn7165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bY, bZ, b0, b1, b2, x, b3, b4, b5, b6, b7, b8, aY, c, y int32
	var aZ, z, A, b9, ca, cb, cc, cd, ce, cf, h, cg, ch, a0, N, O int32
	var ci, l, cj, a1, ck, a2, a3, cl, cm, cn, co, cp, cq, cr, a4, cs int32
	var ct, cu, cv, cw, cx, cy, a5, cz, cA, P, cB, a6, cC, cD, au, cE int32
	var cF, cG, cH, cI, cJ, a7, cK, cL, cM, cN, cO, a8, cP, av, cQ, aw int32
	var cR, Q, cS, cT, cU, cV, cW, R, cX, cY, cZ, c0, n, a9, ba, bb int32
	var c1, c2, c3, c4, c5, c6, c7, S, c8, bc, c9, T, da, db, bd, U int32
	var B, V, dc, be, dd, de, o, df, W, dg, dh, bf, di, dj, dk, dl int32
	var dm, bg, dn, ax, ay, az, do, dp, dq, dr, ds, dt, X, du, dv, dw int32
	var bh, bi, dx, aA, dy, bj, Y, dz, aB, bk, aC, bl, dA, bm, d, e int32
	var f, dB, dC, dD, dE, dF, dG, dH, dI, Z, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, bn, dR, dS, bo, dT, dU, dV, dW, dX, dY, bp, dZ, d0, d1 int32
	var d2, d3, bq, d4, E, d5, d6, br, bs, d7, aa, d8, d9, ea, eb, ec int32
	var ab, ed, ee, ef, eg, p, bt, bu, bv, eh, ei, ej, ek, el, em, en int32
	var ac, eo, bw, ep, ad, eq, er, bx, ae, C, af, es, by, et, eu, q int32
	var ev, ag, ew, ex, bz, ey, ez, eA, eB, eC, bA, eD, aD, aE, aF, eE int32
	var eF, eG, eH, eI, eJ, ah, eK, eL, eM, bB, eN, aG, eO, i, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, ai, eX, eY, eZ, e0, e1, e2, e3, e4, bC int32
	var e5, e6, bD, e7, e8, e9, fa, fb, fc, bE, fd, fe, ff, fg, fh, bF int32
	var fi, g, fj, fk, fl, aH, fm, fn, fo, fp, fq, F, fr, fs, ft, fu int32
	var fv, j, G, aI, aJ, aK, fw, fx, fy, fz, fA, fB, fC, aj, fD, ak int32
	var fE, fF, bG, fG, bH, bI, fH, bJ, al, bK, am, H, I, fI, bL, fJ int32
	var fK, k, fL, fM, an, bM, aL, fN, fO, bN, fP, bO, ao, bP, bQ, bR int32
	var fQ, fR, fS, aM, aN, aO, aP, aQ, fT, fU, fV, fW, fX, fY, J, fZ int32
	var f0, f1, bS, f2, bT, bU, bV, f3, aR, aS, bW, bX, aT, aU, ap, aV int32
	var aW, f4, aq, K, ar, as, at, f5, f6, f7, r, s, t, u, v, w int32
	var f8, f9, ga, gb, gc, gd, D, ge, gf, gg int32
	var aX int64
	L = 0
	bY = m.G1
	if bY == 2 {
		goto r
	}
	aY = l0
	c = l1
	y = l2
	aZ = L
	z = L
	A = L
s:
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	h = L
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	N = aY
	O = aZ
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	l = N
y:
	cj = m.G1
	if l != 0 {
		goto z
	}
	a1 = 1
A:
	if a1 != 0 {
		goto B
	}
	aw = y
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	aA = aw
E:
	dy = m.G1
	if dy == 0 {
		aT = l
		aU = c
		ap = aA
		aV = z
		aW = A
		goto h
	}
	bj = l
	Y = aA
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	d = bj
	e = z
	f = A
H:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	E = Y
J:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto K
	}
	br = base.B2i32(c != 2)
L:
	if br != 0 {
		goto M
	}
	bs = 1
N:
	if bs != 0 {
		goto O
	}
	i = E
P:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	g = c
R:
	fj = m.G1
	if fj == 0 {
		goto S
	}
T:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bT = i
V:
	bU = g
	bV = bT
W:
	f3 = m.G1
	if f3 == 0 {
		goto X
	}
	bW = d
	bX = bU
Y:
	aT = bW
	aU = bX
	ap = bV
	aV = e
	aW = f
h:
	f4 = m.G1
	if f4 == 0 {
		goto Z
	}
	aq = aT
	K = aU
	ar = ap
	as = aV
	at = aW
b:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	f7 = m.G1
	if f7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aY = b3
	c = b8
	y = b4
	aZ = b5
	z = b6
	A = b7
	goto s
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = w
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = v
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 24
	m.StepsLeft = b
	return 0
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	h = cf
	goto u
v:
	ch = m.G0
	a0 = ch - 16
	m.G0 = a0
	N = base.B2i32(y != 2)
	O = a0
	goto w
x:
	if N != 0 {
		bj = N
		Y = y
		goto F
	}
	l = base.B2i32(c != 2)
	goto y
z:
	a1 = cj
	goto A
B:
	ck = m.G1
	a2 = 0
	if base.B2i32(ck == a2)|base.B2i32(h == a2) != 0 {
		goto ad
	}
	av = y
ae:
	cQ = m.G1
	if cQ == 0 {
		aT = l
		aU = c
		ap = av
		aV = z
		aW = A
		goto h
	}
	aw = av
	goto C
ad:
	a3 = 0
	cl = m.G1
	if cl == 2 {
		goto af
	}
	a4 = a3
ag:
	cs = m.G1
	if cs == 2 {
		goto ah
	}
	a5 = a3
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
	P = a4
ak:
	cB = m.G1
	a6 = 0
	if base.B2i32(cB == a6)|base.B2i32(a5 == a6) != 0 {
		goto al
	}
	au = P
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cP = m.G1
	if cP == 1 {
		r = l
		s = c
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	av = a8
	goto ae
af:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a4 = cr
	goto ag
ao:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a7
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = P
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + a7
	a8 = 0
	goto i
ah:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a5 = cy
	goto ai
aj:
	cA = *(*int32)(unsafe.Add(a, _consts[71]))
	P = cA
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn2739(m, P, 8, 40)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ao
	}
	au = cC
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 2
	a8 = au
	goto i
D:
	Q = 0
	cS = m.G1
	if cS == 2 {
		goto ap
	}
	n = c
	a9 = Q
	ba = Q
	bb = Q
aq:
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	S = Q
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	U = a9
	B = ba
	V = bb
au:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(S == be) != 0 {
		goto av
	}
	o = U
aw:
	df = m.G1
	if df == 0 {
		goto ax
	}
	W = V
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
aA:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(S == 1) != 0 {
		goto aB
	}
c:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
aD:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(S == 2) != 0 {
		goto aE
	}
	bg = n
aF:
	dn = m.G1
	if dn == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = 1
	dx = m.G1
	if dx == bi {
		r = l
		s = c
		t = aw
		u = z
		v = A
		w = bi
		goto a
	}
	aA = bh
	goto E
ap:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n = cX
	a9 = c0
	ba = cY
	bb = cZ
	goto aq
d:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = az
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ay
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	bh = 0
	goto j
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	S = c7
	goto as
at:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc&32768 == 0 {
		goto aH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	T = c9
aI:
	da = *(*int32)(unsafe.Add(a, _consts[71]))
	db = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(T) {
		goto k
	}
	if uint32(T) <= 2 {
		goto k
	}
	bd = T<<3 + 20
aJ:
	U = bd
	B = db
	V = da
	goto au
aH:
	T = int32(uint32(bc)>>16) & 15
	goto aI
k:
	bd = 40
	goto aJ
av:
	m.StepsLeft = b - 1
	dd = Fn2739(m, V, 8, U)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ax = U
		ay = V
		az = 0
		goto d
	}
	o = dd
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = B
	W = base.B2i32(B == 0)
	goto ay
az:
	if W != 0 {
		goto c
	}
	if B&3 != 0 {
		goto c
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2743(m, o, B)
	a = m.M
	b = m.StepsLeft
	bf = 1
	di = m.G1
	if di == bf {
		ax = o
		ay = W
		az = bf
		goto d
	}
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	dl = Fn3020(m, o, n)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ax = o
		ay = W
		az = 2
		goto d
	}
	bg = dl
	goto aF
aG:
	bh = bg
	goto j
G:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aB
	bk = aB + 8
	aC = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC + 28
	bl = aC + 32
	dA = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	d = bm
	e = aB
	f = dA
	goto H
I:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	Z = Y
aL:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aM
	}
	bn = 0
aN:
	if base.B2i32(dJ == 0)|base.B2i32(bn == 0) != 0 {
		goto aO
	}
	bo = Z
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = m.G1
	if d4 == 1 {
		r = d
		s = c
		t = Y
		u = e
		v = f
		w = 2
		goto a
	}
	E = bq
	goto J
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Z = dI
	goto aL
aR:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bp
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = Z
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bp
	bq = 0
	goto l
aM:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bn = dQ
	goto aN
aO:
	m.StepsLeft = b - 1
	dR = Fn4368(m, Z, 8, 16842449, 3409)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aR
	}
	bo = dR
	goto aP
aQ:
	bq = bo
	goto l
K:
	br = d
	goto L
M:
	bs = d5
	goto N
O:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 3) != 0 {
		goto aS
	}
	aG = E
aT:
	eO = m.G1
	if eO == 0 {
		bU = c
		bV = aG
		goto W
	}
	i = aG
	goto P
aS:
	aa = 0
	d8 = m.G1
	if d8 == 2 {
		goto aU
	}
	p = E
	bt = aa
	bu = aa
	bv = aa
aV:
	eh = m.G1
	if eh == 2 {
		goto aW
	}
	ac = aa
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	ae = bt
	C = bu
	af = bv
aZ:
	es = m.G1
	by = 0
	if base.B2i32(es == by)|base.B2i32(ac == by) != 0 {
		goto a0
	}
	q = ae
a1:
	ev = m.G1
	if ev == 0 {
		goto a2
	}
	ag = af
a3:
	ew = m.G1
	if ew == 0 {
		goto a4
	}
a5:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ac == 1) != 0 {
		goto a6
	}
e:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
a8:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ac == 2) != 0 {
		goto a9
	}
	bA = p
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eN = m.G1
	if eN == 1 {
		r = d
		s = c
		t = E
		u = e
		v = f
		w = 3
		goto a
	}
	aG = bB
	goto aT
aU:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 16
	ec = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)))
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = ed
	bt = eg
	bu = ee
	bv = ef
	goto aV
f:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aF
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aE
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	bB = 0
	goto m
aW:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ac = en
	goto aX
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw&32768 == 0 {
		goto bc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ad = ep
bd:
	eq = *(*int32)(unsafe.Add(a, _consts[71]))
	er = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if 4 < uint32(ad) {
		goto n
	}
	if uint32(ad) <= 2 {
		goto n
	}
	bx = ad<<3 + 20
be:
	ae = bx
	C = er
	af = eq
	goto aZ
bc:
	ad = int32(uint32(bw)>>16) & 15
	goto bd
n:
	bx = 40
	goto be
a0:
	m.StepsLeft = b - 1
	et = Fn2739(m, af, 8, ae)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aD = ae
		aE = af
		aF = 0
		goto f
	}
	q = et
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = C
	ag = base.B2i32(C == 0)
	goto a3
a4:
	if ag != 0 {
		goto e
	}
	if C&3 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2743(m, q, C)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ey = m.G1
	if ey == bz {
		aD = q
		aE = ag
		aF = bz
		goto f
	}
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = 0
	goto a8
a9:
	m.StepsLeft = b - 1
	eB = Fn3020(m, q, p)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		aD = q
		aE = ag
		aF = 2
		goto f
	}
	bA = eB
	goto ba
bb:
	bB = bA
	goto m
Q:
	eQ = m.G1
	if eQ == 2 {
		goto bf
	}
	ai = c
bg:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bh
	}
	bC = 0
bi:
	if base.B2i32(eX == 0)|base.B2i32(bC == 0) != 0 {
		goto bj
	}
	bD = ai
bk:
	e7 = m.G1
	if e7 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = m.G1
	if fi == 1 {
		r = d
		s = c
		t = i
		u = e
		v = f
		w = 4
		goto a
	}
	g = bF
	goto R
bf:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ai = eW
	goto bg
bm:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bE
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ai
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bE
	bF = 0
	goto o
bh:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bC = e4
	goto bi
bj:
	m.StepsLeft = b - 1
	e5 = Fn4368(m, ai, 8, 16842449, 3409)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bm
	}
	bD = e5
	goto bk
bl:
	bF = bD
	goto o
S:
	if g == 0 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	if g&3 != 0 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	if fk&31 != 8 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	goto T
U:
	aH = 0
	fm = m.G1
	if fm == 2 {
		goto bn
	}
	j = g
	G = i
	aI = 1
	aJ = aH
	aK = aH
bo:
	fw = m.G1
	if fw == 2 {
		goto bp
	}
	aj = aH
bq:
	fD = m.G1
	if fD != 0 {
		goto br
	}
	ak = base.B2i32(aI == 0)
bs:
	fE = m.G1
	if fE == 0 {
		goto bt
	}
	am = ak
	H = aJ
	I = aK
bu:
	fI = m.G1
	bL = 0
	if base.B2i32(fI == bL)|base.B2i32(aj == bL) != 0 {
		goto bv
	}
	k = am
bw:
	fL = m.G1
	if fL == 0 {
		goto bx
	}
	aL = H
by:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aj == 1) != 0 {
		goto bz
	}
	bO = j
bA:
	ao = bO
	bP = k
	bQ = aL
	bR = I
bB:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aj == 2) != 0 {
		goto bC
	}
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f2 = m.G1
	if f2 == 1 {
		r = d
		s = g
		t = i
		u = e
		v = f
		w = 5
		goto a
	}
	bT = bS
	goto V
bn:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = fr
	G = fv
	aI = fs
	aJ = ft
	aK = fu
	goto bo
g:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = aQ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	bS = 0
	goto p
bp:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aj = fC
	goto bq
br:
	ak = aI
	goto bs
bt:
	if ak != 0 {
		ao = j
		bP = ak
		bQ = aJ
		bR = aK
		goto bB
	}
	fF = *(*int32)(unsafe.Add(a, _consts[71]))
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG&32768 == 0 {
		goto bF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bH = fG
bG:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if bI&32768 == 0 {
		goto bH
	}
	fH = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bJ = fH
bI:
	al = bH + bJ
	if 4 < uint32(al) {
		goto q
	}
	if uint32(al) <= 2 {
		goto q
	}
	bK = al<<3 + 20
bJ:
	am = bK
	H = al
	I = fF
	goto bu
q:
	bK = 40
	goto bJ
bF:
	bH = int32(uint32(bG)>>16) & 15
	goto bG
bH:
	bJ = int32(uint32(bI)>>16) & 15
	goto bI
bv:
	m.StepsLeft = b - 1
	fJ = Fn2739(m, I, 8, am)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		aM = j
		aN = am
		aO = H
		aP = I
		aQ = 0
		goto g
	}
	k = fJ
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 2
	if 5 <= uint32(H) {
		goto bK
	}
	bM = H
bL:
	aL = bM
	goto by
bK:
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fM | 32768
	an = k + 16
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(an))) = aX
	bM = an
	goto bL
bz:
	m.StepsLeft = b - 1
	fO = Fn3020(m, k, j)
	a = m.M
	b = m.StepsLeft
	bN = 1
	fP = m.G1
	if fP == bN {
		aM = j
		aN = k
		aO = aL
		aP = I
		aQ = bN
		goto g
	}
	bO = fO
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn3008(m, G, 1883, ao)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aM = ao
		aN = bP
		aO = bQ
		aP = bR
		aQ = 2
		goto g
	}
	goto bD
bE:
	bS = ao
	goto p
X:
	aR = e + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = f
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS - 28
	bW = aS
	bX = aR
	goto Y
Z:
	m.G0 = O + 16
	m.StepsLeft = b
	return ap
aa:
	m.StepsLeft = b - 1
	Fn2272(m, K, 8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		r = aq
		s = K
		t = ar
		u = as
		v = at
		w = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, ak, al, v, am, an, w, x, j, y, z, A int32
	var ao, e, k, ap, g, aq, l, n, B, o, C, ar, D, E, F, h int32
	var G, c, H, p, I, f, as, at, au, av, q, J, K, L, d, N int32
	var O, r, P, Q, s, R, S, t, T, U, aw, V, W, ax, ay, az int32
	var aA, aB, aC, aD, X, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, Z int32
	var aa, u, aN, ab, ac, aO, aP, aQ, aR, aS, aT, aU, ad, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var ae, i int64
	af = m.G1
	if af == 2 {
		goto b
	}
	v = 0
c:
	am = m.G1
	if am == 0 {
		goto d
	}
e:
	aw = m.G1
	V = 0
	if base.B2i32(aw == V)|base.B2i32(v == V) != 0 {
		goto f
	}
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	m.StepsLeft = b
	return 0
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	v = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(an+w)))
	j = *(*int32)(unsafe.Add(a, uint32(x+w)))
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(j+y)))
	ae = *(*int64)(unsafe.Add(a, uint32(z+y)))
	A = base.I32_wrap_i64(ae)
	if A&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(ae)>>40)) & 255
k:
	k = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g&1 != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	l = aq
m:
	n = 4
	B = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	C = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+C)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(j+D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	h = 2
	G = o - F<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(B))) = G - n
	c = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	H = 28
	p = c - H
	I = l<<(uint(h)%32) + G
	f = I + k<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(E+n)))
	if uint32(f+as<<(uint(h)%32)+H) < uint32(p) {
		goto n
	}
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(A+4)))
	e = ao
	goto k
l:
	l = int32(uint32(g)>>1) & 7
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	q = k - e
	if q <= 0 {
		goto a
	}
	J = q & 7
	K = 2
	if uint32(e-k) <= 4294967288 {
		goto o
	}
	P = 0
p:
	Q = 2
	s = o + (e<<(uint(K)%32) + l<<(uint(K)%32) + P<<(uint(Q)%32) - F<<(uint(Q)%32))
	R = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	S = R - 1
	if S != 0 {
		s = s + 4
		R = S
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	t = 8
	T = f + t
	*(*int32)(unsafe.Add(a, uint32(T))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c-t))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	U = 12
	*(*int32)(unsafe.Add(a, uint32(c-U))) = T
	*(*int32)(unsafe.Add(a, uint32(c-20))) = ar
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + U
	*(*int32)(unsafe.Add(a, uint32(c-16))) = au
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = p
	m.StepsLeft = b
	return 10
o:
	L = 0
	d = I + e<<2
	N = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d+24))) = i
	*(*int64)(unsafe.Add(a, uint32(d+16))) = i
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d+O))) = i
	r = N - O
	if r != L-q&2147483640 {
		d = d + 32
		N = r
		goto r
	}
	if J == 0 {
		goto a
	}
	P = 0 - r
	goto p
f:
	W = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	X = W
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	Y = W
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	u = X
x:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(Y == ab) != 0 {
		goto y
	}
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 1 {
		goto i
	}
	goto g
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = aD
	goto t
C:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + ad
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + ad
	goto B
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Y = aK
	goto v
w:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	u = aa
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn6871(m, u, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == ac {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, g, p, v, O, P, Q, R, S, T, U, V, W, aV int32
	var aW, aX, aY, aZ, a0, a1, X, a2, Y, w, q, Z, aa, a3, a4, a5 int32
	var a6, ab, ac, ad, ae, af, ag, k, ah, ai, x, y, z, A, aj, ak int32
	var al, l, r, a7, am, i, an, B, C, ao, ap, D, E, F, s, t int32
	var a8, aq, a9, G, H, ba, bb, bc, ar, as, at, j, u, f, au, bd int32
	var be, h, bf, av, bg, bh, bi, bj, bk, bl, bm, aw, bn, ax, ay, bo int32
	var bp, az, bq, br, aA, bs, bt, aB, aC, bu, bv, bw, I, bx, aD, by int32
	var bz, bA, bB, bC, bD, bE, n, bF, o, bG, bH, J, K, L, bI, N int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	e = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	g = l0
	p = l1
	v = l2
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	X = e
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	af = O
	ag = P
	k = Q
	ah = R
	ai = S
	x = T
	y = U
	z = V
	A = W
j:
	aj = g
	ak = af
	al = ag
	l = ah
	r = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	F = aj
	s = ak
	t = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	as = F
	at = s
	j = t
	u = l
o:
	f = as
	au = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto q
	}
	h = au
r:
	bf = m.G1
	av = 0
	if base.B2i32(bf == av)|base.B2i32(X == av) != 0 {
		goto s
	}
	o = h
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	J = o
	K = j
	L = u
c:
	bI = m.G1
	if bI == 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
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
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aJ
	p = aU
	v = aK
	O = aL
	P = aM
	Q = aN
	R = aO
	S = aP
	T = aT
	U = aQ
	V = aR
	W = aS
	goto f
A:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto h
i:
	Y = g + 380
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = w - 1
	if q != 0 {
		goto B
	}
	ac = w
	ad = 0
C:
	ae = 0
	af = ac
	ag = q
	k = ad
	ah = ae
	ai = ae
	x = g + 176
	y = Y
	z = g + 388
	A = g + 172
	goto j
B:
	Z = 2
	aa = w - Z
	a3 = *(*int32)(unsafe.Add(a, uint32(g+176)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+388)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+q<<(uint(Z)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if a3 == a5+a6 {
		goto D
	}
	ab = q
E:
	ac = aa
	ad = ab
	goto C
D:
	ab = aa
	goto E
l:
	am = 4
	i = *(*int32)(unsafe.Add(a, uint32(v+r<<(uint(am)%32)+am)))
	an = i - 2
	if uint32(an) <= uint32(i) {
		goto F
	}
	B = 0
G:
	if uint32(l) < uint32(B) {
		goto H
	}
	C = l
I:
	ao = 2
	if uint32(ao) < uint32(k-i) {
		goto J
	}
	ap = k
K:
	if uint32(i) < uint32(k) {
		goto L
	}
	D = k
M:
	if uint32(i) < uint32(D) {
		goto N
	}
	E = i
O:
	F = E
	s = C
	t = base.B2i32(uint32(E) < uint32(C))
	goto m
F:
	B = an
	goto G
H:
	C = B
	goto I
J:
	ap = i + ao
	goto K
L:
	D = ap
	goto M
N:
	E = D
	goto O
n:
	if t != 0 {
		J = s
		K = t
		L = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+s<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	H = F + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == ba {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq+H<<2)))
	ar = G + bc
Q:
	as = a9 + G
	at = G
	j = ar
	u = H
	goto o
P:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bb
	goto Q
q:
	be = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		J = be
		K = j
		L = u
		goto c
	}
	h = j - f
	goto r
s:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	aw = 0
S:
	bn = m.G1
	ax = 0
	if base.B2i32(bn == ax)&base.B2i32(ax <= h) != 0 {
		goto T
	}
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(aw == aD) != 0 {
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
a:
	bF = m.G1
	if bF == 1 {
		goto A
	}
	o = n
	goto t
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	n = 0
	goto a
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aw = bm
	goto S
T:
	ay = 0
	if h == ay {
		I = ay
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[72]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[73]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[72]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[73]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[72]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[73]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[72]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[73]))))
	if bw == 0 {
		I = aC
		goto d
	}
b:
	I = 0
d:
	n = I
	goto a
Y:
	n = 1
	goto a
Z:
	n = 2
	goto a
aa:
	n = 3
	goto a
U:
	m.StepsLeft = b - 1
	Fn8019(m, 16920667, 16885312, 365, 16841227)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o != 0 {
		f = f + o
		au = o
		goto p
	}
	goto v
w:
	m.StepsLeft = b
	return 0
x:
	N = r + 1
	bJ = base.B2i32(N != p)
	if N != p {
		aj = bJ
		ak = J
		al = K
		l = L
		r = N
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, af, e int32
	var i, o, j, x, y, z, A, ag, ah, ai, aj, ak, al, am, p, an int32
	var ao, q, ap, B, aq, ar, h, r, f, k, s, as, C, D, at, au int32
	var av, aw, ax, E, ay, az, l, n, aA, aB, aC, aD, aE, aF, aG, F int32
	var aH, aI, G, H, aJ, I, aK, aL, aM, J, aN, K, aO, aP, aQ, aR int32
	var aS, aT, L, aU, aV, aW, aX, aY, t, u, v, w, aZ, N, a0, a1 int32
	var O, P, Q, R, S, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	var bb int64
	g = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	e = l0
	i = l1
	o = l2
	j = l3
	x = g
	y = g
	z = g
	A = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	p = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = i
	r = x
	f = y
	k = z
	s = A
h:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(p == C) != 0 {
		goto i
	}
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	t = e
	u = h
	v = j
	w = k
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 32
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = Y
	i = Z
	o = aa
	j = ab
	x = af
	y = ac
	z = ad
	A = ae
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 32
	m.StepsLeft = b
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto f
g:
	ao = m.G0
	q = ao - 16
	m.G0 = q
	ap = *(*int32)(unsafe.Add(a, uint32(e+172)))
	B = 8
	aq = *(*int32)(unsafe.Add(a, uint32(i+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(i+4)))
	h = ar
	r = q + B
	f = q
	k = ap
	s = aq
	goto h
i:
	D = 0
	at = m.G1
	if at == 2 {
		goto q
	}
	l = r
	n = j
r:
	aA = m.G1
	if aA == 2 {
		goto s
	}
	F = D
t:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto u
	}
	G = base.B2i32(4294967125 < uint32(n-171))
v:
	if G != 0 {
		goto w
	}
	H = 1
x:
	if H != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
b:
	aX = m.G1
	if aX == 1 {
		O = e
		P = h
		Q = j
		R = k
		S = 0
		goto a
	}
	goto j
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = ay
	n = az
	goto r
B:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto b
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto t
u:
	G = D
	goto v
w:
	H = aH
	goto x
y:
	aJ = m.G1
	I = 0
	if base.B2i32(aJ == I)|base.B2i32(F == I) != 0 {
		goto C
	}
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn8019(m, 16945077, 16885015, 723, 16843997)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = n << 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[75]))))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN - K
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 18028208
	goto b
k:
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	t = e + 276
	u = s - h
	v = e + 4
	w = h - k
	goto l
m:
	m.StepsLeft = b - 1
	Fn7501(m, v, t, w, u, o, f)
	a = m.M
	b = m.StepsLeft
	N = 1
	a0 = m.G1
	if a0 == N {
		O = t
		P = u
		Q = v
		R = w
		S = N
		goto a
	}
	goto n
o:
	m.G0 = f + 16
	goto p
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, j, ag, k, G, au, H, x, I, J, K, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, L, bi, ah, bj, bk, av, bl, ai, N, B, d int32
	var e, f, bm, C, bn, O, aw, ax, ay, l, az, g, aj, bo, n, bp int32
	var aA, bq, br, bs, bt, bu, bv, bw, aB, bx, aC, aD, by, bz, aE, bA int32
	var bB, aF, bC, bD, aG, aH, bE, bF, bG, ak, bH, aI, bI, bJ, bK, bL int32
	var bM, bN, bO, D, bP, y, bQ, al, P, aJ, am, an, ao, bR, aK, aL int32
	var Q, aM, bS, aN, E, bT, R, aO, aP, aQ, o, z, aR, p, bU, S int32
	var bV, bW, aS, bX, F, bY, T, aT, ap, aq, bZ, ar, as, at, U, b0 int32
	var b1, V, W, X, b2, b3, q, r, s, t, u, v, w, b4, b5, Y int32
	var Z, aa, ab, ac, ad, ae, af, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	j = l0
	ag = l1
	k = l2
	G = i
	au = i
	H = i
	x = i
	I = i
	J = i
	K = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	A = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	L = au
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	ai = G
	N = L
	B = H
	d = I
	e = J
	f = K
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ax = ai
	ay = N
	l = B
q:
	az = ax
	g = ay
	aj = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto s
	}
	n = l - g
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(A == aA) != 0 {
		goto u
	}
	y = n
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	am = y
	an = g
	ao = aj
x:
	bR = m.G1
	if bR == 0 {
		q = am
		r = an
		s = l
		t = ao
		u = d
		v = e
		w = f
		goto a
	}
	aK = am
	aL = an
	Q = l
	aM = ao
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	aP = aK
	aQ = aL
	o = Q
	z = aM
A:
	aR = aP
	p = aQ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU != 0 {
		goto C
	}
	S = o - p
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	F = S
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	ap = F
	aq = p
H:
	bZ = m.G1
	if bZ == 0 {
		q = ap
		r = aq
		s = o
		t = z
		u = d
		v = e
		w = f
		goto a
	}
	ar = ap
	as = aq
	at = o
	U = z
e:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	V = ar
	W = as
	X = at
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
L:
	q = V
	r = W
	s = X
	t = U
	u = d
	v = e
	w = f
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(A == 3) != 0 {
		goto M
	}
f:
	m.StepsLeft = b
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aZ
	ag = a8
	k = a0
	G = a2
	au = a1
	H = a3
	x = a4
	I = a7
	J = a5
	K = a6
	goto i
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = af
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
	m.StepsLeft = b
	return
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto k
l:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	L = base.B2i32(bh != 144)
	goto m
n:
	if L != 0 {
		q = G
		r = L
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if ah&24 != 0 {
		q = G
		r = ah
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(j+172)))
	av = k + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	ai = av
	N = base.B2i32(ah&4 == 0)
	B = k + 40
	d = bl
	e = bj
	f = bk
	goto o
p:
	if N != 0 {
		aK = ai
		aL = N
		Q = B
		aM = x
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(B+4)))
	O = bn + C
	aw = base.B2i32(uint32(O) <= uint32(C))
	if uint32(O) <= uint32(C) {
		q = aw
		r = C
		s = O
		t = x
		u = d
		v = e
		w = f
		goto a
	}
	ax = aw
	ay = C
	l = O
	goto q
s:
	n = az
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aB = 0
O:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)&base.B2i32(aC <= n) != 0 {
		goto P
	}
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aB == aI) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = m.G1
	if bP == 1 {
		Y = n
		Z = g
		aa = l
		ab = aj
		ac = d
		ad = e
		ae = f
		af = 0
		goto c
	}
	y = D
	goto v
T:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	D = 0
	goto b
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aB = bw
	goto O
P:
	aD = 0
	if n == aD {
		ak = aD
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[72]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[73]))))
	if aE == 0 {
		goto U
	}
	if n == 1 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[72]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+aE<<4)+uint32(_consts[73]))))
	if aF == 0 {
		goto V
	}
	if n == 2 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[72]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aF<<4)+uint32(_consts[73]))))
	if aG == 0 {
		goto W
	}
	if n == 3 {
		goto d
	}
	aH = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[72]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG<<(uint(aH)%32))+uint32(_consts[73]))))
	if bG == 0 {
		ak = aH
		goto g
	}
d:
	ak = 0
g:
	D = ak
	goto b
U:
	D = 1
	goto b
V:
	D = 2
	goto b
W:
	D = 3
	goto b
Q:
	m.StepsLeft = b - 1
	Fn8019(m, 16920667, 16885312, 365, 16841227)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = base.B2i32(y == 0)
	if y == 0 {
		ar = y
		as = g
		at = l
		U = al
		goto e
	}
	P = y + g
	aJ = base.B2i32(uint32(P) < uint32(l))
	if uint32(P) < uint32(l) {
		az = aJ
		g = P
		aj = al
		goto r
	}
	am = aJ
	an = P
	ao = al
	goto x
z:
	aN = *(*int32)(unsafe.Add(a, uint32(j+336)))
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = bT + E
	aO = base.B2i32(uint32(R) <= uint32(E))
	if uint32(R) <= uint32(E) {
		q = aO
		r = E
		s = R
		t = aN
		u = d
		v = e
		w = f
		goto a
	}
	aP = aO
	aQ = E
	o = R
	z = aN
	goto A
C:
	S = aR
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn7507(m, z, p, S)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		Y = S
		Z = p
		aa = o
		ab = z
		ac = d
		ad = e
		ae = f
		af = aS
		goto c
	}
	F = bW
	goto F
G:
	if F == 0 {
		ar = F
		as = p
		at = o
		U = z
		goto e
	}
	T = F + p
	aT = base.B2i32(uint32(T) < uint32(o))
	if uint32(T) < uint32(o) {
		aR = aT
		p = T
		goto B
	}
	ap = aT
	aq = T
	goto H
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j+172)))
	V = e + f - b1
	W = j + 4
	X = j + 276
	goto J
K:
	m.StepsLeft = b - 1
	Fn7497(m, W, X, V, d, 169)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = V
		Z = W
		aa = X
		ab = U
		ac = d
		ad = e
		ae = f
		af = 2
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn7759(m, j, ag, k)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		Y = q
		Z = r
		aa = s
		ab = t
		ac = u
		ad = v
		ae = w
		af = 3
		goto c
	}
	goto f
	goto f
}
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var h, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, n, o, p, q, ai, aj, ak, al, am, an, ao, ap int32
	var aq, bt, bu, bv, bw, bx, by, bz, E, bA, bB, s, ar, bC, as, at int32
	var au, av, F, aw, ax, ay, bD, r, b, G, H, t, I, u, v, J int32
	var K, bE, w, bF, az, L, bG, bH, bI, bJ, bK, x, bL, bM, bN, bO int32
	var y, z, N, aA, bP, bQ, bR, bS, bT, bU, bV, aB, bW, aC, j, aD int32
	var bX, bY, O, aE, aF, A, bZ, aG, aH, b0, b1, aI, P, b2, b3, b4 int32
	var b5, b6, b7, b8, B, b9, ca, cb, cc, cd, aJ, aK, ce, aL, aM, aN int32
	var aO, Q, R, S, T, cf, aP, cg, aQ, U, V, W, X, ch, l, ci int32
	var cj, ck, cl, cm, f, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var C, Y, Z, aa, ab, ac, ad, ae, af, aR, ag, cy, cz, cA, cB, cC int32
	var cD, cE, aS, cF, aT, k, aU, cG, cH, ah, aV, aW, D, cI, aX, cJ int32
	var cK, aY, e, cL, cM, cN, cO, cP, cQ, cR, cS, g, cT, cU, cV, aZ int32
	var a0, cW, a1, cX, a2, a3, a4, a5, a6, a7, a8, a9, cY, cZ, c0, c1 int32
	var c2, c3, d, c4, c5, c6 int32
	var ba, c7, c8, c9, da, db, dc, dd, de, df int64
	h = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	n = l0
	o = l1
	p = l2
	q = l3
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	E = h
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	r = n
	b = ai
	G = aj
	H = ak
	t = al
	I = am
	u = an
	v = ao
	J = ap
	K = aq
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	w = H
m:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(E == az) != 0 {
		goto n
	}
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	aL = w
	aM = t
	aN = u
	aO = v
q:
	Q = aL
	R = aM
	S = aN
	T = aO
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	U = o
	V = p
	W = q
	X = Q
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(E == 1) != 0 {
		goto u
	}
	a1 = r
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 52
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n = bg
	o = bh
	p = bi
	q = bj
	ai = bk
	aj = bs
	ak = bl
	al = bm
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto g
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a9
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 52
	m.StepsLeft = i
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto i
j:
	bB = m.G0
	s = bB - 80
	m.G0 = s
	ar = n + 28
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bC + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = o + 4
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = au - F
	aw = n + 172
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = F - ax
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = ay
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	r = bD
	b = s
	G = aw
	H = F
	t = au
	I = as
	u = ax
	v = ay
	J = at
	K = av
	goto k
l:
	if p != 0 {
		w = b - -64
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = H
	R = t
	S = u
	T = v
	goto r
n:
	L = 0
	bG = m.G1
	if bG == 2 {
		goto x
	}
	y = w
	z = r
	N = p
	aA = L
y:
	bP = m.G1
	if bP == 2 {
		goto z
	}
	aB = L
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	j = aA
	aD = L
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(aB == aG) != 0 {
		goto F
	}
	aI = j
G:
	P = aI
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
b:
	cc = m.G1
	if cc == 1 {
		a2 = o
		a3 = p
		a4 = q
		a5 = w
		a6 = t
		a7 = u
		a8 = v
		a9 = 0
		goto a
	}
	goto o
x:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bL
	z = bO
	N = bM
	aA = bN
	goto y
J:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	goto b
z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = bV
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aC
	aD = base.B2i32(aC == 0)
	goto C
D:
	if aD != 0 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aE = bY - O
	aF = j + O
	A = (-12 - aF) & 3
	if uint32(aE) < uint32(A) {
		goto c
	}
	if !(uint32(aE-A) < 4) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = A + O + 4
		P = A + (aF + 12)
		goto H
	}
c:
	goto E
F:
	aH = 4
	m.StepsLeft = i - 1
	b0 = Fn7452(m, z, aH, aH)
	a = m.M
	i = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto J
	}
	aI = b0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	goto b
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = aJ
	aM = ce
	aN = aK
	aO = aJ - aK
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	aP = 8
	cg = *(*int32)(unsafe.Add(a, uint32(o+aP)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg - Q
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ - S
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	U = b + 32
	V = b + 24
	W = b + 16
	X = b + aP
	goto t
u:
	l = 0
	ci = m.G1
	if ci == 2 {
		goto K
	}
	C = r
	Y = I
	Z = U
	aa = l
	ab = V
	ac = l
	ad = W
	ae = X
	af = b
	aR = l
	ag = l
L:
	cy = m.G1
	if cy == 2 {
		goto M
	}
	aS = l
N:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	k = aR
	aU = l
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
R:
	cI = m.G1
	aX = 0
	if base.B2i32(cI == aX)|base.B2i32(aS == aX) != 0 {
		goto S
	}
	aY = k
T:
	e = aY
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = 1
	cW = m.G1
	if cW == a0 {
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = R
		a7 = S
		a8 = T
		a9 = a0
		goto a
	}
	a1 = aZ
	goto v
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 44
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = cn
	Y = cx
	Z = cp
	aa = cq
	ab = cr
	ac = cs
	ad = ct
	ae = cu
	af = cv
	aR = cw
	ag = co
	goto L
W:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 44
	aZ = 0
	goto d
M:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aT
	aU = base.B2i32(aT == 0)
	goto P
Q:
	if aU != 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aV = cH - ah
	aW = k + ah
	D = (-12 - aW) & 3
	if uint32(aV) < uint32(D) {
		goto e
	}
	if !(uint32(aV-D) < 56) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = D + ah + 56
		e = D + (aW + 12)
		goto U
	}
e:
	goto R
S:
	m.StepsLeft = i - 1
	cJ = Fn7452(m, C, 56, 4)
	a = m.M
	i = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto W
	}
	aY = cJ
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ag)
	cM = 7
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cM)
	db = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = de
	df = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = df
	aZ = e
	goto d
w:
	m.G0 = b + 80
	m.StepsLeft = i
	return a1
}
func Fn7830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bu, bv, bw, bx, by, i, bz, bA, bB, bC, bD, bE, bF, c, e int32
	var aV, aW, aX, ae, y, bG, bH, bI, bJ, bK, bL, bM, s, bN, bO, aY int32
	var aZ, bP, z, af, f, bQ, a0, bR, bS, A, B, t, bT, a1, bU, bV int32
	var ag, bW, a2, a3, bX, bY, C, ah, u, bZ, a4, b0, b1, D, E, a5 int32
	var a6, b2, a7, b3, ai, b4, b5, j, aj, ak, al, am, F, an, a8, ao int32
	var ap, b6, q, aq, a9, b7, b8, G, v, ba, bb, g, b9, w, ar, H int32
	var as, bc, at, au, ca, h, av, bd, I, cb, aw, be, cc, ax, J, bf int32
	var bg, ay, cd, az, ce, cf, cg, k, aA, aB, aC, aD, K, aE, bh, aF int32
	var aG, ch, r, aH, bi, ci, cj, L, x, bj, bk, l, ck, N, aI, O int32
	var aJ, bl, aK, aL, cl, n, aM, cm, cn, aN, P, bm, bn, bo, bp, bq int32
	var br, Q, aO, d, R, S, co, bs, T, U, V, cp, cq, cr, aP, aQ int32
	var aR, cs, ct, cu, aS, aT, cv, cw, aU, cx, bt, W, cy, X, Y, Z int32
	var aa, ab, ac, ad, cz, cA, cB, cC, cD, cE, o, cF, cG, cH int32
	var cI, cJ int64
	_, _, _, _ = b6, ca, ch, cl
	p = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	c = l0
	e = l1
	aV = p
	aW = p
	aX = p
	ae = p
	y = p
l:
	bG = m.G1
	if bG == 2 {
		goto m
	}
	s = p
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	z = aV
	af = aW
	f = aX
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	A = z
	B = af
	t = ae
r:
	bT = m.G1
	a1 = 0
	if base.B2i32(bT == a1)|base.B2i32(s == a1) != 0 {
		goto s
	}
	ag = A
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	C = e
	ah = ag
	u = B
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
x:
	b1 = m.G1
	if b1 == 0 {
		aU = u
		goto c
	}
	D = C
	E = ah
	a5 = u
	a6 = t
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	Q = D
	aO = E
	d = a5
	R = a6
	S = y
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	T = c
	U = Q
	V = aO
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		aU = d
		goto c
	}
	aP = T
	aQ = U
	aR = V
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aS = aP
	aT = aQ
H:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(s == 3) != 0 {
		goto I
	}
J:
	aU = d
c:
	cx = m.G1
	if cx != 0 {
		goto K
	}
	bt = 0
L:
	W = bt
b:
	cy = m.G1
	if cy == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bz
	e = bF
	aV = bA
	aW = bB
	aX = bC
	ae = bD
	y = bE
	goto l
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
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
	s = bM
	goto n
o:
	bO = m.G0
	aY = bO - 16
	m.G0 = aY
	aZ = e + 8
	bP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = bP
	af = aZ
	f = aY
	goto p
q:
	if z != 0 {
		D = e
		E = z
		a5 = af
		a6 = ae
		goto y
	}
	a0 = e + 4
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	A = bS
	B = a0
	t = bR
	goto r
s:
	m.StepsLeft = b - 1
	bU = Fn7820(m, c, A, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		X = c
		Y = e
		Z = A
		aa = B
		ab = t
		ac = y
		ad = 0
		goto a
	}
	ag = bU
	goto t
u:
	a2 = 0
	a3 = base.B2i32(ag == a2)
	if a3 == a2 {
		W = 1
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	C = bY
	ah = a3
	u = bX
	goto v
w:
	m.StepsLeft = b - 1
	Fn7819(m, c, C, u, 18027652)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b0 = m.G1
	if b0 == a4 {
		X = c
		Y = C
		Z = ah
		aa = u
		ab = t
		ac = y
		ad = a4
		goto a
	}
	goto x
z:
	if 0 <= E {
		W = 1
		goto b
	}
	a7 = 1
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(c - -64))))
	if 0 < cI+base.I64_extend_i32_s(E+a7) {
		W = a7
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ai == 0 {
		goto N
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = b3 - b5
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aj == 0 {
		g = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if am == al {
		G = al
		v = j
		goto e
	}
	F = al
	an = am
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	ao = int32(uint32(an-F)>>(uint(a8)%32)) + F
	ap = *(*int32)(unsafe.Add(a, uint32(ak+ao<<3)))
	b6 = base.B2i32(uint32(j) < uint32(ap))
	if uint32(j) < uint32(ap) {
		goto P
	}
	q = ao + a8
Q:
	if uint32(j) < uint32(ap) {
		goto R
	}
	aq = an
S:
	if uint32(q) < uint32(aq) {
		F = q
		an = aq
		goto O
	}
	if q == 0 {
		goto T
	}
	a9 = ak + q<<3
	b7 = *(*int32)(unsafe.Add(a, uint32(a9-8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9-4)))
	G = q
	v = j - b7 + b8
e:
	if uint32(am) <= uint32(G) {
		g = v
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+G<<3+4)))
	if uint32(v) < uint32(ba) {
		goto U
	}
	bb = ba
V:
	g = bb
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	ar = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ar == 0 {
		goto f
	}
	H = 0
	as = ar
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 1
	at = int32(uint32(as-H)>>(uint(bc)%32)) + H
	au = *(*int32)(unsafe.Add(a, uint32(w+at<<3)))
	ca = base.B2i32(uint32(g) < uint32(au))
	if uint32(g) < uint32(au) {
		goto X
	}
	h = at + bc
Y:
	if uint32(g) < uint32(au) {
		goto Z
	}
	av = as
aa:
	if uint32(h) < uint32(av) {
		H = h
		as = av
		goto W
	}
	if h == 0 {
		I = h
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w+h<<3-8)))
	if bd != g {
		aw = h
		be = bd
		goto ac
	}
	I = h - 1
ab:
	if I == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w+I<<3-8)))
	aw = I
	be = cb
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(w+aw<<3-4)))
	ax = aw
	J = cc + (g - be)
ad:
	if uint32(ar) <= uint32(ax) {
		ay = J
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w+ax<<3+4)))
	if uint32(J) < uint32(bf) {
		goto ae
	}
	bg = bf
af:
	ay = bg
g:
	cd = *(*int32)(unsafe.Add(a, uint32(D+4)))
	az = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if az == 0 {
		goto ag
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = cd - cg
	aA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aA == 0 {
		l = k
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aD == aC {
		L = aC
		x = k
		goto i
	}
	K = aC
	aE = aD
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	aF = int32(uint32(aE-K)>>(uint(bh)%32)) + K
	aG = *(*int32)(unsafe.Add(a, uint32(aB+aF<<3)))
	ch = base.B2i32(uint32(k) < uint32(aG))
	if uint32(k) < uint32(aG) {
		goto ai
	}
	r = aF + bh
aj:
	if uint32(k) < uint32(aG) {
		goto ak
	}
	aH = aE
al:
	if uint32(r) < uint32(aH) {
		K = r
		aE = aH
		goto ah
	}
	if r == 0 {
		goto am
	}
	bi = aB + r<<3
	ci = *(*int32)(unsafe.Add(a, uint32(bi-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	L = r
	x = k - ci + cj
i:
	if uint32(aD) <= uint32(L) {
		l = x
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aB+L<<3+4)))
	if uint32(x) < uint32(bj) {
		goto an
	}
	bk = bj
ao:
	l = bk
h:
	ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
	N = *(*int32)(unsafe.Add(a, uint32(az)))
	aI = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if aI == 0 {
		goto j
	}
	O = 0
	aJ = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 1
	aK = int32(uint32(aJ-O)>>(uint(bl)%32)) + O
	aL = *(*int32)(unsafe.Add(a, uint32(N+aK<<3)))
	cl = base.B2i32(uint32(l) < uint32(aL))
	if uint32(l) < uint32(aL) {
		goto aq
	}
	n = aK + bl
ar:
	if uint32(l) < uint32(aL) {
		goto as
	}
	aM = aJ
at:
	if uint32(n) < uint32(aM) {
		O = n
		aJ = aM
		goto ap
	}
	if n == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N+n<<3-8)))
	cn = *(*int32)(unsafe.Add(a, uint32(N+n<<3-4)))
	aN = n
	P = cn + (l - cm)
au:
	if uint32(aI) <= uint32(aN) {
		bo = P
		goto av
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N+aN<<3+4)))
	if uint32(P) < uint32(bm) {
		goto aw
	}
	bn = bm
ax:
	bo = bn
av:
	bp = bo
ay:
	bq = c + 62
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	Q = bp
	aO = bq
	d = ay
	R = br
	S = base.B2i32(br != 8)
	goto A
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ay = b4
	goto g
P:
	q = F
	goto Q
R:
	aq = ao
	goto S
T:
	G = 0
	v = j
	goto e
U:
	bb = v
	goto V
f:
	ax = 0
	J = g + b9
	goto ad
X:
	h = H
	goto Y
Z:
	av = at
	goto aa
ae:
	bg = J
	goto af
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bp = cf + ce
	goto ay
ai:
	r = K
	goto aj
ak:
	aH = aF
	goto al
am:
	L = 0
	x = k
	goto i
an:
	bk = x
	goto ao
j:
	aN = 0
	P = l + ck
	goto au
aq:
	n = O
	goto ar
as:
	aM = aK
	goto at
aw:
	bn = P
	goto ax
B:
	if S != 0 {
		aP = c
		aQ = Q
		aR = aO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 27
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859126
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn7501(m, V, T, d, U, 253, f)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		X = T
		Y = U
		Z = V
		aa = d
		ab = R
		ac = S
		ad = 2
		goto a
	}
	goto E
G:
	ct = R + 1
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aS = cu
	aT = aQ - d
	goto H
I:
	m.StepsLeft = b - 1
	Fn7818(m, aS, d, aT, 16859126, 27)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		X = aS
		Y = aT
		Z = aR
		aa = d
		ab = R
		ac = S
		ad = 3
		goto a
	}
	goto J
K:
	bt = aU
	goto L
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Q, R, S, T, U, i, V, W, X, Y, j, k, B, C, Z int32
	var aa, ab, ac, ad, ae, af, l, ag, ah, r, c, s, ai, D, aj, ak int32
	var d, al, E, am, F, an, ao, ap, G, t, aq, g, e, ar, H, as int32
	var at, I, u, au, n, J, av, aw, K, ax, ay, f, v, o, h, az int32
	var aA, aB, p, aC, L, aD, aE, N, aF, aG, w, aH, aI, aJ, aK, O int32
	var P, aL, x, y, z, aM, aN, aO, aP, aQ, aR, q, aS, aT, aU int32
	var aV, aW, aX, aY int64
	A = 0
	Q = m.G1
	if Q == 2 {
		goto f
	}
	j = l0
	k = l1
	B = l2
	C = A
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	l = A
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	c = B
	s = C
k:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(l == D) != 0 {
		goto l
	}
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = j
	h = k
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	p = o
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	N = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	w = N
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
A:
	aK = m.G1
	if aK != 0 {
		goto B
	}
	O = 0
C:
	P = O
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = V
	k = W
	B = X
	C = Y
	goto g
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return 0
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto i
j:
	ah = m.G0
	r = ah - 32
	m.G0 = r
	c = r
	s = r + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn7902(m, j, k, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		x = j
		y = k
		z = 0
		goto b
	}
	goto m
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ao = Fn7511(m, F, an+F)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		v = -1
		goto c
	}
	if E == 0 {
		goto d
	}
	ap = m.G0
	G = 16
	t = ap - G
	m.G0 = t
	m.StepsLeft = b - 1
	aq = Fn7578(m, E, am, t+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + G
	if aq != 0 {
		goto d
	}
	v = -2
c:
	o = v + 2
	h = 6
	goto o
d:
	g = 0
	e = al + d - d
	if uint32(e-13) < 4294967285 {
		f = g
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(e)>>(uint(H)%32))))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+d-H))))
	I = ar | as<<8 | at<<16 | e<<24
	u = int32(uint32(I*1979160285)>>26) * 20
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	if au != I {
		f = g
		goto a
	}
	if uint32(e) < 4 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	if 8 <= uint32(e) {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != aw {
		f = g
		goto a
	}
	K = e - 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+K)))
	ay = *(*int32)(unsafe.Add(a, uint32(K+n)))
	if ax != ay {
		f = g
		goto a
	}
e:
	f = base.B2i32(u+18024576 != 0)
a:
	v = f
	goto c
F:
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	if aV != aW {
		f = g
		goto a
	}
	J = e - 8
	aX = *(*int64)(unsafe.Add(a, uint32(d+J)))
	aY = *(*int64)(unsafe.Add(a, uint32(J+n)))
	if aX == aY {
		goto e
	}
	f = g
	goto a
p:
	switch o {
	case 0:
	case 1:
		N = o
		goto u
	default:
		goto A
	case 3:
		P = h
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	p = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn2269(m, p, 16957759, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aD = m.G1
	if aD == L {
		x = p
		y = h
		z = L
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	w = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn2269(m, w, 16846348, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		x = w
		y = h
		z = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = h
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return P
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, E int32
	var u, F, q, U, G, V, H, aM, aN, aO, aP, aQ, aR, aS, h, aT int32
	var aU, W, X, I, v, c, aV, Y, d, Z, aa, e, aW, aX, aY, w int32
	var aZ, x, y, a0, ab, a1, a2, a3, a4, a5, J, a6, a7, a8, z, K int32
	var L, a9, ba, bb, bc, bd, be, bf, bg, ac, ad, bh, bi, ae, bj, bk int32
	var bl, bm, bn, bo, bp, N, bq, br, bs, af, bt, r, bu, bv, s, ag int32
	var bw, bx, ah, by, ai, aj, bz, bA, ak, bB, A, B, bC, bD, bE, bF int32
	var bG, bH, O, bI, bJ, bK, C, P, Q, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, al, am, bT, bU, an, bV, bW, bX, bY, bZ, b0, b1, R, b2, b3 int32
	var b4, ao, b5, i, b6, b7, t, ap, b8, b9, ca, aq, D, cb, cc, cd int32
	var ar, S, as, at, T, au, av, aw, ce, cf, ax, ay, cg, ch, ci, cj int32
	var j, k, l, n, o, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	var ct, cu int64
	_ = ch
	p = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	E = l0
	u = l1
	F = l2
	q = l3
	U = p
	G = p
	V = p
	H = p
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	h = p
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	I = E
	v = U
	c = V
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	Y = H
k:
	d = I
	Z = v
	aa = G
	e = Y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto m
	}
	x = Z
	y = aa
n:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(h == ab) != 0 {
		goto o
	}
	r = x
p:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto q
	}
	s = base.B2i32(q == 0)
r:
	if s != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	aj = s
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	A = r
	B = aj
x:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	i = A
z:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto A
	}
	t = base.B2i32(q == 0)
B:
	if t != 0 {
		goto C
	}
	ap = 1
D:
	if ap != 0 {
		goto E
	}
	D = t
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	as = d
	at = e
J:
	T = as
	au = i
	av = D
	aw = at
K:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto L
	}
	ax = base.B2i32(q == 0)
M:
	if ax != 0 {
		goto N
	}
	ay = 1
O:
	if ay != 0 {
		goto P
	}
Q:
	cj = m.G1
	if cj == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aE
	u = aL
	F = aF
	q = aG
	U = aH
	G = aJ
	V = aI
	H = aK
	goto e
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = o
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto g
h:
	aU = m.G0
	W = aU - 32
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(E+220)))
	I = X
	v = base.B2i32(X == 0)
	c = W
	goto i
j:
	if v != 0 {
		T = I
		au = v
		av = G
		aw = H
		goto K
	}
	Y = 0
	goto k
m:
	ct = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ct
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX<<(uint(w)%32) | w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY<<(uint(w)%32) | w
	aZ = *(*int32)(unsafe.Add(a, _consts[78]))
	x = c + 20
	y = aZ
	goto n
o:
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	z = 3
	K = x
	L = y
U:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto V
	}
	ac = 0
W:
	if base.B2i32(a9 == 0)|base.B2i32(ac == 0) != 0 {
		goto X
	}
	ae = z
Y:
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		j = d
		k = x
		l = y
		n = e
		o = 0
		goto a
	}
	r = af
	goto p
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	z = a6
	K = a7
	L = a8
	goto U
aa:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	af = 0
	goto b
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto W
X:
	ad = 0
	m.StepsLeft = b - 1
	bh = Fn4360(m, z, K, L, ad)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto aa
	}
	ae = bh
	goto Y
Z:
	af = ae
	goto b
q:
	s = y
	goto r
s:
	ag = bu
	goto t
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
	ai = s
ac:
	aj = ai
	goto v
ab:
	m.StepsLeft = b - 1
	bx = Fn4351(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	by = m.G1
	if by == ah {
		j = d
		k = r
		l = s
		n = e
		o = ah
		goto a
	}
	ai = bx
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bA == 1 {
		goto ad
	}
	ak = 18659400
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = c + 16
	B = bB
	goto x
ad:
	ak = 18659404
	goto ae
y:
	bD = m.G1
	if bD == 2 {
		goto af
	}
	C = 1
	P = A
	Q = B
ag:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	al = 0
ai:
	if base.B2i32(bL == 0)|base.B2i32(al == 0) != 0 {
		goto aj
	}
	an = C
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		j = d
		k = A
		l = B
		n = e
		o = 2
		goto a
	}
	i = ao
	goto z
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	C = bI
	P = bJ
	Q = bK
	goto ag
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = am
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ao = 0
	goto c
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = bS
	goto ai
aj:
	am = 0
	m.StepsLeft = b - 1
	bT = Fn4360(m, C, P, Q, am)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	an = bT
	goto ak
al:
	ao = an
	goto c
A:
	t = B
	goto B
C:
	ap = b6
	goto D
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto an
	}
	aq = t
ao:
	D = aq
	goto F
an:
	m.StepsLeft = b - 1
	b9 = Fn4351(m, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = i
		l = t
		n = e
		o = 3
		goto a
	}
	aq = b9
	goto ao
G:
	m.StepsLeft = b - 1
	Fn1351(m, u, e, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = d
		k = i
		l = D
		n = e
		o = 4
		goto a
	}
	goto H
I:
	ar = e + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 0 {
		d = S
		Z = i
		aa = D
		e = ar
		goto l
	}
	as = S
	at = ar
	goto J
L:
	ax = T
	goto M
N:
	ay = ce
	goto O
P:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
aq:
	goto Q
ap:
	m.StepsLeft = b - 1
	ch = Fn4351(m, u)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = T
		k = au
		l = av
		n = aw
		o = 5
		goto a
	}
	goto aq
R:
	m.G0 = c + 32
	goto S
}
